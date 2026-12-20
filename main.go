// Pfm reads a file of math written the way a textbook writes it
// and prints the answers.
package main

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: pfm file.pfm")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "pfm:", err)
		os.Exit(1)
	}
	defer f.Close()
	if err := run(f, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// A value is a *big.Rat or a bool.
type value any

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
		v, err := statement(line, names)
		if err != nil {
			return fmt.Errorf("line %d: %v\n    %s", i+1, err, strings.ToValidUTF8(line, "�"))
		}
		if v != nil {
			fmt.Fprintln(w, format(v))
		}
	}
	return nil
}

// statement runs one line. It returns nil for a let.
func statement(line string, names map[string]value) (value, error) {
	if !utf8.ValidString(line) {
		return nil, errors.New("this line has characters that are not valid text; save the file as UTF-8")
	}
	line, err := expand(line)
	if err != nil {
		return nil, err
	}
	toks, err := lex(line)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, names: names}
	name := ""
	if p.isWord("let") {
		p.next()
		t := p.next()
		if t.kind == tWord {
			return nil, fmt.Errorf("%s is a reserved word", t.text)
		}
		if t.kind != tName {
			return nil, errors.New("let needs a name, like let x = 4")
		}
		if !p.isOp("=") {
			return nil, fmt.Errorf("let needs =, like let %s = 4", t.text)
		}
		p.next()
		if _, ok := names[t.text]; ok {
			return nil, fmt.Errorf("%s is already defined", t.text)
		}
		name = t.text
	}
	n, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.end(); err != nil {
		return nil, err
	}
	v, err := eval(n, names)
	if err != nil {
		return nil, err
	}
	if name == "" {
		return v, nil
	}
	names[name] = v
	return nil, nil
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
}

var sups = []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")

// expand replaces each :name: in line with its symbol.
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
			return "", errors.New("a colon must start a symbol name, like :times:")
		}
		sym, ok := symbol(rest[:j])
		if !ok {
			return "", unknown(rest[:j])
		}
		b.WriteString(sym)
		line = rest[j+1:]
	}
}

// isCodeName reports whether s matches [a-z][a-z0-9-]*.
func isCodeName(s string) bool {
	for i, c := range s {
		if !('a' <= c && c <= 'z' || i > 0 && ('0' <= c && c <= '9' || c == '-')) {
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
	n, ok := strings.CutPrefix(name, "power")
	if !ok {
		return "", false
	}
	var b strings.Builder
	if m, ok := strings.CutPrefix(n, "-"); ok {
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
		b.WriteRune(sups[c-'0'])
	}
	return b.String(), true
}

// unknown explains an unknown shortcode, suggesting the likely one.
func unknown(name string) error {
	msg := fmt.Sprintf(":%s: is not a known symbol", name)
	if strings.HasPrefix(name, "power") {
		msg += "; write powers like :power2: or :power-1:"
	} else if s := nearest(name); s != "" {
		msg += fmt.Sprintf("; did you mean :%s:?", s)
	}
	return errors.New(msg)
}

// nearest returns the shortcode name within two typos of s, or "".
func nearest(s string) string {
	var names []string
	for k := range shortcodes {
		names = append(names, k)
	}
	sort.Strings(names)
	best, most := "", 3
	for _, k := range names {
		if d := distance(s, k); d < most {
			best, most = k, d
		}
	}
	return best
}

// distance counts the letters to add, remove, or change to turn a into b.
func distance(a, b string) int {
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
		}
		prev = cur
	}
	return prev[len(b)]
}

// Lexer

type kind int

const (
	tEnd  kind = iota
	tNum       // digits, in num
	tName      // a name
	tWord      // a reserved word
	tSup       // an exponent, in exp
	tOp        // an operator or parenthesis
)

type token struct {
	kind kind
	text string
	num  *big.Int
	exp  *big.Int
}

var reserved = map[string]bool{
	"let": true, "true": true, "false": true, "if": true, "otherwise": true,
}

// same maps each keyboard spelling of an operator to the one symbol used inside pfm.
var same = map[rune]string{'*': "×", '/': "÷", '−': "-"}

