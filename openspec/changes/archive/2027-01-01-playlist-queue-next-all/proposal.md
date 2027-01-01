# CLI queue-playlist-insert and play-next ordering check + bulk queue next from search

## Why

`--search-queue <query>` appends matching tracks to the tail of the queue;
there is no CLI counterpart to insert matching tracks at the **front** of the
queue ("play next"), which the TUI offers via `E` per track.

## What Changes

- New `--search-queue-next <query>`: inserts matching library tracks (default
  library order; honouring `--sort-by`, `--limit`, `--sort-desc`) at the front
  of the persisted queue in result order, skipping already-queued IDs, and
  prints `Queued N tracks next`; supports `--dry-run` (`Would queue N tracks
  next`) and is mutually exclusive with other modes.
- README CLI row, CHANGELOG, spec, tests.
