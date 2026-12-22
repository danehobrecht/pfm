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
		return &node{op: "num", val: t.num}, nil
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
		return p.parens()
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
	if t.sub != "" && t.text != "log" {
		return nil, subscript(t)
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
	rs := []rune(t.text)
	if len(rs) == 1 {
		return nil, p.undefined(t)
	}
	for i, r := range rs {
		s := string(r)
		if !p.isVar(s) && !(i == len(rs)-1 && p.function(s) != nil) {
			return nil, unread(t.text, s)
		}
	}
	// Split the letters, so 4ac is 4 × a × c.
	var split []token
	for _, r := range rs {
		split = append(split, token{kind: tName, text: string(r)})
	}
	p.toks = slices.Concat(p.toks[:p.pos-1], split, p.toks[p.pos:])
	p.pos--
	return p.primary()
}

// unread explains a run of letters that pfm cannot read, since the letter s is not defined.
func unread(word, s string) error {
	if sym, ok := shortcodes[word]; ok {
		return fmt.Errorf("%s is not a word pfm reads; type :%s: for %s", word, word, sym)
	}
	return fmt.Errorf("%s is not a function pfm knows, and %s is not defined", word, s)
}

// undefined explains a letter that is not defined.
func (p *parser) undefined(t token) error {
	switch {
	case p.isOp("("):
		return fmt.Errorf("%s is not defined (use let %s(x) = ...)", t.text, t.text)
	case t.text == "x" && p.pos >= 2 && p.toks[p.pos-2].kind == tNum && p.peek().kind == tNum:
		return errors.New("x is not defined; for times, use * or ×")
	}
	return fmt.Errorf("%s is not defined (use let %s = ...)", t.text, t.text)
}

// call reads a call of f, just after its name: f(5), gcd(12, 18), sin x,
// sin²x, sin⁻¹ x, or log₂ 8.
func (p *parser) call(t token, f callable) (*node, error) {
	name := t.text
	var power *node
	if s := p.peek(); s.kind == tSup {
		p.next()
		if s.up == "-1" {
			b, err := inverse(name, f)
			if err != nil {
				return nil, err
			}
			f, name = b, b.name
		} else if e, err := p.reread(s.up); err != nil {
			return nil, err
		} else {
			power = e
		}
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
	given, err := p.args(name, f, want)
	if err != nil {
		return nil, err
	}
	if len(given) != want {
		return nil, fmt.Errorf("%s takes %s, not %d", name, values(want), len(given))
	}
	n := &node{op: "call", fn: f, name: name, kids: append(args, given...)}
	if power != nil {
		n = &node{op: "^", kids: []*node{n, power}}
	}
	return n, nil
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
