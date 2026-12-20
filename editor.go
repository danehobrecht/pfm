package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/term"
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

// An event is the mouse moving, scrolling, or clicking at a row and column.
type event struct {
	b, x, y int
	press   bool
}

func newEditor(f *os.File, w io.Writer) *editor {
	return &editor{in: bufio.NewReader(f), out: w, fd: int(f.Fd())}
}

// The keys an editor knows, besides the ones that type.
const (
	keyUp = -1 - iota
	keyDown
	keyLeft
	keyRight
	keyHome
	keyEnd
	keyDelete
	keyEscape
	keyWordLeft
	keyWordRight
	keyWordBack // delete the word before the cursor
	keyMouse    // a mouse event, in ed.ev
	keyReport   // the terminal saying where the cursor is, in ed.top
	keyNone     // a sequence pfm does not use
)

// key reads one key, turning the escape sequences of the arrows and the mouse into keys.
func (ed *editor) key() (rune, bool) {
	r, _, err := ed.in.ReadRune()
	if err != nil {
		return 0, false
	}
	if r != 27 {
		return r, true
	}
	if ed.in.Buffered() == 0 {
		return keyEscape, true // Escape alone, not the start of an arrow
	}
	r, _, _ = ed.in.ReadRune()
	alt := false // Option held, sent as Escape before the key
	switch r {
	case 'b':
		return keyWordLeft, true
	case 'f':
		return keyWordRight, true
	case 127, 8:
		return keyWordBack, true
	case 27:
		alt = true
		r, _, _ = ed.in.ReadRune()
	}
	if r != '[' && r != 'O' {
		return keyEscape, true
	}
	var seq []rune
	for {
		c, _, err := ed.in.ReadRune()
		if err != nil {
			return 0, false
		}
		seq = append(seq, c)
		if '@' <= c && c <= '~' {
			break
		}
	}
	end, params := seq[len(seq)-1], string(seq[:len(seq)-1])
	var n []int
	for _, f := range strings.Split(strings.TrimPrefix(params, "<"), ";") {
		v := 0
		fmt.Sscan(f, &v)
		n = append(n, v)
	}
	switch {
	case strings.HasPrefix(params, "<") && len(n) == 3:
		ed.ev = event{b: n[0], x: n[1], y: n[2], press: end == 'M'}
		return keyMouse, true
	case end == 'R' && len(n) == 2:
		ed.top = n[0] - ed.up + ed.rows + 1
		return keyReport, true
	case end == '~':
		if k, ok := map[string]rune{"1": keyHome, "3": keyDelete, "4": keyEnd, "7": keyHome, "8": keyEnd}[params]; ok {
			return k, true
		}
		return keyNone, true
	}
	if alt || strings.HasSuffix(params, ";3") || strings.HasSuffix(params, ";5") || strings.HasSuffix(params, ";9") {
		// An arrow with Option or Ctrl moves a word.
		if k, ok := map[rune]rune{'C': keyWordRight, 'D': keyWordLeft}[end]; ok {
			return k, true
		}
	}
	if k, ok := map[rune]rune{'A': keyUp, 'B': keyDown, 'C': keyRight, 'D': keyLeft, 'H': keyHome, 'F': keyEnd}[end]; ok {
		return k, true
	}
	return keyNone, true
}

