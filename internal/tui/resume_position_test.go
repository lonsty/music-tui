package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func restoreResumeMemory(t *testing.T) {
	t.Helper()
	old := ActiveResumeMemory()
	t.Cleanup(func() { setResumeMemory(old) })
}

func TestResumeMemorySettingCyclePersistRender(t *testing.T) {
	restoreResumeMemory(t)
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	setResumeMemory(true)

	a, st := newSettingsTestApp(t)
	a.W, a.H = 100, 44
	a.settingsActive = settingsFieldResumeMemory

	out := a.renderSettingsOverlay()
	if !strings.Contains(out, T("settings_resume_memory_label")) || !strings.Contains(out, "On") {
		t.Fatalf("settings overlay missing resume memory row:\n%s", auditANSI.ReplaceAllString(out, ""))
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveResumeMemory() {
		t.Fatal("Enter did not disable resume memory")
	}
	if got, _ := st.GetSetting(store.KeyResumeMemory); got != "off" {
		t.Fatalf("persisted = %q, want off", got)
	}
	if !strings.Contains(a.statusMsg, "Off") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	out = a.renderSettingsOverlay()
	if !strings.Contains(out, "Off") {
		t.Fatalf("overlay missing Off:\n%s", auditANSI.ReplaceAllString(out, ""))
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !ActiveResumeMemory() {
		t.Fatal("second Enter did not re-enable resume memory")
	}
	if got, _ := st.GetSetting(store.KeyResumeMemory); got != "on" {
		t.Fatalf("persisted = %q, want on", got)
	}
}

func TestApplyGlobalPrefsRestoresResumeMemory(t *testing.T) {
	restoreResumeMemory(t)
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{store.KeyResumeMemory: "off"}); err != nil {
		t.Fatal(err)
	}
	applyGlobalPrefs(st)
	if ActiveResumeMemory() {
		t.Fatal("off setting should disable resume memory")
	}
	// Missing value defaults to enabled.
	if _, err := st.DeleteSettings(store.KeyResumeMemory); err != nil {
		t.Fatal(err)
	}
	applyGlobalPrefs(st)
	if !ActiveResumeMemory() {
		t.Fatal("missing setting should enable resume memory")
	}
	setResumeMemory(false)
	if err := st.SetSetting(store.KeyResumeMemory, "nonsense"); err != nil {
		t.Fatal(err)
	}
	applyGlobalPrefs(st)
	if !ActiveResumeMemory() {
		t.Fatal("unknown persisted value should fall back to on")
	}
}

func TestSaveSessionPersistsResumeMemory(t *testing.T) {
	restoreResumeMemory(t)
	st := openSettingsStore(t)
	setResumeMemory(false)
	a := &App{st: st, activeTab: tabLocal}
	a.saveSession()
	got, err := st.GetSetting(store.KeyResumeMemory)
	if err != nil || got != "off" {
		t.Fatalf("saved = %q (%v), want off", got, err)
	}
}

func TestResumePositionForThresholds(t *testing.T) {
	restoreResumeMemory(t)
	setResumeMemory(true)
	st := openSettingsStore(t)
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Duration: 200e9}, 1); err != nil {
		t.Fatal(err)
	}
	_ = st.UpsertTrack(library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Duration: 100e9}, 2)
	a := &App{st: st}
	track := library.Track{ID: "t1", Duration: 200 * time.Second}

	if got := a.resumePositionFor(track); got != 0 {
		t.Fatalf("no row = %v, want 0", got)
	}
	// Too short to resume.
	_ = st.SaveResumePosition("t1", 3000)
	if got := a.resumePositionFor(track); got != 0 {
		t.Fatalf("3s = %v, want 0", got)
	}
	// Valid mid-track position resumes.
	_ = st.SaveResumePosition("t1", 42000)
	if got := a.resumePositionFor(track); got != 42*time.Second {
		t.Fatalf("42s = %v, want 42s", got)
	}
	// Disabled ignores saved rows.
	setResumeMemory(false)
	if got := a.resumePositionFor(track); got != 0 {
		t.Fatalf("disabled = %v, want 0", got)
	}
	setResumeMemory(true)
	// Near the end clears the row.
	_ = st.SaveResumePosition("t1", 198000)
	if got := a.resumePositionFor(track); got != 0 {
		t.Fatalf("198s = %v, want 0", got)
	}
	if _, ok, _ := st.ResumePosition("t1"); ok {
		t.Fatal("near-end position not cleared")
	}
	// 97% threshold with a long track.
	_ = st.SaveResumePosition("t2", 97500) // 97.5%
	if got := a.resumePositionFor(library.Track{ID: "t2", Duration: 100 * time.Second}); got != 0 {
		t.Fatalf("97.5%% = %v, want 0", got)
	}
	if _, ok, _ := st.ResumePosition("t2"); ok {
		t.Fatal(">=97% position not cleared")
	}
}

