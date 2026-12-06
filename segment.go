package unbake

import (
	"strings"
	"unicode/utf8"

	"github.com/piperland/unbake/internal/detector"
	"github.com/piperland/unbake/internal/encodings"
)

// repairSegments scans cur for embedded UTF-8 mojibake spans surrounded by
// clean Unicode (or clean legacy-encodable text) and repairs only the corrupted
// spans while preserving every surrounding rune byte-for-byte.
type segCandidate struct {
	text      string
	score     int
	penalty   int
	codecName string
	partial   bool
}

func repairSegments(
	cur string,
	curScore int,
	pass int,
	ro resolvedOptions,
	budget *workBudget,
) (next string, step Step, candidates []string, partial bool, ambiguous bool, changed bool, err error) {
	segCodecs := []*encodings.Codec{
		encodings.SloppyWindows1252,
		encodings.Latin1,
		encodings.SloppyWindows1251,
		encodings.SloppyWindows1250,
		encodings.SloppyWindows1253,
		encodings.SloppyWindows1254,
		encodings.SloppyWindows1257,
		encodings.ISO8859_2,
		encodings.MacRoman,
		encodings.CP437,
	}

	var best *segCandidate
	var secondDistinct bool
	var bestCodecs []string

	for _, codec := range segCodecs {
		if err := budget.consume(len(cur)); err != nil {
			return "", Step{}, nil, false, false, false, err
		}

		candidate, segPartial, didChange := repairSegmentsWithCodec(cur, codec, ro)
		if !didChange || candidate == cur {
			continue
		}
		if len(candidate) > ro.maxOutputBytes {
			return "", Step{}, nil, false, false, false, ErrOutputTooLarge
		}
		if !utf8.ValidString(candidate) {
			continue
		}

		newScore := detector.ScoreWithOptions(candidate, ro.restoreNBSP)
		if !isAcceptableImprovement(cur, curScore, candidate, newScore) {
			continue
		}

		cand := &segCandidate{
			text:      candidate,
			score:     newScore,
			penalty:   candidatePenalty(candidate),
			codecName: codec.Name,
			partial:   segPartial,
		}

		if best == nil {
			best = cand
			bestCodecs = append(bestCodecs[:0], codec.Name)
			continue
		}
		better := cand.score < best.score ||
			(cand.score == best.score && cand.penalty < best.penalty) ||
			(cand.score == best.score && cand.penalty == best.penalty && len(cand.text) < len(best.text))
		if better {
			best = cand
			secondDistinct = false
			bestCodecs = append(bestCodecs[:0], codec.Name)
		} else if cand.score == best.score && cand.penalty == best.penalty && len(cand.text) == len(best.text) {
			bestCodecs = append(bestCodecs, codec.Name)
			if cand.text != best.text {
				secondDistinct = true
			}
		}
	}

	if best == nil {
		return cur, Step{}, nil, false, false, false, nil
	}
	if secondDistinct && ro.policy == PolicyConservative {
		return cur, Step{}, bestCodecs, false, true, false, nil
	}
	detail := ""
	if best.partial {
		detail = "lossy_collapse"
	}
	return best.text, Step{
		Pass:         pass,
		Kind:         "segment",
		FromEncoding: best.codecName,
		ToEncoding:   "utf-8",
		Detail:       detail,
	}, bestCodecs, best.partial, secondDistinct, true, nil
}

