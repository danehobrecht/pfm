package main

import (
	"fmt"
	"io"
	"math"
	"math/big"
	"slices"
	"strings"
	"testing"
)

// A testCase is a program, what it prints, and its error. Each err is the first
// line of the error. TestErrorShowsLine checks the rest.
type testCase struct{ in, out, err string }

var cases = slices.Concat(numberCases, answerCases, libraryCases, logicCases)

func TestRun(t *testing.T) {
	for _, c := range slices.Concat(cases, algebraCases, proofCases) {
		var out strings.Builder
		err := run(strings.NewReader(c.in), &out)
		got := ""
		if err != nil {
			got, _, _ = strings.Cut(err.Error(), "\n")
		}
		if out.String() != c.out || got != c.err {
			t.Errorf("%q:\ngot  %q, error %q\nwant %q, error %q", c.in, out.String(), got, c.out, c.err)
		}
	}
}

func TestErrorShowsLine(t *testing.T) {
	err := run(strings.NewReader("1 + 1\n  1 <= 2  \n"), io.Discard)
	want := "line 2: <= is not a symbol; use ≤ or :lessequal:\n    1 <= 2"
	if err == nil || err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}
}

// TestReadBack checks that every answer, typed back in, gives the same value:
// both sides of 1/3 = 0.3̅ exactly, and a decimal after ≈ to 9 figures.
func TestReadBack(t *testing.T) {
	var ins []string
	for _, c := range cases {
		for _, line := range strings.Split(strings.TrimSpace(c.out), "\n") {
			if strings.Contains(line, ", ≈") {
				continue // a set or list with an approximation in it
			}
			if x, _, _ := strings.Cut(line, " ≈ "); x != "" && !strings.HasPrefix(x, "≈") {
				x, _, _ = strings.Cut(x, " = ")
				ins = append(ins, x)
			}
		}
	}
	// Edges: every sign, size, and kind of fraction, then every other form an answer takes.
	tops := []string{"1", "2", "7", "10", "22", "99", "1000", "1000000", "123456789", "9999999999", "10¹²", "10⁴⁰"}
	bottoms := []string{"97", "99", "101", "999", "1024", "3000", "99999", "300000", "3000000", "10⁶", "10¹⁰", "9999999999", "7 × 10²⁰", "2⁵⁰"}
	for n := 1; n <= 40; n++ {
		bottoms = append(bottoms, fmt.Sprint(n))
	}
	for _, a := range tops {
		for _, b := range bottoms {
			ins = append(ins, "("+a+")/("+b+")", "-("+a+")/("+b+")")
		}
	}
	ins = append(ins, "0", "√2", "-√2/3", "√(10⁴¹)", "√3/10²⁰", "5 × ⁷√11/13", "-⁷√11", "∛2/9", "7∜3",
		"π", "-π", "π/7", "-22π/7", "3/(7π)", "π²/e³", "-1/(3πe)", "e¹⁰⁰⁰⁰", "1 + √2", "-1 - √2", "(∛2 - √5)/3", "1 + 2 × ⁵√3 - π", "7π√2/3", "π²√2e³", "-√2/(2π)", "π × ⁵√3", "1/2 + 1/π", "e⁵√2 + 1/(πe)", "2/(3e¹⁰⁰⁰⁰)",
		"1 : 3", "-1 : 3", "0 : 1", "10²⁰ : 3 : 7", "1 = 1", "1 = 2")

	read := func(s string) value {
		v, err := answer(s, newEnv(library))
		if err != nil {
			t.Errorf("%q does not read back: %v", s, err)
		}
		return v
	}
	for _, in := range ins {
		v := read(in)
		if v == nil {
			continue
		}
		exact, near, _ := strings.Cut(show(v), " ≈ ")
		for _, side := range strings.Split(exact, " = ") {
			if w := read(side); w != nil && format(w) != format(v) {
				t.Errorf("%s shows %q, but %q reads back as %s", in, show(v), side, format(w))
			}
		}
		if near != "" {
			x, y := decimal(v), decimal(read(near))
			if gap(x, y).Cmp(new(big.Rat).Mul(pow10(-9), new(big.Rat).Abs(x))) > 0 {
				t.Errorf("%s shows %q, which is too far off", in, show(v))
			}
		}
	}
}

