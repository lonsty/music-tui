package audio

import (
	"math"
	"sync"

	"github.com/gopxl/beep/v2"
)

// EQMaxGainDB is the largest absolute gain (dB) each equalizer band accepts.
const EQMaxGainDB = 6.0

// EQ band centre frequencies (Hz).
const (
	eqLowShelfHz  = 200.0
	eqPeakHz      = 1000.0
	eqHighShelfHz = 4000.0
	eqPeakQ       = 1.0
	eqShelfSlope  = 0.7
)

// clampEQGain clamps a band gain to ±EQMaxGainDB; NaN and Inf become 0.
func clampEQGain(dB float64) float64 {
	if math.IsNaN(dB) || math.IsInf(dB, 0) {
		return 0
	}
	if dB > EQMaxGainDB {
		return EQMaxGainDB
	}
	if dB < -EQMaxGainDB {
		return -EQMaxGainDB
	}
	return dB
}

// biquad is one direct-form-II transposed second-order filter section.
type biquad struct {
	b0, b1, b2, a1, a2 float64
	z1L, z2L, z1R, z2R float64
}

// setLowShelf configures the section as an RBJ low-shelf filter.
func (q *biquad) setLowShelf(fs, f0, dB, slope float64) {
	if dB == 0 {
		q.b0, q.b1, q.b2, q.a1, q.a2 = 1, 0, 0, 0, 0
		return
	}
	A := math.Pow(10, dB/40)
	w0 := 2 * math.Pi * f0 / fs
	cos := math.Cos(w0)
	alpha := math.Sin(w0) / 2 * math.Sqrt((A+1/A)*(1/slope-1)+2)
	sq := 2 * math.Sqrt(A) * alpha
	a0 := (A + 1) + (A-1)*cos + sq
	q.b0 = A * ((A + 1) - (A-1)*cos + sq) / a0
	q.b1 = 2 * A * ((A - 1) - (A+1)*cos) / a0
	q.b2 = A * ((A + 1) - (A-1)*cos - sq) / a0
	q.a1 = -2 * ((A - 1) + (A+1)*cos) / a0
	q.a2 = ((A + 1) + (A-1)*cos - sq) / a0
}

// setHighShelf configures the section as an RBJ high-shelf filter.
func (q *biquad) setHighShelf(fs, f0, dB, slope float64) {
	if dB == 0 {
		q.b0, q.b1, q.b2, q.a1, q.a2 = 1, 0, 0, 0, 0
		return
	}
	A := math.Pow(10, dB/40)
	w0 := 2 * math.Pi * f0 / fs
	cos := math.Cos(w0)
	alpha := math.Sin(w0) / 2 * math.Sqrt((A+1/A)*(1/slope-1)+2)
	sq := 2 * math.Sqrt(A) * alpha
	a0 := (A + 1) - (A-1)*cos + sq
	q.b0 = A * ((A + 1) + (A-1)*cos + sq) / a0
	q.b1 = -2 * A * ((A - 1) + (A+1)*cos) / a0
	q.b2 = A * ((A + 1) + (A-1)*cos - sq) / a0
	q.a1 = 2 * ((A - 1) - (A+1)*cos) / a0
	q.a2 = ((A + 1) - (A-1)*cos - sq) / a0
}

// setPeaking configures the section as an RBJ peaking EQ filter.
func (q *biquad) setPeaking(fs, f0, dB, qFactor float64) {
	if dB == 0 {
		q.b0, q.b1, q.b2, q.a1, q.a2 = 1, 0, 0, 0, 0
		return
	}
	A := math.Pow(10, dB/40)
	w0 := 2 * math.Pi * f0 / fs
	cos := math.Cos(w0)
	alpha := math.Sin(w0) / (2 * qFactor)
	a0 := 1 + alpha/A
	q.b0 = (1 + alpha*A) / a0
	q.b1 = -2 * cos / a0
	q.b2 = (1 - alpha*A) / a0
	q.a1 = -2 * cos / a0
	q.a2 = (1 - alpha/A) / a0
}

// process runs one stereo frame through the section in place.
func (q *biquad) process(l, r float64) (float64, float64) {
	if q.b0 == 1 && q.b1 == 0 && q.b2 == 0 && q.a1 == 0 && q.a2 == 0 {
		return l, r
	}
	yL := q.b0*l + q.z1L
	q.z1L = q.b1*l - q.a1*yL + q.z2L
	q.z2L = q.b2*l - q.a2*yL

	yR := q.b0*r + q.z1R
	q.z1R = q.b1*r - q.a1*yR + q.z2R
	q.z2R = q.b2*r - q.a2*yR
	return yL, yR
}

// eqProcessor is a beep.Streamer applying a three-band equalizer to its
// wrapped stream: low shelf, peaking mid and high shelf.  Gains may be
// updated concurrently via setGains; coefficients are swapped under mu.
type eqProcessor struct {
	Streamer beep.Streamer
	fs       float64

	mu                   sync.Mutex
	lowDB, midDB, highDB float64
	low, mid, high       biquad
}

// newEQProcessor wraps streamer with an equalizer at sample rate fs.
func newEQProcessor(streamer beep.Streamer, fs float64, lowDB, midDB, highDB float64) *eqProcessor {
	eq := &eqProcessor{Streamer: streamer, fs: fs}
	eq.setGains(lowDB, midDB, highDB)
	return eq
}

// setGains updates the three band gains (clamped) and recomputes coefficients
// without resetting the filter delay lines.
func (eq *eqProcessor) setGains(lowDB, midDB, highDB float64) {
	lowDB, midDB, highDB = clampEQGain(lowDB), clampEQGain(midDB), clampEQGain(highDB)
	eq.mu.Lock()
	eq.lowDB, eq.midDB, eq.highDB = lowDB, midDB, highDB
	eq.low.setLowShelf(eq.fs, eqLowShelfHz, lowDB, eqShelfSlope)
	eq.mid.setPeaking(eq.fs, eqPeakHz, midDB, eqPeakQ)
	eq.high.setHighShelf(eq.fs, eqHighShelfHz, highDB, eqShelfSlope)
	eq.mu.Unlock()
}

// gains returns the current band gains in dB.
func (eq *eqProcessor) gains() (lowDB, midDB, highDB float64) {
	eq.mu.Lock()
	defer eq.mu.Unlock()
	return eq.lowDB, eq.midDB, eq.highDB
}

// Stream implements beep.Streamer.
func (eq *eqProcessor) Stream(samples [][2]float64) (n int, ok bool) {
	n, ok = eq.Streamer.Stream(samples)
	if n == 0 {
		return n, ok
	}
	eq.mu.Lock()
	if eq.lowDB == 0 && eq.midDB == 0 && eq.highDB == 0 {
		eq.mu.Unlock()
		return n, ok
	}
	for i := range samples[:n] {
		l, r := eq.low.process(samples[i][0], samples[i][1])
		l, r = eq.mid.process(l, r)
		l, r = eq.high.process(l, r)
		samples[i][0], samples[i][1] = l, r
	}
	eq.mu.Unlock()
	return n, ok
}

// Err implements beep.Streamer.
func (eq *eqProcessor) Err() error { return eq.Streamer.Err() }
