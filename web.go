//go:build js

package main

import (
	"fmt"
	"strings"
	"syscall/js"
)

// A page is a program running on a web page, with the prompt after it.
// It asks the page for each line, and sends it what to print.
type page struct {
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
	e := newEnv(library)
	e.ask = &asker{in: p, out: p}
	if err := runIn(e, strings.NewReader(src), p); err != nil {
		fmt.Fprintln(p, err)
	}
	for !p.over {
		prompt(e, p, p)
	}
}

// main gives the page three functions, and waits for it to call them.
func main() {
	var p *page
	js.Global().Set("pfmRun", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if p != nil {
			p.over = true
			close(p.lines)
		}
		p = &page{lines: make(chan string, 1)}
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
	send("ready", "")
	select {}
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
