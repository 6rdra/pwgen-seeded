package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestZeroSeedIsStable(t *testing.T) {
	first := generate(newRNG(0), "abc123", 16)
	second := generate(newRNG(0), "abc123", 16)
	if first != second {
		t.Fatalf("seed 0 drifted: %q vs %q", first, second)
	}
}

func TestRunCharsetFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pool.txt")
	if err := os.WriteFile(path, []byte("xy\n# comment\nz\n"), 0o644); err != nil {
		t.Fatalf("write pool: %v", err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"--charset-file", path, "--length", "8", "--seed", "5"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr.String())
	}
	for _, r := range stdout.String() {
		if r != '\n' && r != 'x' && r != 'y' && r != 'z' {
			t.Fatalf("rune %q outside file pool", r)
		}
	}
}
