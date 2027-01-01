package tui

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

// replayGainMode selects which ReplayGain tag (if any) is applied on playback.
type replayGainMode int

const (
	replayGainOff replayGainMode = iota
	replayGainTrack
	replayGainAlbum
	replayGainModeCount // sentinel — must be last
)

var activeReplayGainMode atomic.Int32

// replayGainModeKey returns the settings-DB string for a replayGainMode value.
func replayGainModeKey(m replayGainMode) string {
	switch m {
	case replayGainTrack:
		return "track"
	case replayGainAlbum:
		return "album"
	default:
		return "off"
	}
}

// parseReplayGainMode converts a DB string back to a replayGainMode value.
// Unknown or empty strings map to replayGainOff.
func parseReplayGainMode(s string) replayGainMode {
	switch s {
	case "track":
		return replayGainTrack
	case "album":
		return replayGainAlbum
	default:
		return replayGainOff
	}
}

// replayGainModeDisplayLabel returns the localised label shown in the
// settings overlay value column.
func replayGainModeDisplayLabel(m replayGainMode) string {
	switch m {
	case replayGainTrack:
		return T("replay_gain_track")
	case replayGainAlbum:
		return T("replay_gain_album")
	default:
		return T("replay_gain_off")
	}
}

// ActiveReplayGainMode returns the process-wide ReplayGain mode.
func ActiveReplayGainMode() replayGainMode { return replayGainMode(activeReplayGainMode.Load()) }

// setReplayGainMode changes the process-wide ReplayGain mode.
func setReplayGainMode(m replayGainMode) {
	if m < 0 || m >= replayGainModeCount {
		m = replayGainOff
	}
	activeReplayGainMode.Store(int32(m))
}

// replayGainForTrack returns the dB offset applied for t under mode m.
func replayGainForTrack(t *library.Track, m replayGainMode) float64 {
	if t == nil {
		return 0
	}
	switch m {
	case replayGainTrack:
		return t.ReplayGainDB
	case replayGainAlbum:
		return t.ReplayAlbumGainDB
	default:
		return 0
	}
}

// applyReplayGainForTrack pushes the active track's ReplayGain offset to the
// player (a no-op without a player).
func (a *App) applyReplayGainForTrack(t *library.Track) {
	if a.player == nil {
		return
	}
	a.player.SetReplayGain(replayGainForTrack(t, ActiveReplayGainMode()))
}

// cycleReplayGainMode advances the ReplayGain mode and shows a localised
// status message for two seconds.
func (a *App) cycleReplayGainMode(now time.Time) replayGainMode {
	next := (ActiveReplayGainMode() + 1) % replayGainModeCount
	setReplayGainMode(next)
	a.statusMsg = fmt.Sprintf(T("replay_gain_status"), replayGainModeDisplayLabel(next))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return next
}
