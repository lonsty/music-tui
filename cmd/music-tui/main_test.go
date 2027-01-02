package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsVersion(t *testing.T) {
	old := version
	version = "v9.9.9"
	defer func() { version = old }()

	for _, arg := range []string{"-version", "--version", "-v"} {
		var out, errOut bytes.Buffer
		run, dir, code := parseArgs([]string{arg}, &out, &errOut)
		if run || code != 0 || dir != "" {
			t.Fatalf("%s: run=%v code=%d dir=%q", arg, run, code, dir)
		}
		if !strings.Contains(out.String(), "music-tui v9.9.9") {
			t.Fatalf("%s: output = %q", arg, out.String())
		}
	}
}

func TestParseArgsVersionDefaultDev(t *testing.T) {
	old := version
	oldInfo := buildInfoVersion
	version = "dev"
	buildInfoVersion = func() string { return "" }
	defer func() { version = old; buildInfoVersion = oldInfo }()

	var out, errOut bytes.Buffer
	_, _, code := parseArgs([]string{"--version"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "dev") {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}

func TestParseArgsVersionBuildInfoFallback(t *testing.T) {
	old := version
	oldInfo := buildInfoVersion
	version = "dev"
	buildInfoVersion = func() string { return "v1.2.3" }
	defer func() { version = old; buildInfoVersion = oldInfo }()

	var out, errOut bytes.Buffer
	_, _, code := parseArgs([]string{"--version"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "music-tui v1.2.3") {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}

func TestParseArgsHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		var out, errOut bytes.Buffer
		run, _, code := parseArgs([]string{arg}, &out, &errOut)
		if run || code != 0 {
			t.Fatalf("%s: run=%v code=%d", arg, run, code)
		}
		got := out.String()
		if !strings.Contains(got, "Usage: music-tui [music-dir]") || !strings.Contains(got, "--version") {
			t.Fatalf("%s: help = %q", arg, got)
		}
	}
}

func TestParseArgsUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	run, _, code := parseArgs([]string{"--nope"}, &out, &errOut)
	if run || code == 0 {
		t.Fatalf("unknown flag should fail: run=%v code=%d", run, code)
	}
}

func TestParseArgsMusicDir(t *testing.T) {
	var out, errOut bytes.Buffer
	run, dir, code := parseArgs([]string{"/music/library"}, &out, &errOut)
	if !run || code != 0 || dir != "/music/library" {
		t.Fatalf("run=%v code=%d dir=%q", run, code, dir)
	}
}

func TestParseArgsTooManyArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	run, _, code := parseArgs([]string{"/a", "/b"}, &out, &errOut)
	if run || code == 0 {
		t.Fatalf("too many args should fail: run=%v code=%d", run, code)
	}
}

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestLoadSessionEmptyStore(t *testing.T) {
	st := openTestStore(t)
	sess := loadSession(st)
	if sess == nil {
		t.Fatal("loadSession returned nil")
	}
	if sess.LastTrackID != "" {
		t.Errorf("LastTrackID = %q, want empty", sess.LastTrackID)
	}
	if sess.Volume != -1 {
		t.Errorf("Volume = %v, want -1 (not saved sentinel)", sess.Volume)
	}
	if sess.WasPlaying {
		t.Error("WasPlaying = true, want false")
	}
}

func TestLoadSessionRestoresFields(t *testing.T) {
	st := openTestStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLastTrackID:    "track-123",
		store.KeyLastPositionMs: "42000",
		store.KeyWasPlaying:     store.ValWasPlayingYes,
		store.KeyVolume:         "1.5",
		store.KeyPlayMode:       "2",
		store.KeyRetroIdx:       "4",
		store.KeyChip8Options:   "--sf2 nes --gain 3",
	}); err != nil {
		t.Fatalf("SetSettings: %v", err)
	}

	sess := loadSession(st)
	if sess.LastTrackID != "track-123" {
		t.Errorf("LastTrackID = %q", sess.LastTrackID)
	}
	if sess.LastPositionMs != 42000 {
		t.Errorf("LastPositionMs = %d, want 42000", sess.LastPositionMs)
	}
	if !sess.WasPlaying {
		t.Error("WasPlaying = false, want true")
	}
	if sess.Volume != 1.5 {
		t.Errorf("Volume = %v, want 1.5", sess.Volume)
	}
	if sess.PlayMode != 2 {
		t.Errorf("PlayMode = %d, want 2", sess.PlayMode)
	}
	if sess.RetroIdx != 4 {
		t.Errorf("RetroIdx = %d, want 4", sess.RetroIdx)
	}
	if sess.Chip8Options != "--sf2 nes --gain 3" {
		t.Errorf("Chip8Options = %q", sess.Chip8Options)
	}
}

func TestLoadSessionFallsBackOnInvalidValues(t *testing.T) {
	st := openTestStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLastTrackID:    "track-x",
		store.KeyLastPositionMs: "not-a-number",
		store.KeyWasPlaying:     "no",
		store.KeyVolume:         "loud",
		store.KeyPlayMode:       "nine",
		store.KeyRetroIdx:       "??",
	}); err != nil {
		t.Fatalf("SetSettings: %v", err)
	}

	sess := loadSession(st)
	if sess.LastPositionMs != 0 {
		t.Errorf("LastPositionMs = %d, want 0 fallback", sess.LastPositionMs)
	}
	if sess.WasPlaying {
		t.Error("WasPlaying = true, want false for non-yes value")
	}
	if sess.Volume != -1 {
		t.Errorf("Volume = %v, want -1 fallback sentinel", sess.Volume)
	}
	if sess.PlayMode != 0 || sess.RetroIdx != 0 {
		t.Errorf("PlayMode=%d RetroIdx=%d, want 0/0", sess.PlayMode, sess.RetroIdx)
	}
}

func TestResolveMusicDirExplicitArg(t *testing.T) {
	if got := resolveMusicDir("/custom/music"); got != "/custom/music" {
		t.Errorf("resolveMusicDir = %q, want /custom/music", got)
	}
}

func TestResolveMusicDirDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// No $HOME/Music directory → fall back to current directory.
	if got := resolveMusicDir(""); got != "." {
		t.Errorf("resolveMusicDir(no Music dir) = %q, want .", got)
	}

	// With $HOME/Music present → use it.
	music := filepath.Join(home, "Music")
	if err := os.Mkdir(music, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if got := resolveMusicDir(""); got != music {
		t.Errorf("resolveMusicDir = %q, want %q", got, music)
	}
}

func TestLoadSessionMutedVolumePreserved(t *testing.T) {
	st := openTestStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLastTrackID: "t1",
		store.KeyVolume:      "0",
	}); err != nil {
		t.Fatal(err)
	}
	sess := loadSession(st)
	if sess.Volume != 0 {
		t.Fatalf("muted Volume = %v, want 0 preserved", sess.Volume)
	}
}

func TestLoadSessionRestoresQueueIDs(t *testing.T) {
	st := openTestStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLastTrackID: "track-1",
		store.KeyQueueIDs:    `["a","b","a",""]`,
	}); err != nil {
		t.Fatalf("SetSettings: %v", err)
	}
	sess := loadSession(st)
	want := []string{"a", "b", "a"}
	if len(sess.QueueIDs) != len(want) {
		t.Fatalf("QueueIDs = %v, want %v", sess.QueueIDs, want)
	}
	for i := range want {
		if sess.QueueIDs[i] != want[i] {
			t.Fatalf("QueueIDs = %v, want %v", sess.QueueIDs, want)
		}
	}
}

