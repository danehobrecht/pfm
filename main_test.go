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
	{"7 ÷ 2", "7/2 = 3.5\n", ""},
	{"1/3 + 1/6", "1/2 = 0.5\n", ""},
	{"8/2", "4\n", ""},
	{"2 * 3", "6\n", ""},
	{"2-3-4", "-5\n", ""},
	{"8÷2÷2", "2\n", ""},
	{"5 − 2", "3\n", ""},
	{"−7 ÷ 2", "-7/2 = -3.5\n", ""},
	{"+3", "3\n", ""},
	{"5 - (-3)", "8\n", ""},
	{"-3 × 2", "-6\n", ""},
	{"--3", "", "line 1: put -3 in parentheses: (-3)"},
	{"5 - -3", "", "line 1: put -3 in parentheses: (-3)"},
	{"2 × -3", "", "line 1: put -3 in parentheses: (-3)"},
	{"1 + + 2", "", "line 1: put +2 in parentheses: (+2)"},
	{"2 × -x", "", "line 1: put the negative in parentheses, like 5 - (-3)"},
	{"(1 + 2) × 3", "9\n", ""},

	// Exponents
	{"2³", "8\n", ""},
	{"-3²", "-9\n", ""},
	{"(-3)²", "9\n", ""},
	{"2¹⁰", "1024\n", ""},
	{"2⁻¹", "1/2 = 0.5\n", ""},
	{"(2/3)⁻²", "9/4 = 2.25\n", ""},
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
	{"10 :times: 3 / 4", "15/2 = 7.5\n", ""},
	{"1 :lessthan: 2", "true\n", ""},
	{"3 :greaterthan: 2", "true\n", ""},
	{"1 :notequal: 2", "true\n", ""},
	{"5 :lessequal: 7", "true\n", ""},
	{"5 :greaterequal: 7", "false\n", ""},
	{"2:squared:", "4\n", ""},
	{"2:cubed:", "8\n", ""},
	{"2:squared::squared:", "4194304\n", ""},
	{"2:power10:", "1024\n", ""},
	{"2:power-1:", "1/2 = 0.5\n", ""},
	{"let x = 2\nlet y = 3\nx:times:y", "6\n", ""},
	{"let :pi: = 22/7\n2 × π", "44/7 ≈ 6.285714286\n", ""},
	{"let :Delta: = 3\nΔ²", "9\n", ""},
	{"let :theta: = 1\n:theta: + 1", "2\n", ""},
	{"1 :Foo: 2", "", "line 1: :Foo: is not a known symbol; for a ratio, put spaces around each colon, like a : b"},
	{"1 + :omega", "", "line 1: + needs something after it"},
	{"let :omgea: = 1", "", "line 1: :omgea: is not a known symbol; did you mean :omega:?"},
	{"1 :lesthan: 2", "", "line 1: :lesthan: is not a known symbol; did you mean :lessthan:?"},
	{"1 :lessequals: 2", "", "line 1: :lessequals: is not a known symbol; did you mean :lessequal:?"},
	{"2:power01:", "", "line 1: :power01: is not a known symbol; write powers like :power2: or :power-1:"},
	{"2:power:", "", "line 1: :power: is not a known symbol; write powers like :power2: or :power-1:"},
	{"1 :foo: 2", "", "line 1: :foo: is not a known symbol; for a ratio, put spaces around each colon, like a : b"},
	{"3 :: 4", "", "line 1: : needs something after it"},
	{"2:base:", "", "line 1: :base: is not a known symbol; write bases like :base2: or :base16:"},

	// Keyboard habits and other mistakes
	{"1 <= 2", "", "line 1: <= is not a symbol; use ≤ or :lessequal:"},
	{"1 >= 2", "", "line 1: >= is not a symbol; use ≥ or :greaterequal:"},
	{"1 != 2", "", "line 1: != is not a symbol; use ≠ or :notequal:"},
	{"1 == 2", "", "line 1: == is not a symbol; use ="},
	{"2^3", "", "line 1: ^ is not a symbol; use a superscript like ² or :power2:"},
	{"2**3", "", "line 1: ** is not a symbol; use a superscript like ² or :power2:"},
	{"3 x 4", "", "line 1: x is not defined; for times, use * or ×"},
	{"let x = 1\n2x", "", "line 2: put × between 2 and x"},
	{"2(3)", "", "line 1: put × between 2 and ("},
	{"let x = 2\nx(3)", "", "line 2: x is a number, not a function; for times, write x × (...)"},
	{"f(3)", "", "line 1: functions are not supported yet"},
	{"2ⁿ", "", "line 1: ⁿ is not a symbol pfm knows"},
	{"1 % 2", "", "line 1: put a symbol like + or × between % and 2"},

	// Fractions of a quantity and percents
	{"3/4 of 20", "15\n", ""},
	{"50% of 80", "40\n", ""},
	{"25%", "1/4 = 0.25\n", ""},
	{"1 + 10%", "11/10 = 1.1\n", ""},
	{"of 20", "", "line 1: of needs a number before it, like 3/4 of 20"},
	{"3/4 of", "", "line 1: of needs something after it"},
	{"true%", "", "line 1: cannot take a percent of true"},

	// Ratios
	{"6 : 8", "3 : 4\n", ""},
	{"1/2 : 3/4", "2 : 3\n", ""},
	{"2 : 4 : 6", "1 : 2 : 3\n", ""},
	{"-2 : -4", "1 : 2\n", ""},
	{"3 : 4 = 6 : 8", "true\n", ""},
	{"1 : 2 ≠ 1 : 3", "true\n", ""},
	{"let r = 6 : 8\nr", "3 : 4\n", ""},
	{"0 : 0", "", "line 1: a ratio needs a term that is not zero"},
	{"1 : 2 < 1 : 3", "", "line 1: cannot compare 1 : 2 and 1 : 3"},
	{"(1 : 2) + 1", "", "line 1: cannot add 1 : 2"},
	{"√2 : 1", "", "line 1: a ratio needs whole numbers or fractions, not √2"},

	// Decimals
	{"1.25", "5/4 = 1.25\n", ""},
	{".5", "1/2 = 0.5\n", ""},
	{"0.1 + 0.2 = 0.3", "true\n", ""},
	{"0.3\u0305", "1/3 ≈ 0.3333333333\n", ""},
	{"0.16:repeat:", "1/6 ≈ 0.1666666667\n", ""},
	{"0.1:repeat:6:repeat:", "16/99 ≈ 0.1616161616\n", ""},
	{"0.9:repeat:", "1\n", ""},
	{"2.", "", "line 1: a point needs digits after it, like 3.0"},
	{"0.1:repeat:6", "", "line 1: only the last digits after the point can repeat, like 0.16̅"},
	{"3:repeat:", "", "line 1: a repeat bar goes over the last digits after the point, like 0.16̅"},

	// Radicals
	{"√9", "3\n", ""},
	{"√8", "2√2 ≈ 2.828427125\n", ""},
	{"√(1/3)", "√3/3 ≈ 0.5773502692\n", ""},
	{"∛(-8)", "-2\n", ""},
	{"∛16", "2∛2 ≈ 2.5198421\n", ""},
	{"∜4", "√2 ≈ 1.414213562\n", ""},
	{"⁵√32", "2\n", ""},
	{"⁵√64", "2 × ⁵√2 ≈ 2.29739671\n", ""},
	{"2√3", "2√3 ≈ 3.464101615\n", ""},
	{"2√3 × √3", "6\n", ""},
	{"√2 + √2", "2√2 ≈ 2.828427125\n", ""},
	{"√8 - √2", "√2 ≈ 1.414213562\n", ""},
	{"√2 - √2", "0\n", ""},
	{"√12 ÷ √3", "2\n", ""},
	{"1/√2", "√2/2 ≈ 0.7071067812\n", ""},
	{"(√2)³", "2√2 ≈ 2.828427125\n", ""},
	{"(√2)⁻²", "1/2 = 0.5\n", ""},
	{"√2²", "2\n", ""},
	{"√(√2)", "∜2 ≈ 1.189207115\n", ""},
	{"√2 × ∛2", "⁶√32 ≈ 1.781797436\n", ""},
	{"-√8/4", "-√2/2 ≈ -0.7071067812\n", ""},
	{"let r = √2\nr × r", "2\n", ""},
	{"√2 < 3/2", "true\n", ""},
	{"-√2 < -√3", "false\n", ""},
	{"√2 = 2/√2", "true\n", ""},
	{"√2 ≠ ∛2", "true\n", ""},
	{":squareroot:2 :times: :cuberoot:8 :times: :fourthroot:16", "4√2 ≈ 5.656854249\n", ""},
	{"1 + √2", "≈ 2.414213562\n", ""},
	{"√(-4)", "", "line 1: -4 has no real square root"},
	{"√-4", "", "line 1: put -4 in parentheses: (-4)"},
	{"√true", "", "line 1: cannot take the square root of true"},
	{"√", "", "line 1: √ needs something after it"},
	{"¹√2", "", "line 1: the small number before √ must be from 2 to 100"},
	{"√2√2", "", "line 1: put a symbol like + or × between 2 and √"},
	{"√(2³⁰⁰⁰⁰ + 1)", "≈ 2.81796088 × 10⁴⁵¹⁵\n", ""},

	// Sets of numbers
	{"5 ∈ ℕ", "true\n", ""},
	{"0 ∈ ℕ", "false\n", ""},
	{"-3 ∈ ℤ", "true\n", ""},
	{"1/2 ∈ ℤ", "false\n", ""},
	{"1/2 ∈ ℚ", "true\n", ""},
	{"0.3:repeat: ∈ ℚ", "true\n", ""},
	{"√2 ∈ ℚ", "false\n", ""},
	{"√2 ∈ ℝ", "true\n", ""},
	{"√4 ∈ ℕ", "true\n", ""},
	{"√2 ∉ ℚ", "true\n", ""},
	{"2 :in: :naturals:", "true\n", ""},
	{"2 :notin: :integers:", "false\n", ""},
	{"2 :in: :rationals:", "true\n", ""},
	{"2 :in: :reals:", "true\n", ""},
	{"2 ∈ 3", "", "line 1: ∈ needs a set after it: ℕ, ℤ, ℚ, or ℝ"},
	{"ℕ", "", "line 1: ℕ is a set; use it after ∈, like 5 ∈ ℕ"},
	{"true ∈ ℝ", "", "line 1: true is not a number"},
	{"1 ∈ ℕ ∈ ℕ", "", "line 1: comparisons do not chain; compare two things at a time"},

	// Decimals with each answer
	{"3/2", "3/2 = 1.5\n", ""},
	{"1/3", "1/3 ≈ 0.3333333333\n", ""},
	{"-1/3", "-1/3 ≈ -0.3333333333\n", ""},
	{"2/3", "2/3 ≈ 0.6666666667\n", ""},
	{"√4", "2\n", ""},
	{"2¹⁰⁰", "1267650600228229401496703205376\n", ""},
	{"1/2⁵⁰", "1/1125899906842624 ≈ 8.881784197 × 10⁻¹⁶\n", ""},
	{"10¹⁰ + 1/2", "20000000001/2 ≈ 1 × 10¹⁰\n", ""},
	{"1/10⁶", "1/1000000 = 1 × 10⁻⁶\n", ""},
	{"99999999999/10", "99999999999/10 ≈ 1 × 10¹⁰\n", ""},
	{"3.2 × 10⁴", "32000\n", ""},

	// Approximations, for numbers with no exact form
	{"1 + √2", "≈ 2.414213562\n", ""},
	{"√2 + √3", "≈ 3.14626437\n", ""},
	{"¹⁰⁰√2 × ⁹⁹√2", "≈ 1.014030475\n", ""},
	{"let y = 1 + √2\ny²", "≈ 5.828427125\n", ""},
	{"let y = 1 + √2\ny × 0", "≈ 0\n", ""},
	{"let y = 1 + √2\n√y", "≈ 1.553773974\n", ""},
	{"let y = 1 + √2\n-y", "≈ -2.414213562\n", ""},
	{"let y = 1 + √2\ny > 2", "true\n", ""},
	{"let y = 1 + √2\ny ∈ ℝ", "true\n", ""},
	{"let y = 1 + √2\ny = 2", "", "line 2: cannot tell whether ≈ 2.414213562 and 2 are equal, since one is approximate"},
	{"let y = 1 + √2\ny ∈ ℚ", "", "line 2: cannot tell whether ≈ 2.414213562 is in ℚ"},
	{"let y = 1 + √2\ny ÷ 0", "", "line 2: cannot divide by zero"},
	{"let y = 1 + √2\n√(-y)", "", "line 2: ≈ -2.414213562 has no real square root"},
	{"let y = 1 + √2\ny : 1", "", "line 2: a ratio needs whole numbers or fractions, not ≈ 2.414213562"},
	{"≈ 1/3", "", "line 1: ≈ is not supported yet; pfm shows the decimal with each answer, like 1/3 ≈ 0.3333333333"},
	{"1 ≈ 2", "", "line 1: ≈ is not supported yet; pfm shows the decimal with each answer, like 1/3 ≈ 0.3333333333"},

	// Number bases
	{"1011:base2:", "11\n", ""},
	{"17:base8:", "15\n", ""},
	{"1F:base16:", "31\n", ""},
	{"FF₁₆ + 1", "256\n", ""},
	{"0.1₂", "1/2 = 0.5\n", ""},
	{"101₁₀", "101\n", ""},
	{"12₂", "", "line 1: 2 is not a digit in base 2"},
	{"1₁", "", "line 1: a base must be from 2 to 36"},
	{"1.₂", "", "line 1: a point needs digits on both sides, like 0.1₂"},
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

func TestPrompt(t *testing.T) {
	var out strings.Builder
	prompt(strings.NewReader("let x = 2\nx + 1\n1 <= 2\n\nx\n"), &out)
	want := "pfm> pfm> 3\npfm> <= is not a symbol; use ≤ or :lessequal:\npfm> pfm> 2\npfm> \n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// examples holds the expected output of each runnable file in examples/.
var examples = map[string]string{
	"example_1.pfm": "11\n7/2 = 3.5\n1/2 = 0.5\n8\ntrue\n17\nfalse\n15/2 = 7.5\ntrue\n6\n-7/2 = -3.5\n",
	"example_2.pfm": "true\n32768\n",
	"example_4.pfm": "8\n15\n40\n3 : 4\n5/4 = 1.25\n1/6 ≈ 0.1666666667\n2√2 ≈ 2.828427125\n√3/3 ≈ 0.5773502692\nfalse\n≈ 3.14626437\n1/7 ≈ 0.1428571429\n11\n",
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
