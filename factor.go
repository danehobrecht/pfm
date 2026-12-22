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
	fs, err := c.primes(x.Num())
	if err != nil {
		return nil, err
	}
	var all list
	for _, f := range fs {
		for range f.e {
			all = append(all, new(big.Rat).SetInt(f.p))
		}
	}
	return newList(all)
}

// primes returns the primes in m, a whole number above 0, and how many there are of each.
func (c *calc) primes(m *big.Int) ([]factor, error) {
	if m.BitLen() > 10000 {
		return nil, errTooLarge
	}
	tries := farthest
	if r := new(big.Int).Sqrt(m); r.Cmp(big.NewInt(farthest)) < 0 {
		tries = int(r.Int64())
	}
	if err := c.step(tries / 1000); err != nil {
		return nil, err
	}
	small, rest, _ := smallFactors(m)
	large, rest := largeFactors(rest)
	fs := slices.Concat(small, large)
	if rest.Cmp(one) > 0 {
		if !rest.ProbablyPrime(20) {
			return nil, fmt.Errorf("the factors of %s are too large to find", m)
		}
		fs = append(fs, factor{rest, 1})
	}
	return fs, nil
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
		e := 0
		for ; n%d == 0; n /= d {
			e++
		}
		if e > 0 {
			fs = append(fs, factor{new(big.Int).SetUint64(d), e})
		}
	}
	return fs, new(big.Int).SetUint64(n)
}
