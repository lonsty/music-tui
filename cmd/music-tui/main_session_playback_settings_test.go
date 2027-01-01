package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestSessionSummaryPlaybackSettings(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runSessionInfo(st, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	for _, want := range []string{"Speed: 1.00x\n", "Seek step: 5s\n", "Volume step: 0.10\n", "Recent plays limit: 5\n", "Lyrics offset step: 500ms\n"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("default session missing %q:\n%s", want, out.String())
		}
	}
	for k, v := range map[string]string{
		store.KeyPlaybackSpeed:    "1.50",
		store.KeySeekStep:         "15",
		store.KeyVolumeStep:       "0.20",
		store.KeyRecentPlaysLimit: "10",
		store.KeyLyricsOffsetStep: "1000",
	} {
		if err := st.SetSetting(k, v); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runSessionInfo(st, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	for _, want := range []string{"Speed: 1.50x\n", "Seek step: 15s\n", "Volume step: 0.20\n", "Recent plays limit: 10\n", "Lyrics offset step: 1000ms\n"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("configured session missing %q:\n%s", want, out.String())
		}
	}
	out.Reset()
	if code := runSessionInfoJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got struct {
		Speed              float64 `json:"speed"`
		SeekStepMs         int64   `json:"seek_step_ms"`
		VolumeStep         float64 `json:"volume_step"`
		RecentPlaysLimit   int     `json:"recent_plays_limit"`
		LyricsOffsetStepMs int64   `json:"lyrics_offset_step_ms"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json: %v (%q)", err, out.String())
	}
	if got.Speed != 1.5 || got.SeekStepMs != 15000 || got.VolumeStep != 0.2 || got.RecentPlaysLimit != 10 || got.LyricsOffsetStepMs != 1000 {
		t.Fatalf("json fields = %+v", got)
	}
	// Invalid persisted values fall back to defaults.
	for _, k := range []string{store.KeyPlaybackSpeed, store.KeySeekStep, store.KeyVolumeStep, store.KeyRecentPlaysLimit, store.KeyLyricsOffsetStep} {
		if err := st.SetSetting(k, "garbage"); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runSessionInfo(st, &out, &errOut); code != 0 {
		t.Fatalf("fallback code=%d stderr=%q", code, errOut.String())
	}
	for _, want := range []string{"Speed: 1.00x\n", "Seek step: 5s\n", "Volume step: 0.10\n", "Recent plays limit: 5\n", "Lyrics offset step: 500ms\n"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("fallback session missing %q:\n%s", want, out.String())
		}
	}
}
