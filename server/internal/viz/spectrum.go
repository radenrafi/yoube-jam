package viz

import "math"

// The spectrum is the bar visualizer's input: many log-spaced bars measured on
// a short window and handed over raw. Unlike Analyzer it has no gain control
// and no attack/release: what the window holds is what the bar shows, so the
// picture moves with the audio instead of after it.
const (
	// SpectrumBars is the number of bars per frame.
	SpectrumBars = 32
	// SpectrumRate is the sample rate the audio is decoded at.
	SpectrumRate = 22050
	// SpectrumFPS is how many frames are measured per second of audio.
	SpectrumFPS = 50
	// SpectrumHop is the number of samples between two frames.
	SpectrumHop = SpectrumRate / SpectrumFPS
	// SpectrumWindow is the FFT size: 46 ms, short enough that a kick is one
	// or two frames wide, long enough to tell the lowest bars apart.
	SpectrumWindow = 1024

	specLow  = 50.0    // Hz, lower edge of the first bar
	specHigh = 10500.0 // Hz, upper edge of the last bar
	// Measured on real songs the top bars read far higher than the bass at 4.5; a
	// light tilt keeps kicks the tallest thing without flattening the treble. It is
	// a fixed lift, never a per-bar gain that would hide the shape.
	specTilt = 1.5
	// specFloor is what silence reads (dB).
	specFloor = -120.0
)

// Spectrum measures the last SpectrumWindow samples as SpectrumBars levels in
// dB. Not safe for concurrent use.
type Spectrum struct {
	win    [SpectrumWindow]float64
	ring   [SpectrumWindow]float64
	pos    int
	re, im [SpectrumWindow]float64
	mag    [SpectrumWindow/2 + 1]float64
	bar    [SpectrumBars]barSpan
}

// barSpan is where a bar sits on the FFT bins and how much it is lifted.
type barSpan struct {
	lo, hi float64 // bin positions
	mid    float64 // centre bin position
	tilt   float64 // dB
}

func NewSpectrum() *Spectrum {
	s := &Spectrum{}
	for i := range s.win {
		s.win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(SpectrumWindow-1))
	}
	binHz := float64(SpectrumRate) / SpectrumWindow
	ratio := math.Pow(specHigh/specLow, 1.0/SpectrumBars)
	for b := range s.bar {
		lo := specLow * math.Pow(ratio, float64(b))
		hi := lo * ratio
		mid := math.Sqrt(lo * hi)
		s.bar[b] = barSpan{lo / binHz, hi / binHz, mid / binHz, specTilt * math.Log2(mid/1000)}
	}
	return s
}

// Push appends one sample (-1..1) to the window.
func (s *Spectrum) Push(v float64) {
	s.ring[s.pos] = v
	s.pos = (s.pos + 1) % SpectrumWindow
}

// Bars writes the level of every bar in dB (about -120 for silence, 0 for a
// full-scale tone) for the current window.
func (s *Spectrum) Bars(dst *[SpectrumBars]float32) {
	for i := 0; i < SpectrumWindow; i++ {
		s.re[i] = s.ring[(s.pos+i)%SpectrumWindow] * s.win[i]
		s.im[i] = 0
	}
	fft(s.re[:], s.im[:])
	for k := range s.mag {
		s.mag[k] = math.Hypot(s.re[k], s.im[k]) / (SpectrumWindow / 4) // a full-scale sine reads 1
	}
	db := func(m float64) float64 { return math.Max(specFloor, 20*math.Log10(m+1e-9)) }
	for b, sp := range s.bar {
		var v float64
		if sp.hi-sp.lo < 1 {
			// narrower than one bin (the lowest bars): read between the two
			// bins around the centre instead of repeating one bin
			k := int(sp.mid)
			f := sp.mid - float64(k)
			v = db(s.mag[k]*(1-f) + s.mag[k+1]*f)
		} else {
			a := int(math.Round(sp.lo))
			z := max(a+1, int(math.Round(sp.hi)))
			sum, peak := 0.0, specFloor
			for k := a; k < z; k++ {
				d := db(s.mag[k])
				sum += d
				peak = math.Max(peak, d)
			}
			// the peak catches a tone, the mean a broadband hit
			v = 0.4*sum/float64(z-a) + 0.6*peak
		}
		dst[b] = float32(math.Max(specFloor, v+sp.tilt))
	}
}
