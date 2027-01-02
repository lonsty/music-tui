package library

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ── Sort orders ───────────────────────────────────────────────────────────────

// SortOrder selects the ordering applied to the local library track list.
type SortOrder int

const (
	// SortArtistAlbum is the default music-library order: album artist,
	// year (ascending), album, track number, title.
	SortArtistAlbum SortOrder = iota
	// SortTitle orders by title (case-insensitive, ASCII fold).
	SortTitle
	// SortAlbum orders by album name, then album artist.
	SortAlbum
	// SortYear orders by year, newest first; tracks without a year sort last.
	SortYear
	// SortDuration orders by duration, shortest first.
	SortDuration
	// SortFormat orders by audio quality, lossless before lossy.
	SortFormat
	// SortRecentlyAdded orders by library-added time, newest first; tracks
	// without a known added time sort last.
	SortRecentlyAdded
	// SortGenre orders by genre name (case-insensitive, ASCII fold), ascending;
	// tracks without a genre sort last.
	SortGenre
	// SortPlayCount orders by cumulative play count, most played first;
	// unplayed tracks (count 0) sort last.
	SortPlayCount
	// SortRating orders by star rating, highest rated first; unrated
	// tracks (rating 0) sort last.
	SortRating
	// SortLastPlayed orders by most recent play time, newest first; tracks
	// never played sort last.
	SortLastPlayed

	// SortOrderCount is the number of sort orders; it cycles back to
	// SortArtistAlbum.
	SortOrderCount
)

// SortOrderKey returns the settings-DB string for a SortOrder value.
func SortOrderKey(o SortOrder) string {
	switch o {
	case SortTitle:
		return "title"
	case SortAlbum:
		return "album"
	case SortYear:
		return "year"
	case SortDuration:
		return "duration"
	case SortFormat:
		return "format"
	case SortRecentlyAdded:
		return "added"
	case SortGenre:
		return "genre"
	case SortPlayCount:
		return "plays"
	case SortRating:
		return "rating"
	case SortLastPlayed:
		return "last_played"
	default:
		return "artist_album"
	}
}

// ParseSortOrder converts a DB string back to a SortOrder value.
// Unknown or empty strings map to SortArtistAlbum.
func ParseSortOrder(s string) SortOrder {
	switch s {
	case "title":
		return SortTitle
	case "album":
		return SortAlbum
	case "year":
		return SortYear
	case "duration":
		return SortDuration
	case "format":
		return SortFormat
	case "added":
		return SortRecentlyAdded
	case "genre":
		return SortGenre
	case "plays":
		return SortPlayCount
	case "rating":
		return SortRating
	case "last_played":
		return SortLastPlayed
	default:
		return SortArtistAlbum
	}
}

// NextSortOrder returns the order that follows o in the cycle, wrapping back
// to SortArtistAlbum after the last order.  Unknown values fall back to the
// default order's successor.
func NextSortOrder(o SortOrder) SortOrder {
	if o < 0 || o >= SortOrderCount-1 {
		return SortArtistAlbum
	}
	return o + 1
}

// SortTracks sorts tracks in place using the given order.  Ties in the primary
// key always fall back to the default artist-album ordering so results are
// deterministic for every order.
func SortTracks(tracks []Track, order SortOrder) {
	SortTracksWithPlays(tracks, order, nil)
}

// SortTracksDesc sorts tracks like SortTracks but reverses the primary key
// direction: missing years, empty genres and zero added times still sort last,
// and ties still fall back to the default artist-album order.  The default
// artist-album order itself is reversed as a whole.
func SortTracksDesc(tracks []Track, order SortOrder) {
	SortTracksWithPlaysDesc(tracks, order, nil)
}

// SortTracksWithPlays sorts tracks like SortTracks, additionally accepting
// the cumulative play counts keyed by track ID for SortPlayCount.  A nil or
// empty map treats every track as unplayed.
func SortTracksWithPlays(tracks []Track, order SortOrder, plays map[string]int) {
	sortTracksDirection(tracks, order, nil, plays, false)
}

// SortTracksWithPlaysDesc sorts tracks like SortTracksWithPlays with the
// primary key reversed; unplayed tracks still sort last.
func SortTracksWithPlaysDesc(tracks []Track, order SortOrder, plays map[string]int) {
	sortTracksDirection(tracks, order, nil, plays, true)
}

