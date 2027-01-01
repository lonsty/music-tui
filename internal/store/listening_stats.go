package store

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

// ListeningStatsDay is one UTC day bucket of the listening statistics.
type ListeningStatsDay struct {
	Date       string `json:"date"`
	Plays      int    `json:"plays"`
	DurationMs int64  `json:"duration_ms"`
}

// ListeningStatsTopTrack is one entry of the top-tracks list.
type ListeningStatsTopTrack struct {
	ID     string `json:"id"`
	Artist string `json:"artist"`
	Title  string `json:"title"`
	Plays  int    `json:"plays"`
}

// ListeningStatsTopArtist is one entry of the top-artists ranking.
type ListeningStatsTopArtist struct {
	Artist string `json:"artist"`
	Plays  int    `json:"plays"`
}

// ListeningStatsWeekday is one UTC weekday bucket (Monday first).
type ListeningStatsWeekday struct {
	Weekday    string `json:"weekday"`
	Plays      int    `json:"plays"`
	DurationMs int64  `json:"duration_ms"`
}

// ListeningStatsHour is one UTC hour-of-day bucket (00..23).
type ListeningStatsHour struct {
	Hour       string `json:"hour"`
	Plays      int    `json:"plays"`
	DurationMs int64  `json:"duration_ms"`
}

