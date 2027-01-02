package tui

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Playlist commands ─────────────────────────────────────────────────────────

// cmdLoadPlaylists fetches all playlists from the DB and returns them via
// playlistsLoadedMsg.
func (a *App) cmdLoadPlaylists() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{playlists: pls, err: err}
	}
}

// cmdLoadPlaylistTracks fetches the tracks for playlistID from the DB.
func (a *App) cmdLoadPlaylistTracks(playlistID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdCreatePlaylist creates a new playlist with name and reloads the list.
func (a *App) cmdCreatePlaylist(name string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		pl, err := a.st.CreateUniquePlaylist(name)
		if err != nil {
			return playlistsLoadedMsg{err: err}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{playlists: pls, err: err, focusPlaylistID: pl.ID}
	}
}

// cmdDeletePlaylist deletes the playlist with id, captures a snapshot for
// undo and reloads the list.
func (a *App) cmdDeletePlaylist(id string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		snap, err := a.st.DeletePlaylistSnapshot(id)
		if err != nil {
			return playlistsLoadedMsg{err: err}
		}
		pls, err := a.st.GetPlaylists()
		msg := playlistsLoadedMsg{playlists: pls, err: err}
		if err == nil && snap.ID != "" {
			msg.deletedSnapshot = &snap
		}
		return msg
	}
}

// cmdRemoveMissingFromPlaylist deletes playlistID's dangling playlist_tracks
// rows (IDs no longer in the library), keeping live tracks in order, and
// reloads the playlist list with a localized status summary.
func (a *App) cmdRemoveMissingFromPlaylist(id, name string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		removed, err := a.st.RemoveMissingTracksFromPlaylist(id)
		if err != nil {
			return playlistsLoadedMsg{err: err}
		}
		pls, loadErr := a.st.GetPlaylists()
		status := T("playlist_no_missing")
		if removed > 0 {
			status = fmt.Sprintf(T("playlist_missing_removed"), removed, name)
		}
		return playlistsLoadedMsg{playlists: pls, err: loadErr, successMsg: status}
	}
}

// cmdRestorePlaylist restores a deleted playlist from snap, reloads the list
// and focuses the restored playlist.  When the playlist ID already exists
// again, the playlist is left untouched and the status reports undo expired.
func (a *App) cmdRestorePlaylist(snap store.PlaylistSnapshot) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		if _, err := a.st.RestorePlaylist(snap); err != nil {
			pls, loadErr := a.st.GetPlaylists()
			if errors.Is(err, store.ErrPlaylistExists) {
				return playlistsLoadedMsg{playlists: pls, err: loadErr, successMsg: T("undo_expired")}
			}
			return playlistsLoadedMsg{playlists: pls, err: errors.Join(err, loadErr)}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{
			playlists:       pls,
			err:             err,
			focusPlaylistID: snap.ID,
			successMsg:      fmt.Sprintf(T("playlist_undo_restored"), snap.Name),
		}
	}
}

// cmdMovePlaylist reorders playlistID by delta positions (negative = up) and
// reloads the playlist list.  The returned message asks the handler to keep
// the cursor on the moved playlist so repeated presses continue moving it.
func (a *App) cmdMovePlaylist(id string, delta int) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		if err := a.st.MovePlaylist(id, delta); err != nil {
			return playlistsLoadedMsg{err: err}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{playlists: pls, err: err, focusPlaylistID: id}
	}
}

// playlistListOrderIDs returns the IDs of the cached playlists in display
// order, excluding the built-in Favorites playlist (which stays fixed first).
func (a *App) playlistListOrderIDs() []string {
	ids := make([]string, 0, len(a.playlists))
	for i := range a.playlists {
		if a.playlists[i].ID == store.FavoritesPlaylistID {
			continue
		}
		ids = append(ids, a.playlists[i].ID)
	}
	return ids
}

// movedPlaylistOrder returns a copy of order with id moved by delta positions,
// or nil when the move is out of bounds.
func movedPlaylistOrder(order []string, id string, delta int) []string {
	from := -1
	for i, cur := range order {
		if cur == id {
			from = i
			break
		}
	}
	if from < 0 {
		return nil
	}
	to := from + delta
	if to < 0 || to >= len(order) {
		return nil
	}
	next := append([]string(nil), order...)
	next[from], next[to] = next[to], next[from]
	return next
}

