package main

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// families lists every symbol pfm reads, by name, in the order a book brings
// them in: operations, comparisons, powers, roots, sums and products, factorials
// and percents, absolute values and rounding, angles, membership, the sets from
// smallest to largest, sets, divisibility, logic, fractions, punctuation, bases, then Greek.
var families = [][]string{
	{"plus", "minus", "multiply", "divide"},
	{"equals", "notequal", "approximately", "lessthan", "greaterthan", "lessequal", "greaterequal"},
	{"squared", "cubed", "inverse"},
	{"squareroot", "cuberoot", "fourthroot"},
	{"sum", "product"},
	{"factorial", "percent"},
	{"absolute", "leftfloor", "rightfloor", "leftceiling", "rightceiling"},
	{"degree"},
	{"in", "notin"},
	{"primes", "naturals", "integers", "rationals", "reals"},
	{"leftbrace", "rightbrace", "ellipsis", "union", "intersection", "subset", "notsubset", "emptyset"},
	{"divides", "notdivides"},
	{"not", "and", "or", "implies", "ifandonlyif", "forall", "exists"},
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
	"approximatelyequal": "≈", "almostequal": "≈", "nearly": "≈", "roughly": "≈", "about": "≈",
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
	"leftbrace": "{", "openbrace": "{", "rightbrace": "}", "closebrace": "}",
	"ellipsis": "…", "dots": "…", "andsoon": "…",
	"union": "∪", "intersection": "∩", "intersect": "∩",
	"subset": "⊆", "subsetof": "⊆", "issubsetof": "⊆", "notsubset": "⊈", "notsubsetof": "⊈", "isnotsubsetof": "⊈",
	"emptyset": "∅", "empty": "∅", "nothing": "∅",
	"divides": "∣", "divisorof": "∣", "isdivisorof": "∣", "notdivides": "∤", "doesnotdivide": "∤", "notdivisorof": "∤",
	"not": "¬", "negation": "¬", "itisnottruethat": "¬",
	"and": "∧", "conjunction": "∧", "or": "∨", "disjunction": "∨",
	"implies": "⇒", "ifthen": "⇒", "onlyif": "⇒", "ifandonlyif": "⇔", "iff": "⇔", "equivalent": "⇔",
	"forall": "∀", "forevery": "∀", "foreach": "∀", "every": "∀", "all": "∀",
	"exists": "∃", "thereexists": "∃", "thereis": "∃", "some": "∃",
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
	"lessthan":      "<",
	"greaterthan":   ">",
	"notequal":      "≠",
	"approximately": "≈",
	"lessequal":     "≤",
	"greaterequal":  "≥",
	"squared":       "²",
	"cubed":         "³",
	"repeat":        string(bar),
	"squareroot":    "√",
	"cuberoot":      "∛",
	"fourthroot":    "∜",
	"in":            "∈",
	"notin":         "∉",
	"naturals":      "ℕ",
	"integers":      "ℤ",
	"rationals":     "ℚ",
	"reals":         "ℝ",
	"primes":        "ℙ",
	"sum":           "Σ",
	"product":       "Π",
	"degree":        "°",
	"leftfloor":     "⌊",
	"rightfloor":    "⌋",
	"leftceiling":   "⌈",
	"rightceiling":  "⌉",
	"inverse":       "⁻¹",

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
