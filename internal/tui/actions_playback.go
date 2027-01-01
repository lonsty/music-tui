package tui

import (
	"fmt"
	"math/rand"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

// ── Play commands ─────────────────────────────────────────────────────────────

// cmdRestoreSession loads the last-played track at the saved position and
// leaves the player paused.  Called once from Init().
func (a *App) cmdRestoreSession() tea.Cmd {
	if a.session == nil {
		return nil
	}
	sess := a.session
	a.session = nil // consume

	// Search the full library (a.tracks), not the filtered list, because the
	// last-played track might currently be hidden by the format preference.
	// Prefer the stable ID (stored since v0.4); fall back to path for older
	// session files that pre-date the ID field.
	var found *library.Track
	for i := range a.tracks {
		t := &a.tracks[i]
		if t.ID == sess.LastTrackID {
			tc := *t
			found = &tc
			break
		}
	}
	if found == nil {
		return nil
	}

	track := *found
	offsetDur := time.Duration(sess.LastPositionMs) * time.Millisecond

	if a.player == nil {
		return nil
	}
	return func() tea.Msg {
		src := audio.LocalSource{Path: track.Path}
		a.player.SetReplayGain(replayGainForTrack(&track, ActiveReplayGainMode()))
		applyActiveEQ(a.player)
		applyActiveSpeed(a.player)
		if err := a.player.PlaySourceAt(src, offsetDur); err != nil {
			return playResultMsg{err: err}
		}
		a.player.Pause()
		t := track
		return playResultMsg{track: &t}
	}
}

// cmdPlayTrack returns a Cmd that plays the track at position pos in the
// current filtered list.
// All App-state mutations happen via playResultMsg in Update — never in the Cmd.
func (a *App) cmdPlayTrack(pos int) tea.Cmd {
	if pos < 0 || pos >= a.filteredLen() {
		return nil
	}
	return a.cmdPlayTrackValue(a.filteredTrack(pos))
}

// cmdPlayTrackValue plays an explicit track value.  It is shared by list
// selection and queue playback; neither touches filteredIdxs.
func (a *App) cmdPlayTrackValue(track library.Track) tea.Cmd {
	return a.cmdPlayTrackValueAuto(track, false)
}

// cmdPlayTrackValueAuto plays track and tags the result message with whether
// it came from automatic advancement (so failures skip to the next
// candidate) or an explicit user selection.
func (a *App) cmdPlayTrackValueAuto(track library.Track, auto bool) tea.Cmd {
	return func() tea.Msg {
		if a.player == nil {
			return noopMsg{}
		}
		// Save where the previously playing track stopped before switching.
		a.flushResumePosition(false)
		src := audio.LocalSource{Path: track.Path}
		a.player.SetReplayGain(replayGainForTrack(&track, ActiveReplayGainMode()))
		applyActiveEQ(a.player)
		applyActiveSpeed(a.player)
		var err error
		if pos := a.resumePositionFor(track); pos > 0 {
			err = a.player.PlaySourceAt(src, pos)
		} else {
			err = a.player.PlaySource(src)
		}
		if err != nil {
			return playResultMsg{err: err, trackID: track.ID, auto: auto}
		}
		t := track
		return playResultMsg{track: &t, trackID: track.ID}
	}
}

// cmdPlayTrackByID plays a track by ID without changing the visible list.
func (a *App) cmdPlayTrackByID(id string) tea.Cmd {
	t := a.findTrackByID(id)
	if t == nil {
		return nil
	}
	return a.cmdPlayTrackValue(*t)
}

// cmdPlayTrackByIDAuto is cmdPlayTrackByID tagged as automatic playback.
func (a *App) cmdPlayTrackByIDAuto(id string) tea.Cmd {
	t := a.findTrackByID(id)
	if t == nil {
		return nil
	}
	return a.cmdPlayTrackValueAuto(*t, true)
}

// cmdAdvance chooses the next track: queue first, then the current play mode.
// Failures along this automatic path trigger the skip-to-next-candidate chain.
func (a *App) cmdAdvance() tea.Cmd {
	if id := a.popPlayableQueueID(); id != "" {
		return a.cmdPlayTrackByIDAuto(id)
	}
	return a.cmdPlayNextAuto()
}

// cmdPlayNext picks the next track according to the current playMode.
func (a *App) cmdPlayNext() tea.Cmd {
	return a.cmdPlayNextAuto()
}

// cmdPlayNextAuto is cmdPlayNext tagged as automatic advancement.
func (a *App) cmdPlayNextAuto() tea.Cmd {
	nextPos, ended, ok := a.nextTrackPos()
	if !ok {
		return nil
	}
	if ended {
		// Reached the end of the list — stop playback and clear state.
		return func() tea.Msg { return playbackEndedMsg{} }
	}
	if nextPos < 0 || nextPos >= a.filteredLen() {
		return nil
	}
	return a.cmdPlayTrackValueAuto(a.filteredTrack(nextPos), true)
}

// cmdAdvanceAfterFailure records failedID in the current failure chain and
// returns the next candidate to try: queued tracks first (bad entries are
// dropped), then the visible list after failedID according to playMode.  The
// returned command is tagged as automatic.  ok is false when no untried
// candidate remains.
func (a *App) cmdAdvanceAfterFailure(failedID string) (tea.Cmd, bool) {
	if a.playFailTried == nil {
		a.playFailTried = make(map[string]bool)
	}
	a.playFailTried[failedID] = true
	for {
		id := a.popPlayableQueueID()
		if id == "" {
			break
		}
		if a.playFailTried[id] {
			continue // drop bad queued entry
		}
		// Advance resumes after this queued track, so record the failed
		// origin only; the queued track itself is not marked tried.
		if cmd := a.cmdPlayTrackByIDAuto(id); cmd != nil {
			return cmd, true
		}
	}
	return a.nextUntriedCandidate(failedID)
}

// nextUntriedCandidate returns an automatic play command for the next visible
// track after failedID according to the current playMode, skipping any track
// already in playFailTried.
func (a *App) nextUntriedCandidate(failedID string) (tea.Cmd, bool) {
	n := a.filteredLen()
	if n == 0 || a.playMode == playModeSingle {
		return nil, false
	}
	try := func(pos int) (tea.Cmd, bool) {
		if pos < 0 || pos >= n {
			return nil, false
		}
		tr := a.filteredTrack(pos)
		if tr.ID == "" || a.playFailTried[tr.ID] {
			return nil, false
		}
		return a.cmdPlayTrackValueAuto(tr, true), true
	}
	switch a.playMode {
	case playModeRandom:
		if len(a.shuffleIDs) == 0 {
			a.rebuildShuffleIDs()
		}
		start := 0
		for i, id := range a.shuffleIDs {
			if id == failedID {
				start = (i + 1) % len(a.shuffleIDs)
				break
			}
		}
		for i := 0; i < len(a.shuffleIDs); i++ {
			id := a.shuffleIDs[(start+i)%len(a.shuffleIDs)]
			if p := a.filteredPos(id); p >= 0 {
				if cmd, ok := try(p); ok {
					return cmd, true
				}
			}
		}
		return nil, false
	case playModeLoop:
		base := a.filteredPos(failedID)
		if base < 0 {
			base = -1
		}
		for i := 1; i < n; i++ {
			if cmd, ok := try((base + i + n) % n); ok {
				return cmd, true
			}
		}
		return nil, false
	case playModeWeighted:
		// Draw by weight from the untried visible tracks, excluding the
		// failed track.  Bounded attempts fall back to a linear scan so a
		// heavily weighted but failing track cannot stall the chain.
		exclude := map[string]bool{failedID: true}
		for attempt := 0; attempt < n*4; attempt++ {
			pos := a.weightedPickPos(exclude)
			if pos < 0 {
				break
			}
			tr := a.filteredTrack(pos)
			if tr.ID == "" || a.playFailTried[tr.ID] {
				exclude[tr.ID] = true
				continue
			}
			if cmd, ok := try(pos); ok {
				return cmd, true
			}
			exclude[tr.ID] = true
		}
		for pos := 0; pos < n; pos++ {
			if cmd, ok := try(pos); ok {
				return cmd, true
			}
		}
		return nil, false
	default: // playModeSequential
		start := 0
		if base := a.filteredPos(failedID); base >= 0 {
			start = base + 1
		}
		for pos := start; pos < n; pos++ {
			if cmd, ok := try(pos); ok {
				return cmd, true
			}
		}
		return nil, false
	}
}

// weightedRandIntn is the random draw used by the weighted shuffle mode;
// tests override it to make picks deterministic.
var weightedRandIntn = rand.Intn

// trackWeight returns the weighted-shuffle weight of trackID:
// 1 + cumulative play count + 3 when the track is a favourite
// + 2 per star of its 0..5 rating.
func (a *App) trackWeight(id string) int {
	w := 1
	if n := a.playCounts[id].Plays; n > 0 {
		w += n
	}
	if a.favoriteSetReady {
		if _, ok := a.favoriteSet[id]; ok {
			w += 3
		}
	}
	if t := a.trackByID(id); t != nil {
		w += 2 * library.NormalizeRating(t.Rating)
	}
	return w
}

// weightedPickPos picks one visible track position by weight, skipping IDs
// in exclude.  It returns -1 when no eligible candidate exists.
func (a *App) weightedPickPos(exclude map[string]bool) int {
	n := a.filteredLen()
	if n == 0 {
		return -1
	}
	total := 0
	weights := make([]int, 0, n)
	positions := make([]int, 0, n)
	// Skip tracks flagged skipped in the queue; if that leaves no candidate,
	// include them so a fully skipped queue still plays.
	for _, allowSkipped := range []bool{false, true} {
		total = 0
		weights = weights[:0]
		positions = positions[:0]
		for pos := 0; pos < n; pos++ {
			tr := a.filteredTrack(pos)
			if tr.ID == "" || exclude[tr.ID] {
				continue
			}
			if !allowSkipped && a.isQueueSkipped(tr.ID) {
				continue
			}
			w := a.trackWeight(tr.ID)
			weights = append(weights, w)
			positions = append(positions, pos)
			total += w
		}
		if total > 0 {
			break
		}
	}
	if total <= 0 {
		return -1
	}
	r := weightedRandIntn(total)
	for i, w := range weights {
		if r < w {
			return positions[i]
		}
		r -= w
	}
	return positions[len(positions)-1]
}

// weightedNextPos picks the next visible position for the weighted shuffle
// mode, excluding the current track when other candidates exist.
func (a *App) weightedNextPos(curID string) int {
	n := a.filteredLen()
	if n == 0 {
		return -1
	}
	exclude := map[string]bool{}
	if curID != "" && n > 1 {
		exclude[curID] = true
	}
	return a.weightedPickPos(exclude)
}

// weightedCountsLoadedMsg carries cumulative play counts loaded for the
// weighted shuffle mode.
type weightedCountsLoadedMsg struct {
	counts map[string]library.PlaySortStats
}

// cmdLoadPlayCounts loads cumulative play counts from the store for the
// weighted shuffle weight.
func (a *App) cmdLoadPlayCounts() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return weightedCountsLoadedMsg{}
		}
		counts, err := a.st.TrackPlayStatsMap()
		if err != nil {
			return weightedCountsLoadedMsg{}
		}
		return weightedCountsLoadedMsg{counts: counts}
	}
}