// TestSimple works out every pair of simple numbers with every operation, asks
// every question about the answer, and checks each reply against Go's math.
// pfm may say it cannot tell only when two numbers agree to 9 places.
func TestSimple(t *testing.T) {
	nums := []struct {
		in string
		x  float64
	}{
		{"0", 0}, {"1", 1}, {"2", 2}, {"-3", -3}, {"1/2", 0.5}, {"0.3̅", 1.0 / 3}, {"√2", math.Sqrt2}, {"-√3", -math.Sqrt(3)},
		{"π", math.Pi}, {"e", math.E}, {"1 + √2", 1 + math.Sqrt2}, {"π/2 - √2/3", math.Pi/2 - math.Sqrt2/3}, {"sin 1", math.Sin(1)}, {"ln 2", math.Ln2},
	}
	same := func(x, y float64) bool { return math.Abs(x-y) < 1e-9 }
	check := func(in string, got value, err error, want, close bool) {
		if err != nil && close && strings.HasPrefix(err.Error(), "cannot tell") {
			return
		}
		if err != nil || got != value(want) {
			t.Errorf("%s: got %v, %v; want %v", in, got, err, want)
		}
	}
	e := newEnv(library)
	for _, a := range nums {
		for _, b := range nums {
			for op, x := range map[string]float64{"+": a.x + b.x, "-": a.x - b.x, "×": a.x * b.x, "÷": a.x / b.x} {
				in := "(" + a.in + ") " + op + " (" + b.in + ")"
				v, err := answer(in, e)
				if op == "÷" && b.x == 0 {
					if err == nil {
						t.Errorf("%s: got %s; want an error", in, format(v))
					}
					continue
				}
				if err != nil {
					t.Errorf("%s: %v", in, err)
					continue
				}
				if y, _ := decimal(v).Float64(); !same(x, y) {
					t.Errorf("%s: got %s; want %v", in, format(v), x)
				}
				for _, c := range nums {
					w, _ := answer(c.in, e)
					close := same(x, c.x)
					unsure := close && (isApprox(v) || isApprox(w))
					for op, want := range map[string]bool{
						"=": close, "≠": !close, "<": !close && x < c.x, ">": !close && x > c.x, "≤": close || x < c.x, "≥": close || x > c.x,
					} {
						got, err := compare(op, v, w)
						check(in+" "+op+" "+c.in, got, err, want, unsure)
					}
				}
				n := math.Round(x)
				whole := same(x, n)
				for set, want := range map[string]bool{
					"ℝ": true, "ℤ": whole, "ℕ": whole && n > 0, "ℙ": whole && (n == 2 || n == 3 || n == 5 || n == 7),
				} {
					got, err := member(v, numbers(set))
					check(in+" ∈ "+set, got, err, want, whole && isApprox(v))
				}
			}
		}
	}
}

// TestDigits loses more and more digits of ln 2, and checks that those shown are right.
func TestDigits(t *testing.T) {
	ln2 := ratOf(ln2F)
	for k := 0; k <= 40; k++ {
		for d := int64(1); d <= 13; d++ {
			in := fmt.Sprintf("((10%s + ln 2) - 10%s)/%d", sup(k), sup(k), d)
			v, err := answer(in, newEnv(library))
			if err != nil {
				if k < 29 || err != errLost {
					t.Errorf("%s: %v", in, err)
				}
				continue
			}
			right := false
			for n := 1; n <= 10; n++ {
				s, _ := decimalString(new(big.Rat).Quo(ln2, big.NewRat(d, 1)), n)
				right = right || show(v) == "≈ "+s
			}
			if !right {
				t.Errorf("%s shows %s", in, show(v))
			}
		}
	}
}

// TestLibrary checks that every library formula has a case above,
// and that none takes the name of a builtin or a constant.
// Two library files with the same name fail when pfm starts.
func TestLibrary(t *testing.T) {
	if len(library.funcs) == 0 {
		t.Error("no library formulas")
	}
	for name := range library.funcs {
		if !slices.ContainsFunc(cases, func(c testCase) bool { return strings.HasPrefix(c.in, name+"(") }) {
			t.Errorf("library formula %s has no case", name)
		}
		if builtins[name] != nil || constants[name] != nil {
			t.Errorf("library formula %s takes a name pfm already has", name)
		}
	}
}

// TestNames checks that no two symbols share a name, that no two builtins do, and that no builtin has a reserved word.
func TestNames(t *testing.T) {
	var names []string
	for _, s := range symbols {
		names = append(names, strings.Fields(s.names)...)
	}
	for _, f := range fills {
		names = append(names, f.names...)
	}
	slices.Sort(names)
	for i, name := range names[1:] {
		if name == names[i] {
			t.Errorf("two symbols are named %s", name)
		}
	}
	for _, b := range builtins {
		for _, name := range b.names {
			if builtins[name] != b || reserved[name] {
				t.Errorf("the builtin name %s is taken", name)
			}
		}
	}
}

// FuzzRun checks that no input crashes pfm, and that every error names its line.
func FuzzRun(f *testing.F) {
	for _, c := range slices.Concat(cases, algebraCases, proofCases) {
		f.Add(c.in)
	}
	f.Fuzz(func(t *testing.T, in string) {
		err := run(strings.NewReader(in), io.Discard)
		if err != nil && !strings.HasPrefix(err.Error(), "line ") {
			t.Errorf("%q: error without a line number: %v", in, err)
		}
	})
}
