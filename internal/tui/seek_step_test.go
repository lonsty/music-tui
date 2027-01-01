package tui

import (
	"fmt"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func TestSeekStepCyclePersistRestore(t *testing.T) {
	setSeekStep(defaultSeekStep)
	t.Cleanup(func() { setSeekStep(defaultSeekStep) })
	if got := ActiveSeekStep(); got != 5*time.Second {
		t.Fatalf("default seek step = %v, want 5s", got)
	}
	a := testApp()
	a.settingsActive = settingsFieldSeekStep
	for _, want := range []time.Duration{10 * time.Second, 15 * time.Second, 30 * time.Second, 60 * time.Second, 1 * time.Second, 5 * time.Second} {
		a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
		if got := ActiveSeekStep(); got != want {
			t.Fatalf("cycle -> %v, want %v", got, want)
		}
	}
	if got := fmt.Sprintf(T("seek_step_status"), "5s"); a.statusMsg != got {
		t.Fatalf("status = %q, want %q", a.statusMsg, got)
	}
	// Persist + restore through the global preference map.
	if got := seekStepKey(15 * time.Second); got != "15" {
		t.Fatalf("seekStepKey = %q", got)
	}
	if got := parseSeekStep("30"); got != 30*time.Second {
		t.Fatalf("parseSeekStep(30) = %v", got)
	}
	if got := parseSeekStep("bogus"); got != 5*time.Second {
		t.Fatalf("parseSeekStep(bogus) = %v", got)
	}
	setSeekStep(defaultSeekStep)
	applyGlobalPrefsMap(map[string]string{store.KeySeekStep: "30"})
	if got := ActiveSeekStep(); got != 30*time.Second {
		t.Fatalf("restored seek step = %v, want 30s", got)
	}
}

func TestSeekActionsUseActiveSeekStep(t *testing.T) {
	setSeekStep(10 * time.Second)
	t.Cleanup(func() { setSeekStep(defaultSeekStep) })
	a := testApp()
	cmd := a.handleKey(runeMsg(">"))
	if cmd == nil {
		t.Fatal("> returned nil command")
	}
	if msg, ok := cmd().(seekDoneMsg); ok {
		if msg.pos != 10*time.Second {
			t.Fatalf("seek forward pos = %v, want 10s", msg.pos)
		}
	}
}
