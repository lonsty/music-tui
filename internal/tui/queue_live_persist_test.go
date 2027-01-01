package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func livePersistApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	a := queueUndoApp()
	a.st = st
	a.ids = nil
	a.skipped = nil
	return a, st
}

func storedQueue(t *testing.T, st *store.Store) (string, string) {
	t.Helper()
	ids, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		t.Fatal(err)
	}
	skipped, err := st.GetSetting(store.KeyQueueSkipped)
	if err != nil {
		t.Fatal(err)
	}
	return ids, skipped
}

func TestQueueLivePersistOnMutations(t *testing.T) {
	a, st := livePersistApp(t)
	a.enqueueTrackFeedback(a.tracks[0], false)
	a.enqueueTrackFeedback(a.tracks[1], false)
	ids, _ := storedQueue(t, st)
	if ids != `["t1","t2"]` {
		t.Fatalf("queue_ids after enqueue = %q", ids)
	}
	// Skip marker is persisted immediately too (cursor sits on t2 after the
	// two enqueues).
	a.cursor = 1
	a.handleQueueKey(runeMsg("h"))
	ids, skipped := storedQueue(t, st)
	if ids != `["t1","t2"]` {
		t.Fatalf("queue_ids after skip = %q", ids)
	}
	if !strings.Contains(skipped, "t2") {
		t.Fatalf("queue_skipped after skip = %q", skipped)
	}
	// Unskip clears the marker.
	a.handleQueueKey(runeMsg("H"))
	_, skipped = storedQueue(t, st)
	if skipped != "" {
		t.Fatalf("queue_skipped after unskip = %q", skipped)
	}
	// Move down persists new order.
	a.cursor = 0
	a.handleQueueKey(runeMsg("J"))
	ids, _ = storedQueue(t, st)
	if ids != `["t2","t1"]` {
		t.Fatalf("queue_ids after move = %q", ids)
	}
	// Undo restores the persisted order too.
	a.handleQueueKey(runeMsg("u"))
	ids, _ = storedQueue(t, st)
	if ids != `["t1","t2"]` {
		t.Fatalf("queue_ids after undo = %q", ids)
	}
	// Reverse persists.
	a.handleQueueKey(runeMsg("V"))
	ids, _ = storedQueue(t, st)
	if ids != `["t2","t1"]` {
		t.Fatalf("queue_ids after reverse = %q", ids)
	}
	// Remove persists.
	a.cursor = 0
	a.handleQueueKey(runeMsg("x"))
	ids, _ = storedQueue(t, st)
	if ids != `["t1"]` {
		t.Fatalf("queue_ids after remove = %q", ids)
	}
	// Clear writes the empty value.
	a.handleQueueKey(runeMsg("C"))
	ids, skipped = storedQueue(t, st)
	if ids != "" || skipped != "" {
		t.Fatalf("after clear ids=%q skipped=%q, want empty", ids, skipped)
	}
	// Undo clear restores the persisted queue.
	a.handleQueueKey(runeMsg("u"))
	ids, _ = storedQueue(t, st)
	if ids == "" || ids == "[]" {
		t.Fatalf("queue_ids after undo clear = %q, want restored queue", ids)
	}
}

func TestQueueLivePersistOnConsumeAndClearSkipped(t *testing.T) {
	a, st := livePersistApp(t)
	a.ids = []string{"t1", "t2", "t3"}
	a.skipped = map[string]bool{"t1": true}
	a.persistQueue()
	// Consuming skips the flagged head and drops the played entry from the
	// persisted queue while the skipped entry stays.
	got := a.popPlayableQueueID()
	if got != "t2" {
		t.Fatalf("popped = %q, want t2", got)
	}
	ids, skipped := storedQueue(t, st)
	if ids != `["t1","t3"]` {
		t.Fatalf("queue_ids after consume = %q", ids)
	}
	if !strings.Contains(skipped, "t1") {
		t.Fatalf("queue_skipped after consume = %q, want t1", skipped)
	}
	// Clear skipped flags persists immediately.
	a.ids = []string{"t1", "t2"}
	a.skipped = map[string]bool{"t1": true}
	a.persistQueue()
	a.handleQueueKey(runeMsg("U"))
	ids, skipped = storedQueue(t, st)
	if ids != `["t1","t2"]` || skipped != "" {
		t.Fatalf("after clear skipped ids=%q skipped=%q", ids, skipped)
	}
	// Playlist queue message persists on commit.
	a2, st2 := livePersistApp(t)
	a2.ids = nil
	a2.Update(playlistQueuedMsg{name: "P", ids: []string{"t1", "t2"}, front: false})
	ids, _ = storedQueue(t, st2)
	if ids != `["t1","t2"]` {
		t.Fatalf("queue_ids after playlist queued = %q", ids)
	}
}

func TestQueueLivePersistToggleHideSkippedNoop(t *testing.T) {
	a, st := livePersistApp(t)
	a.ids = []string{"t1"}
	a.persistQueue()
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("M")})
	ids, _ := storedQueue(t, st)
	if ids != `["t1"]` {
		t.Fatalf("queue_ids after hide skipped = %q", ids)
	}
}

var _ = time.Second
