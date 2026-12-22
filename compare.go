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
	t, ok := v.(*trans)
	if (isApprox(v) || ok && t.pi != 0 && t.e != 0) && set != "ℝ" {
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

// compare works out a = b, a ∈ b, and the rest. A large set on the left takes many steps.
func (c *calc) compare(op string, a, b value) (value, error) {
	if err := c.step(bulk(a)); err != nil {
		return nil, err
	}
	return compare(op, a, b)
}

func compare(op string, a, b value) (value, error) {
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

// cmpReal compares two numbers, either of which may be a surd,
// by raising both to a power that clears their roots.
func cmpReal(x, y value) (int, error) {
	if isApprox(x) || isApprox(y) {
		return cmpDecimal(x, y)
	}
	if isTrans(x) || isTrans(y) {
		return cmpTrans(x, y)
	}
	c1, k1, r1 := parts(x)
	c2, k2, r2 := parts(y)
	if k1 == 1 && k2 == 1 {
		return c1.Cmp(c2), nil
	}
	if s1, s2 := c1.Sign(), c2.Sign(); s1 != s2 {
		return big.NewInt(int64(s1)).Cmp(big.NewInt(int64(s2))), nil
	}
	k := k1 / gcd(k1, k2) * k2
	a, err := cleared(c1, k1, r1, k)
	if err != nil {
		return 0, err
	}
	b, err := cleared(c2, k2, r2, k)
	if err != nil {
		return 0, err
	}
	s := a.Cmp(b)
	if c1.Sign() < 0 {
		s = -s
	}
	return s, nil
}

// cleared returns |c × ʲ√r| to the kth power, for j dividing k.
func cleared(co *big.Rat, j int, r *big.Int, k int) (*big.Rat, error) {
	a, err := powRat(new(big.Rat).Abs(co), big.NewInt(int64(k)))
	if err != nil {
		return nil, err
	}
	b, err := powRat(new(big.Rat).SetInt(r), big.NewInt(int64(k/j)))
	if err != nil {
		return nil, err
	}
	return a.Mul(a, b), nil
}

// cmpTrans compares two numbers when one is a trans.
// Unlike ones it compares by decimal.
func cmpTrans(x, y value) (int, error) {
	_, sx := x.(*surd)
	_, sy := y.(*surd)
	if !sx && !sy {
		c1, a1, b1 := tparts(x)
		c2, a2, b2 := tparts(y)
		if a1 == a2 && b1 == b2 {
			return c1.Cmp(c2), nil
		}
	}
	return cmpDecimal(x, y)
}

// cmpDecimal compares two numbers by decimal, and says so if they are too close to tell.
func cmpDecimal(x, y value) (int, error) {
	if x == y {
		return 0, nil // one value, as in a = a
	}
	dx, dy := decimal(x), decimal(y)
	if e := new(big.Rat).Add(off(x), off(y)); e.Sign() > 0 && gap(dx, dy).Cmp(e) <= 0 {
		return 0, fmt.Errorf("cannot tell whether %s and %s are equal", format(x), format(y))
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
	if isApprox(a) || isApprox(b) || isTrans(a) || isTrans(b) {
		return false
	}
	n, err := cmpReal(a, b)
	return err == nil && n == 0
}
