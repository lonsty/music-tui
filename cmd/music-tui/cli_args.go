package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// parseArgs parses command-line arguments. It returns run=false with an exit
// code when the process should exit without starting the TUI (version, help
// or an invalid option). On success musicDir is the optional positional
// music directory argument (empty when absent).
type cliArgs struct {
	run                         bool
	musicDir                    string
	code                        int
	exportPlaylist              string   // playlist name for --export-playlist mode
	exportOut                   string   // output path for --export-out
	exportQuery                 string   // query filter for --export-playlist
	absoluteExport              bool     // write absolute track paths in exported M3U files
	importPlaylist              string   // M3U path for --import-playlist mode
	importName                  string   // optional playlist name for --import-name
	listPlaylists               bool     // print playlists and exit
	listPlaylistsJSON           bool     // print playlists as JSON and exit
	listAlbums                  bool     // print album groups and exit
	listAlbumsJSON              bool     // print album groups as JSON and exit
	listArtists                 bool     // print artist groups and exit
	listArtistsJSON             bool     // print artist groups as JSON and exit
	listGenres                  bool     // print genre groups and exit
	listGenresJSON              bool     // print genre groups as JSON and exit
	exportGenres                bool     // export every genre group as M3U and exit
	favoritePaths               []string // track paths to add to favorites and exit
	unfavoritePaths             []string // track paths to remove from favorites and exit
	favoriteSearch              []string // search queries whose matches are added to favorites and exit
	unfavoriteSearch            []string // search queries whose matches are removed from favorites and exit
	favoritePlaylist            string   // playlist name whose tracks are added to favorites
	unfavoritePlaylist          string   // playlist name whose tracks are removed from favorites
	favoriteGroup               []string // field=value selectors whose tracks toggle favorites
	listFavorites               bool     // print favorites playlist tracks and exit
	listFavoritesJSON           bool     // print favorites playlist tracks as JSON and exit
	clearFavorites              bool     // clear the favorites playlist and exit
	ratingPaths                 []string // track paths to rate and exit
	ratingSearch                []string // queries whose matches get a rating
	ratingPlaylist              string   // playlist name whose tracks get a rating
	ratingStars                 int      // star rating (0..5) for --rate / --rate-search / --rate-playlist
	ratingStarsSet              bool     // whether --stars was explicitly provided
	clearRatings                bool     // reset every track rating and exit
	queuePaths                  []string // audio paths to append to the persisted queue
	queueNextPaths              []string // audio paths to insert at the front of the persisted queue
	importQueueNext             string   // M3U path whose tracks are inserted at the front of the persisted queue
	searchQuery                 string   // print matching tracks and exit
	searchQueue                 string   // append matching tracks to the queue and exit
	searchQueueNext             string   // insert matching tracks at the front of the queue and exit
	searchJSON                  string   // print matching tracks as JSON and exit
	trackInfo                   string   // track path to describe and exit
	trackInfoJSON               string   // track path to describe as JSON and exit
	listTracks                  bool     // print every library track and exit
	listTracksJSON              bool     // print every library track as JSON and exit
	stats                       bool     // print library statistics and exit
	statsJSON                   bool     // print library statistics as JSON and exit
	listeningStats              bool     // print listening statistics from the play log and exit
	listeningStatsJSON          bool     // print listening statistics from the play log as JSON and exit
	listeningStatsExport        string   // write listened tracks to this M3U path (with --listening-stats[-json])
	listeningStatsExportArtists string   // write top-artist tracks to this M3U path (with --listening-stats[-json])
	listeningStatsExportAlbums  string   // write top-album tracks to this M3U path (with --listening-stats[-json])
	listeningStatsExportGenres  string   // write top-genre tracks to this M3U path (with --listening-stats[-json])
	listeningStatsDays          int      // restrict listening stats to the last N UTC days (0 = all)
	listeningStatsTop           int      // override the listening-stats ranking cap (0 = use setting)
	playLog                     bool     // list every play-log row and exit
	playLogJSON                 bool     // list every play-log row as JSON and exit
	playLogM3U                  string   // write play-log tracks to this M3U path (with --play-log[-json])
	csvExport                   bool     // write CSV instead of M3U (with --export-playlist / --playlist-tracks and --export-out)
	missingFiles                bool     // report library tracks whose files are missing and exit
	missingFilesJSON            bool     // report missing files as JSON and exit
	pruneMissing                bool     // remove library tracks whose files are missing and exit
	pruneDuplicates             bool     // remove non-best duplicate copies from the library and exit
	duplicateReport             bool     // report duplicate tracks and exit
	duplicateReportJSON         bool     // report duplicate tracks as JSON and exit
	duplicateReportM3U          string   // write best duplicate members to this M3U path (with --duplicate-report[-json])
	duplicateReportM3UAll       string   // write all duplicate members to this M3U path (with --duplicate-report[-json])
	exportQueue                 string   // write the saved queue as M3U and exit
	queueTracks                 bool     // print the saved queue's tracks and exit
	queueJSON                   bool     // print the saved queue as JSON and exit
	renamePlaylist              string   // playlist name to rename
	renameTo                    string   // new name for --rename-playlist
	deletePlaylist              string   // playlist name to delete
	importQueue                 string   // M3U path whose tracks are appended to the saved queue
	syncLibrary                 bool     // run an incremental library sync and exit
	syncJSON                    bool     // run an incremental library sync and print JSON and exit
	playlistTracks              string   // print the named playlist's tracks and exit
	playlistTracksJSON          string   // print the named playlist's tracks as JSON and exit
	playlistAdd                 string   // playlist name to append --track paths to
	playlistPrepend             string   // playlist name to prepend --track paths to
	prependPlaylist             string   // source playlist name for --prepend-playlist
	playlistInsert              string   // playlist name to insert --track paths into at --to-position
	playlistInsertSearch        string   // playlist name to insert query matches into at --to-position
	playlistInsertPosition      int      // zero-based insert position for --playlist-insert
	playlistRemove              string   // playlist name to remove --track paths from
	clearPlaylist               string   // playlist name to clear
	removeMissingFromPlaylist   string   // playlist name whose dangling rows are removed
	removeMissingAllPlaylists   bool     // remove dangling rows from every playlist
	trimPlaylist                string   // playlist name to trim from --to-position onward
	playlistAddSearch           string   // playlist name to append query matches to
	playlistRemoveSearch        string   // playlist name to remove query matches from
	playlistQuery               string   // query for --playlist-add-search / --playlist-remove-search
	playlistTrackPaths          []string // audio paths for --playlist-add / --playlist-remove
	history                     bool     // print recently played tracks (or export with --export-out)
	topPlayed                   bool     // print most played tracks (or export with --export-out)
	historyJSON                 bool     // print recently played tracks as JSON and exit
	historySortField            string   // field to sort --history / --top-played output by
	historyLimit                int      // max entries printed by --history / --top-played (0 = no limit)
	historyDays                 int      // restrict --history[-json] / --top-played[-json] / --scrobble-export[-json] to the last N UTC days (0 = all)
	sessionInfo                 bool     // print the saved playback session and exit
	sessionInfoJSON             bool     // print the saved playback session as JSON and exit
	scrobbleExport              bool     // export play history as oldest-first scrobble lines
	scrobbleExportJSON          bool     // export play history as oldest-first scrobble JSON
	topPlayedJSON               bool     // print most played tracks as JSON and exit
	sortPlaylist                string   // playlist name to sort
	sortPlaylists               bool     // sort the playlist list by --sort-by and exit
	reversePlaylists            bool     // reverse the playlist list order and exit
	sortQueue                   bool     // sort the persisted play queue and exit
	shufflePlaylist             string   // playlist name to shuffle
	reversePlaylist             string   // playlist name to reverse
	sortBy                      string   // sort field for --sort-playlist
	sortDesc                    bool     // reverse --sort-by / --sort-by-field sorted output
	copyPlaylist                string   // playlist name to duplicate
	copyTo                      string   // optional new name for --copy-playlist
	mergePlaylist               string   // source playlist name for --merge-playlist
	playlistDiff                string   // source playlist name for --playlist-diff
	againstPlaylist             string   // target playlist name for --playlist-diff
	diffCommon                  bool     // show common tracks for --playlist-diff
	diffOnlyInTarget            bool     // show tracks only in the target playlist for --playlist-diff
	playlistDiffJSON            string   // source playlist name for --playlist-diff-json
	intoPlaylist                string   // destination playlist name for --merge-playlist
	exportAllPlaylists          bool     // export every playlist as M3U and exit
	exportAllLyrics             bool     // export local lyrics of every track to files and exit
	exportAlbums                bool     // export every album group as M3U and exit
	exportArtists               bool     // export every artist group as M3U and exit
	exportDir                   string   // output directory for --export-all-playlists / --export-albums / --export-artists
	importAllPlaylists          string   // directory of M3U files to import as playlists
	clearQueue                  bool     // clear the persisted play queue and exit
	clearQueueSkipped           bool     // clear every skip marker of the persisted play queue and exit
	queueRemoveSkipped          bool     // remove skipped entries of the persisted play queue and exit
	queueRemove                 []string // track paths to remove from the persisted queue
	queueRemovePlaylist         []string // playlist names whose tracks are removed from the persisted play queue
	queueRemoveSearch           []string // search queries whose matching tracks are removed from the persisted play queue
	queuePrune                  bool     // remove dangling IDs from the persisted queue
	queuePruneDuplicates        bool     // remove non-best duplicate-identity entries from the persisted queue
	queueSkip                   []string // track paths to mark as skipped in the queue (repeatable)
	queueSkipPlaylist           []string // playlist names whose queued tracks are marked skipped (repeatable)
	queueSkipSearch             []string // search queries whose matching queued tracks are marked skipped (repeatable)
	queueUnskip                 []string // track paths to clear skipped flag in the queue (repeatable)
	queueUnskipPlaylist         []string // playlist names whose queued tracks are unskipped (repeatable)
	queueUnskipSearch           []string // search queries whose matching queued tracks are unskipped (repeatable)
	excludeSkipped              bool     // omit skipped queue entries from queue export/save/list modes
	queueMissingLast            bool     // move dangling queue entries to the end
	queueMove                   string   // track path to move within the persisted queue
	queueInsert                 []string // track paths to insert into the persisted queue at --to-index
	queueInsertSearch           []string // search queries whose matches are inserted into the persisted queue at --to-index
	toIndex                     int      // zero-based target index for --queue-move
	queueReverse                bool     // reverse the persisted queue order
	shuffleQueue                bool     // shuffle the persisted queue order and exit
	toIndexSet                  bool     // whether --to-index was explicitly provided
	dedupeQueue                 bool     // remove duplicate IDs from the persisted queue
	historyRemove               []string // track paths to remove from the persisted play history
	statsRemove                 []string // track paths to remove from the cumulative play statistics
	playLogRemove               []string // track paths whose play-log rows to remove
	historyRemoveSearch         []string // search queries whose matches are removed from the play history
	statsRemoveSearch           []string // search queries whose matches are removed from the play statistics
	playLogRemoveSearch         []string // search queries whose matches have their play-log rows removed
	historyRemovePlaylist       []string // playlists whose tracks are removed from the play history
	statsRemovePlaylist         []string // playlists whose tracks are removed from the play statistics
	playLogRemovePlaylist       []string // playlists whose tracks have their play-log rows removed
	movePlaylist                string   // playlist name to move within the playlist order
	movePlaylistTrack           string   // playlist name containing a track to move
	toPosition                  int      // zero-based target position for --move-playlist
	toPositionSet               bool     // whether --to-position was explicitly provided
	clearHistory                bool     // clear the recently-played history and exit
	clearStats                  bool     // clear cumulative play statistics and exit
	clearPlayLog                bool     // clear the append-only play log and exit
	recordPlay                  []string // track paths to record a play for (repeatable)
	recordPlaySearch            []string // search queries whose matches get a play recorded (repeatable)
	playedAt                    int64    // Unix seconds for --record-play[-search] (0 = now)
	lyricsOffset                string   // track path to set a lyrics offset for
	lyricsOffsetSearch          string   // search query whose matches get a lyrics offset
	lyricsOffsetPlaylist        string   // playlist name whose tracks get a lyrics offset
	lyricsOffsetsRemoveSearch   []string // queries whose matches lose their saved lyrics offset
	lyricsOffsetsRemovePlaylist []string // playlists whose tracks lose their saved lyrics offset
	lyricsExport                string   // track path to export local lyrics for
	lyricsExportJSON            string   // track path to export local lyrics as JSON
	offsetMs                    int64    // lyrics offset in milliseconds for --lyrics-offset
	lyricsOffsetAdd             int64    // relative adjustment in ms for --lyrics-offset-add
	lyricsOffsetAddSet          bool     // whether --lyrics-offset-add was provided
	clearLyricsOffsets          bool     // delete every saved lyrics offset and exit
	clearLyricsCache            bool     // delete every cached online lyrics entry and exit
	lyricsCacheInfo             bool     // print online lyrics cache entry count and size
	clearSearchHistory          bool     // delete the persisted search query history and exit
	searchHistoryRemove         []string // queries to remove from the persisted search history
	listSearchHistory           bool     // print the persisted search query history and exit
	listSearchHistoryJSON       bool     // print the persisted search query history as JSON and exit
	coverCacheInfo              bool     // print cover cache file count and size
	clearCoverCache             bool     // delete every cached cover-art file
	dryRun                      bool     // preview the effect of a clear/unset mode without changing data
	listLyricsOffsets           bool     // print every saved lyrics offset and exit
	listLyricsOffsetsJSON       bool     // print every saved lyrics offset as JSON and exit
	exportBackup                string   // write a consistent database snapshot to this path
	importBackup                string   // replace the database with this backup file
	dedupePlaylist              string   // playlist name to deduplicate
	dedupeAllPlaylists          bool     // deduplicate every playlist and exit
	getSetting                  string   // setting key to print
	listSettings                bool     // print all settings as key<TAB>value lines and exit
	listSettingsJSON            bool     // print all settings as a JSON object and exit
	printPaths                  bool     // print resolved data directories and exit
	printPathsJSON              bool     // print resolved data directories as JSON and exit
	completionShell             string   // shell name for --completion and exit
	completionScript            string   // generated completion script printed before opening the database
	checkDB                     bool     // run database integrity check and exit
	checkDBJSON                 bool     // run database integrity check and print JSON and exit
	dbOrphans                   bool     // list orphan database rows and exit
	dbOrphansJSON               bool     // list orphan database rows as JSON and exit
	pruneOrphans                bool     // delete orphan database rows and exit
	vacuumDB                    bool     // compact the database file and exit
	unsetSettings               []string // setting keys to delete
	setSettings                 []string // key=value pairs to write
	saveQueuePlaylist           string   // playlist name for saving the persisted queue
	queuePlaylist               string   // playlist name to append to the saved queue
	queuePlaylistInsert         string   // playlist name whose tracks are inserted into the saved queue at --to-index
	queuePlaylistNext           string   // playlist name to insert at the front of the saved queue
	createPlaylist              string   // name of a new empty playlist to create
	listResumePositions         bool     // list saved resume positions and exit
	listResumePositionsJSON     bool     // list saved resume positions as JSON and exit
	clearResumePositions        bool     // delete every saved resume position and exit
}

// stringListFlag collects repeated string flag values in order.
type stringListFlag []string

func (f *stringListFlag) String() string { return strings.Join(*f, ",") }

func (f *stringListFlag) Set(v string) error {
	*f = append(*f, v)
	return nil
}

