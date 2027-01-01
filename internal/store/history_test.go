package store

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func openHistoryStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func seedTrack(t *testing.T, st *Store, id, title string) {
	t.Helper()
	tr := library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: title, Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: time.Minute}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatalf("UpsertTrack %s: %v", id, err)
	}
}

func recentIDs(t *testing.T, st *Store, limit int) []string {
	t.Helper()
	trs, err := st.RecentTracks(limit)
	if err != nil {
		t.Fatalf("RecentTracks: %v", err)
	}
	out := make([]string, len(trs))
	for i, tr := range trs {
		out[i] = tr.ID
	}
	return out
}

func TestRecordPlayNewestFirst(t *testing.T) {
	st := openHistoryStore(t)
	for _, id := range []string{"a", "b", "c"} {
		seedTrack(t, st, id, "Track "+id)
	}
	base := time.Unix(1000, 0)
	if err := st.RecordPlayAt("a", base); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", base.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("c", base.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	got := recentIDs(t, st, 0)
	want := []string{"c", "b", "a"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("recent = %v, want %v", got, want)
	}
}

func TestRecordPlayDedupsAndMovesToFront(t *testing.T) {
	st := openHistoryStore(t)
	for _, id := range []string{"a", "b", "c"} {
		seedTrack(t, st, id, "Track "+id)
	}
	base := time.Unix(2000, 0)
	_ = st.RecordPlayAt("a", base)
	_ = st.RecordPlayAt("b", base.Add(time.Second))
	_ = st.RecordPlayAt("c", base.Add(2*time.Second))
	if err := st.RecordPlayAt("a", base.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	got := recentIDs(t, st, 0)
	want := []string{"a", "c", "b"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("recent = %v, want %v", got, want)
	}
	n, err := st.HistoryCount()
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("HistoryCount = %d, want 3 (no duplicate rows)", n)
	}
}

func TestRecordPlayTrimsToLimit(t *testing.T) {
	st := openHistoryStore(t)
	base := time.Unix(3000, 0)
	for i := 0; i < PlayHistoryLimit+5; i++ {
		id := fmt.Sprintf("t%03d", i)
		seedTrack(t, st, id, "Track")
		if err := st.RecordPlayAt(id, base.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("RecordPlayAt %s: %v", id, err)
		}
	}
	n, err := st.HistoryCount()
	if err != nil {
		t.Fatal(err)
	}
	if n != PlayHistoryLimit {
		t.Fatalf("HistoryCount = %d, want %d", n, PlayHistoryLimit)
	}
	got := recentIDs(t, st, 0)
	if len(got) != PlayHistoryLimit {
		t.Fatalf("recent len = %d, want %d", len(got), PlayHistoryLimit)
	}
	if got[0] != fmt.Sprintf("t%03d", PlayHistoryLimit+4) {
		t.Fatalf("newest = %q, want newest track", got[0])
	}
	// The five oldest tracks must have been trimmed.
	for _, id := range got {
		if id == "t000" || id == "t004" {
			t.Fatalf("oldest track %q survived trimming", id)
		}
	}
}

