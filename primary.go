package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
)

func (p *parser) primary() (*node, error) {
	if p.isRadical() {
		return p.radical()
	}
	t := p.next()
	switch {
	case t.kind == tNum:
		if size(t.num) > limit {
			return nil, errTooLarge
		}
		return &node{op: "num", val: t.num, place: t.place}, nil
	case t.kind == tName:
		return p.letters(t)
	case t.kind == tWord && (t.text == "true" || t.text == "false"):
		return &node{op: "bool", val: t.text == "true"}, nil
	case t.kind != tOp:
		return nil, p.wantValue(t)
	case isSet(t.text):
		return &node{op: "num", val: numbers(t.text)}, nil
	}
	switch t.text {
	case "(":
		n, err := p.parens()
		if err == nil {
			n.closed = true
		}
		return n, err
	case "{":
		return p.inside(p.members, "{", "}", 0)
	case "∅":
		return &node{op: "set"}, nil
	case "|":
		n, err := p.inside(p.expr, "|", "|", p.abs+1)
		return &node{op: "abs", kids: []*node{n}}, err
	case "⌊":
		n, err := p.inside(p.expr, "⌊", "⌋", 0)
		return &node{op: "floor", kids: []*node{n}}, err
	case "⌈":
		n, err := p.inside(p.expr, "⌈", "⌉", 0)
		return &node{op: "ceil", kids: []*node{n}}, err
	case "Σ", "Π":
		return p.series(t)
	}
	return nil, p.wantValue(t)
}

// series reads a sum or product, just after its Σ or Π, as in Σₖ₌₁ⁿ k².
// It takes what follows up to the next + or -: Σₖ₌₀ⁿ 1/k! sums 1/k!, and Σₖ₌₁ⁿ k² + 1 is (Σₖ₌₁ⁿ k²) + 1.
func (p *parser) series(t token) (*node, error) {
	bad := fmt.Errorf("%s needs limits, like %sₖ₌₁ⁿ k", t.text, t.text)
	k, lo, err := p.start(t.sub, bad)
	if err != nil {
		return nil, err
	}
	hi, err := p.stop(bad)
	if err != nil {
		return nil, err
	}
	body, err := p.with([]string{k}, p.term)
	return &node{op: t.text, name: k, kids: []*node{lo, hi, body}}, err
}

// inside reads what is between brackets, such as ( and ), after the opening one.
func (p *parser) inside(read func() (*node, error), open, close string, abs int) (*node, error) {
	outer := p.abs
	p.abs = abs
	n, err := read()
	p.abs = outer
	switch {
	case err != nil:
		return nil, err
	case p.isOp(close):
		p.next()
		return n, nil
	case p.peek().kind == tEnd && open == "|":
		return nil, errBar
	case p.peek().kind == tEnd:
		return nil, fmt.Errorf("%s has no matching %s", open, close)
	}
	return nil, p.end()
}

// letters reads a run of letters: a variable, a call, or variables side by side.
func (p *parser) letters(t token) (*node, error) {
	if t.prime > 0 {
		return p.slope(t)
	}
	if v, ok := p.env.names[t.text]; ok && p.isVar(t.text) && !slices.Contains(p.params, t.text) {
		return &node{op: "num", val: v}, nil // a definition keeps the value the name had when it was written
	}
	if p.isVar(t.text) {
		return &node{op: "name", name: t.text}, nil
	}
	if f := p.function(t.text); f != nil {
		return p.call(t, f)
	}
	names := singles(t.text)
	if len(names) == 1 {
		return p.letter(t)
	}
	var toks []token
	for i, s := range names {
		if !p.isVar(s) && !(i == len(names)-1 && p.function(s) != nil) && !p.mayBeLetters(t.text) {
			return nil, unread(t.text, s)
		}
		toks = append(toks, token{kind: tName, text: s})
	}
	// Split the letters, so 4ac is 4 × a × c.
	p.toks = slices.Concat(p.toks[:p.pos-1], toks, p.toks[p.pos:])
	p.pos--
	return p.primary()
}

// slope reads f'(x), just after the f'.
func (p *parser) slope(t token) (*node, error) {
	f := p.function(t.text)
	if f == nil || p.isVar(t.text) {
		return nil, fmt.Errorf("%s' needs a function %s, like let %s(x) = x²", t.text, t.text, t.text)
	}
	s, err := slopeOf(t.text, f, t.prime)
	if err != nil {
		return nil, err
	}
	return p.call(token{kind: tName, text: s.name()}, s)
}

// letter reads a letter that has no value.
func (p *parser) letter(t token) (*node, error) {
	if p.mayBeLetter(t.text) {
		return &node{op: "letter", name: t.text}, nil
	}
	return nil, p.undefined(t)
}

// unread explains a run of letters that pfm cannot read, since the letter s is not defined.
func unread(word, s string) error {
	if sym, ok := shortcodes[word]; ok {
		return fmt.Errorf("%s is not a word pfm reads; type :%s: for %s", word, word, sym)
	}
	return undefined{fmt.Errorf("%s is not a function pfm knows, and %s is not defined", word, s)}
}

