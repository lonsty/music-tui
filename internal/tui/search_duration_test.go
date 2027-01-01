package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestSearchDurationPrefixFiltersLocalList(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "One", Artist: "A", Duration: 30 * time.Second},
		library.Track{ID: "t2", Title: "Two", Artist: "B", Duration: 5 * time.Minute},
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
	check("d:>=5:00", "t2")
	check("d:<1:00", "t1,t3")
	check("-d:>=5:00", "t1,t3")
	check("d:0:30", "t1")
	check("d:abc", "")
}
