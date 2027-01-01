package main

import (
	"context"
	"encoding/json"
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

// matchLibraryTracks returns the library tracks matching query in library
// order using the shared search semantics.
func matchLibraryTracks(st *store.Store, query string) ([]library.Track, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	tokens := library.TokenizeSearch(query)
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	plays, err := cliSearchPlayCounts(st, query)
	if err != nil {
		return nil, err
	}
	matched := make([]library.Track, 0)
	for i := range tracks {
		if plan.MatchPlays(tracks[i], plays[tracks[i].ID]) {
			matched = append(matched, tracks[i])
		}
	}
	return matched, nil
}

// searchJSONTrack is the per-track object printed by --search-json.
type searchJSONTrack struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Album    string `json:"album"`
	Path     string `json:"path"`
	Duration int64  `json:"duration_ms"`
	Format   string `json:"format"`
	Rating   int    `json:"rating"`
}

// runSearchJSON prints the tracks matching query (same semantics and order as
// --search) as a JSON array; no match prints [].
func runSearchJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	sortTracksByField(matched, sortBy)
	matched = applyLimit(matched, limit)
	out := make([]searchJSONTrack, 0, len(matched))
	for i := range matched {
		tr := &matched[i]
		out = append(out, searchJSONTrack{
			ID:       tr.ID,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Album:    library.SanitizeDisplayText(tr.Album),
			Path:     tr.Path,
			Duration: tr.Duration.Milliseconds(),
			Format:   jsonTrackFormat(tr),
			Rating:   store.NormalizeRating(tr.Rating),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: search: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// absoluteTrackPaths returns a copy of tracks whose non-empty paths are
// resolved to absolute paths with filepath.Abs.  A path that cannot be
// resolved is kept unchanged.  The input slice and the stored tracks are not
// modified.
func absoluteTrackPaths(tracks []library.Track) []library.Track {
	out := make([]library.Track, len(tracks))
	copy(out, tracks)
	for i := range out {
		p := strings.TrimSpace(out[i].Path)
		if p == "" {
			continue
		}
		if abs, err := filepath.Abs(p); err == nil {
			out[i].Path = abs
		}
	}
	return out
}

// filterTracksByQuery keeps the tracks matching the shared search query
// semantics in their original order.  A blank query keeps every track.
func filterTracksByQuery(tracks []library.Track, query string) []library.Track {
	tokens := library.TokenizeSearch(query)
	if len(tokens) == 0 {
		return tracks
	}
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	plays := cliSearchPlayCountsFromCache(query)
	out := make([]library.Track, 0, len(tracks))
	for i := range tracks {
		if plan.MatchPlays(tracks[i], plays[tracks[i].ID]) {
			out = append(out, tracks[i])
		}
	}
	return out
}

// trackExporter holds the display labels used in export error messages and
// the shared export options.
type trackExporter struct {
	label    string
	absolute bool
}

// writeM3UChecked writes tracks to path as an extended M3U file, applying
// --absolute path resolution first.  It reports whether the destination already
// held identical content and was left untouched.
func writeM3UChecked(e trackExporter, path string, tracks []library.Track) (bool, error) {
	if e.absolute {
		tracks = absoluteTrackPaths(tracks)
	}
	if existing, err := os.ReadFile(path); err == nil && string(existing) == library.FormatM3U(tracks) {
		return true, nil
	}
	if err := library.WriteM3U(path, tracks); err != nil {
		return false, err
	}
	return false, nil
}

// runListTracks prints every library track in library order as
// "artist<TAB>title<TAB>path" lines followed by "<N> tracks".  With a non-empty
// outPath it writes the full library as an extended M3U file instead.
func runListTracks(st *store.Store, outPath string, absolute, csv bool, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	tracks = filterTracksByQuery(tracks, query)
	sortTracksByField(tracks, sortBy)
	tracks = applyLimit(tracks, limit)
	if outPath != "" {
		if dryRun {
			_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(tracks), outPath)
			return 0
		}
		unchanged, err := writeTrackListChecked(outPath, tracks, absolute, csv, "library")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export library: %v\n", err)
			return 1
		}
		printExportResult(stdout, outPath, len(tracks), unchanged)
		return 0
	}
	for i := range tracks {
		tr := &tracks[i]
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path)
	}
	_, _ = fmt.Fprintf(stdout, "%d tracks\n", len(tracks))
	return 0
}

// runListTracksJSON prints every library track in library order as a JSON
// array ([] when empty) using the shared playlist track shape.
func runListTracksJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	tracks = filterTracksByQuery(tracks, query)
	sortTracksByField(tracks, sortBy)
	tracks = applyLimit(tracks, limit)
	out := make([]playlistTrackJSON, 0, len(tracks))
	for i := range tracks {
		out = append(out, playlistTrackJSONFrom(&tracks[i]))
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list tracks: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runSearchExport writes the tracks matching query as an extended M3U file
// at path and prints a one-line summary.
func runSearchExport(st *store.Store, query, path string, absolute, csv bool, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	sortTracksByField(matched, sortBy)
	matched = applyLimit(matched, limit)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(matched), path)
		return 0
	}
	unchanged, err := writeTrackListChecked(path, matched, absolute, csv, "search")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export search: %v\n", err)
		return 1
	}
	printExportResult(stdout, path, len(matched), unchanged)
	return 0
}

