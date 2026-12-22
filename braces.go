package main

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

// Reading sets, lists, and sequences.

// union reads sets with ∪ or ∩ between them.
func (p *parser) union() (*node, error) { return p.joined("∪∩", p.sum) }

// members reads what is inside { }: 1, 2, 3, or 1, …, 50, or n ∈ A : 2 ∣ n, or n² : n ∈ A.
func (p *parser) members() (*node, error) {
	if p.isOp("}") {
		return &node{op: "set"}, nil
	}
	if colon := p.colon(); colon > 0 {
		if p.isFrom(p.pos) {
			return p.filter()
		}
		if p.isFrom(colon + 1) {
			return p.image(colon)
		}
	}
	n := &node{op: "set"}
	for {
		a, err := p.statement()
		if err != nil {
			return nil, err
		}
		n.kids = append(n.kids, a)
		if !p.isOp(",") {
			return n, nil
		}
		p.next()
		if p.isOp("…") {
			return p.span(n)
		}
	}
}

// span reads …, 50 after the first numbers of a set.
func (p *parser) span(n *node) (*node, error) {
	p.next()
	if !p.isOp(",") {
		return nil, errors.New("… needs a last number after it, like {1, …, 50}")
	}
	p.next()
	last, err := p.sum()
	return &node{op: "…", kids: append(n.kids, last)}, err
}

// colon returns where the : is that belongs to the braces p is inside, or 0.
func (p *parser) colon() int {
	depth := 0
	for i := p.pos; i < len(p.toks) && depth >= 0; i++ {
		switch t := p.toks[i]; {
		case t.kind != tOp:
		case t.text == ":" && depth == 0:
			return i
		case strings.Contains("({", t.text):
			depth++
		case strings.Contains(")}", t.text):
			depth--
		}
	}
	return 0
}

// isFrom reports whether a letter and its set start at token i, as in n ∈ A.
func (p *parser) isFrom(i int) bool {
	return p.toks[i].isLetter() && p.toks[i+1].kind == tOp && p.toks[i+1].text == "∈"
}

// isLetter reports whether t is one letter, with nothing below it.
func (t token) isLetter() bool {
	return t.kind == tName && t.sub == "" && utf8.RuneCountInString(t.text) == 1
}

// from reads a letter and its set: n ∈ A.
func (p *parser) from() (string, *node, error) {
	name := p.next().text
	p.next() // ∈
	set, err := p.union()
	return name, set, err
}

// filter reads n ∈ A : 2 ∣ n, the members of A for which something is true.
func (p *parser) filter() (*node, error) {
	name, set, err := p.from()
	if err != nil {
		return nil, err
	}
	if !p.isOp(":") {
		return nil, p.end()
	}
	p.next()
	cond, err := p.with([]string{name}, p.statement)
	return &node{op: "filter", name: name, kids: []*node{set, cond}}, err
}

// image reads n² : n ∈ A, a value for each member of A. The letter comes after
// the value that uses it, so the value is read second.
func (p *parser) image(colon int) (*node, error) {
	value := slices.Clone(p.toks[p.pos:colon])
	p.pos = colon + 1
	name, set, err := p.from()
	if err != nil {
		return nil, err
	}
	q := *p
	q.toks, q.pos = append(value, token{kind: tEnd}), 0
	body, err := q.with([]string{name}, q.statement)
	if err != nil {
		return nil, err
	}
	return &node{op: "image", name: name, kids: []*node{set, body}}, q.end()
}

// parens reads what follows a (: one value, a list such as 1, 2, 3, or a sequence such as (n²)ₙ₌₁¹⁰.
func (p *parser) parens() (*node, error) {
	sub := p.toks[p.closing()].sub
	if sub == "" {
		return p.inside(p.entries, "(", ")", 0)
	}
	bad := errors.New("the small letters after ) are limits, like (n²)ₙ₌₁¹⁰")
	k, lo, err := p.start(sub, bad)
	if err != nil {
		return nil, err
	}
	body, err := p.with([]string{k}, func() (*node, error) { return p.inside(p.entries, "(", ")", 0) })
	if err != nil {
		return nil, err
	}
	hi, err := p.stop(bad)
	return &node{op: "sequence", name: k, kids: []*node{lo, hi, body}}, err
}

// closing returns where the ) is that matches the ( just read, or the end of the line.
func (p *parser) closing() int {
	depth := 1
	for i := p.pos; i < len(p.toks); i++ {
		switch t := p.toks[i]; {
		case t.kind != tOp:
		case t.text == "(":
			depth++
		case t.text == ")":
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(p.toks) - 1
}

// entries reads one value, or a list of them.
func (p *parser) entries() (*node, error) {
	a, err := p.cases()
	if err != nil || !p.isOp(",") {
		return a, err
	}
	n := &node{op: "list", kids: []*node{a}}
	for p.isOp(",") {
		p.next()
		if a, err = p.statement(); err != nil {
			return nil, err
		}
		n.kids = append(n.kids, a)
	}
	return n, nil
}

// start reads the limit below a Σ, a Π, or a sequence: the letter that counts, and where it starts.
func (p *parser) start(sub string, bad error) (string, *node, error) {
	k, from, ok := strings.Cut(sub, "=")
	if r, n := utf8.DecodeRuneInString(k); !ok || n != len(k) || !isName(r) {
		return "", nil, bad
	}
	lo, err := p.reread(from)
	return k, lo, err
}

// stop reads the limit above, where the letter stops.
func (p *parser) stop(bad error) (*node, error) {
	if p.peek().kind != tSup {
		return nil, bad
	}
	return p.reread(p.next().up)
}

// with reads something that uses the letters names, as what follows Σₖ₌₁ⁿ uses k.
func (p *parser) with(names []string, read func() (*node, error)) (*node, error) {
	outer := p.params
	p.params = slices.Concat(outer, names)
	n, err := read()
	p.params = outer
	return n, err
}

var errBar = errors.New("| has no matching |; type :divides: for the ∣ in 2 ∣ 6")
