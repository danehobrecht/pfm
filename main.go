// Pfm reads a file of math written the way a textbook writes it
// and prints the answers.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const usage = "usage: pfm [-i] [file.pfm | math]\n       pfm fmt file.pfm"

func main() {
	args := os.Args[1:]
	interactive := len(args) > 0 && (args[0] == "-i" || args[0] == "--interactive")
	if interactive {
		args = args[1:]
	}
	e := newEnv(library)
	sc := bufio.NewScanner(os.Stdin)
	person := isTerminal(os.Stdin)
	var in reader = lines{sc: sc}
	if person {
		in = newEditor(os.Stdin, os.Stdout)
	}
	switch {
	case len(args) == 2 && args[0] == "fmt" && !interactive:
		if err := tidy(args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case len(args) == 1 && isFile(args[0]):
		f, err := os.Open(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "pfm:", err)
			os.Exit(1)
		}
		defer f.Close()
		// A given, like let n ∈ ℕ, is asked of the person, or read from a pipe.
		e.ask = &asker{in: in}
		if person {
			e.ask.out = os.Stdout
		}
		if err := runIn(e, f, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if interactive {
			prompt(e, shown(in, sc), os.Stdout)
		}
	case len(args) == 0 && (interactive || person):
		prompt(e, shown(in, sc), os.Stdout)
	case len(args) == 0:
		if err := runIn(e, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case interactive:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	default:
		// The arguments are one line of math: pfm '2 * 3'.
		line := strings.TrimFunc(strings.Join(args, " "), isBlank)
		if line == "" {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
		s, err := statement(line, e)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if s != "" {
			fmt.Println(s)
		}
	}
}

// tidy rewrites the shortcodes in a file as symbols, so :sum: becomes Σ.
// If a line has a shortcode pfm does not know, it changes nothing.
func tidy(name string) error {
	src, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	out, err := symbols(string(src))
	if err != nil {
		return fmt.Errorf("%s, %v", name, err)
	}
	if out == string(src) {
		return nil
	}
	return os.WriteFile(name, []byte(out), 0o644)
}

// symbols returns src with each shortcode written as its symbol.
func symbols(src string) (string, error) {
	ls := strings.Split(src, "\n")
	for i, l := range ls {
		s, err := expand(l)
		if err != nil {
			return "", fmt.Errorf("line %d: %v", i+1, err)
		}
		ls[i] = s
	}
	return strings.Join(ls, "\n"), nil
}

// shown returns in, or for plain lines, lines that show the pfm> prompt.
func shown(in reader, sc *bufio.Scanner) reader {
	if _, ok := in.(lines); ok {
		return lines{sc, os.Stdout}
	}
	return in
}

// An asker reads the value of a given, as in let n ∈ ℕ.
// With a person to ask, out is where n = shows, and a wrong answer is asked again.
// From a pipe, out is nil, and a wrong answer is an error.
type asker struct {
	in  reader
	out io.Writer
}

// given asks for the value of name, which must be in set.
func (p *parser) given(name, set string) error {
	a := p.env.ask
	if a == nil {
		return fmt.Errorf("%s needs a value; run it from a file", name)
	}
	for {
		line, ok := a.in.read(name + " = ")
		if !ok {
			return fmt.Errorf("no value was given for %s", name)
		}
		v, err := answer(strings.TrimFunc(line, isBlank), p.env)
		if err == nil {
			var in value
			if in, err = member("∈", v, set); err == nil && in == true {
				p.env.names[name] = v
				delete(p.env.funcs, name)
				return nil
			}
			if err == nil {
				err = fmt.Errorf("%s is not in %s", format(v), set)
			}
		}
		if a.out == nil {
			return err
		}
		fmt.Fprintln(a.out, err)
	}
}

// answer returns the value of a line of math.
func answer(line string, e *env) (value, error) {
	line, err := expand(line)
	if err != nil {
		return nil, err
	}
	toks, err := lex(line)
	if err != nil {
		return nil, err
	}
	return (&parser{toks: toks, env: e}).value()
}

// value reads the rest of the line as one value and works it out.
func (p *parser) value() (value, error) {
	n, err := p.cases()
	if err != nil {
		return nil, err
	}
	if err := p.end(); err != nil {
		return nil, err
	}
	return newCalc(p.env).eval(n)
}

// isFile reports whether name is a file that exists.
func isFile(name string) bool {
	fi, err := os.Stat(name)
	return err == nil && !fi.IsDir()
}

// isTerminal reports whether f is a terminal a person types into,
// not a file or a pipe.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// prompt reads lines as they are typed and prints each result.
// An error is printed too, and the prompt goes on. Names and functions carry over from line to line.
// It starts with the symbols to copy, and ? shows the help.
func prompt(e *env, in reader, w io.Writer) {
	e.ask = &asker{in: in, out: w}
	fmt.Fprint(w, grid(false), "Type ? for help.\n")
	for {
		line, ok := in.read("pfm> ")
		if !ok {
			break
		}
		line = strings.TrimFunc(line, isBlank)
		switch {
		case line == "?" || line == "help":
			fmt.Fprint(w, help())
		case line == "exit" || line == "quit":
			return
		case line == "clear":
			fmt.Fprint(w, "\x1b[H\x1b[2J")
		case line != "":
			s, err := statement(line, e)
			if err != nil {
				s = err.Error()
			}
			if s != "" {
				fmt.Fprintln(w, s)
			}
		}
	}
	fmt.Fprintln(w)
}

// families lists every symbol pfm reads, by name, in the order a book brings
// them in: operations, comparisons, powers, roots, sums and products, factorials
// and percents, absolute values and rounding, angles, membership, the sets from
// smallest to largest, fractions, punctuation, bases, then Greek.
var families = [][]string{
	{"plus", "minus", "multiply", "divide"},
	{"equals", "notequal", "lessthan", "greaterthan", "lessequal", "greaterequal"},
	{"squared", "cubed", "inverse"},
	{"squareroot", "cuberoot", "fourthroot"},
	{"sum", "product"},
	{"factorial", "percent"},
	{"absolute", "leftfloor", "rightfloor", "leftceiling", "rightceiling"},
	{"degree"},
	{"in", "notin"},
	{"primes", "naturals", "integers", "rationals", "reals"},
	{"half", "third", "twothirds", "quarter", "threequarters", "fifth", "twofifths",
		"threefifths", "fourfifths", "sixth", "fivesixths", "seventh", "eighth", "threeeighths",
		"fiveeighths", "seveneighths", "ninth", "tenth"},
	{"leftparen", "rightparen", "comma", "point", "ratio", "repeat"},
	{"base2"},
	{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta", "iota", "kappa",
		"lambda", "mu", "nu", "xi", "pi", "rho", "sigma", "tau", "upsilon", "phi", "chi", "psi", "omega"},
	{"Gamma", "Delta", "Theta", "Lambda", "Xi", "Phi", "Psi", "Omega"},
}

// palette is every name in families, in order.
var palette = slices.Concat(families...)

// help shows how to use pfm, and every symbol with its name.
func help() string {
	names := strings.ReplaceAll(strings.TrimSuffix(grid(true), "\n"), "\n", "\n  ")
	return `Program the way a math book writes it.

Example:

  pfm> let f(x) = 2x + 1
  pfm> f(5)
  11
  pfm> 3/4 of 20
  15

If a symbol is not on your keyboard, type : and pick it from the menu, or copy it from here:

  ` + names + `

https://danehobrecht.github.io/pfm
`
}

// grid writes every symbol, a family at a time, or with names, 4 to a line.
func grid(names bool) string {
	var b strings.Builder
	if names {
		for i, name := range palette {
			sym, _ := symbol(name)
			cell := visible(sym) + " :" + name + ":"
			b.WriteString(cell + strings.Repeat(" ", max(1, 20-wide(cell))))
			if (i+1)%4 == 0 || i == len(palette)-1 {
				b.WriteString("\n")
			}
		}
	} else {
		// Up to 24 symbols a line, never splitting a family.
		n := 0
		for _, f := range families {
			if n > 0 && n+len(f) > 24 {
				b.WriteString("\n")
				n = 0
			}
			for _, name := range f {
				sym, _ := symbol(name)
				b.WriteString(visible(sym) + " ")
			}
			n += len(f)
		}
		b.WriteString("\n")
	}
	lines := strings.Split(b.String(), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}

// visible returns sym so it can be seen alone: the repeat bar, which goes over
// the digit before it, is shown over a dotted circle, as books show it.
func visible(sym string) string {
	if wide(sym) == 0 {
		return "◌" + sym
	}
	return sym
}

// run reads statements from r, one per line, and writes each result to w.
// It stops at the first error, which names the line and shows it.
func run(r io.Reader, w io.Writer) error {
	return runIn(newEnv(library), r, w)
}

// runIn is run, with names and functions kept in e.
func runIn(e *env, r io.Reader, w io.Writer) error {
	src, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	for i, line := range strings.Split(string(src), "\n") {
		line = strings.TrimFunc(line, isBlank)
		if line == "" {
			continue
		}
		s, err := statement(line, e)
		if err != nil {
			return fmt.Errorf("line %d: %v\n    %s", i+1, err, strings.ToValidUTF8(line, "�"))
		}
		if s != "" {
			fmt.Fprintln(w, s)
		}
	}
	return nil
}

// promptWords work alone at the pfm> prompt, as ? does.
var promptWords = []string{"exit", "quit", "clear", "help"}

// statement runs one line and returns what to print, or "" for a let.
func statement(line string, e *env) (string, error) {
	if slices.Contains(promptWords, line) {
		return "", fmt.Errorf("%s works alone at the pfm> prompt", line)
	}
	if !utf8.ValidString(line) {
		return "", errors.New("this line has characters that are not valid text; save the file as UTF-8")
	}
	line, err := expand(line)
	if err != nil {
		return "", err
	}
	toks, err := lex(line)
	if err != nil {
		return "", err
	}
	p := &parser{toks: toks, env: e}
	if p.isWord("let") {
		p.next()
		return "", p.let()
	}
	if t := toks[0]; t.kind == tName && toks[1].text == "(" && p.function(t.text) == nil && !p.isVar(t.text) &&
		slices.ContainsFunc(toks, func(u token) bool { return u.kind == tOp && u.text == "=" }) {
		return "", fmt.Errorf("to define %s, start with let: let %s", t.text, line)
	}
	v, err := p.value()
	if err != nil {
		return "", err
	}
	return show(v), nil
}

// let defines a variable, as in let x = 4, or a function, as in let f(x) = 2x + 1.
func (p *parser) let() error {
	t := p.next()
	switch {
	case t.kind == tWord:
		return fmt.Errorf("%s is a reserved word", t.text)
	case t.kind == tOp && t.text != "" && strings.Contains(sets+"ΣΠ", t.text):
		return fmt.Errorf("%s is built in", t.text)
	case t.kind != tName:
		return errors.New("let needs a name, like let x = 4")
	case t.sub != "":
		return subscript(t)
	case constants[t.text] != nil:
		return fmt.Errorf("%s is built in", t.text)
	case p.peek().held:
		return fmt.Errorf("%s%s is not a name; a name is letters only, like f or fib", t.text, p.peek().text)
	case p.isOp("("):
		return p.define(t.text)
	case utf8.RuneCountInString(t.text) > 1:
		return fmt.Errorf("a variable is one letter, as in math, so %s cannot be one", t.text)
	case p.isOp("∈"):
		p.next()
		if s := p.next(); !isSet(s.text) || p.peek().kind != tEnd {
			return fmt.Errorf("a given needs a set, like let %s ∈ ℕ", t.text)
		} else {
			return p.given(t.text, s.text)
		}
	case !p.isOp("="):
		return fmt.Errorf("let needs =, like let %s = 4", t.text)
	}
	p.next()
	v, err := p.value()
	if err != nil {
		return err
	}
	p.env.names[t.text] = v
	delete(p.env.funcs, t.text)
	return nil
}

// define reads the rest of let f(x, y) = ..., just after the name.
func (p *parser) define(name string) error {
	f := &function{name: name, env: p.env, memo: map[string]value{}}
	bad := fmt.Errorf("write the values of %s as letters with commas, like %s(x, y)", name, name)
	p.next() // (
	for {
		t := p.next()
		switch {
		case t.kind != tName || t.sub != "" || utf8.RuneCountInString(t.text) > 1:
			return bad
		case constants[t.text] != nil:
			return fmt.Errorf("%s is built in", t.text)
		case slices.Contains(f.params, t.text):
			return fmt.Errorf("%s appears twice in %s(...)", t.text, name)
		}
		f.params = append(f.params, t.text)
		if p.isOp(")") {
			break
		}
		if !p.isOp(",") {
			return bad
		}
		p.next()
	}
	if p.next(); !p.isOp("=") {
		return fmt.Errorf("let needs =, like let %s(x) = 2x", name)
	}
	p.next()
	p.params, p.self = f.params, f
	body, err := p.cases()
	if err != nil {
		return err
	}
	if err := p.end(); err != nil {
		return err
	}
	f.body, f.height = body, height(body)
	p.env.funcs[name] = f
	delete(p.env.names, name)
	return nil
}

// Shortcodes

var shortcodes = map[string]string{
	"multiply": "×",
	"divide":   "÷",
	// On the keyboard already, named so the menu finds them.
	"plus":       "+",
	"minus":      "-",
	"equals":     "=",
	"percent":    "%",
	"factorial":  "!",
	"absolute":   "|",
	"ratio":      ":",
	"leftparen":  "(",
	"rightparen": ")",
	"comma":      ",",
	"point":      ".",
	// Other names for the same symbols, every common way to say each in American
	// English, so the menu finds it by whatever word comes to mind.
	"times": "×", "multiplication": "×", "multipliedby": "×", "timessign": "×", "multiplicationsign": "×",
	"division": "÷", "divided": "÷", "dividedby": "÷", "over": "÷", "obelus": "÷", "divisionsign": "÷",
	"add": "+", "addition": "+", "positive": "+", "plussign": "+",
	"subtract": "-", "subtraction": "-", "negative": "-", "takeaway": "-", "minussign": "-", "dash": "-",
	"equal": "=", "equalto": "=", "isequalto": "=", "equalsign": "=",
	"unequal": "≠", "notequals": "≠", "notequalto": "≠", "isnotequalto": "≠", "doesnotequal": "≠",
	"less": "<", "fewerthan": "<", "smallerthan": "<",
	"more": ">", "morethan": ">", "greater": ">", "biggerthan": ">", "largerthan": ">",
	"lessthanorequal": "≤", "lessthanorequalto": "≤", "atmost": "≤", "nomorethan": "≤", "nogreaterthan": "≤",
	"greaterthanorequal": "≥", "greaterthanorequalto": "≥", "atleast": "≥", "nolessthan": "≥", "nofewerthan": "≥",
	"square": "²", "tothesecond": "²", "secondpower": "²",
	"cube": "³", "tothethird": "³", "thirdpower": "³",
	"reciprocal": "⁻¹", "tothenegativeone": "⁻¹", "inverseof": "⁻¹",
	"root": "√", "sqrt": "√", "radical": "√", "thirdroot": "∛",
	"degrees": "°", "deg": "°",
	"floor": "⌊", "rounddown": "⌊", "openfloor": "⌊", "closefloor": "⌋",
	"ceiling": "⌈", "ceil": "⌈", "roundup": "⌈", "openceiling": "⌈", "closeceiling": "⌉",
	"element": "∈", "elementof": "∈", "isin": "∈", "belongsto": "∈", "member": "∈", "memberof": "∈", "isanelementof": "∈",
	"notelement": "∉", "notelementof": "∉", "isnotin": "∉", "notamember": "∉", "notamemberof": "∉", "doesnotbelongto": "∉",
	"natural": "ℕ", "naturalnumbers": "ℕ", "countingnumbers": "ℕ", "positiveintegers": "ℕ",
	"integer": "ℤ", "rational": "ℚ", "rationalnumbers": "ℚ", "real": "ℝ", "realnumbers": "ℝ",
	"prime": "ℙ", "primenumbers": "ℙ",
	"summation": "Σ", "productof": "Π",
	"absolutevalue": "|", "abs": "|", "magnitude": "|", "verticalbar": "|",
	"percentage": "%", "pct": "%", "percentsign": "%",
	"colon":     ":",
	"openparen": "(", "leftparenthesis": "(", "openparenthesis": "(",
	"closeparen": ")", "rightparenthesis": ")", "closeparenthesis": ")",
	"dot": ".", "decimal": ".", "decimalpoint": ".", "period": ".",
	"repeating": string(bar), "overline": string(bar), "vinculum": string(bar),
	"onehalf": "½", "ahalf": "½", "onethird": "⅓", "onequarter": "¼", "fourth": "¼", "onefourth": "¼",
	"threefourths": "¾", "onefifth": "⅕", "onesixth": "⅙", "oneseventh": "⅐", "oneeighth": "⅛",
	"oneninth": "⅑", "onetenth": "⅒",
	// Fractions, as ½ for 1/2.
	"half": "½", "third": "⅓", "twothirds": "⅔", "quarter": "¼", "threequarters": "¾",
	"fifth": "⅕", "twofifths": "⅖", "threefifths": "⅗", "fourfifths": "⅘",
	"sixth": "⅙", "fivesixths": "⅚", "seventh": "⅐", "eighth": "⅛",
	"threeeighths": "⅜", "fiveeighths": "⅝", "seveneighths": "⅞", "ninth": "⅑", "tenth": "⅒",
	"lessthan":     "<",
	"greaterthan":  ">",
	"notequal":     "≠",
	"lessequal":    "≤",
	"greaterequal": "≥",
	"squared":      "²",
	"cubed":        "³",
	"repeat":       string(bar),
	"squareroot":   "√",
	"cuberoot":     "∛",
	"fourthroot":   "∜",
	"in":           "∈",
	"notin":        "∉",
	"naturals":     "ℕ",
	"integers":     "ℤ",
	"rationals":    "ℚ",
	"reals":        "ℝ",
	"primes":       "ℙ",
	"sum":          "Σ",
	"product":      "Π",
	"degree":       "°",
	"leftfloor":    "⌊",
	"rightfloor":   "⌋",
	"leftceiling":  "⌈",
	"rightceiling": "⌉",
	"inverse":      "⁻¹",

	// Greek letters, for names. Omicron is left out: it looks like o.
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ε",
	"zeta": "ζ", "eta": "η", "theta": "θ", "iota": "ι", "kappa": "κ",
	"lambda": "λ", "mu": "μ", "nu": "ν", "xi": "ξ", "pi": "π",
	"rho": "ρ", "sigma": "σ", "tau": "τ", "upsilon": "υ", "phi": "φ",
	"chi": "χ", "psi": "ψ", "omega": "ω",
	// Capitals that do not look like Latin letters.
	"Gamma": "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ",
	"Pi": "Π", "Sigma": "Σ", "Phi": "Φ", "Psi": "Ψ", "Omega": "Ω",
}

var (
	sups = []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")
	subs = []rune("₀₁₂₃₄₅₆₇₈₉")
	// supLetters are the superscript letters a to z, for exponents like 2ⁿ.
	// The q, U+107A5, is new to Unicode, and few fonts have it.
	supLetters = []rune("\u1d43\u1d47\u1d9c\u1d48\u1d49\u1da0\u1d4d\u02b0\u2071\u02b2\u1d4f\u02e1\u1d50" +
		"\u207f\u1d52\u1d56\U000107a5\u02b3\u02e2\u1d57\u1d58\u1d5b\u02b7\u02e3\u02b8\u1dbb")
)

// lower maps each subscript to the character it lowers, for the limits of Σ and Π: ₖ₌₁ is k=1.
var lower = lowers()

func lowers() map[rune]rune {
	m := map[rune]rune{'₋': '-', '₊': '+', '₌': '=', '₍': '(', '₎': ')'}
	for i, r := range subs {
		m[r] = '0' + rune(i)
	}
	for _, p := range []string{"ₐa", "ₑe", "ₒo", "ₓx", "ₕh", "ₖk", "ₗl", "ₘm", "ₙn", "ₚp", "ₛs", "ₜt", "ᵢi", "ⱼj", "ᵣr", "ᵤu", "ᵥv"} {
		rs := []rune(p)
		m[rs[0]] = rs[1]
	}
	return m
}

// raise maps each superscript to the character it raises: ⁿ to n, ⁻ to -.
var raise = raises()

func raises() map[rune]rune {
	m := map[rune]rune{'⁻': '-', '⁺': '+', '⁽': '(', '⁾': ')'}
	for i, r := range sups {
		m[r] = '0' + rune(i)
	}
	for i, r := range supLetters {
		m[r] = 'a' + rune(i)
	}
	return m
}

// bar is the combining overline. The digit under it repeats: 0.3̅ is 1/3.
const bar = '\u0305'

// expand replaces each :name: in line with its symbol.
// Any other colon is left alone, for ratios like 3 : 4.
func expand(line string) (string, error) {
	var b strings.Builder
	for {
		i := strings.IndexByte(line, ':')
		if i < 0 {
			b.WriteString(line)
			return b.String(), nil
		}
		b.WriteString(line[:i])
		rest := line[i+1:]
		j := strings.IndexByte(rest, ':')
		if j < 0 || !isCodeName(rest[:j]) {
			b.WriteByte(':')
			line = rest
			continue
		}
		sym, ok := symbol(rest[:j])
		if !ok {
			return "", unknown(rest[:j])
		}
		b.WriteString(sym)
		line = rest[j+1:]
	}
}

// isCodeName reports whether s matches [a-zA-Z][a-z0-9=+-]*.
// A capital first letter is for capital Greek letters, like :Delta:.
func isCodeName(s string) bool {
	for i, c := range s {
		if !('a' <= c && c <= 'z' || i == 0 && 'A' <= c && c <= 'Z' || i > 0 && ('0' <= c && c <= '9' || c == '-' || c == '+' || c == '=')) {
			return false
		}
	}
	return s != ""
}

// symbol returns the symbol a shortcode name stands for.
func symbol(name string) (string, bool) {
	if s, ok := shortcodes[name]; ok {
		return s, true
	}
	if n, ok := strings.CutPrefix(name, "power"); ok {
		if strings.Trim(n, "-0123456789") != "" {
			return superscript(n), true
		}
		return script(n, sups, true)
	}
	if n, ok := strings.CutPrefix(name, "base"); ok {
		return script(n, subs, false)
	}
	if n, ok := strings.CutPrefix(name, "sub"); ok {
		return lowered(n)
	}
	return "", false
}

// script writes the number n with the given digits, such as superscripts.
func script(n string, digits []rune, signed bool) (string, bool) {
	var b strings.Builder
	if m, ok := strings.CutPrefix(n, "-"); ok && signed {
		b.WriteRune('⁻')
		n = m
	}
	if n == "" || len(n) > 1 && n[0] == '0' {
		return "", false
	}
	for _, c := range n {
		if c < '0' || c > '9' {
			return "", false
		}
		b.WriteRune(digits[c-'0'])
	}
	return b.String(), true
}

// superscript writes an exponent with letters, such as n-1, in superscript: ⁿ⁻¹.
func superscript(n string) string {
	var b strings.Builder
	for _, c := range n {
		switch {
		case 'a' <= c && c <= 'z':
			b.WriteRune(supLetters[c-'a'])
		case '0' <= c && c <= '9':
			b.WriteRune(sups[c-'0'])
		case c == '+':
			b.WriteRune('⁺')
		default:
			b.WriteRune('⁻')
		}
	}
	return b.String()
}

// lowered writes a limit, such as k=1, in subscript: ₖ₌₁.
func lowered(n string) (string, bool) {
	var b strings.Builder
	for _, c := range n {
		found := false
		for s, r := range lower {
			if r == c {
				b.WriteRune(s)
				found = true
				break
			}
		}
		if !found {
			return "", false
		}
	}
	return b.String(), n != ""
}

// unknown explains an unknown shortcode, suggesting the likely one.
func unknown(name string) error {
	msg := fmt.Sprintf(":%s: is not a known symbol", name)
	switch s := nearest(name); {
	case strings.HasPrefix(name, "power"):
		msg += "; write powers like :power2: or :power-1:"
	case strings.HasPrefix(name, "base"):
		msg += "; write bases like :base2: or :base16:"
	case strings.HasPrefix(name, "sub"):
		msg += "; write limits like :subk=1:"
	case s != "":
		msg += fmt.Sprintf("; did you mean :%s:?", s)
	default:
		msg += "; for a ratio, put spaces around each colon, like a : b"
	}
	return errors.New(msg)
}

// nearest returns the shortcode name closest to s, or "".
// A short name allows one typo, a name of eight or more letters two.
func nearest(s string) string {
	var names []string
	for k := range shortcodes {
		names = append(names, k)
	}
	sort.Strings(names)
	best, most := "", 3
	for _, k := range names {
		if d := distance(s, k); d < most && d <= max(1, min(2, len(k)/4)) {
			best, most = k, d
		}
	}
	return best
}

// distance counts the letters to add, remove, change, or swap with a neighbor
// to turn a into b.
func distance(a, b string) int {
	var before []int
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			change := 1
			if a[i-1] == b[j-1] {
				change = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+change)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				cur[j] = min(cur[j], before[j-2]+1)
			}
		}
		before, prev = prev, cur
	}
	return prev[len(b)]
}

// Lexer

type kind int

const (
	tEnd  kind = iota
	tNum       // a number, in num
	tName      // a run of letters, such as x, ac, or sin
	tWord      // a reserved word
	tSup       // an exponent in superscript
	tOp        // an operator, bracket, comma, or set
)

type token struct {
	kind kind
	text string
	num  *big.Rat
	up   string   // for tSup, the exponent written plainly: ⁿ⁻¹ is n-1
	exp  *big.Int // for tSup, the exponent when it is a whole number
	sub  string   // for tName, digits written below, as in log₂
	held bool     // for tNum, written right after a letter, as in f1
}

var reserved = map[string]bool{
	"let": true, "true": true, "false": true, "if": true, "otherwise": true,
	"of": true, "mod": true,
}

// same maps each keyboard spelling of an operator to the one symbol used inside pfm.
var same = map[rune]string{'*': "×", '/': "÷", '−': "-"}

const (
	ops  = "+-×÷=≠<>≤≥()%:≈√∛∜∈∉|⌊⌋⌈⌉!°," + sets
	sets = "ℕℤℚℝℙ"
)

// habits are keyboard spellings that are not math. Each points to the symbol to use.
var habits = []struct{ s, msg string }{
	{"<=", "<= is not a symbol; use ≤ or :lessequal:"},
	{">=", ">= is not a symbol; use ≥ or :greaterequal:"},
	{"!=", "!= is not a symbol; use ≠ or :notequal:"},
	{"==", "== is not a symbol; use ="},
	{"**", "** is not a symbol; use a superscript like ² or :power2:"},
	{"^", "^ is not a symbol; use a superscript like ² or :power2:"},
}

func lex(line string) ([]token, error) {
	rs := []rune(line)
	var toks []token
	for i := 0; i < len(rs); {
		t, j, err := based(rs, i)
		if err != nil {
			return nil, err
		}
		if j > i {
			toks = append(toks, t)
			i = j
			continue
		}
		r := rs[i]
		switch {
		case isBlank(r):
			i++
		case isDigit(r) || r == '.' && i+1 < len(rs) && isDigit(rs[i+1]):
			held := i > 0 && isName(rs[i-1])
			t, i, err = number(rs, i)
			if err != nil {
				return nil, err
			}
			t.held = held
			if t, i, err = mixed(rs, i, t); err != nil {
				return nil, err
			}
			toks = append(toks, t)
		case fractions[r] != "":
			toks = append(toks, token{kind: tNum, text: string(r), num: fraction(r)})
			i++
		case isName(r):
			j := i + 1
			for j < len(rs) && isName(rs[j]) {
				j++
			}
			t := token{kind: tName, text: string(rs[i:j])}
			if reserved[t.text] {
				t.kind = tWord
			}
			for ; j < len(rs) && digit(rs[j], subs) >= 0; j++ {
				t.sub += string('0' + rune(digit(rs[j], subs)))
			}
			toks = append(toks, t)
			i = j
		case raise[r] != 0:
			j := i
			var up strings.Builder
			for ; j < len(rs) && raise[rs[j]] != 0; j++ {
				up.WriteRune(raise[rs[j]])
			}
			t := token{kind: tSup, text: string(rs[i:j]), up: up.String()}
			if t.up == "-" {
				return nil, errors.New("⁻ must be followed by superscript digits, like ⁻¹")
			}
			if e, ok := new(big.Int).SetString(t.up, 10); ok {
				t.exp = e
			}
			toks = append(toks, t)
			i = j
		case r == 'Σ' || r == 'Π':
			t := token{kind: tOp, text: string(r)}
			for i++; i < len(rs) && lower[rs[i]] != 0; i++ {
				t.sub += string(lower[rs[i]])
			}
			toks = append(toks, t)
		case lower[r] != 0 && digit(r, subs) < 0:
			return nil, fmt.Errorf("%c belongs in the limits of Σ or Π, like Σₖ₌₁ⁿ k", r)
		case r == bar:
			return nil, errors.New("a repeat bar goes over the last digits after the point, like 0.16̅")
		case r == ',' && i > 0 && isDigit(rs[i-1]) && digits3(rs[i+1:]):
			return nil, errors.New("write numbers without commas, like 1000; between values, put a space after the comma")
		case r == '!' && i > 0 && !isBlank(rs[i-1]) && len(toks) > 0 && endsValue(toks[len(toks)-1]):
			toks = append(toks, token{kind: tOp, text: "!"}) // factorial, as in 5! = 120
			i++
		default:
			for _, h := range habits {
				if strings.HasPrefix(string(rs[i:]), h.s) {
					return nil, errors.New(h.msg)
				}
			}
			op, ok := same[r]
			if !ok && strings.ContainsRune(ops, r) {
				op, ok = string(r), true
			}
			switch {
			case r == '?':
				return nil, errors.New("? works alone at the pfm> prompt, for help")
			case !ok:
				return nil, fmt.Errorf("%c is not a symbol pfm knows", r)
			}
			toks = append(toks, token{kind: tOp, text: op})
			i++
		}
	}
	return append(toks, token{kind: tEnd}), nil
}

// isName reports whether r can be part of a name: a letter that is not a set like ℕ.
func isName(r rune) bool { return isLetter(r) && !strings.ContainsRune(sets+"ΣΠ", r) }

// digits3 reports whether rs starts with exactly three digits, as in 1,000.
func digits3(rs []rune) bool {
	n := 0
	for n < len(rs) && isDigit(rs[n]) {
		n++
	}
	return n == 3
}

// endsValue reports whether t can end a value, so a ! after it is a factorial.
func endsValue(t token) bool {
	switch t.kind {
	case tNum, tName, tSup:
		return true
	case tOp:
		return strings.Contains(")|⌋⌉!°%", t.text)
	}
	return false
}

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
	d := pow10(len(frac))
	if rep != "" {
		n.Sub(n, atoi(whole+frac))
		d.Mul(d, new(big.Rat).Sub(pow10(len(rep)), big.NewRat(1, 1)))
	}
	x := new(big.Rat).Quo(new(big.Rat).SetInt(n), d)
	return token{kind: tNum, text: string(rs[i:j]), num: x}, j, nil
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
	j := i
	for j < len(rs) && isBlank(rs[j]) {
		j++
	}
	var f *big.Rat
	switch {
	case j < len(rs) && fractions[rs[j]] != "":
		f = fraction(rs[j])
		j++
	case j == i:
		return w, i, nil // 11/2 is eleven halves
	default:
		k := j
		for k < len(rs) && isDigit(rs[k]) {
			k++
		}
		if k == j || k == len(rs) || rs[k] != '/' {
			return w, i, nil
		}
		m := k + 1
		for m < len(rs) && isDigit(rs[m]) {
			m++
		}
		if m == k+1 || m < len(rs) && (rs[m] == '.' || digit(rs[m], subs) >= 0) {
			return w, i, nil
		}
		top, bottom := atoi(string(rs[j:k])), atoi(string(rs[k+1:m]))
		if bottom.Sign() == 0 {
			return w, i, nil
		}
		f = new(big.Rat).SetFrac(top, bottom)
		if top.Cmp(bottom) >= 0 {
			v := new(big.Rat).Add(w.num, f)
			return token{}, 0, fmt.Errorf("write %s as %s", string(rs[i-len(w.text):m]), v.RatString())
		}
		j = m
	}
	text := string(rs[i-len(w.text) : j])
	if j < len(rs) && raise[rs[j]] != 0 {
		return token{}, 0, fmt.Errorf("put %s in parentheses to raise it: (%s)", text, text)
	}
	return token{kind: tNum, text: text, num: new(big.Rat).Add(w.num, f)}, j, nil
}

