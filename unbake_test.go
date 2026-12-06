package unbake_test

import (
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/piperland/unbake"
)

func TestFixCoreExamples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"french_cafe", "cafÃ©", "café"},
		{"french_francais", "FranÃ§ais", "Français"},
		{"german_munchen", "MÃ¼nchen", "München"},
		{"smart_apostrophe", "Itâ€™s working", "It’s working"},
		{"smart_quotes_sloppy", "â€œHelloâ€\u009d", "“Hello”"},
		{"euro_currency", "Price: â‚¬100", "Price: €100"},
		{"checkmark", "âœ” Done", "✔ Done"},
		{"double_encoded_cafe", "cafÃƒÂ©", "café"},
		{"triple_encoded_cafe", "cafÃƒÆ’Ã‚Â©", "café"},
		{"mixed_japanese_and_mojibake", "東京 — Welcome to the cafÃ©", "東京 — Welcome to the café"},
		{"mixed_clean_accent_and_mojibake", "café and cafÃ©", "café and café"},
		{"mixed_multilayer", "東京 — cafÃƒÂ©", "東京 — café"},
		{"en_dash_and_em_dash", "2020â€“2026 â€” Piper", "2020–2026 — Piper"},
		{"emoji_win1252", "Launch ðŸš€ ready", "Launch 🚀 ready"},
		{"nbsp_preserved_conservative", "voilÃ  le travail", "voilÃ  le travail"},
		{"intentional_atilde_space", "Ã is a Portuguese letter", "Ã is a Portuguese letter"},
		{"macroman_cafe", "caf√©", "café"},
		{"macroman_quotes", "‚Äúhello‚Äù", "“hello”"},
		{"win1251_cyrillic", "РџСЂРёРІРµС‚", "Привет"},
		{"win1251_quotes", "вЂ™test", "’test"},
		{"c1_windows1252", "It\u0092s \u0093quoted\u0094", "It’s “quoted”"},
		{"empty", "", ""},
		{"ascii", "Hello, world!", "Hello, world!"},
		{"clean_multilingual", "東京 — Français, München, Привет, العربية, தமிழ், हिन्दी, 🚀", "東京 — Français, München, Привет, العربية, தமிழ், हिन्दी, 🚀"},
		{"clean_marque_ellipsis", "IL Y MARQUÉ…", "IL Y MARQUÉ…"},
		{"clean_math_currency", "5×£35", "5×£35"},
		{"clean_portuguese", "São Paulo não tem informações", "São Paulo não tem informações"},
		{"clean_german_low9_quotes", "„Überprüfung“ und ‚Äpfel‘", "„Überprüfung“ und ‚Äpfel‘"},
		{"clean_romanian_allcaps", "DECLARAȚIA UNIVERSALĂ A DREPTURILOR OMULUI", "DECLARAȚIA UNIVERSALĂ A DREPTURILOR OMULUI"},
		{"clean_turkish_birlesmis", "Birleşmiş Milletler Genel Kurulu,", "Birleşmiş Milletler Genel Kurulu,"},
		{"romanian_multilayer_2x", "DECLARAÃˆÅ¡IA UNIVERSALÃ„â€š A DREPTURILOR OMULUI", "DECLARAȚIA UNIVERSALĂ A DREPTURILOR OMULUI"},
		{"romanian_multilayer_3x", "DECLARAÃƒË†Ã…Â¡IA UNIVERSALÃƒâ€žÃ¢â‚¬Å¡ A DREPTURILOR OMULUI", "DECLARAȚIA UNIVERSALĂ A DREPTURILOR OMULUI"},
		{"turkish_multilayer_2x", "BirleÃ…Å¸miÃ…Å¸ Milletler Genel Kurulu,", "Birleşmiş Milletler Genel Kurulu,"},
		{"turkish_multilayer_3x", "BirleÃƒâ€¦Ã…Â¸miÃƒâ€¦Ã…Â¸ Milletler Genel Kurulu,", "Birleşmiş Milletler Genel Kurulu,"},
		{"mixed_latin1_arabic", "東京 — Ù\u0085Ø±Ø\u00adØ¨Ø§ Ø¨Ø§Ù\u0084Ø¹Ø§Ù\u0084Ù\u0085 #0", "東京 — مرحبا بالعالم #0"},
		{"mixed_latin1_hebrew", "東京 — ×©×\u009c×\u0095×\u009d ×¢×\u0095×\u009c×\u009d #0", "東京 — שלום עולם #0"},
		{"mixed_latin1_turkish", "東京 — Ä°stanbul gÃ¼neÅ\u009f #0", "東京 — İstanbul güneş #0"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := unbake.Fix(tc.input)
			if got != tc.want {
				t.Errorf("Fix(%q) = %q, want %q", tc.input, got, tc.want)
			}
			// Idempotence check for converged conservative repairs.
			got2 := unbake.Fix(got)
			if got2 != got {
				t.Errorf("Fix not idempotent on %q: first=%q, second=%q", tc.input, got, got2)
			}
		})
	}
}