func TestPlayTrackResumesFromSavedPosition(t *testing.T) {
	restoreResumeMemory(t)
	setResumeMemory(true)
	wav := writePCMTestWAV(t, 88200, 44100) // 2 seconds
	st := openSettingsStore(t)
	if err := st.UpsertTrack(library.Track{ID: "w1", Path: wav, Title: "Tone", Duration: 2 * time.Second}, 1); err != nil {
		t.Fatal(err)
	}
	// Make the short test track long enough to pass the 5s minimum by using
	// a fake duration on the track value and a saved position inside the
	// real 2s stream: position 500ms would be below resumeMinPosition, so
	// build a longer WAV instead.
	_ = st.ClearResumePosition("w1")
	a := &App{st: st, player: &audio.Player{}}
	// Use a 6-second track saved at 6s? PlaySourceAt clamps to the real
	// stream. Write a 12s stream to exercise resume cleanly.
	long := writePCMTestWAV(t, 44100*12, 44100)
	if err := st.UpsertTrack(library.Track{ID: "w2", Path: long, Title: "Long", Duration: 12 * time.Second}, 2); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveResumePosition("w2", 6000); err != nil {
		t.Fatal(err)
	}
	tr := library.Track{ID: "w2", Path: long, Title: "Long", Duration: 12 * time.Second}
	msg, ok := a.cmdPlayTrackValueAuto(tr, false)().(playResultMsg)
	if !ok || msg.err != nil {
		t.Fatalf("play msg = %+v", msg)
	}
	if got := a.player.Position(); got < 5900*time.Millisecond || got > 6500*time.Millisecond {
		t.Fatalf("resumed position = %v, want ~6s", got)
	}
	// With resume memory off the track starts from the beginning.
	setResumeMemory(false)
	b := &App{st: st, player: &audio.Player{}}
	if msg := b.cmdPlayTrackValueAuto(tr, false)().(playResultMsg); msg.err != nil {
		t.Fatalf("play err = %v", msg.err)
	}
	if got := b.player.Position(); got > time.Second {
		t.Fatalf("disabled position = %v, want start", got)
	}
	_ = filepath.Base
}

func TestFlushResumePositionSavesThrottlesAndClears(t *testing.T) {
	restoreResumeMemory(t)
	setResumeMemory(true)
	wav := writePCMTestWAV(t, 44100*12, 44100)
	st := openSettingsStore(t)
	if err := st.UpsertTrack(library.Track{ID: "w2", Path: wav, Title: "Long", Duration: 12 * time.Second}, 1); err != nil {
		t.Fatal(err)
	}
	p := loadedTestPlayer(t, wav)
	tr := library.Track{ID: "w2", Path: wav, Title: "Long", Duration: 12 * time.Second}
	a := &App{st: st, player: p, LibraryState: LibraryState{tracks: []library.Track{tr}}}
	a.rebuildTrackPos()
	a.currentTrack = &a.tracks[0]
	_ = p.Seek(6 * time.Second)

	a.flushResumePosition(false)
	ms, ok, _ := st.ResumePosition("w2")
	if !ok || ms != 6000 {
		t.Fatalf("saved = %d (%v), want 6000", ms, ok)
	}
	// Periodic flush within the interval is throttled.
	a.lastResumeFlush = time.Now()
	a.currentTrack = &a.tracks[0]
	_ = p.Seek(7 * time.Second)
	a.flushResumePosition(true)
	ms, _, _ = st.ResumePosition("w2")
	if ms != 6000 {
		t.Fatalf("throttled flush overwrote position: %d", ms)
	}
	// Explicit flush writes regardless of throttle.
	a.flushResumePosition(false)
	ms, _, _ = st.ResumePosition("w2")
	if ms != 7000 {
		t.Fatalf("explicit flush = %d, want 7000", ms)
	}
	// Near the end clears.
	_ = p.Seek(11500 * time.Millisecond)
	a.flushResumePosition(false)
	if _, ok, _ := st.ResumePosition("w2"); ok {
		t.Fatal("near-end flush did not clear row")
	}
	// Chip-mode temporary tracks (not in the library) are skipped.
	a.currentTrack = &library.Track{ID: "not-in-library", Path: "/tmp/chip.mp3"}
	a.flushResumePosition(false)
	if _, ok, _ := st.ResumePosition("not-in-library"); ok {
		t.Fatal("non-library track saved")
	}
}

func TestPauseAndRestartFlushResumePosition(t *testing.T) {
	restoreResumeMemory(t)
	setResumeMemory(true)
	wav := writePCMTestWAV(t, 44100*12, 44100)
	st := openSettingsStore(t)
	if err := st.UpsertTrack(library.Track{ID: "w2", Path: wav, Title: "Long", Duration: 12 * time.Second}, 1); err != nil {
		t.Fatal(err)
	}
	p := loadedTestPlayer(t, wav)
	tr := library.Track{ID: "w2", Path: wav, Title: "Long", Duration: 12 * time.Second}
	a := &App{st: st, player: p, LibraryState: LibraryState{tracks: []library.Track{tr}}}
	a.activeTab = tabLocal
	a.rebuildTrackPos()
	a.currentTrack = &a.tracks[0]
	_ = p.Seek(6 * time.Second)
	a.handleKey(runeMsg(" "))
	ms, ok, _ := st.ResumePosition("w2")
	if !ok || ms != 6000 {
		t.Fatalf("pause did not flush position: %d (%v)", ms, ok)
	}
	// Restart (z) clears the saved resume position.
	a.handleKey(runeMsg("z"))
	if _, ok, _ := st.ResumePosition("w2"); ok {
		t.Fatal("restart did not clear resume position")
	}
}
