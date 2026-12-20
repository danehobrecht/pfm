package main

import (
	"errors"
	"fmt"
	"maps"
	"math/big"
)

// A value is a number (a *big.Rat, a *surd, a *trans, or an *approx), a bool, or a ratio.
type value any

// A surd is c × ᵏ√r, a real number that is not rational:
// r > 1 has no factor that is a kth power, and k is as small as it can be.
type surd struct {
	c *big.Rat
	k int
	r *big.Int
}

// An approx is a decimal approximation, for a number pfm cannot write exactly,
// such as 1 + √2. It keeps 30 significant digits.
type approx struct{ x *big.Rat }

// A ratio such as 3 : 4, kept in lowest terms.
type ratio []*big.Int

// maxIndex is the deepest root pfm takes: ¹⁰⁰√x.
const maxIndex = 100

// limit caps the size of every number, in bits, so a huge one cannot hang the program.
const limit = 1_000_000

var (
	errTooLarge = errors.New("result too large")
	errHuge     = errors.New("this root is too large to simplify")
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
	case "chain":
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
	case "call":
		var args []value
		for _, k := range n.kids {
			v, err := c.eval(k)
			if err != nil {
				return nil, err
			}
			args = append(args, v)
		}
		return c.call(n, args)
	case "ratio":
		var vs []value
		for _, k := range n.kids {
			v, err := c.eval(k)
			if err != nil {
				return nil, err
			}
			vs = append(vs, v)
		}
		return makeRatio(vs)
	}
	a, err := c.eval(n.kids[0])
	if err != nil {
		return nil, err
	}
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
	case "%":
		if !isNumber(a) {
			return nil, fmt.Errorf("cannot take a percent of %s", format(a))
		}
		return times(big.NewRat(1, 100), a), nil
	case "root":
		return c.root(a, n.k)
	case "∈", "∉":
		return member(n.op, a, n.name)
	}
	b, err := c.eval(n.kids[1])
	if err != nil {
		return nil, err
	}
	switch {
	case n.op == "^":
		return c.power(a, b)
	case n.op == "mod":
		return c.mod(a, b)
	case isRelop(n.op):
		return compare(n.op, a, b)
	}
	return c.arith(n.op, a, b)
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

// mod returns the remainder a - b⌊a/b⌋, so -7 mod 3 is 2.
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

func isNumber(v value) bool {
	switch v.(type) {
	case *big.Rat, *surd, *trans, *approx:
		return true
	}
	return false
}

// newApprox rounds x to 30 significant digits, so approximations stay small.
func newApprox(x *big.Rat) *approx {
	if x.Sign() == 0 {
		return &approx{x}
	}
	p := sigPlaces(x, digits)
	return &approx{new(big.Rat).Mul(new(big.Rat).SetInt(rounded(x, p)), pow10(-p))}
}

// decimal returns the number v as a fraction, approximating a surd.
func decimal(v value) *big.Rat {
	switch v := v.(type) {
	case *surd:
		return new(big.Rat).Mul(v.c, approxRoot(new(big.Rat).SetInt(v.r), v.k))
	case *trans:
		return v.decimal()
	case *approx:
		return v.x
	}
	return v.(*big.Rat)
}

func isZero(v value) bool {
	x, ok := v.(*big.Rat)
	return ok && x.Sign() == 0
}

func isApprox(v value) bool {
	_, ok := v.(*approx)
	return ok
}

// parts returns the number v as c × ᵏ√r. A fraction is c × ¹√1.
func parts(v value) (*big.Rat, int, *big.Int) {
	if s, ok := v.(*surd); ok {
		return s.c, s.k, s.r
	}
	return v.(*big.Rat), 1, big.NewInt(1)
}

// times returns the fraction x times the number v.
func times(x *big.Rat, v value) value {
	if x.Sign() == 0 {
		return new(big.Rat)
	}
	switch v := v.(type) {
	case *surd:
		return &surd{c: new(big.Rat).Mul(x, v.c), k: v.k, r: v.r}
	case *trans:
		return &trans{c: new(big.Rat).Mul(x, v.c), pi: v.pi, e: v.e}
	case *approx:
		return newApprox(new(big.Rat).Mul(x, v.x))
	}
	return new(big.Rat).Mul(x, v.(*big.Rat))
}

func size(x *big.Rat) int { return max(x.Num().BitLen(), x.Denom().BitLen()) }

