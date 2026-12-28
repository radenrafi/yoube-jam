package ytgate

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var errBot = errors.New("[youtube] x: Sign in to confirm you’re not a bot. Use --cookies")

func TestReport(t *testing.T) {
	for msg, blocked := range map[string]bool{
		errBot.Error(): true,
		"Unable to download API page: HTTP Error 429: Too Many Requests": true,
		"Sign in to confirm your age":                                    false,
		"HTTP Error 403: Forbidden":                                      false,
		"Video unavailable":                                              false,
	} {
		g := New(nil)
		in := errors.New(msg)
		out := g.Report(in)
		if blocked != errors.Is(out, ErrBlocked) || blocked != (g.Check() != nil) {
			t.Errorf("%q: Report = %v, Check = %v, want blocked %v", msg, out, g.Check(), blocked)
		}
		if !blocked && out != in {
			t.Errorf("%q: error changed to %v", msg, out)
		}
	}
}

func TestPauseGrowsUntilADownloadWorks(t *testing.T) {
	g := New(nil)
	expire := func() { g.until = time.Now().Add(-time.Second) }
	for _, want := range []time.Duration{firstPause, 2 * firstPause, 4 * firstPause, maxPause, maxPause} {
		_ = g.Report(errBot)
		_ = g.Report(errBot) // a second request already under way adds nothing
		if g.pause != want {
			t.Fatalf("pause = %v, want %v", g.pause, want)
		}
		expire()
		if g.Check() != nil {
			t.Fatal("still blocked after the pause")
		}
	}
	g.Worked()
	_ = g.Report(errBot)
	if g.pause != firstPause {
		t.Errorf("pause after a success = %v, want %v", g.pause, firstPause)
	}
}

func TestNilGate(t *testing.T) {
	var g *Gate
	g.Worked()
	if g.Check() != nil || g.Report(errBot) != errBot {
		t.Error("a nil gate must let everything through")
	}
}

const jarText = "# Netscape HTTP Cookie File\nsecret\n"

func withCookies(t *testing.T) *Gate {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	g := New(nil)
	g.Cookies = filepath.Join(t.TempDir(), "cookies.txt")
	if err := os.WriteFile(g.Cookies, []byte(jarText), 0o600); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestCookiesOnlyAfterARefusal(t *testing.T) {
	g := withCookies(t)
	g.JSRuntime = "node"
	var guest, account int
	run := func(extra []string) error {
		if len(extra) == 0 {
			guest++
			return errBot
		}
		account++
		if !slices.Equal(extra[2:], []string{"--js-runtimes", "node"}) {
			t.Errorf("extra = %v, want the JS runtime with the cookies", extra)
		}
		b, err := os.ReadFile(extra[1])
		if extra[0] != "--cookies" || extra[1] == g.Cookies || err != nil || string(b) != jarText {
			t.Errorf("extra = %v (%q, %v), want a copy of the cookies", extra, b, err)
		}
		return os.WriteFile(extra[1], []byte("rotated"), 0o600) // as yt-dlp does
	}
	for range 2 {
		if err := g.Do(run); err != nil || g.Check() != nil {
			t.Fatalf("Do = %v, Check = %v, want no pause", err, g.Check())
		}
	}
	if guest != 1 || account != 2 {
		t.Errorf("guest %d, account %d runs, want 1 and 2", guest, account)
	}
	g.login = time.Now().Add(-time.Second)
	_ = g.Do(func(extra []string) error {
		if len(extra) != 0 {
			t.Error("still using the cookies after loginFor")
		}
		return nil
	})
	if b, _ := os.ReadFile(g.Cookies); string(b) != jarText {
		t.Errorf("the cookies file was changed to %q", b)
	}
	if left, _ := os.ReadDir(os.Getenv("TMPDIR")); len(left) != 0 {
		t.Errorf("copies left behind: %v", left)
	}
}

func TestRefusedCookiesPause(t *testing.T) {
	for _, msg := range []string{errBot.Error(), "Requested format is not available. Use --list-formats"} {
		g := withCookies(t)
		runs := 0
		run := func(extra []string) error {
			runs++
			if len(extra) == 0 {
				return errBot
			}
			return errors.New(msg)
		}
		for range 2 {
			if err := g.Do(run); !errors.Is(err, ErrBlocked) {
				t.Errorf("%s: Do = %v, want ErrBlocked", msg, err)
			}
		}
		if runs != 2 || g.pause != firstPause || g.loggedIn() {
			t.Errorf("%s: %d runs, pause %v, logged in %v", msg, runs, g.pause, g.loggedIn())
		}
	}
}

// Without cookies a refusal pauses at once, and other errors pass unchanged.
func TestDoAsGuest(t *testing.T) {
	g := New(nil)
	other := errors.New("Requested format is not available")
	if err := g.Do(func([]string) error { return other }); err != other || g.Check() != nil {
		t.Errorf("Do = %v, want the error itself and no pause", err)
	}
	if err := g.Do(func([]string) error { return errBot }); !errors.Is(err, ErrBlocked) || g.Check() == nil {
		t.Errorf("Do = %v, want a pause", err)
	}
}

func TestCheckCookies(t *testing.T) {
	g := withCookies(t)
	if err := CheckCookies(g.Cookies); err != nil {
		t.Error(err)
	}
	_ = os.WriteFile(g.Cookies, []byte(`[{"name":"json"}]`), 0o600)
	if CheckCookies(g.Cookies) == nil || CheckCookies(g.Cookies+"x") == nil {
		t.Error("a JSON export or a missing file must be rejected")
	}
}