// repairSegmentsWithCodec finds maximal contiguous runs of valid UTF-8 byte
// sequences encoded via codec and replaces only those runs that exhibit
// mojibake signals and strictly improve when decoded.
func repairSegmentsWithCodec(s string, codec *encodings.Codec, ro resolvedOptions) (string, bool, bool) {
	var b strings.Builder
	changed := false
	partial := false
	lastCopied := 0
	n := len(s)

	for i := 0; i < n; {
		// Fast skip ASCII bytes.
		if s[i] < utf8.RuneSelf {
			i++
			continue
		}

		// Try to match a maximal contiguous run of valid multi-byte UTF-8 sequences
		// starting at byte offset i when encoded with codec.
		spanEnd, decoded, spanPartial, ok := matchMojibakeSpan(s, i, codec, ro)
		if !ok {
			_, sz := utf8.DecodeRuneInString(s[i:])
			i += sz
			continue
		}

		rawSpan := s[i:spanEnd]

		// Context check: verify the span itself (or with 1-rune left/right context)
		// triggers mojibake badness, and that replacing it lowers badness.
		ctxStart := prevRuneStart(s, i)
		ctxEnd := nextRuneEnd(s, spanEnd)
		rawCtx := s[ctxStart:ctxEnd]
		rawCtxScore := detector.ScoreWithOptions(rawCtx, ro.restoreNBSP)

		if rawCtxScore == 0 {
			i = spanEnd
			continue
		}

		// Construct contextual replacement to verify local badness drops.
		decCtx := s[ctxStart:i] + decoded + s[spanEnd:ctxEnd]
		decCtxScore := detector.ScoreWithOptions(decCtx, ro.restoreNBSP)

		// Accept if local badness strictly drops, OR if multi-layer unwrap shrinks
		// byte length without increasing badness.
		if decCtxScore < rawCtxScore || (decCtxScore == rawCtxScore && len(decoded) < len(rawSpan) && detector.ScoreWithOptions(rawSpan, ro.restoreNBSP) > 0) {
			if !changed {
				b.Grow(len(s))
				changed = true
			}
			b.WriteString(s[lastCopied:i])
			b.WriteString(decoded)
			lastCopied = spanEnd
			if spanPartial {
				partial = true
			}
		}

		i = spanEnd
	}

	if !changed {
		return s, false, false
	}
	b.WriteString(s[lastCopied:])
	return b.String(), partial, true
}

// matchMojibakeSpan attempts to match 1 or more consecutive valid multi-byte
// UTF-8 sequences starting at s[start:] when re-encoded via codec.
func matchMojibakeSpan(s string, start int, codec *encodings.Codec, ro resolvedOptions) (end int, decoded string, partial bool, ok bool) {
	pos := start
	var rawBytes []byte
	var tmp [utf8.UTFMax]byte
	var decBuf []byte
	matchedSeqs := 0

	for pos < len(s) {
		if s[pos] < utf8.RuneSelf {
			break
		}
		r0, sz0 := utf8.DecodeRuneInString(s[pos:])
		if r0 == utf8.RuneError && sz0 == 1 {
			break
		}
		b0, encOK := codec.EncodeRune(r0)
		if !encOK {
			break
		}

		// Determine expected UTF-8 sequence length from lead byte b0.
		seqLen := utf8LeadLen(b0)
		if seqLen == 0 {
			break
		}

		// Collect remaining seqLen-1 runes and encode them in codec.
		seqEnd := pos + sz0
		var seq [4]byte
		seq[0] = b0
		validSeq := true
		hasLossy := false

		for k := 1; k < seqLen; k++ {
			if seqEnd >= len(s) {
				validSeq = false
				break
			}
			rk, szk := utf8.DecodeRuneInString(s[seqEnd:])
			if rk == utf8.RuneError && szk == 1 {
				validSeq = false
				break
			}
			if rk == '\uFFFD' && ro.allowLossyCollapse && codec.Sloppy {
				seq[k] = 0x1A
				hasLossy = true
				seqEnd += szk
				continue
			}
			bk, okk := codec.EncodeRune(rk)
			if !okk {
				validSeq = false
				break
			}
			if !isContByte(bk) {
				// Allow space-for-NBSP (0x20 -> 0xA0) for safe 2-byte/3-byte mojibake sequences
				// when ro.restoreNBSP is enabled and codec != MacRoman.
				if ro.restoreNBSP && codec != encodings.MacRoman && bk == 0x20 && canRestoreSpaceInSeq(b0, seqLen, k) {
					seq[k] = 0xA0
					seqEnd += szk
					continue
				}
				validSeq = false
				break
			}
			seq[k] = bk
			seqEnd += szk
		}

		if !validSeq {
			break
		}

		if hasLossy {
			// Lossy collapse: emit single U+FFFD, never fabricate missing bytes.
			decBuf = append(decBuf, 0xEF, 0xBF, 0xBD)
			partial = true
			matchedSeqs++
			pos = seqEnd
			continue
		}

		// Decode the seqLen bytes as UTF-8.
		rDec, rSz := utf8.DecodeRune(seq[:seqLen])
		if rDec == utf8.RuneError && rSz == 1 {
			// Check for CESU-8 surrogate pair (two consecutive 3-byte sequences).
			if b0 == 0xED && seq[1] >= 0xA0 && seq[1] <= 0xAF && seqLen == 3 {
				if cesuEnd, cesuRune, cesuOK := matchCESU8LowSurrogate(s, seqEnd, seq[:3], codec); cesuOK {
					n := utf8.EncodeRune(tmp[:], cesuRune)
					decBuf = append(decBuf, tmp[:n]...)
					matchedSeqs++
					pos = cesuEnd
					continue
				}
			}
			break
		}
		if rSz != seqLen {
			break
		}

		rawBytes = append(rawBytes, seq[:seqLen]...)
		n := utf8.EncodeRune(tmp[:], rDec)
		decBuf = append(decBuf, tmp[:n]...)
		matchedSeqs++
		pos = seqEnd
	}

	if matchedSeqs == 0 {
		return start, "", false, false
	}
	_ = rawBytes
	return pos, string(decBuf), partial, true
}

