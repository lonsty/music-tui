package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestTUIYearAndRatingRangeSearch(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "Old Classic", Year: "1975", Rating: 5},
		library.Track{ID: "t2", Title: "Nineties Hit", Year: "1995", Rating: 3},
		library.Track{ID: "t3", Title: "Modern Track", Year: "2010", Rating: 2},
		library.Track{ID: "t4", Title: "No Metadata", Rating: 0},
	)
	cases := []struct {
		query string
		want  string
	}{
		{"y:1990..1999", "t2"},
		{"y:>=2000", "t3"},
		{"y:..1979", "t1"},
		{"-y:1990..1999", "t1,t3,t4"},
		{"r:2..3", "t2,t3"},
		{"r:>=4", "t1"},
		{"y:>=1990 r:>=3", "t2"},
	}
	for _, c := range cases {
		a.searchInput.SetValue(c.query)
		a.applyFilter()
		if got := strings.Join(filteredIDs(a), ","); got != c.want {
			t.Errorf("query %q -> %q, want %q", c.query, got, c.want)
		}
	}
}
