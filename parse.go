package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// Parser, loosest to tightest:
//
//	cases   = logic [if logic {, logic if logic} [, logic otherwise]]
//	logic   = clause [(⇒ | ⇔) clause]
//	clause  = not {∧ not} | not {∨ not}
//	not     = ¬ not | (∀ | ∃) letter {, letter} ∈ union, logic | expr
//	expr    = ratio ≈ decimal | ratio {relop ratio}, where a relop is one of = ≠ < > ≤ ≥ ∈ ∉ ⊆ ⊈ ∣ ∤
//	ratio   = union {: union}
//	union   = sum {∪ sum} | sum {∩ sum}
//	sum     = [- | +] term {(+ | -) term}
//	term    = product {(× | ÷ | of) product}
//	product = power {power}, written side by side: 2x, 4ac, 2√3, 2(x + 1)
//	power   = primary [!] [°] [exponent] [%]
//	primary = number | letters | true | false | ( cases ) | |expr| | ⌊expr⌋ | ⌈expr⌉ | radical
//	        | ( logic, logic {, logic} ) | ( … )ₙ₌₁¹⁰ | { members } | ∅ | ℕ | ℤ | ℚ | ℝ | ℙ
//	radical = (√ | ∛ | ∜ | exponent √) power
//
// Cases may be a whole line, the right side of a let, or inside parentheses.
// A sign may only start a sum, so two symbols in a row, as in 5 - -3, are an error.
//
// A run of letters is a function if one has that name, as in sin x or gcd(12, 18).
// Otherwise each letter is a variable, so 4ac is 4 × a × c. A letter with no value is an error
// at first. Then algebra.go reads the line again, and there the letter can stand for itself.
// graph.go reads a graph: y = cases [, sum ≤ x ≤ sum].

// A node is one piece of a parsed line. Op is "num", "bool", "name", "call",
// "letter", "cases", "chain", "mod", "Σ", "Π", "sequence", "set", "…", "filter", "image", "list", "¬", "∀", "∃", "neg", "pos", "^", "%", "!", "°", "abs", "floor", "ceil",
// "root", "ratio", "≈", or a two-sided operator such as "+" or "≤".
type node struct {
	op     string
	val    value    // for num and bool
	name   string   // for name and call, and the letter for Σ, ∀, and others that have one
	place  *big.Rat // for num: what 1 in its last digit is worth, as 0.01 for 3.14, or nil if it is not a decimal
	bare   string   // for call: the value after it, when it has no parentheses, as in sin x
	closed bool     // written in parentheses
	k      int      // for root: 2 for √, 3 for ∛
	ops    []string // for chain: the comparisons between the kids
	fn     callable // for call
	kids   []*node
}

type parser struct {
	toks   []token
	pos    int
	env    *env
	params []string  // the values of the function being defined
	self   *function // the function being defined, so it can call itself
	abs    int       // how many |...| the parser is inside
	open   bool      // whether a letter with no value can stand for itself, as in algebra
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) next() token {
	t := p.toks[p.pos]
	p.pos++
	return t
}

func (p *parser) isOp(s string) bool {
	t := p.peek()
	return t.kind == tOp && t.text == s
}

func (p *parser) isWord(s string) bool {
	t := p.peek()
	return t.kind == tWord && t.text == s
}

func (p *parser) isRelop() bool {
	t := p.peek()
	return t.kind == tOp && isRelop(t.text)
}

func isRelop(op string) bool {
	return op != "" && strings.Contains("=≠<>≤≥∈∉⊆⊈∣∤", op)
}

func isSet(s string) bool { return s != "" && strings.Contains(sets, s) }

// isRadical reports whether a radical starts here: √, ∛, ∜, or an index then √.
func (p *parser) isRadical() bool {
	t := p.peek()
	if t.kind == tSup {
		u := p.toks[p.pos+1]
		return u.kind == tOp && u.text == "√"
	}
	return t.kind == tOp && t.text != "" && strings.Contains("√∛∜", t.text)
}

// isVar reports whether name is a variable here: a value of the function
// being defined, a name already defined, or a constant like π.
func (p *parser) isVar(name string) bool {
	if slices.Contains(p.params, name) {
		return true
	}
	if p.self != nil && p.self.name == name {
		return false // let x(n) = x(n - 1) + 1 means itself, even after let x = 0
	}
	_, ok := p.env.names[name]
	return ok || constants[name] != nil
}