// PlaySortStats holds the per-track play statistics used by the play-based
// sort orders: the cumulative play count and the last play time.
type PlaySortStats struct {
	Plays      int
	LastPlayed int64 // UnixNano of the last play; 0 when never played
}

// SortTracksWithStats sorts tracks like SortTracks using per-track play
// statistics for SortPlayCount and SortLastPlayed.
func SortTracksWithStats(tracks []Track, order SortOrder, stats map[string]PlaySortStats, desc bool) {
	sortTracksDirection(tracks, order, stats, nil, desc)
}

func sortTracksDirection(tracks []Track, order SortOrder, stats map[string]PlaySortStats, plays map[string]int, desc bool) {
	if len(tracks) < 2 || order == SortArtistAlbum {
		SortByArtistAlbum(tracks)
		if desc {
			for i, j := 0, len(tracks)-1; i < j; i, j = i+1, j-1 {
				tracks[i], tracks[j] = tracks[j], tracks[i]
			}
		}
		return
	}
	var kb keyBuffer
	kb.data = make([]byte, 0, len(tracks)*48)
	keys := make([]sortKey, len(tracks))
	for i := range tracks {
		t := &tracks[i]
		k := makeSortKey(t, &kb)
		switch order {
		case SortTitle:
			k.title = kb.add(SanitizeDisplayText(t.DisplayTitle()))
		case SortAlbum:
			k.album = kb.add(SanitizeDisplayText(t.Album))
		case SortYear:
			// k.year already holds the normalised year.
		case SortDuration:
			k.duration = t.Duration
		case SortFormat:
			k.quality = QualityOf(t.Format())
		case SortRecentlyAdded:
			if !t.AddedAt.IsZero() {
				k.added = t.AddedAt.UnixNano()
			}
		case SortGenre:
			k.genre = kb.add(SanitizeDisplayText(t.Genre))
		case SortPlayCount:
			if stats != nil {
				k.plays = stats[t.ID].Plays
			} else if plays != nil {
				k.plays = plays[t.ID]
			}
		case SortRating:
			k.rating = NormalizeRating(t.Rating)
		case SortLastPlayed:
			if stats != nil {
				k.lastPlayed = stats[t.ID].LastPlayed
			}
		}
		keys[i] = k
	}
	buf := kb.data
	orderIdx := make([]int, len(tracks))
	for i := range orderIdx {
		orderIdx[i] = i
	}
	slices.SortStableFunc(orderIdx, func(x, y int) int {
		if c := sortPrimaryCompare(order, &keys[x], &keys[y], buf, desc); c != 0 {
			return c
		}
		return sortKeyCompare(&keys[x], &keys[y], buf)
	})
	visited := make([]bool, len(tracks))
	for start := 0; start < len(orderIdx); start++ {
		if visited[start] || orderIdx[start] == start {
			visited[start] = true
			continue
		}
		cur := start
		held := tracks[cur]
		for {
			visited[cur] = true
			next := orderIdx[cur]
			if next == start {
				tracks[cur] = held
				break
			}
			tracks[cur] = tracks[next]
			cur = next
		}
	}
}

