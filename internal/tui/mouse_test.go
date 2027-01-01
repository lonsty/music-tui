package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func wheelTestApp() *App {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C"},
		library.Track{ID: "t4", Path: "/m/4.mp3", Title: "Four", Artist: "D"},
		library.Track{ID: "t5", Path: "/m/5.mp3", Title: "Five", Artist: "E"},
		library.Track{ID: "t6", Path: "/m/6.mp3", Title: "Six", Artist: "F"},
		library.Track{ID: "t7", Path: "/m/7.mp3", Title: "Seven", Artist: "G"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	return a
}

func TestMouseWheelScrollsTrackList(t *testing.T) {
	a := wheelTestApp()
	a.cursorPos = 0
	if cmd := a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown}); cmd != nil {
		t.Fatalf("wheel down returned %v, want nil cmd", cmd)
	}
	if a.cursorPos != 3 {
		t.Fatalf("cursor after wheel down = %d, want 3", a.cursorPos)
	}
	a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if a.cursorPos != 0 {
		t.Fatalf("cursor after wheel up = %d, want 0", a.cursorPos)
	}
	// Clamps at the bottom.
	a.cursorPos = 5
	a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	if a.cursorPos != 6 {
		t.Fatalf("cursor clamped at end = %d, want 6", a.cursorPos)
	}
	// Other buttons and motion leave state untouched.
	a.cursorPos = 2
	a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonNone, Action: tea.MouseActionMotion})
	if a.cursorPos != 2 {
		t.Fatalf("non-wheel mouse event moved cursor to %d", a.cursorPos)
	}
}

func TestMouseWheelScrollsHelpOverlayWithoutCrossingTop(t *testing.T) {
	a := wheelTestApp()
	a.activeOvl = overlayHelp
	a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	if a.ovlScrollRow != 3 {
		t.Fatalf("help scroll after wheel down = %d, want 3", a.ovlScrollRow)
	}
	a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if a.ovlScrollRow != 0 {
		t.Fatalf("help scroll after wheel up = %d, want 0", a.ovlScrollRow)
	}
	a.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if a.ovlScrollRow != 0 {
		t.Fatalf("help scroll crossed top = %d, want 0", a.ovlScrollRow)
	}
}

func TestMouseWheelViaUpdateMessage(t *testing.T) {
	a := wheelTestApp()
	a.cursorPos = 0
	_, _ = a.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	if a.cursorPos != 3 {
		t.Fatalf("cursor via Update = %d, want 3", a.cursorPos)
	}
}
