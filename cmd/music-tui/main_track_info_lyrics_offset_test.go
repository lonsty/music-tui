package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestTrackInfoLyricsOffset(t *testing.T) {
	st := seedResumeCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runTrackInfo(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if strings.Contains(out.String(), "Lyrics offset") {
		t.Fatalf("unexpected Lyrics offset row without saved offset:\n%s", out.String())
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"a", "-1000"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runTrackInfo(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Lyrics offset: -1.0s\n") {
		t.Fatalf("track info missing Lyrics offset:\n%s", out.String())
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got trackInfoJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.LyricsOffsetMs != -1000 {
		t.Fatalf("lyrics_offset_ms = %d, want -1000", got.LyricsOffsetMs)
	}
	// Unset track reports 0.
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/b.mp3", &out, &errOut); code != 0 {
		t.Fatalf("json b code=%d stderr=%q", code, errOut.String())
	}
	got = trackInfoJSON{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.LyricsOffsetMs != 0 {
		t.Fatalf("unset lyrics_offset_ms = %d, want 0", got.LyricsOffsetMs)
	}
}
