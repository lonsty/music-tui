package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestCLISearchYearAndRatingRanges(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/ranges.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Old", Year: "1975"},
		{ID: "b", Path: "/m/b.mp3", Title: "Nineties", Year: "1995"},
		{ID: "c", Path: "/m/c.mp3", Title: "Modern", Year: "2010-05-01"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	for id, rating := range map[string]int{"a": 5, "b": 3, "c": 1} {
		if _, err := st.SetTrackRating(id, rating); err != nil {
			t.Fatal(err)
		}
	}
	titles := func(query string) string {
		t.Helper()
		var out, errOut bytes.Buffer
		if code := runSearchJSON(st, query, "", 0, &out, &errOut); code != 0 {
			t.Fatalf("query %q code=%d stderr=%q", query, code, errOut.String())
		}
		var rows []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
			t.Fatalf("query %q invalid json %q: %v", query, out.String(), err)
		}
		ids := make([]string, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.ID)
		}
		return strings.Join(ids, ",")
	}
	cases := map[string]string{
		"y:1990..1999":       "b",
		"y:>=2000":           "c",
		"y:<1980":            "a",
		"r:2..3":             "b",
		"r:>=4":              "a",
		"y:2000..2010 r:<=2": "c",
		"y:..":               "",
		"r:3..2":             "",
	}
	for q, want := range cases {
		if got := titles(q); got != want {
			t.Errorf("query %q ids=%q, want %q", q, got, want)
		}
	}
}