const ops = "+-×÷=≠<>≤≥()"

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
		r := rs[i]
		switch {
		case isBlank(r):
			i++
		case isDigit(r) || r == '.' && i+1 < len(rs) && isDigit(rs[i+1]):
			j := i
			for j < len(rs) && isDigit(rs[j]) {
				j++
			}
			if j < len(rs) && rs[j] == '.' {
				return nil, decimal(rs[i:], j-i)
			}
			n, _ := new(big.Int).SetString(string(rs[i:j]), 10)
			toks = append(toks, token{kind: tNum, text: string(rs[i:j]), num: n})
			i = j
		case isLetter(r):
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
		case r == '⁻' || supDigit(r) >= 0:
			j := i
			if r == '⁻' {
				j++
			}
			d := j
			e := new(big.Int)
			for ; j < len(rs) && supDigit(rs[j]) >= 0; j++ {
				e.Mul(e, big.NewInt(10))
				e.Add(e, big.NewInt(int64(supDigit(rs[j]))))
			}
			if j == d {
				return nil, errors.New("⁻ must be followed by superscript digits, like ⁻¹")
			}
			if r == '⁻' {
				e.Neg(e)
			}
			toks = append(toks, token{kind: tSup, text: string(rs[i:j]), exp: e})
			i = j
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

// decimal explains a decimal number that starts rs, with its dot at rs[dot],
// giving it as an exact fraction when it can.
func decimal(rs []rune, dot int) error {
	k := dot + 1
	for k < len(rs) && isDigit(rs[k]) {
		k++
	}
	if k == dot+1 {
		return errors.New("decimals are not supported yet; use a fraction like 3/2")
	}
	n, _ := new(big.Int).SetString(string(rs[:dot])+string(rs[dot+1:k]), 10)
	d := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(k-dot-1)), nil)
	r := new(big.Rat).SetFrac(n, d)
	return fmt.Errorf("decimals are not supported yet; %s is %s", string(rs[:k]), r.RatString())
}

func isDigit(r rune) bool { return '0' <= r && r <= '9' }

// isLetter leaves out modifier letters such as ⁿ, which look like exponents.
func isLetter(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Lm, r) }

// isBlank reports whether r is a space or an invisible character,
// such as the non-breaking spaces in text copied from a PDF.
func isBlank(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }

// supDigit returns the value of a superscript digit, or -1.
func supDigit(r rune) int {
	for i, s := range sups {
		if r == s {
			return i
		}
	}
	return -1
}

// Parser, loosest to tightest:
//
//	expr    = sum [relop sum]
//	sum     = term {(+ | -) term}
//	term    = unary {(× | ÷) unary}
//	unary   = (- | +) unary | power
//	power   = primary [exponent]
//	primary = number | name | true | false | ( expr )

// A node is one piece of a parsed line. Op is "num", "bool", "name",
// "neg", "pos", "^", or a two-sided operator such as "+" or "≤".
type node struct {
	op   string
	val  value    // for num and bool
	name string   // for name
	exp  *big.Int // for ^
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

func isRelop(op string) bool { return strings.Contains("=≠<>≤≥", op) }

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
	}
	return fmt.Errorf("put a symbol like + or × between %s and %s", prev.text, t.text)
}

// wantValue explains why t, just read, cannot start a value.
func (p *parser) wantValue(t token) error {
	if t.kind == tWord {
		return word(t)
	}
	if p.pos >= 2 {
		prev := p.toks[p.pos-2]
		if prev.kind == tOp {
			if prev.text == "(" && t.text == ")" {
				return errors.New("() has nothing inside")
			}
			return fmt.Errorf("%s needs something after it", prev.text)
		}
	}
	if t.text == ")" {
		return errors.New(") has no matching (")
	}
	return fmt.Errorf("%s needs something before it", t.text)
}

func word(t token) error {
	if t.text == "let" {
		return errors.New("let must start the line")
	}
	return fmt.Errorf("%s is not supported yet", t.text)
}

func (p *parser) expr() (*node, error) {
	a, err := p.sum()
	if err != nil || !p.isRelop() {
		return a, err
	}
	op := p.next().text
	b, err := p.sum()
	if err != nil {
		return nil, err
	}
	if p.isRelop() {
		return nil, errors.New("comparisons do not chain; compare two things at a time")
	}
	return &node{op: op, kids: []*node{a, b}}, nil
}

