package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// duplicatesRemoveApp mirrors duplicatesSortApp but attaches a real store so
// the remove-duplicates command has rows to delete.
func duplicatesRemoveApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	st, err := store.Open(filepath.Join(t.TempDir(), "dups.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "b1", Path: "/m/b1.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: time.Minute},
		{ID: "b2", Path: "/m/b2.flac", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "FLAC", Duration: time.Minute},
		{ID: "b3", Path: "/m/b3.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: time.Minute},
		{ID: "g1", Path: "/m/g1.mp3", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "MP3", Duration: time.Minute},
		{ID: "g2", Path: "/m/g2.wav", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "WAV", Duration: time.Minute},
		{ID: "r1", Path: "/m/r1.mp3", Title: "Red", Artist: "Cannonball", Album: "Else", FileFormat: "MP3", Duration: time.Minute},
		{ID: "r2", Path: "/m/r2.mp3", Title: "Red", Artist: "Cannonball", Album: "Else", FileFormat: "MP3", Duration: time.Minute},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatalf("UpsertTrack: %v", err)
		}
	}
	a := testApp(tracks...)
	a.W, a.H = 110, 32
	a.st = st
	a.searchInput = textinput.New()
	a.handleKey(runeMsg("7"))
	return a, st
}

func TestDuplicatesRemoveRequiresConfirmation(t *testing.T) {
	a, st := duplicatesRemoveApp(t)
	// Best members: b2 (FLAC), g2 (WAV), r1 (first of equal MP3 quality).
	// Copies expected: b1, b3, g1, r2 → 4 copies.
	a.handleDuplicatesKey(runeMsg("X"))
	if len(a.tracks) != 7 {
		t.Fatalf("first X changed tracks: %d", len(a.tracks))
	}
	if a.dupRemoveArmedAt.IsZero() {
		t.Fatal("first X did not arm the confirmation")
	}
	if !strings.Contains(a.statusMsg, "4") {
		t.Fatalf("confirm status = %q, want count 4", a.statusMsg)
	}
	cmd := a.handleDuplicatesKey(runeMsg("X"))
	if cmd == nil {
		t.Fatal("second X returned no command")
	}
	if a.duplicatesRemoveArmed(time.Now()) {
		t.Fatal("confirmation should be cleared after the second X")
	}
	// Run the command once and feed its message back.
	msg := cmd()
	if _, ok := msg.(duplicatesRemovedMsg); !ok {
		t.Fatalf("cmd returned %T, want duplicatesRemovedMsg", msg)
	}
	a.Update(msg)
	all, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("tracks in store after remove = %d, want 3", len(all))
	}
	got := map[string]bool{}
	for _, tr := range all {
		got[tr.ID] = true
	}
	for _, keep := range []string{"b2", "g2", "r1"} {
		if !got[keep] {
			t.Fatalf("best member %s removed: %v", keep, got)
		}
	}
	for _, gone := range []string{"b1", "b3", "g1", "r2"} {
		if got[gone] {
			t.Fatalf("copy %s survived: %v", gone, got)
		}
	}
	if len(a.tracks) != 3 {
		t.Fatalf("in-memory tracks = %d, want 3", len(a.tracks))
	}
	if len(a.dupGroups) != 0 {
		t.Fatalf("dupGroups after remove = %d, want 0", len(a.dupGroups))
	}
	if !strings.Contains(a.statusMsg, "4") {
		t.Fatalf("removed status = %q, want count 4", a.statusMsg)
	}
}

func TestDuplicatesRemoveOnlyVisibleFilteredGroups(t *testing.T) {
	a, st := duplicatesRemoveApp(t)
	// Filter to the Blue group only.
	a.searchInput.SetValue("Blue")
	a.applyDuplicatesFilter()
	a.dupCursor = 0
	a.handleDuplicatesKey(runeMsg("X"))
	cmd := a.handleDuplicatesKey(runeMsg("X"))
	if cmd == nil {
		t.Fatal("second X returned no command")
	}
	a.Update(cmd())
	all, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	// Blue keeps only b2; Green and Red groups untouched.
	kept := map[string]bool{}
	for _, tr := range all {
		kept[tr.ID] = true
	}
	if len(all) != 5 {
		t.Fatalf("tracks after filtered remove = %d, want 5 (%v)", len(all), kept)
	}
	if kept["b1"] || kept["b3"] {
		t.Fatalf("filtered Blue copies survived: %v", kept)
	}
	if !kept["g1"] || !kept["g2"] || !kept["r1"] || !kept["r2"] {
		t.Fatalf("unfiltered groups were modified: %v", kept)
	}
}

