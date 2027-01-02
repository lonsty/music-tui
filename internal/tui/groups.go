package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// rebuildGroups refreshes the album and artist caches from the tracks that
// pass the current format preference.  Call it whenever tracks or the format
// preference change; the render path never rebuilds groups.
func (a *App) rebuildGroups() {
	preferred := applyFormatPreference(a.tracks, a.formatPref)
	if a.addedWindowDays > 0 {
		now := addedWindowNow()
		kept := preferred[:0]
		for _, t := range preferred {
			if trackAddedWithinWindow(t, now, a.addedWindowDays) {
				kept = append(kept, t)
			}
		}
		preferred = kept
	}
	if a.favoritesOnly {
		preferred = a.filterFavoriteTracks(preferred)
	}
	a.albumGroups = buildTrackGroups(preferred, libraryViewAlbums)
	a.artistGroups = buildTrackGroups(preferred, libraryViewArtists)
	a.genreGroups = buildTrackGroups(preferred, libraryViewGenres)
	a.albumGroupMaxN = maxGroupTrackCount(a.albumGroups)
	a.artistGroupMaxN = maxGroupTrackCount(a.artistGroups)
	a.genreGroupMaxN = maxGroupTrackCount(a.genreGroups)
	a.groupsBuilt = true
	a.groupsDirty = false
	a.groupsPref = a.formatPref
	a.groupsFavOnly = a.favoritesOnly
	a.groupsAdded = a.addedWindowDays
	if a.groupCursor >= a.activeGroupCount() {
		a.groupCursor = a.activeGroupCount() - 1
	}
	if a.groupCursor < 0 {
		a.groupCursor = 0
	}
}

// buildTrackGroups groups tracks by album or artist while preserving the
// incoming sort order.  Each group carries the track IDs so drilling in does
// not need another pass over the library.
// maxGroupTrackCount returns the largest number of tracks in any group, or 0
// when there are no groups.
func maxGroupTrackCount(groups []trackGroup) int {
	maxN := 0
	for i := range groups {
		if n := len(groups[i].IDs); n > maxN {
			maxN = n
		}
	}
	return maxN
}

// digitsWidth returns the number of decimal digits needed to print n.  Negative
// values are treated as 1 digit.
func digitsWidth(n int) int {
	if n <= 0 {
		return 1
	}
	w := 0
	for n > 0 {
		w++
		n /= 10
	}
	return w
}

// countTextWidth returns the display width of fmt.Sprintf(tmpl, n) without
// formatting: it adds the width of the template's prefix and suffix around a
// single %d verb to decimalWidth(n).  It reports false when tmpl does not
// contain exactly one %d verb, so callers can fall back to formatting.
func countTextWidth(tmpl string, n int) (int, bool) {
	idx := strings.Index(tmpl, "%d")
	if idx < 0 || strings.Count(tmpl, "%") != 1 {
		return 0, false
	}
	return strWidth(tmpl[:idx]) + digitsWidth(n) + strWidth(tmpl[idx+2:]), true
}

func buildTrackGroups(tracks []library.Track, kind libraryView) []trackGroup {
	var groups []trackGroup
	index := make(map[string]int, len(tracks))
	for _, t := range tracks {
		var key, title, subtitle string
		switch kind {
		case libraryViewAlbums:
			artist := t.DisplayAlbumArtist()
			key = strings.ToLower(artist) + "\x00" + strings.ToLower(t.Album)
			title = library.SanitizeDisplayText(t.Album)
			subtitle = artist
		case libraryViewGenres:
			genre := strings.TrimSpace(library.SanitizeDisplayText(t.Genre))
			key = strings.ToLower(genre)
			title = genre
		default:
			artist := t.DisplayAlbumArtist()
			key = strings.ToLower(artist)
			title = artist
		}
		if i, ok := index[key]; ok {
			groups[i].IDs = append(groups[i].IDs, t.ID)
			continue
		}
		index[key] = len(groups)
		groups = append(groups, trackGroup{
			Key:      key,
			Title:    title,
			Subtitle: subtitle,
			IDs:      []string{t.ID},
		})
	}
	return groups
}

// activeGroups returns the group cache for the current view, rebuilding it
// lazily when tracks or the format preference changed since it was built.
func (a *App) activeGroups() []trackGroup {
	if !a.groupsBuilt || a.groupsDirty {
		a.rebuildGroups()
	}
	switch a.view {
	case libraryViewArtists:
		return a.artistGroups
	case libraryViewGenres:
		return a.genreGroups
	default:
		return a.albumGroups
	}
}

