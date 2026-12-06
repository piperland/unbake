// Package detector implements a zero-allocation, linear-time heuristic
// scanner for identifying mojibake patterns in valid UTF-8 text.
package detector

import "unicode/utf8"

// RuneClass classifies Unicode runes relevant to mojibake detection.
type RuneClass uint8

const (
	ClassOther RuneClass = iota
	ClassASCIIUpper
	ClassASCIILower
	ClassASCIIDigit
	ClassSpace
	ClassASCIIPunct
	ClassCommon
	ClassC1
	ClassBad
	ClassLaw
	ClassCurrency
	ClassStartPunct
	ClassEndPunct
	ClassNumeric
	ClassKaomoji
	ClassUpperAccented
	ClassLowerAccented
	ClassUpperCommon
	ClassLowerCommon
	ClassBox
)

var asciiAndLatin1Class [256]RuneClass

func init() {
	for i := 0; i < 256; i++ {
		asciiAndLatin1Class[i] = classifyLow(rune(i))
	}
}

func classifyLow(r rune) RuneClass {
	switch {
	case r >= 'A' && r <= 'Z':
		return ClassASCIIUpper
	case r >= 'a' && r <= 'z':
		return ClassASCIILower
	case r >= '0' && r <= '9':
		return ClassASCIIDigit
	case r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f':
		return ClassSpace
	case r >= 0x21 && r <= 0x7E:
		return ClassASCIIPunct
	case r >= 0x80 && r <= 0x9F:
		return ClassC1
	}

	switch r {
	case 0xA0, 0xAD, 0xB7, 0xB4: // NBSP, SHY, middle dot, acute accent
		return ClassCommon
	case 0xA6, 0xA4, 0xA8, 0xAC, 0xAF, 0xB8, 0xAA, 0xBA: // ¦ ¤ ¨ ¬ ¯ ¸ ª º
		return ClassBad
	case 0xB6, 0xA7: // ¶ §
		return ClassLaw
	case 0xA2, 0xA3, 0xA5: // ¢ £ ¥
		return ClassCurrency
	case 0xA1, 0xAB, 0xBF, 0xA9: // ¡ « ¿ ©
		return ClassStartPunct
	case 0xAE, 0xBB: // ® »
		return ClassEndPunct
	case 0xB2, 0xB3, 0xB9, 0xB1, 0xBC, 0xBD, 0xBE, 0xD7, 0xB5, 0xF7: // ² ³ ¹ ± ¼ ½ ¾ × µ ÷
		return ClassNumeric
	case 0xB0: // °
		return ClassKaomoji
	case 0xD8, 0xDC, 0xDD: // Ø Ü Ý
		return ClassUpperAccented
	case 0xDE: // Þ
		return ClassUpperCommon
	case 0xDF: // ß
		return ClassLowerAccented
	}

	switch {
	case r >= 0xC0 && r <= 0xD1:
		return ClassUpperAccented
	case r >= 0xD2 && r <= 0xD6:
		return ClassKaomoji
	case r >= 0xD9 && r <= 0xDB:
		return ClassKaomoji
	case r >= 0xE0 && r <= 0xF1:
		return ClassLowerAccented
	case r >= 0xF2 && r <= 0xF6:
		return ClassKaomoji
	case r >= 0xF8 && r <= 0xFC:
		return ClassKaomoji
	}
	return ClassOther
}

