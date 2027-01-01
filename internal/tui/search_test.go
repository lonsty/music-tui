package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestContainsFoldMatchesLowerContains(t *testing.T) {
	cases := []struct{ s, q string }{
		{"Hello World", "hello"},
		{"Hello World", "WORLD"},
		{"Hello", "xyz"},
		{"Hello", ""},
		{"ABCabc", "ca"},
		{"中文标题", "中文"},
		{"中文标题", "标题"},
		{"中文Title", "title"},
		{"Mixed 中文 AND cap", "and"},
		{"a", "aa"},
		{"", "a"},
		{"Straße", "STRASSE"},
		{"ÉCOLE", "école"},
	}
	for _, tc := range cases {
		want := strings.Contains(strings.ToLower(tc.s), strings.ToLower(tc.q))
		if got := containsFold(tc.s, strings.ToLower(tc.q)); got != want {
			t.Errorf("containsFold(%q,%q)=%v want %v", tc.s, tc.q, got, want)
		}
	}
}

func TestTrackMatchesQueryEquivalent(t *testing.T) {
	dir := t.TempDir()
	noTitlePath := filepath.Join(dir, "Song Name.mp3")
	if err := os.WriteFile(noTitlePath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{Title: "Blue Sky", Artist: "Adele", Album: "21", FileFormat: "MP3"},
		{Title: "", Artist: "", Album: "混音合集", Path: noTitlePath, FileFormat: "FLAC"},
		{Title: "Canción", Artist: "Édith", Album: "Été", FileFormat: "OGG"},
	}
	queries := []string{"blue", "BLUE", "a:21", "s:adele", "t:sky", "f:flac", "混音", "é", "song name", ""}
	for _, q := range queries {
		field, term := parseSearchQuery(q)
		for _, tr := range tracks {
			got := trackMatchesQuery(tr, field, term)
			var want bool
			switch field {
			case searchFieldArtist:
				want = strings.Contains(strings.ToLower(tr.Artist), term) ||
					strings.Contains(strings.ToLower(tr.AlbumArtist), term)
			case searchFieldAlbum:
				want = strings.Contains(strings.ToLower(tr.Album), term)
			case searchFieldTitle:
				want = strings.Contains(strings.ToLower(tr.DisplayTitle()), term)
			case searchFieldFormat:
				want = strings.Contains(strings.ToLower(tr.Format()), term)
			default:
				want = term == "" ||
					strings.Contains(strings.ToLower(tr.DisplayTitle()), term) ||
					strings.Contains(strings.ToLower(tr.Artist), term) ||
					strings.Contains(strings.ToLower(tr.AlbumArtist), term) ||
					strings.Contains(strings.ToLower(tr.Album), term)
			}
			if got != want {
				t.Errorf("query %q track %q/%q: got %v want %v", q, tr.Title, tr.Artist, got, want)
			}
		}
	}
}

func TestContainsFoldAllocsASCII(t *testing.T) {
	if testing.Short() {
		return
	}
	allocs := testing.AllocsPerRun(100, func() {
		containsFold("Track 123 by Artist 4", "artist")
	})
	if allocs != 0 {
		t.Fatalf("containsFold allocated %v times on ASCII input, want 0", allocs)
	}
}

func TestSelectDrilldownIndicesMatchesLegacyRemap(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Blue Sky", Artist: "Adele", Album: "21", FileFormat: "FLAC"},
		{ID: "2", Title: "Blue Sky", Artist: "Adele", Album: "21", FileFormat: "MP3"},
		{ID: "3", Title: "Red", Artist: "Adele", Album: "21", FileFormat: "MP3"},
		{ID: "4", Title: "Green", Artist: "Bob", Album: "Other", FileFormat: "MP3"},
		{ID: "5", Title: "Blue", Artist: "Céline", Album: "Été", FileFormat: "OGG"},
	}
	ids := map[string]bool{"1": true, "2": true, "3": true, "5": true}
	prefs := []formatPreference{formatPrefAll, formatPrefLosslessFirst, formatPrefLosslessOnly, formatPrefMP3Only}
	queries := []string{"", "blue", "a:21", "t:blue", "f:flac", "é", "none"}
	for _, pref := range prefs {
		for _, q := range queries {
			got := selectDrilldownIndices(tracks, ids, q, pref)
			// Legacy: copy matching drills to source, select, remap via id map.
			var source []library.Track
			for _, tr := range tracks {
				if ids[tr.ID] {
					source = append(source, tr)
				}
			}
			old := selectTrackIndices(source, q, pref)
			idToPos := make(map[string]int, len(tracks))
			for i := range tracks {
				idToPos[tracks[i].ID] = i
			}
			var want []int
			for _, i := range old {
				want = append(want, idToPos[source[i].ID])
			}
			if len(got) != len(want) {
				t.Fatalf("pref=%d q=%q: got %v want %v", pref, q, got, want)
			}
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("pref=%d q=%q: got %v want %v", pref, q, got, want)
				}
			}
		}
	}
}

