package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

func TestBuildFullPlayerContentMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	tracks := []library.Track{{ID: "t1", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "FLAC", Duration: 5 * time.Minute}}
	profiles := []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI}
	widths := []int{6, 9, 12, 20, 31, 40, 60}
	heights := []int{14, 20, 30}
	states := []struct {
		name string
		prep func(a *App)
	}{
		{"none", func(a *App) {}},
		{"long", func(a *App) {
			a.mqTitle.SetText("A very long song title that overflows the panel")
			a.mqArtist.SetText("Some long artist name")
		}},
		{"favorite", func(a *App) { a.isFavorite = true }},
		{"rated", func(a *App) { a.tracks[0].Rating = 4 }},
		{"muted", func(a *App) { a.volume = 0 }},
	}
	for _, prof := range profiles {
		lipgloss.SetColorProfile(prof)
		for _, st := range states {
			for _, w := range widths {
				for _, h := range heights {
					newApp := func() *App {
						a := &App{
							W: w + 2, H: h + 2,
							searchInput:   textinput.New(),
							progressBar:   progress.New(progress.WithoutPercentage()),
							mqTitle:       NewMarquee("Song", marqueeSep),
							mqMeta:        NewMarquee("Artist · Album", marqueeSep),
							mqArtist:      NewMarquee("Artist", marqueeSep),
							mqAlbum:       NewMarquee("Album", marqueeSep),
							mqRow:         NewMarquee("", marqueeSep),
							PlaybackState: PlaybackState{volume: 0.8},
							LibraryState:  LibraryState{tracks: tracks},
							LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
						}
						a.framePlayback = playbackFrame{
							position: time.Duration(w) * time.Second,
							duration: 4 * time.Minute,
							state:    audio.StatePlaying,
						}
						a.currentTrack = &a.tracks[0]
						st.prep(a)
						a.syncMarquees()
						return a
					}
					got := newApp().buildFullPlayerContent(w, h)
					want := newApp().buildFullPlayerContentLegacy(w, h)
					if got != want {
						t.Fatalf("%s state=%s w=%d h=%d mismatch:\n got %q\nwant %q",
							prof.Name(), st.name, w, h, got, want)
					}
				}
			}
		}
	}
}
