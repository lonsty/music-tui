package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Listening statistics overlay ──────────────────────────────────────────────

// listeningStatsLoadedMsg carries the raw play-log rows and library tracks
// fetched from the store for the listening-statistics overlay.  The overlay
// aggregates them in memory so a search filter can re-aggregate without
// touching the database again.
type listeningStatsLoadedMsg struct {
	rows   []store.PlayHistoryEntry
	tracks []library.Track
	err    error
}

// cmdLoadListeningStats loads the play-log rows and library tracks from the
// store.
func (a *App) cmdLoadListeningStats() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return listeningStatsLoadedMsg{}
		}
		rows, err := a.st.PlayLogRows()
		if err != nil {
			return listeningStatsLoadedMsg{err: err}
		}
		tracks, err := a.st.AllTracks()
		if err != nil {
			return listeningStatsLoadedMsg{err: err}
		}
		return listeningStatsLoadedMsg{rows: rows, tracks: tracks}
	}
}

// listeningStatsFilterVisible reports whether a listening-statistics filter is
// active.
func (a *App) listeningStatsFilterVisible() bool {
	return a.lsQuery != "" || a.lsFavoritesOnly
}

// listeningStatsSearchScope reports whether the shared search input currently
// drives the listening-statistics filter.
func (a *App) listeningStatsSearchScope() bool {
	return a.activeOvl == overlayListeningStatsSearch
}

// windowPresets are the day windows cycled by the window keys of the recent,
// most-played and listening-statistics overlays; 0 means all time.
var windowPresets = []int{0, 1, 7, 30, 90, 365}

// cycleWindowPreset returns the preset after cur in windowPresets (cur not
// found starts again at the first preset).
func cycleWindowPreset(cur int) int {
	for i, d := range windowPresets {
		if d == cur {
			return windowPresets[(i+1)%len(windowPresets)]
		}
	}
	return windowPresets[0]
}

// listeningStatsNow returns the current time for the overlay's days window;
// tests override it.
var listeningStatsNow = time.Now

// listeningStatsVisibleRows returns the loaded play-log snapshot restricted
// to the active day window (lsDays).
func (a *App) listeningStatsVisibleRows() []store.PlayHistoryEntry {
	return store.FilterPlayLogDays(a.lsRows, listeningStatsNow(), a.lsDays)
}

// listeningStatsTopPresets lists the selectable listening-stats ranking caps.
var listeningStatsTopPresets = [...]int{5, 10, 20, 50}

// listeningStatsTopLimit returns the effective Top-N cap for the rankings:
// the instance value when set (restored from listening_stats_top_limit), else
// the default 5.
func (a *App) listeningStatsTopLimit() int {
	if a.lsTopLimit <= 0 {
		return store.ListeningStatsTopLimit
	}
	return store.ParseListeningStatsTopLimit(strconv.Itoa(a.lsTopLimit))
}

// cycleListeningStatsTopLimit advances the ranking cap to the next preset
// (wrapping back to 5), persists it to listening_stats_top_limit, shows a
// status message and re-aggregates the overlay when data is loaded.
func (a *App) cycleListeningStatsTopLimit(now time.Time) tea.Cmd {
	cur := a.listeningStatsTopLimit()
	next := listeningStatsTopPresets[0]
	for i, p := range listeningStatsTopPresets {
		if p == cur {
			next = listeningStatsTopPresets[(i+1)%len(listeningStatsTopPresets)]
			break
		}
	}
	a.lsTopLimit = next
	a.saveSetting(store.KeyListeningStatsTopLimit, strconv.Itoa(next))
	a.statusMsg = fmt.Sprintf(T("ls_top_limit_status"), next)
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	if a.lsLoaded {
		a.recomputeListeningStats()
		a.clampListeningStatsCursor()
	}
	return nil
}

// recomputeListeningStats re-aggregates the loaded play log for lsQuery and
// the active day window, then clamps the cursor to the top-track list.
func (a *App) recomputeListeningStats() {
	rows := a.listeningStatsVisibleRows()
	lookup := a.playCountLookupForQuery(a.lsQuery)
	a.lsStats = store.AggregateListeningStatsWithPlaysTop(rows, a.listeningStatsFilteredTracks(), a.lsQuery, 0, a.listeningStatsTopLimit(), lookup)
	a.clampListeningStatsCursor()
}

