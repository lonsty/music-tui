package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func TestSearchPlayAllPlaysFirstMatch(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Miles One", Artist: "Miles", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Miles Two", Artist: "Miles", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Miles Three", Artist: "Miles", FileFormat: "MP3"},
		library.Track{ID: "t4", Path: "/m/4.mp3", Title: "Other", Artist: "X", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.activeOvl = overlaySearch
	a.searchInput.SetValue("miles")
	a.applyFilter()
	a.cursorPos = 2
	if got, ok := registry.Resolve(a.activeScopes(), tea.KeyMsg{Type: tea.KeyCtrlJ}, a); !ok || got != actionSearchPlayAll {
		t.Fatalf("ctrl+j resolved to %q, want library.search_play_all", got)
	}
	cmd := a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlJ})
	if cmd == nil {
		t.Fatal("ctrl+j issued no play command")
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("search overlay remained open: %v", a.activeOvl)
	}
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d, want 0 (first match)", a.cursorPos)
	}
	if a.lastQuery != "miles" {
		t.Fatalf("lastQuery = %q, want miles", a.lastQuery)
	}
}
