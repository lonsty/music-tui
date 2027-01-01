# Design

- `cmd/music-tui/cli_common.go sortPlaylistList`: add case `"missing"` sorting
  `pls[i].MissingCount > pls[j].MissingCount` (stable; Favorites keeps its
  leading position because GetPlaylists returns it first and the tie keeps
  order; but to be explicit, when Favorites is present keep it first only for
  name? Existing cases tracks/duration/added reorder across all playlists, so
  mirror them).  add `"missing"` to valid sort field checks for
  `--list-playlists[-json]` and `--sort-playlists` and to completion
  candidates in `cli_args.go` and `main_test.go`.