// runSearchTracks matches the library against a TUI search query.  In print
// mode it writes one "artist<TAB>title<TAB>path" line per matching track in
// library order followed by "Matched N tracks"; with queue set it appends
// the matching track IDs to the persisted play queue (skipping IDs already
// queued) and prints "Queued N tracks".
func runSearchTracks(st *store.Store, query string, queue, dryRun bool, sortBy string, limit int, stdout, stderr io.Writer) int {
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	sortTracksByField(matched, sortBy)
	matched = applyLimit(matched, limit)
	if !queue {
		for i := range matched {
			tr := &matched[i]
			artist := ""
			if tr.Artist != "" {
				artist = library.SanitizeDisplayText(tr.Artist)
			} else if tr.AlbumArtist != "" {
				artist = library.SanitizeDisplayText(tr.AlbumArtist)
			}
			_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", artist, tr.DisplayTitle(), tr.Path)
		}
		_, _ = fmt.Fprintf(stdout, "Matched %d tracks\n", len(matched))
		return 0
	}
	matchedIDs := make([]string, len(matched))
	for i := range matched {
		matchedIDs[i] = matched[i].ID
	}
	if dryRun {
		fresh, _ := freshQueueIDs(st, matchedIDs)
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks\n", len(fresh))
		return 0
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	existing := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(matched))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	added := 0
	for i := range matched {
		id := matched[i].ID
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		existing = append(existing, id)
		added++
	}
	if added > 0 {
		encoded, err := json.Marshal(existing)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: encode queue: %v\n", err)
			return 1
		}
		if err := st.SetSetting(store.KeyQueueIDs, string(encoded)); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", added)
	return 0
}

// formatTotalDuration renders a duration as H:MM:SS with the hours
// unpadded and minutes/seconds two digits.

// lookupTrackByPath finds the first library track whose cleaned path matches.
// It reports a readable error on stderr and ok=false when the path is unknown.
func lookupTrackByPath(st *store.Store, path string, stderr io.Writer) (library.Track, bool) {
	clean := filepath.Clean(strings.TrimSpace(path))
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return library.Track{}, false
	}
	for i := range tracks {
		if filepath.Clean(tracks[i].Path) == clean {
			return tracks[i], true
		}
	}
	_, _ = fmt.Fprintf(stderr, "music-tui: track not in library: %s\n", path)
	return library.Track{}, false
}

// runTrackInfo prints a track's metadata as "Label: value" lines.
func runTrackInfo(st *store.Store, path string, stdout, stderr io.Writer) int {
	t, ok := lookupTrackByPath(st, path, stderr)
	if !ok {
		return 1
	}
	stats, _ := st.TrackPlayStats(t.ID)
	history, _ := st.TrackPlaySummary(t.ID, st.RecentPlaysLimit())
	playlists, _ := st.PlaylistsForTrack(t.ID)
	added := ""
	if !t.AddedAt.IsZero() {
		added = t.AddedAt.UTC().Format(time.RFC3339)
	}
	lastPlayed := ""
	if !stats.LastPlayedAt.IsZero() {
		lastPlayed = stats.LastPlayedAt.UTC().Format(time.RFC3339)
	}
	firstPlayed := ""
	if !history.First.IsZero() {
		firstPlayed = history.First.UTC().Format(time.RFC3339)
	}
	recentParts := make([]string, 0, len(history.Recent))
	for _, ts := range history.Recent {
		if !ts.IsZero() {
			recentParts = append(recentParts, ts.UTC().Format(time.RFC3339))
		}
	}
	recentPlays := strings.Join(recentParts, ", ")
	rows := [][2]string{
		{"Title", t.DisplayTitle()},
		{"Artist", cliTrackArtist(&t)},
		{"Album artist", library.SanitizeDisplayText(t.AlbumArtist)},
		{"Album", library.SanitizeDisplayText(t.Album)},
		{"Year", t.Year},
		{"Track", t.TrackNumber},
		{"Genre", library.SanitizeDisplayText(t.Genre)},
		{"Format", jsonTrackFormat(&t)},
		{"Duration", formatTotalDuration(t.Duration)},
		{"Size", library.FormatFileSize(t.Size)},
		{"Audio", library.FormatAudioInfo(&t)},
	}
	if rg := replayGainText(t.ReplayGainDB, t.ReplayAlbumGainDB); rg != "" {
		rows = append(rows, [2]string{"Replay gain", rg})
	}
	rows = append(rows,
		[2]string{"Rating", ratingSummary(t.Rating)},
		[2]string{"ID", t.ID},
		[2]string{"Path", t.Path},
		[2]string{"Added", added},
		[2]string{"Play count", strconv.Itoa(stats.PlayCount)},
		[2]string{"Last played", lastPlayed},
		[2]string{"First played", firstPlayed},
		[2]string{"Recent plays", recentPlays},
	)
	if ms, ok, err := st.ResumePosition(t.ID); err == nil && ok && ms > 0 {
		rows = append(rows, [2]string{"Resume at", formatClockMs(ms)})
	}
	if offMs := cliLyricsOffsetMs(st, t.ID); offMs != 0 {
		rows = append(rows, [2]string{"Lyrics offset", fmt.Sprintf("%+.1fs", float64(offMs)/1000)})
	}
	rows = append(rows, [2]string{"Playlists", strings.Join(playlists, ", ")})
	for _, r := range rows {
		_, _ = fmt.Fprintf(stdout, "%s: %s\n", r[0], r[1])
	}
	return 0
}

