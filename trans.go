package main

import (
	"errors"
	"math/big"
)

// A trans is c × πᵃ × eᵇ, such as 2π/3, with c ≠ 0 and a, b not both 0.
// It keeps multiples of π exact, so sin(π/6) can be exactly 1/2.
type trans struct {
	c     *big.Rat
	pi, e int
}

// newTrans returns c × πᵃ × eᵇ, as a fraction when a and b are 0.
func newTrans(c *big.Rat, a, b int) (value, error) {
	switch {
	case c.Sign() == 0:
		return new(big.Rat), nil
	case a == 0 && b == 0:
		return c, nil
	case max(a, -a) > maxPower || max(b, -b) > maxPower:
		return nil, errTooLarge
	}
	return &trans{c: c, pi: a, e: b}, nil
}

func isTrans(v value) bool {
	_, ok := v.(*trans)
	return ok
}

// constants are the numbers pfm names: π and e. They cannot be redefined.
var constants = map[string]value{
	"π": &trans{c: big.NewRat(1, 1), pi: 1},
	"e": &trans{c: big.NewRat(1, 1), e: 1},
}

// degree is 1°, which is π/180.
var degree = &trans{c: big.NewRat(1, 180), pi: 1}

// tparts returns a fraction or a trans as c, a, and b in c × πᵃ × eᵇ.
func tparts(v value) (*big.Rat, int, int) {
	if t, ok := v.(*trans); ok {
		return t.c, t.pi, t.e
	}
	return v.(*big.Rat), 0, 0
}

// transArith does arithmetic when a or b is a trans. Only like terms add exactly:
// π + π is 2π, but 1 + π is approximate.
func transArith(op string, a, b value) (value, error) {
	_, sa := a.(*surd)
	_, sb := b.(*surd)
	if sa || sb {
		return approxArith(op, a, b)
	}
	c1, a1, b1 := tparts(a)
	c2, a2, b2 := tparts(b)
	switch op {
	case "+", "-":
		if a1 != a2 || b1 != b2 {
			return approxArith(op, a, b)
		}
		if op == "+" {
			return newTrans(new(big.Rat).Add(c1, c2), a1, b1)
		}
		return newTrans(new(big.Rat).Sub(c1, c2), a1, b1)
	case "×":
		return newTrans(new(big.Rat).Mul(c1, c2), a1+a2, b1+b2)
	}
	if c2.Sign() == 0 {
		return nil, errors.New("cannot divide by zero")
	}
	return newTrans(new(big.Rat).Quo(c1, c2), a1-a2, b1-b2)
}

// decimal returns t as a fraction, to about 90 digits.
func (t *trans) decimal() *big.Rat {
	f := flt(t.c)
	for _, p := range []struct {
		x *big.Float
		k int
	}{{piF, t.pi}, {eF, t.e}} {
		// Square x for each binary digit of k, so e¹⁰⁰⁰⁰ takes 14 squares, not 10,000 products.
		x := new(big.Float).Set(p.x)
		for k := max(p.k, -p.k); k > 0; k /= 2 {
			if k%2 == 1 && p.k > 0 {
				f.Mul(f, x)
			} else if k%2 == 1 {
				f.Quo(f, x)
			}
			x.Mul(x, x)
		}
	}
	return ratOf(f)
}
