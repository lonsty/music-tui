package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistListSortByMissing(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	// Road exists. Create Clean (no missing) and Broken (one missing).
	clean, err := st.CreatePlaylist("Clean")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(clean.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueIDs, `[]`); err != nil {
		t.Fatal(err)
	}
	// Insert a playlist_tracks row pointing at a nonexistent track ID.
	broken, err := st.CreatePlaylist("Broken")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(broken.ID, "ghost-1", 0); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runListPlaylistsJSON(st, "", "missing", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var rows []playlistJSON
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatalf("json: %v (%q)", err, out.String())
	}
	if len(rows) < 2 || rows[0].Name != "Broken" || rows[0].Missing != 1 {
		t.Fatalf("rows = %+v, want Broken first with missing=1", rows)
	}
	// Descending reverses the missing-count order.
	out.Reset()
	descFlag := sortDesc
	sortDesc = true
	defer func() { sortDesc = descFlag }()
	if code := runListPlaylistsJSON(st, "", "missing", 0, &out, &errOut); code != 0 {
		t.Fatalf("desc code=%d stderr=%q", code, errOut.String())
	}
	rows = nil
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if rows[0].Name == "Broken" {
		t.Fatalf("desc rows kept Broken first: %+v", rows)
	}
	sortDesc = descFlag
	// Text list honours --sort-by missing too.
	out.Reset()
	if code := runListPlaylists(st, "", "missing", 0, &out, &errOut); code != 0 {
		t.Fatalf("text code=%d stderr=%q", code, errOut.String())
	}
	firstLine := strings.Split(out.String(), "\n")[0]
	if !strings.HasPrefix(firstLine, "Broken\t") {
		t.Fatalf("first line = %q, want Broken first", firstLine)
	}
}
