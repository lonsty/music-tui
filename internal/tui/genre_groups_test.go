package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func genreTestTracks() []library.Track {
	return []library.Track{
		{ID: "a", Title: "A", Artist: "X", Album: "Al1", Genre: "Jazz", FileFormat: "FLAC"},
		{ID: "b", Title: "B", Artist: "Y", Album: "Al2", Genre: "jazz", FileFormat: "FLAC"},
		{ID: "c", Title: "C", Artist: "Z", Album: "Al3", Genre: "Rock", FileFormat: "MP3"},
		{ID: "d", Title: "D", Artist: "W", Album: "Al4", Genre: "", FileFormat: "MP3"},
	}
}

func TestGenreGroupsBuildAndMerge(t *testing.T) {
	a := testApp(genreTestTracks()...)
	a.setLibraryView(libraryViewGenres)
	if a.view != libraryViewGenres {
		t.Fatalf("view = %v, want genres", a.view)
	}
	groups := a.activeGroups()
	if len(groups) != 3 {
		t.Fatalf("genre groups = %d, want 3", len(groups))
	}
	byTitle := map[string]int{}
	for _, g := range groups {
		byTitle[g.Title] = len(g.IDs)
	}
	if byTitle["Jazz"] != 2 || byTitle["Rock"] != 1 || byTitle[""] != 1 {
		t.Fatalf("genre group counts = %+v", byTitle)
	}
	if got := a.groupTitle(groups[2]); got != T("unknown_genre") {
		t.Fatalf("empty genre title = %q, want %q", got, T("unknown_genre"))
	}
}

func TestGenreDrilldownAndBack(t *testing.T) {
	a := testApp(genreTestTracks()...)
	a.setLibraryView(libraryViewGenres)
	groups := a.activeGroups()
	a.groupCursor = 0
	a.enterGroup()
	if a.drilldown == nil || a.drilldown.kind != libraryViewGenres {
		t.Fatalf("drilldown = %+v", a.drilldown)
	}
	if a.view != libraryViewTracks || a.filteredLen() != 2 {
		t.Fatalf("drilled view=%v len=%d, want tracks len 2", a.view, a.filteredLen())
	}
	title := a.localTrackListCtx().HeaderTitle()
	if !strings.Contains(title, groups[0].Title) {
		t.Fatalf("drilldown header %q missing genre %q", title, groups[0].Title)
	}
	a.exitDrilldown()
	if a.view != libraryViewGenres || a.filteredLen() != 4 {
		t.Fatalf("after back view=%v len=%d", a.view, a.filteredLen())
	}
}

func TestGenreGroupsQueuePlayFavoriteExport(t *testing.T) {
	a := testApp(genreTestTracks()...)
	a.setLibraryView(libraryViewGenres)
	a.groupCursor = 0
	g := a.activeGroups()[0]
	// Whole-group queue append.
	cmd := a.handleGroupAction(actionQueueGroupAppend, runeMsg("I"))
	if cmd != nil {
		t.Fatal("queue append returned unexpected cmd")
	}
	if len(a.ids) != len(g.IDs) {
		t.Fatalf("queued %d, want %d", len(a.ids), len(g.IDs))
	}
	// Export base name uses the genre name.
	if got := a.groupExportName(libraryViewGenres, g); got != g.Title {
		t.Fatalf("export name = %q, want %q", got, g.Title)
	}
	if got := a.groupExportName(libraryViewGenres, trackGroup{Title: ""}); got != T("unknown_genre") {
		t.Fatalf("unknown genre export name = %q", got)
	}
	// Render uses the Genres label and icon.
	out := auditANSI.ReplaceAllString(a.renderGroupList(60, 12), "")
	if !strings.Contains(out, T("library_view_genres")) {
		t.Fatalf("genre view header missing label:\n%s", out)
	}
	if !strings.Contains(out, T("unknown_genre")) {
		t.Fatalf("genre view missing unknown genre row:\n%s", out)
	}
}

func TestGenreGroupsFormatAndFavoritesFilter(t *testing.T) {
	a := testApp(genreTestTracks()...)
	a.formatPref = formatPrefLosslessOnly
	a.groupsDirty = true
	a.setLibraryView(libraryViewGenres)
	groups := a.activeGroups()
	if len(groups) != 1 || groups[0].Title != "Jazz" || len(groups[0].IDs) != 2 {
		t.Fatalf("lossless genre groups = %+v", groups)
	}
	a.formatPref = formatPrefAll
	a.favoriteSet = map[string]struct{}{}
	a.favoriteSetReady = true
	a.setFavoritesOnly(true, false)
	a.setLibraryView(libraryViewGenres)
	groups = a.activeGroups()
	if len(groups) != 0 {
		t.Fatalf("favorites-only genre groups = %+v, want none", groups)
	}
}

func TestGenreViewKeyBinding(t *testing.T) {
	a := testApp(genreTestTracks()...)
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	msg := runeMsg("0")
	if action, ok := registry.Resolve(a.activeScopes(), msg, a); !ok || action != actionViewGenres {
		t.Fatalf("key 0 resolved to %q (ok=%v), want %s", action, ok, actionViewGenres)
	}
	a.handleGroupKey(msg)
	if a.view != libraryViewGenres {
		t.Fatalf("view after key 0 = %v, want genres", a.view)
	}
	if a.groupCursor != 0 {
		t.Fatalf("group cursor = %d, want 0", a.groupCursor)
	}
	// While searching, switching is refused with a status hint.
	a.setLibraryView(libraryViewAlbums)
	a.searchInput.SetValue("x")
	a.setLibraryView(libraryViewGenres)
	if a.view != libraryViewAlbums || a.statusMsg == "" {
		t.Fatalf("view changed while searching: %v msg=%q", a.view, a.statusMsg)
	}
}

func TestGenreViewSearchRestoresView(t *testing.T) {
	a := testApp(genreTestTracks()...)
	a.setLibraryView(libraryViewGenres)
	a.groupCursor = 1
	a.syncSearchLibraryView(true)
	if a.view != libraryViewTracks {
		t.Fatalf("view during search = %v, want tracks", a.view)
	}
	a.syncSearchLibraryView(false)
	if a.view != libraryViewGenres || a.groupCursor != 1 {
		t.Fatalf("after search view=%v cursor=%d, want genres cursor 1", a.view, a.groupCursor)
	}
}
