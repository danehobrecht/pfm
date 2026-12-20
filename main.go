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
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	in := os.Stdin
	switch {
	case len(os.Args) == 2 && isFile(os.Args[1]):
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "pfm:", err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	case len(os.Args) >= 2:
		// The arguments are one line of math: pfm '2 * 3'.
		line := strings.TrimFunc(strings.Join(os.Args[1:], " "), isBlank)
		if line == "" {
			fmt.Fprintln(os.Stderr, "usage: pfm [file.pfm | math]")
			os.Exit(2)
		}
		s, err := statement(line, map[string]value{})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if s != "" {
			fmt.Println(s)
		}
		return
	case isTerminal(in):
		prompt(in, os.Stdout)
		return
	}
	if err := run(in, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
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
// An error is printed too, and the prompt goes on. Names carry over from line to line.
func prompt(r io.Reader, w io.Writer) {
	names := map[string]value{}
	sc := bufio.NewScanner(r)
	fmt.Fprint(w, "pfm> ")
	for sc.Scan() {
		if line := strings.TrimFunc(sc.Text(), isBlank); line != "" {
			s, err := statement(line, names)
			if err != nil {
				s = err.Error()
			}
			if s != "" {
				fmt.Fprintln(w, s)
			}
		}
		fmt.Fprint(w, "pfm> ")
	}
	fmt.Fprintln(w)
}

// run reads statements from r, one per line, and writes each result to w.
// It stops at the first error, which names the line and shows it.
func run(r io.Reader, w io.Writer) error {
	src, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	names := map[string]value{}
	for i, line := range strings.Split(string(src), "\n") {
		line = strings.TrimFunc(line, isBlank)
		if line == "" {
			continue
		}
		s, err := statement(line, names)
		if err != nil {
			return fmt.Errorf("line %d: %v\n    %s", i+1, err, strings.ToValidUTF8(line, "�"))
		}
		if s != "" {
			fmt.Fprintln(w, s)
		}
	}
	return nil
}

// statement runs one line and returns what to print, or "" for a let.
func statement(line string, names map[string]value) (string, error) {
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
	p := &parser{toks: toks, names: names}
	name := ""
	if p.isWord("let") {
		p.next()
		t := p.next()
		if t.kind == tWord {
			return "", fmt.Errorf("%s is a reserved word", t.text)
		}
		if t.kind != tName {
			return "", errors.New("let needs a name, like let x = 4")
		}
		if !p.isOp("=") {
			return "", fmt.Errorf("let needs =, like let %s = 4", t.text)
		}
		p.next()
		if _, ok := names[t.text]; ok {
			return "", fmt.Errorf("%s is already defined", t.text)
		}
		name = t.text
	}
	approx := p.isOp("≈") && name == ""
	if approx {
		p.next()
	}
	n, err := p.expr()
	if err != nil {
		return "", err
	}
	if err := p.end(); err != nil {
		return "", err
	}
	c := &calc{names: names, approx: approx}
	v, err := c.eval(n)
	if err != nil {
		return "", err
	}
	if name != "" {
		names[name] = v
		return "", nil
	}
	return c.show(v)
}

// Shortcodes

var shortcodes = map[string]string{
	"times":        "×",
	"lessthan":     "<",
	"greaterthan":  ">",
	"notequal":     "≠",
	"lessequal":    "≤",
	"greaterequal": "≥",
	"squared":      "²",
	"cubed":        "³",
	"approx":       "≈",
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
)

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

// isCodeName reports whether s matches [a-zA-Z][a-z0-9-]*.
// A capital first letter is for capital Greek letters, like :Delta:.
func isCodeName(s string) bool {
	for i, c := range s {
		if !('a' <= c && c <= 'z' || i == 0 && 'A' <= c && c <= 'Z' || i > 0 && ('0' <= c && c <= '9' || c == '-')) {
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
		return script(n, sups, true)
	}
	if n, ok := strings.CutPrefix(name, "base"); ok {
		return script(n, subs, false)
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

// unknown explains an unknown shortcode, suggesting the likely one.
func unknown(name string) error {
	msg := fmt.Sprintf(":%s: is not a known symbol", name)
	switch s := nearest(name); {
	case strings.HasPrefix(name, "power"):
		msg += "; write powers like :power2: or :power-1:"
	case strings.HasPrefix(name, "base"):
		msg += "; write bases like :base2: or :base16:"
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
	tName      // a name
	tWord      // a reserved word
	tSup       // an exponent, in exp
	tOp        // an operator, parenthesis, or set
)

type token struct {
	kind kind
	text string
	num  *big.Rat
	exp  *big.Int
}

var reserved = map[string]bool{
	"let": true, "true": true, "false": true, "if": true, "otherwise": true,
	"of": true,
}

// same maps each keyboard spelling of an operator to the one symbol used inside pfm.
var same = map[rune]string{'*': "×", '/': "÷", '−': "-"}

const (
	ops  = "+-×÷=≠<>≤≥()%:≈√∛∜∈∉" + sets
	sets = "ℕℤℚℝ"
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
			t, i, err = number(rs, i)
			if err != nil {
				return nil, err
			}
			toks = append(toks, t)
		case isLetter(r) && !strings.ContainsRune(sets, r):
			j := i + 1
			for j < len(rs) && (isLetter(rs[j]) || isDigit(rs[j])) {
				j++
			}
			t := token{kind: tName, text: string(rs[i:j])}
			if reserved[t.text] {
				t.kind = tWord
			}
			toks = append(toks, t)
			i = j
		case r == '⁻' || digit(r, sups) >= 0:
			j := i
			if r == '⁻' {
				j++
			}
			d := j
			e := new(big.Int)
			for ; j < len(rs) && digit(rs[j], sups) >= 0; j++ {
				e.Mul(e, big.NewInt(10))
				e.Add(e, big.NewInt(int64(digit(rs[j], sups))))
			}
			if j == d {
				return nil, errors.New("⁻ must be followed by superscript digits, like ⁻¹")
			}
			if r == '⁻' {
				e.Neg(e)
			}
			toks = append(toks, token{kind: tSup, text: string(rs[i:j]), exp: e})
			i = j
		case r == bar:
			return nil, errors.New("a repeat bar goes over the last digits after the point, like 0.16̅")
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
			if !ok {
				return nil, fmt.Errorf("%c is not a symbol pfm knows", r)
			}
			toks = append(toks, token{kind: tOp, text: op})
			i++
		}
	}
	return append(toks, token{kind: tEnd}), nil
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
//	expr    = ratio [relop ratio | (∈ | ∉) set]
//	ratio   = sum {: sum}
//	sum     = [- | +] term {(+ | -) term}
//	term    = factor {(× | ÷ | of) factor}
//	factor  = power [radical], the radical only after a number: 2√3
//	power   = primary [exponent] [%]
//	primary = number | name | true | false | ( expr ) | radical
//	radical = (√ | ∛ | ∜ | exponent √) power
//
// A sign may only start a sum, so two symbols in a row, as in 5 - -3, are an error.

// A node is one piece of a parsed line. Op is "num", "bool", "name", "neg",
// "pos", "^", "%", "root", "ratio", "∈", "∉", or a two-sided operator such as "+" or "≤".
type node struct {
	op   string
	val  value    // for num and bool
	name string   // for name, and the set for ∈ and ∉
	exp  *big.Int // for ^
	k    int      // for root: 2 for √, 3 for ∛
	kids []*node
}

type parser struct {
	toks  []token
	pos   int
	names map[string]value // read only, to explain mistakes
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

// end checks that nothing is left over after a whole expression.
func (p *parser) end() error {
	t := p.peek()
	if t.kind == tEnd {
		return nil
	}
	prev := p.toks[p.pos-1]
	switch {
	case t.kind == tWord && t.text != "true" && t.text != "false":
		return word(t)
	case t.kind == tOp && t.text == ")":
		return errors.New(") has no matching (")
	case t.kind == tSup && prev.kind == tSup:
		return errors.New("write one exponent, like 2²³, or use parentheses, like (2²)³")
	case t.kind == tOp && t.text == "≈":
		return errors.New("≈ must start a line without let, like ≈ 1/3")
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
		return errors.New("≈ must start a line without let, like ≈ 1/3")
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

func word(t token) error {
	switch t.text {
	case "let":
		return errors.New("let must start the line")
	case "of":
		return errors.New("of needs a number before it, like 3/4 of 20")
	}
	return fmt.Errorf("%s is not supported yet", t.text)
}

func (p *parser) expr() (*node, error) {
	a, err := p.ratio()
	if err != nil {
		return nil, err
	}
	switch {
	case p.isOp("∈") || p.isOp("∉"):
		op := p.next().text
		if !isSet(p.peek().text) {
			return nil, fmt.Errorf("%s needs a set after it: ℕ, ℤ, ℚ, or ℝ", op)
		}
		a = &node{op: op, name: p.next().text, kids: []*node{a}}
	case p.isRelop():
		op := p.next().text
		b, err := p.ratio()
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	default:
		return a, nil
	}
	if p.isRelop() || p.isOp("∈") || p.isOp("∉") {
		return nil, errors.New("comparisons do not chain; compare two things at a time")
	}
	return a, nil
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
	a, err := p.factor()
	if err != nil {
		return nil, err
	}
	for p.isOp("×") || p.isOp("÷") || p.isWord("of") {
		op := p.next().text
		if op == "of" {
			op = "×"
		}
		b, err := p.factor()
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	}
	return a, nil
}

func (p *parser) factor() (*node, error) {
	start := p.peek()
	a, err := p.power()
	if err != nil || start.kind != tNum || !p.isRadical() {
		return a, err
	}
	b, err := p.radical()
	if err != nil {
		return nil, err
	}
	return &node{op: "×", kids: []*node{a, b}}, nil
}

func (p *parser) power() (*node, error) {
	a, err := p.primary()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind == tSup {
		p.next()
		a = &node{op: "^", exp: t.exp, kids: []*node{a}}
	}
	if p.isOp("%") {
		p.next()
		a = &node{op: "%", kids: []*node{a}}
	}
	return a, nil
}

func (p *parser) radical() (*node, error) {
	t := p.next()
	k := map[string]int{"√": 2, "∛": 3, "∜": 4}[t.text]
	if t.kind == tSup {
		if t.exp.Cmp(big.NewInt(2)) < 0 || t.exp.Cmp(big.NewInt(maxIndex)) > 0 {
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
		if u := p.peek(); u.kind == tName {
			if _, ok := p.names[u.text]; !ok {
				return nil, fmt.Errorf("%s is not defined; for times, use * or ×", u.text)
			}
			return nil, fmt.Errorf("put × between %s and %s", t.text, u.text)
		}
		if p.isOp("(") {
			return nil, fmt.Errorf("put × between %s and (", t.text)
		}
		if size(t.num) > limit {
			return nil, errTooLarge
		}
		return &node{op: "num", val: t.num}, nil
	case t.kind == tName:
		if p.isOp("(") {
			if _, ok := p.names[t.text]; ok {
				return nil, fmt.Errorf("%s is a number, not a function; for times, write %s × (...)", t.text, t.text)
			}
			return nil, errors.New("functions are not supported yet")
		}
		return &node{op: "name", name: t.text}, nil
	case t.kind == tWord && (t.text == "true" || t.text == "false"):
		return &node{op: "bool", val: t.text == "true"}, nil
	case t.kind == tOp && t.text == "(":
		n, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind == tEnd {
			return nil, errors.New("( has no matching )")
		}
		if !p.isOp(")") {
			return nil, p.end()
		}
		p.next()
		return n, nil
	}
	return nil, p.wantValue(t)
}
