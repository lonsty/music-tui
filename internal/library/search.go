package library

import (
	"strconv"
	"strings"
	"time"
)

// SearchField identifies the field selected by a search prefix.
type SearchField int

const (
	SearchFieldAny SearchField = iota
	SearchFieldArtist
	SearchFieldAlbum
	SearchFieldTitle
	SearchFieldFormat
	SearchFieldGenre
	SearchFieldYear
	SearchFieldPath
	SearchFieldTrackNumber
	SearchFieldComment
	SearchFieldRating
	SearchFieldDuration
	SearchFieldPlayCount
	// SearchFieldNone is an internal sentinel for compiled tokens that can
	// never match (non-ASCII numeric terms, unparsable bounds).
	SearchFieldNone
)

// ParseSearchQuery splits a single raw term into an optional field prefix and
// the lower-cased search term.  Prefixes are: s: artist, a: album, t: title,
// f: format, g: genre, y: year, p: path, n: track number, c: comment,
// r: rating, d: duration, k: play count.  Unknown prefixes are treated as plain text.
func ParseSearchQuery(raw string) (SearchField, string) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(raw, "s:"):
		return SearchFieldArtist, strings.TrimSpace(strings.TrimPrefix(raw, "s:"))
	case strings.HasPrefix(raw, "a:"):
		return SearchFieldAlbum, strings.TrimSpace(strings.TrimPrefix(raw, "a:"))
	case strings.HasPrefix(raw, "t:"):
		return SearchFieldTitle, strings.TrimSpace(strings.TrimPrefix(raw, "t:"))
	case strings.HasPrefix(raw, "f:"):
		return SearchFieldFormat, strings.TrimSpace(strings.TrimPrefix(raw, "f:"))
	case strings.HasPrefix(raw, "g:"):
		return SearchFieldGenre, strings.TrimSpace(strings.TrimPrefix(raw, "g:"))
	case strings.HasPrefix(raw, "y:"):
		return SearchFieldYear, strings.TrimSpace(strings.TrimPrefix(raw, "y:"))
	case strings.HasPrefix(raw, "p:"):
		return SearchFieldPath, strings.TrimSpace(strings.TrimPrefix(raw, "p:"))
	case strings.HasPrefix(raw, "n:"):
		return SearchFieldTrackNumber, strings.TrimSpace(strings.TrimPrefix(raw, "n:"))
	case strings.HasPrefix(raw, "c:"):
		return SearchFieldComment, strings.TrimSpace(strings.TrimPrefix(raw, "c:"))
	case strings.HasPrefix(raw, "r:"):
		return SearchFieldRating, strings.TrimSpace(strings.TrimPrefix(raw, "r:"))
	case strings.HasPrefix(raw, "d:"):
		return SearchFieldDuration, strings.TrimSpace(strings.TrimPrefix(raw, "d:"))
	case strings.HasPrefix(raw, "k:"):
		return SearchFieldPlayCount, strings.TrimSpace(strings.TrimPrefix(raw, "k:"))
	default:
		return SearchFieldAny, raw
	}
}

// IsASCII reports whether s contains no byte >= 0x80.
func IsASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// ContainsFold reports whether s contains the lower-cased query q
// case-insensitively. ASCII strings are scanned byte-wise without allocating;
// non-ASCII strings fall back to strings.Contains(strings.ToLower(s), q).
func ContainsFold(s, q string) bool {
	return ContainsFoldPre(s, q, IsASCII(q))
}

// ContainsFoldPre is ContainsFold with the query's ASCII-ness precomputed by
// the caller (the query is constant across a whole library scan).
func ContainsFoldPre(s, q string, qASCII bool) bool {
	if q == "" {
		return true
	}
	if !qASCII {
		return strings.Contains(strings.ToLower(s), q)
	}
	n := len(q)
	if n > len(s) {
		return false
	}
	// ASCII fast path: one allocation-free pass over s comparing each byte
	// case-insensitively without folding it in place.  Non-ASCII bytes are
	// rare in tags; a high-bit accumulator remembers whether any was seen and
	// the Unicode-aware ToLower path runs only when the ASCII scan found no
	// match, so results stay identical to the reference implementation (e.g.
	// "İ" lowercases to "i" + combining dot).  An ASCII match window can
	// never include a high byte, and ToLower leaves ASCII letters intact, so
	// returning early on a match is equivalent to the fallback.
	q0 := q[0]
	q0Upper := q0 - ('a' - 'A')
	limit := len(s) - n
	var high byte
	for i := 0; ; i++ {
		c := s[i]
		high |= c
		if c == q0 || c == q0Upper {
			j := 1
			for ; j < n; j++ {
				b := s[i+j]
				high |= b
				w := q[j]
				if b == w || b == w-('a'-'A') {
					continue
				}
				break
			}
			if j == n {
				return true
			}
		}
		if i >= limit {
			break
		}
	}
	for i := limit + 1; i < len(s); i++ {
		high |= s[i]
	}
	if high&0x80 != 0 {
		return strings.Contains(strings.ToLower(s), q)
	}
	return false
}

