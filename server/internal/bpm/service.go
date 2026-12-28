package bpm

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"youbejam/internal/ytgate"
)

const (
	// Long enough to span intros, breakdowns and drops: on 75 s several dance
	// tracks had too few kick-driven windows to reach a confident vote.
	analyzeSeconds = 150
	analyzeTimeout = 90 * time.Second
	sourceTimeout  = 4 * time.Minute // the source may still be downloading the song
	retryFailedAt  = 10 * time.Minute
)

// Source opens the audio of a video as a byte stream (any container ffmpeg can
// read from a pipe). The caller closes it.
type Source func(ctx context.Context, videoID string) (io.ReadCloser, error)

// Grid is a track's beat grid: beats fall at Phase + k*60/BPM seconds from the
// start of the track. BPM is rounded for display; Exact is what the grid is
// built on, because a rounding error of 0.05 BPM drifts 50 ms in two minutes.
type Grid struct {
	BPM   float64 // 0 = unknown
	Exact float64
	Phase float64 // s, in [0, 60/Exact)
}

// Service detects tempos in the background, with a small worker pool, a
// per-video cache and de-duplication of concurrent requests.
type Service struct {
	ctx    context.Context
	ffmpeg string
	src    Source
	log    *slog.Logger
	sem    chan struct{}

	mu      sync.Mutex
	cache   map[string]entry
	waiters map[string][]func(Grid)
}

type entry struct {
	grid Grid // BPM 0 = detection failed or not confident
	at   time.Time
}

func NewService(ctx context.Context, ffmpegPath string, src Source, workers int, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		ctx:     ctx,
		ffmpeg:  ffmpegPath,
		src:     src,
		log:     log.With("component", "bpm"),
		sem:     make(chan struct{}, max(1, workers)),
		cache:   map[string]entry{},
		waiters: map[string][]func(Grid){},
	}
}

// Request reports the tempo of videoID through cb (0 = unknown). cb always
// runs on its own goroutine, so it may block or post to another loop.
// duration is the track length in seconds, 0 if unknown; it only picks which
// slice of the audio is analysed.
func (s *Service) Request(videoID string, duration float64, cb func(float64)) {
	s.RequestGrid(videoID, duration, func(g Grid) { cb(g.BPM) })
}

// RequestGrid is Request with the whole beat grid (zero Grid = unknown).
func (s *Service) RequestGrid(videoID string, duration float64, cb func(Grid)) {
	s.mu.Lock()
	if e, ok := s.cache[videoID]; ok && (e.grid.BPM > 0 || time.Since(e.at) < retryFailedAt) {
		s.mu.Unlock()
		go cb(e.grid)
		return
	}
	if w, running := s.waiters[videoID]; running {
		s.waiters[videoID] = append(w, cb)
		s.mu.Unlock()
		return
	}
	s.waiters[videoID] = []func(Grid){cb}
	s.mu.Unlock()
	go s.work(videoID, duration)
}

func (s *Service) work(videoID string, duration float64) {
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-s.ctx.Done():
		s.finish(videoID, Grid{}, false)
		return
	}
	g, err := s.detect(videoID, duration)
	if err != nil {
		s.log.Log(s.ctx, ytgate.Level(err), "bpm detect failed", "video", videoID, "err", err)
	} else if g.BPM > 0 {
		s.log.Info("bpm detected", "video", videoID, "bpm", g.BPM, "phase", math.Round(g.Phase*1000)/1000)
	}
	s.finish(videoID, g, s.ctx.Err() == nil && !errors.Is(err, ytgate.ErrBlocked))
}

func (s *Service) finish(videoID string, g Grid, cache bool) {
	s.mu.Lock()
	if cache {
		s.cache[videoID] = entry{grid: g, at: time.Now()}
	}
	cbs := s.waiters[videoID]
	delete(s.waiters, videoID)
	s.mu.Unlock()
	for _, cb := range cbs {
		go cb(g)
	}
}

func (s *Service) detect(videoID string, duration float64) (Grid, error) {
	sctx, scancel := context.WithTimeout(s.ctx, sourceTimeout)
	defer scancel()
	rc, err := s.src(sctx, videoID)
	if err != nil {
		return Grid{}, fmt.Errorf("audio: %w", err)
	}
	defer rc.Close()
	ctx, cancel := context.WithTimeout(s.ctx, analyzeTimeout)
	defer cancel()
	start := startFor(duration)
	x, err := decode(ctx, s.ffmpeg, rc, start)
	if err != nil {
		return Grid{}, err
	}
	g, b, conf := analyze(x, start)
	if g.BPM == 0 {
		s.log.Info("bpm not confident", "video", videoID, "bpm", math.Round(b*10)/10, "conf", math.Round(conf*1000)/1000)
	}
	return g, nil
}

// startFor is where the analysed slice begins: the first bars are skipped
// when the track is long enough to afford it.
func startFor(duration float64) float64 {
	switch {
	case duration >= 180:
		return 20
	case duration >= 100:
		return 10
	}
	return 0
}

// analyze is the part of detect after decoding, shared with the evaluation
// (eval_test.go): x is the slice that began start seconds into the track.
// The Grid is zero when the tempo is not confident; bpm and conf are the
// estimate either way.
func analyze(x []float32, start float64) (g Grid, bpm, conf float64) {
	b, conf := Estimate(x)
	if conf < MinConfidence {
		return Grid{}, b, conf
	}
	// the analysed slice began `start` seconds into the track
	period := 60 / b
	phase := math.Mod(start+Phase(x, b), period)
	return Grid{BPM: math.Round(b*10) / 10, Exact: b, Phase: phase}, b, conf
}

// decode returns mono float samples at SampleRate from the audio in src. It
// closes src as soon as enough has been read, which stops the download.
func decode(ctx context.Context, ffmpeg string, src io.ReadCloser, start float64) ([]float32, error) {
	args := []string{"-v", "error", "-nostdin"}
	if start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(start, 'f', 1, 64))
	}
	args = append(args, "-t", strconv.Itoa(analyzeSeconds), "-i", "pipe:0",
		"-vn", "-ac", "1", "-ar", strconv.Itoa(SampleRate), "-f", "f32le", "pipe:1")
	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdin = src
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	limit := int64(analyzeSeconds+5) * SampleRate * 4
	raw, rerr := io.ReadAll(io.LimitReader(out, limit))
	if rerr != nil {
		_ = cmd.Process.Kill()
	}
	_ = src.Close() // unblocks ffmpeg's stdin copy
	werr := cmd.Wait()
	if len(raw) < 4*SampleRate {
		msg := stderr.String()
		if msg == "" && werr != nil {
			msg = werr.Error()
		}
		if msg == "" {
			msg = "no audio decoded"
		}
		return nil, fmt.Errorf("ffmpeg: %s", msg)
	}
	x := make([]float32, len(raw)/4)
	for i := range x {
		x[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return x, nil
}
