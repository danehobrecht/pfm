package main

import (
	"math/big"
	"strings"
)

// String writes s the way it is typed: 2√3/3, 1 + √2, (1 + √5)/2, √2 - 1.
func (s sum) String() string {
	if len(s) == 1 {
		return s[0].String()
	}
	if s[0].c.Sign() < 0 { // √2 - 1 rather than -1 + √2
		for i, t := range s {
			if t.c.Sign() > 0 {
				s = append(append(sum{t}, s[:i]...), s[i+1:]...)
				break
			}
		}
	}
	d := s.denominator()
	var b strings.Builder
	for i, t := range s {
		t.c = new(big.Rat).Mul(t.c, new(big.Rat).SetInt(d))
		if i > 0 && t.c.Sign() < 0 {
			b.WriteString(" - ")
			t.c.Neg(t.c)
		} else if i > 0 {
			b.WriteString(" + ")
		}
		b.WriteString(t.String())
	}
	if d.Cmp(one) == 0 {
		return b.String()
	}
	return "(" + b.String() + ")/" + d.String()
}

// denominator returns the denominator to write under all of s, as 2 in (1 + √5)/2.
// It is 1 when π or e is under a term, so 1/2 + 1/π stays as it is.
func (s sum) denominator() *big.Int {
	d := one
	for _, t := range s {
		if t.pi < 0 || t.e < 0 {
			return one
		}
		g := new(big.Int).GCD(nil, nil, d, t.c.Denom())
		d = new(big.Int).Mul(d, new(big.Int).Quo(t.c.Denom(), g))
	}
	return d
}

// String writes t the way it is typed: 2√3/3, 2 × ⁵√3, 2π/3, 3/(2π), 2π√2.
// π/6 rather than 1/6π, since 1/6π is read as 1/(6π).
func (t term) String() string {
	top := raisedTo("π", t.pi) + raisedTo("e", t.e)
	bottom := raisedTo("π", -t.pi) + raisedTo("e", -t.e)
	n, sign := new(big.Int).Abs(t.c.Num()).String(), ""
	if t.c.Sign() < 0 {
		sign = "-"
	}
	if n != "1" || top == "" && t.k == 1 {
		top = n + top
	}
	if t.k > 4 && top != "" || t.k > 1 && max(t.pi, t.e) > 1 {
		top += " × " // 2⁵√3 would be 2⁵ × √3, and e³√2 would be e × ∛2
	}
	top += t.root()
	switch d := t.c.Denom(); {
	case bottom == "" && t.c.IsInt():
		return sign + top
	case bottom == "":
		return sign + top + "/" + d.String()
	case !t.c.IsInt():
		return sign + top + "/(" + d.String() + bottom + ")"
	case t.pi < 0 && t.e < 0:
		return sign + top + "/(" + bottom + ")"
	}
	return sign + top + "/" + bottom
}

// raisedTo writes s to the power k, as π², or nothing when k is not above 0.
func raisedTo(s string, k int) string {
	switch {
	case k <= 0:
		return ""
	case k == 1:
		return s
	}
	return s + sup(k)
}

// root writes the root in t: √3, ∛2, ⁵√3, or nothing.
func (t term) root() string {
	switch t.k {
	case 1:
		return ""
	case 2:
		return "√" + t.r.String()
	case 3:
		return "∛" + t.r.String()
	case 4:
		return "∜" + t.r.String()
	}
	return sup(t.k) + "√" + t.r.String()
}
