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
