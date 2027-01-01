package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestDuplicatesSortUndoRestoresOrderAndCursor(t *testing.T) {
	a := duplicatesSortApp(t)
	a.dupCursor = 1           // Red in identity order Green,Red,Blue
	a.handleKey(runeMsg("o")) // count: Blue,Green,Red
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Green,Red" {
		t.Fatalf("after sort = %q", got)
	}
	if a.dupSortUndo == nil {
		t.Fatal("sort did not arm undo")
	}
	a.handleKey(runeMsg("u"))
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Green,Red,Blue" {
		t.Fatalf("after undo = %q, want identity order", got)
	}
	if a.dupSort != duplicatesSortIdentity || a.dupSortDesc {
		t.Fatalf("sort after undo = %v/%v, want identity/asc", a.dupSort, a.dupSortDesc)
	}
	if a.dupOrder != nil {
		t.Fatalf("dupOrder after undo = %v, want nil", a.dupOrder)
	}
	if a.dupCursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.dupCursor)
	}
	if a.statusMsg != T("sort_restored") {
		t.Fatalf("status = %q, want sort_restored", a.statusMsg)
	}
	if a.dupSortUndo != nil {
		t.Fatal("undo snapshot not cleared")
	}
	// Underlying groups follow the restored order so later rebuilds agree.
	if a.dupGroups[0].Tracks[0].Title != "Green" || a.dupGroups[1].Tracks[0].Title != "Red" {
		t.Fatalf("groups order = %q,%q", a.dupGroups[0].Tracks[0].Title, a.dupGroups[1].Tracks[0].Title)
	}
}

func TestDuplicatesSortUndoAfterReverse(t *testing.T) {
	a := duplicatesSortApp(t)
	a.handleKey(runeMsg("O")) // identity desc: Blue,Red,Green
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Red,Green" {
		t.Fatalf("after reverse = %q", got)
	}
	a.handleKey(runeMsg("u"))
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Green,Red,Blue" {
		t.Fatalf("after undo reverse = %q, want identity", got)
	}
	if a.dupSort != duplicatesSortIdentity || a.dupSortDesc {
		t.Fatalf("sort after undo = %v/%v", a.dupSort, a.dupSortDesc)
	}
}

func TestDuplicatesSortUndoRestoresPriorSortedOrderAndPersistsDefaults(t *testing.T) {
	st := openSettingsStore(t)
	a := duplicatesSortApp(t)
	a.st = st
	a.handleKey(runeMsg("o")) // count asc: Blue,Green,Red
	a.handleKey(runeMsg("O")) // count desc: Red,Green,Blue
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Red,Green,Blue" {
		t.Fatalf("after desc = %q", got)
	}
	if got, _ := st.GetSetting(store.KeyDuplicatesSortDesc); got != store.ValSortDescYes {
		t.Fatalf("persisted desc = %q", got)
	}
	a.handleKey(runeMsg("u"))
	// Restores the order before the reverse (count asc, not identity), while
	// the sort preference itself resets to the persisted default.
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Green,Red" {
		t.Fatalf("after undo = %q, want pre-reverse order", got)
	}
	if a.dupSort != duplicatesSortIdentity || a.dupSortDesc {
		t.Fatalf("sort after undo = %v/%v", a.dupSort, a.dupSortDesc)
	}
	if got, _ := st.GetSetting(store.KeyDuplicatesSort); got != "identity" {
		t.Fatalf("persisted sort = %q, want identity", got)
	}
	if got, _ := st.GetSetting(store.KeyDuplicatesSortDesc); got != store.ValSortDescNo {
		t.Fatalf("persisted desc = %q, want no", got)
	}
	// Filtering after undo keeps the restored order (groups were reordered).
	a.searchInput.SetValue("e")
	a.applyDuplicatesFilter()
	a.activeOvl = overlayDuplicates
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Green,Red" {
		t.Fatalf("filtered order after undo = %q", got)
	}
}

func TestDuplicatesSortUndoOnlyLatestSort(t *testing.T) {
	a := duplicatesSortApp(t)
	a.handleKey(runeMsg("o")) // count: Blue,Green,Red
	a.handleKey(runeMsg("o")) // quality: Red,Green,Blue
	a.handleKey(runeMsg("u"))
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Green,Red" {
		t.Fatalf("undo after two sorts = %q, want prior count order", got)
	}
	if a.dupSortUndo != nil {
		t.Fatal("undo snapshot kept after use")
	}
}

func TestDuplicatesSortUndoExpired(t *testing.T) {
	a := duplicatesSortApp(t)
	a.handleKey(runeMsg("o"))
	a.dupSortUndo.expiresAt = time.Now().Add(-time.Second)
	before := strings.Join(duplicatesDisplayTitles(a), ",")
	a.handleKey(runeMsg("u"))
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != before {
		t.Fatalf("expired undo changed order: %q", got)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	if a.dupSort != duplicatesSortCount {
		t.Fatalf("sort changed on expired undo: %v", a.dupSort)
	}
}

func TestDuplicatesUndoWithoutSortReportsExpired(t *testing.T) {
	a := duplicatesSortApp(t)
	before := strings.Join(duplicatesDisplayTitles(a), ",")
	a.handleKey(runeMsg("u"))
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != before {
		t.Fatalf("undo without snapshot changed order: %q", got)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	if a.activeOvl != overlayDuplicates {
		t.Fatalf("undo without snapshot closed overlay: %v", a.activeOvl)
	}
}

func TestDuplicatesSortUndoInvalidatedByReopen(t *testing.T) {
	a := duplicatesSortApp(t)
	a.handleKey(runeMsg("o"))
	a.handleKey(runeMsg("esc"))
	a.handleKey(runeMsg("7"))
	if a.dupSortUndo != nil {
		t.Fatal("reopen did not clear undo snapshot")
	}
	before := strings.Join(duplicatesDisplayTitles(a), ",")
	a.handleKey(runeMsg("u"))
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != before {
		t.Fatalf("stale undo changed order: %q", got)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
}

func TestDuplicatesSortUndoSupersededByNewSort(t *testing.T) {
	a := duplicatesSortApp(t)
	a.handleKey(runeMsg("o")) // count
	snap := a.dupSortUndo
	a.handleKey(runeMsg("O")) // count desc
	if a.dupSortUndo == nil {
		t.Fatal("reverse did not arm undo")
	}
	if a.dupSortUndo == snap {
		t.Fatal("reverse reused stale snapshot")
	}
	if a.dupSortUndo.after[0] != a.duplicatesDisplayKeys()[0] {
		t.Fatalf("snapshot after = %v, current = %v", a.dupSortUndo.after, a.duplicatesDisplayKeys())
	}
	a.handleKey(runeMsg("u"))
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Green,Red" {
		t.Fatalf("undo after reverse = %q, want count asc", got)
	}
}
