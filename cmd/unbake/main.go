// Command unbake detects and repairs mojibake in UTF-8 text from stdin or a file.
// Repaired text is written to stdout; explanations and diagnostics are written to stderr.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/piperland/unbake"
)

const version = "v0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("unbake", flag.ContinueOnError)
	fs.SetOutput(stderr)

	filePath := fs.String("file", "", "read input from file instead of stdin (never modified in place)")
	detectOnly := fs.Bool("detect", false, "detect mojibake without modifying output")
	explain := fs.Bool("explain", false, "print applied repair steps and diagnostics to stderr")
	policyFlag := fs.String("policy", "conservative", "repair policy: conservative or permissive")
	maxBytes := fs.Int("max-bytes", unbake.DefaultMaxInputBytes, "maximum allowed input size in bytes")
	showVersion := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintf(stdout, "unbake %s\n", version)
		return 0
	}

	var opts unbake.Options
	switch *policyFlag {
	case "conservative":
		opts = unbake.DefaultOptions()
	case "permissive":
		opts = unbake.PermissiveOptions()
	default:
		fmt.Fprintf(stderr, "unbake: invalid policy %q (expected conservative or permissive)\n", *policyFlag)
		return 2
	}

	if *maxBytes <= 0 {
		fmt.Fprintf(stderr, "unbake: -max-bytes must be positive\n")
		return 2
	}
	opts.MaxInputBytes = *maxBytes
	opts.CollectDiagnostics = *explain

	var reader io.Reader = stdin
	if *filePath != "" {
		f, err := os.Open(*filePath)
		if err != nil {
			fmt.Fprintf(stderr, "unbake: %v\n", err)
			return 1
		}
		defer f.Close()
		reader = f
	}

	// Read up to maxBytes + 1 so oversized inputs fail fast without unbounded buffering.
	raw, err := io.ReadAll(io.LimitReader(reader, int64(opts.MaxInputBytes)+1))
	if err != nil {
		fmt.Fprintf(stderr, "unbake: read error: %v\n", err)
		return 1
	}
	if len(raw) > opts.MaxInputBytes {
		fmt.Fprintf(stderr, "unbake: %v\n", unbake.ErrInputTooLarge)
		return 1
	}

	input := string(raw)

	if *detectOnly {
		det, err := unbake.DetectWithOptions(input, opts)
		if err != nil {
			fmt.Fprintf(stderr, "unbake: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "corrupted=%v ambiguous=%v unrecoverable=%v valid_utf8=%v signals=%d candidates=%v reason=%q\n",
			det.Corrupted, det.Ambiguous, det.Unrecoverable, det.ValidUTF8, det.Signals, det.Candidates, det.Reason)
		return 0
	}

	res, err := unbake.Repair(input, opts)
	if err != nil {
		fmt.Fprintf(stderr, "unbake: %v\n", err)
		return 1
	}

	if _, err := io.WriteString(stdout, res.Text); err != nil {
		fmt.Fprintf(stderr, "unbake: write error: %v\n", err)
		return 1
	}

	if *explain {
		fmt.Fprintf(stderr, "changed=%v passes=%d transformations=%d converged=%v partial_recovery=%v ambiguous=%v\n",
			res.Changed, res.Passes, res.Transformations, res.Converged, res.PartialRecovery, res.Ambiguous)
		for i, st := range res.Steps {
			fmt.Fprintf(stderr, "  step %d: pass=%d kind=%s %s -> %s", i+1, st.Pass, st.Kind, st.FromEncoding, st.ToEncoding)
			if st.Detail != "" {
				fmt.Fprintf(stderr, " (%s)", st.Detail)
			}
			fmt.Fprintln(stderr)
		}
		for _, d := range res.Diagnostics {
			fmt.Fprintf(stderr, "  diag [pass=%d %s]: %s\n", d.Pass, d.Code, d.Message)
		}
	}

	return 0
}