// sortPrimaryCompare compares the primary key for the non-default orders.
// It returns 0 when the primary keys are equal so the caller can fall back to
// the default ordering.
func sortPrimaryCompare(order SortOrder, a, b *sortKey, buf []byte, desc bool) int {
	flip := func(c int) int {
		if desc {
			return -c
		}
		return c
	}
	switch order {
	case SortTitle:
		if c := keyBufferCompare(buf, a.title, b.title); c != 0 {
			return flip(c)
		}
	case SortAlbum:
		if c := keyBufferCompare(buf, a.album, b.album); c != 0 {
			return flip(c)
		}
		if c := keyBufferCompare(buf, a.artist, b.artist); c != 0 {
			return flip(c)
		}
	case SortYear:
		if a.year != b.year {
			if a.year == 0 {
				return 1
			}
			if b.year == 0 {
				return -1
			}
			// Newest first unless reversed.
			if desc {
				if a.year < b.year {
					return -1
				}
				return 1
			}
			if a.year > b.year {
				return -1
			}
			return 1
		}
	case SortDuration:
		if a.duration != b.duration {
			if (a.duration < b.duration) != desc {
				return -1
			}
			return 1
		}
	case SortFormat:
		if a.quality != b.quality {
			if (a.quality > b.quality) != desc {
				return -1
			}
			return 1
		}
	case SortRecentlyAdded:
		if a.added != b.added {
			if a.added == 0 {
				return 1
			}
			if b.added == 0 {
				return -1
			}
			// Newest first unless reversed.
			if (a.added > b.added) != desc {
				return -1
			}
			return 1
		}
	case SortPlayCount:
		if a.plays != b.plays {
			if a.plays == 0 {
				return 1
			}
			if b.plays == 0 {
				return -1
			}
			// Most played first unless reversed.
			if (a.plays > b.plays) != desc {
				return -1
			}
			return 1
		}
	case SortLastPlayed:
		if a.lastPlayed != b.lastPlayed {
			if a.lastPlayed == 0 {
				return 1
			}
			if b.lastPlayed == 0 {
				return -1
			}
			// Most recently played first unless reversed.
			if (a.lastPlayed > b.lastPlayed) != desc {
				return -1
			}
			return 1
		}
	case SortGenre:
		if c := keyBufferCompare(buf, a.genre, b.genre); c != 0 {
			if a.genre.n == 0 {
				return 1
			}
			if b.genre.n == 0 {
				return -1
			}
			return flip(c)
		}
	case SortRating:
		if a.rating != b.rating {
			if a.rating == 0 {
				return 1
			}
			if b.rating == 0 {
				return -1
			}
			// Highest rated first unless reversed.
			if (a.rating > b.rating) != desc {
				return -1
			}
			return 1
		}
	}
	return 0
}

// cmpString returns -1, 0 or 1 comparing two strings.
func cmpString(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// SortByArtistAlbum sorts tracks in-place by the standard music-library order:
//
//  1. Album Artist  (falls back to Artist when empty; both empty → "")
//  2. Year          (ascending; tracks without a year sort last)
//  3. Album
//  4. Track number  (numeric part of the TRCK tag, e.g. "3/12" → 3)
//  5. Title         (tie-breaker)
//
// The comparison keys exactly match the SQLite expressions in allTracksQuery
// and idx_tracks_order (empty strings rather than display fallbacks, and
// ASCII-only case folding matching SQLite LOWER()), so a list loaded from the
// database is already in this order and never reorders on the next sort.
func SortByArtistAlbum(tracks []Track) {
	if len(tracks) < 2 {
		return
	}
	var kb keyBuffer
	kb.data = make([]byte, 0, len(tracks)*48)
	keys := make([]sortKey, len(tracks))
	for i := range tracks {
		keys[i] = makeSortKey(&tracks[i], &kb)
	}
	buf := kb.data
	// Already-ordered input (e.g. rows loaded from SQLite in this order)
	// skips the index permutation and visited buffer entirely.
	ordered := true
	for i := 1; i < len(keys); i++ {
		if sortKeyCompare(&keys[i-1], &keys[i], buf) > 0 {
			ordered = false
			break
		}
	}
	if ordered {
		return
	}
	order := make([]int, len(tracks))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(x, y int) int {
		return sortKeyCompare(&keys[x], &keys[y], buf)
	})
	// Apply the permutation in place: order[dest] = src.
	visited := make([]bool, len(tracks))
	for start := 0; start < len(order); start++ {
		if visited[start] || order[start] == start {
			visited[start] = true
			continue
		}
		cur := start
		held := tracks[cur]
		for {
			visited[cur] = true
			next := order[cur]
			if next == start {
				tracks[cur] = held
				break
			}
			tracks[cur] = tracks[next]
			cur = next
		}
	}
}

// sortKey holds the pre-computed comparison keys for one track.  Computing
// them once before sorting avoids rebuilding strings and parsing numbers on
// every one of the O(n log n) comparisons.
// keySpan locates a folded string inside the shared key buffer of one sort.
// Using spans instead of string headers keeps the per-track sort keys small
// and lets the folded text be allocated once per sort instead of once per
// field and track.
type keySpan struct {
	off int32
	n   int32
}

// keyBuffer accumulates the ASCII-folded comparison strings for one sort.
type keyBuffer struct {
	data []byte
}

