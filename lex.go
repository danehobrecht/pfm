package main

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"unicode"
)

type kind int

const (
	tEnd  kind = iota
	tNum       // a number, in num
	tName      // a run of letters, such as x, ac, or sin, with any digits below it, as in x₁
	tWord      // a reserved word
	tSup       // an exponent in superscript
	tOp        // an operator, bracket, comma, or set
)

type token struct {
	kind  kind
	text  string
	num   *big.Rat
	place *big.Rat // for tNum, what 1 in its last digit is worth, as 0.01 for 3.14; nil for a fraction or a repeating decimal
	up    string   // for tSup, the exponent written plainly: ⁿ⁻¹ is n-1
	exp   *big.Int // for tSup, the exponent when it is a whole number
	sub   string   // for log, the base written below it, as in log₂; for Σ, Π, and ), a limit such as n=1
	held  bool     // for tNum, written right after a letter, as in f1
	prime int      // for tName, how many ' come after it: 1 in f'(x)
	slash bool     // for ÷, written as /, which can stand for a fraction bar
}

var reserved = map[string]bool{
	"let": true, "true": true, "false": true, "if": true, "otherwise": true,
	"of": true, "mod": true,
}

// same maps each other spelling of an operator to the one symbol used inside pfm.
var same = map[rune]string{'*': "×", '/': "÷", '−': "-", '~': "¬", '∼': "¬"}

const (
	ops  = "+-×÷=≠<>≤≥()%:≈√∛∜∈∉|⌊⌋⌈⌉!°,¬∧∨⇒⇔∀∃∣∤{}…∅∪∩⊆⊈" + sets
	sets = "ℕℤℚℝℙ"
)

// habits are keyboard spellings that are not math. Each points to the symbol to use.
var habits = []struct{ s, msg string }{
	{"<=>", "<=> is not a symbol; use ⇔ or :ifandonlyif:"},
	{"=>", "=> is not a symbol; use ⇒ or :implies:"},
	{"<=", "<= is not a symbol; use ≤ or :lessequal:"},
	{">=", ">= is not a symbol; use ≥ or :greaterequal:"},
	{"!=", "!= is not a symbol; use ≠ or :notequal:"},
	{"==", "== is not a symbol; use ="},
	{"**", "** is not a symbol; use a superscript like ² or :power2:"},
	{"^", "^ is not a symbol; use a superscript like ² or :power2:"},
}

func lex(line string) ([]token, error) {
	rs := []rune(line)
	var toks []token
	var last token
	for i := 0; i < len(rs); {
		t, j, err := scan(rs, i, last)
		if err != nil {
			return nil, err
		}
		if t.kind != tEnd {
			toks = append(toks, t)
			last = t
		}
		i = j
	}
	return append(toks, token{kind: tEnd}), nil
}

// scan reads the token that starts rs[i:], which comes after last, and returns
// it with the index just past it. A blank gives a token of kind tEnd.
func scan(rs []rune, i int, last token) (token, int, error) {
	if t, j, err := based(rs, i); err != nil || j > i {
		return t, j, err
	}
	switch r := rs[i]; {
	case isBlank(r):
		return token{}, i + 1, nil
	case isDigit(r) || r == '.' && i+1 < len(rs) && isDigit(rs[i+1]):
		t, j, err := number(rs, i)
		if err != nil {
			return t, j, err
		}
		t.held = i > 0 && isName(rs[i-1])
		return mixed(rs, j, t)
	case fractions[r] != "":
		return token{kind: tNum, text: string(r), num: fraction(r)}, i + 1, nil
	case isName(r):
		t, j := letters(rs, i)
		return t, j, nil
	case raise[r] != 0:
		return raised(rs, i)
	case r == 'Σ' || r == 'Π' || r == ')':
		j := past(rs, i+1, isLower)
		return token{kind: tOp, text: string(r), sub: plain(rs[i+1:j], lower)}, j, nil
	case r == '!' && i > 0 && !isBlank(rs[i-1]) && endsValue(last):
		return token{kind: tOp, text: "!"}, i + 1, nil // factorial, as in 5! = 120
	}
	return operator(rs, i)
}

