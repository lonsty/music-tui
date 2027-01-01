# Design

- `model.go`: add `overlayHelpSearch` overlay value after `overlayHelp`;
  `state.go`/`App` gains `helpQuery string`.
- `keymap.go`: new action `actionHelpSearch ActionID = "overlay.help_search"`
  bound to `/` in `scopeOverlayHelp` (group Object, rank 35, `hint_search`,
  `action_help_search`). `activeScopes` treats `overlayHelpSearch` as
  `scopeInputSearch` (modal, alongside the other overlay searches);
  `isOverlayScope` includes it.
- `keys.go`: `handleSearchAction` dispatches to `handleHelpSearchAction`
  when `a.activeOvl == overlayHelpSearch`; `forwardToInput` already feeds
  `scopeInputSearch` to `searchInput` and calls `applySearchInputValue`;
  that function calls `a.applyHelpSearchInput()` in help search mode, which
  copies the trimmed input into `helpQuery` and resets `ovlScrollRow`.
  `actionSearchPlay` returns to `overlayHelp` keeping the query; Esc
  (`actionSearchCancel`) clears query and returns to `overlayHelp`.
  `closeOverlay` clears `helpQuery` and the input when leaving help.
  `globalAction` for `actionHelpSearch` seeds the input with `helpQuery`,
  focuses it and switches `activeOvl` to `overlayHelpSearch`.
- `render_overlays.go` `renderHelpOverlay`: when `overlayHelpSearch`, build
  the input title rows like the other overlay searches; otherwise show
  `helpTitle` plus `searchFilterChip(helpQuery)` when query non-empty.
  Filter each section's rows with `library.SearchTermsMatch([]string{key,
  label}, tokens)` and drop empty sections; when the query is non-empty and
  nothing matches render the shared no-results empty state.
- `render.go` renders the help overlay for both `overlayHelp` and
  `overlayHelpSearch`; `update.go` `blinkActiveInput` forwards to the shared
  input in help search mode.
- i18n keys: `action_help_search` (EN/ZH).
- Tests: `internal/tui/help_search_test.go`.