// listeningStatsFilteredTracks returns the library snapshot used for
// aggregation and group actions: the whole loaded snapshot, or only favorite
// tracks while the favorites-only filter is active (non-favorite play-log rows
// then resolve to no track and drop out of every aggregate).
func (a *App) listeningStatsFilteredTracks() []library.Track {
	if !a.lsFavoritesOnly {
		return a.lsTracks
	}
	out := make([]library.Track, 0, len(a.lsTracks))
	for i := range a.lsTracks {
		if a.favoriteID(a.lsTracks[i].ID) {
			out = append(out, a.lsTracks[i])
		}
	}
	return out
}

// toggleListeningStatsFavoritesOnly flips the listening-statistics favorites-
// only filter, recomputes the statistics and reports the state in the status
// bar.
func (a *App) toggleListeningStatsFavoritesOnly() {
	on := !a.lsFavoritesOnly
	a.lsFavoritesOnly = on
	a.saveSetting(store.KeyListeningStatsFavoritesOnly, sortDescValue(on))
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.keepListeningStatsCursorVisible()
	if on {
		a.statusMsg = T("favorites_only_on")
	} else {
		a.statusMsg = T("favorites_only_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// cycleListeningStatsWindow advances lsDays through the window presets and
// recomputes the statistics; cursor and scroll reset to the top.
func (a *App) cycleListeningStatsWindow() {
	a.lsDays = cycleWindowPreset(a.lsDays)
	a.saveSetting(store.KeyListeningStatsDays, windowDaysValue(a.lsDays))
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.keepListeningStatsCursorVisible()
}

// applyListeningStatsFilter rebuilds the aggregate from the shared search
// input.
func (a *App) applyListeningStatsFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	a.ensurePlayCountsForQuery(raw)
	if raw == a.lsQuery {
		return
	}
	a.lsQuery = raw
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.keepListeningStatsCursorVisible()
}

// clearListeningStatsFilter clears the active listening-statistics filter
// layer: the search query first (keeping favorites-only active), otherwise
// the favorites-only filter.
func (a *App) clearListeningStatsFilter() {
	switch {
	case a.lsQuery != "":
		a.lsQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.recomputeListeningStats()
		a.lsCursor = 0
		a.ovlScrollRow = 0
		a.keepListeningStatsCursorVisible()
	case a.lsFavoritesOnly:
		a.lsFavoritesOnly = false
		a.saveSetting(store.KeyListeningStatsFavoritesOnly, sortDescValue(false))
		a.recomputeListeningStats()
		a.lsCursor = 0
		a.ovlScrollRow = 0
		a.keepListeningStatsCursorVisible()
	}
}

// openListeningStatsOverlay shows the listening-statistics overlay; the data
// is refreshed asynchronously by cmdLoadListeningStats.
func (a *App) openListeningStatsOverlay() {
	a.activeOvl = overlayListeningStats
	a.ovlScrollRow = 0
	a.lsCursor = 0
	// lsDays keeps its persisted preset; the statistics are recomputed for
	// the window each time the overlay data loads or is filtered.
	a.undoPlayLog = nil
}

// listeningStatsTopLen returns the number of selectable top-track rows.
func (a *App) listeningStatsTopLen() int {
	return len(a.lsStats.TopTracks)
}

// listeningStatsTopAt returns the top-track row at pos, if in range.
func (a *App) listeningStatsTopAt(pos int) (store.ListeningStatsTopTrack, bool) {
	if pos < 0 || pos >= len(a.lsStats.TopTracks) {
		return store.ListeningStatsTopTrack{}, false
	}
	return a.lsStats.TopTracks[pos], true
}

// listeningStatsSelectableLen returns the number of selectable rows across
// the Top tracks, Top artists, Top albums and Top genres sections.
func (a *App) listeningStatsSelectableLen() int {
	return len(a.lsStats.TopTracks) + len(a.lsStats.TopArtists) + len(a.lsStats.TopAlbums) + len(a.lsStats.TopGenres)
}

// clampListeningStatsCursor keeps lsCursor inside the selectable range.
func (a *App) clampListeningStatsCursor() {
	n := a.listeningStatsSelectableLen()
	if a.lsCursor >= n {
		a.lsCursor = n - 1
	}
	if a.lsCursor < 0 {
		a.lsCursor = 0
	}
}

// listeningStatsHeaderRows returns the number of body rows rendered above the
// "Top tracks" rows (5 summary lines: total plays, total time, busiest day,
// current streak, longest streak; then the "By day" heading, one row per day
// and the "Top tracks" heading).  It mirrors renderListeningStatsOverlay and
// is used to keep the selected top row visible in the scrollable viewport.
// An empty log renders no header rows.
func (a *App) listeningStatsHeaderRows() int {
	if a.lsStats.TotalPlays == 0 {
		return 0
	}
	return 5 + 1 + len(a.lsStats.Days) + listeningStatsWeekdayRows(a.lsStats) + listeningStatsHourRows(a.lsStats) + 1
}

// listeningStatsWeekdayRows returns the body rows of the "By weekday"
// section: heading plus played weekday rows, or 0 when none played.
func listeningStatsWeekdayRows(stats store.ListeningStats) int {
	n := len(listeningStatsWeekdayEntries(stats))
	if n == 0 {
		return 0
	}
	return 1 + n
}

// listeningStatsHourRows returns the body rows of the "By hour" section:
// heading plus played hour rows, or 0 when none played.
func listeningStatsHourRows(stats store.ListeningStats) int {
	n := len(listeningStatsHourEntries(stats))
	if n == 0 {
		return 0
	}
	return 1 + n
}

// rows: the "Top artists" heading plus one row per ranked artist.
func (a *App) listeningStatsArtistRows() int {
	return listeningStatsSectionRows(len(a.lsStats.TopArtists))
}

// listeningStatsAlbumRows returns the body rows rendered after the artist
// rows: the "Top albums" heading plus one row per ranked album.
func (a *App) listeningStatsAlbumRows() int {
	return listeningStatsSectionRows(len(a.lsStats.TopAlbums))
}

// listeningStatsGenreRows returns the body rows rendered after the album
// rows: the "Top genres" heading plus one row per ranked genre.
func (a *App) listeningStatsGenreRows() int {
	return listeningStatsSectionRows(len(a.lsStats.TopGenres))
}

// listeningStatsSectionRows returns 1 heading row plus n entries, or 0 when
// the section is empty.
func listeningStatsSectionRows(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + n
}

// listeningStatsCursorBodyRow returns the body row index of the linear
// selectable row lsCursor, including the section headings rendered before it.
// It mirrors renderListeningStatsOverlay's row layout.
func (a *App) listeningStatsCursorBodyRow() int {
	row := a.listeningStatsHeaderRows()
	nTracks := len(a.lsStats.TopTracks)
	if a.lsCursor < nTracks {
		return row + a.lsCursor
	}
	row += nTracks
	idx := a.lsCursor - nTracks
	nArtists := len(a.lsStats.TopArtists)
	if idx < nArtists {
		if nArtists > 0 {
			row++ // "Top artists" heading
		}
		return row + idx
	}
	row += a.listeningStatsArtistRows()
	idx -= nArtists
	nAlbums := len(a.lsStats.TopAlbums)
	if nAlbums > 0 {
		row++ // "Top albums" heading
	}
	if idx < nAlbums {
		return row + idx
	}
	row += nAlbums
	idx -= nAlbums
	if len(a.lsStats.TopGenres) > 0 {
		row++ // "Top genres" heading
	}
	return row + idx
}

// keepListeningStatsCursorVisible scrolls the overlay body so the selected
// row (top track or artist/album group row) stays inside the visible window.
func (a *App) keepListeningStatsCursorVisible() {
	bodyAvail := a.overlayBodyAvail()
	if bodyAvail < 1 {
		bodyAvail = 1
	}
	row := a.listeningStatsCursorBodyRow()
	if row < a.ovlScrollRow {
		a.ovlScrollRow = row
		return
	}
	if row >= a.ovlScrollRow+bodyAvail {
		a.ovlScrollRow = row - bodyAvail + 1
	}
	if maxOffset := a.listeningStatsTotalRows() - bodyAvail; a.ovlScrollRow > maxOffset {
		a.ovlScrollRow = maxOffset
	}
	if a.ovlScrollRow < 0 {
		a.ovlScrollRow = 0
	}
}

// listeningStatsTotalRows returns the logical body row count of the overlay.
func (a *App) listeningStatsTotalRows() int {
	if a.lsStats.TotalPlays == 0 {
		return 0
	}
	return a.listeningStatsHeaderRows() + len(a.lsStats.TopTracks) + a.listeningStatsArtistRows() + a.listeningStatsAlbumRows() + a.listeningStatsGenreRows()
}

// handleListeningStatsKey is the test-facing entry point for the overlay.
func (a *App) handleListeningStatsKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayListeningStats, scopeGlobal}, msg, a.handleListeningStatsAction)
}

