package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

func newSettingsTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	dir := t.TempDir()
	a := testApp()
	a.st = st
	a.musicDir = dir
	a.activeOvl = overlaySettings
	a.musicDirInput = textinput.New()
	a.settingsInput = textinput.New()
	a.musicDirInput.SetValue(dir)
	a.settingsInput.SetValue("--sf2 nes")
	a.activeTab = tabLocal
	return a, st
}

func restoreLangIcons(t *testing.T) {
	t.Helper()
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
}

func TestSettingsOverlayNavigationAndToggle(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	a, st := newSettingsTestApp(t)
	a.settingsActive = settingsFieldMusicDir

	// Down moves to chip options, up wraps back to music dir.
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if a.settingsActive != settingsFieldChipOpts {
		t.Fatalf("settingsActive = %v, want chip options", a.settingsActive)
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if a.settingsActive != settingsFieldMusicDir {
		t.Fatalf("settingsActive = %v, want music dir after wrap", a.settingsActive)
	}
	// Up from the first field wraps to the last field (Lyrics offset step).
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if a.settingsActive != settingsFieldLyricsOffsetStep {
		t.Fatalf("settingsActive = %v, want lyrics offset step on wrap", a.settingsActive)
	}
	// Pressing Down from the wrapped last field returns to the first field.
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if a.settingsActive != settingsFieldMusicDir {
		t.Fatalf("settingsActive = %v, want music dir after wrap forward", a.settingsActive)
	}
	a.settingsActive = settingsFieldIconSet

	// Enter on icon set cycles and persists.
	before := ActiveIconSet()
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveIconSet() == before {
		t.Fatal("icon set did not cycle on Enter")
	}
	if got, _ := st.GetSetting(store.KeyIconSet); got == "" {
		t.Fatal("icon set was not persisted")
	}

	// Language toggle.
	a.settingsActive = settingsFieldLanguage
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveLang() != LangZH {
		t.Fatalf("language = %v, want ZH after toggle", ActiveLang())
	}
	if got, _ := st.GetSetting(store.KeyLanguage); got != store.ValLanguageZH {
		t.Fatalf("persisted language = %q, want ZH", got)
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveLang() != LangEN {
		t.Fatalf("language = %v, want EN after second toggle", ActiveLang())
	}

	// Format preference cycles and persists.
	a.settingsActive = settingsFieldFormat
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.formatPref != formatPrefLosslessFirst {
		t.Fatalf("formatPref = %v, want lossless first", a.formatPref)
	}
	if got, _ := st.GetSetting(store.KeyFormatPreference); got != formatPrefKey(formatPrefLosslessFirst) {
		t.Fatalf("persisted format pref = %q", got)
	}
}

func TestSettingsCommitAndCancelTextFields(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)

	// Chip options edit: Enter enters edit mode, commit persists.
	a.settingsActive = settingsFieldChipOpts
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !a.settingsEditing {
		t.Fatal("Enter did not enter edit mode on chip options")
	}
	a.settingsInput.SetValue("--sf2 gameboy")
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.settingsEditing {
		t.Fatal("commit did not exit edit mode")
	}
	if a.chip8Options != "--sf2 gameboy" {
		t.Fatalf("chip8Options = %q, want gameboy", a.chip8Options)
	}
	if got, _ := st.GetSetting(store.KeyChip8Options); got != "--sf2 gameboy" {
		t.Fatalf("persisted chip options = %q", got)
	}

	// Cancel discards the pending input.
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.settingsInput.SetValue("--sf2 nes")
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.settingsEditing {
		t.Fatal("Esc did not exit edit mode")
	}
	if a.chip8Options != "--sf2 gameboy" {
		t.Fatalf("cancel changed chip8Options to %q", a.chip8Options)
	}

	// Music dir edit with a non-existent path reports an error and keeps old dir.
	oldDir := a.musicDir
	a.settingsActive = settingsFieldMusicDir
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.musicDirInput.SetValue(filepath.Join(t.TempDir(), "missing-dir"))
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.musicDir != oldDir {
		t.Fatalf("musicDir changed to %q on invalid path", a.musicDir)
	}
	if a.statusMsg == "" {
		t.Fatal("expected dir-not-found status message")
	}

	// Valid dir commits and persists.
	newDir := t.TempDir()
	a.settingsActive = settingsFieldMusicDir
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.musicDirInput.SetValue(newDir)
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.musicDir != newDir {
		t.Fatalf("musicDir = %q, want %q", a.musicDir, newDir)
	}
	if got, _ := st.GetSetting(store.KeyMusicDir); got != newDir {
		t.Fatalf("persisted music dir = %q", got)
	}
}

func TestSettingsCancelAndInvalidDirRestoreInputs(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)
	oldOpts := a.chip8Options
	a.musicDirInput.SetValue(a.musicDir)
	a.settingsInput.SetValue(oldOpts)

	// Cancel chip options edit restores the effective options.
	a.settingsActive = settingsFieldChipOpts
	a.activeOvl = overlaySettings
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.settingsInput.SetValue("--sf2 gameboy")
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEsc})
	if got := a.settingsInput.Value(); got != oldOpts {
		t.Fatalf("chip options input after cancel = %q, want %q", got, oldOpts)
	}
	if a.chip8Options != oldOpts {
		t.Fatalf("chip8Options changed to %q", a.chip8Options)
	}

	// Cancel music dir edit restores the effective dir.
	a.settingsActive = settingsFieldMusicDir
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	badDir := filepath.Join(t.TempDir(), "gone")
	a.musicDirInput.SetValue(badDir)
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEsc})
	if got := a.musicDirInput.Value(); got != a.musicDir {
		t.Fatalf("music dir input after cancel = %q, want %q", got, a.musicDir)
	}

	// Invalid dir commit keeps the effective dir in the input.
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.musicDirInput.SetValue(badDir)
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.musicDirInput.Value() != a.musicDir {
		t.Fatalf("music dir input after invalid commit = %q, want %q", a.musicDirInput.Value(), a.musicDir)
	}
	if got, _ := st.GetSetting(store.KeyMusicDir); got == badDir {
		t.Fatalf("invalid dir persisted: %q", got)
	}
}

