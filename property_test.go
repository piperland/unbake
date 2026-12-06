package unbake_test

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/piperland/unbake"
)

func TestPropertyDeterminismAndIdempotence(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	fragments := []string{
		"cafÃ©", "FranÃ§ais", "MÃ¼nchen", "Itâ€™s", "â€œhiâ€\u009d", "â‚¬100",
		"cafÃƒÂ©", "東京", "Привет", "العربية", "தமிழ்", "🚀",
		"IL Y MARQUÉ…", "5×£35", "São Paulo", " ", "\n", "—", "\uFFFD",
	}

	for i := 0; i < 1000; i++ {
		var sb strings.Builder
		parts := 1 + rng.Intn(6)
		for p := 0; p < parts; p++ {
			sb.WriteString(fragments[rng.Intn(len(fragments))])
		}
		in := sb.String()

		r1, err1 := unbake.Repair(in, unbake.DefaultOptions())
		r2, err2 := unbake.Repair(in, unbake.DefaultOptions())
		if err1 != nil || err2 != nil {
			t.Fatalf("unexpected error on valid UTF-8: %v / %v", err1, err2)
		}
		// Determinism
		if r1.Text != r2.Text || r1.Changed != r2.Changed || r1.Passes != r2.Passes {
			t.Fatalf("non-deterministic repair for %q: %+v vs %+v", in, r1, r2)
		}
		// Valid UTF-8 output
		if !utf8.ValidString(r1.Text) {
			t.Fatalf("invalid UTF-8 output for %q: %x", in, r1.Text)
		}
		// Idempotence for converged conservative repairs
		if r1.Converged {
			r3, err3 := unbake.Repair(r1.Text, unbake.DefaultOptions())
			if err3 != nil {
				t.Fatalf("second pass error: %v", err3)
			}
			if r3.Text != r1.Text {
				t.Fatalf("not idempotent on %q:\n pass1: %q\n pass2: %q", in, r1.Text, r3.Text)
			}
		}
	}
}
