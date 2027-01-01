package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func localViewTestTracks() []library.Track {
	return []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "A", Artist: "X", Album: "Al1", Genre: "Jazz"},
		{ID: "b", Path: "/m/b.mp3", Title: "B", Artist: "Y", Album: "Al2", Genre: "Rock"},
	}
}

func TestLocalViewKeyRoundTrip(t *testing.T) {
	for _, v := range []libraryView{libraryViewTracks, libraryViewAlbums, libraryViewArtists, libraryViewGenres} {
		if got := parseLocalView(localViewKey(v)); got != v {
			t.Fatalf("round trip %v -> %q -> %v", v, localViewKey(v), got)
		}
	}
	for _, raw := range []string{"", "bogus", "TRACKS"} {
		if got := parseLocalView(raw); got != libraryViewTracks {
			t.Fatalf("parseLocalView(%q) = %v, want tracks", raw, got)
		}
	}
	if got := localViewKey(libraryView(99)); got != store.ValLocalViewTracks {
		t.Fatalf("unknown view key = %q", got)
	}
}

func TestSetLibraryViewPersistsImmediately(t *testing.T) {
	st := openSettingsStore(t)
	a := testApp(localViewTestTracks()...)
	a.st = st
	a.setLibraryView(libraryViewGenres)
	if raw, _ := st.GetSetting(store.KeyLocalView); raw != store.ValLocalViewGenres {
		t.Fatalf("local_view after genres = %q", raw)
	}
	a.setLibraryView(libraryViewAlbums)
	if raw, _ := st.GetSetting(store.KeyLocalView); raw != store.ValLocalViewAlbums {
		t.Fatalf("local_view after albums = %q", raw)
	}
	a.setLibraryView(libraryViewTracks)
	if raw, _ := st.GetSetting(store.KeyLocalView); raw != store.ValLocalViewTracks {
		t.Fatalf("local_view after tracks = %q", raw)
	}
	// Cycle persists each step too.
	a.cycleLibraryView()
	if raw, _ := st.GetSetting(store.KeyLocalView); raw != store.ValLocalViewAlbums {
		t.Fatalf("local_view after cycle = %q", raw)
	}
}

func TestSaveSessionPersistsLocalView(t *testing.T) {
	st := openSettingsStore(t)
	a := &App{st: st}
	a.view = libraryViewArtists
	a.saveSession()
	if raw, _ := st.GetSetting(store.KeyLocalView); raw != store.ValLocalViewArtists {
		t.Fatalf("persisted local_view = %q", raw)
	}
}

func TestRestoreLocalViewAndRebuildGroups(t *testing.T) {
	st := openSettingsStore(t)
	if err := st.SetSetting(store.KeyLocalView, store.ValLocalViewGenres); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if prefs.localView != libraryViewGenres {
		t.Fatalf("restored localView = %v, want genres", prefs.localView)
	}
	a := testApp(localViewTestTracks()...)
	a.st = st
	a.view = prefs.localView
	a.groupsDirty = true
	groups := a.activeGroups()
	if len(groups) != 2 || a.view != libraryViewGenres {
		t.Fatalf("restored genres view groups = %+v view=%v", groups, a.view)
	}
	if err := st.SetSetting(store.KeyLocalView, "nonsense"); err != nil {
		t.Fatal(err)
	}
	if prefs := restorePreferences(st); prefs.localView != libraryViewTracks {
		t.Fatalf("invalid localView = %v, want tracks", prefs.localView)
	}
}
