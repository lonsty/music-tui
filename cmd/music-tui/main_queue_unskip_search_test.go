package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsQueueUnskipSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-unskip-playlist", "Road", "--queue-unskip-search", "alpha"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.queueUnskipPlaylist) != 1 || cli.queueUnskipPlaylist[0] != "Road" || len(cli.queueUnskipSearch) != 1 || cli.queueUnskipSearch[0] != "alpha" {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--queue-unskip-search", "alpha", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || len(cli.queueUnskipSearch) != 1 {
		t.Fatalf("dry-run cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--queue-unskip-playlist", ""},
		{"--queue-unskip-search", "   "},
		{"--queue-unskip-search", "a", "--stats"},
		{"--queue-unskip-search", "a", "--queue-prune"},
		{"--queue-unskip-playlist", "Road", "--clear-queue"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--queue-unskip-playlist", "--queue-unskip-search"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
}

func TestRunQueueUnskipByPlaylistAndSearch(t *testing.T) {
	st := seedQueueSkipSearchStore(t)
	var out, errOut bytes.Buffer
	// Mark a, b, c skipped first.
	if code := runQueueSkip(st, queueSkipRequest{skipQueries: []string{"a"}}, false, &out, &errOut); code != 0 {
		t.Fatalf("seed skip code=%d stderr=%q", code, errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["a","b","c"]` {
		t.Fatalf("seed skipped = %q", raw)
	}
	// Unskip the playlist Road (a, b): c stays skipped.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{unskipPlaylists: []string{"Road"}}, false, &out, &errOut); code != 0 || out.String() != "Unskipped 2 queued tracks\n" {
		t.Fatalf("unskip playlist code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["c"]` {
		t.Fatalf("after unskip playlist = %q, want [\"c\"]", raw)
	}
	// Search unskip clears the rest; repeating reports 0.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{unskipQueries: []string{"gamma"}}, false, &out, &errOut); code != 0 || out.String() != "Unskipped 1 queued tracks\n" {
		t.Fatalf("unskip search code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != "" {
		t.Fatalf("after unskip search = %q, want empty", raw)
	}
	// Combined skip + unskip: skip by search, then unskip by search wins for Alpha.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipQueries: []string{"a"}, unskipQueries: []string{"alpha"}, unskipPaths: []string{"/m/b.mp3"}}, false, &out, &errOut); code != 0 {
		t.Fatalf("combined code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Skipped 3 queued tracks\nUnskipped 2 queued tracks\n" {
		t.Fatalf("combined out = %q", out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["c"]` {
		t.Fatalf("combined skipped = %q, want [\"c\"]", raw)
	}
	// Dry-run previews without writing.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{unskipQueries: []string{"a"}}, true, &out, &errOut); code != 0 || out.String() != "Would unskip 1 queued tracks\n" {
		t.Fatalf("dry-run code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["c"]` {
		t.Fatalf("dry-run changed queue_skipped: %q", raw)
	}
	// Unknown unskip playlist exits 1 and leaves settings untouched.
	out.Reset()
	errOut.Reset()
	if code := runQueueSkip(st, queueSkipRequest{unskipPlaylists: []string{"Missing"}, skipPaths: []string{"/m/a.mp3"}}, false, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "playlist not found: Missing") {
		t.Fatalf("unknown playlist code=%d stderr=%q", code, errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["c"]` {
		t.Fatalf("unknown unskip playlist changed queue_skipped: %q", raw)
	}
	// Unqueued search matches are ignored.
	if err := st.SetSetting(store.KeyQueueIDs, `["a"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{unskipQueries: []string{"a"}}, false, &out, &errOut); code != 0 {
		t.Fatalf("unqueued code=%d stderr=%q", code, errOut.String())
	}
}