func TestLoadSessionQueueIDsWithoutLastTrack(t *testing.T) {
	st := openTestStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["x"]`); err != nil {
		t.Fatal(err)
	}
	sess := loadSession(st)
	if len(sess.QueueIDs) != 1 || sess.QueueIDs[0] != "x" {
		t.Fatalf("QueueIDs = %v, want [x]", sess.QueueIDs)
	}
}

func TestLoadSessionMalformedQueueIDs(t *testing.T) {
	st := openTestStore(t)
	for _, raw := range []string{"", "not-json", "{", `["ok"]`} {
		if err := st.SetSetting(store.KeyQueueIDs, raw); err != nil {
			t.Fatal(err)
		}
		sess := loadSession(st)
		switch raw {
		case `["ok"]`:
			if len(sess.QueueIDs) != 1 || sess.QueueIDs[0] != "ok" {
				t.Errorf("raw %q: QueueIDs = %v, want [ok]", raw, sess.QueueIDs)
			}
		default:
			if len(sess.QueueIDs) != 0 {
				t.Errorf("raw %q: QueueIDs = %v, want nil/empty", raw, sess.QueueIDs)
			}
		}
	}
}

func TestParseArgsExportPlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	got := parseArgsFull([]string{"--export-playlist", "Road", "--export-out", "/tmp/road.m3u"}, &out, &errOut)
	if !got.run || got.code != 0 || got.exportPlaylist != "Road" || got.exportOut != "/tmp/road.m3u" {
		t.Fatalf("parseArgsFull = %+v", got)
	}
	// Backwards-compatible wrapper still reports run/no code/dir.
	run, dir, code := parseArgs([]string{"--export-playlist", "Road"}, &out, &errOut)
	if !run || dir != "" || code != 0 {
		t.Fatalf("parseArgs = %v %q %d", run, dir, code)
	}
}

func TestParseArgsExportOutRequiresPlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	got := parseArgsFull([]string{"--export-out", "/tmp/x.m3u"}, &out, &errOut)
	if got.run || got.code == 0 {
		t.Fatalf("export-out without playlist should fail: %+v", got)
	}
	if !strings.Contains(errOut.String(), "--export-playlist") {
		t.Fatalf("error output = %q", errOut.String())
	}
}

func TestParseArgsHelpListsExportOptions(t *testing.T) {
	var out, errOut bytes.Buffer
	code := parseArgsFull([]string{"--help"}, &out, &errOut).code
	if code != 0 {
		t.Fatalf("help code = %d", code)
	}
	if !strings.Contains(out.String(), "--export-playlist") || !strings.Contains(out.String(), "--export-out") {
		t.Fatalf("help missing export options:\n%s", out.String())
	}
}

func TestRunExportPlaylistWritesM3U(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"t1", "t2"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: "Title " + id, Artist: "Art"}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road / Trip")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t1", "t2"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	outPath := filepath.Join(t.TempDir(), "road.m3u")
	var stdout, stderr bytes.Buffer
	if code := runExportPlaylist(st, "Road / Trip", outPath, "", "", 0, false, false, false, &stdout, &stderr); code != 0 {
		t.Fatalf("export code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Exported 2 tracks to "+outPath) {
		t.Fatalf("stdout = %q", stdout.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:0,Art - Title t1\n/music/t1.mp3\n#EXTINF:0,Art - Title t2\n/music/t2.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u =\n%q\nwant\n%q", string(data), want)
	}
}

func TestRunExportPlaylistFavoritesAndMissing(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "f1", Path: "/music/f1.mp3", Title: "Fav"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "f1", 0); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(t.TempDir(), "fav.m3u")
	var stdout, stderr bytes.Buffer
	if code := runExportPlaylist(st, "favorites", outPath, "", "", 0, false, false, false, &stdout, &stderr); code != 0 {
		t.Fatalf("favorites export code = %d stderr=%q", code, stderr.String())
	}
	data, _ := os.ReadFile(outPath)
	if !strings.Contains(string(data), "/music/f1.mp3") {
		t.Fatalf("favorites m3u missing track: %q", string(data))
	}
	stdout.Reset()
	stderr.Reset()
	if code := runExportPlaylist(st, "Missing", outPath, "", "", 0, false, false, false, &stdout, &stderr); code == 0 {
		t.Fatal("missing playlist export should fail")
	}
	if !strings.Contains(stderr.String(), "playlist not found: Missing") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestDefaultExportPathSanitizesName(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	got := defaultExportPath("A/B")
	if !strings.HasSuffix(filepath.ToSlash(got), "/exports/A_B.m3u") {
		t.Fatalf("defaultExportPath = %q", got)
	}
}

func TestParseArgsImportPlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	got := parseArgsFull([]string{"--import-playlist", "/tmp/mix.m3u", "--import-name", "Road"}, &out, &errOut)
	if !got.run || got.code != 0 || got.importPlaylist != "/tmp/mix.m3u" || got.importName != "Road" {
		t.Fatalf("parseArgsFull = %+v", got)
	}
	var out2, errOut2 bytes.Buffer
	bad := parseArgsFull([]string{"--import-name", "X"}, &out2, &errOut2)
	if bad.run || bad.code == 0 {
		t.Fatalf("import-name without playlist should fail: %+v", bad)
	}
	if !strings.Contains(errOut2.String(), "--import-playlist") {
		t.Fatalf("error output = %q", errOut2.String())
	}
	var out3, errOut3 bytes.Buffer
	if code := parseArgsFull([]string{"--help"}, &out3, &errOut3).code; code != 0 || !strings.Contains(out3.String(), "--import-playlist") {
		t.Fatalf("help missing import options, code=%d out=%q", code, out3.String())
	}
}

func TestRunImportPlaylistCreatesPlaylist(t *testing.T) {
	st := openTestStore(t)
	dir := t.TempDir()
	for _, id := range []string{"t1", "t2"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: filepath.Join(dir, id+".mp3"), Title: "T " + id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	m3u := filepath.Join(dir, "Mix.m3u")
	if err := os.WriteFile(m3u, []byte(filepath.Join(dir, "t1.mp3")+"\n"+filepath.Join(dir, "t2.mp3")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := runImportPlaylist(st, m3u, "", false, &stdout, &stderr); code != 0 {
		t.Fatalf("import code=%d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Imported 2 tracks into Mix") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	pl, err := st.GetPlaylistByName("Mix")
	if err != nil {
		t.Fatalf("imported playlist missing: %v", err)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 {
		t.Fatalf("tracks = %d, want 2", len(tracks))
	}
	// Custom name and suffix on conflict.
	stdout.Reset()
	stderr.Reset()
	if code := runImportPlaylist(st, m3u, "Mix", false, &stdout, &stderr); code != 0 {
		t.Fatalf("second import code=%d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "into Mix (2)") {
		t.Fatalf("second stdout = %q", stdout.String())
	}
	// Missing file fails.
	stdout.Reset()
	stderr.Reset()
	if code := runImportPlaylist(st, filepath.Join(dir, "nope.m3u"), "", false, &stdout, &stderr); code == 0 {
		t.Fatal("missing m3u should fail")
	}
	if !strings.Contains(stderr.String(), "read m3u") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestParseArgsListPlaylists(t *testing.T) {
	for _, arg := range []string{"-list-playlists", "--list-playlists"} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull([]string{arg}, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.listPlaylists {
			t.Fatalf("%s: cli = %+v", arg, cli)
		}
	}
	var out, errOut bytes.Buffer
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--list-playlists") {
		t.Fatalf("help missing --list-playlists: %q", out.String())
	}
}

func TestParseArgsListPlaylistsConflict(t *testing.T) {
	for _, args := range [][]string{
		{"--list-playlists", "--export-playlist", "Road"},
		{"--list-playlists", "--import-playlist", "/tmp/mix.m3u"},
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull(args, &out, &errOut)
		if cli.run || cli.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, cli)
		}
		if !strings.Contains(errOut.String(), "--list-playlists") {
			t.Fatalf("%v: stderr = %q", args, errOut.String())
		}
	}
}

func TestRunListPlaylists(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "list.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}, 1); err != nil {
		t.Fatal(err)
	}
	road, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("Empty"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(road.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := runListPlaylists(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	want := "Favorites\t0\nRoad\t1\nEmpty\t0\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestRunListPlaylistsEmptyStore(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	var out, errOut bytes.Buffer
	if code := runListPlaylists(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if out.Len() != 0 {
		t.Fatalf("output = %q, want empty", out.String())
	}
}

func TestParseArgsQueue(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue", "/m/a.mp3", "--queue", "/m/b.flac"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.queuePaths) != 2 || cli.queuePaths[0] != "/m/a.mp3" || cli.queuePaths[1] != "/m/b.flac" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue") {
		t.Fatalf("help missing --queue: %q", out.String())
	}
	for _, args := range [][]string{
		{"--queue", "/m/a.mp3", "--list-playlists"},
		{"--queue", "/m/a.mp3", "--export-playlist", "Road"},
		{"--queue", "/m/a.mp3", "--import-playlist", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
	}
}

func TestRunQueueTracksAppendsAndSkipsExisting(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "queue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "A"},
		{ID: "b", Path: "/m/b.mp3", Title: "B"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	code := runQueueTracks(st, []string{"/m/a.mp3", "/m/b.mp3", "/m/a.mp3"}, false, &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	if out.String() != "Queued 2 tracks\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	ids := parseQueueIDs(raw)
	if strings.Join(ids, ",") != "a,b" {
		t.Fatalf("queue_ids = %v, want a,b", ids)
	}
	// Second run skips the already queued track and appends only new ones.
	out.Reset()
	code = runQueueTracks(st, []string{"/m/a.mp3"}, false, &out, &errOut)
	if code != 0 || out.String() != "Queued 0 tracks\n" {
		t.Fatalf("second run code=%d out=%q", code, out.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if strings.Join(parseQueueIDs(raw), ",") != "a,b" {
		t.Fatalf("queue changed after duplicate run: %v", parseQueueIDs(raw))
	}
}

func TestRunQueueTracksRejectsUnknownPath(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "queue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["a"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueueTracks(st, []string{"/m/a.mp3", "/m/missing.mp3"}, false, &out, &errOut); code != 1 {
		t.Fatalf("missing path code = %d", code)
	}
	if !strings.Contains(errOut.String(), "not in library") {
		t.Fatalf("stderr = %q", errOut.String())
	}
	errOut.Reset()
	if code := runQueueTracks(st, []string{"/m/notes.txt"}, false, &out, &errOut); code != 1 {
		t.Fatalf("non-audio code = %d", code)
	}
	if !strings.Contains(errOut.String(), "not an audio file") {
		t.Fatalf("stderr = %q", errOut.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != `["a"]` {
		t.Fatalf("queue modified by failed run: %q", raw)
	}
}

func TestParseArgsSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--search", "s:miles g:jazz"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.searchQuery != "s:miles g:jazz" || cli.searchQueue != "" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"-search-queue", "t:night"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.searchQueue != "t:night" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	help := out.String()
	if !strings.Contains(help, "--search <query>") || !strings.Contains(help, "--search-queue <query>") {
		t.Fatalf("help missing search options: %q", help)
	}
	for _, args := range [][]string{
		{"--search", "  "},
		{"--search-queue", ""},
		{"--search", "x", "--search-queue", "y"},
		{"--search", "x", "--list-playlists"},
		{"--search", "x", "--export-playlist", "Road"},
		{"--search-queue", "x", "--export-out", "/tmp/x.m3u"},
		{"--search-queue", "x", "--import-playlist", "/tmp/x.m3u"},
		{"--search-queue", "x", "--queue", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestParseArgsSearchJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--search-json", "t:night"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.searchJSON != "t:night" || cli.searchQuery != "" || cli.searchQueue != "" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--search-json <query>") {
		t.Fatalf("help missing --search-json: %q", out.String())
	}
	for _, args := range [][]string{
		{"--search-json", "  "},
		{"--search-json"},
		{"--search-json", "x", "--search", "y"},
		{"--search-json", "x", "--search-queue", "y"},
		{"--search-json", "x", "--export-out", "/tmp/x.m3u"},
		{"--search-json", "x", "--stats"},
		{"--search-json", "x", "--list-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSearchJSON(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "searchjson.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tracks := []library.Track{
		{ID: "n1", Path: "/m/night1.mp3", Title: "Night Train", Artist: "Oscar", AlbumArtist: "Oscar Peterson", Album: "Night", TrackNumber: "1", Year: "1962"},
		{ID: "d1", Path: "/m/day.mp3", Title: "Daylight", Artist: "Other", Album: "Day", TrackNumber: "1", Year: "2000"},
		{ID: "n2", Path: "/m/night2.mp3", Title: "Night and Day", AlbumArtist: "Cole", Album: "Night", TrackNumber: "2", Year: "1960"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runSearchJSON(st, "t:night", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	var got []searchJSONTrack
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %+v", len(got), got)
	}
	// Same order as --search: album artist Cole before Oscar.
	if got[0].ID != "n2" || got[0].Artist != "Cole" || got[0].Title != "Night and Day" || got[0].Album != "Night" || got[0].Path != "/m/night2.mp3" || got[0].Format != "MP3" {
		t.Fatalf("entry 0 = %+v", got[0])
	}
	if got[1].ID != "n1" || got[1].Artist != "Oscar" || got[1].Title != "Night Train" {
		t.Fatalf("entry 1 = %+v", got[1])
	}
	if !strings.Contains(out.String(), `"duration_ms": 0`) {
		t.Fatalf("missing duration_ms field: %s", out.String())
	}
	// No match prints [] and exits 0.
	out.Reset()
	if code := runSearchJSON(st, "zzz", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("no match code=%d out=%q", code, out.String())
	}
}

func TestRunSearchTracksPrintsAndQueues(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "search.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tracks := []library.Track{
		{ID: "n1", Path: "/m/night1.mp3", Title: "Night Train", Artist: "Oscar", AlbumArtist: "Oscar Peterson", Album: "Night", TrackNumber: "1", Year: "1962"},
		{ID: "d1", Path: "/m/day.mp3", Title: "Daylight", Artist: "Other", Album: "Day", TrackNumber: "1", Year: "2000"},
		{ID: "n2", Path: "/m/night2.mp3", Title: "Night and Day", Artist: "Cole", AlbumArtist: "Cole", Album: "Night", TrackNumber: "2", Year: "1960"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	// Title search "night" matches n1 and n2 in default library order
	// (album artist Cole before Oscar).
	if code := runSearchTracks(st, "t:night", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	wantLines := []string{
		"Cole\tNight and Day\t/m/night2.mp3",
		"Oscar\tNight Train\t/m/night1.mp3",
		"Matched 2 tracks",
	}
	if got := strings.Split(strings.TrimRight(out.String(), "\n"), "\n"); strings.Join(got, "|") != strings.Join(wantLines, "|") {
		t.Fatalf("stdout = %q, want %q", got, wantLines)
	}
	// No match still exits 0 and prints the summary.
	out.Reset()
	if code := runSearchTracks(st, "zzz", false, false, "", 0, &out, &errOut); code != 0 || out.String() != "Matched 0 tracks\n" {
		t.Fatalf("no-match code=%d out=%q", code, out.String())
	}
	// Queue mode appends matching IDs in result order; existing IDs are skipped.
	if err := st.SetSetting(store.KeyQueueIDs, `["d1","n2"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSearchTracks(st, "t:night", true, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("queue mode code = %d stderr = %q", code, errOut.String())
	}
	if out.String() != "Queued 1 tracks\n" {
		t.Fatalf("queue stdout = %q", out.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if got := parseQueueIDs(raw); strings.Join(got, ",") != "d1,n2,n1" {
		t.Fatalf("queue ids = %v, want d1,n2,n1", got)
	}
	// A query matching only queued tracks adds nothing.
	out.Reset()
	if code := runSearchTracks(st, "s:cole", true, false, "", 0, &out, &errOut); code != 0 || out.String() != "Queued 0 tracks\n" {
		t.Fatalf("all-queued code=%d out=%q", code, out.String())
	}
}

func TestParseArgsStatsAndExportQueue(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--stats"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.stats {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"-export-queue", "/tmp/q.m3u"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.exportQueue != "/tmp/q.m3u" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	help := out.String()
	if !strings.Contains(help, "--stats") || !strings.Contains(help, "--export-queue <path>") {
		t.Fatalf("help missing new options: %q", help)
	}
	for _, args := range [][]string{
		{"--stats", "--list-playlists"},
		{"--stats", "--search", "x"},
		{"--stats", "--export-queue", "/tmp/q.m3u"},
		{"--export-queue", "  "},
		{"--export-queue", "/tmp/q.m3u", "--list-playlists"},
		{"--export-queue", "/tmp/q.m3u", "--search-queue", "x"},
		{"--export-queue", "/tmp/q.m3u", "--queue", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunStatsPrintsSummary(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "A", Duration: 3600 * time.Second, FileFormat: "MP3"},
		{ID: "b", Path: "/m/b.flac", Title: "B", Duration: 3600 * time.Second, FileFormat: "FLAC"},
		{ID: "c", Path: "/m/c.mp3", Title: "C", Duration: 2*time.Minute + 3*time.Second, FileFormat: "MP3"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.CreatePlaylist("Mix"); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("a"); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("b"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runStats(st, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	want := "Tracks: 3\nTotal size: \nTotal duration: 2:02:03\nCompletion: 98.3%\nFormats: FLAC 1, MP3 2\nPlaylists: 1\nPlay history entries: 2\nFavorites: 0\nPlay log entries: 2\nRated: 0/3\nRating distribution: 5★ 0, 4★ 0, 3★ 0, 2★ 0, 1★ 0, 0★ 3\nResume positions: 0\n"
	if out.String() != want {
		t.Fatalf("stats = %q, want %q", out.String(), want)
	}
	// Empty library prints zero values and "-" for formats.
	st2, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st2.Close() }()
	out.Reset()
	if code := runStats(st2, &out, &errOut); code != 0 {
		t.Fatalf("empty code = %d", code)
	}
	if !strings.Contains(out.String(), "Tracks: 0\nTotal size: \nTotal duration: 0:00:00\nCompletion: 0.0%\nFormats: -\n") || !strings.Contains(out.String(), "Rated: 0/0\nRating distribution: 5★ 0, 4★ 0, 3★ 0, 2★ 0, 1★ 0, 0★ 0\nResume positions: 0\n") {
		t.Fatalf("empty stats = %q", out.String())
	}
}

func TestRunExportQueueWritesM3UInQueueOrder(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["b","gone","a"]`); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "queue.m3u")
	var out, errOut bytes.Buffer
	if code := runExportQueue(st, path, "", false, false, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	if out.String() != "Exported 2 tracks to "+path+"\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "#EXTM3U\n") {
		t.Fatalf("m3u missing header: %q", text)
	}
	if strings.Index(text, "/m/b.mp3") > strings.Index(text, "/m/a.mp3") {
		t.Fatalf("m3u order wrong: %q", text)
	}
	if strings.Contains(text, "gone") {
		t.Fatalf("missing track listed: %q", text)
	}
	// Empty queue writes a header-only file and succeeds.
	empty := filepath.Join(t.TempDir(), "empty.m3u")
	if err := st.SetSetting(store.KeyQueueIDs, ""); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runExportQueue(st, empty, "", false, false, "", 0, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+empty+"\n" {
		t.Fatalf("empty queue code=%d out=%q", code, out.String())
	}
	data, err = os.ReadFile(empty)
	if err != nil || strings.TrimSpace(string(data)) != "#EXTM3U" {
		t.Fatalf("empty m3u = %q err=%v", data, err)
	}
	// Unwritable path fails with a readable error (parent is a regular file).
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := runExportQueue(st, filepath.Join(blocker, "x.m3u"), "", false, false, "", 0, false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("unwritable path code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsSearchExport(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--search", "s:cole", "--export-out", "/tmp/a.m3u"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.searchQuery != "s:cole" || cli.exportOut != "/tmp/a.m3u" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "output path for --export-playlist, --search, --list-tracks, --list-favorites or --missing-files") {
		t.Fatalf("help missing updated --export-out description: %q", out.String())
	}
	// --export-out alone or with --search-queue (no --search) still fails.
	for _, args := range [][]string{
		{"--export-out", "/tmp/a.m3u"},
		{"--search-queue", "x", "--export-out", "/tmp/a.m3u"},
		{"--export-out", "  ", "--search", "x"},
		{"--search", "x", "--export-out", "/tmp/a.m3u", "--export-playlist", "Road"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
	}
}

func TestRunSearchExportWritesMatchingM3U(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "se.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tracks := []library.Track{
		{ID: "n1", Path: "/m/night.mp3", Title: "Night Train", Artist: "Oscar", AlbumArtist: "Oscar", Album: "Night", TrackNumber: "2"},
		{ID: "d1", Path: "/m/day.mp3", Title: "Daylight", Artist: "Other", Album: "Day", TrackNumber: "1"},
		{ID: "n2", Path: "/m/night2.mp3", Title: "Night and Day", Artist: "Cole", AlbumArtist: "Cole", Album: "Night", TrackNumber: "1"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(t.TempDir(), "night.m3u")
	var out, errOut bytes.Buffer
	if code := runSearchExport(st, "t:night", path, false, false, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	if out.String() != "Exported 2 tracks to "+path+"\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "#EXTM3U\n") {
		t.Fatalf("missing header: %q", text)
	}
	// Library order: Cole before Oscar.
	if strings.Index(text, "/m/night2.mp3") > strings.Index(text, "/m/night.mp3") {
		t.Fatalf("export order wrong: %q", text)
	}
	if strings.Contains(text, "/m/day.mp3") {
		t.Fatalf("non-matching track exported: %q", text)
	}
	// No matches: header-only file, exit 0.
	empty := filepath.Join(t.TempDir(), "none.m3u")
	out.Reset()
	if code := runSearchExport(st, "zzz", empty, false, false, "", 0, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+empty+"\n" {
		t.Fatalf("no-match code=%d out=%q", code, out.String())
	}
	data, err = os.ReadFile(empty)
	if err != nil || strings.TrimSpace(string(data)) != "#EXTM3U" {
		t.Fatalf("empty export = %q err=%v", data, err)
	}
	// Unwritable destination fails with a readable error.
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSearchExport(st, "t:night", filepath.Join(blocker, "x.m3u"), false, false, "", 0, false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("unwritable code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsRenameAndDeletePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--rename-playlist", "Road", "--rename-to", "Highway"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.renamePlaylist != "Road" || cli.renameTo != "Highway" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"-delete-playlist", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.deletePlaylist != "Road" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	help := out.String()
	for _, want := range []string{"--rename-playlist <name>", "--rename-to <name>", "--delete-playlist <name>"} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing %q: %q", want, help)
		}
	}
	for _, args := range [][]string{
		{"--rename-to", "X"},
		{"--rename-playlist", "Road"},
		{"--rename-playlist", "  ", "--rename-to", "X"},
		{"--rename-playlist", "Road", "--rename-to", " "},
		{"--delete-playlist", ""},
		{"--delete-playlist", "  "},
		{"--rename-playlist", "Road", "--rename-to", "X", "--list-playlists"},
		{"--delete-playlist", "Road", "--list-playlists"},
		{"--delete-playlist", "Road", "--rename-playlist", "A", "--rename-to", "B"},
		{"--delete-playlist", "Road", "--search", "x"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunRenamePlaylist(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if _, err := st.CreatePlaylist("Road"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runRenamePlaylist(st, "Road", "Highway", false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	if out.String() != "Renamed Road to Highway\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	if _, err := st.GetPlaylistByName("Highway"); err != nil {
		t.Fatalf("renamed playlist missing: %v", err)
	}
	if _, err := st.GetPlaylistByName("Road"); err == nil {
		t.Fatal("old name still present")
	}
	// Missing playlist fails.
	out.Reset()
	if code := runRenamePlaylist(st, "Missing", "X", false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d", code)
	}
	// Favorites cannot be renamed (old or target).
	errOut.Reset()
	if code := runRenamePlaylist(st, "favorites", "Mine", false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("favorites source code=%d", code)
	}
	errOut.Reset()
	if code := runRenamePlaylist(st, "Highway", "favorites", false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("favorites target code=%d", code)
	}
	if _, err := st.GetPlaylistByName("Highway"); err != nil {
		t.Fatalf("Highway changed after rejected rename: %v", err)
	}
}

func TestRunDeletePlaylist(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "d.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runDeletePlaylist(st, "Road", false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	if out.String() != "Deleted playlist Road\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	if _, err := st.GetPlaylistByName("Road"); err == nil {
		t.Fatal("playlist still present after delete")
	}
	if tracks, _ := st.GetPlaylistTracks(pl.ID); len(tracks) != 0 {
		t.Fatalf("orphaned tracks remain: %v", tracks)
	}
	// Missing and favorites fail without touching data.
	out.Reset()
	errOut.Reset()
	if code := runDeletePlaylist(st, "Road", false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d", code)
	}
	errOut.Reset()
	if code := runDeletePlaylist(st, "favorites", false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("favorites code=%d", code)
	}
}

func TestParseArgsImportQueue(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--import-queue", "/tmp/q.m3u"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.importQueue != "/tmp/q.m3u" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--import-queue <path>") {
		t.Fatalf("help missing --import-queue: %q", out.String())
	}
	for _, args := range [][]string{
		{"--import-queue", "  "},
		{"--import-queue", "/tmp/q.m3u", "--list-playlists"},
		{"--import-queue", "/tmp/q.m3u", "--export-queue", "/tmp/out.m3u"},
		{"--import-queue", "/tmp/q.m3u", "--queue", "/m/a.mp3"},
		{"--import-queue", "/tmp/q.m3u", "--search", "x"},
		{"--import-queue", "/tmp/q.m3u", "--delete-playlist", "Road"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunImportQueueFromM3U(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "iq.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	m3u := filepath.Join(dir, "q.m3u")
	content := "#EXTM3U\n#EXTINF:1,Beta\n/m/b.mp3\n#EXTINF:1,Missing\n/m/missing.mp3\n#EXTINF:1,Alpha\n/m/a.mp3\n/m/b.mp3\n"
	if err := os.WriteFile(m3u, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runImportQueue(st, m3u, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	if out.String() != "Queued 2 tracks\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if got := strings.Join(parseQueueIDs(raw), ","); got != "b,a" {
		t.Fatalf("queue ids = %q, want b,a", got)
	}
	// Re-importing skips everything already queued.
	out.Reset()
	if code := runImportQueue(st, m3u, false, &out, &errOut); code != 0 || out.String() != "Queued 0 tracks\n" {
		t.Fatalf("reimport code=%d out=%q", code, out.String())
	}
	// Relative paths resolve against the M3U directory.
	if err := os.WriteFile(filepath.Join(dir, "rel.mp3"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	relDir := t.TempDir()
	relM3U := filepath.Join(relDir, "rel.m3u")
	if err := os.WriteFile(relM3U, []byte("#EXTM3U\n../"+filepath.Base(dir)+"/rel.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A relative path pointing at a library track matches after resolution.
	if err := st.UpsertTrack(library.Track{ID: "r", Path: filepath.Join(dir, "rel.mp3"), Title: "Rel"}, 3); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportQueue(st, relM3U, false, &out, &errOut); code != 0 || out.String() != "Queued 1 tracks\n" {
		t.Fatalf("relative import code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Missing file fails and leaves the queue unchanged.
	rawBefore, _ := st.GetSetting(store.KeyQueueIDs)
	errOut.Reset()
	if code := runImportQueue(st, filepath.Join(dir, "nope.m3u"), false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("missing file code=%d", code)
	}
	rawAfter, _ := st.GetSetting(store.KeyQueueIDs)
	if rawBefore != rawAfter {
		t.Fatalf("queue changed after failed import: %q -> %q", rawBefore, rawAfter)
	}
}

func TestParseArgsSync(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--sync"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.syncLibrary {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--sync", "/music/lib"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.syncLibrary || cli.musicDir != "/music/lib" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--sync") {
		t.Fatalf("help missing --sync: %q", out.String())
	}
	for _, args := range [][]string{
		{"--sync", "--list-playlists"},
		{"--sync", "--stats"},
		{"--sync", "--search", "x"},
		{"--sync", "--queue", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunSyncSummarisesAndPrunes(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	dir := t.TempDir()
	// A track whose file does not exist on disk gets pruned by a sync of an
	// empty-but-existing directory.
	if err := st.UpsertTrack(library.Track{ID: "gone", Path: filepath.Join(dir, "gone.mp3"), Title: "Gone"}, 1); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runSync(st, dir, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr = %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Synced 0 tracks (0 added, 0 updated, 1 removed)") {
		t.Fatalf("stdout = %q", out.String())
	}
	if tracks, _ := st.AllTracks(); len(tracks) != 0 {
		t.Fatalf("tracks after prune = %v", tracks)
	}
	// Missing directory and non-directory root fail without touching data.
	errOut.Reset()
	if code := runSync(st, filepath.Join(dir, "nope"), false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("missing dir code=%d", code)
	}
	fileRoot := filepath.Join(dir, "file.mp3")
	if err := os.WriteFile(fileRoot, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := runSync(st, fileRoot, false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("file root code=%d", code)
	}
}

func TestParseArgsPlaylistTracks(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--playlist-tracks", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistTracks != "Road" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--playlist-add", "Road", "--track", "/m/a.mp3", "--track", "/m/b.mp3"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistAdd != "Road" || len(cli.playlistTrackPaths) != 2 {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--playlist-remove", "Road", "--track", "/m/a.mp3"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistRemove != "Road" || len(cli.playlistTrackPaths) != 1 {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--playlist-tracks <name>", "--playlist-add <name>", "--playlist-remove <name>", "--track <path>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q: %q", want, out.String())
		}
	}
	for _, args := range [][]string{
		{"--playlist-tracks", "  "},
		{"--playlist-tracks", "Road", "--list-playlists"},
		{"--playlist-tracks", "Road", "--playlist-add", "Other", "--track", "/m/a.mp3"},
		{"--playlist-add", "Road"},
		{"--playlist-add", "  ", "--track", "/m/a.mp3"},
		{"--playlist-remove", "Road"},
		{"--playlist-remove", "  ", "--track", "/m/a.mp3"},
		{"--playlist-add", "Road", "--playlist-remove", "Other", "--track", "/m/a.mp3"},
		{"--track", "/m/a.mp3"},
		{"--playlist-add", "Road", "--track", "/m/a.mp3", "--search", "x"},
		{"--playlist-remove", "Road", "--track", "/m/a.mp3", "--sync"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func seedPlaylistCLIStore(t *testing.T) (*store.Store, store.Playlist) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "pl.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma", AlbumArtist: "Comp Artist"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	return st, pl
}

func TestRunPlaylistTracksPrintsRows(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runPlaylistTracks(st, "Road", "", "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("empty code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "0 tracks\n" {
		t.Fatalf("empty stdout = %q", out.String())
	}
	for _, id := range []string{"a", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runPlaylistTracks(st, "Road", "", "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	want := "X\tAlpha\t/m/a.mp3\nComp Artist\tGamma\t/m/c.mp3\n2 tracks\n"
	if out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}
	// Missing playlist fails with a readable error.
	errOut.Reset()
	if code := runPlaylistTracks(st, "Nope", "", "", "", 0, false, false, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
}

func TestRunPlaylistAddRemoveTracks(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runPlaylistAddTracks(st, "Road", []string{"/m/a.mp3", "/m/b.mp3", "/m/a.mp3"}, false, &out, &errOut); code != 0 {
		t.Fatalf("add code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Added 2 tracks to Road\n" {
		t.Fatalf("add stdout = %q", out.String())
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 || tracks[0].ID != "a" || tracks[1].ID != "b" {
		t.Fatalf("playlist after add = %v", tracks)
	}
	out.Reset()
	if code := runPlaylistAddTracks(st, "Road", []string{"/m/a.mp3"}, false, &out, &errOut); code != 0 || out.String() != "Added 0 tracks to Road\n" {
		t.Fatalf("readd code=%d out=%q", code, out.String())
	}
	// Invalid path aborts before any write.
	out.Reset()
	errOut.Reset()
	if code := runPlaylistAddTracks(st, "Road", []string{"/m/c.mp3", "/m/unknown.mp3"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown code=%d stderr=%q", code, errOut.String())
	}
	if tracks, _ := st.GetPlaylistTracks(pl.ID); len(tracks) != 2 {
		t.Fatalf("playlist modified by failed add: %v", tracks)
	}
	errOut.Reset()
	if code := runPlaylistAddTracks(st, "Road", []string{"/m/notes.txt"}, false, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "not an audio file") {
		t.Fatalf("non-audio code=%d stderr=%q", code, errOut.String())
	}
	// Remove existing and an existing-library track that is not in the playlist.
	out.Reset()
	if code := runPlaylistRemoveTracks(st, "Road", []string{"/m/a.mp3", "/m/c.mp3"}, false, &out, &errOut); code != 0 {
		t.Fatalf("remove code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 1 tracks from Road\n" {
		t.Fatalf("remove stdout = %q", out.String())
	}
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 1 || tracks[0].ID != "b" {
		t.Fatalf("playlist after remove = %v", tracks)
	}
	// Failed removal leaves the playlist unchanged.
	errOut.Reset()
	if code := runPlaylistRemoveTracks(st, "Road", []string{"/m/b.mp3", "/m/unknown.mp3"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("remove unknown code=%d", code)
	}
	if tracks, _ := st.GetPlaylistTracks(pl.ID); len(tracks) != 1 || tracks[0].ID != "b" {
		t.Fatalf("playlist modified by failed remove: %v", tracks)
	}
	// Favorites is addressable and adding/removing works on it too.
	out.Reset()
	if code := runPlaylistAddTracks(st, "favorites", []string{"/m/c.mp3"}, false, &out, &errOut); code != 0 || out.String() != "Added 1 tracks to favorites\n" {
		t.Fatalf("favorites add code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runPlaylistRemoveTracks(st, "Favorites", []string{"/m/c.mp3"}, false, &out, &errOut); code != 0 || out.String() != "Removed 1 tracks from favorites\n" {
		t.Fatalf("favorites remove code=%d out=%q", code, out.String())
	}
}

func TestParseArgsHistoryAndTopPlayed(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--history"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.history || cli.topPlayed {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--top-played"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.topPlayed || cli.history {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--history", "--export-out", "/tmp/h.m3u"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.history || cli.exportOut != "/tmp/h.m3u" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--top-played", "--export-out", "/tmp/t.m3u"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.topPlayed || cli.exportOut != "/tmp/t.m3u" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--history", "--top-played"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q: %q", want, out.String())
		}
	}
	for _, args := range [][]string{
		{"--history", "--top-played"},
		{"--history", "--stats"},
		{"--top-played", "--list-playlists"},
		{"--history", "--search", "x"},
		{"--top-played", "--export-playlist", "Road"},
		{"--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunHistoryPrintsAndExports(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Empty history.
	if code := runHistory(st, "", "", "", 0, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("empty code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "0 history entries\n" {
		t.Fatalf("empty stdout = %q", out.String())
	}
	// Earlier play of b, then newer play of a.
	t1 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := st.RecordPlayAt("b", t1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", t1.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runHistory(st, "", "", "", 0, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	want := "X\tAlpha\t/m/a.mp3\t" + t1.Add(time.Hour).Format(time.RFC3339) + "\n" +
		"Y\tBeta\t/m/b.mp3\t" + t1.Format(time.RFC3339) + "\n" +
		"2 history entries\n"
	if out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}
	// Export to M3U in the same (newest-first) order.
	path := filepath.Join(t.TempDir(), "h.m3u")
	out.Reset()
	if code := runHistory(st, path, "", "", 0, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("export code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 2 tracks to "+path+"\n" {
		t.Fatalf("export stdout = %q", out.String())
	}
	paths, err := library.ParseM3U(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || paths[0] != "/m/a.mp3" || paths[1] != "/m/b.mp3" {
		t.Fatalf("exported paths = %v", paths)
	}
	// Empty history export writes a header-only file.
	empty := openTestStore(t)
	emptyPath := filepath.Join(t.TempDir(), "empty.m3u")
	out.Reset()
	if code := runHistory(empty, emptyPath, "", "", 0, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+emptyPath+"\n" {
		t.Fatalf("empty export code=%d out=%q", code, out.String())
	}
}

func TestRunTopPlayedPrintsAndExports(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runTopPlayed(st, "", "", "", 0, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "0 tracks\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		if err := st.RecordPlayAt("a", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := st.RecordPlayAt("c", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runTopPlayed(st, "", "", "", 0, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	want := "X\tAlpha\t/m/a.mp3\t5\nComp Artist\tGamma\t/m/c.mp3\t2\n2 tracks\n"
	if out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}
	path := filepath.Join(t.TempDir(), "t.m3u")
	out.Reset()
	if code := runTopPlayed(st, path, "", "", 0, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+path+"\n" {
		t.Fatalf("export code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	paths, err := library.ParseM3U(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || paths[0] != "/m/a.mp3" || paths[1] != "/m/c.mp3" {
		t.Fatalf("exported paths = %v", paths)
	}
}

func TestParseArgsSortAndCopyPlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--sort-playlist", "Road", "--sort-by", "title"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.sortPlaylist != "Road" || cli.sortBy != "title" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--copy-playlist", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.copyPlaylist != "Road" || cli.copyTo != "" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--copy-playlist", "Road", "--copy-to", "Backup"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.copyTo != "Backup" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--sort-playlist <name>", "--sort-by <field>", "--copy-playlist <name>", "--copy-to <name>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q: %q", want, out.String())
		}
	}
	for _, args := range [][]string{
		{"--sort-playlist", "Road", "--sort-by", "nope"},
		{"--sort-playlist", "Road", "--sort-by", "  "},
		{"--sort-playlist", "Road"},
		{"--sort-by", "title"},
		{"--sort-playlist", "  ", "--sort-by", "title"},
		{"--copy-playlist", "  "},
		{"--copy-to", "X"},
		{"--copy-playlist", "Road", "--copy-to", "  "},
		{"--sort-playlist", "Road", "--sort-by", "title", "--stats"},
		{"--copy-playlist", "Road", "--list-playlists"},
		{"--sort-playlist", "Road", "--sort-by", "title", "--copy-playlist", "Road"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunSortPlaylist(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	// Empty playlist: prints 0 tracks without touching the DB.
	var out, errOut bytes.Buffer
	if code := runSortPlaylist(st, "Road", "title", false, &out, &errOut); code != 0 || out.String() != "Sorted 0 tracks in Road by title\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Add tracks in B, C, A order with years 2020, 1999, 2010.
	for i, id := range []string{"b", "c", "a"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Title sort: Alpha (a), Beta (b), Gamma (c).
	out.Reset()
	if code := runSortPlaylist(st, "Road", "title", false, &out, &errOut); code != 0 || out.String() != "Sorted 3 tracks in Road by title\n" {
		t.Fatalf("title sort code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 3 || tracks[0].ID != "a" || tracks[1].ID != "b" || tracks[2].ID != "c" {
		t.Fatalf("tracks after title sort = %v", tracks)
	}
	// Year sort: missing years sort last; c has no year so remains last after a(2010), b(2020).
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Year: "2010"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y", Year: "2020"}, 2); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSortPlaylist(st, "Road", "year", false, &out, &errOut); code != 0 || out.String() != "Sorted 3 tracks in Road by year\n" {
		t.Fatalf("year sort code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 3 || tracks[0].ID != "b" || tracks[1].ID != "a" || tracks[2].ID != "c" {
		t.Fatalf("tracks after year sort = %v", tracks)
	}
	// Missing playlist fails.
	errOut.Reset()
	if code := runSortPlaylist(st, "Nope", "title", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing playlist code=%d stderr=%q", code, errOut.String())
	}
}

func TestRunCopyPlaylist(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	for i, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runCopyPlaylist(st, "Road", "", false, &out, &errOut); code != 0 || out.String() != "Copied Road to Road (copy)\n" {
		t.Fatalf("default copy code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	cp, err := st.GetPlaylistByName("Road (copy)")
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ := st.GetPlaylistTracks(cp.ID)
	if len(tracks) != 2 || tracks[0].ID != "a" || tracks[1].ID != "b" {
		t.Fatalf("copy tracks = %v", tracks)
	}
	// Second default copy gets "(copy 2)".
	out.Reset()
	if code := runCopyPlaylist(st, "Road", "", false, &out, &errOut); code != 0 || out.String() != "Copied Road to Road (copy 2)\n" {
		t.Fatalf("second copy code=%d out=%q", code, out.String())
	}
	// Explicit name, then duplicate explicit name gets a numeric suffix.
	out.Reset()
	if code := runCopyPlaylist(st, "Road", "Backup", false, &out, &errOut); code != 0 || out.String() != "Copied Road to Backup\n" {
		t.Fatalf("named copy code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runCopyPlaylist(st, "Road", "Backup", false, &out, &errOut); code != 0 || out.String() != "Copied Road to Backup (2)\n" {
		t.Fatalf("dup named copy code=%d out=%q", code, out.String())
	}
	// Favorites is addressable once the built-in row exists.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runCopyPlaylist(st, "favorites", "", false, &out, &errOut); code != 0 {
		t.Fatalf("favorites copy code=%d stderr=%q", code, errOut.String())
	}
	if !strings.HasPrefix(out.String(), "Copied favorites to Favorites (copy)") {
		t.Fatalf("favorites copy out = %q", out.String())
	}
	// Missing playlist fails without creating anything.
	before, _ := st.GetPlaylists()
	errOut.Reset()
	if code := runCopyPlaylist(st, "Nope", "", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing copy code=%d stderr=%q", code, errOut.String())
	}
	after, _ := st.GetPlaylists()
	if len(before) != len(after) {
		t.Fatalf("failed copy changed playlist count: %d -> %d", len(before), len(after))
	}
}

func TestParseArgsMergePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--merge-playlist", "A", "--into-playlist", "B"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.mergePlaylist != "A" || cli.intoPlaylist != "B" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--merge-playlist <name>", "--into-playlist <name>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q: %q", want, out.String())
		}
	}
	for _, args := range [][]string{
		{"--merge-playlist", "A"},
		{"--into-playlist", "B"},
		{"--merge-playlist", "  ", "--into-playlist", "B"},
		{"--merge-playlist", "A", "--into-playlist", "  "},
		{"--merge-playlist", "A", "--into-playlist", "a"},
		{"--merge-playlist", "A", "--into-playlist", "A"},
		{"--merge-playlist", "A", "--into-playlist", "B", "--stats"},
		{"--merge-playlist", "A", "--into-playlist", "B", "--list-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunMergePlaylist(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	src, err := st.CreatePlaylist("Source")
	if err != nil {
		t.Fatal(err)
	}
	dst, err := st.CreatePlaylist("Target")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(src.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(dst.ID, "b", 0); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runMergePlaylist(st, "Source", "Target", "", "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("merge code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Merged 2 tracks into Target\n" {
		t.Fatalf("merge out = %q", out.String())
	}
	tracks, _ := st.GetPlaylistTracks(dst.ID)
	if len(tracks) != 3 || tracks[0].ID != "b" || tracks[1].ID != "a" || tracks[2].ID != "c" {
		t.Fatalf("target tracks = %v", tracks)
	}
	// Merging again is a no-op.
	out.Reset()
	if code := runMergePlaylist(st, "Source", "Target", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Merged 0 tracks into Target\n" {
		t.Fatalf("remerge code=%d out=%q", code, out.String())
	}
	// Destination does not exist: created with all source tracks.
	out.Reset()
	if code := runMergePlaylist(st, "Source", "Brand New", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Merged 3 tracks into Brand New\n" {
		t.Fatalf("new dst code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	created, err := st.GetPlaylistByName("Brand New")
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ = st.GetPlaylistTracks(created.ID)
	if len(tracks) != 3 || tracks[0].ID != "a" || tracks[1].ID != "b" || tracks[2].ID != "c" {
		t.Fatalf("created tracks = %v", tracks)
	}
	// A second merge into the now-existing destination goes into it and
	// skips everything already present.
	out.Reset()
	if code := runMergePlaylist(st, "Source", "Brand New", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Merged 0 tracks into Brand New\n" {
		t.Fatalf("second merge code=%d out=%q", code, out.String())
	}
	// Merge into favorites.
	out.Reset()
	if code := runMergePlaylist(st, "Source", "favorites", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Merged 3 tracks into favorites\n" {
		t.Fatalf("favorites merge code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if tracks, _ := st.GetPlaylistTracks(store.FavoritesPlaylistID); len(tracks) != 3 {
		t.Fatalf("favorites tracks = %v", tracks)
	}
	// Empty source: prints 0 and leaves the destination unchanged.
	empty, _ := st.CreatePlaylist("Empty")
	_ = empty
	before, _ := st.GetPlaylistTracks(dst.ID)
	out.Reset()
	if code := runMergePlaylist(st, "Empty", "Target", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Merged 0 tracks into Target\n" {
		t.Fatalf("empty merge code=%d out=%q", code, out.String())
	}
	after, _ := st.GetPlaylistTracks(dst.ID)
	if len(before) != len(after) {
		t.Fatalf("empty merge changed target: %d -> %d", len(before), len(after))
	}
	// Missing source fails without touching the destination.
	errOut.Reset()
	if code := runMergePlaylist(st, "Nope", "Target", "", "", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing source code=%d stderr=%q", code, errOut.String())
	}
	if tracks, _ := st.GetPlaylistTracks(dst.ID); len(tracks) != len(before) {
		t.Fatalf("failed merge changed target: %v", tracks)
	}
}

func TestParseArgsExportAllPlaylists(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--export-all-playlists", "--export-dir", "/tmp/out"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.exportAllPlaylists || cli.exportDir != "/tmp/out" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--export-all-playlists"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.exportAllPlaylists || cli.exportDir != "" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--export-all-playlists", "--export-dir <dir>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q: %q", want, out.String())
		}
	}
	for _, args := range [][]string{
		{"--export-dir", "/tmp/out"},
		{"--export-all-playlists", "--export-dir", "  "},
		{"--export-all-playlists", "--stats"},
		{"--export-all-playlists", "--list-playlists"},
		{"--export-all-playlists", "--export-dir", "/tmp/o", "--search", "x"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunExportAllPlaylists(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(road.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(road.ID, "b", 1); err != nil {
		t.Fatal(err)
	}
	late, err := st.CreatePlaylist("Late Night")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(late.ID, "c", 0); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runExportAllPlaylists(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 3 playlists to "+dir+"\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	for _, name := range []string{"Favorites.m3u", "Road.m3u", "Late Night.m3u"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing export %s: %v", name, err)
		}
	}
	paths, err := library.ParseM3U(filepath.Join(dir, "Road.m3u"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || paths[0] != "/m/a.mp3" || paths[1] != "/m/b.mp3" {
		t.Fatalf("Road export paths = %v", paths)
	}
	// Second identical run reuses unchanged files (no -2 copies); changing
	// one playlist produces a suffixed copy only for it.
	if err := os.WriteFile(filepath.Join(dir, "Road.m3u"), []byte("#EXTM3U\n#EXTINF:0,Y - Old\n/m/old.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runExportAllPlaylists(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("second code=%d stderr=%q", code, errOut.String())
	}
	for _, name := range []string{"Road-2.m3u"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing suffixed export %s: %v", name, err)
		}
	}
	for _, name := range []string{"Favorites-2.m3u", "Late Night-2.m3u"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("unchanged export should not create %s", name)
		}
	}
	// Empty database prints 0.
	empty := openTestStore(t)
	out.Reset()
	if code := runExportAllPlaylists(empty, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 playlists to "+dir+"\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
}

func TestParseArgsImportAllPlaylists(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--import-all-playlists", "/tmp/in"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.importAllPlaylists != "/tmp/in" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--import-all-playlists <dir>") {
		t.Fatalf("help missing flag: %q", out.String())
	}
	for _, args := range [][]string{
		{"--import-all-playlists"},
		{"--import-all-playlists", "  "},
		{"--import-all-playlists", "/tmp/in", "--stats"},
		{"--import-all-playlists", "/tmp/in", "--export-all-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code == 0 {
			t.Fatalf("%v: expected failure, got %+v", args, got)
		}
		if e.Len() == 0 {
			t.Fatalf("%v: expected readable error on stderr", args)
		}
	}
}

func TestRunImportAllPlaylists(t *testing.T) {
	src, road := seedPlaylistCLIStore(t)
	if err := src.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := src.AddTrackToPlaylist(road.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runExportAllPlaylists(src, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("export code=%d stderr=%q", code, errOut.String())
	}
	// Non-m3u and directories are ignored.
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested.m3u"), 0o755); err != nil {
		t.Fatal(err)
	}
	dst := openTestStore(t)
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y"},
	} {
		if err := dst.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runImportAllPlaylists(dst, dir, "", false, &out, &errOut); code != 0 {
		t.Fatalf("import code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Imported 2 playlists (1 tracks)\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	pls, err := dst.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]store.Playlist{}
	for _, pl := range pls {
		byName[pl.Name] = pl
	}
	got, ok := byName["Road"]
	if !ok {
		t.Fatalf("missing Road playlist: %v", pls)
	}
	tracks, err := dst.GetPlaylistTracks(got.ID)
	if err != nil || len(tracks) != 1 || tracks[0].Path != "/m/a.mp3" {
		t.Fatalf("Road tracks = %v err=%v", tracks, err)
	}
	// Re-importing into the same store creates suffixed copies.
	out.Reset()
	if code := runImportAllPlaylists(dst, dir, "", false, &out, &errOut); code != 0 {
		t.Fatalf("reimport code=%d stderr=%q", code, errOut.String())
	}
	pls, _ = dst.GetPlaylists()
	found := false
	for _, pl := range pls {
		if strings.HasPrefix(pl.Name, "Road (2)") {
			found = true
		}
	}
	if !found {
		t.Fatalf("re-import did not suffix duplicate: %v", pls)
	}
	// Empty directory.
	empty := t.TempDir()
	out.Reset()
	if code := runImportAllPlaylists(dst, empty, "", false, &out, &errOut); code != 0 || out.String() != "Imported 0 playlists (0 tracks)\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
	// Errors: missing dir, file path, bad m3u.
	errOut.Reset()
	if code := runImportAllPlaylists(dst, filepath.Join(dir, "nope"), "", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing dir code=%d", code)
	}
	errOut.Reset()
	if code := runImportAllPlaylists(dst, filepath.Join(dir, "notes.txt"), "", false, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "not a directory") {
		t.Fatalf("file path code=%d stderr=%q", code, errOut.String())
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "Broken.m3u"), []byte(strings.Repeat("x", 1024*1024+1)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := runImportAllPlaylists(dst, bad, "", false, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "read m3u Broken.m3u") {
		t.Fatalf("bad m3u code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsClearStateCommands(t *testing.T) {
	for name, check := range map[string]func(cliArgs) bool{
		"clear-queue":   func(c cliArgs) bool { return c.clearQueue && !c.clearHistory && !c.clearStats },
		"clear-history": func(c cliArgs) bool { return c.clearHistory && !c.clearQueue && !c.clearStats },
		"clear-stats":   func(c cliArgs) bool { return c.clearStats && !c.clearQueue && !c.clearHistory },
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull([]string{"--" + name}, &out, &errOut)
		if !cli.run || cli.code != 0 || !check(cli) {
			t.Fatalf("%s: cli = %+v", name, cli)
		}
	}
	var out, errOut bytes.Buffer
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--clear-queue", "--clear-history", "--clear-stats"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--clear-queue", "--clear-history"},
		{"--clear-queue", "--clear-stats"},
		{"--clear-history", "--clear-stats"},
		{"--clear-stats", "--stats"},
		{"--clear-queue", "--history"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunClearStateCommands(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("a"); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("b"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Clear queue only: history and stats stay.
	if code := runClearQueue(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 queued tracks\n" {
		t.Fatalf("clear queue code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != "[]" {
		t.Fatalf("queue setting = %q, want []", raw)
	}
	if n, _ := st.HistoryCount(); n != 2 {
		t.Fatalf("history count after clear queue = %d, want 2", n)
	}
	if top, _ := st.TopPlayedTracks(0); len(top) != 2 {
		t.Fatalf("stats after clear queue = %d, want 2", len(top))
	}
	if out.Reset(); runClearQueue(st, false, &out, &errOut) != 0 || out.String() != "Cleared 0 queued tracks\n" {
		t.Fatalf("second clear queue out=%q", out.String())
	}

	// Clear history: stats and playlists stay.
	out.Reset()
	if code := runClearHistory(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 history entries\n" {
		t.Fatalf("clear history code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.HistoryCount(); n != 0 {
		t.Fatalf("history count after clear = %d, want 0", n)
	}
	if top, _ := st.TopPlayedTracks(0); len(top) != 2 {
		t.Fatalf("stats after clear history = %d, want 2", len(top))
	}

	// Clear stats: playlists stay.
	out.Reset()
	if code := runClearStats(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 play stats\n" {
		t.Fatalf("clear stats code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if top, _ := st.TopPlayedTracks(0); len(top) != 0 {
		t.Fatalf("stats after clear = %d, want 0", len(top))
	}
	if tracks, _ := st.GetPlaylistTracks(pl.ID); len(tracks) != 1 {
		t.Fatalf("playlist tracks after clears = %v", tracks)
	}
	// Empty states print 0.
	out.Reset()
	if runClearHistory(st, false, &out, &errOut) != 0 || out.String() != "Cleared 0 history entries\n" {
		t.Fatalf("empty clear history out=%q", out.String())
	}
	out.Reset()
	if runClearStats(st, false, &out, &errOut) != 0 || out.String() != "Cleared 0 play stats\n" {
		t.Fatalf("empty clear stats out=%q", out.String())
	}
}

func TestParseArgsLyricsOffset(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--lyrics-offset", "/m/a.mp3", "--offset-ms", "-1500"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.lyricsOffset != "/m/a.mp3" || cli.offsetMs != -1500 {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--clear-lyrics-offsets"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.clearLyricsOffsets {
		t.Fatalf("clear cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--lyrics-offset <path>", "--offset-ms <ms>", "--clear-lyrics-offsets"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--lyrics-offset"},
		{"--lyrics-offset", "  ", "--offset-ms", "5"},
		{"--lyrics-offset", "/m/a.mp3"},
		{"--offset-ms", "500"},
		{"--lyrics-offset", "/m/a.mp3", "--offset-ms", "abc"},
		{"--lyrics-offset", "/m/a.mp3", "--offset-ms", "5", "--stats"},
		{"--clear-lyrics-offsets", "--clear-queue"},
		{"--clear-lyrics-offsets", "--lyrics-offset", "/m/a.mp3", "--offset-ms", "1"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunLyricsOffsetCommands(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyVolume, "0.8"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runLyricsOffset(st, "/m/a.mp3", 1500, false, &out, &errOut); code != 0 || out.String() != "Set lyrics offset for Alpha to +1.5s\n" {
		t.Fatalf("set code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); raw != "1500" {
		t.Fatalf("saved offset = %q, want 1500", raw)
	}
	// Negative offsets clamp to -30000.
	out.Reset()
	if code := runLyricsOffset(st, "/m/b.mp3", -90000, false, &out, &errOut); code != 0 || out.String() != "Set lyrics offset for Beta to -30.0s\n" {
		t.Fatalf("clamp code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "b"); raw != "-30000" {
		t.Fatalf("clamped offset = %q, want -30000", raw)
	}
	// Overwrite an existing offset.
	if code := runLyricsOffset(st, "/m/a.mp3", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("overwrite code=%d stderr=%q", code, errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); raw != "0" {
		t.Fatalf("overwritten offset = %q, want 0", raw)
	}
	// Unknown path fails without writing.
	errOut.Reset()
	if code := runLyricsOffset(st, "/m/nope.mp3", 500, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing path code=%d stderr=%q", code, errOut.String())
	}
	// Clear removes every offset but keeps other settings.
	out.Reset()
	if code := runClearLyricsOffsets(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 lyrics offsets\n" {
		t.Fatalf("clear code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); raw != "" {
		t.Fatalf("offset survived clear: %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyVolume); raw != "0.8" {
		t.Fatalf("volume setting lost: %q", raw)
	}
	out.Reset()
	if code := runClearLyricsOffsets(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 0 lyrics offsets\n" {
		t.Fatalf("second clear code=%d out=%q", code, out.String())
	}
}

func TestParseArgsBackupRestore(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--export-backup", "/tmp/b.db"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.exportBackup != "/tmp/b.db" {
		t.Fatalf("export cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--import-backup", "/tmp/b.db"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.importBackup != "/tmp/b.db" {
		t.Fatalf("import cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--export-backup <path>", "--import-backup <path>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--export-backup"},
		{"--export-backup", "  "},
		{"--import-backup"},
		{"--import-backup", ""},
		{"--export-backup", "/tmp/b.db", "--stats"},
		{"--export-backup", "/tmp/b.db", "--import-backup", "/tmp/c.db"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunBackupRestoreRoundTrip(t *testing.T) {
	src, pl := seedPlaylistCLIStore(t)
	if err := src.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := src.AddTrackToPlaylist(pl.ID, "b", 1); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "backup.db")
	var out, errOut bytes.Buffer
	if code := runExportBackup(src, backup, false, &out, &errOut); code != 0 || out.String() != "Backed up database to "+backup+"\n" {
		t.Fatalf("export code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if n, err := store.CheckBackupFile(backup); err != nil || n != 3 {
		t.Fatalf("CheckBackupFile = (%d, %v), want (3, nil)", n, err)
	}
	// Exporting onto an existing file fails without touching it.
	out.Reset()
	if code := runExportBackup(src, backup, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("overwrite code=%d stderr=%q", code, errOut.String())
	}

	// Restoring replaces an existing database with the backup contents.
	dstPath := filepath.Join(t.TempDir(), "data", "music-tui.db")
	dst, err := store.Open(dstPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := dst.UpsertTrack(library.Track{ID: "zzz", Path: "/m/zzz.mp3", Title: "Zzz"}, 1); err != nil {
		t.Fatal(err)
	}
	_ = dst.Close()
	out.Reset()
	if code := runImportBackup(dstPath, backup, false, &out, &errOut); code != 0 || out.String() != "Restored database from "+backup+" (3 tracks)\n" {
		t.Fatalf("import code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	restored, err := store.Open(dstPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = restored.Close() }()
	tracks, err := restored.AllTracks()
	if err != nil || len(tracks) != 3 {
		t.Fatalf("restored tracks = %d, %v", len(tracks), err)
	}
	gotPl, err := restored.GetPlaylistByName("Road")
	if err != nil {
		t.Fatal(err)
	}
	plTracks, _ := restored.GetPlaylistTracks(gotPl.ID)
	if len(plTracks) != 2 || plTracks[0].ID != "a" || plTracks[1].ID != "b" {
		t.Fatalf("restored playlist tracks = %v", plTracks)
	}

	// Invalid backups leave the database untouched.
	bad := filepath.Join(t.TempDir(), "bad.db")
	if err := os.WriteFile(bad, []byte("not sqlite"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(t.TempDir(), "missing.db"), bad, t.TempDir()} {
		errOut.Reset()
		if code := runImportBackup(dstPath, path, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
			t.Fatalf("%s: code=%d stderr=%q", path, code, errOut.String())
		}
	}
	again, err := store.Open(dstPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = again.Close() }()
	if tracks, _ := again.AllTracks(); len(tracks) != 3 {
		t.Fatalf("failed restore changed database: %d tracks", len(tracks))
	}
}

func TestParseArgsDedupePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--dedupe-playlist", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.dedupePlaylist != "Road" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--dedupe-playlist <name>") {
		t.Fatalf("help missing flag: %q", out.String())
	}
	for _, args := range [][]string{
		{"--dedupe-playlist"},
		{"--dedupe-playlist", "  "},
		{"--dedupe-playlist", "Road", "--stats"},
		{"--dedupe-playlist", "Road", "--sort-playlist", "Road", "--sort-by", "title"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDedupePlaylist(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "dedupe.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tracks := []library.Track{
		{ID: "mp3", Path: "/m/a.mp3", Title: "Song", Artist: "Artist", Album: "Alb", FileFormat: "MP3"},
		{ID: "flac", Path: "/m/a.flac", Title: "song", Artist: "ARTIST", Album: "alb", FileFormat: "FLAC"},
		{ID: "other", Path: "/m/b.mp3", Title: "Other", Artist: "Artist", Album: "Alb", FileFormat: "MP3"},
		{ID: "flac2", Path: "/m/a2.flac", Title: "Song", Artist: "Artist", Album: "Alb", FileFormat: "FLAC"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	// Order: mp3(Song), flac(Song), other, flac2(Song) -> keep flac (first
	// FLAC of Song) and other; flac2 ties quality and is dropped.
	for i, id := range []string{"mp3", "flac", "other", "flac2"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runDedupePlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Deduplicated Road: removed 2 tracks\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	got, _ := st.GetPlaylistTracks(pl.ID)
	var ids []string
	for _, tr := range got {
		ids = append(ids, tr.ID)
	}
	if strings.Join(ids, ",") != "flac,other" {
		t.Fatalf("deduped order = %v, want [flac other]", ids)
	}
	// Already unique: removed 0 and order unchanged.
	out.Reset()
	if code := runDedupePlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Deduplicated Road: removed 0 tracks\n" {
		t.Fatalf("second code=%d out=%q", code, out.String())
	}
	// Favorites name.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"mp3", "flac"} {
		if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runDedupePlaylist(st, "favorites", false, &out, &errOut); code != 0 || out.String() != "Deduplicated Favorites: removed 1 tracks\n" {
		t.Fatalf("favorites code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if fav, _ := st.GetPlaylistTracks(store.FavoritesPlaylistID); len(fav) != 1 || fav[0].ID != "flac" {
		t.Fatalf("favorites after dedupe = %v", fav)
	}
	// Missing playlist fails.
	errOut.Reset()
	if code := runDedupePlaylist(st, "Nope", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsSettingCommands(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--get-setting", "volume"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.getSetting != "volume" {
		t.Fatalf("get cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--set-setting", "a=1", "--set-setting", "b=x=y"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.setSettings) != 2 || cli.setSettings[1] != "b=x=y" {
		t.Fatalf("set cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--get-setting <key>", "--set-setting <key>=<val>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--get-setting"},
		{"--get-setting", "  "},
		{"--set-setting"},
		{"--set-setting", "noequals"},
		{"--set-setting", "=v"},
		{"--set-setting", " =v"},
		{"--get-setting", "a", "--set-setting", "a=1"},
		{"--get-setting", "a", "--stats"},
		{"--set-setting", "a=1", "--sync"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSettingCommands(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runGetSetting(st, "missing", &out, &errOut); code != 0 || out.String() != "\n" {
		t.Fatalf("missing get code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runSetSettings(st, []string{"volume=0.8", "a=1", "a=2", "b=x=y", "empty="}, false, &out, &errOut); code != 0 || out.String() != "Set 4 settings\n" {
		t.Fatalf("set code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	for key, want := range map[string]string{"volume": "0.8", "a": "2", "b": "x=y", "empty": ""} {
		out.Reset()
		if code := runGetSetting(st, key, &out, &errOut); code != 0 || out.String() != want+"\n" {
			t.Fatalf("get %s code=%d out=%q want %q", key, code, out.String(), want+"\n")
		}
	}
	// Existing settings are preserved by later writes.
	out.Reset()
	if code := runSetSettings(st, []string{"c=3"}, false, &out, &errOut); code != 0 || out.String() != "Set 1 settings\n" {
		t.Fatalf("single set code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting("volume"); raw != "0.8" {
		t.Fatalf("volume lost: %q", raw)
	}
}

func TestParseArgsSaveQueuePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--save-queue-playlist", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.saveQueuePlaylist != "Road" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--save-queue-playlist <name>") {
		t.Fatalf("help missing flag: %q", out.String())
	}
	for _, args := range [][]string{
		{"--save-queue-playlist"},
		{"--save-queue-playlist", "  "},
		{"--save-queue-playlist", "Road", "--stats"},
		{"--save-queue-playlist", "Road", "--clear-queue"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSaveQueuePlaylist(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["b","ghost","a"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runSaveQueuePlaylist(st, "Saved Queue", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Saved 2 tracks to Saved Queue\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	pl, err := st.GetPlaylistByName("Saved Queue")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetPlaylistTracks(pl.ID)
	if len(got) != 2 || got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("saved tracks = %v, want [b a]", got)
	}
	// Queue unchanged, including the missing entry.
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b","ghost","a"]` {
		t.Fatalf("queue changed: %q", raw)
	}
	// Name collision gets a numeric suffix.
	out.Reset()
	if code := runSaveQueuePlaylist(st, "Saved Queue", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Saved 2 tracks to Saved Queue (2)\n" {
		t.Fatalf("second code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Empty queue still creates an empty playlist.
	st2, _ := seedPlaylistCLIStore(t)
	out.Reset()
	if code := runSaveQueuePlaylist(st2, "Empty", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Saved 0 tracks to Empty\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
	pl2, err := st2.GetPlaylistByName("Empty")
	if err != nil {
		t.Fatal(err)
	}
	if tracks, _ := st2.GetPlaylistTracks(pl2.ID); len(tracks) != 0 {
		t.Fatalf("empty saved playlist tracks = %v", tracks)
	}
}

func TestParseArgsCreatePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--create-playlist", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.createPlaylist != "Road" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--create-playlist <name>") {
		t.Fatalf("help missing flag: %q", out.String())
	}
	for _, args := range [][]string{
		{"--create-playlist"},
		{"--create-playlist", "  "},
		{"--create-playlist", "Road", "--stats"},
		{"--create-playlist", "Road", "--save-queue-playlist", "X"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunCreatePlaylist(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runCreatePlaylist(st, "Fresh", nil, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Created playlist Fresh\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	pl, err := st.GetPlaylistByName("Fresh")
	if err != nil {
		t.Fatal(err)
	}
	if tracks, _ := st.GetPlaylistTracks(pl.ID); len(tracks) != 0 {
		t.Fatalf("new playlist tracks = %v", tracks)
	}
	// Same name again gets a numeric suffix.
	out.Reset()
	if code := runCreatePlaylist(st, "Fresh", nil, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Created playlist Fresh (2)\n" {
		t.Fatalf("second code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if _, err := st.GetPlaylistByName("Fresh (2)"); err != nil {
		t.Fatal(err)
	}
	// Reserved name is refused.
	errOut.Reset()
	if code := runCreatePlaylist(st, "Favorites", nil, "", "", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("reserved code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsStatsJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--stats-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.statsJSON {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--stats-json") {
		t.Fatalf("help missing --stats-json: %q", out.String())
	}
	for _, args := range [][]string{
		{"--stats-json", "--stats"},
		{"--stats-json", "--list-playlists"},
		{"--stats-json", "--clear-queue"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunStatsJSON(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "A", FileFormat: "MP3", Duration: 100 * time.Second, Size: 1000},
		{ID: "b", Path: "/m/b.mp3", Title: "B", FileFormat: "MP3", Duration: 200 * time.Second, Size: 2000},
		{ID: "c", Path: "/m/c.flac", Title: "C", FileFormat: "FLAC", Duration: 300 * time.Second, Size: 3000},
		{ID: "d", Path: "/m/d", Title: "D", FileFormat: "", Duration: time.Second, Size: 5},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.CreatePlaylist("Road"); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("a"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runStatsJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got statsJSONResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.Tracks != 4 || got.TotalDurationMs != 601000 || got.TotalSizeBytes != 6005 ||
		got.Playlists != 1 || got.HistoryEntries != 1 || got.Favorites != 0 || got.PlayLogEntries != 1 ||
		len(got.Formats) != 3 || got.Formats["MP3"] != 2 || got.Formats["FLAC"] != 1 || got.Formats["Unknown"] != 1 {
		t.Fatalf("stats = %+v", got)
	}
	if !strings.Contains(out.String(), `"FLAC": 1`) {
		t.Fatalf("formats not sorted/indented as expected: %s", out.String())
	}
	// Empty library.
	empty := openTestStore(t)
	out.Reset()
	if code := runStatsJSON(empty, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d", code)
	}
	var emptyRes statsJSONResult
	if err := json.Unmarshal(out.Bytes(), &emptyRes); err != nil {
		t.Fatalf("invalid empty JSON: %v", err)
	}
	if emptyRes.Tracks != 0 || emptyRes.Formats == nil || len(emptyRes.Formats) != 0 || emptyRes.TotalDurationMs != 0 || emptyRes.Playlists != 0 || emptyRes.HistoryEntries != 0 || emptyRes.Favorites != 0 || emptyRes.PlayLogEntries != 0 {
		t.Fatalf("empty stats = %+v", emptyRes)
	}
	if !strings.Contains(out.String(), `"formats": {}`) {
		t.Fatalf("empty formats not an empty object: %s", out.String())
	}
}

func TestParseArgsListPlaylistsJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--list-playlists-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.listPlaylistsJSON {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--list-playlists-json") {
		t.Fatalf("help missing --list-playlists-json: %q", out.String())
	}
	for _, args := range [][]string{
		{"--list-playlists-json", "--list-albums", "--list-albums-json", "--list-artists", "--list-artists-json", "--list-genres", "--list-genres-json", "--export-genres", "--list-playlists"},
		{"--list-playlists-json", "--stats"},
		{"--list-playlists-json", "--export-playlist", "Road"},
		{"--list-playlists-json", "--queue", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListPlaylistsJSON(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.UpsertTrack(library.Track{ID: "long", Path: "/m/long.mp3", Title: "Long", Duration: 600 * time.Second}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(road.ID, "long", 2); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runListPlaylistsJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got []playlistJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 || got[0].ID != store.FavoritesPlaylistID || !got[0].Favorites || got[0].Tracks != 0 {
		t.Fatalf("playlists = %+v", got)
	}
	if got[1].Name != "Road" || got[1].ID != road.ID || got[1].Tracks != 3 || got[1].Favorites || got[1].Duration != 600000 {
		t.Fatalf("Road entry = %+v", got[1])
	}
	// Empty database yields an empty array, not null.
	empty := openTestStore(t)
	out.Reset()
	if code := runListPlaylistsJSON(empty, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
}

func TestParseArgsHistoryJSON(t *testing.T) {
	for _, tc := range []struct {
		flag string
		get  func(cliArgs) bool
	}{
		{"--history-json", func(c cliArgs) bool { return c.historyJSON }},
		{"--top-played-json", func(c cliArgs) bool { return c.topPlayedJSON }},
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull([]string{tc.flag}, &out, &errOut)
		if !cli.run || cli.code != 0 || !tc.get(cli) {
			t.Fatalf("%s: cli = %+v", tc.flag, cli)
		}
		out.Reset()
		_ = parseArgsFull([]string{"--help"}, &out, &errOut)
		if !strings.Contains(out.String(), tc.flag) {
			t.Fatalf("help missing %s: %q", tc.flag, out.String())
		}
	}
	for _, args := range [][]string{
		{"--history-json", "--history"},
		{"--history-json", "--stats"},
		{"--history-json", "--top-played-json"},
		{"--history-json", "--export-out", "/tmp/x.m3u"},
		{"--top-played-json", "--top-played"},
		{"--top-played-json", "--list-playlists"},
		{"--top-played-json", "--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestParseArgsHistoryTopSort(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--history", "--sort-by-field", "title"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.history || cli.historySortField != "title" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--top-played-json", "--sort-by-field", "year", "--sort-by-field", "duration"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.topPlayedJSON || cli.historySortField != "duration" {
		t.Fatalf("repeat cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--sort-by-field <field>") {
		t.Fatalf("help missing --sort-by-field: %q", out.String())
	}
	for _, args := range [][]string{
		{"--history", "--sort-by-field", "nope"},
		{"--history", "--sort-by-field", ""},
		{"--sort-by-field", "title"},
		{"--sort-by-field", "title", "--stats"},
		{"--sort-playlist", "Road", "--sort-by", "title", "--sort-by-field", "title"},
		{"--history", "--top-played", "--sort-by-field", "title"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunHistoryTopSort(t *testing.T) {
	st := openTestStore(t)
	// 5 seed tracks with distinct titles/artists/albums/formats/years/durations.
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Beta", Artist: "Zed", Album: "Two", Year: "2001", Duration: 3 * time.Minute, Genre: "Rock"},
		{ID: "b", Path: "/m/b.mp3", Title: "Alpha", Artist: "Amy", Album: "One", Year: "1999", Duration: 1 * time.Minute, Genre: "jazz"},
		{ID: "c", Path: "/m/c.flac", Title: "Gamma", Artist: "Amy", Album: "", Year: "", Duration: 2 * time.Minute},
		{ID: "d", Path: "/m/d.wav", Title: "Delta", Artist: "X", Album: "Zed", Year: "2005", Duration: 4 * time.Minute, Genre: "Blues"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "c", "d"} {
		if err := st.RecordPlayAt(id, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	lines := func(t *testing.T, run func()) []string {
		t.Helper()
		out.Reset()
		run()
		ls := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
		return ls
	}
	// Title: Alpha(b), Beta(a), Delta(d), Gamma(c).
	ls := lines(t, func() { _ = runHistory(st, "", "", "title", 0, 0, false, false, false, &out, &errOut) })
	if len(ls) != 5 || !strings.Contains(ls[0], "\tAlpha\t") || !strings.Contains(ls[1], "\tBeta\t") || !strings.Contains(ls[2], "\tDelta\t") || !strings.Contains(ls[3], "\tGamma\t") || ls[4] != "4 history entries" {
		t.Fatalf("title order = %q", ls)
	}
	// Artist: X (d, a — stable keeps d newer) then Amy (c, b — c newer) then Zed? Zed==X? a has artist Zed, d has X, so order: Amy(c,b), X(d), Zed(a).
	ls = lines(t, func() { _ = runHistory(st, "", "", "artist", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tGamma\t") || !strings.Contains(ls[1], "\tAlpha\t") || !strings.Contains(ls[2], "\tDelta\t") || !strings.Contains(ls[3], "\tBeta\t") {
		t.Fatalf("artist order = %q", ls)
	}
	// Duration: b(1), c(2), a(3), d(4).
	ls = lines(t, func() { _ = runHistory(st, "", "", "duration", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tAlpha\t") || !strings.Contains(ls[1], "\tGamma\t") || !strings.Contains(ls[2], "\tBeta\t") || !strings.Contains(ls[3], "\tDelta\t") {
		t.Fatalf("duration order = %q", ls)
	}
	// Year: empty c last, then 1999(b), 2001(a), 2005(d).
	ls = lines(t, func() { _ = runHistory(st, "", "", "year", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tAlpha\t") || !strings.Contains(ls[1], "\tBeta\t") || !strings.Contains(ls[2], "\tDelta\t") || !strings.Contains(ls[3], "\tGamma\t") {
		t.Fatalf("year order = %q", ls)
	}
	// Format: FLAC(c) < MP3(a,b) < WAV(d) byte order; stable within MP3 keeps a newer than b.
	ls = lines(t, func() { _ = runHistory(st, "", "", "format", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tGamma\t") || !strings.Contains(ls[3], "\tDelta\t") {
		t.Fatalf("format order = %q", ls)
	}
	// Album: empty(c) first, One(b), Two(a), Zed(d).
	ls = lines(t, func() { _ = runHistory(st, "", "", "album", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tGamma\t") || !strings.Contains(ls[1], "\tAlpha\t") || !strings.Contains(ls[2], "\tBeta\t") || !strings.Contains(ls[3], "\tDelta\t") {
		t.Fatalf("album order = %q", ls)
	}
	// Genre: case-insensitive ascending with missing last; ties keep default (newer first): Blues(d), jazz(b), Rock(a), missing(c).
	ls = lines(t, func() { _ = runHistory(st, "", "", "genre", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tDelta\t") || !strings.Contains(ls[1], "\tAlpha\t") || !strings.Contains(ls[2], "\tBeta\t") || !strings.Contains(ls[3], "\tGamma\t") {
		t.Fatalf("genre order = %q", ls)
	}
	// JSON uses the same order as text.
	out.Reset()
	if code := runHistoryJSON(st, "", "title", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d", code)
	}
	var hv []historyJSONEntry
	if err := json.Unmarshal(out.Bytes(), &hv); err != nil {
		t.Fatal(err)
	}
	for i, title := range []string{"Alpha", "Beta", "Delta", "Gamma"} {
		if hv[i].Title != title {
			t.Fatalf("json[%d].Title = %q, want %s", i, hv[i].Title, title)
		}
	}
	// Export with sort writes the same sorted order.
	path := filepath.Join(t.TempDir(), "h.m3u")
	ls = lines(t, func() { _ = runHistory(st, path, "", "title", 0, 0, false, false, false, &out, &errOut) })
	if len(ls) != 1 || !strings.HasPrefix(ls[0], "Exported 4 tracks to ") {
		t.Fatalf("export summary = %q", ls)
	}
	paths, err := library.ParseM3U(path)
	if err != nil {
		t.Fatal(err)
	}
	wantPaths := []string{"/m/b.mp3", "/m/a.mp3", "/m/d.wav", "/m/c.flac"}
	if strings.Join(paths, "|") != strings.Join(wantPaths, "|") {
		t.Fatalf("exported = %v, want %v", paths, wantPaths)
	}
	// Default order unchanged when sortField is empty.
	ls = lines(t, func() { _ = runHistory(st, "", "", "", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tDelta\t") || !strings.Contains(ls[3], "\tBeta\t") {
		t.Fatalf("default order = %q", ls)
	}
	// Top played: equal counts keep default order under artist sort when artist ties.
	for i := 0; i < 3; i++ {
		if err := st.RecordPlay("a"); err != nil {
			t.Fatal(err)
		}
	}
	ls = lines(t, func() { _ = runTopPlayed(st, "", "", "title", 0, 0, false, false, false, &out, &errOut) })
	if !strings.Contains(ls[0], "\tAlpha\t") || !strings.Contains(ls[1], "\tBeta\t") || !strings.Contains(ls[2], "\tDelta\t") || !strings.Contains(ls[3], "\tGamma\t") {
		t.Fatalf("top title order = %q", ls)
	}
	out.Reset()
	if code := runTopPlayedJSON(st, "", "artist", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("top json code=%d", code)
	}
	var tv []topPlayedJSONEntry
	if err := json.Unmarshal(out.Bytes(), &tv); err != nil {
		t.Fatal(err)
	}
	// All play counts: a=4, b=c=d=1. Artist order: Amy (c newer than b), X (d), Zed (a) → c, b, d, a.
	gotIDs := []string{tv[0].ID, tv[1].ID, tv[2].ID, tv[3].ID}
	if strings.Join(gotIDs, ",") != "c,b,d,a" {
		t.Fatalf("top artist order = %v", gotIDs)
	}
	// Top played genre: count order a(4), then b/c/d (1 each, newer first d,c,b); genre asc missing last:
	// missing(c), then count-tie stable order among Blues(d), jazz(b), Rock(a) → c,d,b,a.
	out.Reset()
	if code := runTopPlayedJSON(st, "", "genre", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("top genre json code=%d", code)
	}
	tv = nil
	if err := json.Unmarshal(out.Bytes(), &tv); err != nil {
		t.Fatal(err)
	}
	gotIDs = []string{tv[0].ID, tv[1].ID, tv[2].ID, tv[3].ID}
	if strings.Join(gotIDs, ",") != "d,b,a,c" {
		t.Fatalf("top genre order = %v", gotIDs)
	}
}

func TestRunHistoryJSON(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runHistoryJSON(st, "", "", 0, 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	t1 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := st.RecordPlayAt("b", t1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", t1.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	// A 60-second MP3 track with a known play time.
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Duration: 60 * time.Second, FileFormat: "MP3"}, 1); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runHistoryJSON(st, "", "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got []historyJSONEntry
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 {
		t.Fatalf("entries = %+v", got)
	}
	wantTime := t1.Add(time.Hour).Format(time.RFC3339)
	first := got[0]
	if first.ID != "a" || first.Artist != "X" || first.Title != "Alpha" || first.Path != "/m/a.mp3" ||
		first.Duration != 60000 || first.Format != "MP3" || first.PlayedAt == nil || *first.PlayedAt != wantTime {
		t.Fatalf("first = %+v", first)
	}
	if got[1].ID != "b" || got[1].Artist != "Y" || got[1].PlayedAt == nil || *got[1].PlayedAt != t1.Format(time.RFC3339) {
		t.Fatalf("second = %+v", got[1])
	}
	// A path without a known audio extension renders its format as Unknown.
	if got[1].Format != "MP3" {
		t.Fatalf("second format = %q", got[1].Format)
	}
	if err := st.UpsertTrack(library.Track{ID: "d", Path: "/m/d", Title: "Delta"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("d", t1.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runHistoryJSON(st, "", "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 3 || got[0].ID != "d" || got[0].Format != "Unknown" || got[0].Title != "Delta" {
		t.Fatalf("entries = %+v", got)
	}
}

func TestRunTopPlayedJSON(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runTopPlayedJSON(st, "", "", 0, 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		if err := st.RecordPlayAt("a", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := st.RecordPlayAt("c", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runTopPlayedJSON(st, "", "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got []topPlayedJSONEntry
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 {
		t.Fatalf("entries = %+v", got)
	}
	if got[0].ID != "a" || got[0].Artist != "X" || got[0].PlayCount != 5 || got[0].LastPlayedAt == nil || *got[0].LastPlayedAt != base.Add(4*time.Minute).Format(time.RFC3339) {
		t.Fatalf("first = %+v", got[0])
	}
	if got[1].ID != "c" || got[1].Artist != "Comp Artist" || got[1].PlayCount != 2 || got[1].Format != "MP3" {
		t.Fatalf("second = %+v", got[1])
	}
	// Zero time renders as null, and a path without a known extension renders
	// its format as Unknown.
	if raw, _ := json.Marshal(jsonTimePtr(time.Time{})); string(raw) != "null" {
		t.Fatalf("zero time = %s", raw)
	}
	if err := st.UpsertTrack(library.Track{ID: "d", Path: "/m/d", Title: "Delta"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("d", base); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runTopPlayedJSON(st, "", "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	foundUnknown := false
	for _, e := range got {
		if e.ID == "d" {
			foundUnknown = e.Format == "Unknown" && e.PlayCount == 1
		}
	}
	if !foundUnknown {
		t.Fatalf("entries = %+v", got)
	}
}

func TestParseArgsPlaylistTracksJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--playlist-tracks-json", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistTracksJSON != "Road" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--playlist-tracks-json") {
		t.Fatalf("help missing --playlist-tracks-json: %q", out.String())
	}
	for _, args := range [][]string{
		{"--playlist-tracks-json", ""},
		{"--playlist-tracks-json", "Road", "--playlist-tracks", "Road"},
		{"--playlist-tracks-json", "Road", "--list-playlists"},
		{"--playlist-tracks-json", "Road", "--export-out", "/tmp/x.m3u"},
		{"--playlist-tracks-json", "Road", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistTracksJSON(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runPlaylistTracksJSON(st, "Road", "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Duration: 125 * time.Second, FileFormat: "MP3"}, 1); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runPlaylistTracksJSON(st, "Road", "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 {
		t.Fatalf("entries = %+v", got)
	}
	if got[0].ID != "a" || got[0].Artist != "X" || got[0].Title != "Alpha" || got[0].Path != "/m/a.mp3" ||
		got[0].Duration != 125000 || got[0].Format != "MP3" {
		t.Fatalf("first = %+v", got[0])
	}
	if got[1].ID != "c" || got[1].Artist != "Comp Artist" || got[1].Title != "Gamma" || got[1].Format != "MP3" {
		t.Fatalf("second = %+v", got[1])
	}
	// Unknown format: track whose path has no known audio extension.
	if err := st.UpsertTrack(library.Track{ID: "d", Path: "/m/d", Title: "Delta"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "d", 2); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runPlaylistTracksJSON(st, "Road", "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 3 || got[2].ID != "d" || got[2].Format != "Unknown" {
		t.Fatalf("entries = %+v", got)
	}
	// Built-in favorites is matched case-insensitively.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runPlaylistTracksJSON(st, "FAVORITES", "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("favorites code=%d stderr=%q", code, errOut.String())
	}
	var favs []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &favs); err != nil {
		t.Fatalf("invalid favorites JSON %q: %v", out.String(), err)
	}
	if len(favs) != 0 {
		t.Fatalf("favorites = %+v", favs)
	}
	// Missing playlist fails with exit 1 and a readable error.
	out.Reset()
	if code := runPlaylistTracksJSON(st, "Missing", "", "", 0, &out, &errOut); code != 1 || errOut.Len() == 0 || out.Len() != 0 {
		t.Fatalf("missing code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
}

func TestParseArgsQueueListing(t *testing.T) {
	for _, tc := range []struct {
		flag string
		get  func(cliArgs) bool
	}{
		{"--queue-tracks", func(c cliArgs) bool { return c.queueTracks }},
		{"--queue-json", func(c cliArgs) bool { return c.queueJSON }},
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull([]string{tc.flag}, &out, &errOut)
		if !cli.run || cli.code != 0 || !tc.get(cli) {
			t.Fatalf("%s: cli = %+v", tc.flag, cli)
		}
		out.Reset()
		_ = parseArgsFull([]string{"--help"}, &out, &errOut)
		if !strings.Contains(out.String(), tc.flag) {
			t.Fatalf("help missing %s: %q", tc.flag, out.String())
		}
	}
	for _, args := range [][]string{
		{"--queue-tracks", "--export-queue", "/tmp/q.m3u"},
		{"--queue-tracks", "--queue", "/m/a.mp3"},
		{"--queue-tracks", "--queue-json"},
		{"--queue-json", "--stats"},
		{"--queue-json", "--export-out", "/tmp/x.m3u"},
		{"--queue-json", "--list-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueListing(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runQueueTracksList(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 tracks\n" {
		t.Fatalf("empty list code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runQueueJSON(st, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Duration: 90 * time.Second, FileFormat: "MP3"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["a","ghost","b"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueTracksList(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("list code=%d stderr=%q", code, errOut.String())
	}
	want := "X\tAlpha\t/m/a.mp3\nY\tBeta\t/m/b.mp3\n2 tracks\n"
	if out.String() != want {
		t.Fatalf("list stdout = %q, want %q", out.String(), want)
	}
	out.Reset()
	if code := runQueueJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var raw []map[string]any
	if err := json.Unmarshal(out.Bytes(), &raw); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(raw) != 3 {
		t.Fatalf("entries = %+v", raw)
	}
	if raw[0]["id"] != "a" || raw[0]["artist"] != "X" || raw[0]["title"] != "Alpha" ||
		raw[0]["path"] != "/m/a.mp3" || raw[0]["duration_ms"] != float64(90000) ||
		raw[0]["format"] != "MP3" || raw[0]["missing"] != false {
		t.Fatalf("first = %+v", raw[0])
	}
	if len(raw[1]) != 2 || raw[1]["id"] != "ghost" || raw[1]["missing"] != true {
		t.Fatalf("ghost = %+v", raw[1])
	}
	if raw[2]["id"] != "b" || raw[2]["artist"] != "Y" || raw[2]["missing"] != false {
		t.Fatalf("last = %+v", raw[2])
	}
}

func TestHelpIsGroupedAndComplete(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := parseArgsFull([]string{"--help"}, &out, &errOut).code; code != 0 {
		t.Fatalf("help code = %d", code)
	}
	help := out.String()
	if !strings.HasPrefix(help, "Usage: music-tui [music-dir]\n") {
		t.Fatalf("help prefix = %q", help[:40])
	}
	groups := []string{"  General:", "  Library:", "  Playlists:", "  Play queue:", "  History & stats:", "  Settings & data:"}
	pos := -1
	for _, g := range groups {
		i := strings.Index(help, g+"\n")
		if i < 0 {
			t.Fatalf("help missing group %q:\n%s", g, help)
		}
		if i <= pos {
			t.Fatalf("group %q out of order:\n%s", g, help)
		}
		pos = i
	}
	// Every option must be listed under some group and every group must have
	// at least one option line.
	flags := []string{
		"--help", "--version", "--export-playlist", "--export-out", "--import-playlist",
		"--import-name", "--list-playlists", "--list-playlists-json", "--queue", "--queue-next", "--import-queue-next", "--search",
		"--search-queue", "--stats", "--stats-json", "--listening-stats", "--listening-stats-json", "--listening-stats-export-artists", "--listening-stats-export-albums", "--listening-stats-export-genres", "--play-log", "--play-log-json", "--play-log-m3u", "--clear-search-history", "--list-search-history", "--list-search-history-json", "--list-tracks", "--list-tracks-json", "--export-queue", "--queue-tracks",
		"--queue-json", "--rename-playlist", "--rename-to", "--delete-playlist", "--import-queue",
		"--sync", "--playlist-tracks", "--playlist-tracks-json", "--playlist-add", "--playlist-prepend",
		"--playlist-remove", "--track", "--history", "--history-json", "--top-played",
		"--top-played-json", "--sort-playlist", "--sort-playlists", "--reverse-playlists", "--sort-by", "--copy-playlist", "--copy-to",
		"--merge-playlist", "--prepend-playlist", "--into-playlist", "--export-all-playlists", "--export-dir",
		"--import-all-playlists", "--clear-queue", "--clear-history", "--clear-stats", "--clear-play-log",
		"--lyrics-offset", "--lyrics-offset-search", "--lyrics-offset-playlist", "--offset-ms", "--remove-lyrics-offset-search", "--remove-lyrics-offset-playlist", "--clear-lyrics-offsets", "--export-backup",
		"--import-backup", "--dedupe-playlist", "--dedupe-all-playlists", "--get-setting", "--set-setting",
		"--save-queue-playlist", "--create-playlist", "--clear-lyrics-cache", "--lyrics-cache-info", "--queue-remove", "--queue-remove-playlist", "--queue-remove-search",
		"--favorite", "--favorite-search", "--favorite-playlist", "--unfavorite-playlist", "--favorite-group", "--unfavorite-search", "--unfavorite", "--list-favorites", "--list-favorites-json", "--clear-favorites",
		"--queue-prune", "--queue-prune-duplicates", "--queue-missing-last", "--queue-move", "--queue-insert", "--queue-insert-search", "--to-index", "--queue-reverse",
		"--list-lyrics-offsets", "--list-lyrics-offsets-json", "--search-json", "--sort-by-field", "--sort-desc", "--dry-run", "--sort-queue", "--queue-playlist", "--queue-playlist-insert", "--queue-playlist-next", "--missing-files", "--missing-files-json", "--prune-missing", "--prune-duplicates", "--duplicate-report", "--duplicate-report-json", "--duplicate-report-m3u-all", "--cover-cache-info", "--clear-cover-cache", "--paths", "--paths-json", "--session", "--session-json", "--limit", "--check-db", "--check-db-json", "--db-orphans", "--db-orphans-json", "--prune-orphans", "--vacuum-db", "--scrobble-export", "--scrobble-export-json", "--completion", "--playlist-add-search", "--playlist-remove-search", "--query", "--absolute", "--csv", "--playlist-diff-json", "--shuffle-queue", "--reverse-playlist", "--lyrics-export", "--lyrics-export-json", "--move-playlist", "--to-position", "--dedupe-queue", "--remove-history", "--remove-history-search", "--remove-history-playlist", "--remove-stats-playlist", "--remove-play-log-playlist", "--remove-search-history", "--remove-stats", "--remove-stats-search", "--remove-play-log", "--remove-play-log-search", "--move-playlist-track",
	}
	for _, f := range flags {
		if !strings.Contains(help, f) {
			t.Errorf("help missing flag %s", f)
		}
	}
	// Spot-check grouping membership.
	sectionOf := func(flag string) string {
		i := strings.Index(help, flag)
		if i < 0 {
			return ""
		}
		best := ""
		for _, g := range groups {
			if j := strings.LastIndex(help[:i], g+"\n"); j >= 0 {
				best = g
			}
		}
		return best
	}
	for flag, want := range map[string]string{
		"--version":                        "  General:",
		"--sync":                           "  Library:",
		"--export-playlist":                "  Playlists:",
		"--queue-json":                     "  Play queue:",
		"--history-json":                   "  History & stats:",
		"--listening-stats-export-artists": "  Library:",
		"--listening-stats-export-albums":  "  Library:",
		"--listening-stats-export-genres":  "  Library:",
		"--prune-duplicates":               "  Library:",
		"--queue-prune-duplicates":         "  Play queue:",
		"--export-backup":                  "  Settings & data:",
	} {
		if got := sectionOf(flag); got != want {
			t.Errorf("%s grouped under %q, want %q", flag, got, want)
		}
	}
}

func TestParseArgsShufflePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--shuffle-playlist", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.shufflePlaylist != "Road" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--shuffle-playlist") {
		t.Fatalf("help missing --shuffle-playlist: %q", out.String())
	}
	for _, args := range [][]string{
		{"--shuffle-playlist", ""},
		{"--shuffle-playlist", "Road", "--list-playlists"},
		{"--shuffle-playlist", "Road", "--sort-playlist", "Road", "--sort-by", "title"},
		{"--shuffle-playlist", "Road", "--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunShufflePlaylist(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Empty playlist is a no-op summary.
	if code := runShufflePlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Shuffled 0 tracks in Road\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runShufflePlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Shuffled 3 tracks in Road\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	got, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("tracks = %v", got)
	}
	seen := map[string]bool{}
	for _, tr := range got {
		seen[tr.ID] = true
	}
	for _, id := range []string{"a", "b", "c"} {
		if !seen[id] {
			t.Fatalf("missing track %s in %v", id, got)
		}
	}
	// Favorites is matched case-insensitively and reported as Favorites.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runShufflePlaylist(st, "FAVORITES", false, &out, &errOut); code != 0 || out.String() != "Shuffled 1 tracks in Favorites\n" {
		t.Fatalf("favorites code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Missing playlist exits 1 with a readable error.
	out.Reset()
	if code := runShufflePlaylist(st, "Missing", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsQueueMutations(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-remove", "/m/a.mp3", "--queue-remove", "/m/b.mp3"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.queueRemove) != 2 || cli.queueRemove[0] != "/m/a.mp3" || cli.queueRemove[1] != "/m/b.mp3" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	cli = parseArgsFull([]string{"--queue-prune"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.queuePrune {
		t.Fatalf("prune cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--queue-remove", "--queue-prune"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s: %q", want, out.String())
		}
	}
	for _, args := range [][]string{
		{"--queue-remove", ""},
		{"--queue-remove", "/m/a.mp3", "--clear-queue"},
		{"--queue-remove", "/m/a.mp3", "--queue", "/m/b.mp3"},
		{"--queue-prune", "--queue-tracks"},
		{"--queue-prune", "--stats"},
		{"--queue-prune", "--queue-remove", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueRemoveAndPrune(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Empty queue: nothing to remove, queue_ids stays absent.
	if code := runQueueRemove(st, []string{"/m/a.mp3"}, false, &out, &errOut); code != 0 || out.String() != "Removed 0 tracks from the queue\n" {
		t.Fatalf("empty remove code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != "" {
		t.Fatalf("queue_ids changed on no-op: %q", raw)
	}
	// Queue a, b, a (duplicate) and remove by path.
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","a"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueRemove(st, []string{"/m/a.mp3", "/m/unknown.mp3", "/m/c.mp3"}, false, &out, &errOut); code != 0 {
		t.Fatalf("remove code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 2 tracks from the queue\n" {
		t.Fatalf("remove out=%q", out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b"]` {
		t.Fatalf("queue_ids = %q, want [\"b\"]", raw)
	}
	// Remove the last entry: saved as [] not null.
	if err := st.SetSetting(store.KeyQueueIDs, `["b"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueRemove(st, []string{"/m/b.mp3"}, false, &out, &errOut); code != 0 {
		t.Fatalf("remove last code=%d stderr=%q", code, errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `[]` {
		t.Fatalf("queue_ids after removing last = %q, want []", raw)
	}
	// Prune dangling IDs keeps order of the rest.
	if err := st.SetSetting(store.KeyQueueIDs, `["a","ghost","b","ghost2"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueuePrune(st, false, &out, &errOut); code != 0 || out.String() != "Removed 2 missing tracks from the queue\n" {
		t.Fatalf("prune code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b"]` {
		t.Fatalf("queue_ids after prune = %q", raw)
	}
	// Prune with nothing missing reports 0 and leaves the setting untouched.
	out.Reset()
	if code := runQueuePrune(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 missing tracks from the queue\n" {
		t.Fatalf("prune noop code=%d out=%q", code, out.String())
	}
	// Empty queue stays empty.
	if err := st.SetSetting(store.KeyQueueIDs, `[]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueuePrune(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 missing tracks from the queue\n" {
		t.Fatalf("prune empty code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `[]` {
		t.Fatalf("queue_ids after empty prune = %q", raw)
	}
}

func TestParseArgsQueueReorder(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-move", "/m/a.mp3", "--to-index", "2"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.queueMove != "/m/a.mp3" || cli.toIndex != 2 || !cli.toIndexSet {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	cli = parseArgsFull([]string{"--queue-reverse"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.queueReverse {
		t.Fatalf("reverse cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--queue-move", "--to-index", "--queue-reverse"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
	for _, args := range [][]string{
		{"--queue-move", "/m/a.mp3"},
		{"--to-index", "1"},
		{"--queue-move", ""},
		{"--queue-move", "/m/a.mp3", "--to-index", "-1"},
		{"--queue-move", "/m/a.mp3", "--to-index", "0", "--clear-queue"},
		{"--queue-reverse", "--queue-prune"},
		{"--queue-reverse", "--stats"},
		{"--queue-reverse", "--queue-move", "/m/a.mp3", "--to-index", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueMoveAndReverse(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","c"]`); err != nil {
		t.Fatal(err)
	}
	// Move first to last.
	if code := runQueueMove(st, "/m/a.mp3", 2, false, &out, &errOut); code != 0 || out.String() != "Moved Alpha to position 3\n" {
		t.Fatalf("move code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b","c","a"]` {
		t.Fatalf("after move to end: %q", raw)
	}
	// Out-of-range index clamps to the last slot.
	out.Reset()
	if code := runQueueMove(st, "/m/b.mp3", 99, false, &out, &errOut); code != 0 || out.String() != "Moved Beta to position 3\n" {
		t.Fatalf("clamp code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["c","a","b"]` {
		t.Fatalf("after clamp: %q", raw)
	}
	// Move to the front.
	out.Reset()
	if code := runQueueMove(st, "/m/b.mp3", 0, false, &out, &errOut); code != 0 || out.String() != "Moved Beta to position 1\n" {
		t.Fatalf("front code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b","c","a"]` {
		t.Fatalf("after front: %q", raw)
	}
	// Not in queue exits 1 without changing the queue.
	if err := st.UpsertTrack(library.Track{ID: "d", Path: "/m/d.mp3", Title: "Delta"}, 1); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueMove(st, "/m/d.mp3", 0, false, &out, &errOut); code != 1 || out.Len() != 0 || errOut.Len() == 0 {
		t.Fatalf("not queued code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b","c","a"]` {
		t.Fatalf("queue changed after failure: %q", raw)
	}
	// Unknown path exits 1.
	out.Reset()
	if code := runQueueMove(st, "/m/unknown.mp3", 0, false, &out, &errOut); code != 1 {
		t.Fatalf("unknown path code=%d", code)
	}
	// Reverse.
	out.Reset()
	if code := runQueueReverse(st, false, &out, &errOut); code != 0 || out.String() != "Reversed 3 queued tracks\n" {
		t.Fatalf("reverse code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","c","b"]` {
		t.Fatalf("after reverse: %q", raw)
	}
	// Empty and single-entry queues keep their contents and still print the count.
	if err := st.SetSetting(store.KeyQueueIDs, `[]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueReverse(st, false, &out, &errOut); code != 0 || out.String() != "Reversed 0 queued tracks\n" {
		t.Fatalf("empty reverse code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `[]` {
		t.Fatalf("empty reverse wrote %q", raw)
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["a"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueReverse(st, false, &out, &errOut); code != 0 || out.String() != "Reversed 1 queued tracks\n" {
		t.Fatalf("single reverse code=%d out=%q", code, out.String())
	}
}

func TestParseArgsDedupeAllPlaylists(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--dedupe-all-playlists"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dedupeAllPlaylists {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--dedupe-all-playlists") {
		t.Fatalf("help missing --dedupe-all-playlists: %q", out.String())
	}
	for _, args := range [][]string{
		{"--dedupe-all-playlists", "--dedupe-playlist", "Road"},
		{"--dedupe-all-playlists", "--stats"},
		{"--dedupe-all-playlists", "--list-playlists"},
		{"--dedupe-all-playlists", "--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDedupeAllPlaylists(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "flac", Path: "/m/flac.flac", Title: "Alpha", Artist: "X", FileFormat: "FLAC"}, 1); err != nil {
		t.Fatal(err)
	}
	// Road: a (MP3 Alpha X/A) and flac (FLAC Alpha X/A) duplicate -> keep flac.
	for i, id := range []string{"a", "flac", "b"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	chill, err := st.CreatePlaylist("Chill")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(chill.ID, "c", 0); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runDedupeAllPlaylists(st, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	want := "Deduplicated Favorites: removed 0 tracks\n" +
		"Deduplicated Road: removed 1 tracks\n" +
		"Deduplicated Chill: removed 0 tracks\n" +
		"Deduplicated 3 playlists: removed 1 tracks\n"
	if out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}
	got, err := st.GetPlaylistTracks(road.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "flac" || got[1].ID != "b" {
		t.Fatalf("Road after dedupe = %+v", got)
	}
	// Second run reports zero removals and leaves playlists unchanged.
	out.Reset()
	if code := runDedupeAllPlaylists(st, false, &out, &errOut); code != 0 {
		t.Fatalf("second code=%d stderr=%q", code, errOut.String())
	}
	want2 := "Deduplicated Favorites: removed 0 tracks\n" +
		"Deduplicated Road: removed 0 tracks\n" +
		"Deduplicated Chill: removed 0 tracks\n" +
		"Deduplicated 3 playlists: removed 0 tracks\n"
	if out.String() != want2 {
		t.Fatalf("second stdout = %q, want %q", out.String(), want2)
	}
}

func TestParseArgsClearLyricsCache(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--clear-lyrics-cache"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.clearLyricsCache {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--clear-lyrics-cache") {
		t.Fatalf("help missing --clear-lyrics-cache: %q", out.String())
	}
	for _, args := range [][]string{
		{"--clear-lyrics-cache", "--clear-lyrics-offsets"},
		{"--clear-lyrics-cache", "--stats"},
		{"--clear-lyrics-cache", "--clear-queue"},
		{"--clear-lyrics-cache", "--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunClearLyricsCache(t *testing.T) {
	cacheHome := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	var out, errOut bytes.Buffer
	// No cache directory yet: zero entries, still prints the summary.
	if code := runClearLyricsCache(false, &out, &errOut); code != 0 || out.String() != "Cleared 0 lyrics cache entries\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	dir, err := store.LyricsCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.json", "two.json", ".cache-xyz.tmp", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runClearLyricsCache(false, &out, &errOut); code != 0 || out.String() != "Cleared 2 lyrics cache entries\n" {
		t.Fatalf("clear code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	remaining, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].Name() != "notes.txt" {
		t.Fatalf("remaining = %v, want only notes.txt", remaining)
	}
}

func TestParseArgsListLyricsOffsets(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--list-lyrics-offsets"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.listLyricsOffsets || cli.listLyricsOffsetsJSON {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--list-lyrics-offsets-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.listLyricsOffsets || !cli.listLyricsOffsetsJSON {
		t.Fatalf("json cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--list-lyrics-offsets ", "--list-lyrics-offsets-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--list-lyrics-offsets", "--list-lyrics-offsets-json"},
		{"--list-lyrics-offsets", "--stats"},
		{"--list-lyrics-offsets-json", "--list-settings-json"},
		{"--list-lyrics-offsets", "--clear-lyrics-offsets"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListLyricsOffsets(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Empty: text prints 0 lyrics offsets, JSON prints [].
	if code := runListLyricsOffsets(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 lyrics offsets\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Seed offsets: b first so sorting is exercised; add an orphan and a bad value.
	if err := st.SetSettings(map[string]string{
		store.KeyLyricsOffsetPrefix + "b":     "-500",
		store.KeyLyricsOffsetPrefix + "a":     "1500",
		store.KeyLyricsOffsetPrefix + "ghost": "700",
		store.KeyLyricsOffsetPrefix + "c":     "oops",
		store.KeyVolume:                       "0.8",
	}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListLyricsOffsets(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("text code=%d stderr=%q", code, errOut.String())
	}
	wantText := "/m/a.mp3\t1500\t+1.5s\n/m/b.mp3\t-500\t-0.5s\n/m/c.mp3\t0\t+0.0s\n3 lyrics offsets\n"
	if out.String() != wantText {
		t.Fatalf("text out = %q, want %q", out.String(), wantText)
	}
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got []lyricsOffsetJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 4 {
		t.Fatalf("json = %+v, want 4 entries", got)
	}
	wantIDs := []string{"a", "b", "c", "ghost"}
	for i, id := range wantIDs {
		if got[i].TrackID != id {
			t.Fatalf("entry %d = %+v, want track %s", i, got[i], id)
		}
	}
	if got[0].Path == nil || *got[0].Path != "/m/a.mp3" || got[0].OffsetMs != 1500 {
		t.Fatalf("entry a = %+v", got[0])
	}
	if got[3].Path != nil || got[3].OffsetMs != 700 {
		t.Fatalf("orphan entry = %+v, want path nil offset 700", got[3])
	}
	if got[2].OffsetMs != 0 {
		t.Fatalf("bad value entry = %+v, want offset 0", got[2])
	}
}

func TestParseArgsDryRun(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--clear-queue", "--dry-run"},
		{"--clear-history", "--dry-run"},
		{"--clear-stats", "--dry-run"},
		{"--clear-lyrics-offsets", "--dry-run"},
		{"--clear-lyrics-cache", "--dry-run"},
		{"--unset-setting", "volume", "--dry-run"},
		{"--delete-playlist", "Road", "--dry-run"},
		{"--queue-remove", "/m/a.mp3", "--dry-run"},
		{"--queue-prune", "--dry-run"},
		{"--playlist-add", "Road", "--track", "/m/a.mp3", "--dry-run"},
		{"--playlist-remove", "Road", "--track", "/m/a.mp3", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.dryRun {
			t.Fatalf("%v: cli = %+v", args, cli)
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--dry-run") {
		t.Fatalf("help missing --dry-run: %q", out.String())
	}
	for _, args := range [][]string{
		{"--dry-run"},
		{"--stats", "--dry-run"},
		{"--history", "--dry-run"},
		{"--clear-queue", "--stats", "--dry-run"},
		{"--clear-queue", "--clear-history", "--dry-run"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDryRunPreviewsWithoutChangingData(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := saveQueueIDs(st, []string{"a", "b", "missing"}); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("a", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("c", base.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSettings(map[string]string{
		store.KeyLyricsOffsetPrefix + "a": "1500",
		store.KeyLyricsOffsetPrefix + "b": "-500",
		store.KeyVolume:                   "0.8",
		store.KeyLanguage:                 "zh",
	}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Queue dry run reports all 3 persisted IDs (including dangling).
	if code := runClearQueue(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 3 queued tracks\n" {
		t.Fatalf("queue dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b","missing"]` {
		t.Fatalf("queue changed by dry run: %q", raw)
	}
	out.Reset()
	if code := runClearHistory(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 2 history entries\n" {
		t.Fatalf("history dry code=%d out=%q", code, out.String())
	}
	if n, _ := st.HistoryCount(); n != 2 {
		t.Fatalf("history changed by dry run: %d", n)
	}
	out.Reset()
	if code := runClearStats(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 2 play stats\n" {
		t.Fatalf("stats dry code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runClearLyricsOffsets(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 2 lyrics offsets\n" {
		t.Fatalf("offsets dry code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runUnsetSettings(st, []string{"volume", "missing", "volume", " language "}, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 settings\n" {
		t.Fatalf("unset dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	all, _ := st.AllSettings()
	if all[store.KeyVolume] != "0.8" || all[store.KeyLanguage] != "zh" || all[store.KeyLyricsOffsetPrefix+"a"] != "1500" {
		t.Fatalf("settings changed by dry run: %v", all)
	}
	// Real runs after dry run still see the full data.
	out.Reset()
	if code := runClearQueue(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 3 queued tracks\n" {
		t.Fatalf("queue real code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runClearLyricsOffsets(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 lyrics offsets\n" {
		t.Fatalf("offsets real code=%d out=%q", code, out.String())
	}
	// Lyrics cache dry run counts json entries and leaves the files in place.
	cacheHome := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	dir, err := store.LyricsCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.json", "two.json", ".cache-xyz.tmp"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runClearLyricsCache(true, &out, &errOut); code != 0 || out.String() != "Would clear 2 lyrics cache entries\n" {
		t.Fatalf("cache dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "one.json")); err != nil {
		t.Fatalf("cache file removed by dry run: %v", err)
	}
	out.Reset()
	if code := runClearLyricsCache(false, &out, &errOut); code != 0 || out.String() != "Cleared 2 lyrics cache entries\n" {
		t.Fatalf("cache real code=%d out=%q", code, out.String())
	}
}

func TestRunDryRunPlaylistAndQueue(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a", "b", "ghost1", "ghost2"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Delete playlist preview: 2 tracks, playlist survives.
	if code := runDeletePlaylist(st, "Road", true, &out, &errOut); code != 0 || out.String() != "Would delete playlist Road with 2 tracks\n" {
		t.Fatalf("delete dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if _, err := st.GetPlaylistByName("Road"); err != nil {
		t.Fatalf("playlist gone after dry run: %v", err)
	}
	// Favorites still refuses deletion in dry-run.
	out.Reset()
	if code := runDeletePlaylist(st, "favorites", true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("favorites dry code=%d stderr=%q", code, errOut.String())
	}
	// Missing playlist still exits 1 in dry-run.
	errOut.Reset()
	if code := runDeletePlaylist(st, "Missing", true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing dry code=%d stderr=%q", code, errOut.String())
	}
	// Playlist add: a and b already present, only c is new.
	out.Reset()
	if code := runPlaylistAddTracks(st, "Road", []string{"/m/a.mp3", "/m/c.mp3", "/m/c.mp3"}, true, &out, &errOut); code != 0 || out.String() != "Would add 1 tracks to Road\n" {
		t.Fatalf("add dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 {
		t.Fatalf("playlist changed by add dry run: %d tracks", len(tracks))
	}
	// Unknown path is still a validation error in dry-run.
	errOut.Reset()
	if code := runPlaylistAddTracks(st, "Road", []string{"/m/unknown.mp3"}, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("add unknown dry code=%d stderr=%q", code, errOut.String())
	}
	// Playlist remove: a and b present, c absent.
	out.Reset()
	if code := runPlaylistRemoveTracks(st, "Road", []string{"/m/a.mp3", "/m/c.mp3", "/m/a.mp3"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 1 tracks from Road\n" {
		t.Fatalf("remove dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 {
		t.Fatalf("playlist changed by remove dry run: %d tracks", len(tracks))
	}
	// Queue remove: a matches once in the queue.
	out.Reset()
	if code := runQueueRemove(st, []string{"/m/a.mp3"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 1 tracks from the queue\n" {
		t.Fatalf("queue remove dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Queue prune: 2 dangling IDs; queue unchanged (still 4 IDs).
	out.Reset()
	if code := runQueuePrune(st, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 missing tracks from the queue\n" {
		t.Fatalf("queue prune dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b","ghost1","ghost2"]` {
		t.Fatalf("queue changed by dry runs: %q", raw)
	}
	// Real runs afterwards see the full data and succeed.
	out.Reset()
	if code := runQueuePrune(st, false, &out, &errOut); code != 0 || out.String() != "Removed 2 missing tracks from the queue\n" {
		t.Fatalf("queue prune real code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runDeletePlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Deleted playlist Road\n" {
		t.Fatalf("delete real code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
}

func TestParseArgsSortQueue(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--sort-queue", "--sort-by", "title"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.sortQueue || cli.sortBy != "title" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--sort-queue", "--sort-by", "artist_album"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.sortQueue || cli.sortBy != "artist_album" {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	help := out.String()
	if !strings.Contains(help, "--sort-queue") || !strings.Contains(help, "sort field for --sort-playlist / --sort-queue") {
		t.Fatalf("help missing sort-queue: %q", help)
	}
	for _, args := range [][]string{
		{"--sort-queue"},
		{"--sort-queue", "--sort-by", "nope"},
		{"--sort-queue", "--sort-by", ""},
		{"--sort-queue", "--sort-by", "title", "--sort-playlist", "Road"},
		{"--sort-playlist", "Road", "--sort-by", "title", "--sort-queue"},
		{"--sort-queue", "--sort-by", "title", "--stats"},
		{"--sort-queue", "--sort-by", "title", "--queue-reverse"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSortQueue(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Empty queue: no change, prints 0.
	if code := runSortQueue(st, "title", false, &out, &errOut); code != 0 || out.String() != "Sorted 0 queued tracks\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != "" {
		t.Fatalf("empty queue setting changed: %q", raw)
	}
	// Single entry: prints 1 and leaves queue alone.
	if err := saveQueueIDs(st, []string{"b"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSortQueue(st, "title", false, &out, &errOut); code != 0 || out.String() != "Sorted 1 queued tracks\n" {
		t.Fatalf("single code=%d out=%q", code, out.String())
	}
	// [b, ghost, a] by title -> [a, ghost, b]; titles Alpha(a) < Beta(b) < Gamma(c).
	if err := saveQueueIDs(st, []string{"b", "ghost", "a"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSortQueue(st, "title", false, &out, &errOut); code != 0 || out.String() != "Sorted 2 queued tracks\n" {
		t.Fatalf("sort code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != `["a","ghost","b"]` {
		t.Fatalf("queue = %q, want [a, ghost, b]", raw)
	}
	// Missing entry keeps slot even when multiple are missing: [b, ghost1, c, ghost2, a] by title -> [a, ghost1, b, ghost2, c].
	if err := saveQueueIDs(st, []string{"b", "ghost1", "c", "ghost2", "a"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSortQueue(st, "title", false, &out, &errOut); code != 0 || out.String() != "Sorted 3 queued tracks\n" {
		t.Fatalf("multi code=%d out=%q", code, out.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["a","ghost1","b","ghost2","c"]` {
		t.Fatalf("queue = %q", raw)
	}
	// Already sorted stays the same.
	if err := saveQueueIDs(st, []string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSortQueue(st, "title", false, &out, &errOut); code != 0 || out.String() != "Sorted 3 queued tracks\n" {
		t.Fatalf("idempotent code=%d out=%q", code, out.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["a","b","c"]` {
		t.Fatalf("sorted queue = %q", raw)
	}
	// artist_album: a (X) vs b (Y) vs c (Comp Artist) -> c, a, b.
	if err := saveQueueIDs(st, []string{"b", "a", "c"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSortQueue(st, "artist_album", false, &out, &errOut); code != 0 || out.String() != "Sorted 3 queued tracks\n" {
		t.Fatalf("artist_album code=%d out=%q", code, out.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["c","a","b"]` {
		t.Fatalf("artist_album queue = %q", raw)
	}
}

func TestParseArgsQueueFromPlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-playlist", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.queuePlaylist != "Road" || cli.queuePlaylistNext != "" {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--queue-playlist-next", "Road"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.queuePlaylistNext != "Road" || cli.queuePlaylist != "" {
		t.Fatalf("next cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	help := out.String()
	if !strings.Contains(help, "--queue-playlist <name>") || !strings.Contains(help, "--queue-playlist-next <name>") {
		t.Fatalf("help missing queue-playlist: %q", help)
	}
	for _, args := range [][]string{
		{"--queue-playlist", "  "},
		{"--queue-playlist-next", ""},
		{"--queue-playlist", "Road", "--queue-playlist-next", "Road"},
		{"--queue-playlist", "Road", "--stats"},
		{"--queue-playlist-next", "Road", "--queue-reverse"},
		{"--queue-playlist", "Road", "--queue", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueFromPlaylist(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"c"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Append: c, a, b.
	if code := runQueueFromPlaylist(st, "Road", false, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 2 tracks from Road\n" {
		t.Fatalf("append code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != `["c","a","b"]` {
		t.Fatalf("queue = %q, want [c,a,b]", raw)
	}
	// Second append: all already queued.
	out.Reset()
	if code := runQueueFromPlaylist(st, "Road", false, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 0 tracks from Road\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["c","a","b"]` {
		t.Fatalf("queue changed: %q", raw)
	}
	// Front insert with one fresh ID: queue [c, a] + playlist [a, b] -> [b, c, a].
	if err := saveQueueIDs(st, []string{"c", "a"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueFromPlaylist(st, "Road", true, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 1 tracks from Road\n" {
		t.Fatalf("front code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["b","c","a"]` {
		t.Fatalf("queue = %q, want [b,c,a]", raw)
	}
	// Front insert on empty queue keeps playlist order.
	if err := saveQueueIDs(st, nil); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueFromPlaylist(st, "Road", true, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 2 tracks from Road\n" {
		t.Fatalf("front empty code=%d out=%q", code, out.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["a","b"]` {
		t.Fatalf("queue = %q, want [a,b]", raw)
	}
	// Favorites case-insensitive maps to display name Favorites.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "c", 0); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueFromPlaylist(st, "FAVORITES", false, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 1 tracks from Favorites\n" {
		t.Fatalf("favorites code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Empty playlist prints 0.
	if _, err := st.CreatePlaylist("Empty"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueFromPlaylist(st, "Empty", false, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 0 tracks from Empty\n" {
		t.Fatalf("empty playlist code=%d out=%q", code, out.String())
	}
	// Unknown playlist exits 1 with readable error.
	errOut.Reset()
	if code := runQueueFromPlaylist(st, "Missing", false, "", "", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsDuplicateReport(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--duplicate-report"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.duplicateReport || cli.duplicateReportJSON {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--duplicate-report-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.duplicateReportJSON || cli.duplicateReport {
		t.Fatalf("json cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--duplicate-report ", "--duplicate-report-json", "--duplicate-report-m3u <path>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--duplicate-report", "--duplicate-report-json"},
		{"--duplicate-report", "--stats"},
		{"--duplicate-report-json", "--dedupe-playlist", "Road"},
		{"--duplicate-report-m3u", "/tmp/best.m3u"},
		{"--duplicate-report", "--duplicate-report-m3u"},
		{"--duplicate-report", "--duplicate-report-m3u", "  "},
		{"--duplicate-report-m3u", "/tmp/best.m3u", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
	for _, args := range [][]string{
		{"--duplicate-report", "--duplicate-report-m3u", "/tmp/best.m3u"},
		{"--duplicate-report-json", "--duplicate-report-m3u", "/tmp/best.m3u"},
		{"--duplicate-report", "--duplicate-report-m3u", "/tmp/best.m3u", "--dry-run"},
		{"--duplicate-report", "--duplicate-report-m3u", "/tmp/best.m3u", "--absolute"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if !got.run || got.code != 0 || got.duplicateReportM3U != "/tmp/best.m3u" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDuplicateReport(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "dups.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	// No duplicates yet.
	var out, errOut bytes.Buffer
	if code := runDuplicateReport(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 duplicate groups\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runDuplicateReportJSON(st, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json code=%d out=%q", code, out.String())
	}
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: time.Minute, Size: 100},
		{ID: "b", Path: "/m/b.flac", Title: "SONG", Artist: "ARTIST", Album: "album", FileFormat: "FLAC", Duration: 2 * time.Minute, Size: 200},
		{ID: "c", Path: "/m/c.mp3", Title: "Other", Artist: "Artist", Album: "Album", FileFormat: "MP3"},
		{ID: "d", Path: "/m/d.mp3", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: 3 * time.Minute, Size: 300},
		{ID: "e", Path: "/m/e.mp3", Title: "Zeta", Artist: "Zed", Album: "Z", FileFormat: "MP3"},
		{ID: "f", Path: "/m/f.wav", Title: "Zeta", Artist: "Zed", Album: "Z", FileFormat: "WAV"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runDuplicateReport(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	// Groups sorted by artist then album then title: Artist/Album/Song (3 tracks, FLAC best), Zed/Z/Zeta (2, WAV best).
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 || lines[0] != "Artist\tAlbum\tSong\t3\tFLAC" || lines[1] != "Zed\tZ\tZeta\t2\tWAV" || lines[2] != "2 duplicate groups" {
		t.Fatalf("text out = %q", lines)
	}
	out.Reset()
	if code := runDuplicateReportJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var groups []duplicateReportJSONGroup
	if err := json.Unmarshal(out.Bytes(), &groups); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(groups) != 2 {
		t.Fatalf("groups = %+v", groups)
	}
	g := groups[0]
	if g.Artist != "Artist" || g.Album != "Album" || g.Title != "Song" || g.BestFormat != "FLAC" || len(g.Tracks) != 3 {
		t.Fatalf("group 0 = %+v", g)
	}
	// Library default order for these tracks is id a, b, d (same artist/album/title sorted by path? verify IDs order preserved from AllTracks).
	ids := []string{g.Tracks[0].ID, g.Tracks[1].ID, g.Tracks[2].ID}
	for _, id := range []string{"a", "b", "d"} {
		found := false
		for _, got := range ids {
			if got == id {
				found = true
			}
		}
		if !found {
			t.Fatalf("group 0 tracks = %v, missing %s", ids, id)
		}
	}
	if g.Tracks[1].Format != "FLAC" || g.Tracks[1].Duration != 120000 || g.Tracks[1].Size != 200 {
		t.Fatalf("track b = %+v", g.Tracks[1])
	}
	if groups[1].BestFormat != "WAV" || len(groups[1].Tracks) != 2 {
		t.Fatalf("group 1 = %+v", groups[1])
	}
	// Shared identity: dedupePlaylistTracks removes one of the three copies of Song.
	_, removed := dedupePlaylistTracks([]library.Track{tracks[0], tracks[1], tracks[2]})
	if removed != 1 {
		t.Fatalf("dedupe removed = %d, want 1", removed)
	}
}

func TestParseArgsCoverCache(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--cover-cache-info"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.coverCacheInfo || cli.clearCoverCache {
		t.Fatalf("info cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--clear-cover-cache", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.clearCoverCache || !cli.dryRun {
		t.Fatalf("clear cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--cover-cache-info", "--clear-cover-cache"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--cover-cache-info", "--dry-run"},
		{"--cover-cache-info", "--stats"},
		{"--clear-cover-cache", "--clear-lyrics-cache"},
		{"--clear-cover-cache", "--list-settings"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunCoverCacheInfoAndClear(t *testing.T) {
	st := openTestStore(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir, err := store.CoverCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runCoverCacheInfo(st, &out, &errOut); code != 0 || out.String() != "Cover cache: 0 files, 0 B\n" {
		t.Fatalf("empty info code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	for _, name := range []string{"a.jpg", "b.jpg"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte{1}, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runCoverCacheInfo(st, &out, &errOut); code != 0 || out.String() != "Cover cache: 2 files, 2 B\n" {
		t.Fatalf("info code=%d out=%q", code, out.String())
	}
	// Dry run counts files, deletes nothing.
	out.Reset()
	if code := runClearCoverCache(true, &out, &errOut); code != 0 || out.String() != "Would clear 2 cover cache entries\n" {
		t.Fatalf("dry code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "a.jpg")); err != nil {
		t.Fatalf("file removed by dry run: %v", err)
	}
	out.Reset()
	if code := runClearCoverCache(false, &out, &errOut); code != 0 || out.String() != "Cleared 2 cover cache entries\n" {
		t.Fatalf("clear code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "sub" {
		t.Fatalf("remaining = %v, want only sub dir", entries)
	}
	// Larger size formats with KB.
	big := make([]byte, 1536)
	if err := os.WriteFile(filepath.Join(dir, "big.jpg"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runCoverCacheInfo(st, &out, &errOut); code != 0 || out.String() != "Cover cache: 1 files, 1.5 KB\n" {
		t.Fatalf("kb info code=%d out=%q", code, out.String())
	}
}

func TestParseArgsPaths(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--paths"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.printPaths || cli.printPathsJSON {
		t.Fatalf("paths cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--paths-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.printPathsJSON || cli.printPaths {
		t.Fatalf("paths json cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--paths  ", "--paths-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--paths", "--paths-json"},
		{"--paths", "--stats"},
		{"--paths-json", "--list-settings-json"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPaths(t *testing.T) {
	dataHome := t.TempDir()
	cacheHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	st := openTestStore(t)
	var out, errOut bytes.Buffer
	if code := runPaths(st, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	wantLines := []string{
		"data_dir\t" + filepath.Join(dataHome, "music-tui"),
		"db_path\t" + st.Path(),
		"cover_cache_dir\t" + filepath.Join(cacheHome, "music-tui", "covers"),
		"lyrics_cache_dir\t" + filepath.Join(cacheHome, "music-tui", "lyrics"),
		"music_dir\t",
	}
	if got := strings.Split(strings.TrimRight(out.String(), "\n"), "\n"); strings.Join(got, "|") != strings.Join(wantLines, "|") {
		t.Fatalf("paths out = %q, want %q", got, wantLines)
	}
	// Setting a music dir surfaces in both text and JSON.
	if err := st.SetSetting(store.KeyMusicDir, "/music/lib"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runPathsJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got pathsInfo
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.MusicDir != "/music/lib" || got.DataDir != filepath.Join(dataHome, "music-tui") || got.DBPath != st.Path() ||
		got.CoverCacheDir != filepath.Join(cacheHome, "music-tui", "covers") || got.LyricsCacheDir != filepath.Join(cacheHome, "music-tui", "lyrics") {
		t.Fatalf("json = %+v", got)
	}
	out.Reset()
	_ = runPaths(st, &out, &errOut)
	if !strings.Contains(out.String(), "music_dir\t/music/lib\n") {
		t.Fatalf("text missing music_dir: %q", out.String())
	}
}

func TestParseArgsSessionInfo(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--session"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.sessionInfo || cli.sessionInfoJSON {
		t.Fatalf("session cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--session-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.sessionInfoJSON || cli.sessionInfo {
		t.Fatalf("session json cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--session  ", "--session-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--session", "--session-json"},
		{"--session", "--stats"},
		{"--session-json", "--paths-json"},
		{"--session", "--history"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSessionInfo(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runSessionInfo(st, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d stderr=%q", code, errOut.String())
	}
	wantEmpty := "Last track: -\nPosition: 0:00:00\nWas playing: no\nVolume: -\nSpeed: 1.00x\nSeek step: 5s\nVolume step: 0.10\nRecent plays limit: 5\nLyrics offset step: 500ms\nPlay mode: 0\nLo-fi: 0\nChip options: -\nQueue: 0 tracks\nQueue skipped: 0\nLocal view: tracks\nTheme: mocha\nIcon set: nerd\nResume positions: 0\n"
	if out.String() != wantEmpty {
		t.Fatalf("empty out = %q, want %q", out.String(), wantEmpty)
	}
	out.Reset()
	if code := runSessionInfoJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("empty json code=%d stderr=%q", code, errOut.String())
	}
	var empty sessionJSON
	if err := json.Unmarshal(out.Bytes(), &empty); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if empty.LastTrack != nil || empty.Volume != nil || empty.LastTrackID != "" || empty.WasPlaying || empty.QueueCount != 0 || empty.LocalView != "tracks" {
		t.Fatalf("empty json = %+v", empty)
	}
	// Populated session.
	if err := st.SetSettings(map[string]string{
		store.KeyLastTrackID:    "a",
		store.KeyLastPositionMs: "65000",
		store.KeyWasPlaying:     store.ValWasPlayingYes,
		store.KeyVolume:         "0.8",
		store.KeyPlayMode:       "2",
		store.KeyRetroIdx:       "3",
		store.KeyChip8Options:   "--sf2 nes",
		store.KeyQueueIDs:       `["a","b"]`,
		store.KeyLocalView:      "genres",
	}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSessionInfo(st, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	wantFull := "Last track: X - Alpha (/m/a.mp3)\nPosition: 0:01:05\nWas playing: yes\nVolume: 0.8\nSpeed: 1.00x\nSeek step: 5s\nVolume step: 0.10\nRecent plays limit: 5\nLyrics offset step: 500ms\nPlay mode: 2\nLo-fi: 3\nChip options: --sf2 nes\nQueue: 2 tracks\nQueue skipped: 0\nLocal view: genres\nTheme: mocha\nIcon set: nerd\nResume positions: 0\n"
	if out.String() != wantFull {
		t.Fatalf("full out = %q, want %q", out.String(), wantFull)
	}
	out.Reset()
	if code := runSessionInfoJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got sessionJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.LastTrackID != "a" || got.LastTrack == nil || got.LastTrack.ID != "a" || got.LastTrack.Artist != "X" || got.LastTrack.Title != "Alpha" || got.LastTrack.Path != "/m/a.mp3" {
		t.Fatalf("last track = %+v", got.LastTrack)
	}
	if got.PositionMs != 65000 || !got.WasPlaying || got.Volume == nil || *got.Volume != 0.8 || got.PlayMode != 2 || got.RetroIdx != 3 || got.Chip8Options != "--sf2 nes" || got.QueueCount != 2 || got.LocalView != "genres" {
		t.Fatalf("json = %+v", got)
	}
	// Unknown local_view falls back to tracks.
	if err := st.SetSettings(map[string]string{store.KeyLocalView: "bogus"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	_ = runSessionInfo(st, &out, &errOut)
	if !strings.Contains(out.String(), "Local view: tracks\n") {
		t.Fatalf("bogus local view out = %q", out.String())
	}
	out.Reset()
	_ = runSessionInfoJSON(st, &out, &errOut)
	var bogus sessionJSON
	if err := json.Unmarshal(out.Bytes(), &bogus); err != nil || bogus.LocalView != "tracks" {
		t.Fatalf("bogus local view json = %+v err=%v", bogus, err)
	}
	// Removed track: id kept, track null.
	if err := st.SetSettings(map[string]string{store.KeyLastTrackID: "gone"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	_ = runSessionInfo(st, &out, &errOut)
	if !strings.Contains(out.String(), "Last track: -\n") {
		t.Fatalf("removed track out = %q", out.String())
	}
	out.Reset()
	_ = runSessionInfoJSON(st, &out, &errOut)
	got = sessionJSON{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.LastTrack != nil || got.LastTrackID != "gone" {
		t.Fatalf("removed json = %+v", got)
	}
}

func TestParseArgsHistoryLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--history", "--limit", "2"},
		{"--history-json", "--limit", "5"},
		{"--top-played", "--limit", "3", "--sort-by-field", "title"},
		{"--top-played-json", "--limit", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.historyLimit <= 0 {
			t.Fatalf("%v: cli = %+v", args, cli)
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--limit <n>") {
		t.Fatalf("help missing --limit: %q", out.String())
	}
	for _, args := range [][]string{
		{"--history", "--limit", "0"},
		{"--history", "--limit", "-1"},
		{"--limit", "2"},
		{"--limit", "2", "--stats"},
		{"--top-played", "--limit", "2", "--history"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunHistoryLimit(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.RecordPlayAt(id, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"a", "a", "a", "b", "b"} {
		if err := st.RecordPlay(id); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	// Default order newest first: c, b, a; limit 2 keeps c, b.
	if code := runHistory(st, "", "", "", 2, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("history code=%d stderr=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	// RecordPlay resets the played time to now; b was played last, so the
	// newest two entries are Beta then Alpha.
	if len(lines) != 3 || lines[2] != "2 history entries" || !strings.Contains(lines[0], "\tBeta\t") || !strings.Contains(lines[1], "\tAlpha\t") {
		t.Fatalf("history limit = %q", lines)
	}
	// Sort by title first then limit: Alpha, Beta.
	out.Reset()
	if code := runHistory(st, "", "", "title", 2, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("sorted history code=%d", code)
	}
	lines = strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], "\tAlpha\t") || !strings.Contains(lines[1], "\tBeta\t") {
		t.Fatalf("sorted history limit = %q", lines)
	}
	// JSON limit 2 after title sort.
	out.Reset()
	if code := runHistoryJSON(st, "", "title", 2, 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d", code)
	}
	var hv []historyJSONEntry
	if err := json.Unmarshal(out.Bytes(), &hv); err != nil {
		t.Fatal(err)
	}
	if len(hv) != 2 || hv[0].Title != "Alpha" || hv[1].Title != "Beta" {
		t.Fatalf("json limit = %+v", hv)
	}
	// Top played: a(4), b(2), c(1); limit 1 after title sort picks Alpha (a).
	out.Reset()
	if code := runTopPlayed(st, "", "", "title", 1, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("top code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "X\tAlpha\t/m/a.mp3\t4\n1 tracks\n" {
		t.Fatalf("top limit out = %q", out.String())
	}
	// Export M3U with sort + limit contains only the first sorted entry.
	path := filepath.Join(t.TempDir(), "t.m3u")
	out.Reset()
	if code := runTopPlayed(st, path, "", "title", 1, 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("export code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 1 tracks to "+path+"\n" {
		t.Fatalf("export summary = %q", out.String())
	}
	paths, err := library.ParseM3U(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || paths[0] != "/m/a.mp3" {
		t.Fatalf("exported = %v, want [/m/a.mp3]", paths)
	}
	// Limit larger than entry count is a no-op; JSON top limit works.
	out.Reset()
	if code := runTopPlayedJSON(st, "", "title", 2, 0, &out, &errOut); code != 0 {
		t.Fatalf("top json code=%d", code)
	}
	var tv []topPlayedJSONEntry
	if err := json.Unmarshal(out.Bytes(), &tv); err != nil {
		t.Fatal(err)
	}
	if len(tv) != 2 || tv[0].Title != "Alpha" || tv[1].Title != "Beta" {
		t.Fatalf("top json limit = %+v", tv)
	}
}

func TestParseArgsCheckDB(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--check-db"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.checkDB || cli.checkDBJSON {
		t.Fatalf("check cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--check-db-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.checkDBJSON || cli.checkDB {
		t.Fatalf("check json cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--check-db ", "--check-db-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--check-db", "--check-db-json"},
		{"--check-db", "--stats"},
		{"--check-db-json", "--export-backup", "/tmp/x.db"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunCheckDB(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("a"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSettings(map[string]string{store.KeyVolume: "0.8", store.KeyLanguage: "zh"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runCheckDB(st, &out, &errOut); code != 0 {
		t.Fatalf("check code=%d stderr=%q", code, errOut.String())
	}
	want := "Database OK\nTracks: 3\nPlaylists: 1\nHistory: 1\nSettings: 2\n"
	if out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
	out.Reset()
	if code := runCheckDBJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got dbCheckResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if !got.OK || got.Messages == nil || len(got.Messages) != 0 || got.Tracks != 3 || got.Playlists != 1 || got.History != 1 || got.Settings != 2 {
		t.Fatalf("json = %+v", got)
	}
	// Corrupt result rendering: Messages present -> text prints Corrupt lines
	// and exits 1; JSON keeps ok=false.  Exercise the pure renderer paths by
	// asserting the JSON shape of a corrupt result directly.
	corrupt := dbCheckResult{OK: false, Messages: []string{"page 1: bad"}, Tracks: 3}
	raw, err := json.Marshal(corrupt)
	if err != nil || !strings.Contains(string(raw), `"ok":false`) || !strings.Contains(string(raw), `"page 1: bad"`) {
		t.Fatalf("corrupt JSON = %s err=%v", raw, err)
	}
}

func TestReadmeCommandLineFlagsMatchHelp(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	text := string(readme)
	start := strings.Index(text, "## 命令行 / Command Line")
	if start < 0 {
		t.Fatal("README missing Command Line section")
	}
	rest := text[start+len("## 命令行 / Command Line"):]
	end := strings.Index(rest, "\n## ")
	if end < 0 {
		end = len(rest)
	}
	section := rest[:end]

	var out, errOut bytes.Buffer
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	helpFlags := map[string]bool{}
	flagRe := regexp.MustCompile(`--[a-z0-9-]+`)
	for _, f := range flagRe.FindAllString(out.String(), -1) {
		helpFlags[f] = true
	}
	// Collect every flag that appears inside a backtick code span in the
	// section: paired options such as --against-playlist share one span with
	// their primary flag.
	readmeFlags := map[string]bool{}
	for _, span := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(section, -1) {
		for _, f := range flagRe.FindAllString(span[1], -1) {
			readmeFlags[f] = true
		}
	}
	for f := range helpFlags {
		if !readmeFlags[f] {
			t.Errorf("--help lists %s but the README Command Line section does not", f)
		}
	}
	for f := range readmeFlags {
		if !helpFlags[f] {
			t.Errorf("README Command Line section lists %s but --help does not", f)
		}
	}
}

func TestParseArgsScrobbleExport(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--scrobble-export"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.scrobbleExport || cli.scrobbleExportJSON {
		t.Fatalf("scrobble cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--scrobble-export-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.scrobbleExportJSON || cli.scrobbleExport {
		t.Fatalf("scrobble json cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--scrobble-export ", "--scrobble-export-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--scrobble-export", "--scrobble-export-json"},
		{"--scrobble-export", "--history"},
		{"--scrobble-export-json", "--stats"},
		{"--scrobble-export", "--limit", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunScrobbleExport(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runScrobbleExport(st, "", 0, 0, &out, &errOut); code != 0 || out.String() != "0 plays\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runScrobbleExportJSON(st, "", 0, 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json code=%d out=%q", code, out.String())
	}
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	if err := st.RecordPlayAt("c", t2); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", t1); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runScrobbleExport(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	// Oldest first: a (t1) then c (t2).  Seed track c has AlbumArtist Comp Artist and no Album.
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	want0 := "X\tAlpha\t\t2026-01-01T00:00:00Z"
	want1 := "Comp Artist\tGamma\t\t2026-01-02T00:00:00Z"
	if len(lines) != 3 || lines[0] != want0 || lines[1] != want1 || lines[2] != "2 plays" {
		t.Fatalf("lines = %q", lines)
	}
	out.Reset()
	if code := runScrobbleExportJSON(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got []scrobbleJSONEntry
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 || got[0].Artist != "X" || got[0].Title != "Alpha" || got[0].PlayedAt == nil || *got[0].PlayedAt != "2026-01-01T00:00:00Z" {
		t.Fatalf("json = %+v", got)
	}
	if got[1].Artist != "Comp Artist" || got[1].PlayedAt == nil || *got[1].PlayedAt != "2026-01-02T00:00:00Z" {
		t.Fatalf("json[1] = %+v", got[1])
	}
	// Album is preserved when present.
	if err := st.UpsertTrack(library.Track{ID: "d", Path: "/m/d.mp3", Title: "Delta", Artist: "Y", Album: "Zed"}, 9); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("d", t1.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	_ = runScrobbleExport(st, "", 0, 0, &out, &errOut)
	lines = strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 || lines[0] != "Y\tDelta\tZed\t2025-12-31T23:00:00Z" || lines[3] != "3 plays" {
		t.Fatalf("lines with album = %q", lines)
	}
}

func TestParseArgsCompletion(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, sh := range []string{"bash", "zsh", "fish"} {
		cli := parseArgsFull([]string{"--completion", sh}, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.completionShell != sh || cli.completionScript == "" {
			t.Fatalf("--completion %s: cli = %+v", sh, cli)
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--completion <shell>") {
		t.Fatalf("help missing --completion: %q", out.String())
	}
	for _, args := range [][]string{
		{"--completion"},
		{"--completion", ""},
		{"--completion", "powershell"},
		{"--completion", "bash", "--stats"},
		{"--completion", "bash", "--paths"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestCompletionScriptMatchesHelpFlags(t *testing.T) {
	var out, errOut bytes.Buffer
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	helpFlags := map[string]bool{}
	for _, f := range regexp.MustCompile(`--[a-z0-9-]+`).FindAllString(out.String(), -1) {
		helpFlags[strings.TrimPrefix(f, "--")] = true
	}
	bash := parseArgsFull([]string{"--completion", "bash"}, &out, &errOut)
	if !strings.Contains(bash.completionScript, "complete -F _music_tui_complete music-tui") {
		t.Fatalf("bash script missing register line:\n%s", bash.completionScript)
	}
	for want := range helpFlags {
		if want == "help" || want == "version" {
			continue
		}
		if !strings.Contains(bash.completionScript, "--"+want+" ") && !strings.Contains(bash.completionScript, "--"+want+`"`) {
			t.Fatalf("bash script missing --%s", want)
		}
	}
	fish := parseArgsFull([]string{"--completion", "fish"}, &out, &errOut)
	if !strings.Contains(fish.completionScript, "complete -c music-tui -l stats -d 'print library statistics and exit'\n") || strings.Contains(fish.completionScript, "-l h\n") {
		t.Fatalf("fish script wrong:\n%s", fish.completionScript)
	}
	zsh := parseArgsFull([]string{"--completion", "zsh"}, &out, &errOut)
	if !strings.HasPrefix(zsh.completionScript, "#compdef music-tui\n") || !strings.Contains(zsh.completionScript, "compdef _music_tui music-tui") || !strings.Contains(zsh.completionScript, "'--queue-json:print the saved play queue as JSON and exit'") {
		t.Fatalf("zsh script wrong:\n%s", zsh.completionScript)
	}
	// Every fish completion line carries a -d description, and zsh entries
	// all use the '--name:desc' form.
	for _, line := range strings.Split(strings.TrimSpace(fish.completionScript), "\n") {
		if strings.HasPrefix(line, "complete -c music-tui -l ") && !strings.Contains(line, " -d '") && !strings.Contains(line, " -a '") {
			t.Fatalf("fish line without description: %q", line)
		}
	}
	for _, tok := range strings.FieldsFunc(zsh.completionScript, func(r rune) bool { return r == ' ' || r == '(' || r == ')' || r == '\n' }) {
		if strings.HasPrefix(tok, "'--") && !strings.Contains(tok, ":") {
			t.Fatalf("zsh entry without description: %q", tok)
		}
	}
}

func TestCompletionDescriptionsEscaping(t *testing.T) {
	flags := []completionFlag{
		{Name: "z-empty", Usage: "  "},
		{Name: "a-quote", Usage: "it's a 'quoted' flag with: colon and \\ backslash\n and tab\twords"},
	}
	if got := completionDesc("  one\n two\tthree  "); got != "one two three" {
		t.Fatalf("completionDesc = %q", got)
	}
	zsh, err := completionScript("zsh", flags)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(zsh, `'--a-quote:it'\''s a '\''quoted'\'' flag with\: colon and \\ backslash and tab words'`) {
		t.Fatalf("zsh escaping wrong:\n%s", zsh)
	}
	if !strings.Contains(zsh, "'--z-empty'") || strings.Contains(zsh, "'--z-empty:") {
		t.Fatalf("empty usage zsh entry wrong:\n%s", zsh)
	}
	fish, err := completionScript("fish", flags)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fish, `complete -c music-tui -l a-quote -d 'it\'s a \'quoted\' flag with: colon and \\ backslash and tab words'`) {
		t.Fatalf("fish escaping wrong:\n%s", fish)
	}
	if !strings.Contains(fish, "complete -c music-tui -l z-empty\n") || strings.Contains(fish, "z-empty -d") {
		t.Fatalf("empty usage fish entry wrong:\n%s", fish)
	}
	bash, err := completionScript("bash", flags)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(bash, "--a-quote:") || !strings.Contains(bash, "--a-quote ") || strings.Index(bash, "--a-quote") > strings.Index(bash, "--z-empty") {
		t.Fatalf("bash output wrong:\n%s", bash)
	}
	if _, err := completionScript("powershell", flags); err == nil {
		t.Fatal("powershell accepted")
	}
}

func TestParseArgsPlaylistSearchMutation(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--playlist-add-search", "Road", "--query", "s:X"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistAddSearch != "Road" || cli.playlistQuery != "s:X" || cli.playlistRemoveSearch != "" {
		t.Fatalf("add-search cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--playlist-remove-search", "Road", "--query", "t:alpha"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistRemoveSearch != "Road" || cli.playlistQuery != "t:alpha" {
		t.Fatalf("remove-search cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--playlist-add-search <name>", "--playlist-remove-search <name>", "--query <query>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--playlist-add-search", "Road"},
		{"--playlist-remove-search", "Road"},
		{"--query", "s:X"},
		{"--playlist-add-search", "", "--query", "x"},
		{"--playlist-remove-search", " ", "--query", "x"},
		{"--playlist-add-search", "Road", "--query", "  "},
		{"--playlist-add-search", "Road", "--playlist-remove-search", "Road", "--query", "x"},
		{"--playlist-add-search", "Road", "--query", "x", "--stats"},
		{"--playlist-add-search", "Road", "--query", "x", "--playlist-add", "Road"},
		{"--query", "x", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistSearchMutation(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	// Seed tracks: a (Artist X, Alpha), b (Artist Y, Beta), c (AlbumArtist Comp Artist, Gamma).
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Add query "s:X" matches a (already present) + nothing else? s:X matches Artist or AlbumArtist containing x.
	// Use "s:y" which matches only b (Artist Y) — wait c has AlbumArtist "Comp Artist" no y.
	if code := runPlaylistSearchMutation(st, "Road", "y", "", 0, true, false, &out, &errOut); code != 0 || out.String() != "Added 1 tracks to Road\n" {
		t.Fatalf("add code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	if strings.Join(ids, ",") != "a,b" {
		t.Fatalf("playlist = %v, want [a b]", ids)
	}
	// Repeat add: nothing new.
	out.Reset()
	if code := runPlaylistSearchMutation(st, "Road", "y", "", 0, true, false, &out, &errOut); code != 0 || out.String() != "Added 0 tracks to Road\n" {
		t.Fatalf("repeat add code=%d out=%q", code, out.String())
	}
	// Remove query "t:alpha" removes only a.
	out.Reset()
	if code := runPlaylistSearchMutation(st, "Road", "t:alpha", "", 0, false, false, &out, &errOut); code != 0 || out.String() != "Removed 1 tracks from Road\n" {
		t.Fatalf("remove code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 1 || tracks[0].ID != "b" {
		t.Fatalf("playlist after remove = %+v", tracks)
	}
	// Remove non-matching: 0.
	out.Reset()
	if code := runPlaylistSearchMutation(st, "Road", "t:alpha", "", 0, false, false, &out, &errOut); code != 0 || out.String() != "Removed 0 tracks from Road\n" {
		t.Fatalf("remove none code=%d out=%q", code, out.String())
	}
	// Add matching nothing: 0.
	out.Reset()
	if code := runPlaylistSearchMutation(st, "Road", "zzz", "", 0, true, false, &out, &errOut); code != 0 || out.String() != "Added 0 tracks to Road\n" {
		t.Fatalf("add none code=%d out=%q", code, out.String())
	}
	// Favorites maps case-insensitively and reports Favorites.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runPlaylistSearchMutation(st, "FAVORITES", "t:alpha", "", 0, true, false, &out, &errOut); code != 0 || out.String() != "Added 1 tracks to Favorites\n" {
		t.Fatalf("favorites add code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Unknown playlist exits 1.
	errOut.Reset()
	if code := runPlaylistSearchMutation(st, "Missing", "t:alpha", "", 0, true, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsPlaylistDiff(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--playlist-diff", "A", "--against-playlist", "B", "--common"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistDiff != "A" || cli.againstPlaylist != "B" || !cli.diffCommon {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--playlist-diff", "--against-playlist", "--common", "--only-in-target"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s: %q", want, out.String())
		}
	}
	for _, args := range [][]string{
		{"--playlist-diff", "A"},
		{"--against-playlist", "B"},
		{"--playlist-diff", ""},
		{"--playlist-diff", "A", "--against-playlist", ""},
		{"--playlist-diff", "A", "--against-playlist", "B", "--common", "--only-in-target"},
		{"--common", "--against-playlist", "B"},
		{"--only-in-target"},
		{"--playlist-diff", "A", "--against-playlist", "B", "--stats"},
		{"--playlist-diff", "A", "--against-playlist", "B", "--common", "--list-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistDiff(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	if err := st.RenamePlaylist(road.ID, "A"); err != nil {
		t.Fatal(err)
	}
	a, err := st.GetPlaylistByName("A")
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.CreatePlaylist("B")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(a.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{"c", "b", "a"} {
		if err := st.AddTrackToPlaylist(b.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Add a track only in B (d) to make the diff non-empty.
	if err := st.UpsertTrack(library.Track{ID: "d", Path: "/m/d.mp3", Title: "Delta", Artist: "Z"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(b.ID, "d", 3); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Remove a from B so A-only = a, common = b,c, only-in-B = d.
	if err := st.RemoveTrackFromPlaylist(b.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if code := runPlaylistDiff(st, "A", "B", false, false, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("diff code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "X\tAlpha\t/m/a.mp3\n1 tracks in A only\n" {
		t.Fatalf("diff out = %q", out.String())
	}
	out.Reset()
	if code := runPlaylistDiff(st, "A", "B", true, false, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("common code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Y\tBeta\t/m/b.mp3\nComp Artist\tGamma\t/m/c.mp3\n2 common tracks\n" {
		t.Fatalf("common out = %q", out.String())
	}
	out.Reset()
	if code := runPlaylistDiff(st, "A", "B", false, true, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("only-in-target code=%d stderr=%q", code, errOut.String())
	}
	// B order is c,b,d after removing a: only d is in B only.
	if out.String() != "Z\tDelta\t/m/d.mp3\n1 tracks in B only\n" {
		t.Fatalf("only-in-target out = %q", out.String())
	}
	// Empty diff still prints the summary.
	empty, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runPlaylistDiff(st, "A", empty.Name, false, false, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "X\tAlpha\t/m/a.mp3\nY\tBeta\t/m/b.mp3\nComp Artist\tGamma\t/m/c.mp3\n3 tracks in A only\n" {
		t.Fatalf("empty out = %q", out.String())
	}
	// Favorites is matched case-insensitively; missing playlist exits 1.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runPlaylistDiff(st, "FAVORITES", "A", false, true, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("favorites code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "X\tAlpha\t/m/a.mp3\nY\tBeta\t/m/b.mp3\nComp Artist\tGamma\t/m/c.mp3\n3 tracks in A only\n" {
		t.Fatalf("favorites out = %q", out.String())
	}
	out.Reset()
	if code := runPlaylistDiff(st, "Missing", "A", false, false, "", "", 0, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
	out.Reset()
	if code := runPlaylistDiff(st, "A", "Missing", false, false, "", "", 0, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing target code=%d stderr=%q", code, errOut.String())
	}
}

func TestParseArgsSettingsListUnset(t *testing.T) {
	for _, tc := range []struct {
		flag string
		get  func(cliArgs) bool
	}{
		{"--list-settings", func(c cliArgs) bool { return c.listSettings }},
		{"--list-settings-json", func(c cliArgs) bool { return c.listSettingsJSON }},
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull([]string{tc.flag}, &out, &errOut)
		if !cli.run || cli.code != 0 || !tc.get(cli) {
			t.Fatalf("%s: cli = %+v", tc.flag, cli)
		}
		out.Reset()
		_ = parseArgsFull([]string{"--help"}, &out, &errOut)
		if !strings.Contains(out.String(), tc.flag) {
			t.Fatalf("help missing %s", tc.flag)
		}
	}
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--unset-setting", "a", "--unset-setting", "b"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.unsetSettings) != 2 || cli.unsetSettings[0] != "a" || cli.unsetSettings[1] != "b" {
		t.Fatalf("unset cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--unset-setting") {
		t.Fatalf("help missing --unset-setting")
	}
	for _, args := range [][]string{
		{"--unset-setting", ""},
		{"--unset-setting", "   "},
		{"--unset-setting", "a", "--set-setting", "b=1"},
		{"--unset-setting", "a", "--list-settings"},
		{"--list-settings", "--list-settings-json"},
		{"--list-settings-json", "--get-setting", "a"},
		{"--list-settings", "--stats"},
		{"--list-settings-json", "--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListAndUnsetSettings(t *testing.T) {
	st := openTestStore(t)
	var out, errOut bytes.Buffer
	// Empty settings: text prints nothing, JSON prints {}.
	if code := runListSettings(st, "", "", 0, &out, &errOut); code != 0 || out.Len() != 0 {
		t.Fatalf("empty list code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runListSettingsJSON(st, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "{}" {
		t.Fatalf("empty json code=%d out=%q", code, out.String())
	}
	if err := st.SetSettings(map[string]string{"volume": "0.8", "language": "zh", "sort_order": "title"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListSettings(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("list code=%d stderr=%q", code, errOut.String())
	}
	want := "language\tzh\nsort_order\ttitle\nvolume\t0.8\n"
	if out.String() != want {
		t.Fatalf("list out = %q, want %q", out.String(), want)
	}
	out.Reset()
	if code := runListSettingsJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got map[string]string
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 3 || got["volume"] != "0.8" || got["language"] != "zh" || got["sort_order"] != "title" {
		t.Fatalf("json = %v", got)
	}
	// Unset with duplicates and a missing key.
	out.Reset()
	if code := runUnsetSettings(st, []string{"volume", "missing", "volume"}, false, &out, &errOut); code != 0 || out.String() != "Removed 1 settings\n" {
		t.Fatalf("unset code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	remaining, err := st.AllSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 2 || remaining["language"] != "zh" || remaining["sort_order"] != "title" {
		t.Fatalf("after unset = %v", remaining)
	}
}

func TestParseArgsSyncJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--sync-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.syncJSON {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--sync-json") {
		t.Fatalf("help missing --sync-json: %q", out.String())
	}
	for _, args := range [][]string{
		{"--sync-json", "--sync"},
		{"--sync-json", "--stats"},
		{"--sync-json", "--list-playlists"},
		{"--sync-json", "--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSyncJSON(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "syncjson.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runSyncJSON(st, dir, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d stderr=%q", code, errOut.String())
	}
	var got syncJSONResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.Added != 0 || got.Updated != 0 || got.Deleted != 0 || got.Error != nil {
		t.Fatalf("empty sync result = %+v", got)
	}
	// Write a minimal valid WAV track so the sync adds one file.
	writeCLITestWAV(t, filepath.Join(dir, "tone.wav"))
	out.Reset()
	if code := runSyncJSON(st, dir, &out, &errOut); code != 0 {
		t.Fatalf("add code=%d stderr=%q", code, errOut.String())
	}
	got = syncJSONResult{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.Added != 1 || got.Updated != 0 || got.Deleted != 0 || got.Error != nil {
		t.Fatalf("first sync result = %+v", got)
	}
	out.Reset()
	if code := runSyncJSON(st, dir, &out, &errOut); code != 0 {
		t.Fatalf("second code=%d stderr=%q", code, errOut.String())
	}
	got = syncJSONResult{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.Added != 0 || got.Updated != 0 || got.Deleted != 0 {
		t.Fatalf("second sync result = %+v", got)
	}
	// Missing directory exits 1 with no JSON output.
	out.Reset()
	if code := runSyncJSON(st, filepath.Join(dir, "nope"), &out, &errOut); code != 1 || out.Len() != 0 {
		t.Fatalf("missing code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
}

// writeCLITestWAV writes a minimal valid 16-bit mono PCM WAV file.
func writeCLITestWAV(t *testing.T, path string) {
	t.Helper()
	const samples, sampleRate = 400, 8000
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+samples*2))
	b.WriteString("WAVE")
	b.WriteString("fmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(&b, binary.LittleEndian, uint16(2))
	_ = binary.Write(&b, binary.LittleEndian, uint16(16))
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(samples*2))
	for i := 0; i < samples; i++ {
		_ = binary.Write(&b, binary.LittleEndian, int16(0))
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatalf("write wav: %v", err)
	}
}

func TestParseArgsTrackInfo(t *testing.T) {
	for _, tc := range []struct {
		flag string
		get  func(cliArgs) string
	}{
		{"--track-info", func(c cliArgs) string { return c.trackInfo }},
		{"--track-info-json", func(c cliArgs) string { return c.trackInfoJSON }},
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull([]string{tc.flag, "/m/a.mp3"}, &out, &errOut)
		if !cli.run || cli.code != 0 || tc.get(cli) != "/m/a.mp3" {
			t.Fatalf("%s: cli = %+v", tc.flag, cli)
		}
		out.Reset()
		_ = parseArgsFull([]string{"--help"}, &out, &errOut)
		if !strings.Contains(out.String(), tc.flag) {
			t.Fatalf("help missing %s", tc.flag)
		}
	}
	for _, args := range [][]string{
		{"--track-info", ""},
		{"--track-info-json", "  "},
		{"--track-info", "/m/a.mp3", "--stats"},
		{"--track-info-json", "/m/a.mp3", "--list-playlists"},
		{"--track-info", "/m/a.mp3", "--track-info-json", "/m/a.mp3"},
		{"--track-info-json", "/m/a.mp3", "--export-out", "/tmp/x.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunTrackInfo(t *testing.T) {
	st := openTestStore(t)
	added := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := st.UpsertTrack(library.Track{
		ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", AlbumArtist: "AA",
		Album: "Kind of Blue", Year: "1959", TrackNumber: "3", Genre: "Jazz",
		FileFormat: "MP3", Duration: 125 * time.Second, Size: 1024 * 1024,
		SampleRate: 44100, Channels: 2, BitsPerSample: 16, AddedAt: added,
	}, 1); err != nil {
		t.Fatal(err)
	}
	all, err := st.AllTracks()
	if err != nil || len(all) != 1 {
		t.Fatalf("AllTracks = %v, %v", all, err)
	}
	added = all[0].AddedAt.UTC()
	if added.IsZero() {
		t.Fatal("expected AddedAt to be recorded")
	}
	var out, errOut bytes.Buffer
	if code := runTrackInfo(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	want := "Title: Alpha\n" +
		"Artist: X\n" +
		"Album artist: AA\n" +
		"Album: Kind of Blue\n" +
		"Year: 1959\n" +
		"Track: 3\n" +
		"Genre: Jazz\n" +
		"Format: MP3\n" +
		"Duration: 0:02:05\n" +
		"Size: 1 MB\n" +
		"Audio: 44.1 kHz · Stereo · 16-bit\n" +
		"Rating: 0/5\n" +
		"ID: a\n" +
		"Path: /m/a.mp3\n" +
		"Added: " + added.Format(time.RFC3339) + "\n" +
		"Play count: 0\n" +
		"Last played: \n" +
		"First played: \n" +
		"Recent plays: \n" +
		"Playlists: \n"
	if out.String() != want {
		t.Fatalf("text = %q, want %q", out.String(), want)
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got trackInfoJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.ID != "a" || got.Artist != "X" || got.AlbumArtist != "AA" || got.Title != "Alpha" ||
		got.Album != "Kind of Blue" || got.Year != "1959" || got.TrackNumber != "3" || got.Genre != "Jazz" ||
		got.Path != "/m/a.mp3" || got.Format != "MP3" || got.DurationMs != 125000 || got.SizeBytes != 1048576 ||
		got.SampleRate != 44100 || got.Channels != 2 || got.BitsPerSample != 16 || got.PlayCount != 0 ||
		got.LastPlayedAt != nil || got.AddedAt == nil || *got.AddedAt != added.Format(time.RFC3339) {
		t.Fatalf("json = %+v", got)
	}
	if got.FirstPlayedAt != nil || got.RecentPlays == nil || len(got.RecentPlays) != 0 {
		t.Fatalf("json history = %+v, want null first and [] recent", got)
	}
	if got.Playlists == nil || len(got.Playlists) != 0 {
		t.Fatalf("json playlists = %+v, want []", got.Playlists)
	}
	if !strings.Contains(out.String(), `"playlists": []`) {
		t.Fatalf("empty playlists should marshal as []:\n%s", out.String())
	}
	if !strings.Contains(out.String(), `"recent_plays": []`) {
		t.Fatalf("empty recent_plays should marshal as []:\n%s", out.String())
	}
	// Played track: stats and last-played show up.
	playedAt := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	if err := st.RecordPlayAt("a", playedAt); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("json played code=%d", code)
	}
	got = trackInfoJSON{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.PlayCount != 1 || got.LastPlayedAt == nil || *got.LastPlayedAt != playedAt.Format(time.RFC3339) {
		t.Fatalf("json played = %+v", got)
	}
	if got.FirstPlayedAt == nil || *got.FirstPlayedAt != playedAt.Format(time.RFC3339) ||
		len(got.RecentPlays) != 1 || got.RecentPlays[0] != playedAt.Format(time.RFC3339) {
		t.Fatalf("json played history = %+v", got)
	}
	// A second, newer play: first stays earliest, recent is newest first.
	newer := playedAt.Add(2 * time.Hour)
	if err := st.RecordPlayAt("a", newer); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("json twice code=%d", code)
	}
	got = trackInfoJSON{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.FirstPlayedAt == nil || *got.FirstPlayedAt != playedAt.Format(time.RFC3339) ||
		len(got.RecentPlays) != 2 || got.RecentPlays[0] != newer.Format(time.RFC3339) || got.RecentPlays[1] != playedAt.Format(time.RFC3339) {
		t.Fatalf("json two plays history = %+v", got)
	}
	out.Reset()
	if code := runTrackInfo(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("text twice code=%d", code)
	}
	wantRecent := "First played: " + playedAt.Format(time.RFC3339) + "\n" +
		"Recent plays: " + newer.Format(time.RFC3339) + ", " + playedAt.Format(time.RFC3339) + "\n" +
		"Playlists: \n"
	if !strings.HasSuffix(out.String(), wantRecent) {
		t.Fatalf("text history tail = %q, want suffix %q", out.String(), wantRecent)
	}
	// Belonging to playlists shows up in both text and JSON, Favorites first.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	late, err := st.CreatePlaylist("Late Night")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(late.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("json playlists code=%d", code)
	}
	got = trackInfoJSON{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Playlists) != 2 || got.Playlists[0] != "Favorites" || got.Playlists[1] != "Late Night" {
		t.Fatalf("json playlists = %+v", got.Playlists)
	}
	out.Reset()
	if code := runTrackInfo(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("text playlists code=%d", code)
	}
	if !strings.HasSuffix(out.String(), "Playlists: Favorites, Late Night\n") {
		t.Fatalf("text playlists tail = %q", out.String())
	}
	// Missing path exits 1 in both modes.
	out.Reset()
	if code := runTrackInfo(st, "/m/missing.mp3", &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing text code=%d stderr=%q", code, errOut.String())
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/missing.mp3", &out, &errOut); code != 1 || out.Len() != 0 {
		t.Fatalf("missing json code=%d out=%q", code, out.String())
	}
}

func TestRunDuplicateReportM3U(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "dups.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	dir := t.TempDir()
	outPath := filepath.Join(dir, "best.m3u")
	var out, errOut bytes.Buffer
	// Empty library: header-only file.
	if code := runDuplicateReportM3U(st, outPath, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+outPath+"\n" {
		t.Fatalf("empty: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(outPath); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: time.Minute},
		{ID: "b", Path: "/m/b.flac", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "FLAC", Duration: 2 * time.Minute},
		{ID: "c", Path: "/m/c.mp3", Title: "Other", Artist: "Artist", Album: "Album", FileFormat: "MP3"},
		{ID: "d", Path: "/m/d.mp3", Title: "Other", Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: time.Minute},
		{ID: "e", Path: "/m/e.mp3", Title: "Zeta", Artist: "Zed", Album: "Z", FileFormat: "MP3"},
		{ID: "f", Path: "/m/f.wav", Title: "Zeta", Artist: "Zed", Album: "Z", FileFormat: "WAV"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runDuplicateReportM3U(st, outPath, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 3 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runDuplicateReportM3U(st, outPath, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 3 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	// Best members: b (FLAC), d or c (MP3 tie), f (WAV).  Every group's best
	// appears and no non-best member does.
	got := string(data)
	for _, want := range []string{"/m/b.flac", "/m/f.wav", "/m/c.mp3", "/m/d.mp3"} {
		if !strings.Contains(got, want) && want != "/m/c.mp3" && want != "/m/d.mp3" {
			t.Fatalf("m3u missing %s: %q", want, got)
		}
	}
	if strings.Contains(got, "/m/a.mp3") || strings.Contains(got, "/m/e.mp3") {
		t.Fatalf("m3u includes non-best members: %q", got)
	}
	// --query keeps only matching groups; --limit caps them.
	out.Reset()
	filtered := filepath.Join(dir, "zeta.m3u")
	if code := runDuplicateReportM3U(st, filtered, "zeta", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+filtered+"\n" {
		t.Fatalf("filtered: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(filtered); strings.Contains(string(data), "/m/b.flac") || !strings.Contains(string(data), "/m/f.wav") {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	out.Reset()
	limited := filepath.Join(dir, "one.m3u")
	if code := runDuplicateReportM3U(st, limited, "", "", 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+limited+"\n" {
		t.Fatalf("limited: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// --absolute writes absolute paths (already absolute here) and honours the
	// writer without error.
	out.Reset()
	abs := filepath.Join(dir, "abs.m3u")
	if code := runDuplicateReportM3U(st, abs, "", "", 0, true, false, false, &out, &errOut); code != 0 || !strings.HasPrefix(out.String(), "Exported 3 tracks to ") {
		t.Fatalf("absolute: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}

func TestParseArgsHistoryDays(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		days int
	}{
		{[]string{"--history", "--days", "7"}, 7},
		{[]string{"--history-json", "--days", "1"}, 1},
		{[]string{"--scrobble-export", "--days", "30"}, 30},
		{[]string{"--scrobble-export-json", "--days", "14", "--query", "miles"}, 14},
		{[]string{"--history", "--days", "7", "--export-out", "/tmp/h.m3u"}, 7},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.historyDays != tc.days {
			t.Fatalf("%v: cli = %+v stderr=%q", tc.args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--days", "7"},
		{"--days", "7", "--stats"},
		{"--listening-stats", "--days", "7"},
		{"--history", "--days", "0"},
		{"--history", "--days", "-3"},
		{"--history", "--days", "abc"},
		{"--history", "--days"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--days <n>") {
		t.Fatal("help missing --days")
	}
}

func TestRunHistoryDaysWindow(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "hist.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for _, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: time.Minute},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Bill", Album: "Portrait", FileFormat: "MP3", Duration: time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	oldClock := historyClock
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	historyClock = func() time.Time { return now }
	t.Cleanup(func() { historyClock = oldClock })
	// RecordPlayAt writes the recent history entry for each play.
	if err := st.RecordPlayAt("a", now.AddDate(0, 0, -10)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runHistory(st, "", "", "", 0, 1, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("days=1 code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Beta") || strings.Contains(out.String(), "Alpha") || !strings.HasSuffix(out.String(), "1 history entries\n") {
		t.Fatalf("days=1 stdout = %q", out.String())
	}
	out.Reset()
	if code := runHistory(st, "", "", "", 0, 30, false, false, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "2 history entries\n") {
		t.Fatalf("days=30 code=%d out=%q", code, out.String())
	}
	// JSON honours the window and composes with --query.
	out.Reset()
	if code := runHistoryJSON(st, "s:miles", "", 0, 30, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"id": "a"`) || strings.Contains(out.String(), `"id": "b"`) {
		t.Fatalf("json days=30 query = %q", out.String())
	}
	out.Reset()
	if code := runHistoryJSON(st, "", "", 0, 1, &out, &errOut); code != 0 || strings.Contains(out.String(), `"id": "a"`) || !strings.Contains(out.String(), `"id": "b"`) {
		t.Fatalf("json days=1 = %q", out.String())
	}
	// Scrobble exports honour the window too.
	out.Reset()
	if code := runScrobbleExport(st, "", 0, 1, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "1 plays\n") || strings.Contains(out.String(), "Alpha") {
		t.Fatalf("scrobble days=1 = %q", out.String())
	}
	out.Reset()
	if code := runScrobbleExportJSON(st, "", 0, 1, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"title": "Beta"`) || strings.Contains(out.String(), `"title": "Alpha"`) {
		t.Fatalf("scrobble json days=1 = %q", out.String())
	}
	out.Reset()
	if code := runScrobbleExportJSON(st, "", 0, 30, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"title": "Alpha"`) || !strings.Contains(out.String(), `"title": "Beta"`) {
		t.Fatalf("scrobble json days=30 = %q", out.String())
	}
	// M3U export of history follows the window.
	out.Reset()
	m3u := filepath.Join(t.TempDir(), "h.m3u")
	if code := runHistory(st, m3u, "", "", 0, 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+m3u+"\n" {
		t.Fatalf("history export days=1: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(m3u); strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.mp3") {
		t.Fatalf("history m3u = %q", string(data))
	}
	// A window excluding everything yields empty results.
	historyClock = func() time.Time { return now.AddDate(0, 0, 60) }
	out.Reset()
	if code := runHistory(st, "", "", "", 0, 1, false, false, false, &out, &errOut); code != 0 || out.String() != "0 history entries\n" {
		t.Fatalf("stale days=1 = %q", out.String())
	}
}

func TestCompletionValueCandidates(t *testing.T) {
	for _, name := range completionValueOrder {
		cands := completionValueFlags[name]
		if len(cands) == 0 {
			t.Fatalf("no candidates for %s", name)
		}
		for i := 1; i < len(cands); i++ {
			if cands[i-1] >= cands[i] {
				t.Fatalf("%s candidates not sorted/unique: %v", name, cands)
			}
		}
	}
	flags := []completionFlag{
		{Name: "completion", Usage: "print a shell completion script"},
		{Name: "sort-by", Usage: "sort field"},
		{Name: "sort-by-field", Usage: "history sort field"},
		{Name: "stats", Usage: "print stats"},
	}
	// Every table key must be present in the real help flags too.
	var out, errOut bytes.Buffer
	real := parseArgsFull([]string{"--completion", "bash"}, &out, &errOut)
	for name := range completionValueFlags {
		if !strings.Contains(real.completionScript, "--"+name) {
			t.Fatalf("value candidate table names unknown flag --%s", name)
		}
	}
	bash, err := completionScript("bash", flags)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`case "$prev" in`,
		`--completion) COMPREPLY=( $(compgen -W "bash fish zsh" -- "$cur") ); return ;;`,
		`--sort-by-field) COMPREPLY=( $(compgen -W "added album artist duration format genre last_played plays rating title year" -- "$cur") ); return ;;`,
		`--sort-by) COMPREPLY=( $(compgen -W "added album albums artist artist_album duration format genre id key last_played missing name offset path plays rating title tracks value year" -- "$cur") ); return ;;`,
	} {
		if !strings.Contains(bash, want) {
			t.Fatalf("bash script missing %q:\n%s", want, bash)
		}
	}
	zsh, err := completionScript("zsh", flags)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`case "$words[CURRENT-1]" in`,
		`--completion) compadd -- bash fish zsh ;;`,
		`--sort-by-field) compadd -- added album artist duration format genre last_played plays rating title year ;;`,
	} {
		if !strings.Contains(zsh, want) {
			t.Fatalf("zsh script missing %q:\n%s", want, zsh)
		}
	}
	fish, err := completionScript("fish", flags)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"complete -c music-tui -l completion -r -a 'bash fish zsh'\n",
		"complete -c music-tui -l sort-by -r -a 'added album albums artist artist_album duration format genre id key last_played missing name offset path plays rating title tracks value year'\n",
		"complete -c music-tui -l sort-by-field -r -a 'added album artist duration format genre last_played plays rating title year'\n",
	} {
		if !strings.Contains(fish, want) {
			t.Fatalf("fish script missing %q:\n%s", want, fish)
		}
	}
	if strings.Contains(fish, "l stats -r") {
		t.Fatalf("stats should have no value candidates:\n%s", fish)
	}
	// Table entries without a matching flag are simply omitted.
	partial, err := completionScript("zsh", []completionFlag{{Name: "stats", Usage: "x"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(partial, "compadd") {
		t.Fatalf("zsh script emitted candidates for absent flags:\n%s", partial)
	}
}

func TestParseArgsTopPlayedDays(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--top-played", "--days", "7"},
		{"--top-played-json", "--days", "1"},
		{"--top-played", "--days", "30", "--query", "miles"},
		{"--top-played", "--days", "14", "--export-out", "/tmp/top.m3u"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.historyDays == 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--top-played", "--days", "0"},
		{"--top-played-json", "--days", "-1"},
		{"--top-played", "--days", "abc"},
		{"--days", "7", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunTopPlayedDaysWindow(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "top.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for _, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "Miles", FileFormat: "MP3", Duration: time.Minute},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Bill", FileFormat: "MP3", Duration: time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	oldClock := historyClock
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	historyClock = func() time.Time { return now }
	t.Cleanup(func() { historyClock = oldClock })
	if err := st.RecordPlayAt("a", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", now.AddDate(0, 0, -20)); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runTopPlayed(st, "", "", "", 0, 1, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("days=1 code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Alpha") || strings.Contains(out.String(), "Beta") || !strings.HasSuffix(out.String(), "1 tracks\n") {
		t.Fatalf("days=1 stdout = %q", out.String())
	}
	out.Reset()
	if code := runTopPlayed(st, "", "", "", 0, 30, false, false, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "2 tracks\n") {
		t.Fatalf("days=30 code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runTopPlayedJSON(st, "", "", 0, 1, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"id": "a"`) || strings.Contains(out.String(), `"id": "b"`) {
		t.Fatalf("json days=1 = %q", out.String())
	}
	out.Reset()
	if code := runTopPlayedJSON(st, "s:bill", "", 0, 30, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"id": "b"`) || strings.Contains(out.String(), `"id": "a"`) {
		t.Fatalf("json days=30 query = %q", out.String())
	}
	// M3U export follows the window.
	out.Reset()
	m3u := filepath.Join(t.TempDir(), "top.m3u")
	if code := runTopPlayed(st, m3u, "", "", 0, 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+m3u+"\n" {
		t.Fatalf("export days=1: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(m3u); strings.Contains(string(data), "/m/b.mp3") || !strings.Contains(string(data), "/m/a.mp3") {
		t.Fatalf("top m3u = %q", string(data))
	}
	// A stale window excludes everything.
	historyClock = func() time.Time { return now.AddDate(0, 0, 60) }
	out.Reset()
	if code := runTopPlayedJSON(st, "", "", 0, 1, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("stale json = %q", out.String())
	}
}

func TestCSVFieldAndFormat(t *testing.T) {
	cases := map[string]string{
		"plain":        "plain",
		"a,b":          `"a,b"`,
		`say "hi"`:     `"say ""hi"""`,
		"line1\nline2": "\"line1\nline2\"",
		"cr\rhere":     "\"cr\rhere\"",
		"":             "",
		"tab\there":    "tab\there",
	}
	for in, want := range cases {
		if got := csvField(in); got != want {
			t.Fatalf("csvField(%q) = %q, want %q", in, got, want)
		}
	}
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: `Hello, "World"`, Artist: "Miles", Album: "Kind", AlbumArtist: "Miles Davis", Year: "1959", TrackNumber: "3/5", Genre: "Jazz", FileFormat: "MP3", Duration: 3 * time.Minute},
		{ID: "b", Path: "/m/b.flac", Title: "Plain", Artist: "", AlbumArtist: "Bill", Duration: 90 * time.Second},
	}
	got := formatTracksCSV(tracks)
	want := "artist,title,album,album_artist,year,track_number,genre,duration_ms,format,path\n" +
		"Miles,\"Hello, \"\"World\"\"\",Kind,Miles Davis,1959,3/5,Jazz,180000,MP3,/m/a.mp3\n" +
		"Bill,Plain,,Bill,,,,90000,FLAC,/m/b.flac\n"
	if got != want {
		t.Fatalf("formatTracksCSV =\n%q\nwant\n%q", got, want)
	}
	if header := formatTracksCSV(nil); header != tracksCSVHeader+"\n" {
		t.Fatalf("empty csv = %q", header)
	}
}
