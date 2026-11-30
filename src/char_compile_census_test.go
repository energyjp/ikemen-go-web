package main

// Roster compile census: compiles every character listed in $CENSUS_LIST the
// way loadChar does - the engine's own Compile, with the engine's default
// [Common] lists - and prints one "CENSUS OK|FAIL|PANIC <tag> <def> <error>"
// line per definition. Skipped when CENSUS_LIST is not set.
//
// Run it from a folder laid out like the web build: chars/<mountAs>/ (the
// characters' text files are enough), data/ (this repo's data folder), and the
// screenpack's folder when $CENSUS_MOTIF names its system.def. Each list line
// is "<def path relative to that folder>[\t<tag>]". $CENSUS_STATES2 adds one
// more common state file (a MUGEN build's common1.cns, data/build.cns in the
// web build). On js/wasm:
//
//	GOOS=js GOARCH=wasm go test -vet=off -c -o census.wasm ./src
//	cd <folder> && CENSUS_LIST=list.txt node <go>/lib/wasm/wasm_exec_node.js census.wasm -test.run CharCompileCensus
//
// Mugen Studio's tools/compile-census-prep.js builds the folder and the list
// from a bundle. It compiles the characters' own files, not an export's
// repaired copies, and stops at a character's first error, as the engine does.

import (
	"bufio"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"testing"
)

func censusCharConstants(def string, gi *CharGlobalInfo) {
	for _, key := range SortedKeys(sys.cfg.Common.Const) {
		for _, v := range sys.cfg.Common.Const[key] {
			LoadFile(&v, []string{def, sys.motif.Def, "", "data/"}, "", func(filename string) error {
				str, err := LoadText(filename)
				if err != nil {
					return err
				}
				lines, i := SplitAndTrim(str, "\n"), 0
				is, _, _ := ReadIniSection(lines, &i)
				return is.ReadAutoTypeMap(gi.constants, "constant")
			})
		}
	}
	str, err := LoadText(def)
	if err != nil {
		return
	}
	lines, i := SplitAndTrim(str, "\n"), 0
	cns := ""
	for i < len(lines) {
		is, name, _ := ReadIniSection(lines, &i)
		if name == "files" && cns == "" {
			cns = decodeShiftJIS(is["cns"])
		}
	}
	if cns == "" {
		return
	}
	LoadFile(&cns, []string{def, "", "data/"}, "", func(filename string) error {
		str, err := LoadText(filename)
		if err != nil {
			return err
		}
		lines, i := SplitAndTrim(str, "\n"), 0
		for i < len(lines) {
			is, name, _ := ReadIniSection(lines, &i)
			if name == "constants" {
				return is.ReadAutoTypeMap(gi.constants, "constant")
			}
		}
		return nil
	})
}

func TestCharCompileCensus(t *testing.T) {
	list := os.Getenv("CENSUS_LIST")
	if list == "" {
		t.Skip("CENSUS_LIST not set")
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
	if extra := os.Getenv("CENSUS_STATES2"); extra != "" {
		sys.cfg.Common.States["States2"] = []string{extra}
	}
	sys.motif.Def = os.Getenv("CENSUS_MOTIF")
	sys.ffx = map[string]*FightFx{"go": {}}
	for i := range sys.stringPool {
		sys.stringPool[i] = *NewStringPool()
	}
	ok, bad := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), "\t")
		def := strings.TrimSpace(fields[0])
		if def == "" {
			continue
		}
		tag := ""
		if len(fields) > 1 {
			tag = fields[1]
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					bad++
					fmt.Printf("CENSUS\tPANIC\t%s\t%s\t%v\n", tag, def, strings.ReplaceAll(fmt.Sprint(r), "\n", " | "))
					if os.Getenv("CENSUS_STACK") != "" {
						fmt.Println(string(debug.Stack()))
					}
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
				fmt.Printf("CENSUS\tFAIL\t%s\t%s\t%s\n", tag, def, strings.ReplaceAll(err.Error(), "\n", " | "))
			} else {
				ok++
				fmt.Printf("CENSUS\tOK\t%s\t%s\n", tag, def)
			}
		}()
	}
	fmt.Printf("CENSUS\tTOTAL\tok=%d\tbad=%d\n", ok, bad)
}