func TestSettingsEmptyDirCommitRestoresInput(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)
	oldDir := a.musicDir
	if err := st.SetSetting(store.KeyMusicDir, oldDir); err != nil {
		t.Fatal(err)
	}
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.musicDirInput.SetValue("")
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.settingsEditing {
		t.Fatal("empty dir commit did not exit edit mode")
	}
	if a.musicDir != oldDir {
		t.Fatalf("musicDir = %q, want %q", a.musicDir, oldDir)
	}
	if got := a.musicDirInput.Value(); got != oldDir {
		t.Fatalf("music dir input after empty commit = %q, want %q", got, oldDir)
	}
	if got, _ := st.GetSetting(store.KeyMusicDir); got != oldDir {
		t.Fatalf("persisted music dir = %q, want %q", got, oldDir)
	}
}

func TestFormatPreferenceToggleKeepsPlaylistTrackMarquee(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a, _ := newSettingsTestApp(t)

	tracks := []library.Track{
		{ID: "t1", Title: "Lost", Artist: "A", Album: "X", Path: "/m/a.mp3", FileFormat: "MP3"},
		{ID: "t2", Title: "Lost", Artist: "A", Album: "X", Path: "/m/a.flac", FileFormat: "FLAC"},
		{ID: "t3", Title: "Other", Artist: "B", Album: "Y", Path: "/m/b.mp3", FileFormat: "MP3"},
	}
	a.tracks = tracks
	a.formatPref = formatPrefAll
	a.applyFilter()
	a.cursorPos = 1
	a.syncRowMarquee()

	// Now on the Playlist tab's track level.
	plTrack := library.Track{ID: "pt", Title: "Playlist Song", Artist: "P", Album: "Q"}
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
	a.plTracks = []library.Track{plTrack}
	a.trackCursor = 0
	a.syncPlaylistTrackMarquee()
	want := rowMidText(plTrack)
	if a.mqRow.text != want {
		t.Fatalf("initial playlist row marquee = %q, want %q", a.mqRow.text, want)
	}

	a.settingsActive = settingsFieldFormat
	a.activeOvl = overlaySettings
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})

	if a.formatPref != formatPrefLosslessFirst {
		t.Fatalf("formatPref = %v, want lossless first", a.formatPref)
	}
	if a.mqRow.text != want {
		t.Fatalf("row marquee = %q, want playlist track %q", a.mqRow.text, want)
	}
}

