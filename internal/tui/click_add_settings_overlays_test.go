package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMouseClickAddToPlaylistOverlayRows(t *testing.T) {
	a, _ := addToPlaylistSearchApp(t)
	a.W, a.H = 100, 30
	_ = a.View()
	if a.frameHit.kind != hitOverlayAddList {
		t.Fatalf("hit kind = %v, want add-list", a.frameHit.kind)
	}
	if a.frameHit.total != a.ovlPlaylistViewLen() {
		t.Fatalf("total = %d, want %d", a.frameHit.total, a.ovlPlaylistViewLen())
	}
	// Click the second visible row.
	x, y := surfacePoint(a, 1)
	click(a, x, y)
	if a.ovlPlCursor != 1 {
		t.Fatalf("ovlPlCursor = %d, want 1", a.ovlPlCursor)
	}
	// Chrome above the data rows is ignored.
	click(a, x, a.frameHit.rowTop-1)
	if a.ovlPlCursor != 1 {
		t.Fatalf("ovlPlCursor changed on chrome click: %d", a.ovlPlCursor)
	}
	// Filtered view: click maps to the filtered row.
	a.searchInput.SetValue("night")
	a.applyOvlPlaylistFilter()
	if a.ovlPlCursor >= a.ovlPlaylistViewLen() {
		a.ovlPlCursor = 0
	}
	a.ovlPlCursor = 0
	_ = a.View()
	if a.frameHit.kind != hitOverlayAddList || a.frameHit.total != 2 {
		t.Fatalf("filtered hit kind=%v total=%d", a.frameHit.kind, a.frameHit.total)
	}
	x, y = surfacePoint(a, 1)
	click(a, x, y)
	if a.ovlPlCursor != 1 {
		t.Fatalf("filtered ovlPlCursor = %d, want 1", a.ovlPlCursor)
	}
	if got := a.ovlPlaylistAt(1).Name; got != "Night Owl" {
		t.Fatalf("filtered row 1 = %q", got)
	}
	// Create-new-playlist input mode ignores clicks.
	a.overlayCreating = true
	_ = a.View()
	if a.frameHit.valid {
		t.Fatalf("create mode recorded hit region %+v", a.frameHit)
	}
	x, y = surfacePoint(a, 1)
	click(a, x, y)
	if a.ovlPlCursor != 1 {
		t.Fatalf("create mode changed cursor to %d", a.ovlPlCursor)
	}
}

func TestMouseClickSettingsFieldRows(t *testing.T) {
	a := settingsSearchApp(t)
	a.W, a.H = 110, 60
	a.settingsActive = settingsFieldMusicDir
	_ = a.View()
	if a.frameHit.kind != hitOverlaySettings {
		t.Fatalf("hit kind = %v, want settings", a.frameHit.kind)
	}
	themeRow := settingsFieldRows()[settingsFieldTheme]
	if themeRow < a.frameHit.start || themeRow >= a.frameHit.start+(a.frameHit.rowEnd-a.frameHit.rowTop) {
		t.Fatalf("theme row %d not visible in hit window [%d,%d)", themeRow, a.frameHit.start, a.frameHit.start+(a.frameHit.rowEnd-a.frameHit.rowTop))
	}
	x := (a.frameHit.x0 + a.frameHit.x1) / 2
	y := a.frameHit.rowTop + (themeRow - a.frameHit.start)
	click(a, x, y)
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("settingsActive = %v, want theme", a.settingsActive)
	}
	// Section header row is ignored.
	secHeading := -1
	for i, row := range settingsBodyPlan {
		if row == settingsRowSectionUI {
			secHeading = i
			break
		}
	}
	if secHeading < 0 {
		t.Fatal("no UI section heading in settingsBodyPlan")
	}
	_ = a.View()
	y = a.frameHit.rowTop + (secHeading - a.frameHit.start)
	click(a, x, y)
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("section heading click changed active to %v", a.settingsActive)
	}
	// Blank row is ignored.
	_ = a.View()
	y = a.frameHit.rowTop + (0 - a.frameHit.start)
	click(a, x, y)
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("blank row click changed active to %v", a.settingsActive)
	}
}

func TestMouseClickSettingsFilteredAndEditing(t *testing.T) {
	a := settingsSearchApp(t)
	a.W, a.H = 110, 40
	a.activeOvl = overlaySettings
	a.settingsQuery = "theme"
	a.settingsActive = settingsFieldTheme
	a.ovlScrollRow = 0
	_ = a.View()
	if a.frameHit.kind != hitOverlaySettings {
		t.Fatalf("filtered hit kind = %v frame=%+v activeOvl=%v editing=%v", a.frameHit.kind, a.frameHit, a.activeOvl, a.settingsEditing)
	}
	x := (a.frameHit.x0 + a.frameHit.x1) / 2
	// Filtered layout: row 0 blank, row 1 section header, row 2 blank, row 3 Theme field.
	click(a, x, a.frameHit.rowTop+3)
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("filtered click active = %v, want theme", a.settingsActive)
	}
	// Section header (row 1) ignored.
	click(a, x, a.frameHit.rowTop+1)
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("filtered heading click changed active to %v", a.settingsActive)
	}
	// Inline editing mode ignores clicks.
	a.settingsEditing = true
	_ = a.View()
	if a.frameHit.valid {
		t.Fatalf("editing mode recorded hit region %+v", a.frameHit)
	}
	click(a, x, a.frameHit.rowTop+3)
	if a.settingsActive != settingsFieldTheme || !a.settingsEditing {
		t.Fatalf("editing click changed state active=%v editing=%v", a.settingsActive, a.settingsEditing)
	}
	// Other buttons stay ignored in the settings overlay.
	a.settingsEditing = false
	_ = a.View()
	a.handleMouse(tea.MouseMsg{X: x, Y: a.frameHit.rowTop + 3, Button: tea.MouseButtonRight, Action: tea.MouseActionPress})
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("right click changed active to %v", a.settingsActive)
	}
}
