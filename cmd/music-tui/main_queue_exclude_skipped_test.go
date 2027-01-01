package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsExcludeSkipped(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--export-queue", "/tmp/q.m3u", "--exclude-skipped"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.excludeSkipped || cli.exportQueue != "/tmp/q.m3u" {
		t.Fatalf("export cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	cli = parseArgsFull([]string{"--save-queue-playlist", "Saved", "--exclude-skipped"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.excludeSkipped || cli.saveQueuePlaylist != "Saved" {
		t.Fatalf("save cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	cli = parseArgsFull([]string{"--queue-tracks", "--exclude-skipped"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.excludeSkipped || !cli.queueTracks {
		t.Fatalf("tracks cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	cli = parseArgsFull([]string{"--queue-json", "--exclude-skipped"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.excludeSkipped || !cli.queueJSON {
		t.Fatalf("json cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--exclude-skipped"},
		{"--exclude-skipped", "--stats"},
		{"--exclude-skipped", "--queue-prune"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--exclude-skipped") {
		t.Fatalf("help missing --exclude-skipped")
	}
}

func seedExcludeSkippedStore(t *testing.T) *store.Store {
	t.Helper()
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","ghost","c"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["b","ghost"]`); err != nil {
		t.Fatal(err)
	}
	return st
}

func withExcludeSkipped(t *testing.T, on bool) {
	t.Helper()
	prev := excludeSkippedQueue
	excludeSkippedQueue = on
	t.Cleanup(func() { excludeSkippedQueue = prev })
}

func TestExportQueueExcludeSkipped(t *testing.T) {
	st := seedExcludeSkippedStore(t)
	withExcludeSkipped(t, true)
	path := filepath.Join(t.TempDir(), "queue.m3u")
	var out, errOut bytes.Buffer
	if code := runExportQueue(st, path, "", false, false, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if !strings.Contains(got, "Alpha") || !strings.Contains(got, "Gamma") || strings.Contains(got, "Beta") {
		t.Fatalf("export content = %q", got)
	}
	// Dry-run count reflects the filtered queue.
	out.Reset()
	withExcludeSkipped(t, true)
	if code := runExportQueue(st, path, "", false, false, "", 0, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code=%d", code)
	}
	if !strings.Contains(out.String(), "Would export 2 tracks") {
		t.Fatalf("dry-run stdout = %q", out.String())
	}
	// Without the flag skipped entries stay in the export.
	excludeSkippedQueue = false
	path2 := filepath.Join(t.TempDir(), "all.m3u")
	out.Reset()
	if code := runExportQueue(st, path2, "", false, false, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d", code)
	}
	data, err = os.ReadFile(path2)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Beta") {
		t.Fatalf("unfiltered export missing Beta: %q", string(data))
	}
}

func TestQueueTracksAndJSONExcludeSkipped(t *testing.T) {
	st := seedExcludeSkippedStore(t)
	withExcludeSkipped(t, true)
	var out, errOut bytes.Buffer
	if code := runQueueTracksList(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("tracks code=%d stderr=%q", code, errOut.String())
	}
	text := out.String()
	if strings.Contains(text, "Beta") || strings.Contains(text, "⊘") || !strings.Contains(text, "Alpha") || !strings.Contains(text, "Gamma") {
		t.Fatalf("tracks output = %q", text)
	}
	if strings.Split(strings.TrimSpace(text), "\n")[2] != "2 tracks" {
		t.Fatalf("tracks trailer = %q", text)
	}
	out.Reset()
	if code := runQueueJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatalf("json: %v (%q)", err, out.String())
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	for _, row := range rows {
		if row["id"] == "b" || row["id"] == "ghost" {
			t.Fatalf("skipped entry leaked: %v", row)
		}
	}
}

func TestSaveQueuePlaylistExcludeSkipped(t *testing.T) {
	st := seedExcludeSkippedStore(t)
	withExcludeSkipped(t, true)
	var out, errOut bytes.Buffer
	if code := runSaveQueuePlaylist(st, "NoSkip", "", "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	pl, err := st.GetPlaylistByName("NoSkip")
	if err != nil {
		t.Fatalf("playlist: %v", err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "a" || tracks[1].ID != "c" {
		t.Fatalf("saved tracks = %+v", tracks)
	}
}
