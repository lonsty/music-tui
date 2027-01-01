package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// formatTotalDuration renders a duration as H:MM:SS with the hours
// unpadded and minutes/seconds two digits.
func formatTotalDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int64(d / time.Second)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	return fmt.Sprintf("%d:%02d:%02d", h, m, s)
}

// lookupTrackByPath finds the first library track whose cleaned path matches.
// It reports a readable error on stderr and ok=false when the path is unknown.

// cliTrackArtist returns the sanitised artist label used in CLI listings,
// falling back to the album artist when the track has none.
func cliTrackArtist(tr *library.Track) string {
	if tr.Artist != "" {
		return library.SanitizeDisplayText(tr.Artist)
	}
	if tr.AlbumArtist != "" {
		return library.SanitizeDisplayText(tr.AlbumArtist)
	}
	return ""
}

// validSortByField reports whether field is one of the library sort order keys.
func validSortByField(field string) bool {
	switch field {
	case "artist_album", "title", "album", "year", "duration", "format", "added", "genre", "plays", "rating", "last_played":
		return true
	}
	return false
}

// validLyricsOffsetSortBy reports whether field is one of the sort keys for
// --list-lyrics-offsets[-json]: path (default), offset or id.
// validDuplicateSortBy reports whether field is one of the sort keys for
// --duplicate-report[-json]: identity (default), count or quality.
func validDuplicateSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "", "identity", "count", "quality":
		return true
	}
	return false
}

func validLyricsOffsetSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "path", "offset", "id":
		return true
	}
	return false
}

// validSearchHistorySortBy reports whether field is one of the sort keys for
// --list-search-history[-json]: text or length (blank keeps the stored,
// newest-first order).
func validSearchHistorySortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "", "text", "length":
		return true
	}
	return false
}

// validSettingsSortBy reports whether field is one of the sort keys for
// --list-settings[-json]: key or value.
func validSettingsSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "key", "value":
		return true
	}
	return false
}

// settingPair is one key/value setting row used by --list-settings[-json].
type settingPair struct {
	key   string
	value string
}

// filterSettingsPairs keeps the settings whose key or value contains every
// whitespace-separated term (case-insensitive).  A blank query keeps all.
func filterSettingsPairs(pairs []settingPair, query string) []settingPair {
	if strings.TrimSpace(query) == "" {
		return pairs
	}
	out := make([]settingPair, 0, len(pairs))
	for _, p := range pairs {
		if library.MatchSubstringTerms([]string{p.key, p.value}, query) {
			out = append(out, p)
		}
	}
	return out
}

// sortSettingsPairs sorts settings by key (default) or value ascending; ties
// on value fall back to the key.
func sortSettingsPairs(pairs []settingPair, sortBy string) {
	field := strings.TrimSpace(sortBy)
	if field == "value" {
		sort.SliceStable(pairs, func(i, j int) bool {
			if pairs[i].value != pairs[j].value {
				return pairs[i].value < pairs[j].value
			}
			return pairs[i].key < pairs[j].key
		})
		reverseIfSortDesc(pairs)
		return
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].key < pairs[j].key })
	reverseIfSortDesc(pairs)
}

// applyLimitSettings keeps the first limit settings; non-positive keeps all.
func applyLimitSettings(pairs []settingPair, limit int) []settingPair {
	if limit > 0 && limit < len(pairs) {
		return pairs[:limit]
	}
	return pairs
}

// validGenreListSortBy reports whether field is one of the sort keys for
// --list-genres[-json] and --export-genres: name, artists, tracks or duration.
func validGenreListSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "name", "artists", "tracks", "duration":
		return true
	}
	return false
}

// validAlbumListSortBy reports whether field is one of the sort keys for
// --list-albums[-json]: artist, album, tracks or duration.
func validAlbumListSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "artist", "album", "tracks", "duration":
		return true
	}
	return false
}

// validArtistListSortBy reports whether field is one of the sort keys for
// --list-artists[-json]: name, albums, tracks or duration.
func validArtistListSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "name", "albums", "tracks", "duration":
		return true
	}
	return false
}

// validPlaylistSortBy reports whether field is one of the sort keys for
// --list-playlists[-json]: name, tracks, duration or added.
func validPlaylistSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "name", "tracks", "duration", "added", "missing":
		return true
	}
	return false
}

// filterPlaylistList keeps the playlists whose display name (Favorites for
// the built-in playlist) matches every query term case-insensitively.
func filterPlaylistList(pls []store.Playlist, query string) []store.Playlist {
	if strings.TrimSpace(query) == "" {
		return pls
	}
	out := make([]store.Playlist, 0, len(pls))
	for i := range pls {
		if library.MatchSubstringTerms([]string{playlistDisplayName(pls[i])}, query) {
			out = append(out, pls[i])
		}
	}
	return out
}

// filterLyricsOffsetEntries keeps the entries whose path or track ID contains
// every query term case-insensitively; orphan entries (empty path) match on
// their track ID only.
func filterLyricsOffsetEntries(entries []lyricsOffsetEntry, query string) []lyricsOffsetEntry {
	if strings.TrimSpace(query) == "" {
		return entries
	}
	out := make([]lyricsOffsetEntry, 0, len(entries))
	for _, e := range entries {
		fields := []string{e.TrackID}
		if e.Path != "" {
			fields = append(fields, e.Path)
		}
		if library.MatchSubstringTerms(fields, query) {
			out = append(out, e)
		}
	}
	return out
}