// Classify returns the mojibake heuristic class for rune r in O(1) time.
func Classify(r rune) RuneClass {
	if r < 256 && r >= 0 {
		return asciiAndLatin1Class[r]
	}

	switch r {
	// Common punctuation
	case '\u2013', '\u2014', '\u2015', '\u2026', '\u2019':
		return ClassCommon

	// Nearly always mojibake
	case '\u0192', '\u02C6', '\u02C7', '\u02D8', '\u02DB', '\u02DC',
		'\u2020', '\u2021', '\u2030', '\u2310', '\u25CA', '\uFFFD':
		return ClassBad

	// Currency
	case '\u20A7', '\u20AC':
		return ClassCurrency

	// Start punctuation
	case '\u0384', '\u0385', '\u2018', '\u201A', '\u201C', '\u201E',
		'\u2022', '\u2039', '\uF8FF':
		return ClassStartPunct

	// End punctuation
	case '\u02DD', '\u201D', '\u203A', '\u2122':
		return ClassEndPunct

	// Numeric / math symbols
	case '\u2044', '\u2202', '\u2206', '\u220F', '\u2211', '\u221A',
		'\u221E', '\u2229', '\u222B', '\u2248', '\u2260', '\u2261',
		'\u2264', '\u2265', '\u2116':
		return ClassNumeric

	// Kaomoji-safe uppercase
	case '\u0150', '\u014C', '\u016A', '\u0172':
		return ClassKaomoji

	// Upper accented (Latin Extended-A + Cyrillic Ghe with upturn)
	case '\u0102', '\u0100', '\u0104', '\u0106', '\u010C', '\u010E', '\u0110',
		'\u0118', '\u011A', '\u0112', '\u0116', '\u011E', '\u0122', '\u0130',
		'\u012A', '\u0136', '\u0139', '\u013D', '\u0141', '\u013B', '\u0143',
		'\u0147', '\u0145', '\u0152', '\u0158', '\u015A', '\u015E', '\u0160',
		'\u0162', '\u0164', '\u016E', '\u0170', '\u0178', '\u0179', '\u017B',
		'\u017D', '\u0490':
		return ClassUpperAccented

	// Lower accented (Latin Extended-A + Cyrillic ghe with upturn + fi/fl)
	case '\u0103', '\u0105', '\u0101', '\u0107', '\u010D', '\u010F', '\u0111',
		'\u0119', '\u011B', '\u0113', '\u0117', '\u011F', '\u0123', '\u012F',
		'\u012B', '\u0137', '\u013A', '\u013E', '\u0142', '\u013C', '\u0153',
		'\u0155', '\u015B', '\u015F', '\u0161', '\u0165', '\u017A', '\u017C',
		'\u017E', '\u0491', '\uFB01', '\uFB02':
		return ClassLowerAccented

	// Upper common (Greek & Cyrillic)
	case '\u0386', '\u0388', '\u0389', '\u038A', '\u038C', '\u038E', '\u038F',
		'\u03AA', '\u03AB':
		return ClassUpperCommon

	// Lower common (Greek)
	case '\u03AC', '\u03AD', '\u03AE', '\u03AF', '\u03B0':
		return ClassLowerCommon

	// Box drawing / block elements (CP437)
	case '│', '┌', '┐', '┘', '├', '┤', '┬', '┼',
		'▀', '▄', '█', '▌', '▐', '░', '▒', '▓':
		return ClassBox
	}

	switch {
	case r >= '\u0391' && r <= '\u03A9':
		return ClassUpperCommon
	case r >= '\u03B1' && r <= '\u03C9':
		return ClassLowerCommon
	case r >= '\u0401' && r <= '\u042F':
		return ClassUpperCommon
	case r >= '\u0430' && r <= '\u045F':
		return ClassLowerCommon
	case r >= '\u2550' && r <= '\u256C':
		return ClassBox
	}
	return ClassOther
}

// IsASCII reports whether s contains only 7-bit ASCII bytes (0x00..0x7F).
// It runs in O(N) time with zero allocations.
func IsASCII(s string) bool {
	i := 0
	n := len(s)
	for ; i+8 <= n; i += 8 {
		if (s[i]|s[i+1]|s[i+2]|s[i+3]|s[i+4]|s[i+5]|s[i+6]|s[i+7])&0x80 != 0 {
			return false
		}
	}
	for ; i < n; i++ {
		if s[i]&0x80 != 0 {
			return false
		}
	}
	return true
}

func isWordRune(r rune, c RuneClass) bool {
	switch c {
	case ClassASCIIUpper, ClassASCIILower, ClassASCIIDigit,
		ClassUpperAccented, ClassLowerAccented, ClassUpperCommon, ClassLowerCommon, ClassKaomoji:
		return true
	}
	return r == '_'
}

func isMojibakeContextClass(c RuneClass) bool {
	switch c {
	case ClassBad, ClassLowerAccented, ClassUpperAccented, ClassBox,
		ClassStartPunct, ClassEndPunct, ClassCurrency, ClassNumeric, ClassLaw:
		return true
	}
	return false
}

func isWin1252Second(r rune, c RuneClass) bool {
	if c == ClassStartPunct || c == ClassEndPunct {
		return true
	}
	switch r {
	case '€', 'œ', 'Š', 'š', '¢', '£', 'Ÿ', 'ž', '\u00A0', '\u00AD',
		'®', '©', '°', '·', '»', '–', '—', '´':
		return true
	}
	return false
}

