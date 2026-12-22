package main

import (
	"math/big"
	"strings"
)

// String writes p as a book does: x² - 5x + 6, x²/2, πr², (1 + √2)x.
func (p poly) String() string {
	var b strings.Builder
	for i, m := range p {
		s, minus := strings.CutPrefix(m.String(), "-")
		switch {
		case minus && i > 0:
			b.WriteString(" - ")
		case minus:
			b.WriteString("-")
		case i > 0:
			b.WriteString(" + ")
		}
		b.WriteString(s)
	}
	return b.String()
}

func (m monomial) String() string {
	vars := ""
	for _, v := range m.vars {
		vars += raisedTo(v.name, v.k)
	}
	if vars == "" {
		if s, ok := m.c.(sum); ok && len(s) > 1 {
			return "(" + s.String() + ")"
		}
		return format(m.c)
	}
	if c, ok := m.c.(*big.Rat); ok {
		return fractionOf(c, vars)
	}
	c := m.c.(sum)
	if t := c[0]; len(c) == 1 && t.c.IsInt() && t.pi >= 0 && t.e >= 0 {
		if t.k > 1 {
			return t.String() + " " + vars // √2 x, which no one can take for √(2x)
		}
		return t.String() + vars
	}
	s := format(c)
	if strings.HasPrefix(s, "-") && len(c) == 1 {
		return "-(" + s[1:] + ")" + vars
	}
	return "(" + s + ")" + vars
}

// fractionOf writes c × vars: x²/2, -x, 3x/4.
func fractionOf(c *big.Rat, vars string) string {
	s := c.Num().String()
	if s == "1" || s == "-1" {
		s = strings.TrimSuffix(s, "1")
	}
	s += vars
	if !c.IsInt() {
		s += "/" + c.Denom().String()
	}
	return s
}