// ListeningStatsWeekdayLabels are the Monday-first weekday labels used by
// ListeningStatsWeekday.
var ListeningStatsWeekdayLabels = [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

// ListeningStatsTopAlbum is one entry of the top-albums ranking.
type ListeningStatsTopAlbum struct {
	Artist string `json:"artist"`
	Album  string `json:"album"`
	Plays  int    `json:"plays"`
}

// ListeningStatsTopGenre is one entry of the top-genres ranking.
type ListeningStatsTopGenre struct {
	Genre string `json:"genre"`
	Plays int    `json:"plays"`
}

// ListeningStats is the aggregated play-log payload shared by the CLI
// --listening-stats output and the TUI listening-statistics overlay.
type ListeningStats struct {
	TotalPlays      int                       `json:"total_plays"`
	TotalDurationMs int64                     `json:"total_duration_ms"`
	BusiestDay      *string                   `json:"busiest_day"`
	Days            []ListeningStatsDay       `json:"days"`
	TopTracks       []ListeningStatsTopTrack  `json:"top_tracks"`
	TopArtists      []ListeningStatsTopArtist `json:"top_artists"`
	TopAlbums       []ListeningStatsTopAlbum  `json:"top_albums"`
	TopGenres       []ListeningStatsTopGenre  `json:"top_genres"`
	Weekdays        []ListeningStatsWeekday   `json:"weekdays"`
	Hours           []ListeningStatsHour      `json:"hours"`
	CurrentStreak   int                       `json:"current_streak"`
	LongestStreak   int                       `json:"longest_streak"`
}

// listeningStatsNow returns the current time used to decide whether the
// current streak is still alive; tests override it.
var listeningStatsNow = time.Now

// FilterPlayLogDays restricts play-log rows to the last days UTC days:
// today counts as day 1, so days == 1 keeps only rows on today's UTC date.
// Rows with a zero timestamp are dropped when a window is active; days <= 0
// returns rows unchanged.
func FilterPlayLogDays(rows []PlayHistoryEntry, now time.Time, days int) []PlayHistoryEntry {
	if days <= 0 {
		return rows
	}
	u := now.UTC()
	since := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	out := make([]PlayHistoryEntry, 0, len(rows))
	for _, r := range rows {
		if r.PlayedAt.IsZero() || r.PlayedAt.UTC().Before(since) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// PlayLogTrackEntry pairs one play-log row with the library track it
// references.
type PlayLogTrackEntry struct {
	TrackID  string
	Track    library.Track
	PlayedAt time.Time
}

// PlayLogTrackEntries joins play-log rows (kept in input order) with their
// library tracks; rows whose track is no longer in the library are skipped.
func PlayLogTrackEntries(rows []PlayHistoryEntry, tracks []library.Track) []PlayLogTrackEntry {
	byID := make(map[string]*library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = &tracks[i]
	}
	out := make([]PlayLogTrackEntry, 0, len(rows))
	for _, r := range rows {
		tr, ok := byID[r.TrackID]
		if !ok {
			continue
		}
		out = append(out, PlayLogTrackEntry{TrackID: r.TrackID, Track: *tr, PlayedAt: r.PlayedAt})
	}
	return out
}

// ListeningStatsTopLimit is the default number of top tracks reported.
const ListeningStatsTopLimit = 5

// Bounds for the persisted listening_stats_top_limit setting.
const (
	MinListeningStatsTopLimit = 1
	MaxListeningStatsTopLimit = 50
)

// ParseListeningStatsTopLimit parses a persisted listening_stats_top_limit
// value: missing, unparsable or non-positive values fall back to
// ListeningStatsTopLimit; positive values clamp to the allowed range.
func ParseListeningStatsTopLimit(raw string) int {
	return clampListeningStatsTopLimit(parseNonNegativeInt(raw))
}

func clampListeningStatsTopLimit(n int) int {
	if n <= 0 {
		return ListeningStatsTopLimit
	}
	if n < MinListeningStatsTopLimit {
		n = MinListeningStatsTopLimit
	}
	if n > MaxListeningStatsTopLimit {
		n = MaxListeningStatsTopLimit
	}
	return n
}

func parseNonNegativeInt(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	n := 0
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
		if n > 1_000_000 {
			return 1_000_000
		}
	}
	return n
}

// ListeningStats aggregates the append-only play log by UTC date, optionally
// restricted to tracks matching query (library search semantics).  limit > 0
// truncates the days slice (newest dates first); top_tracks is always capped
// at ListeningStatsTopLimit.
func (s *Store) ListeningStats(query string, limit int) (ListeningStats, error) {
	rows, err := s.PlayLogRows()
	if err != nil {
		return emptyListeningStats(), err
	}
	tracks, err := s.AllTracks()
	if err != nil {
		return emptyListeningStats(), err
	}
	var plays map[string]int
	if library.QueryHasPlayCount(query) {
		if counts, cerr := s.TrackPlayCounts(); cerr == nil {
			plays = counts
		}
	}
	return AggregateListeningStatsWithPlays(rows, tracks, query, limit, plays), nil
}

// AggregateListeningStats aggregates already-loaded play-log rows and library
// tracks by UTC date, optionally restricted to tracks matching query
// (library search semantics).  limit > 0 truncates the days slice (newest
// dates first); top_tracks is always capped at ListeningStatsTopLimit.  rows
// order does not matter.  The TUI uses it to re-filter a loaded play log in
// memory without re-reading the database.
func AggregateListeningStats(rows []PlayHistoryEntry, tracks []library.Track, query string, limit int) ListeningStats {
	return AggregateListeningStatsWithPlays(rows, tracks, query, limit, nil)
}

// AggregateListeningStatsWithPlays is AggregateListeningStats with the
// cumulative play-count lookup consulted by k: play-count search tokens.
func AggregateListeningStatsWithPlays(rows []PlayHistoryEntry, tracks []library.Track, query string, limit int, plays map[string]int) ListeningStats {
	return AggregateListeningStatsWithPlaysTop(rows, tracks, query, limit, ListeningStatsTopLimit, plays)
}

// AggregateListeningStatsWithPlaysTop is AggregateListeningStatsWithPlays
// with an explicit cap (topLimit, clamped to the allowed range) for the Top
// tracks, Top artists, Top albums and Top genres rankings.
func AggregateListeningStatsWithPlaysTop(rows []PlayHistoryEntry, tracks []library.Track, query string, limit, topLimit int, plays map[string]int) ListeningStats {
	topLimit = clampListeningStatsTopLimit(topLimit)
	res := emptyListeningStats()
	byID := make(map[string]*library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = &tracks[i]
	}
	tokens := library.TokenizeSearch(query)
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	match := func(id string) (*library.Track, bool) {
		tr, ok := byID[id]
		if !ok {
			return nil, false
		}
		if len(tokens) > 0 && !plan.MatchPlays(*tr, plays[tr.ID]) {
			return nil, false
		}
		return tr, true
	}
	dayStats := make(map[string]*ListeningStatsDay)
	dayOrder := make([]string, 0)
	counts := make(map[string]int)
	artistPlays := make(map[string]int)
	artistNames := make(map[string]string)
	albumPlays := make(map[string]int)
	albumNames := make(map[string]string)
	albumArtist := make(map[string]string)
	genrePlays := make(map[string]int)
	genreNames := make(map[string]string)
	weekdays := weekdayBuckets()
	hours := hourBuckets()
	for _, r := range rows {
		tr, ok := match(r.TrackID)
		if !ok {
			continue
		}
		label := ListeningStatsArtistLabel(tr)
		if label != "" {
			key := strings.ToLower(label)
			if _, seen := artistNames[key]; !seen {
				artistNames[key] = label
			}
			artistPlays[key]++
		}
		if album := ListeningStatsAlbumLabel(tr); album != "" {
			key := strings.ToLower(album) + "\x00" + strings.ToLower(label)
			if _, seen := albumNames[key]; !seen {
				albumNames[key] = album
				albumArtist[key] = label
			}
			albumPlays[key]++
		}
		if genre := ListeningStatsGenreLabel(tr); genre != "" {
			key := strings.ToLower(genre)
			if _, seen := genreNames[key]; !seen {
				genreNames[key] = genre
			}
			genrePlays[key]++
		}
		date := "unknown"
		if !r.PlayedAt.IsZero() {
			date = r.PlayedAt.UTC().Format("2006-01-02")
		}
		d, ok := dayStats[date]
		if !ok {
			d = &ListeningStatsDay{Date: date}
			dayStats[date] = d
			dayOrder = append(dayOrder, date)
		}
		d.Plays++
		d.DurationMs += tr.Duration.Milliseconds()
		if !r.PlayedAt.IsZero() {
			u := r.PlayedAt.UTC()
			wi := (int(u.Weekday()) + 6) % 7
			weekdays[wi].Plays++
			weekdays[wi].DurationMs += tr.Duration.Milliseconds()
			hi := u.Hour()
			hours[hi].Plays++
			hours[hi].DurationMs += tr.Duration.Milliseconds()
		}
		counts[r.TrackID]++
		res.TotalPlays++
		res.TotalDurationMs += tr.Duration.Milliseconds()
	}
	sort.SliceStable(dayOrder, func(i, j int) bool { return dayOrder[i] > dayOrder[j] })
	for _, date := range dayOrder {
		res.Days = append(res.Days, *dayStats[date])
	}
	busiest := ""
	for i := range res.Days {
		d := res.Days[i]
		if busiest == "" || d.Plays > dayStats[busiest].Plays || (d.Plays == dayStats[busiest].Plays && d.Date > busiest) {
			busiest = d.Date
		}
	}
	if busiest != "" {
		b := busiest
		res.BusiestDay = &b
	}
	top := make([]ListeningStatsTopTrack, 0, len(counts))
	for id, n := range counts {
		tr := byID[id]
		artist := ""
		if tr.Artist != "" {
			artist = library.SanitizeDisplayText(tr.Artist)
		} else if tr.AlbumArtist != "" {
			artist = library.SanitizeDisplayText(tr.AlbumArtist)
		}
		top = append(top, ListeningStatsTopTrack{
			ID:     id,
			Artist: artist,
			Title:  tr.DisplayTitle(),
			Plays:  n,
		})
	}
	sort.SliceStable(top, func(i, j int) bool {
		if top[i].Plays != top[j].Plays {
			return top[i].Plays > top[j].Plays
		}
		if top[i].Title != top[j].Title {
			return top[i].Title < top[j].Title
		}
		return top[i].ID < top[j].ID
	})
	if len(top) > topLimit {
		top = top[:topLimit]
	}
	res.TopTracks = top
	artists := make([]ListeningStatsTopArtist, 0, len(artistPlays))
	for key, n := range artistPlays {
		artists = append(artists, ListeningStatsTopArtist{Artist: artistNames[key], Plays: n})
	}
	sort.SliceStable(artists, func(i, j int) bool {
		if artists[i].Plays != artists[j].Plays {
			return artists[i].Plays > artists[j].Plays
		}
		li, lj := strings.ToLower(artists[i].Artist), strings.ToLower(artists[j].Artist)
		if li != lj {
			return li < lj
		}
		return artists[i].Artist < artists[j].Artist
	})
	if len(artists) > topLimit {
		artists = artists[:topLimit]
	}
	res.TopArtists = artists
	albums := make([]ListeningStatsTopAlbum, 0, len(albumPlays))
	for key, n := range albumPlays {
		albums = append(albums, ListeningStatsTopAlbum{Artist: albumArtist[key], Album: albumNames[key], Plays: n})
	}
	sort.SliceStable(albums, func(i, j int) bool {
		if albums[i].Plays != albums[j].Plays {
			return albums[i].Plays > albums[j].Plays
		}
		li, lj := strings.ToLower(albums[i].Album), strings.ToLower(albums[j].Album)
		if li != lj {
			return li < lj
		}
		li, lj = strings.ToLower(albums[i].Artist), strings.ToLower(albums[j].Artist)
		if li != lj {
			return li < lj
		}
		return albums[i].Album < albums[j].Album
	})
	if len(albums) > topLimit {
		albums = albums[:topLimit]
	}
	res.TopAlbums = albums
	genres := make([]ListeningStatsTopGenre, 0, len(genrePlays))
	for key, n := range genrePlays {
		genres = append(genres, ListeningStatsTopGenre{Genre: genreNames[key], Plays: n})
	}
	sort.SliceStable(genres, func(i, j int) bool {
		if genres[i].Plays != genres[j].Plays {
			return genres[i].Plays > genres[j].Plays
		}
		li, lj := strings.ToLower(genres[i].Genre), strings.ToLower(genres[j].Genre)
		if li != lj {
			return li < lj
		}
		return genres[i].Genre < genres[j].Genre
	})
	if len(genres) > topLimit {
		genres = genres[:topLimit]
	}
	res.TopGenres = genres
	res.Weekdays = weekdays
	res.Hours = hours
	res.CurrentStreak, res.LongestStreak = listeningStatsStreaks(res.Days, listeningStatsNow().UTC())
	if limit > 0 && limit < len(res.Days) {
		res.Days = res.Days[:limit]
	}
	return res
}

// ListeningStatsArtistLabel returns the display artist used by the
// top-artists ranking and grouping: the sanitized Artist, falling back to
// AlbumArtist, else "".
func ListeningStatsArtistLabel(tr *library.Track) string {
	if tr.Artist != "" {
		return library.SanitizeDisplayText(tr.Artist)
	}
	if tr.AlbumArtist != "" {
		return library.SanitizeDisplayText(tr.AlbumArtist)
	}
	return ""
}

// emptyListeningStats returns the empty aggregate with non-nil slices so
// JSON output always carries arrays.
func emptyListeningStats() ListeningStats {
	return ListeningStats{
		Days:       []ListeningStatsDay{},
		TopTracks:  []ListeningStatsTopTrack{},
		TopArtists: []ListeningStatsTopArtist{},
		TopAlbums:  []ListeningStatsTopAlbum{},
		TopGenres:  []ListeningStatsTopGenre{},
		Weekdays:   weekdayBuckets(),
		Hours:      hourBuckets(),
	}
}

// weekdayBuckets returns seven zeroed Monday-first weekday buckets.
func weekdayBuckets() []ListeningStatsWeekday {
	out := make([]ListeningStatsWeekday, 7)
	for i := range out {
		out[i].Weekday = ListeningStatsWeekdayLabels[i]
	}
	return out
}

// hourBuckets returns 24 zeroed UTC hour-of-day buckets labelled "00".."23".
func hourBuckets() []ListeningStatsHour {
	out := make([]ListeningStatsHour, 24)
	for i := range out {
		out[i].Hour = fmt.Sprintf("%02d", i)
	}
	return out
}

// listeningStatsStreaks returns the current and longest runs of
// consecutive UTC play days.  days must be sorted newest first with
// YYYY-MM-DD dates (the synthetic "unknown" bucket is ignored).  The current
// streak only counts when the most recent day is today's UTC date.
func listeningStatsStreaks(days []ListeningStatsDay, now time.Time) (current, longest int) {
	if len(days) == 0 {
		return 0, 0
	}
	dates := make([]string, 0, len(days))
	for _, d := range days {
		if d.Date == "unknown" || d.Date == "" {
			continue
		}
		dates = append(dates, d.Date)
	}
	if len(dates) == 0 {
		return 0, 0
	}
	prev, err := time.Parse("2006-01-02", dates[0])
	if err != nil {
		return 0, 0
	}
	run := 1
	longest = 1
	for _, date := range dates[1:] {
		cur, err := time.Parse("2006-01-02", date)
		if err != nil {
			break
		}
		if cur.AddDate(0, 0, 1).Equal(prev) {
			run++
		} else {
			run = 1
		}
		if run > longest {
			longest = run
		}
		prev = cur
	}
	today := now.Format("2006-01-02")
	if dates[0] != today {
		return 0, longest
	}
	curRun := 1
	prev, _ = time.Parse("2006-01-02", dates[0])
	for _, date := range dates[1:] {
		cur, err := time.Parse("2006-01-02", date)
		if err != nil || !cur.AddDate(0, 0, 1).Equal(prev) {
			break
		}
		curRun++
		prev = cur
	}
	return curRun, longest
}

// ListenStreakLabel formats a day count as "1 day" or "N days".
func ListenStreakLabel(n int) string {
	if n == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", n)
}

// ListeningStatsAlbumLabel returns the sanitized album name used by the
// top-albums ranking and grouping, or "".
func ListeningStatsAlbumLabel(tr *library.Track) string {
	if tr.Album == "" {
		return ""
	}
	return strings.TrimSpace(library.SanitizeDisplayText(tr.Album))
}

// ListeningStatsGenreLabel returns the sanitized trimmed genre name used by
// the top-genres ranking and grouping, or "".
func ListeningStatsGenreLabel(tr *library.Track) string {
	if tr.Genre == "" {
		return ""
	}
	return strings.TrimSpace(library.SanitizeDisplayText(tr.Genre))
}

// FormatListeningStatsDuration formats a millisecond total as H:MM:SS.
func FormatListeningStatsDuration(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	total := ms / 1000
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	return fmt.Sprintf("%d:%02d:%02d", h, m, s)
}

// ListeningStatsTracks returns the library tracks that have play-log rows
// (restricted to tracks matching query when non-empty), ordered by plays
// descending, then sanitized title ascending, then ID ascending — the same
// order as ListeningStats.TopTracks but without the top-N cap.  Track IDs
// missing from tracks are skipped.
func ListeningStatsTracks(rows []PlayHistoryEntry, tracks []library.Track, query string) []library.Track {
	return ListeningStatsTracksWithPlays(rows, tracks, query, nil)
}

// ListeningStatsTracksWithPlays is ListeningStatsTracks with the play-count lookup consulted by k: tokens.
func ListeningStatsTracksWithPlays(rows []PlayHistoryEntry, tracks []library.Track, query string, plays map[string]int) []library.Track {
	byID := make(map[string]*library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = &tracks[i]
	}
	tokens := library.TokenizeSearch(query)
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	match := func(tr *library.Track) bool {
		if len(tokens) == 0 {
			return true
		}
		return plan.MatchPlays(*tr, plays[tr.ID])
	}
	counts := make(map[string]int)
	for _, r := range rows {
		tr, ok := byID[r.TrackID]
		if !ok || !match(tr) {
			continue
		}
		counts[r.TrackID]++
	}
	type ranked struct {
		track *library.Track
		title string
		plays int
	}
	out := make([]ranked, 0, len(counts))
	for id, n := range counts {
		tr := byID[id]
		out = append(out, ranked{track: tr, title: tr.DisplayTitle(), plays: n})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].plays != out[j].plays {
			return out[i].plays > out[j].plays
		}
		if out[i].title != out[j].title {
			return out[i].title < out[j].title
		}
		return out[i].track.ID < out[j].track.ID
	})
	tracksOut := make([]library.Track, len(out))
	for i := range out {
		tracksOut[i] = *out[i].track
	}
	return tracksOut
}

