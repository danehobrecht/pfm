package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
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
	name string
	n    int      // how many values it takes
	inv  *builtin // its inverse, as sin⁻¹ for sin
	do   func(c *calc, args []value) (value, error)
}

func (f *function) arity() int { return len(f.params) }
func (b *builtin) arity() int  { return b.n }

const (
	maxDepth = 500_000   // calls inside calls, each counted by its body's height and its values' size
	maxSteps = 1_000_000 // calls on one line
	maxMemo  = 64 << 20  // bytes of answers a function remembers
)

func (c *calc) call(n *node, args []value) (value, error) {
	if b, ok := n.fn.(*builtin); ok {
		for _, a := range args {
			if !isNumber(a) {
				return nil, fmt.Errorf("%s takes numbers, not %s", n.name, format(a))
			}
		}
		return b.do(c, args)
	}
	f := n.fn.(*function)
	var key strings.Builder
	depth := c.depth + f.height + 1
	for _, a := range args {
		fmt.Fprintf(&key, "%T %s,", a, exact(a))
		if isNumber(a) {
			depth += sizeOf(a) / 1024
		}
	}
	if v, ok := f.memo[key.String()]; ok {
		return v, nil
	}
	if *c.steps++; *c.steps > maxSteps {
		return nil, errors.New("too many steps")
	}
	if depth > maxDepth {
		return nil, errors.New("recursion too deep")
	}
	local := map[string]value{}
	for i, p := range f.params {
		local[p] = args[i]
	}
	v, err := (&calc{env: f.env, local: local, depth: depth, steps: c.steps}).eval(f.body)
	if err != nil {
		return nil, err
	}
	if f.kept < maxMemo {
		f.memo[key.String()] = v
		f.kept += key.Len() + 16
		if isNumber(v) {
			f.kept += sizeOf(v) / 8
		}
	}
	return v, nil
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
	if a, ok := v.(*approx); ok {
		return a.x.RatString()
	}
	return format(v)
}

// The functions math already names.

var builtins = newBuiltins()

// logBase is log with a base written below it: log₂ 8. It takes the base, then the number.
var logBase = &builtin{name: "log", n: 2, do: func(c *calc, a []value) (value, error) {
	return logOf(a[0].(*big.Rat), a[1])
}}

func newBuiltins() map[string]*builtin {
	one := func(name string, f func(*calc, value) (value, error)) *builtin {
		return &builtin{name: name, n: 1, do: func(c *calc, a []value) (value, error) { return f(c, a[0]) }}
	}
	two := func(name string, f func(value, value) (value, error)) *builtin {
		return &builtin{name: name, n: 2, do: func(c *calc, a []value) (value, error) { return f(a[0], a[1]) }}
	}
	b := map[string]*builtin{
		"sin": one("sin", sinOf),
		"cos": one("cos", cosOf),
		"tan": one("tan", func(c *calc, v value) (value, error) { return quotient(c, "tan", v, sinOf, cosOf) }),
		"sec": one("sec", func(c *calc, v value) (value, error) { return quotient(c, "sec", v, unit, cosOf) }),
		"csc": one("csc", func(c *calc, v value) (value, error) { return quotient(c, "csc", v, unit, sinOf) }),
		"cot": one("cot", func(c *calc, v value) (value, error) { return quotient(c, "cot", v, cosOf, sinOf) }),
		"ln":  one("ln", lnOf),
		"log": one("log", func(c *calc, v value) (value, error) { return logOf(big.NewRat(10, 1), v) }),
		"gcd": two("gcd", gcdOf),
		"lcm": two("lcm", lcmOf),
		"max": two("max", func(a, b value) (value, error) { return pick(a, b, 1) }),
		"min": two("min", func(a, b value) (value, error) { return pick(a, b, -1) }),
		"C":   two("C", choose),
	}
	b["sin"].inv = one("sin⁻¹", asinOf)
	b["cos"].inv = one("cos⁻¹", acosOf)
	b["tan"].inv = one("tan⁻¹", atanOf)
	return b
}

// Trigonometry is exact at multiples of π/6 and π/4, as in sin 30° = 1/2.

// twelfths returns m when v is mπ/12, for 0 ≤ m < 24.
func twelfths(v value) (int, bool) {
	switch v := v.(type) {
	case *big.Rat:
		return 0, v.Sign() == 0
	case *trans:
		m := new(big.Rat).Mul(v.c, big.NewRat(12, 1))
		if v.pi != 1 || v.e != 0 || !m.IsInt() {
			return 0, false
		}
		return int(new(big.Int).Mod(m.Num(), big.NewInt(24)).Int64()), true
	}
	return 0, false
}

