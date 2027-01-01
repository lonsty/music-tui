# Persistent speed chip in the status bar

## Why

Playback speed (round 643) is only visible through a transient 2-second status
notice; once it fades the user cannot tell at a glance that playback is at
1.5x. Mature players keep a persistent speed indicator.

## What Changes

- While the active playback speed differs from 1.0x, the status bar shows a
  persistent ` 1.5x ` chip after the sleep-timer chip (both TrueColor and
  quantized/ASCII renderers), dropped on very narrow terminals after the
  offset and sleep chips.
- README, CHANGELOG, spec and tests.
