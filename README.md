# pfm

Programming for Mathematicians: math, typed the way a textbook writes it.

## Setup

Install Go 1.22 or later, then build:

    make

`make test` runs the tests. `make dist` builds pfm for macOS, Linux, and Windows into `dist/`.

## Run

Run `pfm` alone to type math and see each answer:

    $ ./pfm
    + - × ÷ = ≠ < > ≤ ≥ ² ³ ⁻¹ √ ∛ ∜ Σ Π ! %
    ...
    Type ? for help.
    pfm> √8
    2√2 ≈ 2.828427125
    pfm> let x = 4
    pfm> x² + 1
    17

The prompt starts with a grid of every symbol pfm reads, to copy and paste. Type `:` for a
menu of symbols: it narrows as you type, so `:su` shows `Σ sum`, and Enter
or Tab puts the symbol in. The arrows choose another, and Escape or a space
closes it. The mouse works too: point at a row, scroll, and click.

A row ending in "…" needs a value: `ⁿ  power…`, `ₖ₌₁  sub…`, the lower
limit of a sum, and `₂  base…`. Enter opens it. Then Enter again takes the
default, shown dim, or type just the value: `0` after sub gives `ₖ₌₀`, and
`n-1` after power gives `ⁿ⁻¹`. For a letter other than k, give both parts:
`i=0` gives `ᵢ₌₀`.

The up arrow brings back earlier lines, and the left and right arrows move
along one. The keys of a Mac or Linux shell work too: Option with an arrow
jumps a word, Option+Backspace or Ctrl-W deletes one, Ctrl-A and Ctrl-E go to
the start and end, Ctrl-U and Ctrl-K delete to the start and end, and Ctrl-L
clears the screen. Type `?` or `help` for help and each symbol's name,
`clear` to clear the screen, and `exit` or `quit`, or Ctrl-D, to leave.

Or write the math in a file and run it:

    ./pfm file.pfm

A file can ask for a value the way a book says "let n be a natural number":

    let n ∈ ℕ
    n² + 1

Running it shows `n = `, and you type a number. An answer not in the set
is refused, and asked again. Answers can also come from a pipe: `echo 17 | ./pfm file.pfm`.

Add `-i` (or `--interactive`) to keep the prompt open after the file runs,
with its definitions there to use:

    ./pfm -i examples/prime.pfm
    pfm> prime(97)
    true

Or give one line of math to `pfm` itself. Quote it, because the shell reads
`*`, `<`, `>`, and parentheses before pfm does:

    $ ./pfm '2 * 3'
    6

Write one statement per line. This file:

    3 + 4 × 2
    7 ÷ 2
    let x = 4
    x² + 1
    x ≥ 3

prints:

    11
    7/2 = 3.5
    17
    true

If a symbol is on your keyboard, type it. If not, pick it from the menu, as
above. Typed whole, with a colon at each end, a name works anywhere, even in a
file or a shell command. These are the names:

    :multiply:      ×
    :divide:        ÷
    :lessthan:      <
    :greaterthan:   >
    :notequal:      ≠
    :lessequal:     ≤
    :greaterequal:  ≥
    :squared:       ²
    :cubed:         ³
    :power10:       ¹⁰
    :power-1:       ⁻¹
    :squareroot:    √
    :cuberoot:      ∛
    :fourthroot:    ∜
    :repeat:        a bar over the digit before it: 0.3̅
    :base2:         ₂
    :base16:        ₁₆
    :in:            ∈
    :notin:         ∉
    :naturals:      ℕ
    :integers:      ℤ
    :rationals:     ℚ
    :reals:         ℝ
    :primes:        ℙ
    :sum:           Σ
    :product:       Π
    :degree:        °
    :leftfloor:     ⌊
    :rightfloor:    ⌋
    :leftceiling:   ⌈
    :rightceiling:  ⌉
    :inverse:       ⁻¹
    :powern-1:      ⁿ⁻¹, an exponent with letters
    :subk=1:        ₖ₌₁, the lower limit of Σ or Π

Greek letters go by their names: `:alpha:` α, `:pi:` π, `:theta:` θ,
and so on. A capital first letter gives a capital: `:Delta:` Δ, `:Omega:` Ω.

As on a calculator, `*` also means × and `/` also means ÷.

Most symbols have other names too, so the menu finds them by any common
one: `:times:` and `:multiplication:` are also ×, `:division:` is ÷, and
`:element:` is ∈. The menu shows each symbol once.

Fractions have names too: `:half:` ½, `:third:` ⅓, `:threequarters:` ¾,
and so on to `:tenth:` ⅒. Symbols already on the keyboard have names, so
the menu finds them: `:plus:` +, `:minus:` -, `:equals:` =, `:percent:` %,
`:factorial:` !, `:absolute:` |, `:ratio:` :, `:leftparen:` (,
`:rightparen:` ), `:comma:` `,`, and `:point:` `.`.

`pfm fmt file.pfm` rewrites every name in a file as its symbol, so
`:sum::subk=1::powern: k:squared:` becomes `Σₖ₌₁ⁿ k²`.