// trackInfoJSON is the object printed by --track-info-json.
type trackInfoJSON struct {
	ID                string   `json:"id"`
	Artist            string   `json:"artist"`
	AlbumArtist       string   `json:"album_artist"`
	Title             string   `json:"title"`
	Album             string   `json:"album"`
	Year              string   `json:"year"`
	TrackNumber       string   `json:"track_number"`
	Genre             string   `json:"genre"`
	Path              string   `json:"path"`
	Format            string   `json:"format"`
	DurationMs        int64    `json:"duration_ms"`
	SizeBytes         int64    `json:"size_bytes"`
	SampleRate        int      `json:"sample_rate"`
	Channels          int      `json:"channels"`
	BitsPerSample     int      `json:"bits_per_sample"`
	Rating            int      `json:"rating"`
	ReplayGainDB      float64  `json:"replay_gain_db"`
	ReplayAlbumGainDB float64  `json:"replay_album_gain_db"`
	AddedAt           *string  `json:"added_at"`
	PlayCount         int      `json:"play_count"`
	LastPlayedAt      *string  `json:"last_played_at"`
	FirstPlayedAt     *string  `json:"first_played_at"`
	RecentPlays       []string `json:"recent_plays"`
	ResumePositionMs  int64    `json:"resume_position_ms"`
	LyricsOffsetMs    int64    `json:"lyrics_offset_ms"`
	Playlists         []string `json:"playlists"`
}

// cliLyricsOffsetMs reads the saved lyric offset for trackID in milliseconds,
// clamped to ±30000; missing or unparsable values return 0.
func cliLyricsOffsetMs(st *store.Store, trackID string) int64 {
	raw, err := st.GetSetting(store.KeyLyricsOffsetPrefix + trackID)
	if err != nil || strings.TrimSpace(raw) == "" {
		return 0
	}
	ms, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0
	}
	if ms > 30000 {
		ms = 30000
	} else if ms < -30000 {
		ms = -30000
	}
	return ms
}