// ListeningStatsGenreTracks returns the library tracks of the top ranked
// genres (the same ranking as ListeningStats.TopGenres), restricted to rows
// matching query when non-empty.  Genres appear in ranking order; within one
// genre its played tracks are ordered by plays desc, title asc, ID asc.
func ListeningStatsGenreTracks(rows []PlayHistoryEntry, tracks []library.Track, query string) []library.Track {
	return ListeningStatsGenreTracksWithPlays(rows, tracks, query, nil)
}

// ListeningStatsGenreTracksWithPlays is ListeningStatsGenreTracks with the play-count lookup consulted by k: tokens.
func ListeningStatsGenreTracksWithPlays(rows []PlayHistoryEntry, tracks []library.Track, query string, plays map[string]int) []library.Track {
	return ListeningStatsGenreTracksWithPlaysTop(rows, tracks, query, ListeningStatsTopLimit, plays)
}

// ListeningStatsGenreTracksWithPlaysTop is ListeningStatsGenreTracksWithPlays
// with an explicit top-N cap (clamped to the allowed range).
func ListeningStatsGenreTracksWithPlaysTop(rows []PlayHistoryEntry, tracks []library.Track, query string, topLimit int, plays map[string]int) []library.Track {
	stats := AggregateListeningStatsWithPlaysTop(rows, tracks, query, 0, topLimit, plays)
	if len(stats.TopGenres) == 0 {
		return nil
	}
	byID := make(map[string]*library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = &tracks[i]
	}
	tokens := library.TokenizeSearch(query)
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	match := func(tr *library.Track) bool {
		if len(tokens) == 0 {
			return true
		}
		return plan.MatchPlays(*tr, plays[tr.ID])
	}
	type genreBucket struct {
		tracks map[string]int
	}
	buckets := make(map[string]*genreBucket, len(stats.TopGenres))
	for _, r := range rows {
		tr, ok := byID[r.TrackID]
		if !ok || !match(tr) {
			continue
		}
		genre := ListeningStatsGenreLabel(tr)
		if genre == "" {
			continue
		}
		key := strings.ToLower(genre)
		b, ok := buckets[key]
		if !ok {
			b = &genreBucket{tracks: make(map[string]int)}
			buckets[key] = b
		}
		b.tracks[r.TrackID]++
	}
	out := make([]library.Track, 0, len(stats.TopTracks))
	for _, ge := range stats.TopGenres {
		b, ok := buckets[strings.ToLower(ge.Genre)]
		if !ok {
			continue
		}
		ids := make([]string, 0, len(b.tracks))
		for id := range b.tracks {
			ids = append(ids, id)
		}
		sort.SliceStable(ids, func(i, j int) bool {
			pi, pj := b.tracks[ids[i]], b.tracks[ids[j]]
			if pi != pj {
				return pi > pj
			}
			ti, tj := byID[ids[i]].DisplayTitle(), byID[ids[j]].DisplayTitle()
			if ti != tj {
				return ti < tj
			}
			return ids[i] < ids[j]
		})
		for _, id := range ids {
			out = append(out, *byID[id])
		}
	}
	return out
}

