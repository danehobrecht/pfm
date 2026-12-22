# Roadmap

What pfm will do next. What it does now is in the [guide](guide.md).

## Phase 2: pfm on the web
- The prompt in a web page, nothing to install: the same engine, compiled to WebAssembly, on danehobrecht.github.io/pfm.
- Elegant, simple, and as close to the prompt as a page can be: the same `pfm>`, menu, keys, help, and answers.

## Phase 3: Book of Proof
- Logic: `¬ ∧ ∨ ⇒ ⇔`. `x > 2 ⇒ x² > 4` is `true` or `false`.
- Ranges and checks over them: `∀n ∈ {1, …, 50}, 2 ∣ n² + n`. Divides: `∣` and `∤`.
- Finite sets: `{1, 2, 3}`, with `∪ ∩ ⊆ ∈`.
- Set-builder notation: `{n ∈ {1, …, 100} : 2 ∣ n}`.
- Set size: `|A|`.
- Lists: `factor(360)` gives `(2, 2, 2, 3, 3, 5)`.
- Sequences: `(n²)ₙ₌₁¹⁰`, and endless ones that print term after term.

## Phase 4: what typing in Phase 1 shows is missing

## Phase 5: proofs
- Proving statements over infinite sets, such as `∀n ∈ ℕ`.

## Ideas, not yet in a phase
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
- A VS Code extension with the same symbol menu as the prompt and vim.
- Install on a Mac with Homebrew: `brew install danehobrecht/tap/pfm`, from a formula in a `homebrew-tap` repository that builds pfm from source.
