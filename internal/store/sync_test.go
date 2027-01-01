package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestOpenIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "music.db")

	first, err := Open(path)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	if err := first.SetSetting("k", "v"); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := Open(path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })

	got, err := second.GetSetting("k")
	if err != nil {
		t.Fatal(err)
	}
	if got != "v" {
		t.Fatalf("setting after reopen = %q, want v", got)
	}
}

func TestSyncDirAddUpdateDelete(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(t.TempDir(), "music.db")
	st, err := Open(db)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	path := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(path, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}

	added, updated, deleted, err := SyncDir(context.Background(), dir, st, "", nil)
	if err != nil {
		t.Fatalf("SyncDir: %v", err)
	}
	if added != 1 || updated != 0 || deleted != 0 {
		t.Fatalf("first sync = (%d,%d,%d), want (1,0,0)", added, updated, deleted)
	}

	// Unchanged file: nothing to do.
	added, updated, deleted, err = SyncDir(context.Background(), dir, st, "", nil)
	if err != nil {
		t.Fatalf("SyncDir: %v", err)
	}
	if added != 0 || updated != 0 || deleted != 0 {
		t.Fatalf("second sync = (%d,%d,%d), want (0,0,0)", added, updated, deleted)
	}

	// Changed mtime: re-parsed as an update.
	newMtime := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, newMtime, newMtime); err != nil {
		t.Fatal(err)
	}
	added, updated, deleted, err = SyncDir(context.Background(), dir, st, "", nil)
	if err != nil {
		t.Fatalf("SyncDir: %v", err)
	}
	if added != 0 || updated != 1 || deleted != 0 {
		t.Fatalf("after touch = (%d,%d,%d), want (0,1,0)", added, updated, deleted)
	}

	// Removed file: pruned.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	added, updated, deleted, err = SyncDir(context.Background(), dir, st, "", nil)
	if err != nil {
		t.Fatalf("SyncDir: %v", err)
	}
	if added != 0 || updated != 0 || deleted != 1 {
		t.Fatalf("after delete = (%d,%d,%d), want (0,0,1)", added, updated, deleted)
	}

	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 0 {
		t.Fatalf("AllTracks after prune = %d tracks, want 0", len(tracks))
	}
}

