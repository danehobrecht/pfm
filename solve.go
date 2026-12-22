package main

import (
	"errors"
	"math/big"
	"slices"
	"strings"
)

// solve solves an equation, n, for the one letter in it.
func (c *calc) solve(n *node) (string, error) {
	p, err := c.difference(n)
	if err != nil {
		return "", err
	}
	names := p.letters()
	switch len(names) {
	case 0:
		return c.show(len(p) == 0) // true when both sides are the same, whatever the letters are
	case 1:
	default:
		last := len(names) - 1
		or := " or "
		if last > 1 {
			or = ", or "
		}
		return "", algebraErrorf("pfm solves for one letter; give %s%s%s a value, like let %s = 2",
			strings.Join(names[:last], ", "), or, names[last], names[last])
	}
	roots, err := c.solutions(n, p, names[0])
	if err != nil {
		return "", err
	}
	if len(roots) != 1 {
		return names[0] + " ∈ " + format(roots), nil
	}
	if isApprox(roots[0]) {
		return names[0] + " " + show(roots[0]), nil
	}
	return names[0] + " = " + show(roots[0]), nil
}

// difference returns the left side of an equation minus the right.
func (c *calc) difference(n *node) (poly, error) {
	a, err := c.eval(n.kids[0])
	if err != nil {
		return nil, err
	}
	b, err := c.eval(n.kids[1])
	if err != nil {
		return nil, err
	}
	if !isNumber(a) && !isPoly(a) || !isNumber(b) && !isPoly(b) {
		return nil, needNumber()
	}
	d, err := c.arith("-", a, b)
	if err != nil {
		return nil, err
	}
	p, ok := polyOf(d)
	if !ok {
		return nil, needNumber()
	}
	return p, nil
}

// solutions returns the values of a letter that make the equation n true, where p is its difference.
func (c *calc) solutions(n *node, p poly, name string) (set, error) {
	roots, err := c.roots(p)
	// In (x² - 1)/(x - 1) = 2, x cannot be 1, though x + 1 = 2 says that it is.
	return slices.DeleteFunc(roots, func(x value) bool {
		try := c.scope()
		try.local[name] = x
		_, err := try.eval(n)
		return errors.Is(err, errZero)
	}), err
}

// roots returns the real numbers that make p, a polynomial in one letter, 0.
func (c *calc) roots(p poly) (set, error) {
	parts := []polyPower{{p, 1}}
	if f, err := c.factorPoly(p); err == nil {
		parts = f.parts
	}
	var all []value
	for _, f := range parts {
		xs, err := c.rootsOf(f.p.coefficients())
		if err != nil {
			return nil, err
		}
		all = append(all, xs...)
	}
	v, err := newSet(all)
	if err != nil {
		return nil, err
	}
	return v.(set), nil
}

// rootsOf solves a polynomial by its coefficients: ax² + bx + c, or axⁿ + c.
func (c *calc) rootsOf(cs []value) ([]value, error) {
	n := len(cs) - 1
	if n == 2 {
		return c.quadratic(cs[2], cs[1], cs[0])
	}
	if slices.ContainsFunc(cs[1:max(n, 1)], func(v value) bool { return !isZero(v) }) {
		return nil, algebraErrorf("pfm cannot solve this; it has a part of degree %d that does not factor", n)
	}
	x, err := c.arith("÷", cs[0], cs[n])
	if err != nil {
		return nil, err
	}
	x = times(big.NewRat(-1, 1), x)
	if s, err := cmpReal(x, new(big.Rat)); err != nil || s < 0 && n%2 == 0 {
		return nil, err
	}
	r, err := c.root(x, n)
	if err != nil {
		return nil, algebraErrorf("pfm cannot solve this; it would take a root of degree %d", n)
	}
	if n%2 == 1 {
		return []value{r}, nil
	}
	return []value{r, times(big.NewRat(-1, 1), r)}, nil
}

// quadratic solves ax² + bx + z = 0. The answers are h ± √d, where h is -b/2a and d is h² - z/a.
func (c *calc) quadratic(a, b, z value) ([]value, error) {
	var err error
	do := func(op string, x, y value) value {
		if err != nil {
			return nil
		}
		x, err = c.arith(op, x, y)
		return x
	}
	h := do("÷", do("×", b, big.NewRat(-1, 2)), a)
	d := do("-", do("×", h, h), do("÷", z, a))
	if err != nil {
		return nil, err
	}
	if s, err := cmpReal(d, new(big.Rat)); err != nil || s < 0 {
		return nil, err
	}
	r, err := c.root(d, 2)
	if err != nil {
		return nil, err
	}
	return []value{do("-", h, r), do("+", h, r)}, err
}
