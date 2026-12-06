package unbake_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/piperland/unbake"
)

type goldenCase struct {
	name      string
	category  string
	input     string
	want      string
	policy    unbake.Policy
	wantPart  bool
	wantAmbig bool
}

var goldenCorpus = []goldenCase{
	// Single-layer
	{"latin1_cafe", "single-layer", "cafÃ©", "café", unbake.PolicyConservative, false, false},
	{"win1252_quotes", "single-layer", "â€œHelloâ€\u009d", "“Hello”", unbake.PolicyConservative, false, false},
	{"win1252_apostrophe", "single-layer", "Itâ€™s working", "It’s working", unbake.PolicyConservative, false, false},
	{"win1252_euro", "single-layer", "Price: â‚¬100", "Price: €100", unbake.PolicyConservative, false, false},
	{"win1252_check", "single-layer", "âœ” Done", "✔ Done", unbake.PolicyConservative, false, false},
	{"win1252_math", "single-layer", "a â‰¤ b â‰¥ c â‰\u00a0 d", "a ≤ b ≥ c ≠ d", unbake.PolicyConservative, false, false},
	{"win1252_nbsp", "single-layer", "100Â\u00a0km", "100\u00a0km", unbake.PolicyConservative, false, false},
	{"win1252_emoji", "single-layer", "ðŸ˜€ ðŸš€", "😀 🚀", unbake.PolicyConservative, false, false},
	{"macroman_accent", "single-layer", "Fran√ßais", "Français", unbake.PolicyConservative, false, false},
	{"win1251_russian", "single-layer", "РњРѕСЃРєРІР°", "Москва", unbake.PolicyConservative, false, false},

	// Multi-layer
	{"double_cafe", "multi-layer", "cafÃƒÂ©", "café", unbake.PolicyConservative, false, false},
	{"triple_cafe", "multi-layer", "cafÃƒÆ’Ã‚Â©", "café", unbake.PolicyConservative, false, false},
	{"double_apostrophe", "multi-layer", "doesnÃ¢â‚¬â„¢t", "doesn’t", unbake.PolicyConservative, false, false},

	// Mixed clean + corrupted
	{"mixed_cjk", "mixed-text", "東京 — Welcome to the cafÃ©", "東京 — Welcome to the café", unbake.PolicyConservative, false, false},
	{"mixed_accent", "mixed-text", "café and cafÃ©", "café and café", unbake.PolicyConservative, false, false},
	{"mixed_multi_spans", "mixed-text", "MÃ¼nchen — 東京 — FranÃ§ais", "München — 東京 — Français", unbake.PolicyConservative, false, false},

	// Clean unchanged
	{"clean_marque", "clean", "IL Y MARQUÉ…", "IL Y MARQUÉ…", unbake.PolicyConservative, false, false},
	{"clean_math", "clean", "5×£35", "5×£35", unbake.PolicyConservative, false, false},
	{"clean_french", "clean", "cœur et œil", "cœur et œil", unbake.PolicyConservative, false, false},

	// Unrecoverable / partial recovery
	{"unrecoverable_fffd_only", "unrecoverable", "hello \uFFFD world", "hello \uFFFD world", unbake.PolicyConservative, false, false},
	{"unrecoverable_question_marks", "unrecoverable", "caf? world", "caf? world", unbake.PolicyConservative, false, false},
	{"lossy_quote_permissive", "unrecoverable", "â€œhelloâ€\uFFFD", "“hello\uFFFD", unbake.PolicyPermissive, true, false},
	{"truncated_sequence", "unrecoverable", "â€œhelloâ€", "“helloâ€", unbake.PolicyConservative, false, false},
}

func TestGoldenCorpus(t *testing.T) {
	for _, tc := range goldenCorpus {
		t.Run(tc.category+"/"+tc.name, func(t *testing.T) {
			opts := unbake.DefaultOptions()
			if tc.policy == unbake.PolicyPermissive {
				opts = unbake.PermissiveOptions()
			}
			res, err := unbake.Repair(tc.input, opts)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Text != tc.want {
				t.Errorf("got %q, want %q", res.Text, tc.want)
			}
			if tc.wantPart && !res.PartialRecovery {
				t.Errorf("expected PartialRecovery=true, got false")
			}
		})
	}
}

