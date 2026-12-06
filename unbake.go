// Package unbake automatically detects and repairs mojibake and related
// character-decoding corruption in Unicode text.
//
// By default, Unbake operates conservatively: it repairs only sufficiently
// supported encoding corruption, leaves clean text untouched, avoids silent
// normalization, and never fabricates missing characters.
//
// For simple usage with conservative defaults:
//
//	fixed := unbake.Fix("cafÃ©") // "café"
//
// For detailed diagnostics, custom policies, resource limits, or explicit
// error handling, use Repair and DetectWithOptions.
package unbake

// Policy controls how conservatively Unbake accepts encoding repair candidates.
type Policy uint8

const (
	// PolicyConservative is the default policy. It repairs only strongly
	// supported corruption patterns, preserves clean and ambiguous text,
	// and avoids lossy sequence collapsing.
	PolicyConservative Policy = iota

	// PolicyPermissive accepts additional repair passes, broader mixed-text
	// recovery, and lossy mojibake sequence collapsing (to U+FFFD, never
	// fabricating missing characters).
	PolicyPermissive
)

// String returns the canonical name of the policy.
func (p Policy) String() string {
	switch p {
	case PolicyConservative:
		return "conservative"
	case PolicyPermissive:
		return "permissive"
	default:
		return "unknown"
	}
}

// Normalization selects an optional Unicode normalization form.
// By default (NormNone), Unbake performs no Unicode normalization.
type Normalization uint8

const (
	NormNone Normalization = iota
	NormNFC
	NormNFD
	NormNFKC
	NormNFKD
)

// String returns the canonical name of the normalization form.
func (n Normalization) String() string {
	switch n {
	case NormNone:
		return "none"
	case NormNFC:
		return "NFC"
	case NormNFD:
		return "NFD"
	case NormNFKC:
		return "NFKC"
	case NormNFKD:
		return "NFKD"
	default:
		return "unknown"
	}
}

// Default resource bounds.
const (
	DefaultMaxInputBytes  = 10 << 20 // 10 MiB
	DefaultMaxPasses      = 4
	PermissiveMaxPasses   = 8
	DefaultMaxDiagnostics = 64
	MaxAllowedPasses      = 16
)

// Options configures Repair and DetectWithOptions.
// The zero value of Options is valid and uses conservative defaults.
type Options struct {
	// Policy selects conservative (default) or permissive repair heuristics.
	Policy Policy

	// MaxPasses limits multi-layer repair iterations.
	// If <= 0, defaults to 4 for PolicyConservative and 8 for PolicyPermissive.
	MaxPasses int

	// MaxInputBytes rejects inputs larger than this byte length with ErrInputTooLarge.
	// If <= 0, defaults to DefaultMaxInputBytes (10 MiB).
	MaxInputBytes int

	// MaxOutputBytes rejects candidate outputs larger than this byte length with ErrOutputTooLarge.
	// If <= 0, defaults to max(2*len(input), DefaultMaxInputBytes).
	MaxOutputBytes int

	// MaxWorkUnits bounds total internal scanning/decoding work to prevent
	// algorithmic denial of service on adversarial inputs.
	// If <= 0, defaults to a linear multiple of input size.
	MaxWorkUnits int

	// MaxDiagnostics bounds the number of Diagnostic entries recorded when
	// CollectDiagnostics is true. If <= 0, defaults to DefaultMaxDiagnostics (64).
	MaxDiagnostics int

	// CollectDiagnostics enables recording human-readable diagnostic events in Result.Diagnostics.
	// Disabled by default to avoid unnecessary allocations.
	CollectDiagnostics bool

	// IncludeSnippets allows diagnostics to include short text excerpts.
	// Disabled by default so sensitive user text is not copied into diagnostics.
	IncludeSnippets bool

	// AllowLossyCollapse permits collapsing mojibake sequences that contain U+FFFD
	// (from lossy legacy decoding) into a single U+FFFD so surrounding intact mojibake
	// can still be repaired. Never fabricates missing characters.
	// Defaults to false in PolicyConservative and true in PolicyPermissive.
	AllowLossyCollapse *bool

	// RestoreNBSP permits restoring ASCII space (0x20) back to NBSP (0xA0) when
	// reversing mojibake where a downstream system replaced 0xA0 with 0x20.
	// Because this transformation is not strictly reversible from the input alone,
	// it defaults to false in PolicyConservative and true in PolicyPermissive.
	RestoreNBSP *bool

	// Optional non-mojibake transformations. All are disabled by default because
	// they can modify legitimate, correctly encoded text.
	RemoveBOM             bool
	NormalizeLineEndings  bool
	RemoveControlChars    bool
	RemoveTerminalEscapes bool
	DecodeHTMLEntities    bool
	Normalization         Normalization
}