// read shows prompt and reads a line, until Enter. Ctrl-D on an empty line ends.
func (ed *editor) read(prompt string) (string, bool) {
	old, err := term.MakeRaw(ed.fd)
	if err != nil {
		return "", false
	}
	defer term.Restore(ed.fd, old)
	defer ed.release()
	var (
		line []rune
		pos  int // the cursor, in line
		back = len(ed.history)
		menu *menu
		draw = true
	)
	ed.up = 0
	for {
		if draw {
			ed.draw(prompt, line, pos, menu)
		}
		draw = true
		k, ok := ed.key()
		if !ok {
			return "", false
		}
		switch k {
		case keyReport, keyNone:
			draw = false
			continue
		case keyMouse:
			if menu == nil {
				draw = false
				continue
			}
			i, on := menu.under(ed.ev.y - ed.top)
			switch e := ed.ev; {
			case e.b == 64:
				menu.move(-1)
			case e.b == 65:
				menu.move(1)
			case e.b&32 != 0 && on: // moving over a row
				menu.pick = i
			case e.b == 0 && e.press && on:
				menu.pick = i
				line, pos, menu = take(menu, line, pos)
			case e.b == 0 && e.press:
				menu = nil // a click outside closes the menu
			default:
				draw = false
			}
			continue
		}
		if menu != nil {
			switch k {
			case keyUp:
				menu.move(-1)
				continue
			case keyDown:
				menu.move(1)
				continue
			case '\r', '\t':
				line, pos, menu = take(menu, line, pos)
				continue
			case keyEscape:
				menu = nil
				continue
			}
		}
		switch k {
		case '\r', '\n':
			ed.draw(prompt, line, len(line), nil)
			fmt.Fprint(ed.out, "\r\n")
			s := string(line)
			if strings.TrimFunc(s, isBlank) != "" && (len(ed.history) == 0 || ed.history[len(ed.history)-1] != s) {
				ed.history = append(ed.history, s)
			}
			return s, true
		case 3: // Ctrl-C: start the line again
			ed.draw(prompt, line, len(line), nil)
			fmt.Fprint(ed.out, "^C\r\n")
			line, pos, menu, ed.up = nil, 0, nil, 0
		case 4: // Ctrl-D
			if len(line) == 0 {
				return "", false
			}
			if pos < len(line) {
				line = slices.Delete(line, pos, pos+1)
			}
		case 127, 8: // Backspace
			if pos > 0 {
				line = slices.Delete(line, pos-1, pos)
				pos--
			}
		case keyDelete:
			if pos < len(line) {
				line = slices.Delete(line, pos, pos+1)
			}
		case keyLeft:
			pos = max(pos-1, 0)
		case keyRight:
			pos = min(pos+1, len(line))
		case keyHome, 1: // Home or Ctrl-A
			pos = 0
		case keyEnd, 5: // End or Ctrl-E
			pos = len(line)
		case keyWordLeft:
			pos = wordLeft(line, pos)
		case keyWordRight:
			pos = wordRight(line, pos)
		case keyWordBack, 23: // Option+Backspace or Ctrl-W
			i := wordLeft(line, pos)
			line, pos = slices.Delete(line, i, pos), i
		case 21: // Ctrl-U: delete to the start
			line, pos = slices.Delete(line, 0, pos), 0
		case 11: // Ctrl-K: delete to the end
			line = line[:pos]
		case 12: // Ctrl-L: clear the screen
			fmt.Fprint(ed.out, "\x1b[H\x1b[2J")
			ed.up = 0
		case keyUp, keyDown:
			if k == keyUp && back > 0 {
				back--
			} else if k == keyDown && back < len(ed.history) {
				back++
			} else {
				continue
			}
			line = nil
			if back < len(ed.history) {
				line = []rune(ed.history[back])
			}
			pos = len(line)
		default:
			if k < ' ' || k == keyEscape {
				continue
			}
			line = slices.Insert(line, pos, k)
			pos++
		}
		menu = menuAt(line, pos)
	}
}

// wordLeft returns the start of the word before pos, skipping anything between.
func wordLeft(line []rune, pos int) int {
	for pos > 0 && !inWord(line[pos-1]) {
		pos--
	}
	for pos > 0 && inWord(line[pos-1]) {
		pos--
	}
	return pos
}

// wordRight returns the end of the word after pos.
func wordRight(line []rune, pos int) int {
	for pos < len(line) && !inWord(line[pos]) {
		pos++
	}
	for pos < len(line) && inWord(line[pos]) {
		pos++
	}
	return pos
}

func inWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// take uses the chosen row of m. It puts in the symbol and closes the menu,
// or for a row that needs a value, writes its name so the menu asks for the value.
// A row whose value cannot be written does nothing.
func take(m *menu, line []rune, pos int) ([]rune, int, *menu) {
	it := m.items[m.pick]
	switch {
	case it.off:
		return line, pos, m
	case it.open != "":
		s := []rune(it.open)
		line = slices.Concat(line[:m.at+1], s, line[pos:])
		pos = m.at + 1 + len(s)
		return line, pos, menuAt(line, pos)
	}
	s := []rune(it.sym)
	return slices.Concat(line[:m.at], s, line[pos:]), m.at + len(s), nil
}

// release gives the mouse back to the terminal.
func (ed *editor) release() {
	if ed.mouse {
		fmt.Fprint(ed.out, "\x1b[?1003l\x1b[?1006l")
		ed.mouse = false
	}
}

// draw writes the prompt and line, the menu below them if one is open,
// and puts the cursor at pos. Long lines wrap at the terminal's width.
// While the menu is open, it asks for the mouse, and asks where the cursor is,
// to know where the menu's rows are.
func (ed *editor) draw(prompt string, line []rune, pos int, m *menu) {
	width, _, err := term.GetSize(ed.fd)
	if err != nil || width <= 0 {
		width = 80
	}
	if m == nil {
		ed.release()
	} else if !ed.mouse {
		fmt.Fprint(ed.out, "\x1b[?1003h\x1b[?1006h")
		ed.mouse = true
	}
	var b strings.Builder
	if ed.up > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", ed.up)
	}
	b.WriteString("\r\x1b[J")
	b.WriteString(prompt)
	b.WriteString(string(line))
	all := wide(prompt) + wide(string(line))
	if all > 0 && all%width == 0 {
		b.WriteString("\r\n") // past the last column, so the cursor is on the next row
	}
	ed.rows = all / width
	rows := ed.rows
	if m != nil {
		first := m.first()
		for i, it := range m.items[first:min(len(m.items), first+menuRows)] {
			row := []rune(menuRow(visible(it.sym), it.name))
			if len(row) >= width {
				row = row[:width-1]
			}
			b.WriteString("\r\n")
			switch {
			case first+i == m.pick && it.dim:
				fmt.Fprintf(&b, "\x1b[7;2m%s\x1b[0m", string(row))
			case first+i == m.pick:
				fmt.Fprintf(&b, "\x1b[7m%s\x1b[0m", string(row))
			case it.dim:
				fmt.Fprintf(&b, "\x1b[2m%s\x1b[0m", string(row))
			default:
				b.WriteString(string(row))
			}
			rows++
		}
	}
	at := wide(prompt) + wide(string(line[:pos]))
	if n := rows - at/width; n > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", n)
	}
	b.WriteString("\r")
	if n := at % width; n > 0 {
		fmt.Fprintf(&b, "\x1b[%dC", n)
	}
	ed.up = at / width
	if m != nil {
		b.WriteString("\x1b[6n") // where is the cursor? The answer comes as a key.
	}
	fmt.Fprint(ed.out, b.String())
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

// A menu lists the symbols whose names start with, then contain, what follows a colon.
type menu struct {
	at    int    // where the colon is in the line
	items []item // the rows
	pick  int    // the row Enter takes
}

// An item is one row of the menu: a symbol and its name.
type item struct {
	sym, name string
	open      string // for a row that needs a value, as sub…: the name to write, sub
	dim       bool   // shows an example, not yet what was typed
	off       bool   // the value typed cannot be written, so Enter does nothing
}

const menuRows = 8

// fills are the rows that need a value, each with the value it takes by default.
var fills = []struct{ name, value string }{{"power", "n"}, {"sub", "k=1"}, {"base", "2"}}

