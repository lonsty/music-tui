# README queue key-table notes for play-keep and drop-played

## Why

The generated queue key table only lists the short label for `r` and `l`;
the manual prose note below the table in the README explaining the undo
window and missing-track notice for those actions is absent.

## What Changes

- Add a short prose note after the generated key tables documenting that
  `l` plays the selected queue entry without removing anything and `r`
  removes entries up to and including the playing track with a 5-second undo.