// add appends the foldASCII form of s to the buffer and returns its span.
func (b *keyBuffer) add(s string) keySpan {
	off := len(b.data)
	b.data = append(b.data, s...)
	// Fold in place: only ASCII A-Z change.
	tail := b.data[off:]
	for i := 0; i < len(tail); i++ {
		if c := tail[i]; c >= 'A' && c <= 'Z' {
			tail[i] = c + ('a' - 'A')
		}
	}
	return keySpan{off: int32(off), n: int32(len(tail))}
}

// compare compares the folded strings located by a and b.
func keyBufferCompare(buf []byte, a, b keySpan) int {
	return bytes.Compare(buf[a.off:a.off+a.n], buf[b.off:b.off+b.n])
}

type sortKey struct {
	artist     keySpan
	album      keySpan
	title      keySpan
	year       int
	track      int
	duration   time.Duration
	quality    int
	added      int64   // UnixNano of AddedAt; 0 when unknown
	genre      keySpan // folded, sanitized Genre; empty when unknown
	plays      int     // cumulative play count; 0 when never played
	rating     int     // star rating 0..5; 0 when unrated
	lastPlayed int64   // UnixNano of the last play; 0 when never played
}

func makeSortKey(t *Track, kb *keyBuffer) sortKey {
	return sortKey{
		artist: kb.add(sortArtistRaw(t)),
		album:  kb.add(t.Album),
		title:  kb.add(t.Title),
		year:   normaliseYear(t.Year),
		track:  trackNum(t.TrackNumber),
		rating: NormalizeRating(t.Rating),
	}
}

// sortKeyCompare returns -1, 0 or 1 ordering pre-computed keys according to
// the standard music-library ordering, matching the SQLite ORDER BY
// expressions in allTracksQuery.
func sortKeyCompare(a, b *sortKey, buf []byte) int {
	// 1. Album artist
	if c := keyBufferCompare(buf, a.artist, b.artist); c != 0 {
		return c
	}

	// 2. Year (ascending; empty year sorts after real years)
	if a.year != b.year {
		if a.year == 0 {
			return 1 // a has no year → sort later
		}
		if b.year == 0 {
			return -1 // b has no year → sort later
		}
		if a.year < b.year {
			return -1
		}
		return 1
	}

	// 3. Album
	if c := keyBufferCompare(buf, a.album, b.album); c != 0 {
		return c
	}

	// 4. Track number
	if a.track != b.track {
		if a.track == 0 {
			return 1
		}
		if b.track == 0 {
			return -1
		}
		if a.track < b.track {
			return -1
		}
		return 1
	}

	// 5. Title
	return keyBufferCompare(buf, a.title, b.title)
}

// sortArtistKey mirrors the SQL sort expression
// LOWER(COALESCE(NULLIF(album_artist,”), artist, ”)): album artist, then
// artist, then the empty string.  It intentionally does not use
// DisplayAlbumArtist's "Unknown Artist" fallback so untagged tracks sort the
// same way in memory and in SQLite.
func sortArtistKey(t *Track) string {
	return foldASCII(sortArtistRaw(t))
}

// sortArtistRaw returns the un-folded album-artist-or-artist key so the sort
// key can be built without allocating folded copies.
func sortArtistRaw(t *Track) string {
	artist := t.AlbumArtist
	if artist == "" {
		artist = t.Artist
	}
	return artist
}

// foldASCII lower-cases ASCII letters only, matching SQLite's LOWER()
// function.  Non-ASCII runes are left untouched so in-memory and SQL sorting
// agree on every input.
func foldASCII(s string) string {
	upper := -1
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			upper = i
			break
		}
	}
	if upper < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	b.WriteString(s[:upper])
	for i := upper; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}

// normaliseYear converts a year string like "2003", "2003-01-15", or "" to an
// integer for comparison.  Returns 0 when the string is empty or unparseable.
func normaliseYear(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	// ID3 TDRC can be "YYYY-MM-DD"; take only the year part.
	if len(s) > 4 {
		s = s[:4]
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// trackNum extracts the numeric track index from a TRCK value like "3" or
// "3/12".  Returns 0 when the string is empty or unparseable.
func trackNum(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if idx := strings.Index(s, "/"); idx != -1 {
		s = s[:idx]
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}
