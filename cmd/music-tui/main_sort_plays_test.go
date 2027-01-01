package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedPlayCountSortStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/plays.db")
	if err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "id-a", Title: "Alpha", Artist: "A", Album: "One", FileFormat: "FLAC", Path: "/m/a.flac", Duration: 60000},
		{ID: "id-b", Title: "Bravo", Artist: "B", Album: "Two", FileFormat: "MP3", Path: "/m/b.mp3", Duration: 60000},
		{ID: "id-c", Title: "Charlie", Artist: "C", Album: "Three", FileFormat: "MP3", Path: "/m/c.mp3", Duration: 60000},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	for i := 0; i < 4; i++ {
		if err := st.RecordPlayAt("id-b", now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("id-a", now); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestParseArgsSortByPlays(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--list-tracks", "--sort-by", "plays"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.sortBy != "plays" {
		t.Fatalf("cli=%+v stderr=%q", cli, errOut.String())
	}
	if !strings.Contains(errOut.String(), "") && errOut.Len() != 0 {
		t.Fatalf("stderr=%q", errOut.String())
	}
}

func TestListTracksSortByPlays(t *testing.T) {
	st := seedPlayCountSortStore(t)
	defer func() { _ = st.Close() }()
	oldDesc, oldBy := sortDesc, sortByField
	defer func() { sortDesc, sortByField = oldDesc, oldBy }()
	sortDesc, sortByField = false, "plays"
	primePlayCounts(st)

	var out, errOut bytes.Buffer
	if code := runListTracks(st, "", false, false, "", "plays", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	got := out.String()
	// b (4 plays), a (1), c (never played).
	iB, iA, iC := strings.Index(got, "Bravo"), strings.Index(got, "Alpha"), strings.Index(got, "Charlie")
	if iB < 0 || iA < 0 || iC < 0 || iB >= iA || iA >= iC {
		t.Fatalf("stdout order wrong: %q", got)
	}

	sortDesc = true
	primePlayCounts(st)
	out.Reset()
	if code := runListTracks(st, "", false, false, "", "plays", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("desc code=%d stderr=%q", code, errOut.String())
	}
	got = out.String()
	iB, iA, iC = strings.Index(got, "Bravo"), strings.Index(got, "Alpha"), strings.Index(got, "Charlie")
	// Desc: a (1) before b (4); unplayed c stays last.
	if iA >= iB || iB >= iC {
		t.Fatalf("desc stdout order wrong: %q", got)
	}
}

func TestSortPlaylistByPlays(t *testing.T) {
	st := seedPlayCountSortStore(t)
	defer func() { _ = st.Close() }()
	oldDesc, oldBy := sortDesc, sortByField
	defer func() { sortDesc, sortByField = oldDesc, oldBy }()
	sortDesc, sortByField = false, "plays"
	primePlayCounts(st)

	if _, _, err := st.CreatePlaylistFromTrackIDs("Road", []string{"id-c", "id-a", "id-b"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runSortPlaylist(st, "Road", "plays", false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Sorted 3 tracks in Road by plays") {
		t.Fatalf("stdout=%q", out.String())
	}
	pls, _ := st.GetPlaylists()
	var id string
	for _, p := range pls {
		if p.Name == "Road" {
			id = p.ID
		}
	}
	tracks, _ := st.GetPlaylistTracks(id)
	var got []string
	for _, tr := range tracks {
		got = append(got, tr.ID)
	}
	if strings.Join(got, ",") != "id-b,id-a,id-c" {
		t.Fatalf("playlist order = %v", got)
	}
}
