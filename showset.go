package main

import (
	"math/big"
	"strings"
)

// String writes s the way it is typed: {1, 2, 3}, or {2, 4, 6, …, 100} for a long one with even steps.
func (s set) String() string {
	switch {
	case len(s) == 0:
		return "∅"
	case len(s) > 10 && s.even():
		return "{" + commas(s[:3]) + ", …, " + format(s[len(s)-1]) + "}"
	}
	return "{" + commas(s) + "}"
}

// even reports whether the members of s go up by the same amount each time.
func (s set) even() bool {
	var by *big.Rat
	for i, v := range s {
		x, ok := v.(*big.Rat)
		if !ok {
			return false
		}
		if i == 0 {
			continue
		}
		d := new(big.Rat).Sub(x, s[i-1].(*big.Rat))
		if by != nil && d.Cmp(by) != 0 {
			return false
		}
		by = d
	}
	return true
}

func commas(vs []value) string {
	var s []string
	for _, v := range vs {
		s = append(s, format(v))
	}
	return strings.Join(s, ", ")
}
