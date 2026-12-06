package unbake_test

import (
	"testing"
	"unicode/utf8"

	"github.com/piperland/unbake"
)

var fuzzSeeds = []string{
	"",
	"hello world",
	"cafÃ©",
	"FranÃ§ais",
	"MÃ¼nchen",
	"Itâ€™s working",
	"â€œHelloâ€\u009d",
	"Price: â‚¬100",
	"âœ” Done",
	"cafÃƒÂ©",
	"cafÃƒÆ’Ã‚Â©",
	"東京 — Welcome to the cafÃ©",
	"café and cafÃ©",
	"IL Y MARQUÉ…",
	"5×£35",
	"â€œhelloâ€\uFFFD",
	"â€œhelloâ€",
	"voilÃ  le travail",
	"РџСЂРёРІРµС‚",
	"‚Äúhello‚Äù",
	"It\u0092s \u0093quoted\u0094",
	"\uFEFFcaf&eacute;\r\n\x1b[31mred\x1b[0m\x00",
	string([]byte{0xff, 0xfe, 0x80, 0xc3}),
}

func FuzzFix(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}
		out1 := unbake.Fix(input)
		out2 := unbake.Fix(input)
		// Determinism
		if out1 != out2 {
			t.Fatalf("Fix non-deterministic on %x", input)
		}
		// Valid UTF-8 input must always yield valid UTF-8 output
		if utf8.ValidString(input) && !utf8.ValidString(out1) {
			t.Fatalf("Fix produced invalid UTF-8 on valid input %q -> %x", input, out1)
		}
		// Invalid UTF-8 must be returned unchanged by Fix fallback
		if !utf8.ValidString(input) && out1 != input {
			t.Fatalf("Fix mutated invalid UTF-8 input")
		}
	})
}

func FuzzRepair(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s, false, false)
		f.Add(s, true, true)
	}
	f.Fuzz(func(t *testing.T, input string, permissive bool, transforms bool) {
		if len(input) > 4096 {
			return
		}
		opts := unbake.DefaultOptions()
		if permissive {
			opts = unbake.PermissiveOptions()
		}
		if transforms {
			opts.RemoveBOM = true
			opts.NormalizeLineEndings = true
			opts.RemoveControlChars = true
			opts.RemoveTerminalEscapes = true
			opts.DecodeHTMLEntities = true
		}

		res, err := unbake.Repair(input, opts)
		if !utf8.ValidString(input) {
			if err != unbake.ErrInvalidUTF8 {
				t.Fatalf("expected ErrInvalidUTF8 for invalid input, got %v", err)
			}
			return
		}
		if err != nil {
			return
		}
		if !utf8.ValidString(res.Text) {
			t.Fatalf("Repair produced invalid UTF-8: %x", res.Text)
		}
		// Idempotence when converged without optional transforms (which are also idempotent)
		if res.Converged && !permissive && !transforms {
			res2, err2 := unbake.Repair(res.Text, opts)
			if err2 != nil {
				t.Fatalf("second Repair failed: %v", err2)
			}
			if res2.Text != res.Text {
				t.Fatalf("Repair not idempotent:\n in:    %q\n pass1: %q\n pass2: %q", input, res.Text, res2.Text)
			}
		}
	})
}

func FuzzDetect(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}
		d1 := unbake.Detect(input)
		d2 := unbake.Detect(input)
		if d1.Corrupted != d2.Corrupted || d1.ValidUTF8 != d2.ValidUTF8 || d1.Signals != d2.Signals {
			t.Fatalf("Detect non-deterministic")
		}
		if d1.ValidUTF8 != utf8.ValidString(input) {
			t.Fatalf("Detect.ValidUTF8 mismatch")
		}
	})
}
