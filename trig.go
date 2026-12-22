package main

import (
	"fmt"
	"math/big"
)

// Trigonometry is exact at multiples of 15°, as in sin 30° = 1/2.

// twelfths returns m when v is mπ/12, for 0 ≤ m < 24.
func twelfths(v value) (int, bool) {
	switch v := v.(type) {
	case *big.Rat:
		return 0, v.Sign() == 0
	case sum:
		t := v[0]
		m := new(big.Rat).Mul(t.c, big.NewRat(12, 1))
		if len(v) > 1 || t.k > 1 || t.pi != 1 || t.e != 0 || !m.IsInt() {
			return 0, false
		}
		return int(new(big.Int).Mod(m.Num(), big.NewInt(24)).Int64()), true
	}
	return 0, false
}

// rootOver4 returns √r/4.
func rootOver4(r int64) term { return term{c: big.NewRat(1, 4), k: 2, r: big.NewInt(r)} }

// sines are sin 0°, sin 15°, and on to sin 90°.
var sines = []value{
	new(big.Rat),
	minus(sum{rootOver4(6)}, sum{rootOver4(2)}),
	big.NewRat(1, 2),
	times(big.NewRat(2, 1), sum{rootOver4(2)}),
	times(big.NewRat(2, 1), sum{rootOver4(3)}),
	add(sum{rootOver4(6), rootOver4(2)}),
	big.NewRat(1, 1),
}

// tangents are tan(-75°), tan(-60°), and on to tan 75°.
var tangents = func() []value {
	var ts []value
	for m := -5; m <= 5; m++ {
		t, _ := exactArith("÷", sine(m), sine(m+6))
		ts = append(ts, t)
	}
	return ts
}()

// sine returns sin(mπ/12).
func sine(m int) value {
	m = (m%24 + 24) % 24
	switch {
	case m >= 12:
		return times(big.NewRat(-1, 1), sine(m-12))
	case m > 6:
		return sines[12-m]
	}
	return sines[m]
}

func sinOf(c *calc, v value) (value, error) {
	if m, ok := twelfths(v); ok {
		return sine(m), nil
	}
	return trig(v, sinF)
}

func cosOf(c *calc, v value) (value, error) {
	if m, ok := twelfths(v); ok {
		return sine(m + 6), nil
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
	return times(big.NewRat(int64(m), 12), constants["π"])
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
		if exactlyEqual(sine(m), v) {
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
		if exactlyEqual(tangents[m+5], v) {
			return twelfthsPi(m), nil
		}
	}
	return approxF(v, atanF)
}
