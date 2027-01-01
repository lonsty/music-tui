package tui

import (
	"fmt"
	"strconv"
	"sync/atomic"
	"time"
)

// seekStepPresets lists the selectable seek distances in order.
var seekStepPresets = [...]time.Duration{
	1 * time.Second,
	5 * time.Second,
	10 * time.Second,
	15 * time.Second,
	30 * time.Second,
	60 * time.Second,
}

// defaultSeekStep is the fallback seek distance when none is configured.
const defaultSeekStep = 5 * time.Second

// activeSeekStepSec stores the configured seek step in whole seconds
// atomically (0 = default 5 s).
var activeSeekStepSec atomic.Int64

// ActiveSeekStep returns the seek distance applied by playback.seek_back and
// playback.seek_forward (default 5s).
func ActiveSeekStep() time.Duration {
	sec := activeSeekStepSec.Load()
	if sec <= 0 {
		return defaultSeekStep
	}
	return time.Duration(sec) * time.Second
}

// setSeekStep stores d (clamped to at least 1 second) as the active step.
func setSeekStep(d time.Duration) {
	sec := int64(d / time.Second)
	if sec < 1 {
		sec = int64(defaultSeekStep / time.Second)
	}
	activeSeekStepSec.Store(sec)
}

// parseSeekStep converts a persisted seconds string back to a duration;
// empty or invalid values fall back to defaultSeekStep.
func parseSeekStep(s string) time.Duration {
	sec, err := strconv.Atoi(s)
	if err != nil || sec < 1 {
		return defaultSeekStep
	}
	return time.Duration(sec) * time.Second
}

// seekStepKey renders d as the persisted seconds string ("15").
func seekStepKey(d time.Duration) string {
	sec := int64(d / time.Second)
	if sec < 1 {
		sec = int64(defaultSeekStep / time.Second)
	}
	return strconv.FormatInt(sec, 10)
}

// seekStepLabel returns the short display label ("15s").
func seekStepLabel(d time.Duration) string {
	return fmt.Sprintf("%ds", int64(d/time.Second))
}

// cycleSeekStep advances to the next seek preset (wrapping back to 1s),
// shows a status message and returns the new step.
func (a *App) cycleSeekStep(now time.Time) time.Duration {
	cur := ActiveSeekStep()
	next := seekStepPresets[0]
	for i, p := range seekStepPresets {
		if p == cur {
			next = seekStepPresets[(i+1)%len(seekStepPresets)]
			break
		}
	}
	setSeekStep(next)
	a.statusMsg = fmt.Sprintf(T("seek_step_status"), seekStepLabel(next))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return next
}
