package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func restoreEQ(t *testing.T) {
	t.Helper()
	old := ActiveEQPreset()
	t.Cleanup(func() { setEQPreset(old) })
}

func TestEQPresetCycleKeysAndGains(t *testing.T) {
	restoreEQ(t)
	setEQPreset(eqFlat)
	SetLang(LangEN)
	defer SetLang(LangEN)
	want := []struct {
		key  string
		lab  string
		gain [3]float64
	}{
		{"bass", "Bass boost", [3]float64{4, 0, -1}},
		{"treble", "Treble boost", [3]float64{0, 0, 4}},
		{"vocal", "Vocal", [3]float64{-1, 3, 1}},
		{"rock", "Rock", [3]float64{3, -1, 2}},
		{"flat", "Flat", [3]float64{0, 0, 0}},
	}
	for i, w := range want {
		next := (ActiveEQPreset() + 1) % eqPresetCount
		setEQPreset(next)
		if got := eqPresetKey(ActiveEQPreset()); got != w.key {
			t.Fatalf("step %d: key = %q, want %q", i, got, w.key)
		}
		if got := parseEQPreset(w.key); got != ActiveEQPreset() {
			t.Fatalf("parseEQPreset(%q) = %v", w.key, got)
		}
		if got := eqPresetDisplayLabel(ActiveEQPreset()); got != w.lab {
			t.Fatalf("step %d: label = %q, want %q", i, got, w.lab)
		}
		if eqPresetGains[ActiveEQPreset()] != w.gain {
			t.Fatalf("step %d: gains = %v, want %v", i, eqPresetGains[ActiveEQPreset()], w.gain)
		}
		p := &audio.Player{}
		applyActiveEQ(p)
		l, m, h := p.EQ()
		if l != w.gain[0] || m != w.gain[1] || h != w.gain[2] {
			t.Fatalf("step %d: player gains = %v/%v/%v", i, l, m, h)
		}
	}
	if parseEQPreset("") != eqFlat || parseEQPreset("bogus") != eqFlat {
		t.Fatal("unknown preset should fall back to flat")
	}
	setEQPreset(eqPreset(99))
	if ActiveEQPreset() != eqFlat {
		t.Fatal("out-of-range preset should fall back to flat")
	}
}

func TestSettingsEQFieldCyclesPersistsRenders(t *testing.T) {
	restoreEQ(t)
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	setEQPreset(eqFlat)

	a, st := newSettingsTestApp(t)
	a.W, a.H = 100, 48
	a.settingsActive = settingsFieldEQ
	a.player = &audio.Player{}

	out := a.renderSettingsOverlay()
	if !strings.Contains(out, T("settings_eq_label")) || !strings.Contains(out, "Flat") {
		t.Fatalf("settings overlay missing EQ row:\n%s", auditANSI.ReplaceAllString(out, ""))
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter}) // bass
	if ActiveEQPreset() != eqBass {
		t.Fatalf("preset = %v, want bass", ActiveEQPreset())
	}
	if got, _ := st.GetSetting(store.KeyEQPreset); got != "bass" {
		t.Fatalf("persisted = %q, want bass", got)
	}
	if l, m, h := a.player.EQ(); l != 4 || m != 0 || h != -1 {
		t.Fatalf("player EQ = %v/%v/%v, want 4/0/-1", l, m, h)
	}
	if !strings.Contains(a.statusMsg, "Bass boost") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if !a.statusMsgExpiry.After(time.Now()) {
		t.Fatal("status expiry not set")
	}
	out = a.renderSettingsOverlay()
	if !strings.Contains(out, "Bass boost") {
		t.Fatalf("overlay missing Bass boost:\n%s", auditANSI.ReplaceAllString(out, ""))
	}
	for i := 0; i < 4; i++ {
		a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if ActiveEQPreset() != eqFlat {
		t.Fatalf("preset after wrap = %v, want flat", ActiveEQPreset())
	}
	if got, _ := st.GetSetting(store.KeyEQPreset); got != "flat" {
		t.Fatalf("persisted after wrap = %q, want flat", got)
	}
}

func TestApplyGlobalPrefsRestoresEQPreset(t *testing.T) {
	restoreEQ(t)
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{store.KeyEQPreset: "rock"}); err != nil {
		t.Fatal(err)
	}
	applyGlobalPrefs(st)
	if ActiveEQPreset() != eqRock {
		t.Fatalf("preset = %v, want rock", ActiveEQPreset())
	}
	if err := st.SetSetting(store.KeyEQPreset, "nonsense"); err != nil {
		t.Fatal(err)
	}
	setEQPreset(eqVocal)
	applyGlobalPrefs(st)
	if ActiveEQPreset() != eqFlat {
		t.Fatalf("unknown preset = %v, want flat", ActiveEQPreset())
	}
	if _, err := st.DeleteSettings(store.KeyEQPreset); err != nil {
		t.Fatal(err)
	}
	setEQPreset(eqRock)
	applyGlobalPrefs(st)
	if ActiveEQPreset() != eqFlat {
		t.Fatalf("missing preset = %v, want flat", ActiveEQPreset())
	}
}

func TestSaveSessionPersistsEQPreset(t *testing.T) {
	restoreEQ(t)
	st := openSettingsStore(t)
	setEQPreset(eqVocal)
	a := &App{st: st, activeTab: tabLocal}
	a.saveSession()
	got, err := st.GetSetting(store.KeyEQPreset)
	if err != nil || got != "vocal" {
		t.Fatalf("saved = %q (%v), want vocal", got, err)
	}
}

func TestPlayTrackAppliesEQPreset(t *testing.T) {
	restoreEQ(t)
	setEQPreset(eqRock)
	a := &App{player: &audio.Player{}}
	_ = a.cmdPlayTrackValueAuto(library.Track{ID: "t1", Path: "/missing.mp3"}, false)()
	if l, m, h := a.player.EQ(); l != 3 || m != -1 || h != 2 {
		t.Fatalf("EQ after play command = %v/%v/%v, want 3/-1/2", l, m, h)
	}
}
