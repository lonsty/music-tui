# Design

- Action `actionPlaylistListDedupe ActionID = "playlist.list_dedupe_all"`,
  binding `D` in `scopePlaylistList` (groupObject, rank 36, label
  `hint_dedupe`, desc `action_playlist_list_dedupe`). Add EN/ZH i18n keys
  `action_playlist_list_dedupe`, `playlist_list_deduped`,
  `playlist_list_dedupe_none`.
- `dedupeAllPlaylists()` in `keys_playlist.go` iterates `a.playlists`:
  loads each playlist's tracks via the store (through a `tea.Cmd` so the UI
  goroutine never queries SQL), computes kept IDs with a shared helper
  `dedupeTrackIDs(tracks)` (same rule as `dedupePlaylistTracksOrder`), and
  rewrites changed playlists via `RewritePlaylistTracks`. The command
  returns `playlistsDedupedMsg{changed []dedupedPlaylist, removed int,
  changedCount int, err error}` where each `dedupedPlaylist` carries
  playlist ID, previous IDs and new IDs.
- On the message: store `a.dedupeAllUndo = &undoPlaylistListDedupe{entries,
  expiresAt: now+5s}` (new field on `PlaylistState`), set status, reload
  playlists via `cmdLoadPlaylists()` to refresh track counts.
- `undoPlaylistListDedupe()` is triggered by `actionPlaylistUndoDelete` (`u`)
  in the playlist-list scope when `a.dedupeAllUndo != nil` and not expired:
  it rewrites each playlist back to its previous IDs in a command and shows
  a restored status. Expired or stale snapshots clear and show the existing
  `undo_expired` message. Other list actions (`V`, `o`, `O`, `J`, `K`, `T`,
  `B`, delete) drop the snapshot like they replace the existing move/delete
  undo.
