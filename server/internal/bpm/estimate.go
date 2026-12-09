// Package bpm detects the tempo of a track by decoding a slice of its audio
// with ffmpeg, building a spectral-flux onset signal and letting short windows
// of it vote on the tempo. testdata/eval.tsv + eval_test.go measure it on real
// songs: run that before and after any change here.
package bpm

import (
	"math"
	"sort"

	"youbejam/internal/viz"
)

const (
	// SampleRate is the mono rate the audio is decoded at. Plenty for beat
	// detection and keeps the analysis cheap.
	SampleRate = 11025

	hop     = 128 // samples per envelope frame (~86 frames/s)
	minBPM  = 60.0
	maxBPM  = 200.0
	step    = 0.5   // bpm resolution of the search
	foldLo  = 80.0  // reported tempo is folded into [foldLo, foldLo*2)
	prior   = 120.0 // centre of the tempo prior
	priorSd = 0.9   // prior width in octaves

	windowSec = 15.0 // each window votes for a tempo
	windowHop = 5.0
	agreeTol  = 0.025 // windows within 2.5% of each other agree

	refineBeats = 12 // beat lengths used to pin the final tempo down

	fluxN     = 1024   // FFT size of the spectral flux (~93 ms)
	fluxBands = 24     // log-spaced bands between fluxLo and fluxHi
	fluxLo    = 30.0   // Hz
	fluxHi    = 5000.0 // Hz

	// MinConfidence is the lowest Estimate confidence (share of agreeing
	// windows) worth trusting.
	MinConfidence = 0.5
)

// Estimate returns the tempo of mono samples at SampleRate and a confidence
// in 0..1: the share of short windows of the track that agree on that tempo.
// A steady beat gives ~1 even when it is buried in pads and builds; noise
// gives windows that scatter (<= ~0.3). Absolute autocorrelation strength was
// tried first and read dense electronic music as "no beat".
// The onsets are spectral flux (fluxEnvelope): the 3-band energy envelope it
// replaced missed the beat of dense, distorted rock.
func Estimate(x []float32) (bpm, conf float64) {
	env := fluxEnvelope(x)
	if len(env) < 4*SampleRate/hop {
		return 0, 0
	}
	fps := float64(SampleRate) / hop
	w, h := int(windowSec*fps), int(windowHop*fps)
	if len(env) < w {
		w = len(env)
	}
	var ts []float64
	for a := 0; a+w <= len(env); a += h {
		if t := bestTempo(env[a : a+w]); t > 0 {
			ts = append(ts, Fold(t))
		}
	}
	if len(ts) == 0 {
		return 0, 0
	}
	// the tempo most windows land within 2.5% of
	var bestN int
	var bestT float64
	for _, t := range ts {
		n := 0
		for _, u := range ts {
			if math.Abs(u-t)/t < agreeTol {
				n++
			}
		}
		if n > bestN {
			bestN, bestT = n, t
		}
	}
	var agree []float64
	for _, u := range ts {
		if math.Abs(u-bestT)/bestT < agreeTol {
			agree = append(agree, u)
		}
	}
	sort.Float64s(agree)
	return Fold(refine(env, agree[len(agree)/2])), float64(bestN) / float64(len(ts))
}

// Phase is where the beats sit: the time in seconds, from the start of x and
// within one beat length, of the beat grid of period 60/bpm that lines up best
// with the onsets. Every later beat is Phase + k*60/bpm. The envelope has a
// small constant lag of its own; it is the same for every track, so two phases
// measured here can be compared with each other (not with the wall clock).
func Phase(x []float32, bpm float64) float64 {
	env := envelope(x)
	if bpm <= 0 || len(env) < 4*SampleRate/hop {
		return 0
	}
	fps := float64(SampleRate) / hop
	period := fps * 60 / bpm
	best, at := math.Inf(-1), 0.0
	for f := 0.0; f < period; f += 0.25 {
		var sum float64
		for p := f; p < float64(len(env)-1); p += period {
			sum += interp(env, p)
		}
		if sum > best {
			best, at = sum, f
		}
	}
	return at / fps
}

