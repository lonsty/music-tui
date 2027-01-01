package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedPlayCountSearchStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/searchplays.db")
	if err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Never Played", Artist: "A"},
		{ID: "b", Path: "/m/b.mp3", Title: "Once Played", Artist: "B"},
		{ID: "c", Path: "/m/c.mp3", Title: "Thrice Played", Artist: "C"},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	for i := 0; i < 4; i++ {
		if err := st.RecordPlayAt("b", now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("c", now); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestCLISearchPlayCountPrefix(t *testing.T) {
	st := seedPlayCountSearchStore(t)
	t.Cleanup(func() { _ = st.Close() })
	oldDesc, oldBy := sortDesc, sortByField
	defer func() { sortDesc, sortByField = oldDesc, oldBy }()
	sortDesc, sortByField = false, ""
	primePlayCounts(st)
	primeSearchPlayCounts(st)

	ids := func(query string) string {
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
		got := make([]string, 0, len(rows))
		for _, r := range rows {
			got = append(got, r.ID)
		}
		return strings.Join(got, ",")
	}
	cases := map[string]string{
		"k:0":          "a",
		"k:1":          "c",
		"k:>=3":        "b",
		"k:1..3":       "c",
		"-k:0":         "b,c",
		"k:abc":        "",
		"k:3..1":       "",
		"k:..1":        "a,c",
		"k:4..":        "b",
		"t:played k:0": "a",
	}
	for q, want := range cases {
		if got := ids(q); got != want {
			t.Errorf("query %q matched %q, want %q", q, got, want)
		}
	}
}
