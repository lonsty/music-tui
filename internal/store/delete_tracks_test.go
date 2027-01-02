package store

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestDeleteTracksByIDRemovesRowsAndReferences(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"keep", "dup1", "dup2"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id, Artist: "A", Album: "B"}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"keep", "dup1", "dup2"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("dup1", time.Unix(1000, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("keep", time.Unix(1001, 0)); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(KeyLyricsOffsetPrefix+"dup2", "250"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(KeyLyricsOffsetPrefix+"keep", "100"); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveResumePosition("dup1", 5000); err != nil {
		t.Fatal(err)
	}

	removed, err := st.DeleteTracksByID([]string{"dup1", "dup2", "dup1", ""})
	if err != nil {
		t.Fatalf("DeleteTracksByID: %v", err)
	}
	if removed != 2 {
		t.Fatalf("removed = %d, want 2", removed)
	}
	all, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].ID != "keep" {
		t.Fatalf("tracks after delete = %+v, want only keep", all)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].ID != "keep" {
		t.Fatalf("playlist tracks after delete = %+v, want only keep", tracks)
	}
	if n, err := st.HistoryCount(); err != nil || n != 1 {
		t.Fatalf("history count = %d (err %v), want 1", n, err)
	}
	if got, _ := st.GetSetting(KeyLyricsOffsetPrefix + "dup2"); got != "" {
		t.Fatalf("orphan lyrics offset kept: %q", got)
	}
	if got, _ := st.GetSetting(KeyLyricsOffsetPrefix + "keep"); got != "100" {
		t.Fatalf("valid lyrics offset lost: %q", got)
	}
	rep, err := st.OrphanCounts()
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total() != 0 {
		t.Fatalf("orphan rows remain after delete: %+v", rep)
	}
}

func TestDeleteTracksByIDEmptyAndMissing(t *testing.T) {
	st := openTestStore(t)
	if n, err := st.DeleteTracksByID(nil); err != nil || n != 0 {
		t.Fatalf("empty delete = %d, %v", n, err)
	}
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "a"}, 1); err != nil {
		t.Fatal(err)
	}
	if n, err := st.DeleteTracksByID([]string{"missing"}); err != nil || n != 0 {
		t.Fatalf("missing delete = %d, %v", n, err)
	}
}
