package detector

import "testing"

func TestIsASCII(t *testing.T) {
	if !IsASCII("") || !IsASCII("hello, world! 1234567890") {
		t.Fatal("expected pure ASCII to return true")
	}
	if IsASCII("café") || IsASCII("cafÃ©") || IsASCII("12345678é") {
		t.Fatal("expected non-ASCII to return false")
	}
}

func TestScoreMojibakeDetected(t *testing.T) {
	badSamples := []string{
		"cafÃ©",
		"FranÃ§ais",
		"MÃ¼nchen",
		"Itâ€™s working",
		"â€œHelloâ€\u009d",
		"Price: â‚¬100",
		"âœ” Done",
		"cafÃƒÂ©",
		"schÃ¶n",
		"Ø§Ù„Ø¹Ø±Ø¨ÙŠØ©",
		"РџСЂРёРІРµС‚",
		"‚Äúhello‚Äù",
		"вЂ™",
		"ā€œ",
	}
	for _, s := range badSamples {
		if !IsBad(s) {
			t.Errorf("expected IsBad(%q) == true, got false (score=0)", s)
		}
	}
}

func TestScoreCleanTextPreserved(t *testing.T) {
	cleanSamples := []string{
		"",
		"Hello, world!",
		"café",
		"Français",
		"München",
		"It’s working",
		"“Hello”",
		"Price: €100",
		"✔ Done",
		"IL Y MARQUÉ…",
		"5×£35",
		"São Paulo, coração, informações, não",
		"España, mañana, niño",
		"cœur, œil, œuf, sœur, bœuf",
		"東京 — Welcome to the café",
		"Привет, мир!",
		"Ελληνικά",
		"العربية",
		"עברית",
		"हिन्दी",
		"தமிழ்",
		"বাংলা",
		"ภาษาไทย",
		"中文测试",
		"한국어",
		"Tiếng Việt",
		"Hello 🚀🌍✨",
		"∑(x²) = π × r²",
	}
	for _, s := range cleanSamples {
		if sc := Score(s); sc != 0 {
			t.Errorf("expected clean text %q to score 0, got %d", s, sc)
		}
	}
}

func TestScoreZeroAllocations(t *testing.T) {
	samples := []string{
		"The quick brown fox jumps over the lazy dog 0123456789.",
		"東京 — Welcome to the café, Français, München, Привет, العربية, தமிழ்!",
		"cafÃ© FranÃ§ais MÃ¼nchen Itâ€™s working",
	}
	for _, s := range samples {
		allocs := testing.AllocsPerRun(100, func() {
			_ = Score(s)
		})
		if allocs != 0 {
			t.Errorf("Score(%q) allocated %.1f times/op, want 0", s, allocs)
		}
	}
}

func TestAdditionalDetectorRules(t *testing.T) {
	samples := []string{
		"a.Â«",
		"×²",
		"à²",
		"≈°",
		"‚âà",
		"‚úî",
		"β€™",
		"Β°Β",
		"Β\u0080Β",
		"aБ¦",
		" É€",
		"É°",
		"é¡²",
		"é»¡",
		"€¡",
		"aÉ¡",
		"│ò",
		"│»",
		"é│",
		"œ€",
		"M├╝n",
		"ΓÇÖ",
		"─░",
		"рџ",
		"\uF8FFü",
		"вњ”",
		"âś”",
		"MГјn",
	}
	for _, s := range samples {
		if !IsBad(s) {
			t.Errorf("expected IsBad(%q) == true", s)
		}
	}
	// Exercise Classify across all ranges
	runes := []rune{
		'A', 'a', '0', ' ', '!', 0x85, 0xA0, 0xA6, 0xB6, 0xA3, 0xA1, 0xAE, 0xB2,
		0xB0, 0xD8, 0xDE, 0xDF, 0xC0, 0xD2, 0xD9, 0xE0, 0xF2, 0xF8, 0xFF,
		'\u2013', '\u0192', '\u20AC', '\u201C', '\u201D', '\u221A', '\u0150',
		'\u0102', '\u0103', '\u0386', '\u03AC', '│', '\u0391', '\u03B1',
		'\u0410', '\u0430', '\u2550', '東',
	}
	for _, r := range runes {
		_ = Classify(r)
	}
}

func TestSpaceNBSPGatedBehindOption(t *testing.T) {
	// Conservative default Score must NOT flag intentional Ã/Â followed by space.
	for _, s := range []string{"Ã is Portuguese A-tilde", "A, Â and Ã are vowels", "voilÃ  le travail", "aÂ b"} {
		if Score(s) != 0 {
			t.Errorf("conservative Score(%q) = %d, want 0", s, Score(s))
		}
		if ScoreWithOptions(s, true) == 0 {
			t.Errorf("ScoreWithOptions(%q, true) = 0, want > 0", s)
		}
	}
}
