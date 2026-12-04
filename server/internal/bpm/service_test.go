package bpm

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func writeWAV(t *testing.T, path string, x []float32) {
	t.Helper()
	data := make([]byte, 44+2*len(x))
	copy(data[0:], "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(36+2*len(x)))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1) // PCM
	binary.LittleEndian.PutUint16(data[22:], 1) // mono
	binary.LittleEndian.PutUint32(data[24:], SampleRate)
	binary.LittleEndian.PutUint32(data[28:], SampleRate*2)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(2*len(x)))
	for i, v := range x {
		s := int16(math.Max(-1, math.Min(1, float64(v))) * 32767)
		binary.LittleEndian.PutUint16(data[44+2*i:], uint16(s))
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestServiceDetectsViaFFmpeg(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	wav := filepath.Join(t.TempDir(), "click.wav")
	writeWAV(t, wav, clickTrack(124, 80))

	var urlCalls atomic.Int32
	svc := NewService(context.Background(), ff, func(ctx context.Context, id string) (io.ReadCloser, error) {
		urlCalls.Add(1)
		return os.Open(wav)
	}, 2, nil)

	got := make(chan float64, 3)
	var wg sync.WaitGroup
	for range 3 { // concurrent requests for one video share one analysis
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.Request("vid", 80, func(b float64) { got <- b })
		}()
	}
	wg.Wait()
	for range 3 {
		select {
		case b := <-got:
			if math.Abs(b-124) > 1.5 {
				t.Fatalf("bpm=%v want ~124", b)
			}
		case <-time.After(30 * time.Second):
			t.Fatal("timeout")
		}
	}
	if n := urlCalls.Load(); n != 1 {
		t.Errorf("audio url resolved %d times, want 1", n)
	}

	// cached afterwards
	svc.Request("vid", 80, func(b float64) { got <- b })
	if b := <-got; math.Abs(b-124) > 1.5 {
		t.Fatalf("cached bpm=%v", b)
	}
	if n := urlCalls.Load(); n != 1 {
		t.Errorf("cache miss: audio url resolved %d times", n)
	}
}

func TestServiceFailureReportsZero(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	svc := NewService(context.Background(), ff, func(ctx context.Context, id string) (io.ReadCloser, error) {
		return nil, errors.New("403 Forbidden")
	}, 1, nil)
	got := make(chan float64, 1)
	svc.Request("bad", 0, func(b float64) { got <- b })
	select {
	case b := <-got:
		if b != 0 {
			t.Errorf("bpm=%v want 0", b)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("timeout")
	}
}
