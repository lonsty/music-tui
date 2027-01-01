package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// renderListeningStatsOverlay renders the listening-statistics overlay (8 key):
// summary totals, per-day play buckets and the top 5 most-played tracks.
func (a *App) renderListeningStatsOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := dividerRow(innerW, overlay0)

	stats := a.lsStats
	profile := lipgloss.ColorProfile().Name()
	tc := profile == "TrueColor"
	fast := tc || profile == "Ascii"

	var titleRows []string
	if a.activeOvl == overlayListeningStatsSearch {
		titleRows = make([]string, 0, 3)
		a.syncSearchInputWidth(innerW)
		view := a.searchInput.View()
		if fast {
			var rb strings.Builder
			rb.Grow(innerW + 64)
			if tc {
				writeStyledOpen(&rb, yellow, "", true)
				rb.WriteString(iconSearch())
				rb.WriteByte(' ')
				rb.WriteString("\x1b[0m")
			} else {
				rb.WriteString(iconSearch())
				rb.WriteByte(' ')
			}
			rb.WriteString(view)
			row := rb.String()
			if strWidth(row) > innerW {
				row = clipToWidth(ansiStyled(iconSearch()+" ", yellow, "", true)+view, innerW)
			}
			titleRows = append(titleRows, row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			titleRows = append(titleRows, clipToWidth(prompt+view, innerW))
		}
		titleRows = append(titleRows, clipToWidth(a.renderFooterChips(scopeInputSearch), innerW), div)
	} else {
		var title string
		{
			var tb strings.Builder
			if writeOverlayTitleRow(&tb, iconWithSpace(iconHistory()), T("listening_title")) {
				title = tb.String()
			} else {
				title = ansiStyled(iconWithSpace(iconHistory())+T("listening_title"), mauve, "", true)
			}
		}
		if a.lsQuery != "" {
			title += a.searchFilterChip(a.lsQuery)
		}
		title += a.overlayFavoritesOnlyChip(a.lsFavoritesOnly)
		if a.lsDays > 0 {
			title += windowChip(a.lsDays)
		}
		titleRows = []string{title, div}
	}

	// Header rows (summary + day section) are built once per frame; the top
	// track rows are produced lazily by rowAt so selection styling only pays
	// for the visible window.
	var header []string
	if stats.TotalPlays > 0 {
		header = make([]string, 0, 7+len(stats.Days)+len(stats.Weekdays)+1)
		header = append(header,
			renderListeningStatsPair(T("listening_total_plays"), fmt.Sprintf("%d", stats.TotalPlays), "", innerW, fast, tc),
			renderListeningStatsPair(T("listening_total_time"), store.FormatListeningStatsDuration(stats.TotalDurationMs), "", innerW, fast, tc),
			renderListeningStatsPair(T("listening_busiest_day"), listeningBusiestDay(stats), "", innerW, fast, tc),
			renderListeningStatsPair(T("listening_current_streak"), listeningStreakLabel(stats.CurrentStreak), "", innerW, fast, tc),
			renderListeningStatsPair(T("listening_longest_streak"), listeningStreakLabel(stats.LongestStreak), "", innerW, fast, tc),
			renderListeningStatsSection(T("listening_by_day"), fast, tc),
		)
		for _, d := range stats.Days {
			header = append(header, renderListeningStatsPair(d.Date, fmt.Sprintf("%d", d.Plays),
				store.FormatListeningStatsDuration(d.DurationMs), innerW, fast, tc))
		}
		if wd := listeningStatsWeekdayEntries(stats); len(wd) > 0 {
			header = append(header, renderListeningStatsSection(T("listening_by_weekday"), fast, tc))
			for _, w := range wd {
				header = append(header, renderListeningStatsPair(listeningStatsWeekdayName(w.Weekday), fmt.Sprintf("%d", w.Plays),
					store.FormatListeningStatsDuration(w.DurationMs), innerW, fast, tc))
			}
		}
		if hrs := listeningStatsHourEntries(stats); len(hrs) > 0 {
			header = append(header, renderListeningStatsSection(T("listening_by_hour"), fast, tc))
			for _, h := range hrs {
				header = append(header, renderListeningStatsPair(listeningStatsHourEntryName(h.Hour), fmt.Sprintf("%d", h.Plays),
					store.FormatListeningStatsDuration(h.DurationMs), innerW, fast, tc))
			}
		}
		header = append(header, renderListeningStatsSection(T("listening_top_tracks"), fast, tc))
	}

	total := len(header) + len(stats.TopTracks) + a.listeningStatsArtistRows() + a.listeningStatsAlbumRows() + a.listeningStatsGenreRows()
	if stats.TotalPlays == 0 {
		total = 0
	}
	rowAt := func(i int) string {
		if stats.TotalPlays == 0 {
			if a.lsQuery != "" {
				emptyText := fmt.Sprintf(T("no_search_results"), a.lsQuery) + "\n" + T("search_clear_hint") +
					" " + a.renderChip(actionClearFilter)
				return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
			}
			if a.lsFavoritesOnly {
				emptyText := T("overlay_favorites_empty") + "\n" + T("search_clear_hint") + " " + a.renderChip(actionClearFilter)
				return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
			}
			return centerEmptyLines([]string{T("listening_empty")}, innerW, 1)
		}
		if i < len(header) {
			return header[i]
		}
		i -= len(header)
		if i < len(stats.TopTracks) {
			tr := stats.TopTracks[i]
			label := tr.Title
			if tr.Artist != "" {
				label += " · " + tr.Artist
			}
			playsLabel := listeningStatsPlaysLabel(tr.Plays)
			selected := i == a.lsCursor
			fg, bg := subtext0, ""
			if selected {
				fg, bg = text, surface0
			}
			favMark, favOK := a.favoriteMark(tr.ID)
			return renderListeningStatsTopRow(i+1, label, playsLabel, innerW, profile, fg, bg, selected, favMark, favOK)
		}
		i -= len(stats.TopTracks)
		if len(stats.TopArtists) > 0 {
			if i == 0 {
				return renderListeningStatsSection(T("listening_top_artists"), fast, tc)
			}
			i--
			if i < len(stats.TopArtists) {
				ar := stats.TopArtists[i]
				favMark, favOK := a.listeningStatsArtistFavorite(ar.Artist)
				selected := len(stats.TopTracks)+i == a.lsCursor
				fg, bg := subtext0, ""
				if selected {
					fg, bg = text, surface0
				}
				return renderListeningStatsTopRow(i+1, ar.Artist, listeningStatsPlaysLabel(ar.Plays), innerW, profile, fg, bg, selected, favMark, favOK)
			}
			i -= len(stats.TopArtists)
		}
		if len(stats.TopAlbums) > 0 {
			if i == 0 {
				return renderListeningStatsSection(T("listening_top_albums"), fast, tc)
			}
			i--
			if i < len(stats.TopAlbums) {
				ab := stats.TopAlbums[i]
				label := ab.Album
				if ab.Artist != "" {
					label += " · " + ab.Artist
				}
				favMark, favOK := a.listeningStatsAlbumFavorite(ab.Artist, ab.Album)
				selected := len(stats.TopTracks)+len(stats.TopArtists)+i == a.lsCursor
				fg, bg := subtext0, ""
				if selected {
					fg, bg = text, surface0
				}
				return renderListeningStatsTopRow(i+1, label, listeningStatsPlaysLabel(ab.Plays), innerW, profile, fg, bg, selected, favMark, favOK)
			}
			i -= len(stats.TopAlbums)
		}
		if len(stats.TopGenres) == 0 {
			return ""
		}
		if i == 0 {
			return renderListeningStatsSection(T("listening_top_genres"), fast, tc)
		}
		gi := i - 1
		if gi < 0 || gi >= len(stats.TopGenres) {
			return ""
		}
		ge := stats.TopGenres[gi]
		favMark, favOK := a.listeningStatsGenreFavorite(ge.Genre)
		selected := len(stats.TopTracks)+len(stats.TopArtists)+len(stats.TopAlbums)+gi == a.lsCursor
		fg, bg := subtext0, ""
		if selected {
			fg, bg = text, surface0
		}
		return renderListeningStatsTopRow(gi+1, ge.Genre, listeningStatsPlaysLabel(ge.Plays), innerW, profile, fg, bg, selected, favMark, favOK)
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayListeningStats)}
	return a.renderScrollableOverlayLazy(titleRows, total, rowAt, hintRows, innerW)
}

