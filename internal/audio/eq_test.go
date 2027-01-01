package audio

import (
	"math"
	"testing"
)

func TestClampEQGain(t *testing.T) {
	cases := map[float64]float64{0: 0, 3: 3, 6: 6, 9: 6, -9: -6, math.NaN(): 0, math.Inf(1): 0, math.Inf(-1): 0}
	for in, want := range cases {
		if got := clampEQGain(in); got != want {
			t.Errorf("clampEQGain(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestPlayerEQStoresClampedGains(t *testing.T) {
	p := idlePlayer()
	if l, m, h := p.EQ(); l != 0 || m != 0 || h != 0 {
		t.Fatalf("initial EQ = %v/%v/%v, want 0", l, m, h)
	}
	p.SetEQ(4, -2.5, 20)
	if l, m, h := p.EQ(); l != 4 || m != -2.5 || h != EQMaxGainDB {
		t.Fatalf("EQ = %v/%v/%v, want 4/-2.5/%v", l, m, h, EQMaxGainDB)
	}
	p.SetEQ(-100, math.NaN(), 3)
	if l, m, h := p.EQ(); l != -EQMaxGainDB || m != 0 || h != 3 {
		t.Fatalf("EQ = %v/%v/%v, want -%v/0/3", l, m, h, EQMaxGainDB)
	}
	if p.eq != nil {
		t.Fatal("eq processor should stay nil without an active stream")
	}
}

func TestEQProcessorFlatIsTransparent(t *testing.T) {
	in := make([]float64, 256)
	for i := range in {
		in[i] = math.Sin(float64(i) * 0.03)
	}
	raw := &sliceStreamer{data: append([]float64(nil), in...)}
	eq := newEQProcessor(raw, 44100, 0, 0, 0)
	out := make([][2]float64, len(in))
	n, _ := eq.Stream(out)
	if n != len(in) {
		t.Fatalf("n = %d, want %d", n, len(in))
	}
	for i := 0; i < n; i++ {
		if out[i][0] != in[i] || out[i][1] != -in[i] {
			t.Fatalf("flat output changed at %d: %v/%v want %v/%v", i, out[i][0], out[i][1], in[i], -in[i])
		}
	}
}

func TestEQProcessorChangesSignalAndBoostsBand(t *testing.T) {
	// Feed a steady low-frequency sine and a high-frequency sine; bass boost
	// must increase the low-tone RMS and leave the high-tone lower (its trim
	// is -1 dB), treble boost the reverse.
	rms := func(freq, low, mid, high float64) float64 {
		const n = 44100
		data := make([]float64, n)
		for i := range data {
			data[i] = math.Sin(2 * math.Pi * freq * float64(i) / 44100)
		}
		eq := newEQProcessor(&sliceStreamer{data: data}, 44100, low, mid, high)
		buf := make([][2]float64, 1024)
		var sum, count float64
		for {
			n, ok := eq.Stream(buf)
			for i := 0; i < n; i++ {
				sum += buf[i][0] * buf[i][0]
				count++
			}
			if !ok || n == 0 {
				break
			}
		}
		return math.Sqrt(sum / count)
	}
	flatLow := rms(100, 0, 0, 0)
	bassLow := rms(100, 4, 0, -1)
	if bassLow <= flatLow*1.3 {
		t.Errorf("bass boost did not raise 100 Hz RMS: flat=%v boosted=%v", flatLow, bassLow)
	}
	flatHigh := rms(8000, 0, 0, 0)
	trebleHigh := rms(8000, 0, 0, 4)
	if trebleHigh <= flatHigh*1.3 {
		t.Errorf("treble boost did not raise 8 kHz RMS: flat=%v boosted=%v", flatHigh, trebleHigh)
	}
	if bassHigh := rms(8000, 4, 0, -1); bassHigh >= flatHigh {
		t.Errorf("bass preset lowered 8 kHz trim: flat=%v bass=%v", flatHigh, bassHigh)
	}
	// Mid boost raises 1 kHz.
	flatMid := rms(1000, 0, 0, 0)
	midMid := rms(1000, 0, 3, 0)
	if midMid <= flatMid*1.2 {
		t.Errorf("mid boost did not raise 1 kHz RMS: flat=%v boosted=%v", flatMid, midMid)
	}
}

func TestEQProcessorSetGainsLive(t *testing.T) {
	data := make([]float64, 4096)
	for i := range data {
		data[i] = math.Sin(2 * math.Pi * 100 * float64(i) / 44100)
	}
	eq := newEQProcessor(&sliceStreamer{data: data}, 44100, 0, 0, 0)
	buf := make([][2]float64, 1024)
	var flatSum float64
	for i := 0; i < 3; i++ {
		eq.Stream(buf)
		for _, s := range buf {
			flatSum += math.Abs(s[0])
		}
	}
	eq.setGains(4, 0, -1)
	if l, m, h := eq.gains(); l != 4 || m != 0 || h != -1 {
		t.Fatalf("gains = %v/%v/%v", l, m, h)
	}
	var boostedSum float64
	for i := 0; i < 3; i++ {
		eq.Stream(buf)
		for _, s := range buf {
			boostedSum += math.Abs(s[0])
		}
	}
	if boostedSum <= flatSum*1.2 {
		t.Errorf("live gain update did not boost: flat=%v boosted=%v", flatSum, boostedSum)
	}
}
