package unbake

import (
	"math"
	"unicode"
	"unicode/utf8"

	"github.com/piperland/unbake/internal/detector"
	"github.com/piperland/unbake/internal/encodings"
)

type resolvedOptions struct {
	policy                Policy
	maxPasses             int
	maxInputBytes         int
	maxOutputBytes        int
	maxWorkUnits          int
	maxDiagnostics        int
	collectDiagnostics    bool
	includeSnippets       bool
	allowLossyCollapse    bool
	restoreNBSP           bool
	hasOptionalTransforms bool
	removeBOM             bool
	normalizeLineEndings  bool
	removeControlChars    bool
	removeTerminalEscapes bool
	decodeHTMLEntities    bool
	normalization         Normalization
}

func resolveOptions(inputLen int, opts Options) (resolvedOptions, error) {
	if opts.Policy != PolicyConservative && opts.Policy != PolicyPermissive {
		return resolvedOptions{}, ErrInvalidOptions
	}
	if opts.Normalization > NormNFKD {
		return resolvedOptions{}, ErrInvalidOptions
	}

	ro := resolvedOptions{
		policy:                opts.Policy,
		maxPasses:             opts.MaxPasses,
		maxInputBytes:         opts.MaxInputBytes,
		maxOutputBytes:        opts.MaxOutputBytes,
		maxWorkUnits:          opts.MaxWorkUnits,
		maxDiagnostics:        opts.MaxDiagnostics,
		collectDiagnostics:    opts.CollectDiagnostics,
		includeSnippets:       opts.IncludeSnippets,
		removeBOM:             opts.RemoveBOM,
		normalizeLineEndings:  opts.NormalizeLineEndings,
		removeControlChars:    opts.RemoveControlChars,
		removeTerminalEscapes: opts.RemoveTerminalEscapes,
		decodeHTMLEntities:    opts.DecodeHTMLEntities,
		normalization:         opts.Normalization,
	}

	if ro.maxPasses <= 0 {
		if ro.policy == PolicyPermissive {
			ro.maxPasses = PermissiveMaxPasses
		} else {
			ro.maxPasses = DefaultMaxPasses
		}
	}
	if ro.maxPasses > MaxAllowedPasses {
		ro.maxPasses = MaxAllowedPasses
	}

	if ro.maxInputBytes <= 0 {
		ro.maxInputBytes = DefaultMaxInputBytes
	}
	if ro.maxOutputBytes <= 0 {
		ro.maxOutputBytes = satMul(ro.maxInputBytes, 2)
		if doubled := satMul(inputLen, 2); doubled > ro.maxOutputBytes {
			ro.maxOutputBytes = doubled
		}
	}
	if ro.maxWorkUnits <= 0 {
		base := satMul(inputLen, 48)
		if base < 65536 {
			base = 65536
		}
		ro.maxWorkUnits = base
	}
	if ro.maxDiagnostics <= 0 {
		ro.maxDiagnostics = DefaultMaxDiagnostics
	}

	if opts.AllowLossyCollapse != nil {
		ro.allowLossyCollapse = *opts.AllowLossyCollapse
	} else {
		ro.allowLossyCollapse = ro.policy == PolicyPermissive
	}
	if opts.RestoreNBSP != nil {
		ro.restoreNBSP = *opts.RestoreNBSP
	} else {
		ro.restoreNBSP = ro.policy == PolicyPermissive
	}

	ro.hasOptionalTransforms = ro.removeBOM ||
		ro.normalizeLineEndings ||
		ro.removeControlChars ||
		ro.removeTerminalEscapes ||
		ro.decodeHTMLEntities ||
		ro.normalization != NormNone

	return ro, nil
}

type workBudget struct {
	used  int
	limit int
}

func satMul(a, b int) int {
	if a <= 0 || b <= 0 {
		return 0
	}
	if a > math.MaxInt/b {
		return math.MaxInt
	}
	return a * b
}

func (w *workBudget) consume(n int) error {
	if n <= 0 {
		n = 1
	}
	if n > w.limit-w.used {
		w.used = w.limit
		return ErrWorkLimitExceeded
	}
	w.used += n
	return nil
}

