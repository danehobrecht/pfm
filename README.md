# pfm

Programming for Mathematicians: math, typed the way a textbook writes it.

    $ ./pfm
    Type ? for help.
    pfm> √8
    2√2 ≈ 2.828427125
    pfm> let fib(n) = n if n < 2, fib(n - 1) + fib(n - 2) otherwise
    pfm> fib(100)
    354224848179261915075
    pfm> sin⁻¹(1/2)
    π/6 ≈ 0.5235987756

They know the math. They type the math. It does the math.

## Install

Install Go 1.22 or later, then build:

    make

`make audit` runs every check: file length, golangci-lint, and the tests. It also runs before each commit. `make dist` builds pfm for macOS, Linux, and Windows into `dist/`.

## Use

    ./pfm                          type math and see each answer
    ./pfm examples/savings.pfm     run a program
    ./pfm -i examples/primes.pfm   run a program, then keep typing
    ./pfm '20% of 64.50'           answer one line

If a symbol is not on your keyboard, type `:` and pick it from the menu.

## Learn

- [The guide](doc/guide.md) teaches pfm from the start.
- [`examples/`](examples) has three programs, simplest first: `savings.pfm`, `weekday.pfm`, and `primes.pfm`.
- [The roadmap](doc/roadmap.md) says what comes next.

Inspired by [Terry Davis on Simplicity](https://www.youtube.com/watch?v=k0qmkQGqpM8).