func TestSyncDirProgress(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(t.TempDir(), "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	const n = 4
	for i := 0; i < n; i++ {
		name := filepath.Join(dir, string(rune('a'+i))+".mp3")
		if err := os.WriteFile(name, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var calls []int
	added, _, _, err := SyncDir(context.Background(), dir, st, "", func(done, total int) {
		if total != n {
			t.Errorf("progress total = %d, want %d", total, n)
		}
		calls = append(calls, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	if added != n {
		t.Fatalf("added = %d, want %d", added, n)
	}
	if len(calls) != n || calls[len(calls)-1] != n {
		t.Fatalf("progress calls = %v, want %d calls ending at %d", calls, n, n)
	}
}

func TestSyncDirCancelledBeforeStart(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(t.TempDir(), "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	for i := 0; i < 3; i++ {
		name := filepath.Join(dir, string(rune('a'+i))+".mp3")
		if err := os.WriteFile(name, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	var added int
	go func() {
		added, _, _, _ = SyncDir(ctx, dir, st, "", nil)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled SyncDir did not return within 5s")
	}
	if added != 0 {
		t.Fatalf("cancelled SyncDir added %d tracks, want 0", added)
	}
}

func TestSyncDirWriteFailureIsReported(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.mp3"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := Open(filepath.Join(t.TempDir(), "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	added, updated, deleted, syncErr := SyncDir(context.Background(), dir, st, "", nil)
	if syncErr == nil {
		t.Fatal("expected an error from a closed database")
	}
	if added != 0 || updated != 0 || deleted != 0 {
		t.Fatalf("counts = (%d,%d,%d), want all zero", added, updated, deleted)
	}
}

func TestMigrationUpgradeFromV1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "music.db")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// Roll the database back to the v1 shape: drop v2/v3 objects and markers.
	if _, err := st.db.Exec(`
		DROP INDEX IF EXISTS idx_tracks_order;
		DROP INDEX IF EXISTS idx_playlist_tracks_pos;
		DELETE FROM schema_migrations WHERE version IN (2, 3, 4);
	`); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	upgraded, err := Open(path)
	if err != nil {
		t.Fatalf("upgrade open: %v", err)
	}
	t.Cleanup(func() { _ = upgraded.Close() })

	for _, idx := range []string{"idx_tracks_order", "idx_playlist_tracks_pos"} {
		var n int
		if err := upgraded.db.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?`, idx,
		).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("index %q missing after upgrade", idx)
		}
	}
}

func queryPlan(t *testing.T, st *Store, query string) string {
	t.Helper()
	rows, err := st.db.Query("EXPLAIN QUERY PLAN " + query)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	var out string
	for rows.Next() {
		var (
			id, parent, notUsed int
			detail              string
		)
		if err := rows.Scan(&id, &parent, &notUsed, &detail); err != nil {
			t.Fatal(err)
		}
		out += detail + "\n"
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAllTracksQueryUsesOrderIndex(t *testing.T) {
	st := openTestStore(t)
	plan := queryPlan(t, st, allTracksQuery)
	if !strings.Contains(plan, "idx_tracks_order") {
		t.Fatalf("plan does not use idx_tracks_order:\n%s", plan)
	}
	if strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("plan still sorts in a temporary B-tree:\n%s", plan)
	}
}

func TestPlaylistTracksQueryUsesPositionIndex(t *testing.T) {
	st := openTestStore(t)
	plan := queryPlan(t, st, `
		SELECT track_id FROM playlist_tracks
		WHERE playlist_id = 'x'
		ORDER BY position
	`)
	if !strings.Contains(plan, "idx_playlist_tracks_pos") {
		t.Fatalf("plan does not use idx_playlist_tracks_pos:\n%s", plan)
	}
	if strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("plan still sorts in a temporary B-tree:\n%s", plan)
	}
}

func TestAllTracksOrder(t *testing.T) {
	st := openTestStore(t)
	rows := []library.Track{
		{ID: "b", Path: "/b.mp3", Title: "B", Artist: "A", Album: "Same", TrackNumber: "2", Year: "2000"},
		{ID: "a", Path: "/a.mp3", Title: "A", Artist: "A", Album: "Same", TrackNumber: "1", Year: "2000"},
		{ID: "c", Path: "/c.mp3", Title: "C", Artist: "A", Album: "Earlier", TrackNumber: "1", Year: "1999"},
	}
	for _, row := range rows {
		if err := st.UpsertTrack(row, 1); err != nil {
			t.Fatal(err)
		}
	}

	got, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"c", "a", "b"}
	if len(got) != len(want) {
		t.Fatalf("got %d tracks, want %d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("order[%d] = %q, want %q", i, got[i].ID, id)
		}
	}
}

func TestAllTracksOrderMissingYearLast(t *testing.T) {
	st := openTestStore(t)
	rows := []library.Track{
		{ID: "no-year", Path: "/n.mp3", Title: "N", Artist: "A", Album: "Same", TrackNumber: "1", Year: ""},
		{ID: "t10", Path: "/10.mp3", Title: "Ten", Artist: "A", Album: "Same", TrackNumber: "10/12", Year: "2000"},
		{ID: "t2", Path: "/2.mp3", Title: "Two", Artist: "A", Album: "Same", TrackNumber: "2/12", Year: "2000"},
		{ID: "bare", Path: "/b.mp3", Title: "Bare", Artist: "A", Album: "Same", TrackNumber: "", Year: "2000"},
	}
	for _, row := range rows {
		if err := st.UpsertTrack(row, 1); err != nil {
			t.Fatal(err)
		}
	}
	got, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"t2", "t10", "bare", "no-year"}
	if len(got) != len(want) {
		t.Fatalf("got %d tracks, want %d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("order[%d] = %q, want %q", i, got[i].ID, id)
		}
	}
}

func TestSyncDirMissingRootKeepsTracks(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	track := library.Track{ID: "keep", Path: "/music/keep.mp3", Title: "Keep"}
	if err := st.UpsertTrack(track, 1); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, track.ID, 0); err != nil {
		t.Fatal(err)
	}

	missing := filepath.Join(t.TempDir(), "does-not-exist")
	added, updated, deleted, syncErr := SyncDir(context.Background(), missing, st, "", nil)
	if syncErr == nil {
		t.Fatal("expected an error for a missing music directory")
	}
	if added != 0 || updated != 0 || deleted != 0 {
		t.Fatalf("counts = (%d,%d,%d), want all zero", added, updated, deleted)
	}
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].ID != "keep" {
		t.Fatalf("tracks = %+v, want keep preserved", tracks)
	}
	if n, err := st.PlaylistTrackCount(pl.ID); err != nil || n != 1 {
		t.Fatalf("playlist count = %d, %v; want 1", n, err)
	}
}

func TestSyncDirRootIsFileKeepsTracks(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	track := library.Track{ID: "keep", Path: "/music/keep.mp3", Title: "Keep"}
	if err := st.UpsertTrack(track, 1); err != nil {
		t.Fatal(err)
	}

	filePath := filepath.Join(t.TempDir(), "not-a-dir.mp3")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, deleted, syncErr := SyncDir(context.Background(), filePath, st, "", nil)
	if syncErr == nil {
		t.Fatal("expected an error when the music root is a file")
	}
	if deleted != 0 {
		t.Fatalf("deleted = %d, want 0", deleted)
	}
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].ID != "keep" {
		t.Fatalf("tracks = %+v, want keep preserved", tracks)
	}
}

func TestAllTracksOrderMatchesInMemorySort(t *testing.T) {
	st := openTestStore(t)
	rows := []library.Track{
		{ID: "bare", Path: "/1.mp3", Title: "Bare", Artist: "A", Album: "Same", Year: "2003", TrackNumber: "3"},
		{ID: "iso", Path: "/2.mp3", Title: "ISO", Artist: "A", Album: "Same", Year: "2003-01-15", TrackNumber: "03"},
		{ID: "spaced", Path: "/3.mp3", Title: "Spaced", Artist: "A", Album: "Same", Year: " 2003 ", TrackNumber: " 4/10"},
		{ID: "unknown-year", Path: "/4.mp3", Title: "UnknownYear", Artist: "A", Album: "Same", Year: "unknown", TrackNumber: "1"},
		{ID: "empty-year", Path: "/5.mp3", Title: "EmptyYear", Artist: "A", Album: "Same", Year: "", TrackNumber: "2"},
		{ID: "bad-track", Path: "/6.mp3", Title: "BadTrack", Artist: "A", Album: "Same", Year: "2003", TrackNumber: "abc"},
		// Untagged track: empty album artist/artist/title must sort the same
		// in SQL (empty strings) and in memory.
		{ID: "untagged", Path: "/7.mp3"},
		// Non-ASCII upper-case artist: SQLite LOWER leaves it unchanged.
		{ID: "unicode-artist", Path: "/8.mp3", Title: "Éclair", Artist: "Élodie", Album: "Zed"},
	}
	for _, row := range rows {
		if err := st.UpsertTrack(row, 1); err != nil {
			t.Fatal(err)
		}
	}
	got, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	gotIDs := make([]string, len(got))
	for i, tr := range got {
		gotIDs[i] = tr.ID
	}

	mem := append([]library.Track(nil), rows...)
	library.SortByArtistAlbum(mem)
	wantIDs := make([]string, len(mem))
	for i, tr := range mem {
		wantIDs[i] = tr.ID
	}
	for i := range wantIDs {
		if gotIDs[i] != wantIDs[i] {
			t.Fatalf("SQL order = %v, in-memory order = %v", gotIDs, wantIDs)
		}
	}

	plan := queryPlan(t, st, allTracksQuery)
	if !strings.Contains(plan, "idx_tracks_order") || strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("query plan not on order index:\n%s", plan)
	}
}

// BenchmarkPruneMissing measures pruning a 1000-track library after deleting
// ten paths.
func BenchmarkPruneMissing(b *testing.B) {
	st, err := Open(filepath.Join(b.TempDir(), "music.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = st.Close() })
	paths := make([]string, 1000)
	for i := range paths {
		paths[i] = filepath.Join("/music", fmt.Sprintf("track-%d.mp3", i))
	}
	tx, err := st.db.Begin()
	if err != nil {
		b.Fatal(err)
	}
	for _, p := range paths {
		if _, err := tx.Exec(upsertTrackSQL, upsertTrackArgs(library.Track{ID: p, Path: p, Title: "t"}, 1)...); err != nil {
			b.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}
	existing := make(map[string]struct{}, len(paths))
	for _, p := range paths[10:] {
		existing[p] = struct{}{}
	}
	reinsert := func() {
		tx, err := st.db.Begin()
		if err != nil {
			b.Fatal(err)
		}
		for _, p := range paths[:10] {
			if _, err := tx.Exec(upsertTrackSQL, upsertTrackArgs(library.Track{ID: p, Path: p, Title: "t"}, 1)...); err != nil {
				b.Fatal(err)
			}
		}
		if err := tx.Commit(); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for range b.N {
		b.StopTimer()
		reinsert()
		b.StartTimer()
		if _, err := st.PruneMissing(existing); err != nil {
			b.Fatal(err)
		}
	}
}

func TestAllTracksAndPlaylistTracksExposeAddedAt(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	all, err := st.AllTracks()
	if err != nil || len(all) != 1 {
		t.Fatalf("AllTracks = %+v, %v", all, err)
	}
	var wantAdded int64
	if err := st.db.QueryRow(`SELECT added_at FROM tracks WHERE id = ?`, "t1").Scan(&wantAdded); err != nil {
		t.Fatal(err)
	}
	if all[0].AddedAt.IsZero() || all[0].AddedAt.Unix() != wantAdded {
		t.Fatalf("AddedAt = %v, want unix %d", all[0].AddedAt, wantAdded)
	}
	if err := st.AddTrackToPlaylist(FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	pl, err := st.GetPlaylistTracks(FavoritesPlaylistID)
	if err != nil || len(pl) != 1 {
		t.Fatalf("GetPlaylistTracks = %+v, %v", pl, err)
	}
	if pl[0].AddedAt.IsZero() || pl[0].AddedAt.Unix() != wantAdded {
		t.Fatalf("playlist AddedAt = %v, want unix %d", pl[0].AddedAt, wantAdded)
	}
}

func TestTracksExposeAudioProperties(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tr := library.Track{ID: "t1", Path: "/m/1.flac", Title: "One", SampleRate: 44100, Channels: 2, BitsPerSample: 16}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("t1"); err != nil {
		t.Fatal(err)
	}
	check := func(label string, got library.Track) {
		t.Helper()
		if got.SampleRate != 44100 || got.Channels != 2 || got.BitsPerSample != 16 {
			t.Fatalf("%s audio properties = (%d,%d,%d)", label, got.SampleRate, got.Channels, got.BitsPerSample)
		}
	}
	all, err := st.AllTracks()
	if err != nil || len(all) != 1 {
		t.Fatalf("AllTracks = %+v, %v", all, err)
	}
	check("AllTracks", all[0])
	pl, err := st.GetPlaylistTracks(FavoritesPlaylistID)
	if err != nil || len(pl) != 1 {
		t.Fatalf("GetPlaylistTracks = %+v, %v", pl, err)
	}
	check("GetPlaylistTracks", pl[0])
	recent, err := st.RecentTracks(0)
	if err != nil || len(recent) != 1 {
		t.Fatalf("RecentTracks = %+v, %v", recent, err)
	}
	check("RecentTracks", recent[0])
	top, err := st.TopPlayedTracks(0)
	if err != nil || len(top) != 1 {
		t.Fatalf("TopPlayedTracks = %+v, %v", top, err)
	}
	check("TopPlayedTracks", top[0].Track)
}

func TestMigrationUpgradeFromV7AddsAudioColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "music.db")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "old", Path: "/m/old.mp3", Title: "Old"}, 1); err != nil {
		t.Fatal(err)
	}
	// Roll back to the v7 shape: drop new columns is not supported in SQLite,
	// so rebuild a v7 tracks table and re-mark migrations 8 and 9 as pending.
	if _, err := st.db.Exec(`
		CREATE TABLE tracks_v7 AS
			SELECT id, path, title, artist, album_artist, album, year, track_number,
			       genre, comment, duration_ms, cover_path, format, provider_id,
			       mtime, added_at FROM tracks;
		DROP TABLE tracks;
		ALTER TABLE tracks_v7 RENAME TO tracks;
		DELETE FROM schema_migrations WHERE version IN (8, 9, 11, 12, 13);
	`); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	up, err := Open(path)
	if err != nil {
		t.Fatalf("upgrade open: %v", err)
	}
	t.Cleanup(func() { _ = up.Close() })
	all, err := up.AllTracks()
	if err != nil || len(all) != 1 || all[0].ID != "old" {
		t.Fatalf("AllTracks after upgrade = %+v, %v", all, err)
	}
	if all[0].SampleRate != 0 || all[0].Channels != 0 || all[0].BitsPerSample != 0 || all[0].Size != 0 || all[0].Rating != 0 || all[0].ReplayGainDB != 0 || all[0].ReplayAlbumGainDB != 0 {
		t.Fatalf("legacy row audio properties = (%d,%d,%d,%d), want zeros", all[0].SampleRate, all[0].Channels, all[0].BitsPerSample, all[0].Size)
	}
}

func TestTracksExposeFileSize(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tr := library.Track{ID: "t1", Path: "/m/1.flac", Title: "One", Size: 12345}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("t1"); err != nil {
		t.Fatal(err)
	}
	check := func(label string, got library.Track) {
		t.Helper()
		if got.Size != 12345 {
			t.Fatalf("%s Size = %d, want 12345", label, got.Size)
		}
	}
	all, err := st.AllTracks()
	if err != nil || len(all) != 1 {
		t.Fatalf("AllTracks = %+v, %v", all, err)
	}
	check("AllTracks", all[0])
	pl, err := st.GetPlaylistTracks(FavoritesPlaylistID)
	if err != nil || len(pl) != 1 {
		t.Fatalf("GetPlaylistTracks = %+v, %v", pl, err)
	}
	check("GetPlaylistTracks", pl[0])
	recent, err := st.RecentTracks(0)
	if err != nil || len(recent) != 1 {
		t.Fatalf("RecentTracks = %+v, %v", recent, err)
	}
	check("RecentTracks", recent[0])
	top, err := st.TopPlayedTracks(0)
	if err != nil || len(top) != 1 {
		t.Fatalf("TopPlayedTracks = %+v, %v", top, err)
	}
	check("TopPlayedTracks", top[0].Track)
}

func TestPreviewSyncDirCountsWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "gone.mp3")
	st, err := Open(filepath.Join(t.TempDir(), "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.db.Exec(`INSERT INTO tracks (id, path, title, mtime) VALUES (?, ?, ?, ?)`, "changed", path, "Song", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.Exec(`INSERT INTO tracks (id, path, title, mtime) VALUES (?, ?, ?, ?)`, "gone", gone, "Gone", 1); err != nil {
		t.Fatal(err)
	}
	added, updated, removed, err := PreviewSyncDir(context.Background(), dir, st)
	if err != nil {
		t.Fatalf("PreviewSyncDir: %v", err)
	}
	if added != 0 || updated != 1 || removed != 1 {
		t.Fatalf("preview = (%d,%d,%d), want (0,1,1)", added, updated, removed)
	}
	if tracks, _ := st.AllTracks(); len(tracks) != 2 {
		t.Fatalf("preview changed database: %d tracks", len(tracks))
	}
	extra := filepath.Join(dir, "extra.mp3")
	if err := os.WriteFile(extra, []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	added, updated, removed, err = PreviewSyncDir(context.Background(), dir, st)
	if err != nil || added != 1 || updated != 1 || removed != 1 {
		t.Fatalf("after add = (%d,%d,%d) err=%v, want (1,1,1)", added, updated, removed, err)
	}
	if _, _, _, err := PreviewSyncDir(context.Background(), filepath.Join(dir, "nope"), st); err == nil {
		t.Fatal("missing root directory should fail")
	}
}

func TestTracksExposeReplayGainAndUpdateOnRescan(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tr := library.Track{ID: "rg1", Path: "/m/rg.flac", Title: "Gain", ReplayGainDB: -6.5, ReplayAlbumGainDB: -5}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(FavoritesPlaylistID, "rg1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("rg1"); err != nil {
		t.Fatal(err)
	}
	check := func(label string, got library.Track) {
		t.Helper()
		if got.ReplayGainDB != -6.5 || got.ReplayAlbumGainDB != -5 {
			t.Fatalf("%s gains = %v/%v, want -6.5/-5", label, got.ReplayGainDB, got.ReplayAlbumGainDB)
		}
	}
	all, err := st.AllTracks()
	if err != nil || len(all) != 1 {
		t.Fatalf("AllTracks = %+v, %v", all, err)
	}
	check("AllTracks", all[0])
	pl, err := st.GetPlaylistTracks(FavoritesPlaylistID)
	if err != nil || len(pl) != 1 {
		t.Fatalf("GetPlaylistTracks = %+v, %v", pl, err)
	}
	check("GetPlaylistTracks", pl[0])
	recent, err := st.RecentTracks(0)
	if err != nil || len(recent) != 1 {
		t.Fatalf("RecentTracks = %+v, %v", recent, err)
	}
	check("RecentTracks", recent[0])
	top, err := st.TopPlayedTracks(0)
	if err != nil || len(top) != 1 {
		t.Fatalf("TopPlayedTracks = %+v, %v", top, err)
	}
	check("TopPlayedTracks", top[0].Track)

	// Rescanning with changed tags updates the stored gains.
	tr.ReplayGainDB = 1.25
	tr.ReplayAlbumGainDB = 0
	if err := st.UpsertTrack(tr, 2); err != nil {
		t.Fatal(err)
	}
	all, err = st.AllTracks()
	if err != nil || len(all) != 1 {
		t.Fatalf("AllTracks after rescan = %+v, %v", all, err)
	}
	if all[0].ReplayGainDB != 1.25 || all[0].ReplayAlbumGainDB != 0 {
		t.Fatalf("rescan gains = %v/%v, want 1.25/0", all[0].ReplayGainDB, all[0].ReplayAlbumGainDB)
	}
}
