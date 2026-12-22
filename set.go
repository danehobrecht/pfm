package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// A set is finite, in order from least to greatest, with nothing twice.
type set []value

// A list has an order of its own, and may repeat.
type list []value

// A numbers is one of the infinite sets with a name: ℕ, ℤ, ℚ, ℝ, or ℙ.
type numbers string

// maxSet is the most members a set can have.
const maxSet = 100_000

// newList makes a list. A list of one thing is that thing, since (5) is 5.
func newList(vs []value) (value, error) {
	switch len(vs) {
	case 0:
		return nil, errors.New("this list has nothing in it")
	case 1:
		return vs[0], nil
	}
	return list(vs), nil
}

func newSet(vs []value) (value, error) {
	var failed error
	cmp := func(a, b value) int {
		n, err := order(a, b)
		if err != nil {
			failed = err
		}
		return n
	}
	s := slices.Clone(vs)
	slices.SortStableFunc(s, cmp)
	s = slices.CompactFunc(s, func(a, b value) bool { return cmp(a, b) == 0 })
	if len(s) > maxSet {
		return nil, fmt.Errorf("a set can have at most %d members", maxSet)
	}
	return set(s), failed
}

// order says which of two values goes first in a set: numbers by size, then other
// kinds of value, each kind together. Shorter lists and smaller sets go first.
func order(a, b value) (int, error) {
	if isPoly(a) || isPoly(b) {
		return 0, needNumber(a, b)
	}
	if r, s := rank(a), rank(b); r != s {
		return r - s, nil
	}
	if isNumber(a) {
		return cmpReal(a, b)
	}
	xs, ys := parted(a), parted(b)
	if xs == nil && ys == nil {
		return strings.Compare(format(a), format(b)), nil
	}
	if len(xs) != len(ys) {
		return len(xs) - len(ys), nil
	}
	for i := range xs {
		if n, err := order(xs[i], ys[i]); n != 0 || err != nil {
			return n, err
		}
	}
	return 0, nil
}

func rank(v value) int {
	switch v.(type) {
	case bool:
		return 1
	case ratio:
		return 2
	case list:
		return 3
	case set:
		return 4
	case numbers:
		return 5
	}
	return 0
}

// parted returns the values that make up a set or a list, or nil.
func parted(v value) []value {
	switch v := v.(type) {
	case set:
		return v
	case list:
		return v
	}
	return nil
}

// bulk returns how many values v is made of, through every set and list in it.
func bulk(v value) int {
	n := 0
	for _, x := range parted(v) {
		n += 1 + bulk(x)
	}
	return n
}

// finite returns the members of v, which must be a finite set.
func finite(v value) ([]value, error) {
	switch v := v.(type) {
	case set:
		return v, nil
	case numbers:
		return nil, fmt.Errorf("%s is infinite; use a finite set, like {1, …, 50}", v)
	}
	return nil, fmt.Errorf("%s is not a set", format(v))
}

// each works out the body of n for each member of its set, and gives both to do, until do returns false.
func (c *calc) each(n *node, do func(x, v value) (bool, error)) error {
	from, err := c.eval(n.kids[0])
	if err != nil {
		return err
	}
	xs, err := finite(from)
	if err != nil {
		return err
	}
	inner := c.scope()
	for _, x := range xs {
		inner.local[n.name] = x
		v, err := inner.eval(n.kids[1])
		if err != nil {
			return err
		}
		if err := c.step(1 + bulk(v)); err != nil {
			return err
		}
		if more, err := do(x, v); err != nil || !more {
			return err
		}
	}
	return nil
}

// build works out {n ∈ A : 2 ∣ n}, a filter, or {n² : n ∈ A}, an image.
func (c *calc) build(n *node) (value, error) {
	if n.op == "filter" {
		xs, all, err := c.where(n)
		switch {
		case all:
			return c.eval(n.kids[0])
		case err != errInfinite:
			return xs, err
		}
	}
	var vs []value
	err := c.each(n, func(x, v value) (bool, error) {
		if n.op == "image" {
			vs = append(vs, v)
			return true, nil
		}
		b, ok := v.(bool)
		if !ok {
			return false, fmt.Errorf("what follows : must be true or false, not %s", format(v))
		}
		if b {
			vs = append(vs, x)
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return newSet(vs)
}

// span works out {1, …, 50} or {2, 4, …, 100}. The numbers before … set the step, or it is 1.
// If the last number comes before the first, the set is empty, as {1, …, n} is for n = 0.
func (c *calc) span(vs []value) (value, error) {
	var xs []*big.Rat
	for _, v := range vs {
		x, ok := v.(*big.Rat)
		if !ok {
			return nil, fmt.Errorf("… goes between whole numbers or fractions, not %s", format(v))
		}
		xs = append(xs, x)
	}
	first, last, by := xs[0], xs[len(xs)-1], big.NewRat(1, 1)
	for i := 1; i < len(xs)-1; i++ {
		d := new(big.Rat).Sub(xs[i], xs[i-1])
		if d.Sign() == 0 || i > 1 && d.Cmp(by) != 0 {
			return nil, errors.New("the numbers before … must go up or down by the same amount, like {2, 4, …, 100}")
		}
		by = d
	}
	n := new(big.Rat).Sub(last, first)
	n.Quo(n, by)
	switch {
	case n.Sign() < 0:
		return set{}, nil
	case !n.IsInt():
		return nil, fmt.Errorf("the numbers before … never reach %s", format(last))
	case n.Cmp(big.NewRat(maxSet, 1)) >= 0:
		return nil, fmt.Errorf("a set can have at most %d members", maxSet)
	}
	s := set{first}
	for x := first; len(s) <= int(n.Num().Int64()); s = append(s, x) {
		x = new(big.Rat).Add(x, by)
	}
	if by.Sign() < 0 {
		slices.Reverse(s)
	}
	return s, c.step(len(s))
}

// join works out A ∪ B or A ∩ B.
func (c *calc) join(op string, a, b value) (value, error) {
	if _, ok := a.(numbers); ok && op == "∩" {
		a, b = b, a // ℕ ∩ A is A ∩ ℕ
	}
	xs, err := finite(a)
	if err != nil {
		return nil, err
	}
	if err := c.step(bulk(a) + bulk(b)); err != nil {
		return nil, err
	}
	if op == "∪" {
		ys, err := finite(b)
		if err != nil {
			return nil, err
		}
		return newSet(slices.Concat(xs, ys))
	}
	both := set{}
	for _, x := range xs {
		in, err := member(x, b)
		if err != nil {
			return nil, err
		}
		if in {
			both = append(both, x)
		}
	}
	return both, nil
}

// subset reports whether every member of a is in b.
func subset(a, b value) (bool, error) {
	if x, ok := a.(numbers); ok {
		const nested = "ℙℕℤℚℝ" // each is inside the next
		y, ok := b.(numbers)
		if _, err := finite(b); !ok && err != nil {
			return false, err
		}
		return ok && strings.Index(nested, string(x)) <= strings.Index(nested, string(y)), nil
	}
	xs, err := finite(a)
	if err != nil {
		return false, err
	}
	for _, x := range xs {
		if in, err := member(x, b); err != nil || !in {
			return false, err
		}
	}
	_, isSet := b.(numbers)
	if _, err := finite(b); !isSet && err != nil {
		return false, err // ∅ ⊆ 5
	}
	return true, nil
}
