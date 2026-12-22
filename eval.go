package main

import (
	"errors"
	"fmt"
	"maps"
	"math/big"
)

// A calc evaluates one line, or the body of a function called on that line.
type calc struct {
	env   *env
	local map[string]value // the values of the function being called
	depth int              // how many calls deep
	steps *int             // calls so far on this line
	holes *[]poly          // what this line divides by that has letters in it, so it must not be 0
}

func newCalc(e *env) *calc { return &calc{env: e, steps: new(int), holes: new([]poly)} }

func (c *calc) eval(n *node) (value, error) {
	switch n.op {
	case "num", "bool":
		return n.val, nil
	case "letter":
		if v, ok := c.local[n.name]; ok {
			return v, nil
		}
		if v, ok := c.env.names[n.name]; ok {
			return v, nil // it has been given a value since
		}
		return letter(n.name), nil
	case "name":
		return c.lookup(n.name)
	case "Σ", "Π", "sequence":
		return c.series(n)
	case "¬", "∧", "∨", "⇒", "⇔":
		return c.logic(n)
	case "∀", "∃":
		return c.quantify(n)
	case "filter", "image":
		return c.build(n)
	case "cases":
		return c.cases(n)
	case "chain":
		return c.chain(n)
	}
	vs := make([]value, len(n.kids))
	for i, k := range n.kids {
		v, err := c.eval(k)
		if err != nil {
			return nil, err
		}
		vs[i] = v
	}
	switch n.op {
	case "call":
		return c.call(n, vs)
	case "ratio":
		return makeRatio(vs)
	case "…":
		return c.span(vs)
	case "set", "list":
		if err := c.step(bulk(list(vs))); err != nil || n.op == "list" {
			return list(vs), err
		}
		return newSet(vs)
	}
	if len(vs) == 1 {
		return c.one(n, vs[0])
	}
	return c.two(n.op, vs[0], vs[1])
}

// cases returns the value of the first case that is true.
func (c *calc) cases(n *node) (value, error) {
	for i := 0; i < len(n.kids); i += 2 {
		v, err := c.eval(n.kids[i+1])
		if err != nil {
			return nil, err
		}
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("if needs a condition that is true or false, not %s", format(v))
		}
		if b {
			return c.eval(n.kids[i])
		}
	}
	return nil, errors.New("no case applies")
}

// chain compares each value with the next, as in 0 ≤ x < 1, and stops at the first that is false.
func (c *calc) chain(n *node) (value, error) {
	a, err := c.eval(n.kids[0])
	if err != nil {
		return nil, err
	}
	for i, op := range n.ops {
		b, err := c.eval(n.kids[i+1])
		if err != nil {
			return nil, err
		}
		ok, err := c.compare(op, a, b)
		if err != nil || !ok.(bool) {
			return ok, err
		}
		a = b
	}
	return true, nil
}

// one works out an operation on a single value.
func (c *calc) one(n *node, a value) (value, error) {
	switch n.op {
	case "neg", "pos":
		return sign(n.op, a)
	case "!":
		return factorial(a)
	case "°":
		return c.arith("×", a, degree)
	case "abs":
		return absolute(a)
	case "floor", "ceil":
		return whole(n.op, a)
	case "root":
		return c.root(a, n.k)
	}
	if !isNumber(a) { // the operation left is %
		return nil, fmt.Errorf("cannot take a percent of %s", format(a))
	}
	return times(big.NewRat(1, 100), a), nil
}

// two works out an operation on two values.
func (c *calc) two(op string, a, b value) (value, error) {
	switch {
	case op == "^":
		return c.power(a, b)
	case op == "mod":
		return c.mod(a, b)
	case isRelop(op):
		return c.compare(op, a, b)
	case op == "∪" || op == "∩":
		return c.join(op, a, b)
	}
	return c.arith(op, a, b)
}

// series adds the body of Σ, or multiplies the body of Π, once for each whole number between its limits.
// With nothing to add, a sum is 0; with nothing to multiply, a product is 1. A sequence is a list instead.
func (c *calc) series(n *node) (value, error) {
	vs, total := list{}, value(new(big.Rat))
	if n.op == "Π" {
		total = big.NewRat(1, 1)
	}
	err := c.count(n, func(v value) (err error) {
		switch n.op {
		case "Σ":
			total, err = c.arith("+", total, v)
		case "Π":
			total, err = c.arith("×", total, v)
		default:
			vs = append(vs, v)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if n.op == "sequence" {
		return newList(vs)
	}
	return total, nil
}

// count works out the body of n for each whole number from its lower limit to its upper, and gives each value to do.
func (c *calc) count(n *node, do func(v value) error) error {
	lo, err := c.limit(n, 0)
	if err != nil {
		return err
	}
	hi, err := c.limit(n, 1)
	if err != nil {
		return err
	}
	inner := c.scope()
	for k := new(big.Int).Set(lo); k.Cmp(hi) <= 0; k.Add(k, big.NewInt(1)) {
		inner.local[n.name] = new(big.Rat).SetInt(k)
		v, err := inner.eval(n.kids[2])
		if err != nil {
			return err
		}
		if err := c.step(1 + bulk(v)); err != nil {
			return err
		}
		if err := do(v); err != nil {
			return err
		}
	}
	return nil
}

// limit works out the lower limit of n, for side 0, or the upper, for 1.
func (c *calc) limit(n *node, side int) (*big.Int, error) {
	v, err := c.eval(n.kids[side])
	if err != nil {
		return nil, err
	}
	x, ok := v.(*big.Rat)
	if !ok || !x.IsInt() {
		of := n.op
		if of == "sequence" {
			of = "a sequence"
		}
		return nil, fmt.Errorf("the limits of %s are whole numbers, not %s", of, format(v))
	}
	return x.Num(), nil
}

// scope returns a calc like c, in which a letter can be given a value.
func (c *calc) scope() *calc {
	local := map[string]value{}
	maps.Copy(local, c.local)
	return &calc{env: c.env, local: local, depth: c.depth, steps: c.steps, holes: c.holes}
}

// mod returns the remainder a - b⌊a/b⌋, so (-7) mod 3 is 2.
func (c *calc) mod(a, b value) (value, error) {
	q, err := c.arith("÷", a, b)
	if err != nil {
		return nil, err
	}
	f, err := whole("floor", q)
	if err != nil {
		return nil, err
	}
	t, err := c.arith("×", b, f)
	if err != nil {
		return nil, err
	}
	return c.arith("-", a, t)
}

// lookup returns the value of a variable.
func (c *calc) lookup(name string) (value, error) {
	if v, ok := c.local[name]; ok {
		return v, nil
	}
	if v, ok := c.env.names[name]; ok {
		return v, nil
	}
	if v, ok := constants[name]; ok {
		return v, nil
	}
	return nil, fmt.Errorf("%s is not defined (use let %s = ...)", name, name)
}
