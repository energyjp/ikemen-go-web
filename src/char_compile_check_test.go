package main

// Compile check for Mugen Studio's exports: the census below
// (char_compile_census_test.go) with one JSON object per line, so a program
// can read it. Skipped unless CHECK_LIST is set.
//
// Mugen Studio builds this test binary for js/wasm (tools/build-compile-checkers.js:
// one from this engine, the website's, and one with the compiler as the
// desktop export's upstream zip has it) and runs it with its own Node over a
// folder laid out like the build (compilecheck.js). Nothing here is part of
// the game: go build never compiles a _test.go file, so the game wasm and its
// Engine ID do not move.
//
// Environment (paths relative to the working folder, which is the layout):
//
//	CHECK_LIST     one def per line: "<def>[\t<id>]"
//	CHECK_STATES2  one more common state file (data/build.cns), optional
//	CHECK_MOTIF    the screenpack's system.def, optional
//
// Output, one line each, in order:
//
//	{"t":"start","def":"chars/x/x.def","id":"..."}   before a def is compiled
//	{"t":"ok","def":...,"id":...}                     it compiled
//	{"t":"fail","def":...,"id":...,"error":"..."}     Compile returned an error
//	{"t":"panic","def":...,"id":...,"error":"..."}    Compile panicked
//	{"t":"total","ok":N,"bad":N}
//
// A "start" with no answer after it means the program died or hung on that
// def; the caller restarts it from the next one.
//
//	GOOS=js GOARCH=wasm go test -vet=off -c -o check.wasm ./src
//	cd <layout> && CHECK_LIST=list.txt node <go>/lib/wasm/wasm_exec_node.js check.wasm -test.run '^TestCharCompileCheck$' -test.timeout 0

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func checkLine(v map[string]any) {
	b, err := json.Marshal(v)
	if err != nil {
		b = []byte(`{"t":"bad-line"}`)
	}
	fmt.Println(string(b))
}

func TestCharCompileCheck(t *testing.T) {
	list := os.Getenv("CHECK_LIST")
	if list == "" {
		t.Skip("CHECK_LIST not set")
	}
	f, err := os.Open(list)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sys.cfg.Common.Const = map[string][]string{"Const": {"data/common.const"}}
	sys.cfg.Common.Cmd = map[string][]string{"Cmd": {"data/common.cmd"}}
	sys.cfg.Common.States = map[string][]string{
		"States": strings.Split("data/functions.zss,data/action.zss,data/demo.zss,data/dizzy.zss,data/guardbreak.zss,data/score.zss,data/system.zss,data/tag.zss,data/training.zss", ","),
	}
	if extra := os.Getenv("CHECK_STATES2"); extra != "" {
		sys.cfg.Common.States["States2"] = []string{extra}
	}
	sys.motif.Def = os.Getenv("CHECK_MOTIF")
	sys.ffx = map[string]*FightFx{"go": {}}
	for i := range sys.stringPool {
		sys.stringPool[i] = *NewStringPool()
	}
	ok, bad := 0, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		fields := strings.Split(strings.TrimRight(sc.Text(), "\r"), "\t")
		def := strings.TrimSpace(fields[0])
		if def == "" {
			continue
		}
		id := ""
		if len(fields) > 1 {
			id = fields[1]
		}
		checkLine(map[string]any{"t": "start", "def": def, "id": id})
		func() {
			defer func() {
				if r := recover(); r != nil {
					bad++
					checkLine(map[string]any{"t": "panic", "def": def, "id": id, "error": fmt.Sprint(r)})
				}
			}()
			gi := newCharGlobalInfo()
			gi.def = def
			p := &Char{}
			p.playerNo = 0
			censusCharConstants(def, &gi)
			_, err := newCharCompiler().Compile(p, def, &gi)
			if err != nil {
				bad++
				checkLine(map[string]any{"t": "fail", "def": def, "id": id, "error": err.Error()})
			} else {
				ok++
				checkLine(map[string]any{"t": "ok", "def": def, "id": id})
			}
		}()
	}
	checkLine(map[string]any{"t": "total", "ok": ok, "bad": bad})
}
