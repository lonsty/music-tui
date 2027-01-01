package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func TestQueueMissingLastMovesAndUndoRestores(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"ghost", "t1", "ghost2", "t2", "t3"}
	a.cursor = 1 // t1
	a.handleQueueKey(runeMsg("m"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3,ghost,ghost2" {
		t.Fatalf("queue after m = %v, want t1,t2,t3,ghost,ghost2", a.ids)
	}
	if a.cursor != 0 {
		t.Fatalf("cursor after move = %d, want 0 (follows t1)", a.cursor)
	}
	if a.statusMsg != "Moved 2 missing tracks to the end of the queue" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueMissingLastOp {
		t.Fatalf("undo snapshot missing: %+v", a.undoClear)
	}
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "ghost,t1,ghost2,t2,t3" {
		t.Fatalf("restored = %v", a.ids)
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.cursor)
	}
}

func TestQueueMissingLastPersistsAndKeepsSkipFlags(t *testing.T) {
	st := openActionTestStore(t)
	a := queueUndoApp()
	a.st = st
	a.ids = []string{"ghost", "t1", "t2"}
	a.skipped = map[string]bool{"ghost": true, "t2": true}
	a.handleQueueKey(runeMsg("m"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,ghost" {
		t.Fatalf("queue = %v, want t1,t2,ghost", a.ids)
	}
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		t.Fatal(err)
	}
	if raw != `["t1","t2","ghost"]` {
		t.Fatalf("queue_ids = %q", raw)
	}
	if !a.skipped["ghost"] || !a.skipped["t2"] || a.skipped["t1"] {
		t.Fatalf("skip flags changed: %v", a.skipped)
	}
	rawSkip, _ := st.GetSetting(store.KeyQueueSkipped)
	if rawSkip != "" && !strings.Contains(rawSkip, "t2") {
		t.Fatalf("queue_skipped = %q", rawSkip)
	}
}

func TestQueueMissingLastNoopWhenOrderedOrNoMissing(t *testing.T) {
	for _, tc := range []struct {
		name string
		ids  []string
	}{
		{"no missing", []string{"t1", "t2"}},
		{"already last", []string{"t1", "t2", "ghost"}},
		{"single", []string{"ghost"}},
		{"all missing", []string{"ghost", "ghost2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := queueUndoApp()
			a.ids = append([]string(nil), tc.ids...)
			a.cursor = 0
			a.undoClear = nil
			a.statusMsg = ""
			a.handleQueueKey(runeMsg("m"))
			if got := strings.Join(a.ids, ","); got != strings.Join(tc.ids, ",") {
				t.Fatalf("queue changed: %v", a.ids)
			}
			if a.undoClear != nil {
				t.Fatalf("unexpected undo snapshot: %+v", a.undoClear)
			}
			if a.statusMsg != "No missing queue entries to move" {
				t.Fatalf("status = %q", a.statusMsg)
			}
		})
	}
}

func TestQueueMissingLastFilteredKeepsSelection(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"ghost", "t1", "t2"}
	a.qQuery = "two"
	a.qHideSkipped = false
	a.rebuildQueueVisibleFilter()
	if a.queueViewLen() != 1 || a.queueIDAt(0) != "t2" {
		t.Fatalf("filtered view = len %d, first %q", a.queueViewLen(), a.queueIDAt(0))
	}
	a.cursor = 0
	a.handleQueueKey(runeMsg("m"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,ghost" {
		t.Fatalf("queue = %v", a.ids)
	}
	if a.queueViewLen() != 1 || a.queueIDAt(a.cursor) != "t2" {
		t.Fatalf("cursor %d not on t2 after move (view len %d)", a.cursor, a.queueViewLen())
	}
}

func TestQueueMissingLastUndoExpiresAfterChange(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"ghost", "t1", "t2"}
	a.handleQueueKey(runeMsg("m"))
	a.ids = append(a.ids, "t3")
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,ghost,t3" {
		t.Fatalf("stale undo changed queue: %v", a.ids)
	}
	b := queueUndoApp()
	b.ids = []string{"ghost", "t1", "t2"}
	b.handleQueueKey(runeMsg("m"))
	b.undoClear.expiresAt = time.Now().Add(-time.Second)
	b.handleQueueKey(runeMsg("u"))
	if got := strings.Join(b.ids, ","); got != "t1,t2,ghost" {
		t.Fatalf("time-expired undo changed queue: %v", b.ids)
	}
}

func TestQueueMissingLastKeyBindingResolvesAndHelp(t *testing.T) {
	a := queueUndoApp()
	if action, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("m"), a); !ok || action != actionQueueMissingLast {
		t.Fatalf("overlay.queue m resolved to %v ok=%v, want queue.missing_last", action, ok)
	}
	if action, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeGlobal}, runeMsg("m"), a); !ok || action != actionMode {
		t.Fatalf("local m resolved to %v, want playback.mode", action)
	}
	if descOf(actionQueueMissingLast) == "" {
		t.Fatal("queue.missing_last has no description")
	}
	found := false
	for _, sec := range a.helpSectionsRendered(scopeOverlayQueue) {
		for _, h := range sec.rows {
			if h.action == actionQueueMissingLast && h.key == "m" && h.label != "" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("help queue section missing m / queue.missing_last")
	}
	// Drive the key through the overlay dispatch path.
	a2 := queueUndoApp()
	a2.ids = []string{"t1", "ghost", "t2"}
	a2.activeOvl = overlayQueue
	a2.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})
	if got := strings.Join(a2.ids, ","); got != "t1,t2,ghost" {
		t.Fatalf("handleKey m queue = %v", a2.ids)
	}
}
