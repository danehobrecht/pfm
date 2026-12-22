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
}

func newCalc(e *env) *calc { return &calc{env: e, steps: new(int)} }

func (c *calc) eval(n *node) (value, error) {
	switch n.op {
	case "num", "bool":
		return n.val, nil
	case "name":
		return c.lookup(n.name)
	case "Σ", "Π":
		return c.series(n)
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
	switch {
	case n.op == "call":
		return c.call(n, vs)
	case n.op == "ratio":
		return makeRatio(vs)
	case len(vs) == 1:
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
		ok, err := compare(op, a, b)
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
	case "∈", "∉":
		return member(n.op, a, n.name)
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
		return compare(op, a, b)
	}
	return c.arith(op, a, b)
}

// series adds or multiplies the body of Σ or Π, once for each whole number from its lower limit to its upper.
// With nothing to add, a sum is 0; with nothing to multiply, a product is 1.
func (c *calc) series(n *node) (value, error) {
	var lim [2]*big.Int
	for i := range lim {
		v, err := c.eval(n.kids[i])
		if err != nil {
			return nil, err
		}
		x, ok := v.(*big.Rat)
		if !ok || !x.IsInt() {
			return nil, fmt.Errorf("the limits of %s are whole numbers, not %s", n.op, format(v))
		}
		lim[i] = x.Num()
	}
	op, total := "+", value(new(big.Rat))
	if n.op == "Π" {
		op, total = "×", big.NewRat(1, 1)
	}
	local := map[string]value{}
	maps.Copy(local, c.local)
	inner := &calc{env: c.env, local: local, depth: c.depth, steps: c.steps}
	for k := new(big.Int).Set(lim[0]); k.Cmp(lim[1]) <= 0; k.Add(k, big.NewInt(1)) {
		if *c.steps++; *c.steps > maxSteps {
			return nil, errors.New("too many steps")
		}
		local[n.name] = new(big.Rat).SetInt(k)
		v, err := inner.eval(n.kids[2])
		if err != nil {
			return nil, err
		}
		if total, err = c.arith(op, total, v); err != nil {
			return nil, err
		}
	}
	return total, nil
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
