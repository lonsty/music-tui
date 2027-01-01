package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsDryRunExtendedModes(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--sort-playlist", "Road", "--sort-by", "title", "--dry-run"},
		{"--shuffle-playlist", "Road", "--dry-run"},
		{"--reverse-playlist", "Road", "--dry-run"},
		{"--copy-playlist", "Road", "--dry-run"},
		{"--copy-playlist", "Road", "--copy-to", "Backup", "--dry-run"},
		{"--merge-playlist", "A", "--into-playlist", "B", "--dry-run"},
		{"--rename-playlist", "Road", "--rename-to", "Highway", "--dry-run"},
		{"--dedupe-playlist", "Road", "--dry-run"},
		{"--dedupe-all-playlists", "--dry-run"},
		{"--queue-playlist", "Road", "--dry-run"},
		{"--queue-playlist-next", "Road", "--dry-run"},
		{"--queue-move", "/m/a.mp3", "--to-index", "0", "--dry-run"},
		{"--queue-reverse", "--dry-run"},
		{"--sort-queue", "--sort-by", "title", "--dry-run"},
		{"--playlist-add-search", "Road", "--query", "x", "--dry-run"},
		{"--playlist-remove-search", "Road", "--query", "x", "--dry-run"},
		{"--move-playlist", "Road", "--to-position", "1", "--dry-run"},
		{"--dedupe-queue", "--dry-run"},
		{"--remove-history", "/m/a.mp3", "--dry-run"},
		{"--remove-stats", "/m/a.mp3", "--dry-run"},
		{"--move-playlist-track", "Road", "--track", "/m/a.mp3", "--to-position", "1", "--dry-run"},
		{"--queue-next", "/m/a.mp3", "--dry-run"},
		{"--import-queue-next", "/tmp/q.m3u", "--dry-run"},
		{"--create-playlist", "Road", "--dry-run"},
		{"--import-playlist", "/tmp/q.m3u", "--dry-run"},
		{"--import-all-playlists", "/tmp/dir", "--dry-run"},
		{"--save-queue-playlist", "Saved", "--dry-run"},
		{"--set-setting", "volume=0.5", "--dry-run"},
		{"--lyrics-offset", "/m/a.mp3", "--offset-ms", "1500", "--dry-run"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.dryRun {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--queue-tracks", "--dry-run"},
		{"--queue-json", "--dry-run"},
		{"--search", "x", "--dry-run"},
		{"--list-settings", "--dry-run"},
		{"--get-setting", "volume", "--dry-run"},
		{"--stats-json", "--dry-run"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDryRunExtendedPreviewsDoNotWrite(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	// Road: a, b, c
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Duplicate group: add a second "Alpha" track to a new playlist.
	if err := st.UpsertTrack(library.Track{ID: "a2", Path: "/m/a2.mp3", Title: "Alpha", Artist: "X", FileFormat: "FLAC"}, 9); err != nil {
		t.Fatal(err)
	}
	dup, err := st.CreatePlaylist("Dup")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "a2"} {
		if err := st.AddTrackToPlaylist(dup.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	run := func(name string, fn func() int, want string) {
		t.Helper()
		out.Reset()
		errOut.Reset()
		if code := fn(); code != 0 || out.String() != want {
			t.Fatalf("%s: code=%d out=%q err=%q want %q", name, code, out.String(), errOut.String(), want)
		}
	}
	run("sort-playlist", func() int { return runSortPlaylist(st, "Road", "title", true, &out, &errOut) }, "Would sort 3 tracks in Road by title\n")
	run("shuffle-playlist", func() int { return runShufflePlaylist(st, "Road", true, &out, &errOut) }, "Would shuffle 3 tracks in Road\n")
	run("copy-playlist", func() int { return runCopyPlaylist(st, "Road", "", true, &out, &errOut) }, "Would copy Road to Road (copy)\n")
	run("copy-playlist-again", func() int { return runCopyPlaylist(st, "Road", "", true, &out, &errOut) }, "Would copy Road to Road (copy)\n")
	run("copy-favorites-absent", func() int { return runCopyPlaylist(st, "favorites", "", true, &out, &errOut) }, "Would copy favorites to favorites (copy)\n")
	run("merge-existing", func() int { return runMergePlaylist(st, "Road", "Dup", "", "", 0, true, &out, &errOut) }, "Would merge 2 tracks into Dup\n")
	run("merge-new", func() int { return runMergePlaylist(st, "Road", "Brand New", "", "", 0, true, &out, &errOut) }, "Would merge 3 tracks into Brand New\n")
	run("merge-favorites", func() int { return runMergePlaylist(st, "Road", "favorites", "", "", 0, true, &out, &errOut) }, "Would merge 3 tracks into favorites\n")
	run("rename", func() int { return runRenamePlaylist(st, "Road", "Highway", true, &out, &errOut) }, "Would rename Road to Highway\n")
	run("dedupe", func() int { return runDedupePlaylist(st, "Dup", true, &out, &errOut) }, "Would deduplicate Dup: remove 1 tracks\n")
	run("dedupe-all", func() int { return runDedupeAllPlaylists(st, true, &out, &errOut) },
		"Would deduplicate Road: remove 0 tracks\nWould deduplicate Dup: remove 1 tracks\nWould deduplicate 2 playlists: remove 1 tracks\n")
	run("queue-playlist", func() int { return runQueueFromPlaylist(st, "Road", false, "", "", 0, true, &out, &errOut) }, "Would queue 1 tracks from Road\n")
	run("queue-playlist-next", func() int { return runQueueFromPlaylist(st, "Road", true, "", "", 0, true, &out, &errOut) }, "Would queue 1 tracks from Road\n")
	run("queue-move", func() int { return runQueueMove(st, "/m/a.mp3", 1, true, &out, &errOut) }, "Would move Alpha to position 2\n")
	run("queue-reverse", func() int { return runQueueReverse(st, true, &out, &errOut) }, "Would reverse 2 queued tracks\n")
	run("sort-queue", func() int { return runSortQueue(st, "title", true, &out, &errOut) }, "Would sort 2 queued tracks\n")
	run("add-search", func() int { return runPlaylistSearchMutation(st, "Road", "s:X", "", 0, true, true, &out, &errOut) }, "Would add 1 tracks to Road\n")
	run("remove-search", func() int { return runPlaylistSearchMutation(st, "Dup", "t:alpha", "", 0, false, true, &out, &errOut) }, "Would remove 2 tracks from Dup\n")

	// Nothing changed: playlists, orders and queue intact.
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(pls))
	for _, p := range pls {
		names = append(names, p.Name)
	}
	if strings.Join(names, ",") != "Road,Dup" {
		t.Fatalf("playlists after dry runs = %v, want [Road Dup]", names)
	}
	for _, id := range []string{"a", "b", "c"} {
		ok, err := st.IsTrackInPlaylist(road.ID, id)
		if err != nil || !ok {
			t.Fatalf("road lost track %s: ok=%v err=%v", id, ok, err)
		}
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != `["a","b"]` {
		t.Fatalf("queue changed by dry runs: %s", raw)
	}
	if n, _ := st.PlaylistTrackCount(dup.ID); n != 2 {
		t.Fatalf("dup count changed by dry runs: %d", n)
	}

	// Validation errors still fail with exit code 1 in dry-run.
	out.Reset()
	errOut.Reset()
	if code := runSortPlaylist(st, "Missing", "title", true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("sort missing playlist code=%d stderr=%q", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runQueueMove(st, "/m/unknown.mp3", 0, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("move unknown track code=%d stderr=%q", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runRenamePlaylist(st, "Road", "favorites", true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("rename to favorites code=%d stderr=%q", code, errOut.String())
	}
}

func TestRenamePlaylistValidatesTargetName(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if _, err := st.CreatePlaylist("Highway"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Conflict is rejected both for real and dry-run, with no preview printed.
	for _, dry := range []bool{true, false} {
		out.Reset()
		errOut.Reset()
		if code := runRenamePlaylist(st, "Road", " Highway ", dry, &out, &errOut); code != 1 || errOut.Len() == 0 || out.Len() != 0 {
			t.Fatalf("dry=%v conflict: code=%d out=%q err=%q", dry, code, out.String(), errOut.String())
		}
	}
	road, _ := st.GetPlaylistByName("Road")
	if road.ID == "" {
		t.Fatal("Road vanished after rejected renames")
	}
	// Names are trimmed in both the preview and the real rename.
	out.Reset()
	if code := runRenamePlaylist(st, "Road", "  Road Trip  ", true, &out, &errOut); code != 0 || out.String() != "Would rename Road to Road Trip\n" {
		t.Fatalf("dry rename: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := st.GetPlaylistByName("Road"); err != nil {
		t.Fatalf("dry rename changed playlist: %v", err)
	}
	out.Reset()
	if code := runRenamePlaylist(st, "Road", "  Road Trip  ", false, &out, &errOut); code != 0 || out.String() != "Renamed Road to Road Trip\n" {
		t.Fatalf("real rename: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := st.GetPlaylistByName("Road Trip"); err != nil {
		t.Fatalf("trimmed name missing: %v", err)
	}
	// Self rename is allowed.
	out.Reset()
	if code := runRenamePlaylist(st, "Road Trip", "Road Trip", false, &out, &errOut); code != 0 || out.String() != "Renamed Road Trip to Road Trip\n" {
		t.Fatalf("self rename: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}

func TestSaveQueuePlaylistUniqueAndReserved(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := saveQueueIDs(st, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("Saved"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runSaveQueuePlaylist(st, "Saved", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Saved 2 tracks to Saved (2)\n" {
		t.Fatalf("duplicate save code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runSaveQueuePlaylist(st, "favorites", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Saved 2 tracks to favorites (2)\n" {
		t.Fatalf("reserved save code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// Importing under the reserved name also lands in the (2) family.
	dir := t.TempDir()
	m3u := filepath.Join(dir, "favorites.m3u")
	if err := os.WriteFile(m3u, []byte("/m/a.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportPlaylist(st, m3u, "", false, &out, &errOut); code != 0 || out.String() != "Imported 1 tracks into favorites (3)\n" {
		t.Fatalf("reserved import code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}