// listeningStatsFavoriteMark returns the 2-column favorite marker for a
// listening-statistics group row: filled heart when any loaded library track
// matching the group is in Favorites, two spaces otherwise. ok is false while
// the favorite set has not been loaded (the column is omitted).
func (a *App) listeningStatsFavoriteMark(match func(tr *library.Track) bool) (string, bool) {
	if !a.favoriteSetReady {
		return "", false
	}
	for i := range a.lsTracks {
		tr := &a.lsTracks[i]
		if _, ok := a.favoriteSet[tr.ID]; !ok {
			continue
		}
		if match(tr) {
			return iconHeartFilled() + " ", true
		}
	}
	return "  ", true
}

// listeningStatsArtistMatch reports whether tr belongs to artist's group
// using the same sanitized artist label as the store aggregate.
func listeningStatsArtistMatch(artist string) func(tr *library.Track) bool {
	return func(tr *library.Track) bool {
		return strings.EqualFold(store.ListeningStatsArtistLabel(tr), artist)
	}
}

// listeningStatsAlbumMatch reports whether tr belongs to the album group
// keyed by album name and artist, matching the store aggregate grouping.
func listeningStatsAlbumMatch(artist, album string) func(tr *library.Track) bool {
	want := strings.ToLower(album) + "\x00" + strings.ToLower(artist)
	return func(tr *library.Track) bool {
		trAlbum := store.ListeningStatsAlbumLabel(tr)
		if trAlbum == "" {
			return false
		}
		key := strings.ToLower(trAlbum) + "\x00" + strings.ToLower(store.ListeningStatsArtistLabel(tr))
		return key == want
	}
}