// menuAt returns the menu for a colon before pos, as in :su, or nil.
// A space, a second colon, or any other character closes it, and so does a
// digit just after the colon, as in the ratio 3:4, since no name starts with one.
func menuAt(line []rune, pos int) *menu {
	i := pos
	for i > 0 && isMenuName(line[i-1]) {
		i--
	}
	if i == 0 || line[i-1] != ':' || i < pos && isDigit(line[i]) {
		return nil
	}
	if j := i - 1; j > 0 && isMenuName(line[j-1]) {
		// A closing colon, as in :sum:, opens no menu.
		k := j
		for k > 0 && isMenuName(line[k-1]) {
			k--
		}
		if k > 0 && line[k-1] == ':' {
			return nil
		}
	}
	items := matches(string(line[i:pos]))
	if len(items) == 0 {
		return nil
	}
	return &menu{at: i - 1, items: items}
}

func isMenuName(r rune) bool {
	return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || strings.ContainsRune("=+-", r)
}

// matches returns the rows for the name typed so far. A row that needs a value
// comes first once its name is typed: sub shows its default, ₖ₌₁, dim, and sub0
// shows ₖ₌₀, though a name like subtract, for subt, goes before it. Then come
// names that start with what was typed, then rows that need a value and start
// with it, as sub… for su, then names that contain it.
// Each symbol shows once, by its first name to match.
func matches(typed string) []item {
	var now, start, open, within, off []item
	seen := map[string]bool{}
	for _, f := range fills {
		ex, _ := symbol(f.name + f.value)
		name := f.name + "…"
		v, ok := strings.CutPrefix(typed, f.name)
		switch {
		case ok && v == "":
			now = append(now, item{sym: ex, name: name, dim: true})
		case ok:
			if f.name == "sub" && !strings.Contains(v, "=") {
				v = "k=" + v // the letter is k unless another is given, as in i=0
			}
			if s, ok := symbol(f.name + v); ok {
				now = append(now, item{sym: s, name: name})
			} else {
				off = append(off, item{sym: ex, name: name, dim: true, off: true})
			}
		case strings.HasPrefix(f.name, typed):
			open = append(open, item{sym: ex, name: name, open: f.name})
		}
	}
	for _, name := range menuNames() {
		s, _ := symbol(name)
		if strings.HasPrefix(name, typed) && !seen[s] {
			start = append(start, item{sym: s, name: name})
			seen[s] = true
		}
	}
	for _, name := range menuNames() {
		s, _ := symbol(name)
		if strings.Contains(name, typed) && !seen[s] {
			within = append(within, item{sym: s, name: name})
			seen[s] = true
		}
	}
	if len(now) > 0 && !now[0].dim && len(start) > 0 {
		return slices.Concat(start, now, open, within, off)
	}
	return slices.Concat(now, start, open, within, off)
}

// menuNames lists every name in the menu, in order: the palette first.
func menuNames() []string {
	names := slices.Clone(palette)
	var rest []string
	for name := range shortcodes {
		if !slices.Contains(names, name) {
			rest = append(rest, name)
		}
	}
	slices.Sort(rest)
	return slices.Concat(names, rest)
}

func (m *menu) move(d int) {
	m.pick = (m.pick + d + len(m.items)) % len(m.items)
}

func (m *menu) chosen() string { return m.items[m.pick].sym }

// first returns the first row shown, scrolled so the chosen one shows.
func (m *menu) first() int { return max(0, m.pick-menuRows+1) }

// under returns the item at row r of the menu as shown, counted from 0.
func (m *menu) under(r int) (int, bool) {
	i := m.first() + r
	return i, r >= 0 && r < menuRows && i < len(m.items)
}

// menuRow is how both the prompt and the vim plugin show an item.
func menuRow(sym, name string) string {
	return fmt.Sprintf(" %s  %s ", sym, name)
}