// function returns the function with this name, or nil.
func (p *parser) function(name string) callable {
	if p.self != nil && p.self.name == name {
		return p.self
	}
	return p.env.function(name)
}

// startsValue reports whether a value starts here, to multiply side by side.
// A number does not: 2 3 is an error.
func (p *parser) startsValue() bool {
	t := p.peek()
	switch {
	case t.kind == tName || p.isRadical():
		return true
	case t.kind != tOp:
		return false
	}
	return t.text == "(" || t.text == "⌊" || t.text == "⌈" || t.text == "Σ" || t.text == "Π" || t.text == "|" && p.abs == 0
}

// startsCall reports whether a call to a function starts here.
func (p *parser) startsCall() bool {
	t := p.peek()
	return t.kind == tName && !p.isVar(t.text) && p.function(t.text) != nil
}

// end checks that nothing is left over after a whole expression.
func (p *parser) end() error {
	t := p.peek()
	if t.kind == tEnd {
		return nil
	}
	prev := p.toks[p.pos-1]
	switch {
	case t.kind == tWord && (t.text == "if" || t.text == "otherwise"):
		return errors.New("put cases in their own parentheses, like (1 if x > 0, 0 otherwise)")
	case t.kind == tWord && t.text != "true" && t.text != "false":
		return word(t)
	case t.kind == tOp && t.text == ")":
		return errors.New(") has no matching (")
	case t.kind == tOp && t.text == "|":
		return errBar
	case t.kind == tOp && t.text == "⌋":
		return errors.New("⌋ has no matching ⌊")
	case t.kind == tOp && t.text == "⌉":
		return errors.New("⌉ has no matching ⌈")
	case t.kind == tOp && t.text == "}":
		return errors.New("} has no matching {")
	case t.kind == tOp && t.text == ",":
		return errors.New("put commas only between cases, or between values inside ( ) or { }")
	case t.kind == tSup && prev.kind == tSup:
		return errors.New("write one exponent, like 2²³, or use parentheses, like (2²)³")
	case t.kind == tOp && t.text == "≈":
		return errApprox
	}
	return fmt.Errorf("put a symbol like + or × between %s and %s", prev.text, t.text)
}

// wantValue explains why t, just read, cannot start a value.
func (p *parser) wantValue(t token) error {
	var prev token
	if p.pos >= 2 {
		prev = p.toks[p.pos-2]
	}
	switch {
	case t.kind == tWord:
		return word(t)
	case t.kind != tOp:
	case t.text == "≈":
		return errApprox
	case strings.Contains("¬∀∃", t.text):
		return fmt.Errorf("put what starts with %s in its own parentheses", t.text)
	case t.text == "…":
		return errors.New("… goes in a set, after its first number, like {1, …, 50}")
	case t.text == "-" || t.text == "+":
		if u := p.peek(); u.kind == tNum {
			return fmt.Errorf("put %s%s in parentheses: (%s%s)", t.text, u.text, t.text, u.text)
		}
		return errors.New("put the negative in parentheses, like 5 - (-3)")
	case prev.text == "(" && t.text == ")":
		return errors.New("() has nothing inside")
	}
	if p.pos >= 2 && (prev.kind == tOp || prev.kind == tWord) {
		return fmt.Errorf("%s needs something after it", prev.text)
	}
	if t.text == ")" {
		return errors.New(") has no matching (")
	}
	return fmt.Errorf("%s needs something before it", t.text)
}

var errApprox = errors.New("≈ goes before a decimal, and compares to the digits you write, like π ≈ 3.14")

func word(t token) error {
	switch t.text {
	case "let":
		return errors.New("let must start the line")
	case "of":
		return errors.New("of needs a number before it, like 3/4 of 20")
	case "mod":
		return errors.New("mod needs a number before it, like 17 mod 5")
	case "if":
		return errors.New("if needs a value before it, like x if x ≥ 0")
	case "otherwise":
		return errors.New("otherwise needs a value before it, like 0 otherwise")
	}
	return fmt.Errorf("%s is not supported yet", t.text)
}
