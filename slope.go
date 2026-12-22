package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// A slope is f' or f”, for a function f that is a polynomial: when f(x) is x², f'(x) is 2x.
type slope struct {
	f     *function
	times int // how many times the slope is taken
}

func (s *slope) arity() int { return 1 }

func (s *slope) name() string { return s.f.name + strings.Repeat("'", s.times) }

// slopeOf returns the slope of f, which is written with this many '.
func slopeOf(name string, f callable, times int) (*slope, error) {
	g, ok := f.(*function)
	if !ok {
		return nil, fmt.Errorf("pfm takes the slope of a function you define, and %s is not one", name)
	}
	if g.arity() != 1 {
		return nil, fmt.Errorf("a slope needs a function of one value, and %s takes %d", name, g.arity())
	}
	return &slope{g, times}, nil
}

// slope works out f'(x).
func (c *calc) slope(s *slope, x value) (value, error) {
	name := s.f.params[0]
	inner := *c
	inner.holes = new([]poly) // f(x), below, finds the ones that matter
	y, err := inner.call(&node{op: "call", fn: s.f, name: s.f.name}, []value{letter(name)})
	p, ok := polyOf(y)
	if err != nil || !ok {
		return nil, algebraError{fmt.Errorf("pfm takes the slope of polynomials, and %s(%s) is not one", s.f.name, name)}
	}
	for range s.times {
		p = p.slope(name)
	}
	if _, err := c.call(&node{op: "call", fn: s.f, name: s.f.name}, []value{x}); err != nil {
		return nil, err // there is no slope where there is no f(x)
	}
	return c.put(p, name, x)
}

// slope returns the slope of p along one of its letters: each cxᵏ becomes kcxᵏ⁻¹.
func (p poly) slope(name string) poly {
	var q poly
	for _, m := range p {
		k, rest := m.without(name)
		if k == 0 {
			continue
		}
		t := monomial{times(big.NewRat(int64(k), 1), m.c), rest}
		if k > 1 {
			t.vars = append(t.vars, varPower{name, k - 1})
			slices.SortFunc(t.vars, func(a, b varPower) int { return strings.Compare(a.name, b.name) })
		}
		q = append(q, t)
	}
	slices.SortFunc(q, monomial.order)
	return q
}

// without returns the power of a letter in m, and the other letters.
func (m monomial) without(name string) (int, []varPower) {
	k := 0
	rest := slices.DeleteFunc(slices.Clone(m.vars), func(v varPower) bool {
		if v.name == name {
			k = v.k
		}
		return v.name == name
	})
	return k, rest
}

// put works out p with x in place of one of its letters.
func (c *calc) put(p poly, name string, x value) (value, error) {
	total := value(new(big.Rat))
	for _, m := range p {
		k, rest := m.without(name)
		y, err := c.power(x, big.NewRat(int64(k), 1))
		if k == 0 {
			y, err = big.NewRat(1, 1), nil
		}
		if err != nil {
			return nil, err
		}
		if y, err = c.arith("×", poly{{m.c, rest}}.number(), y); err != nil {
			return nil, err
		}
		if total, err = c.arith("+", total, y); err != nil {
			return nil, err
		}
	}
	return total, nil
}

var errSlopeName = errors.New("f' is the slope of f; pfm works it out when you define f")
