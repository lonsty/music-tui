# Sort and reverse the add-to-playlist overlay

## Why

The "add to playlist" overlay lists playlists in playlist-list order only;
with many playlists, finding the target by name requires typing a filter.
The playlist list itself supports `o` / `O` / `V` sorting and reversal, and
the overlay should offer the same convenience for the playlist snapshot it
shows.

## What Changes

- In the add-to-playlist overlay (`a` from track lists, groups, overlays)
  `o` cycles the overlay's own sort order (same fields as the playlist list:
  manual → name → tracks → duration → added), `O` toggles the direction,
  and `V` reverses the displayed order; the sort state is display-only,
  resets to manual order each time the overlay opens, and never persists or
  changes the real playlist list order.
- Sorting applies on top of the active `/` filter (filter then sort), keeps
  the cursor on the same playlist ID when possible, and Favorites stays
  first unless the sort is reversed? — no: Favorites follows the selected
  order like other playlists except manual order where it stays first (same
  rule as the playlist list).
- The overlay footer shows sort direction/field in the title chip (`Sort:
  Name ↓`) while a non-manual order is active.
- README feature row, specs and tests updated.
