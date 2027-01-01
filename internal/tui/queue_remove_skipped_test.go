package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestQueueRemoveSkippedRemovesAndPersists(t *testing.T) {
	st := openActionTestStore(t)
	a := skipTestApp()
	a.st = st
	a.setQueueSkipped("t2", true)
	a.persistQueue()
	a.cursor = 0 // t1 survives
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("Y"), a); !ok || got != actionQueueRemoveSkipped {
		t.Fatalf("Y resolved to %q ok=%v, want queue.remove_skipped", got, ok)
	}
	a.handleQueueKey(runeMsg("Y"))
	if got := strings.Join(a.ids, ","); got != "t1,t3" {
		t.Fatalf("queue after Y = %v, want t1,t3", a.ids)
	}
	if a.skipped != nil {
		t.Fatalf("skip markers not cleared: %v", a.skipped)
	}
	if a.queueIDAt(a.cursor) != "t1" {
		t.Fatalf("cursor %d on %q, want t1", a.cursor, a.queueIDAt(a.cursor))
	}
	if a.statusMsg != "Removed 1 skipped tracks from the queue" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueRemoveSkippedOp {
		t.Fatalf("undo snapshot = %+v, want remove-skipped op", a.undoClear)
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["t1","t3"]` {
		t.Fatalf("queue_ids = %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != "" {
		t.Fatalf("queue_skipped = %q, want empty", raw)
	}
	// Undo restores order and skip markers.
	a.undoClear.expiresAt = time.Now().Add(queueUndoWindow)
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("restored = %v", a.ids)
	}
	if !a.isQueueSkipped("t2") {
		t.Fatal("undo did not restore skip marker")
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["t1","t2","t3"]` {
		t.Fatalf("restored queue_ids = %q", raw)
	}
}

func TestQueueRemoveSkippedNoopAndHiddenView(t *testing.T) {
	// No skipped entries: nothing changes and a notice is shown.
	a := skipTestApp()
	a.undoClear = nil
	a.handleQueueKey(runeMsg("Y"))
	if len(a.ids) != 3 || a.undoClear != nil || a.statusMsg != "No skipped entries to remove" {
		t.Fatalf("noop changed state: ids=%v undo=%v status=%q", a.ids, a.undoClear, a.statusMsg)
	}
	// Hidden view active: after removal the remaining rows are shown and the
	// hidden chip disappears.
	b := skipTestApp()
	b.setQueueSkipped("t2", true)
	b.handleQueueKey(runeMsg("M"))
	if b.queueViewLen() != 2 || !b.qHideSkipped {
		t.Fatalf("setup hidden view len=%d hide=%v", b.queueViewLen(), b.qHideSkipped)
	}
	b.handleQueueKey(runeMsg("Y"))
	if b.queueViewLen() != 2 || strings.Join(b.ids, ",") != "t1,t3" {
		t.Fatalf("after Y view len=%d ids=%v", b.queueViewLen(), b.ids)
	}
	if out := auditANSI.ReplaceAllString(b.renderQueueOverlay(), ""); strings.Contains(out, "hidden") {
		t.Fatalf("hidden chip still shown after removing skipped entries:\n%s", out)
	}
	// Filtered view: cursor stays on the selected surviving entry.
	c := skipTestApp()
	c.setQueueSkipped("t2", true)
	c.qQuery = "Three"
	c.rebuildQueueVisibleFilter()
	c.cursor = 0 // only Three (t3) is visible
	if c.queueViewLen() != 1 || c.queueIDAt(0) != "t3" {
		t.Fatalf("filtered setup len=%d id=%q, want 1/t3", c.queueViewLen(), c.queueIDAt(0))
	}
	c.handleQueueKey(runeMsg("Y"))
	if c.qQuery != "Three" || c.queueViewLen() != 1 || c.queueIDAt(c.cursor) != "t3" {
		t.Fatalf("filtered state changed: q=%q len=%d id=%q", c.qQuery, c.queueViewLen(), c.queueIDAt(c.cursor))
	}
	// The undo snapshot expires after a later queue change.
	d := skipTestApp()
	d.setQueueSkipped("t2", true)
	d.handleQueueKey(runeMsg("Y"))
	d.ids = append(d.ids, "ghost")
	d.handleQueueKey(runeMsg("u"))
	if strings.Join(d.ids, ",") != "t1,t3,ghost" {
		t.Fatalf("expired undo changed queue: %v", d.ids)
	}
}