// handleListeningStatsAction handles listening-statistics overlay actions.
func (a *App) handleListeningStatsAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionListeningStatsClose, actionCancel:
		a.closeOverlay()
	case actionClearFilter:
		a.clearListeningStatsFilter()
	case actionNavDown:
		if a.lsCursor < a.listeningStatsSelectableLen()-1 {
			a.lsCursor++
			a.keepListeningStatsCursorVisible()
		}
	case actionNavUp:
		if a.lsCursor > 0 {
			a.lsCursor--
			a.keepListeningStatsCursorVisible()
		}
	case actionNavTop:
		a.lsCursor = 0
		a.keepListeningStatsCursorVisible()
	case actionNavBottom:
		if n := a.listeningStatsSelectableLen(); n > 0 {
			a.lsCursor = n - 1
			a.keepListeningStatsCursorVisible()
		}
	case actionNavPageDown:
		a.scrollOverlay(a.overlayBodyAvail())
	case actionNavPageUp:
		a.scrollOverlay(-a.overlayBodyAvail())
	case actionListeningStatsPlaySel:
		if grp, ok := a.listeningStatsCursorGroup(); ok {
			tracks := a.listeningStatsGroupTracks(grp)
			if len(tracks) == 0 {
				return nil
			}
			a.closeOverlay()
			return func() tea.Msg { return playlistPlayMsg{tracks: tracks, startPos: 0} }
		}
		tr, ok := a.listeningStatsTopAt(a.lsCursor)
		if !ok || a.findTrackByID(tr.ID) == nil {
			return nil
		}
		a.closeOverlay()
		return a.cmdPlayTrackByID(tr.ID)
	case actionListeningStatsQAppend, actionListeningStatsQInsert:
		if grp, ok := a.listeningStatsCursorGroup(); ok {
			return a.listeningStatsEnqueueGroup(grp, action == actionListeningStatsQInsert)
		}
		tr, ok := a.listeningStatsTopAt(a.lsCursor)
		if !ok {
			return nil
		}
		track := a.findTrackByID(tr.ID)
		if track == nil {
			return nil
		}
		a.enqueueTrackFeedback(*track, action == actionListeningStatsQInsert)
	case actionQueueAppendVisible:
		tracks := store.ListeningStatsTracksWithPlays(a.listeningStatsVisibleRows(), a.listeningStatsFilteredTracks(), a.lsQuery, a.playCountLookupForQuery(a.lsQuery))
		a.appendVisibleTracksToQueue(tracks)
	case actionListeningStatsExport:
		if grp, ok := a.listeningStatsCursorGroup(); ok {
			return a.cmdExportTracks(listeningStatsGroupExportName(grp), a.listeningStatsGroupTracks(grp))
		}
		tracks := store.ListeningStatsTracksWithPlays(a.listeningStatsVisibleRows(), a.listeningStatsFilteredTracks(), a.lsQuery, a.playCountLookupForQuery(a.lsQuery))
		return a.cmdExportTracks(T("listening_title"), tracks)
	case actionListeningStatsExportArtists:
		tracks := store.ListeningStatsArtistTracksWithPlaysTop(a.listeningStatsVisibleRows(), a.listeningStatsFilteredTracks(), a.lsQuery, a.listeningStatsTopLimit(), a.playCountLookupForQuery(a.lsQuery))
		return a.cmdExportTracks(T("listening_artists_export_name"), tracks)
	case actionListeningStatsSavePlaylist:
		if grp, ok := a.listeningStatsCursorGroup(); ok {
			return a.saveVisiblePlaylist(listeningStatsGroupExportName(grp), a.listeningStatsGroupTracks(grp), "listening_empty")
		}
		tracks := store.ListeningStatsTracksWithPlays(a.listeningStatsVisibleRows(), a.listeningStatsFilteredTracks(), a.lsQuery, a.playCountLookupForQuery(a.lsQuery))
		return a.saveVisiblePlaylist(T("listening_title"), tracks, "listening_empty")
	case actionListeningStatsCycleWindow:
		a.cycleListeningStatsWindow()
	case actionListeningStatsClearPlayLog:
		return a.clearListeningStatsPlayLog()
	case actionListeningStatsUndoClear:
		return a.undoListeningStatsClear()
	case actionListeningStatsRemovePlayLog:
		return a.removeListeningStatsPlayLog()
	case actionFavoritesOnly:
		a.toggleListeningStatsFavoritesOnly()
	case actionAddToPlaylist:
		if grp, ok := a.listeningStatsCursorGroup(); ok {
			ids := make([]string, 0, 4)
			for _, tr := range a.listeningStatsGroupTracks(grp) {
				ids = append(ids, tr.ID)
			}
			return a.openAddToPlaylistOverlay(ids)
		}
		tr, ok := a.listeningStatsTopAt(a.lsCursor)
		if !ok || a.findTrackByID(tr.ID) == nil {
			return nil
		}
		return a.openAddToPlaylistOverlay([]string{tr.ID})
	case actionJumpPlaying:
		a.jumpListeningStatsToPlaying()
	}
	return nil
}

