package encodings

import (
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestTablesMatchAuthoritativeCharmaps(t *testing.T) {
	cases := []struct {
		codec  *Codec
		cm     *charmap.Charmap
		sloppy bool
	}{
		{Windows1252, charmap.Windows1252, false},
		{SloppyWindows1252, charmap.Windows1252, true},
		{SloppyWindows1251, charmap.Windows1251, true},
		{SloppyWindows1250, charmap.Windows1250, true},
		{SloppyWindows1253, charmap.Windows1253, true},
		{SloppyWindows1254, charmap.Windows1254, true},
		{SloppyWindows1257, charmap.Windows1257, true},
		{ISO8859_2, charmap.ISO8859_2, true},
		{MacRoman, charmap.Macintosh, false},
		{CP437, charmap.CodePage437, false},
	}

	for _, tc := range cases {
		t.Run(tc.codec.Name, func(t *testing.T) {
			for b := 0; b < 256; b++ {
				want := tc.cm.DecodeByte(byte(b))
				got := tc.codec.DecodeByte(byte(b))
				if want == '\uFFFD' {
					if tc.sloppy {
						if got != rune(b) {
							t.Fatalf("byte 0x%02X: got U+%04X, want sloppy U+%04X", b, got, b)
						}
					} else {
						if got != -1 {
							t.Fatalf("byte 0x%02X: got U+%04X, want unassigned (-1)", b, got)
						}
					}
					continue
				}
				if got != want {
					t.Fatalf("byte 0x%02X: got U+%04X, want U+%04X", b, got, want)
				}
				// Verify reverse mapping.
				enc, ok := tc.codec.EncodeRune(got)
				if !ok || enc != byte(b) {
					t.Fatalf("reverse map for U+%04X: got (0x%02X, %v), want (0x%02X, true)", got, enc, ok, b)
				}
			}
		})
	}
}

func TestLatin1Identity(t *testing.T) {
	for b := 0; b < 256; b++ {
		if got := Latin1.DecodeByte(byte(b)); got != rune(b) {
			t.Fatalf("latin-1 byte 0x%02X: got U+%04X", b, got)
		}
		enc, ok := Latin1.EncodeRune(rune(b))
		if !ok || enc != byte(b) {
			t.Fatalf("latin-1 reverse U+%04X: got (0x%02X, %v)", b, enc, ok)
		}
	}
	if _, ok := Latin1.EncodeRune('€'); ok {
		t.Fatal("latin-1 must not encode U+20AC")
	}
}

func TestWindows1252UnassignedSlots(t *testing.T) {
	unassigned := []byte{0x81, 0x8D, 0x8F, 0x90, 0x9D}
	for _, b := range unassigned {
		if got := Windows1252.DecodeByte(b); got != -1 {
			t.Fatalf("strict windows-1252 0x%02X: got U+%04X, want -1", b, got)
		}
		if got := SloppyWindows1252.DecodeByte(b); got != rune(b) {
			t.Fatalf("sloppy windows-1252 0x%02X: got U+%04X, want U+%04X", b, got, b)
		}
	}
}

func TestDecodeUTF8Variants(t *testing.T) {
	// Standard UTF-8
	got, enc, ok := DecodeUTF8Variants([]byte("café"))
	if !ok || enc != "utf-8" || got != "café" {
		t.Fatalf("standard utf-8: got (%q, %q, %v)", got, enc, ok)
	}

	// CESU-8 for U+1F600 (😀): high U+D83D (ED A0 BD), low U+DE00 (ED B8 80)
	cesu := []byte{0xED, 0xA0, 0xBD, 0xED, 0xB8, 0x80}
	got, enc, ok = DecodeUTF8Variants(cesu)
	if !ok || enc != "utf-8-variants" || got != "😀" {
		t.Fatalf("cesu-8: got (%q, %q, %v), want (😀, utf-8-variants, true)", got, enc, ok)
	}

	// Modified UTF-8 NUL: 0xC0 0x80
	modNul := []byte{'a', 0xC0, 0x80, 'b'}
	got, enc, ok = DecodeUTF8Variants(modNul)
	if !ok || enc != "utf-8-variants" || got != "a\x00b" {
		t.Fatalf("modified utf-8 nul: got (%q, %q, %v)", got, enc, ok)
	}

	// Unpaired surrogate must fail
	if _, _, ok := DecodeUTF8Variants([]byte{0xED, 0xA0, 0xBD}); ok {
		t.Fatal("unpaired surrogate should fail")
	}

	// Invalid UTF-8 must fail
	if _, _, ok := DecodeUTF8Variants([]byte{0xFF, 0xFE}); ok {
		t.Fatal("invalid bytes should fail")
	}
}

func TestLossyFFFDGuard(t *testing.T) {
	// Should encode U+FFFD as 0x1A when allowLossyFFFD is true and no literal 0x1A.
	buf, ok := SloppyWindows1252.Encode("a\uFFFDb", nil, true)
	if !ok || string(buf) != "a\x1Ab" {
		t.Fatalf("lossy encode: got (%x, %v)", buf, ok)
	}
	// Must refuse when literal 0x1A is present.
	if _, ok := SloppyWindows1252.Encode("a\x1A\uFFFDb", nil, true); ok {
		t.Fatal("must refuse lossy encode when literal 0x1A is present")
	}
	// Must refuse when allowLossyFFFD is false.
	if _, ok := SloppyWindows1252.Encode("a\uFFFDb", nil, false); ok {
		t.Fatal("must refuse U+FFFD when allowLossyFFFD is false")
	}
}

func TestCanEncodeAndDecodeBytesAndC1(t *testing.T) {
	if !Latin1.CanEncode("café", false) {
		t.Fatal("latin-1 should encode café")
	}
	if Latin1.CanEncode("€", false) {
		t.Fatal("latin-1 should not encode €")
	}
	if !SloppyWindows1252.CanEncode("€\uFFFD", true) {
		t.Fatal("sloppy-windows-1252 should allow lossy U+FFFD")
	}
	if SloppyWindows1252.CanEncode("\x1a\uFFFD", true) {
		t.Fatal("sloppy-windows-1252 must reject U+FFFD when literal 0x1A is present")
	}
	if Latin1.CanEncode(string([]byte{0xff}), false) {
		t.Fatal("CanEncode must reject invalid UTF-8")
	}

	dec, ok := Windows1252.DecodeBytes([]byte{0x80, '5'})
	if !ok || dec != "€5" {
		t.Fatalf("DecodeBytes windows-1252 got (%q, %v)", dec, ok)
	}
	if _, ok := Windows1252.DecodeBytes([]byte{0x81}); ok {
		t.Fatal("strict windows-1252 DecodeBytes should fail on 0x81")
	}

	if r, ok := DecodeC1AsWindows1252(0x92); !ok || r != '’' {
		t.Fatalf("DecodeC1AsWindows1252(0x92) got (%q, %v)", r, ok)
	}
	if _, ok := DecodeC1AsWindows1252(0x81); ok {
		t.Fatal("DecodeC1AsWindows1252(0x81) should be false")
	}
	if _, ok := DecodeC1AsWindows1252('a'); ok {
		t.Fatal("DecodeC1AsWindows1252('a') should be false")
	}
	if _, ok := Latin1.EncodeRune(-1); ok {
		t.Fatal("EncodeRune(-1) should be false")
	}
}
