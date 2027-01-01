# Design

- keymap: `actionSearchPlayAll ActionID = "library.search_play_all"` key
  "ctrl+enter" scope input.search group primary rank 89, labels
  `hint_search_play_all` / `action_search_play_all`.
- keys_search.go `handleSearchAction`: new case `actionSearchPlayAll`:
  store current query in search history (recordSearchQuery), then
  - for library scope (the default fallthrough where `actionSearchPlay`
    lives): close overlay, blur, set lastQuery, sync search library view,
    set cursor to first row (`a.cursorPos = 0` when filteredLen>0) and
    `return a.cmdPlayTrack(0)`? `cmdPlayTrack(pos)` expects position in
    filtered list; use `a.cmdPlayTrackValue(a.filteredTrack(0))`? Existing
    actionSearchPlay uses `a.cmdPlayTrack(a.cursorPos)`. For play-all:
    `a.cursorPos = 0; return a.cmdPlayTrack(0)` — but check search view
    sync uses searchDrilldown. Reuse the existing actionSearchPlay code by
    setting cursor 0 before branching: at top of `actionSearchPlayAll`,
    call helper `a.searchPlayAll()` that mirrors actionSearchPlay reset
    steps for library scope; for playlist/overlay scopes where cursor is
    filter-backed set cursor 0 then behave like actionSearchPlay.
  - Simplest correct: in handleSearchAction before scope branches:
    ```go
    if action == actionSearchPlayAll {
        if a.queueSearchScope() { a.cursor = 0 } // etc per scope cursor field
    }
    ```
    Implement for library scope only (documented): if any other search scope
    → forward as actionSearchPlay? Spec says library track list search.
- i18n labels; README row in search input section via generator.