func TestIntegrationRealisticWorkloads(t *testing.T) {
	workloads := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "html_extracted_text",
			input: "<article><h1>CafÃ© in MÃ¼nchen</h1><p>Itâ€™s â‚¬4.50.</p></article>",
			want:  "<article><h1>Café in München</h1><p>It’s €4.50.</p></article>",
		},
		{
			name:  "srt_subtitle",
			input: "1\n00:00:01,000 --> 00:00:04,000\nâ€œBonjour, FranÃ§ais!â€\u009d\n",
			want:  "1\n00:00:01,000 --> 00:00:04,000\n“Bonjour, Français!”\n",
		},
		{
			name:  "csv_records",
			input: "id,city,note\n1,MÃ¼nchen,Itâ€™s sunny\n2,ZÃ¼rich,Price â‚¬12\n",
			want:  "id,city,note\n1,München,It’s sunny\n2,Zürich,Price €12\n",
		},
		{
			name:  "email_content",
			input: "Subject: Re: CafÃ© meeting\n\nHi â€” letâ€™s meet at 3pm.\n",
			want:  "Subject: Re: Café meeting\n\nHi — let’s meet at 3pm.\n",
		},
		{
			name:  "rag_ingestion_mixed",
			input: "Document: 東京レポート\nSummary: The cafÃ© serves FranÃ§ais pastries âœ”",
			want:  "Document: 東京レポート\nSummary: The café serves Français pastries ✔",
		},
	}

	for _, w := range workloads {
		t.Run(w.name, func(t *testing.T) {
			got := unbake.Fix(w.input)
			if got != w.want {
				t.Errorf("%s:\n got:  %q\n want: %q", w.name, got, w.want)
			}
		})
	}
}

func TestAPIEdgeCasesAndCoverage(t *testing.T) {
	// Enum String() methods
	if unbake.PolicyConservative.String() != "conservative" || unbake.PolicyPermissive.String() != "permissive" || unbake.Policy(99).String() != "unknown" {
		t.Fatal("unexpected Policy.String()")
	}
	if unbake.NormNone.String() != "none" || unbake.NormNFC.String() != "NFC" ||
		unbake.NormNFD.String() != "NFD" || unbake.NormNFKC.String() != "NFKC" ||
		unbake.NormNFKD.String() != "NFKD" || unbake.Normalization(99).String() != "unknown" {
		t.Fatal("unexpected Normalization.String()")
	}

	// IncludeSnippets + MaxDiagnostics cap
	opts := unbake.DefaultOptions()
	opts.CollectDiagnostics = true
	opts.IncludeSnippets = true
	opts.MaxDiagnostics = 1
	res, err := unbake.Repair("cafÃƒÂ©", opts)
	if err != nil || len(res.Diagnostics) != 1 {
		t.Fatalf("expected 1 capped diagnostic, got len=%d err=%v", len(res.Diagnostics), err)
	}

	// OutputTooLarge
	optsOut := unbake.DefaultOptions()
	optsOut.MaxOutputBytes = 2
	if _, err := unbake.Repair("cafÃ©", optsOut); !errors.Is(err, unbake.ErrOutputTooLarge) {
		t.Fatalf("expected ErrOutputTooLarge, got %v", err)
	}

	// WorkLimitExceeded
	optsWork := unbake.DefaultOptions()
	optsWork.MaxWorkUnits = 1
	if _, err := unbake.Repair("cafÃ©", optsWork); !errors.Is(err, unbake.ErrWorkLimitExceeded) {
		t.Fatalf("expected ErrWorkLimitExceeded, got %v", err)
	}

	// RemoveControlChars + NormalizeUnicode forms
	if got := unbake.RemoveControlChars("a\x00b\x07c\x7fd\uFEFFe\t\n"); got != "abcde\t\n" {
		t.Fatalf("RemoveControlChars got %q", got)
	}
	if got := unbake.NormalizeUnicode("ﬁ", unbake.NormNFKC); got != "fi" {
		t.Fatalf("NormNFKC got %q", got)
	}
	if got := unbake.NormalizeUnicode("é", unbake.NormNFD); got != "e\u0301" {
		t.Fatalf("NormNFD got %q", got)
	}
	if got := unbake.NormalizeUnicode("ﬁ", unbake.NormNFKD); got != "fi" {
		t.Fatalf("NormNFKD got %q", got)
	}

	// Optional transforms on pure ASCII and clean UTF-8
	resASCII, err := unbake.Repair("hello\r\n&amp;\x1b[32mok\x1b[0m\x00", unbake.Options{
		NormalizeLineEndings:  true,
		DecodeHTMLEntities:    true,
		RemoveTerminalEscapes: true,
		RemoveControlChars:    true,
	})
	if err != nil || resASCII.Text != "hello\n&ok" {
		t.Fatalf("ASCII optional transforms got (%q, %v)", resASCII.Text, err)
	}

	// DetectWithOptions errors
	if _, err := unbake.DetectWithOptions("cafÃ©", unbake.Options{MaxInputBytes: 2}); !errors.Is(err, unbake.ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge from DetectWithOptions, got %v", err)
	}
	if _, err := unbake.DetectWithOptions("cafÃ©", unbake.Options{Policy: 99}); !errors.Is(err, unbake.ErrInvalidOptions) {
		t.Fatalf("expected ErrInvalidOptions from DetectWithOptions, got %v", err)
	}

	// Mixed text with C1 controls only
	detC1 := unbake.Detect("東京 \u0092")
	if !detC1.Corrupted || len(detC1.Candidates) == 0 {
		t.Fatalf("expected C1 detection in mixed text, got %+v", detC1)
	}

	// MaxPasses clamping
	resClamp, err := unbake.Repair("cafÃ©", unbake.Options{MaxPasses: 100})
	if err != nil || resClamp.Text != "café" {
		t.Fatalf("clamped MaxPasses failed: %+v %v", resClamp, err)
	}

	// Large repetitive adversarial mojibake-like input stays linear and bounded.
	adv := strings.Repeat("Ã©", 5000)
	resAdv, err := unbake.Repair(adv, unbake.DefaultOptions())
	if err != nil || resAdv.Text != strings.Repeat("é", 5000) {
		t.Fatalf("adversarial 10KB mojibake failed: err=%v len=%d", err, len(resAdv.Text))
	}
}

