// Package audiofile keeps the audio of the playing and the next song as plain
// files, so a guest can listen on its own device whatever YouTube does: some
// videos refuse to be embedded, and a device may not reach YouTube at all. The
// host downloads the track once with yt-dlp and serves it over HTTP (with
// Range, so the client can seek).
package audiofile

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"youbejam/internal/ytgate"
)

const (
	// MaxDuration is the longest track fetched (seconds).
	MaxDuration = 2 * 60 * 60

	keepFiles  = 30 // newest files kept on disk
	timeout    = 4 * time.Minute
	retryAfter = 30 * time.Second
	tmpPrefix  = "dl-"
	// attempts is how often one download is tried. YouTube answers a share
	// of its stream URLs with HTTP 403 past their first bytes (about one in
	// four, at random, December 2026); each yt-dlp run gets a fresh URL.
	attempts = 3
)

var (
	// ids become file names, so nothing but YouTube ids gets through
	idRe = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

	// ErrUnavailable means this track has no audio file.
	ErrUnavailable = errors.New("audio is unavailable")
)

// Service downloads tracks in the background and shares one download between
// concurrent callers.
type Service struct {
	Gate *ytgate.Gate // set before first use; nil = never paused

	ctx context.Context
	yt  string // yt-dlp
	dir string
	log *slog.Logger
	sem chan struct{}

	mu     sync.Mutex
	calls  map[string]*call
	failed map[string]time.Time
}

type call struct {
	done chan struct{}
	path string
	err  error
}

// NewService stores files under dir. ytdlpPath is the yt-dlp binary.
func NewService(ctx context.Context, ytdlpPath, dir string, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	s := &Service{
		ctx:    ctx,
		yt:     ytdlpPath,
		dir:    dir,
		log:    log.With("component", "audiofile"),
		sem:    make(chan struct{}, 2), // the playing song and the next one
		calls:  map[string]*call{},
		failed: map[string]time.Time{},
	}
	s.sweepTemp()
	return s
}