// runTrackInfoJSON prints a track's metadata as a single JSON object.
func runTrackInfoJSON(st *store.Store, path string, stdout, stderr io.Writer) int {
	t, ok := lookupTrackByPath(st, path, stderr)
	if !ok {
		return 1
	}
	stats, _ := st.TrackPlayStats(t.ID)
	lastPlayed := jsonTimePtr(stats.LastPlayedAt)
	history, _ := st.TrackPlaySummary(t.ID, st.RecentPlaysLimit())
	playlists, _ := st.PlaylistsForTrack(t.ID)
	if playlists == nil {
		playlists = make([]string, 0)
	}
	recentPlays := make([]string, 0, len(history.Recent))
	for _, ts := range history.Recent {
		if !ts.IsZero() {
			recentPlays = append(recentPlays, ts.UTC().Format(time.RFC3339))
		}
	}
	res := trackInfoJSON{
		ID:                t.ID,
		Artist:            cliTrackArtist(&t),
		AlbumArtist:       library.SanitizeDisplayText(t.AlbumArtist),
		Title:             t.DisplayTitle(),
		Album:             library.SanitizeDisplayText(t.Album),
		Year:              t.Year,
		TrackNumber:       t.TrackNumber,
		Genre:             library.SanitizeDisplayText(t.Genre),
		Path:              t.Path,
		Format:            jsonTrackFormat(&t),
		DurationMs:        t.Duration.Milliseconds(),
		SizeBytes:         t.Size,
		SampleRate:        t.SampleRate,
		Channels:          t.Channels,
		BitsPerSample:     t.BitsPerSample,
		Rating:            store.NormalizeRating(t.Rating),
		ReplayGainDB:      t.ReplayGainDB,
		ReplayAlbumGainDB: t.ReplayAlbumGainDB,
		AddedAt:           jsonTimePtr(t.AddedAt),
		PlayCount:         stats.PlayCount,
		LastPlayedAt:      lastPlayed,
		FirstPlayedAt:     jsonTimePtr(history.First),
		RecentPlays:       recentPlays,
		Playlists:         playlists,
	}
	if ms, ok, err := st.ResumePosition(t.ID); err == nil && ok && ms > 0 {
		res.ResumePositionMs = ms
	}
	res.LyricsOffsetMs = cliLyricsOffsetMs(st, t.ID)
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: track info: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// albumListGroup is one album group printed by --list-albums[-json].
type albumListGroup struct {
	Artist     string `json:"artist"`
	Album      string `json:"album"`
	Tracks     int    `json:"tracks"`
	DurationMs int64  `json:"duration_ms"`
	BestFormat string `json:"best_format"`
}

// artistListGroup is one artist group printed by --list-artists[-json].
type artistListGroup struct {
	Artist     string `json:"artist"`
	Albums     int    `json:"albums"`
	Tracks     int    `json:"tracks"`
	DurationMs int64  `json:"duration_ms"`
}

func albumListKey(artist, album string) string {
	return strings.ToLower(artist) + "\x00" + strings.ToLower(album)
}

// collectAlbumGroups aggregates tracks into album groups keyed by the same
// identity as the TUI album view (album artist falling back to artist, plus
// album, case-insensitive), preserving the order of tracks.  BestFormat is
// the highest-quality member format.
func collectAlbumGroups(tracks []library.Track) []albumListGroup {
	out := make([]albumListGroup, 0)
	index := map[string]int{}
	quality := make([]int, 0)
	for i := range tracks {
		tr := &tracks[i]
		artist := library.SanitizeDisplayText(tr.AlbumArtist)
		if artist == "" {
			artist = cliTrackArtist(tr)
		}
		album := library.SanitizeDisplayText(tr.Album)
		key := albumListKey(artist, album)
		q := library.QualityOf(tr.Format())
		if j, ok := index[key]; ok {
			out[j].Tracks++
			out[j].DurationMs += tr.Duration.Milliseconds()
			if q > quality[j] {
				quality[j] = q
				out[j].BestFormat = jsonTrackFormat(tr)
			}
			continue
		}
		index[key] = len(out)
		quality = append(quality, q)
		out = append(out, albumListGroup{
			Artist:     artist,
			Album:      album,
			Tracks:     1,
			DurationMs: tr.Duration.Milliseconds(),
			BestFormat: jsonTrackFormat(tr),
		})
	}
	return out
}

// collectArtistGroups aggregates tracks by artist (falling back to album
// artist) and records the distinct album count.
func collectArtistGroups(tracks []library.Track) []artistListGroup {
	out := make([]artistListGroup, 0)
	index := map[string]int{}
	seenAlbums := make([]map[string]struct{}, 0)
	for i := range tracks {
		tr := &tracks[i]
		name := cliTrackArtist(tr)
		key := strings.ToLower(name)
		album := strings.ToLower(library.SanitizeDisplayText(tr.Album))
		if j, ok := index[key]; ok {
			out[j].Tracks++
			out[j].DurationMs += tr.Duration.Milliseconds()
			if album != "" {
				if _, dup := seenAlbums[j][album]; !dup {
					seenAlbums[j][album] = struct{}{}
					out[j].Albums++
				}
			}
			continue
		}
		index[key] = len(out)
		set := map[string]struct{}{}
		albums := 0
		if album != "" {
			set[album] = struct{}{}
			albums = 1
		}
		seenAlbums = append(seenAlbums, set)
		out = append(out, artistListGroup{
			Artist:     name,
			Albums:     albums,
			Tracks:     1,
			DurationMs: tr.Duration.Milliseconds(),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Artist) < strings.ToLower(out[j].Artist)
	})
	return out
}

// filterAlbumGroups keeps the album groups whose artist or album match the
// shared substring query grammar.
func filterAlbumGroups(groups []albumListGroup, query string) []albumListGroup {
	if strings.TrimSpace(query) == "" {
		return groups
	}
	out := make([]albumListGroup, 0, len(groups))
	for _, g := range groups {
		if library.MatchSubstringTerms([]string{g.Artist, g.Album}, query) {
			out = append(out, g)
		}
	}
	return out
}

// filterArtistGroups keeps the artist groups whose artist name or any member
// album name matches the shared substring query grammar.
func filterArtistGroups(groups []artistListGroup, tracks []library.Track, query string) []artistListGroup {
	if strings.TrimSpace(query) == "" {
		return groups
	}
	albumsByArtist := map[string][]string{}
	for i := range tracks {
		name := strings.ToLower(cliTrackArtist(&tracks[i]))
		album := library.SanitizeDisplayText(tracks[i].Album)
		if album != "" {
			albumsByArtist[name] = append(albumsByArtist[name], album)
		}
	}
	out := make([]artistListGroup, 0, len(groups))
	for _, g := range groups {
		fields := append([]string{g.Artist}, albumsByArtist[strings.ToLower(g.Artist)]...)
		if library.MatchSubstringTerms(fields, query) {
			out = append(out, g)
		}
	}
	return out
}

// sortAlbumGroups sorts album groups in place by the requested field; ties
// keep the original order.
func sortAlbumGroups(groups []albumListGroup, sortBy string) {
	defer func() { reverseIfSortDesc(groups) }()
	switch strings.TrimSpace(sortBy) {
	case "artist":
		sort.SliceStable(groups, func(i, j int) bool {
			ai, aj := strings.ToLower(groups[i].Artist), strings.ToLower(groups[j].Artist)
			if ai != aj {
				return ai < aj
			}
			return strings.ToLower(groups[i].Album) < strings.ToLower(groups[j].Album)
		})
	case "album":
		sort.SliceStable(groups, func(i, j int) bool {
			ai, aj := strings.ToLower(groups[i].Album), strings.ToLower(groups[j].Album)
			if ai != aj {
				return ai < aj
			}
			return strings.ToLower(groups[i].Artist) < strings.ToLower(groups[j].Artist)
		})
	case "tracks":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].Tracks > groups[j].Tracks })
	case "duration":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].DurationMs > groups[j].DurationMs })
	}
}

