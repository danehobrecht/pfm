package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// Each err is the first line of the error. TestErrorShowsLine checks the rest.
var cases = []struct{ in, out, err string }{
	// Numbers and arithmetic
	{"3 + 4 × 2", "11\n", ""},
	{"7 ÷ 2", "7/2\n", ""},
	{"1/3 + 1/6", "1/2\n", ""},
	{"8/2", "4\n", ""},
	{"2 * 3", "6\n", ""},
	{"2-3-4", "-5\n", ""},
	{"8÷2÷2", "2\n", ""},
	{"5 − 2", "3\n", ""},
	{"−7 ÷ 2", "-7/2\n", ""},
	{"--3", "3\n", ""},
	{"+3", "3\n", ""},
	{"1 + + 2", "3\n", ""},
	{"2 × -3", "-6\n", ""},
	{"(1 + 2) × 3", "9\n", ""},

	// Exponents
	{"2³", "8\n", ""},
	{"-3²", "-9\n", ""},
	{"(-3)²", "9\n", ""},
	{"2¹⁰", "1024\n", ""},
	{"2⁻¹", "1/2\n", ""},
	{"(2/3)⁻²", "9/4\n", ""},
	{"0⁰", "1\n", ""},
	{"0⁻¹", "", "line 1: cannot divide by zero"},
	{"2² ³", "", "line 1: write one exponent, like 2²³, or use parentheses, like (2²)³"},
	{"2⁻", "", "line 1: ⁻ must be followed by superscript digits, like ⁻¹"},

	// Size limit
	{"2⁹⁹⁹⁹⁹⁹⁹", "", "line 1: result too large"},
	{"let a = 2⁵⁰⁰⁰⁰⁰\na × a", "", "line 2: result too large"},

	// Comparisons
	{"5 ≥ 3", "true\n", ""},
	{"5 ≥ 3 + 1", "true\n", ""},
	{"1 ≠ 1", "false\n", ""},
	{"1/2 = 2/4", "true\n", ""},
	{"true = true", "true\n", ""},
	{"1 < 2 < 3", "", "line 1: comparisons do not chain; compare two things at a time"},
	{"1 = true", "", "line 1: cannot compare 1 and true"},
	{"(5 ≥ 3) + 1", "", "line 1: cannot add true"},
	{"-(1 < 2)", "", "line 1: cannot negate true"},
	{"+(1 < 2)", "", "line 1: cannot put + before true"},
	{"(1 < 2)²", "", "line 1: cannot raise true to a power"},

	// Names
	{"let x = 4\nx² + 1\nx = 5", "17\nfalse\n", ""},
	{"let x = 1 = 1\nx", "true\n", ""},
	{"let π = 3\nπ × 2", "6\n", ""},
	{"let x2 = 5\nx2", "5\n", ""},
	{"x + 1", "", "line 1: x is not defined (use let x = ...)"},
	{"let x = 1\nlet x = 2", "", "line 2: x is already defined"},
	{"let let = 1", "", "line 1: let is a reserved word"},
	{"let if = 1", "", "line 1: if is a reserved word"},
	{"let = 1", "", "line 1: let needs a name, like let x = 4"},
	{"let x 1", "", "line 1: let needs =, like let x = 4"},
	{"let x =", "", "line 1: = needs something after it"},
	{"1 let", "", "line 1: let must start the line"},
	{"1 if 2", "", "line 1: if is not supported yet"},

	// Lines and spaces
	{"\uFEFF1 + 1\r\n\r\n2 + 2  \r\n", "2\n4\n", ""},
	{"1\u00a0+\u200b1", "2\n", ""},
	{"1 + 1\n\n1 ÷ 0", "2\n", "line 3: cannot divide by zero"},
	{"1 + \xff", "", "line 1: this line has characters that are not valid text; save the file as UTF-8"},

	// Missing and extra pieces
	{"3 +", "", "line 1: + needs something after it"},
	{"× 3", "", "line 1: × needs something before it"},
	{"2 3", "", "line 1: put a symbol like + or × between 2 and 3"},
	{"(2)(3)", "", "line 1: put a symbol like + or × between ) and ("},
	{")", "", "line 1: ) has no matching ("},
	{"1 + 2)", "", "line 1: ) has no matching ("},
	{"()", "", "line 1: () has nothing inside"},
	{"(1 + )", "", "line 1: + needs something after it"},
	{"(1 + 2", "", "line 1: ( has no matching )"},
	{"(1 + 2 3", "", "line 1: put a symbol like + or × between 2 and 3"},

	// Shortcodes
	{"10 :times: 3 / 4", "15/2\n", ""},
	{"1 :lessthan: 2", "true\n", ""},
	{"3 :greaterthan: 2", "true\n", ""},
	{"1 :notequal: 2", "true\n", ""},
	{"5 :lessequal: 7", "true\n", ""},
	{"5 :greaterequal: 7", "false\n", ""},
	{"2:squared:", "4\n", ""},
	{"2:cubed:", "8\n", ""},
	{"2:squared::squared:", "4194304\n", ""},
	{"2:power10:", "1024\n", ""},
	{"2:power-1:", "1/2\n", ""},
	{"let x = 2\nlet y = 3\nx:times:y", "6\n", ""},
	{"1 :lesthan: 2", "", "line 1: :lesthan: is not a known symbol; did you mean :lessthan:?"},
	{"1 :lessequals: 2", "", "line 1: :lessequals: is not a known symbol; did you mean :lessequal:?"},
	{"1 :foo: 2", "", "line 1: :foo: is not a known symbol"},
	{"2:power01:", "", "line 1: :power01: is not a known symbol; write powers like :power2: or :power-1:"},
	{"2:power:", "", "line 1: :power: is not a known symbol; write powers like :power2: or :power-1:"},
	{"3 :: 4", "", "line 1: a colon must start a symbol name, like :times:"},
	{"3 : 4", "", "line 1: a colon must start a symbol name, like :times:"},

	// Keyboard habits and other mistakes
	{"1 <= 2", "", "line 1: <= is not a symbol; use ≤ or :lessequal:"},
	{"1 >= 2", "", "line 1: >= is not a symbol; use ≥ or :greaterequal:"},
	{"1 != 2", "", "line 1: != is not a symbol; use ≠ or :notequal:"},
	{"1 == 2", "", "line 1: == is not a symbol; use ="},
	{"2^3", "", "line 1: ^ is not a symbol; use a superscript like ² or :power2:"},
	{"2**3", "", "line 1: ** is not a symbol; use a superscript like ² or :power2:"},
	{"1.25", "", "line 1: decimals are not supported yet; 1.25 is 5/4"},
	{".5", "", "line 1: decimals are not supported yet; .5 is 1/2"},
	{"2.", "", "line 1: decimals are not supported yet; use a fraction like 3/2"},
	{"3 x 4", "", "line 1: x is not defined; for times, use * or ×"},
	{"let x = 1\n2x", "", "line 2: put × between 2 and x"},
	{"2(3)", "", "line 1: put × between 2 and ("},
	{"let x = 2\nx(3)", "", "line 2: x is a number, not a function; for times, write x × (...)"},
	{"f(3)", "", "line 1: functions are not supported yet"},
	{"2ⁿ", "", "line 1: ⁿ is not a symbol pfm knows"},
	{"1 % 2", "", "line 1: % is not a symbol pfm knows"},
}

func TestRun(t *testing.T) {
	for _, c := range cases {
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

// examples holds the expected output of each runnable file in examples/.
var examples = map[string]string{
	"example_1.pfm": "11\n7/2\n1/2\n8\ntrue\n17\nfalse\n15/2\ntrue\n6\n-7/2\n",
	"example_2.pfm": "true\n32768\n",
}

func TestExamples(t *testing.T) {
	for file, want := range examples {
		in, err := os.Open("examples/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		err = run(in, &out)
		in.Close()
		if err != nil {
			t.Errorf("%s: %v", file, err)
		}
		if out.String() != want {
			t.Errorf("%s: got\n%s\nwant\n%s", file, out.String(), want)
		}
	}
}

// FuzzRun checks that no input crashes pfm, and that every error names its line.
func FuzzRun(f *testing.F) {
	for _, c := range cases {
		f.Add(c.in)
	}
	f.Fuzz(func(t *testing.T, in string) {
		err := run(strings.NewReader(in), io.Discard)
		if err != nil && !strings.HasPrefix(err.Error(), "line ") {
			t.Errorf("%q: error without a line number: %v", in, err)
		}
	})
}
