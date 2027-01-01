package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsClearQueueSkipped(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--clear-queue-skipped"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.clearQueueSkipped || cli.clearQueue {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	cli = parseArgsFull([]string{"--clear-queue-skipped", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.clearQueueSkipped || !cli.dryRun {
		t.Fatalf("dry-run cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--clear-queue-skipped", "--clear-queue"},
		{"--clear-queue-skipped", "--stats"},
		{"--clear-queue-skipped", "--queue-prune"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--clear-queue-skipped") {
		t.Fatalf("help missing --clear-queue-skipped")
	}
}

func TestRunClearQueueSkipped(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","c"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["a","c","ghost","a"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Dry-run leaves settings untouched and counts only queued markers.
	if code := runClearQueueSkipped(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 2 skip markers\n" {
		t.Fatalf("dry-run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["a","c","ghost","a"]` {
		t.Fatalf("dry-run changed queue_skipped: %q", raw)
	}
	out.Reset()
	if code := runClearQueueSkipped(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 skip markers\n" {
		t.Fatalf("clear code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != "" {
		t.Fatalf("queue_skipped = %q, want empty", raw)
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b","c"]` {
		t.Fatalf("queue_ids changed: %q", raw)
	}
	// Clearing again reports zero markers.
	out.Reset()
	if code := runClearQueueSkipped(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 0 skip markers\n" {
		t.Fatalf("second clear code=%d out=%q", code, out.String())
	}
}

func TestRunClearQueueAlsoClearsSkippedMarkers(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["b"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runClearQueue(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 queued tracks\n" {
		t.Fatalf("clear code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != "" {
		t.Fatalf("queue_skipped after clear-queue = %q, want empty", raw)
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != "[]" {
		t.Fatalf("queue_ids = %q, want []", raw)
	}
}