func TestSettingsCommitNormalizesInputs(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)

	// Whitespace-padded chip options are trimmed and shown trimmed.
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldChipOpts
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.settingsInput.SetValue("  --sf2 gameboy  ")
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.chip8Options != "--sf2 gameboy" {
		t.Fatalf("chip8Options = %q, want trimmed", a.chip8Options)
	}
	if got := a.settingsInput.Value(); got != "--sf2 gameboy" {
		t.Fatalf("chip options input after commit = %q, want trimmed value", got)
	}
	if got, _ := st.GetSetting(store.KeyChip8Options); got != "--sf2 gameboy" {
		t.Fatalf("persisted chip options = %q", got)
	}

	// Whitespace-padded current dir commits unchanged and shows the clean dir.
	oldDir := a.musicDir
	if err := st.SetSetting(store.KeyMusicDir, oldDir); err != nil {
		t.Fatal(err)
	}
	a.settingsActive = settingsFieldMusicDir
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.musicDirInput.SetValue("  " + oldDir + "  ")
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.musicDir != oldDir {
		t.Fatalf("musicDir = %q, want %q", a.musicDir, oldDir)
	}
	if got := a.musicDirInput.Value(); got != oldDir {
		t.Fatalf("music dir input after commit = %q, want %q", got, oldDir)
	}
}

func TestLanguageToggleRefreshesSelectedRowMarquee(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a, _ := newSettingsTestApp(t)

	// Local list: track with an empty Artist gets the localised
	// unknown-artist label in rowMidText.
	untagged := library.Track{ID: "t1", Title: "One", Album: "X", Path: "/m/a.mp3", FileFormat: "MP3"}
	a.tracks = []library.Track{untagged}
	a.applyFilter()
	a.cursorPos = 0
	a.syncRowMarquee()

	a.settingsActive = settingsFieldLanguage
	a.activeOvl = overlaySettings
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})

	if ActiveLang() != LangZH {
		t.Fatalf("language = %v, want ZH", ActiveLang())
	}
	if a.mqRow.text != rowMidText(untagged) {
		t.Fatalf("row marquee after language toggle = %q, want %q", a.mqRow.text, rowMidText(untagged))
	}

	// Playlist track level refreshes the playlist selection, not Local.
	plTrack := library.Track{ID: "pt", Title: "Song", Album: "P", Path: "/m/p.mp3", FileFormat: "MP3"}
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
	a.plTracks = []library.Track{plTrack}
	a.trackCursor = 0
	a.syncPlaylistTrackMarquee()

	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveLang() != LangEN {
		t.Fatalf("language = %v, want EN", ActiveLang())
	}
	if a.mqRow.text != rowMidText(plTrack) {
		t.Fatalf("playlist row marquee after language toggle = %q, want %q", a.mqRow.text, rowMidText(plTrack))
	}
}

func TestSettingsCloseOnEsc(t *testing.T) {
	restoreLangIcons(t)
	a, _ := newSettingsTestApp(t)
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v, want none after Esc", a.activeOvl)
	}
}