// nextTrackPos computes the filtered-list position of the next track for the
// current playMode.  ok is false when the filtered list is empty; ended is
// true when sequential playback reached the end of the list.  When no track
// is playing or the current track is not in the filtered list (e.g. a search
// hid it), sequential/loop/single start at the top of the list and random
// starts at the beginning of the shuffle order instead of skipping row 0.
func (a *App) nextTrackPos() (nextPos int, ended, ok bool) {
	n := a.filteredLen()
	if n == 0 {
		return 0, false, false
	}

	basePos := 0
	currentInList := false
	if a.currentTrack != nil {
		if p := a.filteredPos(a.currentTrack.ID); p >= 0 {
			basePos = p
			currentInList = true
		}
	}

	switch a.playMode {
	case playModeSingle:
		nextPos = basePos

	case playModeRandom:
		if len(a.shuffleIDs) == 0 {
			a.rebuildShuffleIDs()
		}
		// Find the current track's position in shuffleIDs and advance.
		// Skip IDs that are no longer in the filtered list.
		curID := ""
		if a.currentTrack != nil {
			curID = a.currentTrack.ID
		}
		shufflePos := -1
		for i, id := range a.shuffleIDs {
			if id == curID {
				shufflePos = i
				break
			}
		}
		if shufflePos >= 0 {
			// Advance, wrapping with a reshuffle.
			shufflePos = (shufflePos + 1) % len(a.shuffleIDs)
			if shufflePos == 0 {
				rand.Shuffle(len(a.shuffleIDs), func(i, j int) {
					a.shuffleIDs[i], a.shuffleIDs[j] = a.shuffleIDs[j], a.shuffleIDs[i]
				})
			}
		} else {
			// Current track is not in the shuffle order: start at the
			// beginning instead of skipping the first entry.
			shufflePos = 0
		}
		// Walk forward until we find an ID present in the filtered list and
		// not flagged skipped in the queue; if all are skipped, accept any.
		for _, allowSkipped := range []bool{false, true} {
			found := false
			for i := 0; i < len(a.shuffleIDs); i++ {
				id := a.shuffleIDs[(shufflePos+i)%len(a.shuffleIDs)]
				p := a.filteredPos(id)
				if p < 0 {
					continue
				}
				if !allowSkipped && a.isQueueSkipped(id) {
					continue
				}
				nextPos = p
				found = true
				break
			}
			if found {
				break
			}
		}

	case playModeWeighted:
		curID := ""
		if a.currentTrack != nil {
			curID = a.currentTrack.ID
		}
		nextPos = a.weightedNextPos(curID)
		if nextPos < 0 {
			nextPos = basePos
		}

	case playModeLoop:
		if !currentInList {
			nextPos = 0
		} else {
			nextPos = (basePos + 1) % n
		}

	default: // playModeSequential
		if !currentInList {
			nextPos = 0
		} else {
			nextPos = basePos + 1
			if nextPos >= n {
				return 0, true, true
			}
		}
	}
	return nextPos, false, true
}