func (a *App) activeGroupCount() int { return len(a.activeGroups()) }

// groupTitle localises empty album/artist/genre names and the untagged-artist
// sentinel so group titles follow the active UI language.
func (a *App) groupTitle(g trackGroup) string {
	title := strings.TrimSpace(g.Title)
	switch a.view {
	case libraryViewAlbums:
		if title == "" {
			return T("unknown_album")
		}
		return g.Title
	case libraryViewGenres:
		if title == "" {
			return T("unknown_genre")
		}
		return g.Title
	}
	if title == "" || title == "Unknown Artist" {
		return T("unknown_artist")
	}
	return g.Title
}

// groupSubtitle localises the unspecified artist sentinel.
func (a *App) groupSubtitle(g trackGroup) string {
	if g.Subtitle == "" || g.Subtitle == "Unknown Artist" {
		return T("unknown_artist")
	}
	return g.Subtitle
}

// localViewKey returns the persisted settings value for a library view.
func localViewKey(v libraryView) string {
	switch v {
	case libraryViewAlbums:
		return store.ValLocalViewAlbums
	case libraryViewArtists:
		return store.ValLocalViewArtists
	case libraryViewGenres:
		return store.ValLocalViewGenres
	default:
		return store.ValLocalViewTracks
	}
}

// parseLocalView maps a persisted local_view value back to a libraryView;
// missing or unknown values fall back to the flat track list.
func parseLocalView(s string) libraryView {
	switch strings.TrimSpace(s) {
	case store.ValLocalViewAlbums:
		return libraryViewAlbums
	case store.ValLocalViewArtists:
		return libraryViewArtists
	case store.ValLocalViewGenres:
		return libraryViewGenres
	default:
		return libraryViewTracks
	}
}

// persistLocalView writes the current browsing level into the settings table
// so switching views survives even an abnormal exit.
func (a *App) persistLocalView() {
	if a.st == nil {
		return
	}
	a.saveSetting(store.KeyLocalView, localViewKey(a.view))
}

