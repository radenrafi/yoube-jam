package viz

import (
	"context"
	"encoding/binary"
	"io"
	"log/slog"
	"math"
	"os/exec"
	"time"
)

const (
	checkEvery = 500 * time.Millisecond
	retryAfter = 5 * time.Second
)

// Service captures the host's audio output with pw-record while it is wanted
// and reports band levels (0..100 per band) at FrameRate.
type Service struct {
	bin    string
	wanted func() bool
	emit   func(levels []int)
	log    *slog.Logger
}

// New returns a service. wanted is polled twice a second: capture runs only
// while it returns true (something is playing and someone is watching).
// emit is called from the capture goroutine and must not block.
func New(pwRecord string, wanted func() bool, emit func(levels []int), log *slog.Logger) *Service {
	return &Service{bin: pwRecord, wanted: wanted, emit: emit, log: log.With("component", "viz")}
}

// Run blocks until ctx is done.
func (s *Service) Run(ctx context.Context) {
	t := time.NewTicker(checkEvery)
	defer t.Stop()

	var (
		stop     context.CancelFunc
		done     chan struct{}
		retryAt  time.Time
		failures int
	)
	running := func() bool {
		if done == nil {
			return false
		}
		select {
		case <-done:
			done, stop = nil, nil
			return false
		default:
			return true
		}
	}
	defer func() {
		if stop != nil {
			stop()
			<-done
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		want := s.wanted()
		switch {
		case want && !running() && time.Now().After(retryAt):
			cctx, cancel := context.WithCancel(ctx)
			stop, done = cancel, make(chan struct{})
			go func(d chan struct{}) {
				defer close(d)
				started := time.Now()
				err := s.capture(cctx)
				if err != nil && cctx.Err() == nil {
					failures++
					if failures == 1 {
						s.log.Warn("capture stopped, retrying", "err", err)
					}
					if time.Since(started) < retryAfter {
						retryAt = time.Now().Add(retryAfter)
					}
				} else {
					failures = 0
				}
			}(done)
		case !want && running():
			stop()
			<-done
			done, stop = nil, nil
		}
	}
}

// capture runs pw-record until ctx is cancelled or the process dies.
func (s *Service) capture(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, s.bin,
		"-P", "stream.capture.sink=true", // monitor of the default sink
		"--rate", "22050", "--channels", "1", "--format", "s16",
		"--container", "raw", "-")
	cmd.WaitDelay = time.Second
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() { _ = cmd.Wait() }()

	an := NewAnalyzer()
	raw := make([]byte, Hop*2)
	samples := make([]float64, Hop)
	levels := make([]int, Bands)
	last := make([]int, Bands)
	silent := 0
	for {
		if _, err := io.ReadFull(out, raw); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		for i := range samples {
			samples[i] = float64(int16(binary.LittleEndian.Uint16(raw[i*2:]))) / 32768
		}
		an.Push(samples)
		lv := an.Levels()
		quiet := true
		for i, v := range lv {
			levels[i] = int(math.Round(v * 100))
			if levels[i] != 0 {
				quiet = false
			}
		}
		// Once everything has decayed to zero, say so once and go quiet
		// instead of sending 30 identical frames a second.
		if quiet {
			silent++
			if silent > 1 {
				continue
			}
		} else {
			silent = 0
		}
		same := true
		for i := range levels {
			if levels[i] != last[i] {
				same = false
				break
			}
		}
		if same {
			continue
		}
		copy(last, levels)
		s.emit(levels)
	}
}
