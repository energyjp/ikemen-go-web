package main

import (
	"bytes"
	"testing"
)

// compileFlagTriggerForTest compiles one trigger expression the way a CNS
// (or, with zss, a ZSS) state file's trigger is compiled.
func compileFlagTriggerForTest(t *testing.T, expr string, zss bool) (BytecodeExp, error) {
	t.Helper()
	sys.stringPool[0] = *NewStringPool()
	gi := newCharGlobalInfo()
	c := newCharCompiler()
	c.playerNo = 0
	c.targetGi = &gi
	c.zssMode = zss
	in := expr
	return c.fullExpression(&in, VT_Bool)
}

func flagTriggerBytes(be BytecodeExp) []byte {
	b := make([]byte, len(be))
	for i, o := range be {
		b[i] = byte(o)
	}
	return b
}

// MUGEN skips junk before the "=" of the special comparison triggers
// (statetype, movetype, hitdefattr...): "p2statetype ! = A" means
// "p2statetype = A". Upstream 60d5a9da and 21966ce6 do the same in CNS with
// a console warning; the 2.5 engine refused the character. Kuromaru ships
// the first line in its .cmd (cmd_kuro.txt:996), issue #4206 the "?=" form.
func TestFlagTriggerJunkBeforeEqualsCNS(t *testing.T) {
	if !sys.ignoreMostErrors {
		t.Fatal("expected the engine's default ignoreMostErrors = true")
	}
	cases := []struct{ junk, clean string }{
		{"p2statetype ! = A", "p2statetype = A"},
		{"p2statetype ?= A", "p2statetype = A"},
		{"statetype ? != S", "statetype != S"},
		{"movetype ! = H", "movetype = H"},
		{"p2movetype ?= A", "p2movetype = A"},
		{"hitdefattr ! = SC, NA", "hitdefattr = SC, NA"},
	}
	for _, tc := range cases {
		got, err := compileFlagTriggerForTest(t, tc.junk, false)
		if err != nil {
			t.Errorf("%q: %v", tc.junk, err)
			continue
		}
		want, err := compileFlagTriggerForTest(t, tc.clean, false)
		if err != nil {
			t.Errorf("%q (clean): %v", tc.clean, err)
			continue
		}
		if !bytes.Equal(flagTriggerBytes(got), flagTriggerBytes(want)) {
			t.Errorf("%q compiles differently from %q", tc.junk, tc.clean)
		}
	}
}

// ZSS and a strict CNS compile still refuse the junk.
func TestFlagTriggerJunkStrict(t *testing.T) {
	if _, err := compileFlagTriggerForTest(t, "p2statetype ! = A", true); err == nil {
		t.Error("ZSS accepted p2statetype ! = A")
	}
	sys.ignoreMostErrors = false
	_, err := compileFlagTriggerForTest(t, "p2statetype ?= A", false)
	sys.ignoreMostErrors = true
	if err == nil {
		t.Error("strict CNS accepted p2statetype ?= A")
	}
}
