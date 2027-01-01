package library

import (
	"strings"
	"testing"
)

func TestLibraryMatchTrackQuerySemantics(t *testing.T) {
	tr := Track{
		Title:       "Kind of Blue",
		Artist:      "Miles Davis",
		AlbumArtist: "Miles Davis",
		Album:       "Kind of Blue",
		Genre:       "Jazz",
		Year:        "1959",
		FileFormat:  "FLAC",
		Path:        "/m/kob.flac",
	}
	match := []string{
		"blue",
		"miles blue",
		"s:miles t:blue",
		"g:jazz y:1959",
		`a:"kind of blue"`,
		"f:flac",
		"G:JAZZ",
		"g: jazz",
	}
	if !MatchTrackQuery(tr, match[0]) || !MatchTrackQuery(tr, match[1]) ||
		!MatchTrackQuery(tr, match[2]) || !MatchTrackQuery(tr, match[3]) ||
		!MatchTrackQuery(tr, match[4]) || !MatchTrackQuery(tr, match[5]) ||
		!MatchTrackQuery(tr, match[6]) || !MatchTrackQuery(tr, match[7]) {
		t.Fatal("expected shared search semantics to match")
	}
	for _, q := range []string{"s:coltrane", "y:1960", `"blue kind"`, "blue zzz"} {
		if MatchTrackQuery(tr, q) {
			t.Fatalf("query %q unexpectedly matched", q)
		}
	}
	// Empty query matches everything, consistent with the TUI filters.
	if !MatchTrackQuery(tr, "   ") {
		t.Fatal("blank query should match")
	}
	// Title falls back to the file name when metadata is empty.
	bare := Track{Path: "/m/night train.mp3", Artist: "A"}
	if !MatchTrackQuery(bare, "t:night") {
		t.Fatal("title fallback did not match")
	}
	// Non-ASCII query uses the folded fallback path.
	uni := Track{Title: "Über Song", Artist: "Ärtist"}
	if !MatchTrackQuery(uni, "über") || !MatchTrackQuery(uni, "s:ärtist") {
		t.Fatal("non-ASCII match failed")
	}
}

func TestTokenizeSearchLibrary(t *testing.T) {
	got := TokenizeSearch(`s:miles "kind of blue" y:1959`)
	if len(got) != 3 {
		t.Fatalf("tokens = %+v, want 3", got)
	}
	if got[0].Field != SearchFieldArtist || got[0].Term != "miles" {
		t.Fatalf("token0 = %+v", got[0])
	}
	if got[1].Field != SearchFieldAny || got[1].Term != "kind of blue" {
		t.Fatalf("token1 = %+v", got[1])
	}
	if got[2].Field != SearchFieldYear || got[2].Term != "1959" {
		t.Fatalf("token2 = %+v", got[2])
	}
	if TokenizeSearch("   ") != nil {
		t.Fatal("blank query should yield nil tokens")
	}
}

func TestContainsFoldAndTrackMatchesQuery(t *testing.T) {
	if !ContainsFold("Hello World", "world") || ContainsFold("Hello World", "planet") {
		t.Fatal("ContainsFold ASCII match failed")
	}
	if !ContainsFold("Übermensch", "über") || ContainsFold("Übermensch", "uber") {
		t.Fatal("ContainsFold non-ASCII match failed")
	}
	tr := Track{Title: "Blue in Green", Artist: "Miles Davis", AlbumArtist: "Miles Davis", Album: "Kind of Blue", Genre: "Jazz", Year: "1959", Path: "/m/a.flac"}
	cases := []struct {
		field SearchField
		q     string
		want  bool
	}{
		{SearchFieldArtist, "miles", true},
		{SearchFieldArtist, "coltrane", false},
		{SearchFieldAlbum, "kind of blue", true},
		{SearchFieldTitle, "green", true},
		{SearchFieldFormat, "flac", true},
		{SearchFieldGenre, "jazz", true},
		{SearchFieldYear, "1959", true},
		{SearchFieldYear, "1960", false},
		{SearchFieldAny, "miles", true},
		{SearchFieldAny, "nothinghere", false},
		{SearchFieldTitle, "", true},
	}
	for _, c := range cases {
		if got := TrackMatchesQuery(tr, c.field, c.q); got != c.want {
			t.Errorf("TrackMatchesQuery(field=%v q=%q) = %v, want %v", c.field, c.q, got, c.want)
		}
	}
}

