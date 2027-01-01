package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestHistorySortByRatingCLI(t *testing.T) {
	st := seedRatingCLIStore(t)
	now := time.Now()
	if err := st.RecordPlayAt("id-a", now.Add(-3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("id-b", now.Add(-2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("id-c", now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTrackRating("id-a", 4); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTrackRating("id-b", 2); err != nil {
		t.Fatal(err)
	}
	// Default history order is newest first: c, b, a.
	var out, errOut bytes.Buffer
	if code := runHistory(st, "", "", "rating", 0, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("history rating: code=%d err=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 4 || !strings.Contains(lines[0], "Alpha") || !strings.Contains(lines[1], "Bravo") || !strings.Contains(lines[2], "Charlie") {
		t.Fatalf("history rating order:\n%s", out.String())
	}
	sortDesc = true
	defer func() { sortDesc = false }()
	out.Reset()
	if code := runHistory(st, "", "", "rating", 0, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("history rating desc: code=%d", code)
	}
	lines = strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 4 || !strings.Contains(lines[0], "Bravo") || !strings.Contains(lines[1], "Alpha") || !strings.Contains(lines[2], "Charlie") {
		t.Fatalf("history rating desc order (unrated must stay last):\n%s", out.String())
	}
	out.Reset()
	if code := runHistoryJSON(st, "", "rating", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("history json: code=%d", code)
	}
	var entries []historyJSONEntry
	if err := json.Unmarshal(out.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || entries[0].ID != "id-b" || entries[1].ID != "id-a" || entries[2].ID != "id-c" {
		t.Fatalf("history json desc order = %+v", entries)
	}
	if entries[0].Rating != 2 || entries[1].Rating != 4 || entries[2].Rating != 0 {
		t.Fatalf("history json ratings = %+v", entries)
	}
}

func TestTopPlayedSortByRatingCLI(t *testing.T) {
	st := seedRatingCLIStore(t)
	now := time.Now()
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("id-c", now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := st.RecordPlayAt("id-b", now.Add(time.Duration(10+i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("id-a", now.Add(20*time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTrackRating("id-a", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTrackRating("id-b", 5); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runTopPlayed(st, "", "", "rating", 0, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("top played rating: code=%d err=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 4 || !strings.Contains(lines[0], "Bravo") || !strings.Contains(lines[1], "Alpha") || !strings.Contains(lines[2], "Charlie") {
		t.Fatalf("top played rating order:\n%s", out.String())
	}
	sortDesc = true
	defer func() { sortDesc = false }()
	out.Reset()
	if code := runTopPlayedJSON(st, "", "rating", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("top played json desc: code=%d", code)
	}
	var entries []topPlayedJSONEntry
	if err := json.Unmarshal(out.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || entries[0].ID != "id-a" || entries[1].ID != "id-b" || entries[2].ID != "id-c" {
		t.Fatalf("top played json desc order = %+v", entries)
	}
	if !validHistorySortField("rating") {
		t.Fatal("validHistorySortField(rating) = false")
	}
	var parseOut, parseErr bytes.Buffer
	cli := parseArgsFull([]string{"--history", "--sort-by-field", "rating"}, &parseOut, &parseErr)
	if !cli.run || cli.code != 0 || cli.historySortField != "rating" {
		t.Fatalf("parse rating sort: %+v stderr=%q", cli, parseErr.String())
	}
}

// TestSearchRatingPrefixCLI exercises the r: prefix through the shared CLI
// search filter helper.
func TestSearchRatingPrefixCLI(t *testing.T) {
	st := seedRatingCLIStore(t)
	if _, err := st.SetTrackRating("id-a", 5); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTrackRating("id-b", 2); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		query string
		want  string
	}{
		{"r:>=4", "id-a"},
		{"r:<4", "id-b,id-c"},
		{"r:2", "id-b"},
		{"r:0", "id-c"},
		{"-r:>=4", "id-b,id-c"},
		{"r:>1 s:b", "id-b"},
		{"r:abc", ""},
	}
	for _, tc := range cases {
		matched, err := matchLibraryTracks(st, tc.query)
		if err != nil {
			t.Fatalf("%q: %v", tc.query, err)
		}
		ids := make([]string, len(matched))
		for i := range matched {
			ids[i] = matched[i].ID
		}
		if got := strings.Join(ids, ","); got != tc.want {
			t.Errorf("query %q matched %q, want %q", tc.query, got, tc.want)
		}
	}
}
