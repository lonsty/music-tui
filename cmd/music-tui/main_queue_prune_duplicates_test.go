package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedQueuePruneDuplicatesStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "queue-dup.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a1", Path: "/m/blue.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3"},
		{ID: "a2", Path: "/m/blue.flac", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "FLAC"},
		{ID: "b1", Path: "/m/green.wav", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "WAV"},
		{ID: "b2", Path: "/m/green.mp3", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "MP3"},
		{ID: "s1", Path: "/m/solo.mp3", Title: "Solo", Artist: "Cannonball", Album: "Else", FileFormat: "MP3"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsQueuePruneDuplicates(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-prune-duplicates"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.queuePruneDuplicates || cli.dryRun {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--queue-prune-duplicates", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.queuePruneDuplicates || !cli.dryRun {
		t.Fatalf("dry-run cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue-prune-duplicates") {
		t.Fatal("help missing --queue-prune-duplicates")
	}
	for _, args := range [][]string{
		{"--queue-prune-duplicates", "--stats"},
		{"--queue-prune-duplicates", "--queue-tracks"},
		{"--queue-prune-duplicates", "--dedupe-queue"},
		{"--queue-prune-duplicates", "--queue-prune"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueuePruneDuplicatesKeepsBestAndCleansSkipped(t *testing.T) {
	st := seedQueuePruneDuplicatesStore(t)
	if err := saveQueueIDs(st, []string{"a1", "s1", "a2", "ghost", "b2", "b1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["a1","s1","ghost","b1"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueuePruneDuplicates(st, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would remove 2 duplicate tracks from the queue\n" {
		t.Fatalf("dry-run out = %q", out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a1","s1","a2","ghost","b2","b1"]` {
		t.Fatalf("dry-run changed queue: %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["a1","s1","ghost","b1"]` {
		t.Fatalf("dry-run changed skipped: %q", raw)
	}

	out.Reset()
	if code := runQueuePruneDuplicates(st, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 2 duplicate tracks from the queue\n" {
		t.Fatalf("out = %q", out.String())
	}
	// a1 (MP3) is dropped in favour of a2 (FLAC); b2 (MP3) is dropped in
	// favour of b1 (WAV, lossless); solo and the dangling ghost ID keep their
	// positions.
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if got := strings.Join(parseQueueIDs(raw), ","); got != "s1,a2,ghost,b1" {
		t.Fatalf("queue after prune = %q (%s)", got, raw)
	}
	// Only the surviving markers remain, in their original relative order.
	skipped, _ := st.GetSetting(store.KeyQueueSkipped)
	if skipped != `["s1","ghost","b1"]` {
		t.Fatalf("skipped after prune = %q", skipped)
	}
	// Second run is a zero-removal no-op.
	out.Reset()
	if code := runQueuePruneDuplicates(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 duplicate tracks from the queue\n" {
		t.Fatalf("second run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
}

func TestRunQueuePruneDuplicatesTieKeepsFirstAndEmpty(t *testing.T) {
	st := seedQueuePruneDuplicatesStore(t)
	// Same quality (two MP3 copies): the earliest queue entry wins.
	if err := saveQueueIDs(st, []string{"b2", "a1", "a2", "a2"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueuePruneDuplicates(st, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 2 duplicate tracks from the queue\n" {
		t.Fatalf("out = %q", out.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if got := strings.Join(parseQueueIDs(raw), ","); got != "b2,a2" {
		t.Fatalf("queue after tie prune = %q", got)
	}
	// Empty queue prints 0 and does not touch settings.
	if err := saveQueueIDs(st, nil); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueuePruneDuplicates(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 duplicate tracks from the queue\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
}

func TestRunQueuePruneDuplicatesClearsAllSkippedWhenRemoved(t *testing.T) {
	st := seedQueuePruneDuplicatesStore(t)
	if err := saveQueueIDs(st, []string{"a1", "a2"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["a1"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueuePruneDuplicates(st, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if skipped, _ := st.GetSetting(store.KeyQueueSkipped); skipped != "" {
		t.Fatalf("skipped after removing only marker = %q, want empty", skipped)
	}
}

// TestMainDispatchesEveryModeField guards against one-shot CLI modes that are
// parsed and validated but never dispatched from main.go (the bug that made
// --dedupe-queue silently start the TUI).  Every cliArgs field is expected to
// be referenced in main.go unless it is an auxiliary parse-time flag.
func TestMainDispatchesEveryModeField(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	main := string(src)
	auxiliary := map[string]bool{
		"ratingStarsSet":  true, // parse-time validation for --stars
		"toIndexSet":      true, // parse-time validation for --to-index
		"toPositionSet":   true, // parse-time validation for --to-position
		"completionShell": true, // parse-time result used by tests
	}
	argsSrc, err := os.ReadFile("cli_args.go")
	if err != nil {
		t.Fatal(err)
	}
	structRe := regexp.MustCompile(`(?s)type cliArgs struct \{(.*?)\n\}`)
	m := structRe.FindSubmatch(argsSrc)
	if m == nil {
		t.Fatal("cliArgs struct not found")
	}
	fieldRe := regexp.MustCompile(`(?m)^\s*([a-zA-Z][A-Za-z0-9]*)\s+`)
	seen := map[string]bool{}
	for _, line := range strings.Split(string(m[1]), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		fm := fieldRe.FindStringSubmatch(line)
		if fm == nil || seen[fm[1]] {
			continue
		}
		seen[fm[1]] = true
		if auxiliary[fm[1]] {
			continue
		}
		if !strings.Contains(main, "cli."+fm[1]) {
			t.Errorf("cliArgs.%s is never referenced from main.go (missing one-shot dispatch?)", fm[1])
		}
	}
	if len(seen) < 100 {
		t.Fatalf("parsed only %d cliArgs fields; struct parser likely broke", len(seen))
	}
	// The specific regression: --dedupe-queue must dispatch runDedupeQueue.
	if !strings.Contains(main, "cli.dedupeQueue") || !strings.Contains(main, "runDedupeQueue(st, cli.dryRun") {
		t.Fatal("main.go does not dispatch cli.dedupeQueue to runDedupeQueue")
	}
	if !strings.Contains(main, "cli.queuePruneDuplicates") || !strings.Contains(main, "runQueuePruneDuplicates(st, cli.dryRun") {
		t.Fatal("main.go does not dispatch cli.queuePruneDuplicates to runQueuePruneDuplicates")
	}
}
