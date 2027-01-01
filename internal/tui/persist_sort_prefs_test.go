package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistSortPrefersPersistedAcrossRestart(t *testing.T) {
	a, st := sortPlaylistTestApp(t)
	cmd := a.handlePlaylistKey(runeMsg("o")) // title
	if cmd == nil {
		t.Fatal("expected reorder cmd")
	}
	_ = cmd()
	a.handlePlaylistKey(runeMsg("O")) // reverse
	got, err := st.GetSetting(store.KeyPlaylistSortOrder)
	if err != nil || got != "title" {
		t.Fatalf("playlist_sort_order = %q, %v", got, err)
	}
	got, err = st.GetSetting(store.KeyPlaylistSortDesc)
	if err != nil || got != store.ValSortDescYes {
		t.Fatalf("playlist_sort_desc = %q, %v", got, err)
	}
	prefs := restorePreferences(st)
	if prefs.plSortOrder != library.SortTitle || !prefs.plSortDesc {
		t.Fatalf("restored prefs = %v/%v", prefs.plSortOrder, prefs.plSortDesc)
	}
	// A fresh app from the same store continues from the saved position.
	b := NewApp(nil, st, "/music", nil, nil)
	if b.plSortOrder != library.SortTitle || !b.plSortDesc {
		t.Fatalf("NewApp plSortOrder=%v desc=%v", b.plSortOrder, b.plSortDesc)
	}
	// Next cycle advances from title to album and clears desc.
	b.playlists = a.playlists
	b.plTracks = append([]library.Track(nil), a.plTracks...)
	b.listCursor = 1
	b.activeTab = tabPlaylist
	b.depth = playlistDepthTracks
	b.handlePlaylistKey(runeMsg("O"))
	if b.plSortDesc {
		t.Fatal("O should turn desc off first")
	}
	b.handlePlaylistKey(runeMsg("o"))
	if b.plSortOrder != library.SortAlbum {
		t.Fatalf("next order = %v, want album", b.plSortOrder)
	}
}

func TestQueueSortPreferencePersistsAcrossRestart(t *testing.T) {
	st := openSettingsStore(t)
	a := queueSortApp()
	a.st = st
	a.handleQueueKey(runeMsg("o")) // title
	a.handleQueueKey(runeMsg("O")) // desc on
	got, err := st.GetSetting(store.KeyQueueSortOrder)
	if err != nil || got != "title" {
		t.Fatalf("queue_sort_order = %q, %v", got, err)
	}
	got, err = st.GetSetting(store.KeyQueueSortDesc)
	if err != nil || got != store.ValSortDescYes {
		t.Fatalf("queue_sort_desc = %q, %v", got, err)
	}
	prefs := restorePreferences(st)
	if prefs.queueSortOrder != library.SortTitle || !prefs.queueSortDesc {
		t.Fatalf("restored queue prefs = %v/%v", prefs.queueSortOrder, prefs.queueSortDesc)
	}
	b := NewApp(nil, st, "/music", nil, nil)
	if b.queueSortOrder != library.SortTitle || !b.queueSortDesc {
		t.Fatalf("NewApp queueSortOrder=%v desc=%v", b.queueSortOrder, b.queueSortDesc)
	}
}

func TestPlaylistListSortPreferencePersistsAcrossRestart(t *testing.T) {
	st := openSettingsStore(t)
	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID},
		{ID: "p1", Name: "Alpha", TrackCount: 3},
		{ID: "p2", Name: "Beta", TrackCount: 1},
	}
	a.depth = playlistDepthList
	a.handlePlaylistListKey(runeMsg("o")) // name
	a.handlePlaylistListKey(runeMsg("o")) // tracks
	a.handlePlaylistListKey(runeMsg("O")) // desc
	got, err := st.GetSetting(store.KeyPlaylistListSort)
	if err != nil || got != "tracks" {
		t.Fatalf("playlist_list_sort = %q, %v", got, err)
	}
	got, err = st.GetSetting(store.KeyPlaylistListSortDesc)
	if err != nil || got != store.ValSortDescYes {
		t.Fatalf("playlist_list_sort_desc = %q, %v", got, err)
	}
	prefs := restorePreferences(st)
	if prefs.plListSort != playlistListSortTracks || !prefs.plListSortDesc {
		t.Fatalf("restored list prefs = %v/%v", prefs.plListSort, prefs.plListSortDesc)
	}
	b := NewApp(nil, st, "/music", nil, nil)
	if b.plListSort != playlistListSortTracks || !b.plListSortDesc {
		t.Fatalf("NewApp plListSort=%v desc=%v", b.plListSort, b.plListSortDesc)
	}
}

func TestSortPreferencesInvalidValuesFallBack(t *testing.T) {
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyPlaylistSortOrder:    "nonsense",
		store.KeyPlaylistSortDesc:     "maybe",
		store.KeyQueueSortOrder:       "also-nonsense",
		store.KeyQueueSortDesc:        "yes",
		store.KeyPlaylistListSort:     "bogus",
		store.KeyPlaylistListSortDesc: "2",
	}); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if prefs.plSortOrder != library.SortArtistAlbum || prefs.plSortDesc {
		t.Fatalf("playlist fallback = %v/%v", prefs.plSortOrder, prefs.plSortDesc)
	}
	if prefs.queueSortOrder != library.SortArtistAlbum || prefs.queueSortDesc {
		t.Fatalf("queue fallback = %v/%v", prefs.queueSortOrder, prefs.queueSortDesc)
	}
	if prefs.plListSort != playlistListSortDefault || prefs.plListSortDesc {
		t.Fatalf("list fallback = %v/%v", prefs.plListSort, prefs.plListSortDesc)
	}
}

func TestParsePlaylistListSortRoundTrip(t *testing.T) {
	for _, o := range []playlistListSortOrder{playlistListSortDefault, playlistListSortName, playlistListSortTracks, playlistListSortDuration, playlistListSortAdded, playlistListSortMissing} {
		if got := parsePlaylistListSort(playlistListSortValue(o)); got != o {
			t.Fatalf("round trip %v -> %v", o, got)
		}
	}
	if parsePlaylistListSort("") != playlistListSortDefault {
		t.Fatal("empty should map to default")
	}
}
