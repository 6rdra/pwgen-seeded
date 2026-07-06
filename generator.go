package main

import "fmt"

// Limits keep output readable and stop silly allocations.
const (
	minLength = 4
	maxLength = 256
	maxCount  = 1000
)

// rng is a xorshift64* generator: small, deterministic, and good enough for
// shaping passwords. It is not a cryptographic source.
type rng struct {
	state uint64
}

func newRNG(seed uint64) *rng {
	if seed == 0 {
		seed = 0x9e3779b97f4a7c15
	}
	return &rng{state: seed}
}

func (r *rng) next() uint64 {
	x := r.state
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.state = x
	return x * 0x2545f4914f6cdd1d
}

// intn returns a value in [0,n).
func (r *rng) intn(n int) int {
	return int(r.next() % uint64(n))
}

// generate builds one password by picking runes from the pool.
func generate(r *rng, pool string, length int) string {
	runes := []rune(pool)
	out := make([]rune, length)
	for i := range out {
		out[i] = runes[r.intn(len(runes))]
	}
	return string(out)
}

// validate checks flag values before any work happens.
func validate(length, count int) error {
	if length < minLength || length > maxLength {
		return fmt.Errorf("length must be between %d and %d, got %d", minLength, maxLength, length)
	}
	if count < 1 || count > maxCount {
		return fmt.Errorf("count must be between 1 and %d, got %d", maxCount, count)
	}
	return nil
}
