package main

import (
	"fmt"
	"math/big"
	"slices"
)

// Reading a statement about n for a proof, as a polyRatio of polynomials in n and the atoms.

func (p *prover) read(n *node, vars map[string]polyRatio) (polyRatio, error) {
	switch n.op {
	case "num":
		if q, ok := polyOf(n.val); ok {
			return overOne(q), nil
		}
	case "name":
		if q, ok := vars[n.name]; ok {
			return q, nil
		}
		v, err := p.c.lookup(n.name)
		if q, ok := polyOf(v); ok && err == nil {
			return overOne(q), nil
		}
	case "neg", "pos", "+", "-", "×", "÷":
		return p.arith(n, vars)
	case "^":
		return p.power(n, vars)
	case "!":
		return p.factorial(n, vars)
	case "Σ", "Π":
		return p.series(n, vars)
	case "call":
		return p.call(n, vars)
	}
	return polyRatio{}, errUnproved
}

func (p *prover) arith(n *node, vars map[string]polyRatio) (polyRatio, error) {
	a, err := p.read(n.kids[0], vars)
	if err != nil || n.op == "pos" {
		return a, err
	}
	if n.op == "neg" {
		return overOne(nil).minus(a)
	}
	b, err := p.read(n.kids[1], vars)
	if err != nil {
		return b, err
	}
	switch n.op {
	case "+":
		return a.plus(b)
	case "-":
		return a.minus(b)
	case "×":
		return a.times(b)
	}
	return a.over(b)
}

// power reads a power. The exponent is a number, or it is an + b, as in 2ⁿ⁺¹.
func (p *prover) power(n *node, vars map[string]polyRatio) (polyRatio, error) {
	x, err := p.read(n.kids[0], vars)
	if err != nil {
		return x, err
	}
	e, err := p.read(n.kids[1], vars)
	if err != nil {
		return x, err
	}
	if k, ok := e.integer(); ok && k.IsInt64() && k.Int64() <= maxPoly && k.Int64() >= -maxPoly {
		return x.pow(int(k.Int64()))
	}
	a, b, ok := e.line(p.n)
	r, ok1 := x.number()
	if !ok || !ok1 || r.Sign() == 0 {
		return x, errUnproved
	}
	y, err := x.pow(b)
	if err != nil {
		return x, err
	}
	z, err := p.powers(r, a)
	if err != nil {
		return x, err
	}
	return y.times(z)
}

// powers returns r to the power an. It is made of the primes in r, as 12ⁿ is (2ⁿ)² × 3ⁿ,
// so that 2ⁿ × 6ⁿ is seen to be the same thing.
func (p *prover) powers(r *big.Rat, a int) (polyRatio, error) {
	var sides [2][]varPower // the top and the bottom
	if r.Sign() < 0 && a%2 != 0 {
		p.atom("(-1)ⁿ", "sign", big.NewInt(-1))
		sides[0] = append(sides[0], varPower{"(-1)ⁿ", 1})
	}
	for side, m := range []*big.Int{new(big.Int).Abs(r.Num()), r.Denom()} {
		primes, err := p.c.primes(m)
		if err != nil {
			return polyRatio{}, err
		}
		if a < 0 {
			side = 1 - side
		}
		for _, f := range primes {
			name := "(" + f.p.String() + ")ⁿ"
			p.atom(name, "power", f.p)
			sides[side] = append(sides[side], varPower{name, f.e * max(a, -a)})
		}
	}
	top, err := onePoly.times(poly{{big.NewRat(1, 1), sides[0]}})
	if err != nil {
		return polyRatio{}, err
	}
	bottom, err := onePoly.times(poly{{big.NewRat(1, 1), sides[1]}})
	return polyRatio{top, bottom}, err
}

// atom adds a power of a base, if it is new.
func (p *prover) atom(name, kind string, base *big.Int) {
	next := poly{{c: new(big.Rat).SetInt(base), vars: []varPower{{name, 1}}}}
	p.add(atom{name: name, kind: kind, base: base, next: overOne(next)})
}

