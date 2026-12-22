package main

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// examples holds what to answer each program in examples/, and what it prints.
var examples = map[string]struct{ answers, out string }{
	"savings.pfm": {"2500\n4.5%\n10\n", "56624068785448665562401/40960000000000000000 ≈ 1382.423554\n"},
	"weekday.pfm": {"7\n4\n1776\n", "5\n"},
	"primes.pfm":  {"1000\n", "168\n≈ 144.7648273\n"},
}

func TestExamples(t *testing.T) {
	files, _ := os.ReadDir("examples")
	for _, f := range files {
		c, ok := examples[f.Name()]
		if !ok {
			t.Errorf("examples/%s has no test", f.Name())
			continue
		}
		src, err := os.ReadFile("examples/" + f.Name())
		if err != nil {
			t.Fatal(err)
		}
		if got, err := ask(string(src), c.answers); got != c.out || err != nil {
			t.Errorf("%s: got %q, %v; want %q", f.Name(), got, err, c.out)
		}
	}
}

// ask runs a program, answering its givens from the lines of answers.
func ask(src, answers string) (string, error) {
	var out strings.Builder
	e := newEnv(library)
	e.ask = &asker{in: lines{sc: bufio.NewScanner(strings.NewReader(answers))}}
	err := runIn(e, strings.NewReader(src), &out)
	return out.String(), err
}

// TestAsk reads givens from a pipe, where a wrong answer is an error.
func TestAsk(t *testing.T) {
	for _, c := range []struct{ in, answers, out, err string }{
		{"let n ∈ ℕ\nn + 1", "17\n", "18\n", ""},
		{"let n ∈ ℕ\nlet x ∈ ℝ\nnx", "2\n√2\n", "2√2 ≈ 2.828427125\n", ""},
		{"let n ∈ ℕ", "1/2\n", "", "line 1: 1/2 is not in ℕ"},
		{"let n ∈ ℕ", "2¹⁰\n", "", ""},
		{"let s(n, d) = true if d² > n, false if n/d ∈ ℤ, s(n, d + 1) otherwise\nlet n ∈ ℕ\nfalse if n < 2, s(n, 2) otherwise", "97\n", "true\n", ""},
		{"let n ∈ ℕ", "", "", "line 1: no value was given for n"},
		{"let n ∈ ℕ\nn + 1", "\n", "n + 1\n", ""}, // left open
		{"let n = 3\nlet n ∈ ℕ\n2n = 8", "\n", "n = 4\n", ""},
		{"let n ∈ ℕ # how many", "5\n", "", ""},
		{"let n ∈", "", "", "line 1: a given needs a set, like let n ∈ ℕ"},
		{"let n ∈ ℕ + 1", "", "", "line 1: cannot add ℕ"},
		{"let n ∈ 5", "", "", "line 1: 5 is not a set"},
		{"let n ∈ ∅", "", "", "line 1: ∅ has nothing to choose"},
		{"let n ∈ {1, …, 6}\n2n", "3\n", "6\n", ""},
		{"let n ∈ {1, …, 6}", "7\n", "", "line 1: 7 is not in {1, 2, 3, 4, 5, 6}"},
	} {
		out, err := ask(c.in, c.answers)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if out != c.out || !strings.HasPrefix(got, c.err) || (c.err == "") != (err == nil) {
			t.Errorf("%q with %q: got %q, %q; want %q, %q", c.in, c.answers, out, got, c.out, c.err)
		}
	}
}
