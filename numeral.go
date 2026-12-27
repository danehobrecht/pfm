package main

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// number reads a decimal number that starts rs[i:], such as 42, 1.25, or 0.16̅,
// and returns it with the index just past it.
func number(rs []rune, i int) (token, int, error) {
	j := i
	for j < len(rs) && isDigit(rs[j]) {
		j++
	}
	whole, frac, rep := string(rs[i:j]), "", ""
	if j < len(rs) && rs[j] == '.' {
		for j++; j < len(rs) && isDigit(rs[j]); j++ {
			switch {
			case j+1 < len(rs) && rs[j+1] == bar:
				rep += string(rs[j])
				j++
			case rep != "":
				return token{}, 0, errors.New("only the last digits after the point can repeat, like 0.16̅")
			default:
				frac += string(rs[j])
			}
		}
		if frac == "" && rep == "" {
			return token{}, 0, errors.New("a point needs digits after it, like 3.0")
		}
	}
	n := atoi(whole + frac + rep)
	d, place := pow10(len(frac)), pow10(-len(frac))
	if rep != "" {
		place = nil
		n.Sub(n, atoi(whole+frac))
		d.Mul(d, new(big.Rat).Sub(pow10(len(rep)), big.NewRat(1, 1)))
	}
	x := new(big.Rat).Quo(new(big.Rat).SetInt(n), d)
	return token{kind: tNum, text: string(rs[i:j]), num: x, place: place}, j, nil
}

// fractions are the characters for fractions, as ½ is 1/2.
var fractions = map[rune]string{
	'½': "1/2", '⅓': "1/3", '⅔': "2/3", '¼': "1/4", '¾': "3/4",
	'⅕': "1/5", '⅖': "2/5", '⅗': "3/5", '⅘': "4/5", '⅙': "1/6", '⅚': "5/6",
	'⅐': "1/7", '⅛': "1/8", '⅜': "3/8", '⅝': "5/8", '⅞': "7/8", '⅑': "1/9", '⅒': "1/10",
}

func fraction(r rune) *big.Rat {
	f, _ := new(big.Rat).SetString(fractions[r])
	return f
}

// mixed reads the fraction of a mixed number, as in 1 1/2 or 1½, just after
// its whole number w, which ends at rs[i]. It returns i if there is none.
func mixed(rs []rune, i int, w token) (token, int, error) {
	if strings.Contains(w.text, ".") {
		return w, i, nil
	}
	start := i - len(w.text)
	j := past(rs, i, isBlank)
	var f *big.Rat
	if j < len(rs) && fractions[rs[j]] != "" {
		f = fraction(rs[j])
		j++
	} else if j > i { // 11/2 is eleven halves
		f, j = slashed(rs, j)
	}
	if f == nil {
		return w, i, nil
	}
	x, text := new(big.Rat).Add(w.num, f), string(rs[start:j])
	if f.Cmp(big.NewRat(1, 1)) >= 0 {
		return token{}, 0, fmt.Errorf("write %s as %s", text, x.RatString())
	}
	if j < len(rs) && isRaised(rs[j]) {
		return token{}, 0, fmt.Errorf("put %s in parentheses to raise it: (%s)", text, text)
	}
	return token{kind: tNum, text: text, num: x}, j, nil
}

// slashed reads a fraction such as 1/2 that starts rs[i:], and returns it with
// the index just past it. It returns nil if there is none.
func slashed(rs []rune, i int) (*big.Rat, int) {
	j := past(rs, i, isDigit)
	if j == i || j == len(rs) || rs[j] != '/' {
		return nil, i
	}
	k := past(rs, j+1, isDigit)
	if k == j+1 || k < len(rs) && (rs[k] == '.' || isSub(rs[k])) {
		return nil, i
	}
	bottom := atoi(string(rs[j+1 : k]))
	if bottom.Sign() == 0 {
		return nil, i
	}
	return new(big.Rat).SetFrac(atoi(string(rs[i:j])), bottom), k
}

func atoi(s string) *big.Int {
	n, _ := new(big.Int).SetString("0"+s, 10)
	return n
}

// based reads a number written in a base, such as 1011₂ or 1F.8₁₆, that starts rs[i:].
// It returns the index just past it, or i if there is none.
func based(rs []rune, i int) (token, int, error) {
	j := past(rs, i, isBaseDigit)
	if j < len(rs) && rs[j] == '.' {
		j = past(rs, j+1, isBaseDigit)
	}
	k := past(rs, j, isSub)
	if j == i || k == j {
		return token{}, i, nil
	}
	if rs[i] == '.' || rs[j-1] == '.' {
		return token{}, 0, errors.New("a point needs digits on both sides, like 0.1₂")
	}
	b := 0
	for _, r := range rs[j:k] {
		b = min(b*10+digit(r, subs), 99)
	}
	x, place, err := inBase(rs[i:j], int64(b))
	if b < 2 || b > 36 {
		err = errors.New("a base must be from 2 to 36")
	}
	if err != nil && slices.ContainsFunc(rs[i:j], unicode.IsLetter) {
		return token{}, i, nil // A₁ is a name, and 2A₁ is 2 × A₁
	}
	return token{kind: tNum, text: string(rs[i:k]), num: x, place: place}, k, err
}

var inSmall = regexp.MustCompile(`[0-9A-Za-z]+(\.[0-9A-Za-z]+)?[₀-₉]+`)

// capitals adds to err, for a name with no value, how to write a number such as 1f₁₆ that is in line.
// Small letters are not digits, since 2a₁₆ is 2 × a₁₆.
func capitals(line string, err error) error {
	if !errors.As(err, new(undefined)) {
		return err
	}
	for _, small := range inSmall.FindAllString(line, -1) {
		large := strings.ToUpper(small)
		if _, end, e := based([]rune(large), 0); large != small && end > 0 && e == nil {
			return fmt.Errorf("%w; for digits above 9, use capitals: %s", err, large)
		}
	}
	return err
}

func isBaseDigit(r rune) bool { return isDigit(r) || 'A' <= r && r <= 'Z' }

// inBase returns the number that digits, such as 1F.8, write in base b, and what 1 in the last digit is worth.
func inBase(digits []rune, b int64) (x, place *big.Rat, err error) {
	n, d, base := new(big.Int), big.NewInt(1), big.NewInt(b)
	point := false
	for _, r := range digits {
		if r == '.' {
			point = true
			continue
		}
		v := int64(r - '0')
		if !isDigit(r) {
			v = int64(r-'A') + 10
		}
		if v >= b {
			return nil, nil, fmt.Errorf("%c is not a digit in base %d", r, b)
		}
		n.Mul(n, base)
		n.Add(n, big.NewInt(v))
		if point {
			d.Mul(d, base)
		}
	}
	return new(big.Rat).SetFrac(n, d), new(big.Rat).SetFrac(big.NewInt(1), d), nil
}

func isDigit(r rune) bool { return '0' <= r && r <= '9' }

// digit returns the value of r in a list of digits, such as superscripts, or -1.
func digit(r rune, digits []rune) int {
	for i, s := range digits {
		if r == s {
			return i
		}
	}
	return -1
}
