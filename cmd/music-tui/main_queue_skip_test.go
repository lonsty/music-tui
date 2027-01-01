package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsQueueSkip(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-skip", "/m/a.mp3", "--queue-unskip", "/m/b.mp3"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.queueSkip) != 1 || cli.queueSkip[0] != "/m/a.mp3" || len(cli.queueUnskip) != 1 || cli.queueUnskip[0] != "/m/b.mp3" {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	cli = parseArgsFull([]string{"--queue-skip", "/m/a.mp3", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || len(cli.queueSkip) != 1 {
		t.Fatalf("dry-run cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--queue-skip", ""},
		{"--queue-unskip", ""},
		{"--queue-skip", "/m/a.mp3", "--stats"},
		{"--queue-skip", "/m/a.mp3", "--queue-prune"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--queue-skip", "--queue-unskip"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
}

func TestRunQueueSkipAndUnskip(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","c"]`); err != nil {
		t.Fatal(err)
	}
	if code := runQueueSkip(st, queueSkipRequest{skipPaths: []string{"/m/b.mp3", "/m/unknown.mp3"}}, false, &out, &errOut); code != 0 || out.String() != "Skipped 1 queued tracks\n" {
		t.Fatalf("skip code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["b"]` {
		t.Fatalf("queue_skipped = %q, want [\"b\"]", raw)
	}
	// Skipping an already skipped entry reports 0.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipPaths: []string{"/m/b.mp3"}}, false, &out, &errOut); code != 0 || out.String() != "Skipped 0 queued tracks\n" {
		t.Fatalf("repeat skip code=%d out=%q", code, out.String())
	}
	// Dry-run does not write.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipPaths: []string{"/m/c.mp3"}, unskipPaths: []string{"/m/b.mp3"}}, true, &out, &errOut); code != 0 || out.String() != "Would skip 1 queued tracks\nWould unskip 1 queued tracks\n" {
		t.Fatalf("dry-run code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["b"]` {
		t.Fatalf("dry-run changed queue_skipped: %q", raw)
	}
	// Unskip clears the flag.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{unskipPaths: []string{"/m/b.mp3"}}, false, &out, &errOut); code != 0 || out.String() != "Unskipped 1 queued tracks\n" {
		t.Fatalf("unskip code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != "" {
		t.Fatalf("queue_skipped after unskip = %q, want empty", raw)
	}
	// Combined: same path in both lists ends unskipped.
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipPaths: []string{"/m/a.mp3"}, unskipPaths: []string{"/m/a.mp3"}}, false, &out, &errOut); code != 0 {
		t.Fatalf("combined code=%d stderr=%q", code, errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != "" {
		t.Fatalf("combined queue_skipped = %q, want empty", raw)
	}
	// A queued track missing from the library is ignored.
	if err := st.SetSetting(store.KeyQueueIDs, `["a","ghost"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueSkip(st, queueSkipRequest{skipPaths: []string{"/m/a.mp3"}}, false, &out, &errOut); code != 0 || out.String() != "Skipped 1 queued tracks\n" {
		t.Fatalf("with ghost code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["a"]` {
		t.Fatalf("queue_skipped = %q, want [\"a\"]", raw)
	}
}
