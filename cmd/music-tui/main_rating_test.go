package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedRatingCLIStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/rating.db")
	if err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "id-a", Title: "Alpha", Artist: "A", Album: "One", FileFormat: "FLAC", Path: "/m/a.flac"},
		{ID: "id-b", Title: "Bravo", Artist: "B", Album: "Two", FileFormat: "MP3", Path: "/m/b.mp3"},
		{ID: "id-c", Title: "Charlie", Artist: "C", Album: "Three", FileFormat: "MP3", Path: "/m/c.mp3"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "id-a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "id-b", 1); err != nil {
		t.Fatal(err)
	}
	return st
}

func ratingsByID(t *testing.T, st *store.Store) map[string]int {
	t.Helper()
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]int, len(tracks))
	for i := range tracks {
		out[tracks[i].ID] = tracks[i].Rating
	}
	return out
}

func TestParseArgsRating(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--rate", "/m/a.mp3", "--stars", "4"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.ratingPaths) != 1 || cli.ratingStars != 4 || !cli.ratingStarsSet {
		t.Fatalf("rate cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--rate-search", "a", "--stars", "2", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.ratingSearch) != 1 || !cli.dryRun {
		t.Fatalf("rate-search cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--rate-playlist", "Road", "--stars", "0"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.ratingPlaylist != "Road" {
		t.Fatalf("rate-playlist cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--clear-ratings", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.clearRatings || !cli.dryRun {
		t.Fatalf("clear-ratings cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--rate <path>", "--rate-search <query>", "--rate-playlist <name>", "--stars <0-5>", "--clear-ratings"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--rate", "/m/a.mp3"},
		{"--rate", "/m/a.mp3", "--stars", "6"},
		{"--rate", "/m/a.mp3", "--stars", "-1"},
		{"--rate", "/m/a.mp3", "--stars", "2", "--stats"},
		{"--stars", "3"},
		{"--rate-search", " ", "--stars", "2"},
		{"--rate-search", "--stars", "2"},
		{"--rate-playlist", "Road", "--stars", "2", "--clear-ratings"},
		{"--clear-ratings", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunRatingCommands(t *testing.T) {
	st := seedRatingCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runRateTracks(st, []string{"/m/a.flac"}, 4, false, &out, &errOut); code != 0 || out.String() != "Rated 1 tracks\n" {
		t.Fatalf("rate path: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runRateTracks(st, []string{"/m/a.flac"}, 4, false, &out, &errOut); code != 0 || out.String() != "Rated 0 tracks\n" {
		t.Fatalf("repeat rate: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runRateTracks(st, []string{"/m/a.flac"}, 5, true, &out, &errOut); code != 0 || out.String() != "Would rate 1 tracks\n" {
		t.Fatalf("dry rate: code=%d out=%q", code, out.String())
	}
	if got := ratingsByID(t, st)["id-a"]; got != 4 {
		t.Fatalf("dry run changed rating to %d", got)
	}
	// Playlist bulk.
	out.Reset()
	if code := runRatePlaylist(st, "Road", 5, false, &out, &errOut); code != 0 || out.String() != "Rated 2 tracks\n" {
		t.Fatalf("rate playlist: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := ratingsByID(t, st); got["id-a"] != 5 || got["id-b"] != 5 || got["id-c"] != 0 {
		t.Fatalf("ratings after playlist = %v", got)
	}
	out.Reset()
	if code := runRatePlaylist(st, "Missing", 1, false, &out, &errOut); code != 1 {
		t.Fatalf("missing playlist code = %d", code)
	}
	// Search union.
	out.Reset()
	if code := runRateSearch(st, []string{"s:b", "s:c"}, 2, false, &out, &errOut); code != 0 || out.String() != "Rated 2 tracks\n" {
		t.Fatalf("rate search: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := ratingsByID(t, st); got["id-b"] != 2 || got["id-c"] != 2 || got["id-a"] != 5 {
		t.Fatalf("ratings after search = %v", got)
	}
	// Clear with dry run then real.
	out.Reset()
	if code := runClearRatings(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 3 ratings\n" {
		t.Fatalf("dry clear: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runClearRatings(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 3 ratings\n" {
		t.Fatalf("clear: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runClearRatings(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 0 ratings\n" {
		t.Fatalf("repeat clear: code=%d out=%q", code, out.String())
	}
}

func TestTrackInfoRatingFields(t *testing.T) {
	st := seedRatingCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runTrackInfo(st, "/m/a.flac", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Rating: 0/5\n") {
		t.Fatalf("unrated text missing Rating: 0/5:\n%s", out.String())
	}
	if _, err := st.SetTrackRating("id-a", 4); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runTrackInfo(st, "/m/a.flac", &out, &errOut); code != 0 || !strings.Contains(out.String(), "Rating: 4/5\n") {
		t.Fatalf("rated text missing Rating: 4/5:\n%s", out.String())
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/a.flac", &out, &errOut); code != 0 {
		t.Fatalf("json code=%d err=%q", code, errOut.String())
	}
	var got trackInfoJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.Rating != 4 {
		t.Fatalf("json rating = %d, want 4", got.Rating)
	}
	out.Reset()
	_ = runTrackInfoJSON(st, "/m/b.mp3", &out, &errOut)
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Rating != 0 {
		t.Fatalf("unrated json rating = %d err=%v", got.Rating, err)
	}
}

func TestSortByRatingCLI(t *testing.T) {
	st := seedRatingCLIStore(t)
	if _, err := st.SetTrackRating("id-a", 4); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTrackRating("id-c", 2); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runSortPlaylist(st, "Road", "rating", false, &out, &errOut); code != 0 || out.String() != "Sorted 2 tracks in Road by rating\n" {
		t.Fatalf("sort playlist: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	pl, _ := st.GetPlaylistByName("Road")
	pt, _ := st.GetPlaylistTracks(pl.ID)
	if len(pt) != 2 || pt[0].ID != "id-a" || pt[1].ID != "id-b" {
		t.Fatalf("playlist order = %+v", pt)
	}
	out.Reset()
	if code := runListTracks(st, "", false, false, "", "rating", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("list tracks: code=%d err=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 3 || !strings.Contains(lines[0], "Alpha") || !strings.Contains(lines[1], "Charlie") || !strings.Contains(lines[2], "Bravo") {
		t.Fatalf("list order:\n%s", out.String())
	}
	out.Reset()
	if code := runListTracks(st, "", false, false, "", "rating", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("list tracks again: code=%d", code)
	}
	// --sort-desc through the shared direction seam: rated ascending, unrated last.
	sortDesc = true
	defer func() { sortDesc = false }()
	out.Reset()
	if code := runListTracks(st, "", false, false, "", "rating", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("desc list: code=%d", code)
	}
	lines = strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 3 || !strings.Contains(lines[0], "Charlie") || !strings.Contains(lines[1], "Alpha") || !strings.Contains(lines[2], "Bravo") {
		t.Fatalf("desc list order:\n%s", out.String())
	}
	if !validSortByField("rating") {
		t.Fatal("validSortByField(rating) = false")
	}
}
