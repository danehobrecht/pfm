package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
)

// Proof by induction: ∀n ∈ ℕ, Σₖ₌₁ⁿ k = n(n + 1)/2.

// tested is how many values of n pfm tries before it looks for a proof.
const tested = 50

// farthestRemainder is how many values of n pfm follows, to see what they leave when divided.
const farthestRemainder = 100_000

// errUnproved means that a statement is more than pfm can prove.
var errUnproved = errors.New("pfm cannot prove this")

// A prover holds what a statement about n is made of. An atom is a part that changes with n
// in a known way, such as 2ⁿ, n!, or Σₖ₌₁ⁿ k. The rest is polynomials in n
// and the atoms, one over another.
type prover struct {
	c     *calc
	n     string
	atoms []atom
	depth int // how many functions deep
}

type atom struct {
	name string    // its letter in the polynomials
	next polyRatio // what it is for n + 1
	kind string    // what sort of thing it is: "power", "sign", "!", "Σ", or "Π"
	base *big.Int  // for a power, the prime
}

// isInduction reports whether n is a statement about every natural number, as ∀n ∈ ℕ, 2 ∣ n² + n is.
func (n *node) isInduction() bool {
	return n.op == "∀" && n.kids[0].val == value(numbers("ℕ")) && n.kids[1].op != "∀" && n.kids[1].op != "∃"
}

// prove says whether a statement is true for every natural number, if it can.
func (c *calc) prove(n *node) (string, error) {
	inner := c.scope()
	k := int64(1)
	for ; k <= tested; k++ {
		inner.local[n.name] = big.NewRat(k, 1)
		v, err := inner.eval(n.kids[1])
		if err != nil && *c.steps > maxSteps && k > 1 {
			break // too much work to try more
		}
		if err != nil {
			return "", fmt.Errorf("at %s = %d, %w", n.name, k, err)
		}
		b, ok := v.(bool)
		if !ok {
			return "", fmt.Errorf("∀ needs a statement that is true or false, not %s", format(v))
		}
		if !b {
			return fmt.Sprintf("false, at %s = %d", n.name, k), nil
		}
	}
	p := &prover{c: newCalc(c.env), n: n.name}
	if p.holds(n.kids[1]) {
		return "proved", nil
	}
	return fmt.Sprintf("cannot tell; it is true for %s from 1 to %d", n.name, k-1), nil
}

// holds reports whether pfm can prove a statement that is known to be true for n = 1.
func (p *prover) holds(s *node) bool {
	if len(s.kids) != 2 || s.op != "=" && s.op != "∣" {
		return false
	}
	vars := map[string]polyRatio{p.n: overOne(letter(p.n))}
	a, err := p.read(s.kids[0], vars)
	if err != nil {
		return false
	}
	b, err := p.read(s.kids[1], vars)
	if err != nil {
		return false
	}
	if s.op == "∣" {
		return p.alwaysDivides(a, b)
	}
	d, err := a.minus(b)
	return err == nil && p.neverZero(d.bottom) && p.alwaysZero(d.top)
}

// alwaysZero reports whether d is 0 for every n, given that it is for n = 1. Either nothing is
// left of d, or this is the step of the induction: if d is 0 for n, then it is for n + 1.
func (p *prover) alwaysZero(d poly) bool {
	d = p.signs(d)
	if len(d) == 0 {
		return true
	}
	after, err := d.replace(p.step())
	if err != nil || !p.neverZero(after.bottom) {
		return false
	}
	return slices.ContainsFunc(p.atoms, func(a atom) bool {
		return (a.kind == "Σ" || a.kind == "Π") && p.follows(d, after.top, a.name)
	})
}

// follows reports whether d₁ = 0 follows from d = 0, by the letter S for a sum or product in both.
// If d is uS + v, then S is -v/u. So when d₁ is u₁S + v₁, it is 0 if v₁u - u₁v is.
func (p *prover) follows(d, d1 poly, name string) bool {
	u, v, ok := d.linear(name)
	u1, v1, ok1 := d1.linear(name)
	if !ok || !ok1 || !p.neverZero(u) {
		return false
	}
	x, err1 := u1.times(v)
	y, err2 := v1.times(u)
	if err1 != nil || err2 != nil {
		return false
	}
	left, err := y.minus(x)
	return err == nil && len(p.signs(left)) == 0
}

