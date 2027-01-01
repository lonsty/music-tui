# Design

- `internal/tui/model.go`: extend the overlay enum with
  `overlaySettingsSearch` (settings browse with the search input focused).
- `internal/tui/keymap.go`: new `ActionID` `actionSettingsSearch = "settings.search"`
  bound to `/` in `scopeOverlaySettingsBrowse`; `activeScopes` treats
  `overlaySettingsSearch` like `scopeInputSearch` (modal text input; `Esc`,
  `Enter` and history keys resolve there); `isOverlayScope`/input handling
  lists updated where `overlayHelpSearch` appears (`activeScopes`,
  `isInputScope`, `forwardToInput`, `applySearchInputValue`, blink, render
  dispatch, key forwarding in `update.go`).
- `internal/tui/state.go`: `OverlayState.settingsQuery string`.
- `internal/tui/keys_settings.go`: `enterSettingsSearch()`,
  `handleSettingsSearchAction(action, msg)` (Enter → keep filter and return to
  `overlaySettingsBrowse`; Esc → clear query and return to browse);
  `settingsFilteredFields()` returns the ordered `[]settingsField` that match
  `settingsQuery` (empty query → all fields); `settingsMoveNext/Prev` and
  `settingsActivateField` operate on the filtered list; when the filtered list
  is empty, activation/navigation is a no-op. Matching uses
  `library.TokenizeSearch` + `library.SearchTermsMatch` over the localized
  label and the rendered value label for each field.
- `internal/tui/render_overlays.go` `renderSettingsOverlay`: when
  `activeOvl == overlaySettingsSearch` render input title rows (search icon,
  input view, input footer chips, divider) like other search overlays; when
  `settingsQuery != ""` and not editing, append `searchFilterChip(settingsQuery)`
  to the title. When a query is active, build body rows only from filtered
  fields: emit the section header for a field only on the first matched field
  of that section, then each matched field row (and its hint lines where they
  belonged: keep `settingsRowOptsHint`/`settingsRowOptsEx` only when the opts
  field matched and the query is empty? Simpler: show hints only when unfiltered).
  Empty filtered result shows the shared `no_search_results` empty state with
  `search_clear_hint` + clear chip.
- Settings overlay navigation with a filter on: `ovlScrollRow` tracks the
  active row in the filtered plan.
- Close (`closeSettings`, `closeOverlay`) clears `settingsQuery` and blurs input.