func atoi(s string) *big.Int {
	n, _ := new(big.Int).SetString("0"+s, 10)
	return n
}

// based reads a number written in a base, such as 1011₂ or 1F.8₁₆, that starts rs[i:].
// It returns the index just past it, or i if there is none.
func based(rs []rune, i int) (token, int, error) {
	j, dot := i, -1
	for j < len(rs) && (isDigit(rs[j]) || 'A' <= rs[j] && rs[j] <= 'Z' || rs[j] == '.' && dot < 0) {
		if rs[j] == '.' {
			dot = j
		}
		j++
	}
	k := j
	for k < len(rs) && digit(rs[k], subs) >= 0 {
		k++
	}
	if j == i || k == j {
		return token{}, i, nil
	}
	if dot == i || dot == j-1 {
		return token{}, 0, errors.New("a point needs digits on both sides, like 0.1₂")
	}
	b := 0
	for _, r := range rs[j:k] {
		b = min(b*10+digit(r, subs), 99)
	}
	if b < 2 || b > 36 {
		return token{}, 0, errors.New("a base must be from 2 to 36")
	}
	n, places := new(big.Int), 0
	for at, r := range rs[i:j] {
		if r == '.' {
			continue
		}
		v := int(r - '0')
		if !isDigit(r) {
			v = int(r-'A') + 10
		}
		if v >= b {
			return token{}, 0, fmt.Errorf("%c is not a digit in base %d", r, b)
		}
		n.Mul(n, big.NewInt(int64(b)))
		n.Add(n, big.NewInt(int64(v)))
		if dot >= 0 && i+at > dot {
			places++
		}
	}
	d := new(big.Int).Exp(big.NewInt(int64(b)), big.NewInt(int64(places)), nil)
	return token{kind: tNum, text: string(rs[i:k]), num: new(big.Rat).SetFrac(n, d)}, k, nil
}

