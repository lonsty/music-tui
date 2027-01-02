package tui

import (
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/bubbles/textinput"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestApplyFormatPreferenceDoesNotMutateInput(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "one", FileFormat: "MP3"},
		{ID: "2", Title: "two", FileFormat: "FLAC"},
		{ID: "3", Title: "three", FileFormat: "MP3"},
	}

	for _, pref := range []formatPreference{formatPrefLosslessOnly, formatPrefMP3Only, formatPrefLosslessFirst} {
		before := append([]library.Track(nil), tracks...)
		_ = applyFormatPreference(tracks, pref)
		for i := range tracks {
			if tracks[i].ID != before[i].ID {
				t.Fatalf("pref %v mutated input at %d: got %q, want %q", pref, i, tracks[i].ID, before[i].ID)
			}
		}
	}
}

// TestRebuildGroupsKeepsLibraryOrder is the regression test for the in-place
// filtering bug: rebuildGroups used to pass a.tracks to a filter that reused
// its backing array, corrupting album order for lossless-only / MP3-only.
func TestRebuildGroupsKeepsLibraryOrder(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "one", Album: "A", FileFormat: "MP3"},
		{ID: "2", Title: "two", Album: "B", FileFormat: "FLAC"},
		{ID: "3", Title: "three", Album: "C", FileFormat: "MP3"},
	}
	a := &App{LibraryState: LibraryState{tracks: tracks, formatPref: formatPrefMP3Only}}
	before := append([]library.Track(nil), a.tracks...)

	a.rebuildGroups()

	for i := range a.tracks {
		if a.tracks[i].ID != before[i].ID {
			t.Fatalf("library corrupted at %d: got %q, want %q", i, a.tracks[i].ID, before[i].ID)
		}
	}
}

func TestPlayModeAndRetroMessages(t *testing.T) {
	a := &App{PlaybackState: PlaybackState{playMode: playModeLoop, retroIdx: 0}}

	msg := a.cmdNextPlayMode()()
	if _, ok := msg.(playModeChangedMsg); !ok {
		t.Fatalf("cmdNextPlayMode returned %T, want playModeChangedMsg", msg)
	}
	if _, _ = a.Update(msg); a.playMode != playModeSingle {
		t.Fatalf("playMode = %v, want single", a.playMode)
	}

	msg = a.cmdRetroUp()()
	if _, ok := msg.(retroChangedMsg); !ok {
		t.Fatalf("cmdRetroUp returned %T, want retroChangedMsg", msg)
	}
	if _, _ = a.Update(msg); a.retroIdx != 1 {
		t.Fatalf("retroIdx = %d, want 1", a.retroIdx)
	}

	// Upper bound must clamp.
	a.retroIdx = audio.RetroPresetCount - 1
	msg = a.cmdRetroUp()()
	if _, _ = a.Update(msg); a.retroIdx != audio.RetroPresetCount-1 {
		t.Fatalf("retroIdx = %d, want clamp at %d", a.retroIdx, audio.RetroPresetCount-1)
	}
}

func TestConcurrentLangAndIconAccess(t *testing.T) {
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if i%2 == 0 {
					SetLang(LangZH)
					_ = T("library_title")
					_ = ActiveLang()
				} else {
					setIconSet(iconSetEmoji)
					_ = iconPlay()
					_ = ActiveIconSet()
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestSaveSettingReportsFailure(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	a := &App{st: st, searchInput: textinput.New()}
	a.saveSetting(store.KeyLanguage, store.ValLanguageEN)

	if a.statusMsg == "" {
		t.Fatal("failed settings write did not surface a status message")
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("status message expiry was not set")
	}
}

func TestReloadLibraryRejectsConcurrentScan(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	a := &App{st: st, musicDir: t.TempDir(), loading: true}
	if cmd := a.reloadLibrary(); cmd != nil {
		t.Fatal("reloadLibrary started a second scan while one was running")
	}
	if a.libScanFromReload {
		t.Fatal("rejected reload must not set libScanFromReload")
	}
	if a.statusMsg != T("reloading_library") {
		t.Fatalf("statusMsg = %q, want scanning feedback", a.statusMsg)
	}
	if !a.statusMsgExpiry.IsZero() {
		t.Fatal("scanning feedback must not expire while the scan runs")
	}
}

func TestCleanupCancelsScan(t *testing.T) {
	cancelled := false
	a := &App{scanCancel: func() { cancelled = true }}
	a.Cleanup()
	if !cancelled {
		t.Fatal("Cleanup did not cancel the in-flight scan")
	}
}

func TestNilPlayerActionsAreSafe(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	a := &App{st: st}
	a.cleanupNoPanic(t)
	if got, _ := st.GetSetting(store.KeyVolume); got == "" {
		t.Fatal("session volume not persisted with nil player")
	}

	a.volume = 1.0
	a.adjustVolume(volumeStep)
	if a.volume != 1.1 {
		t.Fatalf("volume = %v, want 1.1", a.volume)
	}
	if cmd := a.cmdTogglePause(); cmd != nil {
		t.Fatal("cmdTogglePause should return nil with nil player")
	}
	if _, handled := a.globalAction(actionMediaStop, tea.KeyMsg{}); !handled {
		t.Fatal("globalAction did not handle media stop")
	}
	if a.currentTrack != nil {
		t.Fatal("media stop should clear current track")
	}
}

func (a *App) cleanupNoPanic(t *testing.T) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Cleanup panicked with nil player: %v", r)
		}
	}()
	a.Cleanup()
}

