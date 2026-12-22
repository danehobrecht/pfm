package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
)

var errZero = errors.New("cannot divide by zero")

var verbs = map[string]string{"+": "add", "-": "subtract", "×": "multiply", "÷": "divide"}

func (c *calc) arith(op string, a, b value) (value, error) {
	if isPoly(a) || isPoly(b) {
		v, err := polyArith(op, a, b)
		if q, ok := b.(poly); ok && op == "÷" && err == nil {
			*c.holes = append(*c.holes, q)
		}
		return v, err
	}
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
	return arithInFull(op, a, b)
}

// arithInFull does arithmetic on exact numbers, and approximates an answer too long to write.
func arithInFull(op string, a, b value) (value, error) {
	z, err := exactArith(op, a, b)
	if s, ok := z.(sum); err == errNoForm || ok && s.isLong() {
		return approxArith(op, a, b)
	}
	if err == nil && sizeOf(z) > limit {
		err = errTooLarge
	}
	return z, err
}

// exactArith does arithmetic on exact numbers.
func exactArith(op string, a, b value) (value, error) {
	x, ok1 := a.(*big.Rat)
	y, ok2 := b.(*big.Rat)
	switch op {
	case "+":
		if ok1 && ok2 {
			return new(big.Rat).Add(x, y), nil // the usual case, made quick
		}
		return add(slices.Concat(terms(a), terms(b))), nil
	case "-":
		if ok1 && ok2 {
			return new(big.Rat).Sub(x, y), nil
		}
		return minus(a, b), nil
	case "×":
		if ok1 && ok2 {
			return new(big.Rat).Mul(x, y), nil
		}
		return multiply(a, b)
	}
	b, err := invert(b)
	if err != nil {
		return nil, err
	}
	return multiply(a, b)
}

func sign(op string, v value) (value, error) {
	switch {
	case isPoly(v) && op == "neg":
		return polyArith("×", big.NewRat(-1, 1), v)
	case isPoly(v):
		return v, nil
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
	s := terms(v)
	if len(s) > 1 {
		return c.powSum(s, e)
	}
	if t := s[0]; t.pi != 0 || t.e != 0 || t.k > 1 {
		return t.pow(e)
	}
	return powRat(s[0].c, e)
}

func (t term) pow(e *big.Int) (value, error) {
	if (t.pi != 0 || t.e != 0) && (!e.IsInt64() || max(e.Int64(), -e.Int64()) > maxPower) {
		return nil, errTooLarge
	}
	x, err := powRat(t.c, e)
	if err != nil {
		return nil, err
	}
	y, err := powRat(new(big.Rat).SetInt(t.r), e)
	if err != nil {
		return nil, err
	}
	p, err := radical(y, t.k)
	if err != nil {
		return nil, err
	}
	p.c.Mul(p.c, x)
	p.pi, p.e = t.pi*int(e.Int64()), t.e*int(e.Int64())
	return add(sum{p}), p.check()
}

// powSum returns s to the power e, squaring s for each binary digit of e.
func (c *calc) powSum(s sum, e *big.Int) (value, error) {
	x, n := value(s), new(big.Int).Abs(e)
	if n.BitLen() > 20 {
		return nil, errTooLarge
	}
	var err error
	if e.Sign() < 0 {
		if x, err = c.arith("÷", big.NewRat(1, 1), x); err != nil {
			return nil, err
		}
	}
	y := value(big.NewRat(1, 1))
	for i := n.BitLen() - 1; i >= 0; i-- {
		if y, err = c.arith("×", y, y); err == nil && n.Bit(i) == 1 {
			y, err = c.arith("×", y, x)
		}
		if err != nil {
			return nil, err
		}
	}
	return y, nil
}

// power raises v to the power e. A fractional power of an exact number
// is a radical: 8 to the 2/3 is (∛8)², which is 4. Any other is approximate.
func (c *calc) power(v, e value) (value, error) {
	if p, ok := v.(poly); ok {
		return polyPow(p, e)
	}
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
	case ok && !isApprox(v) && q.Denom().Cmp(big.NewInt(maxIndex)) <= 0:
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
			return nil, errZero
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
