package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestStatsIncludesSizeAndRatingDistribution(t *testing.T) {
	st := openTestStore(t)
	for _, tr := range []library.Track{
		{ID: "a", Path: "/m/a.flac", Title: "Alpha", Artist: "A", FileFormat: "FLAC", Size: 1 << 20, Rating: 5},
		{ID: "b", Path: "/m/b.mp3", Title: "Bravo", Artist: "B", FileFormat: "MP3", Size: 1 << 20, Rating: 2},
		{ID: "c", Path: "/m/c.mp3", Title: "Charlie", Artist: "C", FileFormat: "MP3", Size: 512},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	// Ratings are written through SetTrackRating (upserts keep the column).
	for id, stars := range map[string]int{"a": 5, "b": 2} {
		if _, err := st.SetTrackRating(id, stars); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runStats(st, &out, &errOut); code != 0 {
		t.Fatalf("stats code=%d err=%q", code, errOut.String())
	}
	for _, want := range []string{
		"Tracks: 3\nTotal size: 2 MB\nTotal duration:",
		"Rated: 2/3\n",
		"Rating distribution: 5★ 1, 4★ 0, 3★ 0, 2★ 1, 1★ 0, 0★ 1\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("stats missing %q:\n%s", want, out.String())
		}
	}
	out.Reset()
	if code := runStatsJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("stats json code=%d err=%q", code, errOut.String())
	}
	var got statsJSONResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.Rated != 2 || len(got.RatingDistribution) != 6 {
		t.Fatalf("json = %+v", got)
	}
	wantDist := map[string]int{"5": 1, "4": 0, "3": 0, "2": 1, "1": 0, "0": 1}
	for k, v := range wantDist {
		if got.RatingDistribution[k] != v {
			t.Fatalf("rating_distribution[%s] = %d, want %d (all=%v)", k, got.RatingDistribution[k], v, got.RatingDistribution)
		}
	}
	for _, key := range []string{`"rated": 2`, `"rating_distribution": {`, `"5": 1`, `"0": 1`} {
		if !strings.Contains(out.String(), key) {
			t.Fatalf("json missing %s:\n%s", key, out.String())
		}
	}
}

func TestListeningStatsJSONTracksListened(t *testing.T) {
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runListeningStatsJSON(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"tracks_listened": 2`) {
		t.Fatalf("json missing tracks_listened:\n%s", out.String())
	}
	out.Reset()
	if code := runListeningStatsJSON(st, "s:miles", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("filtered code=%d", code)
	}
	if !strings.Contains(out.String(), `"tracks_listened": 1`) {
		t.Fatalf("filtered json tracks_listened:\n%s", out.String())
	}
	out.Reset()
	if code := runListeningStatsJSON(openTestStore(t), "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d", code)
	}
	if !strings.Contains(out.String(), `"tracks_listened": 0`) {
		t.Fatalf("empty json tracks_listened:\n%s", out.String())
	}
}
