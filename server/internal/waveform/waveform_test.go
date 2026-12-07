package waveform

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os/exec"
	"testing"
)

// wav builds a mono 8 kHz s16 file: loud for the first half, quiet after.
func wav(seconds int) []byte {
	n := seconds * sampleRate
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	le(uint32(36 + n*2))
	b.WriteString("WAVEfmt ")
	le(uint32(16))
	le(uint16(1))
	le(uint16(1))
	le(uint32(sampleRate))
	le(uint32(sampleRate * 2))
	le(uint16(2))
	le(uint16(16))
	b.WriteString("data")
	le(uint32(n * 2))
	for i := range n {
		amp := int16(20000)
		if i >= n/2 {
			amp = 4000
		}
		if i%2 == 1 {
			amp = -amp
		}
		le(amp)
	}
	return b.Bytes()
}

func TestShape(t *testing.T) {
	got := shape([]float64{1, 1, 0.01, 0.01}, 4)
	if got[0] != 100 || got[1] != 100 || got[2] >= 10 || got[2] <= 0 {
		t.Fatalf("shape = %v", got)
	}
	if s := shape([]float64{0, 0}, 4); s[0] != 0 || len(s) != 4 {
		t.Fatalf("silence = %v", s)
	}
	if s := shape(nil, 3); len(s) != 3 {
		t.Fatalf("empty = %v", s)
	}
}

func TestGet(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	calls := 0
	src := func(context.Context, string) (io.ReadCloser, error) {
		calls++
		return io.NopCloser(bytes.NewReader(wav(20))), nil
	}
	dir := t.TempDir()
	s := NewService(context.Background(), ff, src, dir, nil)
	p, err := s.Get(context.Background(), "abcdefghijk", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != Bins || p[10] != 100 || p[Bins-10] > 20 {
		t.Fatalf("levels: len %d, start %d, end %d", len(p), p[10], p[Bins-10])
	}
	// a new service reads the file instead of downloading again
	s = NewService(context.Background(), ff, src, dir, nil)
	if _, err := s.Get(context.Background(), "abcdefghijk", 20); err != nil || calls != 1 {
		t.Fatalf("cache: err %v, calls %d", err, calls)
	}
	// audio much shorter than the track is a broken download, not a waveform
	if _, err := s.Get(context.Background(), "lmnopqrstuv", 200); err == nil {
		t.Fatal("truncated audio accepted")
	}
}

func TestGetRejects(t *testing.T) {
	s := NewService(context.Background(), "ffmpeg", nil, t.TempDir(), nil)
	for _, c := range []struct {
		id  string
		dur float64
	}{{"../etc/pass", 10}, {"abcdefghijk", 0}, {"abcdefghijk", MaxDuration + 1}} {
		if _, err := s.Get(context.Background(), c.id, c.dur); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%q %v: %v", c.id, c.dur, err)
		}
	}
}
