package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// An equation can be settled for every member of an infinite set at once, by algebra:
// ∀x ∈ ℝ, (x + 1)² = x² + 2x + 1, or {x ∈ ℝ : x² = 4}.

// show writes the answer v, and what must be so for it to hold: x + 1, x ≠ 1.
func (c *calc) show(v value) (string, error) {
	s := show(v)
	if v == value(false) {
		return s, nil
	}
	limits, err := c.limits(nil)
	return strings.Join(append([]string{s}, limits...), ", "), err
}

// limits says which values the letters on this line cannot have, since the line divides by 0 there.
// A letter that is in a set, such as ℕ, is only told of the members of that set.
func (c *calc) limits(in map[string]numbers) ([]string, error) {
	var all []string
	for _, q := range *c.holes {
		s, err := c.without(q, in)
		if err != nil {
			return nil, err
		}
		if s != "" && !slices.Contains(all, s) {
			all = append(all, s)
		}
	}
	return all, nil
}

// without says that q is not 0, as simply as it can.
func (c *calc) without(q poly, in map[string]numbers) (string, error) {
	names := q.letters()
	roots, err := c.roots(q)
	if len(names) != 1 || err != nil {
		return q.String() + " ≠ 0", nil
	}
	if s, ok := in[names[0]]; ok {
		if roots, err = membersOf(roots, s); err != nil {
			return "", err
		}
	}
	switch len(roots) {
	case 0:
		return "", nil
	case 1:
		return names[0] + " ≠ " + format(roots[0]), nil
	}
	return names[0] + " ∉ " + format(roots), nil
}

// membersOf returns the members of xs that are in s.
func membersOf(xs set, s numbers) (set, error) {
	var in set
	for _, x := range xs {
		ok, err := member(x, s)
		if err != nil {
			return nil, err
		}
		if ok {
			in = append(in, x)
		}
	}
	return in, nil
}

// where returns the x in an infinite set for which an equation holds, and whether it holds for all.
// It returns errInfinite when n is not such a statement, as when it is not an equation.
func (c *calc) where(n *node) (xs set, all bool, err error) {
	from, err := c.eval(n.kids[0])
	if err != nil {
		return nil, false, err
	}
	s, ok := from.(numbers)
	if !ok || n.kids[1].op != "=" {
		return nil, false, errInfinite
	}
	inner := c.scope()
	inner.holes = new([]poly)
	inner.local[n.name] = letter(n.name)
	p, err := inner.difference(n.kids[1])
	if err != nil {
		return nil, false, infinite(err)
	}
	if len(p) == 0 {
		limits, err := inner.limits(map[string]numbers{n.name: s})
		if err == nil && len(limits) > 0 {
			err = algebraErrorf("this is true only for %s", strings.Join(limits, ", "))
		}
		return nil, err == nil, err
	}
	switch names := p.letters(); {
	case len(names) == 0:
		return set{}, false, nil
	case len(names) > 1 || names[0] != n.name:
		return nil, false, errInfinite
	}
	if xs, err = inner.solutions(n.kids[1], p, n.name); err != nil {
		return nil, false, err
	}
	xs, err = membersOf(xs, s)
	return xs, false, err
}

// errInfinite means that a statement about an infinite set is not one that algebra settles.
var errInfinite = errors.New("not settled by algebra")

// infinite turns an error for a line that is not algebra, such as sin x = 0, into errInfinite.
func infinite(err error) error {
	if errors.As(err, new(algebraError)) || errors.Is(err, errZero) || errors.Is(err, errTooLarge) {
		return err
	}
	return errInfinite
}

// always settles ∀x ∈ ℝ, P, when P is an equation. There may be more letters, as in
// ∀m, n ∈ ℕ, m + n = n + m. It returns "" when n is not such a statement.
func (c *calc) always(n *node) (string, error) {
	inner := c.scope()
	inner.holes = new([]poly)
	in := map[string]numbers{}
	var names []string
	for ; n.op == "∀"; n = n.kids[1] {
		from, err := inner.eval(n.kids[0])
		s, ok := from.(numbers)
		if err != nil || !ok {
			return "", nil // it has a finite set, so each member can be tried
		}
		in[n.name], names = s, append(names, n.name)
		inner.local[n.name] = letter(n.name)
	}
	if len(names) == 0 || n.op != "=" {
		return "", nil
	}
	p, err := inner.difference(n)
	if err != nil {
		if err = infinite(err); err == errInfinite {
			err = nil
		}
		return "", err
	}
	limits, err := inner.limits(in)
	switch {
	case err != nil:
		return "", err
	case len(limits) > 0:
		return "", algebraErrorf("this divides by zero unless %s", strings.Join(limits, ", "))
	case len(p) == 0:
		return "proved", nil
	}
	at, err := c.fails(p, names, in)
	return "false, at " + at, err
}

// fails finds a value for each letter that makes p other than 0. A polynomial of degree d
// is 0 for at most d values of a letter, unless it is 0 for all, so one of the first d + 1 will do.
func (c *calc) fails(p poly, names []string, in map[string]numbers) (string, error) {
	var at []string
	for _, name := range names {
		x := big.NewRat(1, 1)
		for {
			if ok, err := member(x, in[name]); err != nil {
				return "", err
			} else if ok {
				v, err := c.put(p, name, x)
				if err != nil {
					return "", err
				}
				if q, _ := polyOf(v); len(q) > 0 {
					p = q
					break
				}
			}
			x = new(big.Rat).Add(x, big.NewRat(1, 1))
		}
		at = append(at, fmt.Sprintf("%s = %s", name, format(x)))
	}
	return strings.Join(at, ", "), nil
}