// playlistListOrderMatches reports whether the current playlist list still
// has target as its non-Favorites order and still contains every ID of the
// saved snapshot order, i.e. no later move, delete, create, import or
// duplicate changed the list since the snapshot was taken.
func (a *App) playlistListOrderMatches(target []string) bool {
	cur := a.playlistListOrderIDs()
	if len(cur) != len(target) {
		return false
	}
	for i := range target {
		if cur[i] != target[i] {
			return false
		}
	}
	return true
}

// cmdReorderPlaylists persists order as the new non-Favorites playlist order,
// reloads the list and focuses focusID.  The local cache is updated before the
// command runs so a rollback path reports undo expired when the store order
// no longer matches.
func (a *App) cmdReorderPlaylists(order []string, focusID string) tea.Cmd {
	return a.cmdReorderPlaylistsWithStatus(order, focusID, "playlist_order_restored")
}

// cmdReorderPlaylistsWithStatus is cmdReorderPlaylists with a custom success
// status translation key.
func (a *App) cmdReorderPlaylistsWithStatus(order []string, focusID, successKey string) tea.Cmd {
	var successMsg string
	switch successKey {
	case "playlist_order_restored":
		successMsg = T("playlist_order_restored")
	case "playlist_list_sorted":
		successMsg = fmt.Sprintf(T("playlist_list_sorted"), len(order))
	default:
		successMsg = fmt.Sprintf(T("playlist_list_reversed"), len(order))
	}
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{err: errors.New("no store")}
		}
		if err := a.st.ReorderPlaylists(order); err != nil {
			pls, loadErr := a.st.GetPlaylists()
			return playlistsLoadedMsg{playlists: pls, err: errors.Join(err, loadErr), successMsg: T("undo_expired")}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{
			playlists:       pls,
			err:             err,
			focusPlaylistID: focusID,
			successMsg:      successMsg,
		}
	}
}

// cmdDuplicatePlaylist copies playlistID (tracks and order) into a new
// playlist and reloads the list, focusing the copy and confirming its name.
func (a *App) cmdDuplicatePlaylist(id string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		cp, err := a.st.DuplicatePlaylist(id)
		if err != nil {
			return playlistsLoadedMsg{err: err}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{
			playlists:       pls,
			err:             err,
			focusPlaylistID: cp.ID,
			successMsg:      fmt.Sprintf(T("playlist_duplicated"), cp.Name),
		}
	}
}

// playlistExportedMsg carries the result of exporting one playlist to M3U.
type playlistExportedMsg struct {
	path string
	err  error
}

// exportPlaylistPath returns the default M3U export location for name:
// <data dir>/exports/<sanitized name>.m3u.  When the data directory cannot
// be resolved the exports directory falls back to the system temp directory.
func exportPlaylistPath(name string) (string, error) {
	dir, err := store.DataDir()
	if err != nil {
		dir = os.TempDir()
	}
	base := library.SanitizeFilename(name)
	return filepath.Join(dir, "exports", base+".m3u"), nil
}

// cmdExportPlaylist writes the playlist's tracks to an M3U file.
func (a *App) cmdExportPlaylist(playlistID, name string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistExportedMsg{err: fmt.Errorf("no store")}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		if err != nil {
			return playlistExportedMsg{err: err}
		}
		path, err := exportPlaylistPath(name)
		if err != nil {
			return playlistExportedMsg{err: err}
		}
		if err := library.WriteM3U(path, tracks); err != nil {
			return playlistExportedMsg{err: err}
		}
		return playlistExportedMsg{path: path}
	}
}

// cmdExportTracks writes tracks to the default M3U export path for name.
func (a *App) cmdExportTracks(name string, tracks []library.Track) tea.Cmd {
	copied := append([]library.Track(nil), tracks...)
	return func() tea.Msg {
		path, err := exportPlaylistPath(name)
		if err != nil {
			return playlistExportedMsg{err: err}
		}
		if err := library.WriteM3U(path, copied); err != nil {
			return playlistExportedMsg{err: err}
		}
		return playlistExportedMsg{path: path}
	}
}