func TestRecentTracksSkipsMissingTracks(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	// Record a track that was never inserted into the library.
	if err := st.RecordPlayAt("missing", time.Unix(4000, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", time.Unix(4001, 0)); err != nil {
		t.Fatal(err)
	}
	got := recentIDs(t, st, 0)
	if fmt.Sprint(got) != "[a]" {
		t.Fatalf("recent = %v, want [a]", got)
	}
}

func TestPruneMissingCleansHistory(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	seedTrack(t, st, "b", "Track b")
	if err := st.RecordPlayAt("a", time.Unix(5000, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", time.Unix(5001, 0)); err != nil {
		t.Fatal(err)
	}
	// Only track a still exists on disk.
	existing := map[string]struct{}{"/music/a.mp3": {}}
	if _, err := st.PruneMissing(existing); err != nil {
		t.Fatalf("PruneMissing: %v", err)
	}
	n, err := st.HistoryCount()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("HistoryCount = %d, want 1 after prune", n)
	}
	if got := recentIDs(t, st, 0); fmt.Sprint(got) != "[a]" {
		t.Fatalf("recent after prune = %v, want [a]", got)
	}
}

func TestRecentTracksEmptyStore(t *testing.T) {
	st := openHistoryStore(t)
	got, err := st.RecentTracks(0)
	if err != nil {
		t.Fatalf("RecentTracks: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("recent on empty store = %d tracks, want 0", len(got))
	}
	if err := st.RecordPlayAt("", time.Now()); err != nil {
		t.Fatalf("RecordPlayAt empty id: %v", err)
	}
	if n, _ := st.HistoryCount(); n != 0 {
		t.Fatalf("HistoryCount = %d after empty id, want 0", n)
	}
}

func TestClearHistory(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	seedTrack(t, st, "b", "Track b")
	_ = st.RecordPlayAt("a", time.Unix(6000, 0))
	_ = st.RecordPlayAt("b", time.Unix(6001, 0))
	if err := st.ClearHistory(); err != nil {
		t.Fatalf("ClearHistory: %v", err)
	}
	if n, _ := st.HistoryCount(); n != 0 {
		t.Fatalf("HistoryCount = %d after clear, want 0", n)
	}
	if got := recentIDs(t, st, 0); len(got) != 0 {
		t.Fatalf("recent after clear = %v, want empty", got)
	}
	// Clearing an already-empty history is a no-op without error.
	if err := st.ClearHistory(); err != nil {
		t.Fatalf("ClearHistory on empty: %v", err)
	}
	// Tracks are untouched and history can record again.
	if trs, err := st.RecentTracks(0); err != nil || len(trs) != 0 {
		t.Fatalf("RecentTracks after clear: %v, %v", trs, err)
	}
	if err := st.RecordPlayAt("a", time.Unix(6002, 0)); err != nil {
		t.Fatal(err)
	}
	if got := recentIDs(t, st, 0); fmt.Sprint(got) != "[a]" {
		t.Fatalf("recent after re-record = %v, want [a]", got)
	}
}

func TestRecentTrackEntriesReturnsPlayedAt(t *testing.T) {
	st := openHistoryStore(t)
	for _, id := range []string{"a", "b"} {
		seedTrack(t, st, id, "Track "+id)
	}
	base := time.Unix(9000, 0)
	if err := st.RecordPlayAt("a", base); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", base.Add(30*time.Second)); err != nil {
		t.Fatal(err)
	}
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Track.ID != "b" || entries[1].Track.ID != "a" {
		t.Fatalf("entries = %+v", entries)
	}
	if !entries[0].PlayedAt.Equal(base.Add(30 * time.Second)) {
		t.Errorf("b PlayedAt = %v", entries[0].PlayedAt)
	}
	if !entries[1].PlayedAt.Equal(base) {
		t.Errorf("a PlayedAt = %v", entries[1].PlayedAt)
	}
	// RecentTracks stays equivalent to the entry tracks.
	tracks, err := st.RecentTracks(0)
	if err != nil || len(tracks) != 2 || tracks[0].ID != entries[0].Track.ID {
		t.Fatalf("RecentTracks = %v err %v", tracks, err)
	}
}

func TestRecentTrackEntriesZeroTimestamp(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	if err := st.RecordPlayAt("a", time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !entries[0].PlayedAt.IsZero() {
		t.Fatalf("entries = %+v, want one zero-time entry", entries)
	}
}

func TestTrackPlayStatsAccumulate(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	stat, err := st.TrackPlayStats("a")
	if err != nil {
		t.Fatal(err)
	}
	if stat.PlayCount != 0 || !stat.LastPlayedAt.IsZero() {
		t.Fatalf("fresh stats = %+v, want zero", stat)
	}
	base := time.Unix(7000, 0)
	if err := st.RecordPlayAt("a", base); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", base.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	stat, err = st.TrackPlayStats("a")
	if err != nil {
		t.Fatal(err)
	}
	if stat.PlayCount != 2 {
		t.Fatalf("PlayCount = %d, want 2", stat.PlayCount)
	}
	if !stat.LastPlayedAt.Equal(base.Add(time.Second)) {
		t.Fatalf("LastPlayedAt = %v, want %v", stat.LastPlayedAt, base.Add(time.Second))
	}
	// History still dedups to one row.
	if n, _ := st.HistoryCount(); n != 1 {
		t.Fatalf("history count = %d, want 1", n)
	}
}

func TestTrackPlayStatsClearHistoryKeepsTotals(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	base := time.Unix(7100, 0)
	_ = st.RecordPlayAt("a", base)
	_ = st.RecordPlayAt("a", base.Add(time.Minute))
	if err := st.ClearHistory(); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.HistoryCount(); n != 0 {
		t.Fatalf("history count after clear = %d", n)
	}
	stat, err := st.TrackPlayStats("a")
	if err != nil {
		t.Fatal(err)
	}
	if stat.PlayCount != 2 || !stat.LastPlayedAt.Equal(base.Add(time.Minute)) {
		t.Fatalf("stats after clear = %+v, want preserved", stat)
	}
}

func TestTrackPlayStatsZeroTimestampKeepsLast(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	base := time.Unix(7200, 0)
	_ = st.RecordPlayAt("a", base)
	_ = st.RecordPlayAt("a", time.Unix(0, 0))
	stat, _ := st.TrackPlayStats("a")
	if stat.PlayCount != 2 || !stat.LastPlayedAt.Equal(base) {
		t.Fatalf("stats = %+v, want count 2 with preserved last time", stat)
	}
}

func TestTrackPlayStatsPrunedWithMissingTrack(t *testing.T) {
	st := openHistoryStore(t)
	seedTrack(t, st, "a", "Track a")
	seedTrack(t, st, "b", "Track b")
	_ = st.RecordPlayAt("a", time.Unix(7300, 0))
	_ = st.RecordPlayAt("b", time.Unix(7301, 0))
	if _, err := st.PruneMissing(map[string]struct{}{"/music/b.mp3": {}}); err != nil {
		t.Fatal(err)
	}
	if stat, _ := st.TrackPlayStats("a"); stat.PlayCount != 0 {
		t.Fatalf("pruned track stats = %+v, want zero", stat)
	}
	if stat, _ := st.TrackPlayStats("b"); stat.PlayCount != 1 {
		t.Fatalf("kept track stats = %+v, want count 1", stat)
	}
}

func TestTrackPlayStatsEmptyID(t *testing.T) {
	st := openHistoryStore(t)
	stat, err := st.TrackPlayStats("")
	if err != nil || stat.PlayCount != 0 {
		t.Fatalf("empty id stats = %+v err %v", stat, err)
	}
}

func TestTopPlayedTracksOrderAndMissing(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: "T" + id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	// a: 3 plays; b: 3 plays newer; c: 1 play; d missing from library.
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("a", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
		if err := st.RecordPlayAt("b", base.Add(time.Duration(i+10)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("c", base); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("d", base); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.Exec(`DELETE FROM tracks WHERE id = 'd'`); err != nil {
		t.Fatal(err)
	}
	got, err := st.TopPlayedTracks(0)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, e := range got {
		ids = append(ids, e.Track.ID)
	}
	if strings.Join(ids, ",") != "b,a,c" {
		t.Fatalf("top order = %v, want [b a c]", ids)
	}
	if got[0].PlayCount != 3 || got[2].PlayCount != 1 {
		t.Fatalf("counts = %d %d", got[0].PlayCount, got[2].PlayCount)
	}
	if !got[0].LastPlayedAt.Equal(base.Add(12 * time.Minute)) {
		t.Fatalf("b last played = %v", got[0].LastPlayedAt)
	}
	// Limit caps the result.
	if lim, _ := st.TopPlayedTracks(1); len(lim) != 1 || lim[0].Track.ID != "b" {
		t.Fatalf("limited = %+v", lim)
	}
	// ClearPlayStats wipes stats but not history.
	if err := st.ClearPlayStats(); err != nil {
		t.Fatal(err)
	}
	if after, _ := st.TopPlayedTracks(0); len(after) != 0 {
		t.Fatalf("after clear = %+v", after)
	}
	if n, _ := st.HistoryCount(); n == 0 {
		t.Fatal("ClearPlayStats cleared play history")
	}
}

func TestRemovePlayHistoryKeepsStats(t *testing.T) {
	st := openHistoryStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("a", time.Unix(100, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", time.Unix(200, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", time.Unix(300, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RemovePlayHistory("a"); err != nil {
		t.Fatal(err)
	}
	recent, _ := st.RecentTracks(0)
	if len(recent) != 1 || recent[0].ID != "b" {
		t.Fatalf("recent after remove = %+v, want only b", recent)
	}
	// Stats survive.
	stat, _ := st.TrackPlayStats("a")
	if stat.PlayCount != 2 {
		t.Fatalf("stats after remove = %+v, want count 2", stat)
	}
	// Empty and unknown IDs are no-ops.
	if err := st.RemovePlayHistory(""); err != nil {
		t.Fatal(err)
	}
	if err := st.RemovePlayHistory("missing"); err != nil {
		t.Fatal(err)
	}
	if recent, _ := st.RecentTracks(0); len(recent) != 1 {
		t.Fatalf("recent changed by no-op removes: %+v", recent)
	}
}

func TestRemovePlayStatsKeepsHistory(t *testing.T) {
	st := openHistoryStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := st.RecordPlayAt("a", time.Unix(100+int64(i), 0)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("b", time.Unix(300, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RemovePlayStats("a"); err != nil {
		t.Fatal(err)
	}
	if stat, _ := st.TrackPlayStats("a"); stat.PlayCount != 0 {
		t.Fatalf("a stats after remove = %+v, want 0", stat)
	}
	if stat, _ := st.TrackPlayStats("b"); stat.PlayCount != 1 {
		t.Fatalf("b stats after remove = %+v, want 1", stat)
	}
	if recent, _ := st.RecentTracks(0); len(recent) != 2 {
		t.Fatalf("history changed by stats removal: %+v", recent)
	}
	if err := st.RemovePlayStats(""); err != nil {
		t.Fatal(err)
	}
	if err := st.RemovePlayStats("missing"); err != nil {
		t.Fatal(err)
	}
}

func TestRestorePlayHistoryPreservesOrderAndTimestamps(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t1", time.Unix(1000, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t2", time.Unix(2000, 0)); err != nil {
		t.Fatal(err)
	}
	entries, err := st.RecentTrackEntries(0)
	if err != nil || len(entries) != 2 {
		t.Fatalf("entries = %+v, %v", entries, err)
	}
	if entries[0].Track.ID != "t2" {
		t.Fatalf("newest = %s, want t2", entries[0].Track.ID)
	}
	// Clear then restore in display order (newest first).
	restore := []PlayHistoryEntry{
		{TrackID: "t2", PlayedAt: entries[0].PlayedAt},
		{TrackID: "t1", PlayedAt: entries[1].PlayedAt},
	}
	if err := st.ClearHistory(); err != nil {
		t.Fatal(err)
	}
	if err := st.RestorePlayHistory(restore); err != nil {
		t.Fatal(err)
	}
	got, err := st.RecentTrackEntries(0)
	if err != nil || len(got) != 2 {
		t.Fatalf("restored = %+v, %v", got, err)
	}
	if got[0].Track.ID != "t2" || got[1].Track.ID != "t1" {
		t.Fatalf("restored order = %s,%s", got[0].Track.ID, got[1].Track.ID)
	}
	if got[0].PlayedAt.Unix() != 2000 || got[1].PlayedAt.Unix() != 1000 {
		t.Fatalf("restored timestamps = %v, %v", got[0].PlayedAt, got[1].PlayedAt)
	}
	// Restoring again replaces existing rows instead of duplicating them.
	if err := st.RestorePlayHistory(restore); err != nil {
		t.Fatal(err)
	}
	n, err := st.HistoryCount()
	if err != nil || n != 2 {
		t.Fatalf("history count after second restore = %d, %v", n, err)
	}
}

func TestRestorePlayStatsPreservesCountsAndHistory(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t1", time.Unix(1000, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t1", time.Unix(2000, 0)); err != nil {
		t.Fatal(err)
	}
	before, err := st.TopPlayedTracks(0)
	if err != nil || len(before) != 1 || before[0].PlayCount != 2 {
		t.Fatalf("before = %+v, %v", before, err)
	}
	if err := st.ClearPlayStats(); err != nil {
		t.Fatal(err)
	}
	if err := st.RestorePlayStats(before); err != nil {
		t.Fatal(err)
	}
	after, err := st.TopPlayedTracks(0)
	if err != nil || len(after) != 1 {
		t.Fatalf("after = %+v, %v", after, err)
	}
	if after[0].PlayCount != 2 || !after[0].LastPlayedAt.Equal(before[0].LastPlayedAt) {
		t.Fatalf("restored stat = %+v, want %+v", after[0], before[0])
	}
	// History untouched by restore.
	n, err := st.HistoryCount()
	if err != nil || n != 1 {
		t.Fatalf("history count = %d, %v", n, err)
	}
}

func TestPlayLogRecordsEveryPlayNewestFirst(t *testing.T) {
	st := openHistoryStore(t)
	t1 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if err := st.RecordPlayAt("a", t1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", t1.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", t1.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	rows, err := st.PlayLogRows()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("play log rows = %d, want 3 (every play kept)", len(rows))
	}
	if rows[0].TrackID != "b" || rows[1].TrackID != "a" || rows[2].TrackID != "a" {
		t.Fatalf("order = %+v", rows)
	}
	if !rows[0].PlayedAt.Equal(t1.Add(2 * time.Hour)) {
		t.Fatalf("newest timestamp = %v", rows[0].PlayedAt)
	}
	// Clearing the recent history leaves the append-only log intact.
	if err := st.ClearHistory(); err != nil {
		t.Fatal(err)
	}
	if rows, _ := st.PlayLogRows(); len(rows) != 3 {
		t.Fatalf("play log after clear = %d, want 3", len(rows))
	}
}

func TestClearPlayLogKeepsHistoryAndStats(t *testing.T) {
	st := openHistoryStore(t)
	t1 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, id := range []string{"a", "a", "b"} {
		if err := st.RecordPlayAt(id, t1); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := st.PlayLogCount(); err != nil || n != 3 {
		t.Fatalf("PlayLogCount = %d err=%v, want 3", n, err)
	}
	cleared, err := st.ClearPlayLog()
	if err != nil || cleared != 3 {
		t.Fatalf("ClearPlayLog = %d err=%v, want 3", cleared, err)
	}
	if n, _ := st.PlayLogCount(); n != 0 {
		t.Fatalf("PlayLogCount after clear = %d", n)
	}
	if n, _ := st.HistoryCount(); n != 2 {
		t.Fatalf("history count = %d, want 2", n)
	}
	if stat, err := st.TrackPlayStats("a"); err != nil || stat.PlayCount != 2 {
		t.Fatalf("stats a = %+v err=%v", stat, err)
	}
}

func TestFilterRecentDays(t *testing.T) {
	now := time.Date(2027, 1, 10, 8, 0, 0, 0, time.UTC)
	mk := func(id string, at time.Time) RecentEntry {
		return RecentEntry{Track: library.Track{ID: id}, PlayedAt: at}
	}
	entries := []RecentEntry{
		mk("today", time.Date(2027, 1, 10, 1, 0, 0, 0, time.UTC)),
		mk("yesterday", time.Date(2027, 1, 9, 23, 59, 0, 0, time.UTC)),
		mk("edge7", time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)),
		mk("out7", time.Date(2027, 1, 3, 23, 59, 59, 0, time.UTC)),
		mk("zero", time.Time{}),
	}
	ids := func(in []RecentEntry) []string {
		out := make([]string, len(in))
		for i := range in {
			out[i] = in[i].Track.ID
		}
		return out
	}
	if got := FilterRecentDays(entries, now, 0); len(got) != len(entries) {
		t.Fatalf("days=0 = %v", ids(got))
	}
	if got := ids(FilterRecentDays(entries, now, 1)); len(got) != 1 || got[0] != "today" {
		t.Fatalf("days=1 = %v", got)
	}
	if got := ids(FilterRecentDays(entries, now, 2)); len(got) != 2 || got[1] != "yesterday" {
		t.Fatalf("days=2 = %v", got)
	}
	if got := ids(FilterRecentDays(entries, now, 7)); len(got) != 3 || got[2] != "edge7" {
		t.Fatalf("days=7 = %v", got)
	}
	if got := FilterRecentDays(nil, now, 5); len(got) != 0 {
		t.Fatalf("nil = %v", ids(got))
	}
}

func TestFilterPlayStatDays(t *testing.T) {
	now := time.Date(2027, 1, 10, 8, 0, 0, 0, time.UTC)
	mk := func(id string, last time.Time) PlayStatEntry {
		return PlayStatEntry{Track: library.Track{ID: id}, PlayCount: 1, LastPlayedAt: last}
	}
	entries := []PlayStatEntry{
		mk("today", time.Date(2027, 1, 10, 1, 0, 0, 0, time.UTC)),
		mk("yesterday", time.Date(2027, 1, 9, 23, 59, 0, 0, time.UTC)),
		mk("edge7", time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)),
		mk("out7", time.Date(2027, 1, 3, 23, 59, 59, 0, time.UTC)),
		mk("zero", time.Time{}),
	}
	ids := func(in []PlayStatEntry) []string {
		out := make([]string, len(in))
		for i := range in {
			out[i] = in[i].Track.ID
		}
		return out
	}
	if got := FilterPlayStatDays(entries, now, 0); len(got) != len(entries) {
		t.Fatalf("days=0 = %v", ids(got))
	}
	if got := ids(FilterPlayStatDays(entries, now, 1)); len(got) != 1 || got[0] != "today" {
		t.Fatalf("days=1 = %v", got)
	}
	if got := ids(FilterPlayStatDays(entries, now, 2)); len(got) != 2 || got[1] != "yesterday" {
		t.Fatalf("days=2 = %v", got)
	}
	if got := ids(FilterPlayStatDays(entries, now, 7)); len(got) != 3 || got[2] != "edge7" {
		t.Fatalf("days=7 = %v", got)
	}
	if got := FilterPlayStatDays(nil, now, 3); len(got) != 0 {
		t.Fatalf("nil = %v", ids(got))
	}
}

func TestRestorePlayLogRoundTrip(t *testing.T) {
	st := openHistoryStore(t)
	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	for _, call := range []struct {
		id string
		at time.Time
	}{{"a", t1}, {"a", t1}, {"b", t2}} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
		}
	}
	before, err := st.PlayLogRows()
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 3 {
		t.Fatalf("before = %+v", before)
	}
	if _, err := st.ClearPlayLog(); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.PlayLogCount(); n != 0 {
		t.Fatalf("count after clear = %d", n)
	}
	if err := st.RestorePlayLog(before); err != nil {
		t.Fatalf("restore: %v", err)
	}
	after, err := st.PlayLogRows()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("after = %+v, want %+v", after, before)
	}
	for i := range before {
		if after[i].TrackID != before[i].TrackID || !after[i].PlayedAt.Equal(before[i].PlayedAt) {
			t.Fatalf("after[%d] = %+v, want %+v", i, after[i], before[i])
		}
	}
	// Zero timestamps stay zero and empty track IDs are skipped.
	if err := st.RestorePlayLog([]PlayHistoryEntry{{TrackID: ""}, {TrackID: "z"}}); err != nil {
		t.Fatal(err)
	}
	rows, _ := st.PlayLogRows()
	if len(rows) != 4 || rows[len(rows)-1].TrackID != "z" || !rows[len(rows)-1].PlayedAt.IsZero() {
		t.Fatalf("zero-timestamp restore rows = %+v", rows)
	}
	// Empty restore is a no-op.
	if err := st.RestorePlayLog(nil); err != nil {
		t.Fatal(err)
	}
	// History and stats are untouched by RestorePlayLog.
	if n, _ := st.HistoryCount(); n != 2 {
		t.Fatalf("history count = %d, want 2", n)
	}
}

func TestRemovePlayLogTrack(t *testing.T) {
	st := openHistoryStore(t)
	t1 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, id := range []string{"a", "a", "a", "b"} {
		if err := st.RecordPlayAt(id, t1); err != nil {
			t.Fatal(err)
		}
	}
	n, err := st.RemovePlayLogTrack("a")
	if err != nil || n != 3 {
		t.Fatalf("RemovePlayLogTrack(a) = %d, %v; want 3", n, err)
	}
	rows, _ := st.PlayLogRows()
	if len(rows) != 1 || rows[0].TrackID != "b" {
		t.Fatalf("play log after remove = %+v", rows)
	}
	if n, err := st.RemovePlayLogTrack("a"); err != nil || n != 0 {
		t.Fatalf("repeat RemovePlayLogTrack(a) = %d, %v; want 0", n, err)
	}
	if n, err := st.RemovePlayLogTrack(""); err != nil || n != 0 {
		t.Fatalf("empty RemovePlayLogTrack = %d, %v; want 0", n, err)
	}
	// History and cumulative stats are untouched.
	if h, _ := st.HistoryCount(); h != 2 {
		t.Fatalf("history count = %d, want 2", h)
	}
	if stat, _ := st.TrackPlayStats("a"); stat.PlayCount != 3 {
		t.Fatalf("stats a = %+v, want 3 plays", stat)
	}
}

func TestTrackPlayCounts(t *testing.T) {
	st, err := Open(t.TempDir() + "/counts.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.UpsertTrack(library.Track{ID: "id-a", Path: "/m/a.mp3", Title: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "id-b", Path: "/m/b.mp3", Title: "B"}, 1); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("id-a", now.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("id-b", now); err != nil {
		t.Fatal(err)
	}
	counts, err := st.TrackPlayCounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(counts) != 2 || counts["id-a"] != 3 || counts["id-b"] != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	if counts, err = st.TrackPlayCounts(); err != nil || counts["id-a"] != 3 {
		t.Fatalf("second call counts=%+v err=%v", counts, err)
	}
	// Removing a track's stats drops it from the map.
	if err := st.RemovePlayStats("id-b"); err != nil {
		t.Fatal(err)
	}
	counts, err = st.TrackPlayCounts()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := counts["id-b"]; ok || counts["id-a"] != 3 {
		t.Fatalf("after remove counts = %+v", counts)
	}
}
