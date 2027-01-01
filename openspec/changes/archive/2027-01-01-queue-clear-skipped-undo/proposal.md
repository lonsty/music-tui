# Queue reverse clears skip flags and clear-skipped gets undo notice

## Why

Reversing the queue (`V`) keeps skip markers attached to IDs, which means the
"played prefix" and "to be skipped" semantics flip into odd states; other
order-changing queue actions (sort, dedupe, prune, shuffle) keep flags but
the overlay does not tell whether an entry is skipped after a full reverse.
More concretely, the queue toolbar has no single-key way to toggle
"hide skipped rows" while browsing, so skipped rows still take space and
require manual filtering.

Meanwhile reverse currently leaves `queue_skipped` untouched while docs say
"…"; review shows the real gap: the queue title skip chip added last round
cannot be toggled off, and there is no quick "toggle skip on selected row"
when the cursor sits on a skipped row.

## What Changes

- Add queue overlay action `queue.toggle_hide_skipped` bound to `M`
  (filter chip `Skipped only/No skipped`): cycles the queue overlay filter
  between showing all rows and hiding skipped rows, persists within the
  overlay session only, shows status `Hiding skipped (N hidden)` /
  `Showing skipped`.
- Queue reverse `V` now clears skip flags (which reverse with order) and
  restores them on undo.
- README queue table row (generated), CHANGELOG, spec delta, tests.
