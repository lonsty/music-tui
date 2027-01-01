package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedListeningStatsStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "listen.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for _, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "Miles", Album: "Kind", Genre: "Jazz", Duration: 3 * time.Minute},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Bill", Album: "Portrait", Genre: "Rock", Duration: 2 * time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	for _, call := range []struct {
		id string
		at time.Time
	}{{"a", t1}, {"a", t1.Add(time.Hour)}, {"b", t2}} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsListeningStats(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--listening-stats"},
		{"--listening-stats-json"},
		{"--listening-stats", "--query", "miles", "--limit", "2"},
		{"--listening-stats-json", "--query", "miles", "--limit", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || (!cli.listeningStats && !cli.listeningStatsJSON) {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--listening-stats", "--stats"},
		{"--listening-stats", "--listening-stats-json"},
		{"--listening-stats", "--query", "miles", "--limit", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListeningStats(t *testing.T) {
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runListeningStats(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	want := strings.Join([]string{
		"Total plays: 3",
		"Total listening time: 0:08:00",
		"Tracks listened: 2",
		"Busiest day: 2026-12-30",
		"Current streak: 0 days",
		"Longest streak: 2 days",
		"2026-12-31\t1\t0:02:00",
		"2026-12-30\t2\t0:06:00",
		"Weekday: Wed\t2\t0:06:00",
		"Weekday: Thu\t1\t0:02:00",
		"Hour: 09\t1\t0:02:00",
		"Hour: 10\t1\t0:03:00",
		"Hour: 11\t1\t0:03:00",
		"Top: Miles\tAlpha\t2",
		"Top: Bill\tBeta\t1",
		"Top artist: Miles\t2",
		"Top artist: Bill\t1",
		"Top album: Kind\tMiles\t2",
		"Top album: Portrait\tBill\t1",
		"Top genre: Jazz\t2",
		"Top genre: Rock\t1",
		"",
	}, "\n")
	if out.String() != want {
		t.Fatalf("stdout =\n%q\nwant\n%q", out.String(), want)
	}
	// Query restricts plays to matching tracks; limit truncates day rows.
	out.Reset()
	if code := runListeningStats(st, "s:miles", 1, 0, &out, &errOut); code != 0 {
		t.Fatalf("filtered code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 2") || strings.Contains(out.String(), "2026-12-31\t") || strings.Contains(out.String(), "Bill") || strings.Contains(out.String(), "Weekday: Thu") || !strings.Contains(out.String(), "Weekday: Wed\t2") || !strings.Contains(out.String(), "Top genre: Jazz\t2") || strings.Contains(out.String(), "Top genre: Rock") {
		t.Fatalf("filtered stdout = %q", out.String())
	}
	// Empty log prints zeros and '-' busiest day.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListeningStats(empty, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 0") || !strings.Contains(out.String(), "Tracks listened: 0") || !strings.Contains(out.String(), "Busiest day: -") || !strings.Contains(out.String(), "Current streak: 0 days") || !strings.Contains(out.String(), "Longest streak: 0 days") {
		t.Fatalf("empty stdout = %q", out.String())
	}
}

func TestRunListeningStatsJSON(t *testing.T) {
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runListeningStatsJSON(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got listeningStatsResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json = %v\n%s", err, out.String())
	}
	if got.TotalPlays != 3 || got.TotalDurationMs != 8*60*1000 || got.BusiestDay == nil || *got.BusiestDay != "2026-12-30" {
		t.Fatalf("result = %+v", got)
	}
	if len(got.Days) != 2 || got.Days[0].Date != "2026-12-31" || got.Days[1].Plays != 2 || got.Days[1].DurationMs != 6*60*1000 {
		t.Fatalf("days = %+v", got.Days)
	}
	if len(got.TopTracks) != 2 || got.TopTracks[0].ID != "a" || got.TopTracks[0].Plays != 2 {
		t.Fatalf("top = %+v", got.TopTracks)
	}
	if len(got.TopAlbums) != 2 || got.TopAlbums[0].Album != "Kind" || got.TopAlbums[0].Artist != "Miles" || got.TopAlbums[0].Plays != 2 {
		t.Fatalf("top albums = %+v", got.TopAlbums)
	}
	if len(got.TopGenres) != 2 || got.TopGenres[0].Genre != "Jazz" || got.TopGenres[0].Plays != 2 || got.TopGenres[1].Genre != "Rock" || got.TopGenres[1].Plays != 1 {
		t.Fatalf("top genres = %+v", got.TopGenres)
	}
	if len(got.Weekdays) != 7 || got.Weekdays[0].Weekday != "Mon" || got.Weekdays[2].Weekday != "Wed" || got.Weekdays[2].Plays != 2 || got.Weekdays[2].DurationMs != 6*60*1000 || got.Weekdays[3].Plays != 1 {
		t.Fatalf("weekdays = %+v", got.Weekdays)
	}
	if got.CurrentStreak != 0 || got.LongestStreak != 2 {
		t.Fatalf("streaks = %d/%d, want 0/2", got.CurrentStreak, got.LongestStreak)
	}
	// Limit truncates days; top tracks unaffected; empty log yields [] and null.
	out.Reset()
	if code := runListeningStatsJSON(st, "", 1, 0, &out, &errOut); code != 0 {
		t.Fatalf("limit code=%d", code)
	}
	got = listeningStatsResult{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Days) != 1 || got.Days[0].Date != "2026-12-31" || len(got.TopTracks) != 2 {
		t.Fatalf("limited result = %+v", got)
	}
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListeningStatsJSON(empty, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d", code)
	}
	if !strings.Contains(out.String(), `"days": []`) || !strings.Contains(out.String(), `"busiest_day": null`) || !strings.Contains(out.String(), `"top_artists": []`) || !strings.Contains(out.String(), `"top_albums": []`) || !strings.Contains(out.String(), `"top_genres": []`) || !strings.Contains(out.String(), `"current_streak": 0`) || !strings.Contains(out.String(), `"longest_streak": 0`) || !strings.Contains(out.String(), `"weekdays": [`) || !strings.Contains(out.String(), `"weekday": "Sun"`) {
		t.Fatalf("empty json = %s", out.String())
	}
}

func TestParseArgsListeningStatsExport(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--listening-stats", "--listening-stats-export", "/tmp/listen.m3u"},
		{"--listening-stats-json", "--listening-stats-export", "/tmp/listen.m3u"},
		{"--listening-stats", "--listening-stats-export", "/tmp/listen.m3u", "--dry-run"},
		{"--listening-stats", "--listening-stats-export", "/tmp/listen.m3u", "--absolute"},
		{"--listening-stats", "--query", "miles", "--listening-stats-export", "/tmp/listen.m3u"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.listeningStatsExport != "/tmp/listen.m3u" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--listening-stats-export", "/tmp/listen.m3u"},
		{"--listening-stats", "--listening-stats-export"},
		{"--listening-stats", "--listening-stats-export", "  "},
		{"--listening-stats-export", "/tmp/listen.m3u", "--stats"},
		{"--stats", "--listening-stats-export", "/tmp/listen.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--listening-stats-export") {
		t.Fatal("help missing --listening-stats-export")
	}
}

func TestRunListeningStatsExport(t *testing.T) {
	st := seedListeningStatsStore(t)
	dir := t.TempDir()
	outPath := filepath.Join(dir, "listen.m3u")
	var out, errOut bytes.Buffer
	if code := runListeningStatsExport(st, outPath, "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 2 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run created file: %v", err)
	}
	out.Reset()
	if code := runListeningStatsExport(st, outPath, "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:180,Miles - Alpha\n/m/a.mp3\n#EXTINF:120,Bill - Beta\n/m/b.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	// Query filter restricts the exported tracks.
	out.Reset()
	filtered := filepath.Join(dir, "miles.m3u")
	if code := runListeningStatsExport(st, filtered, "s:bill", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+filtered+"\n" {
		t.Fatalf("filtered: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(filtered); strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.mp3") {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	// Empty log previews zero tracks and writes a header-only file.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	emptyPath := filepath.Join(dir, "empty.m3u")
	if code := runListeningStatsExport(empty, emptyPath, "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+emptyPath+"\n" {
		t.Fatalf("empty: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(emptyPath); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}

func TestParseArgsListeningStatsDays(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		days int
	}{
		{[]string{"--listening-stats", "--listening-stats-days", "7"}, 7},
		{[]string{"--listening-stats-json", "--listening-stats-days", "1"}, 1},
		{[]string{"--listening-stats", "--listening-stats-days", "30", "--query", "miles"}, 30},
		{[]string{"--listening-stats", "--listening-stats-days", "14", "--listening-stats-export", "/tmp/w.m3u", "--dry-run"}, 14},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.listeningStatsDays != tc.days {
			t.Fatalf("%v: cli = %+v stderr=%q", tc.args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--listening-stats-days", "7"},
		{"--listening-stats", "--listening-stats-days", "0"},
		{"--listening-stats", "--listening-stats-days", "-1"},
		{"--listening-stats", "--listening-stats-days", "abc"},
		{"--listening-stats", "--listening-stats-days"},
		{"--listening-stats-days", "7", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--listening-stats-days") {
		t.Fatal("help missing --listening-stats-days")
	}
}

func TestRunListeningStatsDaysWindow(t *testing.T) {
	st := seedListeningStatsStore(t)
	// Pin the clock so "today" is 2026-12-31 UTC: the seeded plays are on
	// 2026-12-30 (two of Alpha) and 2026-12-31 (one of Beta).
	oldClock := listeningStatsClock
	listeningStatsClock = func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { listeningStatsClock = oldClock })

	var out, errOut bytes.Buffer
	if code := runListeningStats(st, "", 0, 1, &out, &errOut); code != 0 {
		t.Fatalf("days=1 code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 1") || strings.Contains(out.String(), "2026-12-30\t") || strings.Contains(out.String(), "Miles") || !strings.Contains(out.String(), "Top: Bill\tBeta\t1") {
		t.Fatalf("days=1 stdout = %q", out.String())
	}
	out.Reset()
	if code := runListeningStats(st, "", 0, 2, &out, &errOut); code != 0 {
		t.Fatalf("days=2 code=%d stderr=%q", code, errOut.String())
	}
	// The aggregate streaks use the real clock (today is 2027-01-01), so only
	// the windowed totals and buckets are asserted here.
	if !strings.Contains(out.String(), "Total plays: 3") || !strings.Contains(out.String(), "Longest streak: 2 days") || !strings.Contains(out.String(), "Weekday: Wed") {
		t.Fatalf("days=2 stdout = %q", out.String())
	}
	// JSON honours the window, and composes with --query.
	out.Reset()
	if code := runListeningStatsJSON(st, "s:bill", 0, 1, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got listeningStatsResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TotalPlays != 1 || len(got.TopTracks) != 1 || got.TopTracks[0].ID != "b" || len(got.Days) != 1 || got.Days[0].Date != "2026-12-31" {
		t.Fatalf("windowed json = %+v", got)
	}
	// A window that excludes every play yields the empty payload.
	out.Reset()
	listeningStatsClock = func() time.Time { return time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC) }
	if code := runListeningStatsJSON(st, "", 0, 1, &out, &errOut); code != 0 {
		t.Fatalf("stale json code=%d", code)
	}
	got = listeningStatsResult{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TotalPlays != 0 || got.BusiestDay != nil || len(got.Days) != 0 || len(got.Weekdays) != 7 {
		t.Fatalf("stale json = %+v", got)
	}
}

func TestRunListeningStatsExportDaysWindow(t *testing.T) {
	st := seedListeningStatsStore(t)
	oldClock := listeningStatsClock
	listeningStatsClock = func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { listeningStatsClock = oldClock })
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	outPath := filepath.Join(dir, "today.m3u")
	if code := runListeningStatsExport(st, outPath, "", 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.mp3") {
		t.Fatalf("windowed m3u = %q", string(data))
	}
	out.Reset()
	if code := runListeningStatsExport(st, outPath, "", 1, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 1 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}

func TestParseArgsPlayLog(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--play-log"},
		{"--play-log-json"},
		{"--play-log", "--days", "7", "--query", "miles", "--limit", "2"},
		{"--play-log-json", "--days", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || (!cli.playLog && !cli.playLogJSON) {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--play-log", "--play-log-json"},
		{"--play-log", "--stats"},
		{"--play-log-json", "--listening-stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--play-log ") || !strings.Contains(out.String(), "--play-log-json ") {
		t.Fatal("help missing --play-log flags")
	}
}

func TestRunPlayLog(t *testing.T) {
	st := seedListeningStatsStore(t)
	oldClock := listeningStatsClock
	listeningStatsClock = func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { listeningStatsClock = oldClock })
	var out, errOut bytes.Buffer
	if code := runPlayLog(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	got := out.String()
	wantLines := []string{
		"2026-12-31T09:00:00Z\tBill\tBeta\tPortrait",
		"2026-12-30T11:00:00Z\tMiles\tAlpha\tKind",
		"2026-12-30T10:00:00Z\tMiles\tAlpha\tKind",
	}
	for _, line := range wantLines {
		if !strings.Contains(got, line) {
			t.Fatalf("play log missing %q:\n%s", line, got)
		}
	}
	if strings.Index(got, "Beta") > strings.Index(got, "Alpha") {
		t.Fatalf("play log not newest first:\n%s", got)
	}
	if !strings.HasSuffix(got, "3 plays\n") {
		t.Fatalf("play log tail = %q", got)
	}
	// Limit truncates the newest rows.
	out.Reset()
	if code := runPlayLog(st, "", 2, 0, &out, &errOut); code != 0 || strings.Count(out.String(), "\n") != 3 || !strings.HasSuffix(out.String(), "2 plays\n") {
		t.Fatalf("limit: code=%d out=%q", code, out.String())
	}
	// Days window keeps only today's rows.
	out.Reset()
	if code := runPlayLog(st, "", 0, 1, &out, &errOut); code != 0 || out.String() != "2026-12-31T09:00:00Z\tBill\tBeta\tPortrait\n1 plays\n" {
		t.Fatalf("days=1: code=%d out=%q", code, out.String())
	}
	// Query filter keeps matching rows.
	out.Reset()
	if code := runPlayLog(st, "s:miles", 0, 0, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "2 plays\n") || strings.Contains(out.String(), "Beta") {
		t.Fatalf("query: code=%d out=%q", code, out.String())
	}
	// Empty log prints 0 plays.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runPlayLog(empty, "", 0, 0, &out, &errOut); code != 0 || out.String() != "0 plays\n" {
		t.Fatalf("empty: code=%d out=%q", code, out.String())
	}
}

func TestRunPlayLogJSON(t *testing.T) {
	st := seedListeningStatsStore(t)
	oldClock := listeningStatsClock
	listeningStatsClock = func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { listeningStatsClock = oldClock })
	var out, errOut bytes.Buffer
	if code := runPlayLogJSON(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got []playLogJSONEntry
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].TrackID != "b" || got[0].Artist != "Bill" || got[0].Title != "Beta" || got[0].Album != "Portrait" || got[0].Path != "/m/b.mp3" || got[0].Duration != 120000 || got[0].Format != "MP3" || got[0].PlayedAt == nil || *got[0].PlayedAt != "2026-12-31T09:00:00Z" {
		t.Fatalf("first entry = %+v", got[0])
	}
	if got[1].TrackID != "a" || got[1].PlayedAt == nil || *got[1].PlayedAt != "2026-12-30T11:00:00Z" || got[2].TrackID != "a" {
		t.Fatalf("entries = %+v", got[1:])
	}
	// Limit keeps the newest rows; days and query compose.
	out.Reset()
	if code := runPlayLogJSON(st, "", 1, 0, &out, &errOut); code != 0 {
		t.Fatalf("limit code=%d", code)
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 1 || got[0].TrackID != "b" {
		t.Fatalf("limited = %+v err=%v", got, err)
	}
	out.Reset()
	if code := runPlayLogJSON(st, "s:bill", 0, 1, &out, &errOut); code != 0 {
		t.Fatalf("days+query code=%d", code)
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 1 || got[0].TrackID != "b" {
		t.Fatalf("days+query = %+v err=%v", got, err)
	}
	// Empty log prints [].
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runPlayLogJSON(empty, "", 0, 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json = %q", out.String())
	}
}

func TestParseArgsPlayLogM3U(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--play-log", "--play-log-m3u", "/tmp/log.m3u"},
		{"--play-log-json", "--play-log-m3u", "/tmp/log.m3u"},
		{"--play-log", "--play-log-m3u", "/tmp/log.m3u", "--dry-run"},
		{"--play-log", "--play-log-m3u", "/tmp/log.m3u", "--absolute"},
		{"--play-log", "--days", "7", "--query", "miles", "--play-log-m3u", "/tmp/log.m3u"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.playLogM3U != "/tmp/log.m3u" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--play-log-m3u", "/tmp/log.m3u"},
		{"--play-log", "--play-log-m3u"},
		{"--play-log", "--play-log-m3u", "  "},
		{"--play-log-m3u", "/tmp/log.m3u", "--stats"},
		{"--stats", "--play-log-m3u", "/tmp/log.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--play-log-m3u <path>") {
		t.Fatal("help missing --play-log-m3u")
	}
}

func TestRunPlayLogExport(t *testing.T) {
	st := seedListeningStatsStore(t)
	oldClock := listeningStatsClock
	listeningStatsClock = func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { listeningStatsClock = oldClock })
	dir := t.TempDir()
	outPath := filepath.Join(dir, "log.m3u")
	var out, errOut bytes.Buffer
	if code := runPlayLogExport(st, outPath, "", 0, 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 3 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run created file: %v", err)
	}
	out.Reset()
	if code := runPlayLogExport(st, outPath, "", 0, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 3 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	// Newest first: b (12-31), a (12-30 11:00), a (12-30 10:00).
	want := "#EXTM3U\n#EXTINF:120,Bill - Beta\n/m/b.mp3\n#EXTINF:180,Miles - Alpha\n/m/a.mp3\n#EXTINF:180,Miles - Alpha\n/m/a.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	// --limit keeps only the newest rows.
	out.Reset()
	one := filepath.Join(dir, "one.m3u")
	if code := runPlayLogExport(st, one, "", 1, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+one+"\n" {
		t.Fatalf("limit: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(one); strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.mp3") {
		t.Fatalf("limited m3u = %q", string(data))
	}
	// --days and --query compose.
	out.Reset()
	today := filepath.Join(dir, "today.m3u")
	if code := runPlayLogExport(st, today, "", 0, 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+today+"\n" {
		t.Fatalf("days: code=%d out=%q", code, out.String())
	}
	out.Reset()
	miles := filepath.Join(dir, "miles.m3u")
	if code := runPlayLogExport(st, miles, "s:miles", 0, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+miles+"\n" {
		t.Fatalf("query: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(miles); strings.Contains(string(data), "/m/b.mp3") || strings.Count(string(data), "/m/a.mp3") != 2 {
		t.Fatalf("query m3u = %q", string(data))
	}
	// Empty log writes a header-only file.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	emptyPath := filepath.Join(dir, "empty.m3u")
	if code := runPlayLogExport(empty, emptyPath, "", 0, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+emptyPath+"\n" {
		t.Fatalf("empty: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(emptyPath); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}

func TestRunListeningStatsHoursTextAndJSON(t *testing.T) {
	// The seeded store has plays at 09:00 (b, 2m) and 10:00/11:00 (a, 3m each).
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runListeningStats(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	text := out.String()
	weekdayIdx := strings.Index(text, "Weekday: ")
	hour9 := strings.Index(text, "Hour: 09\t1\t0:02:00\n")
	hour10 := strings.Index(text, "Hour: 10\t1\t0:03:00\n")
	hour11 := strings.Index(text, "Hour: 11\t1\t0:03:00\n")
	topIdx := strings.Index(text, "Top: ")
	if weekdayIdx < 0 || hour9 < weekdayIdx || hour10 < hour9 || hour11 < hour10 || topIdx < hour11 {
		t.Fatalf("hour lines missing or misordered:\n%s", text)
	}
	if strings.Contains(text, "Hour: 00") {
		t.Fatalf("unplayed hour listed:\n%s", text)
	}
	out.Reset()
	if code := runListeningStatsJSON(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d", code)
	}
	var got listeningStatsResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Hours) != 24 || got.Hours[0].Hour != "00" || got.Hours[23].Hour != "23" {
		t.Fatalf("hours = %+v", got.Hours)
	}
	if got.Hours[9].Plays != 1 || got.Hours[10].Plays != 1 || got.Hours[11].Plays != 1 || got.Hours[12].Plays != 0 {
		t.Fatalf("hour plays = %+v", got.Hours)
	}
	// Query filter narrows the hour buckets.
	out.Reset()
	if code := runListeningStatsJSON(st, "s:bill", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("filtered code=%d", code)
	}
	got = listeningStatsResult{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Hours[9].Plays != 1 || got.Hours[10].Plays != 0 || got.Hours[11].Plays != 0 {
		t.Fatalf("filtered hours = %+v", got.Hours)
	}
	// Empty log emits the array with 24 zeroed buckets.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListeningStatsJSON(empty, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d", code)
	}
	if !strings.Contains(out.String(), `"hours": [`) || !strings.Contains(out.String(), `"hour": "23"`) {
		t.Fatalf("empty hours json = %s", out.String())
	}
}
