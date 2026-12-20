# pfm

Programming for Mathematicians: math, typed the way a textbook writes it.

## Setup

Install Go 1.22 or later, then build:

    make

`make test` runs the tests. `make dist` builds pfm for macOS, Linux, and Windows into `dist/`.

## Run

Run `pfm` alone to type math and see each answer:

    $ ./pfm
    pfm> √8
    2√2 ≈ 2.828427125
    pfm> let x = 4
    pfm> x² + 1
    17

Ctrl-D quits. Or write the math in a file and run it:

    ./pfm file.pfm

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

If a symbol is on your keyboard, type it. If not, type its name between colons:

    :times:         ×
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

Greek letters, for names, go by their names: `:alpha:` α, `:pi:` π, `:theta:` θ,
and so on. A capital first letter gives a capital: `:Delta:` Δ, `:Omega:` Ω.

As on a calculator, `*` also means × and `/` also means ÷.

Each answer is exact, followed by its decimal, the way a book writes it:

    3/2         3/2 = 1.5
    1/3         1/3 ≈ 0.3333333333
    √8          2√2 ≈ 2.828427125
    1 + √2      ≈ 2.414213562

A number with no exact form, like 1 + √2, shows only its decimal.

More examples are in `examples/`.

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

### Phase 1: functions and logic
- Functions: `let f(x) = 2x + 1`.
- Cases, as a textbook writes them: `1 if n = 0`, `n × fact(n - 1) otherwise`.
- Logic: `∧ ∨ ¬ → ↔`.
- Checks over a range: `∀n ∈ {1, …, 50}, 2 ∣ n² + n`.
- Divides: `∣` and `∤`.
- Multiplying by placing side by side: `2x`.
- Text in quotes, printed when a case is true.
- Factors and primes, from Stroud F.1: prime factorization, GCF, and LCM.

### Phase 2: sets and lists
- Finite sets: `{1, 2, 3}`, with `∪ ∩ ⊆ ∈`.
- Set-builder notation: `{n ∈ {1, …, 100} : 2 ∣ n}`.
- Set size: `|A|`.
- Lists: `factor(360)` gives `(2, 2, 2, 3, 3, 5)`.

### Phase 3: typing comfort
- At the prompt: history with the up arrow, and editing with the left and right arrows.
- Autocomplete on `:`.
- `pfm fmt`, to turn shortcodes in a file into symbols.

### Phase 4: proofs
- Proving statements over infinite sets, such as `∀n ∈ ℕ`.

### Ideas, not yet in a phase
- Fractional exponents, like 8 to the power 2/3. Today, write `(∛8)²`.
- Adding unlike radicals exactly: `1 + √2`. Today it shows `≈ 2.414213562`.
- Exponents that are names: `2ⁿ⁻¹`.
- Absolute value `|x|` and factorial `n!`.
- Sums and products: `Σ`, `Π`.
- The Iverson bracket: `[P]` is 1 when P is true and 0 when false.
- Domains for functions: `f : ℤ → ℤ`.
- LaTeX names as input, such as `\le`.
- A symbol palette, a web page, and editor support.
- Install on a Mac with Homebrew: `brew install danehobrecht/tap/pfm`, from a formula in a `homebrew-tap` repository that builds pfm from source.

## Philosophy

They know the math. They type the math. It does the math.

Inspired by [Terry Davis on Simplicity](https://www.youtube.com/watch?v=k0qmkQGqpM8).