// Get returns the path of the track's audio file, downloading it first when
// needed. duration is the track length in seconds. Cancelling ctx stops the
// wait, not the download.
func (s *Service) Get(ctx context.Context, videoID string, duration float64) (string, error) {
	if !idRe.MatchString(videoID) || duration > MaxDuration {
		return "", ErrUnavailable
	}
	s.mu.Lock()
	c, running := s.calls[videoID]
	if !running {
		if p := s.find(videoID); p != "" {
			s.mu.Unlock()
			now := time.Now()
			_ = os.Chtimes(p, now, now) // recently used files outlive the sweep
			return p, nil
		}
		if err := s.Gate.Check(); err != nil {
			s.mu.Unlock()
			return "", err
		}
		if time.Since(s.failed[videoID]) < retryAfter {
			s.mu.Unlock()
			return "", ErrUnavailable
		}
		c = &call{done: make(chan struct{})}
		s.calls[videoID] = c
		go s.work(videoID, c)
	}
	s.mu.Unlock()
	select {
	case <-c.done:
		return c.path, c.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Open is Get as a stream, for the services that analyse the track (bpm,
// waveform, spectrum): they all read the one download. It fits their Source;
// they keep to MaxDuration themselves.
func (s *Service) Open(ctx context.Context, videoID string) (io.ReadCloser, error) {
	p, err := s.Get(ctx, videoID, 0)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

// Prefetch starts the download without waiting for it.
func (s *Service) Prefetch(videoID string, duration float64) {
	go func() {
		ctx, cancel := context.WithTimeout(s.ctx, timeout)
		defer cancel()
		_, _ = s.Get(ctx, videoID, duration)
	}()
}

func (s *Service) work(videoID string, c *call) {
	defer func() {
		s.mu.Lock()
		delete(s.calls, videoID)
		// a pause is not the song's fault: ask again as soon as it is over
		if c.err != nil && s.ctx.Err() == nil && !errors.Is(c.err, ytgate.ErrBlocked) {
			s.failed[videoID] = time.Now()
		}
		s.mu.Unlock()
		close(c.done)
	}()
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-s.ctx.Done():
		c.err = s.ctx.Err()
		return
	}
	c.path, c.err = s.download(videoID)
	if c.err != nil {
		s.log.Log(s.ctx, ytgate.Level(c.err), "audio download failed", "video", videoID, "err", c.err)
		return
	}
	s.sweep()
}

// download fetches the audio, trying again with a fresh URL when YouTube
// refuses the stream (HTTP 403).
func (s *Service) download(videoID string) (string, error) {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(s.ctx, timeout)
	defer cancel()
	for try := 1; ; try++ {
		var path string
		err := s.Gate.Do(func(extra []string) (err error) {
			path, err = s.fetch(ctx, videoID, extra)
			return err
		})
		if err == nil {
			s.Gate.Worked()
		}
		if err == nil || try == attempts || ctx.Err() != nil || !strings.Contains(err.Error(), "403") {
			return path, err
		}
		s.log.Info("audio download refused, trying again", "video", videoID, "try", try, "err", err)
	}
}

// fetch runs yt-dlp once into a temporary name, then renames the file, so a
// half-written file is never served. extra are the gate's arguments.
func (s *Service) fetch(ctx context.Context, videoID string, extra []string) (string, error) {
	// m4a (AAC) plays in every browser. No JS runtime: it gives a guest
	// HTTP 403 on the stream URLs, like playback (with cookies the gate adds one).
	args := append([]string{"--no-warnings", "--ignore-config", "--no-playlist", "--quiet",
		"-f", "ba[ext=m4a]/ba", "-o", filepath.Join(s.dir, tmpPrefix+videoID+".%(ext)s")}, extra...)
	cmd := exec.CommandContext(ctx, s.yt, append(args, "https://www.youtube.com/watch?v="+videoID)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if i := strings.LastIndex(msg, "ERROR:"); i >= 0 {
			msg = strings.TrimSpace(msg[i+6:])
		}
		if msg == "" {
			msg = err.Error()
		}
		s.removeTemp(videoID)
		return "", errors.New(msg)
	}
	matches, _ := filepath.Glob(filepath.Join(s.dir, tmpPrefix+videoID+".*"))
	for _, m := range matches {
		ext := filepath.Ext(m)
		if ext == ".part" || ext == ".ytdl" || ext == ".temp" {
			continue
		}
		final := filepath.Join(s.dir, videoID+ext)
		if err := os.Rename(m, final); err != nil {
			return "", err
		}
		s.removeTemp(videoID)
		return final, nil
	}
	s.removeTemp(videoID)
	return "", errors.New("yt-dlp wrote no audio file")
}

// Find returns the finished file of a track, "" when there is none yet. It
// never downloads and never blocks.
func (s *Service) Find(videoID string) string {
	if !idRe.MatchString(videoID) {
		return ""
	}
	return s.find(videoID)
}

// find returns the finished file of a track, "" when there is none.
func (s *Service) find(videoID string) string {
	matches, _ := filepath.Glob(filepath.Join(s.dir, videoID+".*"))
	for _, m := range matches {
		if fi, err := os.Stat(m); err == nil && fi.Mode().IsRegular() && fi.Size() > 0 {
			return m
		}
	}
	return ""
}

func (s *Service) removeTemp(videoID string) {
	matches, _ := filepath.Glob(filepath.Join(s.dir, tmpPrefix+videoID+".*"))
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

// sweepTemp drops downloads a crash left half done.
func (s *Service) sweepTemp() {
	matches, _ := filepath.Glob(filepath.Join(s.dir, tmpPrefix+"*"))
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

// sweep keeps the newest keepFiles files.
func (s *Service) sweep() {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	type f struct {
		path string
		at   time.Time
	}
	var files []f
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), tmpPrefix) {
			continue
		}
		if fi, err := e.Info(); err == nil {
			files = append(files, f{filepath.Join(s.dir, e.Name()), fi.ModTime()})
		}
	}
	if len(files) <= keepFiles {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].at.After(files[j].at) })
	for _, old := range files[keepFiles:] {
		_ = os.Remove(old.path)
	}
}