func isDigit(r rune) bool { return '0' <= r && r <= '9' }

// isLetter leaves out modifier letters such as ⁿ, which look like exponents.
func isLetter(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Lm, r) }

// isBlank reports whether r is a space or an invisible character,
// such as the non-breaking spaces in text copied from a PDF.
func isBlank(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }

// digit returns the value of r in a list of digits, such as superscripts, or -1.
func digit(r rune, digits []rune) int {
	for i, s := range digits {
		if r == s {
			return i
		}
	}
	return -1
}

// Parser, loosest to tightest:
//
//	cases   = expr [if expr {, expr if expr} [, expr otherwise]]
//	expr    = ratio {relop ratio} | ratio (∈ | ∉) set
//	ratio   = sum {: sum}
//	sum     = [- | +] term {(+ | -) term}
//	term    = product {(× | ÷ | of) product}
//	product = power {power}, written side by side: 2x, 4ac, 2√3, 2(x + 1)
//	power   = primary [!] [°] [exponent] [%]
//	primary = number | letters | true | false | ( cases ) | |expr| | ⌊expr⌋ | ⌈expr⌉ | radical
//	radical = (√ | ∛ | ∜ | exponent √) power
//
// Cases may be a whole line, the right side of a let, or inside parentheses.
// A sign may only start a sum, so two symbols in a row, as in 5 - -3, are an error.
//
// A run of letters is a function if one has that name, as in sin x or gcd(12, 18).
// Otherwise each letter is a variable, so 4ac is 4 × a × c.

