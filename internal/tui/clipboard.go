package tui

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

// osc52Sequence encodes text for the terminal clipboard using the OSC 52
// escape sequence: ESC ] 52 ; c ; <base64(text)> BEL.  Terminals supporting
// OSC 52 copy the decoded text to the system clipboard without any external
// helper, including over SSH and inside containers.
func osc52Sequence(text string) string {
	return "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x07"
}

// clipboardWriter returns the writer OSC 52 sequences go to: a.clipboardOut
// when set (tests inject a buffer), otherwise os.Stdout.
func (a *App) clipboardWriter() io.Writer {
	if a.clipboardOut != nil {
		return a.clipboardOut
	}
	return os.Stdout
}

// copyPathTarget resolves the track whose path the copy-path action copies:
// overlay cursors first, then the first track of the selected group in a
// grouped view, then the track-list context's selected track, falling back to
// the playing track.
func (a *App) copyPathTarget() *library.Track {
	switch a.activeOvl {
	case overlayQueue:
		return a.queueCursorTrack()
	case overlayRecent:
		return a.recentCursorTrack()
	case overlayTopPlayed:
		return a.topPlayedCursorTrack()
	case overlayListeningStats, overlayListeningStatsSearch:
		return a.listeningStatsCursorTrack()
	case overlayDuplicates, overlayDuplicatesSearch:
		return a.duplicatesCursorTrack()
	case overlayInfo:
		return a.infoTarget()
	}
	if a.currentView == viewFullscreen {
		return a.currentTrack
	}
	if a.activeTab == tabLocal && a.view != libraryViewTracks && a.currentView == viewNormal {
		groups := a.activeGroups()
		if a.groupCursor >= 0 && a.groupCursor < len(groups) {
			ids := groups[a.groupCursor].IDs
			if len(ids) > 0 {
				return a.trackByID(ids[0])
			}
		}
		return nil
	}
	ctx := a.activeTrackListCtx()
	if ctx.LikeTarget != nil {
		if t := ctx.LikeTarget(a); t != nil {
			return t
		}
	}
	return a.currentTrack
}

// copyPath writes the path of the current target track to the clipboard as an
// OSC 52 sequence and reports the outcome in the status bar.
func (a *App) copyPath() tea.Cmd {
	target := a.copyPathTarget()
	if target == nil || strings.TrimSpace(target.Path) == "" {
		a.statusMsg = T("no_track_to_copy")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	if _, err := io.WriteString(a.clipboardWriter(), osc52Sequence(target.Path)); err != nil {
		a.statusMsg = T("copy_path_error")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.statusMsg = fmt.Sprintf(T("copied_path"), target.Path)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return nil
}
