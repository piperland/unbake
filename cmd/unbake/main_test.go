package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIStdinRepair(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"-explain"}, strings.NewReader("cafÃ©\n"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, errBuf.String())
	}
	if out.String() != "café\n" {
		t.Fatalf("stdout = %q, want %q", out.String(), "café\n")
	}
	if !strings.Contains(errBuf.String(), "changed=true") {
		t.Fatalf("expected explain output on stderr, got %q", errBuf.String())
	}
}

func TestCLIDetectOnly(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"-detect"}, strings.NewReader("FranÃ§ais"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "corrupted=true") {
		t.Fatalf("expected corrupted=true, got %q", out.String())
	}
}

func TestCLIFileReadWithoutModifyingInPlace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	orig := "MÃ¼nchen"
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	code := run([]string{"-file", path}, strings.NewReader(""), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, errBuf.String())
	}
	if out.String() != "München" {
		t.Fatalf("stdout = %q, want %q", out.String(), "München")
	}
	// Verify original file untouched.
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != orig {
		t.Fatalf("input file was modified in place: got %q", string(after))
	}
}

func TestCLIErrorsAndFlags(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"-version"}, strings.NewReader(""), &out, &errBuf); code != 0 || !strings.Contains(out.String(), "unbake") {
		t.Fatalf("version failed: code=%d out=%q", code, out.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"-policy", "bogus"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 for invalid policy, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"-max-bytes", "3"}, strings.NewReader("cafÃ©"), &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 for oversized input, got %d", code)
	}
}
