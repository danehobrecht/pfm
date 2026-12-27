package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	tty "golang.org/x/term"
)

// An editor reads lines typed at a terminal. The arrows move and recall
// earlier lines, and : opens a menu of symbols, as in :sum then Enter for Σ.
// While the menu is open, the mouse can point at, scroll, and click its rows.
type editor struct {
	in      *bufio.Reader
	out     io.Writer
	fd      int
	history []string
	up      int   // rows from the start of the prompt to the cursor, as last drawn
	rows    int   // rows the prompt and line take, less one, as last drawn
	top     int   // the screen row of the menu's first row, counted from 1
	mouse   bool  // whether the terminal is sending the mouse to pfm
	ev      event // the last mouse event
}

func newEditor(f *os.File, w io.Writer) *editor {
	return &editor{in: bufio.NewReader(f), out: w, fd: int(f.Fd())}
}

// read shows prompt and reads a line, until Enter. Ctrl-D on an empty line ends.
func (ed *editor) read(prompt string) (string, bool) {
	old, err := tty.MakeRaw(ed.fd)
	if err != nil {
		return "", false
	}
	defer tty.Restore(ed.fd, old)
	return ed.line(prompt)
}

// line is read, once the terminal sends each key as it is typed.
func (ed *editor) line(prompt string) (string, bool) {
	defer ed.release()
	l := &entry{back: len(ed.history)}
	ed.up = 0
	for draw := true; ; {
		if draw {
			ed.draw(prompt, l)
		}
		k, ok := ed.key()
		if !ok || k == 4 && len(l.line) == 0 { // Ctrl-D on an empty line
			return "", false
		}
		draw = k != keyReport && k != keyNone
		switch {
		case !draw:
		case k == keyMouse:
			draw = l.point(ed.ev, ed.top)
		case l.menu != nil && l.choose(k):
		case k == '\r' || k == '\n':
			ed.leave(prompt, l, "")
			ed.remember(prompt, string(l.line))
			return string(l.line), true
		case k == 3: // Ctrl-C: start the line again
			ed.leave(prompt, l, "^C")
			l, ed.up = &entry{back: len(ed.history)}, 0
		case ed.recall(l, k) || ed.clear(k) || l.edit(k):
			l.menu = menuAt(l.line, l.pos)
		}
	}
}

// leave draws the line for the last time, without its menu, and goes to the next one.
func (ed *editor) leave(prompt string, l *entry, mark string) {
	ed.draw(prompt, &entry{line: l.line, pos: len(l.line)})
	fmt.Fprint(ed.out, mark+"\r\n")
}

// remember adds a line to the history, unless it is blank or the same as the last.
// A line that goes on with the last is joined to it, so the arrows bring back the whole statement.
func (ed *editor) remember(prompt, s string) {
	n := len(ed.history)
	switch {
	case strings.TrimFunc(s, isBlank) == "":
	case prompt == morePrompt:
		ed.history[n-1] = uncommented(ed.history[n-1]) + " " + s
	case n == 0 || ed.history[n-1] != s:
		ed.history = append(ed.history, s)
	}
}

// recall brings back an earlier or later line for the up and down arrows, if there is one.
func (ed *editor) recall(l *entry, k rune) bool {
	switch {
	case k == keyUp && l.back > 0:
		l.back--
	case k == keyDown && l.back < len(ed.history):
		l.back++
	default:
		return false
	}
	l.line = nil
	if l.back < len(ed.history) {
		l.line = []rune(ed.history[l.back])
	}
	l.pos = len(l.line)
	return true
}

// clear clears the screen for Ctrl-L.
func (ed *editor) clear(k rune) bool {
	if k != 12 {
		return false
	}
	fmt.Fprint(ed.out, clearScreen)
	ed.up = 0
	return true
}

// draw writes the prompt and line, the menu below them if one is open,
// and puts the cursor at pos. Long lines wrap at the terminal's width.
// While the menu is open, it asks for the mouse, and asks where the cursor is,
// to know where the menu's rows are.
func (ed *editor) draw(prompt string, l *entry) {
	width, _, err := tty.GetSize(ed.fd)
	if err != nil || width <= 0 {
		width = 80
	}
	if l.menu == nil {
		ed.release()
	} else if !ed.mouse {
		fmt.Fprint(ed.out, "\x1b[?1003h\x1b[?1006h")
		ed.mouse = true
	}
	var b strings.Builder
	if ed.up > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", ed.up)
	}
	b.WriteString("\r\x1b[J" + prompt + string(l.line))
	all := wide(prompt) + wide(string(l.line))
	if all > 0 && all%width == 0 {
		b.WriteString("\r\n") // past the last column, so the cursor is on the next row
	}
	ed.rows = all / width
	rows := ed.rows
	if l.menu != nil {
		rows += l.menu.draw(&b, width)
	}
	at := wide(prompt) + wide(string(l.line[:l.pos]))
	if n := rows - at/width; n > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", n)
	}
	b.WriteString("\r")
	if n := at % width; n > 0 {
		fmt.Fprintf(&b, "\x1b[%dC", n)
	}
	ed.up = at / width
	if l.menu != nil {
		b.WriteString("\x1b[6n") // where is the cursor? The answer comes as a key.
	}
	fmt.Fprint(ed.out, b.String())
}

// release gives the mouse back to the terminal.
func (ed *editor) release() {
	if ed.mouse {
		fmt.Fprint(ed.out, "\x1b[?1003l\x1b[?1006l")
		ed.mouse = false
	}
}

// wide returns how many columns s takes: marks like the repeat bar take none.
func wide(s string) int {
	n := 0
	for _, r := range s {
		if !unicode.In(r, unicode.Mn, unicode.Cf) {
			n++
		}
	}
	return n
}
