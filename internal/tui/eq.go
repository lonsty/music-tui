package tui

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/lonsty/music-tui/internal/audio"
)

// eqPreset identifies one named equalizer preset.
type eqPreset int

const (
	eqFlat eqPreset = iota
	eqBass
	eqTreble
	eqVocal
	eqRock
	eqPresetCount // sentinel — must be last
)

// eqPresetGains lists the (low, mid, high) dB gains for each preset, in the
// same order as the eqPreset constants.
var eqPresetGains = [eqPresetCount][3]float64{
	eqFlat:   {0, 0, 0},
	eqBass:   {4, 0, -1},
	eqTreble: {0, 0, 4},
	eqVocal:  {-1, 3, 1},
	eqRock:   {3, -1, 2},
}

var activeEQPreset atomic.Int32

// eqPresetKey returns the settings-DB string for p.
func eqPresetKey(p eqPreset) string {
	switch p {
	case eqBass:
		return "bass"
	case eqTreble:
		return "treble"
	case eqVocal:
		return "vocal"
	case eqRock:
		return "rock"
	default:
		return "flat"
	}
}

// parseEQPreset converts a persisted string back to an eqPreset; unknown or
// empty values map to flat.
func parseEQPreset(s string) eqPreset {
	switch s {
	case "bass":
		return eqBass
	case "treble":
		return eqTreble
	case "vocal":
		return eqVocal
	case "rock":
		return eqRock
	default:
		return eqFlat
	}
}

// eqPresetDisplayLabel returns the localised preset name.
func eqPresetDisplayLabel(p eqPreset) string {
	switch p {
	case eqBass:
		return T("eq_bass")
	case eqTreble:
		return T("eq_treble")
	case eqVocal:
		return T("eq_vocal")
	case eqRock:
		return T("eq_rock")
	default:
		return T("eq_flat")
	}
}

// ActiveEQPreset returns the process-wide equalizer preset.
func ActiveEQPreset() eqPreset { return eqPreset(activeEQPreset.Load()) }

// setEQPreset changes the process-wide equalizer preset.
func setEQPreset(p eqPreset) {
	if p < 0 || p >= eqPresetCount {
		p = eqFlat
	}
	activeEQPreset.Store(int32(p))
}

// applyEQPreset pushes preset p's gains to the player (a no-op without one).
func applyEQPreset(player *audio.Player, p eqPreset) {
	if player == nil {
		return
	}
	g := eqPresetGains[p]
	player.SetEQ(g[0], g[1], g[2])
}

// applyActiveEQ pushes the active preset's gains to the player.
func applyActiveEQ(player *audio.Player) {
	applyEQPreset(player, ActiveEQPreset())
}

// cycleEQPreset advances the preset, shows a status message and returns it.
func (a *App) cycleEQPreset(now time.Time) eqPreset {
	next := (ActiveEQPreset() + 1) % eqPresetCount
	setEQPreset(next)
	applyActiveEQ(a.player)
	a.statusMsg = fmt.Sprintf(T("eq_status"), eqPresetDisplayLabel(next))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return next
}
