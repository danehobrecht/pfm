package main

import "strings"

// A fill is a kind of symbol made from a value: power and n-1 make ⁿ⁻¹.
type fill struct {
	names []string // the main name, then its others
	value string   // the value it takes by default
	write func(value string) (string, bool)
	like  string // how to write one, for errors
}

var fills = []fill{
	{[]string{"power", "superscript", "exponent"}, "n", power, "powers like :power2: or :power-1:"},
	{[]string{"sub", "subscript"}, "k=1", lowered, "limits like :subk=1:"},
	{[]string{"base"}, "2", base, "bases like :base2: or :base16:"},
}

// cut splits name into the longest of f's names that starts it and the value after.
func (f fill) cut(name string) (start, value string, ok bool) {
	for _, n := range f.names {
		if strings.HasPrefix(name, n) && len(n) > len(start) {
			start, value, ok = n, name[len(n):], true
		}
	}
	return start, value, ok
}

func power(n string) (string, bool) {
	if strings.Trim(n, "-0123456789") != "" {
		return superscript(n)
	}
	return script(n, sups, true)
}

func base(n string) (string, bool) { return script(n, subs, false) }

// script writes the number n with the given digits, such as superscripts.
func script(n string, digits []rune, signed bool) (string, bool) {
	var b strings.Builder
	if m, ok := strings.CutPrefix(n, "-"); ok && signed {
		b.WriteRune('⁻')
		n = m
	}
	if n == "" || len(n) > 1 && n[0] == '0' {
		return "", false
	}
	for _, c := range n {
		if c < '0' || c > '9' {
			return "", false
		}
		b.WriteRune(digits[c-'0'])
	}
	return b.String(), true
}

// superscript writes an exponent that is more than a number, such as n-1 or 1/3: ⁿ⁻¹, ¹ᐟ³.
func superscript(n string) (string, bool) {
	var b strings.Builder
	for _, c := range n {
		switch {
		case 'a' <= c && c <= 'z':
			b.WriteRune(supLetters[c-'a'])
		case '0' <= c && c <= '9':
			b.WriteRune(sups[c-'0'])
		case c == '+':
			b.WriteRune('⁺')
		case c == '-':
			b.WriteRune('⁻')
		case c == '/':
			b.WriteRune(raisedSlash)
		default:
			return "", false
		}
	}
	return b.String(), true
}

// lowered writes a limit, such as k=1, in subscript: ₖ₌₁.
func lowered(n string) (string, bool) {
	var b strings.Builder
	for _, c := range n {
		found := false
		for s, r := range lower {
			if r == c {
				b.WriteRune(s)
				found = true
				break
			}
		}
		if !found {
			return "", false
		}
	}
	return b.String(), n != ""
}

// raisedSlash, U+141F, is a letter of the Cree alphabet. Unicode has no raised slash, and this looks like one.
const raisedSlash = 'ᐟ'

var (
	sups = []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")
	subs = []rune("₀₁₂₃₄₅₆₇₈₉")
	// supLetters are the superscript letters a to z, for exponents like 2ⁿ.
	// The q, U+107A5, is new to Unicode, and few fonts have it.
	supLetters = []rune("\u1d43\u1d47\u1d9c\u1d48\u1d49\u1da0\u1d4d\u02b0\u2071\u02b2\u1d4f\u02e1\u1d50" +
		"\u207f\u1d52\u1d56\U000107a5\u02b3\u02e2\u1d57\u1d58\u1d5b\u02b7\u02e3\u02b8\u1dbb")
)

// lower maps each subscript to the character it lowers, for the limits of Σ and Π: ₖ₌₁ is k=1.
var lower = lowers()

func lowers() map[rune]rune {
	m := map[rune]rune{'₋': '-', '₊': '+', '₌': '=', '₍': '(', '₎': ')'}
	for i, r := range subs {
		m[r] = '0' + rune(i)
	}
	for _, p := range []string{"ₐa", "ₑe", "ₒo", "ₓx", "ₕh", "ₖk", "ₗl", "ₘm", "ₙn", "ₚp", "ₛs", "ₜt", "ᵢi", "ⱼj", "ᵣr", "ᵤu", "ᵥv"} {
		rs := []rune(p)
		m[rs[0]] = rs[1]
	}
	return m
}

// raise maps each superscript to the character it raises: ⁿ to n, ⁻ to -.
var raise = raises()

func raises() map[rune]rune {
	m := map[rune]rune{'⁻': '-', '⁺': '+', raisedSlash: '/', '⁽': '(', '⁾': ')'}
	for i, r := range sups {
		m[r] = '0' + rune(i)
	}
	for i, r := range supLetters {
		m[r] = 'a' + rune(i)
	}
	return m
}
