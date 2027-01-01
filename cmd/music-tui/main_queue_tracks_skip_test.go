package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestQueueTracksMarksSkippedEntries(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","ghost"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["b"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueueTracksList(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %q", out.String())
	}
	if strings.HasSuffix(lines[0], "⊘") {
		t.Fatalf("unskipped row A has marker: %q", lines[0])
	}
	if !strings.HasSuffix(lines[1], "\t⊘") || !strings.Contains(lines[1], "Beta") {
		t.Fatalf("skipped row B missing marker: %q", lines[1])
	}
	if lines[2] != "2 tracks" {
		t.Fatalf("trailer = %q", lines[2])
	}
	// Without skip flags the marker never appears.
	if err := st.SetSetting(store.KeyQueueSkipped, ""); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueTracksList(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d", code)
	}
	if strings.Contains(out.String(), "⊘") {
		t.Fatalf("unexpected marker without skip flags:\n%s", out.String())
	}
}