// ListeningStatsAlbumTracks returns the library tracks of the top ranked
// albums (the same ranking as ListeningStats.TopAlbums), restricted to rows
// matching query when non-empty.  Albums appear in ranking order; within one
// album its played tracks are ordered by plays desc, title asc, ID asc.
func ListeningStatsAlbumTracks(rows []PlayHistoryEntry, tracks []library.Track, query string) []library.Track {
	return ListeningStatsAlbumTracksWithPlays(rows, tracks, query, nil)
}

// ListeningStatsAlbumTracksWithPlays is ListeningStatsAlbumTracks with the play-count lookup consulted by k: tokens.
func ListeningStatsAlbumTracksWithPlays(rows []PlayHistoryEntry, tracks []library.Track, query string, plays map[string]int) []library.Track {
	return ListeningStatsAlbumTracksWithPlaysTop(rows, tracks, query, ListeningStatsTopLimit, plays)
}

// ListeningStatsAlbumTracksWithPlaysTop is ListeningStatsAlbumTracksWithPlays
// with an explicit top-N cap (clamped to the allowed range).
func ListeningStatsAlbumTracksWithPlaysTop(rows []PlayHistoryEntry, tracks []library.Track, query string, topLimit int, plays map[string]int) []library.Track {
	stats := AggregateListeningStatsWithPlaysTop(rows, tracks, query, 0, topLimit, plays)
	if len(stats.TopAlbums) == 0 {
		return nil
	}
	byID := make(map[string]*library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = &tracks[i]
	}
	tokens := library.TokenizeSearch(query)
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	match := func(tr *library.Track) bool {
		if len(tokens) == 0 {
			return true
		}
		return plan.MatchPlays(*tr, plays[tr.ID])
	}
	type albumBucket struct {
		tracks map[string]int
	}
	buckets := make(map[string]*albumBucket, len(stats.TopAlbums))
	for _, r := range rows {
		tr, ok := byID[r.TrackID]
		if !ok || !match(tr) {
			continue
		}
		album := ListeningStatsAlbumLabel(tr)
		if album == "" {
			continue
		}
		key := strings.ToLower(album) + "\x00" + strings.ToLower(ListeningStatsArtistLabel(tr))
		b, ok := buckets[key]
		if !ok {
			b = &albumBucket{tracks: make(map[string]int)}
			buckets[key] = b
		}
		b.tracks[r.TrackID]++
	}
	out := make([]library.Track, 0, len(stats.TopTracks))
	for _, ab := range stats.TopAlbums {
		key := strings.ToLower(ab.Album) + "\x00" + strings.ToLower(ab.Artist)
		b, ok := buckets[key]
		if !ok {
			continue
		}
		ids := make([]string, 0, len(b.tracks))
		for id := range b.tracks {
			ids = append(ids, id)
		}
		sort.SliceStable(ids, func(i, j int) bool {
			pi, pj := b.tracks[ids[i]], b.tracks[ids[j]]
			if pi != pj {
				return pi > pj
			}
			ti, tj := byID[ids[i]].DisplayTitle(), byID[ids[j]].DisplayTitle()
			if ti != tj {
				return ti < tj
			}
			return ids[i] < ids[j]
		})
		for _, id := range ids {
			out = append(out, *byID[id])
		}
	}
	return out
}

