package main

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"strings"
)

// Libraries of formulas, one file per field, written in pfm.
// Each file is read on its own, then joined, so no two may share a name.

//go:embed lib/*.pfm
var libFiles embed.FS

var library = loadLibrary()

func loadLibrary() *env {
	e := newEnv(nil)
	files, _ := fs.Glob(libFiles, "lib/*.pfm")
	for _, f := range files {
		one := loadFile(f)
		for name, fn := range one.funcs {
			if e.function(name) != nil {
				panic(f + ": " + name + " is defined in another library")
			}
			e.funcs[name] = fn
		}
		for name, v := range one.names {
			if _, ok := e.names[name]; ok {
				panic(f + ": " + name + " is defined in another library")
			}
			e.names[name] = v
		}
	}
	return e
}

// loadFile runs one library file, which may only define names.
func loadFile(f string) *env {
	src, _ := libFiles.ReadFile(f)
	var out bytes.Buffer
	e := newEnv(nil)
	if err := runIn(e, bytes.NewReader(src), &out); err != nil || out.Len() > 0 {
		panic(fmt.Sprintf("%s: %v %s", f, err, out.String()))
	}
	if len(e.names)+len(e.funcs) < strings.Count("\n"+string(src), "\nlet ") {
		panic(f + ": a name is defined twice")
	}
	return e
}
