package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func sortTestApp() *App {
	tracks := []library.Track{
		{ID: "t1", Title: "Zebra", Artist: "B", Album: "Alpha", Year: "2001", TrackNumber: "1", Duration: 3 * time.Minute, FileFormat: "MP3"},
		{ID: "t2", Title: "apple", Artist: "A", Album: "Beta", Year: "1999", TrackNumber: "2", Duration: 5 * time.Minute, FileFormat: "FLAC"},
		{ID: "t3", Title: "Album", Artist: "A", Album: "Alpha", TrackNumber: "3", Duration: 2 * time.Minute, FileFormat: "WAV"},
	}
	for i := range tracks {
		tracks[i].Path = "/music/" + tracks[i].ID + ".mp3"
	}
	library.SortByArtistAlbum(tracks)
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	return a
}

func localIDs(a *App) []string {
	ids := make([]string, a.filteredLen())
	for i := range ids {
		ids[i] = a.filteredTrack(i).ID
	}
	return ids
}

func TestSortOrderKeyBinding(t *testing.T) {
	a := sortTestApp()
	for _, scopes := range [][]Scope{
		{scopeLocalTracks, scopeTracklist, scopeGlobal},
		{scopeLocalGroups, scopeGroup, scopeGlobal},
	} {
		action, ok := registry.Resolve(scopes, runeMsg("o"), a)
		if !ok || action != actionCycleSort {
			t.Errorf("scopes %v: o resolved to %q ok=%v, want %s", scopes, action, ok, actionCycleSort)
		}
	}
	for _, scopes := range [][]Scope{
		{scopePlaylistList, scopeGlobal},
		{scopePlaylistTracks, scopeTracklist, scopeGlobal},
	} {
		if action, ok := registry.Resolve(scopes, runeMsg("o"), a); ok && action == actionCycleSort {
			t.Errorf("scopes %v: playlist scope resolved o to cycle_sort", scopes)
		}
	}
}

func TestSortOrderCycleUpdatesListAndStatus(t *testing.T) {
	a := sortTestApp()
	// Default order: t2? default is album artist/year/album/track: A: t3 (no year -> last), t2 1999; B: t1.
	if got := strings.Join(localIDs(a), ","); got != "t2,t3,t1" {
		t.Fatalf("default order = %s, want t2,t3,t1", got)
	}
	a.handleKey(runeMsg("o"))
	if a.sortOrder != library.SortTitle {
		t.Fatalf("sortOrder = %v, want SortTitle", a.sortOrder)
	}
	if got := strings.Join(localIDs(a), ","); got != "t3,t2,t1" {
		t.Fatalf("title order = %s, want t3,t2,t1", got)
	}
	if !strings.Contains(a.statusMsg, T("sort_title")) {
		t.Fatalf("status = %q, want title sort label", a.statusMsg)
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("status message expiry not set")
	}
}

func TestSortOrderCursorFollowsTrack(t *testing.T) {
	a := sortTestApp()
	a.cursorPos = 2 // t1 (Zebra) in default order
	a.syncRowMarquee()
	a.handleKey(runeMsg("o")) // title order: t3, t2, t1
	if a.cursorPos != 2 {
		t.Fatalf("cursor after title sort = %d, want 2", a.cursorPos)
	}
	if got := a.cursorTrack(); got == nil || got.ID != "t1" {
		t.Fatalf("cursor track after title sort = %v, want t1", got)
	}
	if !strings.Contains(a.mqRow.text, "Zebra") {
		t.Fatalf("marquee = %q, want Zebra", a.mqRow.text)
	}
}

func TestSortOrderPersistsAndRestores(t *testing.T) {
	a := sortTestApp()
	st, err := store.Open(t.TempDir() + "/sort.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	a.st = st
	a.handleKey(runeMsg("o"))
	a.handleKey(runeMsg("o"))
	if a.sortOrder != library.SortAlbum {
		t.Fatalf("sortOrder = %v, want SortAlbum", a.sortOrder)
	}
	raw, _ := st.GetSetting(store.KeySortOrder)
	if raw != library.SortOrderKey(library.SortAlbum) {
		t.Fatalf("persisted sort = %q", raw)
	}
	prefs := restorePreferences(st)
	if prefs.sortOrder != library.SortAlbum {
		t.Fatalf("restored sort = %v, want SortAlbum", prefs.sortOrder)
	}
}

func TestSortOrderStartupSortsTracks(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/start.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.SetSetting(store.KeySortOrder, library.SortOrderKey(library.SortYear)); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "old", Title: "Old", Artist: "A", Album: "X", Year: "1990", Path: "/m/old.mp3"},
		{ID: "new", Title: "New", Artist: "A", Album: "X", Year: "2020", Path: "/m/new.mp3"},
	}
	a := NewApp(nil, st, "", tracks, nil)
	if a.sortOrder != library.SortYear {
		t.Fatalf("sortOrder = %v, want SortYear", a.sortOrder)
	}
	if got := strings.Join(localIDs(a), ","); got != "new,old" {
		t.Fatalf("startup order = %s, want new,old", got)
	}
}