func sizeOf(v value) int {
	switch v := v.(type) {
	case *approx:
		return size(v.x)
	case *trans:
		return size(v.c)
	}
	co, _, r := parts(v)
	return max(size(co), r.BitLen())
}

var verbs = map[string]string{"+": "add", "-": "subtract", "×": "multiply", "÷": "divide"}

func (c *calc) arith(op string, a, b value) (value, error) {
	for _, v := range []value{a, b} {
		if !isNumber(v) {
			return nil, fmt.Errorf("cannot %s %s", verbs[op], format(v))
		}
	}
	switch {
	case op == "+" && isZero(a):
		return b, nil
	case (op == "+" || op == "-") && isZero(b):
		return a, nil
	case op == "-" && isZero(a):
		return times(big.NewRat(-1, 1), b), nil
	case isApprox(a) || isApprox(b):
		return approxArith(op, decimal(a), decimal(b))
	}
	var z value
	var err error
	switch {
	case isTrans(a) || isTrans(b):
		z, err = transArith(op, a, b)
	case op == "+" || op == "-":
		z, err = c.add(op, a, b)
	case op == "×":
		z, err = c.mul(a, b)
	case op == "÷":
		if b, err = c.inv(b); err == nil {
			z, err = c.arith("×", a, b) // the inverse may be approximate
		}
	}
	if err == nil && sizeOf(z) > limit {
		err = errTooLarge
	}
	return z, err
}

// approxArith does arithmetic on approximations.
func approxArith(op string, x, y *big.Rat) (value, error) {
	z := new(big.Rat)
	switch op {
	case "+":
		z.Add(x, y)
	case "-":
		z.Sub(x, y)
	case "×":
		z.Mul(x, y)
	case "÷":
		if y.Sign() == 0 {
			return nil, errors.New("cannot divide by zero")
		}
		z.Quo(x, y)
	}
	return newApprox(z), nil
}

// add adds or subtracts. Unlike surds, as in 1 + √2, have no exact sum, so they are approximated.
func (c *calc) add(op string, x, y value) (value, error) {
	c1, k1, r1 := parts(x)
	c2, k2, r2 := parts(y)
	if k1 == k2 && r1.Cmp(r2) == 0 {
		co := new(big.Rat)
		if op == "+" {
			co.Add(c1, c2)
		} else {
			co.Sub(c1, c2)
		}
		if k1 == 1 {
			return co, nil
		}
		return times(co, &surd{c: big.NewRat(1, 1), k: k1, r: r1}), nil
	}
	return approxArith(op, decimal(x), decimal(y))
}

func (c *calc) mul(x, y value) (value, error) {
	c1, k1, r1 := parts(x)
	c2, k2, r2 := parts(y)
	co := new(big.Rat).Mul(c1, c2)
	if k1 == 1 && k2 == 1 {
		return co, nil
	}
	k := k1 / gcd(k1, k2) * k2
	if k > maxIndex {
		return approxArith("×", decimal(x), decimal(y))
	}
	if r1.BitLen()*(k/k1)+r2.BitLen()*(k/k2) > limit {
		return nil, errTooLarge
	}
	q := new(big.Int).Mul(ipow(r1, k/k1), ipow(r2, k/k2))
	s, err := c.radical(new(big.Rat).SetInt(q), k)
	if err != nil {
		return nil, err
	}
	return times(co, s), nil
}

// inv returns 1/x, with any root moved out of the denominator.
func (c *calc) inv(x value) (value, error) {
	co, k, r := parts(x)
	if co.Sign() == 0 {
		return nil, errors.New("cannot divide by zero")
	}
	ic := new(big.Rat).Inv(co)
	if k == 1 {
		return ic, nil
	}
	s, err := c.radical(new(big.Rat).SetFrac(big.NewInt(1), r), k)
	if err != nil {
		return nil, err
	}
	return times(ic, s), nil
}

func sign(op string, v value) (value, error) {
	switch {
	case !isNumber(v) && op == "pos":
		return nil, fmt.Errorf("cannot put + before %s", format(v))
	case !isNumber(v):
		return nil, fmt.Errorf("cannot negate %s", format(v))
	case op == "pos":
		return v, nil
	}
	return times(big.NewRat(-1, 1), v), nil
}

