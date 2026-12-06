package encodings

import "unicode/utf8"

// DecodeUTF8Variants decodes a byte slice as UTF-8, additionally accepting:
//   - Java Modified UTF-8 NUL sequences (0xC0 0x80 -> U+0000)
//   - CESU-8 paired UTF-16 surrogates (6-byte ED A0..AF xx ED B0..BF xx -> supplementary rune)
//
// It returns (decoded, encodingName, ok). encodingName is "utf-8" if standard
// UTF-8 succeeded without variant sequences, or "utf-8-variants" if CESU-8 or
// Modified UTF-8 sequences were decoded. Any invalid byte sequence or unpaired
// surrogate returns ("", "", false).
func DecodeUTF8Variants(b []byte) (string, string, bool) {
	if utf8.Valid(b) {
		return string(b), "utf-8", true
	}

	// Fast check: only attempt variant decoding if 0xED (CESU-8 surrogates)
	// or 0xC0 (Modified UTF-8 NUL) is present.
	hasVariantLead := false
	for _, c := range b {
		if c == 0xED || c == 0xC0 {
			hasVariantLead = true
			break
		}
	}
	if !hasVariantLead {
		return "", "", false
	}

	out := make([]byte, 0, len(b))
	var tmp [utf8.UTFMax]byte
	usedVariant := false

	for i := 0; i < len(b); {
		c := b[i]
		if c < utf8.RuneSelf {
			out = append(out, c)
			i++
			continue
		}

		// Java Modified UTF-8 NUL: 0xC0 0x80 -> U+0000
		if c == 0xC0 && i+1 < len(b) && b[i+1] == 0x80 {
			out = append(out, 0x00)
			i += 2
			usedVariant = true
			continue
		}

		// CESU-8 surrogate pair:
		// High surrogate U+D800..U+DBFF: 0xED 0xA0..0xAF 0x80..0xBF
		// Low surrogate  U+DC00..U+DFFF: 0xED 0xB0..0xBF 0x80..0xBF
		if c == 0xED && i+5 < len(b) &&
			b[i+1] >= 0xA0 && b[i+1] <= 0xAF && isCont(b[i+2]) &&
			b[i+3] == 0xED &&
			b[i+4] >= 0xB0 && b[i+4] <= 0xBF && isCont(b[i+5]) {
			hi := (rune(b[i+1]&0x3F) << 6) | rune(b[i+2]&0x3F) | (rune(b[i]&0x0F) << 12)
			lo := (rune(b[i+4]&0x3F) << 6) | rune(b[i+5]&0x3F) | (rune(b[i+3]&0x0F) << 12)
			cp := 0x10000 + ((hi - 0xD800) << 10) + (lo - 0xDC00)
			if !utf8.ValidRune(cp) {
				return "", "", false
			}
			n := utf8.EncodeRune(tmp[:], cp)
			out = append(out, tmp[:n]...)
			i += 6
			usedVariant = true
			continue
		}

		r, sz := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && sz == 1 {
			return "", "", false
		}
		out = append(out, b[i:i+sz]...)
		i += sz
	}

	if !usedVariant {
		return string(out), "utf-8", true
	}
	return string(out), "utf-8-variants", true
}

func isCont(b byte) bool {
	return b >= 0x80 && b <= 0xBF
}