func TestLosslessFirstKeepsBestPerGroupInOrder(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Song", Artist: "A", Album: "Al", FileFormat: "MP3"},
		{ID: "2", Title: "Song", Artist: "A", Album: "Al", FileFormat: "FLAC"},
		{ID: "3", Title: "Other", Artist: "A", Album: "Al", FileFormat: "OGG"},
		{ID: "4", Title: "Solo", Artist: "B", Album: "B", FileFormat: "MP3"},
	}
	got := applyFormatPreference(tracks, formatPrefLosslessFirst)
	var ids []string
	for _, tr := range got {
		ids = append(ids, tr.ID)
	}
	want := []string{"2", "3", "4"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}

	idxs := applyFormatPreferenceIndices(tracks, []int{0, 1, 2, 3}, formatPrefLosslessFirst)
	if len(idxs) != 3 || idxs[0] != 1 || idxs[1] != 2 || idxs[2] != 3 {
		t.Fatalf("idxs = %v, want [1 2 3]", idxs)
	}
	// A filtered subset must still be handled.
	sub := applyFormatPreferenceIndices(tracks, []int{0, 2}, formatPrefLosslessFirst)
	if len(sub) != 2 || sub[0] != 0 || sub[1] != 2 {
		t.Fatalf("subset idxs = %v, want [0 2]", sub)
	}
}

func TestNilPlayerCommandsAreSafe(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("nil-player command panicked: %v", r)
		}
	}()

	a := &App{LibraryState: LibraryState{tracks: []library.Track{{ID: "t1", Path: "/music/a.mp3"}}}}
	a.applyFilter()
	a.currentTrack = &a.tracks[0]

	// stopPlayer / cmdQuit teardown.
	a.stopPlayer()
	if cmd := a.cmdQuit(); cmd == nil {
		t.Fatal("cmdQuit returned nil")
	}

	// Play/seek commands stay constructible (callers rely on the Cmd) but
	// executing them with a nil player must return a no-op message, not panic.
	for name, cmd := range map[string]tea.Cmd{
		"cmdPlayTrack":     a.cmdPlayTrack(0),
		"cmdPlayTrackByID": a.cmdPlayTrackByID("t1"),
		"cmdSeek":          a.cmdSeek(time.Second),
		"cmdSeekAndResume": a.cmdSeekAndResume(time.Second),
	} {
		if cmd == nil {
			t.Fatalf("%s returned nil", name)
		}
		if _, ok := cmd().(noopMsg); !ok {
			t.Fatalf("%s did not return noopMsg with nil player", name)
		}
	}
	if cmd := a.cmdPlayTrackValue(a.tracks[0]); cmd == nil {
		t.Fatal("cmdPlayTrackValue returned nil")
	} else if _, ok := cmd().(noopMsg); !ok {
		t.Fatal("cmdPlayTrackValue did not return noopMsg with nil player")
	}

	a.session = &SessionState{LastTrackID: "t1"}
	if cmd := a.cmdRestoreSession(); cmd != nil {
		t.Fatal("cmdRestoreSession should return nil with nil player")
	}

	if cmd := a.cmdToggleChip(); cmd != nil {
		t.Fatal("cmdToggleChip should return nil with nil player")
	}
	if a.chipBusy {
		t.Fatal("chipBusy should stay false when cmdToggleChip is rejected")
	}

	// Conversion finished but no player: busy lock must be released.
	a.chipBusy = true
	a.chipConverting = true
	a.Update(chip8DoneMsg{originPath: "/music/a.mp3", chipPath: "/tmp/a.mp3"})
	if a.chipBusy || a.chipConverting {
		t.Fatalf("chip flags not released: busy=%v converting=%v", a.chipBusy, a.chipConverting)
	}
}

