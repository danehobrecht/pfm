package main

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// cases reads a value, or a function by cases: x if x ≥ 0, -x otherwise.
func (p *parser) cases() (*node, error) {
	v, err := p.statement()
	if err != nil {
		return nil, err
	}
	if p.isWord("otherwise") {
		return nil, errors.New("otherwise needs a case before it, like 1 if x > 0, 0 otherwise")
	}
	if !p.isWord("if") {
		return v, nil
	}
	n := &node{op: "cases"}
	for {
		cond, err := p.condition()
		if err != nil {
			return nil, err
		}
		n.kids = append(n.kids, v, cond)
		if !p.isOp(",") {
			return n, nil
		}
		p.next()
		if v, err = p.statement(); err != nil {
			return nil, err
		}
	}
}

// condition reads what follows the value of a case: if x ≥ 0, or otherwise, which is always true.
func (p *parser) condition() (*node, error) {
	switch {
	case p.isWord("if"):
		p.next()
		return p.statement()
	case p.isWord("otherwise"):
		p.next()
		if p.isOp(",") {
			return nil, errors.New("otherwise must be the last case")
		}
		return &node{op: "bool", val: true}, nil
	}
	return nil, errors.New("each case needs if or otherwise, like 0 otherwise")
}

// expr reads a value, a comparison, or a chain of them: 0 ≤ x < 1, or n ∈ ℕ.
func (p *parser) expr() (*node, error) {
	a, err := p.ratio()
	if err != nil {
		return nil, err
	}
	if p.isOp("≈") {
		return p.approximately(a)
	}
	if !p.isRelop() {
		return a, nil
	}
	n := &node{op: "chain", kids: []*node{a}}
	for p.isRelop() {
		n.ops = append(n.ops, p.next().text)
		b, err := p.ratio()
		if err != nil {
			return nil, err
		}
		n.kids = append(n.kids, b)
	}
	if len(n.ops) == 1 {
		return &node{op: n.ops[0], kids: n.kids}, nil
	}
	return n, nil
}

func (p *parser) ratio() (*node, error) {
	a, err := p.union()
	if err != nil || !p.isOp(":") {
		return a, err
	}
	n := &node{op: "ratio", kids: []*node{a}}
	for p.isOp(":") {
		p.next()
		b, err := p.union()
		if err != nil {
			return nil, err
		}
		n.kids = append(n.kids, b)
	}
	return n, nil
}

func (p *parser) sum() (*node, error) {
	sign := ""
	if p.isOp("-") || p.isOp("+") {
		sign = map[string]string{"-": "neg", "+": "pos"}[p.next().text]
	}
	a, err := p.term()
	if err != nil {
		return nil, err
	}
	if sign != "" {
		a = &node{op: sign, kids: []*node{a}}
	}
	for p.isOp("+") || p.isOp("-") {
		op := p.next().text
		b, err := p.term()
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	}
	return a, nil
}

func (p *parser) term() (*node, error) {
	start := p.pos
	a, err := p.product(false)
	if err != nil {
		return nil, err
	}
	last := a
	for p.isOp("×") || p.isOp("÷") || p.isWord("of") || p.isWord("mod") {
		op, slash, called := p.next().text, p.pos-1, p.startsCall()
		if op == "of" {
			op = "×"
		}
		b, err := p.product(false)
		if err != nil {
			return nil, err
		}
		if call := last.lastBare(); p.toks[slash].slash && (call != nil && !called || slash == start+1 &&
			p.toks[start].kind == tNum && p.toks[slash+1].kind == tNum && b.op == "×") {
			return nil, p.unclear(start, slash, call, b)
		}
		a, last, start = &node{op: op, kids: []*node{a, b}}, b, slash+1
	}
	return a, nil
}

// lastBare returns the function without parentheses that n ends with, as 2 sin π does, or nil.
func (n *node) lastBare() *node {
	switch {
	case n.closed:
		return nil
	case n.op == "×":
		return n.kids[1].lastBare()
	case n.op == "^":
		return n.kids[0].lastBare()
	case n.bare == "":
		return nil
	}
	return n
}

// unclear explains a / that a reader may take in two ways, as in 1/2x or sin π/2.
func (p *parser) unclear(start, slash int, call *node, b *node) error {
	top, bottom := p.text(start, slash), p.text(slash+1, p.pos)
	one, two := top+"/("+bottom+")", ""
	if call == nil {
		two = "(" + top + "/" + p.text(slash+1, slash+2) + ")" + p.text(slash+2, p.pos)
	} else {
		if b.op == "×" {
			bottom = "(" + bottom + ")"
		}
		one = strings.TrimSpace(strings.TrimSuffix(top, call.bare)) + "(" + call.bare + "/" + bottom + ")"
		two = "(" + top + ")/" + bottom
	}
	return algebraErrorf("write %s or %s, since a reader may take this either way", one, two)
}

// text writes the tokens from one place to another as they were typed.
func (p *parser) text(from, to int) string {
	var b strings.Builder
	long := false // the last one was a word, such as sin
	for i, t := range p.toks[from:to] {
		word := t.kind == tName && len(singles(t.text)) > 1
		if i > 0 && (word || long && (t.kind == tName || t.kind == tNum)) {
			b.WriteString(" ")
		}
		b.WriteString(t.text + strings.Repeat("'", t.prime))
		if t.kind == tName {
			b.WriteString(subText(t.sub)) // the base of a log
		}
		long = word
	}
	return b.String()
}

// product reads values written side by side, which multiply: 4ac.
// The value after sin, as in sin 2x, stops before another function: sin x cos x.
func (p *parser) product(arg bool) (*node, error) {
	a, err := p.power()
	if err != nil {
		return nil, err
	}
	for p.startsValue() && !(arg && p.startsCall()) {
		b, err := p.power()
		if err != nil {
			return nil, err
		}
		a = &node{op: "×", kids: []*node{a, b}}
	}
	return a, nil
}

func (p *parser) power() (*node, error) {
	a, err := p.primary()
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"!", "°"} {
		if p.isOp(op) {
			p.next()
			a = &node{op: op, kids: []*node{a}}
		}
	}
	if t := p.peek(); t.kind == tSup && !p.isRadical() {
		p.next()
		e, err := p.reread(t.up)
		if err != nil {
			return nil, err
		}
		a = &node{op: "^", kids: []*node{a, e}}
	}
	if p.isOp("%") {
		p.next()
		a = &node{op: "%", kids: []*node{a}}
	}
	return a, nil
}

// reread reads an exponent or a limit, written plainly, such as n-1 for ⁿ⁻¹.
func (p *parser) reread(s string) (*node, error) {
	toks, err := lex(s)
	if err != nil {
		return nil, err
	}
	q := *p
	q.toks, q.pos, q.abs = toks, 0, 0
	n, err := q.sum()
	if err != nil {
		return nil, err
	}
	return n, q.end()
}

func (p *parser) radical() (*node, error) {
	t := p.next()
	k := map[string]int{"√": 2, "∛": 3, "∜": 4}[t.text]
	if t.kind == tSup {
		if t.exp == nil || t.exp.Cmp(big.NewInt(2)) < 0 || t.exp.Cmp(big.NewInt(maxIndex)) > 0 {
			return nil, fmt.Errorf("the small number before √ must be from 2 to %d", maxIndex)
		}
		k = int(t.exp.Int64())
		p.next()
	}
	a, err := p.power()
	if err != nil {
		return nil, err
	}
	return &node{op: "root", k: k, kids: []*node{a}}, nil
}