func (c *calc) pow(v value, e *big.Int) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot raise %s to a power", format(v))
	}
	if isApprox(v) {
		x, err := powRat(decimal(v), e)
		if err != nil {
			return nil, err
		}
		return newApprox(x), nil
	}
	if t, ok := v.(*trans); ok {
		if !e.IsInt64() || max(e.Int64(), -e.Int64()) > maxIndex {
			return nil, errTooLarge
		}
		x, err := powRat(t.c, e)
		if err != nil {
			return nil, err
		}
		k := int(e.Int64())
		return newTrans(x, t.pi*k, t.e*k)
	}
	co, k, r := parts(v)
	x, err := powRat(co, e)
	if err != nil || k == 1 {
		return x, err
	}
	y, err := powRat(new(big.Rat).SetInt(r), e)
	if err != nil {
		return nil, err
	}
	s, err := c.radical(y, k)
	if err != nil {
		return nil, err
	}
	return times(x, s), nil
}

// power raises v to the power e. A fractional power of an exact number
// is a radical: 8 to the 2/3 is (∛8)², which is 4. Any other is approximate.
func (c *calc) power(v, e value) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot raise %s to a power", format(v))
	}
	if !isNumber(e) {
		return nil, fmt.Errorf("cannot use %s as an exponent", format(e))
	}
	q, ok := e.(*big.Rat)
	switch {
	case ok && q.IsInt():
		return c.pow(v, q.Num())
	case ok && !isApprox(v) && !isTrans(v) && q.Denom().Cmp(big.NewInt(maxIndex)) <= 0:
		w, err := c.pow(v, q.Num())
		if err != nil {
			return nil, err
		}
		return c.root(w, int(q.Denom().Int64()))
	}
	return approxPow(v, e)
}

func powRat(x *big.Rat, e *big.Int) (*big.Rat, error) {
	n := new(big.Int).Set(x.Num())
	d := new(big.Int).Set(x.Denom())
	if e.Sign() < 0 {
		if n.Sign() == 0 {
			return nil, errors.New("cannot divide by zero")
		}
		n, d = d, n
	}
	k := new(big.Int).Abs(e)
	if new(big.Int).Mul(k, big.NewInt(int64(size(x)))).Cmp(big.NewInt(limit)) > 0 {
		return nil, errTooLarge
	}
	n.Exp(n, k, nil)
	d.Exp(d, k, nil)
	return new(big.Rat).SetFrac(n, d), nil
}

func ipow(x *big.Int, k int) *big.Int {
	return new(big.Int).Exp(x, big.NewInt(int64(k)), nil)
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// root returns the kth root of v.
func (c *calc) root(v value, k int) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("cannot take the %s of %s", rootName(k), format(v))
	}
	if decimal(v).Sign() < 0 && k%2 == 0 {
		return nil, fmt.Errorf("%s has no real %s", format(v), rootName(k))
	}
	if isApprox(v) || isTrans(v) {
		x := decimal(v)
		y := approxRoot(new(big.Rat).Abs(x), k)
		if x.Sign() < 0 {
			y.Neg(y)
		}
		return newApprox(y), nil
	}
	co, k1, r := parts(v)
	if k1*k > maxIndex {
		return nil, errors.New("a root this deep is not supported")
	}
	q, err := powRat(new(big.Rat).Abs(co), big.NewInt(int64(k1)))
	if err != nil {
		return nil, err
	}
	q.Mul(q, new(big.Rat).SetInt(r))
	s, err := c.radical(q, k1*k)
	if err != nil {
		return nil, err
	}
	if co.Sign() < 0 {
		s = times(big.NewRat(-1, 1), s)
	}
	return s, nil
}

func rootName(k int) string {
	switch k {
	case 2:
		return "square root"
	case 3:
		return "cube root"
	}
	return fmt.Sprintf("%dth root", k)
}

// radical is the package function radical,
// but it approximates a root too large to simplify.
func (c *calc) radical(q *big.Rat, k int) (value, error) {
	v, err := radical(q, k)
	if err == errHuge {
		return newApprox(approxRoot(q, k)), nil
	}
	return v, err
}

