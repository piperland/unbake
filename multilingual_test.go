package unbake_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/piperland/unbake"
	"github.com/piperland/unbake/internal/encodings"
)

type langSample struct {
	lang string
	text string
}

var multilingualCleanCorpus = []langSample{
	{"English", "The quick brown fox jumps over the lazy dog — “clean” & café-ready."},
	{"French", "L’été à Paris: cœur, œil, œuf, sœur, bœuf, français, où, ça va très bien!"},
	{"German", "München, Zürich, Straße, Größe, Überprüfung, Äpfel und Öl."},
	{"Spanish", "¡Hola! ¿Cómo estás? Mañana el niño come piña en España."},
	{"Portuguese", "São Paulo não tem informações sobre o coração da ação às 10h."},
	{"Italian", "Però, perché, città, università, più, così, caffè espresso."},
	{"Polish", "Zażółć gęślą jaźń — Łódź, Kraków, Gdańsk, Wrocław, Święto."},
	{"Czech", "Příliš žluťoučký kůň úpěl ďábelské ódy v Praze."},
	{"Romanian", "Bună ziua! București, Timișoara, Iași, țară, și, înțărcat."},
	{"Turkish", "İstanbul, Türkiye, çağrı, öğrenci, güneş, ışık, şükür."},
	{"Greek", "Καλημέρα! Αθήνα, Θεσσαλονίκη, ελληνικά γράμματα, αβγδεζηθ."},
	{"Ukrainian", "Привіт, Україно! Київ, Львів, їжак, єдність, ґанок."},
	{"Russian", "Привет, мир! Москва, Санкт-Петербург, ёлка, подъезд, съешь ещё."},
	{"Arabic", "مرحبا بالعالم! اللغة العربية جميلة جداً في القاهرة والرياض."},
	{"Hebrew", "שלום עולם! ירושלים, תל אביב, עברית מודרנית."},
	{"Hindi", "नमस्ते दुनिया! भारत में हिन्दी भाषा बोली जाती है।"},
	{"Tamil", "வணக்கம் உலகம்! சென்னை, தமிழ்நாடு, இனிய காலை வணக்கம்."},
	{"Bengali", "হ্যালো বিশ্ব! বাংলা ভাষা অত্যন্ত সুন্দর এবং সমৃদ্ধ।"},
	{"Thai", "สวัสดีชาวโลก! กรุงเทพมหานคร ประเทศไทย ภาษาไทย"},
	{"Chinese", "你好世界！北京、上海、台北、香港，中文测试完全正常。"},
	{"Japanese", "こんにちは世界！東京・大阪・京都、日本語のテキスト検証。"},
	{"Korean", "안녕하세요 세계! 서울, 부산, 한국어 텍스트 보존 테스트."},
	{"Vietnamese", "Xin chào thế giới! Hà Nội, Thành phố Hồ Chí Minh, Tiếng Việt."},
	{"Emoji", "Status: 🚀 launched ✅ 100% ready! Family 👨‍👩‍👧‍👦, flags 🇮🇳🇯🇵🇺🇸, cafe ☕."},
	{"Combining", "e\u0301 a\u0300 n\u0303 o\u0308 c\u0327 u\u0302 — NFD combining marks must stay intact."},
	{"Math", "∀x ∈ ℝ, ∑(x²) = π × r², √(a² + b²) ≥ 0, α ≠ β, ∞, 5×£35 = £175."},
	{"MixedScript", "Tokyo 東京 / Paris café / Москва / சென்னை / القاهرة — €100 & £50."},
}

// High-risk clean regression fixtures that must be 100% preserved.
var highRiskCleanFixtures = []string{
	"IL Y MARQUÉ…",
	"5×£35",
	"SÃO PAULO — AÇÃO",
	"Ângelo e Ícaro",
	"Ð is Icelandic Eth, Ñ is Spanish eñe, Ã is Portuguese A-tilde",
	"Price: €49.99 or £39.99 or ¥5000",
	"cœur, œil, œuf, sœur, bœuf, vœu, nœud",
	"func main() { fmt.Println(\"\\u00e9 \\xC3\\xA9\") }",
	"https://example.com/search?q=caf%C3%A9&lang=fr#section-1",
	"identifier_foo_bar_baz_123",
	"Unicode escapes: \\u2019 \\U0001F600 U+00C3 U+00A9",
	"Kaomoji: (ò_ó) (ö_ö) (ü_ü) (Ò_Ó) (°_°)",
	"Temperature: 25°C, 98.6°F, 90° angle",
	"Copyright © 2026 Piper® — All rights reserved™",
	"Section §4.2 ¶12 — Legal reference",
	"Fractions: ¼, ½, ¾, 10², 10³, 1¹",
	"Norwegian: Ålesund, Øslo, Ægir",
	"German: Großbritannien, Maßnahme",
}

