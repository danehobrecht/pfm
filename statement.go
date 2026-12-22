package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"
)

// run reads statements from r, one per line, and writes each result to w.
// It stops at the first error, which names the line and shows it.
func run(r io.Reader, w io.Writer) error {
	return runIn(newEnv(library), r, w)
}

// runIn is run, with names and functions kept in e.
func runIn(e *env, r io.Reader, w io.Writer) error {
	src, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	for i, line := range strings.Split(string(src), "\n") {
		line = strings.TrimFunc(line, isBlank)
		if line == "" {
			continue
		}
		s, err := statement(line, e)
		if err != nil {
			return fmt.Errorf("line %d: %v\n    %s", i+1, err, strings.ToValidUTF8(line, "�"))
		}
		if s == "" {
			continue
		}
		if _, err := fmt.Fprintln(w, s); err != nil {
			return err // as when the disk is full
		}
	}
	return nil
}

// statement runs one line and returns what to print, or "" for a let.
func statement(line string, e *env) (string, error) {
	if slices.Contains(promptWords, line) {
		return "", fmt.Errorf("%s works alone at the pfm> prompt", line)
	}
	if !utf8.ValidString(line) {
		return "", errors.New("this line has characters that are not valid text; save the file as UTF-8")
	}
	line, note, _ := strings.Cut(line, "#")
	line = strings.TrimFunc(line, isBlank)
	if line == "" {
		return "", nil
	}
	line, err := expand(line)
	if err != nil {
		return "", err
	}
	toks, err := lex(line)
	if err != nil {
		return "", err
	}
	p := &parser{toks: toks, env: e, note: strings.TrimFunc(note, isBlank)}
	if p.isWord("let") {
		p.next()
		return "", p.let()
	}
	if p.isGraph() {
		return p.graph()
	}
	if t := toks[0]; t.kind == tName && toks[1].text == "(" && p.function(t.text) == nil && !p.isVar(t.text) &&
		slices.ContainsFunc(toks, func(u token) bool { return u.kind == tOp && u.text == "=" }) && !p.isAlone(t.text) {
		return "", fmt.Errorf("to define %s, start with let: let %s", t.text, line)
	}
	n, err := p.line()
	if err != nil {
		return p.algebra(err)
	}
	if n.isInduction() {
		return newCalc(p.env).prove(n)
	}
	c := newCalc(p.env)
	if s, err := c.always(n); s != "" || err != nil {
		return s, err
	}
	v, err := c.eval(n)
	if err != nil {
		return p.algebra(err)
	}
	return c.show(v)
}

// answer returns the value of a line of math.
func answer(line string, e *env) (value, error) {
	line, err := expand(line)
	if err != nil {
		return nil, err
	}
	toks, err := lex(line)
	if err != nil {
		return nil, err
	}
	return (&parser{toks: toks, env: e}).value()
}

// line reads the rest of the line as one value.
func (p *parser) line() (*node, error) {
	n, err := p.cases()
	if err != nil {
		return nil, err
	}
	return n, p.end()
}

// value reads the rest of the line as one value and works it out.
func (p *parser) value() (value, error) {
	n, err := p.line()
	if err != nil {
		return nil, err
	}
	return newCalc(p.env).eval(n)
}

// let defines a variable, as in let x = 4, or a function, as in let f(x) = 2x + 1.
func (p *parser) let() error {
	t := p.next()
	switch {
	case t.kind == tWord:
		return fmt.Errorf("%s is a reserved word", t.text)
	case t.kind == tOp && t.text != "" && strings.Contains(sets+"ΣΠ", t.text):
		return fmt.Errorf("%s is built in", t.text)
	case t.kind != tName:
		return errors.New("let needs a name, like let x = 4")
	case t.prime > 0:
		return errSlopeName
	case t.sub != "":
		return fmt.Errorf("log%s is built in", subText(t.sub))
	case constants[t.text] != nil:
		return fmt.Errorf("%s is built in", t.text)
	case p.peek().held:
		return fmt.Errorf("%s%s is not a name; write the number below it, like x₁ (type x:sub1:)", t.text, p.peek().text)
	case p.isOp("("):
		return p.define(t.text)
	case !t.isLetter():
		return fmt.Errorf("a variable is one letter, as in math, so %s cannot be one", t.text)
	case p.isOp("∈"):
		p.next()
		return p.given(t.text)
	case !p.isOp("="):
		return fmt.Errorf("let needs =, like let %s = 4", t.text)
	}
	p.next()
	v, err := p.value()
	if err != nil {
		return err
	}
	if isPoly(v) {
		return needNumber(v)
	}
	p.env.set(t.text, v)
	return nil
}

