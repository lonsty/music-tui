package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func listenTopApp(t *testing.T, artists int) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	tracks := make([]library.Track, 0, artists)
	rows := make([]store.PlayHistoryEntry, 0, artists)
	for i := 0; i < artists; i++ {
		id := fmt.Sprintf("t%02d", i)
		tracks = append(tracks, library.Track{
			ID: id, Path: "/m/" + id + ".mp3", Title: id, Artist: fmt.Sprintf("Artist %02d", i),
			Album: fmt.Sprintf("Album %02d", i), Genre: fmt.Sprintf("Genre %02d", i),
			FileFormat: "MP3", Duration: time.Minute,
		})
		rows = append(rows, store.PlayHistoryEntry{TrackID: id, PlayedAt: now.Add(-time.Duration(i) * time.Minute)})
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
		if err := st.RecordPlayAt(tracks[i].ID, rows[i].PlayedAt); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 110, 40
	a.searchInput = textinput.New()
	a.mqRow = NewMarquee("", marqueeSep)
	a.lsTopLimit = store.ParseListeningStatsTopLimit("")
	a.activeOvl = overlayListeningStats
	_, _ = a.Update(listeningStatsLoadedMsg{rows: rows, tracks: tracks})
	return a, st
}

func TestListeningStatsTopLimitSettingCyclesAndPersists(t *testing.T) {
	a, st := listenTopApp(t, 12)
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldLSTopLimit
	if got := a.settingsFieldValueLabel(settingsFieldLSTopLimit); got != "5" {
		t.Fatalf("default value label = %q, want 5", got)
	}
	a.handleSettingsKey(runeMsg("enter"))
	if a.lsTopLimit != 10 {
		t.Fatalf("lsTopLimit = %d, want 10", a.lsTopLimit)
	}
	if raw, _ := st.GetSetting(store.KeyListeningStatsTopLimit); raw != "10" {
		t.Fatalf("setting = %q, want 10", raw)
	}
	if !strings.Contains(a.statusMsg, "10") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	for _, want := range []int{20, 50, 5} {
		a.handleSettingsKey(runeMsg("enter"))
		if a.lsTopLimit != want {
			t.Fatalf("lsTopLimit = %d, want %d", a.lsTopLimit, want)
		}
	}
	// Restore helper reads the setting; invalid falls back to 5.
	if err := st.SetSetting(store.KeyListeningStatsTopLimit, "10"); err != nil {
		t.Fatal(err)
	}
	if got := restorePreferences(st).lsTopLimit; got != 10 {
		t.Fatalf("restorePreferences = %d, want 10", got)
	}
	if err := st.SetSetting(store.KeyListeningStatsTopLimit, "bogus"); err != nil {
		t.Fatal(err)
	}
	if got := restorePreferences(st).lsTopLimit; got != store.ListeningStatsTopLimit {
		t.Fatalf("invalid restore = %d, want 5", got)
	}
}

func TestListeningStatsOverlayHonoursTopLimit(t *testing.T) {
	a, _ := listenTopApp(t, 12)
	if len(a.lsStats.TopArtists) != 5 || len(a.lsStats.TopTracks) != 5 {
		t.Fatalf("default top = %d/%d, want 5/5", len(a.lsStats.TopTracks), len(a.lsStats.TopArtists))
	}
	a.lsTopLimit = 10
	a.recomputeListeningStats()
	if len(a.lsStats.TopArtists) != 10 || len(a.lsStats.TopTracks) != 10 || len(a.lsStats.TopAlbums) != 10 || len(a.lsStats.TopGenres) != 10 {
		t.Fatalf("top 10 = %d/%d/%d/%d", len(a.lsStats.TopTracks), len(a.lsStats.TopArtists), len(a.lsStats.TopAlbums), len(a.lsStats.TopGenres))
	}
	if n := a.listeningStatsSelectableLen(); n != 40 {
		t.Fatalf("selectable = %d, want 40", n)
	}
	// Rendering contains 10 top-artist rows.
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Artist 09") {
		t.Fatalf("overlay missing 10th artist:\n%s", out)
	}
	if strings.Contains(out, "Artist 10") {
		t.Fatalf("overlay shows more than 10 artists:\n%s", out)
	}
	// Cursor can reach the 10th top track.
	a.lsCursor = 9
	if _, ok := a.listeningStatsTopAt(a.lsCursor); !ok {
		t.Fatal("cursor 9 not a valid top track")
	}
	_ = tea.KeyMsg{}
}

func TestListeningStatsOverlayReaggregatesOnLimitChange(t *testing.T) {
	a, _ := listenTopApp(t, 12)
	a.lsLoaded = true
	a.activeOvl = overlayListeningStats
	a.cycleListeningStatsTopLimit(time.Now())
	if len(a.lsStats.TopTracks) != 10 {
		t.Fatalf("after cycle top tracks = %d, want 10", len(a.lsStats.TopTracks))
	}
}

func TestSettingsSearchFindsListeningTopList(t *testing.T) {
	a := settingsSearchApp(t)
	a.activeOvl = overlaySettings
	a.settingsQuery = "top list"
	fields := a.settingsFilteredFields()
	if len(fields) != 1 || fields[0] != settingsFieldLSTopLimit {
		t.Fatalf("filtered fields = %v, want only listening top list", fields)
	}
	out := auditANSI.ReplaceAllString(a.renderSettingsOverlay(), "")
	if !strings.Contains(out, T("settings_ls_top_limit_label")) {
		t.Fatalf("filtered settings missing listening top list row:\n%s", out)
	}
}