// A node is one piece of a parsed line. Op is "num", "bool", "name", "call",
// "cases", "chain", "mod", "Σ", "Π", "neg", "pos", "^", "%", "!", "°", "abs", "floor", "ceil",
// "root", "ratio", "∈", "∉", or a two-sided operator such as "+" or "≤".
type node struct {
	op   string
	val  value    // for num and bool
	name string   // for name and call, and the set for ∈ and ∉
	k    int      // for root: 2 for √, 3 for ∛
	ops  []string // for chain: the comparisons between the kids
	fn   callable // for call
	kids []*node
}

type parser struct {
	toks   []token
	pos    int
	env    *env
	params []string  // the values of the function being defined
	self   *function // the function being defined, so it can call itself
	abs    int       // how many |...| the parser is inside
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) next() token {
	t := p.toks[p.pos]
	p.pos++
	return t
}

func (p *parser) isOp(s string) bool {
	t := p.peek()
	return t.kind == tOp && t.text == s
}

func (p *parser) isWord(s string) bool {
	t := p.peek()
	return t.kind == tWord && t.text == s
}

func (p *parser) isRelop() bool {
	t := p.peek()
	return t.kind == tOp && isRelop(t.text)
}

func isRelop(op string) bool { return op != "" && strings.Contains("=≠<>≤≥", op) }

