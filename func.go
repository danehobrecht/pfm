package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

// An env holds the variables and functions defined so far.
// A user's env has the library as its outer env.
type env struct {
	names map[string]value
	funcs map[string]*function
	outer *env
	ask   *asker // asks for givens, as in let n ∈ ℕ; nil when no one can answer
}

func newEnv(outer *env) *env {
	return &env{names: map[string]value{}, funcs: map[string]*function{}, outer: outer}
}

// set gives a letter a value, or none when v is nil. Functions forget their answers,
// since a function such as f(x) = ax² may use the letter.
func (e *env) set(name string, v value) {
	if e.names[name] = v; v == nil {
		delete(e.names, name)
	}
	delete(e.funcs, name)
	for _, f := range e.funcs {
		clear(f.memo)
		f.kept = 0
	}
}

// function returns the function with this name: the user's own,
// then one from a library, then one built in. It returns nil if there is none.
func (e *env) function(name string) callable {
	for ; e != nil; e = e.outer {
		if f, ok := e.funcs[name]; ok {
			return f
		}
	}
	if b, ok := builtins[name]; ok {
		return b
	}
	return nil
}

// A callable is a function written in pfm or a builtin written in Go.
type callable interface{ arity() int }

// A function is written in pfm: let f(x) = 2x + 1.
type function struct {
	name   string
	params []string
	body   *node
	env    *env             // where it was defined
	memo   map[string]value // the answers so far, since a function always gives the same one
	kept   int              // about how many bytes memo holds
	height int              // how deeply its body nests
}

// A builtin is a function math already names, written in Go.
type builtin struct {
	names []string // the main name, then its others
	n     int      // how many values it takes
	more  bool     // whether it takes more than that, as max does
	inv   *builtin // its inverse, as sin⁻¹ for sin
	do    func(c *calc, args []value) (value, error)
}

func (f *function) arity() int { return len(f.params) }

func (b *builtin) arity() int { return b.n }

// step counts n more steps on this line, and stops a line that takes too many.
func (c *calc) step(n int) error {
	if *c.steps += n; *c.steps > maxSteps {
		return errors.New("too many steps")
	}
	return nil
}

const (
	maxDepth = 500_000   // calls inside calls, each counted by its body's height and its values' size
	maxSteps = 1_000_000 // calls on one line
	maxMemo  = 64 << 20  // bytes of answers a function remembers
)

func (c *calc) call(n *node, args []value) (value, error) {
	f, ok := n.fn.(*function)
	if s, is := n.fn.(*slope); is {
		return c.slope(s, args[0])
	}
	if !ok {
		return c.callBuiltin(n, args)
	}
	var key strings.Builder
	depth, size := c.depth+f.height+1, 0
	for _, a := range args {
		fmt.Fprintf(&key, "%T %s,", a, exact(a))
		size += bulk(a)
		if isNumber(a) {
			depth += sizeOf(a) / 1024
		}
	}
	if v, ok := f.memo[key.String()]; ok {
		return v, nil
	}
	if err := c.step(1 + size); err != nil {
		return nil, err
	}
	if depth > maxDepth {
		return nil, errors.New("recursion too deep")
	}
	if depth/1000 > c.depth/1000 {
		runtime.Gosched() // a browser gives little room for calls inside calls, and this starts it afresh
	}
	local := map[string]value{}
	for i, p := range f.params {
		local[p] = args[i]
	}
	holes := len(*c.holes)
	v, err := (&calc{env: f.env, local: local, depth: depth, steps: c.steps, holes: c.holes}).eval(f.body)
	if err != nil {
		return nil, err
	}
	if len(*c.holes) == holes {
		f.remember(key.String(), v)
	}
	return v, nil
}

func (c *calc) callBuiltin(n *node, args []value) (value, error) {
	if p, ok := args[0].(poly); ok && n.name == "factor" {
		return c.factorPoly(p)
	}
	for _, a := range args {
		if !isNumber(a) {
			return nil, fmt.Errorf("%s takes numbers, not %s", n.name, format(a))
		}
	}
	return n.fn.(*builtin).do(c, args)
}

// remember keeps an answer, until f has kept too many.
func (f *function) remember(key string, v value) {
	if f.kept >= maxMemo {
		return
	}
	f.memo[key] = v
	f.kept += len(key) + 16 + 128*bulk(v)
	if isNumber(v) {
		f.kept += sizeOf(v) / 8
	}
}

// height returns how deeply n nests.
func height(n *node) int {
	h := 0
	for _, k := range n.kids {
		h = max(h, height(k))
	}
	return h + 1
}

// exact writes v exactly, even an approximation, to tell answers apart.
func exact(v value) string {
	if vs := parted(v); vs != nil {
		var b strings.Builder
		for _, x := range vs {
			b.WriteString(exact(x) + ",")
		}
		return fmt.Sprintf("%T(%s)", v, b.String())
	}
	if a, ok := v.(*approx); ok {
		return a.x.RatString() + " " + a.err.RatString()
	}
	return format(v)
}