// playlistBatchExportedMsg carries the result of exporting every playlist
// in the current list filter (or the single cursor playlist without a filter).
type playlistBatchExportedMsg struct {
	count int
	dir   string
	err   error
}

// uniqueExportPath returns path unchanged when it does not exist, otherwise
// path with "-2", "-3", ... inserted before the ".m3u" extension until an
// unused name is found.
func uniqueExportPath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s-%d%s", base, n, ext)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
}

// cmdExportFilteredPlaylists writes one M3U file per playlist in playlists.
// Existing files are never overwritten: a numeric "-N" suffix is added to
// the file name instead.
func (a *App) cmdExportFilteredPlaylists(playlists []store.Playlist) tea.Cmd {
	copied := append([]store.Playlist(nil), playlists...)
	return func() tea.Msg {
		if a.st == nil {
			return playlistBatchExportedMsg{err: fmt.Errorf("no store")}
		}
		if len(copied) == 0 {
			return playlistBatchExportedMsg{}
		}
		dir := ""
		for i, pl := range copied {
			tracks, err := a.st.GetPlaylistTracks(pl.ID)
			if err != nil {
				return playlistBatchExportedMsg{count: i, dir: dir, err: err}
			}
			name := pl.Name
			if pl.ID == store.FavoritesPlaylistID {
				name = T("playlist_favorites_name")
			}
			path, err := exportPlaylistPath(name)
			if err != nil {
				return playlistBatchExportedMsg{count: i, dir: dir, err: err}
			}
			if dir == "" {
				dir = filepath.Dir(path)
			}
			path = uniqueExportPath(path)
			if err := library.WriteM3U(path, tracks); err != nil {
				return playlistBatchExportedMsg{count: i, dir: dir, err: err}
			}
			dir = filepath.Dir(path)
		}
		return playlistBatchExportedMsg{count: len(copied), dir: dir}
	}
}

// groupBatchExportedMsg carries the result of exporting every group in the
// current Album/Artist view to its own M3U file.
type groupBatchExportedMsg struct {
	count int
	dir   string
	err   error
}

// groupExportName returns the M3U base name for group g in view kind: album
// groups use "<artist> - <album>" (localised unknown labels) and artist groups
// use the artist name.
func (a *App) groupExportName(kind libraryView, g trackGroup) string {
	if kind == libraryViewGenres {
		switch strings.TrimSpace(g.Title) {
		case "":
			return T("unknown_genre")
		default:
			return g.Title
		}
	}
	if kind == libraryViewAlbums {
		art := a.groupSubtitle(g)
		alb := ""
		if strings.TrimSpace(g.Title) == "" {
			alb = T("unknown_album")
		} else {
			alb = g.Title
		}
		return art + " - " + alb
	}
	return a.groupTitle(g)
}

// cmdExportGroups writes one M3U file per group in groups to the default
// export directory.  Existing files are never overwritten: a numeric "-N"
// suffix is added to the file name instead.
func (a *App) cmdExportGroups(kind libraryView, groups []trackGroup) tea.Cmd {
	names := make([]string, len(groups))
	lists := make([][]library.Track, len(groups))
	for i := range groups {
		names[i] = a.groupExportName(kind, groups[i])
		tracks := make([]library.Track, 0, len(groups[i].IDs))
		for _, id := range groups[i].IDs {
			if t := a.findTrackByID(id); t != nil {
				tracks = append(tracks, *t)
			}
		}
		lists[i] = tracks
	}
	return func() tea.Msg {
		if len(groups) == 0 {
			return groupBatchExportedMsg{}
		}
		dir := ""
		for i := range names {
			path, err := exportPlaylistPath(names[i])
			if err != nil {
				return groupBatchExportedMsg{count: i, dir: dir, err: err}
			}
			if dir == "" {
				dir = filepath.Dir(path)
			}
			data := library.FormatM3U(lists[i])
			if existing, err := os.ReadFile(path); err == nil && string(existing) == data {
				dir = filepath.Dir(path)
				continue
			}
			path = uniqueExportPath(path)
			if err := library.WriteM3U(path, lists[i]); err != nil {
				return groupBatchExportedMsg{count: i, dir: dir, err: err}
			}
			dir = filepath.Dir(path)
		}
		return groupBatchExportedMsg{count: len(names), dir: dir}
	}
}

