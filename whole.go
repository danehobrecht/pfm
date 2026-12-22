package main

import (
	"fmt"
	"math/big"
)

// Notation that works on one number: n!, |x|, ⌊x⌋, ⌈x⌉.

func factorial(v value) (value, error) {
	x, ok := v.(*big.Rat)
	if !ok || !x.IsInt() || x.Sign() < 0 {
		return nil, fmt.Errorf("! needs a whole number that is 0 or more, not %s", format(v))
	}
	if x.Num().Cmp(big.NewInt(100000)) > 0 {
		return nil, errTooLarge
	}
	n := new(big.Int).MulRange(1, x.Num().Int64())
	if n.BitLen() > limit {
		return nil, errTooLarge
	}
	return new(big.Rat).SetInt(n), nil
}

// absolute returns |v|: the size of a number, or how many members a set has.
func absolute(v value) (value, error) {
	if s, ok := v.(set); ok {
		return big.NewRat(int64(len(s)), 1), nil
	}
	if s, ok := v.(numbers); ok {
		return nil, fmt.Errorf("%s is infinite, so pfm cannot give its size", s)
	}
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot take the absolute value of %s", format(v))
	}
	if decimal(v).Sign() < 0 {
		return times(big.NewRat(-1, 1), v), nil
	}
	return v, nil
}

// whole returns ⌊v⌋ for op "floor" and ⌈v⌉ for "ceil".
func whole(op string, v value) (value, error) {
	name := map[string]string{"floor": "floor", "ceil": "ceiling"}[op]
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot take the %s of %s", name, format(v))
	}
	x := decimal(v)
	n := new(big.Int).Div(x.Num(), x.Denom()) // rounds down, since the denominator is positive
	if e := off(v); e.Sign() > 0 {
		// A whole number that v might be, or be on either side of, leaves no way to tell.
		f := new(big.Rat).SetInt(n)
		if gap(x, f).Cmp(e) <= 0 || gap(x, f.Add(f, big.NewRat(1, 1))).Cmp(e) <= 0 {
			return nil, fmt.Errorf("cannot tell the %s of %s, since it is approximate and close to a whole number", name, format(v))
		}
	}
	if op == "ceil" && !x.IsInt() {
		n.Add(n, big.NewInt(1))
	}
	return new(big.Rat).SetInt(n), nil
}

// Whole numbers.

func ints(name string, vs ...value) ([]*big.Int, error) {
	var ns []*big.Int
	for _, v := range vs {
		x, ok := v.(*big.Rat)
		if !ok || !x.IsInt() {
			return nil, fmt.Errorf("%s takes whole numbers, not %s", name, format(v))
		}
		ns = append(ns, x.Num())
	}
	return ns, nil
}

func gcdOf(a, b value) (value, error) {
	n, err := ints("gcd", a, b)
	if err != nil {
		return nil, err
	}
	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(n[0]), new(big.Int).Abs(n[1]))
	return new(big.Rat).SetInt(g), nil
}

func lcmOf(a, b value) (value, error) {
	n, err := ints("lcm", a, b)
	if err != nil {
		return nil, err
	}
	if n[0].Sign() == 0 || n[1].Sign() == 0 {
		return new(big.Rat), nil
	}
	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(n[0]), new(big.Int).Abs(n[1]))
	l := new(big.Int).Mul(n[0], n[1])
	return new(big.Rat).SetInt(l.Abs(l).Quo(l, g)), nil
}

// divides reports whether b is a whole number times a.
func divides(a, b value) (bool, error) {
	n, err := ints("∣", a, b)
	if err != nil {
		return false, err
	}
	if n[0].Sign() == 0 {
		return n[1].Sign() == 0, nil
	}
	return new(big.Int).Rem(n[1], n[0]).Sign() == 0, nil
}

// pick returns the larger of a and b when want is 1, the smaller when it is -1.
func pick(a, b value, want int) (value, error) {
	n, err := cmpReal(a, b)
	if err != nil && (isApprox(a) || isApprox(b)) {
		// Too close to tell, so either will do, if its error covers the other.
		return newApprox(decimal(a), new(big.Rat).Add(off(a), new(big.Rat).Add(off(b), off(b))))
	}
	if err != nil {
		return nil, err
	}
	if n == -want {
		return b, nil
	}
	return a, nil
}

// choose returns C(n, r), the ways to choose r things from n.
func choose(a, b value) (value, error) {
	k, err := ints("C", a, b)
	if err != nil {
		return nil, err
	}
	n, r := k[0], k[1]
	switch {
	case n.Sign() < 0:
		return nil, fmt.Errorf("C(n, r) needs n to be 0 or more, not %s", n)
	case r.Sign() < 0 || r.Cmp(n) > 0:
		return new(big.Rat), nil
	}
	if s := new(big.Int).Sub(n, r); s.Cmp(r) < 0 {
		r = s
	}
	if !n.IsInt64() || r.Int64() > limit || r.Int64()*int64(n.BitLen()) > limit {
		return nil, errTooLarge
	}
	return new(big.Rat).SetInt(new(big.Int).Binomial(n.Int64(), r.Int64())), nil
}
