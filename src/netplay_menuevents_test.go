package main

import "testing"

// The netplay pause menu's one-shot events (Esc, a finished Controller
// Mapping capture) ride on participant 0's frame. Building the frame must
// not clear them: rollback builds it before GGPO's AddLocalInput, which can
// refuse the frame (prediction threshold, not synchronized) and retry on the
// next loop. They clear only through consumeMenuEvents, once a frame that
// carried them is accepted (upstream modern-input-wip, consumeMenuEvents).
func TestMenuEventsWaitForAnAcceptedFrame(t *testing.T) {
	oldNC, oldRun := sys.rollback.netConnection, sys.gameRunning
	oldEsc, oldHeld, oldCap := sys.netMenuEscape, sys.netMenuEscapeHeld, sys.netMenuCapture
	oldPoll := sys.inputs.frame
	defer func() {
		sys.rollback.netConnection, sys.gameRunning = oldNC, oldRun
		sys.netMenuEscape, sys.netMenuEscapeHeld, sys.netMenuCapture = oldEsc, oldHeld, oldCap
		sys.inputs.frame = oldPoll
	}()
	sys.rollback.netConnection = &NetConnection{}
	sys.gameRunning = true
	sys.inputs.frame = sys.frameCounter // no device poll in the test

	sys.netMenuEscape, sys.netMenuEscapeHeld, sys.netMenuCapture = true, false, true
	first := sys.participantFrame(0)
	if m := decodeMenuFrame(first); !m.escape || !m.capture {
		t.Fatalf("frame does not carry Esc and the capture: %+v", m)
	}
	if !sys.netMenuEscape || !sys.netMenuCapture {
		t.Fatal("building the frame cleared the events before it was accepted")
	}

	// The refused frame is rebuilt for the retry and still carries both.
	retry := sys.participantFrame(0)
	if m := decodeMenuFrame(retry); !m.escape || !m.capture {
		t.Fatalf("retry lost the events: %+v", m)
	}

	// A frame without them clears nothing.
	sys.consumeMenuEvents(VirtualFrame{Buttons: 1})
	if !sys.netMenuEscape || !sys.netMenuCapture {
		t.Fatal("a controller frame cleared the menu events")
	}

	sys.consumeMenuEvents(retry)
	if sys.netMenuEscape || sys.netMenuCapture {
		t.Fatalf("accepted frame left Esc=%v capture=%v", sys.netMenuEscape, sys.netMenuCapture)
	}

	// Esc held keeps sending Esc; that flag belongs to the key, not the frame.
	sys.netMenuEscapeHeld = true
	held := sys.participantFrame(0)
	sys.consumeMenuEvents(held)
	if !decodeMenuFrame(held).escape || !sys.netMenuEscapeHeld {
		t.Fatal("held Esc was not sent or was cleared by the frame")
	}
}
