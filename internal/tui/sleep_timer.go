package tui

import (
	"fmt"
	"time"

	"github.com/lonsty/music-tui/internal/audio"
)

// sleepPreset is one sleep-timer preset: a fixed deadline duration, or the
// end-of-track mode (duration 0 and endOfTrack true).
type sleepPreset struct {
	duration   time.Duration
	endOfTrack bool
}

// sleepTimerPresets lists the sleep-timer steps in order: off, 15, 30, 60 and
// 90 minutes, then "end of track", wrapping back to off.
var sleepTimerPresets = [...]sleepPreset{
	{duration: 0},
	{duration: 15 * time.Minute},
	{duration: 30 * time.Minute},
	{duration: 60 * time.Minute},
	{duration: 90 * time.Minute},
	{endOfTrack: true},
}

// sleepPresetEndOfTrack is the index of the "end of track" preset.
const sleepPresetEndOfTrack = len(sleepTimerPresets) - 1

// cycleSleepTimer advances to the next sleep-timer preset.  A timed preset
// arms an absolute deadline; "end of track" leaves the deadline clear and
// arms the end-of-track stop; returning to off clears both.  A localised
// status message confirms the new state for two seconds.
func (a *App) cycleSleepTimer() {
	next := (a.sleepPresetIdx + 1) % len(sleepTimerPresets)
	d := sleepTimerPresets[next]
	now := time.Now()
	switch {
	case d.endOfTrack:
		a.sleepPresetIdx = next
		a.sleepEnd = time.Time{}
		a.statusMsg = T("sleep_timer_end_of_track_set")
	case d.duration == 0:
		a.sleepPresetIdx = 0
		a.sleepEnd = time.Time{}
		a.statusMsg = T("sleep_timer_off")
	default:
		a.sleepPresetIdx = next
		a.sleepEnd = now.Add(d.duration)
		a.statusMsg = fmt.Sprintf(T("sleep_timer_set"), formatSleepRemaining(d.duration))
	}
	a.statusMsgExpiry = now.Add(statusMsgDuration)
}

// cancelSleepTimer clears an active sleep timer and shows a confirmation.
// Playback state is left untouched.
func (a *App) cancelSleepTimer() {
	a.clearSleepTimer()
	a.statusMsg = T("sleep_timer_cancelled")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// clearSleepTimer drops the timer state without touching the status bar.
func (a *App) clearSleepTimer() {
	a.sleepPresetIdx = 0
	a.sleepEnd = time.Time{}
}

// sleepEndOfTrackArmed reports whether the end-of-track preset is active.
func (a *App) sleepEndOfTrackArmed() bool {
	return a.sleepPresetIdx == sleepPresetEndOfTrack
}

// stopAtEndOfTrack handles a natural track completion while the end-of-track
// sleep preset is armed: it clears the timer, pauses playback if it is still
// running (e.g. single-track repeat restarts) and shows the done notice.  It
// returns true when the caller must not advance to the next track.
func (a *App) stopAtEndOfTrack() bool {
	if !a.sleepEndOfTrackArmed() {
		return false
	}
	a.clearSleepTimer()
	if a.player != nil && a.player.State() == audio.StatePlaying {
		a.player.Pause()
	}
	a.flushResumePosition(false)
	a.statusMsg = T("sleep_timer_done")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return true
}

// checkSleepTimer pauses playback when an armed sleep timer has reached its
// deadline.  It is called from the tickMsg handler so no extra goroutine or
// timer is needed.  If playback is not active the timer is still cleared and
// the expired notice is shown.
func (a *App) checkSleepTimer(now time.Time) {
	if a.sleepEnd.IsZero() || now.Before(a.sleepEnd) {
		return
	}
	a.clearSleepTimer()
	if a.player != nil && a.player.State() == audio.StatePlaying {
		a.player.Pause()
	}
	a.statusMsg = T("sleep_timer_done")
	a.statusMsgExpiry = now.Add(statusMsgDuration)
}

// sleepTimerActive reports whether a sleep timer is currently armed.
func (a *App) sleepTimerActive() bool {
	return !a.sleepEnd.IsZero() || a.sleepEndOfTrackArmed()
}

// formatSleepRemaining renders d as a whole-minute countdown rounded up so a
// freshly armed 15-minute timer reads "15m" until the first minute elapses.
func formatSleepRemaining(d time.Duration) string {
	if d <= 0 {
		return "0m"
	}
	mins := int((d + time.Minute - 1) / time.Minute)
	return fmt.Sprintf("%dm", mins)
}

// sleepTimerChip returns the padded countdown text (" Sleep 14m ") for the
// active timer at now, or "" when no timer is armed.
func (a *App) sleepTimerChip(now time.Time) string {
	switch {
	case a.sleepEndOfTrackArmed():
		return " " + T("sleep_timer_chip_end") + " "
	case !a.sleepTimerActive():
		return ""
	}
	return " " + fmt.Sprintf(T("sleep_timer_chip"), formatSleepRemaining(a.sleepEnd.Sub(now))) + " "
}