// listeningStatsCursorTrack returns the library track under the overlay
// cursor when it still exists, or nil.  Used by likeTarget and infoTarget.
// When the cursor is on an artist/album group row the first loaded track of
// that group is returned.
func (a *App) listeningStatsCursorTrack() *library.Track {
	if grp, ok := a.listeningStatsCursorGroup(); ok {
		tracks := a.listeningStatsGroupTracks(grp)
		if len(tracks) == 0 {
			return nil
		}
		return a.findTrackByID(tracks[0].ID)
	}
	tr, ok := a.listeningStatsTopAt(a.lsCursor)
	if !ok {
		return nil
	}
	return a.findTrackByID(tr.ID)
}

// listeningStatsGroupKind identifies an artist or album group row.
type listeningStatsGroupKind int

const (
	listeningStatsGroupArtist listeningStatsGroupKind = iota
	listeningStatsGroupAlbum
	listeningStatsGroupGenre
)

// listeningStatsCursorGroup describes the artist/album/genre group under the
// cursor. ok is false when the cursor is on a Top tracks row or the
// selectable range is empty.
type listeningStatsCursorGroup struct {
	kind   listeningStatsGroupKind
	artist string
	album  string
	genre  string
}

// listeningStatsCursorGroup returns the group row selected by lsCursor, if
// any.
func (a *App) listeningStatsCursorGroup() (listeningStatsCursorGroup, bool) {
	nTracks := len(a.lsStats.TopTracks)
	if a.lsCursor < nTracks {
		return listeningStatsCursorGroup{}, false
	}
	idx := a.lsCursor - nTracks
	if idx < len(a.lsStats.TopArtists) {
		ar := a.lsStats.TopArtists[idx]
		return listeningStatsCursorGroup{kind: listeningStatsGroupArtist, artist: ar.Artist}, true
	}
	idx -= len(a.lsStats.TopArtists)
	if idx < len(a.lsStats.TopAlbums) {
		ab := a.lsStats.TopAlbums[idx]
		return listeningStatsCursorGroup{kind: listeningStatsGroupAlbum, artist: ab.Artist, album: ab.Album}, true
	}
	idx -= len(a.lsStats.TopAlbums)
	if idx < len(a.lsStats.TopGenres) {
		ge := a.lsStats.TopGenres[idx]
		return listeningStatsCursorGroup{kind: listeningStatsGroupGenre, genre: ge.Genre}, true
	}
	return listeningStatsCursorGroup{}, false
}

