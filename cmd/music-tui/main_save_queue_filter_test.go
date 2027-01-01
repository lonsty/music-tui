package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsSaveQueuePlaylistModifiers(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--save-queue-playlist", "Picked", "--query", "a c", "--sort-by", "title", "--sort-desc", "--limit", "2", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.saveQueuePlaylist != "Picked" || cli.exportQuery != "a c" || cli.sortBy != "title" || !cli.sortDesc || cli.historyLimit != 2 || !cli.dryRun {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--save-queue-playlist", "Picked", "--query", " "},
		{"--save-queue-playlist", "Picked", "--sort-by", "bogus"},
		{"--save-queue-playlist", "Picked", "--limit", "-1"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSaveQueuePlaylistFilteredSortedLimited(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["c","a","b"]`); err != nil {
		t.Fatal(err)
	}
	// Filter: exclude Beta, keeping Gamma (c) and Alpha (a) in queue order.
	var out, errOut bytes.Buffer
	if code := runSaveQueuePlaylist(st, "Picked", "-beta", "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Saved 2 tracks to Picked\n" {
		t.Fatalf("stdout=%q", out.String())
	}
	pl, err := st.GetPlaylistByName("Picked")
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 || tracks[0].ID != "c" || tracks[1].ID != "a" {
		t.Fatalf("tracks = %+v", tracks)
	}

	// Sort by title ascending, limit 1.
	out.Reset()
	if code := runSaveQueuePlaylist(st, "FirstTitle", "", "title", 1, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Saved 1 tracks to FirstTitle\n" {
		t.Fatalf("stdout=%q", out.String())
	}
	pl, _ = st.GetPlaylistByName("FirstTitle")
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 1 || tracks[0].ID != "a" {
		t.Fatalf("first title tracks = %+v", tracks)
	}

	// dry-run previews the processed count without creating anything.
	out.Reset()
	if code := runSaveQueuePlaylist(st, "Preview", "", "title", 2, true, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would save 2 tracks to Preview\n" {
		t.Fatalf("dry-run stdout=%q", out.String())
	}
	if _, err := st.GetPlaylistByName("Preview"); err == nil {
		t.Fatal("dry-run created a playlist")
	}

	// Empty filter result still creates an empty playlist.
	out.Reset()
	if code := runSaveQueuePlaylist(st, "Nothing", "zzzz", "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Saved 0 tracks to Nothing\n" {
		t.Fatalf("stdout=%q", out.String())
	}
	pl, _ = st.GetPlaylistByName("Nothing")
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 0 {
		t.Fatalf("filtered-out playlist has %d tracks", len(tracks))
	}
}

func TestRunSaveQueuePlaylistSortDescAndPlays(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","c"]`); err != nil {
		t.Fatal(err)
	}
	// Give b more plays than c; a none.
	now := playNowForTest()
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("b", now); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("c", now); err != nil {
		t.Fatal(err)
	}
	oldDesc, oldBy := sortDesc, sortByField
	defer func() { sortDesc, sortByField = oldDesc, oldBy }()
	sortDesc, sortByField = false, "plays"
	primePlayCounts(st)
	var out, errOut bytes.Buffer
	if code := runSaveQueuePlaylist(st, "Top", "", "plays", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	pl, _ := st.GetPlaylistByName("Top")
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	var got []string
	for _, tr := range tracks {
		got = append(got, tr.ID)
	}
	if strings.Join(got, ",") != "b,c,a" {
		t.Fatalf("plays order = %v, want b,c,a", got)
	}

	sortDesc, sortByField = true, "title"
	primePlayCounts(st)
	out.Reset()
	if code := runSaveQueuePlaylist(st, "Rev", "", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	pl, _ = st.GetPlaylistByName("Rev")
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	got = got[:0]
	for _, tr := range tracks {
		got = append(got, tr.ID)
	}
	// Titles: Alpha(a), Beta(b), Gamma(c) -> desc: c,b,a.
	if strings.Join(got, ",") != "c,b,a" {
		t.Fatalf("desc title order = %v, want c,b,a", got)
	}
}

func playNowForTest() (t time.Time) { return time.Unix(1700000000, 0) }
