package unbake

import (
	"html"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// applyOptionalTransforms applies explicitly requested non-mojibake text
// transformations in a deterministic order. None of these run by default.
func applyOptionalTransforms(text string, ro resolvedOptions) (string, []Step) {
	cur := text
	var steps []Step

	if ro.removeBOM {
		if fixed := RemoveBOM(cur); fixed != cur {
			cur = fixed
			steps = append(steps, Step{Kind: "transform", Detail: "remove_bom"})
		}
	}
	if ro.removeTerminalEscapes {
		if fixed := RemoveTerminalEscapes(cur); fixed != cur {
			cur = fixed
			steps = append(steps, Step{Kind: "transform", Detail: "remove_terminal_escapes"})
		}
	}
	if ro.decodeHTMLEntities {
		if fixed := DecodeHTMLEntities(cur); fixed != cur {
			cur = fixed
			steps = append(steps, Step{Kind: "transform", Detail: "decode_html_entities"})
		}
	}
	if ro.normalizeLineEndings {
		if fixed := NormalizeLineEndings(cur); fixed != cur {
			cur = fixed
			steps = append(steps, Step{Kind: "transform", Detail: "normalize_line_endings"})
		}
	}
	if ro.removeControlChars {
		if fixed := RemoveControlChars(cur); fixed != cur {
			cur = fixed
			steps = append(steps, Step{Kind: "transform", Detail: "remove_control_chars"})
		}
	}
	if ro.normalization != NormNone {
		if fixed := NormalizeUnicode(cur, ro.normalization); fixed != cur {
			cur = fixed
			steps = append(steps, Step{Kind: "transform", Detail: "normalize_" + ro.normalization.String()})
		}
	}

	return cur, steps
}

// RemoveBOM strips leading UTF-8 Byte Order Marks (U+FEFF) from text.
func RemoveBOM(text string) string {
	for strings.HasPrefix(text, "\uFEFF") {
		text = strings.TrimPrefix(text, "\uFEFF")
	}
	return text
}

// NormalizeLineEndings converts CRLF (\r\n), CR (\r), U+2028 (Line Separator),
// and U+2029 (Paragraph Separator) to LF (\n).
func NormalizeLineEndings(text string) string {
	needsWork := false
	for i := 0; i < len(text); i++ {
		if text[i] == '\r' {
			needsWork = true
			break
		}
		if text[i] == 0xE2 && i+2 < len(text) && text[i+1] == 0x80 && (text[i+2] == 0xA8 || text[i+2] == 0xA9) {
			needsWork = true
			break
		}
	}
	if !needsWork {
		return text
	}

	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); {
		if text[i] == '\r' {
			b.WriteByte('\n')
			if i+1 < len(text) && text[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
			continue
		}
		if text[i] == 0xE2 && i+2 < len(text) && text[i+1] == 0x80 && (text[i+2] == 0xA8 || text[i+2] == 0xA9) {
			b.WriteByte('\n')
			i += 3
			continue
		}
		b.WriteByte(text[i])
		i++
	}
	return b.String()
}

// RemoveControlChars removes non-whitespace control characters (U+0000..U+0008,
// U+000B, U+000E..U+001F, U+007F), deprecated Arabic format controls
// (U+206A..U+206F), interlinear annotation anchors (U+FFF9..U+FFFB),
// Object Replacement Character (U+FFFC), and BOM (U+FEFF).
// Whitespace (\t, \n, \f, \r), joiners, and bidi marks are preserved.
func RemoveControlChars(text string) string {
	var b strings.Builder
	changed := false
	last := 0
	for i := 0; i < len(text); {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if isStrippedControl(r) {
			if !changed {
				b.Grow(len(text))
				changed = true
			}
			b.WriteString(text[last:i])
			last = i + sz
		}
		i += sz
	}
	if !changed {
		return text
	}
	b.WriteString(text[last:])
	return b.String()
}

func isStrippedControl(r rune) bool {
	if r < 0x20 {
		return r != '\t' && r != '\n' && r != '\f' && r != '\r'
	}
	if r == 0x7F || r == 0xFEFF {
		return true
	}
	if r >= 0x206A && r <= 0x206F {
		return true
	}
	if r >= 0xFFF9 && r <= 0xFFFC {
		return true
	}
	return false
}

// RemoveTerminalEscapes strips ANSI CSI escape sequences (ESC '[' params letter).
func RemoveTerminalEscapes(text string) string {
	if !strings.ContainsRune(text, '\x1b') {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	n := len(text)
	for i := 0; i < n; {
		if text[i] == '\x1b' && i+1 < n && text[i+1] == '[' {
			j := i + 2
			for j < n && ((text[j] >= '0' && text[j] <= '9') || text[j] == ';') {
				j++
			}
			if j < n && ((text[j] >= 'A' && text[j] <= 'Z') || (text[j] >= 'a' && text[j] <= 'z')) {
				i = j + 1
				continue
			}
		}
		b.WriteByte(text[i])
		i++
	}
	return b.String()
}

// DecodeHTMLEntities decodes unambiguous semicolon-terminated HTML character
// references (such as &eacute;, &#x2019;, and &#8217;). Unterminated references
// like "a&not b" are left unchanged.
func DecodeHTMLEntities(text string) string {
	if !strings.ContainsRune(text, '&') {
		return text
	}
	var b strings.Builder
	changed := false
	last := 0
	n := len(text)
	for i := 0; i < n; i++ {
		if text[i] != '&' {
			continue
		}
		// Scan up to 25 bytes for ';'.
		end := -1
		limit := i + 26
		if limit > n {
			limit = n
		}
		for j := i + 1; j < limit; j++ {
			c := text[j]
			if c == ';' {
				end = j
				break
			}
			if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (j == i+1 && c == '#')) {
				break
			}
		}
		if end <= i+1 {
			continue
		}
		entity := text[i : end+1]
		unescaped := html.UnescapeString(entity)
		if unescaped != entity {
			if !changed {
				b.Grow(len(text))
				changed = true
			}
			b.WriteString(text[last:i])
			b.WriteString(unescaped)
			last = end + 1
			i = end
		}
	}
	if !changed {
		return text
	}
	b.WriteString(text[last:])
	return b.String()
}

// NormalizeUnicode applies the requested Unicode normalization form.
// If form is NormNone, text is returned unchanged.
func NormalizeUnicode(text string, form Normalization) string {
	switch form {
	case NormNFC:
		return norm.NFC.String(text)
	case NormNFD:
		return norm.NFD.String(text)
	case NormNFKC:
		return norm.NFKC.String(text)
	case NormNFKD:
		return norm.NFKD.String(text)
	default:
		return text
	}
}