func TestRepairMetadataAndDiagnostics(t *testing.T) {
	opts := unbake.DefaultOptions()
	opts.CollectDiagnostics = true
	res, err := unbake.Repair("cafÃƒÂ©", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Text != "café" {
		t.Fatalf("got %q, want %q", res.Text, "café")
	}
	if !res.Changed || !res.Converged || res.Passes != 2 || res.Transformations != 2 {
		t.Fatalf("unexpected result metadata: %+v", res)
	}
	if len(res.Diagnostics) == 0 {
		t.Fatal("expected diagnostics when CollectDiagnostics is true")
	}
	for _, d := range res.Diagnostics {
		if d.Snippet != "" {
			t.Fatalf("expected empty snippet when IncludeSnippets is false, got %q", d.Snippet)
		}
	}
}

func TestRepairErrorsAndLimits(t *testing.T) {
	// Invalid UTF-8
	invalid := string([]byte{0xff, 0xfe, 'a'})
	if _, err := unbake.Repair(invalid, unbake.Options{}); !errors.Is(err, unbake.ErrInvalidUTF8) {
		t.Fatalf("expected ErrInvalidUTF8, got %v", err)
	}
	// Fix fallback returns original unchanged on invalid UTF-8
	if got := unbake.Fix(invalid); got != invalid {
		t.Fatal("Fix should return invalid UTF-8 unchanged")
	}

	// Input size limit
	opts := unbake.Options{MaxInputBytes: 5}
	if _, err := unbake.Repair("cafÃ©!", opts); !errors.Is(err, unbake.ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}

	// Invalid policy
	if _, err := unbake.Repair("cafÃ©", unbake.Options{Policy: 99}); !errors.Is(err, unbake.ErrInvalidOptions) {
		t.Fatalf("expected ErrInvalidOptions for bad policy, got %v", err)
	}

	// Invalid normalization
	if _, err := unbake.Repair("cafÃ©", unbake.Options{Normalization: 99}); !errors.Is(err, unbake.ErrInvalidOptions) {
		t.Fatalf("expected ErrInvalidOptions for bad normalization, got %v", err)
	}

	// Pass limit stops cleanly without converging
	res, err := unbake.Repair("cafÃƒÂ©", unbake.Options{MaxPasses: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Text != "cafÃ©" || res.Converged || res.Passes != 1 {
		t.Fatalf("expected 1-pass partial unwrap: got %+v", res)
	}
}

func TestLossyAndUnrecoverableHandling(t *testing.T) {
	// Lossy quote: opening quote intact, closing quote lost final byte to U+FFFD.
	input := "â€œhelloâ€\uFFFD"

	// Conservative mode: does not collapse lossy sequence, repairs intact opening quote via segmentation,
	// preserves U+FFFD, never fabricates closing quote, and flags PartialRecovery.
	resCons, err := unbake.Repair(input, unbake.DefaultOptions())
	if err != nil {
		t.Fatalf("conservative repair error: %v", err)
	}
	if !strings.HasPrefix(resCons.Text, "“hello") {
		t.Errorf("expected intact opening quote repaired in conservative mode, got %q", resCons.Text)
	}
	if !strings.ContainsRune(resCons.Text, '\uFFFD') {
		t.Errorf("expected U+FFFD preserved, got %q", resCons.Text)
	}
	if !resCons.PartialRecovery {
		t.Errorf("expected PartialRecovery=true, got false")
	}

	// Permissive mode: collapses lossy mojibake bytes to single U+FFFD, repairs intact opening quote.
	resPerm, err := unbake.Repair(input, unbake.PermissiveOptions())
	if err != nil {
		t.Fatalf("permissive repair error: %v", err)
	}
	if resPerm.Text != "“hello\uFFFD" {
		t.Errorf("permissive repair got %q, want %q", resPerm.Text, "“hello\uFFFD")
	}
	if !resPerm.PartialRecovery {
		t.Errorf("expected PartialRecovery=true in permissive mode")
	}
}

func TestOptionalTransformsDisabledByDefault(t *testing.T) {
	// Default Fix must NOT strip BOM, normalize CRLF, decode HTML entities, uncurl quotes, or NFC-normalize.
	nfd := "cafe\u0301"
	if got := unbake.Fix(nfd); got != nfd {
		t.Fatalf("default Fix silently normalized NFD: got %q, want %q", got, nfd)
	}
	bom := "\uFEFFhello\r\n"
	if got := unbake.Fix(bom); got != bom {
		t.Fatalf("default Fix silently modified BOM/CRLF: got %q, want %q", got, bom)
	}
	ent := "caf&eacute; &amp; a&not b"
	if got := unbake.Fix(ent); got != ent {
		t.Fatalf("default Fix silently decoded HTML entities: got %q, want %q", got, ent)
	}
	ansi := "\x1b[31mred\x1b[0m"
	if got := unbake.Fix(ansi); got != ansi {
		t.Fatalf("default Fix silently stripped ANSI: got %q, want %q", got, ansi)
	}

	// Explicitly enabled optional transforms work as documented.
	res, err := unbake.Repair("\uFEFFcaf&eacute;\r\n\x1b[31mred\x1b[0m", unbake.Options{
		RemoveBOM:             true,
		NormalizeLineEndings:  true,
		DecodeHTMLEntities:    true,
		RemoveTerminalEscapes: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Text != "café\nred" {
		t.Fatalf("got %q, want %q", res.Text, "café\nred")
	}

	resNorm, err := unbake.Repair(nfd, unbake.Options{Normalization: unbake.NormNFC})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resNorm.Text != "café" {
		t.Fatalf("expected NFC %q, got %q", "café", resNorm.Text)
	}
}

func TestDetectNonMutating(t *testing.T) {
	detClean := unbake.Detect("café")
	if detClean.Corrupted || !detClean.ValidUTF8 || detClean.Signals != 0 {
		t.Fatalf("unexpected clean detection: %+v", detClean)
	}

	detBad := unbake.Detect("cafÃ©")
	if !detBad.Corrupted || !detBad.ValidUTF8 || len(detBad.Candidates) == 0 {
		t.Fatalf("expected corrupted detection: %+v", detBad)
	}

	detInvalid := unbake.Detect(string([]byte{0xff, 0xfe}))
	if detInvalid.ValidUTF8 || !detInvalid.Unrecoverable {
		t.Fatalf("expected invalid UTF-8 detection: %+v", detInvalid)
	}
}

func TestCleanTextZeroAllocations(t *testing.T) {
	ascii := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 20)
	multi := strings.Repeat("東京 — Français, München, Привет, العربية, தமிழ், हिन्दी, 🚀 ", 10)

	for name, s := range map[string]string{"ascii": ascii, "multilingual": multi} {
		allocs := testing.AllocsPerRun(100, func() {
			got := unbake.Fix(s)
			if got != s {
				t.Fatalf("clean text mutated")
			}
		})
		if allocs != 0 {
			t.Errorf("Fix(%s) allocated %.1f times/op, want 0", name, allocs)
		}
	}
}

func TestConcurrentSafety(t *testing.T) {
	inputs := []string{
		"cafÃ©",
		"cafÃƒÂ©",
		"東京 — Welcome to the cafÃ©",
		"Itâ€™s working",
		"IL Y MARQUÉ…",
		"Clean ASCII text",
		"РџСЂРёРІРµС‚",
	}
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				in := inputs[i%len(inputs)]
				out := unbake.Fix(in)
				if !utf8.ValidString(out) {
					t.Errorf("invalid UTF-8 output for %q", in)
				}
			}
		}()
	}
	wg.Wait()
}

func TestResourceLimitFastPathAndOverflowRegressions(t *testing.T) {
	// Regression: clean ASCII fast path must enforce MaxOutputBytes.
	opts := unbake.DefaultOptions()
	opts.MaxOutputBytes = 3
	if _, err := unbake.Repair("hello", opts); !errors.Is(err, unbake.ErrOutputTooLarge) {
		t.Fatalf("clean ASCII MaxOutputBytes=3: got %v, want ErrOutputTooLarge", err)
	}

	// Regression: clean non-ASCII UTF-8 fast path must enforce MaxOutputBytes.
	if _, err := unbake.Repair("café", opts); !errors.Is(err, unbake.ErrOutputTooLarge) {
		t.Fatalf("clean UTF-8 MaxOutputBytes=3: got %v, want ErrOutputTooLarge", err)
	}

	// Regression: unchanged ambiguous UTF-8 must enforce MaxOutputBytes.
	if _, err := unbake.Repair("é¦é¦", opts); !errors.Is(err, unbake.ErrOutputTooLarge) {
		t.Fatalf("unchanged ambiguous MaxOutputBytes=3: got %v, want ErrOutputTooLarge", err)
	}

	// Repair that shrinks output within MaxOutputBytes must succeed.
	// "cafÃ©" is 6 bytes; repaired "café" is 5 bytes.
	optsShrink := unbake.DefaultOptions()
	optsShrink.MaxOutputBytes = 5
	res, err := unbake.Repair("cafÃ©", optsShrink)
	if err != nil || res.Text != "café" {
		t.Fatalf("shrinking repair within MaxOutputBytes=5 failed: got (%q, %v)", res.Text, err)
	}

	// Regression: work budget must account for initial scans on clean ASCII, clean UTF-8, and DetectWithOptions.
	optsWork := unbake.DefaultOptions()
	optsWork.MaxWorkUnits = 2
	if _, err := unbake.Repair("hello", optsWork); !errors.Is(err, unbake.ErrWorkLimitExceeded) {
		t.Fatalf("clean ASCII MaxWorkUnits=2: got %v, want ErrWorkLimitExceeded", err)
	}
	if _, err := unbake.Repair("café", optsWork); !errors.Is(err, unbake.ErrWorkLimitExceeded) {
		t.Fatalf("clean UTF-8 MaxWorkUnits=2: got %v, want ErrWorkLimitExceeded", err)
	}
	if _, err := unbake.DetectWithOptions("hello", optsWork); !errors.Is(err, unbake.ErrWorkLimitExceeded) {
		t.Fatalf("DetectWithOptions ASCII MaxWorkUnits=2: got %v, want ErrWorkLimitExceeded", err)
	}
	// Clean UTF-8 requires initial scan + scoring scan (2 * len(text)).
	optsWorkHalf := unbake.DefaultOptions()
	optsWorkHalf.MaxWorkUnits = len("café")
	if _, err := unbake.Repair("café", optsWorkHalf); !errors.Is(err, unbake.ErrWorkLimitExceeded) {
		t.Fatalf("clean UTF-8 scoring scan budget: got %v, want ErrWorkLimitExceeded", err)
	}

	// Regression: caller-supplied math.MaxInt limits must not overflow.
	optsHuge := unbake.Options{
		MaxInputBytes:  math.MaxInt,
		MaxOutputBytes: 0, // triggers satMul(MaxInputBytes, 2)
		MaxWorkUnits:   math.MaxInt,
	}
	resHuge, err := unbake.Repair("cafÃ©", optsHuge)
	if err != nil || resHuge.Text != "café" {
		t.Fatalf("math.MaxInt bounds failed: got (%q, %v)", resHuge.Text, err)
	}
	resHugeClean, err := unbake.Repair("hello", optsHuge)
	if err != nil || resHugeClean.Text != "hello" {
		t.Fatalf("math.MaxInt bounds clean failed: got (%q, %v)", resHugeClean.Text, err)
	}
}

func TestDetectRepairConsistencyAndAmbiguity(t *testing.T) {
	samples := []string{
		"",
		"hello world",
		"café",
		"cafÃ©",
		"cafÃƒÂ©",
		"東京 — Welcome to the cafÃ©",
		"東京 — cafÃƒÂ©",
		"é¦",
		"Ã is a Portuguese letter",
		"A, Â and Ã are vowels",
		"voilÃ  le travail",
		"hello \uFFFD world",
		"â€œhelloâ€\uFFFD",
	}
	for _, s := range samples {
		for _, opts := range []unbake.Options{unbake.DefaultOptions(), unbake.PermissiveOptions()} {
			det, derr := unbake.DetectWithOptions(s, opts)
			res, rerr := unbake.Repair(s, opts)
			if derr != rerr {
				t.Fatalf("error mismatch on %q (%s): detect=%v repair=%v", s, opts.Policy, derr, rerr)
			}
			if det.Corrupted != res.Changed {
				t.Errorf("Detect/Repair mismatch on %q (%s): det.Corrupted=%v res.Changed=%v (det=%+v res=%+v)",
					s, opts.Policy, det.Corrupted, res.Changed, det, res)
			}
		}
	}
}