In vim, the same menu opens when you type `:` in a `.pfm` file. Add pfm's
`vim` folder to vim, as with this line in your `.vimrc`:

    set runtimepath+=/path/to/pfm/vim

In vim, the menu is chosen with the keyboard: the arrows, Enter, and Tab.

Each answer is exact, followed by its decimal, the way a book writes it:

    3/2         3/2 = 1.5
    1/3         1/3 ≈ 0.3333333333
    √8          2√2 ≈ 2.828427125
    1 + √2      ≈ 2.414213562

A number with no exact form, like 1 + √2, shows only its decimal.

A function is defined the way a book writes it, on one line, and by cases if it needs them:

    let f(x) = 2x + 1
    f(5)
    let fib(n) = n if n < 2, fib(n - 1) + fib(n - 2) otherwise
    fib(40)
    sin 30°
    sin⁻¹(1/2)

prints:

    11
    102334155
    1/2 = 0.5
    π/6 ≈ 0.5235987756

A variable is one letter, as in math, so `4ac` is 4 × a × c. A longer run of
letters is a function, if one has that name: `sin`, `gcd`, `fib`. These are built in:

- Notation: `|x|`, `⌊x⌋`, `⌈x⌉`, `n!`, `30°`, `π`, `e`, `17 mod 5`, the remainder, `2`,
  sums and products, `Σₖ₌₁ⁿ k²` and `Πₖ₌₁ⁿ k`, and the primes, `17 ∈ ℙ`.
- Functions math already names: `gcd(a, b)`, `lcm(a, b)`, `max(a, b)`, `min(a, b)`,
  `C(n, r)`, `sin cos tan sec csc cot`, `sin⁻¹ cos⁻¹ tan⁻¹` (in radians), `ln`, `log` (base 10), and `log₂` for any base.
- Formulas, written in pfm in `lib/`, one file per field:
  - `fahrenheit(c)`: Fahrenheit from Celsius.
  - `celsius(f)`: Celsius from Fahrenheit.
  - `interest(P, r, t)`: the interest on P at rate r a year, compounded yearly for t years.

Your own definition of a name hides the built-in one. `π` and `e` cannot be redefined.

`let` may define a name again: `let f(x) = 3x` replaces `f`. What was defined
with the old `f` keeps it. A function may call itself up to 100,000 deep.

Programs to try, in `examples/`, simplest first:

- `prime.pfm`: whether a number is prime, by trying each divisor up to its square root.
- `isprime.pfm`: asks for a number, then says whether it is prime.
- `quadratic.pfm`: the roots of ax² + bx + c, exact when they can be: `√2/2`.
- `collatz.pfm`: how many steps n takes to reach 1, halving when even, else 3n + 1.
- `golden.pfm`: Fibonacci ratios closing in on the golden ratio φ.
- `digits.pfm`: the digit sum of 2¹⁰⁰ and of 100!.
- `newton.pfm`: Newton's method for √2, in exact fractions, with its error.
- `count.pfm`: how many primes are below 100 and 1000, against the estimate x/ln x.
- `weekday.pfm`: the day of the week for any date, 0 for Saturday through 6 for Friday.

## Features

### Phase 0: arithmetic (done)
- Exact fractions: `7 ÷ 2` is `7/2 = 3.5`, never a rounded `3.4999…`.
- `+ - × ÷` and superscript powers, in the order math uses.
- Comparisons: `= ≠ < > ≤ ≥`.
- Names: `let x = 4`.
- Shortcodes for symbols not on the keyboard.
- Errors that say what to do: `<= is not a symbol; use ≤ or :lessequal:`.
- A prompt: run `pfm` alone, type a line, see the answer.

### Phase 0, continued: the rest of Stroud's Programme F.1 Arithmetic (done)
Following *Engineering Mathematics*, 8th edition, by K. A. Stroud and Dexter Booth, in American notation and terms.
- Parentheses around a negative after an operation: `5 - (-3)`, not `5 - -3`.
- Estimating: each answer shows its decimal, as in `√2 ≈ 1.414213562`.
- A fraction of a quantity: `3/4 of 20`.
- Ratios `3 : 4` and percents `25%`.
- Decimals read exactly: `1.25` is `5/4`, and the repeating `0.3̅` is `1/3`.
- Rational, irrational, and real numbers: `√2 ∈ ℚ` is `false`.
- Radicals, kept exact: `√8` is `2√2`, and `√(1/3)` is `√3/3`.
- Scientific notation: `3.2 × 10⁴` as input, and for very large or small decimals.
- Number bases: `1011₂`, `17₈`, `1F₁₆`.

