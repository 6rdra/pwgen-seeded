package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	length := fs.Int("length", 20, "password length (4-256)")
	seed := fs.Uint64("seed", 0, "deterministic seed; 0 uses a fixed default stream")
	count := fs.Int("count", 1, "how many passwords to print")
	charset := fs.String("charset", "default", "preset name or literal character set")
	charsetFile := fs.String("charset-file", "", "read characters from file, - for stdin")
	noAmbiguous := fs.Bool("no-ambiguous", false, "drop look-alike characters")
	list := fs.Bool("list", false, "print preset names and exit")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *list {
		out := bufio.NewWriter(stdout)
		for _, name := range presetNames() {
			fmt.Fprintf(out, "%s\t%s\n", name, presets[name])
		}
		out.Flush()
		return 0
	}
	if err := validate(*length, *count); err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}
	pool, err := resolveCharset(*charset, *charsetFile, *noAmbiguous)
	if err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}
	gen := newRNG(*seed)
	out := bufio.NewWriter(stdout)
	defer out.Flush()
	for i := 0; i < *count; i++ {
		if _, err := fmt.Fprintln(out, generate(gen, pool, *length)); err != nil {
			return 1
		}
	}
	return 0
}
