# Tasks

- [x] Add `seekBarHit`, relative hit recording (`setSeekRel` / `commitSeekHit`)
      and click handling (`handleSeekBarClick`, `cmdSeekTo`).
- [x] Record the progress-bar rectangle in the fullscreen player, mini player
      and mini lyrics renderers (direct and legacy paths); clear per frame.
- [x] Route left clicks on the progress bar from `handleLeftClick` before
      data-row hit testing.
- [x] Add tests for fullscreen (direct and legacy), mini player and mini
      lyrics clicks, out-of-bar clicks, paused state preservation and unknown
      duration.
- [x] Update README mouse feature row, CHANGELOG bullet and archive the
      OpenSpec change.
