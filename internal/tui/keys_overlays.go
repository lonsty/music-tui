package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// helpInfoHintRows is the number of hint rows rendered by the help and info
// overlays: blank spacer, footer chips, and the close-key hint line.
const helpInfoHintRows = 3

// ── Help / info overlays ──────────────────────────────────────────────────────

func (a *App) handleHelpKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayHelp, scopeGlobal}, msg, a.handleOverlayScrollAction)
}

// enterHelpSearch switches the open help overlay into its search input state,
// seeding the shared input with the active help query.
func (a *App) enterHelpSearch() {
	a.activeOvl = overlayHelpSearch
	a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
	a.searchInput.SetValue(a.helpQuery)
	a.searchInput.Focus()
	a.searchInput.CursorEnd()
}

// handleHelpSearchAction routes actions resolved in the help overlay's search
// input: Enter closes the input keeping the filter, Esc cancels and clears
// the filter and restores the plain help overlay, and all other keys go to
// the shared text input.
func (a *App) handleHelpSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		a.activeOvl = overlayHelp
		a.helpQuery = strings.TrimSpace(a.searchInput.Value())
		a.searchInput.Blur()
		a.ovlScrollRow = 0
		return nil
	case actionSearchCancel:
		a.activeOvl = overlayHelp
		a.helpQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.ovlScrollRow = 0
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

// enterSettingsSearch switches the open settings overlay into its search
// input state, seeding the shared input with the active settings query.
func (a *App) enterSettingsSearch() {
	a.activeOvl = overlaySettingsSearch
	a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
	a.searchInput.SetValue(a.settingsQuery)
	a.searchInput.Focus()
	a.searchInput.CursorEnd()
}

// handleSettingsSearchAction routes actions resolved in the settings search
// input: Enter keeps the filter and returns to browse mode, Esc cancels and
// clears the filter, and all other keys go to the shared text input.
func (a *App) handleSettingsSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		a.activeOvl = overlaySettings
		a.settingsQuery = strings.TrimSpace(a.searchInput.Value())
		a.searchInput.Blur()
		a.settingsSyncActiveToFilter()
		return nil
	case actionSearchCancel:
		a.activeOvl = overlaySettings
		a.settingsQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.settingsSyncActiveToFilter()
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

func (a *App) handleInfoKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayInfo, scopeGlobal}, msg, a.handleOverlayScrollAction)
}

// handleOverlayScrollAction handles scrollable overlays (help, track info).
func (a *App) handleOverlayScrollAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionCancel:
		a.closeOverlay()
	case actionNavDown, actionSettingsScrollDown:
		a.scrollOverlay(1)
	case actionNavUp, actionSettingsScrollUp:
		a.scrollOverlay(-1)
	case actionNavPageDown:
		a.scrollOverlay(a.overlayBodyAvailFor(helpInfoHintRows))
	case actionNavPageUp:
		a.scrollOverlay(a.overlayBodyAvailFor(helpInfoHintRows) * -1)
	}
	return nil
}
