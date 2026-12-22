package main

import (
	"errors"
	"fmt"
	"math/big"
)

// A value is a number (a *big.Rat, a *surd, a *trans, or an *approx), a bool, a ratio,
// a set, a list, or a numbers, which is an infinite set such as ℕ.
type value any

// A surd is c × ᵏ√r, a real number that is not rational:
// r > 1 has no factor that is a kth power, and k is as small as it can be.
type surd struct {
	c *big.Rat
	k int
	r *big.Int
}

// A ratio such as 3 : 4, kept in lowest terms.
type ratio []*big.Int

// maxIndex is the deepest root pfm takes: ¹⁰⁰√x.
const maxIndex = 100

// maxPower is the largest power of π or e kept exactly: e¹⁰⁰⁰⁰.
const maxPower = 10_000

// limit caps the size of every number, in bits, so a huge one cannot hang the program.
const limit = 1_000_000

var (
	errTooLarge = errors.New("result too large")
	errHuge     = errors.New("this root is too large to simplify")
)

func isNumber(v value) bool {
	switch v.(type) {
	case *big.Rat, *surd, *trans, *approx:
		return true
	}
	return false
}

// decimal returns the number v as a fraction, approximating a surd.
func decimal(v value) *big.Rat {
	switch v := v.(type) {
	case *surd:
		return new(big.Rat).Mul(v.c, approxRoot(new(big.Rat).SetInt(v.r), v.k))
	case *trans:
		return v.decimal()
	case *approx:
		return v.x
	}
	return v.(*big.Rat)
}

func isZero(v value) bool {
	x, ok := v.(*big.Rat)
	return ok && x.Sign() == 0
}

// parts returns the number v as c × ᵏ√r. A fraction is c × ¹√1.
func parts(v value) (*big.Rat, int, *big.Int) {
	if s, ok := v.(*surd); ok {
		return s.c, s.k, s.r
	}
	return v.(*big.Rat), 1, big.NewInt(1)
}

// times returns the fraction x times the number v.
func times(x *big.Rat, v value) value {
	if x.Sign() == 0 {
		return new(big.Rat)
	}
	switch v := v.(type) {
	case *surd:
		return &surd{c: new(big.Rat).Mul(x, v.c), k: v.k, r: v.r}
	case *trans:
		return &trans{c: new(big.Rat).Mul(x, v.c), pi: v.pi, e: v.e}
	case *approx:
		return roundApprox(new(big.Rat).Mul(x, v.x), new(big.Rat).Mul(new(big.Rat).Abs(x), v.err))
	}
	return new(big.Rat).Mul(x, v.(*big.Rat))
}

func size(x *big.Rat) int { return max(x.Num().BitLen(), x.Denom().BitLen()) }

func sizeOf(v value) int {
	switch v := v.(type) {
	case *approx:
		return size(v.x)
	case *trans:
		return size(v.c)
	}
	co, _, r := parts(v)
	return max(size(co), r.BitLen())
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
