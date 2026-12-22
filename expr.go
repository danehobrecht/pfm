package main

import (
	"errors"
	"fmt"
	"math/big"
)

// cases reads a value, or a function by cases: x if x ≥ 0, -x otherwise.
func (p *parser) cases() (*node, error) {
	v, err := p.expr()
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
		if v, err = p.expr(); err != nil {
			return nil, err
		}
	}
}

// condition reads what follows the value of a case: if x ≥ 0, or otherwise, which is always true.
func (p *parser) condition() (*node, error) {
	switch {
	case p.isWord("if"):
		p.next()
		return p.expr()
	case p.isWord("otherwise"):
		p.next()
		if p.isOp(",") {
			return nil, errors.New("otherwise must be the last case")
		}
		return &node{op: "bool", val: true}, nil
	}
	return nil, errors.New("each case needs if or otherwise, like 0 otherwise")
}

// expr reads a value, a comparison, or a chain of them: 0 ≤ x < 1.
func (p *parser) expr() (*node, error) {
	a, err := p.ratio()
	if err != nil {
		return nil, err
	}
	chained := errors.New("∈ and ∉ do not chain; write one at a time")
	if p.isOp("∈") || p.isOp("∉") {
		op := p.next().text
		if !isSet(p.peek().text) {
			return nil, fmt.Errorf("%s needs a set after it: ℕ, ℤ, ℚ, ℝ, or ℙ", op)
		}
		if a = (&node{op: op, name: p.next().text, kids: []*node{a}}); p.isRelop() || p.isOp("∈") || p.isOp("∉") {
			return nil, chained
		}
		return a, nil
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
	if p.isOp("∈") || p.isOp("∉") {
		return nil, chained
	}
	if len(n.ops) == 1 {
		return &node{op: n.ops[0], kids: n.kids}, nil
	}
	return n, nil
}

func (p *parser) ratio() (*node, error) {
	a, err := p.sum()
	if err != nil || !p.isOp(":") {
		return a, err
	}
	n := &node{op: "ratio", kids: []*node{a}}
	for p.isOp(":") {
		p.next()
		b, err := p.sum()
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
	a, err := p.product(false)
	if err != nil {
		return nil, err
	}
	for p.isOp("×") || p.isOp("÷") || p.isWord("of") || p.isWord("mod") {
		op := p.next().text
		if op == "of" {
			op = "×"
		}
		b, err := p.product(false)
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	}
	return a, nil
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
