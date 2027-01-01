package tui

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func TestRecentPlaysSettingCyclesPersistsRestores(t *testing.T) {
	setRecentPlaysLimit(store.DefaultPlayHistoryRecent)
	t.Cleanup(func() { setRecentPlaysLimit(store.DefaultPlayHistoryRecent) })
	if got := ActiveRecentPlaysLimit(); got != 5 {
		t.Fatalf("default limit = %d, want 5", got)
	}
	a := testApp()
	a.settingsActive = settingsFieldRecentPlays
	for _, want := range []int{10, 15, 20, 5} {
		a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
		if got := ActiveRecentPlaysLimit(); got != want {
			t.Fatalf("cycle -> %d, want %d", got, want)
		}
	}
	if got := fmt.Sprintf(T("recent_plays_status"), "5"); a.statusMsg != got {
		t.Fatalf("status = %q, want %q", a.statusMsg, got)
	}
	if got := recentPlaysLimitKey(15); got != "15" {
		t.Fatalf("key = %q", got)
	}
	if got := parseRecentPlaysLimit("99"); got != store.MaxRecentPlaysLimit {
		t.Fatalf("clamp high = %d, want %d", got, store.MaxRecentPlaysLimit)
	}
	if got := parseRecentPlaysLimit("bad"); got != store.DefaultPlayHistoryRecent {
		t.Fatalf("invalid = %d, want default", got)
	}
	setRecentPlaysLimit(store.DefaultPlayHistoryRecent)
	applyGlobalPrefsMap(map[string]string{store.KeyRecentPlaysLimit: "15"})
	if got := ActiveRecentPlaysLimit(); got != 15 {
		t.Fatalf("restored limit = %d, want 15", got)
	}
}
