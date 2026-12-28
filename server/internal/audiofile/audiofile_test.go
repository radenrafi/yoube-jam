package audiofile

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"youbejam/internal/ytgate"
)

func TestGetRejectsBadInput(t *testing.T) {
	s := NewService(context.Background(), "yt-dlp-does-not-exist", t.TempDir(), nil)
	for _, id := range []string{"", "short", "../../etc/passwd", "abcdefghijk/"} {
		if _, err := s.Get(context.Background(), id, 100); err != ErrUnavailable {
			t.Errorf("Get(%q) = %v, want ErrUnavailable", id, err)
		}
	}
	if _, err := s.Get(context.Background(), "abcdefghijk", MaxDuration+1); err != ErrUnavailable {
		t.Errorf("too long: %v, want ErrUnavailable", err)
	}
}

func TestGetServesCachedFile(t *testing.T) {
	dir := t.TempDir()
	want := filepath.Join(dir, "abcdefghijk.m4a")
	if err := os.WriteFile(want, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewService(context.Background(), "yt-dlp-does-not-exist", dir, nil)
	got, err := s.Get(context.Background(), "abcdefghijk", 200)
	if err != nil || got != want {
		t.Fatalf("Get = %q, %v; want %q", got, err, want)
	}
}

func TestFailedDownloadIsNotRetriedAtOnce(t *testing.T) {
	s := NewService(context.Background(), "yt-dlp-does-not-exist", t.TempDir(), nil)
	if _, err := s.Get(context.Background(), "abcdefghijk", 100); err == nil {
		t.Fatal("expected an error without yt-dlp")
	}
	start := time.Now()
	if _, err := s.Get(context.Background(), "abcdefghijk", 100); err != ErrUnavailable {
		t.Fatalf("second Get = %v, want ErrUnavailable", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("second Get should fail fast")
	}
}

func TestSweepKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	s := NewService(context.Background(), "x", dir, nil)
	now := time.Now()
	for i := 0; i < keepFiles+5; i++ {
		p := filepath.Join(dir, "id"+string(rune('a'+i%26))+string(rune('a'+i/26))+".m4a")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		at := now.Add(-time.Duration(i) * time.Minute)
		_ = os.Chtimes(p, at, at)
	}
	s.sweep()
	entries, _ := os.ReadDir(dir)
	if len(entries) != keepFiles {
		t.Fatalf("%d files left, want %d", len(entries), keepFiles)
	}
}

// fakeYtdlp writes a yt-dlp stand-in that fails with HTTP 403 the first
// fails runs (counted in a file), then writes the audio. It returns the
// script and a func reporting how often it ran.
func fakeYtdlp(t *testing.T, fails int, msg string) (string, func() int) {
	t.Helper()
	dir := t.TempDir()
	count := filepath.Join(dir, "count")
	script := filepath.Join(dir, "yt-dlp")
	body := `#!/bin/sh
n=$(cat "` + count + `" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "` + count + `"
out=""; while [ $# -gt 0 ]; do [ "$1" = "-o" ] && out="$2"; shift; done
if [ $n -le ` + strconv.Itoa(fails) + ` ]; then echo "ERROR: ` + msg + `" >&2; exit 1; fi
printf audio > "$(echo "$out" | sed 's/%(ext)s/m4a/')"
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script, func() int {
		b, _ := os.ReadFile(count)
		n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		return n
	}
}

func TestDownloadRetriesRefusedStream(t *testing.T) {
	yt, runs := fakeYtdlp(t, attempts-1, "unable to download video data: HTTP Error 403: Forbidden")
	dir := t.TempDir()
	s := NewService(context.Background(), yt, dir, nil)
	got, err := s.Get(context.Background(), "abcdefghijk", 100)
	if err != nil || got != filepath.Join(dir, "abcdefghijk.m4a") {
		t.Fatalf("Get = %q, %v; want the file after %d refusals", got, err, attempts-1)
	}
	if runs() != attempts {
		t.Errorf("yt-dlp ran %d times, want %d", runs(), attempts)
	}
	if s.Find("abcdefghijk") != got {
		t.Errorf("Find = %q, want %q", s.Find("abcdefghijk"), got)
	}
}

func TestDownloadGivesUp(t *testing.T) {
	for _, c := range []struct {
		msg  string
		runs int
	}{
		{"unable to download video data: HTTP Error 403: Forbidden", attempts},
		{"Video unavailable", 1}, // not a refused stream: no point asking again
	} {
		yt, runs := fakeYtdlp(t, 99, c.msg)
		s := NewService(context.Background(), yt, t.TempDir(), nil)
		if _, err := s.Get(context.Background(), "abcdefghijk", 100); err == nil {
			t.Errorf("%s: Get succeeded", c.msg)
		}
		if runs() != c.runs {
			t.Errorf("%s: yt-dlp ran %d times, want %d", c.msg, runs(), c.runs)
		}
	}
}

func TestFindRejectsBadIDs(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x.m4a"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewService(context.Background(), "x", dir, nil)
	for _, id := range []string{"*", "x", "../audio/x"} {
		if p := s.Find(id); p != "" {
			t.Errorf("Find(%q) = %q, want none", id, p)
		}
	}
}

// A refusal of the host's address is asked once, then nothing goes out for any
// song; files already here still work, and the song is not marked as failed.
func TestBlockedAddressPausesEverything(t *testing.T) {
	yt, runs := fakeYtdlp(t, 99, "Sign in to confirm you're not a bot")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "storedstore.m4a"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewService(context.Background(), yt, dir, nil)
	s.Gate = ytgate.New(nil)
	for _, id := range []string{"abcdefghijk", "abcdefghijk", "bbbbbbbbbbb"} {
		if _, err := s.Get(context.Background(), id, 100); !errors.Is(err, ytgate.ErrBlocked) {
			t.Errorf("Get(%s) = %v, want ErrBlocked", id, err)
		}
	}
	if runs() != 1 {
		t.Errorf("yt-dlp ran %d times, want 1", runs())
	}
	if _, err := s.Get(context.Background(), "storedstore", 100); err != nil {
		t.Errorf("stored file: %v", err)
	}
	if len(s.failed) != 0 {
		t.Errorf("failed = %v, want none", s.failed)
	}
}

// bpm, waveform and spectrum open the song at the same time as the player
// asks for it: one download serves them all.
func TestOpenSharesOneDownload(t *testing.T) {
	yt, runs := fakeYtdlp(t, 0, "")
	s := NewService(context.Background(), yt, t.TempDir(), nil)
	s.Prefetch("abcdefghijk", 100)
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rc, err := s.Open(context.Background(), "abcdefghijk")
			if err != nil {
				t.Error(err)
				return
			}
			defer rc.Close()
			if b, _ := io.ReadAll(rc); string(b) != "audio" {
				t.Errorf("read %q", b)
			}
		}()
	}
	wg.Wait()
	if runs() != 1 {
		t.Errorf("yt-dlp ran %d times, want 1", runs())
	}
}

// With cookies a refused download is repeated as the account, without a pause.
func TestRefusedDownloadUsesCookies(t *testing.T) {
	dir := t.TempDir()
	yt := filepath.Join(dir, "yt-dlp")
	body := `#!/bin/sh
out=""; jar=""
while [ $# -gt 0 ]; do [ "$1" = "-o" ] && out="$2"; [ "$1" = "--cookies" ] && jar="$2"; shift; done
if [ ! -s "$jar" ]; then echo "ERROR: Sign in to confirm you're not a bot" >&2; exit 1; fi
printf audio > "$(echo "$out" | sed 's/%(ext)s/m4a/')"
`
	jar := filepath.Join(dir, "cookies.txt")
	if err := errors.Join(os.WriteFile(yt, []byte(body), 0o755), os.WriteFile(jar, []byte("x"), 0o600)); err != nil {
		t.Fatal(err)
	}
	s := NewService(context.Background(), yt, t.TempDir(), nil)
	s.Gate = ytgate.New(nil)
	s.Gate.Cookies = jar
	if _, err := s.Get(context.Background(), "abcdefghijk", 100); err != nil || s.Gate.Check() != nil {
		t.Errorf("Get = %v, Check = %v; want the file and no pause", err, s.Gate.Check())
	}
}