// TrackMatchesQueryPre reports whether t matches the parsed search query.
// q is expected to be lower-cased by ParseSearchQuery.  Without play
// statistics a k: play-count term sees zero plays; use
// TrackMatchesQueryPreWithPlays to supply the real count.
func TrackMatchesQueryPre(t Track, field SearchField, q string, qASCII bool) bool {
	return TrackMatchesQueryPreWithPlays(t, field, q, qASCII, 0)
}

// TrackMatchesQueryPreWithPlays is TrackMatchesQueryPre with the track's
// cumulative play count supplied for the k: field.  plays is ignored by all
// other fields.
func TrackMatchesQueryPreWithPlays(t Track, field SearchField, q string, qASCII bool, plays int) bool {
	if q == "" {
		return true
	}
	switch field {
	case SearchFieldArtist:
		return ContainsFoldPre(t.Artist, q, qASCII) || ContainsFoldPre(t.AlbumArtist, q, qASCII)
	case SearchFieldAlbum:
		return ContainsFoldPre(t.Album, q, qASCII)
	case SearchFieldTitle:
		return ContainsFoldPre(t.DisplayTitle(), q, qASCII)
	case SearchFieldFormat:
		return ContainsFoldPre(t.Format(), q, qASCII)
	case SearchFieldGenre:
		return ContainsFoldPre(t.Genre, q, qASCII)
	case SearchFieldYear:
		return yearMatches(t.Year, q)
	case SearchFieldPath:
		return ContainsFoldPre(SanitizeDisplayText(t.Path), q, qASCII)
	case SearchFieldTrackNumber:
		return trackNumberMatches(t.TrackNumber, q)
	case SearchFieldComment:
		return ContainsFoldPre(SanitizeDisplayText(t.Comment), q, qASCII)
	case SearchFieldRating:
		return ratingMatches(t.Rating, q)
	case SearchFieldDuration:
		return durationMatches(t.Duration, q)
	case SearchFieldPlayCount:
		return playCountMatches(plays, q)
	default:
		title := t.DisplayTitle()
		return ContainsFoldPre(title, q, qASCII) ||
			ContainsFoldPre(t.Artist, q, qASCII) ||
			ContainsFoldPre(t.AlbumArtist, q, qASCII) ||
			ContainsFoldPre(t.Album, q, qASCII)
	}
}

// playCountMatches reports whether cumulative play count plays satisfies the
// play-count search term q: an exact non-negative integer, an optional
// comparison operator (>=, >, <=, <; default =) followed by a non-negative
// integer, or a closed range A..B (either side may be omitted).  Negative,
// non-numeric, out-of-range or reversed terms match nothing.
func playCountMatches(plays int, q string) bool {
	q = strings.TrimSpace(q)
	if q == "" {
		return false
	}
	if plays < 0 {
		plays = 0
	}
	if strings.Contains(q, "..") {
		lo, hi, found := strings.Cut(q, "..")
		if !found || strings.Contains(hi, "..") {
			return false
		}
		lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
		if lo == "" && hi == "" {
			return false
		}
		if lo != "" {
			n, ok := parsePlayCountSpec(lo)
			if !ok || plays < n {
				return false
			}
		}
		if hi != "" {
			n, ok := parsePlayCountSpec(hi)
			if !ok || plays > n {
				return false
			}
		}
		return true
	}
	op, rest := cutCompareOp(q)
	n, ok := parsePlayCountSpec(rest)
	if !ok {
		return false
	}
	switch op {
	case ">=":
		return plays >= n
	case "<=":
		return plays <= n
	case ">":
		return plays > n
	case "<":
		return plays < n
	}
	return plays == n
}