func isSet(s string) bool { return s != "" && strings.Contains(sets, s) }

// isRadical reports whether a radical starts here: √, ∛, ∜, or an index then √.
func (p *parser) isRadical() bool {
	t := p.peek()
	if t.kind == tSup {
		u := p.toks[p.pos+1]
		return u.kind == tOp && u.text == "√"
	}
	return t.kind == tOp && t.text != "" && strings.Contains("√∛∜", t.text)
}

// isVar reports whether name is a variable here: a value of the function
// being defined, a name already defined, or a constant like π.
func (p *parser) isVar(name string) bool {
	_, ok := p.env.names[name]
	return ok || slices.Contains(p.params, name) || constants[name] != nil
}

// function returns the function with this name, or nil.
func (p *parser) function(name string) callable {
	if p.self != nil && p.self.name == name {
		return p.self
	}
	return p.env.function(name)
}

// startsValue reports whether a value starts here, to multiply side by side.
// A number does not: 2 3 is an error.
func (p *parser) startsValue() bool {
	t := p.peek()
	switch {
	case t.kind == tName || p.isRadical():
		return true
	case t.kind != tOp:
		return false
	}
	return t.text == "(" || t.text == "⌊" || t.text == "⌈" || t.text == "Σ" || t.text == "Π" || t.text == "|" && p.abs == 0
}

