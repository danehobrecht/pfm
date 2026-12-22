package main

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// member reports whether v is in the set s.
func member(v, s value) (bool, error) {
	if s, ok := s.(numbers); ok {
		return isIn(v, string(s))
	}
	xs, err := finite(s)
	if err != nil {
		return false, err
	}
	_, in := slices.BinarySearchFunc(xs, v, func(x, v value) int {
		n, e := order(x, v)
		if e != nil {
			err = e
		}
		return n
	})
	return in, err
}

// isIn reports whether v is in ℕ, ℤ, ℚ, ℝ, or ℙ.
func isIn(v value, set string) (bool, error) {
	if !isNumber(v) {
		return false, fmt.Errorf("%s is not a number", format(v))
	}
	if (isApprox(v) || mixesPiAndE(v)) && set != "ℝ" {
		// A number known to lie between two whole numbers is in none of ℤ, ℕ, and ℙ.
		if _, err := whole("floor", v); set == "ℚ" || err != nil || decimal(v).IsInt() {
			return false, fmt.Errorf("cannot tell whether %s is in %s", format(v), set)
		}
	}
	x, rational := v.(*big.Rat)
	in := false
	switch set {
	case "ℝ":
		in = true
	case "ℚ":
		in = rational
	case "ℤ":
		in = rational && x.IsInt()
	case "ℕ":
		in = rational && x.IsInt() && x.Sign() > 0
	case "ℙ":
		if rational && x.IsInt() && x.Num().BitLen() > 10000 {
			return false, errTooLarge
		}
		// Exact below 2⁶⁴; above, no number is known to fool this test.
		in = rational && x.IsInt() && x.Num().ProbablyPrime(20)
	}
	return in, nil
}

// mixesPiAndE reports whether v has both π and e in it. No one knows whether π + e is a fraction.
func mixesPiAndE(v value) bool {
	s, _ := v.(sum)
	return slices.ContainsFunc(s, func(t term) bool { return t.pi != 0 }) &&
		slices.ContainsFunc(s, func(t term) bool { return t.e != 0 })
}

// compare works out a = b, a ∈ b, and the rest. A large set on the left takes many steps.
func (c *calc) compare(op string, a, b value) (value, error) {
	if err := c.step(bulk(a)); err != nil {
		return nil, err
	}
	return compare(op, a, b)
}

func compare(op string, a, b value) (value, error) {
	if isPoly(a) || isPoly(b) {
		return nil, needNumber(a, b)
	}
	var c int
	switch {
	case strings.Contains("∈∉⊆⊈∣∤", op):
		return relate(op, a, b)
	case isNumber(a) && isNumber(b):
		var err error
		if c, err = cmpReal(a, b); err != nil {
			return nil, err
		}
	case (op == "=" || op == "≠") && !isNumber(a) && fmt.Sprintf("%T", a) == fmt.Sprintf("%T", b):
		var err error
		if c, err = order(a, b); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("cannot compare %s and %s", format(a), format(b))
	}
	switch op {
	case "=":
		return c == 0, nil
	case "≠":
		return c != 0, nil
	case "<":
		return c < 0, nil
	case ">":
		return c > 0, nil
	case "≤":
		return c <= 0, nil
	}
	return c >= 0, nil
}

// relate works out a ∈ b, a ⊆ b, or a ∣ b, or that it is not so.
func relate(op string, a, b value) (value, error) {
	var is bool
	var err error
	switch op {
	case "∈", "∉":
		is, err = member(a, b)
	case "⊆", "⊈":
		is, err = subset(a, b)
	default:
		is, err = divides(a, b)
	}
	if err != nil {
		return nil, err
	}
	return is == strings.Contains("∈⊆∣", op), nil
}

// cmpReal compares two numbers. Exact ones it subtracts: like terms cancel, so if they
// are equal nothing is left, and if they are not, enough digits show which is larger.
func cmpReal(x, y value) (int, error) {
	if isPoly(x) || isPoly(y) {
		return 0, needNumber(x, y)
	}
	if isApprox(x) || isApprox(y) {
		return cmpDecimal(x, y)
	}
	p, ok1 := x.(*big.Rat)
	q, ok2 := y.(*big.Rat)
	if ok1 && ok2 {
		return p.Cmp(q), nil
	}
	d := minus(x, y)
	if x, ok := d.(*big.Rat); ok {
		return x.Sign(), nil
	}
	z, e := near(d)
	if new(big.Rat).Abs(z).Cmp(e) <= 0 {
		return 0, cannotTell(x, y)
	}
	return z.Sign(), nil
}

func cannotTell(x, y value) error {
	return fmt.Errorf("cannot tell whether %s and %s are equal", format(x), format(y))
}

// cmpDecimal compares two numbers by decimal, when one is an approximation, and says so if they are too close to tell.
func cmpDecimal(x, y value) (int, error) {
	if x == y {
		return 0, nil // one value, as in a = a
	}
	dx, ex := near(x)
	dy, ey := near(y)
	if e := new(big.Rat).Add(ex, ey); e.Sign() > 0 && gap(dx, dy).Cmp(e) <= 0 {
		return 0, cannotTell(x, y)
	}
	return dx.Cmp(dy), nil
}

// maybeZero reports whether v is an approximation too close to 0 to tell it from 0.
func maybeZero(v value) bool {
	a, ok := v.(*approx)
	return ok && new(big.Rat).Abs(a.x).Cmp(a.err) <= 0
}

// exactlyEqual reports whether a and b are exactly equal. Approximations never are.
func exactlyEqual(a, b value) bool {
	return !isApprox(a) && !isApprox(b) && isZero(minus(a, b))
}
