package tui

import (
	"fmt"
	"time"

	"slices"
	"strings"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Search / filter ──────────────────────────────────────────────────────────

// applyFilter rebuilds a.filtered from a.tracks using the current search query
// and the active format preference.
//
// Search prefix syntax:
//
//	s:KEY  — search artist (singer)
//	a:KEY  — search album
//	t:KEY  — search title
//	f:KEY  — filter by audio format (e.g. f:flac, f:mp3)
//	KEY    — search all text fields
//
// After text filtering, applyFormatPreference is applied to deduplicate or
// hide tracks based on the active formatPreference setting.
func (a *App) applyFilter() {
	raw := strings.TrimSpace(a.localSearchQuery())

	var idxs []int
	a.ensurePlayCountsForQuery(raw)
	if raw == "" && a.formatPref == formatPrefAll && a.drilldown == nil {
		// Unfiltered view: reuse the cached identity table instead of copying
		// every track or remapping through a temporary ID map.
		idxs = a.identityIndices()
	} else if a.drilldown != nil {
		idxs = selectDrilldownIndicesWithStats(a.tracks, a.drilldown.ids, raw, a.formatPref, a.playCounts)
	} else {
		idxs = selectTrackIndicesWithStats(a.tracks, raw, a.formatPref, a.playCounts)
	}
	if a.addedWindowDays > 0 {
		idxs = a.addedWindowIndices(idxs)
	}
	if a.favoritesOnly {
		idxs = a.favoritesOnlyIndices(idxs)
	}
	a.filteredIdxs = idxs
	a.rebuildFilteredPos()
	a.recalcLocalTotalDur()

	// Groups depend only on tracks, the format preference and the
	// favorites-only filter, not on the search query.  Mark them dirty
	// instead of rebuilding on every keystroke.
	if !a.groupsBuilt || a.groupsPref != a.formatPref || a.groupsFavOnly != a.favoritesOnly || a.groupsAdded != a.addedWindowDays {
		a.groupsDirty = true
	}
	a.groupsPref = a.formatPref
	a.groupsFavOnly = a.favoritesOnly
	a.groupsAdded = a.addedWindowDays

	// Invalidate shuffle so it is rebuilt from the new filtered list on next use.
	a.shuffleIDs = nil

	// Reset cursor to the first result only when the query actually changes.
	// This allows ↑/↓ navigation within results without the cursor snapping
	// back to row 0 on every applyFilter call (e.g. format-pref toggles).
	queryChanged := raw != a.lastQuery
	a.lastQuery = raw

	if queryChanged && strings.TrimSpace(raw) != "" {
		// New non-empty search: jump to first result.
		a.cursorPos = 0
	} else if len(a.filteredIdxs) == 0 {
		a.cursorPos = 0
	} else if a.cursorPos >= len(a.filteredIdxs) {
		a.cursorPos = len(a.filteredIdxs) - 1
	}
}

// favoritesOnlyIndices keeps only the positions in idxs whose track is in the
// Favorites set.  A not-yet-loaded set keeps nothing.
func (a *App) favoritesOnlyIndices(idxs []int) []int {
	if !a.favoritesOnly {
		return idxs
	}
	out := make([]int, 0, len(idxs))
	for _, i := range idxs {
		if i < 0 || i >= len(a.tracks) {
			continue
		}
		if _, ok := a.favoriteSet[a.tracks[i].ID]; ok {
			out = append(out, i)
		}
	}
	return out
}

// trackAddedWithinWindow reports whether t was added inside the last days
// UTC days (today counts as day 1, matching store.FilterPlayLogDays).  A zero
// AddedAt never falls inside an active window.
func trackAddedWithinWindow(t library.Track, now time.Time, days int) bool {
	if days <= 0 {
		return true
	}
	if t.AddedAt.IsZero() {
		return false
	}
	u := now.UTC()
	since := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	return !t.AddedAt.UTC().Before(since)
}

// addedWindowReturns returns the current time for the added-window filter;
// tests override it.
var addedWindowNow = time.Now

// addedWindowIndices keeps only positions in idxs whose track falls inside
// the active added window.
func (a *App) addedWindowIndices(idxs []int) []int {
	if a.addedWindowDays <= 0 {
		return idxs
	}
	now := addedWindowNow()
	out := make([]int, 0, len(idxs))
	for _, i := range idxs {
		if i < 0 || i >= len(a.tracks) {
			continue
		}
		if trackAddedWithinWindow(a.tracks[i], now, a.addedWindowDays) {
			out = append(out, i)
		}
	}
	return out
}

// cycleAddedWindow advances the Local library recently-added window through
// windowPresets (all time → 1 → 7 → 30 → 90 → 365 days → all time), rebuilds
// groups and the filtered list, and reports the window in the status bar.
func (a *App) cycleAddedWindow() {
	a.addedWindowDays = cycleWindowPreset(a.addedWindowDays)
	a.saveSetting(store.KeyLocalAddedWindowDays, windowDaysValue(a.addedWindowDays))
	prevID := ""
	if t := a.cursorTrack(); t != nil {
		prevID = t.ID
	}
	a.groupsDirty = true
	a.applyFilter()
	if prevID != "" {
		if pos := a.filteredPos(prevID); pos >= 0 {
			a.cursorPos = pos
		}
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
	if a.addedWindowDays <= 0 {
		a.statusMsg = T("added_window_off")
	} else {
		a.statusMsg = fmt.Sprintf(T("added_window_status"), addedWindowLabel(a.addedWindowDays))
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// addedWindowLabel returns the localized label for a window day count.
func addedWindowLabel(days int) string {
	if days <= 0 {
		return T("added_window_all")
	}
	if days == 1 {
		return T("added_window_one")
	}
	return fmt.Sprintf(T("added_window_days"), days)
}

// addedWindowChip renders the header chip shown while the added window is
// active, e.g. "  Added: last 7 days".
func (a *App) addedWindowChip() string {
	if a.addedWindowDays <= 0 {
		return ""
	}
	return ansiStyled("  "+fmt.Sprintf(T("added_window_chip"), addedWindowLabel(a.addedWindowDays)), subtext0, "", true)
}

// clearAddedWindow resets the Local library added window to all time.
func (a *App) clearAddedWindow() {
	if a.addedWindowDays <= 0 {
		return
	}
	a.addedWindowDays = 0
	a.saveSetting(store.KeyLocalAddedWindowDays, windowDaysValue(0))
	a.groupsDirty = true
	a.applyFilter()
	a.syncRowMarquee()
	a.statusMsg = T("added_window_off")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// filterFavoriteTracks returns a copy of tracks keeping only Favorites members.
func (a *App) filterFavoriteTracks(tracks []library.Track) []library.Track {
	out := make([]library.Track, 0, len(tracks))
	for i := range tracks {
		if _, ok := a.favoriteSet[tracks[i].ID]; ok {
			out = append(out, tracks[i])
		}
	}
	return out
}

// setFavoritesOnly switches the Local library favorites-only filter, optionally
// persisting the new state, and recomputes the filtered list and groups.
func (a *App) setFavoritesOnly(on, persist bool) {
	if a.favoritesOnly == on {
		return
	}
	a.favoritesOnly = on
	if persist && a.st != nil {
		v := store.ValFavoritesOnlyNo
		if on {
			v = store.ValFavoritesOnlyYes
		}
		a.saveSetting(store.KeyFavoritesOnly, v)
	}
	a.groupsDirty = true
	if !on && a.drilldown != nil {
		// The drilldown was entered through favorites-filtered groups; widen
		// its ID set back to the full (format-preferred) group so turning the
		// filter off restores every track of the album/artist.
		kind := a.drilldown.kind
		preferred := applyFormatPreference(a.tracks, a.formatPref)
		for _, g := range buildTrackGroups(preferred, kind) {
			if g.Key == a.drilldown.key {
				ids := make(map[string]bool, len(g.IDs))
				for _, id := range g.IDs {
					ids[id] = true
				}
				a.drilldown.ids = ids
				break
			}
		}
	}
	a.applyFilter()
	a.syncRowMarquee()
}

// toggleFavoritesOnly flips the favorites-only filter and reports the state in
// the status bar.
func (a *App) toggleFavoritesOnly() {
	on := !a.favoritesOnly
	a.setFavoritesOnly(on, true)
	if on {
		a.statusMsg = T("favorites_only_on")
	} else {
		a.statusMsg = T("favorites_only_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// recalcLocalTotalDur recomputes the cached total duration of the local
// filtered view in one pass over the filtered indices.
func (a *App) recalcLocalTotalDur() {
	var d time.Duration
	for _, idx := range a.filteredIdxs {
		if idx >= 0 && idx < len(a.tracks) {
			d += a.tracks[idx].Duration
		}
	}
	a.filteredTotalDur = d
	a.filteredTotalDurDirty = false
}

// localTotalDuration returns the cached total duration of the local filtered
// view, recomputing lazily when the cache was invalidated.
func (a *App) localTotalDuration() time.Duration {
	if a.filteredTotalDurDirty {
		a.recalcLocalTotalDur()
	}
	return a.filteredTotalDur
}

// dedupTextPart returns SanitizeDisplayText(s) without the byte scan for the
// common already-clean printable ASCII value (the same fast path
// SanitizeDisplayText itself takes).
func dedupTextPart(s string) string {
	for i := 0; i < len(s); i++ {
		if b := s[i]; b < 0x20 || b == 0x7f || b >= 0x80 {
			return library.SanitizeDisplayText(s)
		}
	}
	if len(s) == 0 || (s[0] != ' ' && s[len(s)-1] != ' ') {
		return s
	}
	return strings.Trim(s, " ")
}

// formatDedupKey is the identity used by lossless-first deduplication:
// lowercase (artist · album · title).
func formatDedupKey(t *library.Track) string {
	artist := "Unknown Artist"
	if t.Artist != "" {
		artist = dedupTextPart(t.Artist)
	}
	album := t.Album
	var title string
	if t.Title != "" {
		title = dedupTextPart(t.Title)
	} else {
		title = t.DisplayTitle()
	}
	n := len(artist) + len(album) + len(title) + 2
	var kbuf [256]byte
	if n <= len(kbuf) {
		buf := appendLowerASCII(kbuf[:0], artist)
		buf = append(buf, 0)
		buf = appendLowerASCII(buf, album)
		buf = append(buf, 0)
		buf = appendLowerASCII(buf, title)
		return string(buf)
	}
	buf := make([]byte, 0, n)
	buf = appendLowerASCII(buf, artist)
	buf = append(buf, 0)
	buf = appendLowerASCII(buf, album)
	buf = append(buf, 0)
	buf = appendLowerASCII(buf, title)
	return string(buf)
}

// appendLowerASCII appends the lower-cased form of s to dst without
// allocating when s contains only ASCII bytes (the common case for metadata).
// Strings with non-ASCII bytes fall back to strings.ToLower so Unicode case
// folding matches the original behaviour.
func appendLowerASCII(dst []byte, s string) []byte {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return append(dst, strings.ToLower(s)...)
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}

// applyFormatPreferenceIndices is the position-based counterpart of
// applyFormatPreference.  It preserves input order and never copies tracks.
func applyFormatPreferenceIndices(tracks []library.Track, idxs []int, pref formatPreference) []int {
	switch pref {
	case formatPrefAll:
		return idxs

	case formatPrefLosslessFirst:
		return losslessFirstIndices(tracks, idxs)

	case formatPrefLosslessOnly:
		const losslessThreshold = 30
		out := make([]int, 0, len(idxs))
		for _, i := range idxs {
			if trackFormatQuality(&tracks[i]) >= losslessThreshold {
				out = append(out, i)
			}
		}
		return out

	case formatPrefMP3Only:
		out := make([]int, 0, len(idxs))
		for _, i := range idxs {
			if strings.EqualFold(tracks[i].Format(), "MP3") {
				out = append(out, i)
			}
		}
		return out

	default:
		return idxs
	}
}

// losslessFirstIndices keeps the highest-quality copy of each
// (artist, album, title) group in input order.  It uses an open-addressed
// table keyed by a folded hash and compares full dedup keys only on hash
// matches, so unique tracks do not allocate a key string each.
// isUpperASCII reports whether s contains no lower-case ASCII letters.
func isUpperASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'a' && c <= 'z' {
			return false
		}
	}
	return true
}

// trackFormatQuality is library.QualityOf(t.Format()) without the
// strings.ToUpper allocation: tracks loaded from the database carry an
// already upper-case FileFormat, so the table lookup can be done directly and
// only legacy rows without a stored format fall back to Format() + ToUpper.
func trackFormatQuality(t *library.Track) int {
	if f := t.FileFormat; f != "" {
		// Database rows store an upper-case format; compare the known keys
		// directly without the ToUpper scan and map lookup.
		switch f {
		case "FLAC":
			return 40
		case "WAV", "WAVE":
			return 30
		case "OGG", "OGA":
			return 20
		case "MP3":
			return 10
		}
		if isUpperASCII(f) {
			return 0
		}
	}
	return library.QualityOf(t.Format())
}

func losslessFirstIndices(tracks []library.Track, idxs []int) []int {
	n := len(idxs)
	if n == 0 {
		return []int{}
	}
	size := 8
	for size < n*2 {
		size <<= 1
	}
	table := make([]dedupSlot, size)
	mask := uint64(size - 1)
	slots := make([]int, 0, n)
	for ord, i := range idxs {
		t := &tracks[i]
		h := dedupHash(t)
		if h == 0 {
			h = 1
		}
		q := int16(trackFormatQuality(t))
		idx := h & mask
		for {
			sl := &table[idx]
			if sl.hash == 0 {
				*sl = dedupSlot{hash: h, order: int32(ord), quality: q}
				slots = append(slots, int(idx))
				break
			}
			if sl.hash == h && dedupKeysEqual(tracks, idxs[sl.order], i) {
				if q > sl.quality {
					sl.quality = q
					sl.order = int32(ord)
				}
				break
			}
			idx = (idx + 1) & mask
		}
	}
	// Sort the live slot indices by their winning order without allocating an
	// intermediate orders slice.  Small live sets use insertion sort (the usual
	// case once format preferences shrink a list); larger ones use
	// slices.SortFunc on the same slot slice.
	if len(slots) <= 32 {
		for a := 1; a < len(slots); a++ {
			si := slots[a]
			ord := table[si].order
			b := a - 1
			for b >= 0 && table[slots[b]].order > ord {
				slots[b+1] = slots[b]
				b--
			}
			slots[b+1] = si
		}
	} else {
		slices.SortFunc(slots, func(x, y int) int {
			return int(table[x].order) - int(table[y].order)
		})
	}
	out := make([]int, len(slots))
	for k, si := range slots {
		out[k] = idxs[table[si].order]
	}
	return out
}

type dedupSlot struct {
	hash    uint64 // folded key hash; 0 marks an empty slot
	order   int32  // index into idxs of the current winner
	quality int16  // format quality score of the winner
}

// dedupHash hashes the folded (artist, album, title) dedup key without
// building the key string.  Strings with non-ASCII bytes hash their
// strings.ToLower form so equal keys under Unicode folding share a hash.
func dedupHash(t *library.Track) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	artist := "Unknown Artist"
	if t.Artist != "" {
		artist = dedupTextPart(t.Artist)
	}
	title := t.Title
	if title != "" {
		title = dedupTextPart(title)
	} else {
		title = t.DisplayTitle()
	}
	h := uint64(offset64)
	h = hashFolded(h, artist)
	h ^= 0
	h *= prime64
	h = hashFolded(h, t.Album)
	h ^= 0
	h *= prime64
	h = hashFolded(h, title)
	return h
}

// hashFolded folds the ASCII letters of s into h in a single pass.  When a
// non-ASCII byte is encountered the string is rehashed from the incoming h
// with strings.ToLower(s) so Unicode folding stays identical to the
// reference (which always lower-cased non-ASCII strings first).
func hashFolded(h uint64, s string) uint64 {
	const prime64 = 1099511628211
	start := h
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x80 {
			return hashFoldedLower(start, strings.ToLower(s))
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		h ^= uint64(c)
		h *= prime64
	}
	return h
}

// hashFoldedLower hashes an already lower-cased (possibly non-ASCII) string
// into h with ASCII folding applied as well.
func hashFoldedLower(h uint64, s string) uint64 {
	const prime64 = 1099511628211
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		h ^= uint64(c)
		h *= prime64
	}
	return h
}

// dedupKeysEqual reports whether two tracks share the same dedup key.  It is
// only called on hash matches, so duplicate tracks pay for two key strings
// while unique tracks never build one.
func dedupKeysEqual(tracks []library.Track, a, b int) bool {
	return formatDedupKey(&tracks[a]) == formatDedupKey(&tracks[b])
}

// applyFormatPreference filters or deduplicates tracks according to pref.
//
//   - formatPrefAll: returns tracks unchanged.
//   - formatPrefLosslessFirst: for each (artist, album, title) group keeps
//     only the copy with the highest format quality score.  Tracks whose
//     group has no other members are always included regardless of format.
//   - formatPrefLosslessOnly: removes any track whose format quality score
//     is below the lowest lossless threshold (WAV/FLAC score ≥ 30).
//   - formatPrefMP3Only: keeps only MP3 tracks.
//
// The original ordering is preserved.
func applyFormatPreference(tracks []library.Track, pref formatPreference) []library.Track {
	switch pref {
	case formatPrefAll:
		return tracks

	case formatPrefLosslessFirst:
		// Group tracks by their dedup key: lowercase (artist · album · title).
		// For each group, remember the index of the highest-quality track seen.
		type entry struct {
			idx     int
			quality int
		}
		best := make(map[string]entry, len(tracks))
		for i := range tracks {
			key := formatDedupKey(&tracks[i])
			q := trackFormatQuality(&tracks[i])
			if prev, ok := best[key]; !ok || q > prev.quality {
				best[key] = entry{idx: i, quality: q}
			}
		}
		// Collect winners in original order using a bool index.
		keep := make([]bool, len(tracks))
		for _, e := range best {
			keep[e.idx] = true
		}
		out := make([]library.Track, 0, len(best))
		for i, t := range tracks {
			if keep[i] {
				out = append(out, t)
			}
		}
		return out

	case formatPrefLosslessOnly:
		// lossless threshold: quality score ≥ 30 (WAV=30, FLAC=40).
		const losslessThreshold = 30
		out := make([]library.Track, 0, len(tracks))
		for _, t := range tracks {
			if library.QualityOf(t.Format()) >= losslessThreshold {
				out = append(out, t)
			}
		}
		return out

	case formatPrefMP3Only:
		out := make([]library.Track, 0, len(tracks))
		for _, t := range tracks {
			if strings.EqualFold(t.Format(), "MP3") {
				out = append(out, t)
			}
		}
		return out

	default:
		return tracks
	}
}