func parseArgsFull(args []string, out, errOut io.Writer) cliArgs {
	fs := flag.NewFlagSet("music-tui", flag.ContinueOnError)
	fs.SetOutput(errOut)
	showVersion := fs.Bool("version", false, "print version and exit")
	fs.BoolVar(showVersion, "v", false, "print version and exit")
	showHelp := fs.Bool("help", false, "print usage and exit")
	fs.BoolVar(showHelp, "h", false, "print usage and exit")
	exportPlaylist := fs.String("export-playlist", "", "export the named playlist to M3U and exit")
	exportOut := fs.String("export-out", "", "output path for --export-playlist")
	exportQuery := fs.String("query", "", "search query for --export-playlist / --export-queue / --playlist-tracks / --playlist-tracks-json / --playlist-add-search / --playlist-remove-search / --create-playlist / --list-tracks / --queue-tracks / --queue-playlist / --history / --top-played / --scrobble-export")
	importPlaylist := fs.String("import-playlist", "", "import an M3U or CSV track list as a new playlist and exit")
	importName := fs.String("import-name", "", "playlist name for --import-playlist, or naming template for --import-all-playlists ({name} = file base name)")
	listPlaylists := fs.Bool("list-playlists", false, "print playlists (name and track count) and exit")
	listPlaylistsJSON := fs.Bool("list-playlists-json", false, "print playlists as JSON and exit")
	listAlbums := fs.Bool("list-albums", false, "print album groups (artist, album, tracks, duration, best format) and exit")
	listAlbumsJSON := fs.Bool("list-albums-json", false, "print album groups as JSON and exit")
	listArtists := fs.Bool("list-artists", false, "print artist groups (artist, albums, tracks, duration) and exit")
	listArtistsJSON := fs.Bool("list-artists-json", false, "print artist groups as JSON and exit")
	listGenres := fs.Bool("list-genres", false, "print genre groups (genre, artists, tracks, duration, best format) and exit")
	listGenresJSON := fs.Bool("list-genres-json", false, "print genre groups as JSON and exit")
	exportGenres := fs.Bool("export-genres", false, "export every genre group to an M3U file and exit")
	var favoritePaths stringListFlag
	fs.Var(&favoritePaths, "favorite", "add a track path to favorites and exit (repeatable)")
	var unfavoritePaths stringListFlag
	fs.Var(&unfavoritePaths, "unfavorite", "remove a track path from favorites and exit (repeatable)")
	var favoriteSearch stringListFlag
	fs.Var(&favoriteSearch, "favorite-search", "add tracks matching a search query to favorites and exit (repeatable)")
	var unfavoriteSearch stringListFlag
	fs.Var(&unfavoriteSearch, "unfavorite-search", "remove tracks matching a search query from favorites and exit (repeatable)")
	favoritePlaylist := fs.String("favorite-playlist", "", "add every track of the named playlist to favorites and exit")
	unfavoritePlaylist := fs.String("unfavorite-playlist", "", "remove every track of the named playlist from favorites and exit")
	var favoriteGroup stringListFlag
	fs.Var(&favoriteGroup, "favorite-group", "toggle favorites for tracks matching <field>=<value> selectors and exit (repeatable; artist, album, genre, album_artist)")
	listFavorites := fs.Bool("list-favorites", false, "print the favorites playlist tracks and exit")
	listFavoritesJSON := fs.Bool("list-favorites-json", false, "print the favorites playlist tracks as JSON and exit")
	clearFavorites := fs.Bool("clear-favorites", false, "clear the favorites playlist and exit")
	var ratingPaths stringListFlag
	fs.Var(&ratingPaths, "rate", "set the star rating of a track path (with --stars, repeatable) and exit")
	var ratingSearch stringListFlag
	fs.Var(&ratingSearch, "rate-search", "set the star rating of tracks matching a query (with --stars, repeatable) and exit")
	ratingPlaylist := fs.String("rate-playlist", "", "set the star rating of every track of the named playlist (with --stars) and exit")
	ratingStars := fs.Int("stars", 0, "star rating 0..5 for --rate, --rate-search or --rate-playlist")
	clearRatings := fs.Bool("clear-ratings", false, "reset every track rating to 0 and exit")
	var queuePaths stringListFlag
	fs.Var(&queuePaths, "queue", "append an audio file to the persisted play queue and exit (repeatable)")
	var queueNextPaths stringListFlag
	fs.Var(&queueNextPaths, "queue-next", "insert an audio file at the front of the persisted play queue and exit (repeatable)")
	importQueueNext := fs.String("import-queue-next", "", "insert the tracks of an M3U/CSV track list at the front of the saved queue and exit")
	search := fs.String("search", "", "print tracks matching a query and exit")
	searchQueue := fs.String("search-queue", "", "append tracks matching a query to the saved queue and exit")
	searchQueueNext := fs.String("search-queue-next", "", "insert tracks matching a query at the front of the saved queue and exit")
	searchJSON := fs.String("search-json", "", "print tracks matching a query as JSON and exit")
	trackInfo := fs.String("track-info", "", "print the metadata of the track at a path and exit")
	trackInfoJSON := fs.String("track-info-json", "", "print the metadata of the track at a path as JSON and exit")
	listTracks := fs.Bool("list-tracks", false, "print every library track and exit")
	listTracksJSON := fs.Bool("list-tracks-json", false, "print every library track as JSON and exit")
	stats := fs.Bool("stats", false, "print library statistics and exit")
	statsJSON := fs.Bool("stats-json", false, "print library statistics as JSON and exit")
	listeningStats := fs.Bool("listening-stats", false, "print listening statistics from the play log and exit")
	listeningStatsJSON := fs.Bool("listening-stats-json", false, "print listening statistics from the play log as JSON and exit")
	statsExport := fs.String("listening-stats-export", "", "write the listened tracks to an M3U path (with --listening-stats or --listening-stats-json)")
	statsExportArtists := fs.String("listening-stats-export-artists", "", "write the top-artist tracks to an M3U path (with --listening-stats or --listening-stats-json)")
	statsExportAlbums := fs.String("listening-stats-export-albums", "", "write the top-album tracks to an M3U path (with --listening-stats or --listening-stats-json)")
	statsExportGenres := fs.String("listening-stats-export-genres", "", "write the top-genre tracks to an M3U path (with --listening-stats or --listening-stats-json)")
	statsDays := fs.String("listening-stats-days", "", "restrict listening statistics to the last N UTC days (with --listening-stats[-json])")
	statsTop := fs.String("listening-stats-top", "", "cap each listening statistics ranking to N entries (1..50; with --listening-stats[-json])")
	playLog := fs.Bool("play-log", false, "list every play-log entry newest first and exit")
	playLogJSON := fs.Bool("play-log-json", false, "list every play-log entry newest first as JSON and exit")
	playLogM3U := fs.String("play-log-m3u", "", "write the play-log tracks to an M3U path (with --play-log or --play-log-json)")
	csvExport := fs.Bool("csv", false, "write exported playlist tracks as CSV instead of M3U (with --export-playlist or --playlist-tracks and --export-out)")
	missingFiles := fs.Bool("missing-files", false, "report library tracks whose files are missing and exit")
	missingFilesJSON := fs.Bool("missing-files-json", false, "report library tracks whose files are missing as JSON and exit")
	pruneMissing := fs.Bool("prune-missing", false, "remove library tracks whose files are missing and exit (with --dry-run)")
	pruneDuplicates := fs.Bool("prune-duplicates", false, "remove non-best duplicate copies from the library and exit (with --dry-run)")
	duplicateReport := fs.Bool("duplicate-report", false, "report duplicate tracks and exit")
	duplicateReportJSON := fs.Bool("duplicate-report-json", false, "report duplicate tracks as JSON and exit")
	duplicateReportM3U := fs.String("duplicate-report-m3u", "", "write the best member of every duplicate group to an M3U path (with --duplicate-report or --duplicate-report-json)")
	duplicateReportM3UAll := fs.String("duplicate-report-m3u-all", "", "write every member of every duplicate group to an M3U path (with --duplicate-report or --duplicate-report-json)")
	exportQueue := fs.String("export-queue", "", "export the saved play queue to M3U and exit")
	queueTracks := fs.Bool("queue-tracks", false, "print the saved play queue's tracks and exit")
	queueJSON := fs.Bool("queue-json", false, "print the saved play queue as JSON and exit")
	renamePlaylist := fs.String("rename-playlist", "", "rename the named playlist and exit")
	renameTo := fs.String("rename-to", "", "new name for --rename-playlist")
	deletePlaylist := fs.String("delete-playlist", "", "delete the named playlist and exit")
	importQueue := fs.String("import-queue", "", "append the tracks of an M3U/CSV track list to the saved queue and exit")
	syncLibrary := fs.Bool("sync", false, "sync the music library and exit")
	syncJSON := fs.Bool("sync-json", false, "sync the music library and print the result as JSON and exit")
	history := fs.Bool("history", false, "print recently played tracks and exit")
	topPlayed := fs.Bool("top-played", false, "print most played tracks and exit")
	historyJSON := fs.Bool("history-json", false, "print recently played tracks as JSON and exit")
	historySortField := fs.String("sort-by-field", "", "field to sort --history / --top-played output by (title, artist, album, format, year, duration, genre, rating, added, plays, last_played)")
	historyLimit := fs.Int("limit", 0, "limit output to the first n entries (--history / --top-played and read-only list modes)")
	historyDaysFlag := fs.Int("days", 0, "restrict --history[-json], --top-played[-json] and --scrobble-export[-json] to the last N UTC days")
	sessionInfo := fs.Bool("session", false, "print the saved playback session and exit")
	sessionInfoJSON := fs.Bool("session-json", false, "print the saved playback session as JSON and exit")
	scrobbleExport := fs.Bool("scrobble-export", false, "export play history as oldest-first online-scrobbler lines and exit")
	scrobbleExportJSON := fs.Bool("scrobble-export-json", false, "export play history as oldest-first scrobble JSON and exit")
	topPlayedJSON := fs.Bool("top-played-json", false, "print most played tracks as JSON and exit")
	sortPlaylist := fs.String("sort-playlist", "", "sort the named playlist's tracks and exit")
	sortPlaylists := fs.Bool("sort-playlists", false, "sort the playlist list by --sort-by and exit")
	reversePlaylists := fs.Bool("reverse-playlists", false, "reverse the playlist list order and exit")
	movePlaylist := fs.String("move-playlist", "", "move the named playlist to --to-position and exit")
	movePlaylistTrack := fs.String("move-playlist-track", "", "move a track within the named playlist to --to-position and exit")
	toPosition := fs.Int("to-position", 0, "zero-based target position for --move-playlist / --move-playlist-track / --playlist-insert")
	shufflePlaylist := fs.String("shuffle-playlist", "", "shuffle the named playlist's tracks and exit")
	reversePlaylist := fs.String("reverse-playlist", "", "reverse the named playlist's tracks and exit")
	sortBy := fs.String("sort-by", "", "sort field for --sort-playlist / --sort-queue / --list-tracks[-json] / --search[-json] / --playlist-tracks[-json] / --queue-tracks[-json] / --export-playlist / --export-queue / --export-all-playlists (or path / offset / id for --list-lyrics-offsets[-json], name / tracks / duration / added / missing for --list-playlists[-json])")
	sortDesc := fs.Bool("sort-desc", false, "reverse the order of --sort-by sorted lists, exports and sorts")
	sortQueue := fs.Bool("sort-queue", false, "sort the saved play queue and exit (with --sort-by)")
	copyPlaylist := fs.String("copy-playlist", "", "duplicate the named playlist and exit")
	copyTo := fs.String("copy-to", "", "new name for --copy-playlist")
	mergePlaylist := fs.String("merge-playlist", "", "append the named playlist's tracks into --into-playlist and exit (with optional --query / --sort-by / --limit)")
	intoPlaylist := fs.String("into-playlist", "", "destination playlist for --merge-playlist")
	playlistDiff := fs.String("playlist-diff", "", "compare the named playlist against --against-playlist and exit")
	againstPlaylist := fs.String("against-playlist", "", "playlist to compare against --playlist-diff")
	diffCommon := fs.Bool("common", false, "with --playlist-diff print tracks present in both playlists")
	diffOnlyInTarget := fs.Bool("only-in-target", false, "with --playlist-diff print tracks only in --against-playlist")
	playlistDiffJSON := fs.String("playlist-diff-json", "", "compare the named playlist against --against-playlist and exit with JSON output")
	exportAllPlaylists := fs.Bool("export-all-playlists", false, "export every playlist to M3U files and exit")
	exportAllLyrics := fs.Bool("export-all-lyrics", false, "export every track's local lyrics to files and exit")
	exportAlbums := fs.Bool("export-albums", false, "export every album group to an M3U file and exit")
	exportArtists := fs.Bool("export-artists", false, "export every artist group to an M3U file and exit")
	exportDir := fs.String("export-dir", "", "output directory for --export-all-playlists / --export-all-lyrics / --export-albums / --export-artists")
	exportAbsolute := fs.Bool("absolute", false, "write absolute track paths in exported M3U files")
	importAllPlaylists := fs.String("import-all-playlists", "", "import every M3U/CSV file in a directory as playlists and exit")
	clearQueue := fs.Bool("clear-queue", false, "clear the saved play queue and exit")
	clearQueueSkipped := fs.Bool("clear-queue-skipped", false, "clear every skip marker of the saved play queue and exit")
	queueRemoveSkipped := fs.Bool("queue-remove-skipped", false, "remove skipped entries of the saved play queue and exit")
	var queueSkip stringListFlag
	var queueSkipPlaylist stringListFlag
	var queueSkipSearch stringListFlag
	var queueUnskip stringListFlag
	fs.Var(&queueSkip, "queue-skip", "mark a queued track as skipped and exit (repeatable)")
	fs.Var(&queueSkipPlaylist, "queue-skip-playlist", "mark the queued tracks of a playlist as skipped and exit (repeatable)")
	fs.Var(&queueSkipSearch, "queue-skip-search", "mark queued tracks matching a search query as skipped and exit (repeatable)")
	fs.Var(&queueUnskip, "queue-unskip", "clear the skipped flag of a queued track and exit (repeatable)")
	var queueUnskipPlaylist stringListFlag
	var queueUnskipSearch stringListFlag
	fs.Var(&queueUnskipPlaylist, "queue-unskip-playlist", "clear the skipped flag of a playlist's queued tracks and exit (repeatable)")
	fs.Var(&queueUnskipSearch, "queue-unskip-search", "clear the skipped flag of queued tracks matching a search query and exit (repeatable)")
	var queueRemove stringListFlag
	fs.Var(&queueRemove, "queue-remove", "remove a track path from the saved play queue and exit (repeatable)")
	var queueRemovePlaylist stringListFlag
	fs.Var(&queueRemovePlaylist, "queue-remove-playlist", "remove every queued track of a playlist from the saved play queue and exit (repeatable)")
	var queueRemoveSearch stringListFlag
	fs.Var(&queueRemoveSearch, "queue-remove-search", "remove queued tracks matching a search query and exit (repeatable)")
	queuePrune := fs.Bool("queue-prune", false, "remove queue IDs no longer in the library and exit")
	queuePruneDuplicates := fs.Bool("queue-prune-duplicates", false, "remove non-best duplicate-identity entries from the saved play queue and exit")
	excludeSkipped := fs.Bool("exclude-skipped", false, "with --export-queue, --save-queue-playlist, --queue-tracks or --queue-json: omit entries flagged skipped")
	queueMissingLast := fs.Bool("queue-missing-last", false, "move queue entries no longer in the library to the end and exit")
	queueMove := fs.String("queue-move", "", "move a track path within the saved play queue and exit")
	var queueInsert stringListFlag
	fs.Var(&queueInsert, "queue-insert", "insert an audio file at --to-index in the saved play queue and exit (repeatable)")
	var queueInsertSearch stringListFlag
	fs.Var(&queueInsertSearch, "queue-insert-search", "insert tracks matching a search query at --to-index in the saved play queue and exit (repeatable)")
	toIndex := fs.Int("to-index", 0, "zero-based target index for --queue-move, --queue-insert or --queue-insert-search")
	queueReverse := fs.Bool("queue-reverse", false, "reverse the saved play queue and exit")
	shuffleQueue := fs.Bool("shuffle-queue", false, "shuffle the saved play queue and exit")
	dedupeQueue := fs.Bool("dedupe-queue", false, "remove duplicate entries from the saved play queue and exit")
	clearHistory := fs.Bool("clear-history", false, "clear the recently-played history and exit")
	var historyRemove stringListFlag
	fs.Var(&historyRemove, "remove-history", "remove a track path from the recently-played history and exit (repeatable)")
	var statsRemove stringListFlag
	fs.Var(&statsRemove, "remove-stats", "remove a track path from the cumulative play statistics and exit (repeatable)")
	var playLogRemove stringListFlag
	fs.Var(&playLogRemove, "remove-play-log", "remove every play-log entry of a track path from the listening statistics and exit (repeatable)")
	var historyRemoveSearch stringListFlag
	fs.Var(&historyRemoveSearch, "remove-history-search", "remove tracks matching a search query from the recently-played history and exit (repeatable)")
	var statsRemoveSearch stringListFlag
	fs.Var(&statsRemoveSearch, "remove-stats-search", "remove tracks matching a search query from the cumulative play statistics and exit (repeatable)")
	var playLogRemoveSearch stringListFlag
	fs.Var(&playLogRemoveSearch, "remove-play-log-search", "remove every play-log entry of tracks matching a search query and exit (repeatable)")
	var historyRemovePlaylist stringListFlag
	fs.Var(&historyRemovePlaylist, "remove-history-playlist", "remove every track of the named playlist from the recently-played history and exit (repeatable)")
	var statsRemovePlaylist stringListFlag
	fs.Var(&statsRemovePlaylist, "remove-stats-playlist", "remove every track of the named playlist from the cumulative play statistics and exit (repeatable)")
	var playLogRemovePlaylist stringListFlag
	fs.Var(&playLogRemovePlaylist, "remove-play-log-playlist", "remove every play-log entry of tracks of the named playlist and exit (repeatable)")
	clearStats := fs.Bool("clear-stats", false, "clear cumulative play statistics and exit")
	clearPlayLog := fs.Bool("clear-play-log", false, "clear the append-only play log and exit")
	var recordPlay stringListFlag
	var recordPlaySearch stringListFlag
	fs.Var(&recordPlay, "record-play", "record a play for a track path and exit (repeatable)")
	fs.Var(&recordPlaySearch, "record-play-search", "record a play for tracks matching a search query and exit (repeatable)")
	playedAt := fs.String("played-at", "", "Unix seconds timestamp for --record-play / --record-play-search (default now)")
	lyricsOffset := fs.String("lyrics-offset", "", "set the lyrics offset for a track path and exit")
	lyricsOffsetSearch := fs.String("lyrics-offset-search", "", "set the lyrics offset for tracks matching a query and exit")
	lyricsOffsetPlaylist := fs.String("lyrics-offset-playlist", "", "set the lyrics offset for every track of the named playlist and exit")
	var lyricsOffsetsRemoveSearch stringListFlag
	fs.Var(&lyricsOffsetsRemoveSearch, "remove-lyrics-offset-search", "remove the saved lyrics offset for tracks matching a search query and exit (repeatable)")
	var lyricsOffsetsRemovePlaylist stringListFlag
	fs.Var(&lyricsOffsetsRemovePlaylist, "remove-lyrics-offset-playlist", "remove the saved lyrics offset for every track of the named playlist and exit (repeatable)")
	lyricsExport := fs.String("lyrics-export", "", "print the local lyrics for a track path and exit (applies the saved lyrics offset)")
	lyricsExportJSON := fs.String("lyrics-export-json", "", "print the local lyrics for a track path as JSON and exit (applies the saved lyrics offset)")
	offsetMs := fs.Int64("offset-ms", 0, "lyrics offset in milliseconds for --lyrics-offset, --lyrics-offset-search or --lyrics-offset-playlist")
	lyricsOffsetAdd := fs.Int64("lyrics-offset-add", 0, "with a lyrics offset write mode: adjust the saved offset by this many milliseconds instead of setting --offset-ms")
	clearLyricsOffsets := fs.Bool("clear-lyrics-offsets", false, "clear every saved lyrics offset and exit")
	clearLyricsCache := fs.Bool("clear-lyrics-cache", false, "clear every cached online lyrics entry and exit")
	lyricsCacheInfo := fs.Bool("lyrics-cache-info", false, "print online lyrics cache entry count and size and exit")
	clearSearchHistory := fs.Bool("clear-search-history", false, "clear the persisted search query history and exit")
	var searchHistoryRemove stringListFlag
	fs.Var(&searchHistoryRemove, "remove-search-history", "remove a query from the persisted search history and exit (repeatable)")
	listSearchHistory := fs.Bool("list-search-history", false, "print the persisted search query history and exit")
	listSearchHistoryJSON := fs.Bool("list-search-history-json", false, "print the persisted search query history as JSON and exit")
	coverCacheInfo := fs.Bool("cover-cache-info", false, "print cover cache file count and size and exit")
	clearCoverCache := fs.Bool("clear-cover-cache", false, "clear every cached cover-art file and exit")
	dryRun := fs.Bool("dry-run", false, "with a clear or --unset-setting mode print what would change and exit")
	listLyricsOffsets := fs.Bool("list-lyrics-offsets", false, "print every saved lyrics offset and exit")
	listLyricsOffsetsJSON := fs.Bool("list-lyrics-offsets-json", false, "print every saved lyrics offset as JSON and exit")
	listResumePositions := fs.Bool("list-resume-positions", false, "print every saved resume position and exit")
	listResumePositionsJSON := fs.Bool("list-resume-positions-json", false, "print every saved resume position as JSON and exit")
	clearResumePositions := fs.Bool("clear-resume-positions", false, "clear every saved resume position and exit")
	exportBackup := fs.String("export-backup", "", "write a consistent database snapshot to a path and exit")
	importBackup := fs.String("import-backup", "", "replace the database with a backup file and exit")
	dedupePlaylist := fs.String("dedupe-playlist", "", "remove duplicate tracks from the named playlist and exit")
	dedupeAllPlaylists := fs.Bool("dedupe-all-playlists", false, "remove duplicate tracks from every playlist and exit")
	getSetting := fs.String("get-setting", "", "print the value of a setting and exit")
	listSettings := fs.Bool("list-settings", false, "print all settings as key<TAB>value lines and exit")
	listSettingsJSON := fs.Bool("list-settings-json", false, "print all settings as a JSON object and exit")
	printPaths := fs.Bool("paths", false, "print resolved data, database and cache paths and exit")
	printPathsJSON := fs.Bool("paths-json", false, "print resolved data, database and cache paths as JSON and exit")
	completion := fs.String("completion", "", "print a shell completion script (bash, zsh or fish) and exit")
	checkDB := fs.Bool("check-db", false, "check database integrity and exit")
	checkDBJSON := fs.Bool("check-db-json", false, "check database integrity and print JSON and exit")
	dbOrphans := fs.Bool("db-orphans", false, "list orphan database rows referencing missing tracks and exit")
	dbOrphansJSON := fs.Bool("db-orphans-json", false, "list orphan database rows as JSON and exit")
	pruneOrphans := fs.Bool("prune-orphans", false, "delete orphan database rows referencing missing tracks and exit")
	vacuumDB := fs.Bool("vacuum-db", false, "compact the SQLite database file and exit")
	var unsetSettings stringListFlag
	fs.Var(&unsetSettings, "unset-setting", "delete a setting key and exit (repeatable)")
	saveQueuePlaylist := fs.String("save-queue-playlist", "", "save the persisted queue as a new playlist and exit")
	queuePlaylist := fs.String("queue-playlist", "", "append the named playlist to the saved queue and exit")
	queuePlaylistInsert := fs.String("queue-playlist-insert", "", "insert the named playlist's tracks at --to-index in the saved queue and exit")
	queuePlaylistNext := fs.String("queue-playlist-next", "", "insert the named playlist at the front of the saved queue and exit")
	createPlaylist := fs.String("create-playlist", "", "create an empty playlist and exit (with --track or --query)")
	var setSettings stringListFlag
	fs.Var(&setSettings, "set-setting", "write a setting as key=value and exit (repeatable)")
	playlistTracks := fs.String("playlist-tracks", "", "print the named playlist's tracks and exit")
	playlistTracksJSON := fs.String("playlist-tracks-json", "", "print the named playlist's tracks as JSON and exit")
	playlistAdd := fs.String("playlist-add", "", "append --track paths to the named playlist and exit")
	playlistPrepend := fs.String("playlist-prepend", "", "prepend --track paths to the named playlist and exit")
	prependPlaylist := fs.String("prepend-playlist", "", "prepend the named playlist's tracks into --into-playlist and exit (with optional --query / --sort-by / --limit)")
	playlistInsert := fs.String("playlist-insert", "", "insert --track paths into the named playlist at --to-position and exit")
	playlistInsertSearch := fs.String("playlist-insert-search", "", "insert tracks matching --query into the named playlist at --to-position and exit")
	playlistRemove := fs.String("playlist-remove", "", "remove --track paths from the named playlist and exit")
	clearPlaylist := fs.String("clear-playlist", "", "remove every track from the named playlist and exit")
	removeMissingFromPlaylist := fs.String("remove-missing-from-playlist", "", "remove playlist rows referring to deleted library tracks and exit")
	removeMissingAllPlaylists := fs.Bool("remove-missing-from-all-playlists", false, "remove playlist rows referring to deleted library tracks from every playlist and exit")
	trimPlaylist := fs.String("trim-playlist", "", "remove the named playlist's track at --to-position and after it and exit")
	playlistAddSearch := fs.String("playlist-add-search", "", "append tracks matching --query to the named playlist and exit")
	playlistRemoveSearch := fs.String("playlist-remove-search", "", "remove tracks matching --query from the named playlist and exit")
	var playlistTrackPaths stringListFlag
	fs.Var(&playlistTrackPaths, "track", "audio file for --playlist-add / --playlist-remove / --playlist-insert (repeatable)")
	fs.Usage = func() {
		usage := "Usage: music-tui [music-dir]\n\n" +
			"Options:\n" +
			"  General:\n" +
			"    -h, --help                     print this help and exit\n" +
			"    -v, --version                  print version and exit\n" +
			"    --paths                        print resolved data, database and cache paths and exit\n" +
			"    --paths-json                   print resolved data, database and cache paths as JSON and exit\n" +
			"    --dry-run                      with a write, export, sync or backup mode print what would change and exit\n" +
			"    --completion <shell>           print a shell completion script (bash, zsh or fish) and exit\n" +
			"  Library:\n" +
			"    --sync                         sync the music library and exit\n" +
			"    --sync-json                    sync the music library and print JSON and exit\n" +
			"    --search <query>               print tracks matching the TUI search query and exit\n" +
			"    --search-queue <query>         append matching tracks to the saved queue and exit\n" +
			"    --search-queue-next <query>    insert matching tracks at the front of the saved queue and exit\n" +
			"    --search-json <query>          print tracks matching a query as JSON and exit\n" +
			"    --track-info <path>            print the metadata of the track at a path and exit\n" +
			"    --track-info-json <path>       print the metadata of the track at a path as JSON and exit\n" +
			"    --list-tracks                  print every library track and exit\n" +
			"    --list-tracks-json             print every library track as JSON and exit\n" +
			"    --stats                        print library statistics and exit\n" +
			"    --stats-json                   print library statistics as JSON and exit\n" +
			"    --listening-stats              print listening statistics from the play log and exit\n" +
			"    --listening-stats-json         print listening statistics from the play log as JSON and exit\n" +
			"    --listening-stats-export <path> write listened tracks to an M3U path and exit (with --listening-stats[-json]; --dry-run previews)\n" +
			"    --listening-stats-export-artists <path> write top-artist tracks to an M3U path and exit (with --listening-stats[-json]; --dry-run previews)\n" +
			"    --listening-stats-export-albums <path> write top-album tracks to an M3U path and exit (with --listening-stats[-json]; --dry-run previews)\n" +
			"    --listening-stats-export-genres <path> write top-genre tracks to an M3U path and exit (with --listening-stats[-json]; --dry-run previews)\n" +
			"    --listening-stats-days <N>     restrict listening statistics to the last N UTC days (with --listening-stats[-json])\n" +
			"    --listening-stats-top <N>      cap each listening statistics ranking to N entries (1..50; with --listening-stats[-json])\n" +
			"    --play-log                     list every play-log entry newest first and exit\n" +
			"    --play-log-json                list every play-log entry newest first as JSON and exit\n" +
			"    --play-log-m3u <path>          write the play-log tracks to an M3U path and exit (with --play-log[-json]; --dry-run previews)\n" +
			"    --missing-files                print library tracks whose files are missing and exit (--export-out exports them)\n" +
			"    --missing-files-json           print library tracks whose files are missing as JSON and exit\n" +
			"    --prune-missing                remove library tracks whose files are missing and exit\n" +
			"    --prune-duplicates             remove non-best duplicate copies from the library and exit (--sort-by identity|count|quality; with --dry-run)\n" +
			"    --duplicate-report             print duplicate tracks grouped by artist/album/title and exit (--sort-by identity|count|quality)\n" +
			"    --duplicate-report-json        print duplicate tracks grouped by artist/album/title as JSON and exit\n" +
			"    --duplicate-report-m3u <path>  write the best member of every duplicate group to an M3U path and exit (with --duplicate-report[-json]; --dry-run previews)\n" +
			"    --duplicate-report-m3u-all <path> write every member of every duplicate group to an M3U path and exit (with --duplicate-report[-json]; --dry-run previews)\n" +
			"  Playlists:\n" +
			"    --export-playlist <name>       export the named playlist to M3U and exit\n" +
			"    --export-out <path>            output path for --export-playlist, --search, --list-tracks, --list-favorites or --missing-files\n" +
			"    --absolute                     write absolute track paths in exported M3U files\n" +
			"    --csv                          write exported playlist tracks as CSV instead of M3U (with --export-playlist, --playlist-tracks or --list-favorites and --export-out)\n" +
			"    --import-playlist <path>       import an M3U or CSV track list as a new playlist and exit\n" +
			"    --import-name <name>           playlist name for --import-playlist, or naming template for --import-all-playlists\n" +
			"    --list-playlists               print playlists (name and track count) and exit\n" +
			"    --list-playlists-json          print playlists as JSON and exit\n" +
			"    --list-albums                  print album groups (artist, album, tracks, duration, best format) and exit\n" +
			"    --list-albums-json             print album groups as JSON and exit\n" +
			"    --list-artists                 print artist groups (artist, albums, tracks, duration) and exit\n" +
			"    --list-artists-json            print artist groups as JSON and exit\n" +
			"    --list-genres                  print genre groups (genre, artists, tracks, duration, best format) and exit\n" +
			"    --list-genres-json             print genre groups as JSON and exit\n" +
			"    --playlist-tracks <name>       print the named playlist's tracks and exit\n" +
			"    --playlist-tracks-json <name>  print the named playlist's tracks as JSON and exit\n" +
			"    --rename-playlist <name>       rename the named playlist and exit\n" +
			"    --rename-to <name>             new name for --rename-playlist\n" +
			"    --delete-playlist <name>       delete the named playlist and exit\n" +
			"    --playlist-add <name>          append --track paths to the named playlist and exit\n" +
			"    --playlist-prepend <name>      prepend --track paths to the named playlist and exit\n" +
			"    --playlist-insert <name>       insert --track paths into the named playlist at --to-position\n" +
			"    --playlist-insert-search <name> insert tracks matching --query into the named playlist at --to-position\n" +
			"    --playlist-remove <name>       remove --track paths from the named playlist and exit\n" +
			"    --clear-playlist <name>        remove every track from the named playlist and exit\n" +
			"    --remove-missing-from-playlist <name> remove rows of deleted tracks from a playlist\n" +
			"    --remove-missing-from-all-playlists remove rows of deleted tracks from every playlist\n" +
			"    --trim-playlist <name>         remove the named playlist's track at --to-position and after it\n" +
			"    --playlist-add-search <name>   append tracks matching --query to the named playlist and exit\n" +
			"    --playlist-remove-search <name> remove tracks matching --query from the named playlist and exit\n" +
			"    --query <query>                search query for --export-playlist / --export-queue / --playlist-tracks[-json] / --playlist-add-search / --playlist-remove-search / --create-playlist / --list-tracks[-json] / --queue-tracks[-json] / --queue-playlist[-next] / --history[-json] / --top-played[-json] / --scrobble-export[-json] / --missing-files[-json] / --list-settings[-json] / --list-playlists[-json] / --list-lyrics-offsets[-json] / --duplicate-report[-json] / --playlist-diff[-json] / --search-queue / --queue-playlist[-next] / --create-playlist / --playlist-add-search / --playlist-remove-search\n" +
			"    --track <path>                 audio file for --playlist-add / --playlist-remove / --create-playlist (repeatable)\n" +
			"                                   (also --move-playlist-track)\n" +
			"    --sort-playlist <name>         sort the named playlist's tracks and exit\n" +
			"    --sort-playlists               sort the playlist list by --sort-by and exit\n" +
			"    --reverse-playlists            reverse the playlist list order and exit\n" +
			"    --move-playlist <name>         move the named playlist to --to-position and exit\n" +
			"    --move-playlist-track <name>   move a track in the named playlist to --to-position (with --track)\n" +
			"    --to-position <n>              zero-based target position for --move-playlist\n" +
			"    --shuffle-playlist <name>      shuffle the named playlist's tracks and exit\n" +
			"    --reverse-playlist <name>      reverse the named playlist's tracks and exit\n" +
			"    --sort-by <field>              sort field for --sort-playlist / --sort-queue / read-only lists / M3U exports (title, album, year, duration, format, added, genre, plays, rating, artist_album; --list-settings[-json]: key, value)\n" +
			"    --sort-desc                    reverse the --sort-by / --sort-by-field order\n" +
			"                                   (--list-lyrics-offsets[-json]: path, offset, id; --list-playlists[-json]: name, tracks, duration, added, missing)\n" +
			"    --copy-playlist <name>         duplicate the named playlist and exit\n" +
			"    --copy-to <name>               new name for --copy-playlist\n" +
			"    --merge-playlist <name>        append the named playlist's tracks into --into-playlist and exit\n" +
			"    --prepend-playlist <name>      prepend the named playlist's tracks into --into-playlist and exit\n" +
			"    --playlist-diff <name>         compare the named playlist against --against-playlist and exit\n" +
			"    --against-playlist <name>      playlist to compare against --playlist-diff\n" +
			"    --common                       with --playlist-diff print common tracks\n" +
			"    --only-in-target               with --playlist-diff print tracks only in --against-playlist\n" +
			"    --playlist-diff-json <name>    compare the named playlist against --against-playlist as JSON and exit\n" +
			"    --into-playlist <name>         destination playlist for --merge-playlist\n" +
			"    --export-all-playlists         export every playlist to M3U files and exit\n" +
			"    --export-all-lyrics            export every track's local lyrics (.lrc/.txt) and exit\n" +
			"    --export-albums                export every album group to an M3U file and exit\n" +
			"    --export-artists               export every artist group to an M3U file and exit\n" +
			"    --export-genres                export every genre group to an M3U file and exit\n" +
			"                                   (with --query / --sort-by / --limit)\n" +
			"    --export-dir <dir>             output directory for --export-all-playlists / --export-all-lyrics / --export-albums / --export-artists\n" +
			"    --import-all-playlists <dir>   import every M3U/CSV file in a directory as playlists and exit\n" +
			"    --dedupe-playlist <name>       remove duplicate tracks from the named playlist and exit\n" +
			"    --dedupe-all-playlists         remove duplicate tracks from every playlist and exit\n" +
			"    --create-playlist <name>       create an empty playlist and exit (with --track or --query)\n" +
			"    --save-queue-playlist <name>   save the persisted queue as a new playlist and exit (with --query / --sort-by / --limit / --dry-run)\n" +
			"    --favorite <path>              add a track path to the built-in favorites playlist (repeatable)\n" +
			"    --unfavorite <path>            remove a track path from the favorites playlist (repeatable)\n" +
			"    --favorite-search <query>      add tracks matching a search query to favorites (repeatable)\n" +
			"    --unfavorite-search <query>    remove tracks matching a search query from favorites (repeatable)\n" +
			"    --favorite-playlist <name>     add every track of the named playlist to favorites\n" +
			"    --favorite-group <f>=<v>      toggle favorites for tracks matching a field=value selector and exit (repeatable)\n" +
			"    --unfavorite-playlist <name>   remove every track of the named playlist from favorites\n" +
			"    --list-favorites               print favorites playlist tracks (with --query / --sort-by / --limit; --export-out writes M3U/CSV)\n" +
			"    --list-favorites-json          print favorites playlist tracks as JSON and exit\n" +
			"    --clear-favorites              clear the favorites playlist and exit\n" +
			"    --rate <path>                  set the star rating of a track path (with --stars; repeatable)\n" +
			"    --rate-search <query>          set the star rating of tracks matching a query (with --stars; repeatable)\n" +
			"    --rate-playlist <name>         set the star rating of every track of the named playlist (with --stars)\n" +
			"    --stars <0-5>                  star rating for --rate / --rate-search / --rate-playlist\n" +
			"    --clear-ratings                reset every track rating to 0 and exit\n" +
			"  Play queue:\n" +
			"    --queue <path>                 append an audio file to the saved queue (repeatable)\n" +
			"    --queue-next <path>            insert an audio file at the front of the saved queue (repeatable)\n" +
			"    --import-queue-next <path>     insert the tracks of an M3U/CSV track list at the front of the saved queue and exit\n" +
			"    --export-queue <path>          export the saved play queue to M3U and exit\n" +
			"    --queue-tracks                 print the saved play queue's tracks and exit\n" +
			"    --queue-json                   print the saved play queue as JSON and exit\n" +
			"    --import-queue <path>          append the tracks of an M3U/CSV track list to the saved queue and exit\n" +
			"    --queue-remove <path>          remove a track path from the saved play queue (repeatable)\n" +
			"    --queue-remove-playlist <name> remove a playlist's tracks from the saved play queue (repeatable)\n" +
			"    --queue-remove-search <query>  remove queued tracks matching a search query (repeatable)\n" +
			"    --queue-prune                  remove queue IDs no longer in the library and exit\n" +
			"    --queue-skip <path>            mark a queued track as skipped (repeatable)\n" +
			"    --queue-skip-playlist <name>   mark a playlist's queued tracks as skipped (repeatable)\n" +
			"    --queue-skip-search <query>    mark queued tracks matching a search query as skipped (repeatable)\n" +
			"    --queue-unskip <path>          clear the skipped flag of a queued track (repeatable)\n" +
			"    --queue-unskip-playlist <name> clear a playlist's queued skip flags (repeatable)\n" +
			"    --queue-unskip-search <query>  clear queued skip flags matching a query (repeatable)\n" +
			"    --exclude-skipped              omit skipped queue entries from queue export/save/list modes\n" +
			"    --queue-missing-last           move missing queue entries to the end and exit\n" +
			"    --queue-move <path>            move a track path within the saved queue (with --to-index)\n" +
			"    --queue-insert <path>          insert an audio file at --to-index in the saved queue (repeatable)\n" +
			"    --queue-insert-search <query>  insert tracks matching a query at --to-index in the saved queue (repeatable)\n" +
			"    --to-index <n>                 zero-based target index for --queue-move, --queue-insert or --queue-insert-search\n" +
			"    --queue-reverse                reverse the saved play queue and exit\n" +
			"    --shuffle-queue                shuffle the saved play queue and exit\n" +
			"    --dedupe-queue                 remove duplicate entries from the saved play queue and exit\n" +
			"    --queue-prune-duplicates       remove non-best duplicate-identity entries from the saved play queue and exit\n" +
			"    --queue-playlist <name>        append the named playlist to the saved queue and exit\n" +
			"    --queue-playlist-insert <name> insert a playlist's tracks at --to-index in the saved queue and exit\n" +
			"    --queue-playlist-next <name>   insert the named playlist at the front of the saved queue and exit\n" +
			"    --sort-queue                   sort the saved play queue by --sort-by and exit\n" +
			"    --clear-queue                  clear the saved play queue and exit\n" +
			"    --clear-queue-skipped          clear every skip marker of the saved play queue and exit\n" +
			"    --queue-remove-skipped         remove skipped entries from the saved play queue and exit\n" +
			"  History & stats:\n" +
			"    --history                      print recently played tracks and exit\n" +
			"    --history-json                 print recently played tracks as JSON and exit\n" +
			"    --top-played                   print most played tracks and exit\n" +
			"    --top-played-json              print most played tracks as JSON and exit\n" +
			"    --sort-by-field <field>        sort --history / --top-played by title, artist, album, format, year, duration, genre, rating, added, plays or last_played\n" +
			"    --days <n>                     restrict --history[-json] / --top-played[-json] / --scrobble-export[-json] to the last n UTC days\n" +
			"    --limit <n>                    limit --history / --top-played / --scrobble-export / --playlist-diff, --search-queue / --queue-playlist[-next] / --create-playlist / --playlist-add-search / --playlist-remove-search, read-only list output or --missing-files / --list-settings to the first n entries\n" +
			"    --remove-history <path>        remove a track path from the recently-played history (repeatable)\n" +
			"    --remove-history-search <query> remove tracks matching a query from the play history (repeatable)\n" +
			"    --remove-stats <path>          remove a track path from the cumulative play statistics (repeatable)\n" +
			"    --remove-stats-search <query>  remove tracks matching a query from the play statistics (repeatable)\n" +
			"    --remove-play-log <path>       remove every play-log entry of a track path (repeatable)\n" +
			"    --remove-play-log-search <query> remove every play-log entry of tracks matching a query (repeatable)\n" +
			"    --remove-history-playlist <name> remove a playlist's tracks from the recently-played history (repeatable)\n" +
			"    --remove-stats-playlist <name> remove a playlist's tracks from the cumulative play statistics (repeatable)\n" +
			"    --remove-play-log-playlist <name> remove a playlist's tracks from the play log (repeatable)\n" +
			"    --clear-history                clear the recently-played history and exit\n" +
			"    --clear-stats                  clear cumulative play statistics and exit\n" +
			"    --clear-play-log               clear the append-only play log (listening statistics) and exit\n" +
			"    --record-play <path>           record a play for a track path and exit (repeatable)\n" +
			"    --record-play-search <query>   record a play for tracks matching a search query and exit (repeatable)\n" +
			"    --played-at <unix-seconds>     timestamp for --record-play / --record-play-search (default now)\n" +
			"    --session                      print the saved playback session and exit\n" +
			"    --session-json                 print the saved playback session as JSON and exit\n" +
			"    --scrobble-export              export play history as oldest-first scrobble lines and exit\n" +
			"    --scrobble-export-json         export play history as oldest-first scrobble JSON and exit\n" +
			"  Settings & data:\n" +
			"    --lyrics-offset <path>         set the lyrics offset for a track path and exit\n" +
			"    --lyrics-offset-search <query> set the lyrics offset for tracks matching a query and exit\n" +
			"    --lyrics-offset-playlist <name> set the lyrics offset for every track of the named playlist and exit\n" +
			"    --lyrics-export <path>         print the local lyrics for a track path and exit (applies the saved lyrics offset)\n" +
			"    --lyrics-export-json <path>    print the local lyrics for a track path as JSON and exit (applies the saved lyrics offset)\n" +
			"    --offset-ms <ms>               lyrics offset in milliseconds for lyrics offset write modes\n" +
			"    --lyrics-offset-add <ms>       adjust the saved lyrics offset by this delta instead of --offset-ms\n" +
			"    --clear-lyrics-offsets         clear every saved lyrics offset and exit\n" +
			"    --remove-lyrics-offset-search <q> remove the saved lyrics offset for query matches and exit (repeatable)\n" +
			"    --remove-lyrics-offset-playlist <name> remove the saved lyrics offset for a playlist and exit (repeatable)\n" +
			"    --clear-lyrics-cache           clear every cached online lyrics entry and exit\n" +
			"    --lyrics-cache-info            print online lyrics cache entry count and size and exit\n" +
			"    --clear-search-history         clear the persisted search query history and exit\n" +
			"    --remove-search-history <q>    remove a query from the persisted search history and exit (repeatable)\n" +
			"    --list-search-history          print the persisted search query history and exit\n" +
			"    --list-search-history-json     print the persisted search query history as JSON and exit\n" +
			"    --cover-cache-info             print cover cache file count and size and exit\n" +
			"    --clear-cover-cache            clear every cached cover-art file and exit\n" +
			"    --list-lyrics-offsets          print every saved lyrics offset and exit\n" +
			"    --list-lyrics-offsets-json     print every saved lyrics offset as JSON and exit\n" +
			"    --list-resume-positions        print every saved resume position and exit\n" +
			"    --list-resume-positions-json   print every saved resume position as JSON and exit\n" +
			"    --clear-resume-positions       clear every saved resume position and exit\n" +
			"    --get-setting <key>            print the value of a setting and exit\n" +
			"    --set-setting <key>=<val>      write a setting and exit (repeatable)\n" +
			"    --list-settings                print all settings as key<TAB>value lines and exit\n" +
			"    --list-settings-json           print all settings as a JSON object and exit\n" +
			"    --unset-setting <key>          delete a setting and exit (repeatable)\n" +
			"    --export-backup <path>         write a consistent database snapshot to a path and exit\n" +
			"    --check-db                     run a SQLite integrity check and exit\n" +
			"    --check-db-json                run a SQLite integrity check and print JSON and exit\n" +
			"    --db-orphans                   list rows referencing missing tracks and exit\n" +
			"    --db-orphans-json              list orphan rows as JSON and exit\n" +
			"    --prune-orphans                delete orphan rows referencing missing tracks and exit\n" +
			"    --vacuum-db                    compact the SQLite database file and exit\n" +
			"    --import-backup <path>         replace the database with a backup file and exit\n"
		_, _ = io.WriteString(out, usage)
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return cliArgs{code: 0}
		}
		return cliArgs{code: 2}
	}
	if *showHelp {
		fs.Usage()
		return cliArgs{code: 0}
	}
	if *showVersion {
		_, _ = fmt.Fprintf(out, "music-tui %s\n", resolveVersion())
		return cliArgs{code: 0}
	}
	if flagProvided(fs, "completion") {
		otherMode := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name != "completion" {
				otherMode = true
			}
		})
		if otherMode {
			_, _ = fmt.Fprintf(errOut, "music-tui: --completion cannot be combined with other modes\n")
			return cliArgs{code: 2}
		}
		if strings.TrimSpace(*completion) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --completion requires a shell name (bash, zsh or fish)\n")
			return cliArgs{code: 2}
		}
		var flags []completionFlag
		fs.VisitAll(func(f *flag.Flag) {
			// Skip short-only aliases (h, v).
			if len(f.Name) < 2 {
				return
			}
			flags = append(flags, completionFlag{Name: f.Name, Usage: f.Usage})
		})
		script, err := completionScript(*completion, flags)
		if err != nil {
			_, _ = fmt.Fprintf(errOut, "music-tui: %v\n", err)
			return cliArgs{code: 2}
		}
		return cliArgs{run: true, code: 0, completionShell: *completion, completionScript: script}
	}
	searchProvided := flagProvided(fs, "search")
	exportPlaylistSet := flagProvided(fs, "export-playlist")
	if flagProvided(fs, "export-out") && strings.TrimSpace(*exportOut) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-out requires a path\n")
		return cliArgs{code: 2}
	}
	historySet := flagProvided(fs, "history")
	topPlayedSet := flagProvided(fs, "top-played")
	historyJSONSet := flagProvided(fs, "history-json")
	topPlayedJSONSet := flagProvided(fs, "top-played-json")
	historySortFieldSet := flagProvided(fs, "sort-by-field")
	sessionInfoSet := flagProvided(fs, "session")
	sessionInfoJSONSet := flagProvided(fs, "session-json")
	scrobbleExportSet := flagProvided(fs, "scrobble-export")
	scrobbleExportJSONSet := flagProvided(fs, "scrobble-export-json")
	playLogSet := flagProvided(fs, "play-log")
	playLogJSONSet := flagProvided(fs, "play-log-json")
	playLogM3USet := flagProvided(fs, "play-log-m3u")
	if playLogM3USet && strings.TrimSpace(*playLogM3U) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --play-log-m3u requires a path\n")
		return cliArgs{code: 2}
	}
	if playLogM3USet && !playLogSet && !playLogJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --play-log-m3u requires --play-log or --play-log-json\n")
		return cliArgs{code: 2}
	}
	historyDaysVal := 0
	if flagProvided(fs, "days") {
		if *historyDaysFlag <= 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --days requires a positive integer\n")
			return cliArgs{code: 2}
		}
		if !historySet && !historyJSONSet && !topPlayedSet && !topPlayedJSONSet && !scrobbleExportSet && !scrobbleExportJSONSet && !playLogSet && !playLogJSONSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --days requires --history, --history-json, --top-played, --top-played-json, --scrobble-export, --scrobble-export-json, --play-log or --play-log-json\n")
			return cliArgs{code: 2}
		}
		historyDaysVal = *historyDaysFlag
	}
	listTracksSet := flagProvided(fs, "list-tracks")
	playlistTracksSet := flagProvided(fs, "playlist-tracks")
	listTracksJSONSet := flagProvided(fs, "list-tracks-json")
	missingFilesSet := flagProvided(fs, "missing-files")
	missingFilesJSONSet := flagProvided(fs, "missing-files-json")
	if *exportOut != "" && *exportPlaylist == "" && !searchProvided && !historySet && !topPlayedSet && !listTracksSet && !playlistTracksSet && !missingFilesSet && !missingFilesJSONSet && !*listFavorites && !*listFavoritesJSON {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-out requires --export-playlist, --search, --history, --top-played, --list-tracks, --playlist-tracks, --list-favorites or --missing-files\n")
		return cliArgs{code: 2}
	}
	if historySet && topPlayedSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --history cannot be combined with --top-played\n")
		return cliArgs{code: 2}
	}
	if historySortFieldSet {
		if !historySet && !topPlayedSet && !historyJSONSet && !topPlayedJSONSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --sort-by-field requires --history, --history-json, --top-played or --top-played-json\n")
			return cliArgs{code: 2}
		}
		if !validHistorySortField(*historySortField) {
			_, _ = fmt.Fprintf(errOut, "music-tui: --sort-by-field must be one of title, artist, album, format, year, duration, genre, rating, added, plays or last_played\n")
			return cliArgs{code: 2}
		}
	}
	sortPlaylistSet := flagProvided(fs, "sort-playlist")
	sortPlaylistsSet := flagProvided(fs, "sort-playlists")
	reversePlaylistsSet := flagProvided(fs, "reverse-playlists")
	movePlaylistSet := flagProvided(fs, "move-playlist")
	movePlaylistTrackSet := flagProvided(fs, "move-playlist-track")
	playlistInsertSet := flagProvided(fs, "playlist-insert")
	toPositionSet := flagProvided(fs, "to-position")
	trimPlaylistSet := flagProvided(fs, "trim-playlist")
	playlistInsertSearchSet := flagProvided(fs, "playlist-insert-search")
	if playlistInsertSearchSet {
		if strings.TrimSpace(*playlistInsertSearch) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert-search requires a playlist name\n")
			return cliArgs{code: 2}
		}
		if !toPositionSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert-search requires --to-position\n")
			return cliArgs{code: 2}
		}
		if strings.TrimSpace(*exportQuery) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert-search requires --query\n")
			return cliArgs{code: 2}
		}
	}
	shufflePlaylistSet := flagProvided(fs, "shuffle-playlist")
	reversePlaylistSet := flagProvided(fs, "reverse-playlist")
	sortBySet := flagProvided(fs, "sort-by")
	sortDescSet := flagProvided(fs, "sort-desc")
	if sortDescSet && !sortBySet && !flagProvided(fs, "sort-by-field") {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-desc requires --sort-by or --sort-by-field\n")
		return cliArgs{code: 2}
	}
	sortQueueSet := flagProvided(fs, "sort-queue")
	copyPlaylistSet := flagProvided(fs, "copy-playlist")
	copyToSet := flagProvided(fs, "copy-to")
	if reversePlaylistSet && strings.TrimSpace(*reversePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --reverse-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if shufflePlaylistSet && strings.TrimSpace(*shufflePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --shuffle-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if sortPlaylistSet && strings.TrimSpace(*sortPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if sortPlaylistSet && sortQueueSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist cannot be combined with --sort-queue\n")
		return cliArgs{code: 2}
	}
	if sortPlaylistSet && !sortBySet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist requires --sort-by\n")
		return cliArgs{code: 2}
	}
	if sortPlaylistsSet && !sortBySet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlists requires --sort-by\n")
		return cliArgs{code: 2}
	}
	if sortQueueSet && !sortBySet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-queue requires --sort-by\n")
		return cliArgs{code: 2}
	}
	if movePlaylistSet && strings.TrimSpace(*movePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --move-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if movePlaylistSet && !toPositionSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --move-playlist requires --to-position\n")
		return cliArgs{code: 2}
	}
	if toPositionSet && !movePlaylistSet && !movePlaylistTrackSet && !playlistInsertSet && !playlistInsertSearchSet && !trimPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --to-position requires --move-playlist, --move-playlist-track, --playlist-insert, --playlist-insert-search or --trim-playlist\n")
		return cliArgs{code: 2}
	}
	if toPositionSet && *toPosition < 0 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --to-position must not be negative\n")
		return cliArgs{code: 2}
	}
	if movePlaylistTrackSet && strings.TrimSpace(*movePlaylistTrack) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --move-playlist-track requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if movePlaylistTrackSet && !toPositionSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --move-playlist-track requires --to-position\n")
		return cliArgs{code: 2}
	}
	if movePlaylistTrackSet && len(playlistTrackPaths) != 1 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --move-playlist-track requires exactly one --track\n")
		return cliArgs{code: 2}
	}
	if playlistInsertSet {
		if strings.TrimSpace(*playlistInsert) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert requires a playlist name\n")
			return cliArgs{code: 2}
		}
		if len(playlistTrackPaths) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert requires --track\n")
			return cliArgs{code: 2}
		}
		if !toPositionSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert requires --to-position\n")
			return cliArgs{code: 2}
		}
	}
	if copyPlaylistSet && strings.TrimSpace(*copyPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --copy-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if copyToSet && !copyPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --copy-to requires --copy-playlist\n")
		return cliArgs{code: 2}
	}
	if copyToSet && strings.TrimSpace(*copyTo) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --copy-to requires a non-empty name\n")
		return cliArgs{code: 2}
	}
	mergeSet := flagProvided(fs, "merge-playlist")
	prependSet := flagProvided(fs, "prepend-playlist")
	playlistDiffSet := flagProvided(fs, "playlist-diff")
	playlistDiffJSONSet := flagProvided(fs, "playlist-diff-json")
	againstPlaylistSet := flagProvided(fs, "against-playlist")
	diffCommonSet := flagProvided(fs, "common")
	diffOnlyInTargetSet := flagProvided(fs, "only-in-target")
	intoSet := flagProvided(fs, "into-playlist")
	if mergeSet && strings.TrimSpace(*mergePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist requires a source playlist name\n")
		return cliArgs{code: 2}
	}
	if mergeSet && prependSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist cannot be combined with --prepend-playlist\n")
		return cliArgs{code: 2}
	}
	if prependSet && strings.TrimSpace(*prependPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --prepend-playlist requires a source playlist name\n")
		return cliArgs{code: 2}
	}
	if (mergeSet || prependSet) != intoSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist and --prepend-playlist require --into-playlist\n")
		return cliArgs{code: 2}
	}
	if intoSet && strings.TrimSpace(*intoPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --into-playlist requires a destination playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistDiffSet && strings.TrimSpace(*playlistDiff) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistDiffJSONSet && strings.TrimSpace(*playlistDiffJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff-json requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistDiffSet && playlistDiffJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff cannot be combined with --playlist-diff-json\n")
		return cliArgs{code: 2}
	}
	diffSet := playlistDiffSet || playlistDiffJSONSet
	if diffSet != againstPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff and --playlist-diff-json require --against-playlist\n")
		return cliArgs{code: 2}
	}
	if againstPlaylistSet && strings.TrimSpace(*againstPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --against-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if (diffCommonSet || diffOnlyInTargetSet) && !diffSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --common/--only-in-target require --playlist-diff or --playlist-diff-json\n")
		return cliArgs{code: 2}
	}
	if diffCommonSet && diffOnlyInTargetSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --common cannot be combined with --only-in-target\n")
		return cliArgs{code: 2}
	}
	if mergeSet && strings.EqualFold(strings.TrimSpace(*mergePlaylist), strings.TrimSpace(*intoPlaylist)) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist and --into-playlist must differ\n")
		return cliArgs{code: 2}
	}
	if prependSet && strings.EqualFold(strings.TrimSpace(*prependPlaylist), strings.TrimSpace(*intoPlaylist)) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --prepend-playlist and --into-playlist must differ\n")
		return cliArgs{code: 2}
	}
	exportAllSet := flagProvided(fs, "export-all-playlists")
	exportAllLyricsSet := *exportAllLyrics
	exportAlbumsSet := *exportAlbums
	exportArtistsSet := *exportArtists
	exportGenresSet := *exportGenres
	exportDirSet := flagProvided(fs, "export-dir")
	if exportDirSet && !exportAllSet && !exportAllLyricsSet && !exportAlbumsSet && !exportArtistsSet && !exportGenresSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-dir requires --export-all-playlists, --export-all-lyrics, --export-albums, --export-artists or --export-genres\n")
		return cliArgs{code: 2}
	}
	if exportDirSet && strings.TrimSpace(*exportDir) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-dir requires a non-empty path\n")
		return cliArgs{code: 2}
	}
	clearQueueSet := flagProvided(fs, "clear-queue")
	clearQueueSkippedSet := flagProvided(fs, "clear-queue-skipped")
	queueRemoveSkippedSet := flagProvided(fs, "queue-remove-skipped")
	queueRemoveSet := flagProvided(fs, "queue-remove")
	queueRemovePlaylistSet := flagProvided(fs, "queue-remove-playlist")
	queueRemoveSearchSet := flagProvided(fs, "queue-remove-search")
	if queueRemoveSearchSet {
		if len(queueRemoveSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range queueRemoveSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove-search requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	if queueRemovePlaylistSet {
		if len(queueRemovePlaylist) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove-playlist requires a playlist name\n")
			return cliArgs{code: 2}
		}
		for _, name := range queueRemovePlaylist {
			if strings.TrimSpace(name) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove-playlist requires a non-empty playlist name\n")
				return cliArgs{code: 2}
			}
		}
	}
	queuePruneSet := flagProvided(fs, "queue-prune")
	queuePruneDuplicatesSet := flagProvided(fs, "queue-prune-duplicates")
	queueMissingLastSet := flagProvided(fs, "queue-missing-last")
	queueMoveSet := flagProvided(fs, "queue-move")
	queueInsertSet := flagProvided(fs, "queue-insert")
	queueInsertSearchSet := flagProvided(fs, "queue-insert-search")
	if queueInsertSearchSet {
		if len(queueInsertSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range queueInsertSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert-search requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	toIndexSet := flagProvided(fs, "to-index")
	if queueInsertSet {
		if len(queueInsert) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range queueInsert {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	queueReverseSet := flagProvided(fs, "queue-reverse")
	shuffleQueueSet := flagProvided(fs, "shuffle-queue")
	dedupeQueueSet := flagProvided(fs, "dedupe-queue")
	lyricsOffsetSet := flagProvided(fs, "lyrics-offset")
	lyricsOffsetSearchSet := flagProvided(fs, "lyrics-offset-search")
	lyricsOffsetPlaylistSet := flagProvided(fs, "lyrics-offset-playlist")
	lyricsOffsetsRemoveSearchSet := flagProvided(fs, "remove-lyrics-offset-search")
	lyricsOffsetsRemovePlaylistSet := flagProvided(fs, "remove-lyrics-offset-playlist")
	if lyricsOffsetSearchSet && strings.TrimSpace(*lyricsOffsetSearch) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-search requires a search query\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetPlaylistSet && strings.TrimSpace(*lyricsOffsetPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	writeModes := 0
	for _, set := range []bool{lyricsOffsetSet, lyricsOffsetSearchSet, lyricsOffsetPlaylistSet} {
		if set {
			writeModes++
		}
	}
	if writeModes > 1 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset, --lyrics-offset-search and --lyrics-offset-playlist cannot be combined\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetsRemoveSearchSet {
		if len(lyricsOffsetsRemoveSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-lyrics-offset-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range lyricsOffsetsRemoveSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --remove-lyrics-offset-search requires a non-empty search query\n")
				return cliArgs{code: 2}
			}
		}
	}
	if lyricsOffsetsRemovePlaylistSet {
		if len(lyricsOffsetsRemovePlaylist) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-lyrics-offset-playlist requires a playlist name\n")
			return cliArgs{code: 2}
		}
		for _, name := range lyricsOffsetsRemovePlaylist {
			if strings.TrimSpace(name) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --remove-lyrics-offset-playlist requires a non-empty playlist name\n")
				return cliArgs{code: 2}
			}
		}
	}
	lyricsExportSet := flagProvided(fs, "lyrics-export")
	lyricsExportJSONSet := flagProvided(fs, "lyrics-export-json")
	offsetMsSet := flagProvided(fs, "offset-ms")
	clearLyricsOffsetsSet := flagProvided(fs, "clear-lyrics-offsets")
	clearLyricsCacheSet := flagProvided(fs, "clear-lyrics-cache")
	lyricsCacheInfoSet := flagProvided(fs, "lyrics-cache-info")
	clearSearchHistorySet := flagProvided(fs, "clear-search-history")
	searchHistoryRemoveSet := flagProvided(fs, "remove-search-history")
	if searchHistoryRemoveSet {
		if len(searchHistoryRemove) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-search-history requires a query\n")
			return cliArgs{code: 2}
		}
		for _, q := range searchHistoryRemove {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --remove-search-history requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	listSearchHistorySet := flagProvided(fs, "list-search-history")
	listSearchHistoryJSONSet := flagProvided(fs, "list-search-history-json")
	coverCacheInfoSet := flagProvided(fs, "cover-cache-info")
	clearCoverCacheSet := flagProvided(fs, "clear-cover-cache")
	dryRunSet := flagProvided(fs, "dry-run")
	listLyricsOffsetsSet := flagProvided(fs, "list-lyrics-offsets")
	listLyricsOffsetsJSONSet := flagProvided(fs, "list-lyrics-offsets-json")
	listResumePositionsSet := flagProvided(fs, "list-resume-positions")
	listResumePositionsJSONSet := flagProvided(fs, "list-resume-positions-json")
	clearResumePositionsSet := flagProvided(fs, "clear-resume-positions")
	createPlaylistSet := flagProvided(fs, "create-playlist")
	if createPlaylistSet && strings.TrimSpace(*createPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --create-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	saveQueuePlaylistSet := flagProvided(fs, "save-queue-playlist")
	queuePlaylistSet := flagProvided(fs, "queue-playlist")
	queuePlaylistNextSet := flagProvided(fs, "queue-playlist-next")
	queuePlaylistInsertSet := flagProvided(fs, "queue-playlist-insert")
	if queuePlaylistInsertSet {
		if strings.TrimSpace(*queuePlaylistInsert) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-insert requires a playlist name\n")
			return cliArgs{code: 2}
		}
		if !toIndexSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-insert requires --to-index\n")
			return cliArgs{code: 2}
		}
		if queuePlaylistSet || queuePlaylistNextSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-insert cannot be combined with --queue-playlist or --queue-playlist-next\n")
			return cliArgs{code: 2}
		}
	}
	if queueRemoveSet {
		if len(queueRemove) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range queueRemove {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	queueSkipSet := flagProvided(fs, "queue-skip")
	queueSkipPlaylistSet := flagProvided(fs, "queue-skip-playlist")
	queueSkipSearchSet := flagProvided(fs, "queue-skip-search")
	queueUnskipSet := flagProvided(fs, "queue-unskip")
	for _, p := range queueSkip {
		if strings.TrimSpace(p) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-skip requires a non-empty path\n")
			return cliArgs{code: 2}
		}
	}
	if queueSkipPlaylistSet {
		if len(queueSkipPlaylist) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-skip-playlist requires a playlist name\n")
			return cliArgs{code: 2}
		}
		for _, name := range queueSkipPlaylist {
			if strings.TrimSpace(name) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-skip-playlist requires a non-empty playlist name\n")
				return cliArgs{code: 2}
			}
		}
	}
	if queueSkipSearchSet {
		if len(queueSkipSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-skip-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range queueSkipSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-skip-search requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	for _, p := range queueUnskip {
		if strings.TrimSpace(p) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-unskip requires a non-empty path\n")
			return cliArgs{code: 2}
		}
	}
	queueUnskipPlaylistSet := flagProvided(fs, "queue-unskip-playlist")
	queueUnskipSearchSet := flagProvided(fs, "queue-unskip-search")
	if queueUnskipPlaylistSet {
		if len(queueUnskipPlaylist) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-unskip-playlist requires a playlist name\n")
			return cliArgs{code: 2}
		}
		for _, name := range queueUnskipPlaylist {
			if strings.TrimSpace(name) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-unskip-playlist requires a non-empty playlist name\n")
				return cliArgs{code: 2}
			}
		}
	}
	if queueUnskipSearchSet {
		if len(queueUnskipSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-unskip-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range queueUnskipSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-unskip-search requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	if queueMoveSet && strings.TrimSpace(*queueMove) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-move requires a track path\n")
		return cliArgs{code: 2}
	}
	if queueMoveSet && queueInsertSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-move cannot be combined with --queue-insert\n")
		return cliArgs{code: 2}
	}
	if queueInsertSearchSet && (queueMoveSet || queueInsertSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert-search cannot be combined with --queue-move or --queue-insert\n")
		return cliArgs{code: 2}
	}
	if queuePlaylistInsertSet && (queueMoveSet || queueInsertSet || queueInsertSearchSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-insert cannot be combined with --queue-move, --queue-insert or --queue-insert-search\n")
		return cliArgs{code: 2}
	}
	if queueMoveSet && !toIndexSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-move requires --to-index\n")
		return cliArgs{code: 2}
	}
	if queueInsertSet && !toIndexSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert requires --to-index\n")
		return cliArgs{code: 2}
	}
	if queueInsertSearchSet && !toIndexSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert-search requires --to-index\n")
		return cliArgs{code: 2}
	}
	if toIndexSet && !queueMoveSet && !queueInsertSet && !queueInsertSearchSet && !queuePlaylistInsertSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --to-index requires --queue-move, --queue-insert, --queue-insert-search or --queue-playlist-insert\n")
		return cliArgs{code: 2}
	}
	if toIndexSet && *toIndex < 0 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --to-index must not be negative\n")
		return cliArgs{code: 2}
	}
	if queuePlaylistSet && strings.TrimSpace(*queuePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if queuePlaylistNextSet && strings.TrimSpace(*queuePlaylistNext) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-next requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if saveQueuePlaylistSet && strings.TrimSpace(*saveQueuePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --save-queue-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	getSettingSet := flagProvided(fs, "get-setting")
	listSettingsSet := flagProvided(fs, "list-settings")
	listSettingsJSONSet := flagProvided(fs, "list-settings-json")
	printPathsSet := flagProvided(fs, "paths")
	printPathsJSONSet := flagProvided(fs, "paths-json")
	completionSet := flagProvided(fs, "completion")
	checkDBSet := flagProvided(fs, "check-db")
	checkDBJSONSet := flagProvided(fs, "check-db-json")
	dbOrphansSet := flagProvided(fs, "db-orphans")
	dbOrphansJSONSet := flagProvided(fs, "db-orphans-json")
	pruneOrphansSet := flagProvided(fs, "prune-orphans")
	vacuumDBSet := flagProvided(fs, "vacuum-db")
	unsetSettingsSet := flagProvided(fs, "unset-setting")
	setSettingsSet := flagProvided(fs, "set-setting")
	if getSettingSet && strings.TrimSpace(*getSetting) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --get-setting requires a key\n")
		return cliArgs{code: 2}
	}
	if unsetSettingsSet {
		if len(unsetSettings) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --unset-setting requires a key\n")
			return cliArgs{code: 2}
		}
		for _, key := range unsetSettings {
			if strings.TrimSpace(key) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --unset-setting requires a non-empty key\n")
				return cliArgs{code: 2}
			}
		}
	}
	if setSettingsSet {
		if len(setSettings) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --set-setting requires key=value\n")
			return cliArgs{code: 2}
		}
		for _, pair := range setSettings {
			eq := strings.IndexByte(pair, '=')
			if eq < 0 || strings.TrimSpace(pair[:eq]) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --set-setting requires key=value, got %q\n", pair)
				return cliArgs{code: 2}
			}
		}
	}
	dedupePlaylistSet := flagProvided(fs, "dedupe-playlist")
	dedupeAllPlaylistsSet := flagProvided(fs, "dedupe-all-playlists")
	if dedupePlaylistSet && strings.TrimSpace(*dedupePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --dedupe-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	exportBackupSet := flagProvided(fs, "export-backup")
	importBackupSet := flagProvided(fs, "import-backup")
	if exportBackupSet && strings.TrimSpace(*exportBackup) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-backup requires a path\n")
		return cliArgs{code: 2}
	}
	if importBackupSet && strings.TrimSpace(*importBackup) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-backup requires a path\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetSet && strings.TrimSpace(*lyricsOffset) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset requires a track path\n")
		return cliArgs{code: 2}
	}
	if lyricsExportSet && strings.TrimSpace(*lyricsExport) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export requires a track path\n")
		return cliArgs{code: 2}
	}
	if lyricsExportJSONSet && strings.TrimSpace(*lyricsExportJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export-json requires a track path\n")
		return cliArgs{code: 2}
	}
	lyricsOffsetAddSet := flagProvided(fs, "lyrics-offset-add")
	if lyricsOffsetAddSet && writeModes == 0 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-add requires --lyrics-offset, --lyrics-offset-search or --lyrics-offset-playlist\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetAddSet && offsetMsSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-add cannot be combined with --offset-ms\n")
		return cliArgs{code: 2}
	}
	if offsetMsSet && writeModes == 0 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --offset-ms requires --lyrics-offset, --lyrics-offset-search or --lyrics-offset-playlist\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetSet && !offsetMsSet && !lyricsOffsetAddSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset requires --offset-ms or --lyrics-offset-add\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetSearchSet && !offsetMsSet && !lyricsOffsetAddSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-search requires --offset-ms or --lyrics-offset-add\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetPlaylistSet && !offsetMsSet && !lyricsOffsetAddSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-playlist requires --offset-ms or --lyrics-offset-add\n")
		return cliArgs{code: 2}
	}
	clearHistorySet := flagProvided(fs, "clear-history")
	historyRemoveSet := flagProvided(fs, "remove-history")
	if historyRemoveSet {
		if len(historyRemove) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-history requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range historyRemove {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --remove-history requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	statsRemoveSet := flagProvided(fs, "remove-stats")
	if statsRemoveSet {
		if len(statsRemove) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-stats requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range statsRemove {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --remove-stats requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	playLogRemoveSet := flagProvided(fs, "remove-play-log")
	if playLogRemoveSet {
		if len(playLogRemove) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-play-log requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range playLogRemove {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --remove-play-log requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	historyRemoveSearchSet := flagProvided(fs, "remove-history-search")
	statsRemoveSearchSet := flagProvided(fs, "remove-stats-search")
	playLogRemoveSearchSet := flagProvided(fs, "remove-play-log-search")
	historyRemovePlaylistSet := flagProvided(fs, "remove-history-playlist")
	statsRemovePlaylistSet := flagProvided(fs, "remove-stats-playlist")
	playLogRemovePlaylistSet := flagProvided(fs, "remove-play-log-playlist")
	checkRequiredPlaylists := func(name string, set bool, names []string) bool {
		if !set {
			return true
		}
		if len(names) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: %s requires a playlist name\n", name)
			return false
		}
		for _, n := range names {
			if strings.TrimSpace(n) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: %s requires a non-empty playlist name\n", name)
				return false
			}
		}
		return true
	}
	checkRequiredQueries := func(name string, set bool, queries []string) bool {
		if !set {
			return true
		}
		if len(queries) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: %s requires a search query\n", name)
			return false
		}
		for _, q := range queries {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: %s requires a non-empty query\n", name)
				return false
			}
		}
		return true
	}
	if !checkRequiredQueries("--remove-history-search", historyRemoveSearchSet, historyRemoveSearch) ||
		!checkRequiredQueries("--remove-stats-search", statsRemoveSearchSet, statsRemoveSearch) ||
		!checkRequiredQueries("--remove-play-log-search", playLogRemoveSearchSet, playLogRemoveSearch) ||
		!checkRequiredPlaylists("--remove-history-playlist", historyRemovePlaylistSet, historyRemovePlaylist) ||
		!checkRequiredPlaylists("--remove-stats-playlist", statsRemovePlaylistSet, statsRemovePlaylist) ||
		!checkRequiredPlaylists("--remove-play-log-playlist", playLogRemovePlaylistSet, playLogRemovePlaylist) {
		return cliArgs{code: 2}
	}
	clearStatsSet := flagProvided(fs, "clear-stats")
	clearPlayLogSet := *clearPlayLog
	recordPlaySet := flagProvided(fs, "record-play")
	recordPlaySearchSet := flagProvided(fs, "record-play-search")
	playedAtSet := flagProvided(fs, "played-at")
	var playedAtVal int64
	if playedAtSet {
		n, err := strconv.ParseInt(strings.TrimSpace(*playedAt), 10, 64)
		if err != nil || n < 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --played-at requires a non-negative Unix timestamp in seconds\n")
			return cliArgs{code: 2}
		}
		playedAtVal = n
		if !recordPlaySet && !recordPlaySearchSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --played-at requires --record-play or --record-play-search\n")
			return cliArgs{code: 2}
		}
	}
	for _, p := range recordPlay {
		if strings.TrimSpace(p) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --record-play requires a non-empty path\n")
			return cliArgs{code: 2}
		}
	}
	for _, q := range recordPlaySearch {
		if strings.TrimSpace(q) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --record-play-search requires a non-empty query\n")
			return cliArgs{code: 2}
		}
	}
	importAllSet := flagProvided(fs, "import-all-playlists")
	if importAllSet && strings.TrimSpace(*importAllPlaylists) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-all-playlists requires a directory\n")
		return cliArgs{code: 2}
	}
	importNameSet := flagProvided(fs, "import-name")
	if importNameSet && strings.TrimSpace(*importName) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-name requires a non-empty name\n")
		return cliArgs{code: 2}
	}
	if (importNameSet || *importName != "") && *importPlaylist == "" && !importAllSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-name requires --import-playlist or --import-all-playlists\n")
		return cliArgs{code: 2}
	}
	listPlaylistsJSONSet := flagProvided(fs, "list-playlists-json")
	if *listPlaylists && (*exportPlaylist != "" || *importPlaylist != "") {
		_, _ = fmt.Fprintf(errOut, "music-tui: --list-playlists cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	if *listPlaylists && listPlaylistsJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --list-playlists-json cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	if len(queuePaths) > 0 && (*exportPlaylist != "" || *importPlaylist != "" || *listPlaylists) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	queueNextSet := flagProvided(fs, "queue-next")
	importQueueNextSet := flagProvided(fs, "import-queue-next")
	if importQueueNextSet && strings.TrimSpace(*importQueueNext) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-queue-next requires a path\n")
		return cliArgs{code: 2}
	}
	searchSet := flagProvided(fs, "search")
	trackInfoSet := flagProvided(fs, "track-info")
	trackInfoJSONSet := flagProvided(fs, "track-info-json")
	searchQueueSet := flagProvided(fs, "search-queue")
	searchQueueNextSet := flagProvided(fs, "search-queue-next")
	searchJSONSet := flagProvided(fs, "search-json")
	statsSet := flagProvided(fs, "stats")
	statsJSONSet := flagProvided(fs, "stats-json")
	listeningStatsSet := flagProvided(fs, "listening-stats")
	listeningStatsJSONSet := flagProvided(fs, "listening-stats-json")
	listeningStatsExportSet := flagProvided(fs, "listening-stats-export")
	if listeningStatsExportSet && strings.TrimSpace(*statsExport) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export requires a path\n")
		return cliArgs{code: 2}
	}
	if listeningStatsExportSet && !listeningStatsSet && !listeningStatsJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export requires --listening-stats or --listening-stats-json\n")
		return cliArgs{code: 2}
	}
	listeningStatsExportArtistsSet := flagProvided(fs, "listening-stats-export-artists")
	if listeningStatsExportArtistsSet && strings.TrimSpace(*statsExportArtists) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-artists requires a path\n")
		return cliArgs{code: 2}
	}
	if listeningStatsExportArtistsSet && !listeningStatsSet && !listeningStatsJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-artists requires --listening-stats or --listening-stats-json\n")
		return cliArgs{code: 2}
	}
	if listeningStatsExportSet && listeningStatsExportArtistsSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export cannot be combined with --listening-stats-export-artists\n")
		return cliArgs{code: 2}
	}
	listeningStatsExportAlbumsSet := flagProvided(fs, "listening-stats-export-albums")
	if listeningStatsExportAlbumsSet && strings.TrimSpace(*statsExportAlbums) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-albums requires a path\n")
		return cliArgs{code: 2}
	}
	if listeningStatsExportAlbumsSet && !listeningStatsSet && !listeningStatsJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-albums requires --listening-stats or --listening-stats-json\n")
		return cliArgs{code: 2}
	}
	if listeningStatsExportAlbumsSet && (listeningStatsExportSet || listeningStatsExportArtistsSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-albums cannot be combined with --listening-stats-export or --listening-stats-export-artists\n")
		return cliArgs{code: 2}
	}
	listeningStatsExportGenresSet := flagProvided(fs, "listening-stats-export-genres")
	if listeningStatsExportGenresSet && strings.TrimSpace(*statsExportGenres) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-genres requires a path\n")
		return cliArgs{code: 2}
	}
	if listeningStatsExportGenresSet && !listeningStatsSet && !listeningStatsJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-genres requires --listening-stats or --listening-stats-json\n")
		return cliArgs{code: 2}
	}
	if listeningStatsExportGenresSet && (listeningStatsExportSet || listeningStatsExportArtistsSet || listeningStatsExportAlbumsSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-export-genres cannot be combined with another --listening-stats-export mode\n")
		return cliArgs{code: 2}
	}
	listeningStatsDaysVal := 0
	listeningStatsDaysSet := flagProvided(fs, "listening-stats-days")
	if listeningStatsDaysSet {
		n, err := strconv.Atoi(strings.TrimSpace(*statsDays))
		if err != nil || n <= 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-days requires a positive integer\n")
			return cliArgs{code: 2}
		}
		if !listeningStatsSet && !listeningStatsJSONSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-days requires --listening-stats or --listening-stats-json\n")
			return cliArgs{code: 2}
		}
		listeningStatsDaysVal = n
	}
	listeningStatsTopVal := 0
	listeningStatsTopSet := flagProvided(fs, "listening-stats-top")
	if listeningStatsTopSet {
		n, err := strconv.Atoi(strings.TrimSpace(*statsTop))
		if err != nil || n <= 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-top requires a positive integer\n")
			return cliArgs{code: 2}
		}
		if !listeningStatsSet && !listeningStatsJSONSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-top requires --listening-stats or --listening-stats-json\n")
			return cliArgs{code: 2}
		}
		if n > store.MaxListeningStatsTopLimit {
			n = store.MaxListeningStatsTopLimit
		}
		listeningStatsTopVal = n
	}
	pruneMissingSet := flagProvided(fs, "prune-missing")
	pruneDuplicatesSet := flagProvided(fs, "prune-duplicates")
	duplicateReportSet := flagProvided(fs, "duplicate-report")
	duplicateReportJSONSet := flagProvided(fs, "duplicate-report-json")
	duplicateReportM3USet := flagProvided(fs, "duplicate-report-m3u")
	if duplicateReportM3USet && strings.TrimSpace(*duplicateReportM3U) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report-m3u requires a path\n")
		return cliArgs{code: 2}
	}
	if duplicateReportM3USet && !duplicateReportSet && !duplicateReportJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report-m3u requires --duplicate-report or --duplicate-report-json\n")
		return cliArgs{code: 2}
	}
	duplicateReportM3UAllSet := flagProvided(fs, "duplicate-report-m3u-all")
	if duplicateReportM3UAllSet && strings.TrimSpace(*duplicateReportM3UAll) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report-m3u-all requires a path\n")
		return cliArgs{code: 2}
	}
	if duplicateReportM3UAllSet && !duplicateReportSet && !duplicateReportJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report-m3u-all requires --duplicate-report or --duplicate-report-json\n")
		return cliArgs{code: 2}
	}
	if duplicateReportM3USet && duplicateReportM3UAllSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report-m3u cannot be combined with --duplicate-report-m3u-all\n")
		return cliArgs{code: 2}
	}
	exportQueueSet := flagProvided(fs, "export-queue")
	queueTracksSet := flagProvided(fs, "queue-tracks")
	queueJSONSet := flagProvided(fs, "queue-json")
	excludeSkippedSet := flagProvided(fs, "exclude-skipped")
	if excludeSkippedSet && !exportQueueSet && !saveQueuePlaylistSet && !queueTracksSet && !queueJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --exclude-skipped requires --export-queue, --save-queue-playlist, --queue-tracks or --queue-json\n")
		return cliArgs{code: 2}
	}
	renameSet := flagProvided(fs, "rename-playlist")
	renameToSet := flagProvided(fs, "rename-to")
	deleteSet := flagProvided(fs, "delete-playlist")
	importQueueSet := flagProvided(fs, "import-queue")
	syncSet := flagProvided(fs, "sync")
	syncJSONSet := flagProvided(fs, "sync-json")
	playlistTracksJSONSet := flagProvided(fs, "playlist-tracks-json")
	favoriteSet := flagProvided(fs, "favorite")
	unfavoriteSet := flagProvided(fs, "unfavorite")
	favoriteSearchSet := flagProvided(fs, "favorite-search")
	unfavoriteSearchSet := flagProvided(fs, "unfavorite-search")
	if favoriteSearchSet {
		if len(favoriteSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range favoriteSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-search requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	if unfavoriteSearchSet {
		if len(unfavoriteSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range unfavoriteSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite-search requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	if favoriteSearchSet && unfavoriteSearchSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-search cannot be combined with --unfavorite-search\n")
		return cliArgs{code: 2}
	}
	if (favoriteSearchSet || unfavoriteSearchSet) && (favoriteSet || unfavoriteSet || flagProvided(fs, "favorite-group")) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-search and --unfavorite-search cannot be combined with --favorite or --unfavorite\n")
		return cliArgs{code: 2}
	}
	favoritePlaylistSet := flagProvided(fs, "favorite-playlist")
	unfavoritePlaylistSet := flagProvided(fs, "unfavorite-playlist")
	if favoritePlaylistSet {
		if strings.TrimSpace(*favoritePlaylist) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-playlist requires a playlist name\n")
			return cliArgs{code: 2}
		}
		if favoritePlaylistSet && (favoriteSet || unfavoriteSet || favoriteSearchSet || unfavoriteSearchSet || flagProvided(fs, "favorite-group") || *unfavoritePlaylist != "") {
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-playlist cannot be combined with other favorite mutations\n")
			return cliArgs{code: 2}
		}
	}
	if unfavoritePlaylistSet {
		if strings.TrimSpace(*unfavoritePlaylist) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite-playlist requires a playlist name\n")
			return cliArgs{code: 2}
		}
		if favoriteSet || unfavoriteSet || favoriteSearchSet || unfavoriteSearchSet || favoritePlaylistSet || flagProvided(fs, "favorite-group") {
			_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite-playlist cannot be combined with other favorite mutations\n")
			return cliArgs{code: 2}
		}
	}
	favoriteGroupSet := flagProvided(fs, "favorite-group")
	if favoriteGroupSet {
		if len(favoriteGroup) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-group requires <field>=<value>\n")
			return cliArgs{code: 2}
		}
		if _, err := parseFavoriteGroupSelectors(favoriteGroup); err != nil {
			_, _ = fmt.Fprintf(errOut, "music-tui: %v\n", err)
			return cliArgs{code: 2}
		}
		if favoriteSet || unfavoriteSet || favoriteSearchSet || unfavoriteSearchSet || favoritePlaylistSet || unfavoritePlaylistSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-group cannot be combined with other favorite mutations\n")
			return cliArgs{code: 2}
		}
	}
	listFavoritesSet := *listFavorites
	listFavoritesJSONSet := *listFavoritesJSON
	clearFavoritesSet := *clearFavorites
	ratingSet := flagProvided(fs, "rate")
	ratingSearchSet := flagProvided(fs, "rate-search")
	ratingPlaylistSet := flagProvided(fs, "rate-playlist")
	ratingStarsSet := flagProvided(fs, "stars")
	clearRatingsSet := *clearRatings
	if ratingSet {
		if len(ratingPaths) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --rate requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range ratingPaths {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --rate requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	if ratingSearchSet {
		if len(ratingSearch) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --rate-search requires a search query\n")
			return cliArgs{code: 2}
		}
		for _, q := range ratingSearch {
			if strings.TrimSpace(q) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --rate-search requires a non-empty query\n")
				return cliArgs{code: 2}
			}
		}
	}
	if ratingPlaylistSet && strings.TrimSpace(*ratingPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --rate-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if ratingStarsSet && !ratingSet && !ratingSearchSet && !ratingPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --stars requires --rate, --rate-search or --rate-playlist\n")
		return cliArgs{code: 2}
	}
	if (ratingSet || ratingSearchSet || ratingPlaylistSet) && !ratingStarsSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --rate, --rate-search and --rate-playlist require --stars\n")
		return cliArgs{code: 2}
	}
	if ratingStarsSet && (*ratingStars < 0 || *ratingStars > store.MaxTrackRating) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --stars must be between 0 and %d\n", store.MaxTrackRating)
		return cliArgs{code: 2}
	}
	if clearRatingsSet && (ratingSet || ratingSearchSet || ratingPlaylistSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --clear-ratings cannot be combined with --rate, --rate-search or --rate-playlist\n")
		return cliArgs{code: 2}
	}
	if favoriteSet {
		if len(favoritePaths) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range favoritePaths {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --favorite requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	if unfavoriteSet {
		if len(unfavoritePaths) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range unfavoritePaths {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	playlistAddSet := flagProvided(fs, "playlist-add")
	playlistPrependSet := flagProvided(fs, "playlist-prepend")
	playlistRemoveSet := flagProvided(fs, "playlist-remove")
	clearPlaylistSet := flagProvided(fs, "clear-playlist")
	removeMissingFromPlaylistSet := flagProvided(fs, "remove-missing-from-playlist")
	removeMissingAllPlaylistsSet := flagProvided(fs, "remove-missing-from-all-playlists")
	if removeMissingFromPlaylistSet && strings.TrimSpace(*removeMissingFromPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --remove-missing-from-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if removeMissingFromPlaylistSet && removeMissingAllPlaylistsSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --remove-missing-from-playlist cannot be combined with --remove-missing-from-all-playlists\n")
		return cliArgs{code: 2}
	}
	if clearPlaylistSet && strings.TrimSpace(*clearPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --clear-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if trimPlaylistSet {
		if strings.TrimSpace(*trimPlaylist) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --trim-playlist requires a playlist name\n")
			return cliArgs{code: 2}
		}
		if !toPositionSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --trim-playlist requires --to-position\n")
			return cliArgs{code: 2}
		}
	}
	if clearPlaylistSet && trimPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --clear-playlist cannot be combined with --trim-playlist\n")
		return cliArgs{code: 2}
	}
	playlistAddSearchSet := flagProvided(fs, "playlist-add-search")
	playlistRemoveSearchSet := flagProvided(fs, "playlist-remove-search")
	playlistQuerySet := flagProvided(fs, "query")
	trackSet := flagProvided(fs, "track")
	if sortBySet {
		var valid bool
		switch {
		case duplicateReportSet || duplicateReportJSONSet || pruneDuplicatesSet:
			valid = validDuplicateSortBy(*sortBy)
		case listLyricsOffsetsSet || listLyricsOffsetsJSONSet:
			valid = validLyricsOffsetSortBy(*sortBy)
		case listResumePositionsSet || listResumePositionsJSONSet:
			valid = validResumePositionSortBy(*sortBy)
		case listSearchHistorySet || listSearchHistoryJSONSet:
			valid = validSearchHistorySortBy(*sortBy)
		case listSettingsSet || listSettingsJSONSet:
			valid = validSettingsSortBy(*sortBy)
		case *listPlaylists || *listPlaylistsJSON || sortPlaylistsSet:
			valid = validPlaylistSortBy(*sortBy)
		case *listAlbums || *listAlbumsJSON || exportAlbumsSet:
			valid = validAlbumListSortBy(*sortBy)
		case *listArtists || *listArtistsJSON || exportArtistsSet:
			valid = validArtistListSortBy(*sortBy)
		case *listGenres || *listGenresJSON || exportGenresSet:
			valid = validGenreListSortBy(*sortBy)
		default:
			valid = validSortByField(strings.TrimSpace(*sortBy))
		}
		if !valid {
			_, _ = fmt.Fprintf(errOut, "music-tui: unknown --sort-by field: %s\n", *sortBy)
			return cliArgs{code: 2}
		}
	}
	if sortBySet && !sortPlaylistSet && !sortPlaylistsSet && !sortQueueSet && !listTracksSet && !listTracksJSONSet &&
		!searchSet && !searchJSONSet && !playlistTracksSet && !playlistTracksJSONSet &&
		!queueTracksSet && !queueJSONSet && !exportPlaylistSet && !exportQueueSet && !exportAllSet &&
		!exportAlbumsSet && !exportArtistsSet && !exportGenresSet &&
		!listLyricsOffsetsSet && !listLyricsOffsetsJSONSet && !*listPlaylists && !*listPlaylistsJSON &&
		!*listAlbums && !*listAlbumsJSON && !*listArtists && !*listArtistsJSON && !*listGenres && !*listGenresJSON &&
		!missingFilesSet && !missingFilesJSONSet && !listSettingsSet && !listSettingsJSONSet &&
		!playlistDiffSet && !playlistDiffJSONSet && !searchQueueSet && !searchQueueNextSet && !queuePlaylistSet && !queuePlaylistNextSet && !queuePlaylistInsertSet && !createPlaylistSet && !queueInsertSearchSet && !mergeSet && !prependSet &&
		!playlistAddSearchSet && !playlistRemoveSearchSet && !playlistInsertSearchSet && !saveQueuePlaylistSet && !listFavoritesSet && !listFavoritesJSONSet &&
		!duplicateReportSet && !duplicateReportJSONSet && !pruneDuplicatesSet && !listSearchHistorySet && !listSearchHistoryJSONSet &&
		!listResumePositionsSet && !listResumePositionsJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-by requires --sort-playlist, --sort-queue, --list-tracks, --search, --search-queue, --playlist-tracks, --queue-tracks, --queue-playlist, --create-playlist, --playlist-add-search, --playlist-remove-search, --playlist-insert-search, --queue-playlist-insert, --export-playlist, --export-queue, --export-all-playlists, --list-lyrics-offsets, --list-playlists, --missing-files, --list-settings, --duplicate-report, --prune-duplicates, --merge-playlist or --playlist-diff (or their -json forms)\n")
		return cliArgs{code: 2}
	}
	listLimitSet := flagProvided(fs, "limit")
	if listLimitSet {
		if !historySet && !topPlayedSet && !historyJSONSet && !topPlayedJSONSet &&
			!listTracksSet && !listTracksJSONSet && !searchSet && !searchJSONSet &&
			!queueTracksSet && !queueJSONSet && !playlistTracksSet && !playlistTracksJSONSet &&
			!exportPlaylistSet && !exportQueueSet && !exportAllSet && !exportAllLyricsSet && !exportAlbumsSet && !exportArtistsSet && !exportGenresSet && !listLyricsOffsetsSet && !listLyricsOffsetsJSONSet && !listResumePositionsSet && !listResumePositionsJSONSet &&
			!*listPlaylists && !*listPlaylistsJSON && !*listAlbums && !*listAlbumsJSON && !*listArtists && !*listArtistsJSON && !*listGenres && !*listGenresJSON && !missingFilesSet && !missingFilesJSONSet && !listSettingsSet && !listSettingsJSONSet &&
			!scrobbleExportSet && !scrobbleExportJSONSet && !duplicateReportSet && !duplicateReportJSONSet && !pruneDuplicatesSet &&
			!listeningStatsSet && !listeningStatsJSONSet && !playLogSet && !playLogJSONSet &&
			!playlistDiffSet && !playlistDiffJSONSet && !searchQueueSet && !searchQueueNextSet && !queuePlaylistSet && !queuePlaylistNextSet && !queuePlaylistInsertSet && !createPlaylistSet && !queueInsertSearchSet && !mergeSet && !prependSet &&
			!playlistAddSearchSet && !playlistRemoveSearchSet && !playlistInsertSearchSet && !saveQueuePlaylistSet && !listFavoritesSet && !listFavoritesJSONSet && !listSearchHistorySet && !listSearchHistoryJSONSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --limit requires --history, --top-played, --list-tracks, --search, --search-queue, --queue-tracks, --playlist-tracks, --queue-playlist, --create-playlist, --playlist-add-search, --playlist-remove-search, --playlist-insert-search, --queue-playlist-insert, --export-playlist, --export-queue, --export-all-playlists, --list-lyrics-offsets, --list-playlists, --missing-files, --list-settings, --duplicate-report, --prune-duplicates, --scrobble-export, --merge-playlist or --playlist-diff (or their -json forms)\n")
			return cliArgs{code: 2}
		}
		if *historyLimit <= 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --limit must be a positive number\n")
			return cliArgs{code: 2}
		}
	}
	if playlistTracksSet && strings.TrimSpace(*playlistTracks) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistTracksSet && (playlistAddSet || playlistRemoveSet || trackSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	if flagProvided(fs, "csv") {
		hasOut := strings.TrimSpace(*exportOut) != ""
		hasTarget := (exportPlaylistSet && strings.TrimSpace(*exportPlaylist) != "" && hasOut) ||
			(playlistTracksSet && strings.TrimSpace(*playlistTracks) != "" && hasOut) ||
			(listTracksSet && hasOut) || (searchProvided && hasOut) ||
			(historySet && hasOut) || (topPlayedSet && hasOut) ||
			flagProvided(fs, "export-queue") || flagProvided(fs, "export-all-playlists") ||
			flagProvided(fs, "export-albums") || flagProvided(fs, "export-artists") || flagProvided(fs, "export-genres") ||
			(flagProvided(fs, "listening-stats-export") && (listeningStatsSet || listeningStatsJSONSet)) ||
			(flagProvided(fs, "listening-stats-export-artists") && (listeningStatsSet || listeningStatsJSONSet)) ||
			(flagProvided(fs, "listening-stats-export-albums") && (listeningStatsSet || listeningStatsJSONSet)) ||
			(flagProvided(fs, "listening-stats-export-genres") && (listeningStatsSet || listeningStatsJSONSet)) ||
			(flagProvided(fs, "duplicate-report-m3u") && (duplicateReportSet || duplicateReportJSONSet)) ||
			(flagProvided(fs, "duplicate-report-m3u-all") && (duplicateReportSet || duplicateReportJSONSet)) ||
			(flagProvided(fs, "play-log-m3u") && (playLogSet || playLogJSONSet)) ||
			((missingFilesSet || missingFilesJSONSet) && hasOut) ||
			((listFavoritesSet || listFavoritesJSONSet) && hasOut)
		if !hasTarget {
			_, _ = fmt.Fprintf(errOut, "music-tui: --csv requires an M3U export mode (--export-playlist, --playlist-tracks, --list-tracks, --search, --history, --top-played, --list-favorites or --missing-files with --export-out, --export-queue, --export-all-playlists, --listening-stats-export, --duplicate-report-m3u or --play-log-m3u)\n")
			return cliArgs{code: 2}
		}
		if flagProvided(fs, "absolute") {
			_, _ = fmt.Fprintf(errOut, "music-tui: --csv cannot be combined with --absolute\n")
			return cliArgs{code: 2}
		}
	}
	if playlistTracksJSONSet && strings.TrimSpace(*playlistTracksJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks-json requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistAddSet && playlistRemoveSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add cannot be combined with --playlist-remove\n")
		return cliArgs{code: 2}
	}
	if playlistInsertSet && (playlistAddSet || playlistRemoveSet || playlistPrependSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert cannot be combined with --playlist-add, --playlist-prepend or --playlist-remove\n")
		return cliArgs{code: 2}
	}
	if playlistPrependSet && (playlistAddSet || playlistRemoveSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-prepend cannot be combined with other playlist track mutations\n")
		return cliArgs{code: 2}
	}
	if playlistInsertSearchSet && (playlistAddSet || playlistRemoveSet || playlistInsertSet || playlistAddSearchSet || playlistRemoveSearchSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert-search cannot be combined with other playlist track mutations\n")
		return cliArgs{code: 2}
	}
	if playlistAddSearchSet && playlistRemoveSearchSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search cannot be combined with --playlist-remove-search\n")
		return cliArgs{code: 2}
	}
	if playlistAddSearchSet && strings.TrimSpace(*playlistAddSearch) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistRemoveSearchSet && strings.TrimSpace(*playlistRemoveSearch) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove-search requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if (playlistAddSearchSet || playlistRemoveSearchSet) && !playlistQuerySet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search and --playlist-remove-search require --query\n")
		return cliArgs{code: 2}
	}
	if playlistQuerySet && !playlistAddSearchSet && !playlistRemoveSearchSet && !playlistInsertSearchSet && !mergeSet && !prependSet && !exportPlaylistSet && !playlistTracksSet && !playlistTracksJSONSet && !createPlaylistSet && !saveQueuePlaylistSet &&
		!listTracksSet && !listTracksJSONSet && !queueTracksSet && !queueJSONSet && !exportAllSet &&
		!exportAllLyricsSet && !exportAlbumsSet && !exportArtistsSet && !exportGenresSet &&
		!*listGenres && !*listGenresJSON &&
		!queuePlaylistSet && !queuePlaylistNextSet && !queuePlaylistInsertSet && !exportQueueSet && !queueInsertSearchSet &&
		!historySet && !topPlayedSet && !historyJSONSet && !topPlayedJSONSet && !scrobbleExportSet && !scrobbleExportJSONSet &&
		!missingFilesSet && !missingFilesJSONSet && !listSettingsSet && !listSettingsJSONSet &&
		!listeningStatsSet && !listeningStatsJSONSet && !playLogSet && !playLogJSONSet &&
		!*listPlaylists && !*listPlaylistsJSON && !*listAlbums && !*listAlbumsJSON && !*listArtists && !*listArtistsJSON && !listLyricsOffsetsSet && !listLyricsOffsetsJSONSet && !listResumePositionsSet && !listResumePositionsJSONSet &&
		!duplicateReportSet && !duplicateReportJSONSet && !pruneDuplicatesSet && !playlistDiffSet && !playlistDiffJSONSet && !listFavoritesSet && !listFavoritesJSONSet && !listSearchHistorySet && !listSearchHistoryJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --query requires --export-playlist, --export-all-playlists, --export-queue, --playlist-tracks, --playlist-tracks-json, --playlist-add-search, --playlist-remove-search, --playlist-insert-search, --queue-insert-search, --queue-playlist-insert, --merge-playlist, --create-playlist, --list-tracks, --queue-tracks, --queue-playlist, --history, --top-played, --scrobble-export, --missing-files, --list-settings, --list-playlists, --list-lyrics-offsets, --duplicate-report, --prune-duplicates or --playlist-diff (or their -json forms)\n")
		return cliArgs{code: 2}
	}
	if createPlaylistSet && playlistQuerySet && trackSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --create-playlist cannot combine --track with --query\n")
		return cliArgs{code: 2}
	}
	if playlistQuerySet && strings.TrimSpace(*exportQuery) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --query requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if flagProvided(fs, "absolute") {
		m3uMode := *exportPlaylist != "" || (searchProvided && strings.TrimSpace(*exportOut) != "") || (listTracksSet && strings.TrimSpace(*exportOut) != "") ||
			(historySet && strings.TrimSpace(*exportOut) != "") || (topPlayedSet && strings.TrimSpace(*exportOut) != "") ||
			((listeningStatsSet || listeningStatsJSONSet) && listeningStatsExportSet) ||
			((listeningStatsSet || listeningStatsJSONSet) && listeningStatsExportArtistsSet) ||
			((listeningStatsSet || listeningStatsJSONSet) && listeningStatsExportAlbumsSet) ||
			((listeningStatsSet || listeningStatsJSONSet) && listeningStatsExportGenresSet) ||
			((duplicateReportSet || duplicateReportJSONSet) && duplicateReportM3USet) ||
			((duplicateReportSet || duplicateReportJSONSet) && duplicateReportM3UAllSet) ||
			((playLogSet || playLogJSONSet) && playLogM3USet) ||
			((missingFilesSet || missingFilesJSONSet) && strings.TrimSpace(*exportOut) != "") ||
			((listFavoritesSet || listFavoritesJSONSet) && strings.TrimSpace(*exportOut) != "") ||
			exportQueueSet || exportAllSet || exportAlbumsSet || exportArtistsSet || exportGenresSet
		if !m3uMode {
			_, _ = fmt.Fprintf(errOut, "music-tui: --absolute requires an M3U export mode (--export-playlist, --search with --export-out, --history with --export-out, --top-played with --export-out, --list-tracks with --export-out, --list-favorites with --export-out, --missing-files with --export-out, --listening-stats with --listening-stats-export, --export-queue or --export-all-playlists)\n")
			return cliArgs{code: 2}
		}
	}
	if playlistAddSet && strings.TrimSpace(*playlistAdd) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistPrependSet && strings.TrimSpace(*playlistPrepend) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-prepend requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistRemoveSet && strings.TrimSpace(*playlistRemove) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if (playlistAddSet || playlistRemoveSet || playlistInsertSet || playlistPrependSet) && len(playlistTrackPaths) == 0 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add/--playlist-prepend/--playlist-remove require at least one --track\n")
		return cliArgs{code: 2}
	}
	if trackSet && !playlistAddSet && !playlistPrependSet && !playlistRemoveSet && !playlistInsertSet && !createPlaylistSet && !movePlaylistTrackSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --track requires --playlist-add, --playlist-prepend, --playlist-remove, --playlist-insert, --create-playlist or --move-playlist-track\n")
		return cliArgs{code: 2}
	}
	if importQueueSet && strings.TrimSpace(*importQueue) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-queue requires a path\n")
		return cliArgs{code: 2}
	}
	if renameToSet && !renameSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --rename-to requires --rename-playlist\n")
		return cliArgs{code: 2}
	}
	if renameSet && (strings.TrimSpace(*renamePlaylist) == "" || strings.TrimSpace(*renameTo) == "") {
		_, _ = fmt.Fprintf(errOut, "music-tui: --rename-playlist requires non-empty names\n")
		return cliArgs{code: 2}
	}
	if deleteSet && strings.TrimSpace(*deletePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --delete-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if trackInfoSet && strings.TrimSpace(*trackInfo) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --track-info requires a track path\n")
		return cliArgs{code: 2}
	}
	if trackInfoJSONSet && strings.TrimSpace(*trackInfoJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --track-info-json requires a track path\n")
		return cliArgs{code: 2}
	}
	if searchSet && strings.TrimSpace(*search) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --search requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if searchQueueSet && strings.TrimSpace(*searchQueue) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --search-queue requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if searchQueueNextSet && strings.TrimSpace(*searchQueueNext) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --search-queue-next requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if searchJSONSet && strings.TrimSpace(*searchJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --search-json requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if exportQueueSet && strings.TrimSpace(*exportQueue) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-queue requires a path\n")
		return cliArgs{code: 2}
	}
	if dryRunSet && !clearQueueSet && !clearQueueSkippedSet && !queueRemoveSkippedSet && !clearHistorySet && !clearStatsSet && !clearPlayLogSet && !recordPlaySet && !recordPlaySearchSet && !clearLyricsOffsetsSet && !clearLyricsCacheSet && !clearSearchHistorySet && !clearResumePositionsSet && !searchHistoryRemoveSet && !unsetSettingsSet && !pruneMissingSet && !pruneOrphansSet && !vacuumDBSet && !pruneDuplicatesSet &&
		!clearCoverCacheSet && !deleteSet && !queueRemoveSet && !queueRemovePlaylistSet && !queueRemoveSearchSet && !queuePruneSet && !queueMissingLastSet && !queueSkipSet && !queueSkipPlaylistSet && !queueSkipSearchSet && !queueUnskipSet && !queueUnskipPlaylistSet && !queueUnskipSearchSet && !playlistAddSet && !playlistPrependSet && !playlistRemoveSet && !playlistInsertSet && !clearPlaylistSet && !trimPlaylistSet && !removeMissingFromPlaylistSet && !removeMissingAllPlaylistsSet &&
		!sortPlaylistSet && !shufflePlaylistSet && !reversePlaylistSet && !copyPlaylistSet && !mergeSet && !prependSet && !renameSet && !sortPlaylistsSet && !reversePlaylistsSet &&
		!dedupePlaylistSet && !dedupeAllPlaylistsSet && !queuePlaylistSet && !queuePlaylistNextSet && !queuePlaylistInsertSet &&
		!queueMoveSet && !queueInsertSet && !queueInsertSearchSet && !queueReverseSet && !shuffleQueueSet && !dedupeQueueSet && !queuePruneDuplicatesSet && !historyRemoveSet && !statsRemoveSet && !playLogRemoveSet && !historyRemoveSearchSet && !statsRemoveSearchSet && !playLogRemoveSearchSet && !historyRemovePlaylistSet && !statsRemovePlaylistSet && !playLogRemovePlaylistSet && !favoriteSet && !unfavoriteSet && !favoriteSearchSet && !unfavoriteSearchSet && !favoritePlaylistSet && !unfavoritePlaylistSet && !favoriteGroupSet && !clearFavoritesSet && !ratingSet && !ratingSearchSet && !ratingPlaylistSet && !clearRatingsSet && !movePlaylistSet && !movePlaylistTrackSet && !sortQueueSet && !playlistAddSearchSet && !playlistRemoveSearchSet && !playlistInsertSearchSet && !queueNextSet && !importQueueNextSet && len(queuePaths) == 0 && !importQueueSet && !searchQueueSet && !searchQueueNextSet &&
		!createPlaylistSet && *importPlaylist == "" && !importAllSet && !saveQueuePlaylistSet && !setSettingsSet && !lyricsOffsetSet && !lyricsOffsetSearchSet && !lyricsOffsetPlaylistSet && !lyricsOffsetsRemoveSearchSet && !lyricsOffsetsRemovePlaylistSet &&
		!exportPlaylistSet && !exportQueueSet && !exportAllSet && !exportAllLyricsSet && !exportAlbumsSet && !exportArtistsSet && !exportGenresSet && !syncSet && !exportBackupSet && !importBackupSet &&
		(!listeningStatsExportSet || (!listeningStatsSet && !listeningStatsJSONSet)) &&
		(!listeningStatsExportArtistsSet || (!listeningStatsSet && !listeningStatsJSONSet)) &&
		(!listeningStatsExportAlbumsSet || (!listeningStatsSet && !listeningStatsJSONSet)) &&
		(!listeningStatsExportGenresSet || (!listeningStatsSet && !listeningStatsJSONSet)) &&
		(!duplicateReportM3USet || (!duplicateReportSet && !duplicateReportJSONSet)) &&
		(!duplicateReportM3UAllSet || (!duplicateReportSet && !duplicateReportJSONSet)) &&
		(!playLogM3USet || (!playLogSet && !playLogJSONSet)) &&
		((!searchProvided && !listTracksSet && !historySet && !topPlayedSet && !missingFilesSet && !missingFilesJSONSet && !listFavoritesSet && !listFavoritesJSONSet) || strings.TrimSpace(*exportOut) == "") {
		_, _ = fmt.Fprintf(errOut, "music-tui: --dry-run requires a supported write mode (clear, unset, delete, sort, shuffle, copy, merge, rename, dedupe, queue or playlist mutation)\n")
		return cliArgs{code: 2}
	}
	modeCount := 0
	for _, set := range []bool{listTracksSet, listTracksJSONSet, searchSet, searchQueueSet, searchQueueNextSet, searchJSONSet, trackInfoSet, trackInfoJSONSet, statsSet, statsJSONSet, listeningStatsSet, listeningStatsJSONSet, playLogSet, playLogJSONSet, listPlaylistsJSONSet, *listAlbums, *listAlbumsJSON, *listArtists, *listArtistsJSON, *listGenres, *listGenresJSON, exportAlbumsSet, exportArtistsSet, exportGenresSet, exportQueueSet, queueTracksSet, queueJSONSet, renameSet, deleteSet, importQueueSet, syncSet, syncJSONSet, playlistTracksSet, playlistTracksJSONSet, (favoriteSet || favoriteSearchSet || favoritePlaylistSet || favoriteGroupSet), (unfavoriteSet || unfavoriteSearchSet || unfavoritePlaylistSet), listFavoritesSet, listFavoritesJSONSet, clearFavoritesSet, (ratingSet || ratingSearchSet || ratingPlaylistSet), clearRatingsSet, (playlistAddSet || playlistInsertSet || playlistPrependSet), playlistRemoveSet, clearPlaylistSet, trimPlaylistSet, removeMissingFromPlaylistSet, removeMissingAllPlaylistsSet, playlistAddSearchSet, playlistRemoveSearchSet, playlistInsertSearchSet, historySet, topPlayedSet, historyJSONSet, topPlayedJSONSet, missingFilesSet, missingFilesJSONSet, pruneMissingSet, pruneDuplicatesSet, duplicateReportSet, duplicateReportJSONSet, sessionInfoSet, sessionInfoJSONSet, scrobbleExportSet, scrobbleExportJSONSet, sortPlaylistSet, sortPlaylistsSet, reversePlaylistsSet, movePlaylistSet, movePlaylistTrackSet, sortQueueSet, shufflePlaylistSet, reversePlaylistSet, copyPlaylistSet, mergeSet, prependSet, playlistDiffSet, playlistDiffJSONSet, exportAllSet, exportAllLyricsSet, importAllSet, clearQueueSet, clearQueueSkippedSet, (queueRemoveSet || queueRemovePlaylistSet || queueRemoveSearchSet), ((queueSkipSet || queueSkipPlaylistSet || queueSkipSearchSet || queueUnskipSet || queueUnskipPlaylistSet || queueUnskipSearchSet) || queueRemoveSkippedSet), queuePruneSet, queueMoveSet, queueInsertSet, queueInsertSearchSet, queueMissingLastSet, queueReverseSet, shuffleQueueSet, dedupeQueueSet, queuePruneDuplicatesSet, (historyRemoveSet || historyRemoveSearchSet || historyRemovePlaylistSet), (statsRemoveSet || statsRemoveSearchSet || statsRemovePlaylistSet), (playLogRemoveSet || playLogRemoveSearchSet || playLogRemovePlaylistSet), clearHistorySet, clearStatsSet, clearPlayLogSet, (recordPlaySet || recordPlaySearchSet), lyricsOffsetSet, lyricsOffsetSearchSet, lyricsOffsetPlaylistSet, (lyricsOffsetsRemoveSearchSet || lyricsOffsetsRemovePlaylistSet), lyricsExportSet, lyricsExportJSONSet, clearLyricsOffsetsSet, clearLyricsCacheSet, lyricsCacheInfoSet, clearSearchHistorySet, searchHistoryRemoveSet, listSearchHistorySet, listSearchHistoryJSONSet, listLyricsOffsetsSet, listLyricsOffsetsJSONSet, listResumePositionsSet, listResumePositionsJSONSet, clearResumePositionsSet, coverCacheInfoSet, clearCoverCacheSet, exportBackupSet, importBackupSet, dedupePlaylistSet, dedupeAllPlaylistsSet, getSettingSet, setSettingsSet, listSettingsSet, listSettingsJSONSet, printPathsSet, printPathsJSONSet, completionSet, checkDBSet, checkDBJSONSet, dbOrphansSet, dbOrphansJSONSet, pruneOrphansSet, vacuumDBSet, unsetSettingsSet, saveQueuePlaylistSet, queuePlaylistSet, queuePlaylistNextSet, queuePlaylistInsertSet, createPlaylistSet} {
		if set {
			modeCount++
		}
	}
	// Count the legacy modes once so any pairing of two one-shot modes fails.
	// --export-out is not a mode of its own: it modifies --export-playlist or
	// --search (search export), so it is excluded here.
	legacyCount := 0
	if *exportPlaylist != "" {
		legacyCount++
	}
	if *importPlaylist != "" || (*importName != "" && !importAllSet) {
		legacyCount++
	}
	if *listPlaylists {
		legacyCount++
	}
	if len(queuePaths) > 0 {
		legacyCount++
	}
	if len(queueNextPaths) > 0 {
		legacyCount++
	}
	if importQueueNextSet {
		legacyCount++
	}
	if modeCount+legacyCount > 1 {
		switch {
		case listTracksSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-tracks cannot be combined with other modes\n")
		case listTracksJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-tracks-json cannot be combined with other modes\n")
		case searchSet || searchQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --search cannot be combined with other modes\n")
		case searchQueueNextSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --search-queue-next cannot be combined with other modes\n")
		case searchJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --search-json cannot be combined with other modes\n")
		case trackInfoSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --track-info cannot be combined with other modes\n")
		case trackInfoJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --track-info-json cannot be combined with other modes\n")
		case statsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --stats cannot be combined with other modes\n")
		case statsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --stats-json cannot be combined with other modes\n")
		case listeningStatsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats cannot be combined with other modes\n")
		case listeningStatsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --listening-stats-json cannot be combined with other modes\n")
		case missingFilesSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --missing-files cannot be combined with other modes\n")
		case missingFilesJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --missing-files-json cannot be combined with other modes\n")
		case pruneMissingSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --prune-missing cannot be combined with other modes\n")
		case pruneDuplicatesSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --prune-duplicates cannot be combined with other modes\n")
		case duplicateReportSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report cannot be combined with other modes\n")
		case duplicateReportJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report-json cannot be combined with other modes\n")
		case sessionInfoSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --session cannot be combined with other modes\n")
		case sessionInfoJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --session-json cannot be combined with other modes\n")
		case scrobbleExportSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --scrobble-export cannot be combined with other modes\n")
		case scrobbleExportJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --scrobble-export-json cannot be combined with other modes\n")
		case listPlaylistsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-playlists-json cannot be combined with other modes\n")
		case *listAlbums:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-albums cannot be combined with other modes\n")
		case *listAlbumsJSON:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-albums-json cannot be combined with other modes\n")
		case *listArtists:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-artists cannot be combined with other modes\n")
		case *listArtistsJSON:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-artists-json cannot be combined with other modes\n")
		case exportQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-queue cannot be combined with other modes\n")
		case queueTracksSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-tracks cannot be combined with other modes\n")
		case queueJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-json cannot be combined with other modes\n")
		case renameSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --rename-playlist cannot be combined with other modes\n")
		case deleteSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --delete-playlist cannot be combined with other modes\n")
		case importQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --import-queue cannot be combined with other modes\n")
		case syncSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --sync cannot be combined with other modes\n")
		case syncJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --sync-json cannot be combined with other modes\n")
		case playlistTracksSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks cannot be combined with other modes\n")
		case playlistTracksJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks-json cannot be combined with other modes\n")
		case favoriteSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite cannot be combined with other modes\n")
		case unfavoriteSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite cannot be combined with other modes\n")
		case favoriteSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-search cannot be combined with other modes\n")
		case unfavoriteSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite-search cannot be combined with other modes\n")
		case favoritePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-playlist cannot be combined with other modes\n")
		case unfavoritePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --unfavorite-playlist cannot be combined with other modes\n")
		case favoriteGroupSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --favorite-group cannot be combined with other modes\n")
		case listFavoritesSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-favorites cannot be combined with other modes\n")
		case listFavoritesJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-favorites-json cannot be combined with other modes\n")
		case clearFavoritesSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-favorites cannot be combined with other modes\n")
		case ratingSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --rate cannot be combined with other modes\n")
		case ratingSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --rate-search cannot be combined with other modes\n")
		case ratingPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --rate-playlist cannot be combined with other modes\n")
		case clearRatingsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-ratings cannot be combined with other modes\n")
		case playlistAddSet && !playlistInsertSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add cannot be combined with other modes\n")
		case playlistInsertSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert cannot be combined with other modes\n")
		case playlistPrependSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-prepend cannot be combined with other modes\n")
		case playlistRemoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove cannot be combined with other modes\n")
		case clearPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-playlist cannot be combined with other modes\n")
		case trimPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --trim-playlist cannot be combined with other modes\n")
		case removeMissingFromPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-missing-from-playlist cannot be combined with other modes\n")
		case removeMissingAllPlaylistsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-missing-from-all-playlists cannot be combined with other modes\n")
		case playlistAddSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search cannot be combined with other modes\n")
		case playlistInsertSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-insert-search cannot be combined with other modes\n")
		case playlistRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove-search cannot be combined with other modes\n")
		case historySet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --history cannot be combined with other modes\n")
		case topPlayedSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --top-played cannot be combined with other modes\n")
		case historyJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --history-json cannot be combined with other modes\n")
		case topPlayedJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --top-played-json cannot be combined with other modes\n")
		case sortPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist cannot be combined with other modes\n")
		case sortPlaylistsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlists cannot be combined with other modes\n")
		case reversePlaylistsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --reverse-playlists cannot be combined with other modes\n")
		case movePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --move-playlist cannot be combined with other modes\n")
		case movePlaylistTrackSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --move-playlist-track cannot be combined with other modes\n")
		case shufflePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --shuffle-playlist cannot be combined with other modes\n")
		case reversePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --reverse-playlist cannot be combined with other modes\n")
		case copyPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --copy-playlist cannot be combined with other modes\n")
		case mergeSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist cannot be combined with other modes\n")
		case prependSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --prepend-playlist cannot be combined with other modes\n")
		case playlistDiffSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff cannot be combined with other modes\n")
		case playlistDiffJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff-json cannot be combined with other modes\n")
		case exportAllSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-all-playlists cannot be combined with other modes\n")
		case exportAllLyricsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-all-lyrics cannot be combined with other modes\n")
		case exportAlbumsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-albums cannot be combined with other modes\n")
		case exportArtistsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-artists cannot be combined with other modes\n")
		case exportGenresSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-genres cannot be combined with other modes\n")
		case *listGenres:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-genres cannot be combined with other modes\n")
		case *listGenresJSON:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-genres-json cannot be combined with other modes\n")
		case importAllSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --import-all-playlists cannot be combined with other modes\n")
		case clearQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-queue cannot be combined with other modes\n")
		case clearQueueSkippedSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-queue-skipped cannot be combined with other modes\n")
		case queueRemoveSkippedSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove-skipped cannot be combined with other modes\n")
		case queueNextSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-next cannot be combined with other modes\n")
		case importQueueNextSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --import-queue-next cannot be combined with other modes\n")
		case queueRemoveSet && !queueRemovePlaylistSet && !queueRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove cannot be combined with other modes\n")
		case queueRemovePlaylistSet && !queueRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove-playlist cannot be combined with other modes\n")
		case queueRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove-search cannot be combined with other modes\n")
		case queueSkipSet || queueSkipPlaylistSet || queueSkipSearchSet || queueUnskipSet || queueUnskipPlaylistSet || queueUnskipSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-skip cannot be combined with other modes\n")
		case queuePruneSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-prune cannot be combined with other modes\n")
		case queueMissingLastSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-missing-last cannot be combined with other modes\n")
		case queueMoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-move cannot be combined with other modes\n")
		case queueInsertSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert cannot be combined with other modes\n")
		case queueInsertSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-insert-search cannot be combined with other modes\n")
		case queueReverseSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-reverse cannot be combined with other modes\n")
		case shuffleQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --shuffle-queue cannot be combined with other modes\n")
		case dedupeQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --dedupe-queue cannot be combined with other modes\n")
		case queuePruneDuplicatesSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-prune-duplicates cannot be combined with other modes\n")
		case clearHistorySet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-history cannot be combined with other modes\n")
		case historyRemoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-history cannot be combined with other modes\n")
		case statsRemoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-stats cannot be combined with other modes\n")
		case playLogRemoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-play-log cannot be combined with other modes\n")
		case historyRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-history-search cannot be combined with other modes\n")
		case statsRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-stats-search cannot be combined with other modes\n")
		case playLogRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-play-log-search cannot be combined with other modes\n")
		case historyRemovePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-history-playlist cannot be combined with other modes\n")
		case statsRemovePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-stats-playlist cannot be combined with other modes\n")
		case playLogRemovePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-play-log-playlist cannot be combined with other modes\n")
		case clearStatsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-stats cannot be combined with other modes\n")
		case clearPlayLogSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-play-log cannot be combined with other modes\n")
		case recordPlaySet || recordPlaySearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --record-play cannot be combined with other modes\n")
		case lyricsOffsetSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset cannot be combined with other modes\n")
		case lyricsOffsetSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-search cannot be combined with other modes\n")
		case lyricsOffsetPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset-playlist cannot be combined with other modes\n")
		case lyricsOffsetsRemoveSearchSet || lyricsOffsetsRemovePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-lyrics-offset-search / --remove-lyrics-offset-playlist cannot be combined with other modes\n")
		case lyricsExportSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export cannot be combined with other modes\n")
		case lyricsExportJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export-json cannot be combined with other modes\n")
		case clearLyricsOffsetsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-lyrics-offsets cannot be combined with other modes\n")
		case clearLyricsCacheSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-lyrics-cache cannot be combined with other modes\n")
		case lyricsCacheInfoSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-cache-info cannot be combined with other modes\n")
		case clearSearchHistorySet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-search-history cannot be combined with other modes\n")
		case searchHistoryRemoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --remove-search-history cannot be combined with other modes\n")
		case listSearchHistorySet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-search-history cannot be combined with other modes\n")
		case listSearchHistoryJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-search-history-json cannot be combined with other modes\n")
		case coverCacheInfoSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --cover-cache-info cannot be combined with other modes\n")
		case clearCoverCacheSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-cover-cache cannot be combined with other modes\n")
		case listLyricsOffsetsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-lyrics-offsets cannot be combined with other modes\n")
		case listLyricsOffsetsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-lyrics-offsets-json cannot be combined with other modes\n")
		case listResumePositionsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-resume-positions cannot be combined with other modes\n")
		case listResumePositionsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-resume-positions-json cannot be combined with other modes\n")
		case clearResumePositionsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-resume-positions cannot be combined with other modes\n")
		case exportBackupSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-backup cannot be combined with other modes\n")
		case importBackupSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --import-backup cannot be combined with other modes\n")
		case dedupePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --dedupe-playlist cannot be combined with other modes\n")
		case dedupeAllPlaylistsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --dedupe-all-playlists cannot be combined with other modes\n")
		case getSettingSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --get-setting cannot be combined with other modes\n")
		case listSettingsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-settings cannot be combined with other modes\n")
		case listSettingsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-settings-json cannot be combined with other modes\n")
		case printPathsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --paths cannot be combined with other modes\n")
		case printPathsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --paths-json cannot be combined with other modes\n")
		case checkDBSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --check-db cannot be combined with other modes\n")
		case checkDBJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --check-db-json cannot be combined with other modes\n")
		case dbOrphansSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --db-orphans cannot be combined with other modes\n")
		case dbOrphansJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --db-orphans-json cannot be combined with other modes\n")
		case pruneOrphansSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --prune-orphans cannot be combined with other modes\n")
		case vacuumDBSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --vacuum-db cannot be combined with other modes\n")
		case unsetSettingsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --unset-setting cannot be combined with other modes\n")
		case setSettingsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --set-setting cannot be combined with other modes\n")
		case saveQueuePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --save-queue-playlist cannot be combined with other modes\n")
		case queuePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist cannot be combined with other modes\n")
		case queuePlaylistNextSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-next cannot be combined with other modes\n")
		case queuePlaylistInsertSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-insert cannot be combined with other modes\n")
		case createPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --create-playlist cannot be combined with other modes\n")
		default:
			_, _ = fmt.Fprintf(errOut, "music-tui: conflicting modes\n")
		}
		return cliArgs{code: 2}
	}
	rest := fs.Args()
	if len(rest) > 1 {
		_, _ = fmt.Fprintf(errOut, "music-tui: too many arguments\n")
		return cliArgs{code: 2}
	}
	musicDir := ""
	if len(rest) == 1 {
		musicDir = rest[0]
	}
	return cliArgs{run: true, musicDir: musicDir, code: 0, playLogM3U: *playLogM3U, csvExport: *csvExport, exportPlaylist: *exportPlaylist, exportOut: *exportOut, exportQuery: *exportQuery, absoluteExport: *exportAbsolute, importPlaylist: *importPlaylist, importName: *importName, listPlaylists: *listPlaylists, listPlaylistsJSON: *listPlaylistsJSON, listAlbums: *listAlbums, listAlbumsJSON: *listAlbumsJSON, listArtists: *listArtists, listArtistsJSON: *listArtistsJSON, favoritePaths: favoritePaths, unfavoritePaths: unfavoritePaths, favoriteSearch: favoriteSearch, unfavoriteSearch: unfavoriteSearch, favoritePlaylist: *favoritePlaylist, unfavoritePlaylist: *unfavoritePlaylist, favoriteGroup: favoriteGroup, listFavorites: *listFavorites, listFavoritesJSON: *listFavoritesJSON, clearFavorites: *clearFavorites, ratingPaths: ratingPaths, ratingSearch: ratingSearch, ratingPlaylist: *ratingPlaylist, ratingStars: *ratingStars, ratingStarsSet: ratingStarsSet, clearRatings: *clearRatings, queuePaths: queuePaths, queueNextPaths: queueNextPaths, importQueueNext: *importQueueNext, searchQuery: *search, searchQueue: *searchQueue, searchQueueNext: *searchQueueNext, searchJSON: *searchJSON, trackInfo: *trackInfo, trackInfoJSON: *trackInfoJSON, listTracks: *listTracks, listTracksJSON: *listTracksJSON, stats: *stats, statsJSON: *statsJSON, listeningStats: *listeningStats, listeningStatsExport: *statsExport, listeningStatsExportArtists: *statsExportArtists, listeningStatsExportAlbums: *statsExportAlbums, listeningStatsExportGenres: *statsExportGenres, listeningStatsDays: listeningStatsDaysVal, listeningStatsTop: listeningStatsTopVal, listeningStatsJSON: *listeningStatsJSON, missingFiles: *missingFiles, missingFilesJSON: *missingFilesJSON, pruneMissing: *pruneMissing, pruneDuplicates: *pruneDuplicates, duplicateReport: *duplicateReport, duplicateReportJSON: *duplicateReportJSON, duplicateReportM3U: *duplicateReportM3U, duplicateReportM3UAll: *duplicateReportM3UAll, exportQueue: *exportQueue, queueTracks: *queueTracks, queueJSON: *queueJSON, renamePlaylist: *renamePlaylist, renameTo: *renameTo, deletePlaylist: *deletePlaylist, importQueue: *importQueue, syncLibrary: *syncLibrary, syncJSON: *syncJSON, playlistTracks: *playlistTracks, playlistTracksJSON: *playlistTracksJSON, playlistAdd: *playlistAdd, playlistPrepend: *playlistPrepend, prependPlaylist: *prependPlaylist, playlistInsert: *playlistInsert, playlistInsertSearch: *playlistInsertSearch, playlistInsertPosition: *toPosition, playlistRemove: *playlistRemove, clearPlaylist: *clearPlaylist, trimPlaylist: *trimPlaylist, removeMissingFromPlaylist: *removeMissingFromPlaylist, removeMissingAllPlaylists: *removeMissingAllPlaylists, playlistAddSearch: *playlistAddSearch, playlistRemoveSearch: *playlistRemoveSearch, playlistQuery: *exportQuery, playlistTrackPaths: playlistTrackPaths, history: *history, topPlayed: *topPlayed, historyJSON: *historyJSON, topPlayedJSON: *topPlayedJSON, historySortField: *historySortField, historyLimit: *historyLimit, historyDays: historyDaysVal, playLog: *playLog, playLogJSON: *playLogJSON, sessionInfo: *sessionInfo, sessionInfoJSON: *sessionInfoJSON, scrobbleExport: *scrobbleExport, scrobbleExportJSON: *scrobbleExportJSON, dryRun: *dryRun, sortPlaylist: *sortPlaylist, sortPlaylists: *sortPlaylists, reversePlaylists: *reversePlaylists, movePlaylist: *movePlaylist, movePlaylistTrack: *movePlaylistTrack, toPosition: *toPosition, toPositionSet: toPositionSet, sortQueue: *sortQueue, shufflePlaylist: *shufflePlaylist, reversePlaylist: *reversePlaylist, sortBy: *sortBy, sortDesc: *sortDesc, copyPlaylist: *copyPlaylist, copyTo: *copyTo, mergePlaylist: *mergePlaylist, intoPlaylist: *intoPlaylist, playlistDiff: *playlistDiff, playlistDiffJSON: *playlistDiffJSON, againstPlaylist: *againstPlaylist, diffCommon: *diffCommon, diffOnlyInTarget: *diffOnlyInTarget, exportAllPlaylists: *exportAllPlaylists, exportAllLyrics: *exportAllLyrics, exportAlbums: *exportAlbums, exportArtists: *exportArtists, listGenres: *listGenres, listGenresJSON: *listGenresJSON, exportGenres: *exportGenres, exportDir: *exportDir, importAllPlaylists: *importAllPlaylists, clearQueue: *clearQueue, clearQueueSkipped: *clearQueueSkipped, queueRemoveSkipped: *queueRemoveSkipped, queueRemove: queueRemove, queueRemovePlaylist: queueRemovePlaylist, queueRemoveSearch: queueRemoveSearch, queuePrune: *queuePrune, queueMissingLast: *queueMissingLast, queueMove: *queueMove, queueInsert: queueInsert, queueInsertSearch: queueInsertSearch, toIndex: *toIndex, toIndexSet: toIndexSet, queueReverse: *queueReverse, shuffleQueue: *shuffleQueue, dedupeQueue: *dedupeQueue, queuePruneDuplicates: *queuePruneDuplicates, historyRemove: historyRemove, statsRemove: statsRemove, playLogRemove: playLogRemove, historyRemoveSearch: historyRemoveSearch, statsRemoveSearch: statsRemoveSearch, playLogRemoveSearch: playLogRemoveSearch, historyRemovePlaylist: historyRemovePlaylist, statsRemovePlaylist: statsRemovePlaylist, playLogRemovePlaylist: playLogRemovePlaylist, clearHistory: *clearHistory, clearStats: *clearStats, clearPlayLog: *clearPlayLog, recordPlay: recordPlay, recordPlaySearch: recordPlaySearch, playedAt: playedAtVal, lyricsOffset: *lyricsOffset, lyricsOffsetSearch: *lyricsOffsetSearch, lyricsOffsetPlaylist: *lyricsOffsetPlaylist, lyricsOffsetsRemoveSearch: lyricsOffsetsRemoveSearch, lyricsOffsetsRemovePlaylist: lyricsOffsetsRemovePlaylist, lyricsExport: *lyricsExport, lyricsExportJSON: *lyricsExportJSON, offsetMs: *offsetMs, lyricsOffsetAdd: *lyricsOffsetAdd, lyricsOffsetAddSet: lyricsOffsetAddSet, clearLyricsOffsets: *clearLyricsOffsets, clearLyricsCache: *clearLyricsCache, lyricsCacheInfo: *lyricsCacheInfo, clearSearchHistory: *clearSearchHistory, searchHistoryRemove: searchHistoryRemove, listSearchHistory: *listSearchHistory, listSearchHistoryJSON: *listSearchHistoryJSON, coverCacheInfo: *coverCacheInfo, clearCoverCache: *clearCoverCache, listLyricsOffsets: *listLyricsOffsets, listLyricsOffsetsJSON: *listLyricsOffsetsJSON, listResumePositions: *listResumePositions, listResumePositionsJSON: *listResumePositionsJSON, clearResumePositions: *clearResumePositions, exportBackup: *exportBackup, importBackup: *importBackup, dedupePlaylist: *dedupePlaylist, dedupeAllPlaylists: *dedupeAllPlaylists, getSetting: *getSetting, setSettings: setSettings, listSettings: *listSettings, listSettingsJSON: *listSettingsJSON, printPaths: *printPaths, printPathsJSON: *printPathsJSON, checkDB: *checkDB, checkDBJSON: *checkDBJSON, dbOrphans: *dbOrphans, dbOrphansJSON: *dbOrphansJSON, pruneOrphans: *pruneOrphans, vacuumDB: *vacuumDB, unsetSettings: unsetSettings, saveQueuePlaylist: *saveQueuePlaylist, queuePlaylist: *queuePlaylist, queuePlaylistNext: *queuePlaylistNext, queuePlaylistInsert: *queuePlaylistInsert, createPlaylist: *createPlaylist, queueSkip: queueSkip, queueSkipPlaylist: queueSkipPlaylist, queueSkipSearch: queueSkipSearch, queueUnskip: queueUnskip, queueUnskipPlaylist: queueUnskipPlaylist, queueUnskipSearch: queueUnskipSearch, excludeSkipped: *excludeSkipped}
}

