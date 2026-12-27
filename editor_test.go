package main

import (
	"bufio"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// typed gives an editor one key at a time, as a person does.
type typed struct{ keys []string }

func (t *typed) Read(p []byte) (int, error) {
	if len(t.keys) == 0 {
		return 0, fmt.Errorf("no more keys")
	}
	n := copy(p, t.keys[0])
	t.keys = t.keys[1:]
	return n, nil
}

// Keys as a terminal sends them.
const (
	up, down, right, left = "\x1b[A", "\x1b[B", "\x1b[C", "\x1b[D"
	home, end, del        = "\x1b[H", "\x1b[F", "\x1b[3~"
	enter, tab, escape    = "\r", "\t", "\x1b"
	back                  = "\x7f"
	report                = "\x1b[1;1R" // the cursor is on the first row
)

// TestKeys types keys and checks the lines they make.
func TestKeys(t *testing.T) {
	for _, c := range []struct{ keys, want []string }{
		{[]string{"1", "+", "2", enter}, []string{"1+2"}},
		{[]string{"1", "3", left, "2", enter}, []string{"123"}},
		{[]string{"2", home, "1", end, "3", enter}, []string{"123"}},
		{[]string{"2", "\x01", "1", "\x05", "3", enter}, []string{"123"}}, // Ctrl-A, Ctrl-E
		{[]string{left, right, "1", right, left, left, "2", enter}, []string{"21"}},
		{[]string{"1", "2", back, enter}, []string{"1"}},
		{[]string{back, "1", home, back, del, del, "2", enter}, []string{"2"}},
		{[]string{"ab + cd", "\x1bb", "x", enter}, []string{"ab + xcd"}}, // Option-Left
		{[]string{"ab + cd", "\x1b[1;5D", "\x1b[1;5D", "\x1b[1;5C", "x", enter}, []string{"abx + cd"}},
		{[]string{"ab + cd", "\x17", "x", enter}, []string{"ab + x"}},    // Ctrl-W
		{[]string{"ab + cd", left, "\x15", enter}, []string{"d"}},        // Ctrl-U
		{[]string{"ab + cd", home, right, "\x0b", enter}, []string{"a"}}, // Ctrl-K
		{[]string{"1", "\x1b[5~", "\x02", "2", enter}, []string{"12"}},   // Page Up and Ctrl-B do nothing
		{[]string{"1", "\x03", "2", enter}, []string{"2"}},               // Ctrl-C
		{[]string{"1", enter, "2", enter, up, up, enter}, []string{"1", "2", "1"}},
		{[]string{"1", enter, "2", enter, up, up, up, down, enter}, []string{"1", "2", "2"}},
		{[]string{"1", enter, "1", enter, "2", enter, up, up, up, enter}, []string{"1", "1", "2", "1"}},
		{[]string{"1", enter, up, down, "2", enter}, []string{"1", "2"}},
		{[]string{"1", "\x04", enter, "\x04", "2", enter}, []string{"1"}}, // Ctrl-D ends an empty line only
		{[]string{":ti", enter, enter}, []string{"×"}},
		{[]string{":ti", tab, "3", enter}, []string{"×3"}},
		{[]string{":ti", escape, enter}, []string{":ti"}},
		{[]string{":ti", back, back, back, enter}, []string{""}},
		{[]string{"n:powe", enter, "3", enter, enter}, []string{"n³"}},
		{[]string{":alpha", down, up, enter, enter}, []string{"α"}},
	} {
		if got := typeKeys(c.keys, &screen{}); !slices.Equal(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.keys, got, c.want)
		}
	}
}

// TestStacked types a definition on several lines, and brings it back as one.
func TestStacked(t *testing.T) {
	keys := []string{"let f(x) = # sign", enter, "1 if x > 0,", enter, "0 otherwise", enter, enter, up, enter}
	ed := &editor{in: bufio.NewReader(&typed{keys}), out: &screen{}, fd: -1}
	for _, p := range []string{"pfm> ", morePrompt, morePrompt, morePrompt} {
		ed.line(p)
	}
	if got, _ := ed.line("pfm> "); got != "let f(x) = 1 if x > 0, 0 otherwise" {
		t.Errorf("the up arrow brings back %q", got)
	}
}

// TestMouse points at, scrolls, and clicks the rows of the menu, which starts on the second row.
func TestMouse(t *testing.T) {
	const line = ":s"
	items := menuAt([]rune(line), len(line)).items
	for _, c := range []struct {
		keys []string
		want string
	}{
		{[]string{"\x1b[<0;2;2M"}, items[0].sym},                          // click the first row
		{[]string{"\x1b[<0;2;4M", "\x1b[<0;2;4m"}, items[2].sym},          // click the third, and let go
		{[]string{"\x1b[<35;2;3M", enter}, items[1].sym},                  // point at the second
		{[]string{"\x1b[<65;2;2M", "\x1b[<65;2;2M", enter}, items[2].sym}, // scroll down
		{[]string{"\x1b[<65;2;2M", "\x1b[<64;2;2M", enter}, items[0].sym}, // and back up
		{[]string{"\x1b[<0;2;20M"}, line},                                 // click outside, which closes it
		{[]string{"\x1b[<2;2;2M", escape}, line},                          // the right button does nothing
	} {
		keys := slices.Concat([]string{line, report}, c.keys, []string{enter})
		if got := typeKeys(keys, &screen{}); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%q: got %q, want %q", c.keys, got, c.want)
		}
	}
}