### Phase 1: functions, following Stroud (done)
- Functions: `let f(x) = 2x + 1`, then `f(5)`. `sin x` needs no parentheses.
- Defining by cases, as a book does: `let sgn(x) = 1 if x > 0, 0 if x = 0, -1 otherwise`.
- Comparisons chain, as in math: `0 ≤ x < 1`.
- Multiplying by placing side by side: `2x`, `4ac`, `2π`. A variable is one letter, as in math.
- Notation built in, like ×: `|x|`, `⌊x⌋`, `⌈x⌉`, `n!`, `30°`, `π`, `e`, and exponents that are letters: `2ⁿ`, `eˣ`.
- Functions math already names, always there: `gcd`, `lcm`, `max`, `min`, `C(n, r)`, `sin cos tan sec csc cot`, `sin⁻¹ cos⁻¹ tan⁻¹`, `ln`, `log`.
- Exact where math is exact, with the decimal too: `sin(30°)` is `1/2 = 0.5`, `2π ≈ 6.283185307`.
- Fractional exponents: `8ᵗ` with t = 2/3 is `4`.
- Remainders: `17 mod 5` is `2`, and `(-7) mod 3` is `2`.
- Mixed numbers, `1 1/2` or `1½`, and fraction characters like `¾`.
- The primes: `17 ∈ ℙ` is `true`.
- Sums and products: `Σₖ₌₁ⁿ k²` and `Πₖ₌₁ⁿ k`. Each takes what follows, up to the next + or -.
- Givens that ask for their value: `let n ∈ ℕ`. And `pfm -i file.pfm`, to keep the prompt open after.
- Typing symbols: at the prompt, type `:` for a menu of symbols that narrows as you type; Enter inserts one. A vim plugin gives the same menu, looking the same.
- History with the up arrow, and editing with the left and right arrows.
- `pfm fmt`, to turn shortcodes in a file into symbols.
- Libraries of formulas by field, written in pfm and built in: `fahrenheit(37)`, `interest(P, r, t)`. Your own definitions hide theirs.

### Phase 2: pfm on the web
- The prompt in a web page, nothing to install: the same engine, compiled to WebAssembly, on danehobrecht.github.io/pfm.
- Elegant, simple, and as close to the prompt as a page can be: the same grid, `pfm>`, menu, keys, help, and answers.

### Phase 3: Book of Proof
- Logic: `¬ ∧ ∨ ⇒ ⇔`. `x > 2 ⇒ x² > 4` is `true` or `false`.
- Ranges and checks over them: `∀n ∈ {1, …, 50}, 2 ∣ n² + n`. Divides: `∣` and `∤`.
- Finite sets: `{1, 2, 3}`, with `∪ ∩ ⊆ ∈`.
- Set-builder notation: `{n ∈ {1, …, 100} : 2 ∣ n}`.
- Set size: `|A|`.
- Lists: `factor(360)` gives `(2, 2, 2, 3, 3, 5)`.
- Sequences: `(n²)ₙ₌₁¹⁰`, and endless ones that print term after term.

### Phase 4: what typing in Phase 1 shows is missing

### Phase 5: proofs
- Proving statements over infinite sets, such as `∀n ∈ ℕ`.

### Ideas, not yet in a phase
- Fractional exponents written as numbers, like 8 to the power 2/3. Today, use a letter: `8ᵗ`.
- Names with subscripts, like `x₁`.
- Inverses of your own functions, `f⁻¹`.
- Adding unlike radicals exactly: `1 + √2`. Today it shows `≈ 2.414213562`.
- Algebra by an engine: solving for x, as in `2x + 3 = 11`, and simplifying, by the same engine as calculus below.
- Graphs of your own functions: `f(x)` drawn over a range.
- Units, as values you multiply by, as physics books write them: `9.8 m/s²`, `60 km/h`.
  - `5 m + 20 cm` is `26/5 m = 5.2 m`, in the first unit, and exact where the definitions are: 1 in is 2.54 cm.
  - `5 m + 3 s` is an error: "cannot add meters and seconds".
  - Converting is dividing: `(60 km/h) ÷ (m/s)` is `50/3 ≈ 16.67`.
  - US customary and metric: ft, in, mi, lb, oz, gal, mph; m, g, s, L, N, J, W, with SI prefixes.
  - Temperature stays with `fahrenheit()` and `celsius()`, since changing °F to °C adds as well as multiplies.
  - Open: a letter that is both a unit and your variable, like `m`. Leaning: a unit after a number, and an error when the letter is both.
- Calculus, `d/dx`, `∫`, `lim`, by translating pfm to an open-source algebra engine, such as SymEngine (MIT) or SymPy (BSD), and writing its answer back as pfm. The cost: pfm is no longer one small file that runs anywhere. Numbers alone, such as `∫₀¹ x² dx` or a slope at a point, need no engine.
- The Iverson bracket: `[P]` is 1 when P is true and 0 when false.
- Domains for functions: `f : ℤ → ℤ`.
- LaTeX names as input, such as `\le`.
- A symbol palette, a web page, and a VS Code extension with the same symbol menu as the prompt and vim.
- Install on a Mac with Homebrew: `brew install danehobrecht/tap/pfm`, from a formula in a `homebrew-tap` repository that builds pfm from source.

## Philosophy

They know the math. They type the math. It does the math.

Inspired by [Terry Davis on Simplicity](https://www.youtube.com/watch?v=k0qmkQGqpM8).
