package main

import (
	"math"
	"math/big"
	"slices"
	"strings"
	"unicode/utf8"
)

// widest is how many characters across a graph is, where there is room.
const widest = 64

// graphWidth is how many characters across a graph may be.
var graphWidth = widest

// A view is the part of the plane that a graph shows, and what is drawn on it.
// Each character is 2 dots across and 4 down, in Braille.
type view struct {
	top, bottom float64
	marks       []string // the numbers up the left side, from the top
	every       int      // how many rows apart they are
	dots        [][]rune // for each row, the dots in each column
	left, right string   // the numbers under the ends
	zero        float64  // where x is 0, from 0 at the left to 1 at the right
}

// draw returns the graph as lines of text.
func (g *graph) draw() (string, error) {
	v, err := g.view()
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

// view works out the graph, and draws the curve.
func (g *graph) view() (view, error) {
	const across = 4 // points to work out for each column of dots
	ps, err := g.points(2 * across * graphWidth)
	if err != nil {
		return view{}, err
	}
	v := scale(ps)
	if v.top-v.bottom > 1e300 {
		return view{}, errTooLarge
	}
	v.left, v.right = mark(g.lo), mark(g.hi)
	lo, hi := decimal(g.lo), decimal(g.hi)
	zero := new(big.Rat).Quo(new(big.Rat).Neg(lo), new(big.Rat).Sub(hi, lo))
	v.zero, _ = zero.Float64()
	for i := 1; i < len(ps); i++ {
		for _, l := range g.curve(v, ps[i-1], ps[i]) {
			v.line(l[0], l[1])
		}
	}
	return v, g.c.step(0)
}

// mark writes a number under an end of the graph: -2π, or 1.5.
func mark(v value) string {
	if _, ok := v.(sum); ok && utf8.RuneCountInString(format(v)) < 8 {
		return format(v)
	}
	s, _ := decimalString(decimal(v), 4)
	return s
}

// scale chooses how far up and down to show, with round numbers at the marks.
// Where a few points are far beyond the rest, as they are near a break, it leaves them out.
func scale(ps []point) view {
	var ys []float64
	for _, p := range ps {
		if p.ok {
			ys = append(ys, p.y)
		}
	}
	slices.Sort(ys)
	n := len(ys)
	least, most := ys[0], ys[n-1]
	if a, b := ys[n/20], ys[n-1-n/20]; most-least > 5*(b-a) && b > a {
		least, most = a, b
	}
	if big := max(math.Abs(least), math.Abs(most)); most-least <= big*1e-9 { // a level line
		least, most = least-max(1, big/10), most+max(1, big/10)
	}
	// The marks are 1, 2, or 5 times a power of 10 apart, and there are 3 to 6 of them.
	step := pow10(int(math.Floor(math.Log10((most - least) / 5))))
	size, _ := step.Float64()
	for _, m := range []int64{1, 2, 5, 10} {
		if s := size * float64(m); (most-least)/s <= 5 {
			step, size = new(big.Rat).Mul(step, big.NewRat(m, 1)), s
			break
		}
	}
	i, j := math.Floor(least/size+1e-9), math.Ceil(most/size-1e-9)
	v := view{top: j * size, bottom: i * size, every: max(3, int(15/(j-i)))}
	for k := j; k >= i; k-- {
		s, _ := decimalString(new(big.Rat).Mul(step, new(big.Rat).SetFloat64(k)), 10)
		v.marks = append(v.marks, s)
	}
	wide := 0
	for _, s := range v.marks {
		wide = max(wide, utf8.RuneCountInString(s))
	}
	for range v.every*(len(v.marks)-1) + 1 {
		v.dots = append(v.dots, make([]rune, max(graphWidth-wide-1, 8)))
	}
	return v
}

// high returns how many dots there are from the bottom mark to the top one.
func (v view) high() int { return 4 * (len(v.dots) - 1) }

// line draws a straight line from a to b, leaving out what is above or below the view.
func (v view) line(a, b point) {
	place := func(p point) (float64, float64) {
		t, _ := p.t.Float64()
		down := (v.top - p.y) / (v.top - v.bottom) * float64(v.high())
		return 0.5 + t*float64(2*(len(v.dots[0])-1)), 1.5 + min(max(down, -3), float64(v.high()+3))
	}
	x0, y0 := place(a)
	x1, y1 := place(b)
	n := math.Ceil(max(math.Abs(x1-x0), math.Abs(y1-y0), 1))
	for i := 0.0; i <= n; i++ {
		v.dot(int(math.Round(x0+(x1-x0)*i/n)), int(math.Round(y0+(y1-y0)*i/n)))
	}
}

// dot draws one dot.
func (v view) dot(x, y int) {
	if x >= 0 && y >= 0 && y/4 < len(v.dots) && x/2 < len(v.dots[0]) {
		v.dots[y/4][x/2] |= [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}[y%4][x%2]
	}
}

// String puts the dots over the axes, with the marks at the left and x below.
func (v view) String() string {
	wide := graphWidth - len(v.dots[0]) - 1
	axis := int(math.Round(v.zero * float64(len(v.dots[0])-1)))
	var b strings.Builder
	for i, row := range v.dots {
		s := ""
		if i%v.every == 0 {
			s = v.marks[i/v.every]
		}
		line := []rune(strings.Repeat(" ", wide-utf8.RuneCountInString(s)) + s + " ")
		for j, d := range row {
			switch {
			case d != 0:
				line = append(line, '⠀'+d)
			case s == "0" && j == axis:
				line = append(line, '┼')
			case s == "0":
				line = append(line, '─')
			case j == axis:
				line = append(line, '│')
			default:
				line = append(line, ' ')
			}
		}
		b.WriteString(strings.TrimRight(string(line), " ") + "\n")
	}
	return b.String() + v.under(wide+1, axis)
}

// under writes the line below the graph: where x starts, 0, and where x stops.
func (v view) under(margin, axis int) string {
	line := []rune(strings.Repeat(" ", graphWidth))
	left, right := []rune(v.left), []rune(v.right)
	copy(line[margin:], left)
	copy(line[max(len(line)-len(right), margin+len(left)+1):], right)
	if at := margin + axis; axis > len(left) && at < len(line)-len(right)-1 {
		line[at] = '0'
	}
	return string(line)
}
