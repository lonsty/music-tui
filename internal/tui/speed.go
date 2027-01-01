package tui

import (
	"fmt"
	"math"
	"strconv"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/store"
)

const speedStep = 0.1

// playbackSpeedPresets lists the selectable Speed settings-field presets in
// order.
var playbackSpeedPresets = [...]float64{0.5, 0.8, 1.0, 1.2, 1.5, 2.0}

// activePlaybackSpeed is the process-wide playback speed multiplier, stored
// atomically like the equalizer preset and ReplayGain mode.
var activePlaybackSpeed atomic.Int64

// ActiveSpeed returns the process-wide playback speed multiplier (1.0 when
// set to the default).
func ActiveSpeed() float64 {
	bits := activePlaybackSpeed.Load()
	if bits == 0 {
		return 1
	}
	return math.Float64frombits(uint64(bits))
}

// setActiveSpeed stores the process-wide playback speed multiplier.
func setActiveSpeed(v float64) {
	activePlaybackSpeed.Store(int64(math.Float64bits(clampSpeed(v))))
}

// parsePlaybackSpeed parses a persisted speed string; unknown or invalid
// values fall back to 1.0.
func parsePlaybackSpeed(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 {
		return 1
	}
	return clampSpeed(v)
}

func speedKeyText(v float64) string { return fmt.Sprintf("%.2f", v) }

// speedChipText returns the persistent status-bar badge text (" 1.5x ") when
// the active speed differs from 1.0x, or "" at normal speed.
func speedChipText() string {
	v := ActiveSpeed()
	if v == 1 {
		return ""
	}
	return fmt.Sprintf(" %.1fx ", v)
}

// applyActiveSpeed pushes the process-wide speed to the player.
func applyActiveSpeed(player *audio.Player) {
	if player == nil {
		return
	}
	player.SetSpeed(ActiveSpeed())
}

func (a *App) ActiveSpeed() float64 { return ActiveSpeed() }

func (a *App) setSpeed(v float64, now time.Time) {
	v = clampSpeed(v)
	setActiveSpeed(v)
	applyActiveSpeed(a.player)
	a.statusMsg = fmt.Sprintf(T("speed_status"), v)
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	if a.st != nil {
		a.saveSetting(store.KeyPlaybackSpeed, speedKeyText(v))
	}
}

func clampSpeed(v float64) float64 {
	if v < audio.MinSpeed {
		return audio.MinSpeed
	}
	if v > audio.MaxSpeed {
		return audio.MaxSpeed
	}
	// Snap to one decimal to avoid floating-point drift from repeated steps.
	return float64(int(v*10+0.5)) / 10
}

func (a *App) cycleSpeed(delta float64, now time.Time) tea.Cmd {
	a.setSpeed(ActiveSpeed()+delta, now)
	return nil
}

// cyclePlaybackSpeedPreset advances ActiveSpeed to the next preset in
// playbackSpeedPresets (wrapping to the first), applies it, persists it and
// shows the speed status notice.  A current value that is not a preset moves
// to the first preset.  It returns the new speed.
func (a *App) cyclePlaybackSpeedPreset(now time.Time) float64 {
	cur := ActiveSpeed()
	next := playbackSpeedPresets[0]
	for i, p := range playbackSpeedPresets {
		if p == cur {
			next = playbackSpeedPresets[(i+1)%len(playbackSpeedPresets)]
			break
		}
	}
	a.setSpeed(next, now)
	return next
}

func (a *App) resetSpeed(now time.Time) tea.Cmd {
	a.setSpeed(1, now)
	return nil
}
