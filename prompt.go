package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// A reader gives one line at a time, after showing a prompt such as pfm>.
type reader interface {
	read(prompt string) (string, bool)
}

// lines reads plain lines, as from a pipe. It shows the prompt only when w is not nil.
type lines struct {
	sc *bufio.Scanner
	w  io.Writer
}

func (l lines) read(prompt string) (string, bool) {
	if l.w != nil {
		fmt.Fprint(l.w, prompt)
	}
	if !l.sc.Scan() {
		return "", false
	}
	return l.sc.Text(), true
}

// shown returns in, or for plain lines, lines that show the pfm> prompt.
func shown(in reader, sc *bufio.Scanner) reader {
	if _, ok := in.(lines); ok {
		return lines{sc, os.Stdout}
	}
	return in
}

// promptWords work alone at the pfm> prompt, as ? does.
var promptWords = []string{"exit", "quit", "clear", "help"}

// prompt reads lines as they are typed and prints each result.
// An error is printed too, and the prompt goes on. Names and functions carry over from line to line.
// ? shows the help.
func prompt(e *env, in reader, w io.Writer) {
	e.ask = &asker{in: in, out: w}
	fmt.Fprintln(w, "Type ? for help.")
	for {
		line, ok := in.read("pfm> ")
		if !ok {
			break
		}
		line = strings.TrimFunc(line, isBlank)
		switch {
		case line == "?" || line == "help":
			fmt.Fprint(w, help)
		case line == "exit" || line == "quit":
			return
		case line == "clear":
			fmt.Fprint(w, "\x1b[H\x1b[2J")
		case line != "":
			s, err := statement(line, e)
			if err != nil {
				s = err.Error()
			}
			if s != "" {
				fmt.Fprintln(w, s)
			}
		}
	}
	fmt.Fprintln(w)
}

// help is what ? prints.
const help = `Program the way a math book writes it.

Example:
  pfm> 2 + 2
  4
  pfm> 3/4 of 20
  15
  pfm> let f(x) = 2x + 1
  pfm> f(5)
  11

If a symbol is not on your keyboard, type ':'.

https://danehobrecht.github.io/pfm
`
