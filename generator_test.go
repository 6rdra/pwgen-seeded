package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	a := generate(newRNG(3), "abc123", 20)
	b := generate(newRNG(3), "abc123", 20)
	if a != b {
		t.Fatalf("same seed produced %q and %q", a, b)
	}
	if a == generate(newRNG(4), "abc123", 20) {
		t.Fatal("different seeds produced identical output")
	}
}

func TestGenerateLengthAndPool(t *testing.T) {
	pool := "abcdef"
	got := generate(newRNG(11), pool, 64)
	if len(got) != 64 {
		t.Fatalf("length = %d, want 64", len(got))
	}
	for _, r := range got {
		if !strings.ContainsRune(pool, r) {
			t.Fatalf("rune %q outside pool", r)
		}
	}
}

func TestNormalizeCharset(t *testing.T) {
	got, err := normalizeCharset("aabbcc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "abc" {
		t.Fatalf("normalize = %q, want abc", got)
	}
	if _, err := normalizeCharset("aaa"); err == nil {
		t.Fatal("expected error for single-character pool")
	}
}

func TestStripAmbiguous(t *testing.T) {
	got := stripAmbiguous("Il1O0oa")
	if strings.ContainsAny(got, "Il1O0o") {
		t.Fatalf("ambiguous runes survived: %q", got)
	}
	if got != "a" {
		t.Fatalf("strip = %q, want a", got)
	}
}

func TestRunSeedOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--length", "12", "--seed", "3"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 1 || len(lines[0]) != 12 {
		t.Fatalf("unexpected output %q", stdout.String())
	}
}

func TestRunRejectsShortLength(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--length", "2"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "length must be") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunCountAndList(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--count", "3", "--charset", "digits"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if got := len(strings.Split(strings.TrimSpace(stdout.String()), "\n")); got != 3 {
		t.Fatalf("lines = %d, want 3", got)
	}
	stdout.Reset()
	if code := run([]string{"--list"}, &stdout, &stderr); code != 0 {
		t.Fatalf("list exit = %d", code)
	}
	if !strings.Contains(stdout.String(), "dns") {
		t.Fatalf("list missing dns preset: %q", stdout.String())
	}
}
