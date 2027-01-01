package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func queueKeepTestApp() *App {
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

func TestQueuePlayKeepPreservesQueueAndCloses(t *testing.T) {
	a := queueKeepTestApp()
	a.setQueueSkipped("t1", true)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("l"), a); !ok || got != actionQueuePlayKeep {
		t.Fatalf("l resolved to %q, want queue.play_keep", got)
	}
	cmd := a.handleQueueKey(runeMsg("l"))
	if cmd == nil {
		t.Fatal("l on selected queue item issued no play command")
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay remained open: %v", a.activeOvl)
	}
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue after l = %q, want unchanged", got)
	}
	if !a.isQueueSkipped("t1") {
		t.Fatal("l cleared skipped flag")
	}
	if a.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", a.cursor)
	}
	// A nil player still resolves to noopMsg; the command targets the entry.
	if _, ok := cmd().(noopMsg); !ok {
		t.Fatalf("play command did not return noopMsg on a nil player")
	}
}

func TestQueuePlayKeepMissingTrackLeavesQueueAndOverlay(t *testing.T) {
	a := testApp(library.Track{ID: "a", Title: "a"})
	a.ids = []string{"a", "gone", "c"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	a.W, a.H = 80, 30
	cmd := a.handleQueueKey(runeMsg("l"))
	if cmd != nil {
		t.Fatal("missing track issued a play command")
	}
	if got := strings.Join(a.ids, ""); got != "agonec" {
		t.Fatalf("queue changed: %q", got)
	}
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay closed on missing track: %v", a.activeOvl)
	}
	if a.statusMsg != T("queue_missing_track") {
		t.Fatalf("status = %q, want missing-track hint", a.statusMsg)
	}
}

func TestQueueDropPlayedRemovesPrefixThroughCurrentAndUndo(t *testing.T) {
	a := queueKeepTestApp()
	a.currentTrack = &library.Track{ID: "t2", Title: "Two"}
	a.setQueueSkipped("t3", true)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("r"), a); !ok || got != actionQueueDropPlayed {
		t.Fatalf("r resolved to %q, want queue.drop_played", got)
	}
	a.handleQueueKey(runeMsg("r"))
	if got := strings.Join(a.ids, ","); got != "t3" {
		t.Fatalf("queue after r = %q, want t3", got)
	}
	if !a.isQueueSkipped("t3") {
		t.Fatal("r dropped skipped flag of surviving entry")
	}
	if want := fmt.Sprintf(T("queue_dropped_played"), 2); a.statusMsg != want {
		t.Fatalf("status = %q, want removed-count notice", a.statusMsg)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueDropPlayedOp {
		t.Fatalf("undo snapshot = %+v, want drop-played op", a.undoClear)
	}
	// u restores the full queue and cursor within the undo window.
	a.undoClear.expiresAt = time.Now().Add(queueUndoWindow)
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue after undo = %q, want full", got)
	}
	if !a.isQueueSkipped("t3") {
		t.Fatal("undo lost skipped flag")
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.cursor)
	}
}

func TestQueueDropPlayedNoopWhenNotInQueueOrNothingPlaying(t *testing.T) {
	a := queueKeepTestApp()
	// Nothing playing: notice, queue unchanged, no snapshot.
	a.handleQueueKey(runeMsg("r"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue changed: %q", got)
	}
	if a.statusMsg != T("track_not_in_list") {
		t.Fatalf("status = %q, want not-in-list notice", a.statusMsg)
	}
	if a.undoClear != nil {
		t.Fatalf("unexpected undo snapshot: %+v", a.undoClear)
	}
	// Playing track not queued: same no-op.
	a.currentTrack = &library.Track{ID: "zzz", Title: "Elsewhere"}
	a.handleQueueKey(runeMsg("r"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue changed: %q", got)
	}
	if a.statusMsg != T("track_not_in_list") {
		t.Fatalf("status = %q, want not-in-list notice", a.statusMsg)
	}
	// Dropping the only/last entry leaves an empty queue and still undoes.
	a.currentTrack = &library.Track{ID: "t3", Title: "Three"}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if len(a.ids) != 0 {
		t.Fatalf("queue = %v, want empty", a.ids)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueDropPlayedOp {
		t.Fatalf("undo snapshot = %+v, want drop-played op", a.undoClear)
	}
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue after undo = %q, want full", got)
	}
}
