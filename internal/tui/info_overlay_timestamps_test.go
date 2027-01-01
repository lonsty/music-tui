package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func infoTimestampsApp(t *testing.T, track library.Track) *App {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp(track)
	a.W, a.H = 100, 40
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.activeOvl = overlayInfo
	a.infoOverlayTrackID = track.ID
	a.infoStatsTrackID = track.ID
	return a
}

func TestInfoOverlayShowsAddedTimestamp(t *testing.T) {
	added := time.Date(2026, 1, 2, 3, 4, 0, 0, time.Local)
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", AddedAt: added})
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_added")) || !strings.Contains(out, "2026-01-02 03:04") {
		t.Fatalf("info overlay missing added timestamp:\n%s", out)
	}
	SetLang(LangZH)
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "添加时间") || !strings.Contains(out, "2026-01-02 03:04") {
		t.Fatalf("zh info overlay missing added timestamp:\n%s", out)
	}
}

func TestInfoOverlayOmitsZeroAddedTimestamp(t *testing.T) {
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_added")) {
		t.Fatalf("zero AddedAt still rendered a row:\n%s", out)
	}
}

func TestInfoOverlayLastPlayedShowsRelativeAndAbsolute(t *testing.T) {
	last := time.Now().Add(-2 * time.Hour).Truncate(time.Minute)
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	a.infoStats = store.PlayStat{PlayCount: 4, LastPlayedAt: last}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	wantAbs := last.Local().Format("2006-01-02 15:04")
	if !strings.Contains(out, T("label_last_played")) || !strings.Contains(out, "("+wantAbs+")") {
		t.Fatalf("last played row missing absolute time %q:\n%s", wantAbs, out)
	}
	if !strings.Contains(out, formatRelativePlayedAt(last, time.Now(), LangEN)) {
		t.Fatalf("last played row missing relative time:\n%s", out)
	}
}

func TestFormatInfoTimestampZeroAndLocal(t *testing.T) {
	if got := formatInfoTimestamp(time.Time{}); got != "" {
		t.Fatalf("zero timestamp = %q, want empty", got)
	}
	ts := time.Date(2025, 12, 31, 23, 59, 0, 0, time.Local)
	if got := formatInfoTimestamp(ts); got != "2025-12-31 23:59" {
		t.Fatalf("timestamp = %q, want 2025-12-31 23:59", got)
	}
}

func TestFormatAudioInfo(t *testing.T) {
	cases := []struct {
		name string
		tr   library.Track
		want string
	}{
		{"cd", library.Track{SampleRate: 44100, Channels: 2, BitsPerSample: 16}, "44.1 kHz · Stereo · 16-bit"},
		{"48k", library.Track{SampleRate: 48000, Channels: 1, BitsPerSample: 24}, "48 kHz · Mono · 24-bit"},
		{"multi", library.Track{SampleRate: 96000, Channels: 6}, "96 kHz · 6 ch"},
		{"unknown", library.Track{}, ""},
		{"partial", library.Track{BitsPerSample: 16}, "16-bit"},
	}
	for _, tc := range cases {
		if got := formatAudioInfo(&tc.tr); got != tc.want {
			t.Errorf("%s: formatAudioInfo = %q, want %q", tc.name, got, tc.want)
		}
	}
	if formatAudioInfo(nil) != "" {
		t.Error("formatAudioInfo(nil) should be empty")
	}
}

func TestInfoOverlayShowsAudioRow(t *testing.T) {
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", FileFormat: "FLAC", SampleRate: 44100, Channels: 2, BitsPerSample: 16}
	a := infoTimestampsApp(t, tr)
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_audio")) || !strings.Contains(out, "44.1 kHz · Stereo · 16-bit") {
		t.Fatalf("info overlay missing audio row:\n%s", out)
	}
	// Unknown properties omit the row entirely.
	b := infoTimestampsApp(t, library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", FileFormat: "MP3"})
	out = auditANSI.ReplaceAllString(b.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_audio")) {
		t.Fatalf("info overlay should omit audio row when unknown:\n%s", out)
	}
}

