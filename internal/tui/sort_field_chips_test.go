package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func sortChipTestSetup(t *testing.T) {
	t.Helper()
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)
}

func TestLocalTrackListSortChip(t *testing.T) {
	sortChipTestSetup(t)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles", Album: "Kind", Duration: 60_000_000_000},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Else", Duration: 60_000_000_000},
	)
	a.W, a.H = 110, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.applyFilter()

	out := auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "↓") {
		t.Fatalf("default local sort rendered a chip:\n%s", out)
	}
	if chip := a.localSortChip(); chip != "" {
		t.Fatalf("default local sort chip = %q, want empty", chip)
	}

	a.sortOrder = library.SortTitle
	out = auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "  Title") {
		t.Fatalf("local title sort chip missing:\n%s", out)
	}
	if strings.Contains(out, "↓") {
		t.Fatalf("ascending local sort chip has ↓:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii local sort chip contains SGR")
	}

	a.sortDesc = true
	out = auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "  Title ↓") {
		t.Fatalf("local descending sort chip missing:\n%s", out)
	}

	// Search input replaces the title row and hides the chip.
	a.activeOvl = overlaySearch
	a.searchInput.SetValue("t")
	a.applyFilter()
	out = auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "Title ↓") {
		t.Fatalf("search mode rendered local sort chip:\n%s", out)
	}
	a.activeOvl = overlayNone
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	a.applyFilter()

	// Chinese label.
	SetLang(LangZH)
	a.sortOrder = library.SortAlbum
	a.sortDesc = false
	if chip := a.localSortChip(); !strings.Contains(chip, T("sort_album")) {
		t.Fatalf("zh local sort chip = %q", chip)
	}
	SetLang(LangEN)

	// Very long filter chip leaves no budget for the sort chip.
	a.sortOrder = library.SortTitle
	a.sortDesc = true
	a.searchInput.SetValue("a-very-long-search-query-that-fills-the-whole-title-row")
	a.activeOvl = overlayNone
	a.applyFilter()
	out = auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "Title ↓") {
		t.Fatalf("sort chip shown despite narrow budget:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if w := strWidth(line); w > a.W && strings.TrimSpace(line) != "" {
			t.Fatalf("narrow line overflows (%d > %d): %q", w, a.W, line)
		}
	}
}

func TestPlaylistTrackListSortChip(t *testing.T) {
	sortChipTestSetup(t)
	a := newPlaylistSearchApp()
	a.W, a.H = 110, 30
	if chip := a.playlistSortChip(); chip != "" {
		t.Fatalf("default playlist sort chip = %q, want empty", chip)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "↓") {
		t.Fatalf("default playlist view rendered sort chip:\n%s", out)
	}
	a.plSortOrder = library.SortYear
	a.plSortDesc = true
	out = auditANSI.ReplaceAllString(a.View(), "")
	want := sortOrderLabel(library.SortYear) + " ↓"
	if !strings.Contains(out, "  "+want) {
		t.Fatalf("playlist descending sort chip missing (%q):\n%s", want, out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii playlist sort chip contains SGR")
	}
	// Search mode hides the chip.
	a.activeOvl = overlaySearch
	a.searchInput.SetValue("b")
	a.applyPlaylistFilter()
	out = auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "↓") {
		t.Fatalf("playlist search rendered sort chip:\n%s", out)
	}
}

func TestPlaylistListSortChip(t *testing.T) {
	sortChipTestSetup(t)
	a := newPlaylistListSearchApp()
	a.W, a.H = 110, 30
	if chip := a.playlistListSortChip(); chip != "" {
		t.Fatalf("default playlist list sort chip = %q, want empty", chip)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "  Name") {
		t.Fatalf("default playlist list rendered sort chip:\n%s", out)
	}
	a.plListSort = playlistListSortName
	out = auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "  Name") {
		t.Fatalf("playlist list name sort chip missing:\n%s", out)
	}
	a.plListSortDesc = true
	out = auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "  Name ↓") {
		t.Fatalf("playlist list descending chip missing:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii playlist list sort chip contains SGR")
	}
	// Search mode replaces the header and hides the chip.
	a.openPlaylistListSearch(t)
	out = auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "Name ↓") {
		t.Fatalf("playlist list search rendered sort chip:\n%s", out)
	}
	// Chinese label.
	a.activeOvl = overlayNone
	a.searchInput.Blur()
	a.plListSort = playlistListSortTracks
	a.plListSortDesc = false
	if chip := a.playlistListSortChip(); !strings.Contains(chip, playlistListSortLabel(playlistListSortTracks)) {
		t.Fatalf("playlist list chip = %q", chip)
	}
	// Narrow width drops the chip.
	SetLang(LangEN)
	a.plListSort = playlistListSortMissing
	a.plListSortDesc = true
	a.W = 14
	a.searchInput.SetValue("a-very-long-query")
	a.plListQuery = "a-very-long-query"
	a.rebuildPlaylistListFilter(a.currentPlaylist().ID)
	out = auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(out, "↓") {
		t.Fatalf("narrow playlist list rendered sort chip:\n%s", out)
	}
}

func TestAddToPlaylistOverlaySortChip(t *testing.T) {
	sortChipTestSetup(t)
	a, _ := addToPlaylistSearchApp(t)
	a.W, a.H = 110, 30
	if chip := a.playlistOverlaySortChip(); chip != "" {
		t.Fatalf("default add overlay sort chip = %q, want empty", chip)
	}
	a.ovlSortOrder = playlistListSortName
	a.ovlSortDesc = true
	if chip := a.playlistOverlaySortChip(); !strings.Contains(chip, "Name ↓") {
		t.Fatalf("add overlay sort chip = %q, want Name ↓", chip)
	}
	a.ovlSortRev = true
	out := auditANSI.ReplaceAllString(a.renderAddToPlaylistOverlay(), "")
	if !strings.Contains(out, T("hint_reverse")) {
		t.Fatalf("add overlay reverse chip missing:\n%s", out)
	}
	if strings.Contains(out, "↓") {
		t.Fatalf("reverse chip kept descending suffix:\n%s", out)
	}
}

func TestSortFieldChipHelper(t *testing.T) {
	sortChipTestSetup(t)
	if got := sortFieldChip("Title", false); got != "  Title" {
		t.Fatalf("ascending chip = %q", got)
	}
	if got := sortFieldChip("Title", true); got != "  Title ↓" {
		t.Fatalf("descending chip = %q", got)
	}
}
