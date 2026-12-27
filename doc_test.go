package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite vim/symbols.txt and the guide's list of symbols")

// TestVim checks that the vim plugin's list of symbols is the prompt's.
// To write it again: go test -run TestVim -update
func TestVim(t *testing.T) {
	var b strings.Builder
	for _, name := range menuNames() {
		s, _ := symbol(name)
		fmt.Fprintf(&b, "sym %s %s\n", s, name)
	}
	for _, f := range fills {
		fmt.Fprintf(&b, "fill %s %s\n", f.value, strings.Join(f.names, " "))
	}
	for _, m := range []map[rune]rune{raise, lower} {
		kind := map[bool]string{true: "raise", false: "lower"}[m['⁰'] != 0]
		var rs []rune
		for r := range m {
			rs = append(rs, r)
		}
		slices.Sort(rs)
		for _, r := range rs {
			fmt.Fprintf(&b, "%s %c %c\n", kind, m[r], r)
		}
	}
	got, _ := os.ReadFile("vim/symbols.txt")
	if *update {
		if err := os.WriteFile("vim/symbols.txt", []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	} else if string(got) != b.String() {
		t.Error("vim/symbols.txt differs from the prompt's symbols; run: go test -run TestVim -update")
	}
}

// TestGuide runs every example in doc/guide.md. An indented block is a session
// at the pfm> prompt, a program, or a run of the last program with $ pfm.
// Letters and functions last to the end of a chapter.
func TestGuide(t *testing.T) {
	text, err := os.ReadFile("doc/guide.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := string(text)
	files, _ := os.ReadDir("examples")
	for _, f := range files {
		p, _ := os.ReadFile("examples/" + f.Name())
		if !strings.Contains(guide, "    "+strings.ReplaceAll(strings.TrimSpace(string(p)), "\n", "\n    ")+"\n") {
			t.Errorf("the guide does not show examples/%s as it is", f.Name())
		}
	}
	// Appendix A shows each library's formulas as they are written, without let.
	libs, _ := fs.Glob(libFiles, "lib/*.pfm")
	for _, f := range libs {
		p, _ := libFiles.ReadFile(f)
		if !strings.Contains(guide, strings.ReplaceAll("\n"+strings.TrimSpace(string(p)), "\nlet ", "\n    ")+"\n") {
			t.Errorf("the guide does not show the formulas in %s as they are", f)
		}
	}
	given := regexp.MustCompile(`^\p{L} = `)
	blankRow := regexp.MustCompile(`\n\n(     )`) // in a graph
	ran, src := 0, ""                             // src is the last program shown
	for _, chapter := range strings.Split(guide, "\n## ") {
		e := newEnv(library)
		chapter = blankRow.ReplaceAllString(chapter, "\n    \n$1")
		for _, part := range strings.Split(chapter, "\n\n") {
			if !strings.HasPrefix(part, "    ") {
				continue
			}
			block := strings.Split(strings.ReplaceAll(strings.TrimSpace(part), "\n    ", "\n"), "\n")
			if strings.HasPrefix(block[0], "let ") {
				src = strings.Join(block, "\n")
			}
			program := strings.HasPrefix(block[0], "$ pfm ")
			if !program && !strings.HasPrefix(block[0], "pfm> ") || strings.HasSuffix(block[0], ":sq") {
				continue
			}
			ran++
			// What is typed, and what the screen shows without it.
			typed, want := "", ""
			for _, l := range block {
				ask := ""
				if program || strings.HasPrefix(block[0], "pfm> let ") && strings.Contains(block[0], "∈") {
					ask = given.FindString(l)
				}
				for _, p := range []string{"pfm> ", morePrompt} {
					if strings.HasPrefix(l, p) {
						ask = p
					}
				}
				switch {
				case l == block[0] && program:
				case ask != "":
					typed += l[len(ask):] + "\n"
					want += ask
				default:
					want += l + "\n"
				}
			}
			var out strings.Builder
			in := lines{bufio.NewScanner(strings.NewReader(typed)), &out}
			if program {
				e := newEnv(library)
				e.ask = &asker{in: in, out: &out}
				if err := runIn(e, strings.NewReader(src), &out); err != nil {
					t.Error(err)
				}
			} else {
				prompt(e, in, &out)
				want = "Type ? for help.\n" + want + "pfm> \n"
			}
			if out.String() != want {
				t.Errorf("the guide shows\n%s\nbut pfm shows\n%s", want, out.String())
			}
		}
	}
	if ran < 30 {
		t.Errorf("only %d examples ran", ran)
	}

	// Appendix B lists every symbol with all its names.
	names := map[string][]string{}
	var order []string
	for _, n := range menuNames() {
		s, _ := symbol(n)
		if names[s] == nil {
			order = append(order, s)
		}
		names[s] = append(names[s], n)
	}
	list := ""
	for _, s := range order {
		list += "    " + visible(s) + strings.Repeat(" ", 4-wide(visible(s))) + strings.Join(names[s], ", ") + "\n"
	}
	for _, f := range fills {
		s, _ := f.write(f.value)
		list += "    " + s + strings.Repeat(" ", 4-wide(s)) + strings.Join(f.names, ", ") + ", then a value\n"
	}
	head, _, _ := strings.Cut(guide, "\n    +   plus")
	if want := head + "\n" + list; *update {
		if err := os.WriteFile("doc/guide.md", []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	} else if guide != want {
		t.Error("the guide's list of symbols is out of date; run: go test -run TestGuide -update")
	}
}
