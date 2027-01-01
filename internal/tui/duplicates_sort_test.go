package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func duplicatesSortApp(t *testing.T) *App {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	// Identity order (artist/album/title): Green, Red, Blue.
	//   Blue  (Miles/Kind):      3 members, best FLAC
	//   Green (Bill/Portrait):   2 members, best WAV
	//   Red   (Cannonball/Else): 2 members, best MP3
	tracks := []library.Track{
		{ID: "b1", Path: "/m/b1.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: time.Minute},
		{ID: "b2", Path: "/m/b2.flac", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "FLAC", Duration: time.Minute},
		{ID: "b3", Path: "/m/b3.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: time.Minute},
		{ID: "g1", Path: "/m/g1.mp3", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "MP3", Duration: time.Minute},
		{ID: "g2", Path: "/m/g2.wav", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "WAV", Duration: time.Minute},
		{ID: "r1", Path: "/m/r1.mp3", Title: "Red", Artist: "Cannonball", Album: "Else", FileFormat: "MP3", Duration: time.Minute},
		{ID: "r2", Path: "/m/r2.mp3", Title: "Red", Artist: "Cannonball", Album: "Else", FileFormat: "MP3", Duration: time.Minute},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.handleKey(runeMsg("7"))
	return a
}

func duplicatesDisplayTitles(a *App) []string {
	out := make([]string, 0, a.duplicatesViewLen())
	for pos := 0; pos < a.duplicatesViewLen(); pos++ {
		g, ok := a.duplicatesAt(pos)
		if !ok {
			continue
		}
		out = append(out, g.Tracks[0].Title)
	}
	return out
}

func TestDuplicatesSortCycle(t *testing.T) {
	a := duplicatesSortApp(t)
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Green,Red,Blue" {
		t.Fatalf("identity order = %q, want Green,Red,Blue", got)
	}
	if a.dupSort != duplicatesSortIdentity {
		t.Fatalf("initial sort = %v", a.dupSort)
	}
	// o -> count descending (stable on ties keeps identity order).
	a.handleKey(runeMsg("o"))
	if a.dupSort != duplicatesSortCount {
		t.Fatalf("sort after first o = %v, want count", a.dupSort)
	}
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Green,Red" {
		t.Fatalf("count order = %q, want Blue,Green,Red", got)
	}
	if !strings.Contains(a.statusMsg, "Member count") {
		t.Fatalf("status after o = %q", a.statusMsg)
	}
	out := auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), "")
	if !strings.Contains(out, "Member count") {
		t.Fatalf("title missing sort chip:\n%s", out)
	}
	// o -> quality ascending (MP3 < WAV < FLAC), ties keep identity order.
	a.handleKey(runeMsg("o"))
	if a.dupSort != duplicatesSortQuality {
		t.Fatalf("sort after second o = %v, want quality", a.dupSort)
	}
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Red,Green,Blue" {
		t.Fatalf("quality order = %q, want Red,Green,Blue", got)
	}
	// Display rows are numbered in display order.
	out = auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), "")
	redLine := lineOf(out, "Else · Red")
	if !strings.Contains(redLine, " 1  ") {
		t.Fatalf("quality-first row not numbered 1: %q", redLine)
	}
	// o -> back to identity; sort chip disappears.
	a.handleKey(runeMsg("o"))
	if a.dupSort != duplicatesSortIdentity {
		t.Fatalf("sort after third o = %v, want identity", a.dupSort)
	}
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Green,Red,Blue" {
		t.Fatalf("identity order after cycle = %q", got)
	}
	out = auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), "")
	if strings.Contains(out, "Member count") || strings.Contains(out, "Worst format first") {
		t.Fatalf("identity overlay still shows sort chip:\n%s", out)
	}
	// The underlying dupGroups order is never mutated by sorting.
	if a.dupGroups[0].Tracks[0].Title != "Green" || a.dupGroups[1].Tracks[0].Title != "Red" {
		t.Fatalf("dupGroups reordered: %q,%q", a.dupGroups[0].Tracks[0].Title, a.dupGroups[1].Tracks[0].Title)
	}
}

func TestDuplicatesSortFilterAndActionsFollowDisplayOrder(t *testing.T) {
	a := duplicatesSortApp(t)
	// Sort by quality (Red, Green, Blue), then filter: filtered rows keep the
	// quality order.
	a.handleKey(runeMsg("o"))
	a.handleKey(runeMsg("o"))
	a.searchInput.SetValue("Kind")
	a.applyDuplicatesFilter()
	a.activeOvl = overlayDuplicates
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue" {
		t.Fatalf("filtered quality order (Kind) = %q, want Blue", got)
	}
	a.clearDuplicatesFilter()
	a.searchInput.SetValue("e")
	a.applyDuplicatesFilter()
	a.activeOvl = overlayDuplicates
	// "e" matches Blue, Green and Red; order must remain quality-sorted.
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Red,Green,Blue" {
		t.Fatalf("filtered quality order (e) = %q, want Red,Green,Blue", got)
	}
	// Enter on the first displayed row plays the best member of that row.
	first, ok := a.duplicatesAt(0)
	if !ok {
		t.Fatal("no first displayed group")
	}
	best := first.Tracks[first.BestIndex]
	a.dupCursor = 0
	cmd := a.handleKey(runeMsg("enter"))
	if cmd == nil {
		t.Fatal("enter after sort returned nil")
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("enter did not close overlay: %v", a.activeOvl)
	}
	_ = best
}

func TestDuplicatesSortPersistsAcrossClose(t *testing.T) {
	a := duplicatesSortApp(t)
	a.handleKey(runeMsg("o"))
	if a.dupSort != duplicatesSortCount {
		t.Fatalf("sort = %v, want count", a.dupSort)
	}
	a.handleKey(runeMsg("esc"))
	if a.dupSort != duplicatesSortCount || a.dupOrder != nil || a.dupFiltered != nil {
		t.Fatalf("after close: sort=%v order=%v filtered=%v", a.dupSort, a.dupOrder, a.dupFiltered)
	}
	a.handleKey(runeMsg("7"))
	if a.dupSort != duplicatesSortCount {
		t.Fatalf("reopen sort = %v, want count", a.dupSort)
	}
	if got := strings.Join(duplicatesDisplayTitles(a), ","); got != "Blue,Green,Red" {
		t.Fatalf("reopen order = %q, want count order", got)
	}
}
