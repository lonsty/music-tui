package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestListTracksSortByLastPlayed(t *testing.T) {
	st := seedPlayCountSortStore(t)
	var out, errOut bytes.Buffer
	code := runListTracks(st, "", false, false, "", "last_played", 0, false, &out, &errOut)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("output = %q", out.String())
	}
	// id-a was played most recently (now) vs id-b (now-3s), id-c never played last.
	if !strings.Contains(lines[0], "Alpha") {
		t.Fatalf("first line = %q, want Alpha", lines[0])
	}
	if !strings.Contains(lines[1], "Bravo") {
		t.Fatalf("second line = %q, want Bravo", lines[1])
	}
	if !strings.Contains(lines[2], "Charlie") {
		t.Fatalf("third line = %q, want Charlie", lines[2])
	}
	if !validSortByField("last_played") {
		t.Fatal("validSortByField(last_played) = false")
	}
}
