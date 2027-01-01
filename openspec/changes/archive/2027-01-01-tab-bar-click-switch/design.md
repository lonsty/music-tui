# Design

- A small `tabBarHit` struct on `App`/render state records for the most
  recent frame the terminal row (`y`) and the `[x0, x1]` column range of each
  rendered tab segment (inclusive), reset at the start of each frame like
  `frameSeek` / `frameLyrics`.
- `renderTabBar` computes the ranges while writing the segments (it already
  accumulates `lineW` per tab): Local/Playlists segment width is the active
  marker + icon + separator + label + trailing space. Record ranges only for
  the normal view (row `topPad`) since fullscreen replaces the body; overlays
  are handled in `handleLeftClick` by checking `activeOvl == overlayNone` and
  `currentView == viewNormal`.
- `handleLeftClick` checks the tab-bar hit before `frameHit` (the tab bar sits
  above the body rows, so there is no overlap): a hit on the non-active tab
  calls `switchTab()` until `activeTab` equals the clicked tab (the existing
  two-tab cycle switches once; reuse `switchTab` so playlist loading,
  saved-local-query handoff and clearing playlist filters behave identically to
  the Tab key). Clicking the active tab is a no-op. Clicks on the blank fill
  after the last tab, or away from row `topPad`, are ignored.
- `switchTab` may return a `tea.Cmd` (loading playlists); `handleLeftClick`
  returns it so the click behaves like the keyboard switch.