// DefaultOptions returns an Options value populated with conservative defaults.
func DefaultOptions() Options {
	return Options{
		Policy:         PolicyConservative,
		MaxPasses:      DefaultMaxPasses,
		MaxInputBytes:  DefaultMaxInputBytes,
		MaxDiagnostics: DefaultMaxDiagnostics,
	}
}

// PermissiveOptions returns an Options value configured for permissive repair.
func PermissiveOptions() Options {
	allowLossy := true
	restoreNBSP := true
	return Options{
		Policy:             PolicyPermissive,
		MaxPasses:          PermissiveMaxPasses,
		MaxInputBytes:      DefaultMaxInputBytes,
		MaxDiagnostics:     DefaultMaxDiagnostics,
		AllowLossyCollapse: &allowLossy,
		RestoreNBSP:        &restoreNBSP,
	}
}

// Step describes a single reversible or optional transformation applied during Repair.
type Step struct {
	// Pass is the 1-based repair pass in which this step occurred (0 for optional post-transforms).
	Pass int
	// Kind is the transformation category: "whole", "segment", "c1", or "transform".
	Kind string
	// FromEncoding is the source encoding reversed (e.g. "latin-1", "sloppy-windows-1252").
	FromEncoding string
	// ToEncoding is the target decoding applied (e.g. "utf-8", "utf-8-variants", "windows-1252").
	ToEncoding string
	// Detail provides concise supplementary metadata (e.g. "restore_byte_a0", "lossy_collapse", or transform name).
	Detail string
}

// Diagnostic records an optional, bounded observation about a repair decision.
type Diagnostic struct {
	Pass    int
	Code    string
	Message string
	Snippet string // Empty unless Options.IncludeSnippets is true.
}

// Result holds the output and metadata of a Repair call.
type Result struct {
	// Text is the repaired UTF-8 string (or the original string if unchanged).
	Text string
	// Changed reports whether Text differs from the input string.
	Changed bool
	// Passes is the number of mojibake repair passes that modified the text.
	Passes int
	// Transformations is the total number of transformation steps applied.
	Transformations int
	// Steps lists the applied encoding and optional transformation steps.
	Steps []Step
	// PartialRecovery is true when some corruption was repaired or detected while
	// unrecoverable information loss (such as U+FFFD or truncated sequences) remained.
	PartialRecovery bool
	// Ambiguous is true when conflicting or insufficiently supported candidates
	// were encountered and conservatively preserved.
	Ambiguous bool
	// Converged is true when repair reached a stable fixed point within MaxPasses.
	Converged bool
	// Diagnostics contains optional bounded diagnostic entries when CollectDiagnostics is true.
	Diagnostics []Diagnostic
}

// Detection describes the non-mutating heuristic assessment of an input string.
type Detection struct {
	// Corrupted reports whether heuristic mojibake signals were detected and a
	// supported repair candidate exists.
	Corrupted bool
	// Ambiguous reports whether suspicious signals exist without a single
	// unambiguous repair under the active policy.
	Ambiguous bool
	// Unrecoverable reports whether the input contains invalid UTF-8 or
	// information-loss markers (such as U+FFFD) preventing complete restoration.
	Unrecoverable bool
	// ValidUTF8 reports whether the input string is valid UTF-8.
	ValidUTF8 bool
	// Candidates lists single-byte encodings that can reverse at least part of
	// the detected corruption into valid UTF-8.
	Candidates []string
	// Signals is the heuristic mojibake signal count (non-calibrated).
	Signals int
	// Reason provides a brief human-readable summary of the detection outcome.
	Reason string
}

// Fix repairs mojibake in text using conservative defaults.
//
// If text is already clean, invalid UTF-8, exceeds DefaultMaxInputBytes, or
// cannot be confidently repaired, Fix returns text unchanged. For clean ASCII
// and clean UTF-8 inputs, Fix performs zero heap allocations.
//
// Call Repair when you need typed errors, custom limits, policies, or step explanations.
func Fix(text string) string {
	res, err := Repair(text, Options{})
	if err != nil {
		return text
	}
	return res.Text
}

// Detect inspects text without modifying it using conservative defaults.
func Detect(text string) Detection {
	det, _ := DetectWithOptions(text, Options{})
	return det
}
