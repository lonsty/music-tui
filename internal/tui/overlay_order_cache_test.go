package tui

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

// overlayOrderCacheApp builds an App with a mixed playlist list (Favorites
// first, then hand-created playlists with different counts, durations and
// missing counts).
func overlayOrderCacheApp() *App {
	t0 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	pls := []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 2, TotalDuration: 120 * time.Second, CreatedAt: t0},
		{ID: "p1", Name: "Zeta", TrackCount: 5, TotalDuration: 300 * time.Second, CreatedAt: t0.Add(2 * time.Hour), MissingCount: 1},
		{ID: "p2", Name: "alpha", TrackCount: 1, TotalDuration: 500 * time.Second, CreatedAt: t0.Add(-time.Hour), MissingCount: 3},
		{ID: "p3", Name: "Alpha", TrackCount: 5, TotalDuration: 100 * time.Second, MissingCount: 0},
		{ID: "p4", Name: "Mid", TrackCount: 3, TotalDuration: 200 * time.Second, CreatedAt: t0, MissingCount: 2},
	}
	a := &App{}
	a.ovlPlaylists = append([]store.Playlist(nil), pls...)
	return a
}

// wantOvlOrder computes the reference display order from the playlist list
// and sort state under test.
func wantOvlOrder(a *App) []int {
	want := make([]int, len(a.ovlPlaylists))
	for i := range want {
		want[i] = i
	}
	if a.ovlSortOrder != playlistListSortDefault {
		sort.SliceStable(want, func(i, j int) bool {
			return playlistSortLess(a.ovlPlaylists[want[i]], a.ovlPlaylists[want[j]], playlistListSortKey(a.ovlSortOrder))
		})
	}
	if a.ovlSortDesc {
		for i, j := 0, len(want)-1; i < j; i, j = i+1, j-1 {
			want[i], want[j] = want[j], want[i]
		}
	}
	if a.ovlSortRev {
		for i, j := 0, len(want)-1; i < j; i, j = i+1, j-1 {
			want[i], want[j] = want[j], want[i]
		}
	}
	return want
}

func TestOvlPlaylistDisplayOrderCacheMatchesReference(t *testing.T) {
	a := overlayOrderCacheApp()
	orders := []playlistListSortOrder{
		playlistListSortDefault, playlistListSortName, playlistListSortTracks,
		playlistListSortDuration, playlistListSortAdded, playlistListSortMissing,
	}
	for _, order := range orders {
		for _, desc := range []bool{false, true} {
			for _, rev := range []bool{false, true} {
				a.ovlSortOrder, a.ovlSortDesc, a.ovlSortRev = order, desc, rev
				got := append([]int(nil), a.ovlPlaylistDisplayOrderView()...)
				want := wantOvlOrder(a)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("order=%v desc=%v rev=%v: got %v want %v", order, desc, rev, got, want)
				}
				// The copy-returning API is independent of the cached view.
				cp := a.ovlPlaylistDisplayOrder()
				if !reflect.DeepEqual(cp, want) {
					t.Fatalf("order=%v desc=%v rev=%v: copy %v want %v", order, desc, rev, cp, want)
				}
				// Index lookups agree with the order table.
				for pos, realIdx := range want {
					if idx := a.ovlPlaylistIndexOf(pos); idx != realIdx {
						t.Fatalf("order=%v desc=%v rev=%v pos=%d: index %d want %d", order, desc, rev, pos, idx, realIdx)
					}
					if pl := a.ovlPlaylistAt(pos); pl.ID != a.ovlPlaylists[realIdx].ID {
						t.Fatalf("pos=%d: at %q want %q", pos, pl.ID, a.ovlPlaylists[realIdx].ID)
					}
				}
				// The second lookup reuses the same cached slice.
				first := &a.ovlPlaylistDisplayOrderView()[0]
				second := &a.ovlPlaylistDisplayOrderView()[0]
				if first != second {
					t.Fatalf("order=%v desc=%v rev=%v: cache rebuilt on unchanged state", order, desc, rev)
				}
			}
		}
	}
}

