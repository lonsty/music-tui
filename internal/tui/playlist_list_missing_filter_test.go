package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func missingFilterApp(t *testing.T) (*App, func()) {
	t.Helper()
	a, _ := reorderTestApp(t)
	// Favorites 0, Alpha 2, Bravo 0, Charlie 1 missing.
	a.playlists[1].MissingCount = 2
	a.playlists[2].MissingCount = 0
	a.playlists[3].MissingCount = 1
	refresh := func() {}
	return a, refresh
}

func visiblePlaylistNames(a *App) []string {
	out := make([]string, 0, a.playlistListViewLen())
	for i := 0; i < a.playlistListViewLen(); i++ {
		out = append(out, a.playlistDisplayName(a.playlistListAt(i)))
	}
	return out
}

func TestPlaylistListMissingFilterToggle(t *testing.T) {
	a, _ := missingFilterApp(t)
	a.listCursor = 2 // Bravo (no missing)
	a.handlePlaylistListKey(runeMsg("M"))
	if !a.plListMissingOnly {
		t.Fatal("M did not enable missing-only filter")
	}
	if got := strings.Join(visiblePlaylistNames(a), ","); got != "Alpha,Charlie" {
		t.Fatalf("visible = %s, want Alpha,Charlie", got)
	}
	if a.statusMsg == "" || !strings.Contains(a.statusMsg, "2") {
		t.Fatalf("status = %q, want count", a.statusMsg)
	}
	// Toggle off restores the full list and keeps the selected playlist.
	a.handlePlaylistListKey(runeMsg("M"))
	if a.plListMissingOnly {
		t.Fatal("M did not disable missing-only filter")
	}
	if got := strings.Join(visiblePlaylistNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("visible after off = %s", got)
	}
}

func TestPlaylistListMissingFilterWithNameQueryAndEsc(t *testing.T) {
	a, _ := missingFilterApp(t)
	a.activeOvl = overlaySearch
	a.searchInput.SetValue("alpha")
	a.applyPlaylistListFilter()
	a.handlePlaylistListKey(runeMsg("M"))
	if got := strings.Join(visiblePlaylistNames(a), ","); got != "Alpha" {
		t.Fatalf("combined filter = %s, want Alpha", got)
	}
	if !a.playlistListFilterVisible() {
		t.Fatal("filter should be visible")
	}
	// First Esc clears the name query only.
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.plListQuery != "" || !a.plListMissingOnly {
		t.Fatalf("after first Esc query=%q missingOnly=%v", a.plListQuery, a.plListMissingOnly)
	}
	if got := strings.Join(visiblePlaylistNames(a), ","); got != "Alpha,Charlie" {
		t.Fatalf("after first Esc visible = %s", got)
	}
	// Second Esc clears the missing filter.
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.plListMissingOnly || a.playlistListFilterVisible() {
		t.Fatal("second Esc did not clear missing filter")
	}
	if got := strings.Join(visiblePlaylistNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after second Esc visible = %s", got)
	}
}

func TestPlaylistListMissingFilterEmptyState(t *testing.T) {
	a, _ := missingFilterApp(t)
	for i := range a.playlists {
		a.playlists[i].MissingCount = 0
	}
	a.handlePlaylistListKey(runeMsg("M"))
	if a.playlistListViewLen() != 0 {
		t.Fatalf("visible = %d, want 0", a.playlistListViewLen())
	}
	out := auditANSI.ReplaceAllString(a.renderPlaylistListLevel(80, 20), "")
	if !strings.Contains(out, T("playlist_missing_filter_empty")) {
		t.Fatalf("empty state missing:\n%s", out)
	}
	// The header chip shows while filtered.
	if !strings.Contains(out, T("playlist_missing_only_chip")) {
		t.Fatalf("header chip missing:\n%s", out)
	}
	a.handlePlaylistListKey(runeMsg("M"))
	if a.plListMissingOnly {
		t.Fatal("M did not disable filter")
	}
}

func TestPlaylistListMissingFilterRefreshAfterReload(t *testing.T) {
	a, _ := missingFilterApp(t)
	a.handlePlaylistListKey(runeMsg("M"))
	// Simulate a reload where Alpha lost its missing rows: only Charlie remains.
	a.playlists[1].MissingCount = 0
	a.refreshPlaylistListFilter("Alpha")
	if got := strings.Join(visiblePlaylistNames(a), ","); got != "Charlie" {
		t.Fatalf("after refresh = %s, want Charlie", got)
	}
	if a.listCursor != 0 {
		t.Fatalf("cursor = %d, want clamped 0", a.listCursor)
	}
	// The filter survives opening a playlist and coming back.
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.depth != playlistDepthTracks {
		t.Fatalf("depth = %v, want tracks", a.depth)
	}
	a.depth = playlistDepthList
	if got := strings.Join(visiblePlaylistNames(a), ","); got != "Charlie" {
		t.Fatalf("visible after returning = %s, want Charlie", got)
	}
}

func TestPlaylistListMissingFilterKeymap(t *testing.T) {
	a, _ := missingFilterApp(t)
	got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("M"), a)
	if !ok || got != actionPlaylistListFilterMissing {
		t.Fatalf("M resolved to %q ok=%v", got, ok)
	}
	// The add-to-playlist overlay does not get the action.
	if _, ok := registry.Resolve([]Scope{scopeOverlayAddList}, runeMsg("M"), a); ok {
		t.Fatal("M should not resolve in the add-to-playlist overlay")
	}
}
