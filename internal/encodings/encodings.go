//go:generate go run gen.go

// Package encodings provides immutable single-byte legacy encoding tables,
// fast reverse lookup, and UTF-8 / CESU-8 / Modified UTF-8 decoding for Unbake.
package encodings

import "unicode/utf8"

// Codec represents a single-byte legacy character encoding with O(1) forward
// and reverse mappings. All fields are immutable after package initialization.
type Codec struct {
	Name   string
	Sloppy bool
	decode [256]rune
	// encLow maps runes U+0000..U+00FF to their byte value, or -1 if unmapped.
	encLow [256]int16
	// encHigh maps runes >= U+0100 to their byte value.
	encHigh map[rune]byte
}

func newCodec(name string, sloppy bool, tbl [256]rune) *Codec {
	c := &Codec{
		Name:    name,
		Sloppy:  sloppy,
		decode:  tbl,
		encHigh: make(map[rune]byte, 64),
	}
	for i := range c.encLow {
		c.encLow[i] = -1
	}
	for b, r := range tbl {
		if r < 0 {
			continue
		}
		if r < 256 {
			c.encLow[r] = int16(b)
		} else {
			c.encHigh[r] = byte(b)
		}
	}
	return c
}

// Supported single-byte codecs.
var (
	Latin1            = newCodec("latin-1", false, tableLatin1)
	Windows1252       = newCodec("windows-1252", false, tableWindows1252)
	SloppyWindows1252 = newCodec("sloppy-windows-1252", true, tableSloppyWindows1252)
	SloppyWindows1251 = newCodec("sloppy-windows-1251", true, tableSloppyWindows1251)
	SloppyWindows1250 = newCodec("sloppy-windows-1250", true, tableSloppyWindows1250)
	SloppyWindows1253 = newCodec("sloppy-windows-1253", true, tableSloppyWindows1253)
	SloppyWindows1254 = newCodec("sloppy-windows-1254", true, tableSloppyWindows1254)
	SloppyWindows1257 = newCodec("sloppy-windows-1257", true, tableSloppyWindows1257)
	ISO8859_2         = newCodec("iso-8859-2", false, tableISO8859_2)
	MacRoman          = newCodec("macroman", false, tableMacRoman)
	CP437             = newCodec("cp437", false, tableCP437)
)

// CandidateOrder is the deterministic priority order for trying single-byte
// encodings when reversing UTF-8 mojibake.
var CandidateOrder = []*Codec{
	Latin1,
	SloppyWindows1252,
	SloppyWindows1251,
	SloppyWindows1250,
	SloppyWindows1253,
	SloppyWindows1254,
	SloppyWindows1257,
	ISO8859_2,
	MacRoman,
	CP437,
}

// AllCodecs contains every supported single-byte codec including strict Windows-1252.
var AllCodecs = []*Codec{
	Latin1,
	Windows1252,
	SloppyWindows1252,
	SloppyWindows1251,
	SloppyWindows1250,
	SloppyWindows1253,
	SloppyWindows1254,
	SloppyWindows1257,
	ISO8859_2,
	MacRoman,
	CP437,
}

// DecodeByte returns the Unicode rune for byte b, or -1 if b is unassigned.
func (c *Codec) DecodeByte(b byte) rune {
	return c.decode[b]
}

// EncodeRune returns the single-byte value for rune r in this codec.
func (c *Codec) EncodeRune(r rune) (byte, bool) {
	if r < 0 {
		return 0, false
	}
	if r < 256 {
		v := c.encLow[r]
		if v < 0 {
			return 0, false
		}
		return byte(v), true
	}
	b, ok := c.encHigh[r]
	return b, ok
}

// CanEncode reports whether every rune in s can be encoded in c without loss.
// If allowLossyFFFD is true and c.Sloppy is true, U+FFFD is allowed provided s
// does not already contain the literal substitute control character U+001A.
func (c *Codec) CanEncode(s string, allowLossyFFFD bool) bool {
	hasSub := false
	hasFFFD := false
	for i := 0; i < len(s); {
		b := s[i]
		if b < utf8.RuneSelf {
			if b == 0x1A {
				hasSub = true
			}
			if c.encLow[b] < 0 {
				return false
			}
			i++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && sz == 1 {
			return false
		}
		if r == '\uFFFD' && allowLossyFFFD && c.Sloppy {
			hasFFFD = true
			i += sz
			continue
		}
		if _, ok := c.EncodeRune(r); !ok {
			return false
		}
		i += sz
	}
	if hasFFFD && hasSub {
		return false
	}
	return true
}

// Encode encodes valid UTF-8 string s into single-byte sequence dst using c.
// If allowLossyFFFD is true and c.Sloppy is true, U+FFFD is encoded as 0x1A
// (unless s contains a literal 0x1A, in which case Encode returns false).
func (c *Codec) Encode(s string, dst []byte, allowLossyFFFD bool) ([]byte, bool) {
	dst = dst[:0]
	hasSub := false
	hasFFFD := false
	for i := 0; i < len(s); {
		b := s[i]
		if b < utf8.RuneSelf {
			if b == 0x1A {
				hasSub = true
			}
			v := c.encLow[b]
			if v < 0 {
				return nil, false
			}
			dst = append(dst, byte(v))
			i++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && sz == 1 {
			return nil, false
		}
		if r == '\uFFFD' && allowLossyFFFD && c.Sloppy {
			hasFFFD = true
			dst = append(dst, 0x1A)
			i += sz
			continue
		}
		enc, ok := c.EncodeRune(r)
		if !ok {
			return nil, false
		}
		dst = append(dst, enc)
		i += sz
	}
	if hasFFFD && hasSub {
		return nil, false
	}
	return dst, true
}

// DecodeBytes decodes a slice of single-byte values into a UTF-8 string.
// Returns ("", false) if any byte is unassigned in this codec.
func (c *Codec) DecodeBytes(src []byte) (string, bool) {
	buf := make([]byte, 0, len(src)*2)
	var tmp [utf8.UTFMax]byte
	for _, b := range src {
		r := c.decode[b]
		if r < 0 {
			return "", false
		}
		n := utf8.EncodeRune(tmp[:], r)
		buf = append(buf, tmp[:n]...)
	}
	return string(buf), true
}

// DecodeC1AsWindows1252 replaces C1 control characters (U+0080..U+009F) with
// their Windows-1252 printable equivalents when assigned, leaving unassigned
// C1 slots unchanged.
func DecodeC1AsWindows1252(r rune) (rune, bool) {
	if r < 0x80 || r > 0x9F {
		return r, false
	}
	mapped := tableWindows1252[r]
	if mapped < 0 {
		return r, false
	}
	return mapped, true
}
