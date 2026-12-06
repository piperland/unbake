package unbake_test

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"github.com/piperland/unbake"
	"github.com/piperland/unbake/internal/encodings"
)

type evalMetrics struct {
	CleanPreserved     int
	CleanModified      int
	CorruptedExact     int
	CorruptedUnchanged int
	CorruptedPartial   int
	CorruptedWrong     int
	Errors             int
}

func (m evalMetrics) cleanTotal() int {
	return m.CleanPreserved + m.CleanModified + m.Errors
}

func (m evalMetrics) corruptedTotal() int {
	return m.CorruptedExact + m.CorruptedUnchanged + m.CorruptedPartial + m.CorruptedWrong + m.Errors
}

func (m evalMetrics) logSummary(t *testing.T, label string) {
	t.Helper()
	ct := m.cleanTotal()
	bt := m.corruptedTotal()
	if ct > 0 {
		pres := float64(m.CleanPreserved) / float64(ct) * 100
		fpr := float64(m.CleanModified) / float64(ct) * 100
		t.Logf("[%s] Clean (%d): preserved=%d (%.4f%%), modified/FP=%d (%.4f%%), errors=%d",
			label, ct, m.CleanPreserved, pres, m.CleanModified, fpr, m.Errors)
	}
	if bt > 0 {
		exact := float64(m.CorruptedExact) / float64(bt) * 100
		// Precision over all mutated outputs: exact / (exact + wrong + partial + cleanModified)
		mutated := m.CorruptedExact + m.CorruptedWrong + m.CorruptedPartial + m.CleanModified
		prec := 0.0
		if mutated > 0 {
			prec = float64(m.CorruptedExact) / float64(mutated) * 100
		}
		t.Logf("[%s] Corrupted (%d): exact=%d (%.2f%%), unchanged=%d, partial=%d, wrong=%d, errors=%d | exact-precision=%.2f%%",
			label, bt, m.CorruptedExact, exact, m.CorruptedUnchanged, m.CorruptedPartial, m.CorruptedWrong, m.Errors, prec)
	}
}

type udhrRow struct {
	code string
	lang string
	text string
}

func loadIndependentUDHR(t *testing.T) []udhrRow {
	t.Helper()
	return loadUDHRFromPath(t, "testdata/independent_udhr.tsv")
}

func loadUDHRFromPath(t *testing.T, path string) []udhrRow {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open %s: %v", path, err)
	}
	defer f.Close()

	var rows []udhrRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), "\t", 3)
		if len(parts) != 3 {
			continue
		}
		rows = append(rows, udhrRow{code: parts[0], lang: parts[1], text: parts[2]})
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan error: %v", err)
	}
	return rows
}

// isJustifiedSubtokenPartial reports whether actualTok is a justified partial
// repair of corrTok toward origTok: every rune of actualTok must come in order
// from aligned spans of origTok or corrTok (no fabricated or misdecoded runes),
// and actualTok must differ from both origTok and corrTok while sharing a
// strictly longer common prefix+suffix with origTok than corrTok does.
func isJustifiedSubtokenPartial(origTok, corrTok, actualTok string) bool {
	if actualTok == origTok || actualTok == corrTok {
		return false
	}
	or := []rune(origTok)
	cr := []rune(corrTok)
	ar := []rune(actualTok)
	if len(ar) == 0 {
		return false
	}

	// Verify actualTok is an ordered interleaving of contiguous spans from
	// origTok and corrTok where each span is taken from the corresponding
	// region (checked by 3-way monotonic rune alignment: each rune of ar must
	// match or[i] or cr[j] while advancing monotonically).
	// To keep bounds small on long tokens, strip shared prefix/suffix with both first.
	// Check that every rune of ar exists in or ∪ cr and ar can be formed by
	// choosing segments from or (repaired) and cr (unrepaired) in order.
	const maxLen = 256
	if len(or) > maxLen || len(cr) > maxLen || len(ar) > maxLen {
		return false
	}

	// DP over (k in ar): reachable pairs (i in or, j in cr) are tracked via
	// matching ar[k] against or[i] (advancing i) or cr[j] (advancing j),
	// allowing skipping the replaced counterpart in the other string only at
	// synchronized anchors (runes shared by or and cr).
	// Simpler, exact span decomposition: split origTok and corrTok at all
	// shared ASCII/punctuation anchor bytes, or check segment-by-segment.
	origPieces, corrPieces, ok := alignByAnchors(or, cr)
	if !ok {
		return false
	}
	// Every aligned chunk must appear in actualTok as either origPieces[p] or corrPieces[p].
	pos := 0
	repairedChunks := 0
	for p := range origPieces {
		op := origPieces[p]
		cp := corrPieces[p]
		if hasRunePrefix(ar[pos:], op) && (!hasRunePrefix(ar[pos:], cp) || len(op) >= len(cp)) {
			if !runesEqual(op, cp) {
				repairedChunks++
			}
			pos += len(op)
		} else if hasRunePrefix(ar[pos:], cp) {
			pos += len(cp)
		} else {
			return false
		}
	}
	return pos == len(ar) && repairedChunks > 0
}

