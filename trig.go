package main

import (
	"fmt"
	"math/big"
)

// Trigonometry is exact at multiples of π/6 and π/4, as in sin 30° = 1/2.

// twelfths returns m when v is mπ/12, for 0 ≤ m < 24.
func twelfths(v value) (int, bool) {
	switch v := v.(type) {
	case *big.Rat:
		return 0, v.Sign() == 0
	case *trans:
		m := new(big.Rat).Mul(v.c, big.NewRat(12, 1))
		if v.pi != 1 || v.e != 0 || !m.IsInt() {
			return 0, false
		}
		return int(new(big.Int).Mod(m.Num(), big.NewInt(24)).Int64()), true
	}
	return 0, false
}

// sine returns sin(mπ/12) when it is a fraction or one radical.
func sine(m int) (value, bool) {
	m = (m%24 + 24) % 24
	var v value
	switch m % 12 {
	case 0:
		v = new(big.Rat)
	case 2, 10:
		v = big.NewRat(1, 2)
	case 3, 9:
		v = &surd{c: big.NewRat(1, 2), k: 2, r: big.NewInt(2)}
	case 4, 8:
		v = &surd{c: big.NewRat(1, 2), k: 2, r: big.NewInt(3)}
	case 6:
		v = big.NewRat(1, 1)
	default:
		return nil, false
	}
	if m >= 12 {
		v = times(big.NewRat(-1, 1), v)
	}
	return v, true
}

func sinOf(c *calc, v value) (value, error) {
	if m, ok := twelfths(v); ok {
		if s, ok := sine(m); ok {
			return s, nil
		}
	}
	return trig(v, sinF)
}

func cosOf(c *calc, v value) (value, error) {
	if m, ok := twelfths(v); ok {
		if s, ok := sine(m + 6); ok {
			return s, nil
		}
	}
	return trig(v, cosF)
}

// trig returns f(v) approximately, for an angle small enough to measure.
func trig(v value, f func(*big.Float) *big.Float) (value, error) {
	if lead(decimal(v)) > 15 {
		return nil, errTooLarge
	}
	return approxF(v, f)
}

// quotient returns the function top(v) ÷ bottom(v), as tan is sin ÷ cos.
func quotient(name string, top, bottom func(*calc, value) (value, error)) func(*calc, value) (value, error) {
	return func(c *calc, v value) (value, error) {
		b, err := bottom(c, v)
		if err != nil {
			return nil, err
		}
		if isZero(b) {
			return nil, fmt.Errorf("%s(%s) is undefined", name, format(v))
		}
		t, err := top(c, v)
		if err != nil {
			return nil, err
		}
		return c.arith("÷", t, b)
	}
}

// twelfthsPi returns mπ/12.
func twelfthsPi(m int) value {
	v, _ := newTrans(big.NewRat(int64(m), 12), 1, 0)
	return v
}

// within checks that -1 ≤ v ≤ 1.
func within(name string, v value) error {
	a, _ := absolute(v)
	// An approximation that may be 1 is within, so let it through.
	if n, err := cmpReal(a, big.NewRat(1, 1)); err != nil && !isApprox(v) || n > 0 {
		return fmt.Errorf("%s takes a number from -1 to 1, not %s", name, format(v))
	}
	return nil
}

func asinOf(c *calc, v value) (value, error) {
	if err := within("sin⁻¹", v); err != nil {
		return nil, err
	}
	for m := -6; m <= 6; m++ {
		if s, ok := sine(m); ok && exactlyEqual(s, v) {
			return twelfthsPi(m), nil
		}
	}
	return approxF(v, asinF)
}

func acosOf(c *calc, v value) (value, error) {
	if err := within("cos⁻¹", v); err != nil {
		return nil, err
	}
	a, err := asinOf(c, v)
	if err != nil {
		return nil, err
	}
	return c.arith("-", twelfthsPi(6), a)
}

func atanOf(c *calc, v value) (value, error) {
	for m := -5; m <= 5; m++ {
		s, ok1 := sine(m)
		co, ok2 := sine(m + 6)
		if !ok1 || !ok2 {
			continue
		}
		if t, err := c.arith("÷", s, co); err == nil && exactlyEqual(t, v) {
			return twelfthsPi(m), nil
		}
	}
	return approxF(v, atanF)
}
