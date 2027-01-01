package main

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// seedJSONRatingStore builds a library where track a is rated 4 stars, track
// d is rated 2 stars and the duplicate copies share track c's identity, plus
// play history, a playlist, a queue and a saved session.
func seedJSONRatingStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/jsonrate.db")
	if err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.flac", Title: "Alpha", Artist: "X", Album: "One", FileFormat: "FLAC"},
		{ID: "b", Path: "/m/b.mp3", Title: "Bravo", Artist: "Y", Album: "Two", FileFormat: "MP3"},
		{ID: "c", Path: "/m/c.flac", Title: "Charlie", Artist: "Z", Album: "Three", FileFormat: "FLAC"},
		{ID: "c2", Path: "/m/c2.mp3", Title: "Charlie", Artist: "Z", Album: "Three", FileFormat: "MP3"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.SetTrackRating("a", 4); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTrackRating("c", 2); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(-time.Minute)
	if err := st.RecordPlayAt("a", now); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "b", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["a","gone","b"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLastTrackID, "a"); err != nil {
		t.Fatal(err)
	}
	return st
}

// jsonRatings decodes a JSON array of objects (or a single object) into a
// list of rating values keyed by the given id field, in document order.
func jsonRatings(t *testing.T, raw []byte, idField string) ([]string, []int) {
	t.Helper()
	var objs []map[string]any
	if err := json.Unmarshal(raw, &objs); err != nil {
		t.Fatalf("not a JSON array: %v\n%s", err, raw)
	}
	ids := make([]string, 0, len(objs))
	ratings := make([]int, 0, len(objs))
	for _, o := range objs {
		v, ok := o["rating"]
		if !ok {
			t.Fatalf("object missing rating: %v", o)
		}
		f, ok := v.(float64)
		if !ok {
			t.Fatalf("rating not numeric: %v", v)
		}
		id, _ := o[idField].(string)
		ids = append(ids, id)
		ratings = append(ratings, int(f))
	}
	return ids, ratings
}