func TestFullscreenLyricBrowseAndSeek(t *testing.T) {
	a := testApp()
	a.currentView = viewFullscreen
	a.lines = []lyrics.Line{
		{Time: time.Second, Text: "one"},
		{Time: 3 * time.Second, Text: "two"},
	}
	a.synced = true
	a.activeIdx = 0

	// Browse up clamps at 0.
	a.handleFullscreenKey(runeMsg("k"))
	if a.browseCenterIdx != 0 {
		t.Fatalf("browseCenterIdx = %d, want 0", a.browseCenterIdx)
	}
	// Browse down moves to 1 then clamps at the last line.
	a.handleFullscreenKey(runeMsg("j"))
	a.handleFullscreenKey(runeMsg("j"))
	if a.browseCenterIdx != 1 {
		t.Fatalf("browseCenterIdx = %d, want 1 (clamped)", a.browseCenterIdx)
	}
	// Enter seeks to the browsed line and exits browse mode.
	cmd := a.handleFullscreenKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter did not produce a seek command")
	}
	if a.browseCenterIdx != -1 {
		t.Fatalf("browseCenterIdx = %d, want -1 after seek", a.browseCenterIdx)
	}
	// Plain-text lyrics ignore browse actions.
	a.synced = false
	a.handleFullscreenKey(runeMsg("j"))
	if a.browseCenterIdx != -1 {
		t.Fatalf("plain lyrics browseCenterIdx = %d, want -1", a.browseCenterIdx)
	}
}

func TestSearchActionPlayAndCancel(t *testing.T) {
	a := testApp(
		library.Track{ID: "1", Title: "alpha"},
		library.Track{ID: "2", Title: "beta"},
	)
	a.activeOvl = overlaySearch
	a.searchInput.Focus()
	a.searchInput.SetValue("alpha")
	a.applyFilter()

	cmd := a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter in search did not issue a play command")
	}
	if a.activeOvl != overlayNone {
		t.Fatal("Enter did not close the search overlay")
	}

	// Arrow keys are selectable in search input.
	a2 := testApp(
		library.Track{ID: "1", Title: "alpha"},
		library.Track{ID: "2", Title: "alpha two"},
	)
	a2.activeOvl = overlaySearch
	a2.handleSearchAction(actionNavDown, tea.KeyMsg{Type: tea.KeyDown})
	if a2.cursorPos != 1 {
		t.Fatalf("cursorPos after down = %d, want 1", a2.cursorPos)
	}
	a2.handleSearchAction(actionNavUp, tea.KeyMsg{Type: tea.KeyUp})
	if a2.cursorPos != 0 {
		t.Fatalf("cursorPos after up = %d, want 0", a2.cursorPos)
	}

	// Cancel clears the query and restores the list.
	b := testApp(
		library.Track{ID: "1", Title: "alpha"},
		library.Track{ID: "2", Title: "beta"},
	)
	b.activeOvl = overlaySearch
	b.searchInput.Focus()
	b.searchInput.SetValue("beta")
	b.applyFilter()
	// Enter through the registry path (scopeInputSearch is modal).
	b.handleSearchKey(tea.KeyMsg{Type: tea.KeyEsc})
	if b.activeOvl != overlayNone || b.searchInput.Value() != "" || b.filteredLen() != 2 {
		t.Fatalf("cancel left state: ovl=%v query=%q len=%d", b.activeOvl, b.searchInput.Value(), b.filteredLen())
	}
}

func TestPlaylistNameInputActions(t *testing.T) {
	a := testApp()
	a.nameInput = textinput.New()
	a.inputMode = playlistInputCreate
	a.nameInput.SetValue("  ")
	// Empty name is ignored.
	if cmd := a.handleInputAction(actionCommitName, tea.KeyMsg{Type: tea.KeyEnter}, scopeInputName); cmd != nil {
		t.Fatal("empty name should not issue a command")
	}
	if a.inputMode != playlistInputNone {
		t.Fatalf("inputMode = %v, want none after commit", a.inputMode)
	}

	a.inputMode = playlistInputCreate
	a.nameInput.SetValue("Mix")
	cmd := a.handleInputAction(actionCommitName, tea.KeyMsg{Type: tea.KeyEnter}, scopeInputName)
	if cmd == nil {
		t.Fatal("valid name did not issue create command")
	}
	if _, ok := cmd().(playlistsLoadedMsg); !ok {
		t.Fatalf("unexpected message type %T", cmd())
	}

	// Cancel clears the input.
	a.inputMode = playlistInputCreate
	a.nameInput.SetValue("Draft")
	a.handleInputAction(actionCancel, tea.KeyMsg{Type: tea.KeyEsc}, scopeInputName)
	if a.inputMode != playlistInputNone || a.nameInput.Value() != "" {
		t.Fatalf("cancel left inputMode=%v value=%q", a.inputMode, a.nameInput.Value())
	}
}

