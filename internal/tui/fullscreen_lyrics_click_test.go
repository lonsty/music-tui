package tui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/lyrics"
)

func fullscreenLyricsClickApp(t *testing.T) *App {
	t.Helper()
	a := fullPanelTestApp(true, false)
	a.W, a.H = 120, 30
	a.synced = true
	a.lines = []lyrics.Line{
		{Time: 0, Text: "line zero"},
		{Time: 10 * time.Second, Text: "line one"},
		{Time: 20 * time.Second, Text: "line two"},
		{Time: 30 * time.Second, Text: "line three"},
		{Time: 40 * time.Second, Text: "line four"},
		{Time: 50 * time.Second, Text: "line five"},
		{Time: 60 * time.Second, Text: "line six"},
		{Time: 70 * time.Second, Text: "line seven"},
	}
	a.activeIdx = 2
	a.browseCenterIdx = -1
	_ = a.View()
	return a
}

func TestFullscreenLyricsClickPinsAndSeeks(t *testing.T) {
	a := fullscreenLyricsClickApp(t)
	if !a.fullLyricsVisible() {
		t.Fatal("test terminal too narrow for lyrics panel")
	}
	h := a.frameHit
	if !h.valid || h.kind != hitFullscreenLyrics {
		t.Fatalf("hit = %+v, want fullscreen lyrics", h)
	}
	// Click the centre row + 1: in follow mode centre is activeIdx (2), so the
	// clicked line is 3.
	x := (h.x0 + h.x1) / 2
	y := h.rowTop + (h.rowEnd-h.rowTop)/2 + 1
	click(a, x, y)
	if a.browseCenterIdx != 3 {
		t.Fatalf("browseCenterIdx = %d, want 3", a.browseCenterIdx)
	}
	// Second click on the same line seeks and returns to follow mode.
	_ = a.View()
	y = a.frameHit.rowTop + (a.frameHit.rowEnd-a.frameHit.rowTop)/2
	cmd := a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if cmd == nil {
		t.Fatal("second click did not return seek command")
	}
	if a.browseCenterIdx != -1 {
		t.Fatalf("browseCenterIdx after seek = %d, want -1 (follow)", a.browseCenterIdx)
	}
}

func TestFullscreenLyricsClickIgnoresChromeAndOverlay(t *testing.T) {
	a := fullscreenLyricsClickApp(t)
	h := a.frameHit
	x := (h.x0 + h.x1) / 2
	// Header rows (title/divider) and border are ignored.
	click(a, x, h.rowTop-1)
	click(a, x, h.rowTop-2)
	click(a, h.x0-1, h.rowTop+2)
	if a.browseCenterIdx != -1 {
		t.Fatalf("chrome click moved browse cursor: %d", a.browseCenterIdx)
	}
	// Right panel area of the player block is ignored.
	click(a, 2, h.rowTop+2)
	if a.browseCenterIdx != -1 {
		t.Fatalf("player panel click moved browse cursor: %d", a.browseCenterIdx)
	}
	// With an overlay open the lyrics panel is not interactive.
	a.activeOvl = overlayHelp
	_ = a.View()
	if a.frameHit.kind == hitFullscreenLyrics {
		t.Fatal("overlay left lyrics hit region active")
	}
}

func TestFullscreenLyricsClickUnsyncedIgnored(t *testing.T) {
	a := fullscreenLyricsClickApp(t)
	a.synced = false
	_ = a.View()
	if a.frameHit.kind == hitFullscreenLyrics {
		t.Fatal("unsynced lyrics recorded a hit region")
	}
}