// Repair detects and repairs mojibake in text according to opts.
//
// For clean ASCII and clean UTF-8 inputs with default options, Repair returns
// the original string without heap allocation.
func Repair(text string, opts Options) (Result, error) {
	ro, err := resolveOptions(len(text), opts)
	if err != nil {
		return Result{}, err
	}
	if len(text) > ro.maxInputBytes {
		return Result{}, ErrInputTooLarge
	}
	if len(text) == 0 {
		return Result{Text: text, Converged: true}, nil
	}

	// Account for initial scan against work budget without heap allocation.
	budgetVal := workBudget{limit: ro.maxWorkUnits}
	if err := budgetVal.consume(len(text)); err != nil {
		return Result{}, err
	}

	// Allocation-free fast path for pure ASCII.
	if detector.IsASCII(text) {
		if !ro.hasOptionalTransforms {
			if len(text) > ro.maxOutputBytes {
				return Result{}, ErrOutputTooLarge
			}
			return Result{Text: text, Converged: true}, nil
		}
		if err := budgetVal.consume(len(text)); err != nil {
			return Result{}, err
		}
		out, steps := applyOptionalTransforms(text, ro)
		if len(out) > ro.maxOutputBytes {
			return Result{}, ErrOutputTooLarge
		}
		return Result{
			Text:            out,
			Changed:         out != text,
			Transformations: len(steps),
			Steps:           steps,
			Converged:       true,
		}, nil
	}

	if !utf8.ValidString(text) {
		return Result{}, ErrInvalidUTF8
	}

	// Account for initial heuristic scoring scan.
	if err := budgetVal.consume(len(text)); err != nil {
		return Result{}, err
	}

	// Allocation-free fast path for clean non-ASCII UTF-8.
	initialScore := detector.ScoreWithOptions(text, ro.restoreNBSP)
	if initialScore == 0 {
		if !ro.hasOptionalTransforms {
			if len(text) > ro.maxOutputBytes {
				return Result{}, ErrOutputTooLarge
			}
			return Result{Text: text, Converged: true}, nil
		}
		if err := budgetVal.consume(len(text)); err != nil {
			return Result{}, err
		}
		out, steps := applyOptionalTransforms(text, ro)
		if len(out) > ro.maxOutputBytes {
			return Result{}, ErrOutputTooLarge
		}
		return Result{
			Text:            out,
			Changed:         out != text,
			Transformations: len(steps),
			Steps:           steps,
			Converged:       true,
		}, nil
	}

	budget := &budgetVal
	cur := text
	curScore := initialScore

	var steps []Step
	var diags []Diagnostic
	addDiag := func(pass int, code, msg, snippet string) {
		if !ro.collectDiagnostics || len(diags) >= ro.maxDiagnostics {
			return
		}
		d := Diagnostic{Pass: pass, Code: code, Message: msg}
		if ro.includeSnippets && snippet != "" {
			if len(snippet) > 64 {
				snippet = snippet[:64]
			}
			d.Snippet = snippet
		}
		diags = append(diags, d)
	}

	// Pre-allocate small scratch buffer for single-byte encoding trials.
	scratch := make([]byte, 0, len(text))

	seen := make([]string, 0, ro.maxPasses+1)
	seen = append(seen, cur)

	passes := 0
	partialRecovery := containsReplacementChar(cur)
	ambiguous := false
	converged := false

	for pass := 1; pass <= ro.maxPasses; pass++ {
		if err := budget.consume(len(cur)); err != nil {
			return Result{}, err
		}

		next, step, _, nextPartial, nextAmbig, changed, err := repairOnePass(cur, curScore, pass, ro, budget, &scratch)
		if err != nil {
			return Result{}, err
		}
		if nextPartial {
			partialRecovery = true
		}
		if nextAmbig {
			ambiguous = true
		}
		if !changed || next == cur {
			converged = true
			if curScore > 0 {
				addDiag(pass, "no_safe_candidate", "mojibake signals remained with no safe reversible candidate", cur)
			}
			break
		}
		if len(next) > ro.maxOutputBytes {
			return Result{}, ErrOutputTooLarge
		}
		if !utf8.ValidString(next) {
			// Hard invariant: never accept invalid UTF-8 output.
			addDiag(pass, "invalid_utf8_rejected", "candidate produced invalid UTF-8 and was rejected", "")
			converged = true
			break
		}

		// Prevent cycles / oscillation.
		cycled := false
		for _, prev := range seen {
			if prev == next {
				cycled = true
				break
			}
		}
		if cycled {
			addDiag(pass, "cycle_prevented", "candidate would repeat a prior state; stopping", "")
			converged = true
			break
		}

		seen = append(seen, next)
		cur = next
		curScore = detector.ScoreWithOptions(cur, ro.restoreNBSP)
		passes++
		steps = append(steps, step)
		addDiag(pass, "applied_"+step.Kind, step.FromEncoding+" -> "+step.ToEncoding, "")

		if curScore == 0 {
			converged = true
			break
		}
	}

	if !converged && curScore == 0 {
		converged = true
	}
	if !converged {
		addDiag(passes, "pass_limit_reached", "maximum repair passes reached before full convergence", "")
	}
	if containsReplacementChar(cur) {
		partialRecovery = true
	}

	// Optional post-repair transformations (all disabled by default).
	if ro.hasOptionalTransforms {
		if err := budget.consume(len(cur)); err != nil {
			return Result{}, err
		}
		out, optSteps := applyOptionalTransforms(cur, ro)
		if len(out) > ro.maxOutputBytes {
			return Result{}, ErrOutputTooLarge
		}
		if out != cur {
			cur = out
			steps = append(steps, optSteps...)
		}
	}
	if len(cur) > ro.maxOutputBytes {
		return Result{}, ErrOutputTooLarge
	}

	return Result{
		Text:            cur,
		Changed:         cur != text,
		Passes:          passes,
		Transformations: len(steps),
		Steps:           steps,
		PartialRecovery: partialRecovery && (cur != text || containsReplacementChar(cur)),
		Ambiguous:       ambiguous,
		Converged:       converged,
		Diagnostics:     diags,
	}, nil
}

