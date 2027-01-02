package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/lyrics"
)

func controlPoint(a *App, action ActionID) (int, int, bool) {
	for _, h := range a.frameControls {
		if h.action == action {
			return (h.x0 + h.x1) / 2, h.y, true
		}
	}
	return 0, 0, false
}

// applyClickCmd runs a synchronous click command and feeds its message back
// into the app so state transitions (like play mode or favorite toggles)
// settle immediately.
func applyClickCmd(t *testing.T, a *App, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		return
	}
	msg := cmd()
	if msg == nil {
		return
	}
	if _, ok := msg.(noopMsg); ok {
		return
	}
	a.Update(msg)
}

func TestPlayerControlClickMiniPausePrevNext(t *testing.T) {
	a := seekClickTestApp(t)
	a.W, a.H = 130, 34
	_ = a.View()
	if len(a.frameControls) == 0 {
		t.Fatal("mini player recorded no control hits")
	}
	// Play/pause icon toggles through the player.
	x, y, ok := controlPoint(a, actionPause)
	if !ok {
		t.Fatalf("no pause control hit: %+v", a.frameControls)
	}
	before := a.player.State()
	// The pause action runs as a command: execute it to flip the player.
	cmd := a.handleLeftClick(x, y)
	if cmd == nil {
		t.Fatal("pause click returned no command")
	}
	_ = cmd()
	after := a.player.State()
	if before == audio.StatePlaying && after != audio.StatePaused {
		t.Fatalf("state after pause click = %v, want paused", after)
	}
	if before != audio.StatePlaying && after != audio.StatePlaying {
		t.Fatalf("state after pause click = %v, want playing", after)
	}
	// Next icon advances to the next track.
	_ = a.View()
	x, y, ok = controlPoint(a, actionNext)
	if !ok {
		t.Fatal("no next control hit")
	}
	nextCmd := a.handleLeftClick(x, y)
	if nextCmd == nil {
		t.Fatal("next click returned no command")
	}
	// Previous icon: at position 0 pops history or wraps; just verify a
	// command was produced (or restart path) without panicking.
	_ = a.View()
	x, y, ok = controlPoint(a, actionPrev)
	if !ok {
		t.Fatal("no prev control hit")
	}
	_ = a.handleLeftClick(x, y)
}

func TestPlayerControlClickModeMuteAndFavorite(t *testing.T) {
	a := seekClickTestApp(t)
	a.W, a.H = 130, 34
	_ = a.View()
	// Mode cycles.
	x, y, ok := controlPoint(a, actionMode)
	if !ok {
		t.Fatalf("no mode control hit: %+v", a.frameControls)
	}
	beforeMode := a.playMode
	applyClickCmd(t, a, a.handleLeftClick(x, y))
	if a.playMode == beforeMode {
		t.Fatalf("play mode unchanged after mode click: %v", a.playMode)
	}
	// Mute toggles volume.
	_ = a.View()
	x, y, ok = controlPoint(a, actionMute)
	if !ok {
		t.Fatal("no mute control hit")
	}
	vBefore := a.volume
	click(a, x, y)
	if (vBefore > 0) != (a.volume == 0) {
		t.Fatalf("volume after mute click = %v (before %v)", a.volume, vBefore)
	}
	// Favorite icon toggles only with a store; without one the click is a
	// harmless no-op and must not panic or change selection.
	_ = a.View()
	x, y, ok = controlPoint(a, actionLike)
	if ok {
		click(a, x, y)
	}
}

func TestPlayerControlClickFullscreenAndMiniLyrics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		setup  func(*App)
		expect func(*App)
	}{
		{
			name:  "fullscreen",
			setup: func(a *App) { a.currentView = viewFullscreen },
		},
		{
			name: "mini-lyrics",
			setup: func(a *App) {
				a.rightMode = rightPanelLyrics
				a.synced = true
				a.lines = []lyrics.Line{{Time: 0, Text: "line one"}}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := seekClickTestApp(t)
			a.W, a.H = 130, 34
			if tc.setup != nil {
				tc.setup(a)
			}
			_ = a.View()
			if len(a.frameControls) == 0 {
				t.Fatalf("%s recorded no control hits", tc.name)
			}
			x, y, ok := controlPoint(a, actionMute)
			if !ok {
				t.Fatalf("%s: no mute control hit: %+v", tc.name, a.frameControls)
			}
			vBefore := a.volume
			click(a, x, y)
			if (vBefore > 0) != (a.volume == 0) {
				t.Fatalf("%s: volume after mute click = %v (before %v)", tc.name, a.volume, vBefore)
			}
		})
	}
}

func TestPlayerControlClickBlankAndOutsideIgnored(t *testing.T) {
	a := seekClickTestApp(t)
	a.W, a.H = 130, 34
	_ = a.View()
	var mute, next playerControlHit
	found := false
	for _, h := range a.frameControls {
		switch h.action {
		case actionMute:
			mute = h
		case actionNext:
			next = h
			found = true
		}
	}
	if !found {
		t.Fatalf("missing control hits: %+v", a.frameControls)
	}
	// Gap between next and mode icons (4-space + icon gap) is not a hit.
	gapX := next.x1 + 1
	if cmd, ok := a.handleControlBarClick(gapX, next.y); ok || cmd != nil {
		t.Fatalf("gap click unexpectedly hit control: x=%d", gapX)
	}
	// Row above the control bar is ignored.
	if _, ok := a.handleControlBarClick((mute.x0+mute.x1)/2, mute.y-1); ok {
		t.Fatal("row above controls unexpectedly hit")
	}
	// An overlay covers the panels: control clicks do nothing.
	a.activeOvl = overlayQueue
	if _, ok := a.handleControlBarClick((mute.x0+mute.x1)/2, mute.y); ok {
		t.Fatal("control click hit while overlay open")
	}
}

func TestPlayerControlClickAsciiNarrowBounds(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a := seekClickTestApp(t)
	a.W, a.H = 80, 26
	a.currentView = viewFullscreen
	_ = a.View()
	for _, h := range a.frameControls {
		if h.x0 < 0 || h.x1 >= a.W || h.y < 0 || h.y >= a.H || h.x1 < h.x0 {
			t.Fatalf("control hit out of bounds: %+v (W=%d H=%d)", h, a.W, a.H)
		}
	}
	x, y, ok := controlPoint(a, actionMute)
	if !ok {
		t.Skip("mute icon clipped at narrow width")
	}
	vBefore := a.volume
	click(a, x, y)
	if (vBefore > 0) != (a.volume == 0) {
		t.Fatalf("volume after narrow Ascii mute click = %v", a.volume)
	}
}
