package bpm

import (
	"math"
	"math/rand"
	"testing"
)

// clickTrack renders a beat at the given tempo: a decaying noise burst on
// every beat plus a quieter off-beat, over a low noise floor.
func clickTrack(bpm float64, seconds int) []float32 {
	rng := rand.New(rand.NewSource(1))
	x := make([]float32, seconds*SampleRate)
	for i := range x {
		x[i] = float32(rng.NormFloat64() * 0.01)
	}
	period := 60 / bpm * SampleRate
	burst := func(at float64, amp float64) {
		for j := 0; j < 1500; j++ {
			i := int(at) + j
			if i >= len(x) {
				return
			}
			x[i] += float32(amp * math.Exp(-float64(j)/300) * rng.NormFloat64())
		}
	}
	for b := 0.0; b*period < float64(len(x)); b++ {
		burst(b*period, 0.6)
		burst(b*period+period/2, 0.2)
	}
	return x
}

func TestEstimateClickTrack(t *testing.T) {
	for _, want := range []float64{100, 120, 128, 140} {
		got, conf := Estimate(clickTrack(want, 60))
		if math.Abs(got-want) > 0.3 {
			t.Errorf("bpm %v: got %.1f (conf %.2f)", want, got, conf)
		}
		if conf < MinConfidence {
			t.Errorf("bpm %v: confidence %.2f below %.2f", want, conf, MinConfidence)
		}
	}
}

func TestEstimateNoise(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	x := make([]float32, 60*SampleRate)
	for i := range x {
		x[i] = float32(rng.NormFloat64() * 0.1)
	}
	if _, conf := Estimate(x); conf >= MinConfidence {
		t.Errorf("noise got confidence %.2f, want < %.2f", conf, MinConfidence)
	}
}

func TestEstimateSilenceAndShort(t *testing.T) {
	if b, _ := Estimate(make([]float32, 60*SampleRate)); b != 0 {
		t.Errorf("silence: got %v", b)
	}
	if b, _ := Estimate(make([]float32, SampleRate)); b != 0 {
		t.Errorf("short: got %v", b)
	}
}

func TestFold(t *testing.T) {
	for in, want := range map[float64]float64{60: 120, 70: 140, 90: 90, 159: 159, 160: 80, 200: 100, 0: 0} {
		if got := Fold(in); got != want {
			t.Errorf("Fold(%v)=%v want %v", in, got, want)
		}
	}
}

// shifting a track later by some time shifts its beat phase by the same, so
// two tracks' phases can be lined up
func TestPhaseFollowsTheBeat(t *testing.T) {
	const bpm = 124.0
	period := 60 / bpm
	base := clickTrack(bpm, 60)
	p0 := Phase(base, bpm)
	for _, shift := range []float64{0.07, 0.19, 0.33, 0.45} {
		x := append(make([]float32, int(shift*SampleRate)), base...)
		want := math.Mod(p0+shift, period)
		got := Phase(x, bpm)
		d := math.Abs(got - want)
		d = math.Min(d, period-d) // phase wraps
		if d > 0.025 {
			t.Errorf("shift %.2f: phase %.3f, want %.3f (off %.0f ms)", shift, got, want, d*1000)
		}
	}
	if Phase(base, 0) != 0 || Phase(make([]float32, SampleRate), bpm) != 0 {
		t.Error("no tempo or too little audio must give 0")
	}
}

// punkTrack is a fast rock beat: a strum on every eighth note, as loud as the
// kick/snare on every beat, so the onsets repeat at 1.5 beats as strongly as
// at one beat.
func punkTrack(bpm float64, seconds int) []float32 {
	rng := rand.New(rand.NewSource(3))
	x := make([]float32, seconds*SampleRate)
	for i := range x {
		x[i] = float32(rng.NormFloat64() * 0.01)
	}
	period := 60 / bpm * SampleRate
	for e := 0.0; e*period/2 < float64(len(x)); e++ {
		at := int(e * period / 2)
		amp := 0.5
		if int(e)%2 == 0 {
			amp = 0.6 // kick or snare on the beat
		}
		for j := 0; j < 1200 && at+j < len(x); j++ {
			x[at+j] += float32(amp * math.Exp(-float64(j)/250) * rng.NormFloat64())
		}
	}
	return x
}

// Strummed eighth notes once made the autocorrelation peak at 1.5 beats as
// well, and the prior then chose 2/3 of the tempo (185 read as 123).
func TestEstimateNotTwoThirds(t *testing.T) {
	for _, tempo := range []float64{170, 185} {
		got, conf := Estimate(punkTrack(tempo, 60))
		if want := Fold(tempo); math.Abs(got-want) > 0.5 {
			t.Errorf("bpm %v: got %.1f (conf %.2f), want %.1f (an octave of it)", tempo, got, conf, want)
		}
	}
}