// listeningStatsGenreMatch reports whether tr belongs to genre's group using
// the same sanitized, case-insensitive genre label as the store aggregate.
func listeningStatsGenreMatch(genre string) func(tr *library.Track) bool {
	return func(tr *library.Track) bool {
		return strings.EqualFold(store.ListeningStatsGenreLabel(tr), genre)
	}
}

// listeningStatsGenreFavorite returns the favorite marker for a top-genres
// row using the same genre grouping label as the store aggregate.
func (a *App) listeningStatsGenreFavorite(genre string) (string, bool) {
	return a.listeningStatsFavoriteMark(listeningStatsGenreMatch(genre))
}

// listeningStatsArtistFavorite returns the favorite marker for a top-artists
// row using the same artist grouping label as the store aggregate.
func (a *App) listeningStatsArtistFavorite(artist string) (string, bool) {
	return a.listeningStatsFavoriteMark(listeningStatsArtistMatch(artist))
}

// listeningStatsAlbumFavorite returns the favorite marker for a top-albums
// row keyed by album name and artist, matching the store aggregate grouping.
func (a *App) listeningStatsAlbumFavorite(artist, album string) (string, bool) {
	return a.listeningStatsFavoriteMark(listeningStatsAlbumMatch(artist, album))
}

// windowChip renders the title chip shown while a day window is active, e.g.
// "  Last 7 days" or the singular "  Last 1 day".
func windowChip(days int) string {
	label := fmt.Sprintf(T("listening_window_chip"), days)
	if days == 1 {
		label = T("listening_window_chip_one")
	}
	return ansiStyled("  "+label, subtext0, "", true)
}

// listeningStatsWeekdayEntries returns the weekday buckets that have plays,
// in Monday-first order.
func listeningStatsWeekdayEntries(stats store.ListeningStats) []store.ListeningStatsWeekday {
	out := make([]store.ListeningStatsWeekday, 0, 7)
	for _, w := range stats.Weekdays {
		if w.Plays > 0 {
			out = append(out, w)
		}
	}
	return out
}

// listeningStatsHourEntries returns the hour buckets that have plays, in
// 00..23 order.
func listeningStatsHourEntries(stats store.ListeningStats) []store.ListeningStatsHour {
	out := make([]store.ListeningStatsHour, 0, 24)
	for _, h := range stats.Hours {
		if h.Plays > 0 {
			out = append(out, h)
		}
	}
	return out
}

// listeningStatsHourEntryName formats a store hour label ("09") as the
// display label "09:00".
func listeningStatsHourEntryName(label string) string {
	if label == "" {
		return "00:00"
	}
	return label + ":00"
}

// listeningStatsWeekdayName maps a store weekday label to its localized
// display name, falling back to the English label.
func listeningStatsWeekdayName(label string) string {
	switch label {
	case "Mon":
		return T("weekday_mon")
	case "Tue":
		return T("weekday_tue")
	case "Wed":
		return T("weekday_wed")
	case "Thu":
		return T("weekday_thu")
	case "Fri":
		return T("weekday_fri")
	case "Sat":
		return T("weekday_sat")
	case "Sun":
		return T("weekday_sun")
	}
	return label
}

