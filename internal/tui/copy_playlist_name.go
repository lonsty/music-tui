package tui

import (
	"fmt"
	"io"
	"time"
)

// copyPlaylistName writes the selected playlist's display name to the
// clipboard as an OSC 52 sequence and reports the outcome in the status bar.
func (a *App) copyPlaylistName() {
	pl := a.currentPlaylist()
	name := a.playlistDisplayName(pl)
	if pl.ID == "" || name == "" {
		a.statusMsg = T("no_track_to_copy")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	if _, err := io.WriteString(a.clipboardWriter(), osc52Sequence(name)); err != nil {
		a.statusMsg = T("copy_path_error")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	a.statusMsg = fmt.Sprintf(T("copied_playlist_name"), name)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}
