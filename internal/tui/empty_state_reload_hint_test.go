package tui

import (
	"strings"
	"testing"
)

func TestLocalEmptyLibraryShowsReloadAndSettingsHints(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp()
	a.W, a.H = 100, 30
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), 80, 12), "")
	if !strings.Contains(out, T("no_tracks_hint")) {
		t.Fatalf("empty library lost its hint:\n%s", out)
	}
	reload, ok := registry.bindingFor(actionReload)
	if !ok {
		t.Fatal("no reload binding")
	}
	settings, ok := registry.bindingFor(actionSettingsOpen)
	if !ok {
		t.Fatal("no settings binding")
	}
	if !strings.Contains(out, reload.ShortKey) {
		t.Fatalf("empty library missing reload hint %q:\n%s", reload.ShortKey, out)
	}
	if !strings.Contains(out, settings.ShortKey) {
		t.Fatalf("empty library missing settings hint %q:\n%s", settings.ShortKey, out)
	}
	// Reload chip comes before the settings chip.
	if strings.Index(out, reload.ShortKey) > strings.Index(out, settings.ShortKey) {
		t.Fatalf("reload hint should precede settings hint:\n%s", out)
	}
}

func TestGroupEmptyLibraryShowsReloadAndSettingsHints(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp()
	a.W, a.H = 100, 30
	a.view = libraryViewAlbums
	a.rebuildGroups()
	out := auditANSI.ReplaceAllString(a.renderGroupList(80, 12), "")
	if !strings.Contains(out, T("no_tracks_hint")) {
		t.Fatalf("empty group view lost its hint:\n%s", out)
	}
	reload, _ := registry.bindingFor(actionReload)
	settings, _ := registry.bindingFor(actionSettingsOpen)
	if !strings.Contains(out, reload.ShortKey) || !strings.Contains(out, settings.ShortKey) {
		t.Fatalf("group empty state missing reload/settings chips:\n%s", out)
	}
}

func TestPlaylistEmptyTracksShowsReloadHint(t *testing.T) {
	a, _ := playlistFavFilterApp(t)
	a.plTracks = nil
	a.applyPlaylistFilter()
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.playlistTrackCtx(), 80, 12), "")
	if !strings.Contains(out, T("playlist_tracks_empty")) {
		t.Fatalf("empty playlist lost its message:\n%s", out)
	}
	add, _ := registry.bindingFor(actionPlaylistAddTrack)
	reload, _ := registry.bindingFor(actionReload)
	if !strings.Contains(out, add.ShortKey) {
		t.Fatalf("empty playlist missing add-tracks chip:\n%s", out)
	}
	if !strings.Contains(out, reload.ShortKey) {
		t.Fatalf("empty playlist missing reload chip:\n%s", out)
	}
}

func TestFilteredEmptyStateOmitsReloadHint(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := queueFavTestApp(t)
	a.W, a.H = 100, 30
	a.favoriteSet = map[string]struct{}{}
	a.favoriteSetReady = true
	a.favoritesOnly = true
	a.applyFilter()
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), 80, 12), "")
	if !strings.Contains(out, T("filtered_empty_title")) {
		t.Fatalf("missing filtered empty title:\n%s", out)
	}
	reload, _ := registry.bindingFor(actionReload)
	if strings.Contains(out, reload.ShortKey) {
		t.Fatalf("filtered empty state should not show reload chip:\n%s", out)
	}
}

func TestEmptyLibraryHintWordingMatchesReloadChip(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	for _, lang := range []Lang{LangEN, LangZH} {
		SetLang(lang)
		hint := T("no_tracks_hint")
		if strings.TrimSpace(hint) == "" {
			t.Fatalf("empty hint missing for lang %v", lang)
		}
		if strings.Contains(hint, "open Settings and reload") ||
			strings.Contains(hint, "打开设置并重新加载") {
			t.Fatalf("lang %v hint still tells users to reload from Settings: %q", lang, hint)
		}
	}
	SetLang(LangZH)
	a := testApp()
	a.W, a.H = 100, 30
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), 80, 12), "")
	if !strings.Contains(out, "重新加载曲库") {
		t.Fatalf("zh empty state missing reload wording:\n%s", out)
	}
	if !strings.Contains(out, "没有曲目") {
		t.Fatalf("zh empty state missing empty title:\n%s", out)
	}
}