// step says what n and every atom become for n + 1.
func (p *prover) step() map[string]polyRatio {
	with := map[string]polyRatio{p.n: overOne(p.plus(1))}
	for _, a := range p.atoms {
		with[a.name] = a.next
	}
	return with
}

// plus returns n + k.
func (p *prover) plus(k int64) poly {
	return fromCoefficients(p.n, []*big.Rat{big.NewRat(k, 1), big.NewRat(1, 1)})
}

// signs uses ((-1)ⁿ)² = 1.
func (p *prover) signs(d poly) poly {
	i := slices.IndexFunc(p.atoms, func(a atom) bool { return a.kind == "sign" })
	if i < 0 {
		return d
	}
	var ms []monomial
	for _, m := range d {
		vars := slices.Clone(m.vars)
		for j := range vars {
			if vars[j].name == p.atoms[i].name {
				vars[j].k %= 2
			}
		}
		ms = append(ms, monomial{m.c, slices.DeleteFunc(vars, func(v varPower) bool { return v.k == 0 })})
	}
	if q, err := collect(ms); err == nil {
		return q
	}
	return d
}

// neverZero reports whether d is sure not to be 0 for any natural number n. Each part of d is
// written as its least value plus something, as n is 1 + m. If then every number in d has the
// same sign, and one stands alone, d cannot be 0.
func (p *prover) neverZero(d poly) bool {
	with := map[string]polyRatio{p.n: overOne(p.plus(1))}
	for _, a := range p.atoms {
		least := big.NewRat(1, 1)
		switch a.kind {
		case "power":
			least.SetInt(a.base)
		case "!":
		default:
			if slices.Contains(d.letters(), a.name) {
				return false
			}
		}
		with[a.name] = overOne(fromCoefficients(a.name, []*big.Rat{least, big.NewRat(1, 1)}))
	}
	q, err := d.replace(with)
	if err != nil || len(q.top) == 0 || len(q.top[len(q.top)-1].vars) > 0 {
		return false
	}
	sign := 0
	for _, m := range q.top {
		x, ok := m.c.(*big.Rat)
		if !ok || sign != 0 && x.Sign() != sign {
			return false
		}
		sign = x.Sign()
	}
	return true
}

// alwaysDivides reports whether a, a whole number, divides b for every n. What b leaves when divided
// by a depends only on what n and the atoms leave, and in time those come around again.
func (p *prover) alwaysDivides(a, b polyRatio) bool {
	d, ok := a.integer()
	bottom, ok1 := overOne(b.bottom).integer()
	if !ok || !ok1 {
		return false
	}
	m := new(big.Int).Mul(d, bottom)
	m.Abs(m)
	if m.Sign() == 0 {
		return false
	}
	now, ok := p.first()
	seen := map[string]bool{}
	step := p.step()
	for range farthestRemainder {
		r, whole := b.top.leaves(now, m)
		if !ok || !whole || r.Sign() != 0 {
			return false
		}
		key := fmt.Sprint(now)
		if seen[key] {
			return true
		}
		seen[key] = true
		next := map[string]*big.Int{}
		for name := range now {
			if next[name], whole = step[name].top.leaves(now, m); !whole {
				return false
			}
		}
		now = next
	}
	return false
}

// first returns what n and the atoms are when n is 1.
func (p *prover) first() (map[string]*big.Int, bool) {
	now := map[string]*big.Int{p.n: big.NewInt(1)}
	for _, a := range p.atoms {
		switch a.kind {
		case "power":
			now[a.name] = a.base
		case "sign":
			now[a.name] = big.NewInt(-1)
		case "!":
			now[a.name] = big.NewInt(1)
		default:
			return nil, false
		}
	}
	return now, true
}