// flagProvided reports whether name was explicitly passed on the command line.
// completionScript renders a shell completion script listing every long flag
// name (without the leading dashes) for the given shell.
// completionFlag is one command-line flag offered to the completion script
// generator: its long name (without dashes) and its usage description.
type completionFlag struct {
	Name  string
	Usage string
}

// completionDesc collapses whitespace in a flag usage into a single line
// suitable for completion descriptions.
func completionDesc(usage string) string {
	return strings.Join(strings.Fields(usage), " ")
}

// escapeZshDesc escapes a description for a single-quoted zsh _describe
// entry of the form '--name:desc'.
func escapeZshDesc(desc string) string {
	desc = strings.ReplaceAll(desc, `\`, `\\`)
	desc = strings.ReplaceAll(desc, "'", `'\''`)
	desc = strings.ReplaceAll(desc, ":", `\:`)
	return desc
}

// escapeFishDesc escapes a description for a single-quoted fish -d value.
func escapeFishDesc(desc string) string {
	desc = strings.ReplaceAll(desc, `\`, `\\`)
	desc = strings.ReplaceAll(desc, "'", `\'`)
	return desc
}

// completionValueFlags lists the static value candidates for enumerable
// flags; each slice is sorted and duplicates removed.
var completionValueFlags = map[string][]string{
	"completion":    {"bash", "fish", "zsh"},
	"sort-by":       {"added", "album", "albums", "artist", "artist_album", "duration", "format", "genre", "id", "key", "last_played", "missing", "name", "offset", "path", "plays", "rating", "title", "tracks", "value", "year"},
	"sort-by-field": {"added", "album", "artist", "duration", "format", "genre", "last_played", "plays", "rating", "title", "year"},
}

// completionValueOrder fixes the order in which enumerable flags are emitted
// so the generated scripts are deterministic.
var completionValueOrder = []string{"completion", "sort-by", "sort-by-field"}

func completionScript(shell string, flags []completionFlag) (string, error) {
	sorted := append([]completionFlag(nil), flags...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	var sb strings.Builder
	switch shell {
	case "bash":
		words := make([]string, 0, len(sorted)*2)
		for _, f := range sorted {
			words = append(words, "--"+f.Name)
		}
		sb.WriteString("# bash completion for music-tui\n")
		sb.WriteString("_music_tui_complete() {\n")
		sb.WriteString("  local cur=\"${COMP_WORDS[COMP_CWORD]}\" prev=\"${COMP_WORDS[COMP_CWORD-1]}\"\n")
		sb.WriteString("  case \"$prev\" in\n")
		for _, name := range completionValueOrder {
			cands := completionValueFlags[name]
			if !completionHasFlag(sorted, name) || len(cands) == 0 {
				continue
			}
			sb.WriteString("    --" + name + ") COMPREPLY=( $(compgen -W \"" + strings.Join(cands, " ") + "\" -- \"$cur\") ); return ;;\n")
		}
		sb.WriteString("  esac\n")
		sb.WriteString("  COMPREPLY=( $(compgen -W \"" + strings.Join(words, " ") + "\" -- \"$cur\") )\n")
		sb.WriteString("}\n")
		sb.WriteString("complete -F _music_tui_complete music-tui\n")
	case "zsh":
		sb.WriteString("#compdef music-tui\n")
		sb.WriteString("_music_tui() {\n")
		sb.WriteString("  local -a opts\n")
		sb.WriteString("  opts=(" + strings.Join(zshCompletionEntries(sorted), " ") + ")\n")
		sb.WriteString("  case \"$words[CURRENT-1]\" in\n")
		for _, name := range completionValueOrder {
			cands := completionValueFlags[name]
			if !completionHasFlag(sorted, name) || len(cands) == 0 {
				continue
			}
			sb.WriteString("    --" + name + ") compadd -- " + strings.Join(cands, " ") + " ;;\n")
		}
		sb.WriteString("  esac\n")
		sb.WriteString("  _describe 'option' opts\n")
		sb.WriteString("}\n")
		sb.WriteString("compdef _music_tui music-tui\n")
	case "fish":
		sb.WriteString("# fish completion for music-tui\n")
		for _, f := range sorted {
			if desc := completionDesc(f.Usage); desc != "" {
				_, _ = fmt.Fprintf(&sb, "complete -c music-tui -l %s -d '%s'\n", f.Name, escapeFishDesc(desc))
			} else {
				_, _ = fmt.Fprintf(&sb, "complete -c music-tui -l %s\n", f.Name)
			}
			if cands := completionValueFlags[f.Name]; len(cands) > 0 {
				_, _ = fmt.Fprintf(&sb, "complete -c music-tui -l %s -r -a '%s'\n", f.Name, strings.Join(cands, " "))
			}
		}
	default:
		return "", fmt.Errorf("--completion supports bash, zsh or fish, not %q", shell)
	}
	return sb.String(), nil
}

// completionHasFlag reports whether sorted contains name.
func completionHasFlag(sorted []completionFlag, name string) bool {
	for i := range sorted {
		if sorted[i].Name == name {
			return true
		}
	}
	return false
}

// zshCompletionEntries formats sorted flags as '--name:desc' (or '--name'
// when the usage is empty) entries for _describe, descriptions escaped.
func zshCompletionEntries(sorted []completionFlag) []string {
	out := make([]string, len(sorted))
	for i, f := range sorted {
		entry := "--" + f.Name
		if desc := completionDesc(f.Usage); desc != "" {
			entry += ":" + escapeZshDesc(desc)
		}
		out[i] = "'" + entry + "'"
	}
	return out
}

func flagProvided(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

func parseArgs(args []string, out, errOut io.Writer) (run bool, musicDir string, code int) {
	res := parseArgsFull(args, out, errOut)
	return res.run, res.musicDir, res.code
}

// defaultExportPath mirrors the TUI export location:
// <data dir>/exports/<sanitized playlist name>.m3u.
func defaultExportPath(name string) string {
	dir, err := store.DataDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "exports", library.SanitizeFilename(name)+".m3u")
}

// runQueueTracks appends the library tracks matching paths to the persisted
// play queue (skipping IDs already queued, keeping parameter order).  Any
// unknown or unsupported path fails the whole command without writing.

// resolveMusicDir returns a sensible default music directory.
func resolveMusicDir(arg string) string {
	if arg != "" {
		return arg
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	musicPath := filepath.Join(home, "Music")
	if info, err := os.Stat(musicPath); err == nil && info.IsDir() {
		return musicPath
	}
	return "."
}
