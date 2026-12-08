package viz

import (
	"math"
	"testing"
)

func feedTone(s *Spectrum, hz, amp float64) [SpectrumBars]float32 {
	for i := 0; i < SpectrumWindow*2; i++ {
		s.Push(amp * math.Sin(2*math.Pi*hz*float64(i)/SpectrumRate))
	}
	var out [SpectrumBars]float32
	s.Bars(&out)
	return out
}

func loudest(b [SpectrumBars]float32) int {
	best := 0
	for i, v := range b {
		if v > b[best] {
			best = i
		}
	}
	return best
}

func TestSpectrumTone(t *testing.T) {
	var prev int
	for n, hz := range []float64{100, 440, 1000, 4000, 9000} {
		b := feedTone(NewSpectrum(), hz, 0.5)
		got := loudest(b)
		// the loudest bar is the one holding the tone
		sp := NewSpectrum().bar[got]
		binHz := float64(SpectrumRate) / SpectrumWindow
		if hz/binHz < sp.lo-1.1 || hz/binHz > sp.hi+1.1 {
			t.Errorf("%v Hz peaks in bar %d (bins %.1f..%.1f), tone at bin %.1f", hz, got, sp.lo, sp.hi, hz/binHz)
		}
		if n > 0 && got <= prev {
			t.Errorf("%v Hz did not move right: bar %d after %d", hz, got, prev)
		}
		prev = got
	}
}

func TestSpectrumSilenceAndLoudness(t *testing.T) {
	quiet := feedTone(NewSpectrum(), 1000, 0)
	for i, v := range quiet {
		if v > -60 {
			t.Fatalf("silence reads %v dB in bar %d", v, i)
		}
	}
	loud := feedTone(NewSpectrum(), 1000, 0.8)
	soft := feedTone(NewSpectrum(), 1000, 0.08)
	d := loud[loudest(loud)] - soft[loudest(soft)]
	if math.Abs(float64(d)-20) > 1.5 { // ten times the amplitude is 20 dB
		t.Fatalf("10x amplitude = %v dB", d)
	}
}

// The window is not smoothed: a tone that stops is gone one window later.
func TestSpectrumIsInstant(t *testing.T) {
	s := NewSpectrum()
	feedTone(s, 1000, 0.5)
	for i := 0; i < SpectrumWindow; i++ {
		s.Push(0)
	}
	var b [SpectrumBars]float32
	s.Bars(&b)
	if b[loudest(b)] > -60 {
		t.Fatalf("still %v dB after the tone stopped", b[loudest(b)])
	}
}