// listeningStatsGroupMatch returns the loaded-track predicate for grp.
func listeningStatsGroupMatch(grp listeningStatsCursorGroup) func(tr *library.Track) bool {
	switch grp.kind {
	case listeningStatsGroupArtist:
		return listeningStatsArtistMatch(grp.artist)
	case listeningStatsGroupGenre:
		return listeningStatsGenreMatch(grp.genre)
	}
	return listeningStatsAlbumMatch(grp.artist, grp.album)
}

// listeningStatsGroupTracks returns the current library tracks belonging to
// grp in loaded-library order (tracks removed from the library are skipped).
func (a *App) listeningStatsGroupTracks(grp listeningStatsCursorGroup) []library.Track {
	match := listeningStatsGroupMatch(grp)
	tracks := a.listeningStatsFilteredTracks()
	out := make([]library.Track, 0, 4)
	for i := range tracks {
		if match(&tracks[i]) {
			if t := a.findTrackByID(tracks[i].ID); t != nil {
				out = append(out, *t)
			}
		}
	}
	return out
}

// listeningStatsGroupExportName returns the M3U base name for an artist or
// album group row, matching the group-view export naming.
func listeningStatsGroupExportName(grp listeningStatsCursorGroup) string {
	if grp.kind == listeningStatsGroupGenre {
		if strings.TrimSpace(grp.genre) == "" {
			return T("unknown_genre")
		}
		return grp.genre
	}
	if grp.kind == listeningStatsGroupArtist {
		if strings.TrimSpace(grp.artist) == "" {
			return T("unknown_artist")
		}
		return grp.artist
	}
	art := grp.artist
	if strings.TrimSpace(art) == "" {
		art = T("unknown_artist")
	}
	alb := grp.album
	if strings.TrimSpace(alb) == "" {
		alb = T("unknown_album")
	}
	return art + " - " + alb
}

