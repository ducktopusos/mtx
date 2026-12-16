// internal/ui/fanout_test.go
//
// Room-scoped event fan-out (window-management Phase 3, Task 2):
// events carrying a RoomID must reach EVERY window viewing that
// room — focused or not — and must not leak into windows viewing
// other rooms.
package ui

import (
	"strings"
	"testing"

	"mtx/internal/core"
	"mtx/internal/ids"
	"mtx/internal/ui/messages"
	"mtx/internal/ui/wintree"
)

// twoWindowApp returns an app with window 1 on C1 and window 2
// (focused) on C2.
func twoWindowApp(t *testing.T) (*App, wintree.LeafID, wintree.LeafID) {
	t.Helper()
	a := newWideTestApp(t)
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "general", Type: "room"})
	w1 := a.focusedWin
	_ = a.splitWindow(wintree.SplitSideBySide)
	w2 := a.focusedWin
	_, _ = a.Update(RoomSelectedMsg{ID: "C2", Name: "ops", Type: "room"})
	return a, w1, w2
}

// inboundMsg builds the NewMessageMsg used across these tests: a
// top-level message from another user (not self) for roomID.
func inboundMsg(roomID string) NewMessageMsg {
	return NewMessageMsg{
		RoomID: roomID,
		Message: messages.MessageItem{
			TS:        "9.0",
			UserID:    "U9",
			UserName:  "zoe",
			Text:      "ping",
			Timestamp: "1:00 PM",
		},
	}
}

func TestFanout_NewMessageReachesUnfocusedWindow(t *testing.T) {
	a, w1, _ := twoWindowApp(t)
	before := len(a.winModels[w1].Messages())
	_, _ = a.Update(inboundMsg("C1"))
	if got := len(a.winModels[w1].Messages()); got != before+1 {
		t.Fatalf("unfocused window on C1 should receive the message: %d -> %d", before, got)
	}
}

func TestFanout_NewMessageDoesNotReachOtherRoomWindow(t *testing.T) {
	a, _, w2 := twoWindowApp(t)
	before := len(a.winModels[w2].Messages())
	_, _ = a.Update(inboundMsg("C1"))
	if got := len(a.winModels[w2].Messages()); got != before {
		t.Fatalf("window on C2 must not receive a C1 message: %d -> %d", before, got)
	}
}

// sameRoomApp returns an app with two windows both viewing C1
// (window 2 focused — split clones the source room).
func sameRoomApp(t *testing.T) (*App, wintree.LeafID, wintree.LeafID) {
	t.Helper()
	a := newWideTestApp(t)
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "general", Type: "room"})
	w1 := a.focusedWin
	_ = a.splitWindow(wintree.SplitSideBySide) // clone: both on C1
	return a, w1, a.focusedWin
}

func TestFanout_SameRoomTwiceBothUpdate(t *testing.T) {
	a, w1, w2 := sameRoomApp(t)
	_, _ = a.Update(inboundMsg("C1"))
	n1, n2 := len(a.winModels[w1].Messages()), len(a.winModels[w2].Messages())
	if n1 != n2 || n1 == 0 {
		t.Fatalf("both C1 windows must update: w1=%d w2=%d", n1, n2)
	}
}

func TestFanout_MessagesLoadedSeedsUnfocusedWindow(t *testing.T) {
	a, w1, _ := twoWindowApp(t)
	_, _ = a.Update(MessagesLoadedMsg{RoomID: "C1", Messages: testMessageItems(3)})
	if got := len(a.winModels[w1].Messages()); got != 3 {
		t.Fatalf("MessagesLoaded for C1 must apply to the unfocused C1 window, got %d", got)
	}
}