// sortArtistGroups sorts artist groups in place by the requested field; ties
// keep the original order.
func sortArtistGroups(groups []artistListGroup, sortBy string) {
	defer func() { reverseIfSortDesc(groups) }()
	switch strings.TrimSpace(sortBy) {
	case "name":
		sort.SliceStable(groups, func(i, j int) bool {
			return strings.ToLower(groups[i].Artist) < strings.ToLower(groups[j].Artist)
		})
	case "albums":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].Albums > groups[j].Albums })
	case "tracks":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].Tracks > groups[j].Tracks })
	case "duration":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].DurationMs > groups[j].DurationMs })
	}
}

func applyLimitAlbums(groups []albumListGroup, limit int) []albumListGroup {
	if limit > 0 && limit < len(groups) {
		return groups[:limit]
	}
	return groups
}

func applyLimitArtists(groups []artistListGroup, limit int) []artistListGroup {
	if limit > 0 && limit < len(groups) {
		return groups[:limit]
	}
	return groups
}

func loadAlbumListGroups(st *store.Store, query, sortBy string, limit int) ([]albumListGroup, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	groups := filterAlbumGroups(collectAlbumGroups(tracks), query)
	sortAlbumGroups(groups, sortBy)
	return applyLimitAlbums(groups, limit), nil
}

func loadArtistListGroups(st *store.Store, query, sortBy string, limit int) ([]artistListGroup, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	groups := collectArtistGroups(tracks)
	groups = filterArtistGroups(groups, tracks, query)
	sortArtistGroups(groups, sortBy)
	return applyLimitArtists(groups, limit), nil
}

// runListAlbums prints one tab-separated album group per line followed by
// "<N> albums".
func runListAlbums(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, err := loadAlbumListGroups(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list albums: %v\n", err)
		return 1
	}
	for _, g := range groups {
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%d\t%d\t%s\n", g.Artist, g.Album, g.Tracks, g.DurationMs, g.BestFormat)
	}
	_, _ = fmt.Fprintf(stdout, "%d albums\n", len(groups))
	return 0
}

// runListAlbumsJSON prints the album groups as a JSON array ([] when empty).
func runListAlbumsJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, err := loadAlbumListGroups(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list albums: %v\n", err)
		return 1
	}
	if groups == nil {
		groups = []albumListGroup{}
	}
	data, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list albums: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runListArtists prints one tab-separated artist group per line followed by
// "<N> artists".
func runListArtists(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, err := loadArtistListGroups(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list artists: %v\n", err)
		return 1
	}
	for _, g := range groups {
		_, _ = fmt.Fprintf(stdout, "%s\t%d\t%d\t%d\n", g.Artist, g.Albums, g.Tracks, g.DurationMs)
	}
	_, _ = fmt.Fprintf(stdout, "%d artists\n", len(groups))
	return 0
}

// runListArtistsJSON prints the artist groups as a JSON array ([]).
func runListArtistsJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, err := loadArtistListGroups(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list artists: %v\n", err)
		return 1
	}
	out := make([]artistListGroup, 0, len(groups))
	out = append(out, groups...)
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list artists: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// exportGroupsDir resolves the destination directory for group exports: the
// explicit dir when non-empty, otherwise <data dir>/exports (or the temp
// directory fallback).
func exportGroupsDir(dir string) string {
	if strings.TrimSpace(dir) == "" {
		if d, err := store.DataDir(); err == nil {
			dir = filepath.Join(d, "exports")
		} else {
			dir = filepath.Join(os.TempDir(), "exports")
		}
	}
	return filepath.Clean(strings.TrimSpace(dir))
}

