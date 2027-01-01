package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsQueueSkipPlaylistAndSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-skip-playlist", "Road", "--queue-skip-search", "alpha"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.queueSkipPlaylist) != 1 || cli.queueSkipPlaylist[0] != "Road" || len(cli.queueSkipSearch) != 1 || cli.queueSkipSearch[0] != "alpha" {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	cli = parseArgsFull([]string{"--queue-skip-search", "alpha", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || len(cli.queueSkipSearch) != 1 {
		t.Fatalf("dry-run cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--queue-skip-playlist", ""},
		{"--queue-skip-playlist", "   "},
		{"--queue-skip-search", ""},
		{"--queue-skip-search", "   "},
		{"--queue-skip-search", "alpha", "--stats"},
		{"--queue-skip-playlist", "Road", "--queue-prune"},
		{"--queue-skip-playlist", "Road", "--queue-remove-search", "beta"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--queue-skip-playlist", "--queue-skip-search"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
}

func seedQueueSkipSearchStore(t *testing.T) *store.Store {
	t.Helper()
	st, pl := seedPlaylistCLIStore(t)
	for i, tr := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, tr, i+1); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","c"]`); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestRunQueueSkipByPlaylist(t *testing.T) {
	st := seedQueueSkipSearchStore(t)
	var out, errOut bytes.Buffer
	if code := runQueueSkip(st, queueSkipRequest{skipPlaylists: []string{"Road"}}, false, &out, &errOut); code != 0 || out.String() != "Skipped 2 queued tracks\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["a","b"]` {
		t.Fatalf("queue_skipped = %q, want [\"a\",\"b\"]", raw)
	}
	// Repeating the same playlist skips nothing new.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipPlaylists: []string{"Road"}}, false, &out, &errOut); code != 0 || out.String() != "Skipped 0 queued tracks\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
}

func TestRunQueueSkipBySearchAndCombinedUnskip(t *testing.T) {
	st := seedQueueSkipSearchStore(t)
	var out, errOut bytes.Buffer
	// Search "a" matches Alpha, Beta (artist Y? no: Alpha/Gamma/all artists
	// contain "a") — all three queued tracks match; unskip Alpha via path.
	if code := runQueueSkip(st, queueSkipRequest{skipQueries: []string{"a"}, unskipPaths: []string{"/m/a.mp3"}}, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Skipped 3 queued tracks\nUnskipped 1 queued tracks\n" {
		t.Fatalf("out=%q", out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["b","c"]` {
		t.Fatalf("queue_skipped = %q, want [\"b\",\"c\"]", raw)
	}
	// Dry-run previews without writing.  Road holds a,b; only b is unskipped.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipPlaylists: []string{"Road"}}, true, &out, &errOut); code != 0 || out.String() != "Would skip 1 queued tracks\n" {
		t.Fatalf("dry-run code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["b","c"]` {
		t.Fatalf("dry-run changed queue_skipped: %q", raw)
	}
	// Unknown playlist exits 1 and leaves settings untouched.
	out.Reset()
	errOut.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipPlaylists: []string{"Missing"}}, false, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "playlist not found: Missing") {
		t.Fatalf("unknown playlist code=%d stderr=%q", code, errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["b","c"]` {
		t.Fatalf("unknown playlist changed queue_skipped: %q", raw)
	}
}

func TestRunQueueSkipSearchIgnoresUnqueuedMatches(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Search matches Alpha, Beta, Gamma; only Alpha is queued.
	if code := runQueueSkip(st, queueSkipRequest{skipQueries: []string{"a"}}, false, &out, &errOut); code != 0 || out.String() != "Skipped 1 queued tracks\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["a"]` {
		t.Fatalf("queue_skipped = %q, want [\"a\"]", raw)
	}
}