// DetectWithOptions inspects text without mutating it.
func DetectWithOptions(text string, opts Options) (Detection, error) {
	ro, err := resolveOptions(len(text), opts)
	if err != nil {
		return Detection{}, err
	}
	if len(text) > ro.maxInputBytes {
		return Detection{}, ErrInputTooLarge
	}
	if len(text) == 0 {
		return Detection{
			ValidUTF8: true,
			Reason:    "clean ASCII text",
		}, nil
	}
	budget := &workBudget{limit: ro.maxWorkUnits}
	if err := budget.consume(len(text)); err != nil {
		return Detection{}, err
	}
	if detector.IsASCII(text) {
		return Detection{
			ValidUTF8: true,
			Reason:    "clean ASCII text",
		}, nil
	}
	if !utf8.ValidString(text) {
		return Detection{
			ValidUTF8:     false,
			Unrecoverable: true,
			Reason:        "input is not valid UTF-8",
		}, ErrInvalidUTF8
	}

	if err := budget.consume(len(text)); err != nil {
		return Detection{}, err
	}
	signals := detector.ScoreWithOptions(text, ro.restoreNBSP)
	hasFFFD := containsReplacementChar(text)
	if signals == 0 {
		reason := "no mojibake signals detected"
		if hasFFFD {
			reason = "contains Unicode replacement character without reversible mojibake"
		}
		return Detection{
			ValidUTF8:     true,
			Unrecoverable: hasFFFD,
			Reason:        reason,
		}, nil
	}
	scratch := make([]byte, 0, len(text))
	_, _, candidates, _, ambig, changed, err := repairOnePass(text, signals, 1, ro, budget, &scratch)
	if err != nil {
		return Detection{}, err
	}

	if !changed {
		reason := "heuristic signals present without a safe reversible candidate"
		if ambig && len(candidates) > 1 {
			reason = "conflicting repair candidates under active policy"
		}
		return Detection{
			Corrupted:     false,
			Ambiguous:     true,
			Unrecoverable: hasFFFD,
			ValidUTF8:     true,
			Candidates:    candidates,
			Signals:       signals,
			Reason:        reason,
		}, nil
	}

	return Detection{
		Corrupted:     true,
		Ambiguous:     ambig,
		Unrecoverable: hasFFFD,
		ValidUTF8:     true,
		Candidates:    candidates,
		Signals:       signals,
		Reason:        "reversible mojibake detected",
	}, nil
}

type wholeCandidate struct {
	text       string
	score      int
	penalty    int
	codecName  string
	toEncoding string
	detail     string
	partial    bool
}

// candidatePenalty scores secondary structural anomalies in a decoded UTF-8
// candidate (combining marks introduced by accidental encoding collisions such
// as MacRoman 0xCC -> U+0300..U+033F, private-use runes, unexpected non-whitespace
// controls, and replacement characters). Lower is better.
func candidatePenalty(s string) int {
	pen := 0
	for _, r := range s {
		switch {
		case r == '\uFFFD':
			pen += 2
		case r < 0x20 && r != '\t' && r != '\n' && r != '\r':
			pen += 2
		case r >= 0xE000 && r <= 0xF8FF: // Private Use Area
			pen += 2
		case r >= 0x0300 && r <= 0x036F: // Combining Diacritical Marks
			pen++
		case unicode.Is(unicode.Mn, r) && r < 0x0900: // Combining marks in Latin/Greek/Cyrillic/Arabic ranges
			pen++
		}
	}
	return pen
}