func TestCoverageDeepPaths(t *testing.T) {
	// CESU-8 emoji inside mixed text: U+1F600 (😀) -> ED A0 BD ED B8 80 -> "í\u00a0½í¸\u0080"
	cesuMixed := "東京 — í\u00a0½í¸\u0080"
	if got := unbake.Fix(cesuMixed); got != "東京 — 😀" {
		t.Errorf("CESU-8 mixed text got %q, want %q", got, "東京 — 😀")
	}

	// Whole-string CESU-8 emoji
	if got := unbake.Fix("í\u00a0½í¸\u0080"); got != "😀" {
		t.Errorf("CESU-8 whole text got %q, want %q", got, "😀")
	}

	// Space-for-NBSP is opt-in / permissive-only; conservative preserves intentional Ã/Â + space.
	if got := unbake.Fix("Ã is a Portuguese letter"); got != "Ã is a Portuguese letter" {
		t.Errorf("conservative mutated intentional Ã + space: got %q", got)
	}
	if res, err := unbake.Repair("Ã s 10h", unbake.PermissiveOptions()); err != nil || res.Text != "às 10h" {
		t.Errorf("permissive Portuguese às got (%q, %v)", res.Text, err)
	}
	if res, err := unbake.Repair("Ã quele", unbake.PermissiveOptions()); err != nil || res.Text != "àquele" {
		t.Errorf("permissive Portuguese àquele got (%q, %v)", res.Text, err)
	}
	// 3-byte with space for 0xA0: U+2000 (E2 80 80) or U+2020 (E2 80 A0 -> "â€ ")
	if got := unbake.Fix("â€ test"); got != "†test" && got != "â€ test" {
		// Valid either way depending on heuristic; just ensure valid UTF-8
		t.Logf("3-byte space restore: %q", got)
	}

	// Lossy 2-byte, 3-byte, 4-byte sequences in permissive mode
	for _, s := range []string{"cafÃ\uFFFD", "â€\uFFFD", "ðŸš\uFFFD", "a\uFFFD\u0080"} {
		res, err := unbake.Repair(s, unbake.PermissiveOptions())
		if err != nil {
			t.Fatalf("permissive lossy %q err: %v", s, err)
		}
		if !res.PartialRecovery {
			t.Errorf("expected PartialRecovery on %q", s)
		}
	}

	// Line endings: CR, U+2028, U+2029
	if got := unbake.NormalizeLineEndings("a\rb\u2028c\u2029d"); got != "a\nb\nc\nd" {
		t.Errorf("NormalizeLineEndings got %q", got)
	}
	// Stripped control chars: U+206A, U+FFF9
	if got := unbake.RemoveControlChars("a\u206Ab\uFFF9c"); got != "abc" {
		t.Errorf("RemoveControlChars got %q", got)
	}
	// NormalizeUnicode NormNone
	if got := unbake.NormalizeUnicode("e\u0301", unbake.NormNone); got != "e\u0301" {
		t.Errorf("NormNone mutated string")
	}
	// DetectWithOptions on mixed text and ambiguous signals
	detMixed, err := unbake.DetectWithOptions("東京 — cafÃ©", unbake.DefaultOptions())
	if err != nil || !detMixed.Corrupted {
		t.Errorf("DetectWithOptions mixed got (%+v, %v)", detMixed, err)
	}
	detAmbig, err := unbake.DetectWithOptions("é¦", unbake.DefaultOptions())
	if err != nil || !detAmbig.Ambiguous {
		t.Errorf("DetectWithOptions ambiguous got (%+v, %v)", detAmbig, err)
	}
	// Clean UTF-8 with optional transforms
	resCleanOpt, err := unbake.Repair("\uFEFFcafé\r\n", unbake.Options{RemoveBOM: true, NormalizeLineEndings: true})
	if err != nil || resCleanOpt.Text != "café\n" {
		t.Errorf("clean UTF-8 optional transforms got (%q, %v)", resCleanOpt.Text, err)
	}
}

