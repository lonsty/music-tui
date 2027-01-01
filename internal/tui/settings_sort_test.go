package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func settingsSortApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	a, st := newSettingsTestApp(t)
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldSort
	a.W, a.H = 100, 44
	return a, st
}

func TestSettingsSortFieldCyclesAndPersists(t *testing.T) {
	a, st := settingsSortApp(t)
	before := a.sortOrder
	cmd := a.handleSettingsKey(runeMsg("enter"))
	if cmd != nil {
		t.Fatalf("sort toggle returned unexpected command %v", cmd)
	}
	want := library.NextSortOrder(before)
	if a.sortOrder != want {
		t.Fatalf("sortOrder = %v, want %v", a.sortOrder, want)
	}
	got, err := st.GetSetting(store.KeySortOrder)
	if err != nil || got != library.SortOrderKey(want) {
		t.Fatalf("persisted sort = %q (%v), want %q", got, err, library.SortOrderKey(want))
	}
	if !strings.Contains(a.statusMsg, sortOrderLabel(want)) {
		t.Fatalf("status = %q, want sort label", a.statusMsg)
	}
}

func TestSettingsSortFieldRendersCurrentValue(t *testing.T) {
	a, _ := settingsSortApp(t)
	a.sortOrder = library.SortArtistAlbum
	out := a.renderSettingsOverlay()
	if !strings.Contains(out, T("sort_artist_album")) {
		t.Fatalf("settings overlay missing sort value %q", T("sort_artist_album"))
	}
	a.sortOrder = library.SortTitle
	out = a.renderSettingsOverlay()
	if !strings.Contains(out, T("sort_title")) {
		t.Fatalf("settings overlay missing updated sort value %q", T("sort_title"))
	}
}