// playlistImportedMsg carries the result of importing an M3U file.
type playlistImportedMsg struct {
	playlists  []store.Playlist
	playlistID string
	name       string
	count      int
	err        error
}

// cmdImportPlaylist parses the M3U file at path and creates a playlist named
// name from the library tracks whose paths match its entries.
func (a *App) cmdImportPlaylist(path, name string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistImportedMsg{err: fmt.Errorf("no store")}
		}
		tracks, err := a.st.AllTracks()
		if err != nil {
			return playlistImportedMsg{err: err}
		}
		paths, _, err := library.ResolveTrackListFile(path, tracks)
		if err != nil {
			return playlistImportedMsg{err: err}
		}
		pl, count, err := a.st.ImportPlaylist(name, paths)
		if err != nil {
			return playlistImportedMsg{err: err}
		}
		pls, err := a.st.GetPlaylists()
		return playlistImportedMsg{playlists: pls, playlistID: pl.ID, name: pl.Name, count: count, err: err}
	}
}

// cmdRenamePlaylist renames the playlist with id and reloads the list.
func (a *App) cmdRenamePlaylist(id, name string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		if err := a.st.RenamePlaylist(id, name); err != nil {
			return playlistsLoadedMsg{err: err}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{playlists: pls, err: err, successMsg: fmt.Sprintf(T("playlist_renamed"), name)}
	}
}

// cmdAddTrackToPlaylist adds trackID to playlistID and reloads the playlist's
// track list if we are currently viewing that playlist.
func (a *App) cmdAddTrackToPlaylist(playlistID, trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if in, _ := a.st.IsTrackInPlaylist(playlistID, trackID); in {
			tracks, _ := a.st.GetPlaylistTracks(playlistID)
			count, _ := a.st.PlaylistTrackCount(playlistID)
			return playlistTracksLoadedMsg{
				playlistID: playlistID,
				tracks:     tracks,
				count:      count,
				duplicate:  true,
			}
		}
		// Use current track count as append position.
		count, _ := a.st.PlaylistTrackCount(playlistID)
		if err := a.st.AddTrackToPlaylist(playlistID, trackID, count); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		newCount, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: newCount, err: err}
	}
}

