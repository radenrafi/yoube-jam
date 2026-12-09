// Package viz turns the host's audio output into a handful of band levels
// that clients use to animate their background.
package viz

import "math"

const (
	// SampleRate is what pw-record is asked for; 22.05 kHz keeps the FFT cheap
	// and still covers the 40 Hz - 10 kHz range the bands use.
	SampleRate = 22050
	// FrameRate is how many band updates per second are produced.
	FrameRate = 30
	// Hop is the number of new samples per update.
	Hop = SampleRate / FrameRate
	// Bands is the number of levels per update (bass .. treble).
	Bands = 8

	fftSize = 1024
)

// bandEdges are the band boundaries in Hz (Bands+1 values, log-spaced).
var bandEdges = [Bands + 1]float64{40, 90, 170, 320, 640, 1300, 2800, 6000, 10500}

// Analyzer converts PCM into band levels in 0..1. It keeps a sliding window,
// a per-band automatic gain (so quiet and loud songs both fill the range) and
// attack/release smoothing. Not safe for concurrent use.
type Analyzer struct {
	win    []float64 // hann window
	ring   [fftSize]float64
	pos    int
	re, im [fftSize]float64
	lo, hi [Bands]int
	peak   [Bands]float64
	level  [Bands]float64
}

func NewAnalyzer() *Analyzer {
	a := &Analyzer{win: make([]float64, fftSize)}
	for i := range a.win {
		a.win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(fftSize-1))
	}
	binHz := float64(SampleRate) / fftSize
	for b := 0; b < Bands; b++ {
		lo := int(bandEdges[b] / binHz)
		hi := int(bandEdges[b+1] / binHz)
		if lo < 1 {
			lo = 1
		}
		if hi <= lo {
			hi = lo + 1
		}
		a.lo[b], a.hi[b] = lo, hi
		a.peak[b] = 0.35
	}
	return a
}

// Push appends samples (-1..1) to the window.
func (a *Analyzer) Push(samples []float64) {
	for _, s := range samples {
		a.ring[a.pos] = s
		a.pos = (a.pos + 1) % fftSize
	}
}

// Levels analyses the current window and returns the smoothed band levels.
func (a *Analyzer) Levels() [Bands]float64 {
	for i := 0; i < fftSize; i++ {
		a.re[i] = a.ring[(a.pos+i)%fftSize] * a.win[i]
		a.im[i] = 0
	}
	FFT(a.re[:], a.im[:])
	for b := 0; b < Bands; b++ {
		var sum, peak float64
		for k := a.lo[b]; k < a.hi[b]; k++ {
			m := math.Hypot(a.re[k], a.im[k]) / (fftSize / 4) // a full-scale sine reads 1
			db := 20 * math.Log10(m+1e-9)
			v := clamp01((db + 100) / 70)
			sum += v
			peak = math.Max(peak, v)
		}
		// Mean catches broadband hits (hats, snares), peak catches tones; the
		// wide upper bands would otherwise dilute a single strong partial.
		raw := 0.5*sum/float64(a.hi[b]-a.lo[b]) + 0.5*peak
		a.peak[b] = math.Max(math.Max(a.peak[b]*0.996, raw), 0.3)
		target := math.Pow(clamp01(raw/a.peak[b]), 1.6)
		rate := 0.14
		if target > a.level[b] {
			rate = 0.7
		}
		a.level[b] += (target - a.level[b]) * rate
	}
	return a.level
}

func clamp01(v float64) float64 {
	return math.Max(0, math.Min(1, v))
}

// FFT is an in-place iterative radix-2 transform; len(re) must be a power of 2.
// Shared with bpm (spectral flux).
func FFT(re, im []float64) {
	n := len(re)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		ang := -2 * math.Pi / float64(size)
		wr, wi := math.Cos(ang), math.Sin(ang)
		for start := 0; start < n; start += size {
			cr, ci := 1.0, 0.0
			for k := 0; k < size/2; k++ {
				a, b := start+k, start+k+size/2
				tr := re[b]*cr - im[b]*ci
				ti := re[b]*ci + im[b]*cr
				re[b], im[b] = re[a]-tr, im[a]-ti
				re[a], im[a] = re[a]+tr, im[a]+ti
				cr, ci = cr*wr-ci*wi, cr*wi+ci*wr
			}
		}
	}
}
