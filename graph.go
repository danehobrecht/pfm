package main

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
)

// Graphs: y = x² - 2, or y = x² - 2, -3 ≤ x ≤ 3.

// A graph is y = body, for x from lo to hi.
type graph struct {
	c      *calc
	body   *node
	lo, hi value
	first  error // why y had no value, the first time it had none
}

// A point is on the graph at t, which is 0 at lo and 1 at hi. When ok is false, y has no value there.
type point struct {
	t  *big.Rat
	y  float64
	ok bool
}

// isGraph reports whether a graph starts here. If y is defined, y = x² is a question.
func (p *parser) isGraph() bool {
	return p.peek().text == "y" && p.toks[p.pos+1].text == "=" && !p.isVar("y")
}

// graph reads y = x² - 2 and draws it.
func (p *parser) graph() (string, error) {
	p.pos += 2
	body, err := p.with([]string{"x"}, p.cases)
	if err != nil {
		return "", err
	}
	g := &graph{c: newCalc(p.env).scope(), body: body, lo: big.NewRat(-5, 1), hi: big.NewRat(5, 1)}
	if p.isOp(",") {
		p.next()
		err = p.domain(g)
	}
	if err == nil {
		err = p.end()
	}
	if err != nil {
		return "", err
	}
	return g.draw()
}

// domain reads -3 ≤ x ≤ 3.
func (p *parser) domain(g *graph) error {
	bad := errors.New("after the comma, say where x starts and stops, like -3 ≤ x ≤ 3")
	n, err := p.with([]string{"x"}, p.expr)
	if err != nil {
		return err
	}
	up := func(op string) bool { return op == "≤" || op == "<" }
	if n.op != "chain" || len(n.ops) != 2 || !up(n.ops[0]) || !up(n.ops[1]) || n.kids[1].name != "x" {
		return bad
	}
	if n.kids[0].uses("x") || n.kids[2].uses("x") {
		return bad
	}
	if g.lo, err = g.c.eval(n.kids[0]); err != nil {
		return err
	}
	if g.hi, err = g.c.eval(n.kids[2]); err != nil {
		return err
	}
	if !isNumber(g.lo) || !isNumber(g.hi) {
		return bad
	}
	if s, err := cmpReal(g.lo, g.hi); err != nil || s >= 0 {
		return fmt.Errorf("x has nowhere to go from %s to %s", format(g.lo), format(g.hi))
	}
	return nil
}

// uses reports whether the variable name is in n.
func (n *node) uses(name string) bool {
	return (n.op == "name" || n.op == "letter") && n.name == name || slices.ContainsFunc(n.kids, func(k *node) bool { return k.uses(name) })
}

// at works out the point at t.
func (g *graph) at(t *big.Rat) point {
	y, err := g.value(t)
	if err != nil {
		if g.first == nil {
			g.first = err
		}
		return point{t: t}
	}
	f, _ := decimal(y).Float64()
	return point{t, min(max(f, -math.MaxFloat64/4), math.MaxFloat64/4), true}
}

// value works out y where x is lo + t(hi - lo).
func (g *graph) value(t *big.Rat) (value, error) {
	d, err := g.c.arith("-", g.hi, g.lo)
	if err != nil {
		return nil, err
	}
	x, err := g.c.arith("+", g.lo, times(t, d))
	if err != nil {
		return nil, err
	}
	g.c.local["x"] = x
	y, err := g.c.eval(g.body)
	if err == nil && !isNumber(y) {
		err = fmt.Errorf("a graph needs numbers, not %s", format(y))
	}
	return y, err
}

// points works out n + 1 points, evenly spaced.
func (g *graph) points(n int) ([]point, error) {
	var ps []point
	some := false
	for i := 0; i <= n; i++ {
		q := g.at(big.NewRat(int64(i), int64(n)))
		ps = append(ps, q)
		some = some || q.ok
	}
	if !some {
		return nil, g.first
	}
	return ps, g.c.step(0) // too many steps would look like a gap
}

// gap returns how far apart a and b are, up or down. Where one of them has no value, that is without limit.
func (v view) gap(a, b point) float64 {
	switch {
	case a.ok != b.ok:
		return math.Inf(1)
	case !a.ok, a.y > v.top && b.y > v.top, a.y < v.bottom && b.y < v.bottom:
		return 0
	}
	return math.Abs(a.y - b.y)
}

// curve returns the lines to draw from a to b. When they are far apart it looks between them,
// where they are farthest apart, again and again. If they never come together, the graph has
// a break there, as 1/x has at 0, and the lines stop on each side of it.
func (g *graph) curve(v view, a, b point) [][2]point {
	near := 1.5 * (v.top - v.bottom) / float64(v.high())
	l, r := a, b
	for i := 0; v.gap(l, r) > near; i++ {
		if i == 40 {
			return drawn([2]point{a, l}, [2]point{r, b})
		}
		t := new(big.Rat).Add(l.t, r.t)
		m := g.at(t.Mul(t, big.NewRat(1, 2)))
		if v.gap(l, m) >= v.gap(m, r) {
			r = m
		} else {
			l = m
		}
	}
	return drawn([2]point{a, b})
}

// drawn returns the lines that have a point at both ends.
func drawn(lines ...[2]point) [][2]point {
	return slices.DeleteFunc(lines, func(l [2]point) bool { return !l[0].ok || !l[1].ok })
}