// define reads the rest of let f(x, y) = ..., just after the name.
func (p *parser) define(name string) error {
	f := &function{name: name, env: p.env, memo: map[string]value{}}
	bad := fmt.Errorf("write the values of %s as letters with commas, like %s(x, y)", name, name)
	p.next() // (
	for {
		t := p.next()
		switch {
		case !t.isLetter():
			return bad
		case constants[t.text] != nil:
			return fmt.Errorf("%s is built in", t.text)
		case slices.Contains(f.params, t.text):
			return fmt.Errorf("%s appears twice in %s(...)", t.text, name)
		}
		f.params = append(f.params, t.text)
		if p.isOp(")") {
			break
		}
		if !p.isOp(",") {
			return bad
		}
		p.next()
	}
	if p.next(); !p.isOp("=") {
		return fmt.Errorf("let needs =, like let %s(x) = 2x", name)
	}
	p.next()
	p.params, p.self = f.params, f
	start := p.pos
	body, err := p.line()
	if errors.As(err, new(undefined)) {
		// Perhaps the letter is to be left open, like a in f(x) = ax².
		p.pos, p.abs, p.open = start, 0, true
		if b, e := p.line(); e == nil || errors.As(e, new(algebraError)) {
			body, err = b, e
		}
	}
	if err != nil {
		return err
	}
	f.body, f.height = body, height(body)
	p.env.funcs[name] = f
	delete(p.env.names, name)
	return nil
}

// An asker reads the value of a given, as in let n ∈ ℕ.
// With a person to ask, out is where n = shows, and a wrong answer is asked again.
// From a pipe, out is nil, and a wrong answer is an error.
type asker struct {
	in  reader
	out io.Writer
}

// given reads the set in let n ∈ ℕ, and asks for the value of name, which must be in it.
func (p *parser) given(name string) error {
	if p.peek().kind == tEnd {
		return fmt.Errorf("a given needs a set, like let %s ∈ ℕ", name)
	}
	from, err := p.choices()
	if err != nil {
		return err
	}
	a := p.env.ask
	if a == nil {
		return fmt.Errorf("%s needs a value; run it from a file", name)
	}
	if a.out != nil && p.note != "" {
		fmt.Fprintln(a.out, p.note)
	}
	for {
		line, ok := a.in.read(name + " = ")
		if !ok {
			return fmt.Errorf("no value was given for %s", name)
		}
		line = strings.TrimFunc(line, isBlank)
		if line == "" {
			p.env.set(name, nil) // left open, as a book leaves it
			return nil
		}
		v, err := p.reply(line, from)
		if err == nil {
			p.env.set(name, v)
			return nil
		}
		if a.out == nil {
			return err
		}
		fmt.Fprintln(a.out, err)
	}
}

// choices reads the set of a given, which must have something in it.
func (p *parser) choices() (value, error) {
	from, err := p.value()
	if err != nil {
		return nil, err
	}
	if _, ok := from.(numbers); ok {
		return from, nil
	}
	s, err := finite(from)
	if err == nil && len(s) == 0 {
		err = fmt.Errorf("%s has nothing to choose", format(from))
	}
	return from, err
}

// reply returns the value typed, if it is in the set from.
func (p *parser) reply(line string, from value) (value, error) {
	v, err := answer(line, p.env)
	if err != nil {
		return nil, err
	}
	in, err := member(v, from)
	if err != nil {
		return nil, err
	}
	if !in {
		return nil, fmt.Errorf("%s is not in %s", format(v), format(from))
	}
	return v, nil
}