func TestAddTracksPanelToggleAndSummary(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "one"},
		library.Track{ID: "t2", Title: "two"},
	)
	a.playlists = []store.Playlist{{ID: "p1", Name: "Mix"}}
	a.plTracks = []library.Track{{ID: "t1", Title: "one"}}
	a.addingTracks = true
	a.addInput = textinput.New()
	a.addDelta = map[string]int{}
	a.applyAddFilter()
	a.addCursor = 0

	// Toggle a track already in the playlist → remove delta.
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.addDelta["t1"] != -1 {
		t.Fatalf("addDelta[t1] = %d, want -1", a.addDelta["t1"])
	}
	// Toggle again to cancel.
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.addDelta["t1"] != 0 {
		t.Fatalf("addDelta[t1] = %d, want 0", a.addDelta["t1"])
	}
	// Move down (arrow key binding) and toggle the other track → add delta.
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyDown})
	if a.addCursor != 1 {
		t.Fatalf("addCursor = %d, want 1", a.addCursor)
	}
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.addDelta["t2"] != 1 {
		t.Fatalf("addDelta[t2] = %d, want 1", a.addDelta["t2"])
	}
	// Cancel shows the add/remove summary and resets delta.
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.addingTracks {
		t.Fatal("Esc did not close add-tracks panel")
	}
	if a.statusMsg == "" || a.addDelta != nil {
		t.Fatalf("status=%q delta=%v, want summary and nil delta", a.statusMsg, a.addDelta)
	}
}

func TestEnqueueCursorFrontBackAndDuplicate(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Title: "A"},
		library.Track{ID: "b", Title: "B"},
	)
	ctx := a.localTrackListCtx()
	a.cursorPos = 1
	if cmd := a.enqueueCursor(ctx, true); cmd != nil {
		t.Fatal("enqueueCursor returned a command")
	}
	if len(a.ids) != 1 || a.ids[0] != "b" {
		t.Fatalf("ids = %v, want [b]", a.ids)
	}
	a.cursorPos = 0
	a.enqueueCursor(ctx, false)
	if len(a.ids) != 2 || a.ids[1] != "a" {
		t.Fatalf("ids = %v, want [b a]", a.ids)
	}
	// Duplicate reports and leaves the queue unchanged.
	a.enqueueCursor(ctx, true)
	if len(a.ids) != 2 {
		t.Fatalf("duplicate changed queue: %v", a.ids)
	}
	if a.statusMsg != T("queue_duplicate") {
		t.Fatalf("status = %q, want duplicate hint", a.statusMsg)
	}
}

func TestMarqueeTickScrollsAndWraps(t *testing.T) {
	m := NewMarquee("A very long track title that certainly overflows", "  •  ")
	for i := 0; i < marqueePauseTicks; i++ {
		m.Tick(40)
		if m.offset != 0 {
			t.Fatalf("offset moved during pause tick %d: %d", i, m.offset)
		}
	}
	m.Tick(40)
	if m.offset == 0 {
		t.Fatal("offset did not advance after pause")
	}
	// Short text never scrolls.
	short := NewMarquee("ok", "  •  ")
	short.Tick(40)
	short.Tick(40)
	if short.offset != 0 {
		t.Fatalf("short text scrolled to %d", short.offset)
	}
}

func TestNextColBoundaryAdvances(t *testing.T) {
	if got := nextColBoundary("abcdef", 0, 2); got != 2 {
		t.Fatalf("nextColBoundary(ascii) = %d, want 2", got)
	}
	if got := nextColBoundary("世界", 0, 2); got != 2 {
		t.Fatalf("nextColBoundary(cjk) = %d, want 2", got)
	}
	if got := nextColBoundary("", 0, 2); got != 0 {
		t.Fatalf("nextColBoundary(empty) = %d, want 0", got)
	}
}

