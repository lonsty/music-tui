package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// validResumePositionSortBy reports whether field is one of the sort keys for
// --list-resume-positions[-json]: path (default), position, percent or
// duration.
func validResumePositionSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "", "path", "position", "percent", "duration":
		return true
	}
	return false
}

// resumePositionPercent returns the saved position as a percentage (0..100)
// of the track duration, or 0 when the duration is unknown.
func resumePositionPercent(positionMs, durationMs int64) float64 {
	if durationMs <= 0 {
		return 0
	}
	pct := float64(positionMs) * 100 / float64(durationMs)
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// resumePositionEntries reads every saved resume position whose track still
// exists in the library, applying the optional query filter, sort field and
// limit shared by the list modes.
func resumePositionEntries(st *store.Store, query, sortBy string, limit int) ([]store.ResumePositionEntry, error) {
	entries, err := st.ListResumePositions()
	if err != nil {
		return nil, err
	}
	q := strings.TrimSpace(query)
	if q != "" {
		tokens := library.TokenizeSearch(q)
		plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
		plays, err := cliSearchPlayCounts(st, q)
		if err != nil {
			return nil, err
		}
		byPath := make(map[string]string)
		if library.QueryHasPlayCount(q) {
			if tracks, lerr := st.AllTracks(); lerr == nil {
				for i := range tracks {
					byPath[tracks[i].Path] = tracks[i].ID
				}
			}
		}
		filtered := entries[:0]
		for _, e := range entries {
			tr := library.Track{Path: e.Path, Title: e.Title, Artist: e.Artist}
			if plan.MatchPlays(tr, plays[byPath[e.Path]]) {
				filtered = append(filtered, e)
			}
		}
		entries = filtered
	}
	switch strings.TrimSpace(sortBy) {
	case "position":
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].PositionMs != entries[j].PositionMs {
				return entries[i].PositionMs > entries[j].PositionMs
			}
			return entries[i].Path < entries[j].Path
		})
	case "percent":
		sort.SliceStable(entries, func(i, j int) bool {
			pi := resumePositionPercent(entries[i].PositionMs, entries[i].DurationMs)
			pj := resumePositionPercent(entries[j].PositionMs, entries[j].DurationMs)
			if pi != pj {
				return pi > pj
			}
			return entries[i].Path < entries[j].Path
		})
	case "duration":
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].DurationMs != entries[j].DurationMs {
				return entries[i].DurationMs > entries[j].DurationMs
			}
			return entries[i].Path < entries[j].Path
		})
	}
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	return entries, nil
}

// runListResumePositions prints one "path<TAB>position<TAB>duration" line per
// saved resume position followed by "<N> resume positions".
func runListResumePositions(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	entries, err := resumePositionEntries(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list resume positions: %v\n", err)
		return 1
	}
	for _, e := range entries {
		pos := formatTotalDuration(time.Duration(e.PositionMs) * time.Millisecond)
		dur := formatTotalDuration(time.Duration(e.DurationMs) * time.Millisecond)
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", e.Path, pos, dur)
	}
	_, _ = fmt.Fprintf(stdout, "%d resume positions\n", len(entries))
	return 0
}

// resumePositionJSON is the per-entry object printed by
// --list-resume-positions-json.
type resumePositionJSON struct {
	TrackID    string  `json:"track_id"`
	Path       string  `json:"path"`
	Title      string  `json:"title"`
	Artist     string  `json:"artist"`
	PositionMs int64   `json:"position_ms"`
	DurationMs int64   `json:"duration_ms"`
	Percent    float64 `json:"percent"`
}

// runListResumePositionsJSON prints every saved resume position as a JSON
// array.
func runListResumePositionsJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	entries, err := resumePositionEntries(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list resume positions: %v\n", err)
		return 1
	}
	out := make([]resumePositionJSON, 0, len(entries))
	for _, e := range entries {
		out = append(out, resumePositionJSON{
			TrackID:    e.TrackID,
			Path:       e.Path,
			Title:      e.Title,
			Artist:     e.Artist,
			PositionMs: e.PositionMs,
			DurationMs: e.DurationMs,
			Percent:    resumePositionPercent(e.PositionMs, e.DurationMs),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list resume positions: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runClearResumePositions deletes every saved resume position and prints how
// many rows were removed.
func runClearResumePositions(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		n, err := st.CountResumePositions()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear resume positions: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would clear %d resume positions\n", n)
		return 0
	}
	n, err := st.ClearAllResumePositions()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear resume positions: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d resume positions\n", n)
	return 0
}
