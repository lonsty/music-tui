package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSpeedChipTextAndStatusBar(t *testing.T) {
	setActiveSpeed(1)
	t.Cleanup(func() { setActiveSpeed(1) })
	if got := speedChipText(); got != "" {
		t.Fatalf("speedChipText at 1.0 = %q, want empty", got)
	}
	a := testApp()
	a.W, a.H = 120, 30
	badge := func() string {
		out := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
		return out
	}
	if strings.Contains(badge(), "1.5x") {
		t.Fatalf("status bar shows speed chip at 1.0: %q", badge())
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("}")})
	switch {
	case ActiveSpeed() < 1.09 || ActiveSpeed() > 1.11:
		t.Fatalf("speed = %v, want 1.1", ActiveSpeed())
	}
	if got := speedChipText(); got != " 1.1x " {
		t.Fatalf("speedChipText = %q, want \" 1.1x \"", got)
	}
	// The transient status message fades, but the chip remains.
	a.statusMsg = ""
	if !strings.Contains(badge(), "1.1x") {
		t.Fatalf("status bar missing speed chip: %q", badge())
	}
	// Reset hides the chip.
	a.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("|")})
	a.statusMsg = ""
	if got := speedChipText(); got != "" {
		t.Fatalf("speedChipText after reset = %q", got)
	}
	if strings.Contains(badge(), "1.1x") {
		t.Fatalf("status bar still shows speed chip after reset: %q", badge())
	}
}

func TestSpeedChipDroppedOnNarrowTerminal(t *testing.T) {
	setActiveSpeed(1.5)
	t.Cleanup(func() { setActiveSpeed(1) })
	a := testApp()
	a.W, a.H = 48, 20
	out := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if strWidth(out) > a.W {
		t.Fatalf("status bar width %d exceeds terminal width %d: %q", strWidth(out), a.W, out)
	}
}
