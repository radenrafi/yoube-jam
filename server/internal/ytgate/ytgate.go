// Package ytgate stops every request to YouTube for a while once YouTube
// starts refusing this host's address ("Sign in to confirm you're not a bot",
// HTTP 429). The refusal is per IP address, not per song, so asking for the
// next song only prolongs it. With the cookies of a YouTube account (optional)
// a refused request is first repeated as that account.
package ytgate

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	firstPause = 5 * time.Minute
	maxPause   = 30 * time.Minute
	// loginFor is how long requests carry the cookies after a refusal. Then
	// they go out as a guest again: YouTube may ban an account used with
	// yt-dlp, so it is only used while it is needed.
	loginFor = 30 * time.Minute
)

// ErrBlocked is what a request gets instead of being sent during the pause.
var ErrBlocked = errors.New("YouTube sedang membatasi internet host, coba lagi beberapa menit lagi")

// signs are the parts of a yt-dlp error that mean the address is refused.
// "Sign in to confirm your age" must not match: that is about one video.
var signs = []string{"not a bot", "http error 429", "too many requests", "rate-limited"}

// Gate is shared by everything that talks to YouTube. A nil Gate never blocks.
type Gate struct {
	Cookies string // Netscape cookies file, set before first use; "" = always a guest
	// JSRuntime goes with the cookies: YouTube gives an account's client no
	// audio formats at all without one. Unlike a guest's, its stream URLs do
	// download (December 2026).
	JSRuntime string

	log *slog.Logger

	mu    sync.Mutex
	login time.Time // requests carry the cookies until then
	until time.Time
	pause time.Duration // length of the last pause, 0 = none since a success
}

func New(log *slog.Logger) *Gate {
	if log == nil {
		log = slog.Default()
	}
	return &Gate{log: log.With("component", "ytgate")}
}

// Until is when requests may go out again, zero when they may now.
func (g *Gate) Until() time.Time {
	if g == nil {
		return time.Time{}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !time.Now().Before(g.until) {
		return time.Time{}
	}
	return g.until
}

// Check returns ErrBlocked during a pause. Call it before each request.
func (g *Gate) Check() error {
	if !g.Until().IsZero() {
		return ErrBlocked
	}
	return nil
}

// Do runs one yt-dlp request through the gate. run gets the extra arguments to
// pass to yt-dlp and is called a second time, with the cookies, when YouTube
// refuses the guest. Every request to YouTube goes through here.
func (g *Gate) Do(run func(extra []string) error) error {
	if g == nil {
		return run(nil)
	}
	if err := g.Check(); err != nil {
		return err
	}
	if !g.loggedIn() {
		err := run(nil)
		if err == nil || !refused(err.Error()) || g.Cookies == "" {
			return g.Report(err)
		}
		if g.Check() != nil {
			return ErrBlocked // the cookies were refused meanwhile
		}
		g.logIn()
	}
	jar, err := copyJar(g.Cookies)
	if err != nil {
		g.log.Warn("cookies file unusable", "err", err)
		return g.refuse(err)
	}
	defer os.Remove(jar)
	extra := []string{"--cookies", jar}
	if g.JSRuntime != "" {
		extra = append(extra, "--js-runtimes", g.JSRuntime)
	}
	err = run(extra)
	// An account can be offered other formats than a guest. That fails every
	// song alike, so it must not count as this song's fault.
	if err != nil && (refused(err.Error()) || strings.Contains(err.Error(), "Requested format is not available")) {
		return g.refuse(err)
	}
	return err
}

func (g *Gate) loggedIn() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return time.Now().Before(g.login)
}

func (g *Gate) logIn() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if time.Now().Before(g.login) {
		return
	}
	g.login = time.Now().Add(loginFor)
	g.log.Warn("YouTube refuses this address, using the cookies", "for", loginFor)
}

// copyJar gives one yt-dlp run its own copy of the cookies: yt-dlp writes the
// file back when it ends, which would change the original and let runs at the
// same time overwrite each other. The caller removes it.
func copyJar(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "youbejam-cookies-*") // mode 0600
	if err != nil {
		return "", err
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// CheckCookies reports why path can not be used as a cookies file.
func CheckCookies(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan()
	switch strings.TrimSpace(sc.Text()) {
	case "# Netscape HTTP Cookie File", "# HTTP Cookie File":
		return nil
	}
	return fmt.Errorf("%s bukan file cookies format Netscape (baris pertama harus \"# Netscape HTTP Cookie File\")", path)
}

// Report looks at the error of a request. A refused address starts a pause,
// twice as long as the last one when no download worked in between, and turns
// into ErrBlocked; any other error comes back unchanged.
func (g *Gate) Report(err error) error {
	if g == nil || err == nil || !refused(err.Error()) {
		return err
	}
	return g.refuse(err)
}

// refuse starts the pause.
func (g *Gate) refuse(err error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	g.login = time.Time{} // ask as a guest first after the pause
	if now.Before(g.until) {
		return ErrBlocked // sent before the pause began: one refusal, one pause
	}
	g.pause = min(max(g.pause*2, firstPause), maxPause)
	g.until = now.Add(g.pause)
	g.log.Warn("YouTube refuses this address, pausing all requests", "pause", g.pause, "err", err)
	return ErrBlocked
}

// Worked tells the gate that a download succeeded, so the next pause is short
// again. Searches do not count: they can work while songs are refused.
func (g *Gate) Worked() {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.pause = 0
	g.mu.Unlock()
}

// Level is how loud to log a failed request: the gate has already said that
// YouTube is refusing the host, so each song need not repeat it.
func Level(err error) slog.Level {
	if errors.Is(err, ErrBlocked) {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

func refused(msg string) bool {
	msg = strings.ToLower(msg)
	for _, s := range signs {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}
