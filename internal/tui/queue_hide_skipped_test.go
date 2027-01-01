package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestQueueToggleHideSkipped(t *testing.T) {
	a := skipTestApp()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("M"), a); !ok || got != actionQueueToggleHideSkipped {
		t.Fatalf("M resolved to %q, want queue.toggle_hide_skipped", got)
	}
	// No skipped entries: notice, view unchanged.
	a.handleQueueKey(runeMsg("M"))
	if a.qHideSkipped || a.queueViewLen() != 3 {
		t.Fatalf("hide with no skips changed view: hide=%v len=%d", a.qHideSkipped, a.queueViewLen())
	}
	if a.statusMsg != T("queue_hide_skipped_none") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	a.setQueueSkipped("t2", true)
	a.handleQueueKey(runeMsg("M"))
	if !a.qHideSkipped || a.queueViewLen() != 2 {
		t.Fatalf("hidden view len = %d (hide=%v), want 2", a.queueViewLen(), a.qHideSkipped)
	}
	if a.statusMsg != fmt.Sprintf(T("queue_hiding_skipped"), 1) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	for pos := 0; pos < a.queueViewLen(); pos++ {
		if a.queueIDAt(pos) == "t2" {
			t.Fatalf("skipped entry still visible at pos %d", pos)
		}
	}
	// Combined with a query: both predicates apply.
	a.searchInput.SetValue("three")
	a.applyQueueFilter()
	if a.queueViewLen() != 1 || a.queueIDAt(0) != "t3" {
		t.Fatalf("combined filter len=%d id=%q", a.queueViewLen(), a.queueIDAt(0))
	}
	a.searchInput.SetValue("")
	a.applyQueueFilter()
	if a.queueViewLen() != 2 {
		t.Fatalf("after clearing query len = %d, want 2", a.queueViewLen())
	}
	// Toggle back shows all rows again.
	a.handleQueueKey(runeMsg("M"))
	if a.qHideSkipped || a.queueViewLen() != 3 {
		t.Fatalf("show skipped len=%d hide=%v", a.queueViewLen(), a.qHideSkipped)
	}
	if a.statusMsg != T("queue_showing_skipped") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Esc clears the hide filter without closing the overlay.
	a.handleQueueKey(runeMsg("M"))
	a.handleQueueKey(runeMsg("esc"))
	if a.qHideSkipped || a.activeOvl != overlayQueue || a.queueViewLen() != 3 {
		t.Fatalf("esc did not clear hide-skipped: hide=%v ovl=%v len=%d", a.qHideSkipped, a.activeOvl, a.queueViewLen())
	}
}

func TestQueueReverseClearsSkipFlagsAndUndoRestores(t *testing.T) {
	a := skipTestApp()
	a.setQueueSkipped("t2", true)
	a.handleQueueKey(runeMsg("V"))
	if strings.Join(a.ids, ",") != "t3,t2,t1" {
		t.Fatalf("reversed ids = %v", a.ids)
	}
	if a.isQueueSkipped("t2") {
		t.Fatal("reverse kept skipped flag")
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueReverseOp {
		t.Fatalf("undo = %+v, want reverse op", a.undoClear)
	}
	a.undoClear.expiresAt = time.Now().Add(queueUndoWindow)
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("undo ids = %v", a.ids)
	}
	if !a.isQueueSkipped("t2") {
		t.Fatal("undo did not restore skipped flag")
	}
}

func TestQueueHideSkippedAfterUnskipAllShowsAllRows(t *testing.T) {
	a := skipTestApp()
	a.setQueueSkipped("t2", true)
	a.handleQueueKey(runeMsg("M"))
	if !a.qHideSkipped || a.queueViewLen() != 2 {
		t.Fatalf("hide=%v view len=%d, want hidden with 2 rows", a.qHideSkipped, a.queueViewLen())
	}
	// Clearing all skip markers while hidden leaves the filter active but
	// every row visible; the next M press exits the hide mode.
	a.skipped = nil
	a.refreshQueueFilter()
	if a.queueViewLen() != 3 {
		t.Fatalf("len after clearing markers = %d, want 3", a.queueViewLen())
	}
	_ = library.Track{}
}
