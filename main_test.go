package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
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
	{"1 < 2 < 3", "true\n", ""},
	{"1 = true", "", "line 1: cannot compare 1 and true"},
	{"(5 ≥ 3) + 1", "", "line 1: cannot add true"},
	{"-(1 < 2)", "", "line 1: cannot negate true"},
	{"+(1 < 2)", "", "line 1: cannot put + before true"},
	{"(1 < 2)²", "", "line 1: cannot raise true to a power"},

	// Names
	{"let x = 4\nx² + 1\nx = 5", "17\nfalse\n", ""},
	{"let x = 1 = 1\nx", "true\n", ""},
	{"let π = 3", "", "line 1: π is built in"},
	{"let x2 = 5", "", "line 1: x2 is not a name; a name is letters only, like f or fib"},
	{"let f1(y) = 8y", "", "line 1: f1 is not a name; a name is letters only, like f or fib"},
	{"let ab = 5", "", "line 1: a variable is one letter, as in math, so ab cannot be one"},
	{"x + 1", "", "line 1: x is not defined (use let x = ...)"},
	{"let x = 1\nlet x = 2\nx", "2\n", ""},
	{"let let = 1", "", "line 1: let is a reserved word"},
	{"let if = 1", "", "line 1: if is a reserved word"},
	{"let = 1", "", "line 1: let needs a name, like let x = 4"},
	{"let x 1", "", "line 1: let needs =, like let x = 4"},
	{"let x =", "", "line 1: = needs something after it"},
	{"1 let", "", "line 1: let must start the line"},
	{"1 if 2", "", "line 1: if needs a condition that is true or false, not 2"},

	// Lines and spaces
	{"\uFEFF1 + 1\r\n\r\n2 + 2  \r\n", "2\n4\n", ""},
	{"1\u00a0+\u200b1", "2\n", ""},
	{"1 + 1\n\n1 ÷ 0", "2\n", "line 3: cannot divide by zero"},
	{"1 + \xff", "", "line 1: this line has characters that are not valid text; save the file as UTF-8"},

	// Missing and extra pieces
	{"3 +", "", "line 1: + needs something after it"},
	{"× 3", "", "line 1: × needs something before it"},
	{"2 3", "", "line 1: put a symbol like + or × between 2 and 3"},
	{"(2)3", "", "line 1: put a symbol like + or × between ) and 3"},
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
	{"let :pi: = 22/7", "", "line 1: π is built in"},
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
	{"?", "", "line 1: ? works alone at the pfm> prompt, for help"},
	{"2 + ?", "", "line 1: ? works alone at the pfm> prompt, for help"},

	// Keyboard habits and other mistakes
	{"1 <= 2", "", "line 1: <= is not a symbol; use ≤ or :lessequal:"},
	{"1 >= 2", "", "line 1: >= is not a symbol; use ≥ or :greaterequal:"},
	{"1 != 2", "", "line 1: != is not a symbol; use ≠ or :notequal:"},
	{"1 == 2", "", "line 1: == is not a symbol; use ="},
	{"2^3", "", "line 1: ^ is not a symbol; use a superscript like ² or :power2:"},
	{"2**3", "", "line 1: ** is not a symbol; use a superscript like ² or :power2:"},
	{"3 x 4", "", "line 1: x is not defined; for times, use * or ×"},
	{"f(3)", "", "line 1: f is not defined (use let f(x) = ...)"},
	{"2ⁿ", "", "line 1: n is not defined (use let n = ...)"},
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
	{"√2√2", "2\n", ""},
	{"√2 + 0", "√2 ≈ 1.414213562\n", ""},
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
	{"1 ∈ ℕ ∈ ℕ", "", "line 1: ∈ and ∉ do not chain; write one at a time"},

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

	// Functions
	{"let f(x) = 2x + 1\nf(5)", "11\n", ""},
	{"let g(a, b) = a² + b²\ng(1, -3)", "10\n", ""},
	{"let x = 5\nlet f(x) = 2x\nf(1)\nx", "2\n5\n", ""},
	{"let k = 3\nlet f(x) = kx\nf(2)", "6\n", ""},
	{"let fib(n) = n if n < 2, fib(n - 1) + fib(n - 2) otherwise\nfib(40)", "102334155\n", ""},
	{"let f(x) = 2x + 1\nf⁻¹(2)", "", "line 2: inverse functions are not supported yet, so f⁻¹ is not defined"},
	{"let f(x) = 2x + 1\nf²(2)", "25\n", ""},
	{"let f(x) = 1\nlet f = 2\nf", "2\n", ""},
	{"0/∜∜212117", "≈ 0\n", ""},
	{"Σₖ₌₁¹⁰ k", "55\n", ""},
	{"Σₖ₌₁¹⁰ k² + 1", "386\n", ""},
	{"Πₖ₌₁⁵ k", "120\n", ""},
	{"Σₖ₌₀¹⁰ 1/k!", "9864101/3628800 ≈ 2.718281801\n", ""},
	{":sum::subk=1::power10: k", "55\n", ""},
	{":product::subk=1::powern: k", "", "line 1: n is not defined (use let n = ...)"},
	{"let n = 4\nΠₖ₌₁ⁿ k", "24\n", ""},
	{"let s(n) = Σₖ₌₁ⁿ k²\ns(10)", "385\n", ""},
	{"let k = 7\nΣₖ₌₁³ k\nk", "6\n7\n", ""},
	{"Σₖ₌₁⁰ k", "0\n", ""},
	{"Πₖ₌₁⁰ k", "1\n", ""},
	{"Σₖ₌₋₂² k", "0\n", ""},
	{"2Σₖ₌₁³ k", "12\n", ""},
	{"Σₖ₌₁³ Σⱼ₌₁ᵏ j", "10\n", ""},
	{"Σₖ₌₁ⁿ⁺¹ k", "", "line 1: n is not defined (use let n = ...)"},
	{"Σᵢ₌₁³ sin(iπ/2)", "0\n", ""},
	{"Σₖ₌₁ k", "", "line 1: Σ needs limits, like Σₖ₌₁ⁿ k"},
	{"Σ k", "", "line 1: Σ needs limits, like Σₖ₌₁ⁿ k"},
	{"Σₖ₌₁₀₀₀₀₀₀₀ k", "", "line 1: Σ needs limits, like Σₖ₌₁ⁿ k"},
	{"let m = 1/2\nΣₖ₌₁ᵐ k", "", "line 2: the limits of Σ are whole numbers, not 1/2"},
	{"Σₖ₌₁¹⁰⁰⁰⁰⁰⁰⁰ k", "", "line 1: too many steps"},
	{"Σₖ₌₁³ true", "", "line 1: cannot add true"},
	{"let Σ = 5", "", "line 1: Σ is built in"},
	{"let Π(x) = 5", "", "line 1: Π is built in"},
	{"let ℕ = 5", "", "line 1: ℕ is built in"},
	{":subk=1:", "", "line 1: ₖ belongs in the limits of Σ or Π, like Σₖ₌₁ⁿ k"},
	{":subq=1:", "", "line 1: :subq=1: is not a known symbol; write limits like :subk=1:"},
	{"let n ∈ ℕ", "", "line 1: n needs a value; run it from a file"},
	{"exit", "", "line 1: exit works alone at the pfm> prompt"},
	{"quit", "", "line 1: quit works alone at the pfm> prompt"},
	{"clear", "", "line 1: clear works alone at the pfm> prompt"},
	{"help", "", "line 1: help works alone at the pfm> prompt"},
	{"17 ∈ ℙ", "true\n", ""},
	{"1 ∈ ℙ", "false\n", ""},
	{"2 ∈ ℙ", "true\n", ""},
	{"(-7) ∈ ℙ", "false\n", ""},
	{"7/2 ∈ ℙ", "false\n", ""},
	{"91 ∉ ℙ", "true\n", ""},
	{"2¹²⁷ - 1 ∈ ℙ", "true\n", ""},
	{"√2 ∈ ℙ", "false\n", ""},
	{"π ∈ ℙ", "false\n", ""},
	{"1 :in: :primes:", "false\n", ""},
	{"2¹⁰⁰⁰⁰⁰ + 1 ∈ ℙ", "", "line 1: result too large"},
	{"1 1/2", "3/2 = 1.5\n", ""},
	{"1½", "3/2 = 1.5\n", ""},
	{"1 ½", "3/2 = 1.5\n", ""},
	{"-1 1/2", "-3/2 = -1.5\n", ""},
	{"2 × 3 1/2", "7\n", ""},
	{"1 + 1 1/2", "5/2 = 2.5\n", ""},
	{"¾ of 20", "15\n", ""},
	{"⅓ + ⅔", "1\n", ""},
	{"11/2", "11/2 = 5.5\n", ""},
	{"1(1/2)", "1/2 = 0.5\n", ""},
	{"1 3/2", "", "line 1: write 1 3/2 as 5/2"},
	{"1 1/2²", "", "line 1: put 1 1/2 in parentheses to raise it: (1 1/2)"},
	{"(1 1/2)²", "9/4 = 2.25\n", ""},
	{"1 1/0", "", "line 1: put a symbol like + or × between 1 and 1"},
	{"17 mod 5", "2\n", ""},
	{"(-7) mod 3", "2\n", ""},
	{"-7 mod 3", "-1\n", ""},
	{"7 mod (-3)", "-2\n", ""},
	{"7/2 mod 1", "1/2 = 0.5\n", ""},
	{"let x = 3\n17 mod 2x", "5\n", ""},
	{"2 + 17 mod 5 × 3", "8\n", ""},
	{"5 mod 0", "", "line 1: cannot divide by zero"},
	{"mod 5", "", "line 1: mod needs a number before it, like 17 mod 5"},
	{"let mod = 5", "", "line 1: mod is a reserved word"},
	{"let f = 2\nlet f(x) = 3x\nf(2)", "6\n", ""},
	{"let f(x) = 2x\nlet g(x) = f(x) + 1\nlet f(x) = 3x\ng(1)\nf(1)", "3\n3\n", ""},
	{"let a = 2\nlet g(x) = ax\ng(1)\nlet a = 3\ng(1)\ng(2)", "2\n2\n4\n", ""},
	{"f(y) = 78y", "", "line 1: to define f, start with let: let f(y) = 78y"},
	{"let c(n) = 0 if n = 0, c(n - 1) otherwise\nc(99999)", "0\n", ""},
	{"let f(x, x) = 1", "", "line 1: x appears twice in f(...)"},
	{"let f(x2) = 1", "", "line 1: write the values of f as letters with commas, like f(x, y)"},
	{"let f() = 1", "", "line 1: write the values of f as letters with commas, like f(x, y)"},
	{"let f(π) = 1", "", "line 1: π is built in"},
	{"let f(x) = y", "", "line 1: y is not defined (use let y = ...)"},
	{"let f(x) 1", "", "line 1: let needs =, like let f(x) = 2x"},
	{"let f(n) = f(n + 1)\nf(1)", "", "line 2: recursion too deep"},
	{"let h(n, k) = 0 if n = 0, h(n - 1, k) + h(n - 1, k + 1) otherwise\nh(2000, 0)", "", "line 2: too many steps"},
	{"gcd(12)", "", "line 1: gcd takes 2 values, not 1"},
	{"gcd 12", "", "line 1: gcd needs 2 values, like gcd(a, b)"},
	{"sin", "", "line 1: sin needs a value, like sin(x)"},
	{"sin(true)", "", "line 1: sin takes numbers, not true"},
	{"f(1, 2", "", "line 1: f is not defined (use let f(x) = ...)"},
	{"gcd(12,18)", "6\n", ""},
	{"gcd(1,000, 5)", "", "line 1: write numbers without commas, like 1000; between values, put a space after the comma"},

	// Defining by cases
	{"let sgn(x) = 1 if x > 0, 0 if x = 0, -1 if x < 0\nsgn(-3)\nsgn(0)", "-1\n0\n", ""},
	{"let f(x) = x if x > 0\nf(-1)", "", "line 2: no case applies"},
	{"1 if 2 > 1, 0 otherwise", "1\n", ""},
	{"let f(x) = 1 if x > 0, 2 otherwise, 3", "", "line 1: otherwise must be the last case"},
	{"let f(x) = 1 if x > 0, 2", "", "line 1: each case needs if or otherwise, like 0 otherwise"},
	{"let f(x) = 1 otherwise", "", "line 1: otherwise needs a case before it, like 1 if x > 0, 0 otherwise"},
	{"let g(x) = max(1 if x > 0, 2)", "", "line 1: put cases in their own parentheses, like max((1 if x > 0, 0 otherwise))"},
	{"let g(x) = max((1 if x > 0, 0 otherwise), 2)\ng(5)", "2\n", ""},
	{"(1, 2)", "", "line 1: put commas only between cases, or between the values of a function"},
	{"if x", "", "line 1: if needs a value before it, like x if x ≥ 0"},
	{"otherwise", "", "line 1: otherwise needs a value before it, like 0 otherwise"},

	// Comparisons chain
	{"0 ≤ 1/2 < 1", "true\n", ""},
	{"0 ≤ 2 < 1", "false\n", ""},
	{"1 = 1 = 2", "false\n", ""},

	// Reading letters and multiplying side by side
	{"let a = 2\nlet c = 3\n4ac\nac(2)\n1/2a\n2a²", "24\n12\n1/4 = 0.25\n8\n", ""},
	{"let x = 3\nx(4)", "12\n", ""},
	{"2(3)", "6\n", ""},
	{"(2)(3)", "6\n", ""},
	{"let a = 1\nab", "", "line 2: ab is not a function pfm knows, and b is not defined"},
	{"x₁", "", "line 1: small numbers below a name are only for log, like log₂ 8; x is not log"},
	{"let C = 5\nC(5, 2)", "", "line 2: put commas only between cases, or between the values of a function"},
	{"let fahrenheit(c) = 0\nfahrenheit(37)", "0\n", ""},

	// Notation built in
	{"|-3| + 5! + gcd(12, 18)", "129\n", ""},
	{"|1 - 3| × 2", "4\n", ""},
	{"||-2| - 5|", "3\n", ""},
	{"2|-3|", "6\n", ""},
	{"|-√2|", "√2 ≈ 1.414213562\n", ""},
	{"|true|", "", "line 1: cannot take the absolute value of true"},
	{"|3", "", "line 1: | has no matching |"},
	{"⌊7/2⌋ + ⌈7/2⌉", "7\n", ""},
	{"⌊-7/2⌋", "-4\n", ""},
	{":leftfloor:√2:rightfloor:", "1\n", ""},
	{":leftceiling:π:rightceiling:", "4\n", ""},
	{"⌊3", "", "line 1: ⌊ has no matching ⌋"},
	{"let y = 1 + √2\n⌊y - √2⌋", "", "line 2: cannot tell the floor of ≈ 1, since it is approximate and close to a whole number"},
	{"0! + 20!", "2432902008176640001\n", ""},
	{"-3!", "-6\n", ""},
	{"5! = 120", "true\n", ""},
	{"5!=120", "true\n", ""},
	{"(1/2)!", "", "line 1: ! needs a whole number that is 0 or more, not 1/2"},
	{"200000!", "", "line 1: result too large"},
	{"30°", "π/6 ≈ 0.5235987756\n", ""},
	{"30:degree:", "π/6 ≈ 0.5235987756\n", ""},
	{"2π", "2π ≈ 6.283185307\n", ""},
	{"-π/2", "-π/2 ≈ -1.570796327\n", ""},
	{"3/(2π)", "3/(2π) ≈ 0.4774648293\n", ""},
	{"π²e", "π²e ≈ 26.8283663\n", ""},
	{"e⁻¹", "1/e ≈ 0.3678794412\n", ""},
	{"π + π - 2π", "0\n", ""},
	{"π + 1", "≈ 4.141592654\n", ""},
	{"π = 22/7", "false\n", ""},
	{"π < 22/7", "true\n", ""},
	{"π ∈ ℚ", "false\n", ""},
	{"πe ∈ ℚ", "", "line 1: cannot tell whether πe is in ℚ"},
	{"π¹⁰¹", "", "line 1: result too large"},
	{"let n = 3\n2ⁿ\n2ⁿ⁻¹\n2:powern-1:", "8\n4\n4\n", ""},
	{"let t = 2/3\n8ᵗ", "4\n", ""},
	{"let t = 1/2\n(-8)ᵗ", "", "line 2: -8 has no real square root"},
	{"let t = 1/3\n(-8)ᵗ\neᵗ", "-2\n≈ 1.395612425\n", ""},
	{"let n = 2\n(1 + 1/n)ⁿ", "9/4 = 2.25\n", ""},
	{"let t = 1/2\n(-π)ᵗ", "", "line 2: cannot raise -π to the power 1/2"},

	// Functions math already names
	{"sin 30°", "1/2 = 0.5\n", ""},
	{"cos 45°", "√2/2 ≈ 0.7071067812\n", ""},
	{"sin π + cos π", "-1\n", ""},
	{"tan 90°", "", "line 1: tan(π/2) is undefined"},
	{"sec 60° + csc 30° + cot 45°", "5\n", ""},
	{"sin(π/12)", "≈ 0.2588190451\n", ""},
	{"sin 1", "≈ 0.8414709848\n", ""},
	{"sin 10²⁰", "", "line 1: result too large"},
	{"let x = 30°\nsin²x + cos²x\nsin x cos x\nsin 2x", "1\n√3/4 ≈ 0.4330127019\n√3/2 ≈ 0.8660254038\n", ""},
	{"let a = 2\nsin 2a\nsin a cos a", "≈ -0.7568024953\n≈ -0.3784012477\n", ""},
	{"sin⁻¹(1/2)", "π/6 ≈ 0.5235987756\n", ""},
	{"sin:inverse:(1/2)", "π/6 ≈ 0.5235987756\n", ""},
	{"sin⁻¹(√3/2) = tan⁻¹ √3", "true\n", ""},
	{"cos⁻¹ 0", "π/2 ≈ 1.570796327\n", ""},
	{"tan⁻¹ 1 ÷ 1°", "45\n", ""},
	{"tan⁻¹ 2", "≈ 1.107148718\n", ""},
	{"sin⁻¹ 2", "", "line 1: sin⁻¹ takes a number from -1 to 1, not 2"},
	{"ln e + ln 1 + ln(e²)", "3\n", ""},
	{"ln 2", "≈ 0.6931471806\n", ""},
	{"ln(-1)", "", "line 1: ln takes a number above 0, not -1"},
	{"log 1000 + log 0.001", "0\n", ""},
	{"log 2", "≈ 0.3010299957\n", ""},
	{"log₂ 1024", "10\n", ""},
	{"log₄ 2", "1/2 = 0.5\n", ""},
	{"log₂ 3", "≈ 1.584962501\n", ""},
	{"log 0", "", "line 1: log takes a number above 0, not 0"},
	{"log₁ 5", "", "line 1: the base of a log must be 2 or more"},
	{"lcm(4, 6) + gcd(-4, 6)", "14\n", ""},
	{"gcd(1/2, 2)", "", "line 1: gcd takes whole numbers, not 1/2"},
	{"max(3, √10)", "√10 ≈ 3.16227766\n", ""},
	{"min(π, 22/7)", "π ≈ 3.141592654\n", ""},
	{"C(5, 2) + C(5, 7)", "10\n", ""},
	{"1 / C(49, 6)", "1/13983816 ≈ 7.151123842 × 10⁻⁸\n", ""},
	{"C(-1, 2)", "", "line 1: C(n, r) needs n to be 0 or more, not -1"},

	// Libraries of formulas
	{"fahrenheit(37)", "493/5 = 98.6\n", ""},
	{"celsius(212) + fahrenheit(-40)", "60\n", ""},
	{"interest(1000, 5%, 3)", "1261/8 = 157.625\n", ""},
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
	prompt(newEnv(library), lines{bufio.NewScanner(strings.NewReader("let x = 2\nx + 1\n1 <= 2\n\nx\n?\nlet n ∈ ℕ\n1/2\n3\nn + x\n")), &out}, &out)
	want := grid(false) + "Type ? for help.\n" +
		"pfm> pfm> 3\npfm> <= is not a symbol; use ≤ or :lessequal:\npfm> pfm> 2\npfm> " + help() + "pfm> n = 1/2 is not in ℕ\nn = pfm> 5\npfm> \n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// examples holds the expected output of each runnable file in examples/.
