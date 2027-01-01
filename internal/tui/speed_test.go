package tui

import (
	"fmt"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestSpeedKeysCycleClampAndReset(t *testing.T) {
	setActiveSpeed(1)
	t.Cleanup(func() { setActiveSpeed(1) })
	a := testApp()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("}"), a); !ok || got != actionSpeedUp {
		t.Fatalf("} resolved to %q, want playback.speed_up", got)
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("{"), a); !ok || got != actionSpeedDown {
		t.Fatalf("{ resolved to %q, want playback.speed_down", got)
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("|"), a); !ok || got != actionSpeedReset {
		t.Fatalf("| resolved to %q, want playback.speed_reset", got)
	}
	a.handleKey(runeMsg("}"))
	if got := ActiveSpeed(); got != 1.1 {
		t.Fatalf("speed after } = %v, want 1.1", got)
	}
	if a.statusMsg != fmt.Sprintf(T("speed_status"), 1.1) {
		t.Fatalf("status = %q, want speed notice", a.statusMsg)
	}
	// Clamp at the top and bottom of the range.
	for i := 0; i < 30; i++ {
		a.handleKey(runeMsg("}"))
	}
	if got := ActiveSpeed(); got != 2.0 {
		t.Fatalf("clamped high speed = %v, want 2.0", got)
	}
	for i := 0; i < 40; i++ {
		a.handleKey(runeMsg("{"))
	}
	if got := ActiveSpeed(); got != 0.5 {
		t.Fatalf("clamped low speed = %v, want 0.5", got)
	}
	// Reset returns to 1.0.
	a.handleKey(runeMsg("|"))
	if got := ActiveSpeed(); got != 1.0 {
		t.Fatalf("speed after reset = %v, want 1.0", got)
	}
	a.handleKey(runeMsg("}"))
	// Persisted through saveSession.
	a.handleKey(runeMsg("}"))
	if got := ActiveSpeed(); got != 1.2 {
		t.Fatalf("speed = %v, want 1.2", got)
	}
}

func TestSpeedPersistAndRestore(t *testing.T) {
	setActiveSpeed(1)
	t.Cleanup(func() { setActiveSpeed(1) })
	a := testApp()
	a.handleKey(runeMsg("}"))
	a.handleKey(runeMsg("}"))
	a.handleKey(runeMsg("}"))
	if got := ActiveSpeed(); got != 1.3 {
		t.Fatalf("speed = %v, want 1.3", got)
	}
	if got := speedKeyText(ActiveSpeed()); got != "1.30" {
		t.Fatalf("key text = %q", got)
	}
	// parsePlaybackSpeed round-trips and clamps invalid values.
	if got := parsePlaybackSpeed("1.30"); got != 1.3 {
		t.Fatalf("parsed = %v, want 1.3", got)
	}
	if got := parsePlaybackSpeed("nope"); got != 1 {
		t.Fatalf("invalid parsed = %v, want 1", got)
	}
	if got := parsePlaybackSpeed("9"); got != 2 {
		t.Fatalf("high parsed = %v, want 2", got)
	}
	setActiveSpeed(1)
	applyGlobalPrefsMap(map[string]string{store.KeyPlaybackSpeed: "0.80"})
	if got := ActiveSpeed(); got != 0.8 {
		t.Fatalf("restored = %v, want 0.8", got)
	}
	// Applying the global preference also pushes to a nil player safely.
	applyActiveSpeed(nil)
}
