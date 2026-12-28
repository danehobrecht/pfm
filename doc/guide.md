# Programming for Mathematicians (`.pfm`)

## Preface

pfm is a programming language whose notation is mathematics. You define a function as a book defines it. You make a decision with a definition by cases, and you repeat something with a sum, or with a function defined in terms of itself. You gather numbers into a set, and say what is true of all of them, and pfm can sometimes prove it. You write √ for a square root and ∈ for "is in". If you can read a math book, you can already read most programs in pfm. This guide is about writing them.

The language began with a small disappointment. The task was to write a program that finds prime numbers, and the method was plain: divide, and see whether the result is a whole number. But most languages do not divide the way mathematics does. They turn the answer into a decimal, and round it to fit the computer. Before you can write down a simple idea about numbers, you have to learn what the computer does to numbers. In pfm, 1/3 is one third. The computer's side of things is kept out of the way.

You can use pfm as a calculator, and we will start there, because a single line of arithmetic is the smallest thing that pfm can run. But each section adds one idea to the last. By the end of Chapter 1 we will have written the program that the language was made for: you give it a number, and it tells you whether the number is prime.

This guide assumes that you know some math, about as much as a high school teaches. It does not assume that you have ever written a program.

pfm is a small language, and it leaves a lot out. It does not keep track of units, or take integrals, and the equations it solves are the ones in a first course in algebra. In return, it can be described in a few pages and learned quickly.

Chapter 1 is a tutorial, and you should read it at the keyboard. Chapter 2 is about numbers. Chapter 3 goes back over deciding and repeating, which are the heart of programming. Chapter 4 is about sets and logic. Chapter 5 is about algebra, graphs, and proof. Chapter 6 is about whole programs, with three longer examples. Chapter 7 describes the functions that pfm provides, and Chapter 8 the keyboard. The appendices list the formulas that come with pfm, and every symbol it reads.

## Chapter 1: A Tutorial

### 1.1 Getting Started

