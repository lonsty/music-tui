# Search within the help overlay

## Why

The help overlay lists every binding across five sections (current context,
global, local library, playlist and media keys). As the keymap has grown
past 200 actions the list no longer fits on a normal terminal and scrolling
by eye to find a key is slow. Mature TUI apps (lazygit, btop, k9s) let users
filter their keybinding/help screen by typing part of a key or action name.

## What Changes

- Pressing `/` in the help overlay (`overlay.help_search`, scope
  `overlay.help`) opens the shared search input in a help-search mode
  (`overlayHelpSearch`). The sections are filtered to binding rows whose key
  or description matches every token of the query (shared tokeniser: AND
  terms, quoted phrases, `-` negation, case-insensitive substring); sections
  without matching rows are hidden and non-matching rows are dropped.
- While searching the title row becomes the search input followed by the
  search-input footer chips and the divider (matching the other overlay
  searches); `Enter` closes the input keeping the filter applied and shows
  the active query chip with the clear chip on the title row; `Esc` cancels
  and clears the filter. Pressing `/` again resumes editing with the current
  query. No matches shows the shared "no search results" empty state.
- Scrolling (`j`/`k`, PgUp/PgDn) and closing (`Esc`, `?`, `q`) keep working
  on the filtered list; leaving the help overlay clears the help query.
- Spec delta in `keybinding-system`, README help note and CHANGELOG; golden
  snapshots regenerated and tests for filtering, Esc/Enter, re-edit, empty
  state and cleanup.
