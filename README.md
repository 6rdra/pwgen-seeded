# pwgen-seeded

Deterministic password generator for fixtures, test data and throwaway
credentials. Same seed and charset always produce the same stream, which makes
it usable inside snapshot tests and seeded demo environments.

## What it does

- Draws characters from a pool with a xorshift64* generator, so output repeats
  exactly when the seed repeats.
- Ships presets: `default`, `alnum`, `lower`, `digits`, `symbols`, and `dns`
  (lowercase, digits and hyphen for label-shaped test data).
- Accepts a literal `--charset` string or a `--charset-file` where each line
  adds characters and `#` starts a comment.
- `--no-ambiguous` drops `I l 1 O 0 o |` and friends before generation.
- Prints one password per line; `--count` controls how many.

## Usage

    go run . --length 20 --seed 3
    # -> one 20 character password, repeatable

    go run . --length 16 --seed 3 --count 3 --charset dns
    go run . --length 24 --no-ambiguous --charset alnum
    go run . --list

Reading a pool from a file or stdin:

    printf 'abc123\n# symbols below\n!@#\n' > pool.txt
    go run . --charset-file pool.txt --length 12 --seed 9

## Caveats

- The generator is not cryptographic. Use it for test fixtures and demo data,
  not for account passwords.
- Length is clamped to 4..256 and count to 1..1000; anything outside exits 2.
- `--seed 0` falls back to a fixed built-in stream, so it is still repeatable.
- Character pools are de-duplicated and must hold at least two distinct runes.

## Tests

    go test ./...
    go vet ./...