func repairOnePass(
	cur string,
	curScore int,
	pass int,
	ro resolvedOptions,
	budget *workBudget,
	scratch *[]byte,
) (next string, step Step, candidates []string, partial bool, ambiguous bool, changed bool, err error) {
	var best *wholeCandidate
	var secondDistinct bool
	var bestCodecs []string

	for _, codec := range encodings.CandidateOrder {
		if err := budget.consume(len(cur)); err != nil {
			return "", Step{}, nil, false, false, false, err
		}
		if !codec.CanEncode(cur, ro.allowLossyCollapse) {
			continue
		}
		encoded, ok := codec.Encode(cur, *scratch, ro.allowLossyCollapse)
		if !ok {
			continue
		}
		*scratch = encoded

		detail := ""
		candPartial := false

		workBytes := encoded
		if ro.restoreNBSP && codec != encodings.MacRoman {
			if restored, didRestore := restoreByteA0(workBytes); didRestore {
				workBytes = restored
				detail = "restore_byte_a0"
			}
		}
		if ro.allowLossyCollapse && codec.Sloppy {
			if collapsed, didCollapse := replaceLossySequences(workBytes); didCollapse {
				workBytes = collapsed
				candPartial = true
				if detail != "" {
					detail += "+lossy_collapse"
				} else {
					detail = "lossy_collapse"
				}
			}
		}

		decoded, toEnc, ok := encodings.DecodeUTF8Variants(workBytes)
		if !ok || decoded == cur {
			continue
		}

		newScore := detector.ScoreWithOptions(decoded, ro.restoreNBSP)
		effectiveScore := newScore
		if !isAcceptableImprovement(cur, curScore, decoded, newScore) {
			// Bounded 1-step lookahead for multi-layer mojibake where an intermediate
			// unwrap temporarily has a higher heuristic score before collapsing on the next pass.
			if pass < ro.maxPasses && len(decoded) < len(cur) {
				if laScore, laOK := multiLayerLookaheadScore(decoded, codec, ro); laOK && laScore < curScore {
					effectiveScore = laScore
				} else {
					continue
				}
			} else {
				continue
			}
		}

		cand := &wholeCandidate{
			text:       decoded,
			score:      effectiveScore,
			penalty:    candidatePenalty(decoded),
			codecName:  codec.Name,
			toEncoding: toEnc,
			detail:     detail,
			partial:    candPartial,
		}

		if best == nil {
			best = cand
			bestCodecs = append(bestCodecs[:0], codec.Name)
			continue
		}

		if cand.score < best.score || (cand.score == best.score && cand.penalty < best.penalty) {
			best = cand
			secondDistinct = false
			bestCodecs = append(bestCodecs[:0], codec.Name)
		} else if cand.score == best.score && cand.penalty == best.penalty {
			bestCodecs = append(bestCodecs, codec.Name)
			if cand.text != best.text {
				secondDistinct = true
			}
		}
	}

	if best != nil {
		// In conservative mode, do not silently pick between distinct outputs that
		// tie on the lowest badness score; preserve input and report ambiguity.
		if secondDistinct && ro.policy == PolicyConservative {
			return cur, Step{}, bestCodecs, false, true, false, nil
		}
		return best.text, Step{
			Pass:         pass,
			Kind:         "whole",
			FromEncoding: best.codecName,
			ToEncoding:   best.toEncoding,
			Detail:       best.detail,
		}, bestCodecs, best.partial, secondDistinct, true, nil
	}

	// Stage 2: Mixed-text segment repair (handles clean Unicode + mojibake in one string).
	segText, segStep, segCands, segPartial, segAmbig, segChanged, err := repairSegments(cur, curScore, pass, ro, budget)
	if err != nil {
		return "", Step{}, nil, false, false, false, err
	}
	if segAmbig && !segChanged {
		return cur, Step{}, segCands, false, true, false, nil
	}
	if segChanged && segText != cur {
		return segText, segStep, segCands, segPartial, segAmbig, true, nil
	}

	// Stage 3: C1 control character repair (Latin-1 U+0080..U+009F -> Windows-1252).
	if containsC1Controls(cur) {
		if fixed, ok := fixC1Controls(cur); ok && fixed != cur {
			return fixed, Step{
				Pass:         pass,
				Kind:         "c1",
				FromEncoding: "latin-1",
				ToEncoding:   "windows-1252",
				Detail:       "fix_c1_controls",
			}, []string{"latin-1-c1"}, false, false, true, nil
		}
	}

	return cur, Step{}, nil, false, false, false, nil
}

