package main

import (
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestProver gives the prover statements that are true for n = 1, most of them false after that:
// theorems with a symbol or two changed. It must prove none that fails for some n up to 80.
// PROVER=30000 tries that many in each part, not 200.
func TestProver(t *testing.T) {
	var theorems [][]rune
	for _, c := range proofCases {
		if s, ok := strings.CutPrefix(c.in, "∀n ∈ ℕ, "); ok && !strings.Contains(s, "\n") {
			theorems = append(theorems, []rune(s))
		}
	}
	tries, _ := strconv.Atoi(os.Getenv("PROVER"))
	for part := range 8 {
		t.Run(strconv.Itoa(part), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewSource(int64(part)))
			proved := 0
			for range max(tries, 200) {
				s := changed(r, theorems[r.Intn(len(theorems))])
				if !holds(s, 1) || !provable(s) {
					continue
				}
				proved++
				if !holds(s, 80) {
					t.Errorf("pfm proves what is false: %s", s)
				}
			}
			if proved < 3 {
				t.Errorf("only %d statements were proved, too few to test the prover", proved)
			}
		})
	}
}

// changed returns a statement with one or two of its symbols changed for others like them.
func changed(r *rand.Rand, theorem []rune) string {
	s := slices.Clone(theorem)
	for range 1 + r.Intn(2) {
		i := r.Intn(len(s))
		for _, set := range []string{"0123", "+-×/", "nk1", "²³ⁿᵏ⁰", "ΣΠ", "=∣", "₀₁₂"} {
			if strings.ContainsRune(set, s[i]) {
				s[i] = []rune(set)[r.Intn(len([]rune(set)))]
				break
			}
		}
	}
	return string(s)
}

// holds reports whether a statement is true for n from 1 to last, by working out each one.
func holds(s string, last int) bool {
	v, err := answer(fmt.Sprintf("∀n ∈ {1, …, %d}, %s", last, s), newEnv(library))
	return err == nil && v == true
}

// provable reports whether the prover, on its own, takes a statement as proved.
func provable(s string) bool {
	toks, err := lex("∀n ∈ ℕ, " + s)
	if err != nil {
		return false
	}
	e := newEnv(library)
	n, err := (&parser{toks: toks, env: e}).line()
	return err == nil && n.isInduction() && (&prover{c: newCalc(e), n: "n"}).holds(n.kids[1])
}

// TestAlgebra multiplies out, factors, solves, and takes the slope of random polynomials, and checks
// each answer with numbers in place of x.
func TestAlgebra(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(1))
	e := newEnv(library)
	do := func(in string) string {
		var out strings.Builder
		if err := runIn(e, strings.NewReader(in), &out); err != nil {
			t.Errorf("%s: %v", in, err)
		}
		return strings.TrimSpace(out.String())
	}
	for range 100 {
		a, b, c, d := 1+r.Intn(9), r.Intn(19)-9, 1+r.Intn(9), r.Intn(19)-9
		in := fmt.Sprintf("(%dx + (%d))(x² + %dx + (%d))/%d", a, b, c, d, 1+r.Intn(4))
		full, x := do(in), r.Intn(99)-49
		factors := do("factor(" + in + ")")
		for _, form := range []string{full, factors} {
			if got := do(fmt.Sprintf("let g(x) = %s\nlet h(x) = %s\ng(%d) = h(%d)", in, form, x, x)); got != "true" {
				t.Errorf("%s is not %s", in, form)
			}
		}
		roots := do(in + " = 0")
		if _, one, ok := strings.Cut(roots, "x = "); ok {
			one, _, _ = strings.Cut(one, " = ")
			roots = "x ∈ {" + one + "}"
		}
		if got := do(fmt.Sprintf("let g(x) = %s\n∀%s, g(x) = 0", in, roots)); got != "true" {
			t.Errorf("%s = 0 is not %s", in, roots)
		}
		// The slope of a cubic is (8g(x + 1/2) - 8g(x - 1/2) - g(x + 1) + g(x - 1))/6 exactly.
		slope := fmt.Sprintf("let x = %d\ng'(x) = (8g(x + 1/2) - 8g(x - 1/2) - g(x + 1) + g(x - 1))/6", x)
		if got := do(slope); got != "true" {
			t.Errorf("the slope of %s is wrong at %d", in, x)
		}
		e = newEnv(library)
	}
}
