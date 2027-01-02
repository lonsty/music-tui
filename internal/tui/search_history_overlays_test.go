package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSearchHistoryWorksInQueueOverlaySearch(t *testing.T) {
	a := newQueueSearchApp(t)
	a.recordSearchQuery("miles")
	a.recordSearchQuery("autumn")
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayQueueSearch {
		t.Fatalf("activeOvl = %v, want queue search", a.activeOvl)
	}
	a.searchInput.SetValue("draft")
	// Ctrl+P recalls newest ("autumn") and re-filters the queue to 1 row.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if got := a.searchInput.Value(); got != "autumn" {
		t.Fatalf("ctrl+p input = %q, want autumn", got)
	}
	if a.qQuery != "autumn" || a.queueViewLen() != 1 || a.queueIDAt(0) != "t3" {
		t.Fatalf("queue filter after recall: q=%q len=%d", a.qQuery, a.queueViewLen())
	}
	// Ctrl+P again goes older ("miles"), matching two rows.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.qQuery != "miles" || a.queueViewLen() != 2 {
		t.Fatalf("second recall: q=%q len=%d", a.qQuery, a.queueViewLen())
	}
	// Ctrl+N walks forward to "autumn" then past newest back to draft.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if a.searchInput.Value() != "autumn" || a.queueViewLen() != 1 {
		t.Fatalf("ctrl+n input=%q len=%d", a.searchInput.Value(), a.queueViewLen())
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if got := a.searchInput.Value(); got != "draft" {
		t.Fatalf("ctrl+n draft = %q, want draft", got)
	}
	if a.qQuery != "draft" || a.queueViewLen() != 0 {
		t.Fatalf("draft filter: q=%q len=%d, want draft with no matches", a.qQuery, a.queueViewLen())
	}
	// Ctrl+X deletes the recalled entry and persists.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if len(a.searchHistory) != 1 || a.searchHistory[0] != "miles" {
		t.Fatalf("history after delete = %v", a.searchHistory)
	}
	if a.searchInput.Value() != "miles" || a.queueViewLen() != 2 {
		t.Fatalf("after delete input=%q len=%d", a.searchInput.Value(), a.queueViewLen())
	}
}

func TestSearchHistoryWorksInRecentOverlaySearch(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.recordSearchQuery("blue")
	a.openRecentSearch(t)
	a.searchInput.SetValue("autumn")
	a.applyRecentFilter()
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "blue" || a.rQuery != "blue" {
		t.Fatalf("recent recall: input=%q q=%q", a.searchInput.Value(), a.rQuery)
	}
	if a.recentViewLen() != 2 {
		t.Fatalf("recent view len = %d, want 2", a.recentViewLen())
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if a.searchInput.Value() != "autumn" || a.rQuery != "autumn" {
		t.Fatalf("recent draft: input=%q q=%q", a.searchInput.Value(), a.rQuery)
	}
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t3" {
		t.Fatalf("recent draft view len=%d", a.recentViewLen())
	}
}