// undefined explains a letter that is not defined.
func (p *parser) undefined(t token) error {
	switch {
	case p.isOp("("):
		return undefined{fmt.Errorf("%s is not defined (use let %s(x) = ...)", t.text, t.text)}
	case t.text == "x" && p.pos >= 2 && p.toks[p.pos-2].kind == tNum && p.peek().kind == tNum:
		return errors.New("x is not defined; for times, use * or ×")
	}
	return undefined{fmt.Errorf("%s is not defined (use let %s = ...)", t.text, t.text)}
}

// call reads a call of f, just after its name: f(5), gcd(12, 18), sin x,
// sin²x, sin⁻¹ x, or log₂ 8.
func (p *parser) call(t token, f callable) (*node, error) {
	if b, ok := f.(*builtin); ok {
		t.text = b.names[0] // so an error for hcf says gcd
	}
	f, name, power, err := p.raisedCall(t, f)
	if err != nil {
		return nil, err
	}
	var args []*node
	if t.sub != "" {
		b, _ := new(big.Rat).SetString(t.sub)
		if b.Cmp(big.NewRat(2, 1)) < 0 {
			return nil, errors.New("the base of a log must be 2 or more")
		}
		args = append(args, &node{op: "num", val: b})
		f, name = logBase, t.text+subText(t.sub)
	}
	want := f.arity() - len(args)
	start, bare := p.pos, !p.isOp("(")
	given, err := p.args(name, f, want)
	if err != nil {
		return nil, err
	}
	if b, ok := f.(*builtin); len(given) != want && !(ok && b.more && len(given) > want) {
		return nil, fmt.Errorf("%s takes %s, not %d", name, values(want), len(given))
	}
	n := &node{op: "call", fn: f, name: name, kids: append(args, given...)}
	if bare {
		n.bare = p.text(start, p.pos)
	}
	if power != nil {
		n = &node{op: "^", kids: []*node{n, power}}
	}
	return n, nil
}

// raisedCall reads what is raised after the name of f: the ⁻¹ of sin⁻¹, which gives another function,
// or the ² of sin²x, which gives a power.
func (p *parser) raisedCall(t token, f callable) (callable, string, *node, error) {
	s := p.peek()
	if s.kind != tSup {
		return f, t.text, nil, nil
	}
	p.next()
	if s.up != "-1" {
		power, err := p.reread(s.up)
		return f, t.text, power, err
	}
	b, err := inverse(t.text, f)
	if err != nil {
		return nil, "", nil, err
	}
	return b, b.names[0], nil, nil
}

// inverse returns the inverse of f, as sin⁻¹ is for sin.
func inverse(name string, f callable) (*builtin, error) {
	if b, ok := f.(*builtin); ok && b.inv != nil {
		return b.inv, nil
	}
	return nil, fmt.Errorf("inverse functions are not supported yet, so %s⁻¹ is not defined", name)
}

// args reads the values given to a function that wants this many:
// a list in parentheses, or a single value without them, as in sin x.
func (p *parser) args(name string, f callable, want int) ([]*node, error) {
	switch {
	case p.isOp("("):
		p.next()
		return p.list(name)
	case want != 1:
		return nil, fmt.Errorf("%s needs %d values, like %s", name, want, sample(name, f))
	case !p.startsValue() && p.peek().kind != tNum:
		return nil, fmt.Errorf("%s needs a value, like %s(x)", name, name)
	}
	a, err := p.product(true)
	return []*node{a}, err
}

// sample writes a call of f with the letters from its definition: interest(P, r, t).
func sample(name string, f callable) string {
	letters := []string{"a", "b"} // no builtin takes more
	if f, ok := f.(*function); ok {
		letters = f.params
	}
	return name + "(" + strings.Join(letters, ", ") + ")"
}

// list reads values with commas between them, and the ) that ends them.
func (p *parser) list(name string) ([]*node, error) {
	var list []*node
	for {
		a, err := p.statement()
		if err != nil {
			return nil, err
		}
		if p.isWord("if") {
			return nil, fmt.Errorf("put cases in their own parentheses, like %s((1 if x > 0, 0 otherwise))", name)
		}
		list = append(list, a)
		if !p.isOp(",") {
			break
		}
		p.next()
	}
	if p.peek().kind == tEnd {
		return nil, errors.New("( has no matching )")
	}
	if !p.isOp(")") {
		return nil, p.end()
	}
	if t := p.next(); t.sub != "" {
		return nil, fmt.Errorf("the small letters after ) are for a sequence, like (%s(n))ₙ₌₁¹⁰", name)
	}
	return list, nil
}

// subText writes digits as subscripts: 2 as ₂.
func subText(s string) string {
	var b strings.Builder
	for _, c := range s {
		b.WriteRune(subs[c-'0'])
	}
	return b.String()
}

func values(n int) string {
	if n == 1 {
		return "1 value"
	}
	return fmt.Sprintf("%d values", n)
}
