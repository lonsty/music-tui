package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

// filterEmptyLocalApp returns a Local tab app whose library has tracks but
// none of them are favorited, so the favorites-only filter yields zero rows.
func filterEmptyLocalApp(t *testing.T) *App {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	a := queueFavTestApp(t)
	a.W, a.H = 100, 30
	a.favoriteSet = map[string]struct{}{}
	a.favoriteSetReady = true
	a.favoritesOnly = false
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.applyFilter()
	return a
}

func TestLocalTrackListFavoritesFilteredEmptyState(t *testing.T) {
	a := filterEmptyLocalApp(t)
	a.handleSharedTrackListAction(a.localTrackListCtx(), actionFavoritesOnly, runeMsg("F"))
	if !a.favoritesOnly || a.filteredLen() != 0 {
		t.Fatalf("favorites filter: on=%v len=%d", a.favoritesOnly, a.filteredLen())
	}
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), 80, 12), "")
	if !strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("missing filtered empty title:\n%s", out)
	}
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("missing favorites label:\n%s", out)
	}
	bd, ok := registry.bindingFor(actionClearFilter)
	if !ok {
		t.Fatal("no clear-filter binding")
	}
	if !strings.Contains(out, bd.ShortKey) {
		t.Fatalf("missing clear hint %q:\n%s", bd.ShortKey, out)
	}
	if strings.Contains(out, T("no_tracks_hint")) {
		t.Fatalf("filtered empty state fell back to no_tracks_hint:\n%s", out)
	}
	if strings.Contains(out, T("action_settings")) {
		t.Fatalf("filtered empty state suggested settings:\n%s", out)
	}
}

func TestLocalTrackListAddedWindowFilteredEmptyState(t *testing.T) {
	a := filterEmptyLocalApp(t)
	// Tracks have zero AddedAt, so a positive window hides them all.
	a.addedWindowDays = 7
	a.applyFilter()
	if a.filteredLen() != 0 {
		t.Fatalf("added window filtered len = %d, want 0", a.filteredLen())
	}
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), 80, 12), "")
	if !strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("missing filtered empty title:\n%s", out)
	}
	if !strings.Contains(out, "Added: last 7 days") {
		t.Fatalf("missing added window label:\n%s", out)
	}
	if strings.Contains(out, T("no_tracks_hint")) {
		t.Fatalf("filtered empty state fell back to no_tracks_hint:\n%s", out)
	}
	// Esc clears the window and restores the rows.
	a.handleSharedTrackListAction(a.localTrackListCtx(), actionClearFilter, tea.KeyMsg{Type: tea.KeyEsc})
	if a.addedWindowDays != 0 || a.filteredLen() != 3 {
		t.Fatalf("after clear: window=%d len=%d", a.addedWindowDays, a.filteredLen())
	}
}

func TestLocalTrackListEmptyLibraryKeepsOriginalEmptyState(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp()
	a.W, a.H = 100, 30
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), 80, 12), "")
	if !strings.Contains(out, T("no_tracks_hint")) {
		t.Fatalf("empty library lost its hint:\n%s", out)
	}
	if strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("empty library shows filtered empty state:\n%s", out)
	}
}

func TestGroupViewFilteredEmptyState(t *testing.T) {
	a := groupPlayTestApp()
	a.favoriteSet = map[string]struct{}{}
	a.favoriteSetReady = true
	a.favoritesOnly = true
	a.groupsDirty = true
	if got := len(a.activeGroups()); got != 0 {
		t.Fatalf("favorite groups = %d, want 0", got)
	}
	out := auditANSI.ReplaceAllString(a.renderGroupList(80, 12), "")
	if !strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("missing filtered empty title:\n%s", out)
	}
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("missing favorites label:\n%s", out)
	}
	bd, _ := registry.bindingFor(actionClearFilter)
	if !strings.Contains(out, bd.ShortKey) {
		t.Fatalf("missing clear hint:\n%s", out)
	}
	if strings.Contains(out, T("no_tracks_hint")) {
		t.Fatalf("group filtered empty fell back to no_tracks_hint:\n%s", out)
	}
	// With the filter cleared the groups come back.
	a.favoritesOnly = false
	a.groupsDirty = true
	out = auditANSI.ReplaceAllString(a.renderGroupList(80, 12), "")
	if strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("cleared filters still show filtered empty state:\n%s", out)
	}
	if len(a.activeGroups()) != 3 {
		t.Fatalf("groups after clear = %d, want 3", len(a.activeGroups()))
	}
}

func TestGroupViewEmptyLibraryKeepsOriginalEmptyState(t *testing.T) {
	a := testApp()
	a.W, a.H = 100, 30
	a.view = libraryViewAlbums
	a.rebuildGroups()
	out := auditANSI.ReplaceAllString(a.renderGroupList(80, 12), "")
	if !strings.Contains(out, T("no_tracks_hint")) {
		t.Fatalf("empty library group view lost its hint:\n%s", out)
	}
	if strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("empty library group view shows filtered empty state:\n%s", out)
	}
}

func TestPlaylistTracksFavoritesFilteredEmptyState(t *testing.T) {
	a, _ := playlistFavFilterApp(t)
	// Remove the favorited track from the favorites set so the filter hides
	// every playlist track.
	a.favoriteSet = map[string]struct{}{}
	a.favoriteSetReady = true
	a.handlePlaylistTracksKey(runeMsg("F"))
	if !a.plFavoritesOnly || a.playlistViewLen() != 0 {
		t.Fatalf("playlist favorites filter: on=%v len=%d", a.plFavoritesOnly, a.playlistViewLen())
	}
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.playlistTrackCtx(), 80, 12), "")
	if !strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("missing filtered empty title:\n%s", out)
	}
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("missing favorites label:\n%s", out)
	}
	bd, _ := registry.bindingFor(actionClearFilter)
	if !strings.Contains(out, bd.ShortKey) {
		t.Fatalf("missing clear hint:\n%s", out)
	}
	if strings.Contains(out, T("playlist_tracks_empty")) {
		t.Fatalf("filtered empty playlist fell back to playlist_tracks_empty:\n%s", out)
	}
	// Esc clears the favorites filter and restores the tracks.
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.plFavoritesOnly || a.playlistViewLen() != 3 {
		t.Fatalf("after clear: on=%v len=%d", a.plFavoritesOnly, a.playlistViewLen())
	}
}

func TestPlaylistTracksSearchNoMatchEmptyStateUnchanged(t *testing.T) {
	a, _ := playlistFavFilterApp(t)
	a.searchInput.SetValue("zzzz-nothing")
	a.applyPlaylistFilter()
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.playlistTrackCtx(), 80, 12), "")
	if !strings.Contains(out, `No results for "zzzz-nothing"`) {
		t.Fatalf("search no-match text missing:\n%s", out)
	}
	if strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("search no-match used filtered empty title:\n%s", out)
	}
	_ = library.Track{}
}
