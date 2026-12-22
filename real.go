package main

import "math/big"

// Approximations, with big.Float. prec bits is about 90 decimal digits,
// far more than the 30 that approximations keep.

const prec = 300

var piF, eF, ln2F *big.Float

func init() {
	// Machin's formula: π = 16 tan⁻¹(1/5) - 4 tan⁻¹(1/239).
	piF = atanF(flt(big.NewRat(1, 5)))
	piF.Mul(piF, fint(16))
	piF.Sub(piF, new(big.Float).Mul(atanF(flt(big.NewRat(1, 239))), fint(4)))
	eF = expF(fint(1))
	ln2F = lnRatio(flt(big.NewRat(1, 3))) // ln 2 = 2 tanh⁻¹(1/3)
}

func flt(x *big.Rat) *big.Float { return new(big.Float).SetPrec(prec).SetRat(x) }

func fint(n int64) *big.Float { return new(big.Float).SetPrec(prec).SetInt64(n) }

func ratOf(f *big.Float) *big.Rat {
	r, _ := f.Rat(nil)
	return r
}

// tiny reports whether x is too small to change sum.
func tiny(x, sum *big.Float) bool {
	return x.Sign() == 0 || sum.Sign() != 0 && x.MantExp(nil) < sum.MantExp(nil)-prec
}

// expF returns eˣ: halve x until it is small, sum the series, then square back.
func expF(x *big.Float) *big.Float {
	y := new(big.Float).SetPrec(prec).Abs(x)
	n := 0
	for ; y.Cmp(big.NewFloat(0.5)) > 0; n++ {
		y.Quo(y, fint(2))
	}
	sum, term := fint(1), fint(1)
	for i := int64(1); !tiny(term, sum); i++ {
		term.Mul(term, y).Quo(term, fint(i))
		sum.Add(sum, term)
	}
	for ; n > 0; n-- {
		sum.Mul(sum, sum)
	}
	if x.Sign() < 0 {
		sum.Quo(fint(1), sum)
	}
	return sum
}

// lnF returns ln x, for x > 0, from x = m × 2ᵏ with 1/2 ≤ m < 1.
// Near 1 it works from x - 1, which a decimal of x would lose.
func lnF(x *big.Rat) *big.Float {
	one := big.NewRat(1, 1)
	if z := gap(x, one); z.Cmp(big.NewRat(1, 2)) <= 0 {
		z.Sub(x, one)
		return lnRatio(flt(z.Quo(z, new(big.Rat).Add(x, one))))
	}
	m := new(big.Float).SetPrec(prec)
	k := flt(x).MantExp(m)
	z := new(big.Float).Sub(m, fint(1))
	z.Quo(z, new(big.Float).Add(m, fint(1)))
	r := lnRatio(z)
	return r.Add(r, new(big.Float).Mul(fint(int64(k)), ln2F))
}

// lnRatio returns ln((1 + z)/(1 - z)) = 2(z + z³/3 + z⁵/5 + ...), for |z| ≤ 1/3.
func lnRatio(z *big.Float) *big.Float {
	z2 := new(big.Float).Mul(z, z)
	sum := new(big.Float).SetPrec(prec)
	pow := new(big.Float).Set(z)
	for i := int64(1); ; i += 2 {
		term := new(big.Float).Quo(pow, fint(i))
		if tiny(term, sum) {
			break
		}
		sum.Add(sum, term)
		pow.Mul(pow, z2)
	}
	return sum.Mul(sum, fint(2))
}

// sinF returns sin x: take out whole turns of 2π, then sum the series.
func sinF(x *big.Float) *big.Float {
	turn := new(big.Float).Mul(piF, fint(2))
	q, _ := new(big.Float).Quo(x, turn).Int(nil)
	y := new(big.Float).Sub(x, new(big.Float).Mul(new(big.Float).SetInt(q), turn))
	y2 := new(big.Float).Mul(y, y)
	sum, term := new(big.Float).Set(y), new(big.Float).Set(y)
	for i := int64(1); !tiny(term, sum); i++ {
		term.Mul(term, y2).Quo(term, fint(-2*i*(2*i+1)))
		sum.Add(sum, term)
	}
	return sum
}

func cosF(x *big.Float) *big.Float {
	return sinF(new(big.Float).Add(x, new(big.Float).Quo(piF, fint(2))))
}

// atanF returns tan⁻¹ x. Above 1 it uses π/2 - tan⁻¹(1/x).
// Below, it halves the angle twice, then sums the series.
func atanF(x *big.Float) *big.Float {
	if new(big.Float).Abs(x).Cmp(fint(1)) > 0 {
		r := atanF(new(big.Float).Quo(fint(1), x))
		h := new(big.Float).Quo(piF, fint(2))
		if x.Sign() < 0 {
			h.Neg(h)
		}
		return h.Sub(h, r)
	}
	y := new(big.Float).SetPrec(prec).Set(x)
	for i := 0; i < 2; i++ {
		d := new(big.Float).Mul(y, y)
		d.Add(d, fint(1)).Sqrt(d).Add(d, fint(1))
		y.Quo(y, d)
	}
	y2 := new(big.Float).Mul(y, y)
	sum, pow := new(big.Float).SetPrec(prec), new(big.Float).Set(y)
	for i := int64(1); !tiny(pow, sum); i += 2 {
		term := new(big.Float).Quo(pow, fint(i))
		if i%4 == 3 {
			term.Neg(term)
		}
		sum.Add(sum, term)
		pow.Mul(pow, y2)
	}
	return sum.Mul(sum, fint(4))
}

// asinF returns sin⁻¹ x, for -1 ≤ x ≤ 1.
func asinF(x *big.Float) *big.Float {
	d := new(big.Float).Mul(x, x)
	d.Sub(fint(1), d)
	if d.Sign() <= 0 {
		h := new(big.Float).Quo(piF, fint(2))
		if x.Sign() < 0 {
			h.Neg(h)
		}
		return h
	}
	return atanF(new(big.Float).Quo(x, d.Sqrt(d)))
}