// cycleLibraryView advances Tracks → Albums → Artists → Genres → Tracks.
func (a *App) cycleLibraryView() tea.Cmd {
	if strings.TrimSpace(a.searchInput.Value()) != "" {
		a.statusMsg = T("clear_search_first")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	if a.drilldown != nil {
		a.drilldown = nil
		a.applyFilter()
	}
	a.view = (a.view + 1) % libraryViewCount
	a.groupCursor = 0
	a.persistLocalView()
	return nil
}

// enterGroup drills into the selected album or artist.
func (a *App) enterGroup() tea.Cmd {
	groups := a.activeGroups()
	cur := a.groupCursor
	if cur < 0 || cur >= len(groups) {
		return nil
	}
	g := groups[cur]
	ids := make(map[string]bool, len(g.IDs))
	for _, id := range g.IDs {
		ids[id] = true
	}
	a.drilldown = &groupRef{kind: a.view, key: g.Key, ids: ids}
	a.view = libraryViewTracks
	a.cursorPos = 0
	a.applyFilter()
	a.syncRowMarquee()
	return nil
}

// exitDrilldown returns to the grouped view the user came from.
func (a *App) exitDrilldown() {
	kind := libraryViewAlbums
	if a.drilldown != nil {
		kind = a.drilldown.kind
	}
	a.drilldown = nil
	a.view = kind
	a.applyFilter()
}

// groupRefTitle returns the display name of the drilled-into group: the
// album name, the artist name or the genre name depending on its source view.
func (a *App) groupRefTitle(ref *groupRef) string {
	if ref == nil {
		return ""
	}
	for i := range a.tracks {
		t := &a.tracks[i]
		if !ref.ids[t.ID] {
			continue
		}
		switch ref.kind {
		case libraryViewAlbums:
			if title := strings.TrimSpace(library.SanitizeDisplayText(t.Album)); title != "" {
				return title
			}
			return T("unknown_album")
		case libraryViewGenres:
			if title := strings.TrimSpace(library.SanitizeDisplayText(t.Genre)); title != "" {
				return title
			}
			return T("unknown_genre")
		default:
			return t.DisplayAlbumArtist()
		}
	}
	return ""
}

// jumpToPlayingGroup selects the group containing the current track.
func (a *App) jumpToPlayingGroup() {
	if a.currentTrack == nil {
		a.statusMsg = T("no_track_selected")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	for i, g := range a.activeGroups() {
		for _, id := range g.IDs {
			if id == a.currentTrack.ID {
				a.groupCursor = i
				return
			}
		}
	}
	a.statusMsg = T("track_not_in_list")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// syncSearchLibraryView forces the flat track list while a search query is
// active and restores the previous grouped view when it is cleared.
func (a *App) syncSearchLibraryView(active bool) {
	if active {
		if a.view != libraryViewTracks {
			a.prevView = a.view
			a.view = libraryViewTracks
		}
		// Remember a drilldown so cancelling the search returns to it.
		if a.drilldown != nil {
			a.searchDrilldown = a.drilldown
		}
		a.drilldown = nil
		return
	}
	if a.searchDrilldown != nil {
		a.drilldown = a.searchDrilldown
		a.searchDrilldown = nil
		a.view = libraryViewTracks
		a.prevView = libraryViewTracks
		a.cursorPos = 0
		a.applyFilter()
		a.syncRowMarquee()
		return
	}
	if a.prevView != libraryViewTracks {
		a.view = a.prevView
		a.prevView = libraryViewTracks
		// Keep the group cursor so searching from a selected album/artist
		// returns to that same group instead of jumping back to the top.
	}
}

// handleGroupKey is the test-facing entry point for grouped library views.
func (a *App) handleGroupKey(msg tea.KeyMsg) tea.Cmd {
	scopes := []Scope{scopeGroup, scopeLocalGroups, scopeGlobal}
	return a.runAction(scopes, msg, a.handleGroupAction)
}

// handleGroupAction handles the album/artist list layer. Unhandled actions
// fall through to the shared track-list engine.
func (a *App) handleGroupAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	groups := a.activeGroups()
	switch action {
	case actionNavDown:
		if a.groupCursor < len(groups)-1 {
			a.groupCursor++
		}
		return nil
	case actionNavUp:
		if a.groupCursor > 0 {
			a.groupCursor--
		}
		return nil
	case actionNavTop:
		a.groupCursor = 0
		return nil
	case actionNavBottom:
		if len(groups) > 0 {
			a.groupCursor = len(groups) - 1
		}
		return nil
	case actionNavPageDown:
		if len(groups) > 0 {
			a.groupCursor += a.trackPageSize()
			if a.groupCursor >= len(groups) {
				a.groupCursor = len(groups) - 1
			}
		}
		return nil
	case actionNavPageUp:
		if len(groups) > 0 {
			a.groupCursor -= a.trackPageSize()
			if a.groupCursor < 0 {
				a.groupCursor = 0
			}
		}
		return nil
	case actionDrillDown:
		return a.enterGroup()
	case actionPlayGroup:
		if len(groups) == 0 || a.groupCursor < 0 || a.groupCursor >= len(groups) {
			return nil
		}
		cmd := a.enterGroup()
		if cmd != nil {
			return cmd
		}
		if a.filteredLen() == 0 {
			return nil
		}
		a.cursorPos = 0
		return a.cmdPlayTrack(0)
	case actionShufflePlayGroup:
		return a.shufflePlayGroup(groups)
	case actionQueueGroupAppend, actionQueueGroupNext:
		if len(groups) == 0 || a.groupCursor < 0 || a.groupCursor >= len(groups) {
			return nil
		}
		g := groups[a.groupCursor]
		front := action == actionQueueGroupNext
		ids := make([]string, 0, len(g.IDs))
		for _, id := range g.IDs {
			if a.findTrackByID(id) != nil {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			a.statusMsg = T("group_queue_empty")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return nil
		}
		added := 0
		snap := a.captureQueueUndo(undoQueueEnqueueOp)
		if front {
			for i := len(ids) - 1; i >= 0; i-- {
				if a.enqueue(ids[i], true) {
					added++
				}
			}
		} else {
			for _, id := range ids {
				if a.enqueue(id, false) {
					added++
				}
			}
		}
		if added == 0 {
			a.statusMsg = fmt.Sprintf(T("queue_all_in_queue"), len(ids))
		} else {
			a.commitQueueUndo(snap)
			a.statusMsg = fmt.Sprintf(T("group_queued"), added, a.groupTitle(g))
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	case actionAddGroupToPlaylist:
		if len(groups) == 0 || a.groupCursor < 0 || a.groupCursor >= len(groups) {
			return nil
		}
		g := groups[a.groupCursor]
		ids := make([]string, 0, len(g.IDs))
		for _, id := range g.IDs {
			if a.findTrackByID(id) != nil {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return nil
		}
		return a.openAddToPlaylistOverlay(ids)
	case actionGroupExportM3U:
		if len(groups) == 0 || a.groupCursor < 0 || a.groupCursor >= len(groups) {
			return nil
		}
		g := groups[a.groupCursor]
		tracks := make([]library.Track, 0, len(g.IDs))
		for _, id := range g.IDs {
			if t := a.findTrackByID(id); t != nil {
				tracks = append(tracks, *t)
			}
		}
		return a.cmdExportTracks(a.groupExportName(a.view, g), tracks)
	case actionGroupExportAllM3U:
		if len(groups) == 0 {
			return nil
		}
		return a.cmdExportGroups(a.view, groups)
	case actionQueueAppendVisible:
		// Append every track of the currently visible groups (search, added
		// window, favorites-only and format preference applied) in group and
		// within-group display order.
		if len(groups) == 0 {
			return nil
		}
		ids := make([]string, 0, len(groups)*2)
		for _, g := range groups {
			for _, id := range g.IDs {
				if id != "" && a.findTrackByID(id) != nil {
					ids = append(ids, id)
				}
			}
		}
		a.appendVisibleIDsToQueue(ids)
		return nil
	case actionJumpPlaying:
		a.jumpToPlayingGroup()
		return nil
	case actionClearFilter:
		a.clearLocalGroupFilters()
		return nil
	case actionGroupBack, actionCancel:
		if a.favoritesOnly && strings.TrimSpace(a.searchInput.Value()) == "" {
			a.setFavoritesOnly(false, true)
			return nil
		}
		if a.addedWindowDays > 0 && strings.TrimSpace(a.searchInput.Value()) == "" {
			a.clearAddedWindow()
			return nil
		}
		if a.drilldown != nil {
			a.exitDrilldown()
		}
		if strings.TrimSpace(a.searchInput.Value()) != "" {
			a.searchInput.SetValue("")
			a.searchInput.Blur()
			a.lastQuery = ""
			a.applyFilter()
			a.syncSearchLibraryView(false)
		}
		return nil
	}
	return a.handleSharedTrackListAction(a.localTrackListCtx(), action, msg)
}

// clearLocalGroupFilters implements the Esc filter cascade in the Local group
// lists: the search query (if any) is cleared first, then the favorites-only
// filter, then the added window; the group view itself stays open.
func (a *App) clearLocalGroupFilters() {
	if strings.TrimSpace(a.searchInput.Value()) != "" {
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.lastQuery = ""
		a.applyFilter()
		return
	}
	if a.favoritesOnly {
		a.setFavoritesOnly(false, true)
		return
	}
	if a.addedWindowDays > 0 {
		a.clearAddedWindow()
	}
}

// shufflePlayGroup enters the selected group's track list and plays its
// tracks in a shuffled order (deterministic sequence injectable through
// playlistShuffleRand) without touching the library or playlist order.
func (a *App) shufflePlayGroup(groups []trackGroup) tea.Cmd {
	if len(groups) == 0 || a.groupCursor < 0 || a.groupCursor >= len(groups) {
		return nil
	}
	a.enterGroup()
	n := a.filteredLen()
	if n == 0 {
		return nil
	}
	shuffled := make([]library.Track, n)
	for i := 0; i < n; i++ {
		shuffled[i] = a.filteredTrack(i)
	}
	for i := len(shuffled) - 1; i > 0; i-- {
		j := playlistShuffleRand(i + 1)
		if j < 0 || j > i {
			j = i
		}
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}
	existing := make(map[string]int, len(a.tracks))
	for i, t := range a.tracks {
		existing[t.ID] = i
	}
	newIdxs := make([]int, 0, len(shuffled))
	for i := range shuffled {
		if idx, ok := existing[shuffled[i].ID]; ok {
			newIdxs = append(newIdxs, idx)
		}
	}
	if len(newIdxs) == 0 {
		return nil
	}
	a.filteredIdxs = newIdxs
	a.rebuildFilteredPos()
	a.recalcLocalTotalDur()
	a.shuffleIDs = nil
	a.cursorPos = 0
	a.syncRowMarquee()
	return a.cmdPlayTrack(0)
}