// listeningStatsEnqueueGroup enqueues every loaded track of grp that is not
// yet queued as one batch. The batch records a single queue undo snapshot
// (queue.undo_clear within 5 seconds restores the pre-enqueue queue).
func (a *App) listeningStatsEnqueueGroup(grp listeningStatsCursorGroup, front bool) tea.Cmd {
	tracks := a.listeningStatsGroupTracks(grp)
	if len(tracks) == 0 {
		a.statusMsg = T("group_queue_empty")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	snap := a.captureQueueUndo(undoQueueEnqueueOp)
	added := 0
	if front {
		for i := len(tracks) - 1; i >= 0; i-- {
			if a.enqueue(tracks[i].ID, true) {
				added++
			}
		}
	} else {
		for _, tr := range tracks {
			if a.enqueue(tr.ID, false) {
				added++
			}
		}
	}
	if added == 0 {
		a.statusMsg = fmt.Sprintf(T("queue_all_in_queue"), len(tracks))
	} else {
		a.commitQueueUndo(snap)
		a.statusMsg = fmt.Sprintf(T("group_queued"), added, a.listeningStatsGroupLabel(grp))
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return nil
}

// listeningStatsGroupLabel returns the display label of grp for status
// messages.
func (a *App) listeningStatsGroupLabel(grp listeningStatsCursorGroup) string {
	if grp.kind == listeningStatsGroupGenre {
		if strings.TrimSpace(grp.genre) == "" {
			return T("unknown_genre")
		}
		return grp.genre
	}
	if grp.kind == listeningStatsGroupArtist {
		if strings.TrimSpace(grp.artist) == "" {
			return T("unknown_artist")
		}
		return grp.artist
	}
	label := grp.album
	if grp.artist != "" {
		label += " · " + grp.artist
	}
	return label
}

// listeningStatsGroupLike toggles Favorites for every loaded track of the
// artist/album/genre group: any member already favorited means the whole
// group is unfavorited, otherwise all unfavorited members are added. It
// returns a command that performs the store mutations asynchronously.
func (a *App) listeningStatsGroupLike(grp listeningStatsCursorGroup) tea.Cmd {
	tracks := a.listeningStatsGroupTracks(grp)
	if len(tracks) == 0 {
		return nil
	}
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return a.toggleFavoriteGroup(ids, a.listeningStatsGroupLabel(grp))
}

// toggleFavoriteGroup toggles Favorites for a named group of track IDs: when
// any member is already favorited every favorited member is removed,
// otherwise every unfavorited member is added. It returns a command that
// performs the store mutations and yields a favoritesGroupChangedMsg.
func (a *App) toggleFavoriteGroup(ids []string, label string) tea.Cmd {
	if len(ids) == 0 {
		return nil
	}
	copied := append([]string(nil), ids...)
	return func() tea.Msg {
		if a.st == nil {
			return favoritesGroupChangedMsg{}
		}
		anyFav := false
		for _, id := range copied {
			if in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, id); err == nil && in {
				anyFav = true
				break
			}
		}
		changed := 0
		if anyFav {
			removed := make([]string, 0, len(copied))
			for _, id := range copied {
				in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, id)
				if err != nil || !in {
					continue
				}
				if err := a.st.RemoveTrackFromPlaylist(store.FavoritesPlaylistID, id); err == nil {
					removed = append(removed, id)
					changed++
				}
			}
			return favoritesGroupChangedMsg{ids: removed, favorite: false, changed: changed, label: label}
		}
		added := make([]string, 0, len(copied))
		for _, id := range copied {
			in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, id)
			if err == nil && !in {
				count, _ := a.st.PlaylistTrackCount(store.FavoritesPlaylistID)
				if err := a.st.AddTrackToPlaylist(store.FavoritesPlaylistID, id, count); err == nil {
					added = append(added, id)
					changed++
				}
			}
		}
		return favoritesGroupChangedMsg{ids: added, favorite: true, changed: changed, label: label}
	}
}

