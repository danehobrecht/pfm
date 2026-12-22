package main

import (
	"errors"
	"fmt"
	"math/big"
)

// root returns the kth root of v.
func (c *calc) root(v value, k int) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot take the %s of %s", rootName(k), format(v))
	}
	if decimal(v).Sign() < 0 && k%2 == 0 {
		if maybeZero(v) {
			return nil, fmt.Errorf("cannot tell whether %s has a real %s, since it may be zero", format(v), rootName(k))
		}
		return nil, fmt.Errorf("%s has no real %s", format(v), rootName(k))
	}
	if !isApprox(v) {
		if y, err := exactRoot(terms(v), k); err != errNoForm {
			return y, err
		}
	}
	return spread(v, func(x *big.Rat) (*big.Rat, error) { return signedRoot(x, k), nil })
}

// exactRoot returns ᵏ√s when s is one term, with powers of π and e that k divides.
func exactRoot(s sum, k int) (value, error) {
	t := s[0]
	if len(s) > 1 || t.pi%k != 0 || t.e%k != 0 {
		return nil, errNoForm
	}
	if t.k*k > maxIndex {
		return nil, errors.New("a root this deep is not supported")
	}
	q, err := powRat(new(big.Rat).Abs(t.c), big.NewInt(int64(t.k)))
	if err != nil {
		return nil, err
	}
	y, err := radical(q.Mul(q, new(big.Rat).SetInt(t.r)), t.k*k)
	if err != nil {
		return nil, err
	}
	if t.c.Sign() < 0 {
		y.c.Neg(y.c)
	}
	y.pi, y.e = t.pi/k, t.e/k
	return add(sum{y}), nil
}

// signedRoot returns ᵏ√x approximately. For an even root of x < 0 it returns 0,
// since then only the error in an approximation reaches below 0.
func signedRoot(x *big.Rat, k int) *big.Rat {
	if x.Sign() < 0 && k%2 == 0 {
		return new(big.Rat)
	}
	y := approxRoot(new(big.Rat).Abs(x), k, 2*digits)
	if x.Sign() < 0 {
		y.Neg(y)
	}
	return y
}

func rootName(k int) string {
	switch k {
	case 2:
		return "square root"
	case 3:
		return "cube root"
	}
	return fmt.Sprintf("%dth root", k)
}

// radical returns ᵏ√q, for q ≥ 0, as one term in simplest form.
func radical(q *big.Rat, k int) (term, error) {
	if q.Sign() == 0 {
		return fractionTerm(new(big.Rat)), nil
	}
	// ᵏ√(n/d) is ᵏ√(n dᵏ⁻¹) / d, which keeps the root out of the denominator.
	d := q.Denom()
	m := new(big.Int).Mul(q.Num(), ipow(d, k-1))
	if m.BitLen() > limit {
		return term{}, errTooLarge
	}
	out, in, err := split(m, k)
	if err != nil {
		return term{}, err
	}
	co := new(big.Rat).SetFrac(out, d)
	if len(in) == 0 {
		return fractionTerm(co), nil
	}
	// Use the smallest index: ⁴√4 is √2.
	g := k
	for _, f := range in {
		g = gcd(g, f.e)
	}
	r := big.NewInt(1)
	for _, f := range in {
		r.Mul(r, ipow(f.p, f.e/g))
	}
	return term{c: co, k: k / g, r: r}, nil
}

// A factor is pᵉ.
type factor struct {
	p *big.Int
	e int
}

// bound is how far split looks for small prime factors.
const bound = 10000

// split writes m > 0 as outᵏ × in, where in has no factor that is a kth power,
// and returns out and the factors of in, each with a different p.
// It returns errNoForm when m is too large to simplify.
func split(m *big.Int, k int) (*big.Int, []factor, error) {
	if t := iroot(m, k); ipow(t, k).Cmp(m) == 0 {
		return t, nil, nil
	}
	if m.BitLen() > 4096 {
		return nil, nil, errNoForm
	}
	out := big.NewInt(1)
	var in []factor
	keep := func(p *big.Int, e int) {
		out.Mul(out, ipow(p, e/k))
		if e%k > 0 {
			in = append(in, factor{p, e % k})
		}
	}
	small, m, prime := smallFactors(m)
	for _, f := range small {
		keep(f.p, f.e)
	}
	switch {
	case m.Cmp(big.NewInt(1)) == 0:
	case prime:
		keep(m, 1)
	default:
		// Every prime factor of m is over bound. Below boundᵏ⁺¹, m has at most k of them,
		// so it is a perfect jth power with j as large as can be, or has no repeated factor.
		if m.Cmp(ipow(big.NewInt(bound), k+1)) >= 0 {
			return nil, nil, errNoForm
		}
		for j := k; j >= 1; j-- {
			if t := iroot(m, j); ipow(t, j).Cmp(m) == 0 {
				keep(t, j)
				break
			}
		}
	}
	return out, in, nil
}

// smallFactors divides m by each prime factor up to bound. It returns those
// factors, what is left of m, and whether what is left is known to be prime (or 1).
func smallFactors(m *big.Int) ([]factor, *big.Int, bool) {
	var fs []factor
	m = new(big.Int).Set(m)
	d, q, r := big.NewInt(2), new(big.Int), new(big.Int)
	for ; d.Int64() <= bound && new(big.Int).Mul(d, d).Cmp(m) <= 0; d.Add(d, big.NewInt(1)) {
		e := 0
		for q.QuoRem(m, d, r); r.Sign() == 0; q.QuoRem(m, d, r) {
			m.Set(q)
			e++
		}
		if e > 0 {
			fs = append(fs, factor{new(big.Int).Set(d), e})
		}
	}
	return fs, m, new(big.Int).Mul(d, d).Cmp(m) > 0
}

// iroot returns the largest x with xᵏ ≤ m, for m ≥ 0.
func iroot(m *big.Int, k int) *big.Int {
	if m.Sign() == 0 {
		return new(big.Int)
	}
	x := new(big.Int).Lsh(big.NewInt(1), uint((m.BitLen()+k-1)/k)) // at least the root
	kk := big.NewInt(int64(k))
	for {
		// Newton's method: y = ((k-1)x + m/xᵏ⁻¹) / k
		y := new(big.Int).Quo(m, ipow(x, k-1))
		y.Add(y, new(big.Int).Mul(x, big.NewInt(int64(k-1))))
		y.Quo(y, kk)
		if y.Cmp(x) >= 0 {
			return x
		}
		x = y
	}
}

// digits is how many decimal digits approximations keep.
const digits = 30

// approxRoot returns ᵏ√q, for q ≥ 0, correct to n digits after the point.
func approxRoot(q *big.Rat, k, n int) *big.Rat {
	d := q.Denom()
	m := new(big.Int).Mul(q.Num(), ipow(d, k-1))
	ten := ipow(big.NewInt(10), n)
	m.Mul(m, ipow(ten, k))
	return new(big.Rat).SetFrac(iroot(m, k), new(big.Int).Mul(d, ten))
}
