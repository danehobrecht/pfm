package main

import (
	"cmp"
	"math/big"
	"slices"
	"strings"
)

// Factoring a polynomial in one letter: factor(x² - 5x + 6) is (x - 2)(x - 3).

// A factored is a number times polynomials that cannot be factored further, each to a power.
type factored struct {
	c     *big.Rat
	parts []polyPower
}

type polyPower struct {
	p poly
	k int
}

var errHard = algebraErrorf("this polynomial is too hard for pfm to factor")

// maxTries is how many polynomials pfm tries as a factor.
const maxTries = 20_000

// factorPoly factors p, whose numbers must be fractions.
func (c *calc) factorPoly(p poly) (factored, error) {
	names := p.letters()
	if len(names) != 1 {
		return factored{}, algebraErrorf("factor takes a polynomial in one letter")
	}
	var cs []*big.Rat
	for _, v := range p.coefficients() {
		x, ok := v.(*big.Rat)
		if !ok {
			return factored{}, algebraErrorf("factor takes a polynomial whose numbers are fractions, not roots or π")
		}
		cs = append(cs, x)
	}
	f, part := primitive(cs)
	parts, err := c.split(f)
	if err != nil {
		return factored{}, err
	}
	all := factored{c: part}
	for _, g := range parts {
		q := fromCoefficients(names[0], g)
		if n := len(all.parts); n > 0 && format(all.parts[n-1].p) == format(q) {
			all.parts[n-1].k++
		} else {
			all.parts = append(all.parts, polyPower{q, 1})
		}
	}
	return all, nil
}

// primitive writes a polynomial as a fraction times one with whole numbers that have
// no common factor, the last of them above 0.
func primitive(cs []*big.Rat) ([]*big.Rat, *big.Rat) {
	top, bottom := new(big.Int), big.NewInt(1)
	for _, x := range cs {
		top.GCD(nil, nil, top, new(big.Int).Abs(x.Num()))
		g := new(big.Int).GCD(nil, nil, bottom, x.Denom())
		bottom.Mul(bottom, new(big.Int).Quo(x.Denom(), g))
	}
	part := new(big.Rat).SetFrac(top, bottom)
	if cs[len(cs)-1].Sign() < 0 {
		part.Neg(part)
	}
	f := make([]*big.Rat, len(cs))
	for i, x := range cs {
		f[i] = new(big.Rat).Quo(x, part)
	}
	return f, part
}

// split returns the factors of f, which has whole numbers and no common factor, from least to greatest.
func (c *calc) split(f []*big.Rat) ([][]*big.Rat, error) {
	for d := 1; d <= (len(f)-1)/2; d++ {
		g, err := c.divisor(f, d)
		if err != nil {
			return nil, err
		}
		if g == nil {
			continue
		}
		rest, _ := divide(f, g)
		more, err := c.split(rest)
		if err != nil {
			return nil, err
		}
		all := append(more, g)
		slices.SortFunc(all, compareFactors)
		return all, nil
	}
	return [][]*big.Rat{f}, nil
}

// compareFactors puts x first, then low degrees, then small roots: x(x + 1)(x - 2)(x² + 1).
func compareFactors(f, g []*big.Rat) int {
	if n := cmp.Compare(len(f), len(g)); n != 0 {
		return n
	}
	if n := cmp.Compare(f[0].Num().BitLen(), 0) - cmp.Compare(g[0].Num().BitLen(), 0); n != 0 {
		return n
	}
	// The root of ax + b is -b/a, so the larger b/a goes first.
	return slices.CompareFunc(f, g, func(x, y *big.Rat) int {
		return new(big.Rat).Quo(y, g[len(g)-1]).Cmp(new(big.Rat).Quo(x, f[len(f)-1]))
	})
}

// A place is a whole number a, with the whole numbers that divide f(a).
type place struct {
	a        *big.Rat
	divisors []*big.Rat
}

// divisor returns a factor of f of degree d, or nil if there is none. This is Kronecker's method:
// if g divides f, then g(a) divides f(a) for every whole a. A g of degree d is settled by
// its values at d + 1 places, so there are only so many to try.
func (c *calc) divisor(f []*big.Rat, d int) ([]*big.Rat, error) {
	places, root := c.places(f, d)
	if root != nil {
		return []*big.Rat{new(big.Rat).Neg(root), big.NewRat(1, 1)}, nil // x - root
	}
	if len(places) <= d {
		return nil, errHard
	}
	half := &places[0].divisors // g and -g both divide f, so one will do
	*half = (*half)[:len(*half)/2]
	tries := 1
	for _, p := range places {
		if tries *= len(p.divisors); tries > maxTries {
			return nil, errHard
		}
	}
	basis := basisOf(places)
	for n := range tries {
		if err := c.step(1); err != nil {
			return nil, err
		}
		g := through(places, basis, n)
		if g[d].Sign() == 0 || slices.ContainsFunc(g, func(x *big.Rat) bool { return !x.IsInt() }) {
			continue
		}
		if _, even := divide(f, g); even {
			g, _ = primitive(g)
			return g, nil
		}
	}
	return nil, nil
}