// add returns a, after adding it if it is new.
func (p *prover) add(a atom) polyRatio {
	if !slices.ContainsFunc(p.atoms, func(b atom) bool { return a.name == b.name }) {
		p.atoms = append(p.atoms, a)
	}
	return overOne(letter(a.name))
}

// factorial reads (n + b)!, which is n! times or divided by the numbers between.
func (p *prover) factorial(n *node, vars map[string]polyRatio) (polyRatio, error) {
	x, err := p.read(n.kids[0], vars)
	if err != nil {
		return x, err
	}
	a, b, ok := x.line(p.n)
	if !ok || a != 1 || b < -1 {
		return x, errUnproved
	}
	next, err := p.plus(1).times(letter("n!"))
	if err != nil {
		return x, err
	}
	q := p.add(atom{name: "n!", kind: "!", next: overOne(next)})
	if b == -1 {
		return q.over(overOne(letter(p.n)))
	}
	for i := 1; i <= b && err == nil; i++ {
		q, err = q.times(overOne(p.plus(int64(i))))
	}
	return q, err
}

// series reads Σ or Π.
func (p *prover) series(n *node, vars map[string]polyRatio) (polyRatio, error) {
	lo, err := p.read(n.kids[0], vars)
	if err != nil {
		return lo, err
	}
	hi, err := p.read(n.kids[1], vars)
	if err != nil {
		return hi, err
	}
	from, ok := lo.integer()
	a, b, ok1 := hi.line(p.n)
	if !ok || !ok1 || a != 1 || b < -1 || from.Cmp(big.NewInt(int64(min(2, 2+b)))) > 0 {
		return lo, errUnproved
	}
	t, err := p.term(n, vars)
	if err != nil {
		return t, err
	}
	if s, ok := t.sum(p.n, from); ok && n.op == "Σ" {
		return s.replace(map[string]polyRatio{p.n: hi})
	}
	return p.growing(n.op, from, t, b)
}

// term reads what Σ or Π adds or multiplies, with n in place of its letter.
func (p *prover) term(n *node, vars map[string]polyRatio) (polyRatio, error) {
	inner := map[string]polyRatio{}
	for name, q := range vars {
		if len(q.top.letters())+len(q.bottom.letters()) == 0 {
			inner[name] = q
		} else if name != n.name && n.kids[2].uses(name) {
			return q, errUnproved // the term must depend on its own letter only
		}
	}
	inner[n.name] = overOne(letter(p.n))
	t, err := p.read(n.kids[2], inner)
	if err != nil || !p.neverZero(t.bottom) {
		return t, errUnproved
	}
	return t, nil
}

// growing returns the sum or product of t up to n + b, by way of an atom for the one up to n.
// Its value for n + 1 is its value for n with one more term.
func (p *prover) growing(op string, from *big.Int, t polyRatio, b int) (polyRatio, error) {
	join := polyRatio.plus
	if op == "Π" {
		join = polyRatio.times
	}
	name := fmt.Sprintf("%s from %s of (%s)/(%s)", op, from, t.top, t.bottom)
	after, err := t.replace(p.step())
	if err != nil {
		return t, err
	}
	next, err := join(overOne(letter(name)), after)
	if err != nil {
		return t, err
	}
	q := p.add(atom{name: name, kind: op, next: next})
	if b == -1 {
		if op == "Π" {
			return q, errUnproved
		}
		return q.minus(t)
	}
	for i := 1; i <= b && err == nil; i++ {
		if q, err = join(q, after); err == nil {
			after, err = after.replace(p.step())
		}
	}
	return q, err
}

// call reads a function by putting its values into what it is defined to be.
func (p *prover) call(n *node, vars map[string]polyRatio) (polyRatio, error) {
	f, ok := n.fn.(*function)
	if !ok || p.depth > 20 {
		return polyRatio{}, errUnproved
	}
	inner := map[string]polyRatio{}
	for i, k := range n.kids {
		q, err := p.read(k, vars)
		if err != nil || !p.neverZero(q.bottom) {
			return q, errUnproved
		}
		inner[f.params[i]] = q
	}
	c := p.c
	p.c, p.depth = newCalc(f.env), p.depth+1
	q, err := p.read(f.body, inner)
	p.c, p.depth = c, p.depth-1
	return q, err
}
