package main

import (
	"slices"
	"unicode"
)

// An entry is a line as it is being typed.
type entry struct {
	line []rune
	pos  int   // the cursor, in line
	back int   // the place in the history, for the up and down arrows
	menu *menu // the menu of symbols, or nil when it is closed
}

// point uses a mouse event on the menu, whose first row is at row top of the screen.
// It reports whether anything changed.
func (l *entry) point(e event, top int) bool {
	if l.menu == nil {
		return false
	}
	i, on := l.menu.under(e.y - top)
	switch {
	case e.b == 64:
		l.menu.move(-1)
	case e.b == 65:
		l.menu.move(1)
	case e.b&32 != 0 && on: // moving over a row
		l.menu.pick = i
	case e.b == 0 && e.press && on:
		l.menu.pick = i
		l.take()
	case e.b == 0 && e.press:
		l.menu = nil // a click outside closes the menu
	default:
		return false
	}
	return true
}

// choose uses a key that works the open menu, and reports whether k is one.
func (l *entry) choose(k rune) bool {
	switch k {
	case keyUp:
		l.menu.move(-1)
	case keyDown:
		l.menu.move(1)
	case '\r', '\t':
		l.take()
	case keyEscape:
		l.menu = nil
	default:
		return false
	}
	return true
}

// take takes the chosen row of the menu.
func (l *entry) take() { l.line, l.pos, l.menu = take(l.menu, l.line, l.pos) }

// edit uses a key that moves the cursor or changes the line, and reports whether k is one.
func (l *entry) edit(k rune) bool {
	n := len(l.line)
	switch k {
	case keyLeft:
		l.pos = max(l.pos-1, 0)
	case keyRight:
		l.pos = min(l.pos+1, n)
	case keyHome, 1: // Home or Ctrl-A
		l.pos = 0
	case keyEnd, 5: // End or Ctrl-E
		l.pos = n
	case keyWordLeft:
		l.pos = wordLeft(l.line, l.pos)
	case keyWordRight:
		l.pos = wordRight(l.line, l.pos)
	case keyDelete, 4: // Delete or Ctrl-D
		l.cut(l.pos, min(l.pos+1, n))
	case 127, 8: // Backspace
		l.cut(max(l.pos-1, 0), l.pos)
	case keyWordBack, 23: // Option+Backspace or Ctrl-W
		l.cut(wordLeft(l.line, l.pos), l.pos)
	case 21: // Ctrl-U: delete to the start
		l.cut(0, l.pos)
	case 11: // Ctrl-K: delete to the end
		l.cut(l.pos, n)
	default:
		if k < ' ' {
			return false
		}
		l.line = slices.Insert(l.line, l.pos, k)
		l.pos++
	}
	return true
}

// cut deletes from i up to j, and leaves the cursor at i.
func (l *entry) cut(i, j int) { l.line, l.pos = slices.Delete(l.line, i, j), i }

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
