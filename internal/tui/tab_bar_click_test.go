package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func tabClickPoint(a *App, want tabID) (int, int) {
	for i := 0; i < a.frameTabHitCount; i++ {
		h := a.frameTabHits[i]
		if h.tab == want {
			return (h.x0 + h.x1) / 2, topPad
		}
	}
	return -1, -1
}

func tabClickApp(t *testing.T) *App {
	a, _ := reorderTestApp(t)
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.mqRow = NewMarquee("", marqueeSep)
	return a
}

func TestTabBarClickSwitchesTabs(t *testing.T) {
	a := tabClickApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.W, a.H = 120, 30
	a.savedLocalQuery = "miles"
	_ = a.View()
	if a.frameTabHitCount != int(tabCount) {
		t.Fatalf("tab hits = %d, want %d", a.frameTabHitCount, int(tabCount))
	}
	x, y := tabClickPoint(a, tabLocal)
	if x < 0 {
		t.Fatal("no Local tab hit recorded")
	}
	click(a, x, y)
	if a.activeTab != tabLocal {
		t.Fatalf("activeTab = %v, want Local", a.activeTab)
	}
	if a.searchInput.Value() != "miles" {
		t.Fatalf("local query not restored: %q", a.searchInput.Value())
	}
	// Clicking the active Local tab is a no-op.
	if a.frameTabHitCount != int(tabCount) {
		t.Fatalf("tab hits after switch = %d", a.frameTabHitCount)
	}
	x, y = tabClickPoint(a, tabLocal)
	click(a, x, y)
	if a.activeTab != tabLocal {
		t.Fatalf("active tab click changed tab to %v", a.activeTab)
	}
	// Clicking Playlists switches back.
	x, y = tabClickPoint(a, tabPlaylist)
	click(a, x, y)
	if a.activeTab != tabPlaylist {
		t.Fatalf("activeTab = %v, want Playlists", a.activeTab)
	}
}

func TestTabBarClickLoadsPlaylistsAndIgnoresBlank(t *testing.T) {
	a := testApp()
	a.st = openActionTestStore(t)
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.mqRow = NewMarquee("", marqueeSep)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	_ = a.View()
	x, y := tabClickPoint(a, tabPlaylist)
	if x < 0 {
		t.Fatal("no Playlists tab hit recorded")
	}
	// Blank fill to the right of the last tab is ignored.
	last := a.frameTabHits[a.frameTabHitCount-1]
	click(a, last.x1+2, y)
	if a.activeTab != tabLocal {
		t.Fatalf("blank click switched to %v", a.activeTab)
	}
	// Clicks away from the tab bar row are ignored.
	click(a, x, y+1)
	if a.activeTab != tabLocal {
		t.Fatalf("body row click switched to %v", a.activeTab)
	}
	// Right/middle buttons and release are ignored.
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonRight, Action: tea.MouseActionPress})
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
	if a.activeTab != tabLocal {
		t.Fatalf("non-left mouse switched to %v", a.activeTab)
	}
	cmd := a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if a.activeTab != tabPlaylist {
		t.Fatalf("click did not switch to Playlists: %v", a.activeTab)
	}
	if cmd == nil {
		t.Fatal("switching to Playlists with no loaded playlists should load playlists")
	}
	if msg, ok := cmd().(playlistsLoadedMsg); !ok || msg.err != nil {
		t.Fatalf("expected playlistsLoadedMsg, got %T", cmd())
	}
	_ = store.FavoritesPlaylistID
}

func TestTabBarClickIgnoredWithOverlayAndFullscreen(t *testing.T) {
	a := tabClickApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.W, a.H = 120, 30
	_ = a.View()
	x, y := tabClickPoint(a, tabLocal)
	if x < 0 {
		t.Fatal("no Local tab hit recorded")
	}
	// Fullscreen: frame clears tab hits and view is not normal.
	a.currentView = viewFullscreen
	_ = a.View()
	click(a, x, y)
	if a.activeTab != tabPlaylist {
		t.Fatalf("fullscreen click switched to %v", a.activeTab)
	}
	// Overlay open: clicks are ignored.
	a.currentView = viewNormal
	a.activeOvl = overlayHelp
	_ = a.View()
	click(a, x, y)
	if a.activeTab != tabPlaylist || a.activeOvl != overlayHelp {
		t.Fatalf("overlay click changed state: tab=%v ovl=%v", a.activeTab, a.activeOvl)
	}
}
