package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestRunNegative checks the negative-test path without needing miniPerl.
// The fake executable emits the expected diagnostic and exits non-zero.
func TestRunNegative(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script fixture")
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.pl"), []byte("local $x;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "error.txt"), []byte("local is not supported\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	exe := filepath.Join(dir, "fake-miniperl")
	script := "#!/bin/sh\necho 'local is not supported' >&2\nexit 1\n"
	if err := os.WriteFile(exe, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	tc := testCase{name: "negative/fake", dir: dir, negative: true}
	ok, detail := runNegative(context.Background(), tc, exe, dir)
	if !ok {
		t.Fatalf("runNegative failed: %s", detail)
	}

	// A successful process must not satisfy a negative test.
	okScript := "#!/bin/sh\nexit 0\n"
	if err := os.WriteFile(exe, []byte(okScript), 0o755); err != nil {
		t.Fatal(err)
	}
	ok, _ = runNegative(context.Background(), tc, exe, dir)
	if ok {
		t.Fatal("runNegative accepted a zero exit")
	}
}
