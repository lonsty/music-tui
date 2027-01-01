package tui

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

// Thresholds for per-track resume positions.
const (
	// resumeMinPosition is the smallest saved position that triggers a resume;
	// shorter positions restart from the beginning.
	resumeMinPosition = 5 * time.Second
	// resumeEndMargin: positions within this margin of the end are treated as
	// finished and cleared instead of resumed.
	resumeEndMargin = 3 * time.Second
	// resumeFlushInterval is the minimum time between periodic position saves.
	resumeFlushInterval = 5 * time.Second
)

var resumeMemoryOn atomic.Bool

func init() { resumeMemoryOn.Store(true) }

// ActiveResumeMemory reports whether per-track resume positions are enabled.
func ActiveResumeMemory() bool { return resumeMemoryOn.Load() }

// setResumeMemory toggles per-track resume positions.
func setResumeMemory(on bool) { resumeMemoryOn.Store(on) }

// resumeMemoryKey returns the settings-DB string for on.
func resumeMemoryKey(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// parseResumeMemory maps a persisted value to the enabled flag.  Missing or
// unknown values enable resume memory.
func parseResumeMemory(s string) bool {
	return s != "off"
}

// resumeMemoryDisplayLabel returns the localised on/off label.
func resumeMemoryDisplayLabel(on bool) string {
	if on {
		return T("resume_memory_on")
	}
	return T("resume_memory_off")
}

// cycleResumeMemory flips the setting, shows a status message and returns the
// new value.
func (a *App) cycleResumeMemory(now time.Time) bool {
	next := !ActiveResumeMemory()
	setResumeMemory(next)
	a.statusMsg = fmt.Sprintf(T("resume_memory_status"), resumeMemoryDisplayLabel(next))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return next
}

// resumePositionFor returns the saved resume position for track under the
// active setting: zero when disabled, no store, no row, shorter than
// resumeMinPosition, or within resumeEndMargin of the track's end (such a
// row is cleared so the track starts fresh next time).
func (a *App) resumePositionFor(track library.Track) time.Duration {
	if a.st == nil || track.ID == "" || !ActiveResumeMemory() {
		return 0
	}
	ms, ok, err := a.st.ResumePosition(track.ID)
	if err != nil || !ok || ms <= 0 {
		return 0
	}
	pos := time.Duration(ms) * time.Millisecond
	dur := track.Duration
	if pos < resumeMinPosition {
		return 0
	}
	if dur > 0 && (pos >= dur-resumeEndMargin || pos*100 >= dur*97) {
		_ = a.st.ClearResumePosition(track.ID)
		return 0
	}
	return pos
}

// flushResumePosition records the current playback position for the playing
// track in the store.  It requires an attached store, a player in the
// playing or paused state and a current library track whose path matches the
// library entry (chip-mode cached copies are skipped).  Positions at or past
// the end margin clear the saved row.  When periodic is true the write is
// throttled to resumeFlushInterval since the last save.
func (a *App) flushResumePosition(periodic bool) {
	if a.st == nil || a.player == nil || a.currentTrack == nil {
		return
	}
	if !ActiveResumeMemory() {
		return
	}
	track := a.currentTrack
	if track.ID == "" || a.trackByID(track.ID) == nil {
		return // not a library track (e.g. a chip-mode temporary copy)
	}
	state := a.player.State()
	if state != audio.StatePlaying && state != audio.StatePaused {
		return
	}
	if periodic && !a.lastResumeFlush.IsZero() && time.Since(a.lastResumeFlush) < resumeFlushInterval {
		return
	}
	pos := a.player.Position()
	dur := a.player.Duration()
	if dur <= 0 {
		dur = track.Duration
	}
	if pos < 0 {
		return
	}
	if a.suppressResumeFlush {
		if pos >= resumeMinPosition {
			a.suppressResumeFlush = false
		} else {
			return
		}
	}
	a.lastResumeFlush = time.Now()
	if dur > 0 && (pos >= dur-resumeEndMargin || pos*100 >= dur*97) {
		_ = a.st.ClearResumePosition(track.ID)
		return
	}
	if pos < resumeMinPosition {
		// Too early to resume from: drop any stale saved row.
		_ = a.st.ClearResumePosition(track.ID)
		return
	}
	_ = a.st.SaveResumePosition(track.ID, pos.Milliseconds())
}