// jumpListeningStatsToPlaying moves the listening-statistics cursor to the
// top-track row of the currently playing track when it is listed.
func (a *App) jumpListeningStatsToPlaying() {
	if a.currentTrack == nil {
		a.statusMsg = T("no_track_selected")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	id := a.currentTrack.ID
	for pos := 0; pos < a.listeningStatsTopLen(); pos++ {
		if a.lsStats.TopTracks[pos].ID == id {
			a.lsCursor = pos
			a.keepListeningStatsCursorVisible()
			return
		}
	}
	// Not in the top tracks: fall back to the first visible group row whose
	// group contains the playing track (artists, then albums, then genres).
	if tr := a.findTrackByID(id); tr != nil {
		nBase := len(a.lsStats.TopTracks)
		for i, ar := range a.lsStats.TopArtists {
			if listeningStatsArtistMatch(ar.Artist)(tr) {
				a.lsCursor = nBase + i
				a.keepListeningStatsCursorVisible()
				return
			}
		}
		nArtists := len(a.lsStats.TopArtists)
		for i, ab := range a.lsStats.TopAlbums {
			if listeningStatsAlbumMatch(ab.Artist, ab.Album)(tr) {
				a.lsCursor = nBase + nArtists + i
				a.keepListeningStatsCursorVisible()
				return
			}
		}
		nAlbums := len(a.lsStats.TopAlbums)
		for i, ge := range a.lsStats.TopGenres {
			if listeningStatsGenreMatch(ge.Genre)(tr) {
				a.lsCursor = nBase + nArtists + nAlbums + i
				a.keepListeningStatsCursorVisible()
				return
			}
		}
	}
	a.statusMsg = T("track_not_in_list")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// listeningStatsPlayLogUndoWindow is how long a cleared play log can be undone.
const listeningStatsPlayLogUndoWindow = 5 * time.Second

// cmdClearPlayLog deletes every persisted play-log row.
func (a *App) cmdClearPlayLog() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return noopMsg{}
		}
		_, _ = a.st.ClearPlayLog()
		return noopMsg{}
	}
}

// cmdRemovePlayLogTracks deletes every persisted play-log row of each track
// ID in ids.
func (a *App) cmdRemovePlayLogTracks(ids []string) tea.Cmd {
	copied := append([]string(nil), ids...)
	return func() tea.Msg {
		if a.st == nil {
			return noopMsg{}
		}
		for _, id := range copied {
			if id == "" {
				continue
			}
			_, _ = a.st.RemovePlayLogTrack(id)
		}
		return noopMsg{}
	}
}

// equalPlayLogRows reports whether two play-log snapshots hold the same rows
// in the same order with the same timestamps.
func equalPlayLogRows(a, b []store.PlayHistoryEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].TrackID != b[i].TrackID || !a[i].PlayedAt.Equal(b[i].PlayedAt) {
			return false
		}
	}
	return true
}

// cmdRestorePlayLog writes rows back into the persisted play log.
func (a *App) cmdRestorePlayLog(rows []store.PlayHistoryEntry) tea.Cmd {
	copied := append([]store.PlayHistoryEntry(nil), rows...)
	return func() tea.Msg {
		if a.st == nil || len(copied) == 0 {
			return noopMsg{}
		}
		_ = a.st.RestorePlayLog(copied)
		return noopMsg{}
	}
}

// clearListeningStatsPlayLog snapshots the loaded play-log rows, empties the
// overlay snapshot and clears the persisted log.  It is a no-op when the log
// is already empty.
func (a *App) clearListeningStatsPlayLog() tea.Cmd {
	if len(a.lsRows) == 0 {
		return nil
	}
	before := append([]store.PlayHistoryEntry(nil), a.lsRows...)
	a.undoPlayLog = &undoPlayLog{
		kind:      undoPlayLogClear,
		before:    before,
		after:     nil,
		removed:   before,
		cursor:    a.lsCursor,
		scroll:    a.ovlScrollRow,
		expiresAt: time.Now().Add(listeningStatsPlayLogUndoWindow),
	}
	a.lsRows = nil
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.statusMsg = T("playlog_cleared")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdClearPlayLog()
}