The quickest way to start is the web page, [danehobrecht.github.io/pfm](https://danehobrecht.github.io/pfm), where there is nothing to install. Type in the line beside `pfm>`, under the answers, and skip to the first example below.

If pfm is on your computer, open a terminal, type `pfm`, and press Enter. pfm clears the screen, prints

    Type ? for help.
    pfm>

and waits. The `pfm>` is called the prompt. It means that pfm is ready for a line of math. Type `2 + 2`, press Enter, and pfm prints the answer:

    pfm> 2 + 2
    4

You have now run something in pfm. Everything else is done in the same way: you type a line, and pfm works it out. To leave, type `exit`.

Here are a few more to try. There is no × or ÷ on most keyboards, so pfm also reads `*` and `/`:

    pfm> 3 + 4 * 2
    11
    pfm> (3 + 4) * 2
    14
    pfm> 7/2
    7/2 = 3.5
    pfm> 1/3 + 1/6
    1/2 = 0.5

The last two are worth a look. The answer to 7/2 is the number 7/2, and pfm keeps it that way. The decimal after it is there for your convenience.

**Exercise 1-1.** Find 1/3. What does the bar over the 3 mean?

### 1.2 Typing Symbols

Mathematics has more symbols than a keyboard has keys. To type one that you do not have, type a colon and the start of its name. Try it with 3². Type `3`, then `:sq`. A menu opens under the line:

    pfm> 3:sq
     ²  squared
     √  squareroot

The first row is the one we want, so press Enter. The ² takes the place of what you typed. Press Enter once more to run the line:

    pfm> 3²
    9

If the row you want is not the first, move to it with the down arrow. Or type more of the name, and the menu gets shorter. That is the whole method, and it is the same for every symbol. These are the ones that we will need in this chapter:

    ²     :squared
    √     :root
    ≥     :greaterequal
    ∈     :in
    ℤ     :integers
    ℕ     :naturals
    Σ     :sum

You seldom need the whole name. For ≥, `:gr` and a look at the menu will do. If you do not know what pfm calls a symbol, guess. Most have several names, and Appendix B lists them all.

**Exercise 1-2.** Type √(3² + 4²).

### 1.3 True and False

pfm answers questions as well as sums:

    pfm> 2 + 2 = 5
    false
    pfm> 7/2 ≥ 3
    true

An `=` asks whether two things are equal. The answer is `true` or `false`.

Another kind of question is whether a number belongs to a set. ℤ is the set of integers, which are the whole numbers, with zero and the negatives. ∈ is read "is in":

    pfm> 6/2 ∈ ℤ
    true
    pfm> 7/2 ∈ ℤ
    false

This is how to ask whether one number divides another. 2 divides 6, because 6/2 is an integer. 2 does not divide 7. Remember this line. The program at the end of the chapter depends on it.

**Exercise 1-3.** Does 7 divide 91? Does 17?

### 1.4 Names

To give a number a name, use `let`:

    pfm> let n = 91
    pfm> n/7 ∈ ℤ
    true
    pfm> n/7
    13

`let n = 91` is what a book says, and it means what it means in a book: from here on, n is 91. pfm prints nothing after it, since there is nothing to answer.

A name for a number is a single letter. This is what allows pfm to read `2n` as 2 × n, and `4ac` as 4 × a × c, as every book does.

Compare these two lines:

    pfm> let n = 97
    pfm> n = 91
    false

The first gives n a new value. The second has no `let`, so it is a question, and n is not changed by it.

### 1.5 Deciding

A program often has to choose. Take the distance of x from zero. It is x itself, unless x is negative, and then it is -x:

    pfm> let x = -7
    pfm> x if x ≥ 0, -x otherwise
    7

What follows the `if` is a condition, which is a question like those in Section 1.3. If the answer is `true`, pfm uses what is before the `if`. If not, it goes on to what is after the comma, and `otherwise` means just what it says. Here -7 ≥ 0 is false, so the result is -x, which is 7.

Give x another value, and ask again. You need not type the line over, since the up arrow brings it back:

    pfm> let x = 5
    pfm> x if x ≥ 0, -x otherwise
    5

This time the condition is true, and the result is x.

There can be as many cases as you need. pfm takes them from left to right, and uses the first one whose condition is true. This line gives the sign of a number:

    pfm> 1 if x > 0, 0 if x = 0, -1 otherwise
    1

A book stacks the cases beside a tall brace, one to a line. We will do the same in Section 1.7, when a choice is worth keeping.

**Exercise 1-4.** Give a and b any values you like. Then write a line that gives the larger of the two. What does it do when they are equal?

### 1.6 Repeating

A program also has to repeat. The simplest way is an old friend. To add up the numbers from 1 to 100, write

    pfm> Σₖ₌₁¹⁰⁰ k
    5050

To type this, choose `:sum`. Then type `:subk=1` for the small k = 1 below, and `:power100` for the small 100 above, with Enter after each.

The k is the letter that counts. It could as well be i or n. pfm works out what follows the Σ for every k from 1 to 100, and adds up the results. What follows can be anything, and it can have cases. That makes a sum a good way to count: add 1 for each thing that you want to count, and 0 for everything else. Here is how many numbers divide 91:

    pfm> let n = 91
    pfm> Σₖ₌₁ⁿ (1 if n/k ∈ ℤ, 0 otherwise)
    4

pfm asked the question from Section 1.3 of every number from 1 to 91. The four that divide it are 1, 7, 13, and 91. Now try 97:

    pfm> let n = 97
    pfm> Σₖ₌₁ⁿ (1 if n/k ∈ ℤ, 0 otherwise)
    2

Only two numbers divide 97, and they must be 1 and 97. A number with exactly two divisors is called prime. So we have a way to find out whether a number is prime, and it takes nothing but a question, a choice, and a sum.

**Exercise 1-5.** Add up the odd numbers from 1 to 99. Try some other odd numbers in place of 99. What do you notice about the answers?

### 1.7 Functions

It is a nuisance to change n and go back for the same line every time we want to test another number. It would be better to give the line a name. `let` does this too, again as a book does. Here is a simple one first:

    pfm> let f(x) = 2x + 1
    pfm> f(5)
    11
    pfm> f(f(5))
    23

f is a function. f(5) puts 5 in place of x, and works out 2 × 5 + 1.

A function can decide and repeat like any other line, and its name may be a whole word. A good name says what the function does. Here is the choice from Section 1.5. Type the first line, press Enter, and go on:

    pfm> let size(x) =
    ...>     x if x ≥ 0,
    ...>     -x otherwise
    pfm> size(-7)
    7

This is what a book calls a definition by cases, and it is laid out as a book does it, with each case on a line of its own. When a `let` ends with `=`, pfm can see that there is more to come. It shows `...>` in place of `pfm>`, moves in a little, and waits for the next line. It does the same when a line ends with a comma. The last case has no comma, so the definition is finished. If you want to give up in the middle, press Enter on an empty line.

pfm would read the definition just as well on one line, and that is how the up arrow brings it back. But people read programs too. With one case to a line, you can see at a glance how many there are, and what each one gives.

A short choice inside a longer line is best left there, as in the sum that counts divisors:

    pfm> let prime(n) = Σₖ₌₁ⁿ (1 if n/k ∈ ℤ, 0 otherwise) = 2
    pfm> prime(91)
    false
    pfm> prime(97)
    true

The first `=` belongs to the `let`. The last one asks a question: is the number of divisors 2? So what the function works out is not a number, but `true` or `false`.

This small step is where arithmetic turns into programming. Once a function is defined, it is a new word in the language, and you can use it as if it had always been there. A program is mostly a list of such definitions, each one built from those before it.

A function may take more than one value:

    pfm> let divides(d, n) = n/d ∈ ℤ
    pfm> divides(7, 91)
    true

**Exercise 1-6.** Define `hyp(a, b)`, the longest side of a right triangle whose short sides are a and b.

**Exercise 1-7.** Define `larger(a, b)` from your line in Exercise 1-4.

### 1.8 Functions That Use Themselves

`prime` works harder than it needs to. It tries every number up to 91, though it could have stopped at 7. By hand, you would try 2, then 3, then 4, and so on, only until something divides 91. If the first number to do so is 91 itself, then 91 is prime.

A sum will not do for this, since you have to say in advance where it stops. What we want is a function that looks for the smallest divisor of n, and stops when it finds it. It must know which number to try, and we will call that d. If d divides n, we are finished, and the answer is d. If not, we should do the same thing with d + 1. That can be written just as it is said:

    pfm> let smallest(n, d) =
    ...>     d if n/d ∈ ℤ,
    ...>     smallest(n, d + 1) otherwise
    pfm> smallest(91, 2)
    7
    pfm> smallest(97, 2)
    97

`smallest` is defined in terms of itself. This may look like a circle, but it is not one, as you can see by following it. smallest(91, 2) is smallest(91, 3), because 2 does not divide 91. That is smallest(91, 4), and so on up to smallest(91, 7). There 7 divides 91, so the first case applies, and the answer is 7.

A function that uses itself is called recursive, and it is how to repeat something in pfm when you do not know how many times it will take. It needs a case that stops, and each step must bring it closer to stopping. Without that it would go on forever. pfm gives up after a while, and says `recursion too deep`.

Now a prime is a number whose smallest divisor is itself, so we can define `prime` again:

    pfm> let prime(n) = smallest(n, 2) = n
    pfm> prime(91)
    false
    pfm> prime(97)
    true

It is wise to try a new function at its edges, where mistakes like to hide. The smallest n is 1:

    pfm> prime(1)
    recursion too deep

We started at 2, and nothing from 2 up divides 1, so the function never stops. But 1 has only one divisor, so it is not a prime. It needs a case of its own:

    pfm> let prime(n) =
    ...>     false if n = 1,
    ...>     smallest(n, 2) = n otherwise
    pfm> prime(1)
    false
    pfm> prime(2)
    true

**Exercise 1-8.** n! is the product of the whole numbers from 1 to n. Since n! is n × (n - 1)!, it can be defined in terms of itself. Define `fact(n)`.

**Exercise 1-9.** The Fibonacci numbers begin 0, 1, and each one after that is the sum of the two before it. Define `fib(n)`, and find `fib(100)`.

### 1.9 A Program in a File

The prompt forgets your definitions when you leave. To keep them, put them in a file. Any editor that saves plain text will do. The name of the file should end in `.pfm`. This one is `prime.pfm`:

    let smallest(n, d) =
        d if n/d ∈ ℤ,
        smallest(n, d + 1) otherwise
    let prime(n) =
        false if n = 1,
        smallest(n, 2) = n otherwise
    let n ∈ ℕ
    prime(n)

pfm reads a file from top to bottom. On the web page, the box marked Program takes the place of the file. Type the lines there, and press Run.

The two functions are the ones from the last section, laid out as they were at the prompt. In a file you indent the cases yourself, with a tab or a few spaces, to show that they belong to the line above. pfm does not need this, but the reader does.

The line `let n ∈ ℕ` is new. We do not want a program that can only test 91. When a book wants to leave a value open, it says "let n be a natural number", and the reader may choose any one. `let n ∈ ℕ` says the same. ℕ is the set of natural numbers, 1, 2, 3, and so on, and the reader is whoever runs the program. When pfm comes to this line, it asks.

To run the program from a file, type `pfm` and the name of the file. Do this in the terminal, not at the prompt. We show the terminal with a `$`:

    $ pfm prime.pfm
    n = 91
    false

pfm printed `n = `, and we typed `91`. Run it again with another number, and it will tell you about that one.

This is the program that we set out to write in the Preface. It has two definitions, a question for the reader, and an answer, and each of them is something that you might find in a book.

The menu of symbols opens at the prompt, and in the editor vim once you have set it up, as Chapter 8 shows. Other editors do not have it. There you can type the whole name of a symbol, with a colon at each end, as in `let n :in: :naturals:`. pfm reads it as the symbol.

**Exercise 1-10.** What does the program do if you answer `1/2`? What if you answer `0`?

**Exercise 1-11.** Start with a whole number. If it is even, halve it. If it is odd, multiply it by 3 and add 1. Do this until you reach 1. Write a program that asks for the number and prints how many steps it takes. Try 27. No one has proved that every number gets to 1.

### 1.10 Building on What You Have

A function that you have written can go wherever pfm's own symbols can. Put `prime` inside a sum, and you can count the primes up to 100, just as we counted divisors:

    pfm> let smallest(n, d) =
    ...>     d if n/d ∈ ℤ,
    ...>     smallest(n, d + 1) otherwise
    pfm> let prime(n) =
    ...>     false if n = 1,
    ...>     smallest(n, 2) = n otherwise
    pfm> Σₖ₌₁¹⁰⁰ (1 if prime(k), 0 otherwise)
    25

Look at what that line is made of. It uses `prime`, which uses `smallest`, which uses nothing but division and ∈. We wrote each one, tried it, and then used it without thinking about how it works. All programs are written this way, including very large ones.

You have now seen the core of pfm: numbers, names, deciding, repeating, functions, and files. A great deal can be done with these alone, and it would be a good idea to stop here for a while and do some of it. The rest of this guide fills in the details.

**Exercise 1-12.** Add up the divisors of n that are less than n. A number that is equal to this sum is called perfect, and 6 is the first, since 6 = 1 + 2 + 3. Find the next.

## Chapter 2: Numbers

### 2.1 Fractions and Decimals

A number can be written in any of the usual ways:

    pfm> 3.75
    15/4 = 3.75
    pfm> 1 1/2 + ¾
    9/4 = 2.25
    pfm> 0.16̅
    1/6 = 0.16̅
    pfm> 3.2 × 10⁴
    32000

A decimal is exactly what it says. 3.75 is 15/4, and 0.16̅, with a bar over the 6, is 1/6. The bar is `:repeat`, chosen after you type the digit. ¾ is `:threequarters`, or you can type 3/4. ¹⁰ is `:power10`, and any other power is typed the same way. Large numbers are written without commas: 32000, not 32,000.

`%` divides by 100, and `of` multiplies. A tip of 20% on a dinner of $64.50 is

    pfm> 20% of 64.50
    129/10 = 12.9

**Exercise 2-1.** Is 0.9̅ less than 1? Decide first, then ask pfm.

### 2.2 Rounding

pfm shows at most 10 digits of a decimal. If a decimal ends or repeats within that, you see all of it, after an `=`. If not, it is rounded, and you see an `≈`:

    pfm> 1/7
    1/7 = 0.1̅4̅2̅8̅5̅7̅
    pfm> 1/97
    1/97 ≈ 0.01030927835

Only what you see is rounded. The number that pfm keeps is still 1/97:

    pfm> 1/97 × 97
    1

When you want the rounded number itself, use `round`, and say how many places to keep:

    pfm> round(1/97, 4)
    103/10000 = 0.0103

If the first digit dropped is 5 or more, the last digit kept goes up by 1.

A very large or very small decimal is written with a power of 10:

    pfm> 1/2⁵⁰
    1/1125899906842624 ≈ 8.881784197 × 10⁻¹⁶

### 2.3 Roots, π, and e

Roots, π, and e are kept exact too, and simplified as you would by hand. Type `:root` for √, `:cuberoot` for ∛, and `:pi` for π:

    pfm> √12 ÷ √3
    2
    pfm> 1/√2
    √2/2 ≈ 0.7071067812
    pfm> ∛(-8)
    -2
    pfm> π + π
    2π ≈ 6.283185307

A sum of unlike things, such as 1 and √2, stays a sum. pfm multiplies it out, collects what is alike, and leaves no root at the bottom of a fraction:

    pfm> (1 + √2)²
    3 + 2√2 ≈ 5.828427125
    pfm> 1/(1 + √2)
    √2 - 1 ≈ 0.4142135624

The golden ratio, φ, is a number whose square is 1 more than itself. Since pfm has the number and not just its digits, it can say so for certain:

    pfm> let φ = (1 + √5)/2
    pfm> φ² = φ + 1
    true

An exponent can be a fraction. Type `:power2/3` to raise 2/3:

    pfm> 8²ᐟ³
    4

Nothing raised can be raised again. For an exponent such as the -x²/2 in the bell curve, do what a book does, and write exp(x) for eˣ: `exp(-x²/2)`.

Some numbers have no exact form to write. The sine of 1 is one, and pfm gives the decimal alone:

    pfm> sin 1
    ≈ 0.8414709848

There is nothing before the `≈` because there is nothing to put there. pfm keeps about 30 digits, which is more than it shows, and nearly always more than a program needs. It does the same with a sum of more than 10 unlike terms, which no one would want to read.

### 2.4 Comparing

The signs are = ≠ < > ≤ ≥, and the answer is `true` or `false`. The three that are not on the keyboard are `:notequal`, `:lessequal`, and `:greaterequal`.

    pfm> 22/7 > π
    true
    pfm> √2 × √2 = 2
    true
    pfm> 1/3 = 0.3333333333
    false

The last is false because ten 3s are not the same as 3s forever. To ask whether two numbers are close, use ≈, which is `:approximately`. The digits that you write say how close. π rounds to 3.14 at two places, and to 3.1416 at four:

    pfm> π ≈ 3.14
    true
    pfm> π ≈ 3.1416
    true
    pfm> π ≈ 3.15
    false

What comes after the ≈ must be a decimal, since a number like 22/7 does not say how many places you mean.

Note that an `=` without `let` asks a question. It never changes a value. If x is 4, then `x = 5` is `false`, and x is still 4.

When a number is known only by its decimal, there is a trap. (1 + sin 1) - sin 1 is 1, but pfm has only the digits of 1 + sin 1 to work from. They cannot show whether the result is 1 or something extremely close to it. pfm says so, and does not guess:

    pfm> (1 + sin 1) - sin 1 = 1
    cannot tell whether ≈ 1 and 1 are equal

**Exercise 2-2.** Find a fraction between π and 22/7.

### 2.5 The Order of Operations

Powers come first, then multiplication and division, then addition and subtraction. Within a kind, pfm works from left to right. There are two places to be careful.

    pfm> let x = 3
    pfm> 1/2x
    write 1/(2x) or (1/2)x, since a reader may take this either way
    pfm> (1/2)x
    3/2 = 1.5

On paper, a fraction bar shows what is under it. A / does not, and people read 1/2x in two ways. pfm does not guess. The same is true of a / after a function without parentheses:

    pfm> sin π/2
    write sin(π/2) or (sin π)/2, since a reader may take this either way

Where there is no such doubt, things written side by side are multiplied before anything is divided, so x/2y is x/(2y).

    pfm> -3²
    -9
    pfm> (-3)²
    9

The power comes before the minus sign, so -3² means -(3²).

Two signs may not stand side by side. pfm tells you what to type instead:

    pfm> 5 - -3
    put -3 in parentheses: (-3)
    pfm> 5 - (-3)
    8

### 2.6 Ratios, Remainders, and Bases

A colon with a space on each side makes a ratio, in lowest terms:

    pfm> 6 : 8
    3 : 4

`mod` gives the remainder after division. The remainder is never negative when you divide by a positive number:

    pfm> 17 mod 5
    2
    pfm> (-7) mod 3
    2

A small number below the line is a base. Type `:sub2` for ₂, and any other base the same way. The digits above 9 are capital letters, since a₁₆ is a name:

    pfm> 1011₂
    11
    pfm> FF₁₆
    255

Few fractions come to an end in every base. 0.306 goes on forever in base 12, so a book rounds it. That calls for an ≈, which counts the places in whatever base you write:

    pfm> 0.306 ≈ 0.3809₁₂
    true

**Exercise 2-3.** What is the last digit of 2¹⁰⁰? Let pfm find it, with one short line.

### 2.7 Names with a Number Below

When a book needs two of something, it writes x₁ and x₂. So can you. Type `x`, then `:sub1`. Here is the slope of the line through two points, (x₁, y₁) and (x₂, y₂):

    pfm> let slope(x₁, y₁, x₂, y₂) = (y₂ - y₁)/(x₂ - x₁)
    pfm> slope(1, 2, 3, 8)
    3

x₁ is still one name, so x₁y₂ is x₁ × y₂. But a capital letter can also be a digit, and A₁₆ is the number 10 in base 16, as in the last section.

**Exercise 2-4.** The two solutions of ax² + bx + c = 0 are usually called x₁ and x₂. Define `x₁(a, b, c)` and `x₂(a, b, c)`. What are the sum and the product of the solutions of x² - x - 1 = 0?

## Chapter 3: Deciding and Repeating

### 3.1 Conditions

A condition is anything that is `true` or `false`. A comparison is one, and so is a question with ∈. A function that returns `true` or `false` is a condition with a name, and it can be used wherever a condition can:

    pfm> let even(n) = n/2 ∈ ℤ
    pfm> let half(n) =
    ...>     n/2 if even(n),
    ...>     (n - 1)/2 otherwise
    pfm> half(10)
    5
    pfm> half(7)
    3

Comparisons can be chained, as they are in a book:

    pfm> let x = 3
    pfm> 0 ≤ x < 10
    true

The chain is true when every link is. Section 4.4 shows how to join any conditions with "and", "or", and "not".

### 3.2 Cases

A definition by cases has this form:

    let f(x) =
        value if condition,
        value if condition,
        value otherwise

There can be any number of cases. They are tried in order, from the top, and the first one whose condition is true gives the value. The rest are passed over. The `otherwise` at the bottom takes whatever is left.

You can put the order to work. In the calendar, a year that divides by 4 is a leap year, except that a year that divides by 100 is not, except that a year that divides by 400 is. Put the last exception first:

    pfm> let leap(y) =
    ...>     true if y/400 ∈ ℤ,
    ...>     false if y/100 ∈ ℤ,
    ...>     y/4 ∈ ℤ otherwise
    pfm> leap(1900)
    false
    pfm> leap(2000)
    true
    pfm> leap(2024)
    true

When pfm gets to the second case, it already knows that y does not divide by 400. So the second case need not mention it.

You may leave out the `otherwise`. Then the function is not defined where no case is true, and pfm says so if you ask:

    pfm> let h(x) = √x if x ≥ 0
    pfm> h(-4)
    no case applies

It is usually better to find out than to get a wrong answer.

**Exercise 3-1.** A tax is 10% of the first $10000 that you earn, and 20% of anything above that. Define `tax(x)`. Then add a rate of 30% for anything above $50000.

### 3.3 Searching

The function `smallest` in Chapter 1 is a search. It looks at one number after another until it finds one with the property it wants. Many programs are built around a search, and they all have the same shape:

    pfm> let smallest(n, d) =
    ...>     d if n/d ∈ ℤ,
    ...>     smallest(n, d + 1) otherwise

Notice how it counts. Other languages keep a number in a variable, and change it as they go. In pfm, as in mathematics, a variable does not change while you are using it. Instead, the function begins again with a new value, d + 1.

This search has a weakness. If n is a large prime, it tries every number up to n, and there are too many:

    pfm> smallest(1000003, 2)
    recursion too deep

A little thought will fix it. If n is a × b, then a and b cannot both be greater than √n. So if nothing up to √n divides n, nothing will until n itself, and we can stop:

    pfm> let smallest(n, d) =
    ...>     n if d² > n,
    ...>     d if n/d ∈ ℤ,
    ...>     smallest(n, d + 1) otherwise
    pfm> smallest(1000003, 2)
    1000003
    pfm> smallest(2²⁹ - 1, 2)
    233

The first search would have needed a million steps for 1000003. This one needs a thousand. A better method is worth more than a faster computer.

**Exercise 3-2.** Put the new `smallest` in `prime.pfm`. Does `prime` still need its case for 1?

**Exercise 3-3.** Write a function that finds the first prime that is at least n.

**Exercise 3-4.** Every whole number greater than 1 is a product of primes, and `smallest` finds one of them. Define `largest(n)`, the largest prime that divides n. What is it for 600851475143?

### 3.4 Sequences

A sequence is often given by its first term, and a rule that gets each term from the one before. Newton's method for √2 is one. Start with 1. Then average each term x with 2/x to get the next. As a program, `newton.pfm`, it is:

    let x(n) =
        1 if n = 0,
        (x(n - 1) + 2/x(n - 1))/2 otherwise
    x(1)
    x(2)
    x(3)
    x(4)
    x(5)² - 2

The last line shows how far the square of the fifth term is from 2.

    $ pfm newton.pfm
    3/2 = 1.5
    17/12 = 1.416̅
    577/408 ≈ 1.414215686
    665857/470832 ≈ 1.414213562
    1/393146012008229658338304 ≈ 2.54358424 × 10⁻²⁴

Since pfm keeps exact fractions, the error is not a guess. It is exactly 1 over a number of 24 digits.

**Exercise 3-5.** Change the program to ask for the number whose square root it finds.

**Exercise 3-6.** You put $1000 in a bank that pays 5% a year, and add $100 at the end of each year. Define `balance(t)`, the amount after t years. When does it pass $5000?

### 3.5 Sums and Products

The k = 1 below a Σ names the letter that counts, and says where it starts. The number above says where it stops, and it may be a letter or a short formula. To type the parts below and above, put what you want after `:sub` and `:power`, as in `:subi=0` and `:powern-1`.

Π, which is `:product`, multiplies instead of adding:

    pfm> Πₖ₌₁⁵ k
    120

A sum takes in what follows it as far as the next + or -. If there is more, put parentheses around it:

    pfm> Σₖ₌₁³ k² + 1
    15
    pfm> Σₖ₌₁³ (k² + 1)
    17

The first is 1 + 4 + 9, and then 1 more. The second adds the 1 three times.

Cases inside a sum choose what to add. This adds up the divisors of n that are less than n:

    pfm> let s(n) = Σₖ₌₁ⁿ⁻¹ (k if n/k ∈ ℤ, 0 otherwise)
    pfm> s(12)
    16

A sum and a search work well together. A perfect number is equal to the sum of its smaller divisors, so this program, `perfect.pfm`, finds the first perfect number that is at least n:

    let s(n) = Σₖ₌₁ⁿ⁻¹ (k if n/k ∈ ℤ, 0 otherwise)
    let perfect(n) =
        n if s(n) = n,
        perfect(n + 1) otherwise
    let n ∈ ℕ
    perfect(n)

    $ pfm perfect.pfm
    n = 29
    496

**Exercise 3-7.** Add 1/k! for k from 0 to 10, where k! is the product of the numbers from 1 to k. What number is the answer close to? Try 20.

**Exercise 3-8.** 220 and 284 are called amicable, because s(220) = 284 and s(284) = 220. Write a program that asks for n and finds the first number that is at least n and has such a partner. A perfect number is its own partner. How will you leave it out?

### 3.6 Which One to Use

If you know in advance how many times to repeat, use a sum or a product. If you repeat until something happens, use recursion.

Both have limits, so that a mistake cannot run forever. pfm stops a line after a million steps, and it stops a function that uses itself too many times without returning. If you see `recursion too deep` and the function does have a case that stops, look for a better method, as we did in Section 3.3, or for a way to use a sum.

A recursive function need not go one at a time. To add up the digits of n, take off the last digit, and add it to the sum of the digits that are left. The last digit is `n mod 10`, which is the remainder when n is divided by 10. ⌊ ⌋ rounds down to a whole number, and is typed `:leftfloor` and `:rightfloor`.

    pfm> let digits(n) =
    ...>     n if n < 10,
    ...>     n mod 10 + digits(⌊n/10⌋) otherwise
    pfm> digits(1776)
    21
    pfm> digits(2¹⁰⁰)
    115

2¹⁰⁰ is a very large number, but it has only 31 digits, so the function uses itself only 30 times.

**Exercise 3-9.** Write a function that writes n backward, so that 1776 becomes 6771.

## Chapter 4: Sets and Logic

### 4.1 Sets

A set is a collection of things. Write what is in it between braces:

    pfm> let A = {3, 1, 2}
    pfm> A
    {1, 2, 3}
    pfm> 2 ∈ A
    true

A set has no order, and nothing is in it twice. So pfm lists the members from least to greatest, and two sets are equal when they have the same members:

    pfm> {1, 2} = {2, 1, 1}
    true

For a long set, give the start and the end, with … between them. That is `:ellipsis`, or three periods. If you give more than one number before it, they set the step:

    pfm> {1, ..., 5}
    {1, 2, 3, 4, 5}
    pfm> {2, 4, …, 100}
    {2, 4, 6, …, 100}

pfm uses … in its answers too, when a set is long and its steps are even.

The bars that give the size of a number also give the size of a set, which is how many members it has:

    pfm> |{2, 4, …, 100}|
    50

The set with nothing in it is ∅, or `:emptyset`.

Five sets have names in pfm:

    ℙ   :primes       2, 3, 5, 7, and so on
    ℕ   :naturals     1, 2, 3, and so on
    ℤ   :integers     the whole numbers, with zero and the negatives
    ℚ   :rationals    the fractions
    ℝ   :reals        all of the numbers in pfm

These are infinite, so pfm cannot list them. But it can tell what is in them. ∉, which is `:notin`, asks whether something is not:

    pfm> 0.3̅ ∈ ℚ
    true
    pfm> √2 ∉ ℚ
    true
    pfm> 2¹²⁷ - 1 ∈ ℙ
    true

Some books count 0 as a natural number. pfm does not.

### 4.2 Choosing the Members

Often you do not want to list a set, but to say what is true of its members. A book writes this with a colon, which is read "such that". Here are the numbers n from 1 to 30 such that n is prime:

    pfm> {n ∈ {1, …, 30} : n ∈ ℙ}
    {2, 3, 5, 7, 11, 13, 17, 19, 23, 29}

What follows the colon can be any condition, with functions of your own. In Section 3.5 we wrote a program that looks for one perfect number. This finds them all, up to 500:

    pfm> let s(n) = Σₖ₌₁ⁿ⁻¹ (k if n/k ∈ ℤ, 0 otherwise)
    pfm> {n ∈ {1, …, 500} : s(n) = n}
    {6, 28, 496}

If the letter and its set come after the colon, what is before it is worked out for each member:

    pfm> {n² : n ∈ {1, …, 6}}
    {1, 4, 9, 16, 25, 36}

**Exercise 4-1.** How many primes are there up to 1000? Compare your line with the sum in Section 1.10.

**Exercise 4-2.** Find the set of remainders when a square is divided by 4. What does it tell you about 1000003, which leaves a remainder of 3?

### 4.3 Combining Sets

A ∪ B is everything in A or in B, and A ∩ B is everything in both. They are `:union` and `:intersection`.

    pfm> let A = {1, …, 6}
    pfm> let B = {2, 4, …, 10}
    pfm> A ∪ B
    {1, 2, 3, 4, 5, 6, 8, 10}
    pfm> A ∩ B
    {2, 4, 6}

A ⊆ B asks whether every member of A is in B. It is `:subset`, and ⊈ is `:notsubset`:

    pfm> A ∩ B ⊆ A
    true
    pfm> ℕ ⊆ ℤ ⊆ ℚ
    true

∪ and ∩ do not mix without parentheses, since A ∪ B ∩ C might mean either of two things. pfm asks you to say which.

**Exercise 4-3.** Write the set of divisors of n as a function, `D(n)`. What is the greatest member of D(12) ∩ D(18)?

### 4.4 And, Or, Not

Conditions can be joined into longer ones:

    ¬P       :not             P is false
    P ∧ Q    :and             both are true
    P ∨ Q    :or              at least one is true
    P ⇒ Q    :implies         if P is true, then so is Q
    P ⇔ Q    :ifandonlyif     both are true, or both are false

You can also type `~` for ¬. Two more signs are useful with these. d ∣ n asks whether d divides n, and d ∤ n whether it does not. They are `:divides` and `:notdivides`. So 2 ∣ n is a shorter way to say n/2 ∈ ℤ, which has served us since Section 1.3. It is not the | on your keyboard, which is for absolute value.

    pfm> let n = 12
    pfm> 2 ∣ n ∧ 3 ∣ n
    true
    pfm> 5 ∣ n ∨ 5 ∣ n + 1
    false

With ∧, the leap years of Section 3.2 can be said in one breath:

    pfm> let leap(y) = 4 ∣ y ∧ (100 ∤ y ∨ 400 ∣ y)
    pfm> leap(1900)
    false
    pfm> leap(2024)
    true

The parentheses are needed. As with sets, pfm will not guess what P ∧ Q ∨ R means.

⇒ surprises most people at first. It says nothing about what happens when P is false, so then it is true:

    pfm> 1 = 2 ⇒ 2 = 3
    true

⇔ can surprise you in the same way. It asks whether two conditions agree, and two that are both false do agree:

    pfm> let x = 0
    pfm> let y = 0
    pfm> x = 1 ⇔ y = 1
    true
    pfm> let y = 1
    pfm> x = 1 ⇔ y = 1
    false

None of these signs makes a choice. They join conditions into a new condition, which is `true` or `false` like any other. To choose, put it after an `if`.

pfm works from left to right, and stops when it knows the answer. So a condition may protect the one after it. Here nothing is divided by 0:

    pfm> let x = 0
    pfm> x ≠ 0 ∧ 1/x > 5
    false

### 4.5 For All, There Exists

∀ says that something is true for every member of a set, and ∃ says that it is true for at least one. They are `:forall` and `:exists`. After the set, put a comma, and then what you want to say:

    pfm> ∀n ∈ {1, …, 50}, 2 ∣ n² + n
    true
    pfm> ∃n ∈ {1, …, 50}, n² = 2n
    true

One can go inside another. This says that every even number from 4 to 100 is a sum of two primes:

    pfm> let P = {n ∈ {1, …, 100} : n ∈ ℙ}
    pfm> ∀n ∈ {4, 6, …, 100}, ∃p ∈ P, n - p ∈ P
    true

Christian Goldbach guessed in 1742 that it is true of every even number above 2. No one has proved it.

Here pfm tries the members one at a time, so the set must be finite. That is less than a proof. Leonhard Euler noticed that n² + n + 41 is prime for a great many n:

    pfm> ∀n ∈ {1, …, 39}, n² + n + 41 ∈ ℙ
    true
    pfm> ∀n ∈ {1, …, 40}, n² + n + 41 ∈ ℙ
    false

Someone who stopped at 39 would have been sure, and wrong. Section 5.5 shows how to do better than try.

**Exercise 4-4.** Why must n² + n + 41 fail at n = 40? You do not need pfm for this.

**Exercise 4-5.** Define `prime(n)` in one line with ∀ and ∤, and without ℙ. What should it say about 1?

### 4.6 Lists

A list is written with parentheses. Unlike a set, it has an order, and it can hold the same thing twice:

    pfm> (1, 2) = (2, 1)
    false

In Exercise 3-4 you found the prime factors of a number one at a time. `factor` gives them all, in a list:

    pfm> factor(360)
    (2, 2, 2, 3, 3, 5)

A sequence is a list made by a rule. Put the rule in parentheses, and limits after it, as for a sum:

    pfm> (n²)ₙ₌₁¹⁰
    (1, 4, 9, 16, 25, 36, 49, 64, 81, 100)

Type the limits as you do after a Σ: `:subn=1`, then `:power10`. The rule can be a function. These are the terms of Newton's sequence, from Section 3.4, which took a line each before:

    pfm> let x(n) =
    ...>     1 if n = 0,
    ...>     (x(n - 1) + 2/x(n - 1))/2 otherwise
    pfm> (x(n))ₙ₌₁⁴
    (3/2, 17/12, 577/408, 665857/470832)

A list of two is a pair, and a set can hold pairs. These are the points with whole coordinates on a circle of radius 5, in the first quadrant:

    pfm> {(a, √(25 - a²)) : a ∈ {n ∈ {0, …, 5} : √(25 - n²) ∈ ℤ}}
    {(0, 5), (3, 4), (4, 3), (5, 0)}

**Exercise 4-6.** Print the first 20 Fibonacci numbers in one list.

## Chapter 5: Algebra

### 5.1 Letters with No Value

So far, every letter has stood for a number by the time pfm had to work something out. It need not:

    pfm> (x + 1)²
    x² + 2x + 1
    pfm> (a + b)(a - b)
    a² - b²

No one has said what x is, so pfm leaves it as x, and does what you would do on paper: it multiplies out, and puts like terms together. The answer is true for every x. When it is not, pfm says so:

    pfm> (x² - 1)/(x - 1)
    x + 1, x ≠ 1

If x were 1, this would divide by 0.

If x does have a value, pfm uses it, as always. At the prompt this can surprise you, when a letter still has a value from an hour ago. To take the value away, type `let x ∈ ℝ`, and when pfm asks, press Enter and nothing else. Then x is any real number, which is what a book means by those words.

The result can have several letters, and any exact numbers, but it must be a polynomial. This is a small part of algebra, but it goes a long way. A function takes a polynomial as readily as a number:

    pfm> let f(x) = x² - 3x
    pfm> f(10)
    70
    pfm> f(x + 1) - f(x)
    2x - 2

A function can also have letters that are left open:

    pfm> let q(x) = ax² + bx + c
    pfm> q(2)
    4a + 2b + c
    pfm> let a = 3
    pfm> q(2)
    2b + c + 12

**Exercise 5-1.** Multiply out (a + b)⁵. Where have you seen the numbers in it? Compare them with C(5, k) for k from 0 to 5. C is in Section 7.1.

### 5.2 Equations

An equation with a letter that has no value is a question: what is the letter?

    pfm> 2x + 3 = 11
    x = 4
    pfm> x² - 5x + 6 = 0
    x ∈ {2, 3}
    pfm> x² = x + 1
    x ∈ {(1 - √5)/2, (1 + √5)/2}

When there is more than one solution, pfm gives the set of them. The last set holds the golden ratio, from Section 2.3. pfm looks for real numbers only, and when there are none, the set is empty:

    pfm> x² + 1 = 0
    x ∈ ∅

To look somewhere else, use the notation for sets from Section 4.2. Then the set may be infinite, as long as what follows the colon is an equation:

    pfm> {n ∈ ℕ : n² = 9}
    {3}

If both sides are the same for every x, the equation is simply true:

    pfm> (a + b)² = a² + 2ab + b²
    true

To solve an equation by hand, you often factor it first. `factor` does this for a polynomial in one letter, as it does for a whole number:

    pfm> factor(x² - 5x + 6)
    (x - 2)(x - 3)
    pfm> factor(x⁴ - 1)
    (x + 1)(x - 1)(x² + 1)

pfm works the same way. It factors, and then solves each factor by itself. It can do that when the factor has degree 2 or less, or is as simple as x³ - 5. Otherwise it says so:

    pfm> x³ - x - 1 = 0
    pfm cannot solve this; it has a part of degree 3 that does not factor

**Exercise 5-2.** A ball is dropped from 100 meters, and after t seconds its height is 100 - 4.9t². When does it land? Why are there two answers?

### 5.3 Graphs

To draw a graph, write its equation as a book does, with y on the left. After a comma, say how far x goes:

    pfm> y = x² - 2, -3 ≤ x ≤ 3
     8                               │
                                     │
       ⠘⣄                            │                            ⣠⠋
     6  ⠈⢆                           │                           ⡰⠁
         ⠈⢧⡀                         │                         ⢀⡼⠁
           ⠳⡀                        │                        ⢀⠞
     4      ⠙⣄                       │                       ⣠⠋
             ⠈⢦⡀                     │                     ⢀⡴⠁
               ⠱⣄                    │                    ⣠⠎
     2          ⠈⢢⡀                  │                  ⢀⡔⠁
                  ⠙⢦⡀                │                ⢀⡴⠋
                    ⠙⢦⡀              │              ⢀⡴⠋
     0 ───────────────⠙⠦⡀────────────┼────────────⢀⠴⠋───────────────
                        ⠈⠓⢤⡀         │         ⢀⡤⠚⠁
                           ⠈⠓⠦⣄⣀     │     ⣀⣠⠴⠚⠁
    -2                         ⠈⠉⠑⠒⠒⠒⠲⠒⠒⠒⠊⠉⠁
       -3                            0                             3

If you leave out the limits, x goes from -5 to 5. pfm chooses how far y goes. Any function of x will do, and the limits can be any numbers:

    pfm> y = sin x, -2π ≤ x ≤ 2π
       1      ⢀⡠⠤⠤⣀                   │    ⢀⡠⠤⠤⣀
             ⣠⠏   ⠈⢧⡀                 │   ⣠⠏   ⠈⢧⡀
            ⣰⠃      ⢳⡀                │  ⣰⠃      ⢳⡀
     0.5   ⢰⠃        ⢳                │ ⢰⠃        ⢳
          ⢠⠃          ⢣               │⢠⠃          ⢣
         ⢀⡎           ⠈⣆              ⢀⡎           ⠈⣆
       0 ⠸─────────────⠘⡄─────────────⡼─────────────⠘⡄─────────────⡤
                        ⠹⡀           ⡸⠁              ⠹⡀           ⡸⠁
                         ⢣          ⢠⠃│               ⢣          ⢠⠃
    -0.5                  ⢧        ⢠⠇ │                ⢧        ⢠⠇
                          ⠈⢧      ⢠⠏  │                ⠈⢧      ⢠⠏
                           ⠈⢳⡀   ⣰⠋   │                 ⠈⢳⡀   ⣰⠋
      -1                     ⠉⠒⠖⠊⠁    │                   ⠉⠒⠖⠊⠁
         -2π                          0                           2π

A graph is often the quickest way to see what a function does. The one that pfm could not solve in the last section, x³ - x - 1 = 0, has a solution where its graph crosses 0:

    pfm> y = x³ - x - 1, 1 ≤ x ≤ 2
     6

                                                               ⢀⣠⠴⠚⠉
     4                                                     ⢀⣠⠴⠚⠉
                                                       ⣀⡤⠔⠚⠉
                                                  ⢀⣠⠴⠒⠋⠁
     2                                       ⣀⡠⠴⠒⠋⠁
                                      ⢀⣀⡠⠤⠒⠊⠉⠁
                               ⣀⣀⡤⠤⠖⠒⠋⠉
     0 ──────────────⢀⣀⣀⡠⠤⠤⠒⠒⠋⠉⠁────────────────────────────────────
       ⢀⣀⣀⣀⣀⠤⠤⠤⠴⠒⠒⠒⠉⠉⠉
       ⠈
    -2
       1                                                           2

It is near 1.3. The next section finds more digits.

**Exercise 5-3.** Draw y = 1/x and y = tan x. What happens where they are not defined?

### 5.4 Slopes

The slope of a curve says how fast it rises. If f is a function, f' is its slope, and you type it with an apostrophe:

    pfm> let f(x) = x³ - x - 1
    pfm> f'(x)
    3x² - 1
    pfm> f'(2)
    11

A book calls f' the derivative of f. f'' is the slope of the slope. pfm takes the slope of any function that comes out as a polynomial, and of no others.

Where a smooth curve is highest or lowest, its slope is 0. Suppose that you have 100 meters of fence, to go around three sides of a field, with a river on the fourth. If the two sides that meet the river are x meters each, the third is 100 - 2x:

    pfm> let area(x) = x(100 - 2x)
    pfm> area'(x) = 0
    x = 25
    pfm> area(25)
    1250

Slopes also solve equations. In Section 3.4 we found √2 with a sequence of Newton's, in which each guess gave a better one. That was one case of a method that works for almost any function. Follow the slope down from the curve to 0, and you land closer to the solution than you began:

    pfm> let f(x) = x³ - x - 1
    pfm> let x(n) =
    ...>     1 if n = 0,
    ...>     x(n - 1) - f(x(n - 1))/f'(x(n - 1)) otherwise
    pfm> x(1)
    3/2 = 1.5
    pfm> x(2)
    31/23 ≈ 1.347826087
    pfm> x(3)
    71749/54142 ≈ 1.325200399
    pfm> x(4)
    448712783118393/338723203112569 ≈ 1.324718174

The solution is 1.324717957, to ten digits, and x(4) already has six of them. The next has all ten.

**Exercise 5-4.** An open box is made from a sheet of cardboard, 12 inches by 12, by cutting a square of side x from each corner and folding up the sides. Which x makes the largest box?

### 5.5 Proof

In Chapter 1 we added the numbers from 1 to 100, and pfm did 100 additions. There is a formula that does without them. It is said that Carl Friedrich Gauss found it as a schoolboy: the sum of the numbers from 1 to n is n(n + 1)/2. We could try it for every n up to 50, as in Section 4.5. But we want to know that it is true for every natural number, and there is no end to those.

Write ℕ in place of the finite set, and pfm looks for a proof:

    pfm> ∀n ∈ ℕ, Σₖ₌₁ⁿ k = n(n + 1)/2
    proved

The proof is by induction. First, the formula is true for n = 1. Second, if it is true for some n, then it is true for n + 1. To see that, add n + 1 to both sides. On the left you have the sum up to n + 1. On the right you have n(n + 1)/2 + n + 1, which is (n + 1)(n + 2)/2, and that is the formula for n + 1. So it is true for 1, and therefore for 2, and therefore for 3, and so on without end. The second step is algebra, with a letter that has no value, and that is why pfm can do it.

Here are some others:

    pfm> ∀n ∈ ℕ, Σₖ₌₁ⁿ (2k - 1) = n²
    proved
    pfm> ∀n ∈ ℕ, Σₖ₌₀ⁿ 2ᵏ = 2ⁿ⁺¹ - 1
    proved
    pfm> ∀n ∈ ℕ, 6 ∣ n³ - n
    proved

When algebra alone is enough, the set can be ℝ, and there can be more than one letter:

    pfm> ∀x, y ∈ ℝ, (x + y)(x - y) = x² - y²
    proved

A statement that is not true needs only one n to show it, and pfm gives you the first:

    pfm> ∀n ∈ ℕ, n² + n + 41 ∈ ℙ
    false, at n = 40

There is a third answer:

    pfm> ∀n ∈ ℕ, n < 2ⁿ
    cannot tell; it is true for n from 1 to 50

This one is true, and you can prove it, but pfm cannot. It proves that two formulas are equal, or that one number divides another, when they are made of sums, products, powers, and factorials. No program can prove everything that is true. That is itself a theorem, which Kurt Gödel proved in 1931. So `cannot tell` means what it says, and the rest is up to you.

**Exercise 5-5.** Find a formula for the sum of the first n cubes, and have pfm prove it. Compare it with the sum of the first n numbers.

**Exercise 5-6.** Prove, on paper, that n < 2ⁿ for every n ∈ ℕ.

## Chapter 6: Programs

### 6.1 What a Function Remembers

A function remembers the values that other names had when you defined it:

    pfm> let a = 3
    pfm> let g(x) = ax
    pfm> g(2)
    6
    pfm> let a = 100
    pfm> g(2)
    6

Changing a afterward does not change g. This is on purpose. Once a function works, nothing that you write later can break it. If you do want g to use the new a, define g again.

It also means that order matters. A function must come after the functions that it uses.

You may define any name again, except π, e, and symbols such as Σ, which are fixed.

### 6.2 Asking

After `let`, ∈ asks the person who runs the program for a value. pfm checks what they type, and asks again if it is not in the set:

    pfm> let n ∈ ℕ
    n = 1/2
    1/2 is not in ℕ
    n = 3
    pfm> n²
    9

If the person presses Enter and types nothing, n is left open, as in Section 5.1.

So choose the set with care. If a program needs a whole number, say `let n ∈ ℕ`, and the rest of the program need not worry about 1/2. If it needs a month, say `let m ∈ {1, …, 12}`, and it need not worry about 13. Any set will do.

It also helps to say what the letter is for. Anything after a `#` is a comment. It is for people who read the program, and pfm passes over it. Use one wherever a reader might wonder what a line does, or why.

### 6.3 Example: Savings

Our first longer program, `examples/savings.pfm`, finds the interest that savings earn:

    let P ∈ ℝ  # the amount saved
    let r ∈ ℝ  # the rate for a year, like 5%
    let t ∈ ℝ  # how many years
    interest(P, r, t) if r < 1, interest(P, r%, t) otherwise

`interest` comes with pfm, and Appendix A lists others like it. It is P(1 + r)ᵗ - P, the formula for compound interest.

    $ pfm examples/savings.pfm
    P = 1000
    r = 5%
    t = 3
    1261/8 = 157.625

The formula is the easy part. The last line is there because of people. One will type a rate as `5%`, and another as `5`. So a rate of 1 or more is taken as a percent. A good program expects that its reader will not type exactly what its writer had in mind.

**Exercise 6-1.** What does the program do with a rate of `0.5`? What should you type for half of a percent?

### 6.4 Example: The Day of the Week

On what day of the week was July 4, 1776? There is a formula for it, found by Christian Zeller in the 1880s. This is `examples/weekday.pfm`:

    let z(m, d, y) = (d + ⌊13(m + 1)/5⌋ + y + ⌊y/4⌋ - ⌊y/100⌋ + ⌊y/400⌋) mod 7
    let weekday(m, d, y) =
        z(m + 12, d, y - 1) if m < 3,
        z(m, d, y) otherwise
    let m ∈ {1, …, 12}  # the month
    let d ∈ {1, …, 31}  # the day
    let y ∈ ℕ  # the year
    weekday(m, d, y)

The answer is the number of the day: 1 for Sunday, 2 for Monday, and so on to 6 for Friday, with 0 for Saturday.

    $ pfm examples/weekday.pfm
    m = 7
    d = 4
    y = 1776
    5

It was a Thursday.

The formula is easier to follow in pieces. An ordinary year is 52 weeks and 1 day, so each year moves the day of the week forward by one. That is the y. A leap year moves it one more. ⌊y/4⌋ counts every fourth year, ⌊y/100⌋ takes away the centuries, which are not leap years, and ⌊y/400⌋ puts back every fourth century, which is. ⌊13(m + 1)/5⌋ accounts for the uneven lengths of the months. The mod 7 throws away whole weeks.

February is the trouble, since its length changes. Zeller avoided it by starting the year in March. January and February become months 13 and 14 of the year before, and that is all that `weekday` does before it calls `z`.

This is a common way to write a program: one function for the simple case, and another that turns every other case into it.

**Exercise 6-2.** On what day of the week were you born?

**Exercise 6-3.** How many times is the 13th a Friday in a given year? Write a program that asks for the year. Use a sum.

### 6.5 Example: Counting the Primes

How many primes are there up to n? There is no simple formula. But Gauss noticed, at about fifteen, that the count is not far from n/ln n. The program `examples/primes.pfm` prints both, so that we can compare them:

    let c(n) = Σₖ₌₁ⁿ (1 if k ∈ ℙ, 0 otherwise)  # how many primes there are up to n
    let n ∈ ℕ
    c(n)
    n/ln n if n > 1, 0 otherwise

ℙ is the set of primes. pfm knows it already, so we use it here in place of the `prime` that we wrote in Chapter 1.

The first line does the work. For each k from 1 to n, it adds 1 if k is prime and 0 if it is not, and the sum is the count. This is the usual way to count things with a Σ. The size of a set, |{k ∈ {1, …, n} : k ∈ ℙ}|, is the same number, and is easier to read. But pfm has to keep a set, and a sum it can add up and forget. So a set can have at most 100000 members, and the sum goes further.

    $ pfm examples/primes.pfm
    n = 1000
    168
    ≈ 144.7648273

The last line of the program has two cases because ln 1 is 0, and pfm will not divide by zero.

There is a limit on the size of n. pfm gives up on a line that takes more than a million steps, so n must be less than 1000000.

**Exercise 6-4.** For n = 100000, by what percent does n/ln n miss the count?

**Exercise 6-5.** Twin primes are primes that are 2 apart, such as 11 and 13. Count the pairs below 1000.

### 6.6 Ways to Run pfm

These are typed in the terminal:

    pfm                 start the prompt
    pfm file.pfm        run a program
    pfm -i file.pfm     run a program, then start the prompt
    pfm '2 + 2'         answer one line

`-i` is the one to use while you are writing a program. The program's functions are still there when the prompt appears, so you can try them one at a time.

### 6.7 When Something Is Wrong

When pfm cannot read a line, it says why, and if it can, what to type instead:

    pfm> 2 <= 3
    <= is not a symbol; use ≤ or :lessequal:
    pfm> f(y) = 78y
    to define f, start with let: let f(y) = 78y

Nothing is lost. Press the up arrow, fix the line, and press Enter. In a program, pfm stops at the line with the mistake, and prints the line and its number. For a definition on several lines, that is the number of the first.

## Chapter 7: Functions That pfm Provides

### 7.1 Whole Numbers and Sizes

The bars of |x| give the absolute value. ⌊x⌋ rounds down to a whole number. ⌈x⌉, typed `:leftceiling` and `:rightceiling`, rounds up. (`round` is in Section 2.2.)

    pfm> |3 - 10|
    7
    pfm> ⌊17/5⌋
    3
    pfm> ⌈17/5⌉
    4

`max` and `min` pick the largest and the smallest of their values. `gcd` is the greatest common divisor, and `lcm` is the least common multiple. Some books call the first one the highest common factor, or the greatest common factor, so you can also write `hcf` or `gcf`. (`factor` is in Sections 4.6 and 5.2.) For example:

    pfm> max(3, √10)
    √10 ≈ 3.16227766
    pfm> gcd(12, 18)
    6
    pfm> lcm(4, 6)
    12

5! is 5 × 4 × 3 × 2 × 1. C(5, 2) is the number of ways to choose 2 things from 5:

    pfm> 5!
    120
    pfm> C(5, 2)
    10

`gcd` is more than 2000 years old. Euclid's method is this: the greatest common divisor of a and b is the same as that of b and the remainder when a is divided by b, and those numbers are smaller. That is a definition with two cases:

    pfm> let g(a, b) =
    ...>     a if b = 0,
    ...>     g(b, a mod b) otherwise
    pfm> g(12, 18)
    6

When pfm provides a function, use it. But it is worth knowing how you would write it.

### 7.2 Angles

`sin`, `cos`, `tan`, `sec`, `csc`, and `cot` are built in. For `csc` you can also write `cosec`. An angle is in radians unless you write °, which is `:degree`.

    pfm> sin 30°
    1/2 = 0.5
    pfm> cos(π/3)
    1/2 = 0.5
    pfm> sin 30
    ≈ -0.9880316241

The last is a common mistake. It is the sine of 30 radians, which is a correct answer to a question that you probably did not mean to ask. The answer is exact for every multiple of 15°:

    pfm> cos 15°
    (√2 + √6)/4 ≈ 0.9659258263

Powers and inverses go where a book puts them. ⁻¹ is `:inverse`.

    pfm> let x = 30°
    pfm> sin²x + cos²x
    1
    pfm> sin⁻¹(1/2)
    π/6 ≈ 0.5235987756

Note that sin⁻¹ is the inverse of the sine, not 1/sin. Many books write arcsin instead, and so can you. `arccos` and `arctan` are the other two.

A function with a single simple value needs no parentheses, so `sin x` is fine. Otherwise use them.

### 7.3 Logarithms

`log` is base 10. For another base, write it below the line. `ln` is base e:

    pfm> log 1000
    3
    pfm> log₂ 8
    3
    pfm> ln(e²)
    2

**Exercise 7-1.** Money at 5% a year doubles in ln 2/ln 1.05 years. Check that with a function that searches for the year.

## Chapter 8: The Keyboard

### 8.1 The Menu

If a symbol is on your keyboard, type it. If it is not, type a colon and the start of its name. A menu opens, and narrows as you type.

- The up and down arrows choose a symbol. So does the mouse.
- Enter or Tab takes it.
- Escape or a space closes the menu.

You do not have to know pfm's name for a symbol, because most have several. `:times`, `:multiply`, and `:multiplication` all find ×. Appendix B lists them.

### 8.2 Raised and Lowered Text

`:power` raises what you type right after it. `:power10` gives ¹⁰, `:powern-1` gives ⁿ⁻¹, and `:power1/3` gives ¹ᐟ³. The menu shows the result as you type, and Enter takes it.

`:sub` lowers what you type in the same way. `:sub2` gives ₂, as in x₂, log₂, and 1011₂. `:subk=1` gives ₖ₌₁, which goes below a Σ.

In the menu these two end in `…`, to show that they need a value. If you choose one from the menu before you have typed its whole name, type the value next.

### 8.3 Whole Names

Where there is no menu, such as in most editors, type the whole name of a symbol with a colon at each end. pfm reads it as the symbol:

    pfm> 2:power10: :divide: 4
    256

This makes a formula long and hard to read, so use the menu where you can.

### 8.4 Other Keys

    up, down          earlier and later lines
    left, right       move along the line; with Option or Ctrl, by a word
    Ctrl-A, Ctrl-E    go to the start, or the end
    Ctrl-U, Ctrl-K    delete to the start, or to the end
    Ctrl-W            delete a word
    Ctrl-L            clear the screen; so does typing clear
    Ctrl-C            drop the line
    Ctrl-D            leave; so does typing exit

### 8.5 vim

If you use the vim editor, it can open the same menu in any file whose name ends in `.pfm`. Add this line to your `.vimrc`, with the path to pfm's folder:

    set runtimepath+=/path/to/pfm/vim

## Appendix A: Formulas

These functions come with pfm. Use them as you would your own:

    pfm> heron(3, 4, 5)
    6
    pfm> fahrenheit(37)
    493/5 = 98.6

If you define a function with the same name as one of these, yours is used.

### A.1 Finance

    interest(P, r, t) = P(1 + r)ᵗ - P
    simpleinterest(P, r, t) = Prt
    futurevalue(P, r, t) = P(1 + r)ᵗ
    presentvalue(F, r, t) = F/(1 + r)ᵗ
    growth(P, r, t) = Peʳᵗ
    payment(P, r, n) = Pr/(1 - (1 + r)⁻ⁿ) if r > 0, P/n if r = 0

P is the amount at the start, F is the amount at the end, r is the rate, and t is the time. `growth` is for interest that is compounded continuously. `payment` is what you pay each period to pay off a loan of P in n periods.

The rate must be for one period. For a loan of $200000, paid monthly for 30 years at 6% a year, the rate is 6%/12 and there are 360 payments:

    payment(200000, 6%/12, 360)

The exact answer is a very long fraction. The payment is after the `≈`, and it is about $1199.10.

### A.2 Geometry

    hypotenuse(a, b) = √(a² + b²)
    distance(x₁, y₁, x₂, y₂) = √((x₂ - x₁)² + (y₂ - y₁)²)
    circumference(r) = 2πr
    circlearea(r) = πr²
    triangleperimeter(a, b, c) = a + b + c
    trianglearea(b, h) = bh/2
    heron(a, b, c) = √((a + b + c)(b + c - a)(a + c - b)(a + b - c))/4
    rectangleperimeter(l, w) = 2l + 2w
    rectanglearea(l, w) = lw
    spherevolume(r) = 4πr³/3
    cylindervolume(r, h) = πr²h
    conevolume(r, h) = πr²h/3

`distance` is from the point (x₁, y₁) to the point (x₂, y₂). `heron` is the area of a triangle, given its three sides.

### A.3 Numbers

    triangular(n) = n(n + 1)/2
    P(n, r) = C(n, r) r!
    round(x, d) = ⌊10ᵈx + 1/2⌋/10ᵈ if x ≥ 0, ⌈10ᵈx - 1/2⌉/10ᵈ otherwise
    exp(x) = eˣ

`triangular` is the sum of the numbers from 1 to n. P(n, r) is the number of ways to arrange r things chosen from n. `round` rounds x to d decimal places. `exp` is for an exponent that is hard to write above an e.

### A.4 Physics

    fahrenheit(c) = 9c/5 + 32
    celsius(f) = 5(f - 32)/9
    falldistance(g, t) = gt²/2
    fallspeed(g, t) = gt
    kineticenergy(m, v) = mv²/2
    potentialenergy(m, g, h) = mgh
    voltage(I, R) = IR
    current(V, R) = V/R
    resistance(V, I) = V/I

pfm does not know about units, so you must use units that go together. The g in `falldistance` is the pull of gravity. It is 9.8 for meters and seconds, and 32 for feet and seconds. In 2 seconds a ball falls

    pfm> falldistance(9.8, 2)
    98/5 = 19.6
    pfm> falldistance(32, 2)
    64

which is 19.6 meters, or 64 feet.

**Exercise A-1.** How long does a ball take to fall 100 feet? Work it out by hand, then check it with `falldistance`.

## Appendix B: Symbols

Type a colon and any of these names. The menu needs only the start of one, such as `:su` for Σ.

    +   plus, add, addition, plussign, positive
    -   minus, dash, minussign, negative, subtract, subtraction, takeaway
    ×   multiply, multiplication, multiplicationsign, multipliedby, times, timessign
    ÷   divide, divided, dividedby, division, divisionsign, obelus, over
    =   equals, equal, equalsign, equalto, isequalto
    ≠   notequal, doesnotequal, isnotequalto, notequals, notequalto, unequal
    ≈   approximately, about, almostequal, approximatelyequal, nearly, roughly
    <   lessthan, fewerthan, less, smallerthan
    >   greaterthan, biggerthan, greater, largerthan, more, morethan
    ≤   lessequal, atmost, lessthanorequal, lessthanorequalto, nogreaterthan, nomorethan
    ≥   greaterequal, atleast, greaterthanorequal, greaterthanorequalto, nofewerthan, nolessthan
    ²   squared, secondpower, square, tothesecond
    ³   cubed, cube, thirdpower, tothethird
    ⁻¹  inverse, inverseof, reciprocal, tothenegativeone
    √   squareroot, radical, root, sqrt, surd
    ∛   cuberoot, thirdroot
    ∜   fourthroot
    Σ   sum, Sigma, summation
    Π   product, Pi, productof
    !   factorial
    %   percent, pct, percentage, percentsign
    |   absolute, abs, absolutevalue, magnitude, modulus, verticalbar
    ⌊   leftfloor, floor, openfloor, rounddown
    ⌋   rightfloor, closefloor
    ⌈   leftceiling, ceil, ceiling, openceiling, roundup
    ⌉   rightceiling, closeceiling
    °   degree, deg, degrees
    ∈   in, belongsto, element, elementof, isanelementof, isin, member, memberof
    ∉   notin, doesnotbelongto, isnotin, notamember, notamemberof, notelement, notelementof
    ℙ   primes, prime, primenumbers
    ℕ   naturals, countingnumbers, natural, naturalnumbers, positiveintegers
    ℤ   integers, integer
    ℚ   rationals, rational, rationalnumbers
    ℝ   reals, real, realnumbers
    {   leftbrace, leftcurlybracket, openbrace, opencurlybracket
    }   rightbrace, closebrace, closecurlybracket, rightcurlybracket
    …   ellipsis, andsoon, dots
    ∪   union
    ∩   intersection, intersect
    ⊆   subset, issubsetof, subsetof
    ⊈   notsubset, isnotsubsetof, notsubsetof
    ∅   emptyset, empty, nothing, nullset
    ∣   divides, divisorof, isdivisorof
    ∤   notdivides, doesnotdivide, notdivisorof
    ¬   not, itisnottruethat, negation
    ∧   and, conjunction
    ∨   or, disjunction
    ⇒   implies, ifthen, onlyif
    ⇔   ifandonlyif, equivalent, iff
    ∀   forall, all, every, foreach, forevery
    ∃   exists, some, thereexists, thereis
    ½   half, ahalf, onehalf
    ⅓   third, onethird
    ⅔   twothirds
    ¼   quarter, fourth, onefourth, onequarter
    ¾   threequarters, threefourths
    ⅕   fifth, onefifth
    ⅖   twofifths
    ⅗   threefifths
    ⅘   fourfifths
    ⅙   sixth, onesixth
    ⅚   fivesixths
    ⅐   seventh, oneseventh
    ⅛   eighth, oneeighth
    ⅜   threeeighths
    ⅝   fiveeighths
    ⅞   seveneighths
    ⅑   ninth, oneninth
    ⅒   tenth, onetenth
    (   leftparen, leftbracket, leftparenthesis, openbracket, openparen, openparenthesis
    )   rightparen, closebracket, closeparen, closeparenthesis, rightbracket, rightparenthesis
    ,   comma
    .   point, decimal, decimalpoint, dot, fullstop, period
    :   ratio, colon
    ◌̅   repeat, overline, recurring, repeating, vinculum
    α   alpha
    β   beta
    γ   gamma
    δ   delta
    ε   epsilon
    ζ   zeta
    η   eta
    θ   theta
    ι   iota
    κ   kappa
    λ   lambda
    μ   mu
    ν   nu
    ξ   xi
    π   pi
    ρ   rho
    σ   sigma
    τ   tau
    υ   upsilon
    φ   phi
    χ   chi
    ψ   psi
    ω   omega
    Γ   Gamma
    Δ   Delta
    Θ   Theta
    Λ   Lambda
    Ξ   Xi
    Φ   Phi
    Ψ   Psi
    Ω   Omega
    ⁿ   power, superscript, exponent, index, indices, then a value
    ₂   sub, subscript, base, then a value
