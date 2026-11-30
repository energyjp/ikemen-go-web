package main

import "testing"

// handleRoundOutro reads sys.timerCount[sys.roundNo-1], so every round's
// intro must add exactly one entry. A round whose fight call was skipped
// (SkipFightDisplay) added none, so the next round that showed its fight
// call wrote its entry one slot low and the outro read past the end: an
// index-out-of-range panic in round 2 (upstream 5015ef20).
func TestSkippedFightCallKeepsTheTimerSlot(t *testing.T) {
	oldCount, oldRound, oldFlag, oldMatch, oldIntro := sys.timerCount, sys.roundNo, sys.specialFlag, sys.matchTime, sys.intro
	defer func() {
		sys.timerCount, sys.roundNo, sys.specialFlag, sys.matchTime, sys.intro = oldCount, oldRound, oldFlag, oldMatch, oldIntro
	}()
	sys.timerCount = nil
	sys.intro = 0

	newRound := func() *FightScreenRound {
		ro := &FightScreenRound{}
		ro.roundDisplayPhase = 2 // the round call is over
		ro.fight.text.palfx = &PalFX{}
		return ro
	}

	// Round 1: the character skips the fight call.
	sys.roundNo, sys.matchTime = 1, 100
	sys.specialFlag = GSF_skipfightdisplay
	r1 := newRound()
	r1.handleRoundIntro()
	if len(sys.timerCount) != 1 || !r1.timerActive {
		t.Fatalf("round 1 (skipped): timerCount %v, timerActive %v; want one entry and the timer on", sys.timerCount, r1.timerActive)
	}

	// Round 2: the fight call shows.
	sys.roundNo, sys.matchTime = 2, 400
	sys.specialFlag = 0
	r2 := newRound()
	r2.handleRoundIntro()
	if len(sys.timerCount) != 2 || !r2.timerActive {
		t.Fatalf("round 2: timerCount %v; want an entry for round %d", sys.timerCount, sys.roundNo)
	}
	if sys.timerCount[sys.roundNo-1] != 400 {
		t.Fatalf("round 2's entry is %d, want its start time 400", sys.timerCount[sys.roundNo-1])
	}

	// A skip that comes after the fight call started adds nothing more.
	sys.specialFlag = GSF_skipfightdisplay
	r2.handleRoundIntro()
	if len(sys.timerCount) != 2 {
		t.Fatalf("a late skip added an entry: %v", sys.timerCount)
	}
}
