package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// footerChipPoint returns the centre column and terminal row of the first
// recorded footer hit whose action matches.
func footerChipPoint(a *App, action ActionID) (int, int, bool) {
	for _, h := range a.frameFooterHits {
		if h.action == action {
			return (h.x0 + h.x1) / 2, h.y, true
		}
	}
	return 0, 0, false
}

func TestFooterChipClickQueueRemoveAndClose(t *testing.T) {
	a := clickTestApp(5)
	a.ids = []string{"ta", "tb", "tc"}
	a.activeOvl = overlayQueue
	a.cursor = 0
	_ = a.View()
	x, y, ok := footerChipPoint(a, actionQueueRemove)
	if !ok {
		t.Fatalf("no remove chip hit recorded: %+v", a.frameFooterHits)
	}
	click(a, x, y)
	if len(a.ids) != 2 || a.ids[0] != "tb" {
		t.Fatalf("ids after remove chip = %v, want [tb tc]", a.ids)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueRemoveOp {
		t.Fatalf("undo snapshot = %+v, want remove op", a.undoClear)
	}
	_ = a.View()
	x, y, ok = footerChipPoint(a, actionQueueClose)
	if !ok {
		t.Fatal("no close chip hit")
	}
	click(a, x, y)
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after close chip, want none", a.activeOvl)
	}
}

func TestFooterChipClickQueueMoveDown(t *testing.T) {
	a := clickTestApp(5)
	a.ids = []string{"ta", "tb", "tc"}
	a.activeOvl = overlayQueue
	a.cursor = 0
	_ = a.View()
	// The move chip carries the queue.move_down action.
	x, y, ok := footerChipPoint(a, actionQueueMoveDown)
	if !ok {
		t.Fatal("no move chip hit")
	}
	click(a, x, y)
	if len(a.ids) != 3 || a.ids[0] != "tb" || a.ids[1] != "ta" {
		t.Fatalf("ids after move chip = %v, want [tb ta tc]", a.ids)
	}
}

func TestFooterChipClickRecentRemove(t *testing.T) {
	a, _ := newRecentTestApp(t)
	a.W, a.H = 100, 24
	a.recentTracks = a.tracks[:2]
	a.recentTimes = make([]time.Time, 2)
	a.activeOvl = overlayRecent
	a.recentCursor = 0
	_ = a.View()
	x, y, ok := footerChipPoint(a, actionReplayRemove)
	if !ok {
		t.Fatalf("no replay remove chip: %+v", a.frameFooterHits)
	}
	click(a, x, y)
	if len(a.recentTracks) != 1 || a.recentTracks[0].ID != "t2" {
		t.Fatalf("recentTracks after remove chip = %d", len(a.recentTracks))
	}
	if a.undoRecent == nil || a.undoRecent.kind != undoRecentRemove {
		t.Fatalf("undoRecent = %+v", a.undoRecent)
	}
}

func TestFooterChipClickSettingsEdit(t *testing.T) {
	a := settingsSearchApp(t)
	a.W, a.H = 110, 60
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldTheme
	_ = a.View()
	x, y, ok := footerChipPoint(a, actionSettingsEdit)
	if !ok {
		t.Fatalf("no settings edit chip: %+v", a.frameFooterHits)
	}
	restoreTheme(t)
	before := ActiveTheme()
	click(a, x, y)
	if ActiveTheme() == before {
		t.Fatalf("theme did not cycle on edit chip click (still %q)", before)
	}
}

func TestFooterChipClickHelpClose(t *testing.T) {
	a := clickTestApp(1)
	a.W, a.H = 100, 30
	a.activeOvl = overlayHelp
	_ = a.View()
	x, y, ok := footerChipPoint(a, actionHelpClose)
	if !ok {
		t.Fatalf("no help close chip: %+v", a.frameFooterHits)
	}
	click(a, x, y)
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after help close chip, want none", a.activeOvl)
	}
}

func TestFooterChipClickSearchCancel(t *testing.T) {
	a := newQueueSearchApp(t)
	a.W, a.H = 100, 24
	a.ids = []string{"ta", "tb"}
	a.activeOvl = overlayQueueSearch
	_ = a.View()
	x, y, ok := footerChipPoint(a, actionSearchCancel)
	if !ok {
		t.Fatalf("no search cancel chip: %+v", a.frameFooterHits)
	}
	click(a, x, y)
	if a.activeOvl != overlayQueue || a.qQuery != "" {
		t.Fatalf("after cancel chip: ovl=%v query=%q", a.activeOvl, a.qQuery)
	}
}

func TestFooterChipClickBlankAndDividerIgnored(t *testing.T) {
	a := clickTestApp(5)
	a.ids = []string{"ta", "tb", "tc"}
	a.activeOvl = overlayQueue
	a.cursor = 0
	_ = a.View()
	h := a.frameFooterHits
	if len(h) < 2 {
		t.Fatalf("expected multiple footer hits: %+v", h)
	}
	// Gap between the first and second chip is ignored.
	gapX := h[0].x1 + 1
	if gapX >= h[1].x0 {
		t.Fatalf("no gap between chips: %+v", h)
	}
	click(a, gapX, h[0].y)
	// Divider row one row above the chip row is ignored.
	click(a, (h[0].x0+h[0].x1)/2, h[0].y-1)
	if len(a.ids) != 3 || a.cursor != 0 || a.activeOvl != overlayQueue {
		t.Fatalf("blank/divider click changed state: ids=%v cursor=%d ovl=%v", a.ids, a.cursor, a.activeOvl)
	}
	// Right-of-last-chip area is ignored too.
	click(a, h[len(h)-1].x1+5, h[0].y)
	if a.activeOvl != overlayQueue {
		t.Fatalf("right-of-chip click closed overlay")
	}
}

func TestFooterChipClickAsciiAndClipped(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)

	a := clickTestApp(5)
	a.W, a.H = 40, 20
	a.ids = []string{"ta", "tb", "tc"}
	a.activeOvl = overlayQueue
	a.cursor = 0
	_ = a.View()
	// In a narrow box the later chips are clipped or outside the box; any
	// recorded hit must lie inside the terminal and trigger the matching action.
	for _, h := range a.frameFooterHits {
		if h.x0 < 0 || h.x1 >= a.W || h.y < 0 || h.y >= a.H {
			t.Fatalf("hit out of terminal bounds: %+v (W=%d H=%d)", h, a.W, a.H)
		}
	}
	x, y, ok := footerChipPoint(a, actionQueueRemove)
	if !ok {
		t.Skip("remove chip clipped at narrow width")
	}
	click(a, x, y)
	if len(a.ids) != 2 {
		t.Fatalf("ids after remove chip click in narrow Ascii view = %v", a.ids)
	}
}

func TestFooterChipClickDoesNotAffectLocalRows(t *testing.T) {
	a := clickTestApp(10)
	_ = a.View()
	if len(a.frameFooterHits) != 0 {
		t.Fatalf("local view recorded footer hits: %+v", a.frameFooterHits)
	}
}