func TestTrackMatchesTokensWithAndWithoutFlags(t *testing.T) {
	tr := Track{Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", Path: "/m/a.flac"}
	tokens := TokenizeSearch("miles blue")
	if len(tokens) != 2 {
		t.Fatalf("tokens = %+v, want 2", tokens)
	}
	flags := TokenASCIIFlags(tokens)
	if len(flags) != 2 || !flags[0] || !flags[1] {
		t.Fatalf("ASCII flags = %v, want [true true]", flags)
	}
	if !TrackMatchesTokens(tr, tokens, flags) {
		t.Fatal("match failed with precomputed flags")
	}
	if !TrackMatchesTokens(tr, tokens, nil) {
		t.Fatal("match failed without flags")
	}
	// Mismatched flag slice length falls back to per-token ASCII detection.
	if !TrackMatchesTokens(tr, tokens, []bool{true}) {
		t.Fatal("match failed with mismatched flag length")
	}
	miss := TokenizeSearch("miles coltrane")
	if TrackMatchesTokens(tr, miss, TokenASCIIFlags(miss)) {
		t.Fatal("non-matching tokens matched with flags")
	}
	if TrackMatchesTokens(tr, miss, nil) {
		t.Fatal("non-matching tokens matched without flags")
	}
	// Non-ASCII token uses the folded path in both flag layouts.
	uni := Track{Title: "Über Song", Artist: "Ärtist", Path: "/m/u.flac"}
	utok := TokenizeSearch("über ärtist")
	if uflags := TokenASCIIFlags(utok); uflags[0] || uflags[1] {
		t.Fatalf("non-ASCII flags = %v, want both false", uflags)
	}
	if !TrackMatchesTokens(uni, utok, TokenASCIIFlags(utok)) {
		t.Fatal("non-ASCII match failed with flags")
	}
	if !TrackMatchesTokens(uni, utok, nil) {
		t.Fatal("non-ASCII match failed without flags")
	}
	if TokenASCIIFlags(nil) != nil {
		t.Fatal("empty tokens should yield nil flags")
	}
}

func TestMatchSubstringTerms(t *testing.T) {
	fields := []string{"Late Night Hits", "Favorites"}
	match := []string{"late", "LATE NIGHT", `"late night"`, "s:hits", "t:favorites", "g:favorites", `s:"late night"`}
	for _, q := range match {
		if !MatchSubstringTerms(fields, q) {
			t.Errorf("query %q unexpectedly did not match %v", q, fields)
		}
	}
	miss := []string{`"night late"`, "late night mix", "zzz", "hits zzz"}
	for _, q := range miss {
		if MatchSubstringTerms(fields, q) {
			t.Errorf("query %q unexpectedly matched %v", q, fields)
		}
	}
	// Blank queries match everything; single empty field list still follows
	// the tokenised terms.
	if !MatchSubstringTerms(nil, "   ") || !MatchSubstringTerms(fields, "") {
		t.Fatal("blank query should match")
	}
	if MatchSubstringTerms(nil, "x") {
		t.Fatal("no fields should not match a non-empty query")
	}
	// Non-ASCII terms use the folded path.
	if !MatchSubstringTerms([]string{"Übermix"}, "über") || MatchSubstringTerms([]string{"Übermix"}, "uber") {
		t.Fatal("non-ASCII folded matching failed")
	}
}

func TestNegatedSearchTokens(t *testing.T) {
	tr := Track{
		Title:       "Kind of Blue (Live)",
		Artist:      "Miles Davis",
		AlbumArtist: "Miles Davis",
		Album:       "Kind of Blue",
		Genre:       "Jazz",
		Year:        "1959",
		FileFormat:  "MP3",
		Path:        "/m/kob.mp3",
	}
	yes := []string{"miles -coltrane", "-coltrane -sacd", "g:jazz -f:flac", `live -"two three"`, "-sacd", "-s:coltrane", "-f: flac", "miles -jazz"}
	for _, q := range yes {
		if !MatchTrackQuery(tr, q) {
			t.Errorf("query %q unexpectedly did not match", q)
		}
	}
	no := []string{"miles -miles", "-s:miles", "jazz -g:jazz", `-a:"kind of blue"`, "miles -live"}
	for _, q := range no {
		if MatchTrackQuery(tr, q) {
			t.Errorf("query %q unexpectedly matched", q)
		}
	}
	// A lone "-" is literal text; a quoted phrase beginning with "-" stays
	// literal because only an unquoted leading "-" marks exclusion.
	if !MatchTrackQuery(Track{Title: "A - B"}, "-") {
		t.Error("lone dash should match a literal dash")
	}
	if MatchTrackQuery(Track{Title: "A - B"}, "- x") {
		t.Error("lone dash with another missing term should not match")
	}
	if MatchTrackQuery(Track{Title: "Release-blue"}, "-blue") {
		t.Error(`-blue should exclude the matching track`)
	}
	if !MatchTrackQuery(Track{Title: "Release -blue"}, `"-blue"`) {
		t.Error(`"-blue" should be a literal phrase that matches`)
	}
	if MatchTrackQuery(Track{Title: "Release blue"}, `"-blue"`) {
		t.Error(`"-blue" should not match without the dash`)
	}
	// Negation inside tokens is parsed with the field prefix intact.
	toks := TokenizeSearch(`-s:"Miles Davis" -f: mp3 blue`)
	if len(toks) != 3 {
		t.Fatalf("tokens = %+v, want 3", toks)
	}
	if !toks[0].Negated || toks[0].Field != SearchFieldArtist || toks[0].Term != "miles davis" {
		t.Fatalf("token0 = %+v", toks[0])
	}
	if !toks[1].Negated || toks[1].Field != SearchFieldFormat || toks[1].Term != "mp3" {
		t.Fatalf("token1 = %+v", toks[1])
	}
	if toks[2].Negated || toks[2].Field != SearchFieldAny || toks[2].Term != "blue" {
		t.Fatalf("token2 = %+v", toks[2])
	}
	if got := TokenizeSearch(`""   `); got != nil {
		t.Fatalf("empty tokens = %+v, want nil", got)
	}
	if got := TokenizeSearch(`-`); len(got) != 1 || got[0].Term != "-" || got[0].Negated {
		t.Fatalf("lone dash token = %+v, want literal", got)
	}
	// TrackMatchesTokens honours negation with and without precomputed flags.
	neg := TokenizeSearch("miles -coltrane")
	if !TrackMatchesTokens(tr, neg, TokenASCIIFlags(neg)) || !TrackMatchesTokens(tr, neg, nil) {
		t.Fatal("negated query should match")
	}
	negMiss := TokenizeSearch("miles -miles")
	if TrackMatchesTokens(tr, negMiss, TokenASCIIFlags(negMiss)) || TrackMatchesTokens(tr, negMiss, nil) {
		t.Fatal("negated query should not match")
	}
}

func TestSearchTermsMatchNegation(t *testing.T) {
	fields := []string{"Late Night Hits", "Favorites"}
	if !SearchTermsMatch(fields, TokenizeSearch("late night -zzz")) {
		t.Error("late night -zzz should match")
	}
	if SearchTermsMatch(fields, TokenizeSearch("late night -favorites")) {
		t.Error("late night -favorites should not match")
	}
	if SearchTermsMatch(fields, TokenizeSearch("late night -hits")) {
		t.Error("late night -hits should not match")
	}
	if SearchTermsMatch(fields, TokenizeSearch("-favorites -late")) {
		t.Error("both negated terms hit, should not match")
	}
	if !SearchTermsMatch(fields, TokenizeSearch("-zzz")) {
		t.Error("-zzz should match everything")
	}
	if !MatchSubstringTerms(fields, "late night -zzz") || MatchSubstringTerms(fields, "late night -favorites") {
		t.Error("MatchSubstringTerms should also honour negation")
	}
}

func TestPathAndTrackNumberPrefixSearch(t *testing.T) {
	tr := Track{
		Title:       "So What",
		Artist:      "Miles Davis",
		Album:       "Kind of Blue",
		Year:        "1959",
		TrackNumber: "3/12",
		Path:        "/Music/Live/1959/so what.flac",
	}
	match := []string{
		"p:live/",
		"P:LIVE",
		`p:"1959/so"`,
		"n:3",
		"N:3/12",
		"n:3/12",
		"p:live/ n:3",
	}
	for _, q := range match {
		if !MatchTrackQuery(tr, q) {
			t.Errorf("query %q should match", q)
		}
	}
	if !MatchTrackQuery(tr, "s:miles p:flac -f:mp3") {
		t.Error("combined path prefix with exclusion should match")
	}
	for _, q := range []string{"p:studio", "n:7", "n:12/", "n:2/3", "-p:live", "-n:3", "p:live -p:1959"} {
		if MatchTrackQuery(tr, q) {
			t.Errorf("query %q unexpectedly matched", q)
		}
	}
	field, term := ParseSearchQuery("P:Live/")
	if field != SearchFieldPath || term != "live/" {
		t.Fatalf("ParseSearchQuery(p:) = %v,%q", field, term)
	}
	field, term = ParseSearchQuery("n:3/12")
	if field != SearchFieldTrackNumber || term != "3/12" {
		t.Fatalf("ParseSearchQuery(n:) = %v,%q", field, term)
	}
	// Unknown prefixes stay literal text.
	if f, tm := ParseSearchQuery("x:jazz"); f != SearchFieldAny || tm != "x:jazz" {
		t.Fatalf("ParseSearchQuery(x:) = %v,%q", f, tm)
	}
	// A leading-zero track number and a bare track number both match "3";
	// a zero-padded query also matches the unpadded value.
	for _, raw := range []string{"3", "03", "3/9"} {
		if !TrackMatchesQuery(Track{TrackNumber: raw}, SearchFieldTrackNumber, "3") {
			t.Errorf("track number %q should match n:3", raw)
		}
	}
	if !TrackMatchesQuery(Track{TrackNumber: "3/12"}, SearchFieldTrackNumber, "03") {
		t.Error("n:03 should match track number 3/12")
	}
	if TrackMatchesQuery(Track{TrackNumber: ""}, SearchFieldTrackNumber, "0") {
		t.Error("empty track number should not match n:0")
	}
}

func TestContainsFoldPreMatchesReference(t *testing.T) {
	haystacks := []string{
		"", "a", "A", "Kind of Blue", "kind of blue", "KIND OF BLUE",
		"  padded  ", "Übermensch", "übermensch", "ÜBERMENSCH",
		"İstanbul", "Istanbul", "Straße", "STRASSE",
		"abc\u00e9abc", "abcabc\u00e9", "prefix-É-ABC", "trailÉ",
		"x" + strings.Repeat("a", 64) + "Z",
	}
	queries := []string{
		"", "a", "A", "kind", "KIND", "of blue", "OF BLUE", "uber", "über",
		"Über", "ÜBER", "istanbul", "İstan", "straße", "strasse", "abc",
		"c\u00e9a", "é", "É", "zzz", "aZ", "xa",
	}
	for _, s := range haystacks {
		for _, q := range queries {
			want := strings.Contains(strings.ToLower(s), strings.ToLower(q))
			if q == "" {
				want = true
			}
			got := ContainsFoldPre(s, strings.ToLower(q), IsASCII(q))
			if got != want {
				t.Errorf("ContainsFoldPre(%q, %q) = %v, want %v", s, q, got, want)
			}
			if got2 := ContainsFold(s, strings.ToLower(q)); got2 != want {
				t.Errorf("ContainsFold(%q, %q) = %v, want %v", s, q, got2, want)
			}
		}
	}
	// The ANSI-folding corner cases keep their documented behaviour:
	// plain "uber" still does not match "Über".
	if ContainsFold("Über", "uber") {
		t.Fatal("ASCII folding must not match Ü with u")
	}
	if !ContainsFold("Über", "über") {
		t.Fatal("exact non-ASCII case should still match")
	}
	// Unicode lowering keeps its reference semantics: results must agree with
	// strings.Contains(strings.ToLower(s), q) for non-ASCII strings too.
	for _, q := range []string{"stan", "istan", "i\u0307stan"} {
		if got, want := ContainsFold("İstanbul", q), strings.Contains(strings.ToLower("İstanbul"), q); got != want {
			t.Errorf("ContainsFold(%q, %q) = %v, want %v", "İstanbul", q, got, want)
		}
	}
}

func TestSanitizeDisplayTextASCIIFastPath(t *testing.T) {
	cases := map[string]string{
		"":               "",
		"Plain Title":    "Plain Title",
		"  padded  ":     "padded",
		"   ":            "",
		"tab\there":      "tab here",
		"line\nbreak":    "line break",
		"Über Song":      "Über Song",
		"Über\tSong":     "Über Song",
		"  Über  Song  ": "Über  Song",
		"a\x7fb":         "a b",
		"multi   spaces": "multi   spaces",
	}
	for in, want := range cases {
		if got := SanitizeDisplayText(in); got != want {
			t.Errorf("SanitizeDisplayText(%q) = %q, want %q", in, got, want)
		}
	}
}