func TestGenreAndYearPrefixSearch(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", Genre: "Jazz", Year: "1959", FileFormat: "FLAC"},
		{ID: "2", Title: "Freddie Freeloader", Artist: "Miles Davis", Album: "Kind of Blue", Genre: "jazz", Year: "1959-08-17", FileFormat: "MP3"},
		{ID: "3", Title: "So What", Artist: "Miles Davis", Album: "Kind of Blue", Genre: "Hard Bop", Year: "1960", FileFormat: "MP3"},
		{ID: "4", Title: "Giant Steps", Artist: "John Coltrane", Album: "Giant Steps", Genre: "", Year: "", FileFormat: "FLAC"},
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"g:jazz", []string{"1", "2"}},
		{"G:JAZZ", []string{"1", "2"}},
		{"g:bop", []string{"3"}},
		{"g:", []string{"1", "2", "3", "4"}},
		{"y:1959", []string{"1", "2"}},
		{"Y:1960", []string{"3"}},
		{"y:", []string{"1", "2", "3", "4"}},
		{"y:196", []string{"3"}},
		{"x:jazz", nil}, // unknown prefix falls back to plain full-text (no field contains "x:jazz")
	}
	for _, tc := range cases {
		got := selectTrackIndices(tracks, tc.query, formatPrefAll)
		var ids []string
		for _, idx := range got {
			ids = append(ids, tracks[idx].ID)
		}
		if strings.Join(ids, ",") != strings.Join(tc.want, ",") {
			t.Errorf("query %q -> %v, want %v", tc.query, ids, tc.want)
		}
	}
}

func TestGenreYearPrefixDrilldownAndPlaylistParity(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "A", Genre: "Jazz", Year: "1959", FileFormat: "FLAC"},
		{ID: "2", Title: "B", Genre: "Rock", Year: "1970", FileFormat: "MP3"},
		{ID: "3", Title: "C", Genre: "Jazz", Year: "1961", FileFormat: "MP3"},
	}
	ids := map[string]bool{"1": true, "2": true, "3": true}
	for _, q := range []string{"g:jazz", "y:1970", "g:rock y:1970", "jazz"} {
		lib := selectTrackIndices(tracks, q, formatPrefAll)
		drill := selectDrilldownIndices(tracks, ids, q, formatPrefAll)
		if strings.Join(intsToStrings(lib), ",") != strings.Join(intsToStrings(drill), ",") {
			t.Errorf("query %q: library=%v drilldown=%v", q, lib, drill)
		}
	}
	// Playlist search reuses the same helper; verify playlist subset matches.
	subset := tracks[:2]
	pl := selectTrackIndices(subset, "g:jazz", formatPrefAll)
	if len(pl) != 1 || subset[pl[0]].ID != "1" {
		t.Errorf("playlist g:jazz = %v, want [1]", pl)
	}
}

