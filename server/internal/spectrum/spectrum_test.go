package spectrum

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os/exec"
	"testing"

	"youbejam/internal/viz"
)

// pcm builds mono s16le at the analysis rate: a 100 Hz tone for the first half
// second of each second, then a 4 kHz tone, so every second has a bass half and
// a treble half. Silent for the first `quiet` seconds.
func pcm(seconds, quiet int) []byte {
	var b bytes.Buffer
	for i := 0; i < seconds*viz.SpectrumRate; i++ {
		sec := float64(i) / viz.SpectrumRate
		var v float64
		if int(sec) >= quiet {
			hz := 100.0
			if sec-math.Floor(sec) >= 0.5 {
				hz = 4000
			}
			v = 0.6 * math.Sin(2*math.Pi*hz*sec)
		}
		_ = binary.Write(&b, binary.LittleEndian, int16(v*32767))
	}
	return b.Bytes()
}

func wav(seconds int) []byte {
	raw := pcm(seconds, 0)
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	le(uint32(36 + len(raw)))
	b.WriteString("WAVEfmt ")
	le(uint32(16))
	le(uint16(1))
	le(uint16(1))
	le(uint32(viz.SpectrumRate))
	le(uint32(viz.SpectrumRate * 2))
	le(uint16(2))
	le(uint16(16))
	b.WriteString("data")
	le(uint32(len(raw)))
	b.Write(raw)
	return b.Bytes()
}

func loudestBar(data []byte, frame int) int {
	row := data[headerLen+frame*Bars : headerLen+(frame+1)*Bars]
	best := 0
	for i, v := range row {
		if v > row[best] {
			best = i
		}
	}
	return best
}

func TestMeasureFrameCountAndCentring(t *testing.T) {
	db, err := Measure(bytes.NewReader(pcm(4, 0)))
	if err != nil {
		t.Fatal(err)
	}
	frames := len(db) / Bars
	// one frame per 1/FPS second; the last half window has no centre
	if frames < 4*FPS-2 || frames > 4*FPS+1 {
		t.Fatalf("%d frames for 4 s", frames)
	}
	data := Encode(db)
	if !valid(data) {
		t.Fatal("encoded data does not validate")
	}
	// the tone switches at 0.5 s = frame 25: frames either side must differ at
	// once, with no frame that is a blend of both
	bass, treble := loudestBar(data, 24), loudestBar(data, 26)
	if treble <= bass+10 {
		t.Fatalf("bars: bass %d, treble %d", bass, treble)
	}
	if got := loudestBar(data, 24+FPS); got != bass {
		t.Fatalf("a second later the bass sits in bar %d, was %d", got, bass)
	}
}

func TestEncodeScalesToTheTrack(t *testing.T) {
	// the same music at a tenth of the volume reads the same
	loud, _ := Measure(bytes.NewReader(pcm(3, 0)))
	quiet := pcm(3, 0)
	for i := 0; i+1 < len(quiet); i += 2 {
		s := int16(binary.LittleEndian.Uint16(quiet[i:])) / 10
		binary.LittleEndian.PutUint16(quiet[i:], uint16(s))
	}
	soft, _ := Measure(bytes.NewReader(quiet))
	a, b := Encode(loud), Encode(soft)
	var diff int
	for i := headerLen; i < len(a); i++ {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		diff = max(diff, d)
	}
	if diff > 8 {
		t.Fatalf("a quiet copy differs by %d/255", diff)
	}
	// the loudest bar of a frame is full
	if v := a[headerLen+10*Bars+loudestBar(a, 10)]; v < 240 {
		t.Fatalf("loudest bar reads %d, want a full bar", v)
	}
}

func TestEncodeSilence(t *testing.T) {
	db, _ := Measure(bytes.NewReader(pcm(2, 99)))
	data := Encode(db)
	for _, v := range data[headerLen:] {
		if v != 0 {
			t.Fatalf("silence has a bar at %d", v)
		}
	}
	if !valid(data) || len(Encode(nil)) != headerLen {
		t.Fatal("silent or empty data is malformed")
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
		return io.NopCloser(bytes.NewReader(wav(6))), nil
	}
	dir := t.TempDir()
	s := NewService(context.Background(), ff, src, dir, nil)
	d, err := s.Get(context.Background(), "abcdefghijk", 6)
	if err != nil {
		t.Fatal(err)
	}
	if !valid(d) || binary.LittleEndian.Uint32(d[4:]) < 6*FPS-2 {
		t.Fatalf("bad data: %d bytes", len(d))
	}
	// a new service reads the file instead of downloading again
	s = NewService(context.Background(), ff, src, dir, nil)
	if _, err := s.Get(context.Background(), "abcdefghijk", 6); err != nil || calls != 1 {
		t.Fatalf("cache: err %v, calls %d", err, calls)
	}
	// audio much shorter than the track is a broken download, not a spectrum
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
