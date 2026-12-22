package main

import (
	"fmt"
	"strings"
)

// Logic: ¬ ∧ ∨ ⇒ ⇔, and ∀ and ∃ over a finite set.

// statement reads anything that may be true or false. ¬ comes first, then ∧ and ∨, then ⇒ and ⇔.
func (p *parser) statement() (*node, error) {
	return p.joined("⇒⇔", func() (*node, error) { return p.joined("∧∨", p.not) })
}

// joined reads values with one of two signs between them, such as ∧ and ∨.
// As in books, P ∧ Q ∧ R needs no parentheses, but P ∧ Q ∨ R does, and so does P ⇒ Q ⇒ R.
func (p *parser) joined(signs string, read func() (*node, error)) (*node, error) {
	a, err := read()
	if err != nil {
		return nil, err
	}
	for first := ""; p.isOneOf(signs); {
		op := p.next().text
		if op == first && signs == "⇒⇔" {
			return nil, fmt.Errorf("use parentheses to say which %s comes first", op)
		}
		if first != "" && op != first {
			return nil, fmt.Errorf("use parentheses to say which comes first, %s or %s", first, op)
		}
		first = op
		b, err := read()
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	}
	return a, nil
}

func (p *parser) isOneOf(signs string) bool {
	t := p.peek()
	return t.kind == tOp && t.text != "" && strings.Contains(signs, t.text)
}

func (p *parser) not() (*node, error) {
	switch {
	case p.isOp("¬"):
		p.next()
		a, err := p.not()
		return &node{op: "¬", kids: []*node{a}}, err
	case p.isOneOf("∀∃"):
		return p.quantified()
	}
	return p.expr()
}

// quantified reads ∀n ∈ A, P, or the same with more letters: ∀m, n ∈ A, P.
// P goes as far to the right as it can.
func (p *parser) quantified() (*node, error) {
	op := p.next().text
	bad := fmt.Errorf("%s needs a letter, a set, and a statement, like %sn ∈ {1, …, 10}, n² > n", op, op)
	var names []string
	for {
		if !p.peek().isLetter() {
			return nil, bad
		}
		names = append(names, p.next().text)
		if !p.isOp(",") {
			break
		}
		p.next()
	}
	if !p.isOp("∈") {
		return nil, bad
	}
	p.next()
	from, err := p.union()
	if err != nil {
		return nil, err
	}
	if !p.isOp(",") {
		return nil, bad
	}
	p.next()
	n, err := p.with(names, p.statement)
	for i := len(names) - 1; i >= 0; i-- {
		n = &node{op: op, name: names[i], kids: []*node{from, n}}
	}
	return n, err
}

// logic works out ¬, ∧, ∨, ⇒, or ⇔. When the left side settles it, the right side is not worked out,
// so n ≠ 0 ∧ 1/n < 2 is false for 0.
func (c *calc) logic(n *node) (value, error) {
	a, err := c.truth(n, 0)
	switch {
	case err != nil:
		return nil, err
	case n.op == "¬":
		return !a, nil
	case n.op == "∧" && !a:
		return false, nil
	case n.op == "∨" && a, n.op == "⇒" && !a:
		return true, nil
	}
	b, err := c.truth(n, 1)
	if err != nil {
		return nil, err
	}
	return b == (a || n.op != "⇔"), nil
}

// truth works out one side of n, which must be true or false.
func (c *calc) truth(n *node, side int) (bool, error) {
	v, err := c.eval(n.kids[side])
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("%s needs a statement that is true or false, not %s", n.op, format(v))
	}
	return b, nil
}

// quantify works out ∀ or ∃, up to the first value that settles it.
func (c *calc) quantify(n *node) (value, error) {
	all := n.op == "∀"
	if all {
		if s, err := c.always(n); s != "" || err != nil {
			return s == "proved", err
		}
	} else if xs, every, err := c.where(n); err != errInfinite {
		return every || len(xs) > 0, err
	}
	answer := all
	err := c.each(n, func(x, v value) (bool, error) {
		b, ok := v.(bool)
		if !ok {
			return false, fmt.Errorf("%s needs a statement that is true or false, not %s", n.op, format(v))
		}
		answer = b
		return b == all, nil
	})
	if err != nil {
		return nil, err
	}
	return answer, nil
}
