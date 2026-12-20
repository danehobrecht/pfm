package main

import (
	"errors"
	"fmt"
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
	case max(a, -a) > maxIndex || max(b, -b) > maxIndex:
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
		return approxArith(op, decimal(a), decimal(b))
	}
	c1, a1, b1 := tparts(a)
	c2, a2, b2 := tparts(b)
	switch op {
	case "+", "-":
		if a1 != a2 || b1 != b2 {
			return approxArith(op, decimal(a), decimal(b))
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

// cmpTrans compares two numbers when one is a trans.
// Unlike ones it compares by decimal, and says so if they are too close to tell.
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
	dx, dy := decimal(x), decimal(y)
	if near(dx, dy) {
		return 0, fmt.Errorf("cannot tell whether %s and %s are equal", format(x), format(y))
	}
	return dx.Cmp(dy), nil
}

// near reports whether x and y agree to about 25 significant digits.
func near(x, y *big.Rat) bool {
	d := new(big.Rat).Sub(x, y)
	m := new(big.Rat).Abs(x)
	if a := new(big.Rat).Abs(y); a.Cmp(m) > 0 {
		m = a
	}
	return d.Abs(d).Cmp(pow10(lead(m)-25)) <= 0
}

// Approximations, with big.Float. prec bits is about 90 decimal digits,
// far more than the 30 that approximations keep.

const prec = 300

var piF, eF, ln2F *big.Float

func init() {
	// Machin's formula: π = 16 tan⁻¹(1/5) - 4 tan⁻¹(1/239).
	piF = atanF(flt(big.NewRat(1, 5)))
	piF.Mul(piF, fint(16))
	piF.Sub(piF, new(big.Float).Mul(atanF(flt(big.NewRat(1, 239))), fint(4)))
	eF = expF(fint(1))
	ln2F = lnRatio(flt(big.NewRat(1, 3))) // ln 2 = 2 tanh⁻¹(1/3)
}

func flt(x *big.Rat) *big.Float { return new(big.Float).SetPrec(prec).SetRat(x) }

func fint(n int64) *big.Float { return new(big.Float).SetPrec(prec).SetInt64(n) }

func ratOf(f *big.Float) *big.Rat {
	r, _ := f.Rat(nil)
	return r
}

// tiny reports whether x is too small to change a sum near 1.
func tiny(x *big.Float) bool { return x.Sign() == 0 || x.MantExp(nil) < -prec }

// decimal returns t as a fraction, to about 90 digits.
func (t *trans) decimal() *big.Rat {
	f := flt(t.c)
	for i := 0; i < max(t.pi, -t.pi); i++ {
		if t.pi > 0 {
			f.Mul(f, piF)
		} else {
			f.Quo(f, piF)
		}
	}
	for i := 0; i < max(t.e, -t.e); i++ {
		if t.e > 0 {
			f.Mul(f, eF)
		} else {
			f.Quo(f, eF)
		}
	}
	return ratOf(f)
}

// expF returns eˣ: halve x until it is small, sum the series, then square back.
func expF(x *big.Float) *big.Float {
	y := new(big.Float).SetPrec(prec).Abs(x)
	n := 0
	for ; y.Cmp(big.NewFloat(0.5)) > 0; n++ {
		y.Quo(y, fint(2))
	}
	sum, term := fint(1), fint(1)
	for i := int64(1); !tiny(term); i++ {
		term.Mul(term, y).Quo(term, fint(i))
		sum.Add(sum, term)
	}
	for ; n > 0; n-- {
		sum.Mul(sum, sum)
	}
	if x.Sign() < 0 {
		sum.Quo(fint(1), sum)
	}
	return sum
}

// lnF returns ln x, for x > 0, from x = m × 2ᵏ with 1/2 ≤ m < 1.
func lnF(x *big.Float) *big.Float {
	m := new(big.Float).SetPrec(prec)
	k := x.MantExp(m)
	z := new(big.Float).Sub(m, fint(1))
	z.Quo(z, new(big.Float).Add(m, fint(1)))
	r := lnRatio(z)
	return r.Add(r, new(big.Float).Mul(fint(int64(k)), ln2F))
}

// lnRatio returns ln((1 + z)/(1 - z)) = 2(z + z³/3 + z⁵/5 + ...), for |z| ≤ 1/3.
func lnRatio(z *big.Float) *big.Float {
	z2 := new(big.Float).Mul(z, z)
	sum := new(big.Float).SetPrec(prec)
	pow := new(big.Float).Set(z)
	for i := int64(1); ; i += 2 {
		term := new(big.Float).Quo(pow, fint(i))
		if tiny(term) {
			break
		}
		sum.Add(sum, term)
		pow.Mul(pow, z2)
	}
	return sum.Mul(sum, fint(2))
}

// sinF returns sin x: take out whole turns of 2π, then sum the series.
func sinF(x *big.Float) *big.Float {
	turn := new(big.Float).Mul(piF, fint(2))
	q, _ := new(big.Float).Quo(x, turn).Int(nil)
	y := new(big.Float).Sub(x, new(big.Float).Mul(new(big.Float).SetInt(q), turn))
	y2 := new(big.Float).Mul(y, y)
	sum, term := new(big.Float).Set(y), new(big.Float).Set(y)
	for i := int64(1); !tiny(term); i++ {
		term.Mul(term, y2).Quo(term, fint(-2*i*(2*i+1)))
		sum.Add(sum, term)
	}
	return sum
}

func cosF(x *big.Float) *big.Float {
	return sinF(new(big.Float).Add(x, new(big.Float).Quo(piF, fint(2))))
}

// atanF returns tan⁻¹ x. Above 1 it uses π/2 - tan⁻¹(1/x).
// Below, it halves the angle twice, then sums the series.
func atanF(x *big.Float) *big.Float {
	if new(big.Float).Abs(x).Cmp(fint(1)) > 0 {
		r := atanF(new(big.Float).Quo(fint(1), x))
		h := new(big.Float).Quo(piF, fint(2))
		if x.Sign() < 0 {
			h.Neg(h)
		}
		return h.Sub(h, r)
	}
	y := new(big.Float).SetPrec(prec).Set(x)
	for i := 0; i < 2; i++ {
		d := new(big.Float).Mul(y, y)
		d.Add(d, fint(1)).Sqrt(d).Add(d, fint(1))
		y.Quo(y, d)
	}
	y2 := new(big.Float).Mul(y, y)
	sum, pow := new(big.Float).SetPrec(prec), new(big.Float).Set(y)
	for i := int64(1); !tiny(pow); i += 2 {
		term := new(big.Float).Quo(pow, fint(i))
		if i%4 == 3 {
			term.Neg(term)
		}
		sum.Add(sum, term)
		pow.Mul(pow, y2)
	}
	return sum.Mul(sum, fint(4))
}

// asinF returns sin⁻¹ x, for -1 ≤ x ≤ 1.
func asinF(x *big.Float) *big.Float {
	d := new(big.Float).Mul(x, x)
	d.Sub(fint(1), d)
	if d.Sign() <= 0 {
		h := new(big.Float).Quo(piF, fint(2))
		if x.Sign() < 0 {
			h.Neg(h)
		}
		return h
	}
	return atanF(new(big.Float).Quo(x, d.Sqrt(d)))
}

// approxF returns f(v) as an approximation.
func approxF(v value, f func(*big.Float) *big.Float) (value, error) {
	return newApprox(ratOf(f(flt(decimal(v))))), nil
}

// approxPow returns v to the power e, approximately, as e^(e ln v).
func approxPow(v, e value) (value, error) {
	x, y := decimal(v), decimal(e)
	switch x.Sign() {
	case 0:
		if y.Sign() > 0 {
			return new(big.Rat), nil
		}
		return nil, errors.New("cannot divide by zero")
	case -1:
		// A negative number has a real power only when the power is a fraction with an odd denominator.
		q, ok := e.(*big.Rat)
		if !ok || q.Denom().Bit(0) == 0 {
			return nil, fmt.Errorf("cannot raise %s to the power %s", format(v), format(e))
		}
		r, err := approxPow(newApprox(new(big.Rat).Neg(x)), e)
		if err != nil || q.Num().Bit(0) == 0 {
			return r, err
		}
		return times(big.NewRat(-1, 1), r), nil
	}
	z := new(big.Float).Mul(flt(y), lnF(flt(x)))
	switch {
	case z.Cmp(fint(100000)) > 0:
		return nil, errTooLarge
	case z.Cmp(fint(-100000)) < 0:
		return newApprox(new(big.Rat)), nil
	}
	return newApprox(ratOf(expF(z))), nil
}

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

func absolute(v value) (value, error) {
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
	if _, exact := v.(*big.Rat); !exact {
		f := new(big.Rat).SetInt(n)
		if near(x, f) || near(x, f.Add(f, big.NewRat(1, 1))) {
			return nil, fmt.Errorf("cannot tell the %s of %s, since it is approximate and close to a whole number", name, format(v))
		}
	}
	if op == "ceil" && !x.IsInt() {
		n.Add(n, big.NewInt(1))
	}
	return new(big.Rat).SetInt(n), nil
}
