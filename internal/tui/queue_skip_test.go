package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func skipTestApp() *App {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", FileFormat: "MP3", Duration: 60e9},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3", Duration: 90e9},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3", Duration: 120e9},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.ids = []string{"t1", "t2", "t3"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	return a
}

func TestQueueSkipUnskipAndUndo(t *testing.T) {
	a := skipTestApp()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("h"), a); !ok || got != actionQueueSkip {
		t.Fatalf("h resolved to %q, want queue.skip", got)
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("H"), a); !ok || got != actionQueueUnskip {
		t.Fatalf("H resolved to %q, want queue.unskip", got)
	}
	a.handleQueueKey(runeMsg("h"))
	if !a.isQueueSkipped("t2") {
		t.Fatal("t2 not flagged skipped after h")
	}
	if a.statusMsg != T("queue_skipped_status") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueSkipOp {
		t.Fatalf("undo snapshot = %+v, want skip op", a.undoClear)
	}
	// Pressing h again on an already skipped row is a no-op notice.
	a.handleQueueKey(runeMsg("h"))
	if a.statusMsg != T("queue_skip_none") {
		t.Fatalf("duplicate skip status = %q", a.statusMsg)
	}
	// Undo restores the unskipped state.
	a.handleQueueKey(runeMsg("u"))
	if a.isQueueSkipped("t2") {
		t.Fatal("undo did not clear skipped flag")
	}
	// Siblings H clears the flag again and is undoable.
	a.handleQueueKey(runeMsg("h"))
	a.handleQueueKey(runeMsg("H"))
	if a.isQueueSkipped("t2") {
		t.Fatal("H did not clear skipped flag")
	}
	if a.statusMsg != T("queue_unskipped_status") {
		t.Fatalf("status after H = %q", a.statusMsg)
	}
	a.handleQueueKey(runeMsg("u"))
	if !a.isQueueSkipped("t2") {
		t.Fatal("undo after H did not restore skip")
	}
}

func TestQueueSkipEmptyAndNoCursor(t *testing.T) {
	a := skipTestApp()
	a.ids = nil
	a.handleQueueKey(runeMsg("h"))
	if a.statusMsg != T("queue_skip_none") {
		t.Fatalf("empty skip status = %q", a.statusMsg)
	}
	if a.undoClear != nil {
		t.Fatal("empty skip created undo snapshot")
	}
}

func TestPopPlayableQueueSkipsFlaggedEntries(t *testing.T) {
	a := skipTestApp()
	a.activeOvl = overlayNone
	a.setQueueSkipped("t1", true)
	if got := a.popPlayableQueueID(); got != "t2" {
		t.Fatalf("pop = %q, want t2", got)
	}
	if strings.Join(a.ids, ",") != "t1,t3" || !a.isQueueSkipped("t1") {
		t.Fatalf("skipped entry not preserved: ids=%v skipped=%v", a.ids, a.skipped)
	}
	// Skipped t1 is passed over again; t3 is consumed.
	if got := a.popPlayableQueueID(); got != "t3" {
		t.Fatalf("pop = %q, want t3", got)
	}
	// All remaining entries skipped → fallback to queue head.
	if got := a.popPlayableQueueID(); got != "t1" {
		t.Fatalf("fallback pop = %q, want t1", got)
	}
	if len(a.ids) != 0 || len(a.skipped) != 0 {
		t.Fatalf("queue not drained: ids=%v skipped=%v", a.ids, a.skipped)
	}
}

func TestPopPlayableQueueAllSkippedFallsBack(t *testing.T) {
	a := skipTestApp()
	a.activeOvl = overlayNone
	a.setQueueSkipped("t1", true)
	a.setQueueSkipped("t2", true)
	a.setQueueSkipped("t3", true)
	if got := a.popPlayableQueueID(); got != "t1" {
		t.Fatalf("all-skipped pop = %q, want t1", got)
	}
	if strings.Join(a.ids, ",") != "t2,t3" {
		t.Fatalf("queue after fallback = %v, want [t2 t3]", a.ids)
	}
}

