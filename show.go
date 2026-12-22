package main

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// format writes v exactly, as it is typed: 7/2, 2√3/3, 3 : 4, true.
// An approximation starts with ≈.
func format(v value) string {
	switch v := v.(type) {
	case *big.Rat:
		return v.RatString()
	case *surd:
		return v.String()
	case *trans:
		return v.String()
	case ratio:
		var s []string
		for _, n := range v {
			s = append(s, n.String())
		}
		return strings.Join(s, " : ")
	case *approx:
		if maybeZero(v) {
			return "≈ 0"
		}
		return "≈ " + v.known()
	case bool:
		return strconv.FormatBool(v)
	case set:
		return v.String()
	case list:
		return "(" + commas(v) + ")"
	}
	return fmt.Sprint(v)
}

// String writes s the way it is typed: 2√3/3, -∛2, 2 × ⁵√3.
func (s *surd) String() string {
	rad := map[int]string{2: "√", 3: "∛", 4: "∜"}[s.k]
	if rad == "" {
		rad = sup(s.k) + "√"
	}
	rad += s.r.String()
	n := s.c.Num()
	var b strings.Builder
	switch {
	case n.IsInt64() && n.Int64() == 1:
	case n.IsInt64() && n.Int64() == -1:
		b.WriteString("-")
	case s.k > 4:
		b.WriteString(n.String() + " × ")
	default:
		b.WriteString(n.String())
	}
	b.WriteString(rad)
	if !s.c.IsInt() {
		b.WriteString("/" + s.c.Denom().String())
	}
	return b.String()
}

// String writes t the way it is typed: π/6, 2π/3, -π, 3/(2π), π²e.
// π/6 rather than 1/6π, since 1/6π is read as 1/(6π).
func (t *trans) String() string {
	var top, bottom []string
	for _, f := range []struct {
		s string
		k int
	}{{"π", t.pi}, {"e", t.e}} {
		switch {
		case f.k == 1:
			top = append(top, f.s)
		case f.k > 1:
			top = append(top, f.s+sup(f.k))
		case f.k == -1:
			bottom = append(bottom, f.s)
		case f.k < -1:
			bottom = append(bottom, f.s+sup(-f.k))
		}
	}
	n, d := t.c.Num(), t.c.Denom()
	s := strings.Join(top, "")
	switch {
	case s == "" || !n.IsInt64() || max(n.Int64(), -n.Int64()) != 1:
		s = n.String() + s
	case n.Sign() < 0:
		s = "-" + s
	}
	if d.Cmp(big.NewInt(1)) != 0 {
		bottom = append([]string{d.String()}, bottom...)
	}
	switch len(bottom) {
	case 0:
		return s
	case 1:
		return s + "/" + bottom[0]
	}
	return s + "/(" + strings.Join(bottom, "") + ")"
}

// show writes v the way a book writes an answer: exactly, then as a decimal
// when that adds something. 3/2 = 1.5, 1/3 = 0.3̅, 2√2 ≈ 2.828427125.
// A number with no exact form shows only its decimal: ≈ 2.414213562.
func show(v value) string {
	switch v := v.(type) {
	case *big.Rat:
		if v.IsInt() {
			return format(v)
		}
		d, exact := decimalString(v, 10)
		if !exact {
			if r, ok := repeating(v); ok {
				d, exact = r, true
			}
		}
		if exact {
			return format(v) + " = " + d
		}
		return format(v) + " ≈ " + d
	case *surd, *trans:
		d, _ := decimalString(decimal(v), 10)
		return format(v) + " ≈ " + d
	}
	return format(v)
}

// repeating writes x as a repeating decimal, such as 0.16̅ for 1/6,
// if all of it, through one round of the repeat, fits in 10 significant figures.
func repeating(x *big.Rat) (string, bool) {
	if e := lead(x); e >= 10 || e < -5 {
		return "", false
	}
	// Divide by hand. When a remainder comes back, so do the digits since.
	whole, r := new(big.Int).QuoRem(new(big.Int).Abs(x.Num()), x.Denom(), new(big.Int))
	places, seen := "", map[string]int{}
	for {
		start, ok := seen[r.String()]
		if ok {
			s := whole.String() + "." + places[:start]
			for _, c := range places[start:] {
				s += string(c) + string(bar)
			}
			if x.Sign() < 0 {
				s = "-" + s
			}
			return s, true
		}
		if r.Sign() == 0 || len(strings.TrimLeft(whole.String()+places, "0")) == 10 {
			return "", false
		}
		seen[r.String()] = len(places)
		var d *big.Int
		d, r = new(big.Int).QuoRem(new(big.Int).Mul(r, big.NewInt(10)), x.Denom(), new(big.Int))
		places += d.String()
	}
}

