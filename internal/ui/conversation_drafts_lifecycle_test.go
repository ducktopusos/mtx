package ui

// Tests for draft preservation across conversation changes: each
// room/DM and each thread keeps its own unsent text + attachments,
// keyed by (workspace, room, thread). Switching away stashes the
// visible composer; switching back restores text and attachments.
//
// These tests drive the real App.Update paths (SetInitialRoom,
// RoomSelectedMsg, WorkspaceSwitchedMsg, openThreadPanel,
// CloseThread) rather than composing sub-model calls, so they pin the
// wiring between the App reducers and the composer's draft store.

import (
	"testing"

	"mtx/internal/core"
	"mtx/internal/ui/messages"
	"mtx/internal/ui/sidebar"
)

// TestConversationDrafts_SwitchBetweenRooms keeps a room draft
// (text + attachment) and a DM draft independent across switches.
func TestConversationDrafts_SwitchBetweenRooms(t *testing.T) {
	a := newTestApp(t, withActiveTeam("T1"), withWindowSize(200, 60))
	a.SetInitialRoom("C1", "alpha", nil)
	a.compose.SetValue("alpha draft")
	a.compose.AddAttachment(core.PendingAttachment{Filename: "a.txt", Size: 1})

	_, _ = a.Update(RoomSelectedMsg{ID: "D1", Name: "alice", Type: "dm"})
	if got := a.compose.Value(); got != "" {
		t.Fatalf("D1 compose should start empty, got %q", got)
	}
	if got := a.compose.Attachments(); len(got) != 0 {
		t.Fatalf("D1 compose should have no attachments, got %d", len(got))
	}

	a.compose.SetValue("dm draft")

	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "alpha", Type: "room"})
	if got := a.compose.Value(); got != "alpha draft" {
		t.Fatalf("C1 draft not restored, got %q", got)
	}
	atts := a.compose.Attachments()
	if len(atts) != 1 || atts[0].Filename != "a.txt" {
		t.Fatalf("C1 attachment not restored, got %+v", atts)
	}

	_, _ = a.Update(RoomSelectedMsg{ID: "D1", Name: "alice", Type: "dm"})
	if got := a.compose.Value(); got != "dm draft" {
		t.Fatalf("D1 draft not restored, got %q", got)
	}
}

// TestConversationDrafts_SwitchBetweenWorkspaces keeps same-ID room
// drafts independent across workspaces, so a workspace switch does not
// bleed one team's draft into another.
func TestConversationDrafts_SwitchBetweenWorkspaces(t *testing.T) {
	a := newTestApp(t, withActiveTeam("T1"), withWindowSize(200, 60))
	a.SetInitialRoom("C1", "alpha", nil)
	a.compose.SetValue("team one")
	a.compose.AddAttachment(core.PendingAttachment{Filename: "one.txt", Size: 1})

	_, _ = a.Update(WorkspaceSwitchedMsg{
		TeamID: "T2",
		Rooms:  []sidebar.RoomItem{{ID: "C1", Name: "other", Type: "room"}},
	})
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "other", Type: "room"})

	if got := a.compose.Value(); got != "" {
		t.Fatalf("T2 C1 compose should start empty, got %q", got)
	}
	if got := a.compose.Attachments(); len(got) != 0 {
		t.Fatalf("T2 C1 should have no attachments, got %d", len(got))
	}

	a.compose.SetValue("team two")

	_, _ = a.Update(WorkspaceSwitchedMsg{
		TeamID: "T1",
		Rooms:  []sidebar.RoomItem{{ID: "C1", Name: "alpha", Type: "room"}},
	})
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "alpha", Type: "room"})
	if got := a.compose.Value(); got != "team one" {
		t.Fatalf("T1 draft not restored, got %q", got)
	}
	if got := a.compose.Attachments(); len(got) != 1 || got[0].Filename != "one.txt" {
		t.Fatalf("T1 attachment not restored, got %+v", got)
	}

	_, _ = a.Update(WorkspaceSwitchedMsg{
		TeamID: "T2",
		Rooms:  []sidebar.RoomItem{{ID: "C1", Name: "other", Type: "room"}},
	})
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "other", Type: "room"})
	if got := a.compose.Value(); got != "team two" {
		t.Fatalf("T2 draft not restored, got %q", got)
	}
}

// TestConversationDrafts_ThreadsPerRoomAndThread keeps thread drafts
// keyed by (room, thread), independent of each other and of the main
// room composer. Closing and reopening a thread restores its draft.
func TestConversationDrafts_ThreadsPerRoomAndThread(t *testing.T) {
	a := newTestApp(t, withActiveTeam("T1"), withWindowSize(200, 60))
	a.SetInitialRoom("C1", "alpha", nil)
	a.compose.SetValue("main draft")

	a.openThreadPanel(messages.MessageItem{TS: "100.0"}, "C1", "100.0")
	a.threadCompose.SetValue("thread one")
	a.threadCompose.AddAttachment(core.PendingAttachment{Filename: "t.txt", Size: 2})

	a.openThreadPanel(messages.MessageItem{TS: "200.0"}, "C1", "200.0")
	if got := a.threadCompose.Value(); got != "" {
		t.Fatalf("C1 thread 200 should start empty, got %q", got)
	}
	a.threadCompose.SetValue("thread two")

	a.openThreadPanel(messages.MessageItem{TS: "100.0"}, "C2", "100.0")
	if got := a.threadCompose.Value(); got != "" {
		t.Fatalf("C2 thread 100 should start empty, got %q", got)
	}
	a.threadCompose.SetValue("other room")

	a.openThreadPanel(messages.MessageItem{TS: "100.0"}, "C1", "100.0")
	if got := a.threadCompose.Value(); got != "thread one" {
		t.Fatalf("C1 thread 100 not restored, got %q", got)
	}
	a.openThreadPanel(messages.MessageItem{TS: "200.0"}, "C1", "200.0")
	if got := a.threadCompose.Value(); got != "thread two" {
		t.Fatalf("C1 thread 200 not restored, got %q", got)
	}
	a.openThreadPanel(messages.MessageItem{TS: "100.0"}, "C2", "100.0")
	if got := a.threadCompose.Value(); got != "other room" {
		t.Fatalf("C2 thread 100 not restored, got %q", got)
	}

	// Reopening C1 thread 100 after closing restores text + attachment,
	// and leaves the main room composer's draft untouched.
	a.openThreadPanel(messages.MessageItem{TS: "100.0"}, "C1", "100.0")
	a.CloseThread()
	a.openThreadPanel(messages.MessageItem{TS: "100.0"}, "C1", "100.0")
	if got := a.threadCompose.Value(); got != "thread one" {
		t.Fatalf("C1 thread 100 not restored after reopen, got %q", got)
	}
	if got := a.threadCompose.Attachments(); len(got) != 1 || got[0].Filename != "t.txt" {
		t.Fatalf("C1 thread 100 attachment not restored after reopen, got %+v", got)
	}
	if got := a.compose.Value(); got != "main draft" {
		t.Fatalf("main compose draft changed to %q", got)
	}
}
