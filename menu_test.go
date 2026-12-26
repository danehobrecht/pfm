package main

import (
	"slices"
	"testing"
)

// TestMenu checks what the prompt's menu offers as a name is typed.
func TestMenu(t *testing.T) {
	for _, c := range []struct{ line, first string }{
		{"2 :ti", "×"},
		{"8 :div", "÷"},
		{"2 :mul", "×"},
		{"2 :times", "×"},
		{":division", "÷"},
		{"8 :plus", "+"},
		{":half", "½"},
		{":su", "Σ"},
		{":sum", "Σ"},
		{":powern-1", "ⁿ⁻¹"},
		{":superscript1/3", "¹ᐟ³"},
		{":pi/", ""},
		{":subk=1", "ₖ₌₁"},
		{":base16", "₁₆"},
		{":sub", "ₖ₌₁"},
		{":sub0", "ₖ₌₀"},
		{":subi=0", "ᵢ₌₀"},
		{":power", "ⁿ"},
		{":power3", "³"},
		{":subt", "-"},
		{":subq", "ₖ₌₁"},
		{":subsc", "ₖ₌₁"},
		{":subscript", "ₖ₌₁"},
		{":subscript0", "ₖ₌₀"},
		{":superscript", "ⁿ"},
		{":exponent2", "²"},
		{":powerN", "ⁿ"},
		{"log:sub", "₂"},
		{"log:sub10", "₁₀"},
		{"log:subscript3", "₃"},
		{"2log:sub", "₂"},
		{"Σ:sub", "ₖ₌₁"},
		{"x :", "+"},
		{"3:", "+"},
		{"3:4", ""},
		{"3:2", ""},
		{"3 : ", ""},
		{"x :sum:", ""},
		{":zzz", ""},
	} {
		line := []rune(c.line)
		m, first := menuAt(line, len(line)), ""
		if m != nil {
			first = m.chosen()
		}
		if first != c.first {
			t.Errorf("%q: got %q, want %q", c.line, first, c.first)
		}
	}
}

// TestTake checks what Enter does on a menu's first row.
func TestTake(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"2 :ti", "2 ×"},
		{":su", ":su"},
		{":subq", ":subq"},
		{":subsc", ":subscript"},
		{"log:sub", "log₂"},
		{"log:subk", "log:subk"},
		{":sub", "ₖ₌₁"},
		{":sub0", "ₖ₌₀"},
		{":powe", ":power"},
	} {
		line := []rune(c.line)
		m := menuAt(line, len(line))
		if c.line == ":su" {
			m.pick = slices.IndexFunc(m.items, func(it item) bool { return it.open == "sub" })
			c.want = ":sub"
		}
		if c.line == ":powe" {
			m.pick = slices.IndexFunc(m.items, func(it item) bool { return it.open == "power" })
		}
		got, _, _ := take(m, line, len(line))
		if string(got) != c.want {
			t.Errorf("%q: got %q, want %q", c.line, string(got), c.want)
		}
	}
}