// places returns the d + 1 places where f(a) has the fewest divisors, or an a where f(a) is 0.
func (c *calc) places(f []*big.Rat, d int) (places []place, root *big.Rat) {
	for i := range 3*d + 5 {
		a := big.NewRat(int64((i+1)/2*(1-i%2*2)), 1) // 0, -1, 1, -2, 2, ...
		y := at(f, a)
		if y.Sign() == 0 {
			return nil, a
		}
		if ds, err := c.divisorsOf(y); err == nil { // if not, another place will do
			places = append(places, place{a, ds})
		}
	}
	slices.SortStableFunc(places, func(p, q place) int { return cmp.Compare(len(p.divisors), len(q.divisors)) })
	return places[:min(d+1, len(places))], nil
}

// basisOf returns a polynomial for each place, which is 1 there and 0 at the others.
func basisOf(places []place) [][]*big.Rat {
	var basis [][]*big.Rat
	for i, p := range places {
		b := []*big.Rat{big.NewRat(1, 1)}
		for j, q := range places {
			if i != j {
				part := new(big.Rat).Inv(new(big.Rat).Sub(p.a, q.a))
				b = multiplied(b, []*big.Rat{new(big.Rat).Neg(new(big.Rat).Mul(q.a, part)), part})
			}
		}
		basis = append(basis, b)
	}
	return basis
}

// through returns the polynomial through one divisor at each place. Each n makes another choice.
func through(places []place, basis [][]*big.Rat, n int) []*big.Rat {
	g := make([]*big.Rat, len(places))
	for k := range g {
		g[k] = new(big.Rat)
	}
	for i, p := range places {
		y := p.divisors[n%len(p.divisors)]
		n /= len(p.divisors)
		for k := range g {
			g[k].Add(g[k], new(big.Rat).Mul(y, basis[i][k]))
		}
	}
	return g
}

// divisorsOf returns every whole number that divides y: first those above 0, then the same below.
func (c *calc) divisorsOf(y *big.Rat) ([]*big.Rat, error) {
	primes, err := c.primes(new(big.Int).Abs(y.Num()))
	if err != nil {
		return nil, err
	}
	ds := []*big.Rat{big.NewRat(1, 1)}
	for _, f := range primes {
		p := new(big.Rat).SetInt(f.p)
		for i := range len(ds) * f.e { // each new one is p times one already there
			ds = append(ds, new(big.Rat).Mul(ds[i], p))
		}
	}
	for _, d := range ds {
		ds = append(ds, new(big.Rat).Neg(d))
	}
	return ds, nil
}

// at works out f at x.
func at(f []*big.Rat, x *big.Rat) *big.Rat {
	y := new(big.Rat)
	for i := len(f) - 1; i >= 0; i-- {
		y.Add(y.Mul(y, x), f[i])
	}
	return y
}

func multiplied(f, g []*big.Rat) []*big.Rat {
	h := make([]*big.Rat, len(f)+len(g)-1)
	for i := range h {
		h[i] = new(big.Rat)
	}
	for i, x := range f {
		for j, y := range g {
			h[i+j].Add(h[i+j], new(big.Rat).Mul(x, y))
		}
	}
	return h
}

// divide returns f ÷ g, and whether it comes out even, with whole numbers.
func divide(f, g []*big.Rat) ([]*big.Rat, bool) {
	rest := slices.Clone(f)
	d := len(g) - 1
	q := make([]*big.Rat, len(f)-d)
	for i := len(q) - 1; i >= 0; i-- {
		q[i] = new(big.Rat).Quo(rest[i+d], g[d])
		if !q[i].IsInt() {
			return nil, false
		}
		for j, x := range g {
			rest[i+j] = new(big.Rat).Sub(rest[i+j], new(big.Rat).Mul(q[i], x))
		}
	}
	return q, !slices.ContainsFunc(rest, func(x *big.Rat) bool { return x.Sign() != 0 })
}

// String writes 2(x + 1)²(x - 3).
func (f factored) String() string {
	if len(f.parts) == 1 && f.parts[0].k == 1 && f.c.IsInt() && f.c.Num().Cmp(one) == 0 {
		return f.parts[0].p.String()
	}
	var b strings.Builder
	switch n := f.c.Num().String(); n {
	case "1":
	case "-1":
		b.WriteString("-")
	default:
		b.WriteString(n)
	}
	for _, g := range f.parts {
		if len(g.p) == 1 {
			b.WriteString(raisedTo(g.p.String(), g.k))
		} else {
			b.WriteString(raisedTo("("+g.p.String()+")", g.k))
		}
	}
	if !f.c.IsInt() {
		b.WriteString("/" + f.c.Denom().String())
	}
	return b.String()
}