// TestFanout_SameRoomLoadDoesNotAliasSlices guards the deep-copy
// rule: when two windows view the same room, a single
// MessagesLoadedMsg must give each model its OWN top-level slice (and
// Reactions slices) — UpdateReaction mutates elements in place, so a
// shared backing array would let one window's reaction event corrupt
// the other's view.
func TestFanout_SameRoomLoadDoesNotAliasSlices(t *testing.T) {
	a := newWideTestApp(t)
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "general", Type: "room"})
	w1 := a.focusedWin
	_ = a.splitWindow(wintree.SplitSideBySide) // clone: both on C1
	w2 := a.focusedWin
	items := testMessageItems(2)
	items[0].Reactions = []messages.ReactionItem{{Emoji: "tada", Count: 1, UserIDs: []string{"U1"}}}
	_, _ = a.Update(MessagesLoadedMsg{RoomID: "C1", Messages: items})

	// Mutate window 2's copy in place; window 1 must be unaffected.
	a.winModels[w2].UpdateReaction("1.0", "tada", "U2", false)
	got := a.winModels[w1].Messages()[0].Reactions
	if len(got) != 1 || got[0].Count != 1 {
		t.Fatalf("window 1's reactions corrupted by window 2's in-place update: %+v", got)
	}
}

// TestFanout_MarkReadOnlyOnFocusedSelection pins the read-state rule
// for UNFOCUSED windows: realtime traffic to a window that is merely
// visible must not trigger a mark-read.
//
// Scope note (#159): reduceNewMessage IS now a mark-read producer —
// an arrival in the FOCUSED window's room legitimately stages a
// cursor advance and flushes it while the terminal has focus (see
// internal/ui/reducer_focus_test.go). This test covers the other
// case: twoWindowApp leaves activeRoomID == "C2", so the C1
// arrival below reaches only the unfocused window, which is exactly
// the configuration that must stage nothing. The other UI-side
// producer, RoomService.MarkRead from the tier-1 branch of
// reduceRoomSelected (reducer_rooms.go), is not on this path
// either.
//
// Two assertions: (1) a MarkRead spy records zero calls when the
// NewMessageMsg cmd batch is drained — the unfocused window's room
// never advances Matrix's cursor; and (2) the unfocused C1 model's
// LastReadTS is unchanged — guards the per-model write loop against
// advancing the local watermark.
func TestFanout_MarkReadOnlyOnFocusedSelection(t *testing.T) {
	a, w1, _ := twoWindowApp(t)
	a.winModels[w1].SetLastReadTS("5.0")
	markReadCalls := 0
	a.setRoomReadMarkerForTest(func(roomID ids.RoomID, ts ids.MessageTS) core.Msg {
		markReadCalls++
		return nil
	})
	_, cmd := a.Update(inboundMsg("C1"))
	_ = drainBatch(cmd) // execute every scheduled cmd
	if markReadCalls != 0 {
		t.Fatalf("NewMessage to an unfocused window must not mark read; MarkRead called %d times", markReadCalls)
	}
	if got := a.winModels[w1].LastReadTS(); got != "5.0" {
		t.Fatalf("unfocused window's lastReadTS must be unchanged: got %q, want %q", got, "5.0")
	}
}

// localPlaceholderTS returns the optimistic "local:" placeholder TS at
// the tail of m, failing the test if none is there.
func localPlaceholderTS(t *testing.T, m *messages.Model) string {
	t.Helper()
	msgs := m.Messages()
	if len(msgs) == 0 || !strings.HasPrefix(msgs[len(msgs)-1].TS, "local:") {
		t.Fatalf("expected a local: placeholder at the tail, got %+v", msgs)
	}
	return msgs[len(msgs)-1].TS
}

func modelHasTS(m *messages.Model, ts string) bool {
	for _, item := range m.Messages() {
		if item.TS == ts {
			return true
		}
	}
	return false
}

// TestFanout_OptimisticSendSwapsInSiblingWindow pins the optimistic-
// send lifecycle across same-room siblings: SendMessageMsg renders
// the placeholder in BOTH windows, and the MessageSentMsg swap
// replaces it with the authoritative message in BOTH.
func TestFanout_OptimisticSendSwapsInSiblingWindow(t *testing.T) {
	a, w1, w2 := sameRoomApp(t)
	_, _ = a.Update(SendMessageMsg{RoomID: "C1", Text: "hello"})
	ts1 := localPlaceholderTS(t, a.winModels[w1])
	ts2 := localPlaceholderTS(t, a.winModels[w2])
	if ts1 != ts2 {
		t.Fatalf("siblings must share the placeholder localTS: %q vs %q", ts1, ts2)
	}
	_, _ = a.Update(MessageSentMsg{RoomID: "C1", LocalTS: ts1, Message: messages.MessageItem{
		TS: "100.0", UserID: "ME", UserName: "me", Text: "hello", Timestamp: "1:00 PM",
	}})
	for _, w := range []wintree.LeafID{w1, w2} {
		if modelHasTS(a.winModels[w], ts1) {
			t.Fatalf("window %v still shows the placeholder after the swap", w)
		}
		if !modelHasTS(a.winModels[w], "100.0") {
			t.Fatalf("window %v missing the authoritative message after the swap", w)
		}
	}
}