func TestFormatDedupKeyMatchesLowercaseJoin(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Blue", Artist: "Miles Davis", Album: "Kind of Blue"},
		{ID: "2", Title: "Song", Artist: "", Album: "Alb"},
		{ID: "3", Title: "", Artist: "Édith", Album: "Été", Path: "/music/Canción.mp3"},
		{ID: "4", Title: "Straße", Artist: "Édith", Album: "Mixed 中文 ALBUM"},
		{ID: "5", Title: "  Spaced  ", Artist: "A\tB", Album: "Line\nBreak"},
	}
	for _, tr := range tracks {
		want := strings.ToLower(tr.DisplayArtist()) + "\x00" +
			strings.ToLower(tr.Album) + "\x00" +
			strings.ToLower(tr.DisplayTitle())
		if got := formatDedupKey(&tr); got != want {
			t.Errorf("formatDedupKey(%+v) = %q, want %q", tr, got, want)
		}
	}
}

func TestTrackFormatQualityMatchesQualityOf(t *testing.T) {
	formats := []string{"FLAC", "WAV", "WAVE", "OGG", "OGA", "MP3", "flac", "Mp3", "AAC", "aac", "OPUS", ""}
	for _, f := range formats {
		withField := &library.Track{FileFormat: f, Path: "/m/a.flac"}
		want := library.QualityOf(withField.Format())
		if got := trackFormatQuality(withField); got != want {
			t.Errorf("FileFormat=%q: trackFormatQuality = %d, want %d", f, got, want)
		}
		fromPath := &library.Track{Path: "/m/a." + f}
		want = library.QualityOf(fromPath.Format())
		if got := trackFormatQuality(fromPath); got != want {
			t.Errorf("Path ext=%q: trackFormatQuality = %d, want %d", f, got, want)
		}
	}
}

func TestDedupTextPartMatchesSanitizeDisplayText(t *testing.T) {
	cases := []string{
		"", "Plain", "  Spaced  ", "A\tB", "Line\nBreak", "\x00nul", "\x7fdel",
		"Édith", "Ünïcode", "中文标题", "mixed 中文 ", "\u2028sep", "Straße",
	}
	for _, in := range cases {
		want := library.SanitizeDisplayText(in)
		if got := dedupTextPart(in); got != want {
			t.Errorf("dedupTextPart(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDedupHashMatchesFormatDedupKey(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Blue", Artist: "Miles Davis", Album: "Kind of Blue"},
		{ID: "2", Title: "Song", Artist: "", Album: "Alb"},
		{ID: "3", Title: "Ünïcode", Artist: "Édith", Album: "Été", Path: "/music/Canción.mp3"},
		{ID: "4", Title: "Straße", Artist: "Édith", Album: "Mixed 中文 ALBUM"},
		{ID: "5", Title: "  Spaced  ", Artist: "A\tB", Album: "Line\nBreak"},
		{ID: "6", Title: "blue", Artist: "MILES DAVIS", Album: "kind of blue"},
		{ID: "7", Title: "ÜNÏCODE", Artist: "ÉDITH", Album: "ÉTÉ"},
		{ID: "8", Title: "", Artist: "A", Album: "B", Path: "/music/File Name.FLAC"},
	}
	byKey := map[string]uint64{}
	for i := range tracks {
		key := formatDedupKey(&tracks[i])
		h := dedupHash(&tracks[i])
		if prev, ok := byKey[key]; ok && prev != h {
			t.Errorf("track %q: hash %d != %d for same key %q", tracks[i].ID, h, prev, key)
		}
		byKey[key] = h
	}
	if byKey[formatDedupKey(&tracks[0])] != byKey[formatDedupKey(&tracks[5])] {
		t.Error("ASCII case variants must hash equal")
	}
	if byKey[formatDedupKey(&tracks[2])] != byKey[formatDedupKey(&tracks[6])] {
		t.Error("Unicode case variants must hash equal")
	}
}