var examples = map[string]string{
	"example_1.pfm": "11\n7/2 = 3.5\n1/2 = 0.5\n8\ntrue\n17\nfalse\n15/2 = 7.5\ntrue\n6\n-7/2 = -3.5\n",
	"example_2.pfm": "true\n32768\n",
	"example_4.pfm": "8\n15\n40\n3 : 4\n5/4 = 1.25\n1/6 ≈ 0.1666666667\n2√2 ≈ 2.828427125\n√3/3 ≈ 0.5773502692\nfalse\n≈ 3.14626437\n1/7 ≈ 0.1428571429\n11\n",
	"prime.pfm":     "true\nfalse\ntrue\ntrue\n",
	"isprime.pfm":   "true\n",
	"quadratic.pfm": "2\n1\n√2/2 ≈ 0.7071067812\n≈ 1.618033989\n",
	"collatz.pfm":   "8\n111\n118\n",
	"golden.pfm":    "1346269/832040 ≈ 1.618033989\n≈ 1.618033989\ntrue\n",
	"digits.pfm":    "115\n648\n",
	"newton.pfm":    "3/2 = 1.5\n17/12 ≈ 1.416666667\n886731088897/627013566048 ≈ 1.414213562\n1/393146012008229658338304 ≈ 2.54358424 × 10⁻²⁴\n",
	"count.pfm":     "25\n168\n≈ 144.7648273\n",
	"weekday.pfm":   "5\n1\n0\n",
	"example_5.pfm": "11\n-1\n102334155\n129\n1/2 = 0.5\nπ/6 ≈ 0.5235987756\ntrue\n493/5 = 98.6\n",
}