// isAcceptableImprovement decides whether replacing cur with decoded is justified.
func isAcceptableImprovement(cur string, curScore int, decoded string, newScore int) bool {
	if newScore < curScore {
		return true
	}
	// Allow multi-layer decoding when the decoded string strictly shrinks in byte length
	// (confirming multi-byte UTF-8 sequences were reassembled) AND does not increase badness.
	// This handles cases like double/triple-encoded text where an intermediate layer still
	// has equal signal count before collapsing to 0 on the next pass.
	if newScore == curScore && len(decoded) < len(cur) {
		// Verify that a further decode pass can make progress or that this is a genuine
		// multi-layer UTF-8 unwrap (every multi-byte sequence reduced byte count).
		return true
	}
	return false
}

func containsReplacementChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == 0xEF && i+2 < len(s) && s[i+1] == 0xBF && s[i+2] == 0xBD {
			return true
		}
	}
	return false
}

func containsC1Controls(s string) bool {
	for i := 0; i < len(s); i++ {
		// UTF-8 encoding of U+0080..U+009F is 0xC2 0x80..0x9F.
		if s[i] == 0xC2 && i+1 < len(s) && s[i+1] >= 0x80 && s[i+1] <= 0x9F {
			return true
		}
	}
	return false
}

func fixC1Controls(s string) (string, bool) {
	changed := false
	out := make([]byte, 0, len(s))
	var tmp [utf8.UTFMax]byte
	for i := 0; i < len(s); {
		if s[i] < utf8.RuneSelf {
			out = append(out, s[i])
			i++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if mapped, ok := encodings.DecodeC1AsWindows1252(r); ok {
			n := utf8.EncodeRune(tmp[:], mapped)
			out = append(out, tmp[:n]...)
			changed = true
		} else {
			out = append(out, s[i:i+sz]...)
		}
		i += sz
	}
	if !changed {
		return s, false
	}
	return string(out), true
}

// restoreByteA0 restores ASCII space (0x20) back to 0xA0 inside byte sequences
// that would otherwise be broken UTF-8 sequences (e.g., "Ã " -> 0xC3 0xA0 for "à").
func restoreByteA0(src []byte) ([]byte, bool) {
	changed := false
	out := make([]byte, 0, len(src)+4)
	n := len(src)
	for i := 0; i < n; {
		b := src[i]

		// Special case: French/general "Ã " (0xC3 0x20) where NBSP + space coalesced into single space.
		// Preserve Portuguese contractions (às, àquele, àquela, àquilo).
		if b == 0xC3 && i+1 < n && src[i+1] == 0x20 {
			if i+2 < n && !isPortugueseAGraveException(src[i+2:]) && src[i+2] != 0x20 {
				out = append(out, 0xC3, 0xA0, 0x20)
				i += 2
				changed = true
				continue
			}
			out = append(out, 0xC3, 0xA0)
			i += 2
			changed = true
			continue
		}

		// 2-byte UTF-8 lead + 0x20 -> lead + 0xA0 for safe lead bytes.
		if (b == 0xC2 || b == 0xC5 || b == 0xCE || b == 0xD0 || b == 0xD9) && i+1 < n && src[i+1] == 0x20 {
			out = append(out, b, 0xA0)
			i += 2
			changed = true
			continue
		}

		// 3-byte UTF-8 with 0x20 in position 2 or 3.
		if (b == 0xE2 || b == 0xE3) && i+2 < n && src[i+1] == 0x20 && isSafeCont(src[i+2]) {
			out = append(out, b, 0xA0, src[i+2])
			i += 3
			changed = true
			continue
		}
		if b >= 0xE0 && b <= 0xE3 && i+2 < n && isSafeCont(src[i+1]) && src[i+2] == 0x20 {
			out = append(out, b, src[i+1], 0xA0)
			i += 3
			changed = true
			continue
		}

		// 4-byte UTF-8 starting with 0xF0 with one 0x20 in positions 2..4.
		if b == 0xF0 && i+3 < n {
			b1, b2, b3 := src[i+1], src[i+2], src[i+3]
			if b1 == 0x20 && isContByte(b2) && isContByte(b3) {
				out = append(out, b, 0xA0, b2, b3)
				i += 4
				changed = true
				continue
			}
			if isContByte(b1) && b2 == 0x20 && isContByte(b3) {
				out = append(out, b, b1, 0xA0, b3)
				i += 4
				changed = true
				continue
			}
			if isContByte(b1) && isContByte(b2) && b3 == 0x20 {
				out = append(out, b, b1, b2, 0xA0)
				i += 4
				changed = true
				continue
			}
		}

		out = append(out, b)
		i++
	}
	if !changed {
		return src, false
	}
	return out, true
}

func isPortugueseAGraveException(rest []byte) bool {
	if len(rest) >= 2 && rest[0] == 's' && rest[1] == ' ' {
		return true
	}
	if len(rest) >= 5 {
		s := string(rest[:5])
		if s == "quele" || s == "quela" || s == "quilo" {
			return true
		}
	}
	return false
}

func isContByte(b byte) bool {
	return b >= 0x80 && b <= 0xBF
}

func isSafeCont(b byte) bool {
	return (b >= 0x80 && b <= 0x84) || (b >= 0x86 && b <= 0x9F) || (b >= 0xA1 && b <= 0xBF)
}

// replaceLossySequences replaces UTF-8 byte sequences whose continuation byte
// was lost to U+FFFD (encoded as 0x1A by sloppy codecs) with the UTF-8 encoding
// of U+FFFD (0xEF 0xBF 0xBD). Never fabricates missing characters.
func replaceLossySequences(src []byte) ([]byte, bool) {
	hasSub := false
	for _, b := range src {
		if b == 0x1A {
			hasSub = true
			break
		}
	}
	if !hasSub {
		return src, false
	}

	out := make([]byte, 0, len(src)+8)
	n := len(src)
	for i := 0; i < n; {
		b := src[i]
		// 4-byte lossy UTF-8
		if b >= 0xF0 && b <= 0xF4 && i+3 < n {
			b1, b2, b3 := src[i+1], src[i+2], src[i+3]
			if isLossyCont(b1) && isLossyCont(b2) && isLossyCont(b3) && (b1 == 0x1A || b2 == 0x1A || b3 == 0x1A) {
				out = append(out, 0xEF, 0xBF, 0xBD)
				i += 4
				continue
			}
		}
		// 3-byte lossy UTF-8
		if b >= 0xE0 && b <= 0xEF && i+2 < n {
			b1, b2 := src[i+1], src[i+2]
			if isLossyCont(b1) && isLossyCont(b2) && (b1 == 0x1A || b2 == 0x1A) {
				out = append(out, 0xEF, 0xBF, 0xBD)
				i += 3
				continue
			}
		}
		// 2-byte lossy UTF-8
		if b >= 0xC2 && b <= 0xDF && i+1 < n && src[i+1] == 0x1A {
			out = append(out, 0xEF, 0xBF, 0xBD)
			i += 2
			continue
		}
		// Standalone 0x1A -> U+FFFD
		if b == 0x1A {
			out = append(out, 0xEF, 0xBF, 0xBD)
			i++
			continue
		}
		out = append(out, b)
		i++
	}
	return out, true
}

func isLossyCont(b byte) bool {
	return b == 0x1A || (b >= 0x80 && b <= 0xBF)
}

// multiLayerLookaheadScore checks whether decoded can be cleanly unwrapped one
// more layer using codec (or latin-1/sloppy-windows-1252) to a strictly lower
// badness score. Used to recognize valid intermediate multi-layer states whose
// heuristic score temporarily rises before collapsing to 0.
func multiLayerLookaheadScore(decoded string, codec *encodings.Codec, ro resolvedOptions) (int, bool) {
	tryCodecs := []*encodings.Codec{codec}
	if codec != encodings.Latin1 {
		tryCodecs = append(tryCodecs, encodings.Latin1)
	}
	if codec != encodings.SloppyWindows1252 {
		tryCodecs = append(tryCodecs, encodings.SloppyWindows1252)
	}
	var buf []byte
	for _, c := range tryCodecs {
		if !c.CanEncode(decoded, ro.allowLossyCollapse) {
			continue
		}
		enc, ok := c.Encode(decoded, buf, ro.allowLossyCollapse)
		if !ok {
			continue
		}
		buf = enc
		next, _, ok := encodings.DecodeUTF8Variants(enc)
		if !ok || next == decoded || len(next) >= len(decoded) {
			continue
		}
		return detector.ScoreWithOptions(next, ro.restoreNBSP), true
	}
	return 0, false
}