func isArabicMojibakeCont(r rune, c RuneClass) bool {
	switch c {
	case ClassCommon, ClassCurrency, ClassBad, ClassNumeric, ClassStartPunct:
		return true
	}
	switch r {
	case 'Ÿ', 'Š', '®', '°', 'µ', '»':
		return true
	}
	return false
}

func isWin1251Middle(r rune, c RuneClass) bool {
	switch c {
	case ClassC1, ClassBad, ClassStartPunct, ClassEndPunct, ClassCurrency, ClassLaw, ClassNumeric, ClassCommon:
		return true
	}
	switch r {
	case '°', 'µ',
		// Non-Russian Cyrillic letters mapped to bytes 0x80..0xBF in Windows-1251
		'Ђ', 'Ѓ', 'ѓ', 'Љ', 'Њ', 'Ћ', 'Ќ', 'Џ',
		'ђ', 'љ', 'њ', 'ћ', 'ќ', 'џ',
		'Ў', 'ў', 'Ј', 'Ґ', 'Ё', 'Є', 'Ї', 'І', 'і', 'ґ', 'ё', 'є', 'ѕ', 'Ѕ', 'ј', 'ї':
		return true
	}
	return false
}

func isWin1253Middle(r rune, c RuneClass) bool {
	switch c {
	case ClassC1, ClassBad, ClassStartPunct, ClassEndPunct, ClassCurrency:
		return true
	}
	return r == '°'
}

// Score counts heuristic mojibake signals in valid UTF-8 text s under
// conservative defaults (excluding speculative space-for-NBSP patterns).
// A return value of 0 indicates no mojibake patterns were detected.
// Score performs zero heap allocations and runs in O(len(s)) time.
func Score(s string) int {
	return ScoreWithOptions(s, false)
}

// ScoreWithOptions counts heuristic mojibake signals in valid UTF-8 text s.
// When includeSpaceNBSP is true, patterns where an ordinary ASCII space (0x20)
// may have replaced NBSP (0xA0) after Ã or Â are also counted.
func ScoreWithOptions(s string, includeSpaceNBSP bool) int {
	if len(s) == 0 || IsASCII(s) {
		return 0
	}

	signals := 0

	// 4-rune sliding window: p3, p2, p1, cur
	var p3, p2, p1 rune
	var c3, c2, c1 RuneClass
	have := 0

	for i := 0; i < len(s); {
		var r rune
		var sz int
		if s[i] < utf8.RuneSelf {
			r = rune(s[i])
			sz = 1
		} else {
			r, sz = utf8.DecodeRuneInString(s[i:])
		}
		i += sz
		c := Classify(r)

		// 1-rune rule: C1 control characters (U+0080..U+009F)
		if c == ClassC1 {
			signals++
		}

		// 2-rune rules (p1, r)
		if have >= 1 {
			if matchPair(p1, c1, r, c) {
				signals++
			}
		}

		// 3-rune rules (p2, p1, r)
		if have >= 2 {
			if matchTriple(p2, c2, p1, c1, r, c, includeSpaceNBSP) {
				signals++
			}
		}

		// 4-rune rules (p3, p2, p1, r)
		if have >= 3 {
			if matchQuad(p3, c3, p2, c2, p1, c1, r, c, includeSpaceNBSP) {
				signals++
			}
		}

		// Start-of-string rule: ^[ÃÂ][ ] (only when speculative space-for-NBSP is enabled)
		if includeSpaceNBSP && have == 1 && (p1 == 'Ã' || p1 == 'Â') && r == ' ' {
			signals++
		}

		p3, c3 = p2, c2
		p2, c2 = p1, c1
		p1, c1 = r, c
		if have < 4 {
			have++
		}
	}

	return signals
}

// IsBad reports whether s exhibits heuristic mojibake signals.
func IsBad(s string) bool {
	return Score(s) > 0
}

