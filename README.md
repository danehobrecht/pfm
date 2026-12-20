# pfm

Programming for Mathematicians: math, typed the way a textbook writes it.

## Setup

Install Go 1.22 or later, then build:

    go build

## Run

    ./pfm file.pfm

Write one statement per line. This file:

    3 + 4 × 2
    7 ÷ 2
    let x = 4
    x² + 1
    x ≥ 3

prints:

    11
    7/2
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

As on a calculator, `*` also means × and `/` also means ÷.

More examples are in `examples/`.

## Features

### Phase 0: arithmetic (done)
- Exact fractions: `7 ÷ 2` is `7/2`, never `3.5`.
- `+ - × ÷` and superscript powers, in the order math uses.
- Comparisons: `= ≠ < > ≤ ≥`.
- Names: `let x = 4`.
- Shortcodes for symbols not on the keyboard.
- Errors that say what to do: `<= is not a symbol; use ≤ or :lessequal:`.

### Phase 1: functions and logic
- Functions: `let f(x) = 2x + 1`.
- Cases, as a textbook writes them: `1 if n = 0`, `n × fact(n - 1) otherwise`.
- Logic: `∧ ∨ ¬ → ↔`.
- Checks over a range: `∀n ∈ {1, …, 50}, 2 ∣ n² + n`.
- Divides: `∣` and `∤`.
- Multiplying by placing side by side: `2x`.
- Text in quotes, printed when a case is true.

### Phase 2: sets and lists
- Finite sets: `{1, 2, 3}`, with `∪ ∩ ⊆ ∈`.
- Set-builder notation: `{n ∈ {1, …, 100} : 2 ∣ n}`.
- Set size: `|A|`.
- Lists: `factor(360)` gives `(2, 2, 2, 3, 3, 5)`.

### Phase 3: typing comfort
- An interactive prompt when running `pfm` alone.
- Autocomplete on `:`.
- `pfm fmt`, to turn shortcodes in a file into symbols.

### Phase 4: proofs
- Proving statements over infinite sets, such as `∀n ∈ ℕ`.

### Ideas, not yet in a phase
- `≈` to show a decimal: `≈ 1/3` gives `0.3333…`.
- Decimals as input, read exactly: `1.25` is `5/4`.
- Exponents that are names: `2ⁿ⁻¹`.
- Absolute value `|x|`, roots `√`, factorial `n!`.
- Sums and products: `Σ`, `Π`.
- The Iverson bracket: `[P]` is 1 when P is true and 0 when false.
- Domains for functions: `f : ℤ → ℤ`.
- LaTeX names as input, such as `\le`.
- A symbol palette, a web page, and editor support.

## Philosophy

They know the math. They type the math. It does the math.

Inspired by [Terry Davis on Simplicity](https://www.youtube.com/watch?v=k0qmkQGqpM8).
