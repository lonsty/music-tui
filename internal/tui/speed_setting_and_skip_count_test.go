package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestPlaybackSpeedSettingCyclesPresets(t *testing.T) {
	setActiveSpeed(1)
	t.Cleanup(func() { setActiveSpeed(1) })
	a := skipTestApp()
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldPlaybackSpeed
	// Current 1.0 is a preset: moves to the next preset in order.
	want := []float64{1.2, 1.5, 2.0, 0.5, 0.8, 1.0}
	for _, w := range want {
		a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
		if got := ActiveSpeed(); got != w {
			t.Fatalf("speed = %v, want %v", got, w)
		}
		if a.statusMsg != fmt.Sprintf(T("speed_status"), w) {
			t.Fatalf("status = %q", a.statusMsg)
		}
	}
	// Non-preset value jumps to the first preset.
	setActiveSpeed(1.4)
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if got := ActiveSpeed(); got != 0.5 {
		t.Fatalf("non-preset cycle = %v, want 0.5", got)
	}
}

func TestQueueOverlaySkipCountChip(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := &App{
		W: 100, H: 30,
		PlaybackState: PlaybackState{volume: 0.8},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.tracks = []library.Track{
		{ID: "a", Title: "Short", Artist: "Art"},
		{ID: "b", Title: "Long", Artist: "Art"},
	}
	a.ids = []string{"a", "b"}
	a.rebuildTrackPos()
	a.setQueueSkipped("a", true)
	a.setQueueSkipped("b", true)
	out := a.renderQueueOverlay()
	if !strings.Contains(out, "⊘ 2") {
		t.Fatalf("queue overlay missing skip count chip:\n%s", out)
	}
	if a.queueSkippedVisibleCount() != 2 {
		t.Fatalf("visible skipped = %d, want 2", a.queueSkippedVisibleCount())
	}
	// Filter to the unskipped title only: chip disappears.
	a.setQueueSkipped("b", false)
	a.searchInput.SetValue("long")
	a.applyQueueFilter()
	out = a.renderQueueOverlay()
	if strings.Contains(out, "⊘ 1") {
		t.Fatalf("filtered overlay shows hidden skip count:\n%s", out)
	}
	if a.queueSkippedVisibleCount() != 0 {
		t.Fatalf("filtered visible skipped = %d, want 0", a.queueSkippedVisibleCount())
	}
	a.clearQueueFilter()
	out = a.renderQueueOverlay()
	if !strings.Contains(out, "⊘ 1") {
		t.Fatalf("overlay missing single skip chip:\n%s", out)
	}
	// Clearing the last marker hides the chip entirely.
	a.setQueueSkipped("a", false)
	out = a.renderQueueOverlay()
	if strings.Contains(out, "⊘ 1") {
		t.Fatalf("overlay kept skip chip without markers:\n%s", out)
	}
}
