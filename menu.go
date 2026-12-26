package main

import (
	"fmt"
	"slices"
	"strings"
)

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
	off       bool   // the value typed cannot be written, so Enter closes the menu
}

const menuRows = 8

// menuAt returns the menu for a colon before pos, as in :su, or nil.
// A space, a second colon, or any other character closes it, and so does a
// digit just after the colon, as in the ratio 3:4, since no name starts with one.
func menuAt(line []rune, pos int) *menu {
	i := nameStart(line, pos)
	if i == 0 || line[i-1] != ':' || i < pos && isDigit(line[i]) {
		return nil
	}
	colon := i - 1
	if k := nameStart(line, colon); k > 0 && k < colon && line[k-1] == ':' {
		return nil // a closing colon, as in :sum:, opens no menu
	}
	j := colon
	for j > 0 && isLetter(line[j-1]) {
		j--
	}
	items := matches(string(line[i:pos]), string(line[j:colon]) == "log")
	if len(items) == 0 {
		return nil
	}
	return &menu{at: colon, items: items}
}

// nameStart returns where the symbol name that ends at pos starts, or pos if there is none.
func nameStart(line []rune, pos int) int {
	for pos > 0 && isMenuName(line[pos-1]) {
		pos--
	}
	return pos
}

func isMenuName(r rune) bool {
	return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || strings.ContainsRune("=+-/", r)
}

// matches returns the rows for the name typed so far. A row that needs a value
// comes first once its name is typed: sub shows its default, ₖ₌₁, dim, and sub0
// shows ₖ₌₀, though a name like subtract, for subt, or subscript, for subs, goes
// before it. Then come names that start with what was typed, then rows that need
// a value and start with it, as sub… for su, then names that contain it.
// Each symbol shows once, by its first name to match.
// Just after log, sub makes a base: log₂.
func matches(typed string, log bool) []item {
	var now, open, off []item
	for _, f := range fills {
		n, o, x := f.rows(typed, log)
		now, open, off = append(now, n...), append(open, o...), append(off, x...)
	}
	seen := map[string]bool{}
	start := named(typed, seen, strings.HasPrefix)
	within := named(typed, seen, strings.Contains)
	if len(now) > 0 && !now[0].dim {
		return slices.Concat(start, open, now, within, off)
	}
	return slices.Concat(now, start, open, within, off)
}

// rows returns the rows of a fill for the name typed so far: now when its whole
// name is typed, open when only the start is, and off when the value after the name cannot be written.
func (f fill) rows(typed string, log bool) (now, open, off []item) {
	sub := f.names[0] == "sub"
	if sub && log {
		f.value, f.write = "2", base
	}
	ex, _ := f.write(f.value)
	name, v, ok := f.cut(typed)
	if ok && v == "" {
		return []item{{sym: ex, name: name + "…", dim: true}}, nil, nil
	}
	i := slices.IndexFunc(f.names, func(n string) bool { return strings.HasPrefix(n, typed) })
	if i >= 0 {
		open = []item{{sym: ex, name: f.names[i] + "…", open: f.names[i]}}
	}
	if !ok {
		return nil, open, nil
	}
	if sub && !log && !strings.Contains(v, "=") {
		v = "k=" + v // the letter is k unless another is given, as in i=0
	}
	if s, ok := f.write(v); ok {
		now = []item{{sym: s, name: name + "…"}}
	} else if i < 0 {
		off = []item{{sym: ex, name: name + "…", dim: true, off: true}}
	}
	return now, open, off
}

// named returns a row for each symbol with a name that matches what was typed, but for those seen.
func named(typed string, seen map[string]bool, match func(name, typed string) bool) []item {
	var items []item
	for _, name := range menuNames() {
		s, _ := symbol(name)
		if match(name, typed) && !seen[s] {
			items = append(items, item{sym: s, name: name})
			seen[s] = true
		}
	}
	return items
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

// draw writes the rows that show, each on a new line, and returns how many.
// The chosen row is in reverse, and one that shows only an example is dim.
func (m *menu) draw(b *strings.Builder, width int) int {
	first := m.first()
	items := m.items[first:min(len(m.items), first+menuRows)]
	for i, it := range items {
		row := []rune(menuRow(visible(it.sym), it.name))
		row = row[:min(len(row), width-1)]
		style := ""
		switch {
		case first+i == m.pick && it.dim:
			style = "7;2"
		case first+i == m.pick:
			style = "7"
		case it.dim:
			style = "2"
		}
		b.WriteString("\r\n")
		if style == "" {
			b.WriteString(string(row))
		} else {
			fmt.Fprintf(b, "\x1b[%sm%s\x1b[0m", style, string(row))
		}
	}
	return len(items)
}

// menuRow is how both the prompt and the vim plugin show an item.
func menuRow(sym, name string) string {
	return fmt.Sprintf(" %s  %s ", sym, name)
}

// take uses the chosen row of m. It puts in the symbol and closes the menu,
// or for a row that needs a value, writes its name so the menu asks for the value.
// A row whose value cannot be written closes the menu and leaves the line,
// so the next Enter runs it and pfm says what is wrong.
func take(m *menu, line []rune, pos int) ([]rune, int, *menu) {
	it := m.items[m.pick]
	switch {
	case it.off:
		return line, pos, nil
	case it.open != "":
		s := []rune(it.open)
		line = slices.Concat(line[:m.at+1], s, line[pos:])
		pos = m.at + 1 + len(s)
		return line, pos, menuAt(line, pos)
	}
	s := []rune(it.sym)
	return slices.Concat(line[:m.at], s, line[pos:]), m.at + len(s), nil
}