// known writes a to as many significant figures as are sure, up to 10:
// those that are the same for the least and the most a can be.
func (a *approx) known() string {
	least, most := new(big.Rat).Sub(a.x, a.err), new(big.Rat).Add(a.x, a.err)
	for n := 10; n > 1; n-- {
		s, _ := decimalString(least, n)
		if t, _ := decimalString(most, n); s == t {
			return s
		}
	}
	s, _ := decimalString(a.x, 1)
	return s
}

// decimalString writes x to n significant figures, without trailing zeros,
// and reports whether that is exact. Very large and very small numbers
// use scientific notation: 1.2676506 × 10³⁰.
func decimalString(x *big.Rat, n int) (string, bool) {
	p := sigPlaces(x, n)
	m := rounded(x, p)
	s := fixed(m, p)
	if e := lead(new(big.Rat).Mul(new(big.Rat).SetInt(m), pow10(-p))); e >= 10 || e < -5 {
		s = fixed(m, p+e) + " × 10" + sup(e)
	}
	return s, equal(m, p, x)
}

// lead returns e with 10ᵉ ≤ |x| < 10ᵉ⁺¹, for x ≠ 0.
func lead(x *big.Rat) int {
	if x.Sign() == 0 {
		return 0
	}
	a := new(big.Rat).Abs(x)
	e := int(float64(a.Num().BitLen()-a.Denom().BitLen()) * 0.30103)
	for a.Cmp(pow10(e)) < 0 {
		e--
	}
	for a.Cmp(pow10(e+1)) >= 0 {
		e++
	}
	return e
}

// sigPlaces returns the decimal places that keep n significant figures of x.
func sigPlaces(x *big.Rat, n int) int {
	p := n - 1 - lead(x)
	if m := rounded(x, p); new(big.Int).Abs(m).Cmp(pow10(n).Num()) == 0 {
		p-- // rounding carried a digit, as 9.99 to 10.0
	}
	return p
}

// pow10 returns 10ᵖ, for any whole p.
func pow10(p int) *big.Rat {
	t := new(big.Rat).SetInt(ipow(big.NewInt(10), max(p, -p)))
	if p < 0 {
		t.Inv(t)
	}
	return t
}

// rounded returns m, the whole number nearest to x × 10ᵖ, rounding halves away from zero.
// So m/10ᵖ is x to p decimal places.
func rounded(x *big.Rat, p int) *big.Int {
	y := new(big.Rat).Mul(x, pow10(p))
	n := new(big.Int).Abs(y.Num())
	m, r := new(big.Int).QuoRem(n, y.Denom(), new(big.Int))
	if r.Lsh(r, 1).Cmp(y.Denom()) >= 0 {
		m.Add(m, big.NewInt(1))
	}
	if y.Sign() < 0 {
		m.Neg(m)
	}
	return m
}

// equal reports whether m/10ᵖ is x.
func equal(m *big.Int, p int, x *big.Rat) bool {
	return new(big.Rat).Mul(new(big.Rat).SetInt(m), pow10(-p)).Cmp(x) == 0
}

// fixed writes m/10ᵖ as a decimal, without trailing zeros.
func fixed(m *big.Int, p int) string {
	sign := ""
	if m.Sign() < 0 {
		sign = "-"
	}
	s := new(big.Int).Abs(m).String()
	if p <= 0 {
		return sign + s + strings.Repeat("0", -p)
	}
	if len(s) <= p {
		s = strings.Repeat("0", p-len(s)+1) + s
	}
	s = s[:len(s)-p] + "." + s[len(s)-p:]
	return sign + strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
}

// sup writes n in superscript digits: ⁻¹².
func sup(n int) string {
	s, _ := script(strconv.Itoa(n), sups, true)
	return s
}
