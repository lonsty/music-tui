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

func restoreReplayGain(t *testing.T) {
	t.Helper()
	old := ActiveReplayGainMode()
	t.Cleanup(func() { setReplayGainMode(old) })
}

func TestReplayGainModeCycleAndKeys(t *testing.T) {
	restoreReplayGain(t)
	setReplayGainMode(replayGainOff)
	wantKeys := []string{"track", "album", "off"}
	wantLab := []string{"Track", "Album", "Off"}
	SetLang(LangEN)
	defer SetLang(LangEN)
	for i, key := range wantKeys {
		next := (ActiveReplayGainMode() + 1) % replayGainModeCount
		setReplayGainMode(next)
		if got := replayGainModeKey(ActiveReplayGainMode()); got != key {
			t.Fatalf("step %d: key = %q, want %q", i, got, key)
		}
		if got := parseReplayGainMode(key); got != ActiveReplayGainMode() {
			t.Fatalf("parseReplayGainMode(%q) = %v, want %v", key, got, ActiveReplayGainMode())
		}
		if got := replayGainModeDisplayLabel(ActiveReplayGainMode()); got != wantLab[i] {
			t.Fatalf("step %d: label = %q, want %q", i, got, wantLab[i])
		}
	}
	if parseReplayGainMode("") != replayGainOff || parseReplayGainMode("bogus") != replayGainOff {
		t.Fatal("unknown mode should fall back to off")
	}
	setReplayGainMode(replayGainMode(99))
	if ActiveReplayGainMode() != replayGainOff {
		t.Fatal("out-of-range mode should fall back to off")
	}
}

func TestReplayGainForTrack(t *testing.T) {
	tr := &library.Track{ReplayGainDB: -6.5, ReplayAlbumGainDB: -5}
	if got := replayGainForTrack(tr, replayGainOff); got != 0 {
		t.Errorf("off = %v, want 0", got)
	}
	if got := replayGainForTrack(tr, replayGainTrack); got != -6.5 {
		t.Errorf("track = %v, want -6.5", got)
	}
	if got := replayGainForTrack(tr, replayGainAlbum); got != -5 {
		t.Errorf("album = %v, want -5", got)
	}
	if got := replayGainForTrack(nil, replayGainTrack); got != 0 {
		t.Errorf("nil track = %v, want 0", got)
	}
}

func TestSettingsReplayGainFieldCyclesPersistsAndRenders(t *testing.T) {
	restoreReplayGain(t)
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	setReplayGainMode(replayGainOff)

	a, st := newSettingsTestApp(t)
	a.W, a.H = 100, 44
	a.settingsActive = settingsFieldReplayGain
	a.player = &audio.Player{}
	a.currentTrack = &library.Track{ID: "t1", ReplayGainDB: -6.5, ReplayAlbumGainDB: -5}

	out := a.renderSettingsOverlay()
	if !strings.Contains(out, T("settings_replay_gain_label")) || !strings.Contains(out, "Off") {
		t.Fatalf("settings overlay missing ReplayGain row:\n%s", auditANSI.ReplaceAllString(out, ""))
	}

	// Enter cycles Off → Track → Album → Off, persists and updates status.
	steps := []struct {
		mode  replayGainMode
		key   string
		label string
		gain  float64
	}{
		{replayGainTrack, "track", "Track", -6.5},
		{replayGainAlbum, "album", "Album", -5},
		{replayGainOff, "off", "Off", 0},
	}
	for i, s := range steps {
		a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
		if ActiveReplayGainMode() != s.mode {
			t.Fatalf("step %d: mode = %v, want %v", i, ActiveReplayGainMode(), s.mode)
		}
		if got, _ := st.GetSetting(store.KeyReplayGainMode); got != s.key {
			t.Fatalf("step %d: persisted = %q, want %q", i, got, s.key)
		}
		if !strings.Contains(a.statusMsg, s.label) {
			t.Fatalf("step %d: status = %q, want label %q", i, a.statusMsg, s.label)
		}
		if a.player.ReplayGain() != s.gain {
			t.Fatalf("step %d: player gain = %v, want %v", i, a.player.ReplayGain(), s.gain)
		}
		out = a.renderSettingsOverlay()
		if !strings.Contains(out, s.label) {
			t.Fatalf("step %d: overlay missing %q:\n%s", i, s.label, auditANSI.ReplaceAllString(out, ""))
		}
	}
	if !a.statusMsgExpiry.After(time.Now()) {
		t.Fatal("status message expiry not set")
	}
}

func TestSettingsReplayGainWithoutPlayer(t *testing.T) {
	restoreReplayGain(t)
	setReplayGainMode(replayGainOff)
	a, _ := newSettingsTestApp(t)
	a.settingsActive = settingsFieldReplayGain
	a.player = nil
	a.currentTrack = &library.Track{ID: "t1", ReplayGainDB: -6.5}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveReplayGainMode() != replayGainTrack {
		t.Fatalf("mode = %v, want track", ActiveReplayGainMode())
	}
}

func TestApplyGlobalPrefsRestoresReplayGainMode(t *testing.T) {
	restoreReplayGain(t)
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{store.KeyReplayGainMode: "album"}); err != nil {
		t.Fatal(err)
	}
	applyGlobalPrefs(st)
	if ActiveReplayGainMode() != replayGainAlbum {
		t.Fatalf("mode = %v, want album", ActiveReplayGainMode())
	}
	if err := st.SetSetting(store.KeyReplayGainMode, "nonsense"); err != nil {
		t.Fatal(err)
	}
	setReplayGainMode(replayGainTrack)
	applyGlobalPrefs(st)
	if ActiveReplayGainMode() != replayGainOff {
		t.Fatalf("unknown persisted mode = %v, want off", ActiveReplayGainMode())
	}
}

func TestSaveSessionPersistsReplayGainMode(t *testing.T) {
	restoreReplayGain(t)
	st := openSettingsStore(t)
	setReplayGainMode(replayGainTrack)
	a := &App{st: st, activeTab: tabLocal}
	a.saveSession()
	got, err := st.GetSetting(store.KeyReplayGainMode)
	if err != nil || got != "track" {
		t.Fatalf("saved mode = %q (%v), want track", got, err)
	}
}

func TestPlayTrackAppliesReplayGain(t *testing.T) {
	restoreReplayGain(t)
	dir := t.TempDir()
	track := library.Track{ID: "t1", Path: dir + "/missing.mp3", ReplayGainDB: -7, ReplayAlbumGainDB: -3}
	for _, tc := range []struct {
		mode replayGainMode
		want float64
	}{
		{replayGainOff, 0},
		{replayGainTrack, -7},
		{replayGainAlbum, -3},
	} {
		setReplayGainMode(tc.mode)
		a := &App{player: &audio.Player{}}
		// PlaySource fails on the missing file, but SetReplayGain runs first.
		_ = a.cmdPlayTrackValueAuto(track, false)()
		if got := a.player.ReplayGain(); got != tc.want {
			t.Errorf("mode %v: player gain = %v, want %v", tc.mode, got, tc.want)
		}
	}
}
