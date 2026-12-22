# Roadmap

What pfm will do next. What it does now is in the [guide](guide.md).

## Phase 2
Five steps, in this order.

1. **The website.** Write and run programs on a web page, with the `pfm>` prompt under them, at danehobrecht.github.io/pfm. Nothing to install: it is the same engine, compiled to WebAssembly.
2. **Sets and logic,** from *Book of Proof*.
   - Logic: `¬ ∧ ∨ ⇒ ⇔`. `x > 2 ⇒ x² > 4` is `true` or `false`.
   - Ranges and checks over them: `∀n ∈ {1, …, 50}, 2 ∣ n² + n`. Divides: `∣` and `∤`.
   - Finite sets: `{1, 2, 3}`, with `∪ ∩ ⊆ ∈`, and their size, `|A|`.
   - Set-builder notation: `{n ∈ {1, …, 100} : 2 ∣ n}`.
   - Lists: `factor(360)` gives `(2, 2, 2, 3, 3, 5)`. Sequences: `(n²)ₙ₌₁¹⁰`.
3. **Exact answers** where pfm now shows `≈`: `1 + √2` stays as it is. Names with subscripts, like `x₁`.
4. **Graphs.** `y = x² - 2, -3 ≤ x ≤ 3` draws the curve, on the page and in the terminal.
5. **Algebra, then proof.** Expand, factor, solve `2x + 3 = 11`, and find the slope of a polynomial. Then prove formulas such as `Σₖ₌₁ⁿ k = n(n + 1)/2` for every `n ∈ ℕ`, by induction.

## Ideas, not in Phase 2
- Fractional exponents written as numbers, like 8 to the power 2/3. Today, use a letter: `8ᵗ`.
- Inverses of your own functions, `f⁻¹`.
- Units, as values you multiply by, as physics books write them: `9.8 m/s²`, `60 km/h`.
  - `5 m + 20 cm` is `26/5 m = 5.2 m`, in the first unit, and exact where the definitions are: 1 in is 2.54 cm.
  - `5 m + 3 s` is an error: "cannot add meters and seconds".
  - Converting is dividing: `(60 km/h) ÷ (m/s)` is `50/3 ≈ 16.67`.
  - US customary and metric: ft, in, mi, lb, oz, gal, mph; m, g, s, L, N, J, W, with SI prefixes.
  - Temperature stays with `fahrenheit()` and `celsius()`, since changing °F to °C adds as well as multiplies.
  - Open: a letter that is both a unit and your variable, like `m`. Leaning: a unit after a number, and an error when the letter is both.
- Calculus beyond the slope of a polynomial, `d/dx`, `∫`, `lim`, by translating pfm to an open-source algebra engine, such as SymEngine (MIT) or SymPy (BSD), and writing its answer back as pfm. The cost: pfm is no longer one small file that runs anywhere. Numbers alone, such as `∫₀¹ x² dx` or a slope at a point, need no engine.
- The Iverson bracket: `[P]` is 1 when P is true and 0 when false.
- Domains for functions: `f : ℤ → ℤ`.
- LaTeX names as input, such as `\le`.
- A VS Code extension with the same symbol menu as the prompt and vim.
- A proof checker written in [Rattle](https://github.com/anthropics/rattle), a language whose compiler proves that a program does what it promises, for the proofs of Phase 2. Not all of pfm: today Rattle is a research preview that runs only on 64-bit Linux, so there would be no Mac, no Windows, and no web page.
- Install on a Mac with Homebrew: `brew install danehobrecht/tap/pfm`, from a formula in a `homebrew-tap` repository that builds pfm from source.