// listeningStreakLabel formats a streak day count with localized singular
// and plural templates.
func listeningStreakLabel(n int) string {
	if n == 1 {
		return fmt.Sprintf(T("listening_streak_day"), n)
	}
	return fmt.Sprintf(T("listening_streak_days"), n)
}

// listeningStatsPlaysLabel formats "<N> plays" with the singular key for 1.
func listeningStatsPlaysLabel(plays int) string {
	if plays == 1 {
		return fmt.Sprintf(T("listening_plays_one"), plays)
	}
	return fmt.Sprintf(T("listening_plays"), plays)
}

// listeningBusiestDay returns the busiest UTC day label or "-".
func listeningBusiestDay(stats store.ListeningStats) string {
	if stats.BusiestDay == nil || *stats.BusiestDay == "" {
		return "-"
	}
	return *stats.BusiestDay
}

// renderListeningStatsSection renders a bold section heading row.
func renderListeningStatsSection(title string, fast, tc bool) string {
	text := "  " + title
	if tc {
		var b strings.Builder
		writeStyledOpen(&b, lavender, "", true)
		b.WriteString(text)
		b.WriteString("\x1b[0m")
		return b.String()
	}
	if fast {
		return text
	}
	return ansiStyled(text, lavender, "", true)
}

// renderListeningStatsPair renders a row of up to three columns inside
// innerW: "  <label>   <value>  <trailing>", with the value bottom-left
// aligned after the label and trailing flushed to the right edge.
func renderListeningStatsPair(label, value, trailing string, innerW int, fast, tc bool) string {
	valueW := strWidth(value)
	trailW := 0
	if trailing != "" {
		trailW = 2 + strWidth(trailing)
	}
	gap := innerW - (2 + strWidth(label)) - valueW - trailW - 2
	if gap < 0 {
		gap = 0
	}
	var b strings.Builder
	b.Grow(innerW + 64)
	if tc {
		writeStyledOpen(&b, text, "", false)
	}
	b.WriteString("  ")
	b.WriteString(label)
	writeSpaces(&b, gap+2)
	if tc {
		writeSpaces(&b, valueW)
		b.WriteString("\x1b[0m")
		writeStyledOpen(&b, text, "", true)
		b.WriteString(value)
		b.WriteString("\x1b[0m")
		if trailing != "" {
			b.WriteString("  ")
			writeSpaces(&b, trailW-2-strWidth(trailing))
			writeStyledOpen(&b, subtext0, "", false)
			b.WriteString(trailing)
			b.WriteString("\x1b[0m")
		}
		return b.String()
	}
	if fast {
		b.WriteString(value)
		if trailing != "" {
			b.WriteString("  ")
			b.WriteString(trailing)
		}
		return b.String()
	}
	b.WriteString(ansiStyled(label, text, "", false))
	writeSpaces(&b, gap)
	b.WriteString(ansiStyled(value, text, "", true))
	if trailing != "" {
		b.WriteString("  ")
		b.WriteString(ansiStyled(trailing, subtext0, "", false))
	}
	return b.String()
}

// renderListeningStatsTopRow renders one numbered top-track row with a
// right-aligned play count, matching the highlight style of other overlays.
func renderListeningStatsTopRow(num int, label, playsLabel string, innerW int, profile, fg, bg string, selected bool, favMark string, favOK bool) string {
	numW := digitsWidth(num)
	if numW < 2 {
		numW = 2
	}
	labelW := strWidth(label)
	playsW := strWidth(playsLabel)
	favW := 0
	if favOK {
		favW = 2
	}
	rowW := favW + numW + 2 + labelW + 2 + playsW
	var row strings.Builder
	row.Grow(innerW + 64)
	if profile == "TrueColor" {
		writeStyledOpen(&row, fg, bg, selected)
	}
	if favOK {
		row.WriteString(favMark)
	}
	row.WriteByte(' ')
	if numW > 2 {
		writeSpaces(&row, numW-2)
	}
	writeQueueNum(&row, num)
	row.WriteString("  ")
	row.WriteString(label)
	if pad := innerW - (rowW + 1); pad > 0 {
		writeSpaces(&row, pad)
	} else {
		row.WriteString("  ")
	}
	row.WriteString(playsLabel)
	switch profile {
	case "TrueColor":
		row.WriteString("\x1b[0m")
		return row.String()
	case "Ascii":
		return clipOverlayRow(row.String(), innerW, lipgloss.NewStyle().MaxWidth(innerW))
	}
	return ansiStyled(row.String(), fg, bg, selected)
}
