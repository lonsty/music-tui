package main

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

// corruptSQLitePage overwrites a leaf page of the play_log time index so
// PRAGMA integrity_check reports errors while the schema still loads and the
// database can be reopened.  The trailing page is avoided because b-tree
// layout shifts as migrations add schema_migrations rows.  The 100-byte file
// header (including the page size at offset 16) is kept.
func corruptSQLitePage(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 100 {
		return false
	}
	pageSize := int(binary.BigEndian.Uint16(data[16:18]))
	if pageSize == 1 {
		pageSize = 65536
	}
	pages := len(data) / pageSize
	if pageSize <= 0 || pages < 2 {
		return false
	}
	db, err := sql.Open("sqlite3", "file:"+path+"?mode=ro")
	if err != nil {
		return false
	}
	var rootPage int
	err = db.QueryRow(`SELECT rootpage FROM sqlite_master WHERE type = 'index' AND name = 'idx_play_log_played_at'`).Scan(&rootPage)
	_ = db.Close()
	if err != nil || rootPage < 2 || rootPage > pages {
		return false
	}
	start := (rootPage - 1) * pageSize
	end := start + pageSize
	if end > len(data) {
		end = len(data)
	}
	for i := start; i < end; i++ {
		data[i] = 0xFF
	}
	return os.WriteFile(path, data, 0o644) == nil
}

func TestCheckDBClosedStoreReportsError(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "closed.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	for name, fn := range map[string]func(*store.Store, io.Writer, io.Writer) int{
		"text": runCheckDB,
		"json": runCheckDBJSON,
	} {
		var out, errOut bytes.Buffer
		if code := fn(st, &out, &errOut); code != 1 {
			t.Errorf("%s: code = %d, want 1", name, code)
		}
		if out.Len() != 0 {
			t.Errorf("%s: stdout = %q, want empty", name, out.String())
		}
		if !bytes.Contains(errOut.Bytes(), []byte("music-tui: check db:")) {
			t.Errorf("%s: stderr = %q, want check db error", name, errOut.String())
		}
	}
}

// TestCheckDBCorruptDatabase exercises the corrupt-result rendering paths.
// A copy of a valid SQLite file with a damaged page makes PRAGMA
// integrity_check return error rows instead of "ok".
func TestCheckDBCorruptDatabase(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyVolume, "0.7"); err != nil {
		t.Fatal(err)
	}
	path := st.Path()
	// Closing the last connection checkpoints the WAL into the main file;
	// then corrupt an interior page while keeping the SQLite header intact.
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	if !corruptSQLitePage(path) {
		t.Fatal("unable to corrupt database page")
	}
	bad, err := store.Open(path)
	if err != nil {
		t.Fatalf("corrupted database could not be reopened: %v", err)
	}
	defer func() { _ = bad.Close() }()
	msgs, err := bad.IntegrityCheck()
	if err != nil {
		t.Fatalf("integrity check on corrupt file: %v", err)
	}
	if len(msgs) == 0 {
		t.Fatal("corruption did not produce integrity_check messages")
	}

	var out, errOut bytes.Buffer
	code := runCheckDB(bad, &out, &errOut)
	if code != 1 {
		t.Fatalf("text corrupt code = %d, want 1", code)
	}
	if !bytes.HasPrefix(out.Bytes(), []byte("Corrupt: ")) {
		t.Fatalf("text corrupt stdout = %q, want Corrupt lines", out.String())
	}
	if bytes.Contains(out.Bytes(), []byte("Database OK")) {
		t.Fatalf("text corrupt stdout contains Database OK: %q", out.String())
	}

	out.Reset()
	code = runCheckDBJSON(bad, &out, &errOut)
	if code != 1 {
		t.Fatalf("json corrupt code = %d, want 1", code)
	}
	var got dbCheckResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.OK || len(got.Messages) == 0 {
		t.Fatalf("json corrupt = %+v, want ok=false with messages", got)
	}
}
