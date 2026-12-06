package unbake_test

import (
	"strings"
	"testing"

	"github.com/piperland/unbake"
	"github.com/piperland/unbake/internal/encodings"
)

func makePayload(unit string, targetBytes int) string {
	if len(unit) == 0 {
		return ""
	}
	reps := (targetBytes + len(unit) - 1) / len(unit)
	s := strings.Repeat(unit, reps)
	if len(s) > targetBytes {
		// Trim cleanly on UTF-8 rune boundary.
		cut := targetBytes
		for cut > 0 && (s[cut]&0xC0) == 0x80 {
			cut--
		}
		s = s[:cut]
	}
	return s
}

func BenchmarkWorkloads(b *testing.B) {
	sizes := []struct {
		name  string
		bytes int
	}{
		{"128B", 128},
		{"1KiB", 1 << 10},
		{"10KiB", 10 << 10},
		{"100KiB", 100 << 10},
		{"1MiB", 1 << 20},
		{"10MiB", 10 << 20},
	}

	workloads := []struct {
		name string
		unit string
	}{
		{"ASCII", "The quick brown fox jumps over the lazy dog 0123456789. "},
		{"CleanMultilingual", "東京 — Français, München, Привет, العربية, தமிழ், 🚀 "},
		{"SingleLayer", "Welcome to the cafÃ© in MÃ¼nchen â€” itâ€™s â‚¬10! "},
		{"MultiLayer", "Welcome to the cafÃƒÂ© in MÃƒÂ¼nchen! "},
		{"MixedText", "東京 — Welcome to the cafÃ© in MÃ¼nchen! "},
		{"Ambiguous", "Hello \uFFFD world — cafe? test "},
		{"InvalidUTF8", "hello \xff\xfe invalid utf8 bytes "},
		{"Adversarial", "Ã©Ã§Ã¼â€™â€œâ‚¬âœ” "},
	}

	for _, wl := range workloads {
		for _, sz := range sizes {
			payload := makePayload(wl.unit, sz.bytes)
			opts := unbake.DefaultOptions()
			opts.MaxInputBytes = 128 << 20
			b.Run(wl.name+"/"+sz.name, func(b *testing.B) {
				b.SetBytes(int64(len(payload)))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_, _ = unbake.Repair(payload, opts)
				}
			})
		}
	}
}

func Benchmark100MiBClean(b *testing.B) {
	payload := makePayload("The quick brown fox jumps over the lazy dog 0123456789. ", 100<<20)
	opts := unbake.DefaultOptions()
	opts.MaxInputBytes = 128 << 20
	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = unbake.Repair(payload, opts)
	}
}

func BenchmarkDirectReversalBaseline1KiB(b *testing.B) {
	payload := makePayload("Welcome to the cafÃ© in MÃ¼nchen â€” itâ€™s â‚¬10! ", 1<<10)
	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	b.ResetTimer()
	var buf []byte
	for i := 0; i < b.N; i++ {
		buf, _ = encodings.SloppyWindows1252.Encode(payload, buf, false)
		_, _, _ = encodings.DecodeUTF8Variants(buf)
	}
}
