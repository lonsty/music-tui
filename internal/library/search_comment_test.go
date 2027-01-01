package library

import "testing"

func TestCommentPrefixSearch(t *testing.T) {
	tr := Track{
		Title:   "So What",
		Artist:  "Miles Davis",
		Comment: "Recorded live in 1959\r\nRemastered 2008",
	}
	match := []string{
		"c:live",
		"C:MASTER",
		`c:"remastered 2008"`,
		"s:miles c:live",
		"c:1959 -c:demo",
	}
	for _, q := range match {
		if !MatchTrackQuery(tr, q) {
			t.Errorf("query %q should match", q)
		}
	}
	for _, q := range []string{"c:demo", "c:live c:demo", "-c:live"} {
		if MatchTrackQuery(tr, q) {
			t.Errorf("query %q unexpectedly matched", q)
		}
	}
	field, term := ParseSearchQuery("C:Demo")
	if field != SearchFieldComment || term != "demo" {
		t.Fatalf("ParseSearchQuery(c:) = %v,%q", field, term)
	}
	// The default full-text search does not match comments.
	if MatchTrackQuery(tr, "remastered") {
		t.Error("default search should not match comment text")
	}
	// Tracks without commented text never match a c: term.
	plain := Track{Title: "Blue", Artist: "X"}
	if MatchTrackQuery(plain, "c:anything") {
		t.Error("empty comment matched c: term")
	}
	if !MatchTrackQuery(plain, "c:") {
		t.Error("bare c: prefix should carry no term and match everything")
	}
}
