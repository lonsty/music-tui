package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistFavFilterApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	all := []library.Track{
		{ID: "1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles", Album: "Kind of Blue", Duration: 71 * 1e9},
		{ID: "2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Miles", Album: "Kind of Blue", Duration: 62 * 1e9},
		{ID: "3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", Duration: 53 * 1e9},
	}
	for i := range all {
		if err := st.UpsertTrack(all[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for i := range all {
		if err := st.AddTrackToPlaylist(pl.ID, all[i].ID, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "1", 0); err != nil {
		t.Fatal(err)
	}
	a := testApp(all...)
	a.st = st
	a.W, a.H = 100, 30
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.mqRow = NewMarquee("", marqueeSep)
	a.searchInput = textinput.New()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}, pl}
	a.plTracks = append([]library.Track(nil), all...)
	a.trackCursor = 0
	msg := a.cmdLoadFavoritesSet()()
	if m, ok := msg.(favoritesSetLoadedMsg); ok && m.ids != nil {
		_, _ = a.Update(m)
	}
	return a, st
}

func playlistViewIDs(a *App) string {
	out := make([]string, 0, a.playlistViewLen())
	for i := 0; i < a.playlistViewLen(); i++ {
		out = append(out, a.playlistTrackAt(i).ID)
	}
	return strings.Join(out, ",")
}

func TestPlaylistFavoritesOnlyFilterAndEsc(t *testing.T) {
	a, st := playlistFavFilterApp(t)
	a.handlePlaylistTracksKey(runeMsg("F"))
	if !a.plFavoritesOnly {
		t.Fatal("F did not enable playlist favorites-only")
	}
	if got := playlistViewIDs(a); got != "1" {
		t.Fatalf("filtered playlist = %q, want 1", got)
	}
	if a.favoritesOnly {
		t.Fatal("playlist filter leaked into local library favoritesOnly")
	}
	if raw, _ := st.GetSetting(store.KeyFavoritesOnly); raw != "" && raw != store.ValFavoritesOnlyNo {
		t.Fatalf("favorites_only setting changed by playlist filter: %q", raw)
	}
	if a.statusMsg != T("favorites_only_on") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("playlist header missing favorites chip:\n%s", out)
	}
	// Esc clears the filter but stays in the playlist track level.
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.plFavoritesOnly {
		t.Fatal("Esc did not clear playlist favorites-only")
	}
	if a.depth != playlistDepthTracks {
		t.Fatalf("depth = %v, want tracks", a.depth)
	}
	if got := playlistViewIDs(a); got != "1,2,3" {
		t.Fatalf("restored playlist = %q", got)
	}
	// Toggling off via F also shows the off status.
	a.handlePlaylistTracksKey(runeMsg("F"))
	a.handlePlaylistTracksKey(runeMsg("F"))
	if a.plFavoritesOnly || a.statusMsg != T("favorites_only_off") {
		t.Fatalf("after second F: on=%v status=%q", a.plFavoritesOnly, a.statusMsg)
	}
}

func TestPlaylistFavoritesOnlyCombinesWithSearchAndFavoriteChanges(t *testing.T) {
	a, _ := playlistFavFilterApp(t)
	// Add track 2 to favorites so the filter keeps two tracks.
	_, _ = a.Update(favoriteChangedMsg{trackID: "2", trackTitle: "Blue Moon", isFavorite: true})
	a.handlePlaylistTracksKey(runeMsg("F"))
	if got := playlistViewIDs(a); got != "1,2" {
		t.Fatalf("filtered playlist = %q, want 1,2", got)
	}
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	if got := playlistViewIDs(a); got != "1,2" {
		t.Fatalf("filtered+search = %q, want 1,2", got)
	}
	a.typePlaylistQuery("autumn")
	if got := playlistViewIDs(a); got != "" {
		t.Fatalf("filtered+no-match = %q, want empty", got)
	}
	a.typePlaylistQuery("blue")
	// Unfavoriting track 2 removes it from the filtered view.
	_, _ = a.Update(favoriteChangedMsg{trackID: "2", trackTitle: "Blue Moon", isFavorite: false})
	if got := playlistViewIDs(a); got != "1" {
		t.Fatalf("after unlike = %q, want 1", got)
	}
	// Group removal empties the filtered view.
	_, _ = a.Update(favoritesGroupChangedMsg{ids: []string{"1"}, favorite: false})
	if got := playlistViewIDs(a); got != "" {
		t.Fatalf("after group unlike = %q, want empty", got)
	}
	// Re-favoriting restores the visible rows through the favorites set.
	_, _ = a.Update(favoritesSetLoadedMsg{ids: map[string]struct{}{"1": {}}})
	if got := playlistViewIDs(a); got != "1" {
		t.Fatalf("after favorites reload = %q, want 1", got)
	}
	// Esc with search open cancels both the search and favorites-only.
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.plFavoritesOnly || a.plSearchQuery != "" || a.searchFilterVisible() {
		t.Fatalf("esc did not clear both filters: fav=%v q=%q", a.plFavoritesOnly, a.plSearchQuery)
	}
	if got := playlistViewIDs(a); got != "1,2,3" {
		t.Fatalf("restored = %q", got)
	}
}

func TestPlaylistFavoritesOnlyClearedOnLeavingAndLocalIsolated(t *testing.T) {
	a, _ := playlistFavFilterApp(t)
	a.favoritesOnly = true
	a.plFavoritesOnly = true
	a.applyPlaylistFilter()
	// Local toggle stays independent: toggling playlist filter off keeps local on.
	a.handlePlaylistTracksKey(runeMsg("F"))
	if a.plFavoritesOnly || !a.favoritesOnly {
		t.Fatalf("toggle isolated: local=%v playlist=%v", a.favoritesOnly, a.plFavoritesOnly)
	}
	// Opening another playlist keeps the persisted playlist-scoped filter;
	// the freshly loaded tracks are filtered to favourites.
	a.plFavoritesOnly = true
	a.applyPlaylistFilter()
	a.listCursor = 1
	a.handlePlaylistListKey(runeMsg("enter"))
	if !a.plFavoritesOnly {
		t.Fatal("opening playlist dropped the persisted favorites-only filter")
	}
	// First Esc clears the favorites-only filter and stays in the track
	// level; a second Esc returns to the playlist list.
	a.plFavoritesOnly = true
	a.applyPlaylistFilter()
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.depth != playlistDepthTracks || a.plFavoritesOnly || len(a.plFiltered) != 0 {
		t.Fatalf("first esc: depth=%v on=%v filtered=%v", a.depth, a.plFavoritesOnly, a.plFiltered)
	}
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.depth != playlistDepthList {
		t.Fatalf("second esc depth=%v, want list", a.depth)
	}
}

func TestPlaylistFavoritesOnlyHelpAndReadme(t *testing.T) {
	a, _ := playlistFavFilterApp(t)
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("F"), a); !ok || got != actionFavoritesOnly {
		t.Fatalf("playlist F resolved to %q ok=%v", got, ok)
	}
	help := auditANSI.ReplaceAllString(a.renderHelpOverlay(), "")
	if !strings.Contains(help, T("action_favorites_only")) {
		t.Fatalf("help overlay missing favorites-only action:\n%s", help)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, T("action_favorites_only")) {
		t.Fatal("README key table missing favorites-only action")
	}
}
