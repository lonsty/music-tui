package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestSessionSummaryExtraFields(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueSkipped, `["a","ghost"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyTheme, "latte"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyIconSet, "emoji"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runSessionInfo(st, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	for _, want := range []string{"Queue: 2 tracks\nQueue skipped: 1\n", "Theme: latte\n", "Icon set: emoji\n"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("session output missing %q:\n%s", want, out.String())
		}
	}
	out.Reset()
	if code := runSessionInfoJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got sessionJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.QueueSkipped != 1 || got.Theme != "latte" || got.IconSet != "emoji" {
		t.Fatalf("json = %+v", got)
	}
}
