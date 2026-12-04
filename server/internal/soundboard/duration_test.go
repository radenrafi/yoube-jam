package soundboard

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// cbrFrames builds n MPEG1 Layer III 128 kbps 44.1 kHz frames (417 bytes, no padding).
func cbrFrames(n int) []byte {
	var b bytes.Buffer
	for i := 0; i < n; i++ {
		f := make([]byte, 417)
		copy(f, []byte{0xff, 0xfb, 0x90, 0x00})
		b.Write(f)
	}
	return b.Bytes()
}

func TestMp3Duration(t *testing.T) {
	data := cbrFrames(100) // 100 * 1152 / 44100 = 2.612 s
	d, err := mp3DurationBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	if want := 100 * 1152.0 / 44100; math.Abs(d.Seconds()-want) > 0.01 {
		t.Fatalf("got %v want %.3fs", d, want)
	}

	// ID3v2 header (size 20) in front must be skipped
	id3 := append([]byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, 20}, make([]byte, 20)...)
	d2, err := mp3DurationBytes(append(id3, data...))
	if err != nil || d2 != d {
		t.Fatalf("with id3: %v %v, want %v", d2, err, d)
	}

	if _, err := mp3DurationBytes([]byte("not an mp3 at all")); err == nil {
		t.Fatal("want error for junk")
	}
}

func TestStopAll(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep")
	}
	p := &Player{bin: sleep, sem: make(chan struct{}, maxPlaying), log: slog.New(slog.NewTextHandler(io.Discard, nil)), active: map[*exec.Cmd]context.CancelFunc{}}
	if err := p.Play(context.Background(), "30"); err != nil {
		t.Fatal(err)
	}
	if n := p.StopAll(); n != 1 {
		t.Fatalf("stopped %d, want 1", n)
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(p.sem) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("process not killed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// a press that took its epoch before the stop must not start
	if err := p.PlayAt(context.Background(), "30", 0); err != nil || len(p.sem) != 0 {
		t.Fatalf("stale press started: err=%v", err)
	}
}

func TestListFillsDurations(t *testing.T) {
	dir := t.TempDir()
	c := New(dir)
	if err := os.WriteFile(filepath.Join(dir, "a.mp3"), cbrFrames(50), 0o644); err != nil {
		t.Fatal(err)
	}
	c.measure("/media/sounds/a.mp3")
	got := c.withDurations(context.Background(), []Sound{{Title: "a", Path: "/media/sounds/a.mp3"}})
	if got[0].Duration < 1.2 || got[0].Duration > 1.4 {
		t.Fatalf("duration %v", got[0].Duration)
	}
}