func TestSettingsReloadRejectsInvalidDirAndKeepsState(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)
	oldDir := a.musicDir
	if err := st.SetSetting(store.KeyMusicDir, oldDir); err != nil {
		t.Fatal(err)
	}
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.settingsEditing = true
	a.musicDirInput.SetValue(filepath.Join(t.TempDir(), "missing"))

	cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyCtrlR})
	if cmd != nil {
		t.Fatal("invalid dir reload returned a command")
	}
	if a.musicDir != oldDir {
		t.Fatalf("musicDir = %q, want %q preserved", a.musicDir, oldDir)
	}
	if got, _ := st.GetSetting(store.KeyMusicDir); got != oldDir {
		t.Fatalf("persisted music dir = %q, want %q", got, oldDir)
	}
	if a.statusMsg == "" {
		t.Fatal("expected dir-not-found status")
	}
	if a.activeOvl != overlaySettings {
		t.Fatalf("activeOvl = %v, want settings overlay kept open", a.activeOvl)
	}
}

func TestSettingsReloadInvalidDirRestoresInput(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)
	oldDir := a.musicDir
	oldOpts := a.chip8Options
	if err := st.SetSetting(store.KeyMusicDir, oldDir); err != nil {
		t.Fatal(err)
	}
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.settingsEditing = true
	a.musicDirInput.SetValue(filepath.Join(t.TempDir(), "missing"))

	if cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyCtrlR}); cmd != nil {
		t.Fatal("invalid dir reload returned a command")
	}
	if got := a.musicDirInput.Value(); got != oldDir {
		t.Fatalf("music dir input after failed reload = %q, want %q", got, oldDir)
	}
	if got := a.settingsInput.Value(); got != oldOpts {
		t.Fatalf("chip options input = %q, want %q", got, oldOpts)
	}
	if a.musicDir != oldDir {
		t.Fatalf("musicDir = %q, want %q", a.musicDir, oldDir)
	}
	if got, _ := st.GetSetting(store.KeyMusicDir); got != oldDir {
		t.Fatalf("persisted music dir = %q, want %q", got, oldDir)
	}
	if !strings.Contains(a.statusMsg, "missing") {
		t.Fatalf("statusMsg = %q, want dir-not-found hint", a.statusMsg)
	}
}

func TestSettingsReloadAcceptsValidDir(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)
	newDir := t.TempDir()
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.settingsEditing = true
	a.musicDirInput.SetValue(newDir)

	if cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyCtrlR}); cmd == nil {
		t.Fatal("valid dir reload did not return a command")
	}
	if a.musicDir != newDir {
		t.Fatalf("musicDir = %q, want %q", a.musicDir, newDir)
	}
	if got, _ := st.GetSetting(store.KeyMusicDir); got != newDir {
		t.Fatalf("persisted music dir = %q, want %q", got, newDir)
	}
	if a.settingsEditing {
		t.Fatal("reload should exit settings edit mode")
	}
}

func TestSettingsReloadNormalizesInputs(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)
	newDir := t.TempDir()
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.settingsEditing = true
	a.musicDirInput.SetValue("  " + newDir + "  ")

	if cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyCtrlR}); cmd == nil {
		t.Fatal("valid dir reload did not return a command")
	}
	if a.musicDir != newDir {
		t.Fatalf("musicDir = %q, want %q", a.musicDir, newDir)
	}
	if got := a.musicDirInput.Value(); got != newDir {
		t.Fatalf("music dir input after reload = %q, want %q", got, newDir)
	}
	if got := a.settingsInput.Value(); got != a.chip8Options {
		t.Fatalf("chip options input after reload = %q, want %q", got, a.chip8Options)
	}
	if got, _ := st.GetSetting(store.KeyMusicDir); got != newDir {
		t.Fatalf("persisted music dir = %q, want %q", got, newDir)
	}
}