func TestFormatFileSize(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, ""}, {-5, ""}, {512, "512 B"}, {1023, "1023 B"}, {1024, "1 KB"},
		{2048, "2 KB"}, {1536, "1.5 KB"}, {4194304, "4 MB"}, {3670016, "3.5 MB"},
		{1073741824, "1 GB"}, {5 * 1024 * 1024 * 1024, "5 GB"},
	}
	for _, tc := range cases {
		if got := formatFileSize(tc.n); got != tc.want {
			t.Errorf("formatFileSize(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestInfoOverlayShowsFileSize(t *testing.T) {
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", FileFormat: "FLAC", Size: 3670016}
	a := infoTimestampsApp(t, tr)
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_file_size")) || !strings.Contains(out, "3.5 MB") {
		t.Fatalf("info overlay missing file size row:\n%s", out)
	}
	// Size 0 omits the row.
	b := infoTimestampsApp(t, library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", FileFormat: "MP3"})
	out = auditANSI.ReplaceAllString(b.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_file_size")) {
		t.Fatalf("info overlay should omit file size when unknown:\n%s", out)
	}
}

func TestInfoOverlayShowsFirstAndRecentPlays(t *testing.T) {
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	a.infoStats = store.PlayStat{PlayCount: 3, LastPlayedAt: time.Date(2026, 1, 3, 10, 0, 0, 0, time.Local)}
	a.infoStatsHistory = store.PlayHistorySummary{
		First: time.Date(2026, 1, 1, 8, 0, 0, 0, time.Local),
		Recent: []time.Time{
			time.Date(2026, 1, 3, 10, 0, 0, 0, time.Local),
			time.Date(2026, 1, 2, 9, 30, 0, 0, time.Local),
			time.Date(2026, 1, 1, 8, 0, 0, 0, time.Local),
		},
	}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_first_played")) || !strings.Contains(out, "2026-01-01 08:00") {
		t.Fatalf("info overlay missing first played row:\n%s", out)
	}
	if !strings.Contains(out, T("label_recent_plays")) || !strings.Contains(out, "2026-01-03 10:00") ||
		!strings.Contains(out, "2026-01-02 09:30") || !strings.Contains(out, "2026-01-01 08:00") {
		t.Fatalf("info overlay missing recent play rows:\n%s", out)
	}
	iNewest := strings.Index(out, "2026-01-03 10:00")
	iMiddle := strings.Index(out, "2026-01-02 09:30")
	if iNewest < 0 || iMiddle < iNewest {
		t.Fatalf("recent plays not newest first:\n%s", out)
	}
	// Chinese labels render too.
	SetLang(LangZH)
	zh := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(zh, "首次播放") || !strings.Contains(zh, "最近播放记录") {
		t.Fatalf("zh info overlay missing history labels:\n%s", zh)
	}
}

func TestInfoOverlayOmitsHistoryRowsWithoutPlayLog(t *testing.T) {
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	a.infoStats = store.PlayStat{PlayCount: 2, LastPlayedAt: time.Date(2026, 1, 3, 10, 0, 0, 0, time.Local)}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_first_played")) || strings.Contains(out, T("label_recent_plays")) {
		t.Fatalf("history rows rendered without play log:\n%s", out)
	}
}

func TestCmdLoadTrackStatsCarriesPlayHistory(t *testing.T) {
	restoreLangIcons(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	for i := 0; i < 7; i++ {
		if err := st.RecordPlayAt("t1", base.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	a := infoTimestampsApp(t, tr)
	a.st = st
	msg, ok := a.cmdLoadTrackStats("t1")().(trackStatsLoadedMsg)
	if !ok {
		t.Fatal("expected trackStatsLoadedMsg")
	}
	if msg.stats.PlayCount != 7 || !msg.history.First.Equal(base) {
		t.Fatalf("msg = %+v", msg)
	}
	if len(msg.history.Recent) != store.DefaultPlayHistoryRecent {
		t.Fatalf("recent len = %d, want %d", len(msg.history.Recent), store.DefaultPlayHistoryRecent)
	}
	for i, ts := range msg.history.Recent {
		want := base.Add(time.Duration(6-i) * time.Hour)
		if !ts.Equal(want) {
			t.Fatalf("recent[%d] = %v, want %v", i, ts, want)
		}
	}
	a.infoStatsTrackID = "t1"
	a.Update(msg)
	if !a.infoStatsHistory.First.Equal(base) || len(a.infoStatsHistory.Recent) != store.DefaultPlayHistoryRecent {
		t.Fatalf("state history = %+v", a.infoStatsHistory)
	}
	// A stale message for another track does not overwrite the history.
	a.Update(trackStatsLoadedMsg{trackID: "other", stats: store.PlayStat{PlayCount: 9}})
	if !a.infoStatsHistory.First.Equal(base) || a.infoStats.PlayCount != 7 {
		t.Fatalf("stale msg overwrote state: stats=%+v history=%+v", a.infoStats, a.infoStatsHistory)
	}
}

func TestInfoOverlayShowsPlaylists(t *testing.T) {
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	a.infoStatsTrackID = "t1"
	a.infoStats = store.PlayStat{PlayCount: 1, LastPlayedAt: time.Date(2026, 1, 3, 10, 0, 0, 0, time.Local)}
	a.infoStatsPlaylists = []string{"Favorites", "Late Night"}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_playlists")) || !strings.Contains(out, "Favorites, Late Night") {
		t.Fatalf("info overlay missing playlists row:\n%s", out)
	}
	SetLang(LangZH)
	zh := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(zh, "所属歌单") {
		t.Fatalf("zh info overlay missing playlists label:\n%s", zh)
	}
	// No playlists: the row is omitted.
	b := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	b.infoStats = store.PlayStat{PlayCount: 1}
	b.infoStatsTrackID = "t1"
	out = auditANSI.ReplaceAllString(b.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_playlists")) {
		t.Fatalf("playlists row rendered with no memberships:\n%s", out)
	}
}

func TestCmdLoadTrackStatsCarriesPlaylists(t *testing.T) {
	restoreLangIcons(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "playlists.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a := infoTimestampsApp(t, tr)
	a.st = st
	msg, ok := a.cmdLoadTrackStats("t1")().(trackStatsLoadedMsg)
	if !ok {
		t.Fatal("expected trackStatsLoadedMsg")
	}
	if len(msg.playlists) != 2 || msg.playlists[0] != "Favorites" || msg.playlists[1] != "Road" {
		t.Fatalf("msg.playlists = %v", msg.playlists)
	}
	a.infoStatsTrackID = "t1"
	a.Update(msg)
	if len(a.infoStatsPlaylists) != 2 || a.infoStatsPlaylists[1] != "Road" {
		t.Fatalf("state playlists = %v", a.infoStatsPlaylists)
	}
	// A stale message does not overwrite the cached playlists.
	a.Update(trackStatsLoadedMsg{trackID: "other", playlists: []string{"Nope"}})
	if a.infoStatsPlaylists[0] != "Favorites" {
		t.Fatalf("stale msg overwrote playlists: %v", a.infoStatsPlaylists)
	}
}
