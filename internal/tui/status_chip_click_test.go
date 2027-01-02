package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/lyrics"
)

func statusChipPoint(a *App, action ActionID) (int, int, bool) {
	for _, h := range a.frameStatusHits {
		if h.action == action {
			return (h.x0 + h.x1) / 2, h.y, true
		}
	}
	return 0, 0, false
}

func statusChipTestApp(t *testing.T) *App {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	restoreLangIcons(t)
	restoreTheme(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	a := seekClickTestApp(t)
	a.W, a.H = 130, 30
	return a
}

func TestStatusChipClickQueueBadgeOpensOverlay(t *testing.T) {
	a := statusChipTestApp(t)
	a.ids = []string{"t1"}
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionQueueOpen)
	if !ok {
		t.Fatalf("no queue badge hit: %+v", a.frameStatusHits)
	}
	if y != a.H-1 {
		t.Fatalf("status hit y = %d, want last row %d", y, a.H-1)
	}
	click(a, x, y)
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay after queue badge click = %v, want queue", a.activeOvl)
	}
}

func TestStatusChipClickSleepBadgeCancels(t *testing.T) {
	a := statusChipTestApp(t)
	a.sleepPresetIdx = 2
	a.sleepEnd = time.Now().Add(30 * time.Minute)
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionSleepCancel)
	if !ok {
		t.Fatalf("no sleep badge hit: %+v", a.frameStatusHits)
	}
	click(a, x, y)
	if a.sleepTimerActive() {
		t.Fatal("sleep timer still active after badge click")
	}
}

func TestStatusChipClickSpeedBadgeResets(t *testing.T) {
	a := statusChipTestApp(t)
	setActiveSpeed(1.5)
	t.Cleanup(func() { setActiveSpeed(1) })
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionSpeedReset)
	if !ok {
		t.Fatalf("no speed badge hit: %+v", a.frameStatusHits)
	}
	click(a, x, y)
	if ActiveSpeed() != 1 {
		t.Fatalf("speed after badge click = %v, want 1", ActiveSpeed())
	}
}

func TestStatusChipClickLofiBadgeStepsPreset(t *testing.T) {
	a := statusChipTestApp(t)
	a.retroIdx = 1
	t.Cleanup(func() { a.retroIdx = 0 })
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionLofiDown)
	if !ok {
		t.Fatalf("no lofi badge hit: %+v", a.frameStatusHits)
	}
	// The badge runs the same Lo-Fi action as the r key: one step deeper into
	// the retro presets (index +1).
	cmd := a.handleLeftClick(x, y)
	applyClickCmd(t, a, cmd)
	if a.retroIdx != 2 {
		t.Fatalf("retroIdx after lofi badge click = %d, want 2", a.retroIdx)
	}
}

func TestStatusChipClickOffsetBadgeResets(t *testing.T) {
	a := statusChipTestApp(t)
	a.synced = true
	a.lines = []lyrics.Line{{Time: 0, Text: "line"}}
	a.offset = 500 * time.Millisecond
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionResetLyricsOffset)
	if !ok {
		t.Fatalf("no offset badge hit: %+v", a.frameStatusHits)
	}
	click(a, x, y)
	if a.offset != 0 {
		t.Fatalf("offset after badge click = %v, want 0", a.offset)
	}
}

func TestStatusChipClickStateBadgeTogglesPause(t *testing.T) {
	a := statusChipTestApp(t)
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionPause)
	if !ok {
		t.Fatalf("no state badge hit: %+v", a.frameStatusHits)
	}
	cmd := a.handleLeftClick(x, y)
	if cmd == nil {
		t.Fatal("state badge click returned no command")
	}
	_ = cmd()
}

func TestStatusChipClickFullscreenBadges(t *testing.T) {
	a := statusChipTestApp(t)
	a.currentView = viewFullscreen
	a.ids = []string{"t1"}
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionQueueOpen)
	if !ok {
		t.Fatalf("fullscreen no queue badge hit: %+v", a.frameStatusHits)
	}
	click(a, x, y)
	if a.activeOvl != overlayQueue {
		t.Fatalf("fullscreen queue badge click overlay = %v", a.activeOvl)
	}
}

func TestStatusChipClickBlankAndMessageIgnored(t *testing.T) {
	a := statusChipTestApp(t)
	a.ids = []string{"t1"}
	a.statusMsg = "Saved"
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	_ = a.View()
	if len(a.frameStatusHits) < 2 {
		t.Fatalf("expected state and queue hits: %+v", a.frameStatusHits)
	}
	h := a.frameStatusHits
	// Gap between state badge and queue badge.
	gapX := h[0].x1 + 1
	if gapX >= h[1].x0 {
		t.Fatalf("no gap between status badges: %+v", h)
	}
	click(a, gapX, h[0].y)
	if a.activeOvl != overlayNone {
		t.Fatalf("gap click changed overlay to %v", a.activeOvl)
	}
	// Far right is the hint area; clicking the far right column is ignored.
	click(a, a.W-1, h[0].y)
	if a.activeOvl != overlayNone {
		t.Fatalf("hint click changed overlay to %v", a.activeOvl)
	}
}

func TestStatusChipQuantizedProfileHits(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	restoreLangIcons(t)
	lipgloss.SetColorProfile(termenv.ANSI256)
	a := seekClickTestApp(t)
	a.W, a.H = 130, 30
	a.ids = []string{"t1"}
	_ = a.View()
	x, y, ok := statusChipPoint(a, actionQueueOpen)
	if !ok {
		t.Fatalf("no queue badge hit (ANSI256): %+v", a.frameStatusHits)
	}
	click(a, x, y)
	if a.activeOvl != overlayQueue {
		t.Fatalf("ANSI256 queue badge click overlay = %v", a.activeOvl)
	}
}

func TestStatusChipAsciiBounds(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	restoreLangIcons(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	a := seekClickTestApp(t)
	a.W, a.H = 60, 22
	a.ids = []string{"t1"}
	_ = a.View()
	for _, h := range a.frameStatusHits {
		if h.x0 < 0 || h.x1 >= a.W || h.y != a.H-1 || h.x1 < h.x0 {
			t.Fatalf("status hit out of bounds: %+v (W=%d H=%d)", h, a.W, a.H)
		}
	}
}
