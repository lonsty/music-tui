# Design

- `copyPathTarget` already switches on the active overlay before falling back
  to the active track-list context and finally `currentTrack`. Add cases for
  `overlayInfo` (return `a.infoTarget()` when its ID is pinned and the track
  still exists) and for the fullscreen view (return `a.currentTrack`); the
  fullscreen view normally has no track-list context, so the existing fallback
  to `currentTrack` already gives the playing track, and the explicit branch
  keeps the contract obvious.
- The existing empty-path (`No track to copy`) and write-failure
  (`Could not copy path`) status paths are reused unchanged.