// cmdAddTracksToPlaylist appends ids in order to playlistID (existing tracks
// are skipped by AddTrackToPlaylist) and reloads the playlist tracks so the
// cached count stays accurate.
func (a *App) cmdAddTracksToPlaylist(playlistID string, ids []string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		for _, id := range ids {
			if err := a.st.AddTrackToPlaylist(playlistID, id, 0); err != nil {
				return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
			}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdMoveTrackToPosition moves trackID to the absolute index to in the
// playlist and returns the reloaded list.
func (a *App) cmdMoveTrackToPosition(playlistID, trackID string, to int) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if err := a.st.MoveTrackToPosition(playlistID, trackID, to); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdMoveTrack moves a track within its playlist and returns the reloaded list.
func (a *App) cmdMoveTrack(playlistID, trackID string, delta int) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if err := a.st.MoveTrack(playlistID, trackID, delta); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// playlistShuffleRand returns a uniformly distributed index in [0, n).  It is
// a variable so tests can substitute a deterministic sequence.
var playlistShuffleRand = rand.Intn

// playlistIDSequence collects the track IDs of tracks in order.
func playlistIDSequence(tracks []library.Track) []string {
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return ids
}

// dedupePlaylistTracksOrder removes duplicate songs from tracks in place
// order using the shared duplicate identity (lower-cased artist, album,
// title), keeping the highest-quality copy and the first occurrence on ties.
// It returns the kept tracks in their original relative order and the number
// removed (same rules as the CLI --dedupe-playlist).
func dedupePlaylistTracksOrder(tracks []library.Track) (kept []library.Track, removed int) {
	type dedupeSlot struct {
		pos     int
		quality int
	}
	slots := make(map[string]dedupeSlot, len(tracks))
	for i := range tracks {
		key := library.DuplicateIdentity(tracks[i])
		q := library.QualityOf(tracks[i].Format())
		slot, ok := slots[key]
		if !ok {
			slots[key] = dedupeSlot{pos: i, quality: q}
			continue
		}
		if q > slot.quality {
			slots[key] = dedupeSlot{pos: i, quality: q}
		}
	}
	keepPos := make(map[int]bool, len(slots))
	for _, slot := range slots {
		keepPos[slot.pos] = true
	}
	kept = make([]library.Track, 0, len(slots))
	for i := range tracks {
		if keepPos[i] {
			kept = append(kept, tracks[i])
		}
	}
	return kept, len(tracks) - len(kept)
}

// playlistOrderMatches reports whether the open playlist still has the track
// sequence recorded as target and still contains every track of order, i.e.
// the playlist has not been changed since the shuffle/sort snapshot.
func (a *App) playlistOrderMatches(undo *undoRemove) bool {
	if len(a.plTracks) != len(undo.target) {
		return false
	}
	for i := range undo.target {
		if a.plTracks[i].ID != undo.target[i] {
			return false
		}
	}
	if len(undo.order) != len(undo.target) {
		return false
	}
	present := make(map[string]bool, len(a.plTracks))
	for _, tr := range a.plTracks {
		present[tr.ID] = true
	}
	for _, id := range undo.order {
		if !present[id] {
			return false
		}
	}
	return true
}

// restoredPlaylistOrder returns the pre-operation track sequence for an
// order undo.  Shuffle/sort keep exactly the same track set and are verified
// by playlistOrderMatches; a dedupe removed tracks, so its target is shorter
// and the removed tracks are appended from a fresh store load (if the store
// is available) while the current tracks are matched by ID.
func (a *App) restoredPlaylistOrder(undo *undoRemove) ([]library.Track, bool) {
	if len(undo.target) == len(undo.order) {
		if !a.playlistOrderMatches(undo) {
			return nil, false
		}
		byID := make(map[string]library.Track, len(a.plTracks))
		for _, tr := range a.plTracks {
			byID[tr.ID] = tr
		}
		restored := make([]library.Track, 0, len(a.plTracks))
		for _, id := range undo.order {
			restored = append(restored, byID[id])
		}
		return restored, true
	}
	if len(a.plTracks) != len(undo.target) {
		return nil, false
	}
	for i := range undo.target {
		if a.plTracks[i].ID != undo.target[i] {
			return nil, false
		}
	}
	byID := make(map[string]library.Track, len(undo.order))
	for _, tr := range a.plTracks {
		byID[tr.ID] = tr
	}
	if a.st != nil && len(byID) < len(undo.order) {
		stored, err := a.st.GetPlaylistTracks(undo.playlistID)
		if err != nil {
			return nil, false
		}
		for _, tr := range stored {
			if _, ok := byID[tr.ID]; !ok {
				byID[tr.ID] = tr
			}
		}
	}
	restored := make([]library.Track, 0, len(undo.order))
	for _, id := range undo.order {
		tr, ok := byID[id]
		if !ok {
			return nil, false
		}
		restored = append(restored, tr)
	}
	return restored, true
}

// playlistQueuedMsg carries the valid track IDs of a playlist queued from
// the playlist list level back to Update.
type playlistQueuedMsg struct {
	name  string
	ids   []string
	front bool
	err   error
}

// playlistListQueuedMsg carries the concatenated valid track IDs of every
// visible playlist of the playlist list, in display order, loaded
// asynchronously for queue.append_visible (A).
type playlistListQueuedMsg struct {
	ids []string
	err error
}

// cmdQueueVisiblePlaylists loads the valid tracks of every playlist in
// playlists (display order) as one concatenated ID list so Update can append
// them to the queue tail in a single batch.
func (a *App) cmdQueueVisiblePlaylists(playlists []store.Playlist) tea.Cmd {
	copied := append([]store.Playlist(nil), playlists...)
	return func() tea.Msg {
		if a.st == nil || len(copied) == 0 {
			return playlistListQueuedMsg{}
		}
		var ids []string
		for i := range copied {
			tracks, err := a.st.GetPlaylistTracks(copied[i].ID)
			if err != nil {
				return playlistListQueuedMsg{err: err}
			}
			for j := range tracks {
				ids = append(ids, tracks[j].ID)
			}
		}
		return playlistListQueuedMsg{ids: ids}
	}
}

// cmdQueuePlaylist loads the valid tracks of playlistID in order so Update
// can enqueue them (tail, or front in order for play-next).
func (a *App) cmdQueuePlaylist(playlistID, name string, front bool) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistQueuedMsg{name: name, front: front}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		if err != nil {
			return playlistQueuedMsg{name: name, front: front, err: err}
		}
		ids := make([]string, len(tracks))
		for i := range tracks {
			ids[i] = tracks[i].ID
		}
		return playlistQueuedMsg{name: name, ids: ids, front: front}
	}
}

