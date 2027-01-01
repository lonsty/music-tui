package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestSearchRatingPrefixFiltersLocalList(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "One", Artist: "A", Rating: 5},
		library.Track{ID: "t2", Title: "Two", Artist: "B", Rating: 2},
		library.Track{ID: "t3", Title: "Three", Artist: "C"},
	)
	a.W, a.H = 100, 30
	check := func(query, want string) {
		t.Helper()
		a.searchInput.SetValue(query)
		a.lastQuery = query
		a.applyFilter()
		var ids []string
		for i := 0; i < a.filteredLen(); i++ {
			ids = append(ids, a.filteredTrack(i).ID)
		}
		if got := strings.Join(ids, ","); got != want {
			t.Errorf("query %q matched %q, want %q", query, got, want)
		}
	}
	check("r:>=4", "t1")
	check("r:<3", "t2,t3")
	check("-r:>=4", "t2,t3")
	check("r:2", "t2")
	check("r:0", "t3")
}