// alignByAnchors aligns orig and corr into parallel chunks separated by
// shared ASCII runes (0x00..0x7F), which are invariant under single-byte
// UTF-8 mojibake codecs.
func alignByAnchors(or, cr []rune) ([][]rune, [][]rune, bool) {
	var origChunks, corrChunks [][]rune
	oi, ci := 0, 0
	for oi < len(or) || ci < len(cr) {
		if oi < len(or) && ci < len(cr) && or[oi] < 0x80 && or[oi] == cr[ci] {
			origChunks = append(origChunks, or[oi:oi+1])
			corrChunks = append(corrChunks, cr[ci:ci+1])
			oi++
			ci++
			continue
		}
		oStart, cStart := oi, ci
		for oi < len(or) && or[oi] >= 0x80 {
			oi++
		}
		for ci < len(cr) && cr[ci] >= 0x80 {
			ci++
		}
		if oi == oStart && ci == cStart {
			return nil, nil, false
		}
		origChunks = append(origChunks, or[oStart:oi])
		corrChunks = append(corrChunks, cr[cStart:ci])
	}
	return origChunks, corrChunks, true
}

func hasRunePrefix(s, pref []rune) bool {
	if len(s) < len(pref) {
		return false
	}
	for i := range pref {
		if s[i] != pref[i] {
			return false
		}
	}
	return true
}

func runesEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// isJustifiedPartialRecovery verifies that actual preserves any unaffected
// cleanPrefix verbatim and that every space-delimited token in the remainder
// is either an exact recovery of orig, an unchanged preservation of corrupted,
// or a justified sub-token partial recovery, with at least one token improved.
func isJustifiedPartialRecovery(orig, corrupted, actual, cleanPrefix string) bool {
	origRest := orig
	corrRest := corrupted
	actRest := actual

	if cleanPrefix != "" {
		if !strings.HasPrefix(actual, cleanPrefix) {
			return false
		}
		origRest = strings.TrimPrefix(orig, cleanPrefix)
		corrRest = strings.TrimPrefix(corrupted, cleanPrefix)
		actRest = strings.TrimPrefix(actual, cleanPrefix)
	}

	origToks := strings.Split(origRest, " ")
	corrToks := strings.Split(corrRest, " ")
	actToks := strings.Split(actRest, " ")
	if len(actToks) != len(origToks) || len(actToks) != len(corrToks) {
		return false
	}

	improved := 0
	for i := range actToks {
		switch {
		case actToks[i] == origToks[i]:
			if actToks[i] != corrToks[i] {
				improved++
			}
		case actToks[i] == corrToks[i]:
			// Unchanged corrupted token preserved safely.
		case isJustifiedSubtokenPartial(origToks[i], corrToks[i], actToks[i]):
			improved++
		default:
			return false
		}
	}
	return improved > 0
}

func classifyCorruptedOutcome(m *evalMetrics, orig, corrupted string, res unbake.Result, err error, mixedCleanPrefix string) string {
	if err != nil {
		m.Errors++
		return "error"
	}
	if res.Text == orig {
		m.CorruptedExact++
		return "exact"
	}
	if res.Text == corrupted {
		m.CorruptedUnchanged++
		return "unchanged"
	}
	if isJustifiedPartialRecovery(orig, corrupted, res.Text, mixedCleanPrefix) {
		m.CorruptedPartial++
		return "partial"
	}
	m.CorruptedWrong++
	return "wrong"
}

