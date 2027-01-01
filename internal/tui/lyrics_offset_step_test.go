package tui

import (
	"fmt"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func restoreLyricsOffsetStep(t *testing.T) {
	t.Helper()
	old := ActiveLyricsOffsetStep()
	t.Cleanup(func() { setLyricsOffsetStep(old) })
}

func TestLyricsOffsetStepCyclePersistRestore(t *testing.T) {
	restoreLyricsOffsetStep(t)
	setLyricsOffsetStep(lyricsOffsetStep)
	if got := ActiveLyricsOffsetStep(); got != 500*time.Millisecond {
		t.Fatalf("default step = %v", got)
	}
	// Walk the preset cycle explicitly (starting from the default 500ms).
	var seen []string
	for i := 0; i < 5; i++ {
		a := testApp()
		a.cycleLyricsOffsetStep(time.Now())
		seen = append(seen, lyricsOffsetStepLabel(ActiveLyricsOffsetStep()))
	}
	want := []string{"1.0s", "2.0s", "0.1s", "0.25s", "0.5s"}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("cycle %d = %q, want %q (all %v)", i, seen[i], want[i], seen)
		}
	}
	if got := parseLyricsOffsetStep("bogus"); got != 500*time.Millisecond {
		t.Fatalf("parse bogus = %v", got)
	}
	if got := parseLyricsOffsetStep("10"); got != 50*time.Millisecond {
		t.Fatalf("parse clamp low = %v", got)
	}
	if got := parseLyricsOffsetStep("99999"); got != 5000*time.Millisecond {
		t.Fatalf("parse clamp high = %v", got)
	}
	if got := lyricsOffsetStepKey(1500 * time.Millisecond); got != "1500" {
		t.Fatalf("key = %q", got)
	}
	setLyricsOffsetStep(lyricsOffsetStep)
	applyGlobalPrefsMap(map[string]string{store.KeyLyricsOffsetStep: "250"})
	if got := ActiveLyricsOffsetStep(); got != 250*time.Millisecond {
		t.Fatalf("restored step = %v, want 250ms", got)
	}
	setLyricsOffsetStep(lyricsOffsetStep)
	applyGlobalPrefsMap(map[string]string{store.KeyLyricsOffsetStep: "garbage"})
	if got := ActiveLyricsOffsetStep(); got != 500*time.Millisecond {
		t.Fatalf("fallback step = %v, want 500ms", got)
	}
}

func TestLyricsOffsetUsesActiveStep(t *testing.T) {
	restoreLyricsOffsetStep(t)
	setLyricsOffsetStep(time.Second)
	a := testApp(library.Track{ID: "t1", Title: "one"})
	a.currentTrack = &a.tracks[0]
	a.lines = testLines()
	a.synced = true
	a.H, a.W = 30, 100
	a.handleKey(runeMsg("]"))
	if a.offset != time.Second {
		t.Fatalf("offset after ] = %v, want 1s", a.offset)
	}
	if a.statusMsg != fmt.Sprintf(T("lyrics_offset_status"), 1.0) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	a.handleKey(runeMsg("["))
	if a.offset != 0 {
		t.Fatalf("offset after [ = %v, want 0", a.offset)
	}
	// Fullscreen equivalent keys use the same step.
	setLyricsOffsetStep(250 * time.Millisecond)
	a.currentView = viewFullscreen
	a.handleFullscreenKey(runeMsg("."))
	if a.offset != 250*time.Millisecond {
		t.Fatalf("fullscreen . offset = %v, want 250ms", a.offset)
	}
	a.handleFullscreenKey(runeMsg(","))
	if a.offset != 0 {
		t.Fatalf("fullscreen , offset = %v, want 0", a.offset)
	}
}

func TestLyricsOffsetStepSettingsField(t *testing.T) {
	restoreLangIcons(t)
	restoreLyricsOffsetStep(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	setLyricsOffsetStep(lyricsOffsetStep)
	a, st := newSettingsTestApp(t)
	if got := settingsFieldLabel(settingsFieldLyricsOffsetStep); got != "Lyrics offset step" {
		t.Fatalf("label = %q", got)
	}
	if got := a.settingsFieldValueLabel(settingsFieldLyricsOffsetStep); got != "0.5s" {
		t.Fatalf("value = %q", got)
	}
	a.settingsActive = settingsFieldLyricsOffsetStep
	cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		_ = cmd
	}
	if got := ActiveLyricsOffsetStep(); got != time.Second {
		t.Fatalf("after Enter step = %v, want 1s", got)
	}
	raw, _ := st.GetSetting(store.KeyLyricsOffsetStep)
	if raw != "1000" {
		t.Fatalf("persisted lyrics_offset_step = %q, want 1000", raw)
	}
	if a.statusMsg != fmt.Sprintf(T("lyrics_offset_step_status"), "1.0s") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Searching by label matches the lyrics offset step field (the music
	// directory value also contains "s", so assert membership rather than
	// exclusivity here; the English label match is covered below).
	a.settingsQuery = "lyrics offset"
	found := false
	for _, f := range a.settingsFilteredFields() {
		if f == settingsFieldLyricsOffsetStep {
			found = true
		}
	}
	if !found {
		t.Fatalf("filtered fields = %v, missing lyrics offset step", a.settingsFilteredFields())
	}
	// Render shows the field with its current value.
	a.settingsQuery = ""
	a.W, a.H = 110, 60
	a.activeOvl = overlaySettings
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !containsStr(out, "Lyrics offset step") || !containsStr(out, "1.0s") {
		t.Fatalf("settings render missing lyrics offset step:\n%s", out)
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