// radical returns ᵏ√q, for q ≥ 0, exactly and in simplest form.
func radical(q *big.Rat, k int) (value, error) {
	if q.Sign() == 0 {
		return new(big.Rat), nil
	}
	// ᵏ√(n/d) is ᵏ√(n dᵏ⁻¹) / d, which keeps the root out of the denominator.
	d := q.Denom()
	m := new(big.Int).Mul(q.Num(), ipow(d, k-1))
	if m.BitLen() > limit {
		return nil, errTooLarge
	}
	out, in, err := split(m, k)
	if err != nil {
		return nil, err
	}
	co := new(big.Rat).SetFrac(out, d)
	if len(in) == 0 {
		return co, nil
	}
	// Use the smallest index: ⁴√4 is √2.
	g := k
	for _, f := range in {
		g = gcd(g, f.e)
	}
	r := big.NewInt(1)
	for _, f := range in {
		r.Mul(r, ipow(f.p, f.e/g))
	}
	return &surd{c: co, k: k / g, r: r}, nil
}

// A factor is pᵉ.
type factor struct {
	p *big.Int
	e int
}

// bound is how far split looks for small prime factors.
const bound = 10000

// split writes m > 0 as outᵏ × in, where in has no factor that is a kth power,
// and returns out and the factors of in, each with a different p.
func split(m *big.Int, k int) (*big.Int, []factor, error) {
	if t := iroot(m, k); ipow(t, k).Cmp(m) == 0 {
		return t, nil, nil
	}
	if m.BitLen() > 4096 {
		return nil, nil, errHuge
	}
	out := big.NewInt(1)
	var in []factor
	keep := func(p *big.Int, e int) {
		out.Mul(out, ipow(p, e/k))
		if e%k > 0 {
			in = append(in, factor{p, e % k})
		}
	}
	m = new(big.Int).Set(m)
	d, q, r := big.NewInt(2), new(big.Int), new(big.Int)
	for ; d.Int64() <= bound && new(big.Int).Mul(d, d).Cmp(m) <= 0; d.Add(d, big.NewInt(1)) {
		e := 0
		for q.QuoRem(m, d, r); r.Sign() == 0; q.QuoRem(m, d, r) {
			m.Set(q)
			e++
		}
		if e > 0 {
			keep(new(big.Int).Set(d), e)
		}
	}
	switch {
	case m.Cmp(big.NewInt(1)) == 0:
	case new(big.Int).Mul(d, d).Cmp(m) > 0:
		keep(m, 1) // m is prime
	default:
		// Every prime factor of m is over bound. Below boundᵏ⁺¹, m has at most k of them,
		// so it is a perfect jth power with j as large as can be, or has no repeated factor.
		if m.Cmp(ipow(big.NewInt(bound), k+1)) >= 0 {
			return nil, nil, errHuge
		}
		for j := k; j >= 1; j-- {
			if t := iroot(m, j); ipow(t, j).Cmp(m) == 0 {
				keep(t, j)
				break
			}
		}
	}
	return out, in, nil
}

// iroot returns the largest x with xᵏ ≤ m, for m ≥ 0.
func iroot(m *big.Int, k int) *big.Int {
	if m.Sign() == 0 {
		return new(big.Int)
	}
	x := new(big.Int).Lsh(big.NewInt(1), uint((m.BitLen()+k-1)/k)) // at least the root
	kk := big.NewInt(int64(k))
	for {
		// Newton's method: y = ((k-1)x + m/xᵏ⁻¹) / k
		y := new(big.Int).Quo(m, ipow(x, k-1))
		y.Add(y, new(big.Int).Mul(x, big.NewInt(int64(k-1))))
		y.Quo(y, kk)
		if y.Cmp(x) >= 0 {
			return x
		}
		x = y
	}
}

// digits is how many decimal digits approximations keep.
const digits = 30

// approxRoot returns ᵏ√q, for q ≥ 0, correct to about 30 significant digits.
func approxRoot(q *big.Rat, k int) *big.Rat {
	d := q.Denom()
	m := new(big.Int).Mul(q.Num(), ipow(d, k-1))
	ten := ipow(big.NewInt(10), digits)
	m.Mul(m, ipow(ten, k))
	return new(big.Rat).SetFrac(iroot(m, k), new(big.Int).Mul(d, ten))
}