func matchCESU8LowSurrogate(s string, pos int, hiBytes []byte, codec *encodings.Codec) (int, rune, bool) {
	var loBytes [3]byte
	cur := pos
	for k := 0; k < 3; k++ {
		if cur >= len(s) {
			return pos, 0, false
		}
		r, sz := utf8.DecodeRuneInString(s[cur:])
		if r == utf8.RuneError && sz == 1 {
			return pos, 0, false
		}
		b, ok := codec.EncodeRune(r)
		if !ok {
			return pos, 0, false
		}
		loBytes[k] = b
		cur += sz
	}
	if loBytes[0] != 0xED || loBytes[1] < 0xB0 || loBytes[1] > 0xBF || !isContByte(loBytes[2]) {
		return pos, 0, false
	}
	var pair [6]byte
	copy(pair[:3], hiBytes)
	copy(pair[3:], loBytes[:])
	dec, _, ok := encodings.DecodeUTF8Variants(pair[:])
	if !ok {
		return pos, 0, false
	}
	r, _ := utf8.DecodeRuneInString(dec)
	return cur, r, true
}

func utf8LeadLen(b byte) int {
	switch {
	case b >= 0xC2 && b <= 0xDF:
		return 2
	case b >= 0xE0 && b <= 0xEF:
		return 3
	case b >= 0xF0 && b <= 0xF4:
		return 4
	default:
		return 0
	}
}

func canRestoreSpaceInSeq(lead byte, seqLen, pos int) bool {
	if seqLen == 2 && pos == 1 {
		return lead == 0xC2 || lead == 0xC3 || lead == 0xC5 || lead == 0xCE || lead == 0xD0 || lead == 0xD9
	}
	if seqLen == 3 {
		if pos == 1 {
			return lead == 0xE2 || lead == 0xE3
		}
		if pos == 2 {
			return lead >= 0xE0 && lead <= 0xE3
		}
	}
	return false
}

func prevRuneStart(s string, idx int) int {
	if idx <= 0 {
		return 0
	}
	_, sz := utf8.DecodeLastRuneInString(s[:idx])
	return idx - sz
}

func nextRuneEnd(s string, idx int) int {
	if idx >= len(s) {
		return len(s)
	}
	_, sz := utf8.DecodeRuneInString(s[idx:])
	return idx + sz
}