// TestIndependentUDHREvaluation evaluates Unbake on the 140-paragraph
// independently sourced public-domain UDHR corpus across 28 languages
// (clean preservation, single-layer corruption, multi-layer corruption,
// and mixed-script corruption) with strict 7-category accuracy accounting.
// Note: edge cases from this UDHR corpus informed detector tuning during
// development, so it serves as an independent-source evaluation and
// regression benchmark rather than a strictly unseen held-out set.
func TestIndependentUDHREvaluation(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping independent UDHR evaluation in -short mode")
	}

	rows := loadIndependentUDHR(t)
	if len(rows) < 100 {
		t.Fatalf("expected >= 100 distinct UDHR texts, got %d", len(rows))
	}

	opts := unbake.DefaultOptions()

	// 1. Clean preservation across all 140 distinct public-domain texts.
	var cleanM evalMetrics
	var fpExamples []string
	for _, r := range rows {
		res, err := unbake.Repair(r.text, opts)
		if err != nil {
			cleanM.Errors++
			continue
		}
		if res.Text == r.text {
			cleanM.CleanPreserved++
		} else {
			cleanM.CleanModified++
			if len(fpExamples) < 15 {
				fpExamples = append(fpExamples, r.lang+": "+r.text+" => "+res.Text)
			}
		}
	}
	cleanM.logSummary(t, "Independent-UDHR-Clean")
	if len(fpExamples) > 0 {
		t.Logf("Clean FP examples:\n  %s", strings.Join(fpExamples, "\n  "))
	}
	if cleanM.Errors > 0 {
		t.Errorf("independent clean evaluation encountered %d unexpected errors", cleanM.Errors)
	}
	cleanRate := float64(cleanM.CleanPreserved) / float64(cleanM.cleanTotal()) * 100
	if cleanRate < 99.9 || cleanM.CleanModified > 0 {
		t.Errorf("independent clean preservation %.4f%% below gate (FP=%d, errors=%d)", cleanRate, cleanM.CleanModified, cleanM.Errors)
	}

	// 2. Single-layer corruption across 8 codecs on genuinely distinct non-ASCII UDHR texts.
	singleCodecs := []*encodings.Codec{
		encodings.Latin1,
		encodings.SloppyWindows1252,
		encodings.SloppyWindows1251,
		encodings.SloppyWindows1250,
		encodings.SloppyWindows1253,
		encodings.SloppyWindows1254,
		encodings.MacRoman,
		encodings.CP437,
	}

	var singleAll evalMetrics
	var wrongExamples []string
	for _, codec := range singleCodecs {
		var cm evalMetrics
		for _, r := range rows {
			corrupted, ok := corruptWithCodec(r.text, codec)
			if !ok || corrupted == r.text {
				continue
			}
			res, err := unbake.Repair(corrupted, opts)
			kind := classifyCorruptedOutcome(&cm, r.text, corrupted, res, err, "")
			if kind == "wrong" && len(wrongExamples) < 10 {
				wrongExamples = append(wrongExamples, codec.Name+"/"+r.lang+": orig="+truncate(r.text, 60)+" got="+truncate(res.Text, 60))
			}
		}
		cm.logSummary(t, "Independent-Single/"+codec.Name)
		singleAll.CorruptedExact += cm.CorruptedExact
		singleAll.CorruptedUnchanged += cm.CorruptedUnchanged
		singleAll.CorruptedPartial += cm.CorruptedPartial
		singleAll.CorruptedWrong += cm.CorruptedWrong
		singleAll.Errors += cm.Errors
	}
	singleAll.logSummary(t, "Independent-Single-ALL")
	if len(wrongExamples) > 0 {
		t.Logf("Wrong-mutation examples:\n  %s", strings.Join(wrongExamples, "\n  "))
	}

	// 3. Multi-layer corruption (2x and 3x Latin-1 / SloppyWindows1252) on distinct UDHR texts.
	var multiM evalMetrics
	var multiWrongExamples []string
	for _, codec := range []*encodings.Codec{encodings.Latin1, encodings.SloppyWindows1252} {
		for _, depth := range []int{2, 3} {
			for _, r := range rows {
				corrupted := r.text
				ok := true
				for d := 0; d < depth; d++ {
					corrupted, ok = corruptWithCodec(corrupted, codec)
					if !ok {
						break
					}
				}
				if !ok || corrupted == r.text {
					continue
				}
				res, err := unbake.Repair(corrupted, opts)
				kind := classifyCorruptedOutcome(&multiM, r.text, corrupted, res, err, "")
				if kind == "wrong" && len(multiWrongExamples) < 10 {
					multiWrongExamples = append(multiWrongExamples, codec.Name+"/"+r.lang+": orig="+truncate(r.text, 60)+" got="+truncate(res.Text, 60))
				}
			}
		}
	}
	multiM.logSummary(t, "Independent-MultiLayer")
	if len(multiWrongExamples) > 0 {
		t.Logf("Multi-layer wrong-mutation examples:\n  %s", strings.Join(multiWrongExamples, "\n  "))
	}

	// 4. Mixed clean + corrupted text: pair a clean UDHR text with a corrupted UDHR text.
	var mixedM evalMetrics
	var mixedWrongExamples []string
	for idx, r := range rows {
		partner := rows[(idx+70)%len(rows)]
		corruptedPart, ok := corruptWithCodec(r.text, encodings.SloppyWindows1252)
		if !ok || corruptedPart == r.text {
			continue
		}
		prefix := partner.text + " — "
		orig := prefix + r.text
		mixedIn := prefix + corruptedPart
		res, err := unbake.Repair(mixedIn, opts)
		kind := classifyCorruptedOutcome(&mixedM, orig, mixedIn, res, err, prefix)
		if kind == "wrong" && len(mixedWrongExamples) < 10 {
			mixedWrongExamples = append(mixedWrongExamples, r.lang+": orig="+truncate(orig, 60)+" got="+truncate(res.Text, 60))
		}
	}
	mixedM.logSummary(t, "Independent-MixedText")
	if len(mixedWrongExamples) > 0 {
		t.Logf("Mixed-text wrong-mutation examples:\n  %s", strings.Join(mixedWrongExamples, "\n  "))
	}

	// Enforce release gates: recovery thresholds AND zero wrong mutations / zero errors.
	if singleAll.CorruptedWrong > 0 || singleAll.Errors > 0 {
		t.Errorf("independent single-layer had wrong=%d errors=%d (must be 0)", singleAll.CorruptedWrong, singleAll.Errors)
	}
	if multiM.CorruptedWrong > 0 || multiM.Errors > 0 {
		t.Errorf("independent multi-layer had wrong=%d errors=%d (must be 0)", multiM.CorruptedWrong, multiM.Errors)
	}
	if mixedM.CorruptedWrong > 0 || mixedM.Errors > 0 {
		t.Errorf("independent mixed-text had wrong=%d errors=%d (must be 0)", mixedM.CorruptedWrong, mixedM.Errors)
	}
	if rate := float64(singleAll.CorruptedExact) / float64(singleAll.corruptedTotal()) * 100; rate < 95.0 {
		t.Errorf("independent single-layer exact recovery %.2f%% below 95.0%% gate", rate)
	}
	if rate := float64(multiM.CorruptedExact) / float64(multiM.corruptedTotal()) * 100; rate < 90.0 {
		t.Errorf("independent multi-layer exact recovery %.2f%% below 90.0%% gate", rate)
	}
	if rate := float64(mixedM.CorruptedExact) / float64(mixedM.corruptedTotal()) * 100; rate < 90.0 {
		t.Errorf("independent mixed-text exact recovery %.2f%% below 90.0%% gate", rate)
	}
}