// cmdReorderPlaylist persists a new playlist track order and reloads the
// playlist's tracks so counts and cached state stay in sync.
func (a *App) cmdReorderPlaylist(playlistID string, ids []string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if err := a.st.ReorderPlaylist(playlistID, ids); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdClearPlaylistTracks removes every track from playlistID and reloads the
// playlist track list and count.
func (a *App) cmdClearPlaylistTracks(playlistID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if _, err := a.st.ClearPlaylistTracks(playlistID); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdTrimPlaylistFrom removes the track at position and everything after it
// from playlistID and reloads the playlist track list and count.
func (a *App) cmdTrimPlaylistFrom(playlistID string, position int) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if _, err := a.st.TrimPlaylistFrom(playlistID, position); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdRestoreClearedPlaylist writes ids back into playlistID in order after an
// undone clear and reloads the playlist track list.
func (a *App) cmdRestoreClearedPlaylist(playlistID string, ids []string) tea.Cmd {
	order := append([]string(nil), ids...)
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if _, err := a.st.RestorePlaylistTracks(playlistID, order); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdInsertTrackAt restores a removed track at its original position.
func (a *App) cmdInsertTrackAt(playlistID, trackID string, position int) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if err := a.st.InsertTrackAt(playlistID, trackID, position); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdCreatePlaylistAndAdd creates a playlist and adds trackID to it.
func (a *App) cmdCreatePlaylistAndAdd(name, trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		pl, err := a.st.CreateUniquePlaylist(name)
		if err != nil {
			return playlistsLoadedMsg{err: err}
		}
		if trackID != "" {
			if err := a.st.AddTrackToPlaylist(pl.ID, trackID, 0); err != nil {
				return playlistsLoadedMsg{err: err}
			}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{
			playlists:       pls,
			err:             err,
			focusPlaylistID: pl.ID,
			successMsg:      fmt.Sprintf(T("playlist_created_added"), pl.Name),
		}
	}
}

// cmdCreatePlaylistAndAddMany creates a playlist named name and appends ids
// in order, used when a whole group is added from the group view.
func (a *App) cmdCreatePlaylistAndAddMany(name string, ids []string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistsLoadedMsg{}
		}
		pl, err := a.st.CreateUniquePlaylist(name)
		if err != nil {
			return playlistsLoadedMsg{err: err}
		}
		for _, id := range ids {
			if err := a.st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
				return playlistsLoadedMsg{err: err}
			}
		}
		pls, err := a.st.GetPlaylists()
		return playlistsLoadedMsg{
			playlists:       pls,
			err:             err,
			focusPlaylistID: pl.ID,
			successMsg:      fmt.Sprintf(T("playlist_created_added"), pl.Name),
		}
	}
}

// cmdRemoveTrackFromPlaylist removes trackID from playlistID and reloads.
func (a *App) cmdRemoveTrackFromPlaylist(playlistID, trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return playlistTracksLoadedMsg{playlistID: playlistID}
		}
		if err := a.st.RemoveTrackFromPlaylist(playlistID, trackID); err != nil {
			return playlistTracksLoadedMsg{playlistID: playlistID, err: err}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		count, _ := a.st.PlaylistTrackCount(playlistID)
		return playlistTracksLoadedMsg{playlistID: playlistID, tracks: tracks, count: count, err: err}
	}
}

