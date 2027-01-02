package tui

// refreshOverlayFavoritesFilters recomputes the favorites-only filtered views
// of the recent, top-played, duplicates and listening-stats overlays after
// the favorites set loaded or its membership changed.
func (a *App) refreshOverlayFavoritesFilters() {
	if a.qFavoritesOnly {
		a.rebuildQueueVisibleFilter()
		a.keepQueueCursorVisible()
	}
	if a.rFavoritesOnly {
		a.rebuildRecentFiltered()
		a.keepRecentCursorVisible()
	}
	if a.tpFavoritesOnly {
		a.rebuildTopPlayedFiltered()
		a.keepTopPlayedCursorVisible()
	}
	if a.dupFavoritesOnly {
		a.rebuildDuplicatesDisplay()
		a.clampDuplicatesCursor()
		a.keepDuplicatesCursorVisible()
	}
	if a.lsFavoritesOnly && a.lsLoaded {
		a.recomputeListeningStats()
		a.lsCursor = 0
		a.clampListeningStatsCursor()
		a.keepListeningStatsCursorVisible()
	}
}
