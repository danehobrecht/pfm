package main

import (
	"math/big"
	"slices"
)

// A polyRatio is one poly over another. It is never reduced, so the bottom keeps
// everything that anything was divided by.
type polyRatio struct{ top, bottom poly }

var onePoly = poly{{c: big.NewRat(1, 1)}}

func overOne(p poly) polyRatio { return polyRatio{p, onePoly} }

func (a polyRatio) plus(b polyRatio) (polyRatio, error) {
	if a.bottom.String() == b.bottom.String() {
		top, err := a.top.plus(b.top)
		return polyRatio{top, a.bottom}, err
	}
	x, err := a.top.times(b.bottom)
	if err != nil {
		return a, err
	}
	y, err := b.top.times(a.bottom)
	if err != nil {
		return a, err
	}
	top, err := x.plus(y)
	if err != nil {
		return a, err
	}
	bottom, err := a.bottom.times(b.bottom)
	return polyRatio{top, bottom}, err
}

func (a polyRatio) times(b polyRatio) (polyRatio, error) {
	top, err := a.top.times(b.top)
	if err != nil {
		return a, err
	}
	bottom, err := a.bottom.times(b.bottom)
	return polyRatio{top, bottom}, err
}

// minus returns a - b.
func (a polyRatio) minus(b polyRatio) (polyRatio, error) {
	n, err := b.times(overOne(poly{{c: big.NewRat(-1, 1)}}))
	if err != nil {
		return a, err
	}
	return a.plus(n)
}

// over returns a ÷ b.
func (a polyRatio) over(b polyRatio) (polyRatio, error) {
	if len(b.top) == 0 {
		return a, errUnproved
	}
	// b is undefined where its bottom is 0, so that stays in the bottom of the answer.
	top, err := b.bottom.times(b.bottom)
	if err != nil {
		return a, err
	}
	bottom, err := b.top.times(b.bottom)
	if err != nil {
		return a, err
	}
	return a.times(polyRatio{top, bottom})
}

func (a polyRatio) pow(k int) (polyRatio, error) {
	if k == 0 && len(a.top.letters())+len(a.bottom.letters()) > 0 {
		return a, errUnproved // it may be 0⁰ for some n
	}
	if k < 0 {
		b, err := overOne(onePoly).over(a)
		if err != nil {
			return a, err
		}
		a, k = b, -k
	}
	top, err := a.top.pow(k)
	if err != nil {
		return a, err
	}
	bottom, err := a.bottom.pow(k)
	return polyRatio{top, bottom}, err
}

// replace puts a polyRatio in place of each letter of p.
func (p poly) replace(with map[string]polyRatio) (polyRatio, error) {
	total := overOne(nil)
	for _, m := range p {
		t := overOne(poly{{c: m.c}})
		for _, v := range m.vars {
			f, err := with[v.name].pow(v.k)
			if err != nil {
				return t, err
			}
			if t, err = t.times(f); err != nil {
				return t, err
			}
		}
		var err error
		if total, err = total.plus(t); err != nil {
			return t, err
		}
	}
	return total, nil
}

func (a polyRatio) replace(with map[string]polyRatio) (polyRatio, error) {
	top, err := a.top.replace(with)
	if err != nil {
		return a, err
	}
	bottom, err := a.bottom.replace(with)
	if err != nil {
		return a, err
	}
	return top.over(bottom)
}

// linear returns u and v in p = u × name + v, when p has name only to the first power.
func (p poly) linear(name string) (u, v poly, ok bool) {
	for _, m := range p {
		i := slices.IndexFunc(m.vars, func(v varPower) bool { return v.name == name })
		switch {
		case i < 0:
			v = append(v, m)
		case m.vars[i].k > 1:
			return nil, nil, false
		default:
			u = append(u, monomial{m.c, slices.Delete(slices.Clone(m.vars), i, i+1)})
		}
	}
	return u, v, true
}

// line returns a and b when q is an + b, with a and b whole and not large.
func (q polyRatio) line(n string) (a, b int, ok bool) {
	bottom, ok := q.bottom.number().(*big.Rat)
	names := q.top.letters()
	if !ok || len(names) != 1 || names[0] != n {
		return 0, 0, false
	}
	cs := q.top.coefficients()
	if len(cs) != 2 {
		return 0, 0, false
	}
	var ns [2]int
	for i, v := range cs {
		x, ok := v.(*big.Rat)
		if !ok {
			return 0, 0, false
		}
		x = new(big.Rat).Quo(x, bottom)
		if !x.IsInt() || x.Num().BitLen() > 6 {
			return 0, 0, false
		}
		ns[i] = int(x.Num().Int64())
	}
	return ns[1], ns[0], true
}

// number returns q when it has no letters.
func (q polyRatio) number() (*big.Rat, bool) {
	top, ok1 := q.top.number().(*big.Rat)
	bottom, ok2 := q.bottom.number().(*big.Rat)
	if !ok1 || !ok2 || bottom.Sign() == 0 {
		return nil, false
	}
	return new(big.Rat).Quo(top, bottom), true
}

// integer returns q when it is a whole number.
func (q polyRatio) integer() (*big.Int, bool) {
	x, ok := q.number()
	if !ok || !x.IsInt() {
		return nil, false
	}
	return x.Num(), true
}

// sum returns the sum of t from a whole number to n as a polynomial in n, if t is a polynomial in n:
// the sum of n from 1 is n²/2 + n/2.
func (t polyRatio) sum(n string, from *big.Int) (polyRatio, bool) {
	names := t.top.letters()
	if len(t.bottom.letters()) > 0 || len(names) > 1 || len(names) == 1 && names[0] != n {
		return t, false
	}
	// Going up by one must add t: F(n) - F(n - 1) = t(n). The highest power of what is left
	// settles the next term of F each time.
	before := map[string]polyRatio{n: overOne(fromCoefficients(n, []*big.Rat{big.NewRat(-1, 1), big.NewRat(1, 1)}))}
	var f poly
	for left := t.top; len(left) > 0; {
		k := left[0].degree() + 1
		m := poly{{c: times(big.NewRat(1, int64(k)), left[0].c), vars: []varPower{{n, k}}}}
		f = append(f, m...)
		b, err := m.replace(before)
		if err != nil {
			return t, false
		}
		step, err := m.minus(b.top)
		if err != nil {
			return t, false
		}
		if left, err = left.minus(step); err != nil {
			return t, false
		}
	}
	start := new(big.Rat).SetInt(new(big.Int).Sub(from, one))
	b, err := f.replace(map[string]polyRatio{n: overOne(poly{{c: start}})})
	if start.Sign() == 0 {
		b, err = overOne(nil), nil
	}
	if err != nil {
		return t, false
	}
	top, err := f.minus(b.top)
	return polyRatio{top, t.bottom}, err == nil
}

// leaves returns what is left when p is divided by m, where the letters of p leave now.
func (p poly) leaves(now map[string]*big.Int, m *big.Int) (*big.Int, bool) {
	total := new(big.Int)
	for _, t := range p {
		c, ok := t.c.(*big.Rat)
		if !ok || !c.IsInt() {
			return nil, false
		}
		x := new(big.Int).Set(c.Num())
		for _, v := range t.vars {
			x.Mul(x, new(big.Int).Exp(now[v.name], big.NewInt(int64(v.k)), m))
		}
		total.Add(total, x)
	}
	return total.Mod(total, m), true
}