// startsCall reports whether a call to a function starts here.
func (p *parser) startsCall() bool {
	t := p.peek()
	return t.kind == tName && !p.isVar(t.text) && p.function(t.text) != nil
}

// end checks that nothing is left over after a whole expression.
func (p *parser) end() error {
	t := p.peek()
	if t.kind == tEnd {
		return nil
	}
	prev := p.toks[p.pos-1]
	switch {
	case t.kind == tWord && (t.text == "if" || t.text == "otherwise"):
		return errors.New("put cases in their own parentheses, like (1 if x > 0, 0 otherwise)")
	case t.kind == tWord && t.text != "true" && t.text != "false":
		return word(t)
	case t.kind == tOp && t.text == ")":
		return errors.New(") has no matching (")
	case t.kind == tOp && t.text == "|":
		return errors.New("| has no matching |")
	case t.kind == tOp && t.text == "⌋":
		return errors.New("⌋ has no matching ⌊")
	case t.kind == tOp && t.text == "⌉":
		return errors.New("⌉ has no matching ⌈")
	case t.kind == tOp && t.text == ",":
		return errors.New("put commas only between cases, or between the values of a function")
	case t.kind == tSup && prev.kind == tSup:
		return errors.New("write one exponent, like 2²³, or use parentheses, like (2²)³")
	case t.kind == tOp && t.text == "≈":
		return errApprox
	}
	return fmt.Errorf("put a symbol like + or × between %s and %s", prev.text, t.text)
}

// wantValue explains why t, just read, cannot start a value.
func (p *parser) wantValue(t token) error {
	var prev token
	if p.pos >= 2 {
		prev = p.toks[p.pos-2]
	}
	switch {
	case t.kind == tWord:
		return word(t)
	case t.kind != tOp:
	case t.text == "≈":
		return errApprox
	case isSet(t.text):
		return fmt.Errorf("%s is a set; use it after ∈, like 5 ∈ %s", t.text, t.text)
	case t.text == "-" || t.text == "+":
		if u := p.peek(); u.kind == tNum {
			return fmt.Errorf("put %s%s in parentheses: (%s%s)", t.text, u.text, t.text, u.text)
		}
		return errors.New("put the negative in parentheses, like 5 - (-3)")
	case prev.text == "(" && t.text == ")":
		return errors.New("() has nothing inside")
	}
	if p.pos >= 2 && (prev.kind == tOp || prev.kind == tWord) {
		return fmt.Errorf("%s needs something after it", prev.text)
	}
	if t.text == ")" {
		return errors.New(") has no matching (")
	}
	return fmt.Errorf("%s needs something before it", t.text)
}