// formatTrackList renders tracks in the same bytes writeTrackList writes for
// the given csv/absolute settings.
func formatTrackList(tracks []library.Track, absolute, csv bool) string {
	if csv {
		return formatTracksCSV(tracks)
	}
	if absolute {
		tracks = absoluteTrackPaths(tracks)
	}
	return library.FormatM3U(tracks)
}

// writeGroupExportDir writes one file per named track list into dir.  When the
// base-name target already exists with identical bytes it is reused (no new
// copy); otherwise unique "-N" suffixes keep existing files from being
// overwritten.  Tracks are written as M3U (or CSV with the shared header when
// csv is true).
func writeGroupExportDir(dir string, names []string, tracks [][]library.Track, absolute, csv bool, _ string) error {
	for i := range names {
		ext := ".m3u"
		if csv {
			ext = ".csv"
		}
		data := []byte(formatTrackList(tracks[i], absolute, csv))
		base := filepath.Join(dir, library.SanitizeFilename(names[i])+ext)
		if existing, err := os.ReadFile(base); err == nil && string(existing) == string(data) {
			continue
		}
		path := uniqueCLIExportPath(base)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// albumGroupExportName returns the export base name for an album group:
// "<artist> - <album>", using "Unknown Album" when the album is blank.
func albumGroupExportName(g albumListGroup) string {
	album := g.Album
	if album == "" {
		album = "Unknown Album"
	}
	return g.Artist + " - " + album
}

// albumGroupTracks returns the tracks of album group g in library order.
func albumGroupTracks(tracks []library.Track, g albumListGroup) []library.Track {
	key := albumListKey(g.Artist, g.Album)
	out := make([]library.Track, 0, g.Tracks)
	for i := range tracks {
		tr := &tracks[i]
		artist := library.SanitizeDisplayText(tr.AlbumArtist)
		if artist == "" {
			artist = cliTrackArtist(tr)
		}
		if albumListKey(artist, library.SanitizeDisplayText(tr.Album)) == key {
			out = append(out, *tr)
		}
	}
	return out
}

// runExportAlbumGroups writes one M3U (or CSV) file per album group into
// dir, honoring query, sortBy and limit.
func runExportAlbumGroups(st *store.Store, dir, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export albums: %v\n", err)
		return 1
	}
	groups := filterAlbumGroups(collectAlbumGroups(tracks), query)
	sortAlbumGroups(groups, sortBy)
	groups = applyLimitAlbums(groups, limit)
	dir = exportGroupsDir(dir)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d albums to %s\n", len(groups), dir)
		return 0
	}
	names := make([]string, len(groups))
	lists := make([][]library.Track, len(groups))
	for i, g := range groups {
		names[i] = albumGroupExportName(g)
		lists[i] = albumGroupTracks(tracks, g)
	}
	if err := writeGroupExportDir(dir, names, lists, absolute, csv, "albums"); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export albums: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d albums to %s\n", len(groups), dir)
	return 0
}

// artistGroupTracks returns the tracks of the artist group named artist in
// library order (artist falling back to album artist).
func artistGroupTracks(tracks []library.Track, artist string) []library.Track {
	key := strings.ToLower(artist)
	out := make([]library.Track, 0)
	for i := range tracks {
		if strings.ToLower(cliTrackArtist(&tracks[i])) == key {
			out = append(out, tracks[i])
		}
	}
	return out
}

// runExportArtistGroups writes one M3U (or CSV) file per artist group into
// dir, honoring query, sortBy and limit.
func runExportArtistGroups(st *store.Store, dir, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export artists: %v\n", err)
		return 1
	}
	groups := collectArtistGroups(tracks)
	groups = filterArtistGroups(groups, tracks, query)
	sortArtistGroups(groups, sortBy)
	groups = applyLimitArtists(groups, limit)
	dir = exportGroupsDir(dir)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d artists to %s\n", len(groups), dir)
		return 0
	}
	names := make([]string, len(groups))
	lists := make([][]library.Track, len(groups))
	for i, g := range groups {
		names[i] = g.Artist
		lists[i] = artistGroupTracks(tracks, g.Artist)
	}
	if err := writeGroupExportDir(dir, names, lists, absolute, csv, "artists"); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export artists: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d artists to %s\n", len(groups), dir)
	return 0
}

// genreListGroup is one genre group printed by --list-genres[-json].
type genreListGroup struct {
	Genre      string `json:"genre"`
	Artists    int    `json:"artists"`
	Tracks     int    `json:"tracks"`
	DurationMs int64  `json:"duration_ms"`
	BestFormat string `json:"best_format"`
}

