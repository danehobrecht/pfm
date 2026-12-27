# Programming for Mathematicians (`.pfm`)

pfm is a programming language whose notation is mathematics. You write a function as a book writes it:

    pfm> let fib(n) =
    ...>     n if n < 2,
    ...>     fib(n - 1) + fib(n - 2) otherwise
    pfm> fib(100)
    354224848179261915075

There is no other syntax to learn first. If you can read a math book, you can already read most programs in pfm.

Answers are exact. A fraction stays a fraction, and a root stays a root. The decimal after it is there for your convenience:

    pfm> 1/3 + 1/6
    1/2 = 0.5
    pfm> √8
    2√2 ≈ 2.828427125

A letter need not have a value. Then pfm does the algebra:

    pfm> x² = x + 1
    x ∈ {(1 - √5)/2, (1 + √5)/2}

And when you say that something is true of every natural number, pfm looks for a proof:

    pfm> ∀n ∈ ℕ, Σₖ₌₁ⁿ k = n(n + 1)/2
    proved

They know the math. They type the math. It does the math.

## Getting Started

The quickest way to start is the web page, [danehobrecht.github.io/pfm](https://danehobrecht.github.io/pfm), where there is nothing to install.

To run pfm on your own computer, install Go 1.22 or later. Then, in this directory, type

    make

This builds a program named `pfm`. There are four ways to run it:

    ./pfm                          start the prompt
    ./pfm examples/savings.pfm     run a program
    ./pfm -i examples/primes.pfm   run a program, then start the prompt
    ./pfm '20% of 64.50'           answer one line

Most keyboards have no √ or Σ. At the prompt, type a colon and the first few letters of a name, as in `:sq` or `:sum`, and a menu opens. Enter takes the symbol.

## Where to Go Next

[The guide](doc/guide.md) teaches the language from the start, and assumes that you have never written a program. Read it at the keyboard.

The directory [`examples`](examples) has three programs. `savings.pfm` is the simplest, then `weekday.pfm`, then `primes.pfm`. The guide explains each of them.

[The roadmap](doc/roadmap.md) lists what pfm may do someday.

## Changing pfm

`make audit` runs every check, and also runs by itself before each commit. `make dist` builds pfm for macOS, Linux, Windows, and the web page, and puts the results in `dist`.

pfm is published under the [GNU General Public License, version 3](LICENSE). It was inspired by [Terry Davis on simplicity](https://www.youtube.com/watch?v=k0qmkQGqpM8).