func TestAllTrackJSONOutputsCarryRating(t *testing.T) {
	st := seedJSONRatingStore(t)
	var out, errOut bytes.Buffer
	expect := func(name string, run func() int, wantIDs []string, wantRatings []int) {
		t.Helper()
		out.Reset()
		errOut.Reset()
		if code := run(); code != 0 {
			t.Fatalf("%s: code=%d stderr=%q", name, code, errOut.String())
		}
		ids, ratings := jsonRatings(t, out.Bytes(), "id")
		if len(ids) != len(wantIDs) {
			t.Fatalf("%s: got %d objects %v, want %v", name, len(ids), ids, wantIDs)
		}
		for i := range wantIDs {
			if ids[i] != wantIDs[i] || ratings[i] != wantRatings[i] {
				t.Fatalf("%s: [%d] = (%s,%d), want (%s,%d)", name, i, ids[i], ratings[i], wantIDs[i], wantRatings[i])
			}
		}
	}

	// --search-json "" matches every track.
	out.Reset()
	errOut.Reset()
	if code := runSearchJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("search json code=%d err=%q", code, errOut.String())
	}
	byID := map[string]int{}
	{
		var objs []map[string]any
		if err := json.Unmarshal(out.Bytes(), &objs); err != nil {
			t.Fatal(err)
		}
		for _, o := range objs {
			byID[o["id"].(string)] = int(o["rating"].(float64))
		}
	}
	for id, want := range map[string]int{"a": 4, "b": 0, "c": 2, "c2": 0} {
		if got, ok := byID[id]; !ok || got != want {
			t.Fatalf("search-json %s rating = %d (present=%v), want %d", id, got, ok, want)
		}
	}

	out.Reset()
	errOut.Reset()
	if code := runListTracksJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("list-tracks-json code=%d err=%q", code, errOut.String())
	}
	if got := jsonHasRadius(out.Bytes(), "a", 4, "b", 0); !got {
		t.Fatalf("list-tracks-json ratings wrong:\n%s", out.String())
	}

	// Playlist + favorites JSON.
	expect("playlist-tracks-json", func() int {
		return runPlaylistTracksJSON(st, "Road", "", "", 0, &out, &errOut)
	}, []string{"a", "b"}, []int{4, 0})
	// Favorites is empty here, so the array is empty and valid.
	out.Reset()
	if code := runListFavoritesJSON(st, "", "", 0, &out, &errOut); code != 0 || string(bytes.TrimSpace(out.Bytes())) != "[]" {
		t.Fatalf("list-favorites-json code=%d out=%q", code, out.String())
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	expect("list-favorites-json", func() int {
		return runListFavoritesJSON(st, "", "", 0, &out, &errOut)
	}, []string{"a"}, []int{4})

	// Playlist diff JSON carries per-track rating for source/target/common.
	out.Reset()
	if code := runPlaylistDiffJSON(st, "Road", "favorites", true, false, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("playlist-diff-json code=%d err=%q", code, errOut.String())
	}
	if !bytes.Contains(out.Bytes(), []byte(`"rating": 4`)) {
		t.Fatalf("playlist-diff-json missing rating 4:\n%s", out.String())
	}

	// Queue JSON: present entries carry rating, the missing entry keeps its
	// minimal shape without a rating key.
	out.Reset()
	errOut.Reset()
	if code := runQueueJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("queue-json code=%d err=%q", code, errOut.String())
	}
	var qobjs []map[string]any
	if err := json.Unmarshal(out.Bytes(), &qobjs); err != nil {
		t.Fatalf("queue json invalid: %v", err)
	}
	if len(qobjs) != 3 {
		t.Fatalf("queue json len = %d, want 3", len(qobjs))
	}
	if int(qobjs[0]["rating"].(float64)) != 4 {
		t.Fatalf("queue[0] rating = %v", qobjs[0]["rating"])
	}
	if _, has := qobjs[1]["rating"]; has || qobjs[1]["missing"] != true {
		t.Fatalf("queue missing entry = %v", qobjs[1])
	}
	if int(qobjs[2]["rating"].(float64)) != 0 {
		t.Fatalf("queue[2] rating = %v", qobjs[2]["rating"])
	}

	// History, top played and play log.
	expect("history-json", func() int {
		return runHistoryJSON(st, "", "", 0, 0, &out, &errOut)
	}, []string{"a"}, []int{4})
	expect("top-played-json", func() int {
		return runTopPlayedJSON(st, "", "", 0, 0, &out, &errOut)
	}, []string{"a"}, []int{4})
	out.Reset()
	errOut.Reset()
	if code := runPlayLogJSON(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("play-log-json code=%d err=%q", code, errOut.String())
	}
	if !bytes.Contains(out.Bytes(), []byte(`"rating": 4`)) {
		t.Fatalf("play-log-json missing rating:\n%s", out.String())
	}

	// Missing files JSON: a track whose path does not exist.
	missStore, err := store.Open(t.TempDir() + "/miss.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = missStore.Close() }()
	if err := missStore.UpsertTrack(library.Track{ID: "m1", Path: t.TempDir() + "/gone.mp3", Title: "Gone", Artist: "G"}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := missStore.SetTrackRating("m1", 3); err != nil {
		t.Fatal(err)
	}
	expect("missing-files-json", func() int {
		return runMissingFilesJSON(missStore, "", "", 0, &out, &errOut)
	}, []string{"m1"}, []int{3})

	// Duplicate report JSON: group members carry rating.
	out.Reset()
	errOut.Reset()
	if code := runDuplicateReportJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("duplicate-report-json code=%d err=%q", code, errOut.String())
	}
	var groups []struct {
		Tracks []map[string]any `json:"tracks"`
	}
	if err := json.Unmarshal(out.Bytes(), &groups); err != nil {
		t.Fatalf("duplicate report invalid: %v", err)
	}
	if len(groups) != 1 || len(groups[0].Tracks) != 2 {
		t.Fatalf("duplicate groups = %+v", groups)
	}
	seen := map[string]int{}
	for _, tr := range groups[0].Tracks {
		seen[tr["id"].(string)] = int(tr["rating"].(float64))
	}
	if seen["c"] != 2 || seen["c2"] != 0 {
		t.Fatalf("duplicate member ratings = %v, want c=2 c2=0", seen)
	}

	// Session JSON last_track.
	out.Reset()
	errOut.Reset()
	if code := runSessionInfoJSON(st, &out, &errOut); code != 0 {
		t.Fatalf("session-json code=%d err=%q", code, errOut.String())
	}
	var sess struct {
		LastTrack map[string]any `json:"last_track"`
	}
	if err := json.Unmarshal(out.Bytes(), &sess); err != nil {
		t.Fatalf("session json invalid: %v", err)
	}
	if sess.LastTrack == nil || int(sess.LastTrack["rating"].(float64)) != 4 {
		t.Fatalf("session last_track = %v", sess.LastTrack)
	}
}

// jsonHasRadius checks the array holds object id with rating want.
func jsonHasRadius(raw []byte, id string, want int, extraID string, extraWant int) bool {
	var objs []map[string]any
	if err := json.Unmarshal(raw, &objs); err != nil {
		return false
	}
	got := map[string]int{}
	for _, o := range objs {
		sid, _ := o["id"].(string)
		f, ok := o["rating"].(float64)
		if !ok {
			return false
		}
		got[sid] = int(f)
	}
	if v, ok := got[id]; !ok || v != want {
		return false
	}
	if v, ok := got[extraID]; !ok || v != extraWant {
		return false
	}
	return true
}
