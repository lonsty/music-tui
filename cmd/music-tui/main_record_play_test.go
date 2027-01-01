package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseArgsRecordPlay(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--record-play", "/m/a.mp3", "--record-play", "/m/b.mp3", "--played-at", "1700000000"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.recordPlay) != 2 || cli.playedAt != 1700000000 {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	cli = parseArgsFull([]string{"--record-play-search", "alpha", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || len(cli.recordPlaySearch) != 1 {
		t.Fatalf("search cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--record-play", ""},
		{"--record-play", "   "},
		{"--record-play-search", ""},
		{"--played-at", "1700000000"},
		{"--record-play", "/m/a.mp3", "--played-at", "abc"},
		{"--record-play", "/m/a.mp3", "--played-at", "-1"},
		{"--record-play", "/m/a.mp3", "--stats"},
		{"--record-play", "/m/a.mp3", "--clear-play-log"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--record-play ", "--record-play-search", "--played-at"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
}

func TestRunRecordPlaysPathsAndQueries(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Dry-run previews without writing.
	if code := runRecordPlays(st, []string{"/m/a.mp3", "/m/a.mp3"}, nil, 0, true, &out, &errOut); code != 0 || out.String() != "Would record 1 plays for 1 tracks\n" {
		t.Fatalf("dry-run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.HistoryCount(); n != 0 {
		t.Fatalf("dry-run wrote history: %d", n)
	}
	// Record with explicit timestamp.
	out.Reset()
	if code := runRecordPlays(st, []string{"/m/a.mp3"}, nil, 1700000000, false, &out, &errOut); code != 0 || out.String() != "Recorded 1 plays for 1 tracks\n" {
		t.Fatalf("record code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	stat, err := st.TrackPlayStats("a")
	if err != nil {
		t.Fatal(err)
	}
	if stat.PlayCount != 1 || stat.LastPlayedAt.Unix() != 1700000000 {
		t.Fatalf("stats = %+v", stat)
	}
	// Query recording covers all matches; combined with a path dedupes.
	out.Reset()
	if code := runRecordPlays(st, []string{"/m/a.mp3"}, []string{"a"}, 1700000100, false, &out, &errOut); code != 0 {
		t.Fatalf("query code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Recorded 3 plays for 3 tracks\n" {
		t.Fatalf("query out=%q", out.String())
	}
	stat, _ = st.TrackPlayStats("a")
	if stat.PlayCount != 2 || stat.LastPlayedAt.Unix() != 1700000100 {
		t.Fatalf("stats after query = %+v", stat)
	}
	if n, _ := st.HistoryCount(); n != 3 {
		t.Fatalf("history count = %d, want 3", n)
	}
	// Unknown path exits 1 and writes nothing for other paths in the same call.
	out.Reset()
	errOut.Reset()
	before, _ := st.HistoryCount()
	if code := runRecordPlays(st, []string{"/m/b.mp3", "/not/in/library.mp3"}, nil, 0, false, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "track not in library") {
		t.Fatalf("unknown path code=%d stderr=%q", code, errOut.String())
	}
	after, _ := st.HistoryCount()
	if after != before {
		t.Fatalf("unknown path wrote history: before=%d after=%d", before, after)
	}
	// Empty set records nothing.
	out.Reset()
	if code := runRecordPlays(st, nil, []string{"zzzz"}, 0, false, &out, &errOut); code != 0 || out.String() != "Recorded 0 plays for 0 tracks\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
	// Default timestamp is approximately now.
	out.Reset()
	if code := runRecordPlays(st, []string{"/m/b.mp3"}, nil, 0, false, &out, &errOut); code != 0 {
		t.Fatalf("now code=%d stderr=%q", code, errOut.String())
	}
	stat, _ = st.TrackPlayStats("b")
	if d := time.Since(stat.LastPlayedAt); d < 0 || d > time.Minute {
		t.Fatalf("default timestamp off: %v", stat.LastPlayedAt)
	}
}