var errApprox = errors.New("≈ is not supported yet; pfm shows the decimal with each answer, like 1/3 ≈ 0.3333333333")

func word(t token) error {
	switch t.text {
	case "let":
		return errors.New("let must start the line")
	case "of":
		return errors.New("of needs a number before it, like 3/4 of 20")
	case "mod":
		return errors.New("mod needs a number before it, like 17 mod 5")
	case "if":
		return errors.New("if needs a value before it, like x if x ≥ 0")
	case "otherwise":
		return errors.New("otherwise needs a value before it, like 0 otherwise")
	}
	return fmt.Errorf("%s is not supported yet", t.text)
}

func subscript(t token) error {
	return fmt.Errorf("small numbers below a name are only for log, like log₂ 8; %s is not log", t.text)
}

// cases reads a value, or a function by cases: x if x ≥ 0, -x otherwise.
func (p *parser) cases() (*node, error) {
	v, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.isWord("otherwise") {
		return nil, errors.New("otherwise needs a case before it, like 1 if x > 0, 0 otherwise")
	}
	if !p.isWord("if") {
		return v, nil
	}
	n := &node{op: "cases"}
	for {
		var cond *node
		switch {
		case p.isWord("if"):
			p.next()
			if cond, err = p.expr(); err != nil {
				return nil, err
			}
		case p.isWord("otherwise"):
			p.next()
			if p.isOp(",") {
				return nil, errors.New("otherwise must be the last case")
			}
			cond = &node{op: "bool", val: true}
		default:
			return nil, errors.New("each case needs if or otherwise, like 0 otherwise")
		}
		n.kids = append(n.kids, v, cond)
		if !p.isOp(",") {
			return n, nil
		}
		p.next()
		if v, err = p.expr(); err != nil {
			return nil, err
		}
	}
}

// expr reads a value, a comparison, or a chain of them: 0 ≤ x < 1.
func (p *parser) expr() (*node, error) {
	a, err := p.ratio()
	if err != nil {
		return nil, err
	}
	chained := errors.New("∈ and ∉ do not chain; write one at a time")
	if p.isOp("∈") || p.isOp("∉") {
		op := p.next().text
		if !isSet(p.peek().text) {
			return nil, fmt.Errorf("%s needs a set after it: ℕ, ℤ, ℚ, or ℝ", op)
		}
		if a = (&node{op: op, name: p.next().text, kids: []*node{a}}); p.isRelop() || p.isOp("∈") || p.isOp("∉") {
			return nil, chained
		}
		return a, nil
	}
	if !p.isRelop() {
		return a, nil
	}
	n := &node{op: "chain", kids: []*node{a}}
	for p.isRelop() {
		n.ops = append(n.ops, p.next().text)
		b, err := p.ratio()
		if err != nil {
			return nil, err
		}
		n.kids = append(n.kids, b)
	}
	if p.isOp("∈") || p.isOp("∉") {
		return nil, chained
	}
	if len(n.ops) == 1 {
		return &node{op: n.ops[0], kids: n.kids}, nil
	}
	return n, nil
}

func (p *parser) ratio() (*node, error) {
	a, err := p.sum()
	if err != nil || !p.isOp(":") {
		return a, err
	}
	n := &node{op: "ratio", kids: []*node{a}}
	for p.isOp(":") {
		p.next()
		b, err := p.sum()
		if err != nil {
			return nil, err
		}
		n.kids = append(n.kids, b)
	}
	return n, nil
}

func (p *parser) sum() (*node, error) {
	sign := ""
	if p.isOp("-") || p.isOp("+") {
		sign = map[string]string{"-": "neg", "+": "pos"}[p.next().text]
	}
	a, err := p.term()
	if err != nil {
		return nil, err
	}
	if sign != "" {
		a = &node{op: sign, kids: []*node{a}}
	}
	for p.isOp("+") || p.isOp("-") {
		op := p.next().text
		b, err := p.term()
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	}
	return a, nil
}

func (p *parser) term() (*node, error) {
	a, err := p.product(false)
	if err != nil {
		return nil, err
	}
	for p.isOp("×") || p.isOp("÷") || p.isWord("of") || p.isWord("mod") {
		op := p.next().text
		if op == "of" {
			op = "×"
		}
		b, err := p.product(false)
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	}
	return a, nil
}

// product reads values written side by side, which multiply: 4ac.
// The value after sin, as in sin 2x, stops before another function: sin x cos x.
func (p *parser) product(arg bool) (*node, error) {
	a, err := p.power()
	if err != nil {
		return nil, err
	}
	for p.startsValue() && !(arg && p.startsCall()) {
		b, err := p.power()
		if err != nil {
			return nil, err
		}
		a = &node{op: "×", kids: []*node{a, b}}
	}
	return a, nil
}

func (p *parser) power() (*node, error) {
	a, err := p.primary()
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"!", "°"} {
		if p.isOp(op) {
			p.next()
			a = &node{op: op, kids: []*node{a}}
		}
	}
	if t := p.peek(); t.kind == tSup && !p.isRadical() {
		p.next()
		e, err := p.reread(t.up)
		if err != nil {
			return nil, err
		}
		a = &node{op: "^", kids: []*node{a, e}}
	}
	if p.isOp("%") {
		p.next()
		a = &node{op: "%", kids: []*node{a}}
	}
	return a, nil
}

// reread reads an exponent or a limit, written plainly, such as n-1 for ⁿ⁻¹.
func (p *parser) reread(s string) (*node, error) {
	toks, err := lex(s)
	if err != nil {
		return nil, err
	}
	q := *p
	q.toks, q.pos, q.abs = toks, 0, 0
	n, err := q.sum()
	if err != nil {
		return nil, err
	}
	return n, q.end()
}

func (p *parser) radical() (*node, error) {
	t := p.next()
	k := map[string]int{"√": 2, "∛": 3, "∜": 4}[t.text]
	if t.kind == tSup {
		if t.exp == nil || t.exp.Cmp(big.NewInt(2)) < 0 || t.exp.Cmp(big.NewInt(maxIndex)) > 0 {
			return nil, fmt.Errorf("the small number before √ must be from 2 to %d", maxIndex)
		}
		k = int(t.exp.Int64())
		p.next()
	}
	a, err := p.power()
	if err != nil {
		return nil, err
	}
	return &node{op: "root", k: k, kids: []*node{a}}, nil
}

