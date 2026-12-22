# Roadmap

What pfm will do next. What it does now is in the [guide](guide.md).

## Ideas
- Fractional exponents written as numbers, like 8 to the power 2/3. Today, use a letter: `8ᵗ`.
- Inverses of your own functions, `f⁻¹`.
- Showing the steps after `proved`, and proofs of `<`, such as `n < 2ⁿ`.
- Units, as values you multiply by, as physics books write them: `9.8 m/s²`, `60 km/h`.
  - `5 m + 20 cm` is `26/5 m = 5.2 m`, in the first unit, and exact where the definitions are: 1 in is 2.54 cm.
  - `5 m + 3 s` is an error: "cannot add meters and seconds".
  - Converting is dividing: `(60 km/h) ÷ (m/s)` is `50/3 ≈ 16.67`.
  - US customary and metric: ft, in, mi, lb, oz, gal, mph; m, g, s, L, N, J, W, with SI prefixes.
  - Temperature stays with `fahrenheit()` and `celsius()`, since changing °F to °C adds as well as multiplies.
  - Open: a letter that is both a unit and your variable, like `m`. Leaning: a unit after a number, and an error when the letter is both.
- Calculus beyond the slope of a polynomial, `∫` and `lim`, by translating pfm to an open-source algebra engine, such as SymEngine (MIT) or SymPy (BSD), and writing its answer back as pfm. The cost: pfm is no longer one small file that runs anywhere. Numbers alone, such as `∫₀¹ x² dx` or a slope at a point, need no engine.
- The Iverson bracket: `[P]` is 1 when P is true and 0 when false.
- Domains for functions: `f : ℤ → ℤ`.
- LaTeX names as input, such as `\le`.
- A VS Code extension with the same symbol menu as the prompt and vim.
- A proof checker written in [Rattle](https://github.com/anthropics/rattle), a language whose compiler proves that a program does what it promises, for the proofs by induction. Not all of pfm: today Rattle is a research preview that runs only on 64-bit Linux, so there would be no Mac, no Windows, and no web page.
- Install on a Mac with Homebrew: `brew install danehobrecht/tap/pfm`, from a formula in a `homebrew-tap` repository that builds pfm from source.
