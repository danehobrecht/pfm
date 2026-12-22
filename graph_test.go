package main

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

// TestGraph checks each graph against Go's math: every dot is on the curve,
// or on the line up or down beside it, and every point in view has a dot.
func TestGraph(t *testing.T) {
	for in, f := range map[string]func(x float64) float64{
		"x² - 2":                     func(x float64) float64 { return x*x - 2 },
		"x³/10 - x":                  func(x float64) float64 { return x*x*x/10 - x },
		"sin x":                      math.Sin,
		"tan x":                      math.Tan,
		"1/x":                        func(x float64) float64 { return 1 / x },
		"1/(x - 1/7)²":               func(x float64) float64 { return 1 / ((x - 1.0/7) * (x - 1.0/7)) },
		"√x":                         math.Sqrt,
		"ln x":                       math.Log,
		"⌊x⌋":                        math.Floor,
		"|x|":                        math.Abs,
		"(1 if x > 0, -1 otherwise)": func(x float64) float64 { return math.Copysign(1, x-1e-12) },
		"10⁹x":                       func(x float64) float64 { return 1e9 * x },
		"0x + 3":                     func(float64) float64 { return 3 },
	} {
		_, v := plot(t, in)
		at := func(col int) float64 { return -5 + 10*(float64(col)-0.5)/float64(2*(len(v.dots[0])-1)) }
		row := func(y float64) float64 { return 1.5 + (v.top-y)/(v.top-v.bottom)*float64(v.high()) }
		for col := range 2 * len(v.dots[0]) {
			// The least and the most the curve is, from a little before this column to a little after.
			least, most := math.Inf(1), math.Inf(-1)
			for i := -300; i <= 300; i++ {
				if y := row(f(at(col) + float64(i)*0.15/300)); !math.IsNaN(y) {
					least, most = min(least, y), max(most, y)
				}
			}
			for y := range 4 * len(v.dots) {
				if v.has(col, y) && (float64(y) < least-1 || float64(y) > most+1) {
					t.Errorf("y = %s has a dot at x = %.2f, %d down, where the curve is from %.1f to %.1f", in, at(col), y, least, most)
				}
			}
			if y := int(math.Round(row(f(at(col))))); y >= 1 && y < 4*len(v.dots)-1 && at(col) > -5 && at(col) < 5 &&
				!v.has(col, y-1) && !v.has(col, y) && !v.has(col, y+1) {
				t.Errorf("y = %s has no dot at x = %.2f", in, at(col))
			}
		}
	}
}

func (v view) has(x, y int) bool {
	w := v
	w.dots = [][]rune{make([]rune, len(v.dots[0]))}
	w.dot(x, y%4)
	return v.dots[y/4][x/2]&w.dots[0][x/2] != 0
}

// plot works out the graph of y = in.
func plot(t *testing.T, in string) (string, view) {
	t.Helper()
	toks, err := lex(in)
	if err != nil {
		t.Fatal(err)
	}
	p := &parser{toks: toks, env: newEnv(library)}
	body, err := p.with([]string{"x"}, p.cases)
	if err != nil {
		t.Fatal(err)
	}
	g := &graph{c: newCalc(p.env).scope(), body: body, lo: big.NewRat(-5, 1), hi: big.NewRat(5, 1)}
	v, err := g.view()
	if err != nil {
		t.Fatal(err)
	}
	return v.String(), v
}

// TestGraphWidth checks that no line of a graph is wider than it may be, even on a phone.
func TestGraphWidth(t *testing.T) {
	defer func(w int) { graphWidth = w }(graphWidth)
	for _, graphWidth = range []int{24, 33, 64} {
		for _, in := range []string{"y = x²", "y = 10⁹x, -100000 ≤ x ≤ 1/3", "y = sin x, -2π ≤ x ≤ 2π", "y = x/10²⁰"} {
			s, err := statement(in, newEnv(library))
			if err != nil {
				t.Errorf("%s: %v", in, err)
			}
			for _, l := range strings.Split(s, "\n") {
				if wide(l) > graphWidth {
					t.Errorf("%s: %q is wider than %d", in, l, graphWidth)
				}
			}
		}
	}
}
