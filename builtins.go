package main

import (
	"fmt"
	"math/big"
	"strings"
)

// The functions math already names.

var builtins = newBuiltins()

// logBase is log with a base written below it: log₂ 8. It takes the base, then the number.
var logBase = &builtin{names: []string{"log"}, n: 2, do: func(c *calc, a []value) (value, error) {
	return logOf(a[0].(*big.Rat), a[1])
}}

// newBuiltins returns the builtins, each under all its names: the main one, then its others.
func newBuiltins() map[string]*builtin {
	one := func(names string, f func(*calc, value) (value, error)) *builtin {
		return &builtin{names: strings.Fields(names), n: 1, do: func(c *calc, a []value) (value, error) { return f(c, a[0]) }}
	}
	two := func(names string, f func(value, value) (value, error)) *builtin {
		return &builtin{names: strings.Fields(names), n: 2, do: func(c *calc, a []value) (value, error) { return f(a[0], a[1]) }}
	}
	many := func(names string, f func(value, value) (value, error)) *builtin {
		return &builtin{names: strings.Fields(names), n: 2, more: true, do: func(c *calc, a []value) (v value, err error) {
			v = a[0]
			for _, x := range a[1:] {
				if v, err = f(v, x); err != nil {
					return nil, err
				}
			}
			return v, nil
		}}
	}
	sin, cos, tan := one("sin", sinOf), one("cos", cosOf), one("tan", quotient("tan", sinOf, cosOf))
	sin.inv, cos.inv, tan.inv = one("sin⁻¹ arcsin", asinOf), one("cos⁻¹ arccos", acosOf), one("tan⁻¹ arctan", atanOf)
	all := map[string]*builtin{}
	for _, b := range []*builtin{
		sin, cos, tan, sin.inv, cos.inv, tan.inv,
		one("sec", quotient("sec", unit, cosOf)),
		one("csc cosec", quotient("csc", unit, sinOf)),
		one("cot", quotient("cot", cosOf, sinOf)),
		one("ln", lnOf),
		one("log", func(c *calc, v value) (value, error) { return logOf(big.NewRat(10, 1), v) }),
		one("factor", factorOf),
		many("gcd hcf gcf", gcdOf),
		many("lcm", lcmOf),
		many("max", func(a, b value) (value, error) { return pick(a, b, 1) }),
		many("min", func(a, b value) (value, error) { return pick(a, b, -1) }),
		two("C", choose),
	} {
		for _, name := range b.names {
			all[name] = b
		}
	}
	return all
}

func unit(c *calc, v value) (value, error) { return big.NewRat(1, 1), nil }

// Logarithms are exact when the answer is a whole number or one over one: log 1000 = 3.

func positive(name string, v value) error {
	if n, err := cmpReal(v, new(big.Rat)); err != nil || n <= 0 {
		return fmt.Errorf("%s takes a number above 0, not %s", name, format(v))
	}
	return nil
}

func lnOf(c *calc, v value) (value, error) {
	if err := positive("ln", v); err != nil {
		return nil, err
	}
	if s, ok := v.(sum); ok && len(s) == 1 && s[0].e != 0 {
		if b := int64(s[0].e); exactlyEqual(v, sum{{c: big.NewRat(1, 1), k: 1, r: one, e: int(b)}}) {
			return big.NewRat(b, 1), nil // ln eᵇ is b
		}
	}
	if x, ok := v.(*big.Rat); ok && x.Cmp(big.NewRat(1, 1)) == 0 {
		return new(big.Rat), nil
	}
	return approxLn(v)
}

// logOf returns the log of v to base b, a whole number of 2 or more.
func logOf(b *big.Rat, v value) (value, error) {
	name := "log"
	if b.Cmp(big.NewRat(10, 1)) != 0 {
		name += subText(b.Num().String())
	}
	if err := positive(name, v); err != nil {
		return nil, err
	}
	if x, ok := v.(*big.Rat); ok {
		if k, ok := powerOf(b.Num(), x); ok {
			return k, nil
		}
		if k, ok := powerOf(x.Num(), b); ok && x.IsInt() && k.Sign() != 0 {
			return k.Inv(k), nil // log₄ 2 is 1/2
		}
	}
	l, err := approxLn(v)
	if err != nil {
		return nil, err
	}
	m, err := approxLn(b)
	if err != nil {
		return nil, err
	}
	return approxArith("÷", l, m)
}

// powerOf returns k when x is bᵏ for a whole number k, with b ≥ 2.
// It estimates k from ln x ÷ ln b, then checks it exactly.
func powerOf(b *big.Int, x *big.Rat) (*big.Rat, bool) {
	if b.Cmp(big.NewInt(2)) < 0 {
		return nil, false
	}
	n, sign := x.Num(), int64(1)
	if n.Cmp(big.NewInt(1)) == 0 {
		n, sign = x.Denom(), -1
	} else if !x.IsInt() {
		return nil, false
	}
	l := lnF(new(big.Rat).SetInt(n))
	k, _ := l.Quo(l, lnF(new(big.Rat).SetInt(b))).Add(l, big.NewFloat(0.5)).Int64()
	if k < 0 || k*int64(b.BitLen()) > limit+64 || new(big.Int).Exp(b, big.NewInt(k), nil).Cmp(n) != 0 {
		return nil, false
	}
	return big.NewRat(sign*k, 1), true
}