func (p *parser) sum() (*node, error) {
	a, err := p.term()
	if err != nil {
		return nil, err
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
	a, err := p.unary()
	if err != nil {
		return nil, err
	}
	for p.isOp("×") || p.isOp("÷") {
		op := p.next().text
		b, err := p.unary()
		if err != nil {
			return nil, err
		}
		a = &node{op: op, kids: []*node{a, b}}
	}
	return a, nil
}

func (p *parser) unary() (*node, error) {
	if !p.isOp("-") && !p.isOp("+") {
		return p.power()
	}
	op := "neg"
	if p.next().text == "+" {
		op = "pos"
	}
	a, err := p.unary()
	if err != nil {
		return nil, err
	}
	return &node{op: op, kids: []*node{a}}, nil
}

func (p *parser) power() (*node, error) {
	a, err := p.primary()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind == tSup {
		p.next()
		return &node{op: "^", exp: t.exp, kids: []*node{a}}, nil
	}
	return a, nil
}

func (p *parser) primary() (*node, error) {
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
		if t.num.BitLen() > limit {
			return nil, errTooLarge
		}
		return &node{op: "num", val: new(big.Rat).SetInt(t.num)}, nil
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

// Evaluator

func eval(n *node, names map[string]value) (value, error) {
	switch n.op {
	case "num", "bool":
		return n.val, nil
	case "name":
		v, ok := names[n.name]
		if !ok {
			return nil, fmt.Errorf("%s is not defined (use let %s = ...)", n.name, n.name)
		}
		return v, nil
	}
	a, err := eval(n.kids[0], names)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "neg", "pos":
		return sign(n.op, a)
	case "^":
		return pow(a, n.exp)
	}
	b, err := eval(n.kids[1], names)
	if err != nil {
		return nil, err
	}
	if isRelop(n.op) {
		return compare(n.op, a, b)
	}
	return arith(n.op, a, b)
}

// limit caps the size of every number, in bits, so a huge one cannot hang the program.
const limit = 1_000_000

var errTooLarge = errors.New("result too large")

func size(x *big.Rat) int { return max(x.Num().BitLen(), x.Denom().BitLen()) }

var verbs = map[string]string{"+": "add", "-": "subtract", "×": "multiply", "÷": "divide"}

func arith(op string, a, b value) (value, error) {
	x, ok := a.(*big.Rat)
	if !ok {
		return nil, fmt.Errorf("cannot %s %s", verbs[op], format(a))
	}
	y, ok := b.(*big.Rat)
	if !ok {
		return nil, fmt.Errorf("cannot %s %s", verbs[op], format(b))
	}
	z := new(big.Rat)
	switch op {
	case "+":
		z.Add(x, y)
	case "-":
		z.Sub(x, y)
	case "×":
		z.Mul(x, y)
	case "÷":
		if y.Sign() == 0 {
			return nil, errors.New("cannot divide by zero")
		}
		z.Quo(x, y)
	}
	if size(z) > limit {
		return nil, errTooLarge
	}
	return z, nil
}

func sign(op string, v value) (value, error) {
	x, ok := v.(*big.Rat)
	switch {
	case !ok && op == "pos":
		return nil, fmt.Errorf("cannot put + before %s", format(v))
	case !ok:
		return nil, fmt.Errorf("cannot negate %s", format(v))
	case op == "pos":
		return x, nil
	}
	return new(big.Rat).Neg(x), nil
}

func pow(v value, e *big.Int) (value, error) {
	x, ok := v.(*big.Rat)
	if !ok {
		return nil, fmt.Errorf("cannot raise %s to a power", format(v))
	}
	n := new(big.Int).Set(x.Num())
	d := new(big.Int).Set(x.Denom())
	if e.Sign() < 0 {
		if n.Sign() == 0 {
			return nil, errors.New("cannot divide by zero")
		}
		n, d = d, n
	}
	k := new(big.Int).Abs(e)
	if new(big.Int).Mul(k, big.NewInt(int64(size(x)))).Cmp(big.NewInt(limit)) > 0 {
		return nil, errTooLarge
	}
	n.Exp(n, k, nil)
	d.Exp(d, k, nil)
	return new(big.Rat).SetFrac(n, d), nil
}

func compare(op string, a, b value) (value, error) {
	x, ok1 := a.(*big.Rat)
	y, ok2 := b.(*big.Rat)
	if ok1 && ok2 {
		c := x.Cmp(y)
		switch op {
		case "=":
			return c == 0, nil
		case "≠":
			return c != 0, nil
		case "<":
			return c < 0, nil
		case ">":
			return c > 0, nil
		case "≤":
			return c <= 0, nil
		case "≥":
			return c >= 0, nil
		}
	}
	p, ok1 := a.(bool)
	q, ok2 := b.(bool)
	if ok1 && ok2 && (op == "=" || op == "≠") {
		return (p == q) == (op == "="), nil
	}
	return nil, fmt.Errorf("cannot compare %s and %s", format(a), format(b))
}

func format(v value) string {
	switch v := v.(type) {
	case *big.Rat:
		return v.RatString()
	case bool:
		return strconv.FormatBool(v)
	}
	return fmt.Sprint(v)
}
