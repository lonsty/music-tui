package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// wheelScrollLines is how many navigation steps one mouse-wheel notch moves.
const wheelScrollLines = 3

// handleMouse translates mouse wheel events into repeated navigation steps in
// the active scope; other mouse buttons and motion are ignored.
func (a *App) handleMouse(msg tea.MouseMsg) tea.Cmd {
	var delta int
	switch msg.Button {
	case tea.MouseButtonWheelDown:
		delta = wheelScrollLines
	case tea.MouseButtonWheelUp:
		delta = -wheelScrollLines
	default:
		return nil
	}
	if delta > 0 {
		return a.mouseScroll("j", delta)
	}
	return a.mouseScroll("k", -delta)
}

// mouseScroll dispatches the navigation key rune (j or k) steps times through
// the normal key pipeline so every scope keeps its own clamping and cursor
// rules.  A command returned by an intermediate step (e.g. a settings cycle)
// is returned alongside nil-safe batching.
func (a *App) mouseScroll(keyRune string, steps int) tea.Cmd {
	var cmds []tea.Cmd
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(keyRune)}
	for i := 0; i < steps; i++ {
		if cmd := a.handleKey(msg); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	if len(cmds) == 0 {
		return nil
	}
	if len(cmds) == 1 {
		return cmds[0]
	}
	return tea.Batch(cmds...)
}