func matchPair(r1 rune, c1 RuneClass, r2 rune, c2 RuneClass) bool {
	// {context} + {bad} or {bad} + {context}
	if c2 == ClassBad && isMojibakeContextClass(c1) {
		return true
	}
	if c1 == ClassBad && isMojibakeContextClass(c2) {
		return true
	}

	// {lower_accented, lower_common, box, end_punctuation, currency, numeric} + {upper_accented}
	if c2 == ClassUpperAccented {
		switch c1 {
		case ClassLowerAccented, ClassLowerCommon, ClassBox, ClassEndPunct, ClassCurrency, ClassNumeric:
			return true
		}
	}

	// {box, end_punctuation, currency, numeric} + {lower_accented}
	if c2 == ClassLowerAccented {
		switch c1 {
		case ClassBox, ClassEndPunct, ClassCurrency, ClassNumeric:
			return true
		}
	}

	// {lower_accented, box, end_punctuation} + {currency}
	if c2 == ClassCurrency {
		switch c1 {
		case ClassLowerAccented, ClassBox, ClassEndPunct:
			return true
		}
	}

	// {upper_accented, box} + {numeric, law}
	if (c1 == ClassUpperAccented || c1 == ClassBox) && (c2 == ClassNumeric || c2 == ClassLaw) {
		return true
	}

	// {currency, numeric, box} + {start_punctuation}
	if c2 == ClassStartPunct && (c1 == ClassCurrency || c1 == ClassNumeric || c1 == ClassBox) {
		return true
	}

	// {box} + {kaomoji, end_punctuation}
	if c1 == ClassBox && (c2 == ClassKaomoji || c2 == ClassEndPunct) {
		return true
	}

	// {context} + {box}
	if c2 == ClassBox && isMojibakeContextClass(c1) && c1 != ClassBox {
		return true
	}

	// Ligature Œ/œ not followed by an ASCII letter (e.g. âœ” -> ✔, but preserves cœur/œil/œuf)
	if (r1 == 'Œ' || r1 == 'œ') && c2 != ClassASCIIUpper && c2 != ClassASCIILower && c2 != ClassSpace && c2 != ClassASCIIPunct {
		return true
	}

	// Upper accented followed by degree sign
	if c1 == ClassUpperAccented && r2 == '°' {
		return true
	}

	// Common Windows-1252 2-character mojibake
	if (r1 == 'Â' || r1 == 'Ã' || r1 == 'Î' || r1 == 'Ð') && isWin1252Second(r2, c2) {
		return true
	}

	// Accented letter immediately followed by low-9 opening quotation mark (Win1252 0x82/0x84,
	// e.g. Ä‚ -> Ă, Ä„ -> Ą, Å‚ -> ł). Opening low-9 quotes do not directly follow letters.
	if (c1 == ClassUpperAccented || c1 == ClassLowerAccented) && (r2 == '‚' || r2 == '„') {
		return true
	}

	// × followed by ² or ³
	if r1 == '×' && (r2 == '²' || r2 == '³') {
		return true
	}

	// South Asian UTF-8 decoded as Windows-1252 (e.g. à² -> Kannada, àµ -> Malayalam, à¹ -> Thai)
	if r1 == 'à' && (r2 == '²' || r2 == 'µ' || r2 == '¹' || r2 == '¼' || r2 == '½' || r2 == '¾') {
		return true
	}

	// MacRoman 2-char mojibake
	if r1 == '√' {
		switch r2 {
		case '±', '∂', '†', '≠', '®', '™', '´', '≤', '≥', '¥', 'µ', 'ø':
			return true
		}
	}
	if r1 == '≈' && (r2 == '°' || r2 == '¢') {
		return true
	}

	// Windows-1251 U+2000 range mojibake
	if r1 == 'в' && r2 == 'Ђ' {
		return true
	}

	// Windows-1257 U+2000 range mojibake
	if r1 == 'ā' && r2 == '€' {
		return true
	}

	// Windows-1253 U+2000 range mojibake (e.g. β€™, β€“, β€”, β€œ)
	if r1 == 'β' && r2 == '€' {
		return true
	}

	// Windows-1251 / Windows-1253 2-byte UTF-8 lead bytes (0xC2..0xD1) followed by
	// Latin-1 symbols/punctuation/numeric/currency (e.g. Г©, Г§, Г±, Γ©, Γ§, Γ£).
	if (r1 == 'В' || r1 == 'Г' || r1 == 'Д' || r1 == 'Е' || r1 == 'Р' || r1 == 'С' ||
		r1 == 'Β' || r1 == 'Γ' || r1 == 'Δ' || r1 == 'Ε' || r1 == 'Ξ' || r1 == 'Ο') &&
		(c2 == ClassStartPunct || c2 == ClassEndPunct || c2 == ClassLaw || c2 == ClassNumeric || c2 == ClassCurrency) {
		return true
	}

	// CP437 3-byte UTF-8 lead 0xE2 ('Γ') followed by Latin accented letter (e.g. ΓÇÖ, ΓÇ£, Γé¼).
	if r1 == 'Γ' && (c2 == ClassUpperAccented || c2 == ClassLowerAccented) {
		return true
	}

	// CP437 0xC4 ('─') followed by block/box or Latin accented char (e.g. ─░, ─ç).
	if r1 == '─' && (c2 == ClassBox || c2 == ClassLowerAccented || c2 == ClassUpperAccented) {
		return true
	}

	// Windows-1251 4-byte UTF-8 emoji prefix (0xF0 0x9F -> 'рџ').
	if r1 == 'р' && r2 == 'џ' {
		return true
	}

	// MacRoman 4-byte UTF-8 emoji prefix (0xF0 -> U+F8FF followed by accented/kaomoji/letter).
	if r1 == '' && (c2 == ClassKaomoji || c2 == ClassLowerAccented || c2 == ClassUpperAccented || c2 == ClassBad) {
		return true
	}

	// Windows-1252 Ã\u00A0 or Ã¡
	if r1 == 'Ã' && (r2 == '\u00A0' || r2 == '¡') {
		return true
	}

	return false
}