// undoListeningStatsClear restores the play log changed by the last clear
// (C) or per-track removal (x) within the undo window when the loaded rows
// still match the post-action snapshot; otherwise it reports undo expired.
func (a *App) undoListeningStatsClear() tea.Cmd {
	undo := a.undoPlayLog
	if undo == nil || time.Now().After(undo.expiresAt) || !equalPlayLogRows(a.lsRows, undo.after) {
		a.undoPlayLog = nil
		a.statusMsg = T("undo_expired")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.undoPlayLog = nil
	a.lsRows = append([]store.PlayHistoryEntry(nil), undo.before...)
	a.recomputeListeningStats()
	a.lsCursor = undo.cursor
	a.clampListeningStatsCursor()
	a.ovlScrollRow = undo.scroll
	a.keepListeningStatsCursorVisible()
	a.statusMsg = fmt.Sprintf(T("playlog_restored"), len(undo.removed))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdRestorePlayLog(undo.removed)
}

// removeListeningStatsPlayLog deletes every loaded play-log row of the top
// track under the overlay cursor, or of every loaded track of the selected
// artist/album/genre group row, re-aggregating the statistics once and keeping
// a 5-second undo snapshot. It is a no-op when no loaded row matches.
func (a *App) removeListeningStatsPlayLog() tea.Cmd {
	if grp, ok := a.listeningStatsCursorGroup(); ok {
		tracks := a.listeningStatsGroupTracks(grp)
		ids := make([]string, len(tracks))
		for i := range tracks {
			ids[i] = tracks[i].ID
		}
		return a.removeListeningStatsPlayLogFor(ids, a.listeningStatsGroupLabel(grp))
	}
	tr, ok := a.listeningStatsTopAt(a.lsCursor)
	if !ok {
		return nil
	}
	return a.removeListeningStatsPlayLogFor([]string{tr.ID}, tr.Title)
}

// removeListeningStatsPlayLogFor deletes every loaded play-log row whose
// track ID is in ids (and the persisted rows), re-aggregates the statistics
// and keeps a 5-second undo snapshot labelled label.
func (a *App) removeListeningStatsPlayLogFor(ids []string, label string) tea.Cmd {
	if len(ids) == 0 {
		return nil
	}
	drop := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		drop[id] = struct{}{}
	}
	before := append([]store.PlayHistoryEntry(nil), a.lsRows...)
	after := make([]store.PlayHistoryEntry, 0, len(before))
	removed := make([]store.PlayHistoryEntry, 0, 2)
	for _, r := range before {
		if _, ok := drop[r.TrackID]; ok {
			removed = append(removed, r)
			continue
		}
		after = append(after, r)
	}
	if len(removed) == 0 {
		return nil
	}
	a.undoPlayLog = &undoPlayLog{
		kind:      undoPlayLogRemove,
		before:    before,
		after:     after,
		removed:   removed,
		cursor:    a.lsCursor,
		scroll:    a.ovlScrollRow,
		expiresAt: time.Now().Add(listeningStatsPlayLogUndoWindow),
	}
	a.lsRows = after
	a.recomputeListeningStats()
	a.clampListeningStatsCursor()
	a.keepListeningStatsCursorVisible()
	a.statusMsg = fmt.Sprintf(T("playlog_removed"), label, len(removed))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdRemovePlayLogTracks(ids)
}

// handleListeningStatsSearchAction routes actions resolved in the overlay's
// search input.
func (a *App) handleListeningStatsSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		return a.handleListeningStatsAction(actionListeningStatsPlaySel, msg)
	case actionSearchCancel:
		a.activeOvl = overlayListeningStats
		a.clearListeningStatsFilter()
		return nil
	case actionQueueAppend, actionQueueInsert:
		return a.handleListeningStatsAction(action, msg)
	case actionListeningStatsExport, actionListeningStatsExportArtists, actionListeningStatsClearPlayLog, actionListeningStatsUndoClear, actionListeningStatsRemovePlayLog:
		return a.handleListeningStatsAction(action, msg)
	case actionNavDown:
		if a.lsCursor < a.listeningStatsSelectableLen()-1 {
			a.lsCursor++
			a.keepListeningStatsCursorVisible()
		}
		return nil
	case actionNavUp:
		if a.lsCursor > 0 {
			a.lsCursor--
			a.keepListeningStatsCursorVisible()
		}
		return nil
	case actionNavTop:
		a.lsCursor = 0
		a.keepListeningStatsCursorVisible()
		return nil
	case actionNavBottom:
		if n := a.listeningStatsSelectableLen(); n > 0 {
			a.lsCursor = n - 1
			a.keepListeningStatsCursorVisible()
		}
		return nil
	case actionNavPageDown:
		a.scrollOverlay(a.overlayBodyAvail())
		return nil
	case actionNavPageUp:
		a.scrollOverlay(-a.overlayBodyAvail())
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}
