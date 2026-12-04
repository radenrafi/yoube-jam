// Package audio controls OS volume (PipeWire via wpctl) and EasyEffects presets.
package audio

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Volume struct {
	Sink string // wpctl target, e.g. @DEFAULT_AUDIO_SINK@
}

func NewVolume(sink string) *Volume {
	if sink == "" {
		sink = "@DEFAULT_AUDIO_SINK@"
	}
	return &Volume{Sink: sink}
}

var volRe = regexp.MustCompile(`Volume:\s*([0-9.]+)(\s*\[MUTED\])?`)

func wpctl(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "wpctl", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("wpctl %s: %v: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// Get returns level 0-100 and mute state.
func (v *Volume) Get(ctx context.Context) (int, bool, error) {
	out, err := wpctl(ctx, "get-volume", v.Sink)
	if err != nil {
		return 0, false, err
	}
	m := volRe.FindStringSubmatch(out)
	if m == nil {
		return 0, false, errors.New("unexpected wpctl output: " + out)
	}
	f, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false, err
	}
	return int(math.Round(f * 100)), m[2] != "", nil
}

func (v *Volume) Set(ctx context.Context, level int) error {
	level = max(0, min(100, level))
	_, err := wpctl(ctx, "set-volume", "-l", "1.0", v.Sink, fmt.Sprintf("%.2f", float64(level)/100))
	return err
}

func (v *Volume) SetMute(ctx context.Context, muted bool) error {
	arg := "0"
	if muted {
		arg = "1"
	}
	_, err := wpctl(ctx, "set-mute", v.Sink, arg)
	return err
}

// Latest runs fn on the most recent value, dropping intermediate ones.
// Useful for slider-driven updates.
type Latest[T any] struct {
	ch chan T
}

func NewLatest[T any](ctx context.Context, debounce time.Duration, fn func(T)) *Latest[T] {
	l := &Latest[T]{ch: make(chan T, 1)}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case v := <-l.ch:
				if debounce > 0 {
					t := time.NewTimer(debounce)
				wait:
					for {
						select {
						case v = <-l.ch:
							t.Reset(debounce)
						case <-t.C:
							break wait
						case <-ctx.Done():
							return
						}
					}
				}
				fn(v)
			}
		}
	}()
	return l
}

func (l *Latest[T]) Set(v T) {
	for {
		select {
		case l.ch <- v:
			return
		default:
			select {
			case <-l.ch:
			default:
			}
		}
	}
}
