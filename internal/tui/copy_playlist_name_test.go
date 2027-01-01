package tui

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistListCopyNameCopiesOSC52(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp()
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{{ID: "p1", Name: "Jazz"}, {ID: store.FavoritesPlaylistID, Name: ""}}
	a.listCursor = 0
	var clip bytes.Buffer
	a.clipboardOut = &clip
	if got, ok := registry.Resolve(a.activeScopes(), tea.KeyMsg{Type: tea.KeyCtrlY}, a); !ok || got != actionCopyPlaylistName {
		t.Fatalf("ctrl+y resolved to %q, want playlist.copy_name", got)
	}
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyCtrlY})
	if !strings.Contains(clip.String(), "\x1b]52;") {
		t.Fatalf("clipboard out = %q, want OSC 52 sequence", clip.String())
	}
	wantStatus := fmt.Sprintf(T("copied_playlist_name"), "Jazz")
	if a.statusMsg != wantStatus {
		t.Fatalf("status = %q, want %q", a.statusMsg, wantStatus)
	}
	// Built-in favorites copies its display name.
	clip.Reset()
	a.listCursor = 1
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyCtrlY})
	if a.statusMsg != fmt.Sprintf(T("copied_playlist_name"), T("playlist_favorites_name")) {
		t.Fatalf("favorites status = %q", a.statusMsg)
	}
}
