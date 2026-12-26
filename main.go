//go:build !js

// Pfm reads a file of math written the way a textbook writes it
// and prints the answers.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"strings"

	tty "golang.org/x/term"
)

var errUsage = errors.New("usage: pfm [-i] [file.pfm | math]")

func main() {
	err := start(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if err == errUsage {
		os.Exit(2)
	}
	if err != nil {
		os.Exit(1)
	}
}

// start does what the arguments ask: run a file, answer a line of math, or open the prompt.
func start(args []string) error {
	interactive := len(args) > 0 && (args[0] == "-i" || args[0] == "--interactive")
	if interactive {
		args = args[1:]
	}
	fitGraphs()
	e := newEnv(library)
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, math.MaxInt) // a line can be any length
	person := isTerminal(os.Stdin)
	in := input(sc, person)
	if interactive || len(args) == 0 {
		clearTerminal()
	}
	switch {
	case len(args) == 1 && (isFile(args[0]) || strings.HasSuffix(args[0], ".pfm")):
		// A given, like let n ∈ ℕ, is asked of the person, or read from a pipe.
		e.ask = &asker{in: in}
		if person {
			e.ask.out = os.Stderr
		}
		if err := runFile(e, args[0]); err != nil || !interactive {
			return err
		}
	case len(args) == 0 && !interactive && !person:
		return runIn(e, os.Stdin, os.Stdout)
	case len(args) > 0 && interactive:
		return errUsage
	case len(args) > 0:
		return runLine(e, strings.Join(args, " "))
	}
	prompt(e, shown(in, sc), os.Stdout)
	return nil
}

// input returns what reads each line: the editor for a person, or plain lines, as from a pipe.
func input(sc *bufio.Scanner, person bool) reader {
	if person {
		return newEditor(os.Stdin, os.Stderr) // so pfm file.pfm > answers.txt holds only answers
	}
	return lines{sc: sc}
}

// clearTerminal clears the screen before the prompt, if a person is there to see it.
func clearTerminal() {
	if isTerminal(os.Stdin) && isTerminal(os.Stdout) {
		fmt.Print(clearScreen)
	}
}

// fitGraphs makes graphs fit in the terminal.
func fitGraphs() {
	if w, _, err := tty.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
		graphWidth = min(w-1, widest)
	}
}

// runFile runs the program in a file.
func runFile(e *env, name string) error {
	f, err := os.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("there is no file named %s", name)
	}
	if err != nil {
		return fmt.Errorf("pfm: %w", err)
	}
	defer f.Close()
	return runIn(e, f, os.Stdout)
}

// runLine answers the one line of math in the arguments: pfm '2 * 3'.
func runLine(e *env, line string) error {
	line = strings.TrimFunc(line, isBlank)
	if line == "" {
		return errUsage
	}
	s, err := statement(line, e)
	if s != "" {
		fmt.Println(s)
	}
	return err
}

// isFile reports whether name is a file that exists.
func isFile(name string) bool {
	fi, err := os.Stat(name)
	return err == nil && !fi.IsDir()
}

// isTerminal reports whether f is a terminal a person types into,
// not a file or a pipe.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