func TestExamples(t *testing.T) {
	for file, want := range examples {
		in, err := os.Open("examples/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		e := newEnv(library)
		e.ask = &asker{in: lines{sc: bufio.NewScanner(strings.NewReader("97\n"))}} // for isprime.pfm
		err = runIn(e, in, &out)
		in.Close()
		if err != nil {
			t.Errorf("%s: %v", file, err)
		}
		if out.String() != want {
			t.Errorf("%s: got\n%s\nwant\n%s", file, out.String(), want)
		}
	}
}

// TestReadBack checks that every exact answer, typed back in, gives the same answer.
func TestReadBack(t *testing.T) {
	exact := func(s string) string {
		s, _, _ = strings.Cut(s, " = ")
		s, _, _ = strings.Cut(s, " ≈ ")
		return s
	}
	for _, c := range cases {
		for _, line := range strings.Split(strings.TrimSuffix(c.out, "\n"), "\n") {
			x := exact(line)
			if x == "" || strings.HasPrefix(x, "≈") || x == "true" || x == "false" {
				continue
			}
			var out strings.Builder
			err := run(strings.NewReader(x), &out)
			if got := exact(strings.TrimSuffix(out.String(), "\n")); err != nil || got != x {
				t.Errorf("%q reads back as %q, error %v", x, got, err)
			}
		}
	}
}

// TestLibrary checks that no library formula takes the name of a builtin or a constant.
// Two library files with the same name fail when pfm starts.
func TestLibrary(t *testing.T) {
	if len(library.funcs) == 0 {
		t.Error("no library formulas")
	}
	for name := range library.funcs {
		if builtins[name] != nil || constants[name] != nil {
			t.Errorf("library formula %s takes a name pfm already has", name)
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

// TestAsk reads givens from a pipe, where a wrong answer is an error.
func TestAsk(t *testing.T) {
	for _, c := range []struct{ in, answers, out, err string }{
		{"let n ∈ ℕ\nn + 1", "17\n", "18\n", ""},
		{"let n ∈ ℕ\nlet x ∈ ℝ\nnx", "2\n√2\n", "2√2 ≈ 2.828427125\n", ""},
		{"let n ∈ ℕ", "1/2\n", "", "line 1: 1/2 is not in ℕ"},
		{"let n ∈ ℕ", "2¹⁰\n", "", ""},
		{"let n ∈ ℕ", "", "", "line 1: no value was given for n"},
		{"let n ∈", "", "", "line 1: a given needs a set, like let n ∈ ℕ"},
		{"let n ∈ ℕ + 1", "", "", "line 1: a given needs a set, like let n ∈ ℕ"},
	} {
		var out strings.Builder
		e := newEnv(library)
		e.ask = &asker{in: lines{sc: bufio.NewScanner(strings.NewReader(c.answers))}}
		err := runIn(e, strings.NewReader(c.in), &out)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if out.String() != c.out || !strings.HasPrefix(got, c.err) || (c.err == "") != (err == nil) {
			t.Errorf("%q with %q: got %q, %q; want %q, %q", c.in, c.answers, out.String(), got, c.out, c.err)
		}
	}
}

var update = flag.Bool("update", false, "rewrite vim/symbols.txt")

// TestVim checks that the vim plugin's list of symbols is the prompt's.
// To write it again: go test -run TestVim -update
func TestVim(t *testing.T) {
	var b strings.Builder
	for _, name := range menuNames() {
		s, _ := symbol(name)
		fmt.Fprintf(&b, "sym %s %s\n", s, name)
	}
	for _, f := range fills {
		fmt.Fprintf(&b, "fill %s %s\n", f.name, f.value)
	}
	for _, m := range []map[rune]rune{raise, lower} {
		kind := map[bool]string{true: "raise", false: "lower"}[m['⁰'] != 0]
		var rs []rune
		for r := range m {
			rs = append(rs, r)
		}
		slices.Sort(rs)
		for _, r := range rs {
			fmt.Fprintf(&b, "%s %c %c\n", kind, m[r], r)
		}
	}
	got, _ := os.ReadFile("vim/symbols.txt")
	if *update {
		os.WriteFile("vim/symbols.txt", []byte(b.String()), 0o644)
	} else if string(got) != b.String() {
		t.Error("vim/symbols.txt differs from the prompt's symbols; run: go test -run TestVim -update")
	}
}

func TestSymbols(t *testing.T) {
	got, err := symbols("let n = 10\n:sum::subk=1::powern: k:squared:\n3 : 4\n")
	if want := "let n = 10\nΣₖ₌₁ⁿ k²\n3 : 4\n"; got != want || err != nil {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
	if _, err := symbols("1\n2 :tims: 3"); err == nil || !strings.HasPrefix(err.Error(), "line 2: :tims: is not a known symbol") {
		t.Errorf("got %v", err)
	}
}

// TestMenu checks what the prompt's menu offers as a name is typed.
func TestMenu(t *testing.T) {
	for _, c := range []struct{ line, first string }{
		{"2 :ti", "×"},
		{"8 :div", "÷"},
		{"2 :mul", "×"},
		{"2 :times", "×"},
		{":division", "÷"},
		{"8 :plus", "+"},
		{":half", "½"},
		{":su", "Σ"},
		{":sum", "Σ"},
		{":powern-1", "ⁿ⁻¹"},
		{":subk=1", "ₖ₌₁"},
		{":base16", "₁₆"},
		{":sub", "ₖ₌₁"},
		{":sub0", "ₖ₌₀"},
		{":subi=0", "ᵢ₌₀"},
		{":power", "ⁿ"},
		{":power3", "³"},
		{":subt", "-"},
		{":subq", "ₖ₌₁"},
		{"x :", "+"},
		{"3:", "+"},
		{"3:4", ""},
		{"3:2", ""},
		{"3 : ", ""},
		{"x :sum:", ""},
		{":zzz", ""},
	} {
		line := []rune(c.line)
		m, first := menuAt(line, len(line)), ""
		if m != nil {
			first = m.chosen()
		}
		if first != c.first {
			t.Errorf("%q: got %q, want %q", c.line, first, c.first)
		}
	}
}

// TestTake checks what Enter does on a menu's first row.
func TestTake(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"2 :ti", "2 ×"},
		{":su", ":su"},
		{":subq", ":subq"},
		{":sub", "ₖ₌₁"},
		{":sub0", "ₖ₌₀"},
		{":powe", ":power"},
	} {
		line := []rune(c.line)
		m := menuAt(line, len(line))
		if c.line == ":su" {
			m.pick = slices.IndexFunc(m.items, func(it item) bool { return it.open == "sub" })
			c.want = ":sub"
		}
		if c.line == ":powe" {
			m.pick = slices.IndexFunc(m.items, func(it item) bool { return it.open == "power" })
		}
		got, _, _ := take(m, line, len(line))
		if string(got) != c.want {
			t.Errorf("%q: got %q, want %q", c.line, string(got), c.want)
		}
	}
}

// TestPromptWords checks help, clear, and exit at the prompt. Lines after exit are not read.
func TestPromptWords(t *testing.T) {
	var out strings.Builder
	prompt(newEnv(library), lines{bufio.NewScanner(strings.NewReader("help\nclear\nexit\n1 + 1\n")), &out}, &out)
	want := grid(false) + "Type ? for help.\npfm> " + help() + "pfm> \x1b[H\x1b[2Jpfm> "
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
