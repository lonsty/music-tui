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

func seedResumeCLIStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/resume.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Duration: 200 * time.Second},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y", Duration: 100 * time.Second},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestListResumePositionsText(t *testing.T) {
	st := seedResumeCLIStore(t)
	if err := st.SaveResumePosition("a", 42000); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveResumePosition("b", 10000); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runListResumePositions(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	want := "/m/a.mp3\t0:00:42\t0:03:20\n/m/b.mp3\t0:00:10\t0:01:40\n2 resume positions\n"
	if out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
	// Query filter and limit.
	out.Reset()
	if code := runListResumePositions(st, "beta", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("query code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "/m/b.mp3") || strings.Contains(out.String(), "/m/a.mp3") {
		t.Fatalf("query out = %q", out.String())
	}
	out.Reset()
	if code := runListResumePositions(st, "", "position", 1, &out, &errOut); code != 0 {
		t.Fatalf("sort code=%d err=%q", code, errOut.String())
	}
	if !strings.HasPrefix(out.String(), "/m/a.mp3") || strings.Count(out.String(), "resume positions\n") != 1 || !strings.Contains(out.String(), "1 resume positions\n") {
		t.Fatalf("sort+limit out = %q", out.String())
	}
	// Empty list prints 0.
	empty := seedResumeCLIStore(t)
	out.Reset()
	if code := runListResumePositions(empty, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 resume positions\n" {
		t.Fatalf("empty out = %q code=%d", out.String(), code)
	}
}

func TestListResumePositionsJSON(t *testing.T) {
	st := seedResumeCLIStore(t)
	_ = st.SaveResumePosition("a", 50000) // 25% of 200s
	var out, errOut bytes.Buffer
	if code := runListResumePositionsJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	var got []resumePositionJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 1 {
		t.Fatalf("entries = %+v", got)
	}
	if got[0].TrackID != "a" || got[0].Path != "/m/a.mp3" || got[0].Title != "Alpha" ||
		got[0].Artist != "X" || got[0].PositionMs != 50000 || got[0].DurationMs != 200000 || got[0].Percent != 25 {
		t.Fatalf("entry = %+v", got[0])
	}
	for _, key := range []string{`"track_id"`, `"path"`, `"position_ms"`, `"duration_ms"`, `"percent"`} {
		if !strings.Contains(out.String(), key) {
			t.Fatalf("json missing %s:\n%s", key, out.String())
		}
	}
	// Empty renders [].
	empty := seedResumeCLIStore(t)
	out.Reset()
	if code := runListResumePositionsJSON(empty, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json = %q", out.String())
	}
}

func TestClearResumePositions(t *testing.T) {
	st := seedResumeCLIStore(t)
	_ = st.SaveResumePosition("a", 10000)
	_ = st.SaveResumePosition("b", 20000)
	var out, errOut bytes.Buffer
	if code := runClearResumePositions(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 2 resume positions\n" {
		t.Fatalf("dry run out = %q code=%d", out.String(), code)
	}
	if n, _ := st.CountResumePositions(); n != 2 {
		t.Fatalf("dry run cleared rows: %d", n)
	}
	out.Reset()
	if code := runClearResumePositions(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 resume positions\n" {
		t.Fatalf("clear out = %q code=%d", out.String(), code)
	}
	if n, _ := st.CountResumePositions(); n != 0 {
		t.Fatalf("rows remain: %d", n)
	}
}

func TestResumePositionCLIArgsParse(t *testing.T) {
	for _, args := range [][]string{
		{"--list-resume-positions"},
		{"--list-resume-positions-json"},
		{"--clear-resume-positions"},
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v rejected: code=%d err=%q", args, cli.code, errOut.String())
		}
	}
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--list-resume-positions", "--sort-by", "percent", "--limit", "3"}, &out, &errOut)
	if cli.code != 0 || !cli.listResumePositions || cli.sortBy != "percent" || cli.historyLimit != 3 {
		t.Fatalf("cli = %+v err=%q", cli, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if cli := parseArgsFull([]string{"--list-resume-positions", "--stats"}, &out, &errOut); cli.code == 0 {
		t.Fatal("combined mode accepted")
	}
	out.Reset()
	errOut.Reset()
	if cli := parseArgsFull([]string{"--list-resume-positions", "--sort-by", "bogus"}, &out, &errOut); cli.code == 0 {
		t.Fatal("invalid sort accepted")
	}
}
