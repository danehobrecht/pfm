package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain runs pfm itself when a test has started this program as pfm.
func TestMain(m *testing.M) {
	if os.Getenv("PFM_TEST") != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// TestCommand checks what each command line prints, where, and how it exits.
func TestCommand(t *testing.T) {
	const usage = "usage: pfm [-i] [file.pfm | math]\n"
	dir := t.TempDir()
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("three.pfm", "let x = 3\nx + 1\n")
	write("bad.pfm", "1 + 1\n1/0\n")
	write("square.pfm", "let n ∈ ℕ\nn²\n")
	for _, c := range []struct {
		args, in, out, err string
		code               int
	}{
		{"", "1 + 1\n", "2\n", "", 0},
		{"", "1/0\n", "", "line 1: cannot divide by zero\n    1/0\n", 1},
		{"2 × 3", "", "6\n", "", 0},
		{"1/0", "", "", "cannot divide by zero\n", 1},
		{"three.pfm", "", "4\n", "", 0},
		{"bad.pfm", "", "2\n", "line 2: cannot divide by zero\n    1/0\n", 1},
		{"none.pfm", "", "", "pfm: there is no file named none.pfm\n", 1},
		{"square.pfm", "5\n", "25\n", "", 0},
		{"square.pfm", "-1\n", "", "line 1: -1 is not in ℕ\n    let n ∈ ℕ\n", 1},
		{"-i three.pfm", "x\n", "4\nType ? for help.\npfm> 3\npfm> \n", "", 0},
		{"-i 2", "", "", usage, 2},
	} {
		cmd := exec.Command(os.Args[0], strings.Fields(c.args)...)
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "PFM_TEST=1")
		var out, err strings.Builder
		cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(c.in), &out, &err
		_ = cmd.Run() // the exit code says how it went
		if code := cmd.ProcessState.ExitCode(); out.String() != c.out || err.String() != c.err || code != c.code {
			t.Errorf("pfm %s: got %q, error %q, exit %d; want %q, error %q, exit %d", c.args, out.String(), err.String(), code, c.out, c.err, c.code)
		}
	}
}