func TestSettingsReloadEmptyInputKeepsCurrentDir(t *testing.T) {
	restoreLangIcons(t)
	a, _ := newSettingsTestApp(t)
	oldDir := a.musicDir
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.settingsEditing = true
	a.musicDirInput.SetValue("")

	cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyCtrlR})
	if cmd == nil {
		t.Fatal("empty input should reload the current music dir")
	}
	if a.musicDir != oldDir {
		t.Fatalf("musicDir = %q, want %q", a.musicDir, oldDir)
	}
	if a.statusMsg == T("dir_not_found") {
		t.Fatal("empty input was treated as a missing path")
	}
}

func TestSettingsReloadSavesChipOptions(t *testing.T) {
	restoreLangIcons(t)
	a, st := newSettingsTestApp(t)
	a.chipPath = "/tmp/old.mp3"
	a.chipOrigin = "/music/old.mp3"
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldChipOpts
	a.settingsEditing = true
	a.settingsInput.SetValue("--sf2 gameboy")

	if cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyCtrlR}); cmd == nil {
		t.Fatal("reload did not return a scan command")
	}
	if a.chip8Options != "--sf2 gameboy" {
		t.Fatalf("chip8Options = %q, want gameboy", a.chip8Options)
	}
	if got, _ := st.GetSetting(store.KeyChip8Options); got != "--sf2 gameboy" {
		t.Fatalf("persisted chip options = %q", got)
	}
	if a.chipPath != "" || a.chipOrigin != "" {
		t.Fatalf("chip cache not invalidated: %q/%q", a.chipPath, a.chipOrigin)
	}
	if a.activeOvl != overlaySettings {
		t.Fatalf("activeOvl = %v, want settings kept open", a.activeOvl)
	}
	if a.settingsEditing {
		t.Fatal("reload should exit settings edit mode")
	}
}

func TestLanguageToggleRefreshesLocalizedPlaceholders(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a, _ := newSettingsTestApp(t)
	a.addInput = textinput.New()
	a.nameInput = textinput.New()
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	a.settingsActive = settingsFieldLanguage
	a.activeOvl = overlaySettings

	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveLang() != LangZH {
		t.Fatalf("language = %v, want ZH", ActiveLang())
	}
	if a.searchInput.Placeholder != T("search_placeholder") {
		t.Errorf("search placeholder = %q, want ZH", a.searchInput.Placeholder)
	}
	if a.addInput.Placeholder != T("search_placeholder") {
		t.Errorf("add placeholder = %q, want ZH", a.addInput.Placeholder)
	}
	if a.nameInput.Placeholder != T("playlist_new_prompt") {
		t.Errorf("name placeholder = %q, want new-playlist ZH", a.nameInput.Placeholder)
	}

	// Rename flow uses the rename placeholder.
	a.inputMode = playlistInputRename
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.nameInput.Placeholder != T("playlist_rename_prompt") {
		t.Errorf("rename placeholder = %q, want rename ZH", a.nameInput.Placeholder)
	}
}

func TestLanguageToggleRefreshesLocalizedDisplayCaches(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a, _ := newSettingsTestApp(t)
	a.mqMeta = NewMarquee("", marqueeSep)
	a.mqArtist = NewMarquee("", marqueeSep)
	a.mqTitle = NewMarquee("", marqueeSep)
	a.mqAlbum = NewMarquee("", marqueeSep)
	a.mqPlRow = NewMarquee("", marqueeSep)
	// A track with no artist renders the localized unknown-artist label.
	a.currentTrack = &library.Track{ID: "t1", Title: "Song", Album: "Album"}
	a.setTrackMarqueeTexts()
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 1234},
	}
	a.listCursor = 0
	a.refreshPlListMaxColW()
	a.syncPlaylistRowMarquee()
	if a.mqArtist.text != "Unknown Artist" {
		t.Fatalf("pre-toggle artist marquee = %q, want English", a.mqArtist.text)
	}
	if a.mqPlRow.text != "Favorites" {
		t.Fatalf("pre-toggle playlist marquee = %q, want English", a.mqPlRow.text)
	}
	oldW := a.plListMaxColW

	a.settingsActive = settingsFieldLanguage
	a.activeOvl = overlaySettings
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})

	if ActiveLang() != LangZH {
		t.Fatalf("language = %v, want ZH", ActiveLang())
	}
	if a.mqArtist.text != T("unknown_artist") {
		t.Errorf("artist marquee = %q, want %q", a.mqArtist.text, T("unknown_artist"))
	}
	if a.mqMeta.text != T("unknown_artist")+" · Album" {
		t.Errorf("meta marquee = %q, want localized unknown artist", a.mqMeta.text)
	}
	if a.mqPlRow.text != T("playlist_favorites_name") {
		t.Errorf("playlist marquee = %q, want %q", a.mqPlRow.text, T("playlist_favorites_name"))
	}
	if a.plListMaxColW == oldW {
		t.Errorf("playlist count column width stayed %d after language switch", a.plListMaxColW)
	}

	// Empty state must be safe: no current track, no playlists.
	b := &App{searchInput: textinput.New(), mqRow: NewMarquee("", marqueeSep)}
	b.refreshLocalizedUI()
	b.syncPlaylistRowMarquee()
	if b.mqRow.text != "" {
		t.Errorf("empty app row marquee = %q, want empty", b.mqRow.text)
	}
}