func matchTriple(r1 rune, c1 RuneClass, r2 rune, c2 RuneClass, r3 rune, c3 RuneClass, includeSpaceNBSP bool) bool {
	// [a-zA-Z] {lower_common, upper_common} {bad}
	if (c1 == ClassASCIIUpper || c1 == ClassASCIILower) &&
		(c2 == ClassLowerCommon || c2 == ClassUpperCommon) &&
		c3 == ClassBad {
		return true
	}

	// \s {upper_accented} {currency}
	if c1 == ClassSpace && c2 == ClassUpperAccented && c3 == ClassCurrency {
		return true
	}

	// {lower_acc, upper_acc, box, currency, end_punct} {start_punct} {numeric}
	if c2 == ClassStartPunct && c3 == ClassNumeric {
		switch c1 {
		case ClassLowerAccented, ClassUpperAccented, ClassBox, ClassCurrency, ClassEndPunct:
			return true
		}
	}

	// {lower_acc, upper_acc, currency, numeric, box, law} {end_punct} {start_punct}
	if c2 == ClassEndPunct && c3 == ClassStartPunct {
		switch c1 {
		case ClassLowerAccented, ClassUpperAccented, ClassCurrency, ClassNumeric, ClassBox, ClassLaw:
			return true
		}
	}

	// [a-z] {upper_accented} {start_punctuation, end_punctuation, currency, ellipsis}
	// (Preserves all-caps like "MARQUÉ…" where c1 is ClassASCIIUpper.)
	if c1 == ClassASCIILower && c2 == ClassUpperAccented &&
		(c3 == ClassStartPunct || c3 == ClassEndPunct || c3 == ClassCurrency || r3 == '…') {
		return true
	}

	// [a-z] [ÄÅ] [ŠŒŽŸ] (Win1252 0xC4/0xC5 + 0x8A/0x8C/0x8E/0x9F inside lowercase words, e.g. eÅŸit -> eşit)
	if c1 == ClassASCIILower && (r2 == 'Ä' || r2 == 'Å') &&
		(r3 == 'Š' || r3 == 'Œ' || r3 == 'Ž' || r3 == 'Ÿ') {
		return true
	}

	// {lower_accented, upper_accented} {start_punctuation, end_punctuation} \w
	if (c1 == ClassLowerAccented || c1 == ClassUpperAccented) &&
		(c2 == ClassStartPunct || c2 == ClassEndPunct) &&
		isWordRune(r3, c3) {
		return true
	}

	// MacRoman 3-char mojibake
	if r1 == '‚' && (r2 == 'ú' || r2 == 'Ç') && (c3 == ClassLowerAccented || c3 == ClassUpperAccented || c3 == ClassBad || c3 == ClassKaomoji) {
		return true
	}
	if r1 == '‚' && r2 == 'Ä' {
		switch r3 {
		case 'ì', 'î', 'ï', 'ò', 'ô', 'ú', 'ù', 'û', '†', '°', '¢', 'π':
			return true
		}
	}
	if r1 == '‚' && (r2 == 'â' || r2 == 'ó') {
		switch r3 {
		case 'à', 'ä', '°', 'ê':
			return true
		}
	}

	// Windows-1251 3-char mojibake: [ВГРС ОПШЩЧ][mid][ВГРС ОПШЩЧ]
	if (r1 == 'В' || r1 == 'Г' || r1 == 'Р' || r1 == 'С' || r1 == 'О' || r1 == 'П' || r1 == 'Ш' || r1 == 'Щ' || r1 == 'Ч') &&
		(r3 == 'В' || r3 == 'Г' || r3 == 'Р' || r3 == 'С' || r3 == 'О' || r3 == 'П' || r3 == 'Ш' || r3 == 'Щ' || r3 == 'Ч') &&
		isWin1251Middle(r2, c2) {
		return true
	}

	// CP437 box drawing embedded directly inside an ASCII word (e.g. M├╝nchen, Espa├▒a).
	if (c1 == ClassASCIIUpper || c1 == ClassASCIILower) && c2 == ClassBox && c3 == ClassBox {
		return true
	}

	// Windows-1251 / Windows-1250 3-byte symbol prefix (e.g. вњ”, âś”).
	if (r1 == 'в' && r2 == 'њ' && c3 == ClassEndPunct) || (r1 == 'â' && r2 == 'ś' && c3 == ClassEndPunct) {
		return true
	}

	// Windows-1253 3-char mojibake: β€[...] or [ΒΓΞΟ][mid][ΒΓΞΟ]
	if r1 == 'β' && r2 == '€' {
		switch r3 {
		case '™', '\u00A0', 'Ά', '\u00AD', '®', '°':
			return true
		}
	}
	if (r1 == 'Β' || r1 == 'Γ' || r1 == 'Ξ' || r1 == 'Ο') &&
		(r3 == 'Β' || r3 == 'Γ' || r3 == 'Ξ' || r3 == 'Ο') &&
		isWin1253Middle(r2, c2) {
		return true
	}

	// [a-z][ÃÂ][ ] (only when speculative space-for-NBSP is enabled)
	if includeSpaceNBSP && c1 == ClassASCIILower && (r2 == 'Ã' || r2 == 'Â') && r3 == ' ' {
		return true
	}

	// [a-z.,?!end_punct] Â [start_punct end_punct] (and space when includeSpaceNBSP is enabled)
	if r2 == 'Â' && (c3 == ClassStartPunct || c3 == ClassEndPunct || (includeSpaceNBSP && r3 == ' ')) {
		if c1 == ClassASCIILower || c1 == ClassEndPunct || r1 == '.' || r1 == ',' || r1 == '?' || r1 == '!' {
			return true
		}
	}

	return false
}