// collectGenreGroups aggregates tracks by cleaned genre label (case-insensitive
// merge, blank genres skipped), preserving the first-seen label spelling and
// the order of tracks.  Artists counts distinct artists (fallback album artist)
// and BestFormat is the highest-quality member format.
func collectGenreGroups(tracks []library.Track) []genreListGroup {
	out := make([]genreListGroup, 0)
	index := map[string]int{}
	quality := make([]int, 0)
	artists := make([]map[string]struct{}, 0)
	for i := range tracks {
		tr := &tracks[i]
		label := library.SanitizeDisplayText(tr.Genre)
		if label == "" {
			continue
		}
		key := strings.ToLower(label)
		q := library.QualityOf(tr.Format())
		artistKey := strings.ToLower(cliTrackArtist(tr))
		if j, ok := index[key]; ok {
			out[j].Tracks++
			out[j].DurationMs += tr.Duration.Milliseconds()
			if q > quality[j] {
				quality[j] = q
				out[j].BestFormat = jsonTrackFormat(tr)
			}
			if artistKey != "" {
				if _, dup := artists[j][artistKey]; !dup {
					artists[j][artistKey] = struct{}{}
					out[j].Artists++
				}
			}
			continue
		}
		index[key] = len(out)
		quality = append(quality, q)
		set := map[string]struct{}{}
		artistCount := 0
		if artistKey != "" {
			set[artistKey] = struct{}{}
			artistCount = 1
		}
		artists = append(artists, set)
		out = append(out, genreListGroup{
			Genre:      label,
			Artists:    artistCount,
			Tracks:     1,
			DurationMs: tr.Duration.Milliseconds(),
			BestFormat: jsonTrackFormat(tr),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Genre) < strings.ToLower(out[j].Genre)
	})
	return out
}

// filterGenreGroups keeps the genre groups whose genre label or any member
// artist name matches the shared substring query grammar.
func filterGenreGroups(groups []genreListGroup, tracks []library.Track, query string) []genreListGroup {
	if strings.TrimSpace(query) == "" {
		return groups
	}
	artistsByGenre := map[string][]string{}
	for i := range tracks {
		label := strings.ToLower(library.SanitizeDisplayText(tracks[i].Genre))
		if label == "" {
			continue
		}
		if a := cliTrackArtist(&tracks[i]); a != "" {
			artistsByGenre[label] = append(artistsByGenre[label], a)
		}
	}
	out := make([]genreListGroup, 0, len(groups))
	for _, g := range groups {
		fields := append([]string{g.Genre}, artistsByGenre[strings.ToLower(g.Genre)]...)
		if library.MatchSubstringTerms(fields, query) {
			out = append(out, g)
		}
	}
	return out
}

// sortGenreGroups sorts genre groups in place by the requested field; ties
// keep the original (genre-name) order.
func sortGenreGroups(groups []genreListGroup, sortBy string) {
	defer func() { reverseIfSortDesc(groups) }()
	switch strings.TrimSpace(sortBy) {
	case "name":
		sort.SliceStable(groups, func(i, j int) bool {
			return strings.ToLower(groups[i].Genre) < strings.ToLower(groups[j].Genre)
		})
	case "artists":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].Artists > groups[j].Artists })
	case "tracks":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].Tracks > groups[j].Tracks })
	case "duration":
		sort.SliceStable(groups, func(i, j int) bool { return groups[i].DurationMs > groups[j].DurationMs })
	}
}

func applyLimitGenres(groups []genreListGroup, limit int) []genreListGroup {
	if limit > 0 && limit < len(groups) {
		return groups[:limit]
	}
	return groups
}

func loadGenreListGroups(st *store.Store, query, sortBy string, limit int) ([]genreListGroup, []library.Track, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, nil, err
	}
	groups := collectGenreGroups(tracks)
	groups = filterGenreGroups(groups, tracks, query)
	sortGenreGroups(groups, sortBy)
	return applyLimitGenres(groups, limit), tracks, nil
}

// runListGenres prints one tab-separated genre group per line followed by
// "<N> genres".
func runListGenres(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, _, err := loadGenreListGroups(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list genres: %v\n", err)
		return 1
	}
	for _, g := range groups {
		_, _ = fmt.Fprintf(stdout, "%s\t%d\t%d\t%d\t%s\n", g.Genre, g.Artists, g.Tracks, g.DurationMs, g.BestFormat)
	}
	_, _ = fmt.Fprintf(stdout, "%d genres\n", len(groups))
	return 0
}

// runListGenresJSON prints the genre groups as a JSON array ([] when empty).
func runListGenresJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, _, err := loadGenreListGroups(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list genres: %v\n", err)
		return 1
	}
	if groups == nil {
		groups = []genreListGroup{}
	}
	data, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list genres: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// genreGroupTracks returns the tracks whose genre merges into label.
func genreGroupTracks(tracks []library.Track, label string) []library.Track {
	key := strings.ToLower(label)
	out := make([]library.Track, 0)
	for i := range tracks {
		if strings.ToLower(library.SanitizeDisplayText(tracks[i].Genre)) == key {
			out = append(out, tracks[i])
		}
	}
	return out
}

