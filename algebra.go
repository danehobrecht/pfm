package main

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
)

// Algebra: a line may use letters that have no value. (x + 1)² is x² + 2x + 1,
// and 2x + 3 = 11 is x = 4.

// An undefined is the error for a name that has no value.
type undefined struct{ error }

// A noNumber is the error for a letter with no value where a number is needed, as in sin x or x > 2.
type noNumber struct{ error }

func needNumber(vs ...value) error {
	var names []string
	for _, v := range vs {
		if p, ok := v.(poly); ok {
			names = append(names, p.letters()...)
		}
	}
	if len(names) == 0 {
		return noNumber{errors.New("this needs a number")}
	}
	return noNumber{fmt.Errorf("this needs a number, and %s has no value", names[0])}
}

// An algebraError explains a line that is algebra, but more than pfm can do.
type algebraError struct{ error }

func algebraErrorf(format string, a ...any) error { return algebraError{fmt.Errorf(format, a...)} }

// algebra works out a line again after was, an error for a letter with no value.
// If that does not help, was is still the error.
func (p *parser) algebra(was error) (string, error) {
	open := errors.As(was, new(undefined)) && len(p.toks) > 2 // more than a name alone, and the end
	if !open && !errors.As(was, new(noNumber)) {
		return "", was
	}
	p.pos, p.params, p.abs, p.open = 0, nil, 0, true
	n, err := p.expr()
	if err == nil {
		err = p.end()
	}
	if errors.As(err, new(algebraError)) {
		return "", err
	}
	if err != nil || n.isBare() {
		return "", was
	}
	var s string
	c := newCalc(p.env)
	if n.op == "=" {
		s, err = c.solve(n)
	} else {
		var v value
		if v, err = c.eval(n); err == nil {
			s, err = c.show(v)
		}
	}
	if err != nil && !errors.As(err, new(algebraError)) && err != errTooLarge && err != errZero {
		return "", was
	}
	return s, err
}

// isBare reports whether n is a letter and a value for it, as in x = 5.
// Someone who types that has most likely left out let.
func (n *node) isBare() bool {
	return n.op == "=" && n.kids[0].op == "letter" && !n.kids[1].uses(n.kids[0].name)
}

// mayBeLetter reports whether a letter with no value can stand for itself here.
// Before a (, it must also be used alone: n(n + 1) is n × (n + 1), but f(3) needs a function f.
func (p *parser) mayBeLetter(name string) bool {
	return p.open && (!p.isOp("(") || p.isAlone(name))
}

// isAlone reports whether the line uses the letter name anywhere but before a (.
func (p *parser) isAlone(name string) bool {
	for i, t := range p.toks[:len(p.toks)-1] {
		if t.kind == tName && slices.Contains(singles(t.text), name) && p.toks[i+1].text != "(" {
			return true
		}
	}
	return false
}

// mayBeLetters reports whether a run of letters, such as 4ac or xy, can be letters with no value.
// A longer run is more likely a word that pfm does not know.
func (p *parser) mayBeLetters(run string) bool {
	return p.open && len(singles(run)) <= 3 && !p.isOp("(")
}

// polyArith does arithmetic when a or b has letters.
func polyArith(op string, a, b value) (value, error) {
	p, ok1 := polyOf(a)
	q, ok2 := polyOf(b)
	if !ok1 || !ok2 {
		return nil, needNumber(a, b)
	}
	var r poly
	var err error
	switch op {
	case "+":
		r, err = p.plus(q)
	case "-":
		r, err = p.minus(q)
	case "×":
		r, err = p.times(q)
	default:
		if len(q) == 0 {
			return nil, errZero
		}
		var even bool
		if r, even = p.over(q); !even {
			return nil, algebraErrorf("pfm does algebra with polynomials, and %s divided by %s is not one", p, q)
		}
	}
	if err != nil {
		return nil, err
	}
	return r.number(), nil
}

// polyPow returns p to the power e.
func polyPow(p poly, e value) (value, error) {
	k, ok := e.(*big.Rat)
	if !ok || !k.IsInt() || k.Sign() < 0 {
		return nil, needNumber(p, e)
	}
	if !k.Num().IsInt64() {
		return nil, errTooLarge
	}
	q, err := p.pow(int(k.Num().Int64()))
	return q.number(), err
}
