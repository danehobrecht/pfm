package main

import (
	"cmp"
	"errors"
	"math/big"
	"slices"
)

// A term is c × ᵏ√r × πᵃ × eᵇ, such as 2√3/3 or π/6. In ᵏ√r, r has no factor
// that is a kth power, and k is as small as it can be. With no root, k and r are 1.
type term struct {
	c     *big.Rat
	k     int
	r     *big.Int
	pi, e int
}

// A sum is an exact number that is not a fraction: one or more unlike terms, such as 1 + √2.
// Roots that are simplified and unlike never cancel, so 1 + √2 is written in only one way.
type sum []term

// A sum longer than this is not worth reading, so it becomes an approximation.
const (
	maxTerms = 10   // unlike terms
	maxBits  = 4096 // in each number of a sum of two or more terms, about 1,200 digits
)

func (s sum) isLong() bool { return len(s) > maxTerms || len(s) > 1 && sizeOf(s) > maxBits }

// errNoForm means that pfm has no exact way to write an answer, so it is approximated.
var errNoForm = errors.New("this has no exact form")

var one = big.NewInt(1)

// fractionTerm returns c as a term with no root, π, or e.
func fractionTerm(c *big.Rat) term { return term{c: c, k: 1, r: one} }

// terms returns the exact number v as a sum, even when it is a fraction.
func terms(v value) sum {
	if x, ok := v.(*big.Rat); ok {
		return sum{fractionTerm(x)}
	}
	return v.(sum)
}

// constants are the numbers pfm names: π and e. They cannot be redefined.
var constants = map[string]value{
	"π": sum{{c: big.NewRat(1, 1), k: 1, r: one, pi: 1}},
	"e": sum{{c: big.NewRat(1, 1), k: 1, r: one, e: 1}},
}

// degree is 1°, which is π/180.
var degree = sum{{c: big.NewRat(1, 180), k: 1, r: one, pi: 1}}

// order puts terms the way a book does: fractions, then roots, then π and e.
func (t term) order(u term) int {
	return cmp.Or(cmp.Compare(late(t.pi), late(u.pi)), cmp.Compare(late(t.e), late(u.e)),
		cmp.Compare(t.k, u.k), t.r.Cmp(u.r))
}

// late puts the powers 0, 1, 2, ... before -1, -2, ...
func late(p int) int {
	if p < 0 {
		return maxPower - p
	}
	return p
}

// add adds terms, collecting like ones: √2 + 1 + √2 is 1 + 2√2.
func add(ts sum) value {
	slices.SortFunc(ts, term.order)
	var s sum
	for _, t := range ts {
		if n := len(s); n > 0 && s[n-1].order(t) == 0 {
			t.c = new(big.Rat).Add(s[n-1].c, t.c)
			s = s[:n-1]
		}
		if t.c.Sign() != 0 {
			s = append(s, t)
		}
	}
	switch {
	case len(s) == 0:
		return new(big.Rat)
	case len(s) == 1 && s[0].order(fractionTerm(nil)) == 0:
		return s[0].c
	}
	return s
}

// minus returns x - y, for exact numbers.
func minus(x, y value) value {
	return add(slices.Concat(terms(x), terms(times(big.NewRat(-1, 1), y))))
}

// multiply returns x × y, for exact numbers.
func multiply(x, y value) (value, error) {
	var all sum
	for _, t := range terms(x) {
		for _, u := range terms(y) {
			p, err := t.times(u)
			if err != nil {
				return nil, err
			}
			all = append(all, p)
		}
	}
	return add(all), nil
}

func (t term) times(u term) (term, error) {
	p := fractionTerm(new(big.Rat).Mul(t.c, u.c))
	if t.k > 1 || u.k > 1 {
		k := t.k / gcd(t.k, u.k) * u.k
		if k > maxIndex {
			return p, errNoForm
		}
		if t.r.BitLen()*(k/t.k)+u.r.BitLen()*(k/u.k) > limit {
			return p, errTooLarge
		}
		q := new(big.Int).Mul(ipow(t.r, k/t.k), ipow(u.r, k/u.k))
		root, err := radical(new(big.Rat).SetInt(q), k)
		if err != nil {
			return p, err
		}
		p.c.Mul(p.c, root.c)
		p.k, p.r = root.k, root.r
	}
	p.pi, p.e = t.pi+u.pi, t.e+u.e
	return p, p.check()
}

// check reports a power of π or e that is too large to keep.
func (t term) check() error {
	if max(t.pi, -t.pi, t.e, -t.e) > maxPower {
		return errTooLarge
	}
	return nil
}

