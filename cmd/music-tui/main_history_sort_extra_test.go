package main

import (
	"bytes"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedHistorySortExtraStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/hsort.db")
	if err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "old", Path: "/m/old.mp3", Title: "Old", Artist: "A"},
		{ID: "new", Path: "/m/new.mp3", Title: "New", Artist: "B"},
		{ID: "zero", Path: "/m/zero.mp3", Title: "Zero", Artist: "C"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	// UpsertTrack stamps added_at to the current time; pin distinct values.
	db, err := sql.Open("sqlite3", st.Path())
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-10 * 24 * time.Hour).Unix()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE tracks SET added_at = ? WHERE id = 'old'`, []any{base}},
		{`UPDATE tracks SET added_at = ? WHERE id = 'new'`, []any{base + 5*24*3600}},
		{`UPDATE tracks SET added_at = 0 WHERE id = 'zero'`, nil},
	} {
		if _, err := db.Exec(q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()
	now := time.Now()
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("old", now.Add(-time.Duration(10-i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("new", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestSortByFieldAddedPlaysLastPlayed(t *testing.T) {
	st := seedHistorySortExtraStore(t)
	t.Cleanup(func() { _ = st.Close() })
	oldDesc, oldBy := sortDesc, sortByField
	defer func() { sortDesc, sortByField = oldDesc, oldBy }()

	run := func(mode string, field string, desc bool) string {
		t.Helper()
		sortDesc = desc
		sortByField = ""
		if field == "plays" || field == "last_played" {
			sortByField = field
		}
		primePlayCounts(st)
		var out, errOut bytes.Buffer
		var code int
		switch mode {
		case "history":
			code = runHistory(st, "", "", field, 0, 0, false, false, false, &out, &errOut)
		case "history-json":
			code = runHistoryJSON(st, "", field, 0, 0, &out, &errOut)
		case "top":
			code = runTopPlayed(st, "", "", field, 0, 0, false, false, false, &out, &errOut)
		case "top-json":
			code = runTopPlayedJSON(st, "", field, 0, 0, &out, &errOut)
		}
		if code != 0 {
			t.Fatalf("%s %s code=%d stderr=%q", mode, field, code, errOut.String())
		}
		return out.String()
	}
	first := func(out, a, b string) bool {
		ia, ib := strings.Index(out, a), strings.Index(out, b)
		return ia >= 0 && ib >= 0 && ia < ib
	}
	// History and stats only list played tracks (old and new here); zero has
	// no plays and never appears.
	// added: newest first; desc reverses.
	for _, mode := range []string{"history", "history-json", "top", "top-json"} {
		if out := run(mode, "added", false); !first(out, "New", "Old") {
			t.Errorf("%s added: want New before Old:\n%s", mode, out)
		}
		if out := run(mode, "added", true); !first(out, "Old", "New") {
			t.Errorf("%s added desc: want Old before New:\n%s", mode, out)
		}
	}
	// plays: most played first; desc reverses.
	for _, mode := range []string{"history", "history-json", "top", "top-json"} {
		if out := run(mode, "plays", false); !first(out, "Old", "New") {
			t.Errorf("%s plays: want Old(3) before New(1):\n%s", mode, out)
		}
		if out := run(mode, "plays", true); !first(out, "New", "Old") {
			t.Errorf("%s plays desc: want New before Old:\n%s", mode, out)
		}
	}
	// last_played: most recent first; desc reverses.
	for _, mode := range []string{"history", "history-json", "top", "top-json"} {
		if out := run(mode, "last_played", false); !first(out, "New", "Old") {
			t.Errorf("%s last_played: want New before Old:\n%s", mode, out)
		}
		if out := run(mode, "last_played", true); !first(out, "Old", "New") {
			t.Errorf("%s last_played desc: want Old before New:\n%s", mode, out)
		}
	}
}