func makeRatio(vs []value) (value, error) {
	l := big.NewInt(1)
	for _, v := range vs {
		x, ok := v.(*big.Rat)
		if !ok {
			return nil, fmt.Errorf("a ratio needs whole numbers or fractions, not %s", format(v))
		}
		l.Mul(l, new(big.Int).Quo(x.Denom(), new(big.Int).GCD(nil, nil, l, x.Denom())))
	}
	g, positive := new(big.Int), false
	var t ratio
	for _, v := range vs {
		x := v.(*big.Rat)
		n := new(big.Int).Mul(x.Num(), new(big.Int).Quo(l, x.Denom()))
		g.GCD(nil, nil, g, new(big.Int).Abs(n))
		positive = positive || n.Sign() > 0
		t = append(t, n)
	}
	if g.Sign() == 0 {
		return nil, errors.New("a ratio needs a term that is not zero")
	}
	if !positive {
		g.Neg(g)
	}
	for _, n := range t {
		n.Quo(n, g)
	}
	return t, nil
}

func member(op string, v value, set string) (value, error) {
	if !isNumber(v) {
		return nil, fmt.Errorf("%s is not a number", format(v))
	}
	t, ok := v.(*trans)
	if (isApprox(v) || ok && t.pi != 0 && t.e != 0) && set != "ℝ" {
		return nil, fmt.Errorf("cannot tell whether %s is in %s", format(v), set)
	}
	x, rational := v.(*big.Rat)
	in := false
	switch set {
	case "ℝ":
		in = true
	case "ℚ":
		in = rational
	case "ℤ":
		in = rational && x.IsInt()
	case "ℕ":
		in = rational && x.IsInt() && x.Sign() > 0
	case "ℙ":
		if rational && x.IsInt() && x.Num().BitLen() > 10000 {
			return nil, errTooLarge
		}
		// Exact below 2⁶⁴; above, no number is known to fool this test.
		in = rational && x.IsInt() && x.Num().ProbablyPrime(20)
	}
	return in == (op == "∈"), nil
}

func compare(op string, a, b value) (value, error) {
	var c int
	switch {
	case isNumber(a) && isNumber(b) && (isApprox(a) || isApprox(b)) && (op == "=" || op == "≠"):
		return nil, fmt.Errorf("cannot tell whether %s and %s are equal, since one is approximate", format(a), format(b))
	case isNumber(a) && isNumber(b):
		var err error
		if c, err = cmpReal(a, b); err != nil {
			return nil, err
		}
	case (op == "=" || op == "≠") && !isNumber(a) && fmt.Sprintf("%T", a) == fmt.Sprintf("%T", b):
		// Two bools, or two ratios in lowest terms.
		if format(a) != format(b) {
			c = 1
		}
	default:
		return nil, fmt.Errorf("cannot compare %s and %s", format(a), format(b))
	}
	switch op {
	case "=":
		return c == 0, nil
	case "≠":
		return c != 0, nil
	case "<":
		return c < 0, nil
	case ">":
		return c > 0, nil
	case "≤":
		return c <= 0, nil
	}
	return c >= 0, nil
}

// cmpReal compares two numbers, either of which may be a surd,
// by raising both to a power that clears their roots.
func cmpReal(x, y value) (int, error) {
	if isApprox(x) || isApprox(y) {
		return decimal(x).Cmp(decimal(y)), nil
	}
	if isTrans(x) || isTrans(y) {
		return cmpTrans(x, y)
	}
	c1, k1, r1 := parts(x)
	c2, k2, r2 := parts(y)
	if k1 == 1 && k2 == 1 {
		return c1.Cmp(c2), nil
	}
	if s1, s2 := c1.Sign(), c2.Sign(); s1 != s2 {
		return big.NewInt(int64(s1)).Cmp(big.NewInt(int64(s2))), nil
	}
	k := k1 / gcd(k1, k2) * k2
	a, err := cleared(c1, k1, r1, k)
	if err != nil {
		return 0, err
	}
	b, err := cleared(c2, k2, r2, k)
	if err != nil {
		return 0, err
	}
	s := a.Cmp(b)
	if c1.Sign() < 0 {
		s = -s
	}
	return s, nil
}

// cleared returns |c × ʲ√r| to the kth power, for j dividing k.
func cleared(co *big.Rat, j int, r *big.Int, k int) (*big.Rat, error) {
	a, err := powRat(new(big.Rat).Abs(co), big.NewInt(int64(k)))
	if err != nil {
		return nil, err
	}
	b, err := powRat(new(big.Rat).SetInt(r), big.NewInt(int64(k/j)))
	if err != nil {
		return nil, err
	}
	return a.Mul(a, b), nil
}
