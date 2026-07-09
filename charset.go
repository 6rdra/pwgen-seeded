package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Character groups used to build the built-in presets.
const (
	lowerChars     = "abcdefghijklmnopqrstuvwxyz"
	upperChars     = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars     = "0123456789"
	symbolChars    = "!@#$%^&*()-_=+[]{};:,.?"
	ambiguousChars = "Il1O0o|`'\""
)

// presets maps a flag value to the raw character pool.
var presets = map[string]string{
	"default": lowerChars + upperChars + digitChars + symbolChars,
	"alnum":   lowerChars + upperChars + digitChars,
	"lower":   lowerChars,
	"digits":  digitChars,
	"symbols": symbolChars,
	"dns":     lowerChars + digitChars + "-",
}

// presetNames returns the preset keys in a stable order for -list.
func presetNames() []string {
	return []string{"alnum", "default", "digits", "dns", "lower", "symbols"}
}

// normalizeCharset removes duplicates while keeping the first position of
// every rune. A pool needs at least two distinct characters to be useful.
func normalizeCharset(raw string) (string, error) {
	seen := make(map[rune]bool, len(raw))
	var b strings.Builder
	for _, r := range raw {
		if seen[r] {
			continue
		}
		seen[r] = true
		b.WriteRune(r)
	}
	out := b.String()
	if len([]rune(out)) < 2 {
		return "", fmt.Errorf("charset needs at least 2 distinct characters, got %q", raw)
	}
	return out, nil
}

// stripAmbiguous drops characters that are easy to confuse in print.
func stripAmbiguous(pool string) string {
	drop := make(map[rune]bool, len(ambiguousChars))
	for _, r := range ambiguousChars {
		drop[r] = true
	}
	var b strings.Builder
	for _, r := range pool {
		if !drop[r] {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// readCharsetFile scans one charset per line, ignoring blanks and # comments.
func readCharsetFile(path string) (string, error) {
	var src io.Reader
	if path == "-" {
		src = os.Stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer f.Close()
		src = f
	}
	scanner := bufio.NewScanner(src)
	var b strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		b.WriteString(line)
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return b.String(), nil
}

// resolveCharset turns flag input into a usable pool.
func resolveCharset(name, file string, noAmbiguous bool) (string, error) {
	raw := name
	if file != "" {
		loaded, err := readCharsetFile(file)
		if err != nil {
			return "", err
		}
		raw = loaded
	} else if preset, ok := presets[name]; ok {
		raw = preset
	}
	if noAmbiguous {
		raw = stripAmbiguous(raw)
	}
	return normalizeCharset(raw)
}