func TestTokenizeSearchPhrasesAndPrefixes(t *testing.T) {
	cases := []struct {
		raw  string
		want []searchToken
	}{
		{"", nil},
		{"   ", nil},
		{"blue", []searchToken{{Field: searchFieldAny, Term: "blue"}}},
		{"miles blue", []searchToken{{Field: searchFieldAny, Term: "miles"}, {Field: searchFieldAny, Term: "blue"}}},
		{"g:jazz y:1959", []searchToken{{Field: searchFieldGenre, Term: "jazz"}, {Field: searchFieldYear, Term: "1959"}}},
		{"s:miles g:jazz", []searchToken{{Field: searchFieldArtist, Term: "miles"}, {Field: searchFieldGenre, Term: "jazz"}}},
		{`"kind of blue"`, []searchToken{{Field: searchFieldAny, Term: "kind of blue"}}},
		{`a:"kind of blue"`, []searchToken{{Field: searchFieldAlbum, Term: "kind of blue"}}},
		{`  "blue` + "\t" + `moon"  `, []searchToken{{Field: searchFieldAny, Term: "blue moon"}}},
		{"g:", nil},
		{"blue g:  jazz", []searchToken{{Field: searchFieldAny, Term: "blue"}, {Field: searchFieldGenre, Term: "jazz"}}},
		{"G:JAZZ", []searchToken{{Field: searchFieldGenre, Term: "jazz"}}},
		{`"kind   of  blue"`, []searchToken{{Field: searchFieldAny, Term: "kind of blue"}}},
		{`"blue moon" g:jazz`, []searchToken{{Field: searchFieldAny, Term: "blue moon"}, {Field: searchFieldGenre, Term: "jazz"}}},
		{"g: y:1959", []searchToken{{Field: searchFieldYear, Term: "1959"}}},
		{"g: jazz y:1959", []searchToken{{Field: searchFieldGenre, Term: "jazz"}, {Field: searchFieldYear, Term: "1959"}}},
		{"y: y:1959", []searchToken{{Field: searchFieldYear, Term: "1959"}}},
		{"p:live/ n:3", []searchToken{{Field: searchFieldPath, Term: "live/"}, {Field: searchFieldTrackNumber, Term: "3"}}},
		{"P:Music N:03", []searchToken{{Field: searchFieldPath, Term: "music"}, {Field: searchFieldTrackNumber, Term: "03"}}},
		{"n:", nil},
		{"c:live", []searchToken{{Field: searchFieldComment, Term: "live"}}},
		{"C:Demo -c:take", []searchToken{{Field: searchFieldComment, Term: "demo"}, {Field: searchFieldComment, Term: "take", Negated: true}}},
	}
	for _, tc := range cases {
		got := tokenizeSearch(tc.raw)
		if len(got) != len(tc.want) {
			t.Errorf("tokenizeSearch(%q) = %v, want %v", tc.raw, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("tokenizeSearch(%q)[%d] = %+v, want %+v", tc.raw, i, got[i], tc.want[i])
			}
		}
	}
}

func TestMultiTokenSearchAND(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", Genre: "Jazz", Year: "1959", FileFormat: "FLAC"},
		{ID: "2", Title: "Blue Moon", Artist: "Bill Evans", Album: "Portrait", Genre: "Jazz", Year: "1960", FileFormat: "MP3"},
		{ID: "3", Title: "Night Train", Artist: "Oscar Peterson", Album: "Night Train", Genre: "Blues", Year: "1963", FileFormat: "MP3"},
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"miles blue", []string{"1"}},
		{"blue miles", []string{"1"}},
		{"g:jazz y:1959", []string{"1"}},
		{"s:bill g:jazz", []string{"2"}},
		{"s:miles g:blues", nil},
		{"blue green", []string{"1"}},
		{"green blue", []string{"1"}},
		{`"kind of blue"`, []string{"1"}},
		{`a:"kind of blue"`, []string{"1"}},
		{`"blue moon"`, []string{"2"}},
		{`"moon blue"`, nil},
		{"blue g:", []string{"1", "2"}},
	}
	for _, tc := range cases {
		got := selectTrackIndices(tracks, tc.query, formatPrefAll)
		var ids []string
		for _, idx := range got {
			ids = append(ids, tracks[idx].ID)
		}
		if strings.Join(ids, ",") != strings.Join(tc.want, ",") {
			t.Errorf("query %q -> %v, want %v", tc.query, ids, tc.want)
		}
		// matchTrackQuery must agree with the bulk scan for every track.
		matched := make(map[string]bool)
		for _, idx := range got {
			matched[tracks[idx].ID] = true
		}
		for _, tr := range tracks {
			if matchTrackQuery(tr, tc.query) != matched[tr.ID] {
				t.Errorf("query %q: matchTrackQuery(%s)=%v want %v", tc.query, tr.ID, matchTrackQuery(tr, tc.query), matched[tr.ID])
			}
		}
	}
}

func TestMultiTokenSearchMatchesLegacySingleToken(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Blue Sky", Artist: "Adele", Album: "21", FileFormat: "MP3"},
		{ID: "2", Title: "Canción", Artist: "Édith", Album: "Été", FileFormat: "OGG"},
	}
	for _, raw := range []string{"blue", "a:21", "s:adele", "t:sky", "f:flac", "é", ""} {
		field, term := parseSearchQuery(raw)
		got := selectTrackIndices(tracks, raw, formatPrefAll)
		var want []int
		for i := range tracks {
			if trackMatchesQuery(tracks[i], field, term) {
				want = append(want, i)
			}
		}
		if strings.Join(intsToStrings(got), ",") != strings.Join(intsToStrings(want), ",") {
			t.Errorf("query %q: multi-token=%v legacy=%v", raw, got, want)
		}
	}
}