func matchQuad(r1 rune, c1 RuneClass, r2 rune, c2 RuneClass, r3 rune, c3 RuneClass, r4 rune, c4 RuneClass, includeSpaceNBSP bool) bool {
	// Arabic Windows-1252 mojibake: [ØÙ][cont][ØÙ][cont]
	if (r1 == 'Ø' || r1 == 'Ù') && (r3 == 'Ø' || r3 == 'Ù') &&
		isArabicMojibakeCont(r2, c2) && isArabicMojibakeCont(r4, c4) {
		return true
	}

	// [a-z]\s[ÃÂ][ ] (only when speculative space-for-NBSP is enabled)
	if includeSpaceNBSP && c1 == ClassASCIILower && c2 == ClassSpace && (r3 == 'Ã' || r3 == 'Â') && r4 == ' ' {
		return true
	}

	// Mid-word script collision: ASCII letter + Cyrillic/Greek uppercase + Cyrillic/Greek/accented + ASCII letter
	// (e.g., MГјn, SГЈo, MΓΌn in Windows-1251/1253 mojibake of Latin words).
	if (c1 == ClassASCIIUpper || c1 == ClassASCIILower) &&
		c2 == ClassUpperCommon &&
		(c3 == ClassLowerCommon || c3 == ClassUpperCommon || c3 == ClassLowerAccented || c3 == ClassUpperAccented) &&
		(c4 == ClassASCIIUpper || c4 == ClassASCIILower) {
		return true
	}

	return false
}
