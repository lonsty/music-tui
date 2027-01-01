package tui

import (
	"fmt"
	"math"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func TestVolumeStepCyclePersistRestore(t *testing.T) {
	setVolumeStep(defaultVolumeStep)
	t.Cleanup(func() { setVolumeStep(defaultVolumeStep) })
	if got := ActiveVolumeStep(); math.Abs(got-0.1) > 1e-9 {
		t.Fatalf("default volume step = %v, want 0.1", got)
	}
	a := testApp()
	a.settingsActive = settingsFieldVolumeStep
	for _, want := range []float64{0.15, 0.20, 0.25, 0.05, 0.10} {
		a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
		if got := ActiveVolumeStep(); math.Abs(got-want) > 1e-9 {
			t.Fatalf("cycle -> %v, want %v", got, want)
		}
	}
	if got := fmt.Sprintf(T("volume_step_status"), "10%"); a.statusMsg != got {
		t.Fatalf("status = %q, want %q", a.statusMsg, got)
	}
	if got := volumeStepKey(0.15); got != "0.15" {
		t.Fatalf("volumeStepKey = %q", got)
	}
	if got := parseVolumeStep("0.20"); math.Abs(got-0.2) > 1e-9 {
		t.Fatalf("parseVolumeStep(0.20) = %v", got)
	}
	if got := parseVolumeStep("bogus"); math.Abs(got-0.1) > 1e-9 {
		t.Fatalf("parseVolumeStep(bogus) = %v", got)
	}
	setVolumeStep(defaultVolumeStep)
	applyGlobalPrefsMap(map[string]string{store.KeyVolumeStep: "0.20"})
	if got := ActiveVolumeStep(); math.Abs(got-0.2) > 1e-9 {
		t.Fatalf("restored volume step = %v, want 0.2", got)
	}
}

func TestVolumeActionsUseActiveVolumeStep(t *testing.T) {
	setVolumeStep(0.2)
	t.Cleanup(func() { setVolumeStep(defaultVolumeStep) })
	a := testApp()
	a.volume = 1.0
	a.handleKey(runeMsg("-"))
	if math.Abs(a.volume-0.8) > 1e-9 {
		t.Fatalf("volume after - = %v, want 0.8", a.volume)
	}
	a.handleKey(runeMsg("+"))
	if math.Abs(a.volume-1.0) > 1e-9 {
		t.Fatalf("volume after + = %v, want 1.0", a.volume)
	}
}