// cmdToggleFavorite adds or removes the current track from the Favorites
// playlist and returns a favoriteChangedMsg with the new state.
func (a *App) cmdToggleFavorite(track library.Track) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return noopMsg{}
		}
		in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, track.ID)
		if err != nil {
			log.Printf("cmdToggleFavorite: check in playlist: %v", err)
			return noopMsg{}
		}
		if in {
			if err := a.st.RemoveTrackFromPlaylist(store.FavoritesPlaylistID, track.ID); err != nil {
				log.Printf("cmdToggleFavorite: remove from favorites: %v", err)
				return noopMsg{}
			}
			return favoriteChangedMsg{trackID: track.ID, trackTitle: track.DisplayTitle(), isFavorite: false}
		}
		count, _ := a.st.PlaylistTrackCount(store.FavoritesPlaylistID)
		if err := a.st.AddTrackToPlaylist(store.FavoritesPlaylistID, track.ID, count); err != nil {
			log.Printf("cmdToggleFavorite: add to favorites: %v", err)
			return noopMsg{}
		}
		return favoriteChangedMsg{trackID: track.ID, trackTitle: track.DisplayTitle(), isFavorite: true}
	}
}

// cmdToggleFavoritePlaylist toggles Favorites for every track of playlistID,
// mirroring the TUI group toggle: when any member is already favorited every
// favorited member is removed, otherwise every member is added.  The returned
// favoritesGroupChangedMsg carries the changed track IDs and a localized
// summary label.  An empty playlist yields a no-op message with no label.
func (a *App) cmdToggleFavoritePlaylist(playlistID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || playlistID == "" {
			return favoritesGroupChangedMsg{}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		if err != nil {
			return favoritesGroupChangedMsg{}
		}
		ids := make([]string, 0, len(tracks))
		anyFav := false
		for i := range tracks {
			ids = append(ids, tracks[i].ID)
			if in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, tracks[i].ID); err == nil && in {
				anyFav = true
			}
		}
		if len(ids) == 0 {
			return favoritesGroupChangedMsg{}
		}
		changed := 0
		if anyFav {
			removed := make([]string, 0, len(ids))
			for _, id := range ids {
				in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, id)
				if err != nil || !in {
					continue
				}
				if err := a.st.RemoveTrackFromPlaylist(store.FavoritesPlaylistID, id); err == nil {
					removed = append(removed, id)
					changed++
				}
			}
			label := ""
			if changed > 0 {
				label = fmt.Sprintf(T("favorites_group_removed"), changed)
			}
			return favoritesGroupChangedMsg{ids: removed, favorite: false, changed: changed, label: label}
		}
		added := make([]string, 0, len(ids))
		for _, id := range ids {
			in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, id)
			if err == nil && !in {
				count, _ := a.st.PlaylistTrackCount(store.FavoritesPlaylistID)
				if err := a.st.AddTrackToPlaylist(store.FavoritesPlaylistID, id, count); err == nil {
					added = append(added, id)
					changed++
				}
			}
		}
		label := ""
		if changed > 0 {
			label = fmt.Sprintf(T("favorites_group_added"), changed)
		}
		return favoritesGroupChangedMsg{ids: added, favorite: true, changed: changed, label: label}
	}
}

// favoritesSetLoadedMsg carries the loaded Favorites membership set.
type favoritesSetLoadedMsg struct {
	ids map[string]struct{}
}

// cmdLoadFavoritesSet loads the track IDs in the built-in Favorites playlist
// so track rows can render their favorite marker.
func (a *App) cmdLoadFavoritesSet() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return favoritesSetLoadedMsg{}
		}
		tracks, err := a.st.GetPlaylistTracks(store.FavoritesPlaylistID)
		if err != nil {
			return favoritesSetLoadedMsg{}
		}
		ids := make(map[string]struct{}, len(tracks))
		for i := range tracks {
			ids[tracks[i].ID] = struct{}{}
		}
		return favoritesSetLoadedMsg{ids: ids}
	}
}