// invert returns 1/v, for an exact number v, with no root in the denominator.
func invert(v value) (value, error) {
	if isZero(v) {
		return nil, errZero
	}
	s := terms(v)
	if len(s) > 1 {
		return invertSum(s)
	}
	t := s[0]
	root, err := radical(new(big.Rat).SetFrac(one, t.r), t.k)
	if err != nil {
		return nil, err
	}
	root.c.Quo(root.c, t.c)
	root.pi, root.e = -t.pi, -t.e
	return add(sum{root}), nil
}

// invertSum returns 1/s, as 1/(1 + √2) is √2 - 1.
func invertSum(s sum) (value, error) {
	pi, e := s[0].pi, s[0].e
	s = slices.Clone(s)
	for i := range s {
		if s[i].pi != pi || s[i].e != e {
			return nil, errNoForm
		}
		s[i].pi, s[i].e = 0, 0
	}
	y, m, err := s.equations()
	if err != nil {
		return nil, err
	}
	solve(m)
	for i := range y {
		y[i].c, y[i].pi, y[i].e = m[i][maxTerms], -pi, -e
	}
	return add(y), nil
}

// equations returns the roots that 1/s is made of, which are those that come from
// multiplying the roots of s together, and the equations for how much of each.
// Column j is s times root j, and the right side is 1.
func (s sum) equations() (sum, [][]*big.Rat, error) {
	m := make([][]*big.Rat, maxTerms)
	for i := range m {
		m[i] = make([]*big.Rat, maxTerms+1)
		for j := range m[i] {
			m[i][j] = new(big.Rat)
		}
	}
	m[0][maxTerms].SetInt64(1)
	roots := sum{fractionTerm(big.NewRat(1, 1))}
	for j := 0; j < len(roots); j++ {
		for _, t := range s {
			p, err := t.times(roots[j])
			if err != nil {
				return nil, nil, err
			}
			i := roots.find(p)
			if i == maxTerms {
				return nil, nil, errNoForm
			}
			if i == len(roots) {
				roots = append(roots, term{c: big.NewRat(1, 1), k: p.k, r: p.r})
			}
			m[i][j] = p.c
		}
	}
	return roots, m[:len(roots)], nil
}

// find returns where the term like t is in s, or the length of s if there is none.
func (s sum) find(t term) int {
	for i, u := range s {
		if u.order(t) == 0 {
			return i
		}
	}
	return len(s)
}

// solve solves n equations in n unknowns, which must have one answer.
// Each row of m is an equation, and its last number is the right side. The answers end up there.
func solve(m [][]*big.Rat) {
	for j := range m {
		i := j + slices.IndexFunc(m[j:], func(row []*big.Rat) bool { return row[j].Sign() != 0 })
		m[i], m[j] = m[j], m[i]
		part := new(big.Rat).Inv(m[j][j])
		for _, x := range m[j] {
			x.Mul(x, part)
		}
		for i, row := range m {
			if i == j || row[j].Sign() == 0 {
				continue
			}
			part := new(big.Rat).Set(row[j])
			for l, x := range row {
				x.Sub(x, new(big.Rat).Mul(part, m[j][l]))
			}
		}
	}
}

// farDigits is how many digits pfm works out to tell a sum from 0.
const farDigits = 30_000

// near returns s as a fraction, and the most that can be off by. It works out more
// digits when the terms nearly cancel, but it has only so many of π and e.
func (s sum) near() (x, err *big.Rat) {
	for n := 2 * digits; ; n *= 2 {
		x, err = new(big.Rat), new(big.Rat)
		final := n > farDigits
		for _, t := range s {
			y := t.decimal(n)
			x.Add(x, y)
			err.Add(err, y.Abs(y))
			final = final || t.pi != 0 || t.e != 0
		}
		err.Mul(err, new(big.Rat).Mul(big.NewRat(2, 1), pow10(-n)))
		most := new(big.Rat).Mul(new(big.Rat).Abs(x), pow10(-digits))
		if final || err.Cmp(most) <= 0 && err.Cmp(big.NewRat(1, 4)) < 0 {
			return x, err
		}
	}
}

// decimal returns t as a fraction. The root is good to n digits, and π and e to about 90.
func (t term) decimal(n int) *big.Rat {
	x := new(big.Rat).Mul(t.c, approxRoot(new(big.Rat).SetInt(t.r), t.k, n))
	if t.pi == 0 && t.e == 0 {
		return x
	}
	f := flt(x)
	for _, p := range []struct {
		x *big.Float
		k int
	}{{piF, t.pi}, {eF, t.e}} {
		// Square x for each binary digit of k, so e¹⁰⁰⁰⁰ takes 14 squares, not 10,000 products.
		x := new(big.Float).Set(p.x)
		for k := max(p.k, -p.k); k > 0; k /= 2 {
			if k%2 == 1 && p.k > 0 {
				f.Mul(f, x)
			} else if k%2 == 1 {
				f.Quo(f, x)
			}
			x.Mul(x, x)
		}
	}
	return ratOf(f)
}