// ListeningStatsArtistTracks returns the library tracks of the top ranked
// artists (the same ranking as ListeningStats.TopArtists), restricted to
// rows matching query when non-empty.  Artists appear in ranking order; within
// one artist its played tracks are ordered by plays desc, title asc, ID asc.
func ListeningStatsArtistTracks(rows []PlayHistoryEntry, tracks []library.Track, query string) []library.Track {
	return ListeningStatsArtistTracksWithPlays(rows, tracks, query, nil)
}

// ListeningStatsArtistTracksWithPlays is ListeningStatsArtistTracks with the play-count lookup consulted by k: tokens.
func ListeningStatsArtistTracksWithPlays(rows []PlayHistoryEntry, tracks []library.Track, query string, plays map[string]int) []library.Track {
	return ListeningStatsArtistTracksWithPlaysTop(rows, tracks, query, ListeningStatsTopLimit, plays)
}

// ListeningStatsArtistTracksWithPlaysTop is
// ListeningStatsArtistTracksWithPlays with an explicit top-N cap (clamped to
// the allowed range).
func ListeningStatsArtistTracksWithPlaysTop(rows []PlayHistoryEntry, tracks []library.Track, query string, topLimit int, plays map[string]int) []library.Track {
	// Re-use the aggregate so the artist ranking and track order stay in
	// lockstep with TopArtists.
	stats := AggregateListeningStatsWithPlaysTop(rows, tracks, query, 0, topLimit, plays)
	if len(stats.TopArtists) == 0 {
		return nil
	}
	byID := make(map[string]*library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = &tracks[i]
	}
	tokens := library.TokenizeSearch(query)
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	match := func(tr *library.Track) bool {
		if len(tokens) == 0 {
			return true
		}
		return plan.MatchPlays(*tr, plays[tr.ID])
	}
	// Count plays per track and bucket by lower-cased artist label.
	type artistBucket struct {
		tracks map[string]int
	}
	buckets := make(map[string]*artistBucket, len(stats.TopArtists))
	for _, r := range rows {
		tr, ok := byID[r.TrackID]
		if !ok || !match(tr) {
			continue
		}
		label := ListeningStatsArtistLabel(tr)
		if label == "" {
			continue
		}
		key := strings.ToLower(label)
		b, ok := buckets[key]
		if !ok {
			b = &artistBucket{tracks: make(map[string]int)}
			buckets[key] = b
		}
		b.tracks[r.TrackID]++
	}
	out := make([]library.Track, 0, len(stats.TopTracks))
	for _, ar := range stats.TopArtists {
		b, ok := buckets[strings.ToLower(ar.Artist)]
		if !ok {
			continue
		}
		ids := make([]string, 0, len(b.tracks))
		for id := range b.tracks {
			ids = append(ids, id)
		}
		sort.SliceStable(ids, func(i, j int) bool {
			pi, pj := b.tracks[ids[i]], b.tracks[ids[j]]
			if pi != pj {
				return pi > pj
			}
			ti, tj := byID[ids[i]].DisplayTitle(), byID[ids[j]].DisplayTitle()
			if ti != tj {
				return ti < tj
			}
			return ids[i] < ids[j]
		})
		for _, id := range ids {
			out = append(out, *byID[id])
		}
	}
	return out
}
