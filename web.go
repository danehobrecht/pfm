//go:build js

package main

import (
	"fmt"
	"slices"
	"strings"
	"syscall/js"
	"unicode/utf8"
)

// A page is a program running on a web page, with the prompt after it.
// It asks the page for each line, and sends it what to print.
type page struct {
	env   *env
	lines chan string
	over  bool // another program has taken its place
}

// send tells the page one thing: what to print, or which prompt to show.
func send(what, text string) { js.Global().Call("pfmSend", what, text) }

func (p *page) read(prompt string) (string, bool) {
	if p.over {
		return "", false
	}
	send("ask", prompt)
	s, ok := <-p.lines
	return s, ok
}

func (p *page) Write(b []byte) (int, error) {
	if !p.over {
		send("print", string(b))
	}
	return len(b), nil
}

// run runs a program and then the prompt, as pfm -i does.
func (p *page) run(src string) {
	e := p.env
	e.ask = &asker{in: p, out: p}
	if err := runIn(e, strings.NewReader(src), p); err != nil {
		fmt.Fprintln(p, err)
	}
	for !p.over {
		prompt(e, p, p)
	}
}

// main gives the page five functions, and waits for it to call them.
func main() {
	var p *page
	js.Global().Set("pfmRun", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if p != nil {
			p.over = true
			close(p.lines)
		}
		p = &page{env: newEnv(library), lines: make(chan string, 1)}
		go p.run(args[0].String())
		return nil
	}))
	js.Global().Set("pfmLine", js.FuncOf(func(_ js.Value, args []js.Value) any {
		p.lines <- args[0].String()
		return nil
	}))
	js.Global().Set("pfmMenu", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return rows([]rune(args[0].String()))
	}))
	js.Global().Set("pfmSymbols", js.FuncOf(func(js.Value, []js.Value) any { return buttons() }))
	js.Global().Set("pfmNames", js.FuncOf(func(js.Value, []js.Value) any { return p.env.defined() }))
	send("ready", "")
	select {}
}

// buttons returns every symbol that is not on the keyboard, for the page's buttons.
// Each is what the button shows, what it types, and the name of the symbol.
func buttons() []any {
	var list []any
	add := func(sym, types, name string) { list = append(list, []any{visible(sym), types, name}) }
	for _, name := range palette {
		switch sym := shortcodes[name]; {
		case name == "base2" || sym != "" && sym[0] < utf8.RuneSelf:
		case sym == "Σ" || sym == "Π":
			add(sym, sym+"ₖ₌₁ⁿ", name)
		default:
			add(sym, sym, name)
		}
		if name == "inverse" {
			for _, n := range strings.Split("0 1 4 5 6 7 8 9 n", " ") {
				sym, _ := power(n)
				add(sym, sym, "power"+n)
			}
		}
	}
	return list
}

// defined lists what a program has defined, such as n and prime(n).
func (e *env) defined() []any {
	var names []string
	for name := range e.names {
		names = append(names, name)
	}
	for name, f := range e.funcs {
		names = append(names, sample(name, f))
	}
	slices.Sort(names)
	var list []any
	for _, name := range names {
		list = append(list, name)
	}
	return list
}

// rows returns the menu for a line typed as far as the cursor. Each row is
// a symbol, its name, whether it is dim, and the line after taking it.
func rows(line []rune) []any {
	m := menuAt(line, len(line))
	if m == nil {
		return []any{}
	}
	var list []any
	for i, it := range m.items {
		m.pick = i
		after, _, _ := take(m, line, len(line))
		list = append(list, []any{visible(it.sym), it.name, it.dim, string(after)})
	}
	return list
}
