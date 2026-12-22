package main

import (
	"errors"
	"fmt"
	"math/big"
)

var verbs = map[string]string{"+": "add", "-": "subtract", "×": "multiply", "÷": "divide"}

func (c *calc) arith(op string, a, b value) (value, error) {
	for _, v := range []value{a, b} {
		if !isNumber(v) {
			return nil, fmt.Errorf("cannot %s %s", verbs[op], format(v))
		}
	}
	switch {
	case op == "+" && isZero(a):
		return b, nil
	case (op == "+" || op == "-") && isZero(b):
		return a, nil
	case op == "-" && isZero(a):
		return times(big.NewRat(-1, 1), b), nil
	case isApprox(a) || isApprox(b):
		return approxArith(op, a, b)
	}
	z, err := c.exactArith(op, a, b)
	if err == nil && sizeOf(z) > limit {
		err = errTooLarge
	}
	return z, err
}

// exactArith does arithmetic on exact numbers.
func (c *calc) exactArith(op string, a, b value) (value, error) {
	switch {
	case isTrans(a) || isTrans(b):
		return transArith(op, a, b)
	case op == "+" || op == "-":
		return c.add(op, a, b)
	case op == "×":
		return c.mul(a, b)
	}
	b, err := c.inv(b)
	if err != nil {
		return nil, err
	}
	return c.arith("×", a, b) // the inverse may be approximate
}

// add adds or subtracts. Unlike surds, as in 1 + √2, have no exact sum, so they are approximated.
func (c *calc) add(op string, x, y value) (value, error) {
	c1, k1, r1 := parts(x)
	c2, k2, r2 := parts(y)
	if k1 == k2 && r1.Cmp(r2) == 0 {
		co := new(big.Rat)
		if op == "+" {
			co.Add(c1, c2)
		} else {
			co.Sub(c1, c2)
		}
		if k1 == 1 {
			return co, nil
		}
		return times(co, &surd{c: big.NewRat(1, 1), k: k1, r: r1}), nil
	}
	return approxArith(op, x, y)
}

func (c *calc) mul(x, y value) (value, error) {
	c1, k1, r1 := parts(x)
	c2, k2, r2 := parts(y)
	co := new(big.Rat).Mul(c1, c2)
	if k1 == 1 && k2 == 1 {
		return co, nil
	}
	k := k1 / gcd(k1, k2) * k2
	if k > maxIndex {
		return approxArith("×", x, y)
	}
	if r1.BitLen()*(k/k1)+r2.BitLen()*(k/k2) > limit {
		return nil, errTooLarge
	}
	q := new(big.Int).Mul(ipow(r1, k/k1), ipow(r2, k/k2))
	s, err := c.radical(new(big.Rat).SetInt(q), k)
	if err != nil {
		return nil, err
	}
	return times(co, s), nil
}

// inv returns 1/x, with any root moved out of the denominator.
func (c *calc) inv(x value) (value, error) {
	co, k, r := parts(x)
	if co.Sign() == 0 {
		return nil, errors.New("cannot divide by zero")
	}
	ic := new(big.Rat).Inv(co)
	if k == 1 {
		return ic, nil
	}
	s, err := c.radical(new(big.Rat).SetFrac(big.NewInt(1), r), k)
	if err != nil {
		return nil, err
	}
	return times(ic, s), nil
}

func sign(op string, v value) (value, error) {
	switch {
	case !isNumber(v) && op == "pos":
		return nil, fmt.Errorf("cannot put + before %s", format(v))
	case !isNumber(v):
		return nil, fmt.Errorf("cannot negate %s", format(v))
	case op == "pos":
		return v, nil
	}
	return times(big.NewRat(-1, 1), v), nil
}

func (c *calc) pow(v value, e *big.Int) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot raise %s to a power", format(v))
	}
	if a, ok := v.(*approx); ok {
		return a.pow(e)
	}
	if t, ok := v.(*trans); ok {
		if !e.IsInt64() || max(e.Int64(), -e.Int64()) > maxPower {
			return nil, errTooLarge
		}
		x, err := powRat(t.c, e)
		if err != nil {
			return nil, err
		}
		k := int(e.Int64())
		return newTrans(x, t.pi*k, t.e*k)
	}
	co, k, r := parts(v)
	x, err := powRat(co, e)
	if err != nil || k == 1 {
		return x, err
	}
	y, err := powRat(new(big.Rat).SetInt(r), e)
	if err != nil {
		return nil, err
	}
	s, err := c.radical(y, k)
	if err != nil {
		return nil, err
	}
	return times(x, s), nil
}

// power raises v to the power e. A fractional power of an exact number
// is a radical: 8 to the 2/3 is (∛8)², which is 4. Any other is approximate.
func (c *calc) power(v, e value) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot raise %s to a power", format(v))
	}
	if !isNumber(e) {
		return nil, fmt.Errorf("cannot use %s as an exponent", format(e))
	}
	q, ok := e.(*big.Rat)
	switch {
	case ok && q.IsInt():
		return c.pow(v, q.Num())
	case ok && !isApprox(v) && !isTrans(v) && q.Denom().Cmp(big.NewInt(maxIndex)) <= 0:
		w, err := c.pow(v, q.Num())
		if err != nil {
			return nil, err
		}
		return c.root(w, int(q.Denom().Int64()))
	}
	return approxPow(v, e)
}

func powRat(x *big.Rat, e *big.Int) (*big.Rat, error) {
	n := new(big.Int).Set(x.Num())
	d := new(big.Int).Set(x.Denom())
	if e.Sign() < 0 {
		if n.Sign() == 0 {
			return nil, errors.New("cannot divide by zero")
		}
		n, d = d, n
	}
	k := new(big.Int).Abs(e)
	if new(big.Int).Mul(k, big.NewInt(int64(size(x)))).Cmp(big.NewInt(limit)) > 0 {
		return nil, errTooLarge
	}
	n.Exp(n, k, nil)
	d.Exp(d, k, nil)
	return new(big.Rat).SetFrac(n, d), nil
}

func ipow(x *big.Int, k int) *big.Int {
	return new(big.Int).Exp(x, big.NewInt(int64(k)), nil)
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
