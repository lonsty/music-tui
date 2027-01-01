package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

func TestClampVolumeBounds(t *testing.T) {
	cases := []struct {
		in, want float64
	}{
		{-1, 0}, {0, 0}, {0.5, 0.5}, {2.0, 2.0}, {2.5, 2.0},
	}
	for _, tc := range cases {
		if got := clampVolume(tc.in); got != tc.want {
			t.Errorf("clampVolume(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestCmdNextPlayModeCycles(t *testing.T) {
	a := testApp()
	a.playMode = playModeSequential
	for _, want := range []playMode{playModeLoop, playModeSingle, playModeRandom, playModeWeighted, playModeSequential} {
		msg := a.cmdNextPlayMode()().(playModeChangedMsg)
		if msg.mode != want {
			t.Fatalf("next mode = %v, want %v", msg.mode, want)
		}
		a.playMode = msg.mode
	}
}

func TestCmdRetroUpDownBounds(t *testing.T) {
	a := testApp()
	a.retroIdx = 0
	if up := a.cmdRetroUp()().(retroChangedMsg).idx; up != 1 {
		t.Fatalf("retro up from 0 = %d, want 1", up)
	}
	if down := a.cmdRetroDown()().(retroChangedMsg).idx; down != 0 {
		t.Fatalf("retro down from 0 = %d, want 0", down)
	}
	a.retroIdx = 6
	if up := a.cmdRetroUp()().(retroChangedMsg).idx; up != 6 {
		t.Fatalf("retro up at max = %d, want 6", up)
	}
	if down := a.cmdRetroDown()().(retroChangedMsg).idx; down != 5 {
		t.Fatalf("retro down from max = %d, want 5", down)
	}
}

func TestCycleLibraryViewAndSearchGuard(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Title: "A", Artist: "X", Album: "Al1"},
		library.Track{ID: "b", Title: "B", Artist: "X", Album: "Al2"},
	)
	a.view = libraryViewTracks
	a.cycleLibraryView()
	if a.view != libraryViewAlbums {
		t.Fatalf("view = %v, want albums", a.view)
	}
	a.cycleLibraryView()
	if a.view != libraryViewArtists {
		t.Fatalf("view = %v, want artists", a.view)
	}
	a.cycleLibraryView()
	if a.view != libraryViewGenres {
		t.Fatalf("view = %v, want genres", a.view)
	}
	a.cycleLibraryView()
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v, want tracks", a.view)
	}

	a.searchInput.SetValue("x")
	a.view = libraryViewAlbums
	a.cycleLibraryView()
	if a.view != libraryViewAlbums {
		t.Fatalf("view changed while searching: %v", a.view)
	}
	if a.statusMsg == "" {
		t.Fatal("expected clear-search-first message")
	}
}

func TestEnterAndExitDrilldown(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Title: "A", Artist: "X", Album: "Al1"},
		library.Track{ID: "b", Title: "B", Artist: "X", Album: "Al2"},
	)
	a.view = libraryViewAlbums
	a.rebuildGroups()
	a.groupCursor = 0
	a.enterGroup()
	if a.drilldown == nil {
		t.Fatal("enterGroup did not set drilldown")
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view after drill = %v, want tracks", a.view)
	}
	if len(a.filteredIdxs) != 1 {
		t.Fatalf("drilldown filtered = %d, want 1", len(a.filteredIdxs))
	}
	a.exitDrilldown()
	if a.drilldown != nil {
		t.Fatal("exitDrilldown did not clear drilldown")
	}
	if a.view != libraryViewAlbums {
		t.Fatalf("view after exit = %v, want albums", a.view)
	}
	if len(a.filteredIdxs) != 2 {
		t.Fatalf("filtered after exit = %d, want 2", len(a.filteredIdxs))
	}
}