func TestClassifyCorruptedOutcomeRejectsGarbledPartial(t *testing.T) {
	// Preserving a clean prefix while garbling the corrupted suffix must be
	// classified as "wrong", never "partial".
	var m evalMetrics
	prefix := "東京 — "
	orig := prefix + "café monde"
	corrupted := prefix + "cafÃ© monde"
	garbledRes := unbake.Result{
		Text:            prefix + "cafXX monde",
		Changed:         true,
		PartialRecovery: true,
	}
	if got := classifyCorruptedOutcome(&m, orig, corrupted, garbledRes, nil, prefix); got != "wrong" {
		t.Fatalf("expected garbled suffix with clean prefix to classify as wrong, got %q", got)
	}

	// Preserving clean prefix + repairing one token while leaving another unchanged is "partial".
	var m2 evalMetrics
	orig2 := prefix + "café français"
	corr2 := prefix + "cafÃ© franÃ§ais"
	partialRes := unbake.Result{
		Text:    prefix + "café franÃ§ais",
		Changed: true,
	}
	if got := classifyCorruptedOutcome(&m2, orig2, corr2, partialRes, nil, prefix); got != "partial" {
		t.Fatalf("expected justified token-level partial repair to classify as partial, got %q", got)
	}
}

func truncate(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	return s[:maxBytes] + "..."
}
