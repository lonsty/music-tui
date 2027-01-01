# Switch tabs by clicking the tab bar

## Why

The tab bar renders two tabs (Playlists and Local) as clickable-looking
labels, and left-click selection already works for rows, lyric lines, the
progress bar and overlay lists. Clicking a tab label itself still does
nothing, which is surprising for users coming from terminal apps with
clickable tab headers.

## What Changes

- Record the visible tab-bar segments (terminal columns of each tab's
  label/body, including its icon and active marker) while rendering the tab
  bar, and route a left click on a tab segment to the same tab switch as
  `Tab` (`global.switch_tab`) — selecting that tab directly rather than
  cycling.
- Clicked tab markers stay ignored outside the tab bar (row 0), when the
  fullscreen player or any overlay is open, and on the blank space after the
  last tab.
- Spec delta in `keybinding-system` (ADDED requirement 鼠标点击标签栏切换标签),
  README mouse feature row, CHANGELOG and tests covering direct Local /
  Playlists switching (with the same playlist loading side effects as the
  Tab key), active-tab click no-op, blank-space and overlay/fullscreen
  ignored, and non-left buttons ignored.
