package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
)

// A value is a number (a *big.Rat, a sum, or an *approx), a bool, a ratio,
// a set, a list, or a numbers, which is an infinite set such as ℕ.
type value any

// A ratio such as 3 : 4, kept in lowest terms.
type ratio []*big.Int

// maxIndex is the deepest root pfm takes: ¹⁰⁰√x.
const maxIndex = 100

// maxPower is the largest power of π or e kept exactly: e¹⁰⁰⁰⁰.
const maxPower = 10_000

// limit caps the size of every number, in bits, so a huge one cannot hang the program.
const limit = 1_000_000

var errTooLarge = errors.New("result too large")

func isNumber(v value) bool {
	switch v.(type) {
	case *big.Rat, sum, *approx:
		return true
	}
	return false
}

// near returns the number v as a fraction, and the most that can be off by.
func near(v value) (x, err *big.Rat) {
	switch v := v.(type) {
	case sum:
		return v.near()
	case *approx:
		return v.x, v.err
	}
	return v.(*big.Rat), new(big.Rat)
}

// decimal returns the number v as a fraction, approximating a sum such as 1 + √2.
func decimal(v value) *big.Rat {
	x, _ := near(v)
	return x
}

func isZero(v value) bool {
	x, ok := v.(*big.Rat)
	return ok && x.Sign() == 0
}

// times returns the fraction x times the number v.
func times(x *big.Rat, v value) value {
	if x.Sign() == 0 {
		return new(big.Rat)
	}
	switch v := v.(type) {
	case sum:
		s := slices.Clone(v)
		for i := range s {
			s[i].c = new(big.Rat).Mul(x, s[i].c)
		}
		return s
	case *approx:
		return roundApprox(new(big.Rat).Mul(x, v.x), new(big.Rat).Mul(new(big.Rat).Abs(x), v.err))
	}
	return new(big.Rat).Mul(x, v.(*big.Rat))
}

func size(x *big.Rat) int { return max(x.Num().BitLen(), x.Denom().BitLen()) }

func sizeOf(v value) int {
	if a, ok := v.(*approx); ok {
		return size(a.x)
	}
	n := 0
	for _, t := range terms(v) {
		n = max(n, size(t.c), t.r.BitLen())
	}
	return n
}

func makeRatio(vs []value) (value, error) {
	l := big.NewInt(1)
	for _, v := range vs {
		x, ok := v.(*big.Rat)
		if !ok {
			return nil, fmt.Errorf("a ratio needs whole numbers or fractions, not %s", format(v))
		}
		l.Mul(l, new(big.Int).Quo(x.Denom(), new(big.Int).GCD(nil, nil, l, x.Denom())))
	}
	g, positive := new(big.Int), false
	var t ratio
	for _, v := range vs {
		x := v.(*big.Rat)
		n := new(big.Int).Mul(x.Num(), new(big.Int).Quo(l, x.Denom()))
		g.GCD(nil, nil, g, new(big.Int).Abs(n))
		positive = positive || n.Sign() > 0
		t = append(t, n)
	}
	if g.Sign() == 0 {
		return nil, errors.New("a ratio needs a term that is not zero")
	}
	if !positive {
		g.Neg(g)
	}
	for _, n := range t {
		n.Quo(n, g)
	}
	return t, nil
}