func TestJumpToPlayingGroup(t *testing.T) {
	tracks := []library.Track{
		{ID: "a", Title: "A", Artist: "X", Album: "Al1"},
		{ID: "b", Title: "B", Artist: "Y", Album: "Al2"},
	}
	a := testApp(tracks...)
	a.view = libraryViewAlbums
	a.rebuildGroups()

	a.jumpToPlayingGroup()
	if a.statusMsg == "" {
		t.Fatal("expected no-track message when nothing is playing")
	}

	a.currentTrack = &library.Track{ID: "b"}
	a.jumpToPlayingGroup()
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor = %d, want 1", a.groupCursor)
	}

	a.currentTrack = &library.Track{ID: "missing"}
	a.statusMsg = ""
	a.jumpToPlayingGroup()
	if a.statusMsg == "" {
		t.Fatal("expected not-in-list message for missing track")
	}
}

func TestSyncSearchLibraryView(t *testing.T) {
	a := testApp()
	a.view = libraryViewAlbums
	a.prevView = libraryViewTracks
	a.syncSearchLibraryView(true)
	if a.view != libraryViewTracks || a.prevView != libraryViewAlbums {
		t.Fatalf("view=%v prev=%v after search start", a.view, a.prevView)
	}
	a.syncSearchLibraryView(false)
	if a.view != libraryViewAlbums || a.prevView != libraryViewTracks {
		t.Fatalf("view=%v prev=%v after search end", a.view, a.prevView)
	}
}

func TestGroupTitleAndSubtitleFallback(t *testing.T) {
	a := testApp()
	a.view = libraryViewAlbums
	if got := a.groupTitle(trackGroup{}); got == "" {
		t.Fatal("empty album title should localise")
	}
	if got := a.groupTitle(trackGroup{Title: "Al"}); got != "Al" {
		t.Fatalf("title = %q", got)
	}
	if got := a.groupSubtitle(trackGroup{Subtitle: ""}); got == "" {
		t.Fatal("empty subtitle should localise")
	}
	if got := a.groupSubtitle(trackGroup{Subtitle: "Unknown Artist"}); got == "" {
		t.Fatal("sentinel subtitle should localise")
	}
}

func TestGroupTitleLocalizesUnknownArtist(t *testing.T) {
	old := ActiveLang()
	t.Cleanup(func() { SetLang(old) })
	a := testApp()
	a.view = libraryViewArtists

	SetLang(LangZH)
	if got := a.groupTitle(trackGroup{Title: "Unknown Artist"}); got != "未知艺术家" {
		t.Fatalf("ZH unknown artist title = %q, want 未知艺术家", got)
	}
	SetLang(LangEN)
	if got := a.groupTitle(trackGroup{Title: "Unknown Artist"}); got != "Unknown Artist" {
		t.Fatalf("EN unknown artist title = %q, want Unknown Artist", got)
	}
	if got := a.groupTitle(trackGroup{Title: "Miles Davis"}); got != "Miles Davis" {
		t.Fatalf("known artist title = %q", got)
	}

	// Album view localises only an empty title; a real album named
	// "Unknown Artist" keeps its name.
	a.view = libraryViewAlbums
	SetLang(LangZH)
	if got := a.groupTitle(trackGroup{}); got != "未知专辑" {
		t.Fatalf("ZH unknown album title = %q, want 未知专辑", got)
	}
	if got := a.groupTitle(trackGroup{Title: "Unknown Artist"}); got != "Unknown Artist" {
		t.Fatalf("album literally titled Unknown Artist = %q", got)
	}
}

func TestCmdPlayPrevEmptyReturnsNil(t *testing.T) {
	a := testApp()
	if cmd := a.cmdPlayPrev(); cmd != nil {
		t.Fatal("cmdPlayPrev on empty library should return nil")
	}
}

func TestLyricsOffsetClamp(t *testing.T) {
	a := testApp()
	a.currentTrack = &library.Track{ID: "t"}
	a.synced = true
	a.lines = []lyrics.Line{{Time: 0, Text: "line"}}
	a.offset = maxLyricsOffset
	a.adjustLyricsOffset(lyricsOffsetStep)
	if a.offset != maxLyricsOffset {
		t.Fatalf("offset = %v, want %v", a.offset, maxLyricsOffset)
	}
	a.offset = -maxLyricsOffset
	a.adjustLyricsOffset(-lyricsOffsetStep)
	if a.offset != -maxLyricsOffset {
		t.Fatalf("offset = %v, want %v", a.offset, -maxLyricsOffset)
	}
}