// cmdPlayPrev handles the previous action: after a few seconds of playback
// it restarts the current track; otherwise it pops the session back-stack of
// previously played tracks; when the stack is empty it falls back to the
// previous row of the visible list (wrapping around, ignoring playModeRandom).
func (a *App) cmdPlayPrev() tea.Cmd {
	if a.currentTrack != nil && a.player != nil && a.player.Position() >= prevRestartThreshold {
		if a.st != nil && a.currentTrack.ID != "" {
			_ = a.st.ClearResumePosition(a.currentTrack.ID)
		}
		a.suppressResumeFlush = true
		a.statusMsg = T("restart_status")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdSeekAndResume(0)
	}
	if id := a.popPlayHistory(); id != "" {
		return a.cmdPlayTrackByID(id)
	}
	n := a.filteredLen()
	if n == 0 {
		return nil
	}
	basePos := 0
	if a.currentTrack != nil {
		if p := a.filteredPos(a.currentTrack.ID); p >= 0 {
			basePos = p
		}
	}
	prev := (basePos - 1 + n) % n
	return a.cmdPlayTrack(prev)
}

// shufflePlayVisible shuffles the tracks currently displayed by the shared
// track-list context (after search, format preference, favorites-only filter,
// drill-down and sort), replaces the displayed order with the shuffled one
// and starts playing from its first track.  An empty visible list is a no-op.
func (a *App) shufflePlayVisible(ctx TrackListContext) tea.Cmd {
	if ctx.Count == nil || ctx.TrackAt == nil {
		return nil
	}
	n := ctx.Count()
	if n == 0 {
		return nil
	}
	shuffled := make([]library.Track, 0, n)
	for pos := 0; pos < n; pos++ {
		if tr := ctx.TrackAt(pos); tr.ID != "" {
			shuffled = append(shuffled, tr)
		}
	}
	if len(shuffled) == 0 {
		return nil
	}
	for i := len(shuffled) - 1; i > 0; i-- {
		j := playlistShuffleRand(i + 1)
		if j < 0 || j > i {
			j = i
		}
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}
	existing := make(map[string]int, len(a.tracks))
	for i := range a.tracks {
		existing[a.tracks[i].ID] = i
	}
	newIdxs := make([]int, 0, len(shuffled))
	for i := range shuffled {
		if idx, ok := existing[shuffled[i].ID]; ok {
			newIdxs = append(newIdxs, idx)
		}
	}
	if len(newIdxs) == 0 {
		return nil
	}
	a.filteredIdxs = newIdxs
	a.rebuildFilteredPos()
	a.recalcLocalTotalDur()
	a.shuffleIDs = nil
	a.cursorPos = 0
	a.syncRowMarquee()
	return a.cmdPlayTrack(0)
}

