package main

import (
	"bytes"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsPruneDuplicates(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--prune-duplicates"},
		{"--prune-duplicates", "--dry-run"},
		{"--prune-duplicates", "--query", "s:miles"},
		{"--prune-duplicates", "--limit", "1"},
		{"--prune-duplicates", "--sort-by", "count", "--sort-desc"},
		{"--prune-duplicates", "--sort-by", "quality"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.pruneDuplicates {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--prune-duplicates", "--stats"},
		{"--prune-duplicates", "--duplicate-report"},
		{"--prune-duplicates", "--prune-missing"},
		{"--prune-duplicates", "--sort-by", "bogus"},
		{"--prune-duplicates", "--duplicate-report-m3u", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--prune-duplicates") {
		t.Fatal("help missing --prune-duplicates")
	}
}

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func seedPruneDuplicateStore(t *testing.T) (*store.Store, store.Playlist) {
	t.Helper()
	st := seedDuplicateExportStore(t)
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a1", "a2", "s1"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"a1", "a2"} {
		if err := st.RecordPlay(id); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]string{{"a1", "100"}, {"a2", "200"}} {
		if err := st.SetSetting(store.KeyLyricsOffsetPrefix+pair[0], pair[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a2", "a1", "s1", "b2"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["a1","s1","b2"]`); err != nil {
		t.Fatal(err)
	}
	return st, pl
}

func TestRunPruneDuplicatesRemovesCopiesAndReferences(t *testing.T) {
	st, pl := seedPruneDuplicateStore(t)

	// Dry-run reports without touching the library, queue or skip markers.
	var out, errOut bytes.Buffer
	if code := runPruneDuplicates(st, "", "identity", 0, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would remove 2 duplicate tracks\n" {
		t.Fatalf("dry-run out = %q", out.String())
	}
	if tracks, err := st.AllTracks(); err != nil || len(tracks) != 5 {
		t.Fatalf("dry-run modified library: %d tracks err=%v", len(tracks), err)
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a2","a1","s1","b2"]` {
		t.Fatalf("dry-run changed queue: %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyQueueSkipped); raw != `["a1","s1","b2"]` {
		t.Fatalf("dry-run changed skipped: %q", raw)
	}

	out.Reset()
	if code := runPruneDuplicates(st, "", "identity", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 2 duplicate tracks\n" {
		t.Fatalf("out = %q", out.String())
	}
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	gotIDs := make([]string, 0, len(tracks))
	for i := range tracks {
		gotIDs = append(gotIDs, tracks[i].ID)
	}
	if got := strings.Join(sortedStrings(gotIDs), ","); got != "a2,b1,s1" {
		t.Fatalf("remaining tracks = %v", gotIDs)
	}
	plTracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil || len(plTracks) != 2 || plTracks[0].ID != "a2" || plTracks[1].ID != "s1" {
		t.Fatalf("playlist tracks = %+v err=%v", plTracks, err)
	}
	hist, err := st.RecentTrackEntries(0)
	if err != nil || len(hist) != 1 || hist[0].Track.ID != "a2" {
		t.Fatalf("history = %+v err=%v", hist, err)
	}
	settings, err := st.AllSettings()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := settings[store.KeyLyricsOffsetPrefix+"a1"]; ok {
		t.Fatalf("orphan lyrics offset kept: %v", settings)
	}
	if v := settings[store.KeyLyricsOffsetPrefix+"a2"]; v != "200" {
		t.Fatalf("kept track lyrics offset = %q", v)
	}
	if raw := settings[store.KeyQueueIDs]; raw != `["a2","s1"]` {
		t.Fatalf("queue after prune = %q", raw)
	}
	if raw := settings[store.KeyQueueSkipped]; raw != `["s1"]` {
		t.Fatalf("skipped after prune = %q", raw)
	}

	// Second run: nothing left to prune and nothing to queue-clean.
	out.Reset()
	if code := runPruneDuplicates(st, "", "identity", 0, false, &out, &errOut); code != 0 || out.String() != "Removed 0 duplicate tracks\n" {
		t.Fatalf("second run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
}

func TestRunPruneDuplicatesFiltersSortsAndLimits(t *testing.T) {
	st := seedDuplicateExportStore(t)
	// Give the Bill group a third member so count sorting is unambiguous.
	if err := st.UpsertTrack(library.Track{ID: "b3", Path: "/m/green.flac", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "FLAC"}, 99); err != nil {
		t.Fatal(err)
	}
	// Query keeps only the Miles group.
	var out, errOut bytes.Buffer
	if code := runPruneDuplicates(st, "s:miles", "identity", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("query code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 1 duplicate tracks\n" {
		t.Fatalf("query out = %q", out.String())
	}
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(tracks))
	for i := range tracks {
		ids = append(ids, tracks[i].ID)
	}
	if got := strings.Join(sortedStrings(ids), ","); got != "a2,b1,b2,b3,s1" {
		t.Fatalf("after query prune = %v", ids)
	}
	// Sort by member count and limit to one group: only the 3-member Bill
	// group is cleaned (keeps b3 FLAC, removes b1 and b2).
	out.Reset()
	if code := runPruneDuplicates(st, "", "count", 1, false, &out, &errOut); code != 0 {
		t.Fatalf("limit code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 2 duplicate tracks\n" {
		t.Fatalf("limit out = %q", out.String())
	}
	tracks, err = st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	ids = ids[:0]
	for i := range tracks {
		ids = append(ids, tracks[i].ID)
	}
	if got := strings.Join(sortedStrings(ids), ","); got != "a2,b3,s1" {
		t.Fatalf("after limited prune = %v", ids)
	}
}

func TestRunPruneDuplicatesEmptyAndQueueUntouched(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "empty-prune-dups.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := saveQueueIDs(st, []string{"ghost"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runPruneDuplicates(st, "", "identity", 0, false, &out, &errOut); code != 0 || out.String() != "Removed 0 duplicate tracks\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["ghost"]` {
		t.Fatalf("empty prune changed queue: %q", raw)
	}
	out.Reset()
	if code := runPruneDuplicates(st, "", "identity", 0, true, &out, &errOut); code != 0 || out.String() != "Would remove 0 duplicate tracks\n" {
		t.Fatalf("dry-run code=%d out=%q", code, out.String())
	}
}

func TestPruneDuplicateIDsAndSkippedHelpers(t *testing.T) {
	groups := []duplicateTrackGroup{
		{BestIndex: 1, Tracks: []library.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "a"}}},
		{BestIndex: 0, Tracks: []library.Track{{ID: "d"}}},
	}
	if got := strings.Join(pruneDuplicateIDs(groups), ","); got != "a,c" {
		t.Fatalf("pruneDuplicateIDs = %q", got)
	}
	kept, n := pruneQueuedIDs([]string{"a", "b", "c", "b"}, map[string]struct{}{"b": {}, "c": {}})
	if strings.Join(kept, ",") != "a" || n != 3 {
		t.Fatalf("pruneQueuedIDs = %v %d", kept, n)
	}
	raw, changed := pruneQueueSkippedRaw(`["x","y","z"]`, map[string]struct{}{"x": {}})
	if !changed || raw != `["y","z"]` {
		t.Fatalf("pruneQueueSkippedRaw = %q changed=%v", raw, changed)
	}
	if raw, changed := pruneQueueSkippedRaw(`["y"]`, map[string]struct{}{"x": {}}); changed || raw != `["y"]` {
		t.Fatalf("unchanged skipped = %q changed=%v", raw, changed)
	}
	if raw, changed := pruneQueueSkippedRaw(`["x"]`, map[string]struct{}{"x": {}}); !changed || raw != "" {
		t.Fatalf("emptied skipped = %q changed=%v", raw, changed)
	}
}