func TestAdjustLyricsOffsetPlainLyricsIgnored(t *testing.T) {
	a := testApp()
	a.currentTrack = &library.Track{ID: "t"}
	a.synced = false
	a.offset = 0
	a.adjustLyricsOffset(lyricsOffsetStep)
	if a.offset != 0 {
		t.Fatalf("plain lyrics offset changed to %v", a.offset)
	}
	if a.statusMsg == "" {
		t.Fatal("expected synced-only notice")
	}
}

func TestToggleMuteRoundTrip(t *testing.T) {
	a := testApp()
	a.volume = 0.8
	a.toggleMute()
	if a.volume != 0 {
		t.Fatalf("volume after mute = %v, want 0", a.volume)
	}
	if a.preMuteVolume != 0.8 {
		t.Fatalf("preMuteVolume = %v, want 0.8", a.preMuteVolume)
	}
	a.toggleMute()
	if a.volume != 0.8 {
		t.Fatalf("volume after unmute = %v, want 0.8", a.volume)
	}
	if a.preMuteVolume != 0 {
		t.Fatalf("preMuteVolume after unmute = %v, want 0", a.preMuteVolume)
	}
}

func TestToggleMuteFromZeroRestoresDefault(t *testing.T) {
	a := testApp()
	a.volume = 0
	a.toggleMute()
	if a.volume != 1.0 {
		t.Fatalf("volume from zero = %v, want default 1.0", a.volume)
	}
}

func TestToggleMuteLeavesPlaybackState(t *testing.T) {
	a := testApp(library.Track{ID: "t1", Title: "one"})
	a.volume = 1.5
	a.currentTrack = &a.tracks[0]
	a.playMode = playModeRandom
	a.ids = []string{"t1"}
	a.toggleMute()
	a.toggleMute()
	if a.currentTrack == nil || a.currentTrack.ID != "t1" {
		t.Fatal("mute changed current track")
	}
	if a.playMode != playModeRandom {
		t.Fatalf("playMode = %v, want random", a.playMode)
	}
	if len(a.ids) != 1 {
		t.Fatalf("queue changed: %v", a.ids)
	}
	if a.volume != 1.5 {
		t.Fatalf("volume = %v, want 1.5", a.volume)
	}
}

func TestAdjustVolumeWhileMutedRestoresPreMuteLevel(t *testing.T) {
	a := testApp()
	a.volume = 0.8
	a.toggleMute()
	if a.volume != 0 || a.preMuteVolume != 0.8 {
		t.Fatalf("muted state = (%v, %v), want (0, 0.8)", a.volume, a.preMuteVolume)
	}

	// Lowering while muted keeps the player silent and keeps the saved level.
	a.adjustVolume(-volumeStep)
	if a.volume != 0 || a.preMuteVolume != 0.8 {
		t.Fatalf("after lower while muted = (%v, %v), want (0, 0.8)", a.volume, a.preMuteVolume)
	}

	// Raising restores the pre-mute level and clears the saved value.
	a.adjustVolume(+volumeStep)
	if a.volume != 0.8 {
		t.Fatalf("volume after raise while muted = %v, want 0.8", a.volume)
	}
	if a.preMuteVolume != 0 {
		t.Fatalf("preMuteVolume = %v after restore, want 0", a.preMuteVolume)
	}
	// Subsequent steps use the normal 0.1 increment.
	a.adjustVolume(+volumeStep)
	if a.volume != 0.9 {
		t.Fatalf("volume after next raise = %v, want 0.9", a.volume)
	}
}

func TestAdjustVolumeFromSilentStartUsesNormalStep(t *testing.T) {
	a := testApp()
	a.volume = 0
	a.adjustVolume(+volumeStep)
	if a.volume != 0.1 {
		t.Fatalf("volume = %v, want 0.1", a.volume)
	}
}
