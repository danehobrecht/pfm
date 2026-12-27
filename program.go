package main

import (
	"fmt"
	"io"
	"strings"
)

// A stated is one statement of a program, and the number of the line it starts on.
type stated struct {
	text string
	line int
}

// statements divides a program into statements, one per line, without the comments.
func statements(src string) []stated {
	var list []stated
	for i, line := range strings.Split(src, "\n") {
		text, last := uncommented(line), len(list)-1
		switch {
		case text == "":
		case last >= 0 && goesOn(list[last].text):
			list[last].text += " " + text
		default:
			list = append(list, stated{text, i + 1})
		}
	}
	return list
}

// goesOn reports whether a statement has more to come on the next line, so cases can be stacked as in a book.
// A let goes on after =, and any statement after a comma.
func goesOn(text string) bool {
	return strings.HasPrefix(text, "let") && strings.HasSuffix(text, "=") || strings.HasSuffix(text, ",")
}

// uncommented returns line without its comment, which starts with #, or the blanks around it.
func uncommented(line string) string {
	line, _, _ = strings.Cut(line, "#")
	return strings.TrimFunc(line, isBlank)
}

// run runs the program in r, and writes each result to w.
// It stops at the first error, which names the line and shows the statement.
func run(r io.Reader, w io.Writer) error {
	return runIn(newEnv(library), r, w)
}

// runIn is run, with names and functions kept in e.
func runIn(e *env, r io.Reader, w io.Writer) error {
	src, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	for _, st := range statements(string(src)) {
		s, err := statement(st.text, e)
		if err != nil {
			return fmt.Errorf("line %d: %v\n    %s", st.line, err, strings.ToValidUTF8(st.text, "�"))
		}
		if s == "" {
			continue
		}
		if _, err := fmt.Fprintln(w, s); err != nil {
			return err // as when the disk is full
		}
	}
	return nil
}
