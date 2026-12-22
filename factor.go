package main

import (
	"fmt"
	"math/big"
	"slices"
)

// farthest is the largest number factor tries to divide by. Every number of 14 digits or fewer
// that is not prime has a factor below it.
const farthest = 10_000_000

// factorOf returns the primes whose product is v, from least to greatest: 360 is (2, 2, 2, 3, 3, 5).
func factorOf(c *calc, v value) (value, error) {
	x, ok := v.(*big.Rat)
	if !ok || !x.IsInt() || x.Cmp(big.NewRat(2, 1)) < 0 {
		return nil, fmt.Errorf("factor takes a whole number that is 2 or more, not %s", format(v))
	}
	if size(x) > 10000 {
		return nil, errTooLarge
	}
	tries := farthest
	if r := new(big.Int).Sqrt(x.Num()); r.Cmp(big.NewInt(farthest)) < 0 {
		tries = int(r.Int64())
	}
	if err := c.step(tries / 1000); err != nil {
		return nil, err
	}
	small, rest, _ := smallFactors(x.Num())
	large, rest := largeFactors(rest)
	var primes list
	for _, f := range slices.Concat(small, large) {
		for range f.e {
			primes = append(primes, new(big.Rat).SetInt(f.p))
		}
	}
	if rest.Cmp(big.NewInt(1)) > 0 {
		if !rest.ProbablyPrime(20) {
			return nil, fmt.Errorf("the factors of %s are too large to find", format(v))
		}
		primes = append(primes, new(big.Rat).SetInt(rest))
	}
	return newList(primes)
}

// largeFactors divides m, which has no factor up to bound, by each one up to farthest.
// It returns those, and what is left of m. It leaves alone a prime, and a number of more than 64 bits.
func largeFactors(m *big.Int) ([]factor, *big.Int) {
	if !m.IsUint64() || m.ProbablyPrime(20) {
		return nil, m
	}
	var fs []factor
	n := m.Uint64()
	for d := uint64(bound | 1); d <= farthest && d*d <= n; d += 2 {
		for n%d == 0 {
			fs = append(fs, factor{new(big.Int).SetUint64(d), 1})
			n /= d
		}
	}
	return fs, new(big.Int).SetUint64(n)
}
