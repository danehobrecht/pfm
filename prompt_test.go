package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestPrompt(t *testing.T) {
	var out strings.Builder
	prompt(newEnv(library), lines{bufio.NewScanner(strings.NewReader("let x = 2\nx + 1\n1 <= 2\n\nx\n?\nlet n ∈ ℕ\n1/2\n3\nn + x\n")), &out}, &out)
	want := "Type ? for help.\n" +
		"pfm> pfm> 3\npfm> <= is not a symbol; use ≤ or :lessequal:\npfm> pfm> 2\npfm> " + help() + "pfm> n = 1/2 is not in ℕ\nn = pfm> 5\npfm> \n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// TestPromptWords checks help, clear, and exit at the prompt. Lines after exit are not read.
func TestPromptWords(t *testing.T) {
	var out strings.Builder
	prompt(newEnv(library), lines{bufio.NewScanner(strings.NewReader("help\nclear\nexit\n1 + 1\n")), &out}, &out)
	want := "Type ? for help.\npfm> " + help() + "pfm> \x1b[H\x1b[2Jpfm> "
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// TestPromptGoesOn stacks a definition at the prompt, then leaves one unfinished with an empty line, and one at the end.
func TestPromptGoesOn(t *testing.T) {
	var out strings.Builder
	prompt(newEnv(library), lines{bufio.NewScanner(strings.NewReader("let f(x) =  # sign\n1 if x > 0,\n\t0 otherwise\nf(3)\nlet g(x) =\n\n2 + 2 =\nlet h(x) =")), &out}, &out)
	want := "Type ? for help.\npfm> " + morePrompt + morePrompt + "pfm> 1\n" +
		"pfm> " + morePrompt + "= needs something after it\npfm> = needs something after it\n" +
		"pfm> " + morePrompt + "= needs something after it\npfm> \n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