// ── Seek ──────────────────────────────────────────────────────────────────────

// seekStep is the seek distance applied by < and >.
const seekStep = 5 * time.Second

// browseFadeOutTicks is the number of tickInterval ticks after the last manual lyric
// scroll before the browse cursor automatically resets to follow playback.
// 10 ticks × tickInterval = 5 seconds.
const browseFadeOutTicks = 10

// seekDoneMsg reports a completed relative seek so Update can show the new
// position as a transient status-bar message.
type seekDoneMsg struct {
	pos time.Duration
	dur time.Duration
}

// formatSeekStatus renders the transient status-bar text shown after a seek.
func formatSeekStatus(pos, dur time.Duration) string {
	return fmt.Sprintf(T("seek_status"), formatTimePair(pos, dur))
}

// cmdSeek moves the playback position by delta relative to the current
// position.  The result is clamped to [0, Duration].  On success it reports
// the resulting position via seekDoneMsg for status-bar feedback.
func (a *App) cmdSeek(delta time.Duration) tea.Cmd {
	return func() tea.Msg {
		if a.player == nil {
			return noopMsg{}
		}
		pos := a.player.Position()
		dur := a.player.Duration()
		target := pos + delta
		if target < 0 {
			target = 0
		}
		if dur > 0 && target > dur {
			target = dur
		}
		if err := a.player.Seek(target); err != nil {
			return seekDoneMsg{pos: a.player.Position(), dur: dur}
		}
		return seekDoneMsg{pos: target, dur: dur}
	}
}