func TestDuplicatesRemoveUpdatesQueuePreservingOrder(t *testing.T) {
	a, st := duplicatesRemoveApp(t)
	a.ids = []string{"g1", "b2", "r2", "x-missing", "b3"}
	a.skipped = map[string]bool{"r2": true}
	a.persistQueue()
	a.handleDuplicatesKey(runeMsg("X"))
	cmd := a.handleDuplicatesKey(runeMsg("X"))
	a.Update(cmd())
	want := []string{"b2", "x-missing"}
	if strings.Join(a.ids, ",") != strings.Join(want, ",") {
		t.Fatalf("queue after remove = %v, want %v", a.ids, want)
	}
	if a.skipped["r2"] {
		t.Fatal("skip marker for removed copy survived")
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if !strings.Contains(raw, "b2") || strings.Contains(raw, "g1") || strings.Contains(raw, "b3") {
		t.Fatalf("persisted queue_ids = %q", raw)
	}
}

func TestDuplicatesRemoveNoneNoticeAndCancelPaths(t *testing.T) {
	a, st := duplicatesRemoveApp(t)
	// Remove all copies first, then X reports nothing to remove.
	a.handleDuplicatesKey(runeMsg("X"))
	cmd := a.handleDuplicatesKey(runeMsg("X"))
	a.Update(cmd())
	if len(a.tracks) != 3 {
		t.Fatalf("tracks after remove = %d", len(a.tracks))
	}
	a.handleDuplicatesKey(runeMsg("X"))
	if !a.dupRemoveArmedAt.IsZero() {
		t.Fatal("empty report should not arm confirmation")
	}
	if a.statusMsg != T("duplicates_remove_none") {
		t.Fatalf("status = %q, want none notice", a.statusMsg)
	}

	// Navigation cancels a pending confirmation.
	b, _ := duplicatesRemoveApp(t)
	b.handleDuplicatesKey(runeMsg("X"))
	if b.dupRemoveArmedAt.IsZero() {
		t.Fatal("setup: not armed")
	}
	b.handleDuplicatesKey(runeMsg("j"))
	if !b.dupRemoveArmedAt.IsZero() {
		t.Fatal("navigation did not cancel pending confirmation")
	}
	// Esc closes the overlay and cancels too.
	b.handleDuplicatesKey(runeMsg("X"))
	b.handleDuplicatesKey(runeMsg("esc"))
	if b.activeOvl != overlayNone || !b.dupRemoveArmedAt.IsZero() {
		t.Fatalf("esc state: ovl=%v armed=%v", b.activeOvl, !b.dupRemoveArmedAt.IsZero())
	}

	// An expired confirmation behaves like a fresh first press (re-arms).
	c, _ := duplicatesRemoveApp(t)
	c.handleDuplicatesKey(runeMsg("X"))
	c.dupRemoveArmedAt = time.Now().Add(-6 * time.Second)
	cmd = c.handleDuplicatesKey(runeMsg("X"))
	if cmd != nil {
		t.Fatal("expired confirmation should re-arm, not delete")
	}
	if len(c.tracks) != 7 || c.dupRemoveArmedAt.IsZero() {
		t.Fatalf("expired state: tracks=%d armed=%v", len(c.tracks), !c.dupRemoveArmedAt.IsZero())
	}
	_ = st
}

func TestDuplicatesRemoveKeymapHelpReadme(t *testing.T) {
	a, _ := duplicatesRemoveApp(t)
	// The action resolves to X in the duplicates scope and not in the local list.
	if got, ok := registry.Resolve([]Scope{scopeOverlayDuplicates, scopeGlobal}, runeMsg("X"), a); !ok || got != actionDuplicatesRemoveDuplicates {
		t.Fatalf("duplicates X resolved to %q (ok=%v), want %q", got, ok, actionDuplicatesRemoveDuplicates)
	}
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("X"), a); !ok || got != actionPruneMissing {
		t.Fatalf("local X resolved to %q (ok=%v), want %q", got, ok, actionPruneMissing)
	}
	// The registry binding carries the localized label and description.
	bd, ok := registry.bindingFor(actionDuplicatesRemoveDuplicates)
	if !ok || bd.DisplayKey != "X" || T(bd.DescKey) != T("action_duplicates_remove_duplicates") {
		t.Fatalf("binding = %+v, ok=%v", bd, ok)
	}
	// README generated block lists the key.
	if !strings.Contains(ReadmeKeyTables(), T("action_duplicates_remove_duplicates")) {
		t.Fatal("generated README key tables missing remove-duplicates description")
	}
}

func TestDuplicatesRemoveErrorKeepsState(t *testing.T) {
	a, _ := duplicatesRemoveApp(t)
	// A failing message leaves the library untouched and surfaces the error.
	a.Update(duplicatesRemovedMsg{ids: []string{"b1"}, removed: 0, err: errTestRemove})
	if len(a.tracks) != 7 {
		t.Fatalf("error message changed tracks: %d", len(a.tracks))
	}
	if !strings.Contains(a.statusMsg, errTestRemove.Error()) {
		t.Fatalf("status = %q, want error text", a.statusMsg)
	}
}

type removeErr string

func (e removeErr) Error() string { return string(e) }

var errTestRemove = removeErr("boom")