// TestFanout_FailedSendRollsBackInSiblingWindow: MessageSendFailedMsg
// removes the optimistic placeholder from BOTH same-room windows.
func TestFanout_FailedSendRollsBackInSiblingWindow(t *testing.T) {
	a, w1, w2 := sameRoomApp(t)
	_, _ = a.Update(SendMessageMsg{RoomID: "C1", Text: "hello"})
	ts := localPlaceholderTS(t, a.winModels[w1])
	_, _ = a.Update(MessageSendFailedMsg{RoomID: "C1", LocalTS: ts, Reason: "boom"})
	for _, w := range []wintree.LeafID{w1, w2} {
		if modelHasTS(a.winModels[w], ts) {
			t.Fatalf("window %v still shows the placeholder after rollback", w)
		}
	}
}

// TestFanout_OlderMessagesPrependIntoSiblingWindow: an older-history
// backfill for C1 prepends into BOTH windows viewing C1.
func TestFanout_OlderMessagesPrependIntoSiblingWindow(t *testing.T) {
	a, w1, w2 := sameRoomApp(t)
	// Baseline newer than the backfill items so the model's overlap
	// guard (PrependMessages) keeps them.
	_, _ = a.Update(MessagesLoadedMsg{RoomID: "C1", Messages: []messages.MessageItem{
		{TS: "5.0", UserID: "U1", UserName: "alice", Text: "baseline", Timestamp: "1:00 PM"},
	}})
	// AnchorTS must match the windows' oldest TS (post-merge contract:
	// blocks anchored to a replaced buffer are dropped per window).
	_, _ = a.Update(OlderMessagesLoadedMsg{RoomID: "C1", AnchorTS: "5.0", Messages: testMessageItems(2)})
	for _, w := range []wintree.LeafID{w1, w2} {
		msgs := a.winModels[w].Messages()
		if len(msgs) != 3 {
			t.Fatalf("window %v: want 3 messages after backfill, got %d", w, len(msgs))
		}
		if msgs[0].TS != "1.0" {
			t.Fatalf("window %v: backfill items must be at the head, got %q", w, msgs[0].TS)
		}
	}
}

// TestFetchingOlder_PerRoomIsolation: an in-flight C1 backfill must
// not block a C2 backfill (per-room flags), and a C1 completion
// clears C1's flag even when no window views C1 anymore.
func TestFetchingOlder_PerRoomIsolation(t *testing.T) {
	a := newWideTestApp(t)
	_, _ = a.Update(RoomSelectedMsg{ID: "C2", Name: "ops", Type: "room"})
	a.messagepane.SetMessages(testMessageItems(2))
	called := false
	a.setOlderMessagesFetcherForTest(func(roomID ids.RoomID, oldestTS ids.MessageTS) core.Msg {
		if roomID != "C2" {
			t.Errorf("fetcher called for %q, want C2", roomID)
		}
		called = true
		return nil
	})
	a.fetchingOlder["C1"] = true // in-flight backfill on another room
	cmd := a.maybeFetchOlderHistory(true)
	if cmd == nil {
		t.Fatal("C1's in-flight backfill must not block C2's")
	}
	_ = drainBatch(cmd)
	if !called {
		t.Fatal("expected the C2 fetcher to be dispatched")
	}
	if !a.fetchingOlder["C2"] {
		t.Fatal("expected fetchingOlder[C2]=true after dispatch")
	}
	// Completion for C1 clears its own flag even though no window
	// views C1 (the old global bool stayed stuck here).
	_, _ = a.Update(OlderMessagesLoadedMsg{RoomID: "C1"})
	if a.fetchingOlder["C1"] {
		t.Fatal("OlderMessagesLoaded for C1 must clear C1's flag even with no viewing window")
	}
}