func (p *parser) primary() (*node, error) {
	if p.isRadical() {
		return p.radical()
	}
	t := p.next()
	switch {
	case t.kind == tNum:
		if size(t.num) > limit {
			return nil, errTooLarge
		}
		return &node{op: "num", val: t.num}, nil
	case t.kind == tName:
		return p.letters(t)
	case t.kind == tWord && (t.text == "true" || t.text == "false"):
		return &node{op: "bool", val: t.text == "true"}, nil
	case t.kind == tOp && t.text == "(":
		return p.inside(p.cases, "(", ")", 0)
	case t.kind == tOp && t.text == "|":
		n, err := p.inside(p.expr, "|", "|", p.abs+1)
		return &node{op: "abs", kids: []*node{n}}, err
	case t.kind == tOp && t.text == "⌊":
		n, err := p.inside(p.expr, "⌊", "⌋", 0)
		return &node{op: "floor", kids: []*node{n}}, err
	case t.kind == tOp && t.text == "⌈":
		n, err := p.inside(p.expr, "⌈", "⌉", 0)
		return &node{op: "ceil", kids: []*node{n}}, err
	case t.kind == tOp && (t.text == "Σ" || t.text == "Π"):
		return p.series(t)
	}
	return nil, p.wantValue(t)
}

// series reads a sum or product, just after its Σ or Π, as in Σₖ₌₁ⁿ k².
// It takes what follows up to the next + or -: Σₖ₌₀ⁿ 1/k! sums 1/k!, and Σₖ₌₁ⁿ k² + 1 is (Σₖ₌₁ⁿ k²) + 1.
func (p *parser) series(t token) (*node, error) {
	bad := fmt.Errorf("%s needs limits, like %sₖ₌₁ⁿ k", t.text, t.text)
	k, from, ok := strings.Cut(t.sub, "=")
	if !ok || utf8.RuneCountInString(k) != 1 || !isName([]rune(k)[0]) || p.peek().kind != tSup {
		return nil, bad
	}
	lo, err := p.reread(from)
	if err != nil {
		return nil, err
	}
	hi, err := p.reread(p.next().up)
	if err != nil {
		return nil, err
	}
	outer := p.params
	p.params = append(slices.Clip(outer), k)
	body, err := p.term()
	p.params = outer
	if err != nil {
		return nil, err
	}
	return &node{op: t.text, name: k, kids: []*node{lo, hi, body}}, nil
}

// inside reads what is between brackets, such as ( and ), after the opening one.
func (p *parser) inside(read func() (*node, error), open, close string, abs int) (*node, error) {
	outer := p.abs
	p.abs = abs
	n, err := read()
	p.abs = outer
	switch {
	case err != nil:
		return nil, err
	case p.isOp(close):
		p.next()
		return n, nil
	case p.peek().kind == tEnd:
		return nil, fmt.Errorf("%s has no matching %s", open, close)
	}
	return nil, p.end()
}

// letters reads a run of letters: a variable, a call, or variables side by side.
func (p *parser) letters(t token) (*node, error) {
	if t.sub != "" && t.text != "log" {
		return nil, subscript(t)
	}
	if v, ok := p.env.names[t.text]; ok && !slices.Contains(p.params, t.text) {
		return &node{op: "num", val: v}, nil // a definition keeps the value the name had when it was written
	}
	if p.isVar(t.text) {
		return &node{op: "name", name: t.text}, nil
	}
	if f := p.function(t.text); f != nil {
		return p.call(t, f)
	}
	rs := []rune(t.text)
	if len(rs) == 1 {
		return nil, p.undefined(t)
	}
	for i, r := range rs {
		s := string(r)
		if !p.isVar(s) && !(i == len(rs)-1 && p.function(s) != nil) {
			return nil, fmt.Errorf("%s is not a function pfm knows, and %s is not defined", t.text, s)
		}
	}
	// Split the letters, so 4ac is 4 × a × c.
	var split []token
	for _, r := range rs {
		split = append(split, token{kind: tName, text: string(r)})
	}
	p.toks = slices.Concat(p.toks[:p.pos-1], split, p.toks[p.pos:])
	p.pos--
	return p.primary()
}

// undefined explains a letter that is not defined.
func (p *parser) undefined(t token) error {
	switch {
	case p.isOp("("):
		return fmt.Errorf("%s is not defined (use let %s(x) = ...)", t.text, t.text)
	case t.text == "x" && p.pos >= 2 && p.toks[p.pos-2].kind == tNum && p.peek().kind == tNum:
		return errors.New("x is not defined; for times, use * or ×")
	}
	return fmt.Errorf("%s is not defined (use let %s = ...)", t.text, t.text)
}

// call reads a call of f, just after its name: f(5), gcd(12, 18), sin x,
// sin²x, sin⁻¹ x, or log₂ 8.
func (p *parser) call(t token, f callable) (*node, error) {
	name := t.text
	var power *node
	if s := p.peek(); s.kind == tSup {
		p.next()
		if s.up != "-1" {
			e, err := p.reread(s.up)
			if err != nil {
				return nil, err
			}
			power = e
		} else if b, ok := f.(*builtin); ok && b.inv != nil {
			f, name = b.inv, b.inv.name
		} else {
			return nil, fmt.Errorf("inverse functions are not supported yet, so %s⁻¹ is not defined", name)
		}
	}
	var args []*node
	if t.sub != "" {
		b, _ := new(big.Rat).SetString(t.sub)
		if b.Cmp(big.NewRat(2, 1)) < 0 {
			return nil, errors.New("the base of a log must be 2 or more")
		}
		args = append(args, &node{op: "num", val: b})
		f, name = logBase, t.text+subText(t.sub)
	}
	given := len(args)
	switch {
	case p.isOp("("):
		p.next()
		for {
			a, err := p.expr()
			if err != nil {
				return nil, err
			}
			if p.isWord("if") {
				return nil, fmt.Errorf("put cases in their own parentheses, like %s((1 if x > 0, 0 otherwise))", name)
			}
			args = append(args, a)
			if !p.isOp(",") {
				break
			}
			p.next()
		}
		if p.peek().kind == tEnd {
			return nil, errors.New("( has no matching )")
		}
		if !p.isOp(")") {
			return nil, p.end()
		}
		p.next()
	case f.arity()-given == 1 && (p.startsValue() || p.peek().kind == tNum):
		a, err := p.product(true)
		if err != nil {
			return nil, err
		}
		args = append(args, a)
	case f.arity()-given == 1:
		return nil, fmt.Errorf("%s needs a value, like %s(x)", name, name)
	default:
		return nil, fmt.Errorf("%s needs %d values, like %s(a, b)", name, f.arity()-given, name)
	}
	if want, got := f.arity()-given, len(args)-given; got != want {
		return nil, fmt.Errorf("%s takes %s, not %d", name, values(want), got)
	}
	n := &node{op: "call", fn: f, name: name, kids: args}
	if power != nil {
		n = &node{op: "^", kids: []*node{n, power}}
	}
	return n, nil
}

// subText writes digits as subscripts: 2 as ₂.
func subText(s string) string {
	var b strings.Builder
	for _, c := range s {
		b.WriteRune(subs[c-'0'])
	}
	return b.String()
}

func values(n int) string {
	if n == 1 {
		return "1 value"
	}
	return fmt.Sprintf("%d values", n)
}
