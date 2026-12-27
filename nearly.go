package main

import (
	"fmt"
	"math/big"
)

// The ≈ sign: π ≈ 3.14 asks whether π, rounded to as many places as 3.14 has, is 3.14.

// approximately reads the ≈ after a, and the decimal it is compared to.
func (p *parser) approximately(a *node) (*node, error) {
	p.next()
	b, err := p.sum()
	if err != nil {
		return nil, err
	}
	place := b.lastPlace()
	if place == nil {
		return nil, errApprox
	}
	return &node{op: "≈", kids: []*node{a, b, place}}, nil
}

// lastPlace returns what 1 in the last digit of a decimal is worth: 0.01 for -3.14,
// and 0.1 × 10⁴ for 3.2 × 10⁴. It returns nil if n is not a decimal.
func (n *node) lastPlace() *node {
	switch n.op {
	case "num":
		if n.place != nil {
			return &node{op: "num", val: n.place}
		}
	case "neg":
		return n.kids[0].lastPlace()
	case "%":
		if k := n.kids[0].lastPlace(); k != nil {
			return &node{op: "%", kids: []*node{k}}
		}
	case "×":
		if k, by := n.kids[0].lastPlace(), n.kids[1]; k != nil && by.isPowerOf10() {
			return &node{op: "×", kids: []*node{k, by}}
		}
	}
	return nil
}

func (n *node) isPowerOf10() bool {
	if n.op != "^" {
		return false
	}
	ten, ok := n.kids[0].val.(*big.Rat)
	return ok && ten.Cmp(big.NewRat(10, 1)) == 0
}

// nearly reports whether a, rounded to a multiple of place, is b.
func nearly(a, b, place value) (value, error) {
	if isPoly(a) {
		return nil, needNumber(a)
	}
	if !isNumber(a) {
		return nil, fmt.Errorf("cannot compare %s and %s", format(a), format(b))
	}
	x, off := near(a)
	per := new(big.Rat).Inv(place.(*big.Rat))
	round := func(x *big.Rat) *big.Int { return rounded(x.Mul(x, per), 0) }
	low, high := round(new(big.Rat).Sub(x, off)), round(new(big.Rat).Add(x, off))
	if low.Cmp(high) != 0 {
		return nil, fmt.Errorf("pfm does not have enough digits of %s to compare them all", format(a))
	}
	return low.Cmp(round(new(big.Rat).Set(b.(*big.Rat)))) == 0, nil
}
