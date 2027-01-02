package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

// localTrackListCtx returns the TrackListContext for the Local tab.
// It wires up Local-specific data accessors and callbacks so that
// renderSharedTrackList / handleSharedTrackListKey produce behaviour
// identical to the original renderTrackList / handleNormalKey.
func (a *App) localTrackListCtx() TrackListContext {
	if a.localCtxReady {
		return a.cachedLocalCtx
	}
	a.localCtxReady = true
	a.cachedLocalCtx = TrackListContext{
		// ── Data ─────────────────────────────────────────────────────────
		Count: a.filteredLen,
		TrackAt: func(pos int) library.Track {
			if pos < 0 || pos >= len(a.filteredIdxs) {
				return library.Track{}
			}
			return a.tracks[a.filteredIdxs[pos]]
		},
		CursorPos: &a.cursorPos,
		HitKind:   hitLocalTracks,
		PlayingPos: func(id string) int {
			return a.filteredPos(id)
		},
		PageSize: a.trackPageSize,

		// ── Rendering ────────────────────────────────────────────────────
		HeaderTitle: func() string {
			if a.drilldown == nil {
				return a.staticLibraryHeaderTitle(a.searchPromptWidth())
			}
			label := T("library_title")
			if a.drilldown != nil {
				if name := a.groupRefTitle(a.drilldown); name != "" {
					label += " · " + name
				}
				label += " · ← " + T("hint_back")
			}
			return ansiStyled(iconWithSpace(iconLibrary())+label, lavender, "", true)
		},
		HeaderRight:         func() string { return "" },
		TotalDuration:       a.localTotalDuration,
		UseMarquee:          true,
		ShowSearchBar:       true,
		ShowFavoritesChip:   true,
		ShowAddedWindowChip: true,
		SortChip:            a.localSortChip,
		SortAction:          actionCycleSort,

		// ── Key callbacks ─────────────────────────────────────────────────
		OnEnter: func(a *App, pos int) tea.Cmd {
			return a.cmdPlayTrack(pos)
		},
		OnExtraKeys: func(a *App, action ActionID, msg tea.KeyMsg) (bool, tea.Cmd) {
			if action == actionAddToPlaylist {
				// Add cursor track to a playlist.
				if ct := a.cursorTrack(); ct != nil {
					return true, a.openAddToPlaylistOverlay([]string{ct.ID})
				}
				return true, nil
			}
			if action == actionPruneMissing {
				return true, a.cmdPruneMissingFiles()
			}
			if action == actionExportM3U {
				// Export the currently displayed (filtered, sorted) library tracks.
				tracks := make([]library.Track, 0, a.filteredLen())
				for pos := 0; pos < a.filteredLen(); pos++ {
					tracks = append(tracks, a.filteredTrack(pos))
				}
				return true, a.cmdExportTracks(T("library_title"), tracks)
			}
			return false, nil
		},
		OnEsc: func(a *App) {
			a.activeOvl = overlayNone
		},
		LikeTarget: func(a *App) *library.Track {
			return a.cursorTrack()
		},

		EmptyHints: []ActionID{actionReload, actionSettingsOpen},
	}
	return a.cachedLocalCtx
}

// staticLibraryHeaderTitle returns the styled Local-tab header for the
// undrilled library view.  The string only depends on the active language,
// icon set, colour profile and search prompt width, so it is cached on the
// App between frames; any of those changing invalidates the cache.
func (a *App) staticLibraryHeaderTitle(promptW int) string {
	key := libraryHeaderCacheKey{
		lang:    ActiveLang(),
		icons:   ActiveIconSet(),
		profile: profileID(),
		promptW: promptW,
	}
	if a.libraryHeaderCache.key == key && a.libraryHeaderCache.title != "" {
		return a.libraryHeaderCache.title
	}
	title := ansiStyled(iconWithSpace(iconLibrary())+T("library_title"), lavender, "", true)
	a.libraryHeaderCache = libraryHeaderCache{key: key, title: title}
	return title
}

// libraryHeaderCacheKey captures every input of staticLibraryHeaderTitle.
type libraryHeaderCacheKey struct {
	lang    Lang
	icons   iconSet
	profile int
	promptW int
}

// libraryHeaderCache stores the last rendered static library header title.
type libraryHeaderCache struct {
	key   libraryHeaderCacheKey
	title string
}

// searchPromptWidth returns the display width of the styled search prompt
// prefix (icon + space) for the active icon set. Widths are measured from
// the styled string (SGR escapes have zero width), so the cached value is
// valid across colour profiles until the icon set changes.
func (a *App) searchPromptWidth() int {
	if icons := ActiveIconSet(); a.savedSearchPromptW > 0 && a.savedSearchPromptIcons == icons {
		return a.savedSearchPromptW
	}
	w := strWidth(ansiStyled(iconSearch()+" ", yellow, "", true))
	a.savedSearchPromptW = w
	a.savedSearchPromptIcons = ActiveIconSet()
	return w
}
