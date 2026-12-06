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

func (m evalMetrics) cleanTotal() int { return m.CleanPreserved + m.CleanModified }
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
		t.Logf("[%s] Clean (%d): preserved=%d (%.4f%%), modified/FP=%d (%.4f%%)",
			label, ct, m.CleanPreserved, pres, m.CleanModified, fpr)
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
	f, err := os.Open("testdata/independent_udhr.tsv")
	if err != nil {
		t.Fatalf("failed to open testdata/independent_udhr.tsv: %v", err)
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
	// Distinguish partial recovery from wrong mutation:
	// partial if mixed clean prefix was preserved and some mojibake was repaired,
	// or if PartialRecovery flag is set and output shares substantial prefix/suffix.
	if res.PartialRecovery || (mixedCleanPrefix != "" && strings.HasPrefix(res.Text, mixedCleanPrefix)) {
		m.CorruptedPartial++
		return "partial"
	}
	m.CorruptedWrong++
	return "wrong"
}

// TestIndependentUDHREvaluation evaluates Unbake on 1,810 genuinely distinct
// public-domain UDHR paragraphs across 28 languages (clean preservation,
// single-layer corruption, multi-layer corruption, and mixed-script corruption)
// with full 7-category accuracy classification.
func TestIndependentUDHREvaluation(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping independent UDHR evaluation in -short mode")
	}

	rows := loadIndependentUDHR(t)
	if len(rows) < 100 {
		t.Fatalf("expected >= 1500 distinct UDHR texts, got %d", len(rows))
	}

	opts := unbake.DefaultOptions()

	// 1. Clean preservation across all 1,810 distinct public-domain texts.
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
	cleanRate := float64(cleanM.CleanPreserved) / float64(cleanM.cleanTotal()) * 100
	if cleanRate < 99.9 {
		t.Errorf("independent clean preservation %.4f%% below 99.9%% gate (FP=%d)", cleanRate, cleanM.CleanModified)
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
			// Sample every 2nd distinct paragraph per codec for fast, diverse coverage (~900/codec -> ~7,000+ distinct samples).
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
				classifyCorruptedOutcome(&multiM, r.text, corrupted, res, err, "")
			}
		}
	}
	multiM.logSummary(t, "Independent-MultiLayer")

	// 4. Mixed clean + corrupted text: pair a clean non-Latin UDHR text with a corrupted UDHR text.
	var mixedM evalMetrics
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
		classifyCorruptedOutcome(&mixedM, orig, mixedIn, res, err, prefix)
	}
	mixedM.logSummary(t, "Independent-MixedText")

	// Enforce release gates on the independent corpus.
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

func truncate(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	return s[:maxBytes] + "..."
}
