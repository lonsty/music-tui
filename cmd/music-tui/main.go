// Command music-tui is a terminal music player for local audio files.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/store"
	"github.com/lonsty/music-tui/internal/tui"
)

// version is the program version, injected at build time via
// -ldflags "-X main.version=vX.Y.Z". Development builds show "dev".
var version = "dev"

// buildInfoVersion returns the module version from Go build info, or "" when
// unavailable. It is a variable so tests can replace it.
var buildInfoVersion = func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info == nil {
		return ""
	}
	if info.Main.Version == "" || info.Main.Version == "(devel)" {
		return ""
	}
	return info.Main.Version
}

// resolveVersion prefers the build-time injected version, falling back to the
// Go module build info (used by `go install ...@version`) and finally "dev".
func resolveVersion() string {
	if version != "" && version != "dev" {
		return version
	}
	if v := buildInfoVersion(); v != "" {
		return v
	}
	return "dev"
}

func main() {
	cli := parseArgsFull(os.Args[1:], os.Stdout, os.Stderr)
	if !cli.run {
		os.Exit(cli.code)
	}
	if cli.completionScript != "" {
		_, _ = os.Stdout.WriteString(cli.completionScript)
		os.Exit(0)
	}
	musicDirArg := cli.musicDir

	if err := tui.ValidateKeyRegistry(); err != nil {
		fmt.Fprintf(os.Stderr, "invalid key registry: %v\n", err)
		os.Exit(1)
	}

	// ── Open (or create) the persistent database ──────────────────────────
	dataDir, err := store.DataDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve data dir: %v\n", err)
		os.Exit(1)
	}
	dbPath := filepath.Join(dataDir, "music-tui.db")
	if cli.importBackup != "" {
		code := runImportBackup(dbPath, cli.importBackup, cli.dryRun, os.Stdout, os.Stderr)
		os.Exit(code)
	}
	sortDesc = cli.sortDesc
	sortByField = strings.TrimSpace(cli.sortBy)
	if sortByField == "" {
		switch strings.TrimSpace(cli.historySortField) {
		case "plays", "last_played":
			sortByField = strings.TrimSpace(cli.historySortField)
		}
	}
	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = st.Close() }()

	primePlayCounts(st)
	primeSearchPlayCounts(st)
	excludeSkippedQueue = cli.excludeSkipped

	if cli.exportBackup != "" {
		code := runExportBackup(st, cli.exportBackup, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}

	// ── One-shot M3U export mode: write the file and exit before any audio
	// or session work starts.
	if cli.exportPlaylist != "" {
		code := runExportPlaylist(st, cli.exportPlaylist, cli.exportOut, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.importPlaylist != "" {
		code := runImportPlaylist(st, cli.importPlaylist, cli.importName, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listPlaylists {
		code := runListPlaylists(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listPlaylistsJSON {
		code := runListPlaylistsJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listAlbums {
		code := runListAlbums(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listAlbumsJSON {
		code := runListAlbumsJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listArtists {
		code := runListArtists(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listArtistsJSON {
		code := runListArtistsJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listGenres {
		code := runListGenres(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listGenresJSON {
		code := runListGenresJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queuePaths) > 0 {
		code := runQueueTracks(st, cli.queuePaths, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queueNextPaths) > 0 {
		code := runQueueNext(st, cli.queueNextPaths, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.importQueueNext != "" {
		code := runImportQueueNext(st, cli.importQueueNext, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.searchQuery != "" {
		var code int
		if cli.exportOut != "" {
			code = runSearchExport(st, cli.searchQuery, cli.exportOut, cli.absoluteExport, cli.csvExport, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		} else {
			code = runSearchTracks(st, cli.searchQuery, false, false, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		}
		_ = st.Close()
		os.Exit(code)
	}
	if cli.searchQueue != "" {
		code := runSearchTracks(st, cli.searchQueue, true, cli.dryRun, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.searchQueueNext != "" {
		code := runSearchQueueNext(st, cli.searchQueueNext, cli.dryRun, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.searchJSON != "" {
		code := runSearchJSON(st, cli.searchJSON, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.trackInfo != "" {
		code := runTrackInfo(st, cli.trackInfo, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.trackInfoJSON != "" {
		code := runTrackInfoJSON(st, cli.trackInfoJSON, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listTracks {
		code := runListTracks(st, cli.exportOut, cli.absoluteExport, cli.csvExport, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listTracksJSON {
		code := runListTracksJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.stats {
		code := runStats(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.statsJSON {
		code := runStatsJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listeningStatsExport != "" && (cli.listeningStats || cli.listeningStatsJSON) {
		code := runListeningStatsExport(st, cli.listeningStatsExport, cli.exportQuery, cli.listeningStatsDays, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listeningStatsExportArtists != "" && (cli.listeningStats || cli.listeningStatsJSON) {
		code := runListeningStatsExportArtistsTop(st, cli.listeningStatsExportArtists, cli.exportQuery, cli.listeningStatsDays, cli.listeningStatsTop, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listeningStatsExportAlbums != "" && (cli.listeningStats || cli.listeningStatsJSON) {
		code := runListeningStatsExportAlbumsTop(st, cli.listeningStatsExportAlbums, cli.exportQuery, cli.listeningStatsDays, cli.listeningStatsTop, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listeningStatsExportGenres != "" && (cli.listeningStats || cli.listeningStatsJSON) {
		code := runListeningStatsExportGenresTop(st, cli.listeningStatsExportGenres, cli.exportQuery, cli.listeningStatsDays, cli.listeningStatsTop, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playLogM3U != "" && (cli.playLog || cli.playLogJSON) {
		code := runPlayLogExport(st, cli.playLogM3U, cli.exportQuery, cli.historyLimit, cli.listeningStatsDays, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playLog {
		code := runPlayLog(st, cli.exportQuery, cli.historyLimit, cli.listeningStatsDays, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playLogJSON {
		code := runPlayLogJSON(st, cli.exportQuery, cli.historyLimit, cli.listeningStatsDays, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listeningStats {
		code := runListeningStatsTop(st, cli.exportQuery, cli.historyLimit, cli.listeningStatsDays, cli.listeningStatsTop, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listeningStatsJSON {
		code := runListeningStatsJSONTop(st, cli.exportQuery, cli.historyLimit, cli.listeningStatsDays, cli.listeningStatsTop, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.scrobbleExport {
		code := runScrobbleExport(st, cli.exportQuery, cli.historyLimit, cli.historyDays, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.scrobbleExportJSON {
		code := runScrobbleExportJSON(st, cli.exportQuery, cli.historyLimit, cli.historyDays, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sessionInfo {
		code := runSessionInfo(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sessionInfoJSON {
		code := runSessionInfoJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.missingFiles && cli.exportOut != "" {
		code := runMissingFilesExport(st, cli.exportOut, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.missingFilesJSON && cli.exportOut != "" {
		code := runMissingFilesExport(st, cli.exportOut, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.missingFiles {
		code := runMissingFiles(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.missingFilesJSON {
		code := runMissingFilesJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.pruneMissing {
		code := runPruneMissing(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.pruneDuplicates {
		code := runPruneDuplicates(st, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.duplicateReportM3U != "" && (cli.duplicateReport || cli.duplicateReportJSON) {
		code := runDuplicateReportM3U(st, cli.duplicateReportM3U, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.duplicateReportM3UAll != "" && (cli.duplicateReport || cli.duplicateReportJSON) {
		code := runDuplicateReportM3UAll(st, cli.duplicateReportM3UAll, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.duplicateReport {
		code := runDuplicateReport(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.duplicateReportJSON {
		code := runDuplicateReportJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportQueue != "" {
		code := runExportQueue(st, cli.exportQueue, cli.exportQuery, cli.absoluteExport, cli.csvExport, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueTracks {
		code := runQueueTracksList(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueJSON {
		code := runQueueJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.renamePlaylist != "" {
		code := runRenamePlaylist(st, cli.renamePlaylist, cli.renameTo, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.deletePlaylist != "" {
		code := runDeletePlaylist(st, cli.deletePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.importQueue != "" {
		code := runImportQueue(st, cli.importQueue, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistTracks != "" {
		code := runPlaylistTracks(st, cli.playlistTracks, cli.exportOut, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistTracksJSON != "" {
		code := runPlaylistTracksJSON(st, cli.playlistTracksJSON, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.favoritePaths) > 0 {
		code := runFavoriteTracks(st, cli.favoritePaths, true, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.unfavoritePaths) > 0 {
		code := runFavoriteTracks(st, cli.unfavoritePaths, false, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.favoriteSearch) > 0 {
		code := runFavoriteSearchMutation(st, cli.favoriteSearch, true, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.favoritePlaylist != "" {
		code := runFavoritePlaylist(st, cli.favoritePlaylist, true, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.unfavoritePlaylist != "" {
		code := runFavoritePlaylist(st, cli.unfavoritePlaylist, false, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.favoriteGroup) > 0 {
		code := runFavoriteGroup(st, cli.favoriteGroup, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.unfavoriteSearch) > 0 {
		code := runFavoriteSearchMutation(st, cli.unfavoriteSearch, false, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearFavorites {
		code := runClearFavorites(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.ratingPaths) > 0 {
		code := runRateTracks(st, cli.ratingPaths, cli.ratingStars, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.ratingSearch) > 0 {
		code := runRateSearch(st, cli.ratingSearch, cli.ratingStars, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.ratingPlaylist != "" {
		code := runRatePlaylist(st, cli.ratingPlaylist, cli.ratingStars, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearRatings {
		code := runClearRatings(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listFavorites {
		code := runListFavorites(st, cli.exportOut, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listFavoritesJSON {
		code := runListFavoritesJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistAdd != "" {
		code := runPlaylistAddTracks(st, cli.playlistAdd, cli.playlistTrackPaths, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistPrepend != "" {
		code := runPlaylistPrepend(st, cli.playlistPrepend, cli.playlistTrackPaths, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistInsertSearch != "" {
		code := runPlaylistInsertSearch(st, cli.playlistInsertSearch, cli.playlistQuery, cli.sortBy, cli.historyLimit, cli.playlistInsertPosition, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistInsert != "" {
		code := runPlaylistInsertTracks(st, cli.playlistInsert, cli.playlistTrackPaths, cli.playlistInsertPosition, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.removeMissingAllPlaylists {
		code := runRemoveMissingFromAllPlaylists(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.removeMissingFromPlaylist != "" {
		code := runRemoveMissingFromPlaylist(st, cli.removeMissingFromPlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearPlaylist != "" {
		code := runClearPlaylist(st, cli.clearPlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.trimPlaylist != "" {
		code := runTrimPlaylist(st, cli.trimPlaylist, cli.toPosition, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistRemove != "" {
		code := runPlaylistRemoveTracks(st, cli.playlistRemove, cli.playlistTrackPaths, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistAddSearch != "" {
		code := runPlaylistSearchMutation(st, cli.playlistAddSearch, cli.playlistQuery, cli.sortBy, cli.historyLimit, true, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistRemoveSearch != "" {
		code := runPlaylistSearchMutation(st, cli.playlistRemoveSearch, cli.playlistQuery, cli.sortBy, cli.historyLimit, false, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sortPlaylist != "" {
		code := runSortPlaylist(st, cli.sortPlaylist, cli.sortBy, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.movePlaylistTrack != "" {
		code := runMovePlaylistTrack(st, cli.movePlaylistTrack, cli.playlistTrackPaths, cli.toPosition, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.movePlaylist != "" {
		code := runMovePlaylist(st, cli.movePlaylist, cli.toPosition, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sortQueue {
		code := runSortQueue(st, cli.sortBy, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.shufflePlaylist != "" {
		code := runShufflePlaylist(st, cli.shufflePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.reversePlaylist != "" {
		code := runReversePlaylist(st, cli.reversePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sortPlaylists {
		code := runSortPlaylists(st, cli.sortBy, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.reversePlaylists {
		code := runReversePlaylists(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.copyPlaylist != "" {
		code := runCopyPlaylist(st, cli.copyPlaylist, cli.copyTo, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.mergePlaylist != "" {
		code := runMergePlaylist(st, cli.mergePlaylist, cli.intoPlaylist, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.prependPlaylist != "" {
		code := runPrependPlaylist(st, cli.prependPlaylist, cli.intoPlaylist, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistDiff != "" {
		code := runPlaylistDiff(st, cli.playlistDiff, cli.againstPlaylist, cli.diffCommon, cli.diffOnlyInTarget, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistDiffJSON != "" {
		code := runPlaylistDiffJSON(st, cli.playlistDiffJSON, cli.againstPlaylist, cli.diffCommon, cli.diffOnlyInTarget, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.dedupePlaylist != "" {
		code := runDedupePlaylist(st, cli.dedupePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.dedupeAllPlaylists {
		code := runDedupeAllPlaylists(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportAllPlaylists {
		code := runExportAllPlaylists(st, cli.exportDir, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportAllLyrics {
		code := runExportAllLyrics(st, cli.exportDir, cli.exportQuery, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportAlbums {
		code := runExportAlbumGroups(st, cli.exportDir, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportArtists {
		code := runExportArtistGroups(st, cli.exportDir, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportGenres {
		code := runExportGenreGroups(st, cli.exportDir, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.importAllPlaylists != "" {
		code := runImportAllPlaylists(st, cli.importAllPlaylists, cli.importName, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.getSetting != "" {
		code := runGetSetting(st, cli.getSetting, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.printPaths {
		code := runPaths(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.printPathsJSON {
		code := runPathsJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.checkDB {
		code := runCheckDB(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.checkDBJSON {
		code := runCheckDBJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.dbOrphans {
		code := runDBOrphans(st, false, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.dbOrphansJSON {
		code := runDBOrphans(st, true, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.pruneOrphans {
		code := runPruneOrphans(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.vacuumDB {
		code := runVacuumDB(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.setSettings) > 0 {
		code := runSetSettings(st, cli.setSettings, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listSettings {
		code := runListSettings(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listSettingsJSON {
		code := runListSettingsJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.unsetSettings) > 0 {
		code := runUnsetSettings(st, cli.unsetSettings, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.saveQueuePlaylist != "" {
		code := runSaveQueuePlaylist(st, cli.saveQueuePlaylist, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.createPlaylist != "" {
		code := runCreatePlaylist(st, cli.createPlaylist, cli.playlistTrackPaths, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearQueue {
		code := runClearQueue(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearQueueSkipped {
		code := runClearQueueSkipped(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueRemoveSkipped {
		code := runQueueRemoveSkipped(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queueSkip) > 0 || len(cli.queueSkipPlaylist) > 0 || len(cli.queueSkipSearch) > 0 || len(cli.queueUnskip) > 0 || len(cli.queueUnskipPlaylist) > 0 || len(cli.queueUnskipSearch) > 0 {
		req := queueSkipRequest{
			skipPaths:       cli.queueSkip,
			skipPlaylists:   cli.queueSkipPlaylist,
			skipQueries:     cli.queueSkipSearch,
			unskipPaths:     cli.queueUnskip,
			unskipPlaylists: cli.queueUnskipPlaylist,
			unskipQueries:   cli.queueUnskipSearch,
		}
		code := runQueueSkip(st, req, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queueRemove) > 0 || len(cli.queueRemovePlaylist) > 0 || len(cli.queueRemoveSearch) > 0 {
		code := runQueueRemoveMixed(st, cli.queueRemovePlaylist, cli.queueRemove, cli.queueRemoveSearch, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueMissingLast {
		code := runQueueMissingLast(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.dedupeQueue {
		code := runDedupeQueue(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePruneDuplicates {
		code := runQueuePruneDuplicates(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePrune {
		code := runQueuePrune(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queueInsertSearch) > 0 {
		code := runQueueInsertSearch(st, cli.queueInsertSearch, cli.sortBy, cli.historyLimit, cli.toIndex, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queueInsert) > 0 {
		code := runQueueInsertAt(st, cli.queueInsert, cli.toIndex, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueMove != "" {
		code := runQueueMove(st, cli.queueMove, cli.toIndex, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueReverse {
		code := runQueueReverse(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.shuffleQueue {
		code := runShuffleQueue(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePlaylistInsert != "" {
		code := runQueuePlaylistInsert(st, cli.queuePlaylistInsert, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.toIndex, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePlaylist != "" {
		code := runQueueFromPlaylist(st, cli.queuePlaylist, false, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePlaylistNext != "" {
		code := runQueueFromPlaylist(st, cli.queuePlaylistNext, true, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.historyRemove) > 0 || len(cli.historyRemoveSearch) > 0 || len(cli.historyRemovePlaylist) > 0 {
		code := runRemoveHistory(st, cli.historyRemove, cli.historyRemoveSearch, cli.historyRemovePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.statsRemove) > 0 || len(cli.statsRemoveSearch) > 0 || len(cli.statsRemovePlaylist) > 0 {
		code := runRemoveStats(st, cli.statsRemove, cli.statsRemoveSearch, cli.statsRemovePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.playLogRemove) > 0 || len(cli.playLogRemoveSearch) > 0 || len(cli.playLogRemovePlaylist) > 0 {
		code := runRemovePlayLog(st, cli.playLogRemove, cli.playLogRemoveSearch, cli.playLogRemovePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearHistory {
		code := runClearHistory(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearStats {
		code := runClearStats(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearPlayLog {
		code := runClearPlayLog(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.recordPlay) > 0 || len(cli.recordPlaySearch) > 0 {
		code := runRecordPlays(st, cli.recordPlay, cli.recordPlaySearch, cli.playedAt, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	setLyricsOffsetAdjust(cli.lyricsOffsetAddSet, cli.lyricsOffsetAdd)
	if cli.lyricsOffsetSearch != "" {
		code := runLyricsOffsetSearch(st, cli.lyricsOffsetSearch, cli.offsetMs, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsOffsetPlaylist != "" {
		code := runLyricsOffsetPlaylist(st, cli.lyricsOffsetPlaylist, cli.offsetMs, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.lyricsOffsetsRemoveSearch) > 0 || len(cli.lyricsOffsetsRemovePlaylist) > 0 {
		code := runRemoveLyricsOffsets(st, cli.lyricsOffsetsRemovePlaylist, cli.lyricsOffsetsRemoveSearch, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsOffset != "" {
		code := runLyricsOffset(st, cli.lyricsOffset, cli.offsetMs, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsExport != "" {
		code := runLyricsExport(st, cli.lyricsExport, false, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsExportJSON != "" {
		code := runLyricsExport(st, cli.lyricsExportJSON, true, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearLyricsOffsets {
		code := runClearLyricsOffsets(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsCacheInfo {
		code := runLyricsCacheInfo(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearLyricsCache {
		code := runClearLyricsCache(cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearSearchHistory {
		code := runClearSearchHistory(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.searchHistoryRemove) > 0 {
		code := runRemoveSearchHistory(st, cli.searchHistoryRemove, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listSearchHistory {
		code := runListSearchHistory(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listSearchHistoryJSON {
		code := runListSearchHistoryJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.coverCacheInfo {
		code := runCoverCacheInfo(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearCoverCache {
		code := runClearCoverCache(cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listLyricsOffsets {
		code := runListLyricsOffsets(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listLyricsOffsetsJSON {
		code := runListLyricsOffsetsJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listResumePositions {
		code := runListResumePositions(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listResumePositionsJSON {
		code := runListResumePositionsJSON(st, cli.exportQuery, cli.sortBy, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearResumePositions {
		code := runClearResumePositions(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.history {
		code := runHistory(st, cli.exportOut, cli.exportQuery, cli.historySortField, cli.historyLimit, cli.historyDays, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.topPlayed {
		code := runTopPlayed(st, cli.exportOut, cli.exportQuery, cli.historySortField, cli.historyLimit, cli.historyDays, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.historyJSON {
		code := runHistoryJSON(st, cli.exportQuery, cli.historySortField, cli.historyLimit, cli.historyDays, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.topPlayedJSON {
		code := runTopPlayedJSON(st, cli.exportQuery, cli.historySortField, cli.historyLimit, cli.historyDays, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.syncLibrary {
		dir, _ := st.GetSetting(store.KeyMusicDir)
		if dir == "" {
			dir = resolveMusicDir(musicDirArg)
			_ = st.SetSetting(store.KeyMusicDir, dir)
		}
		code := runSync(st, dir, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.syncJSON {
		dir, _ := st.GetSetting(store.KeyMusicDir)
		if dir == "" {
			dir = resolveMusicDir(musicDirArg)
			_ = st.SetSetting(store.KeyMusicDir, dir)
		}
		code := runSyncJSON(st, dir, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}

	// ── Load persisted settings ───────────────────────────────────────────
	musicDir, _ := st.GetSetting(store.KeyMusicDir)
	if musicDir == "" {
		musicDir = resolveMusicDir(musicDirArg)
		_ = st.SetSetting(store.KeyMusicDir, musicDir)
	}

	// ── Load tracks from DB ───────────────────────────────────────────────
	tracks, err := st.AllTracks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load tracks: %v\n", err)
		os.Exit(1)
	}

	// ── Restore last session ──────────────────────────────────────────────
	sess := loadSession(st)

	// ── Initialise audio player ───────────────────────────────────────────
	player, err := audio.NewPlayer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialise audio: %v\n", err)
		os.Exit(1)
	}

	app := tui.NewApp(player, st, musicDir, tracks, sess)

	p := tea.NewProgram(
		app,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	app.WithProgram(p)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running program: %v\n", err)
		os.Exit(1)
	}

	app.Cleanup()
}

// loadSession reads all persisted playback state from the DB.
// Returns nil when there is no previous session to restore.
func loadSession(st *store.Store) *tui.SessionState {
	settings, _ := st.GetSettings(
		store.KeyLastTrackID, store.KeyLastPositionMs, store.KeyWasPlaying,
		store.KeyVolume, store.KeyPlayMode, store.KeyRetroIdx, store.KeyChip8Options,
		store.KeyQueueIDs, store.KeyQueueSkipped, store.KeyLocalView,
	)
	get := func(key string) string {
		return settings[key]
	}
	atoi := func(s string, def int) int {
		if s == "" {
			return def
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return def
		}
		return n
	}
	atof := func(s string, def float64) float64 {
		if s == "" {
			return def
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return def
		}
		return f
	}

	queueIDs := parseQueueIDs(get(store.KeyQueueIDs))
	queueSkipped := parseQueueIDs(get(store.KeyQueueSkipped))

	lastTrackID := get(store.KeyLastTrackID)
	if lastTrackID == "" {
		// No previous session.  -1 marks "volume not saved" so NewApp falls
		// back to 1.0; an explicit 0 (muted) is preserved.
		return &tui.SessionState{
			Volume:       atof(get(store.KeyVolume), -1),
			PlayMode:     atoi(get(store.KeyPlayMode), 0),
			RetroIdx:     atoi(get(store.KeyRetroIdx), 0),
			Chip8Options: get(store.KeyChip8Options),
			QueueIDs:     queueIDs,
			QueueSkipped: queueSkipped,
			LocalView:    normalizeLocalView(get(store.KeyLocalView)),
		}
	}

	return &tui.SessionState{
		LastTrackID:    lastTrackID,
		LastPositionMs: int64(atoi(get(store.KeyLastPositionMs), 0)),
		WasPlaying:     get(store.KeyWasPlaying) == store.ValWasPlayingYes,
		Volume:         atof(get(store.KeyVolume), -1),
		PlayMode:       atoi(get(store.KeyPlayMode), 0),
		RetroIdx:       atoi(get(store.KeyRetroIdx), 0),
		Chip8Options:   get(store.KeyChip8Options),
		QueueIDs:       queueIDs,
		QueueSkipped:   queueSkipped,
		LocalView:      normalizeLocalView(get(store.KeyLocalView)),
	}
}

// normalizeLocalView maps a persisted local_view setting to its canonical
// value; missing or unknown values yield the default "tracks".
func normalizeLocalView(raw string) string {
	switch strings.TrimSpace(raw) {
	case store.ValLocalViewAlbums:
		return store.ValLocalViewAlbums
	case store.ValLocalViewArtists:
		return store.ValLocalViewArtists
	case store.ValLocalViewGenres:
		return store.ValLocalViewGenres
	default:
		return store.ValLocalViewTracks
	}
}

// parseQueueIDs decodes the persisted play-queue JSON array.  Malformed or
// empty values yield nil so the queue simply starts empty.