// typeKeys types keys at an editor and returns the lines it reads.
func typeKeys(keys []string, s *screen) []string {
	ed := &editor{in: bufio.NewReader(&typed{keys}), out: s, fd: -1} // no terminal, so 80 columns
	var got []string
	for {
		line, ok := ed.line("pfm> ")
		if !ok {
			return got
		}
		got = append(got, line)
	}
}

// TestDraw checks what is on the screen after some keys, and where the cursor is.
func TestDraw(t *testing.T) {
	long := strings.Repeat("1", 100)
	for _, c := range []struct {
		keys     []string
		want     []string
		row, col int
	}{
		{[]string{"1", "2"}, []string{"pfm> 12"}, 0, 7},
		{[]string{"1", "2", left}, []string{"pfm> 12"}, 0, 6},
		{[]string{"1", "2", back}, []string{"pfm> 1"}, 0, 6},
		{[]string{"1", enter, "2"}, []string{"pfm> 1", "pfm> 2"}, 1, 6},
		{[]string{"1", "\x03", "2"}, []string{"pfm> 1^C", "pfm> 2"}, 1, 6},
		{[]string{"1", enter, "2", "\x0c"}, []string{"pfm> 2"}, 0, 6}, // Ctrl-L
		{[]string{"0.3\u0305"}, []string{"pfm> 0.3\u0305"}, 0, 8},     // the bar takes no column
		{[]string{long}, []string{"pfm> " + long[:75], long[75:]}, 1, 25},
		{[]string{long, home, "2"}, []string{"pfm> 2" + long[:74], long[74:]}, 0, 6},
		{[]string{long[:75]}, []string{"pfm> " + long[:75], ""}, 1, 0},
		{[]string{long, "\x15"}, []string{"pfm>"}, 0, 5},
		{[]string{":prod", left, right}, []string{"pfm> :prod", " Π  product"}, 0, 10},
		{[]string{":prod", escape}, []string{"pfm> :prod"}, 0, 10},
		{[]string{long, ":prod"}, []string{"pfm> " + long[:75], long[75:] + ":prod", " Π  product"}, 1, 30},
		{[]string{long, ":prod", enter}, []string{"pfm> " + long[:75], long[75:] + "Π"}, 1, 26},
	} {
		s := &screen{}
		typeKeys(c.keys, s)
		if got := s.text(); !slices.Equal(got, c.want) || s.row != c.row || s.col != c.col {
			t.Errorf("%q: got %q, cursor %d,%d; want %q, cursor %d,%d", c.keys, got, s.row, s.col, c.want, c.row, c.col)
		}
	}
}

// A screen is a small terminal, 80 columns wide: it does what the editor's output says to.
type screen struct {
	rows     [][]string // each column holds a character and any bar over it
	row, col int
}

// escapes splits output into escape sequences and characters.
var escapes = regexp.MustCompile(`(?s)\x1b\[([?0-9;]*)([A-Za-z])|.`)

func (s *screen) Write(p []byte) (int, error) {
	for _, m := range escapes.FindAllStringSubmatch(string(p), -1) {
		if m[2] != "" {
			s.escape(m[1], m[2])
			continue
		}
		s.put(m[0])
	}
	return len(p), nil
}

func (s *screen) escape(params, end string) {
	n := 1
	if params != "" {
		_, _ = fmt.Sscan(params, &n)
	}
	switch end {
	case "A":
		s.row -= n
	case "C":
		s.col += n
	case "H":
		s.row, s.col = 0, 0
	case "J": // from the cursor on, or everything
		if params == "2" {
			s.rows = nil
		} else if s.row < len(s.rows) {
			s.rows = s.rows[:s.row+1]
			s.rows[s.row] = s.rows[s.row][:min(s.col, len(s.rows[s.row]))]
		}
	}
}

func (s *screen) put(c string) {
	switch {
	case c == "\r":
		s.col = 0
		return
	case c == "\n":
		s.row++
	case s.col == 80 && wide(c) > 0:
		s.row, s.col = s.row+1, 0
	}
	for len(s.rows) <= s.row {
		s.rows = append(s.rows, nil)
	}
	if c == "\n" {
		return
	}
	r := s.rows[s.row]
	if wide(c) == 0 {
		r[s.col-1] += c
		return
	}
	for len(r) <= s.col {
		r = append(r, " ")
	}
	r[s.col] = c
	s.rows[s.row] = r
	s.col++
}

// text returns the rows, without the blanks at their ends.
func (s *screen) text() []string {
	var ls []string
	for _, r := range s.rows {
		ls = append(ls, strings.TrimRight(strings.Join(r, ""), " "))
	}
	return ls
}