// runExportGenreGroups writes one M3U (or CSV) file per genre group into
// dir using the cleaned genre label as the file base name.
func runExportGenreGroups(st *store.Store, dir, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	groups, tracks, err := loadGenreListGroups(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export genres: %v\n", err)
		return 1
	}
	dir = exportGroupsDir(dir)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d genres to %s\n", len(groups), dir)
		return 0
	}
	names := make([]string, len(groups))
	lists := make([][]library.Track, len(groups))
	for i, g := range groups {
		names[i] = g.Genre
		lists[i] = genreGroupTracks(tracks, g.Genre)
	}
	if err := writeGroupExportDir(dir, names, lists, absolute, csv, "genres"); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export genres: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d genres to %s\n", len(groups), dir)
	return 0
}

// runSync performs an incremental library sync of dir and prints a one-line
// summary.  A missing or non-directory root fails without touching the
// database.  Non-fatal parse errors are reported as warnings and the sync
// still exits 0.
func runSync(st *store.Store, dir string, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		added, updated, removed, syncErr, ok := previewSyncLibraryCore(st, dir, stderr)
		if !ok {
			return 1
		}
		if syncErr != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: sync warning: %v\n", syncErr)
		}
		_, _ = fmt.Fprintf(stdout, "Would sync: %d added, %d updated, %d removed\n", added, updated, removed)
		return 0
	}
	added, updated, removed, syncErr, ok := syncLibraryCore(st, dir, stderr)
	if !ok {
		return 1
	}
	if syncErr != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync warning: %v\n", syncErr)
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Synced %d tracks (%d added, %d updated, %d removed)\n", len(tracks), added, updated, removed)
	return 0
}

// syncLibraryCore validates dir and runs one incremental sync.  ok is false
// when the directory is invalid or the sync could not run (already reported
// on stderr); syncErr is the first non-fatal scan error, if any.
func syncLibraryCore(st *store.Store, dir string, stderr io.Writer) (added, updated, deleted int, syncErr error, ok bool) {
	info, err := os.Stat(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %v\n", err)
		return 0, 0, 0, nil, false
	}
	if !info.IsDir() {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %s is not a directory\n", dir)
		return 0, 0, 0, nil, false
	}
	coverDir, _ := store.CoverCacheDir()
	added, updated, deleted, syncErr = store.SyncDir(context.Background(), dir, st, coverDir, nil)
	return added, updated, deleted, syncErr, true
}

// previewSyncLibraryCore validates dir and reports what a sync would change
// without parsing audio files or writing to the database.
func previewSyncLibraryCore(st *store.Store, dir string, stderr io.Writer) (added, updated, deleted int, syncErr error, ok bool) {
	info, err := os.Stat(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %v\n", err)
		return 0, 0, 0, nil, false
	}
	if !info.IsDir() {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %s is not a directory\n", dir)
		return 0, 0, 0, nil, false
	}
	added, updated, deleted, syncErr = store.PreviewSyncDir(context.Background(), dir, st)
	return added, updated, deleted, syncErr, true
}

// syncJSONResult is the JSON shape printed by --sync-json.
type syncJSONResult struct {
	Added   int     `json:"added"`
	Updated int     `json:"updated"`
	Deleted int     `json:"deleted"`
	Error   *string `json:"error"`
}

// runSyncJSON runs the same incremental sync as --sync and prints the counts
// as a single JSON object.  Fatal directory errors exit 1 with no JSON.
func runSyncJSON(st *store.Store, dir string, stdout, stderr io.Writer) int {
	added, updated, deleted, syncErr, ok := syncLibraryCore(st, dir, stderr)
	if !ok {
		return 1
	}
	res := syncJSONResult{Added: added, Updated: updated, Deleted: deleted}
	if syncErr != nil {
		msg := syncErr.Error()
		res.Error = &msg
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// cliTrackArtist returns the sanitised artist label used in CLI listings,
// falling back to the album artist when the track has none.

// applyLimit keeps the first limit tracks; a non-positive limit keeps all.
func applyLimit(tracks []library.Track, limit int) []library.Track {
	if limit > 0 && limit < len(tracks) {
		return tracks[:limit]
	}
	return tracks
}

// sortTracksByField sorts tracks in place by the shared library sort field;
// a blank field keeps the original order.  The "plays" field reads the cached
// play counts loaded from the active database for this invocation.
func sortTracksByField(tracks []library.Track, sortBy string) {
	if field := strings.TrimSpace(sortBy); field != "" {
		order := library.ParseSortOrder(field)
		var plays map[string]library.PlaySortStats
		if order == library.SortPlayCount || order == library.SortLastPlayed {
			plays = cachedPlayCounts
		}
		sortTracksWithPlays(tracks, order, plays)
	}
}