// favoriteID reports whether trackID is in the loaded Favorites set.  It is
// false while the favorites set has not been loaded yet.
func (a *App) favoriteID(id string) bool {
	if !a.favoriteSetReady || id == "" {
		return false
	}
	_, ok := a.favoriteSet[id]
	return ok
}

// favoriteMark returns the 2-column favorite marker prefix for trackID:
// a filled heart + space when the track is in Favorites, two spaces
// otherwise.  ok is false while the favorite set has not been loaded (the
// marker column is omitted entirely in that case).
func (a *App) favoriteMark(id string) (string, bool) {
	if !a.favoriteSetReady {
		return "", false
	}
	if _, ok := a.favoriteSet[id]; ok {
		return iconHeartFilled() + " ", true
	}
	return "  ", true
}

// setFavoriteMembership updates the cached set after a favorite toggle.
func (a *App) setFavoriteMembership(id string, favorite bool) {
	if id == "" {
		return
	}
	if !a.favoriteSetReady {
		a.favoriteSetReady = true
		if a.favoriteSet == nil {
			a.favoriteSet = map[string]struct{}{}
		}
	}
	if favorite {
		a.favoriteSet[id] = struct{}{}
		return
	}
	delete(a.favoriteSet, id)
}

// cmdCheckFavorite queries whether trackID is in Favorites and returns
// a favoriteChangedMsg so the UI can update isFavorite.
func (a *App) cmdCheckFavorite(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return favoriteChangedMsg{trackID: trackID, isFavorite: false}
		}
		in, err := a.st.IsTrackInPlaylist(store.FavoritesPlaylistID, trackID)
		if err != nil {
			log.Printf("cmdCheckFavorite: %v", err)
		}
		return favoriteChangedMsg{trackID: trackID, isFavorite: in}
	}
}

// cmdPlayPlaylist loads playlistID's tracks and plays from position pos.
// It replaces filteredIdxs with the playlist's track order.
func (a *App) cmdPlayPlaylist(playlistID string, pos int) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return noopMsg{}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		if err != nil {
			return playlistPlayMsg{err: fmt.Errorf("load playlist: %w", err)}
		}
		if len(tracks) == 0 {
			return playlistPlayMsg{err: fmt.Errorf("%s", T("playlist_tracks_empty"))}
		}
		if pos >= len(tracks) {
			pos = 0
		}
		return playlistPlayMsg{tracks: tracks, startPos: pos}
	}
}

// cmdShufflePlayPlaylist loads playlistID's tracks, shuffles a copy with the
// injectable playlistShuffleRand and plays the shuffled order from the top
// without modifying the saved playlist order.
func (a *App) cmdShufflePlayPlaylist(playlistID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return noopMsg{}
		}
		tracks, err := a.st.GetPlaylistTracks(playlistID)
		if err != nil {
			return playlistPlayMsg{err: fmt.Errorf("load playlist: %w", err)}
		}
		if len(tracks) == 0 {
			return playlistPlayMsg{err: fmt.Errorf("%s", T("playlist_tracks_empty"))}
		}
		shuffled := append([]library.Track(nil), tracks...)
		for i := len(shuffled) - 1; i > 0; i-- {
			j := playlistShuffleRand(i + 1)
			if j < 0 || j > i {
				j = i
			}
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		}
		return playlistPlayMsg{tracks: shuffled, startPos: 0}
	}
}

// playlistPlayMsg asks Update to replace filteredIdxs with the playlist
// track order and play from startPos.  When err is set, the playlist could
// not be loaded and no track list replacement should happen.
type playlistPlayMsg struct {
	tracks   []library.Track
	startPos int
	err      error
}

// respecting single-quoted and double-quoted sub-strings.
// Malformed quoting (unclosed quotes) is handled leniently.
func shellSplit(s string) []string {
	var tokens []string
	var cur strings.Builder
	inSingle := false
	inDouble := false

	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
			} else {
				cur.WriteByte(c)
			}
		case inDouble:
			if c == '"' {
				inDouble = false
			} else {
				cur.WriteByte(c)
			}
		case c == '\'':
			inSingle = true
		case c == '"':
			inDouble = true
		case c == ' ' || c == '\t':
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(c)
		}
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	return tokens
}
