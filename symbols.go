package main

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// symbols lists every symbol pfm reads, with its names: the main name, then its others,
// every common way to say it, so the menu finds it by whatever word comes to mind.
// They are in the order a book brings them in: operations, comparisons, powers, roots,
// sums and products, factorials and percents, absolute values and rounding, angles,
// membership, the sets from smallest to largest, sets, divisibility, logic, fractions,
// punctuation, then Greek, without omicron and the capitals that look like Latin letters.
var symbols = []struct{ sym, names string }{
	{"+", "plus add addition positive plussign"},
	{"-", "minus subtract subtraction negative takeaway minussign dash"},
	{"×", "multiply times multiplication multipliedby timessign multiplicationsign"},
	{"÷", "divide division divided dividedby over obelus divisionsign"},
	{"=", "equals equal equalto isequalto equalsign"},
	{"≠", "notequal unequal notequals notequalto isnotequalto doesnotequal"},
	{"≈", "approximately approximatelyequal almostequal nearly roughly about"},
	{"<", "lessthan less fewerthan smallerthan"},
	{">", "greaterthan more morethan greater biggerthan largerthan"},
	{"≤", "lessequal lessthanorequal lessthanorequalto atmost nomorethan nogreaterthan"},
	{"≥", "greaterequal greaterthanorequal greaterthanorequalto atleast nolessthan nofewerthan"},
	{"²", "squared square tothesecond secondpower"},
	{"³", "cubed cube tothethird thirdpower"},
	{"⁻¹", "inverse reciprocal tothenegativeone inverseof"},
	{"√", "squareroot root sqrt radical surd"},
	{"∛", "cuberoot thirdroot"},
	{"∜", "fourthroot"},
	{"Σ", "sum summation Sigma"},
	{"Π", "product productof Pi"},
	{"!", "factorial"},
	{"%", "percent percentage pct percentsign"},
	{"|", "absolute absolutevalue abs magnitude verticalbar modulus"},
	{"⌊", "leftfloor floor rounddown openfloor"},
	{"⌋", "rightfloor closefloor"},
	{"⌈", "leftceiling ceiling ceil roundup openceiling"},
	{"⌉", "rightceiling closeceiling"},
	{"°", "degree degrees deg"},
	{"∈", "in element elementof isin belongsto member memberof isanelementof"},
	{"∉", "notin notelement notelementof isnotin notamember notamemberof doesnotbelongto"},
	{"ℙ", "primes prime primenumbers"},
	{"ℕ", "naturals natural naturalnumbers countingnumbers positiveintegers"},
	{"ℤ", "integers integer"},
	{"ℚ", "rationals rational rationalnumbers"},
	{"ℝ", "reals real realnumbers"},
	{"{", "leftbrace openbrace leftcurlybracket opencurlybracket"},
	{"}", "rightbrace closebrace rightcurlybracket closecurlybracket"},
	{"…", "ellipsis dots andsoon"},
	{"∪", "union"},
	{"∩", "intersection intersect"},
	{"⊆", "subset subsetof issubsetof"},
	{"⊈", "notsubset notsubsetof isnotsubsetof"},
	{"∅", "emptyset empty nothing nullset"},
	{"∣", "divides divisorof isdivisorof"},
	{"∤", "notdivides doesnotdivide notdivisorof"},
	{"¬", "not negation itisnottruethat"},
	{"∧", "and conjunction"},
	{"∨", "or disjunction"},
	{"⇒", "implies ifthen onlyif"},
	{"⇔", "ifandonlyif iff equivalent"},
	{"∀", "forall forevery foreach every all"},
	{"∃", "exists thereexists thereis some"},
	{"½", "half onehalf ahalf"},
	{"⅓", "third onethird"},
	{"⅔", "twothirds"},
	{"¼", "quarter onequarter fourth onefourth"},
	{"¾", "threequarters threefourths"},
	{"⅕", "fifth onefifth"},
	{"⅖", "twofifths"},
	{"⅗", "threefifths"},
	{"⅘", "fourfifths"},
	{"⅙", "sixth onesixth"},
	{"⅚", "fivesixths"},
	{"⅐", "seventh oneseventh"},
	{"⅛", "eighth oneeighth"},
	{"⅜", "threeeighths"},
	{"⅝", "fiveeighths"},
	{"⅞", "seveneighths"},
	{"⅑", "ninth oneninth"},
	{"⅒", "tenth onetenth"},
	{"(", "leftparen openparen leftparenthesis openparenthesis leftbracket openbracket"},
	{")", "rightparen closeparen rightparenthesis closeparenthesis rightbracket closebracket"},
	{",", "comma"},
	{".", "point dot decimal decimalpoint period fullstop"},
	{":", "ratio colon"},
	{string(bar), "repeat repeating overline vinculum recurring"},
	{"α", "alpha"},
	{"β", "beta"},
	{"γ", "gamma"},
	{"δ", "delta"},
	{"ε", "epsilon"},
	{"ζ", "zeta"},
	{"η", "eta"},
	{"θ", "theta"},
	{"ι", "iota"},
	{"κ", "kappa"},
	{"λ", "lambda"},
	{"μ", "mu"},
	{"ν", "nu"},
	{"ξ", "xi"},
	{"π", "pi"},
	{"ρ", "rho"},
	{"σ", "sigma"},
	{"τ", "tau"},
	{"υ", "upsilon"},
	{"φ", "phi"},
	{"χ", "chi"},
	{"ψ", "psi"},
	{"ω", "omega"},
	{"Γ", "Gamma"},
	{"Δ", "Delta"},
	{"Θ", "Theta"},
	{"Λ", "Lambda"},
	{"Ξ", "Xi"},
	{"Φ", "Phi"},
	{"Ψ", "Psi"},
	{"Ω", "Omega"},
}