func TestSearchHistoryWorksInTopPlayedOverlaySearch(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	openTopPlayed(t, a)
	a.recordSearchQuery("autumn")
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayTopPlayedSearch {
		t.Fatalf("activeOvl = %v, want top played search", a.activeOvl)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "autumn" || a.tpQuery != "autumn" {
		t.Fatalf("top played recall: input=%q q=%q", a.searchInput.Value(), a.tpQuery)
	}
	if a.topPlayedViewLen() != 1 || a.topPlayedAt(0).Track.ID != "t3" {
		t.Fatalf("top played filtered = %d", a.topPlayedViewLen())
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if a.tpQuery != "" || a.topPlayedViewLen() != 3 || len(a.searchHistory) != 0 {
		t.Fatalf("top played delete: q=%q len=%d hist=%v", a.tpQuery, a.topPlayedViewLen(), a.searchHistory)
	}
}

func TestSearchHistoryWorksInDuplicatesOverlaySearch(t *testing.T) {
	a := duplicatesSortApp(t)
	a.recordSearchQuery("green")
	a.activeOvl = overlayDuplicates
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayDuplicatesSearch {
		t.Fatalf("activeOvl = %v, want duplicates search", a.activeOvl)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "green" || a.dupQuery != "green" {
		t.Fatalf("duplicates recall: input=%q q=%q", a.searchInput.Value(), a.dupQuery)
	}
	if a.duplicatesViewLen() != 1 {
		t.Fatalf("duplicates filtered view len = %d, want 1", a.duplicatesViewLen())
	}
	if g, ok := a.duplicatesAt(0); !ok || len(g.Tracks) == 0 || g.Tracks[0].Title != "Green" {
		t.Fatalf("duplicates filtered group = %+v", g)
	}
}

func TestSearchHistoryWorksInListeningStatsSearch(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	a.recordSearchQuery("s:miles")
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayListeningStatsSearch {
		t.Fatalf("activeOvl = %v, want listening stats search", a.activeOvl)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "s:miles" || a.lsQuery != "s:miles" {
		t.Fatalf("stats recall: input=%q q=%q", a.searchInput.Value(), a.lsQuery)
	}
	if a.lsStats.TotalPlays != 2 {
		t.Fatalf("filtered total plays = %d, want 2", a.lsStats.TotalPlays)
	}
	// Ctrl+N back to the empty draft restores the unfiltered aggregate.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if a.lsQuery != "" || a.lsStats.TotalPlays != 3 {
		t.Fatalf("stats draft: q=%q plays=%d", a.lsQuery, a.lsStats.TotalPlays)
	}
}

func TestSearchHistoryWorksInAddToPlaylistSearch(t *testing.T) {
	a, _ := addToPlaylistSearchApp(t)
	a.recordSearchQuery("night")
	_ = a.handleAddToPlaylistKey(runeMsg("/"))
	if a.activeOvl != overlayAddToPlaylistSearch {
		t.Fatalf("activeOvl = %v, want add-to-playlist search", a.activeOvl)
	}
	before := a.ovlPlaylistViewLen()
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "night" || a.ovlPlQuery != "night" {
		t.Fatalf("add-to-playlist recall: input=%q q=%q", a.searchInput.Value(), a.ovlPlQuery)
	}
	if a.ovlPlaylistViewLen() != 2 || a.ovlPlaylistViewLen() == before && before == 2 {
		t.Fatalf("add-to-playlist filtered len = %d (before %d)", a.ovlPlaylistViewLen(), before)
	}
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if a.searchInput.Value() != "" || a.ovlPlQuery != "" || a.ovlPlaylistViewLen() != before {
		t.Fatalf("add-to-playlist draft: input=%q q=%q len=%d", a.searchInput.Value(), a.ovlPlQuery, a.ovlPlaylistViewLen())
	}
}

func TestSearchHistoryWorksInPlaylistTracksSearch(t *testing.T) {
	a := newPlaylistSearchApp()
	a.recordSearchQuery("blue")
	a.openPlaylistSearch(t)
	a.searchInput.SetValue("autumn")
	a.applyPlaylistFilter()
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "blue" || a.plSearchQuery != "blue" {
		t.Fatalf("playlist tracks recall: input=%q q=%q", a.searchInput.Value(), a.plSearchQuery)
	}
	if a.playlistViewLen() != 2 {
		t.Fatalf("playlist tracks filtered len = %d, want 2", a.playlistViewLen())
	}
	if a.filteredLen() != 3 {
		t.Fatalf("local list modified: len=%d", a.filteredLen())
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if a.searchInput.Value() != "autumn" || a.plSearchQuery != "autumn" || a.playlistViewLen() != 1 {
		t.Fatalf("playlist tracks draft: input=%q q=%q len=%d", a.searchInput.Value(), a.plSearchQuery, a.playlistViewLen())
	}
}

func TestSearchHistoryWorksInPlaylistListSearch(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.recordSearchQuery("night")
	a.openPlaylistListSearch(t)
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "night" || a.plListQuery != "night" {
		t.Fatalf("playlist list recall: input=%q q=%q", a.searchInput.Value(), a.plListQuery)
	}
	if a.playlistListViewLen() != 2 {
		t.Fatalf("playlist list filtered len = %d, want 2", a.playlistListViewLen())
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if a.searchInput.Value() != "" || a.plListQuery != "" || a.playlistListViewLen() != 4 {
		t.Fatalf("playlist list draft: input=%q q=%q len=%d", a.searchInput.Value(), a.plListQuery, a.playlistListViewLen())
	}
}

func TestSearchHistoryWorksInHelpAndSettingsSearch(t *testing.T) {
	// Help search.
	a := helpSearchApp()
	a.recordSearchQuery("queue")
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayHelpSearch {
		t.Fatalf("activeOvl = %v, want help search", a.activeOvl)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "queue" || a.helpQuery != "queue" {
		t.Fatalf("help recall: input=%q query=%q", a.searchInput.Value(), a.helpQuery)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if a.searchInput.Value() != "" || a.helpQuery != "" || len(a.searchHistory) != 0 {
		t.Fatalf("help delete: input=%q query=%q hist=%v", a.searchInput.Value(), a.helpQuery, a.searchHistory)
	}

	// Settings search.
	b := settingsSearchApp(t)
	b.recordSearchQuery("theme")
	b.handleKey(runeMsg("/"))
	if b.activeOvl != overlaySettingsSearch {
		t.Fatalf("activeOvl = %v, want settings search", b.activeOvl)
	}
	b.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if b.searchInput.Value() != "theme" || b.settingsQuery != "theme" {
		t.Fatalf("settings recall: input=%q query=%q", b.searchInput.Value(), b.settingsQuery)
	}
	if b.settingsActive != settingsFieldTheme {
		t.Fatalf("settings active field = %v, want theme", b.settingsActive)
	}
	b.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if b.searchInput.Value() != "" || b.settingsQuery != "" || len(b.searchHistory) != 0 {
		t.Fatalf("settings delete: input=%q query=%q hist=%v", b.searchInput.Value(), b.settingsQuery, b.searchHistory)
	}
}
