package store

import (
	"reflect"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestPlaylistsForTrackOrderAndFavorites(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	z, err := st.CreatePlaylist("Zeta")
	if err != nil {
		t.Fatal(err)
	}
	m, err := st.CreatePlaylist("Mid")
	if err != nil {
		t.Fatal(err)
	}
	// Insert in order Zeta, Mid and add track a to both plus Favorites.
	if err := st.AddTrackToPlaylist(z.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(m.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	got, err := st.PlaylistsForTrack("a")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Favorites", "Zeta", "Mid"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PlaylistsForTrack(a) = %v, want %v", got, want)
	}
	// Reordered playlists are reflected in the result.
	if err := st.ReorderPlaylists([]string{m.ID, z.ID}); err != nil {
		t.Fatal(err)
	}
	got, err = st.PlaylistsForTrack("a")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Favorites", "Mid", "Zeta"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after reorder = %v, want %v", got, want)
	}
	// Track b is in no playlist.
	if got, err := st.PlaylistsForTrack("b"); err != nil || len(got) != 0 {
		t.Fatalf("PlaylistsForTrack(b) = %v, %v", got, err)
	}
	// Unknown and empty IDs return nil.
	for _, id := range []string{"", "ghost"} {
		if got, err := st.PlaylistsForTrack(id); err != nil || len(got) != 0 {
			t.Fatalf("PlaylistsForTrack(%q) = %v, %v", id, got, err)
		}
	}
	// Removing the track from a playlist drops it from the result.
	if err := st.RemoveTrackFromPlaylist(m.ID, "a"); err != nil {
		t.Fatal(err)
	}
	got, err = st.PlaylistsForTrack("a")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Favorites", "Zeta"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after remove = %v, want %v", got, want)
	}
}