// palette is the main name of each symbol, in order, and shortcodes is the symbol for every name.
var palette, shortcodes = namesOf()

func namesOf() (main []string, all map[string]string) {
	all = map[string]string{}
	for _, s := range symbols {
		names := strings.Fields(s.names)
		main = append(main, names[0])
		for _, name := range names {
			all[name] = s.sym
		}
	}
	return main, all
}

// listed returns the names that the help and the page's buttons show: those of symbols
// that are not on the keyboard, but for fractions such as ½, since 1/2 is quicker to type.
func listed() []string {
	return slices.DeleteFunc(slices.Clone(palette), func(name string) bool {
		sym, _ := symbol(name)
		r, _ := utf8.DecodeRuneInString(sym)
		return r < utf8.RuneSelf || fractions[r] != ""
	})
}

// visible returns sym so it can be seen alone: the repeat bar, which goes over
// the digit before it, is shown over a dotted circle, as books show it.
func visible(sym string) string {
	if wide(sym) == 0 {
		return "◌" + sym
	}
	return sym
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

// isCodeName reports whether s matches [a-zA-Z][a-z0-9=+/-]*.
// A capital first letter is for capital Greek letters, like :Delta:.
func isCodeName(s string) bool {
	for i, c := range s {
		if !('a' <= c && c <= 'z' || i == 0 && 'A' <= c && c <= 'Z' || i > 0 && ('0' <= c && c <= '9' || c == '-' || c == '+' || c == '/' || c == '=')) {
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
	for _, f := range fills {
		if _, v, ok := f.cut(name); ok {
			return f.write(v)
		}
	}
	return "", false
}

// unknown explains an unknown shortcode, suggesting the likely one.
func unknown(name string) error {
	msg := fmt.Sprintf(":%s: is not a known symbol", name)
	for _, f := range fills {
		if _, _, ok := f.cut(name); ok {
			return errors.New(msg + "; write " + f.like)
		}
	}
	switch s := nearest(name); {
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
