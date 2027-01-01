package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsQueueRemoveSkipped(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-remove-skipped"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.queueRemoveSkipped || cli.dryRun {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--queue-remove-skipped", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || !cli.queueRemoveSkipped {
		t.Fatalf("dry-run cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--queue-remove-skipped", "--stats"},
		{"--queue-remove-skipped", "--clear-queue"},
		{"--queue-remove-skipped", "--queue-prune"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue-remove-skipped") {
		t.Fatal("help missing --queue-remove-skipped")
	}
}

func TestRunQueueRemoveSkipped(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a","ghost","b","c"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["a","c","notqueued"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueueRemoveSkipped(st, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 skipped tracks from the queue\n" {
		t.Fatalf("dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","ghost","b","c"]` {
		t.Fatalf("dry changed queue: %s", raw)
	}
	out.Reset()
	if code := runQueueRemoveSkipped(st, false, &out, &errOut); code != 0 || out.String() != "Removed 2 skipped tracks from the queue\n" {
		t.Fatalf("run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["ghost","b"]` {
		t.Fatalf("queue_ids = %s, want [\"ghost\",\"b\"]", raw)
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != "" {
		t.Fatalf("queue_skipped = %q, want empty", raw)
	}
	// Second run: nothing left to remove.
	out.Reset()
	if code := runQueueRemoveSkipped(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 skipped tracks from the queue\n" {
		t.Fatalf("second code=%d out=%q", code, out.String())
	}
}
