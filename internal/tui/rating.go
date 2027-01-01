package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

// ratingStars renders a 0..5 star rating as filled and outline stars
// ("★★★☆☆" for 3), using the plain Unicode glyphs so the value is readable
// in every icon set.
func ratingStars(r int) string {
	r = library.NormalizeRating(r)
	var out []rune
	for i := 0; i < library.MaxRating; i++ {
		if i < r {
			out = append(out, '★')
		} else {
			out = append(out, '☆')
		}
	}
	return string(out)
}

// rateTarget returns the track the library.rate action applies to: the same
// targets as library.like (overlays, grouped views, track lists), plus the
// track described by the track-info overlay.
func (a *App) rateTarget() *library.Track {
	if a.activeOvl == overlayInfo {
		return a.infoTarget()
	}
	if a.activeOvl == overlayNone && a.currentView == viewFullscreen {
		return a.currentTrack
	}
	return a.likeTarget()
}

// currentTrackRating returns the normalized 0..5 rating of the playing track
// (0 when nothing is playing).
func (a *App) currentTrackRating() int {
	if a.currentTrack == nil {
		return 0
	}
	return library.NormalizeRating(a.currentTrack.Rating)
}

// cmdSetRating persists rating for trackID off the UI goroutine and reports
// the new value back through ratingChangedMsg.
func (a *App) cmdSetRating(trackID string, rating int) tea.Cmd {
	rating = library.NormalizeRating(rating)
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return noopMsg{}
		}
		if _, err := a.st.SetTrackRating(trackID, rating); err != nil {
			return noopMsg{}
		}
		return ratingChangedMsg{trackID: trackID, rating: rating}
	}
}

// applyRatingChanged updates the in-memory library row after a successful
// rating write, shows the localized star status and re-sorts the local
// library when the rating sort is active, keeping the cursor on the rated
// track.
func (a *App) applyRatingChanged(id string, rating int) {
	rating = library.NormalizeRating(rating)
	found := false
	for i := range a.tracks {
		if a.tracks[i].ID == id {
			a.tracks[i].Rating = rating
			found = true
		}
	}
	if a.currentTrack != nil && a.currentTrack.ID == id {
		a.currentTrack.Rating = rating
	}
	if found && a.sortOrder == library.SortRating {
		prevID := id
		a.sortLocalTracks(a.tracks)
		a.rebuildTrackPos()
		a.groupsDirty = true
		a.applyFilter()
		a.rebuildShuffleIDs()
		if pos := a.filteredPos(prevID); pos >= 0 {
			a.cursorPos = pos
		}
		if a.cursorPos >= a.filteredLen() {
			a.cursorPos = a.filteredLen() - 1
		}
		if a.cursorPos < 0 {
			a.cursorPos = 0
		}
		a.syncRowMarquee()
		if a.view != libraryViewTracks {
			a.clampGroupCursor()
		}
	}
	a.statusMsg = fmt.Sprintf(T("rating_status"), ratingStars(rating))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// handleRateAction advances the rating of the current rate target by one
// step (0→1→…→5→0) and persists it.
func (a *App) handleRateAction() tea.Cmd {
	target := a.rateTarget()
	if target == nil {
		return nil
	}
	// Overlay and playlist rows hold copies of the library track; read the
	// freshest rating from the library so repeated presses keep cycling.
	cur := target.Rating
	if lt := a.trackByID(target.ID); lt != nil {
		cur = lt.Rating
	}
	next := cur + 1
	if next > library.MaxRating {
		next = 0
	}
	return a.cmdSetRating(target.ID, next)
}
