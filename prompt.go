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

// clearScreen is what a terminal takes to clear itself.
const clearScreen = "\x1b[H\x1b[2J"

// promptWords work alone at the pfm> prompt, as ? does.
var promptWords = []string{"exit", "quit", "clear", "help"}

// morePrompt is shown in place of pfm> when a statement goes on. It indents the line.
const morePrompt = "...>     "

// finish reads the lines that finish a statement. An empty line ends it.
func finish(text string, in reader) string {
	for goesOn(text) {
		line, _ := in.read(morePrompt)
		line = uncommented(line)
		if line == "" {
			break
		}
		text += " " + line
	}
	return text
}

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
		line = finish(uncommented(line), in)
		switch {
		case line == "?" || line == "help":
			fmt.Fprint(w, help())
		case line == "exit" || line == "quit":
			return
		case line == "clear":
			fmt.Fprint(w, clearScreen)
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

// help returns what ? prints.
func help() string {
	return `Program the way a math book writes it.

Example:
  pfm> 2 + 2
  4
  pfm> 3/4 of 20
  15
  pfm> let f(x) = 2x + 1
  pfm> f(5)
  11

If a symbol is not on your keyboard, type ':', or copy from the table:

` + table() + `
https://danehobrecht.github.io/pfm
`
}

// table shows each symbol in listed with its name, in as many columns as fit.
func table() string {
	const column = 16 // the longest name, approximately, with its symbol and a space
	names := append(listed(), "sub2")
	across := max(1, (graphWidth+1)/column)
	text, line := "", ""
	for i, name := range names {
		sym, _ := symbol(name)
		cell := visible(sym) + " " + name
		line += cell + strings.Repeat(" ", column-wide(cell))
		if (i+1)%across == 0 || i == len(names)-1 {
			text += strings.TrimRight(line, " ") + "\n"
			line = ""
		}
	}
	return text
}