func TestSortOrderScanDoneKeepsOrder(t *testing.T) {
	a := sortTestApp()
	a.sortOrder = library.SortYear
	tracks := []library.Track{
		{ID: "old", Title: "Old", Artist: "A", Album: "X", Year: "1990", Path: "/m/old.mp3"},
		{ID: "new", Title: "New", Artist: "A", Album: "X", Year: "2020", Path: "/m/new.mp3"},
	}
	a.Update(scanDoneMsg{tracks: tracks})
	if got := strings.Join(localIDs(a), ","); got != "new,old" {
		t.Fatalf("post-scan order = %s, want new,old", got)
	}
}

func TestSortOrderGroupViewCyclesAndRebuilds(t *testing.T) {
	a := sortTestApp()
	a.view = libraryViewAlbums
	_ = a.activeGroups()
	// Album groups in default order: Alpha first (t3 has no year -> last
	// within A; but group order follows first track occurrence: t2 Beta?).
	before := len(a.activeGroups())
	a.handleKey(runeMsg("o"))
	if a.sortOrder != library.SortTitle {
		t.Fatalf("group view o did not cycle sort: %v", a.sortOrder)
	}
	if got := len(a.activeGroups()); got != before {
		t.Fatalf("group count changed: %d -> %d", before, got)
	}
	if !a.groupsBuilt || a.groupsDirty {
		t.Fatal("group cache not rebuilt cleanly")
	}
}

func TestSortOrderInvalidSettingFallsBack(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/bad.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.SetSetting(store.KeySortOrder, "nonsense"); err != nil {
		t.Fatal(err)
	}
	if prefs := restorePreferences(st); prefs.sortOrder != library.SortArtistAlbum {
		t.Fatalf("sortOrder = %v, want default", prefs.sortOrder)
	}
}

func TestSortOrderPreservesSelectionWhenHidden(t *testing.T) {
	a := sortTestApp()
	a.searchInput.SetValue("a")
	a.applyFilter()
	a.cursorPos = 0
	a.handleKey(runeMsg("o"))
	if a.cursorPos < 0 || a.cursorPos >= a.filteredLen() {
		t.Fatalf("cursor %d out of range %d", a.cursorPos, a.filteredLen())
	}
	if got := a.cursorTrack(); got == nil {
		t.Fatal("cursor track nil after cycle")
	}
}

func TestSortOrderHelpListsBinding(t *testing.T) {
	a := sortTestApp()
	found := false
	for _, sec := range a.helpSectionsRendered(scopeLocalTracks) {
		for _, row := range sec.rows {
			if row.action == actionCycleSort {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("help overlay does not list library.cycle_sort")
	}
}

func TestSortOrderAsciiStatusPlain(t *testing.T) {
	a := sortTestApp()
	a.cursorPos = 0
	a.handleKey(runeMsg("o"))
	out := a.View()
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii view contains SGR after sort cycle")
	}
	if !strings.Contains(out, T("sort_status")[:strings.Index(T("sort_status"), "%")]) {
		t.Fatalf("status message missing from view:\n%s", out)
	}
	_ = tea.KeyMsg{}
}

func TestCycleSortOrderIncludesRecentlyAdded(t *testing.T) {
	prev := library.SortRecentlyAdded
	next := library.NextSortOrder(prev)
	if next != library.SortGenre {
		t.Fatalf("NextSortOrder(SortRecentlyAdded) = %v, want SortGenre", next)
	}
	if got := library.NextSortOrder(library.SortGenre); got != library.SortPlayCount {
		t.Fatalf("NextSortOrder(SortGenre) = %v, want SortPlayCount", got)
	}
	if got := library.NextSortOrder(library.SortPlayCount); got != library.SortRating {
		t.Fatalf("NextSortOrder(SortPlayCount) = %v, want SortRating", got)
	}
	if got := library.NextSortOrder(library.SortRating); got != library.SortLastPlayed {
		t.Fatalf("NextSortOrder(SortRating) = %v, want SortLastPlayed", got)
	}
	if got := library.NextSortOrder(library.SortLastPlayed); got != library.SortArtistAlbum {
		t.Fatalf("NextSortOrder(SortLastPlayed) = %v, want SortArtistAlbum", got)
	}
	if got := sortOrderLabel(library.SortRecentlyAdded); got == "" || got == "sort_recently_added" {
		t.Fatalf("sortOrderLabel(SortRecentlyAdded) = %q", got)
	}
	a := testApp(
		library.Track{ID: "t1", Title: "One", AddedAt: time.Unix(100, 0)},
		library.Track{ID: "t2", Title: "Two", AddedAt: time.Unix(300, 0)},
		library.Track{ID: "t3", Title: "Three"},
	)
	a.sortOrder = library.SortRecentlyAdded - 1 // SortFormat
	a.cycleSortOrder()
	if a.sortOrder != library.SortRecentlyAdded {
		t.Fatalf("sortOrder = %v, want SortRecentlyAdded", a.sortOrder)
	}
	if len(a.filteredIdxs) != 3 || a.tracks[a.filteredIdxs[0]].ID != "t2" || a.tracks[a.filteredIdxs[2]].ID != "t3" {
		t.Fatalf("recently-added order = %+v", a.tracks)
	}
	if !strings.Contains(a.statusMsg, T("sort_recently_added")) {
		t.Fatalf("status = %q, want recently added label", a.statusMsg)
	}
}

func TestSortOrderLabelGenre(t *testing.T) {
	if got := sortOrderLabel(library.SortGenre); got == "" || got == "sort_genre" {
		t.Fatalf("sortOrderLabel(SortGenre) = %q", got)
	}
}
