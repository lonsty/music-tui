package tui

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// chip8 command constants.
// chip8Command is a variable so tests can substitute a fake executable.
var chip8Command = "p2chip"

const (
	chip8DefaultSF2    = "nes"
	chip8DefaultFormat = "mp3"
	chip8Timeout       = 10 * time.Minute
)

// ── 8-bit chip mode ───────────────────────────────────────────────────────────

// resetChipState clears the transient 8-bit state and advances the chip
// generation so any in-flight conversion or crossfade result is discarded by
// Update.  Call it whenever the playing track changes or stops (track change,
// stop, natural end, track removed).  The converted-file cache (chipPath /
// chipOrigin) is kept because it is keyed by the source track path.
func (a *App) resetChipState() {
	a.chipMode = false
	a.chipBusy = false
	a.chipConverting = false
	a.chipGen++
}

// cmdToggleChip toggles the 8-bit conversion mode for the current track.
//
// State machine:
//   - chipBusy == true  → no-op (conversion or crossfade already in progress)
//   - chipMode == true  → crossfade back to the original track, clear chipMode
//   - chipMode == false → convert (if needed) then crossfade to 8-bit version
func (a *App) cmdToggleChip() tea.Cmd {
	// Locked — ignore repeat presses.
	if a.chipBusy {
		return nil
	}
	if a.currentTrack == nil || a.player == nil {
		return nil
	}

	a.chipBusy = true
	// chipConverting is set only when we actually invoke p2chip.
	// Cache-hit and crossfade-back paths leave it false.
	gen := a.chipGen

	if a.chipMode {
		// ── Turn off: crossfade back to original ──────────────────────────
		originPath := a.currentTrack.Path
		gainDB := replayGainForTrack(a.currentTrack, ActiveReplayGainMode())
		return func() tea.Msg {
			pos := a.player.Position()
			a.player.SetReplayGain(gainDB)
			applyActiveEQ(a.player)
			applyActiveSpeed(a.player)
			if err := a.player.CrossfadeTo(originPath, pos); err != nil {
				return chipCrossfadeDoneMsg{gen: gen, chipMode: true, err: err}
			}
			// State mutations happen in Update via chipCrossfadeDoneMsg,
			// not here — tea.Cmd goroutines must not write App fields directly.
			return chipCrossfadeDoneMsg{gen: gen, chipMode: false}
		}
	}

	// ── Turn on ───────────────────────────────────────────────────────────
	track := *a.currentTrack

	// Cache hit — crossfade immediately without re-converting.
	if a.chipOrigin == track.Path && a.chipPath != "" {
		cachedPath := a.chipPath
		gainDB := replayGainForTrack(a.currentTrack, ActiveReplayGainMode())
		return func() tea.Msg {
			pos := a.player.Position()
			a.player.SetReplayGain(gainDB)
			applyActiveEQ(a.player)
			applyActiveSpeed(a.player)
			if err := a.player.CrossfadeTo(cachedPath, pos); err != nil {
				return chipCrossfadeDoneMsg{gen: gen, chipMode: false, err: err}
			}
			return chipCrossfadeDoneMsg{gen: gen, chipMode: true}
		}
	}

	// No cache — run p2chip in the background.
	a.chipConverting = true
	outPath := filepath.Join(a.tmpDir, chip8CacheKey(track.Path, a.chip8Options)+"."+chip8DefaultFormat)
	extraOpts := a.chip8Options // capture before goroutine
	return func() tea.Msg {
		args := []string{track.Path, outPath, "--format", chip8DefaultFormat}
		if extraOpts != "" {
			parsed := shellSplit(extraOpts)
			args = append(args, parsed...)
		} else {
			args = append(args, "--sf2", chip8DefaultSF2)
		}
		// Use chip8Timeout so a stalled p2chip process doesn't block
		// the chip state forever.  The parent context is cancelled on app
		// exit so quitting stops the conversion immediately.
		parent := a.chipCtx
		if parent == nil {
			parent = context.Background()
		}
		ctx, cancel := context.WithTimeout(parent, chip8Timeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, chip8Command, args...)
		if err := cmd.Run(); err != nil {
			// A failed or cancelled run may have left a partial output file.
			_ = os.Remove(outPath)
			return chip8DoneMsg{gen: gen, err: fmt.Errorf("p2chip: %w", err)}
		}
		return chip8DoneMsg{gen: gen, originPath: track.Path, chipPath: outPath}
	}
}

// chip8CacheKey returns a short hex string derived from path and p2chip
// options, used as the cache file name for the converted 8-bit mp3.  Including
// the options keeps outputs produced with different soundfonts/parameters in
// separate files so they never overwrite each other.
func chip8CacheKey(path, extraOpts string) string {
	h := sha256.Sum256([]byte(path + "\x00" + extraOpts))
	return fmt.Sprintf("%x", h[:8])
}

// shellSplit splits a string into tokens the way a POSIX shell would,
// playlistUndoWindow is how long a removed playlist track can be restored.
const playlistUndoWindow = 5 * time.Second