// sine returns sin(mπ/12) when it is a fraction or one radical.
func sine(m int) (value, bool) {
	m = (m%24 + 24) % 24
	var v value
	switch m % 12 {
	case 0:
		v = new(big.Rat)
	case 2, 10:
		v = big.NewRat(1, 2)
	case 3, 9:
		v = &surd{c: big.NewRat(1, 2), k: 2, r: big.NewInt(2)}
	case 4, 8:
		v = &surd{c: big.NewRat(1, 2), k: 2, r: big.NewInt(3)}
	case 6:
		v = big.NewRat(1, 1)
	default:
		return nil, false
	}
	if m >= 12 {
		v = times(big.NewRat(-1, 1), v)
	}
	return v, true
}

func sinOf(c *calc, v value) (value, error) {
	if m, ok := twelfths(v); ok {
		if s, ok := sine(m); ok {
			return s, nil
		}
	}
	return trig(v, sinF)
}

func cosOf(c *calc, v value) (value, error) {
	if m, ok := twelfths(v); ok {
		if s, ok := sine(m + 6); ok {
			return s, nil
		}
	}
	return trig(v, cosF)
}

// trig returns f(v) approximately, for an angle small enough to measure.
func trig(v value, f func(*big.Float) *big.Float) (value, error) {
	if lead(decimal(v)) > 15 {
		return nil, errTooLarge
	}
	return approxF(v, f)
}

func unit(c *calc, v value) (value, error) { return big.NewRat(1, 1), nil }

// quotient returns top(v) ÷ bottom(v), as tan is sin ÷ cos.
func quotient(c *calc, name string, v value, top, bottom func(*calc, value) (value, error)) (value, error) {
	b, err := bottom(c, v)
	if err != nil {
		return nil, err
	}
	if isZero(b) {
		return nil, fmt.Errorf("%s(%s) is undefined", name, format(v))
	}
	t, err := top(c, v)
	if err != nil {
		return nil, err
	}
	return c.arith("÷", t, b)
}

// exactlyEqual reports whether a and b are exactly equal. Approximations never are.
func exactlyEqual(a, b value) bool {
	if isApprox(a) || isApprox(b) || isTrans(a) || isTrans(b) {
		return false
	}
	n, err := cmpReal(a, b)
	return err == nil && n == 0
}

// twelfthsPi returns mπ/12.
func twelfthsPi(m int) value {
	v, _ := newTrans(big.NewRat(int64(m), 12), 1, 0)
	return v
}

// within checks that -1 ≤ v ≤ 1.
func within(name string, v value) error {
	a, _ := absolute(v)
	if n, err := cmpReal(a, big.NewRat(1, 1)); err != nil || n > 0 {
		return fmt.Errorf("%s takes a number from -1 to 1, not %s", name, format(v))
	}
	return nil
}

func asinOf(c *calc, v value) (value, error) {
	if err := within("sin⁻¹", v); err != nil {
		return nil, err
	}
	for m := -6; m <= 6; m++ {
		if s, ok := sine(m); ok && exactlyEqual(s, v) {
			return twelfthsPi(m), nil
		}
	}
	return approxF(v, asinF)
}

func acosOf(c *calc, v value) (value, error) {
	if err := within("cos⁻¹", v); err != nil {
		return nil, err
	}
	a, err := asinOf(c, v)
	if err != nil {
		return nil, err
	}
	return c.arith("-", twelfthsPi(6), a)
}

func atanOf(c *calc, v value) (value, error) {
	for m := -5; m <= 5; m++ {
		s, ok1 := sine(m)
		co, ok2 := sine(m + 6)
		if !ok1 || !ok2 {
			continue
		}
		if t, err := c.arith("÷", s, co); err == nil && exactlyEqual(t, v) {
			return twelfthsPi(m), nil
		}
	}
	return approxF(v, atanF)
}

// Logarithms are exact when the answer is a whole number or one over one: log 1000 = 3.

func positive(name string, v value) error {
	if n, err := cmpReal(v, new(big.Rat)); err != nil || n <= 0 {
		return fmt.Errorf("%s takes a number above 0, not %s", name, format(v))
	}
	return nil
}

func lnOf(c *calc, v value) (value, error) {
	if err := positive("ln", v); err != nil {
		return nil, err
	}
	if t, ok := v.(*trans); ok && t.pi == 0 && t.c.Cmp(big.NewRat(1, 1)) == 0 {
		return big.NewRat(int64(t.e), 1), nil // ln eᵇ is b
	}
	if x, ok := v.(*big.Rat); ok && x.Cmp(big.NewRat(1, 1)) == 0 {
		return new(big.Rat), nil
	}
	return approxF(v, lnF)
}

