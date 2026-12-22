package main

import (
	"fmt"
	"math/big"
)

func member(op string, v value, set string) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("%s is not a number", format(v))
	}
	t, ok := v.(*trans)
	if (isApprox(v) || ok && t.pi != 0 && t.e != 0) && set != "ℝ" {
		// A number known to lie between two whole numbers is in none of ℤ, ℕ, and ℙ.
		if _, err := whole("floor", v); set == "ℚ" || err != nil || decimal(v).IsInt() {
			return nil, fmt.Errorf("cannot tell whether %s is in %s", format(v), set)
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
			return nil, errTooLarge
		}
		// Exact below 2⁶⁴; above, no number is known to fool this test.
		in = rational && x.IsInt() && x.Num().ProbablyPrime(20)
	}
	return in == (op == "∈"), nil
}

func compare(op string, a, b value) (value, error) {
	var c int
	switch {
	case isNumber(a) && isNumber(b):
		var err error
		if c, err = cmpReal(a, b); err != nil {
			return nil, err
		}
	case (op == "=" || op == "≠") && !isNumber(a) && fmt.Sprintf("%T", a) == fmt.Sprintf("%T", b):
		// Two bools, or two ratios in lowest terms.
		if format(a) != format(b) {
			c = 1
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