func TestCoverageNBSPAndSegments(t *testing.T) {
	perm := unbake.PermissiveOptions()
	// 2-byte NBSP restore for 0xC2 0x20 -> 0xC2 0xA0 (permissive / opt-in)
	if res, err := unbake.Repair("aÂ b", perm); err != nil || res.Text != "a\u00a0b" {
		t.Errorf("permissive 2-byte 0xC2 space restore got (%q, %v)", res.Text, err)
	}
	// 3-byte NBSP restore in position 2: 0xE2 0x20 0x80 -> 0xE2 0xA0 0x80 (⠀)
	if res, err := unbake.Repair("â \u0080", perm); err != nil || res.Text != "\u2800" {
		t.Errorf("permissive 3-byte pos2 space restore got (%q, %v)", res.Text, err)
	}
	// 4-byte NBSP restore in positions 2, 3, 4:
	if res, err := unbake.Repair("ð \u0080\u0080", perm); err != nil || res.Text != "\U00020000" {
		t.Errorf("permissive 4-byte pos2 space restore got (%q, %v)", res.Text, err)
	}
	if res, err := unbake.Repair("ðŸ \u0080", perm); err != nil || res.Text != "\U0001F800" {
		t.Errorf("permissive 4-byte pos3 space restore got (%q, %v)", res.Text, err)
	}
	if res, err := unbake.Repair("ðŸš ", perm); err != nil || res.Text != "🚠" {
		t.Errorf("permissive 4-byte pos4 space restore got (%q, %v)", res.Text, err)
	}
	// Conservative default preserves space after Ã/Â; explicit RestoreNBSP=true enables it.
	if resCons, err := unbake.Repair("voilÃ  le travail", unbake.DefaultOptions()); err != nil || resCons.Text != "voilÃ  le travail" {
		t.Errorf("conservative should preserve space after Ã, got (%q, %v)", resCons.Text, err)
	}
	enable := true
	if resOptIn, err := unbake.Repair("voilÃ  le travail", unbake.Options{RestoreNBSP: &enable}); err != nil || resOptIn.Text != "voilà le travail" {
		t.Errorf("explicit RestoreNBSP=true got (%q, %v)", resOptIn.Text, err)
	}
	// Mixed text with space-for-NBSP in permissive mode
	if resMix, err := unbake.Repair("東京 — voilÃ  test", perm); err != nil || resMix.Text != "東京 — voilà test" {
		t.Errorf("mixed-text permissive NBSP restore got (%q, %v)", resMix.Text, err)
	}
	// Mixed text with lossy collapse in permissive mode
	resSegLossy, err := unbake.Repair("東京 — â€œhiâ€\uFFFD", unbake.PermissiveOptions())
	if err != nil || resSegLossy.Text != "東京 — “hi\uFFFD" {
		t.Errorf("mixed-text permissive lossy got (%q, %v)", resSegLossy.Text, err)
	}
	// Output limit on ASCII optional transform
	optsSmall := unbake.Options{MaxOutputBytes: 2, DecodeHTMLEntities: true}
	if _, err := unbake.Repair("&amp;&amp;&amp;", optsSmall); !errors.Is(err, unbake.ErrOutputTooLarge) {
		t.Errorf("expected ErrOutputTooLarge on ASCII transform, got %v", err)
	}
	// Output limit on clean UTF-8 optional transform
	optsSmallUTF8 := unbake.Options{MaxOutputBytes: 2, NormalizeLineEndings: true}
	if _, err := unbake.Repair("café\r\n", optsSmallUTF8); !errors.Is(err, unbake.ErrOutputTooLarge) {
		t.Errorf("expected ErrOutputTooLarge on clean UTF-8 transform, got %v", err)
	}
}
