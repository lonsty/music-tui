package tui

import (
	"fmt"
	"math"
	"strconv"
	"sync/atomic"
	"time"
)

// volumeStepPresets lists the selectable volume step sizes in order.
var volumeStepPresets = [...]float64{0.05, 0.10, 0.15, 0.20, 0.25}

// defaultVolumeStep is the fallback step when none is configured.
const defaultVolumeStep = 0.10

// activeVolumeStepHundredths stores the configured volume step in hundredths
// atomically (0 = default 10 → 0.10).
var activeVolumeStepHundredths atomic.Int64

// ActiveVolumeStep returns the amount by which volume changes on each press
// of the volume keys (default 0.10).
func ActiveVolumeStep() float64 {
	h := activeVolumeStepHundredths.Load()
	if h <= 0 {
		return defaultVolumeStep
	}
	return float64(h) / 100
}

// setVolumeStep stores v (clamped to [0.01, 0.5]) as the active volume step.
func setVolumeStep(v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		v = defaultVolumeStep
	}
	if v < 0.01 {
		v = 0.01
	}
	if v > 0.5 {
		v = 0.5
	}
	activeVolumeStepHundredths.Store(int64(math.Round(v * 100)))
}

// parseVolumeStep converts a persisted decimal string back to a step;
// empty or invalid values fall back to defaultVolumeStep.
func parseVolumeStep(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return defaultVolumeStep
	}
	if v > 0.5 {
		v = 0.5
	}
	return v
}

// volumeStepKey renders v as the persisted two-decimal string ("0.15").
func volumeStepKey(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

// volumeStepLabel returns the short display label ("15%").
func volumeStepLabel(v float64) string {
	return fmt.Sprintf("%d%%", int(math.Round(v*100)))
}

// cycleVolumeStep advances to the next volume-step preset (wrapping back to
// 5%), shows a status message and returns the new step.
func (a *App) cycleVolumeStep(now time.Time) float64 {
	cur := ActiveVolumeStep()
	next := volumeStepPresets[0]
	for i, p := range volumeStepPresets {
		if math.Abs(p-cur) < 0.001 {
			next = volumeStepPresets[(i+1)%len(volumeStepPresets)]
			break
		}
	}
	setVolumeStep(next)
	a.statusMsg = fmt.Sprintf(T("volume_step_status"), volumeStepLabel(next))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return next
}
