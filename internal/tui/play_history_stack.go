package tui

import (
	"time"
)

// playHistoryLimit caps the number of previous-track IDs kept for p.
const playHistoryLimit = 50

// prevRestartThreshold: pressing p after this much playback restarts the
// current track instead of navigating back.
const prevRestartThreshold = 3 * time.Second

// pushPlayHistory records id as the previously playing track.  Empty IDs and
// repeats of the newest entry are ignored; the stack keeps the newest
// playHistoryLimit entries.
func (a *App) pushPlayHistory(id string) {
	if id == "" {
		return
	}
	if n := len(a.playHistory); n > 0 && a.playHistory[n-1] == id {
		return
	}
	if len(a.playHistory) >= playHistoryLimit {
		copy(a.playHistory, a.playHistory[1:])
		a.playHistory = a.playHistory[:len(a.playHistory)-1]
	}
	a.playHistory = append(a.playHistory, id)
}

// popPlayHistory removes and returns the newest history ID that still exists
// in the library, dropping IDs no longer present.  Returns "" when empty.
func (a *App) popPlayHistory() string {
	for len(a.playHistory) > 0 {
		n := len(a.playHistory)
		id := a.playHistory[n-1]
		a.playHistory = a.playHistory[:n-1]
		if len(a.playHistory) == 0 {
			a.playHistory = nil
		}
		if id != "" && a.findTrackByID(id) != nil {
			return id
		}
	}
	return ""
}
