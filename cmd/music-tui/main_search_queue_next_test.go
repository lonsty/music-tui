package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsSearchQueueNext(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--search-queue-next", "alpha", "--sort-by", "title", "--limit", "2", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.searchQueueNext != "alpha" || cli.sortBy != "title" || cli.historyLimit != 2 || !cli.dryRun {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--search-queue-next", ""},
		{"--search-queue-next", "alpha", "--stats"},
		{"--search-queue-next", "alpha", "--search-queue", "beta"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--search-queue-next") {
		t.Fatalf("help missing --search-queue-next")
	}
}

func TestRunSearchQueueNext(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if err := st.SetSetting(store.KeyQueueIDs, `["b"]`); err != nil {
		t.Fatal(err)
	}
	if code := runSearchQueueNext(st, "alpha", true, "", 0, &out, &errOut); code != 0 || out.String() != "Would queue 1 tracks next\n" {
		t.Fatalf("dry-run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b"]` {
		t.Fatalf("dry-run changed queue: %q", raw)
	}
	out.Reset()
	if code := runSearchQueueNext(st, "alpha", false, "", 0, &out, &errOut); code != 0 || out.String() != "Queued 1 tracks next\n" {
		t.Fatalf("run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b"]` {
		t.Fatalf("queue = %q, want [\"a\",\"b\"]", raw)
	}
	// Already-queued track is skipped.
	out.Reset()
	if code := runSearchQueueNext(st, "alpha", false, "", 0, &out, &errOut); code != 0 || out.String() != "Queued 0 tracks next\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
}