func TestMultilingualCleanPreservation(t *testing.T) {
	for _, s := range multilingualCleanCorpus {
		t.Run(s.lang, func(t *testing.T) {
			got := unbake.Fix(s.text)
			if got != s.text {
				t.Errorf("clean %s text mutated:\n in:  %q\n out: %q", s.lang, s.text, got)
			}
		})
	}
}

func TestHighRiskCleanRegressionFixtures(t *testing.T) {
	for i, s := range highRiskCleanFixtures {
		got := unbake.Fix(s)
		if got != s {
			t.Errorf("high-risk clean fixture #%d mutated:\n in:  %q\n out: %q", i, s, got)
		}
	}
}

// corruptWithCodec simulates mojibake by interpreting the UTF-8 bytes of clean
// as if they were encoded in codec. Returns ("", false) if any byte is unassigned.
func corruptWithCodec(clean string, codec *encodings.Codec) (string, bool) {
	return codec.DecodeBytes([]byte(clean))
}

// TestHeldOutQualificationCorpus evaluates >= 10,000 clean samples and >= 10,000
// mechanically generated corrupted samples (single-layer, multi-layer, mixed)
// against the release qualification gates.
func TestHeldOutQualificationCorpus(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 20,000-sample qualification corpus in -short mode")
	}

	// 1. Generate 10,000+ diverse held-out clean samples.
	prefixes := []string{
		"", "Note: ", "[2026-12-06] ", "Record #", "Title — ",
		"User says: “", "Log: ", "Section §", "Item: ", "Summary: ",
	}
	suffixes := []string{
		"", ".", "!", " — ok", " (verified)", " [2026]", "…", " €100", " 100%", " #done",
	}

	var cleanM evalMetrics
	var fpExamples []string
	cleanOpts := unbake.DefaultOptions()

	for i := 0; i < 40; i++ {
		for _, base := range multilingualCleanCorpus {
			for pIdx := 0; pIdx < 10; pIdx++ {
				sample := fmt.Sprintf("%s%d %s%s", prefixes[pIdx], i, base.text, suffixes[(i+pIdx)%len(suffixes)])
				res, err := unbake.Repair(sample, cleanOpts)
				if err != nil {
					cleanM.Errors++
					continue
				}
				if res.Text == sample {
					cleanM.CleanPreserved++
				} else {
					cleanM.CleanModified++
					if len(fpExamples) < 10 {
						fpExamples = append(fpExamples, fmt.Sprintf("[%s] %q -> %q", base.lang, sample, res.Text))
					}
				}
			}
		}
	}

	cleanM.logSummary(t, "Generated-Clean")
	if len(fpExamples) > 0 {
		t.Logf("Sample FPs:\n%s", strings.Join(fpExamples, "\n"))
	}
	if cleanM.cleanTotal() < 10000 {
		t.Fatalf("expected >= 10000 clean samples, got %d", cleanM.cleanTotal())
	}
	cleanPreservation := float64(cleanM.CleanPreserved) / float64(cleanM.cleanTotal()) * 100.0
	if cleanPreservation < 99.9 || cleanM.CleanModified > 0 || cleanM.Errors > 0 {
		t.Fatalf("clean preservation %.4f%% below gate (FP=%d, errors=%d)", cleanPreservation, cleanM.CleanModified, cleanM.Errors)
	}

	// 2. Mechanically generate >= 10,000 corrupted samples across single-layer, multi-layer, and mixed.
	corruptibleBases := []string{
		"café", "Français", "München", "It’s working", "“Hello”", "Price: €100", "✔ Done",
		"São Paulo — coração", "España mañana niño", "Zażółć gęślą jaźń", "Příliš žluťoučký kůň",
		"İstanbul güneş", "Καλημέρα Αθήνα", "Привет мир", "مرحبا بالعالم", "東京 — café",
		"Launch 🚀 ready", "2020–2026 — Piper", "Université d’été", "Überprüfung Größe",
		"però perché città", "Bună ziua București", "Привіт Україно", "שלום עולם", "नमस्ते भारत",
	}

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

	opts := unbake.DefaultOptions()
	var singleM, multiM, mixedM evalMetrics

	// Single-layer: 25 bases * 8 codecs * 30 contextual wrappers = 6,000 samples.
	for _, codec := range singleCodecs {
		var cm evalMetrics
		for _, base := range corruptibleBases {
			for w := 0; w < 30; w++ {
				orig := fmt.Sprintf("Doc %d: %s (item %d)", w, base, w+1)
				corrupted, ok := corruptWithCodec(orig, codec)
				if !ok || corrupted == orig {
					continue
				}
				res, err := unbake.Repair(corrupted, opts)
				classifyCorruptedOutcome(&cm, orig, corrupted, res, err, "")
			}
		}
		cm.logSummary(t, "Generated-Single/"+codec.Name)
		singleM.CorruptedExact += cm.CorruptedExact
		singleM.CorruptedUnchanged += cm.CorruptedUnchanged
		singleM.CorruptedPartial += cm.CorruptedPartial
		singleM.CorruptedWrong += cm.CorruptedWrong
		singleM.Errors += cm.Errors
	}

	// Multi-layer (2x and 3x Latin-1 / SloppyWindows1252): 25 bases * 2 codecs * 2 depths * 25 wrappers = 2,500 samples.
	multiCodecs := []*encodings.Codec{encodings.Latin1, encodings.SloppyWindows1252}
	for _, codec := range multiCodecs {
		for _, depth := range []int{2, 3} {
			for _, base := range corruptibleBases {
				for w := 0; w < 25; w++ {
					orig := fmt.Sprintf("Record %d: %s.", w, base)
					corrupted := orig
					ok := true
					for d := 0; d < depth; d++ {
						corrupted, ok = corruptWithCodec(corrupted, codec)
						if !ok {
							break
						}
					}
					if !ok || corrupted == orig {
						continue
					}
					res, err := unbake.Repair(corrupted, opts)
					classifyCorruptedOutcome(&multiM, orig, corrupted, res, err, "")
				}
			}
		}
	}

	// Mixed clean + corrupted text: 25 bases * 2 codecs * 50 clean prefixes = 2,500 samples.
	cleanSurrounds := []string{
		"東京 — ", "Москва — ", "العربية — ", "தமிழ் — ", "서울 — ",
	}
	for _, codec := range multiCodecs {
		for _, base := range corruptibleBases {
			for w := 0; w < 50; w++ {
				surround := cleanSurrounds[w%len(cleanSurrounds)]
				orig := fmt.Sprintf("%s%s #%d", surround, base, w)
				corruptedPart, ok := corruptWithCodec(base, codec)
				if !ok || corruptedPart == base {
					continue
				}
				mixedInput := fmt.Sprintf("%s%s #%d", surround, corruptedPart, w)
				res, err := unbake.Repair(mixedInput, opts)
				classifyCorruptedOutcome(&mixedM, orig, mixedInput, res, err, surround)
			}
		}
	}

	singleM.logSummary(t, "Generated-Single-ALL")
	multiM.logSummary(t, "Generated-MultiLayer")
	mixedM.logSummary(t, "Generated-MixedText")

	totalCorrupted := singleM.corruptedTotal() + multiM.corruptedTotal() + mixedM.corruptedTotal()
	singleRate := float64(singleM.CorruptedExact) / float64(singleM.corruptedTotal()) * 100
	multiRate := float64(multiM.CorruptedExact) / float64(multiM.corruptedTotal()) * 100
	mixedRate := float64(mixedM.CorruptedExact) / float64(mixedM.corruptedTotal()) * 100

	if totalCorrupted < 10000 {
		t.Fatalf("expected >= 10000 corrupted samples, got %d", totalCorrupted)
	}
	if singleM.CorruptedWrong > 0 || singleM.Errors > 0 {
		t.Fatalf("generated single-layer had wrong=%d errors=%d (must be 0)", singleM.CorruptedWrong, singleM.Errors)
	}
	if multiM.CorruptedWrong > 0 || multiM.Errors > 0 {
		t.Fatalf("generated multi-layer had wrong=%d errors=%d (must be 0)", multiM.CorruptedWrong, multiM.Errors)
	}
	if mixedM.CorruptedWrong > 0 || mixedM.Errors > 0 {
		t.Fatalf("generated mixed-text had wrong=%d errors=%d (must be 0)", mixedM.CorruptedWrong, mixedM.Errors)
	}
	if singleRate < 95.0 {
		t.Fatalf("single-layer recovery %.2f%% below 95.0%% gate", singleRate)
	}
	if multiRate < 90.0 {
		t.Fatalf("multi-layer recovery %.2f%% below 90.0%% gate", multiRate)
	}
	if mixedRate < 90.0 {
		t.Fatalf("mixed-text recovery %.2f%% below 90.0%% gate", mixedRate)
	}
}