// sortPlaylistList reorders playlists in place for --list-playlists[-json].
// A blank field keeps the display order (Favorites first).  Ties keep the
// display order because the sort is stable.
func sortPlaylistList(pls []store.Playlist, sortBy string) {
	field := strings.TrimSpace(sortBy)
	if field == "" {
		return
	}
	switch field {
	case "name":
		sort.SliceStable(pls, func(i, j int) bool {
			fi, fj := pls[i].ID == store.FavoritesPlaylistID, pls[j].ID == store.FavoritesPlaylistID
			if fi != fj {
				return fi
			}
			return strings.ToLower(pls[i].Name) < strings.ToLower(pls[j].Name)
		})
	case "tracks":
		sort.SliceStable(pls, func(i, j int) bool {
			return pls[i].TrackCount > pls[j].TrackCount
		})
	case "duration":
		sort.SliceStable(pls, func(i, j int) bool {
			return pls[i].TotalDuration > pls[j].TotalDuration
		})
	case "added":
		sort.SliceStable(pls, func(i, j int) bool {
			a, b := pls[i].CreatedAt, pls[j].CreatedAt
			if a.IsZero() != b.IsZero() {
				return b.IsZero()
			}
			return a.Before(b)
		})
	case "missing":
		sort.SliceStable(pls, func(i, j int) bool {
			return pls[i].MissingCount > pls[j].MissingCount
		})
	}
	reverseIfSortDesc(pls)
}

// applyLimitPlaylists keeps the first limit playlists; a non-positive limit
// keeps all of them.
func applyLimitPlaylists(pls []store.Playlist, limit int) []store.Playlist {
	if limit > 0 && limit < len(pls) {
		return pls[:limit]
	}
	return pls
}

// runSortPlaylist reorders the named playlist's tracks with the shared
// library sort semantics and persists the new order.

// playlistDisplayName returns the user-facing name for a playlist, mapping
// the built-in favorites ID to "Favorites".
func playlistDisplayName(pl store.Playlist) string {
	if pl.ID == store.FavoritesPlaylistID {
		return "Favorites"
	}
	return pl.Name
}

// runQueueFromPlaylist queues the named playlist's tracks in playlist order,
// skipping IDs already queued.  front=false appends to the tail; front=true
// inserts the fresh IDs (in playlist order) at the head of the queue.  It
// prints "Queued N tracks from <name>".

// jsonTrackFormat returns the track format for JSON output, using "Unknown"
// when the format cannot be determined.
func jsonTrackFormat(tr *library.Track) string {
	if f := tr.Format(); f != "" {
		return f
	}
	return "Unknown"
}

// jsonTimePtr renders a non-zero time as UTC RFC3339, or nil for zero times.
func jsonTimePtr(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

// runHistoryJSON prints the recently played tracks as a JSON array in the
// same newest-first order as --history.  An empty history prints [].

// tracksCSVHeader is the fixed column order of CSV track exports.
const tracksCSVHeader = "artist,title,album,album_artist,year,track_number,genre,duration_ms,format,path"

// csvField quotes s for RFC 4180 CSV when it contains a comma, double quote,
// carriage return or newline; embedded double quotes are doubled.  Other
// values are written verbatim.
func csvField(s string) string {
	if !strings.ContainsAny(s, ",\"\r\n") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// formatTracksCSV renders tracks as a header row plus one RFC 4180 CSV row
// per track with a trailing newline after every row.
func formatTracksCSV(tracks []library.Track) string {
	var sb strings.Builder
	sb.Grow(len(tracksCSVHeader) + 1 + len(tracks)*96)
	sb.WriteString(tracksCSVHeader)
	sb.WriteByte('\n')
	for i := range tracks {
		tr := &tracks[i]
		year := strings.TrimSpace(tr.Year)
		trackNo := strings.TrimSpace(tr.TrackNumber)
		fields := []string{
			cliTrackArtist(tr),
			tr.DisplayTitle(),
			library.SanitizeDisplayText(tr.Album),
			library.SanitizeDisplayText(tr.AlbumArtist),
			year,
			trackNo,
			library.SanitizeDisplayText(tr.Genre),
			strconv.FormatInt(tr.Duration.Milliseconds(), 10),
			jsonTrackFormat(tr),
			tr.Path,
		}
		for j, f := range fields {
			if j > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(csvField(f))
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// writeTrackListChecked writes tracks to path as CSV when csv is true,
// otherwise as an M3U file with the given exporter label.  It reports whether
// the destination already held identical content and was left untouched.
func writeTrackListChecked(outPath string, tracks []library.Track, absolute, csv bool, label string) (bool, error) {
	if csv {
		return writeTracksCSVChecked(outPath, tracks)
	}
	return writeM3UChecked(trackExporter{label: label, absolute: absolute}, outPath, tracks)
}

// writeTracksCSVChecked writes formatTracksCSV(tracks) to path unless the
// existing file already has byte-identical content, in which case it returns
// (true, nil) without touching the file.
func writeTracksCSVChecked(path string, tracks []library.Track) (bool, error) {
	content := formatTracksCSV(tracks)
	if existing, err := os.ReadFile(path); err == nil && string(existing) == content {
		return true, nil
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return false, err
		}
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return false, err
	}
	return false, nil
}

// printExportResult prints the one-line summary shared by single-file
// exports: "Unchanged <path> (<N> tracks)" when the destination already held
// identical content, otherwise "Exported <N> tracks to <path>".
func printExportResult(stdout io.Writer, path string, tracks int, unchanged bool) {
	if unchanged {
		_, _ = fmt.Fprintf(stdout, "Unchanged %s (%d tracks)\n", path, tracks)
		return
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d tracks to %s\n", tracks, path)
}