// letters reads a name or a reserved word, with any digits written below it, as in x₁ or log₂.
func letters(rs []rune, i int) (token, int) {
	j := past(rs, i, isName)
	k := past(rs, j, isSub)
	if string(rs[i:j]) == "log" {
		return token{kind: tName, text: "log", sub: plain(rs[j:k], lower)}, k
	}
	t := token{kind: tName, text: string(rs[i:k])}
	if reserved[t.text] {
		t.kind = tWord
	}
	end := past(rs, k, isPrime)
	t.prime = end - k
	return t, end
}

// singles divides a run of letters into names of one letter each: acx₁ is a, c, and x₁.
func singles(run string) []string {
	var names []string
	for rs := []rune(run); len(rs) > 0; {
		n := past(rs, 1, isSub)
		names = append(names, string(rs[:n]))
		rs = rs[n:]
	}
	return names
}

// raised reads an exponent in superscript.
func raised(rs []rune, i int) (token, int, error) {
	j := past(rs, i, isRaised)
	t := token{kind: tSup, text: string(rs[i:j]), up: plain(rs[i:j], raise)}
	if t.up == "-" {
		return t, j, errors.New("⁻ must be followed by superscript digits, like ⁻¹")
	}
	if e, ok := new(big.Int).SetString(t.up, 10); ok {
		t.exp = e
	}
	return t, j, nil
}

// operator reads one operator, or explains a character that is not one.
func operator(rs []rune, i int) (token, int, error) {
	r := rs[i]
	op, ok := same[r]
	if !ok {
		op = string(r)
	}
	switch {
	case isLower(r) && !isSub(r):
		return token{}, i, fmt.Errorf("%c belongs in the limits of Σ, Π, or a sequence, like Σₖ₌₁ⁿ k", r)
	case r == bar:
		return token{}, i, errors.New("a repeat bar goes over the last digits after the point, like 0.16̅")
	case r == ',' && i > 0 && isDigit(rs[i-1]) && past(rs[i+1:], 0, isDigit) == 3:
		return token{}, i, errors.New("write numbers without commas, like 1000; between values, put a space after the comma")
	case strings.HasPrefix(string(rs[i:]), "..."):
		return token{kind: tOp, text: "…"}, i + 3, nil
	case r == '?':
		return token{}, i, errors.New("? works alone at the pfm> prompt, for help")
	}
	for _, h := range habits {
		if strings.HasPrefix(string(rs[i:]), h.s) {
			return token{}, i, errors.New(h.msg)
		}
	}
	if !ok && !strings.ContainsRune(ops, r) {
		return token{}, i, fmt.Errorf("%c is not a symbol pfm knows", r)
	}
	return token{kind: tOp, text: op, slash: r == '/'}, i + 1, nil
}

// endsValue reports whether t can end a value, so a ! after it is a factorial.
func endsValue(t token) bool {
	switch t.kind {
	case tNum, tName, tSup:
		return true
	case tOp:
		return strings.Contains(")|⌋⌉!°%", t.text)
	}
	return false
}

// plain writes small characters, such as ⁿ⁻¹, at full size: n-1.
func plain(rs []rune, full map[rune]rune) string {
	var b strings.Builder
	for _, r := range rs {
		b.WriteRune(full[r])
	}
	return b.String()
}

// past returns the index just past the run of characters from rs[i:] that ok accepts.
func past(rs []rune, i int, ok func(rune) bool) int {
	for i < len(rs) && ok(rs[i]) {
		i++
	}
	return i
}

func isRaised(r rune) bool { return raise[r] != 0 }

func isLower(r rune) bool { return lower[r] != 0 }

func isPrime(r rune) bool { return r == '\'' || r == '′' || r == '’' }

func isSub(r rune) bool { return digit(r, subs) >= 0 }

// isName reports whether r can be part of a name: a letter that is not a set like ℕ.
func isName(r rune) bool { return isLetter(r) && !strings.ContainsRune(sets+"ΣΠ", r) }

// isLetter leaves out modifier letters such as ⁿ, and ᐟ, which are parts of exponents.
func isLetter(r rune) bool {
	return unicode.IsLetter(r) && !unicode.Is(unicode.Lm, r) && r != raisedSlash
}

// isBlank reports whether r is a space or an invisible character,
// such as the non-breaking spaces in text copied from a PDF.
func isBlank(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }
