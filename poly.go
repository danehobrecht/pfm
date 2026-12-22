package main

import (
	"cmp"
	"math/big"
	"slices"
)

// A poly is a polynomial in letters that have no value, such as x² + 2x + 1.
// Its terms are unlike, from the highest power to the lowest, and none is 0.
type poly []monomial

// A monomial is one term of a poly: an exact number times powers of letters, as 3x²y is.
type monomial struct {
	c    value
	vars []varPower // in the order of the alphabet
}

type varPower struct {
	name string
	k    int
}

// maxPoly is how many terms a poly may have, and how large a power.
const maxPoly = 1000

var errLongPoly = algebraErrorf("this polynomial is too long to write out")

func letter(name string) poly {
	return poly{{c: big.NewRat(1, 1), vars: []varPower{{name, 1}}}}
}

func isPoly(v value) bool {
	_, ok := v.(poly)
	return ok
}

// polyOf returns v as a poly, if it is one or is an exact number.
func polyOf(v value) (poly, bool) {
	switch v := v.(type) {
	case poly:
		return v, true
	case *big.Rat, sum:
		if isZero(v) {
			return nil, true
		}
		return poly{{c: v}}, true
	}
	return nil, false
}

// number returns p as a number when it has no letters, and as itself otherwise.
func (p poly) number() value {
	switch {
	case len(p) == 0:
		return new(big.Rat)
	case len(p[0].vars) == 0:
		return p[0].c
	}
	return p
}

func (m monomial) degree() int {
	n := 0
	for _, v := range m.vars {
		n += v.k
	}
	return n
}

// order puts higher powers first, and then a², ab, b².
func (m monomial) order(n monomial) int {
	if d := cmp.Compare(n.degree(), m.degree()); d != 0 {
		return d
	}
	return slices.CompareFunc(m.vars, n.vars, func(a, b varPower) int {
		return cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(b.k, a.k))
	})
}

// times returns m × n.
func (m monomial) times(n monomial) (monomial, error) {
	c, err := exactArith("×", m.c, n.c)
	if err != nil {
		return m, err
	}
	vars := slices.Clone(m.vars)
	for _, v := range n.vars {
		if i := slices.IndexFunc(vars, func(u varPower) bool { return u.name == v.name }); i >= 0 {
			vars[i].k += v.k
		} else {
			vars = append(vars, v)
		}
	}
	slices.SortFunc(vars, func(a, b varPower) int { return cmp.Compare(a.name, b.name) })
	p := monomial{c, vars}
	if p.degree() > maxPoly || sizeOf(c) > limit {
		return p, errLongPoly
	}
	return p, nil
}

// over returns m ÷ n, if n has no letter to a higher power than m has.
func (m monomial) over(n monomial) (monomial, bool) {
	c, err := exactArith("÷", m.c, n.c)
	if err != nil {
		return m, false
	}
	vars := slices.Clone(m.vars)
	for _, v := range n.vars {
		i := slices.IndexFunc(vars, func(u varPower) bool { return u.name == v.name })
		if i < 0 || vars[i].k < v.k {
			return m, false
		}
		vars[i].k -= v.k
	}
	return monomial{c, slices.DeleteFunc(vars, func(v varPower) bool { return v.k == 0 })}, true
}

// collect adds up terms, putting like ones together.
func collect(ms []monomial) (poly, error) {
	ms = slices.Clone(ms)
	slices.SortStableFunc(ms, monomial.order)
	var p poly
	for _, m := range ms {
		if n := len(p); n > 0 && p[n-1].order(m) == 0 {
			c, err := exactArith("+", p[n-1].c, m.c)
			if err != nil {
				return nil, err
			}
			p, m.c = p[:n-1], c
		}
		if !isZero(m.c) {
			p = append(p, m)
		}
	}
	if len(p) > maxPoly {
		return nil, errLongPoly
	}
	return p, nil
}

func (p poly) plus(q poly) (poly, error) { return collect(slices.Concat(p, q)) }

func (p poly) minus(q poly) (poly, error) {
	r, err := q.times(poly{{c: big.NewRat(-1, 1)}})
	if err != nil {
		return nil, err
	}
	return p.plus(r)
}

func (p poly) times(q poly) (poly, error) {
	var ms []monomial
	for _, m := range p {
		for _, n := range q {
			t, err := m.times(n)
			if err != nil {
				return nil, err
			}
			ms = append(ms, t)
		}
	}
	return collect(ms)
}

// over returns p ÷ q by long division, if it comes out even.
func (p poly) over(q poly) (poly, bool) {
	var quotient poly
	for len(p) > 0 {
		if len(q) == 0 || len(quotient) > maxPoly {
			return nil, false
		}
		m, ok := p[0].over(q[0])
		if !ok {
			return nil, false
		}
		quotient = append(quotient, m)
		part, err := q.times(poly{m})
		if err != nil {
			return nil, false
		}
		if p, err = p.minus(part); err != nil {
			return nil, false
		}
	}
	return quotient, true
}

func (p poly) pow(k int) (poly, error) {
	q := poly{{c: big.NewRat(1, 1)}}
	if len(p) > 0 && k > maxPoly {
		return nil, errLongPoly
	}
	var err error
	for range k {
		if q, err = q.times(p); err != nil {
			return nil, err
		}
	}
	return q, nil
}

// letters returns the letters in p.
func (p poly) letters() []string {
	var names []string
	for _, m := range p {
		for _, v := range m.vars {
			names = append(names, v.name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// coefficients returns the numbers in p, a poly in one letter, by the power each goes with: 1 + 3x² is 1, 0, 3.
func (p poly) coefficients() []value {
	if len(p) == 0 {
		return nil
	}
	cs := make([]value, p[0].degree()+1)
	for i := range cs {
		cs[i] = new(big.Rat)
	}
	for _, m := range p {
		cs[m.degree()] = m.c
	}
	return cs
}

// fromCoefficients is the reverse of coefficients.
func fromCoefficients[V value](name string, cs []V) poly {
	var p poly
	for k := len(cs) - 1; k >= 0; k-- {
		if isZero(cs[k]) {
			continue
		}
		m := monomial{c: cs[k]}
		if k > 0 {
			m.vars = []varPower{{name, k}}
		}
		p = append(p, m)
	}
	return p
}
