package viz

import (
	"math"
	"testing"
)

func tone(freq float64, n int, offset int) []float64 {
	s := make([]float64, n)
	for i := range s {
		s[i] = 0.8 * math.Sin(2*math.Pi*freq*float64(i+offset)/SampleRate)
	}
	return s
}

// run feeds frames of a steady tone and returns the last levels.
func run(a *Analyzer, freq float64, frames int) [Bands]float64 {
	var lv [Bands]float64
	for f := 0; f < frames; f++ {
		a.Push(tone(freq, Hop, f*Hop))
		lv = a.Levels()
	}
	return lv
}

func argmax(lv [Bands]float64) int {
	best := 0
	for i, v := range lv {
		if v > lv[best] {
			best = i
		}
	}
	return best
}

func TestAnalyzerBandForTone(t *testing.T) {
	cases := []struct {
		freq float64
		band int
	}{
		{60, 0},   // 40-90
		{120, 1},  // 90-170
		{230, 2},  // 170-320
		{450, 3},  // 320-640
		{900, 4},  // 640-1300
		{2000, 5}, // 1300-2800
		{4000, 6}, // 2800-6000
		{8000, 7}, // 6000-10500
	}
	for _, c := range cases {
		lv := run(NewAnalyzer(), c.freq, 20)
		if got := argmax(lv); got != c.band {
			t.Errorf("%.0f Hz: loudest band %d, want %d (levels %.2f)", c.freq, got, c.band, lv)
		}
		if lv[c.band] < 0.5 {
			t.Errorf("%.0f Hz: band %d only %.2f, want a clear peak", c.freq, c.band, lv[c.band])
		}
	}
}

func TestAnalyzerSilenceDecays(t *testing.T) {
	a := NewAnalyzer()
	run(a, 100, 20)
	var lv [Bands]float64
	for i := 0; i < 90; i++ {
		a.Push(make([]float64, Hop))
		lv = a.Levels()
	}
	for b, v := range lv {
		if v > 0.01 {
			t.Errorf("band %d still %.3f after 3 s of silence", b, v)
		}
	}
}

func TestFFTMatchesDFT(t *testing.T) {
	const n = 64
	re, im := make([]float64, n), make([]float64, n)
	in := make([]float64, n)
	for i := range in {
		in[i] = math.Sin(float64(i)*0.7) + 0.3*math.Cos(float64(i)*2.1)
		re[i] = in[i]
	}
	fft(re, im)
	for k := 0; k < n; k++ {
		var wr, wi float64
		for i, x := range in {
			ang := -2 * math.Pi * float64(k*i) / n
			wr += x * math.Cos(ang)
			wi += x * math.Sin(ang)
		}
		if math.Abs(wr-re[k]) > 1e-9 || math.Abs(wi-im[k]) > 1e-9 {
			t.Fatalf("bin %d: fft (%.6f, %.6f) vs dft (%.6f, %.6f)", k, re[k], im[k], wr, wi)
		}
	}
}