// parsePlayCountSpec parses a plain non-negative decimal play count.
func parsePlayCountSpec(q string) (int, bool) {
	q = strings.TrimSpace(q)
	if q == "" {
		return 0, false
	}
	for i := 0; i < len(q); i++ {
		if q[i] < '0' || q[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(q)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// ratingMatches reports whether star rating r satisfies the rating search
// term q: an optional comparison operator (>=, >, <=, <; default =) followed
// by a decimal integer.  Ratings are clamped to 0..MaxRating; an empty or
// non-numeric term matches nothing.
func ratingMatches(rating int, q string) bool {
	q = strings.TrimSpace(q)
	if q == "" {
		return false
	}
	have := NormalizeRating(rating)
	if strings.Contains(q, "..") {
		// Closed range r:[min]..[max] with inclusive bounds clamped to the
		// 0..MaxRating scale; an empty side is unbounded.  Both sides empty,
		// non-numeric values, out-of-range values and reversed ranges match
		// nothing.
		lo, hi, found := strings.Cut(q, "..")
		if !found || strings.Contains(hi, "..") {
			return false
		}
		lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
		if lo == "" && hi == "" {
			return false
		}
		if lo != "" {
			n, ok := parseRatingSpec(lo)
			if !ok || have < n {
				return false
			}
		}
		if hi != "" {
			n, ok := parseRatingSpec(hi)
			if !ok || have > n {
				return false
			}
		}
		return true
	}
	op, rest := cutCompareOp(q)
	q = rest
	if q == "" {
		return false
	}
	for i := 0; i < len(q); i++ {
		if q[i] < '0' || q[i] > '9' {
			return false
		}
	}
	n, err := strconv.Atoi(q)
	if err != nil {
		return false
	}
	n = NormalizeRating(n)
	switch op {
	case ">=":
		return have >= n
	case "<=":
		return have <= n
	case ">":
		return have > n
	case "<":
		return have < n
	}
	return have == n
}

// parseRatingSpec parses a plain decimal rating value in the supported 0..5
// range.  Out-of-range or non-numeric values are rejected for range bounds.
func parseRatingSpec(q string) (int, bool) {
	q = strings.TrimSpace(q)
	if q == "" {
		return 0, false
	}
	for i := 0; i < len(q); i++ {
		if q[i] < '0' || q[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(q)
	if err != nil || n < 0 || n > MaxRating {
		return 0, false
	}
	return n, true
}

// yearMatches reports whether the raw track year satisfies a y: search term.
// A term carrying a comparison operator (>=, >, <=, <) or a ".." range is
// matched numerically against the year (4-digit year or YYYY-MM-DD date);
// tracks with an empty or unparseable year never satisfy a numeric form.
// Any other term keeps the plain case-insensitive substring match.
func yearMatches(rawYear, q string) bool {
	q = strings.TrimSpace(q)
	if q == "" {
		return false
	}
	op, rest := cutCompareOp(q)
	if op != "=" || strings.Contains(q, "..") {
		have := parseTrackYear(rawYear)
		if have <= 0 {
			return false
		}
		if op != "=" {
			want, ok := parseYearSpec(rest)
			if !ok {
				return false
			}
			switch op {
			case ">=":
				return have >= want
			case "<=":
				return have <= want
			case ">":
				return have > want
			case "<":
				return have < want
			}
			return have == want
		}
		lo, hi, found := strings.Cut(q, "..")
		if !found || strings.Contains(hi, "..") {
			return false
		}
		lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
		if lo == "" && hi == "" {
			return false
		}
		if lo != "" {
			want, ok := parseYearSpec(lo)
			if !ok || have < want {
				return false
			}
		}
		if hi != "" {
			want, ok := parseYearSpec(hi)
			if !ok || have > want {
				return false
			}
		}
		return true
	}
	return ContainsFold(rawYear, q)
}

// cutCompareOp splits an optional comparison operator (>=, <=, >, <) from a
// numeric search term.
func cutCompareOp(q string) (op, rest string) {
	for _, prefix := range []string{">=", "<=", ">", "<"} {
		if strings.HasPrefix(q, prefix) {
			return prefix, strings.TrimSpace(strings.TrimPrefix(q, prefix))
		}
	}
	return "=", q
}

// parseYearSpec parses a year bound: a 4-digit year or a YYYY-MM-DD-style
// date (first four digits used).  Anything else is invalid.
func parseYearSpec(q string) (int, bool) {
	q = strings.TrimSpace(q)
	if len(q) < 4 {
		return 0, false
	}
	if len(q) > 4 && q[4] != '-' {
		return 0, false
	}
	for i := 0; i < 4; i++ {
		if q[i] < '0' || q[i] > '9' {
			return 0, false
		}
	}
	if len(q) > 4 {
		// Reject malformed date tails like "1990-xx".
		for i := 5; i < len(q); i++ {
			if (q[i] < '0' || q[i] > '9') && q[i] != '-' {
				return 0, false
			}
		}
	}
	n, err := strconv.Atoi(q[:4])
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// parseTrackYear extracts the numeric year from a track tag; returns 0 when
// the value is empty or unparseable.
func parseTrackYear(raw string) int {
	return normaliseYear(raw)
}

// durationMatches reports whether track duration d satisfies the duration
// search term q: an optional comparison operator (>=, >, <=, <; default =)
// followed by N (seconds), m:ss or h:mm:ss.  Minutes and seconds must be in
// range (< 60) in multi-part forms; an empty or malformed term matches
// nothing.  Unknown durations (0) compare as 0.
func durationMatches(d time.Duration, q string) bool {
	q = strings.TrimSpace(q)
	if q == "" {
		return false
	}
	have := d
	if have < 0 {
		have = 0
	}
	if op, rest, ok := cutDurationOp(q); ok {
		want, valid := parseDurationSpec(rest)
		if !valid {
			return false
		}
		switch op {
		case ">=":
			return have >= want
		case "<=":
			return have <= want
		case ">":
			return have > want
		case "<":
			return have < want
		}
		return have == want
	}
	if strings.Contains(q, "..") {
		// Range form d:[min]..[max] with inclusive bounds; an empty side is
		// unbounded.  Only a single ".." separator is accepted and both
		// sides empty matches nothing.
		lo, hi, found := strings.Cut(q, "..")
		if !found || strings.Contains(hi, "..") {
			return false
		}
		lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
		if lo == "" && hi == "" {
			return false
		}
		if lo != "" {
			want, valid := parseDurationSpec(lo)
			if !valid || have < want {
				return false
			}
		}
		if hi != "" {
			want, valid := parseDurationSpec(hi)
			if !valid || have > want {
				return false
			}
		}
		return true
	}
	want, valid := parseDurationSpec(q)
	if !valid {
		return false
	}
	return have == want
}

// cutDurationOp splits an optional comparison operator (>=, <=, >, <) from a
// duration spec.
func cutDurationOp(q string) (op, rest string, ok bool) {
	for _, prefix := range []string{">=", "<=", ">", "<"} {
		if strings.HasPrefix(q, prefix) {
			return prefix, strings.TrimSpace(strings.TrimPrefix(q, prefix)), true
		}
	}
	return "", q, false
}

// parseDurationSpec parses a duration spec (seconds, m:ss or h:mm:ss) into a
// time.Duration.  Multi-part specs reject components >= 60; more than three
// parts, empty parts and non-digits are invalid.
func parseDurationSpec(q string) (time.Duration, bool) {
	q = strings.TrimSpace(q)
	if q == "" {
		return 0, false
	}
	parts := strings.Split(q, ":")
	if len(parts) > 3 {
		return 0, false
	}
	var total int64
	for _, part := range parts {
		if part == "" {
			return 0, false
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return 0, false
			}
		}
		n, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return 0, false
		}
		if len(parts) > 1 && n >= 60 {
			return 0, false
		}
		total = total*60 + n
		if total > int64(1<<52) {
			return 0, false
		}
	}
	return time.Duration(total) * time.Second, true
}

// trackNumberMatches reports whether the raw TRCK value trackNum matches the
// lower-cased query q.  A pure-digit query also matches the normalised
// numeric part (e.g. "3" matches "3/12" and "03"), while any other query is a
// case-insensitive substring match against the raw value (e.g. "3/12").
func trackNumberMatches(raw, q string) bool {
	if ContainsFold(raw, q) {
		return true
	}
	if q == "" {
		return false
	}
	for i := 0; i < len(q); i++ {
		if q[i] < '0' || q[i] > '9' {
			return false
		}
	}
	n := trackNum(raw)
	if n > 0 && strings.Contains(strconv.Itoa(n), q) {
		return true
	}
	// A zero-padded query like "03" also matches the unpadded value "3".
	trimmed := strings.TrimLeft(q, "0")
	if trimmed != q && trimmed != "" {
		return ContainsFold(raw, trimmed)
	}
	return false
}

// TrackMatchesQuery reports whether t matches the parsed search query.
func TrackMatchesQuery(t Track, field SearchField, q string) bool {
	return TrackMatchesQueryPre(t, field, q, IsASCII(q))
}

// SearchToken is one whitespace-delimited term of a multi-token search
// query, with its optional leading "-" exclusion marker and field prefix
// already parsed.
type SearchToken struct {
	Field SearchField
	Term  string
	// Negated is true for a "-"-prefixed exclusion term: the track matches
	// only when the term does not match.
	Negated bool
}

// TokenizeSearch splits raw into AND-ed search tokens.  Whitespace outside
// double quotes separates tokens; quote characters are dropped and whitespace
// inside a quoted phrase collapses to a single space so phrases such as
// "kind of blue" stay one token.  A token whose first character outside
// quotes is "-" is an exclusion term (e.g. -live, -s:miles, -"bad take", or
// "-s: miles" carrying the prefix like "s: miles"); a lone "-" is kept as
// literal text.  Each token is then parsed with the field-prefix rules of
// ParseSearchQuery.  Empty terms yield no token; a bare prefix followed by
// another token (e.g. "g: jazz") carries its field onto that token, while a
// trailing bare prefix is ignored.
func TokenizeSearch(raw string) []SearchToken {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return nil
	}
	var tokens []SearchToken
	var buf []byte
	inQuote := false
	firstQuoted := false
	pending := SearchFieldAny
	pendingNeg := false
	flush := func() {
		quoted := firstQuoted
		firstQuoted = false
		if len(buf) == 0 {
			return
		}
		text := string(buf)
		buf = buf[:0]
		neg := false
		if !quoted && strings.HasPrefix(text, "-") && len(text) > 1 {
			neg = true
			text = text[1:]
		}
		field, term := ParseSearchQuery(text)
		if term == "" {
			// Bare prefix (e.g. "g:" or "-g:"): carry it to the next token.
			if field != SearchFieldAny {
				pending = field
				pendingNeg = neg
			}
			return
		}
		if field == SearchFieldAny && pending != SearchFieldAny {
			field = pending
			neg = pendingNeg
		}
		// A token with its own prefix supersedes any carried prefix.
		pending = SearchFieldAny
		pendingNeg = false
		tokens = append(tokens, SearchToken{Field: field, Term: term, Negated: neg})
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == '"':
			if !inQuote && len(buf) == 0 {
				firstQuoted = true
			}
			inQuote = !inQuote
		case (c == ' ' || c == '\t' || c == '\n' || c == '\r') && !inQuote:
			flush()
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			// Whitespace inside a quoted phrase collapses to one space.
			if n := len(buf); n > 0 && buf[n-1] != ' ' {
				buf = append(buf, ' ')
			}
		default:
			buf = append(buf, c)
		}
	}
	flush()
	// Trim any trailing space left by a quoted phrase ending in whitespace.
	kept := tokens[:0]
	for _, tok := range tokens {
		tok.Term = strings.TrimSpace(tok.Term)
		if tok.Term == "" {
			continue
		}
		kept = append(kept, tok)
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

// matches reports whether tok is satisfied by t.  A negated token is
// satisfied when the underlying term does not match.
func (tok SearchToken) matches(t Track, ascii bool, plays int) bool {
	hit := TrackMatchesQueryPreWithPlays(t, tok.Field, tok.Term, ascii, plays)
	if tok.Negated {
		return !hit
	}
	return hit
}

// TrackMatchesTokens reports whether t matches every token of a parsed
// multi-token query.  The ascii slice, when non-nil, must hold the
// precomputed IsASCII flag for each token term.  Without play statistics a
// k: play-count token sees zero plays; use TrackMatchesTokensPlays instead.
func TrackMatchesTokens(t Track, tokens []SearchToken, ascii []bool) bool {
	return TrackMatchesTokensPlays(t, tokens, ascii, 0)
}

// TrackMatchPlan is a pre-processed multi-token search query.  Building the
// plan once per scan hoists the per-token work (ASCII flags, numeric bounds
// for k: / r: / y: / d: tokens, parse failures) out of the per-track loop.
// A nil plan matches nothing except an empty query.
type TrackMatchPlan struct {
	conds []matchCond
	// needsPlays is true when at least one condition reads the cumulative
	// play count (a k: token); scanners can skip the per-track stats lookup
	// otherwise.
	needsPlays bool
}

// NeedsPlays reports whether the plan contains a k: play-count condition
// that reads the per-track play count passed to MatchPlays.
func (p *TrackMatchPlan) NeedsPlays() bool {
	return p != nil && p.needsPlays
}

// matchCond is one compiled token predicate.
type matchCond struct {
	field   SearchField
	term    string
	ascii   bool
	negated bool
	// kind/op/bounds hold the pre-parsed numeric comparison for k:, r:, y:
	// and d: tokens; kind == numCondString keeps the plain string path.
	kind int8
	op   int8
	lo   int64
	hi   int64
}

const (
	numCondString int8 = iota
	numCondInvalid
	numCondEq
	numCondGe
	numCondLe
	numCondGt
	numCondLt
	numCondRange
)

// NewTrackMatchPlan compiles tokens into a reusable matcher.  ascii, when
// non-nil and the same length as tokens, must hold TokenASCIIFlags(tokens).
func NewTrackMatchPlan(tokens []SearchToken, ascii []bool) *TrackMatchPlan {
	if len(tokens) == 0 {
		return nil
	}
	plan := &TrackMatchPlan{conds: make([]matchCond, len(tokens))}
	mismatch := len(ascii) != len(tokens)
	for i, tok := range tokens {
		if tok.Field == SearchFieldPlayCount {
			plan.needsPlays = true
		}
		c := matchCond{field: tok.Field, term: tok.Term, negated: tok.Negated}
		if mismatch {
			c.ascii = IsASCII(tok.Term)
		} else {
			c.ascii = ascii[i]
		}
		if !c.ascii {
			// Non-ASCII terms need the Unicode fold path; keep them on the
			// string branch for every field so results stay identical.
			c.field = plainFieldFor(tok.Field)
		} else {
			switch tok.Field {
			case SearchFieldPlayCount:
				c.kind, c.op, c.lo, c.hi = compilePlayCountCond(tok.Term)
			case SearchFieldRating:
				c.kind, c.op, c.lo, c.hi = compileRatingCond(tok.Term)
			case SearchFieldYear:
				c.kind, c.op, c.lo, c.hi = compileYearCond(tok.Term)
			case SearchFieldDuration:
				c.kind, c.op, c.lo, c.hi = compileDurationCond(tok.Term)
			}
		}
		plan.conds[i] = c
	}
	return plan
}

// plainFieldFor maps a numeric field to SearchFieldAny-like string matching
// when the term is non-ASCII: numeric comparators only accept ASCII digits, so
// non-ASCII numeric terms never match (matching the legacy predicates).
func plainFieldFor(f SearchField) SearchField {
	switch f {
	case SearchFieldPlayCount, SearchFieldRating, SearchFieldYear, SearchFieldDuration:
		return SearchFieldNone
	}
	return f
}

// MatchPlays reports whether t satisfies every compiled token with plays as
// its cumulative play count (used by k: tokens).
func (p *TrackMatchPlan) MatchPlays(t Track, plays int) bool {
	return p.MatchPlaysPtr(&t, plays)
}

// MatchPlaysPtr is MatchPlays for a caller that already holds a pointer to
// the track, avoiding the copy of the whole Track value on every call.
func (p *TrackMatchPlan) MatchPlaysPtr(t *Track, plays int) bool {
	if p == nil {
		return true
	}
	for i := range p.conds {
		if !p.conds[i].match(t, plays) {
			return false
		}
	}
	return true
}

// compilePlayCountCond parses a k: play-count term into a numeric condition.
func compilePlayCountCond(term string) (kind, op int8, lo, hi int64) {
	q := strings.TrimSpace(term)
	if q == "" {
		return numCondInvalid, 0, 0, 0
	}
	if strings.Contains(q, "..") {
		a, b, found := strings.Cut(q, "..")
		if !found || strings.Contains(b, "..") {
			return numCondInvalid, 0, 0, 0
		}
		a, b = strings.TrimSpace(a), strings.TrimSpace(b)
		if a == "" && b == "" {
			return numCondInvalid, 0, 0, 0
		}
		lo, hi = 0, 1<<62
		if a != "" {
			n, ok := parsePlayCountSpec(a)
			if !ok {
				return numCondInvalid, 0, 0, 0
			}
			lo = int64(n)
		}
		if b != "" {
			n, ok := parsePlayCountSpec(b)
			if !ok {
				return numCondInvalid, 0, 0, 0
			}
			hi = int64(n)
		}
		if lo > hi {
			return numCondInvalid, 0, 0, 0
		}
		return numCondRange, 0, lo, hi
	}
	operator, rest := cutCompareOp(q)
	n, ok := parsePlayCountSpec(rest)
	if !ok {
		return numCondInvalid, 0, 0, 0
	}
	return numCondEq, opCode(operator), int64(n), 0
}

// compileRatingCond parses an r: rating term into a numeric condition.
func compileRatingCond(term string) (kind, op int8, lo, hi int64) {
	q := strings.TrimSpace(term)
	if q == "" {
		return numCondInvalid, 0, 0, 0
	}
	if strings.Contains(q, "..") {
		a, b, found := strings.Cut(q, "..")
		if !found || strings.Contains(b, "..") {
			return numCondInvalid, 0, 0, 0
		}
		a, b = strings.TrimSpace(a), strings.TrimSpace(b)
		if a == "" && b == "" {
			return numCondInvalid, 0, 0, 0
		}
		lo, hi = 0, int64(MaxRating)
		if a != "" {
			n, ok := parseRatingSpec(a)
			if !ok {
				return numCondInvalid, 0, 0, 0
			}
			lo = int64(n)
		}
		if b != "" {
			n, ok := parseRatingSpec(b)
			if !ok {
				return numCondInvalid, 0, 0, 0
			}
			hi = int64(n)
		}
		if lo > hi {
			return numCondInvalid, 0, 0, 0
		}
		return numCondRange, 0, lo, hi
	}
	operator, rest := cutCompareOp(q)
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return numCondInvalid, 0, 0, 0
	}
	for i := 0; i < len(rest); i++ {
		if rest[i] < '0' || rest[i] > '9' {
			return numCondInvalid, 0, 0, 0
		}
	}
	n, ok := parseRatingSpec(rest)
	if !ok {
		return numCondInvalid, 0, 0, 0
	}
	return numCondEq, opCode(operator), int64(n), 0
}

// compileYearCond parses a y: year term: numeric comparison/range forms are
// compiled, plain substrings stay on the string branch.
func compileYearCond(term string) (kind, op int8, lo, hi int64) {
	q := strings.TrimSpace(term)
	if q == "" {
		return numCondInvalid, 0, 0, 0
	}
	operator, rest := cutCompareOp(q)
	if operator == "=" && !strings.Contains(q, "..") {
		return numCondString, 0, 0, 0
	}
	if operator != "=" {
		want, ok := parseYearSpec(rest)
		if !ok {
			return numCondInvalid, 0, 0, 0
		}
		return numCondEq, opCode(operator), int64(want), 0
	}
	a, b, found := strings.Cut(q, "..")
	if !found || strings.Contains(b, "..") {
		return numCondInvalid, 0, 0, 0
	}
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" && b == "" {
		return numCondInvalid, 0, 0, 0
	}
	lo, hi = 1, 1<<30
	if a != "" {
		want, ok := parseYearSpec(a)
		if !ok {
			return numCondInvalid, 0, 0, 0
		}
		lo = int64(want)
	}
	if b != "" {
		want, ok := parseYearSpec(b)
		if !ok {
			return numCondInvalid, 0, 0, 0
		}
		hi = int64(want)
	}
	if lo > hi {
		return numCondInvalid, 0, 0, 0
	}
	return numCondRange, 0, lo, hi
}

// compileDurationCond parses a d: duration term: numeric comparison/range
// forms are compiled to nanoseconds, malformed terms compile to invalid.
func compileDurationCond(term string) (kind, op int8, lo, hi int64) {
	q := strings.TrimSpace(term)
	if q == "" {
		return numCondInvalid, 0, 0, 0
	}
	if operator, rest, ok := cutDurationOp(q); ok {
		want, valid := parseDurationSpec(rest)
		if !valid {
			return numCondInvalid, 0, 0, 0
		}
		return numCondEq, opCode(operator), int64(want), 0
	}
	if strings.Contains(q, "..") {
		a, b, found := strings.Cut(q, "..")
		if !found || strings.Contains(b, "..") {
			return numCondInvalid, 0, 0, 0
		}
		a, b = strings.TrimSpace(a), strings.TrimSpace(b)
		if a == "" && b == "" {
			return numCondInvalid, 0, 0, 0
		}
		lo, hi = 0, 1<<62
		if a != "" {
			want, valid := parseDurationSpec(a)
			if !valid {
				return numCondInvalid, 0, 0, 0
			}
			lo = int64(want)
		}
		if b != "" {
			want, valid := parseDurationSpec(b)
			if !valid {
				return numCondInvalid, 0, 0, 0
			}
			hi = int64(want)
		}
		if lo > hi {
			return numCondInvalid, 0, 0, 0
		}
		return numCondRange, 0, lo, hi
	}
	want, valid := parseDurationSpec(q)
	if !valid {
		return numCondInvalid, 0, 0, 0
	}
	return numCondEq, opCode("="), int64(want), 0
}

func opCode(op string) int8 {
	switch op {
	case ">=":
		return 1
	case "<=":
		return 2
	case ">":
		return 3
	case "<":
		return 4
	}
	return 0
}

// evalNum applies a compiled numeric condition to have.
func evalNum(kind, op int8, lo, hi, have int64) bool {
	switch kind {
	case numCondInvalid:
		return false
	case numCondRange:
		return have >= lo && have <= hi
	}
	switch op {
	case 1:
		return have >= lo
	case 2:
		return have <= lo
	case 3:
		return have > lo
	case 4:
		return have < lo
	}
	return have == lo
}

// match evaluates one compiled token against t.
func (c *matchCond) match(t *Track, plays int) bool {
	var hit bool
	switch c.field {
	case SearchFieldPlayCount:
		if plays < 0 {
			plays = 0
		}
		hit = evalNum(c.kind, c.op, c.lo, c.hi, int64(plays))
	case SearchFieldRating:
		hit = evalNum(c.kind, c.op, c.lo, c.hi, int64(NormalizeRating(t.Rating)))
	case SearchFieldYear:
		if c.kind == numCondString {
			hit = yearMatches(t.Year, c.term)
		} else {
			have := int64(parseTrackYear(t.Year))
			if have <= 0 {
				return c.negated
			}
			hit = evalNum(c.kind, c.op, c.lo, c.hi, have)
		}
	case SearchFieldDuration:
		have := int64(t.Duration)
		if have < 0 {
			have = 0
		}
		hit = evalNum(c.kind, c.op, c.lo, c.hi, have)
	case SearchFieldNone:
		hit = false
	default:
		hit = c.matchText(t)
	}
	if c.negated {
		return !hit
	}
	return hit
}

// matchText evaluates the string-based fields with the pre-parsed ASCII flag.
func (c *matchCond) matchText(t *Track) bool {
	q := c.term
	switch c.field {
	case SearchFieldArtist:
		return ContainsFoldPre(t.Artist, q, c.ascii) || ContainsFoldPre(t.AlbumArtist, q, c.ascii)
	case SearchFieldAlbum:
		return ContainsFoldPre(t.Album, q, c.ascii)
	case SearchFieldTitle:
		return ContainsFoldPre(t.DisplayTitle(), q, c.ascii)
	case SearchFieldFormat:
		return ContainsFoldPre(t.Format(), q, c.ascii)
	case SearchFieldGenre:
		return ContainsFoldPre(t.Genre, q, c.ascii)
	case SearchFieldPath:
		return ContainsFoldPre(SanitizeDisplayText(t.Path), q, c.ascii)
	case SearchFieldTrackNumber:
		return trackNumberMatches(t.TrackNumber, q)
	case SearchFieldComment:
		return ContainsFoldPre(SanitizeDisplayText(t.Comment), q, c.ascii)
	default:
		// SearchFieldAny: title (with filename fallback), artist, album
		// artist and album.
		if t.Title != "" {
			if ContainsFoldPre(t.Title, q, c.ascii) {
				return true
			}
		} else if ContainsFoldPre(t.DisplayTitle(), q, c.ascii) {
			return true
		}
		return ContainsFoldPre(t.Artist, q, c.ascii) ||
			ContainsFoldPre(t.AlbumArtist, q, c.ascii) ||
			ContainsFoldPre(t.Album, q, c.ascii)
	}
}

// TrackMatchesTokensPlays is TrackMatchesTokens with the track's cumulative
// play count supplied for k: tokens.  plays is ignored by all other tokens.
// Callers that scan many tracks should hoist NewTrackMatchPlan out of the
// loop and call MatchPlays instead.
func TrackMatchesTokensPlays(t Track, tokens []SearchToken, ascii []bool, plays int) bool {
	if len(tokens) == 0 {
		return true
	}
	if len(ascii) == len(tokens) {
		for i := range tokens {
			if !tokens[i].matches(t, ascii[i], plays) {
				return false
			}
		}
		return true
	}
	for _, tok := range tokens {
		if !tok.matches(t, IsASCII(tok.Term), plays) {
			return false
		}
	}
	return true
}

// TokenASCIIFlags precomputes IsASCII for every token term once per scan.
func TokenASCIIFlags(tokens []SearchToken) []bool {
	if len(tokens) == 0 {
		return nil
	}
	flags := make([]bool, len(tokens))
	for i, tok := range tokens {
		flags[i] = IsASCII(tok.Term)
	}
	return flags
}

// MatchSubstringTerms reports whether any of fields contains every token term
// of raw as a case-insensitive substring.  raw is tokenised with the shared
// search rules: whitespace separates AND-ed tokens, double quotes keep a
// phrase as one term, and a recognised field prefix (s:, a:, t:, f:, g:, y:)
// is stripped so only the stem is matched.  A blank query matches everything.
func MatchSubstringTerms(fields []string, raw string) bool {
	return SearchTermsMatch(fields, TokenizeSearch(raw))
}

// SearchTermsMatch reports whether any of fields contains every token term
// of a parsed query as a case-insensitive substring.  Positive tokens must
// match at least one field; negated tokens must match none of them.  An empty
// token list matches everything.
func SearchTermsMatch(fields []string, tokens []SearchToken) bool {
	if len(tokens) == 0 {
		return true
	}
	for _, tok := range tokens {
		term := tok.Term
		if term == "" {
			continue
		}
		ascii := IsASCII(term)
		hit := false
		for _, f := range fields {
			if ContainsFoldPre(f, term, ascii) {
				hit = true
				break
			}
		}
		if hit == tok.Negated {
			return false
		}
	}
	return true
}

// QueryHasPlayCount reports whether raw contains a k: play-count token.
func QueryHasPlayCount(raw string) bool {
	for _, tok := range TokenizeSearch(raw) {
		if tok.Field == SearchFieldPlayCount {
			return true
		}
	}
	return false
}

// MatchTrackQuery reports whether t matches the raw search query using the
// shared search semantics (field prefixes plus the default title / artist /
// album-artist / album match, AND-ed across whitespace-separated tokens).
// Without play statistics k: play-count tokens see zero plays; use
// MatchTrackQueryPlays instead.
func MatchTrackQuery(t Track, raw string) bool {
	return MatchTrackQueryPlays(t, raw, 0)
}

// MatchTrackQueryPlays is MatchTrackQuery with t's cumulative play count
// supplied for k: tokens.
func MatchTrackQueryPlays(t Track, raw string, plays int) bool {
	tokens := TokenizeSearch(raw)
	if len(tokens) == 0 {
		return true
	}
	return TrackMatchesTokensPlays(t, tokens, TokenASCIIFlags(tokens), plays)
}