// refine sharpens a tempo found on a coarse grid. It searches +-2.5% around t
// at 0.02 BPM steps, scoring each candidate by the autocorrelation of the whole
// envelope at 1..refineBeats beat lengths: a timing error of one frame
// shrinks by that many beats, so 100.5 for a 100 BPM click becomes 100.0.
func refine(env []float64, t float64) float64 {
	fps := float64(SampleRate) / hop
	maxLag := int(fps*60/t*refineBeats) + 4
	if maxLag > len(env)/2 {
		maxLag = len(env) / 2
	}
	ac := autocorr(env, maxLag)
	best, bt := math.Inf(-1), t
	for b := t * 0.975; b <= t*1.025; b += 0.02 {
		lag := fps * 60 / b
		var sum float64
		n := 0
		for k := 1; k <= refineBeats; k++ {
			l := lag * float64(k)
			if l >= float64(maxLag-1) {
				break
			}
			sum += interp(ac, l)
			n++
		}
		if n > 0 && sum/float64(n) > best {
			best, bt = sum/float64(n), b
		}
	}
	return bt
}

// bestTempo is the tempo (unfolded) whose beat period the envelope repeats
// at, scoring the lag and its 2x and 3x multiples, times the envelope's
// Fourier magnitude at the tempo, with a gentle prior towards 120 BPM. 0 when
// the envelope has no structure. The autocorrelation alone also peaks at 1.5
// beats when every eighth note is played (punk, metal), and the prior then
// picked 2/3 of the tempo (185 read as 123); the Fourier term has no energy
// there, only at the tempo and its multiples.
func bestTempo(env []float64) float64 {
	fps := float64(SampleRate) / hop
	maxLag := int(math.Ceil(fps*60/minBPM*3)) + 2
	if maxLag > len(env)/2 {
		maxLag = len(env) / 2
	}
	ac := autocorr(env, maxLag)
	var best, bestBPM float64
	for b := minBPM; b <= maxBPM; b += step {
		lag := fps * 60 / b
		var s, wsum float64
		for k, w := range [...]float64{1, 0.5, 0.33} {
			l := lag * float64(k+1)
			if l >= float64(maxLag-1) {
				break
			}
			s += w * interp(ac, l)
			wsum += w
		}
		if wsum == 0 {
			continue
		}
		o := math.Log2(b / prior)
		if score := math.Max(s/wsum, 0) * fourier(env, fps, b/60) * math.Exp(-0.5*o*o/(priorSd*priorSd)); score > best {
			best, bestBPM = score, b
		}
	}
	return bestBPM
}

// Fold moves a tempo into [foldLo, foldLo*2) by halving or doubling it.
func Fold(b float64) float64 {
	if b <= 0 {
		return 0
	}
	for b < foldLo {
		b *= 2
	}
	for b >= foldLo*2 {
		b /= 2
	}
	return b
}

// envelope is the onset signal Phase lines the beat grid up with:
// onsetEnvelope of three bands (kick/bass, mids, highs), each scaled to unit
// spread and summed. The tempo search moved to fluxEnvelope; Phase stays on
// this one until beat sync can be measured on real songs too.
func envelope(x []float32) []float64 {
	low := lowpass(x, 150)
	lowMid := lowpass(x, 1000)
	mid := make([]float32, len(x))
	high := make([]float32, len(x))
	for i := range x {
		mid[i] = lowMid[i] - low[i]
		high[i] = x[i] - lowMid[i]
	}
	var out []float64
	for _, band := range [][]float32{low, mid, high} {
		e := onsetEnvelope(band)
		sd := spread(e)
		if sd == 0 {
			continue
		}
		if out == nil {
			out = make([]float64, len(e))
		}
		for i := range e {
			out[i] += e[i] / sd
		}
	}
	return out
}