// logOf returns the log of v to base b, a whole number of 2 or more.
func logOf(b *big.Rat, v value) (value, error) {
	name := "log"
	if b.Cmp(big.NewRat(10, 1)) != 0 {
		name += subText(b.Num().String())
	}
	if err := positive(name, v); err != nil {
		return nil, err
	}
	if x, ok := v.(*big.Rat); ok {
		if k, ok := powerOf(b.Num(), x); ok {
			return k, nil
		}
		if k, ok := powerOf(x.Num(), b); ok && x.IsInt() && k.Sign() != 0 {
			return k.Inv(k), nil // log₄ 2 is 1/2
		}
	}
	l := lnF(flt(decimal(v)))
	return newApprox(ratOf(l.Quo(l, lnF(flt(b))))), nil
}

// powerOf returns k when x is bᵏ for a whole number k, with b ≥ 2.
// It estimates k from ln x ÷ ln b, then checks it exactly.
func powerOf(b *big.Int, x *big.Rat) (*big.Rat, bool) {
	if b.Cmp(big.NewInt(2)) < 0 {
		return nil, false
	}
	n, sign := x.Num(), int64(1)
	if n.Cmp(big.NewInt(1)) == 0 {
		n, sign = x.Denom(), -1
	} else if !x.IsInt() {
		return nil, false
	}
	l := lnF(new(big.Float).SetPrec(prec).SetInt(n))
	k, _ := l.Quo(l, lnF(new(big.Float).SetPrec(prec).SetInt(b))).Add(l, big.NewFloat(0.5)).Int64()
	if k < 0 || k*int64(b.BitLen()) > limit+64 || new(big.Int).Exp(b, big.NewInt(k), nil).Cmp(n) != 0 {
		return nil, false
	}
	return big.NewRat(sign*k, 1), true
}

// Whole numbers.

func ints(name string, vs ...value) ([]*big.Int, error) {
	var ns []*big.Int
	for _, v := range vs {
		x, ok := v.(*big.Rat)
		if !ok || !x.IsInt() {
			return nil, fmt.Errorf("%s takes whole numbers, not %s", name, format(v))
		}
		ns = append(ns, x.Num())
	}
	return ns, nil
}

func gcdOf(a, b value) (value, error) {
	n, err := ints("gcd", a, b)
	if err != nil {
		return nil, err
	}
	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(n[0]), new(big.Int).Abs(n[1]))
	return new(big.Rat).SetInt(g), nil
}

func lcmOf(a, b value) (value, error) {
	n, err := ints("lcm", a, b)
	if err != nil {
		return nil, err
	}
	if n[0].Sign() == 0 || n[1].Sign() == 0 {
		return new(big.Rat), nil
	}
	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(n[0]), new(big.Int).Abs(n[1]))
	l := new(big.Int).Mul(n[0], n[1])
	return new(big.Rat).SetInt(l.Abs(l).Quo(l, g)), nil
}

// pick returns the larger of a and b when want is 1, the smaller when it is -1.
func pick(a, b value, want int) (value, error) {
	n, err := cmpReal(a, b)
	if err != nil {
		return nil, err
	}
	if n == -want {
		return b, nil
	}
	return a, nil
}

// choose returns C(n, r), the ways to choose r things from n.
func choose(a, b value) (value, error) {
	k, err := ints("C", a, b)
	if err != nil {
		return nil, err
	}
	n, r := k[0], k[1]
	switch {
	case n.Sign() < 0:
		return nil, fmt.Errorf("C(n, r) needs n to be 0 or more, not %s", n)
	case r.Sign() < 0 || r.Cmp(n) > 0:
		return new(big.Rat), nil
	}
	if s := new(big.Int).Sub(n, r); s.Cmp(r) < 0 {
		r = s
	}
	if !n.IsInt64() || r.Int64() > limit || r.Int64()*int64(n.BitLen()) > limit {
		return nil, errTooLarge
	}
	return new(big.Rat).SetInt(new(big.Int).Binomial(n.Int64(), r.Int64())), nil
}

// Libraries of formulas, one file per field, written in pfm.
// Each file is read on its own, then joined, so no two may share a name.

//go:embed lib/*.pfm
var libFiles embed.FS

var library = loadLibrary()

func loadLibrary() *env {
	e := newEnv(nil)
	files, _ := fs.Glob(libFiles, "lib/*.pfm")
	for _, f := range files {
		src, _ := libFiles.ReadFile(f)
		var out bytes.Buffer
		one := newEnv(nil)
		if err := runIn(one, bytes.NewReader(src), &out); err != nil || out.Len() > 0 {
			panic(fmt.Sprintf("%s: %v %s", f, err, out.String()))
		}
		lets := strings.Count("\n"+string(src), "\nlet ")
		if len(one.names)+len(one.funcs) < lets {
			panic(f + ": a name is defined twice")
		}
		for name, fn := range one.funcs {
			if e.function(name) != nil {
				panic(f + ": " + name + " is defined in another library")
			}
			e.funcs[name] = fn
		}
		for name, v := range one.names {
			if _, ok := e.names[name]; ok {
				panic(f + ": " + name + " is defined in another library")
			}
			e.names[name] = v
		}
	}
	return e
}