func TestQueueClearAndReenqueueDropSkipFlags(t *testing.T) {
	a := skipTestApp()
	a.setQueueSkipped("t2", true)
	a.handleQueueKey(runeMsg("C"))
	if len(a.skipped) != 0 {
		t.Fatalf("clear kept skipped flags: %v", a.skipped)
	}
	a.handleQueueKey(runeMsg("u"))
	if !a.isQueueSkipped("t2") {
		t.Fatal("undo clear did not restore skipped flag")
	}
	a.ids = []string{"t1", "t3"}
	a.enqueue("t2", false)
	if a.isQueueSkipped("t2") {
		t.Fatal("re-enqueue kept stale skipped flag")
	}
	a.setQueueSkipped("t1", true)
	a.cursor = 0
	a.handleQueueKey(runeMsg("x")) // remove t1
	if a.isQueueSkipped("t1") {
		t.Fatal("removed ID kept skipped flag")
	}
	a.handleQueueKey(runeMsg("u"))
	if !a.isQueueSkipped("t1") {
		t.Fatal("undo remove did not restore skipped flag")
	}
}

func TestQueueSkipPersistsAndRestores(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/skip.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tracks := queuePersistTracks()
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.ids = []string{"t1", "t2", "t3"}
	a.setQueueSkipped("t3", true)
	a.setQueueSkipped("t1", true)
	a.saveSession()
	raw, _ := st.GetSetting(store.KeyQueueSkipped)
	if raw != `["t1","t3"]` {
		t.Fatalf("queue_skipped = %q, want [\"t1\",\"t3\"] (queue order)", raw)
	}
	// Persisting immediately from the overlay handler writes the same value.
	b := skipTestApp()
	b.st = st
	b.cursor = 0
	b.handleQueueKey(runeMsg("h"))
	got, _ := st.GetSetting(store.KeyQueueSkipped)
	if got != `["t1"]` {
		t.Fatalf("handler persisted queue_skipped = %q, want [\"t1\"]", got)
	}
	// Session restore brings flags back for IDs still in the queue.
	sess := &SessionState{QueueIDs: []string{"t3", "t1", "missing"}, QueueSkipped: []string{"t3", "missing"}}
	reloaded, _ := st.AllTracks()
	c := NewApp(nil, st, "", reloaded, sess)
	if !c.isQueueSkipped("t3") || c.isQueueSkipped("t1") {
		t.Fatalf("restored skipped = %v, want t3 only", c.skipped)
	}
	// Emptying the queue clears queue_skipped on save.
	a.ids = nil
	a.skipped = nil
	a.saveSession()
	raw, _ = st.GetSetting(store.KeyQueueSkipped)
	if raw != "" {
		t.Fatalf("queue_skipped after clear = %q, want empty", raw)
	}
}

func TestQueueSkipRendersMarkerAndDims(t *testing.T) {
	a := skipTestApp()
	a.setQueueSkipped("t2", true)
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, "2⊘ Two") {
		t.Fatalf("skipped row missing marker:\n%s", out)
	}
	// One row marker plus the title count chip (⊘ 1).
	if strings.Count(out, "⊘") != 2 || !strings.Contains(out, "⊘ 1") {
		t.Fatalf("unexpected skip marker count:\n%s", out)
	}
	// Total duration still counts every queued track (unchanged layout).
	if !strings.Contains(out, "Total 4:30") && !strings.Contains(out, "4:30") {
		t.Fatalf("total duration changed for skipped row:\n%s", out)
	}
}

func TestRestartActionSeeksToStartAndResumes(t *testing.T) {
	a := testApp(library.Track{ID: "t1", Title: "One"})
	a.W, a.H = 100, 30
	a.currentTrack = &a.tracks[0]
	a.player = &audio.Player{}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("z"), a); !ok || got != actionRestartTrack {
		t.Fatalf("z in list resolved to %q, want playback.restart", got)
	}
	// Fullscreen also binds z.
	a.currentView = viewFullscreen
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("z"), a); !ok || got != actionRestartTrack {
		t.Fatalf("z in fullscreen resolved to %q, want playback.restart", got)
	}
	if cmd := a.handleKey(runeMsg("z")); cmd == nil {
		t.Fatal("restart command nil")
	}
	if a.statusMsg != T("restart_status") {
		t.Fatalf("status = %q, want %q", a.statusMsg, T("restart_status"))
	}
	if !a.statusMsgExpiry.After(time.Now()) {
		t.Fatal("status expiry not set")
	}
	// No current track → no-op, no status.
	b := testApp(library.Track{ID: "t1", Title: "One"})
	if cmd := b.handleKey(runeMsg("z")); cmd != nil {
		t.Fatal("restart without current track issued a command")
	}
	if b.statusMsg != "" {
		t.Fatalf("status without current track = %q", b.statusMsg)
	}
}
