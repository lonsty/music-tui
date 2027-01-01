# Design

- keymap: `actionCopyPlaylistName ActionID = "playlist.copy_name"`, key
  "ctrl+y", scope playlist.list, group object, rank 51, labels
  `hint_copy_playlist_name` / `action_copy_playlist_name`.
- keys_playlist.go `handlePlaylistListAction`: new case calls
  `a.copyPlaylistName()` in new file `internal/tui/copy_playlist_name.go`:
  resolve `pl := a.currentPlaylist()`; empty/favorites? copy the display
  name (`a.playlistDisplayName(pl)` — Favorites for built-in). Write OSC 52
  via `a.clipboardWriter()`, status `fmt.Sprintf(T("copy_playlist_name_ok"),
  name)`; error → `copy_path_error`.
- i18n: EN "Copy name" / "Copy playlist name" / "Copied playlist: %s";
  ZH "复制名称" / "复制歌单名称" / "已复制歌单：%s".
