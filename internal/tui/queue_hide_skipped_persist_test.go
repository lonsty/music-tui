package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestQueueHideSkippedPersistsAndRestores(t *testing.T) {
	st := openActionTestStore(t)
	a := skipTestApp()
	a.st = st
	a.setQueueSkipped("t2", true)
	a.handleQueueKey(runeMsg("M"))
	if !a.qHideSkipped || a.queueViewLen() != 2 {
		t.Fatalf("hide=%v len=%d, want hidden 2", a.qHideSkipped, a.queueViewLen())
	}
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != "1" {
		t.Fatalf("queue_hide_skipped = %q, want 1", raw)
	}
	// Restart: preference restores.
	prefs := restorePreferences(st)
	if !prefs.qHideSkipped {
		t.Fatal("restorePreferences did not restore queue_hide_skipped")
	}
	// Closing via Esc clears the filter (and persists 0); a later reopen shows
	// the full queue.  Re-enabling and closing without a filter keeps the
	// state persisted and replays the filtered view on reopen.
	a.handleQueueKey(runeMsg("esc"))
	a.handleQueueKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after esc esc", a.activeOvl)
	}
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != "0" {
		t.Fatalf("queue_hide_skipped after esc close = %q, want 0", raw)
	}
	a.handleKey(runeMsg("4"))
	a.handleKey(runeMsg("M"))
	a.handleKey(runeMsg("q"))
	a.handleKey(runeMsg("q"))
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != "1" {
		t.Fatalf("queue_hide_skipped after quit = %q, want 1", raw)
	}
	a.activeOvl = overlayNone
	a.qFiltered = nil
	a.handleKey(runeMsg("4"))
	if a.activeOvl != overlayQueue || a.queueViewLen() != 2 {
		t.Fatalf("reopen view len=%d hide=%v, want 2 hidden", a.queueViewLen(), a.qHideSkipped)
	}
	// Toggling off writes 0.
	a.handleKey(runeMsg("M"))
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != "0" {
		t.Fatalf("queue_hide_skipped = %q, want 0", raw)
	}
	// Esc clearing the filter writes 0 too.
	a.handleKey(runeMsg("M"))
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != "1" {
		t.Fatalf("queue_hide_skipped after re-enable = %q, want 1", raw)
	}
	a.handleKey(runeMsg("esc"))
	if a.qHideSkipped || a.activeOvl != overlayQueue {
		t.Fatalf("clear filter: hide=%v ovl=%v", a.qHideSkipped, a.activeOvl)
	}
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != "0" {
		t.Fatalf("queue_hide_skipped after clear = %q, want 0", raw)
	}
	// Invalid persisted value falls back to off.
	if err := st.SetSetting(store.KeyQueueHideSkipped, "bogus"); err != nil {
		t.Fatal(err)
	}
	if restorePreferences(st).qHideSkipped {
		t.Fatal("invalid queue_hide_skipped should default off")
	}
	// Cascade clears (shuffle/reverse/clear) also persist off.
	if err := st.SetSetting(store.KeyQueueHideSkipped, "1"); err != nil {
		t.Fatal(err)
	}
	b := skipTestApp()
	b.st = st
	b.qHideSkipped = true
	b.setQueueSkipped("t2", true)
	b.rebuildQueueVisibleFilter()
	b.handleQueueKey(runeMsg("V"))
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != "0" {
		t.Fatalf("queue_hide_skipped after reverse = %q, want 0", raw)
	}
}
