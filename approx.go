package main

import (
	"errors"
	"fmt"
	"math/big"
)

// An approx is a decimal approximation, for a number pfm cannot write exactly,
// such as 1 + √2. It keeps 30 significant digits, and err, the most x can be off by.
type approx struct{ x, err *big.Rat }

var errLost = fmt.Errorf("the answer is lost; pfm keeps %d digits, and this needs more", digits)

// newApprox returns x, which is off by at most err, as an approximation.
// It is an error for x to be too large, or for err to leave no digit of it sure,
// unless x is 0 to 10 places.
func newApprox(x, err *big.Rat) (value, error) {
	a := roundApprox(x, err)
	switch {
	case size(a.x) > limit:
		return nil, errTooLarge
	case a.err.Cmp(pow10(-10)) > 0 && a.err.Cmp(new(big.Rat).Quo(new(big.Rat).Abs(a.x), big.NewRat(10, 1))) > 0:
		return nil, errLost
	}
	return a, nil
}

// roundApprox rounds x to 30 significant digits, so approximations stay small.
// What rounding changes is added to err.
func roundApprox(x, err *big.Rat) *approx {
	if x.Sign() != 0 {
		p := sigPlaces(x, digits)
		y := new(big.Rat).Mul(new(big.Rat).SetInt(rounded(x, p)), pow10(-p))
		err = new(big.Rat).Add(err, gap(x, y))
		x = y
	}
	// Round err up to a few digits, so it stays small too.
	e, _ := new(big.Float).SetPrec(53).SetMode(big.ToPositiveInf).SetRat(err).Rat(nil)
	return &approx{x, e}
}

func isApprox(v value) bool {
	_, ok := v.(*approx)
	return ok
}

// gap returns |x - y|.
func gap(x, y *big.Rat) *big.Rat {
	d := new(big.Rat).Sub(x, y)
	return d.Abs(d)
}

// off returns the most that decimal(v) can be off by.
func off(v value) *big.Rat {
	e := new(big.Rat)
	switch v := v.(type) {
	case *surd:
		return e.Mul(e.Abs(v.c), pow10(-2*digits))
	case *trans:
		return e.Mul(e.Abs(v.decimal()), pow10(-2*digits))
	case *approx:
		return v.err
	}
	return e
}

// approxArith does arithmetic on approximations.
func approxArith(op string, a, b value) (value, error) {
	x, y, ex, ey := decimal(a), decimal(b), off(a), off(b)
	z, err := new(big.Rat), new(big.Rat)
	switch op {
	case "+":
		return newApprox(z.Add(x, y), err.Add(ex, ey))
	case "-":
		return newApprox(z.Sub(x, y), err.Add(ex, ey))
	}
	// |x|ey + |y|ex is how far the product can be off, but for the tiny ex × ey.
	ax, ay := new(big.Rat).Abs(x), new(big.Rat).Abs(y)
	err.Add(new(big.Rat).Mul(ax, ey), new(big.Rat).Mul(ay, ex))
	if op == "×" {
		return newApprox(z.Mul(x, y), err.Add(err, new(big.Rat).Mul(ex, ey)))
	}
	if y.Sign() == 0 && ey.Sign() == 0 {
		return nil, errors.New("cannot divide by zero")
	}
	least := new(big.Rat).Sub(ay, ey) // the least |y| can be
	if least.Sign() <= 0 {
		return nil, fmt.Errorf("cannot divide by %s, since it may be zero", format(b))
	}
	return newApprox(z.Quo(x, y), err.Quo(err, least.Mul(least, ay)))
}

// approxF returns f(v) as an approximation.
func approxF(v value, f func(*big.Float) *big.Float) (value, error) {
	return spread(v, func(x *big.Rat) (*big.Rat, error) { return ratOf(f(flt(x))), nil })
}

// approxLn returns ln v, for v > 0, as an approximation.
func approxLn(v value) (value, error) {
	return spread(v, func(x *big.Rat) (*big.Rat, error) { return ratOf(lnF(x)), nil })
}

// spread returns f(v) as an approximation, off by as much as f changes
// between the least and the most v can be.
func spread(v value, f func(*big.Rat) (*big.Rat, error)) (value, error) {
	x, e := decimal(v), off(v)
	y, err := f(x)
	if err != nil {
		return nil, err
	}
	most := new(big.Rat).Mul(new(big.Rat).Abs(y), pow10(-50)) // f itself is good to 50 digits
	if e.Sign() == 0 {
		return newApprox(y, most)
	}
	for _, end := range []*big.Rat{new(big.Rat).Sub(x, e), new(big.Rat).Add(x, e)} {
		z, err := f(end)
		if err != nil {
			return nil, err
		}
		if d := gap(y, z); d.Cmp(most) > 0 {
			most = d
		}
	}
	return newApprox(y, most)
}

// pow returns a to the whole power n.
func (a *approx) pow(n *big.Int) (value, error) {
	zero := maybeZero(a) && a.err.Sign() > 0
	if zero && n.Sign() < 0 {
		return nil, fmt.Errorf("cannot divide by %s, since it may be zero", format(a))
	}
	y, err := powRat(a.x, n)
	if err != nil {
		return nil, err
	}
	if a.err.Sign() == 0 || n.Sign() == 0 {
		return newApprox(y, new(big.Rat))
	}
	if zero {
		most, err := powRat(new(big.Rat).Add(a.err, a.err), n)
		if err != nil {
			return nil, err
		}
		return newApprox(y, most)
	}
	// When a is off by one part in r, aⁿ is off by at most eⁿʳ - 1 of itself.
	x := new(big.Rat).Abs(a.x)
	r := new(big.Rat).Quo(a.err, x.Sub(x, a.err))
	r.Mul(r, new(big.Rat).SetInt(new(big.Int).Abs(n)))
	if r.Cmp(big.NewRat(1000, 1)) > 0 {
		return nil, errTooLarge
	}
	part := expF(flt(r))
	part.Sub(part, fint(1))
	return newApprox(y, new(big.Rat).Mul(new(big.Rat).Abs(y), ratOf(part)))
}

// approxPow returns v to the power e, approximately, as e^(e ln v).
func approxPow(v, e value) (value, error) {
	x, y := decimal(v), decimal(e)
	if maybeZero(v) && off(v).Sign() > 0 {
		return nil, fmt.Errorf("cannot raise %s to the power %s, since it may be zero", format(v), format(e))
	}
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
		r, err := approxPow(roundApprox(new(big.Rat).Neg(x), off(v)), e)
		if err != nil || q.Num().Bit(0) == 0 {
			return r, err
		}
		return times(big.NewRat(-1, 1), r), nil
	}
	l, err := approxLn(v)
	if err != nil {
		return nil, err
	}
	z, err := approxArith("×", e, l)
	if err != nil {
		return nil, err
	}
	switch {
	case decimal(z).Cmp(big.NewRat(100000, 1)) > 0:
		return nil, errTooLarge
	case decimal(z).Cmp(big.NewRat(-100000, 1)) < 0:
		return newApprox(new(big.Rat), pow10(-40000))
	}
	return approxF(z, expF)
}