// fluxEnvelope is the onset signal the tempo search runs on: spectral flux,
// the summed rise of log magnitude in fluxBands log-spaced bands, one frame
// per hop centred on it, with a ~1 s local mean removed (as onsetEnvelope).
func fluxEnvelope(x []float32) []float64 {
	nf := len(x) / hop
	if nf < 2 {
		return nil
	}
	win := make([]float64, fluxN)
	for i := range win {
		win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/fluxN)
	}
	edges := make([]int, fluxBands+1) // band edges in FFT bins
	for b := range edges {
		f := fluxLo * math.Pow(fluxHi/fluxLo, float64(b)/fluxBands)
		edges[b] = int(math.Round(f * fluxN / SampleRate))
		if b > 0 && edges[b] <= edges[b-1] {
			edges[b] = edges[b-1] + 1
		}
	}
	re := make([]float64, fluxN)
	im := make([]float64, fluxN)
	prev := make([]float64, fluxBands)
	cur := make([]float64, fluxBands)
	o := make([]float64, nf)
	for i := range nf {
		c := i*hop + hop/2
		for k := range re {
			v := 0.0
			if j := c - fluxN/2 + k; j >= 0 && j < len(x) {
				v = float64(x[j]) * win[k]
			}
			re[k], im[k] = v, 0
		}
		viz.FFT(re, im)
		for b := range cur {
			var s float64
			for k := edges[b]; k < edges[b+1]; k++ {
				s += math.Hypot(re[k], im[k])
			}
			cur[b] = math.Log10(1 + s)
		}
		if i > 0 {
			for b := range cur {
				if d := cur[b] - prev[b]; d > 0 {
					o[i] += d
				}
			}
		}
		prev, cur = cur, prev
	}
	return demean(o)
}

// lowpass is a one-pole low-pass filter with cutoff fc (Hz).
func lowpass(x []float32, fc float64) []float32 {
	a := float32(1 - math.Exp(-2*math.Pi*fc/SampleRate))
	y := make([]float32, len(x))
	var s float32
	for i, v := range x {
		s += a * (v - s)
		y[i] = s
	}
	return y
}

func spread(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	var m, s float64
	for _, a := range v {
		m += a
	}
	m /= float64(len(v))
	for _, a := range v {
		s += (a - m) * (a - m)
	}
	return math.Sqrt(s / float64(len(v)))
}

// onsetEnvelope is half-wave-rectified flux of log frame energy, with the
// local mean removed.
func onsetEnvelope(x []float32) []float64 {
	nf := len(x) / hop
	e := make([]float64, nf)
	for i := range e {
		var s float64
		for _, v := range x[i*hop : (i+1)*hop] {
			s += float64(v) * float64(v)
		}
		e[i] = math.Log1p(1000 * s / hop)
	}
	o := make([]float64, nf)
	for i := 1; i < nf; i++ {
		if d := e[i] - e[i-1]; d > 0 {
			o[i] = d
		}
	}
	return demean(o)
}

// demean subtracts a trailing mean (~1 s) so loud passages don't dominate.
func demean(o []float64) []float64 {
	const w = 43
	out := make([]float64, len(o))
	var run float64
	for i := range o {
		run += o[i]
		if i >= 2*w+1 {
			run -= o[i-2*w-1]
		}
		cnt := min(i, 2*w) + 1
		out[i] = o[i] - run/float64(cnt)
	}
	return out
}

func autocorr(x []float64, maxLag int) []float64 {
	ac := make([]float64, maxLag)
	var zero float64
	for _, v := range x {
		zero += v * v
	}
	if zero == 0 {
		return ac
	}
	for l := 0; l < maxLag; l++ {
		var s float64
		for i := l; i < len(x); i++ {
			s += x[i] * x[i-l]
		}
		// unbiased: fewer terms at long lags
		ac[l] = s / zero * float64(len(x)) / float64(len(x)-l)
	}
	return ac
}

// fourier is the magnitude of the envelope's Fourier transform at hz, per
// frame. The phasor is rotated step by step rather than calling Sincos for
// every frame; the drift over a window is negligible.
func fourier(env []float64, fps, hz float64) float64 {
	sw, cw := math.Sincos(2 * math.Pi * hz / fps)
	c, sn := 1.0, 0.0
	var re, im float64
	for _, v := range env {
		re += v * c
		im -= v * sn
		c, sn = c*cw-sn*sw, sn*cw+c*sw
	}
	return math.Hypot(re, im) / float64(len(env))
}

func interp(a []float64, pos float64) float64 {
	i := int(pos)
	if i < 0 || i+1 >= len(a) {
		return 0
	}
	f := pos - float64(i)
	return a[i]*(1-f) + a[i+1]*f
}
