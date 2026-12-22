package main

import (
	"fmt"
	"slices"
	"strings"
)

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

// An event is the mouse moving, scrolling, or clicking at a row and column.
type event struct {
	b, x, y int
	press   bool
}

// What follows Escape, for the keys that send more than one character:
// Option with a key, a number then ~, an arrow with Option or Ctrl, and a key alone.
var (
	altKeys   = map[rune]rune{'b': keyWordLeft, 'f': keyWordRight, 127: keyWordBack, 8: keyWordBack}
	tildeKeys = map[string]rune{"1": keyHome, "3": keyDelete, "4": keyEnd, "7": keyHome, "8": keyEnd}
	wordKeys  = map[rune]rune{'C': keyWordRight, 'D': keyWordLeft}
	plainKeys = map[rune]rune{'A': keyUp, 'B': keyDown, 'C': keyRight, 'D': keyLeft, 'H': keyHome, 'F': keyEnd}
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
	alt := r == 27 // Option held, sent as Escape before the key
	if alt {
		r, _, _ = ed.in.ReadRune()
	} else if k, ok := altKeys[r]; ok {
		return k, true
	}
	if r != '[' && r != 'O' {
		return keyEscape, true
	}
	params := ""
	for {
		c, _, err := ed.in.ReadRune()
		if err != nil {
			return 0, false
		}
		if '@' <= c && c <= '~' {
			return ed.decode(params, c, alt), true
		}
		params += string(c)
	}
}

// decode returns the key for an escape sequence: its numbers, its last character, and whether Option was held.
func (ed *editor) decode(params string, end rune, alt bool) rune {
	var n []int
	for _, f := range strings.Split(strings.TrimPrefix(params, "<"), ";") {
		v := 0
		fmt.Sscan(f, &v)
		n = append(n, v)
	}
	jump := alt || slices.ContainsFunc([]string{";3", ";5", ";9"}, func(s string) bool { return strings.HasSuffix(params, s) })
	k, ok := plainKeys[end]
	switch {
	case strings.HasPrefix(params, "<") && len(n) == 3:
		ed.ev = event{b: n[0], x: n[1], y: n[2], press: end == 'M'}
		return keyMouse
	case end == 'R' && len(n) == 2:
		ed.top = n[0] - ed.up + ed.rows + 1
		return keyReport
	case end == '~':
		k, ok = tildeKeys[params]
	case jump && wordKeys[end] != 0:
		return wordKeys[end]
	}
	if !ok {
		return keyNone
	}
	return k
}