// cmdSeekTo seeks to the given absolute position, clamping it to
// [0, Duration], without changing the play/pause state.  Used by
// click-to-seek on the playback progress bar.  Reports the resulting position
// via seekDoneMsg for the standard seek status feedback.
func (a *App) cmdSeekTo(target time.Duration) tea.Cmd {
	return func() tea.Msg {
		if a.player == nil {
			return noopMsg{}
		}
		dur := a.player.Duration()
		if target < 0 {
			target = 0
		}
		if dur > 0 && target > dur {
			target = dur
		}
		if err := a.player.Seek(target); err != nil {
			return seekDoneMsg{pos: a.player.Position(), dur: dur}
		}
		return seekDoneMsg{pos: target, dur: dur}
	}
}

// cmdSeekAndResume seeks to the given absolute position and ensures the player
// is running.  Used when the user selects a lyric line in browse mode.
func (a *App) cmdSeekAndResume(pos time.Duration) tea.Cmd {
	return func() tea.Msg {
		if a.player == nil {
			return noopMsg{}
		}
		_ = a.player.Seek(pos)
		if a.player.State() != audio.StatePlaying {
			a.player.Resume()
		}
		return noopMsg{}
	}
}

// ── Pause toggle ──────────────────────────────────────────────────────────────

// cmdTogglePause runs TogglePause in a background goroutine.
func (a *App) cmdTogglePause() tea.Cmd {
	if a.player == nil {
		return nil
	}
	return func() tea.Msg {
		a.player.TogglePause()
		return noopMsg{}
	}
}

// ── Play-mode cycling ────────────────────────────────────────────────────────

// playModeChangedMsg carries the next play mode back to Update, which owns all
// App state writes.
type playModeChangedMsg struct{ mode playMode }

// retroChangedMsg carries the next Lo-Fi preset index back to Update.
type retroChangedMsg struct{ idx int }

// cmdNextPlayMode advances playMode to the next value.  The target is computed
// synchronously in Update; the returned Cmd carries it back as a message.
func (a *App) cmdNextPlayMode() tea.Cmd {
	next := (a.playMode + 1) % playModeCount
	return func() tea.Msg {
		return playModeChangedMsg{mode: next}
	}
}

// cmdRetroUp increases the retro effect preset by one step (lower sample rate).
func (a *App) cmdRetroUp() tea.Cmd {
	next := a.retroIdx
	if next < audio.RetroPresetCount-1 {
		next++
	}
	return func() tea.Msg {
		return retroChangedMsg{idx: next}
	}
}

// cmdRetroDown decreases the retro effect preset by one step (higher sample rate / off).
func (a *App) cmdRetroDown() tea.Cmd {
	next := a.retroIdx
	if next > 0 {
		next--
	}
	return func() tea.Msg {
		return retroChangedMsg{idx: next}
	}
}

// clearLyricsState resets all per-track lyrics fields.  Called whenever the
// playing track changes or stops so stale lines, highlighting and browse
// state from the previous track can never be rendered.
func (a *App) clearLyricsState() {
	// Cancel any in-flight lyrics request and advance the generation so its
	// late response is discarded by Update.
	if a.netCancel != nil {
		a.netCancel()
		a.netCancel = nil
	}
	a.lyricsGen++
	a.lines = nil
	a.activeIdx = -1
	a.prevActiveIdx = -1
	a.trackID = ""
	a.synced = false
	a.offset = 0
	a.maxTextW = 0
	a.lyricsLoading = false
	a.browseCenterIdx = -1
	a.browseTicks = 0
	a.browseExpired = false
}