func TestOvlPlaylistDisplayOrderCacheInvalidatesOnSliceChange(t *testing.T) {
	a := overlayOrderCacheApp()
	a.ovlSortOrder = playlistListSortName
	first := len(a.ovlPlaylistDisplayOrderView())
	// Replacing the slice must drop the cache even with the same sort state.
	a.ovlPlaylists = append([]store.Playlist(nil), a.ovlPlaylists[1:]...)
	if n := len(a.ovlPlaylistDisplayOrderView()); n != first-1 {
		t.Fatalf("after slice replacement view len = %d, want %d", n, first-1)
	}
	// Explicit invalidation forces a rebuild of the same slice in place.
	a.invalidateOvlPlaylistDisplayOrder()
	if n := len(a.ovlPlaylistDisplayOrderView()); n != first-1 {
		t.Fatalf("after invalidation view len = %d, want %d", n, first-1)
	}
	// The copy-returning API never aliases the cache.
	cp := a.ovlPlaylistDisplayOrder()
	cp[0] = 99
	if got := a.ovlPlaylistDisplayOrder()[0]; got == 99 {
		t.Fatal("ovlPlaylistDisplayOrder returned an alias of the cache")
	}
}

func TestOvlPlaylistDisplayOrderCacheWithFilter(t *testing.T) {
	a := overlayOrderCacheApp()
	a.ovlSortOrder = playlistListSortName
	a.ovlSortDesc = true
	a.ovlPlQuery = "a"
	a.refreshOvlPlaylistFilter()
	// Case-insensitive substring "a": Favorites, alpha, Alpha, Mid.
	if a.ovlPlaylistViewLen() != 4 {
		t.Fatalf("filtered view len = %d, want 4", a.ovlPlaylistViewLen())
	}
	// Changing the sort under an active filter rebuilds the filter table.
	a.ovlSortOrder = playlistListSortTracks
	a.applyOvlPlaylistSort()
	if a.ovlPlFiltered == nil {
		t.Fatal("filter lost after sort change")
	}
	if rows := a.ovlPlaylistDisplayRows(); len(rows) != 4 {
		t.Fatalf("rows after sort change = %v", rows)
	}
	// Cursor-based lookup still resolves through the filtered table.
	for pos := 0; pos < a.ovlPlaylistViewLen(); pos++ {
		if got := a.ovlPlaylistAt(pos).ID; got != a.ovlPlaylists[a.ovlPlFiltered[pos]].ID {
			t.Fatalf("pos %d: at %q want %q", pos, got, a.ovlPlaylists[a.ovlPlFiltered[pos]].ID)
		}
	}
}

func TestOvlPlaylistSortLessMatchesSortPlaylistSlice(t *testing.T) {
	a := overlayOrderCacheApp()
	for _, field := range []string{"name", "tracks", "duration", "added", "missing", ""} {
		pls := append([]store.Playlist(nil), a.ovlPlaylists...)
		sortPlaylistSlice(pls, field)
		order := make([]int, len(a.ovlPlaylists))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(i, j int) bool {
			return playlistSortLess(a.ovlPlaylists[order[i]], a.ovlPlaylists[order[j]], field)
		})
		got := make([]store.Playlist, len(order))
		for i, idx := range order {
			got[i] = a.ovlPlaylists[idx]
		}
		if !reflect.DeepEqual(got, pls) {
			t.Fatalf("field %q: index sort %v != slice sort %v", field, got, pls)
		}
	}
}

func TestOvlPlaylistOrderCacheReusedAcrossFrames(t *testing.T) {
	a := testApp()
	a.W, a.H = 100, 30
	a.activeOvl = overlayAddToPlaylist
	a.ovlPlaylists = make([]store.Playlist, 200)
	for i := range a.ovlPlaylists {
		a.ovlPlaylists[i] = store.Playlist{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("Playlist %d", i)}
	}
	a.ovlSortOrder = playlistListSortName
	_ = a.renderAddToPlaylistOverlay()
	first := &a.ovlPlaylistDisplayOrderView()[0]
	_ = a.renderAddToPlaylistOverlay()
	second := &a.ovlPlaylistDisplayOrderView()[0]
	if first != second {
		t.Fatal("display-order cache was rebuilt between frames")
	}
}