func TestFormatPreferenceToggleRefreshesRowMarqueeAndAddPanel(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a, _ := newSettingsTestApp(t)

	tracks := []library.Track{
		{ID: "t1", Title: "Lost", Artist: "A", Album: "X", Path: "/m/a.mp3", FileFormat: "MP3"},
		{ID: "t2", Title: "Lost", Artist: "A", Album: "X", Path: "/m/a.flac", FileFormat: "FLAC"},
		{ID: "t3", Title: "Other", Artist: "B", Album: "Y", Path: "/m/b.mp3", FileFormat: "MP3"},
	}
	a.tracks = tracks
	a.formatPref = formatPrefAll
	a.applyFilter()
	a.cursorPos = 1
	a.syncRowMarquee()
	if a.mqRow.text != rowMidText(tracks[1]) {
		t.Fatalf("initial row marquee = %q", a.mqRow.text)
	}

	// Open add-tracks panel; it also filters by format preference.
	a.addingTracks = true
	a.addInput = textinput.New()
	a.addDelta = map[string]int{}
	a.applyAddFilter()

	a.settingsActive = settingsFieldFormat
	a.activeOvl = overlaySettings
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})

	if a.formatPref != formatPrefLosslessFirst {
		t.Fatalf("formatPref = %v, want lossless first", a.formatPref)
	}
	// Lossless-first dedup keeps the FLAC copy at index 0, then "Other";
	// cursor 1 now points at a different track than before the toggle.
	if a.cursorPos != 1 {
		t.Fatalf("cursorPos = %d, want 1", a.cursorPos)
	}
	if a.mqRow.text != rowMidText(tracks[2]) {
		t.Fatalf("row marquee = %q, want %q", a.mqRow.text, rowMidText(tracks[2]))
	}
	if len(a.addResults) != 2 || a.addResults[0] != 1 || a.addResults[1] != 2 {
		t.Fatalf("addResults = %v, want [1 2]", a.addResults)
	}
}

func TestAddTracksInputKeepsCursorOnNavigationKeys(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "one"},
		library.Track{ID: "t2", Title: "two"},
		library.Track{ID: "t3", Title: "three"},
	)
	a.playlists = nil
	a.addingTracks = true
	a.addInput = textinput.New()
	a.addInput.Focus()
	a.addDelta = map[string]int{}
	a.applyAddFilter()
	a.addCursor = 1

	// Moving the text cursor inside the input must not reset the result
	// selection.
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyLeft})
	if a.addCursor != 1 {
		t.Fatalf("addCursor after left arrow = %d, want 1", a.addCursor)
	}
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyCtrlA})
	if a.addCursor != 1 {
		t.Fatalf("addCursor after ctrl+a = %d, want 1", a.addCursor)
	}

	// A real query change resets the cursor to the first match.
	a.handleAddTracksKey(runeMsg("t"))
	if a.addCursor != 0 {
		t.Fatalf("addCursor after query change = %d, want 0", a.addCursor)
	}
}
