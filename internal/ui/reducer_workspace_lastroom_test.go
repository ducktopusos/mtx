package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/core"
	"mtx/internal/ui/sidebar"
)

// TestWorkspaceReadyRestoresLastRoom is the headline of the
// restore-last-room feature: on the InitialActive workspace, startup
// opens the persisted most-recently-visited room (LastRoomID) rather
// than always snapping to the sidebar's first entry, falling back to the
// first room when there's no recorded visit or it no longer exists.
func TestWorkspaceReadyRestoresLastRoom(t *testing.T) {
	selectOnReady := func(lastID string) (RoomSelectedMsg, bool) {
		a := NewApp()
		_, _ = a.Update(tea.WindowSizeMsg{Width: 200, Height: 60})
		_, cmd := a.Update(WorkspaceReadyMsg{
			TeamID:        "T1",
			InitialActive: true,
			Rooms: []sidebar.RoomItem{
				{ID: "C1", Name: "general", Type: "room"},
				{ID: "C2", Name: "random", Type: "room"},
			},
			LastRoomID: lastID,
		})
		if cmd == nil {
			return RoomSelectedMsg{}, false
		}
		return findRoomSelected(cmd())
	}

	// Persisted last room is restored.
	if sel, ok := selectOnReady("C2"); !ok || sel.ID != "C2" {
		t.Errorf("LastRoomID=C2: want C2 opened, got ok=%v id=%q", ok, sel.ID)
	}
	// No recorded visit (e.g. first run) -> first room.
	if sel, ok := selectOnReady(""); !ok || sel.ID != "C1" {
		t.Errorf("no LastRoomID: want C1, got ok=%v id=%q", ok, sel.ID)
	}
	// Room was archived/left since the last visit -> first room.
	if sel, ok := selectOnReady("CGONE"); !ok || sel.ID != "C1" {
		t.Errorf("stale LastRoomID: want C1 fallback, got ok=%v id=%q", ok, sel.ID)
	}
}

// TestWorkspaceReadyOpensDefaultRoom: a configured default_room
// wins over the persisted last-visited room on startup, matches
// rooms and private rooms by name only (never a DM's display
// name), and falls back to the last-visited room when nothing matches.
func TestWorkspaceReadyOpensDefaultRoom(t *testing.T) {
	chans := []sidebar.RoomItem{
		{ID: "C1", Name: "rocketeers", Type: "room"},
		{ID: "C2", Name: "engineering", Type: "private"},
		{ID: "D1", Name: "alice", Type: "dm"},
		{ID: "C3", Name: "random", Type: "room"},
	}
	selectOnReady := func(defaultName string) string {
		a := newTestApp(t, withWindowSize(200, 60))
		_, cmd := a.Update(WorkspaceReadyMsg{
			TeamID:        "T1",
			InitialActive: true,
			Rooms:         chans,
			FinderItems:   finderItemsOf(chans),
			LastRoomID:    "C3",
			DefaultRoom:   defaultName,
		})
		if cmd == nil {
			return ""
		}
		sel, _ := findRoomSelected(cmd())
		return sel.ID
	}
	for _, tc := range []struct{ name, want string }{
		{"engineering", "C2"},  // private room, beats LastRoomID
		{"#Engineering", "C2"}, // "#" and case are ignored, as in /open
		{"", "C3"},             // unset: last visited
		{"missing", "C3"},      // no such room: last visited
		{"alice", "C3"},        // DMs never match
	} {
		if got := selectOnReady(tc.name); got != tc.want {
			t.Errorf("DefaultRoom=%q: opened %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestWorkspaceSwitchedDefaultRoomOnFirstVisit: the first switch to a
// workspace in a session opens its default_room; switching back later
// restores the room last viewed there instead, and the default again
// once that room is gone from the sidebar.
func TestWorkspaceSwitchedDefaultRoomOnFirstVisit(t *testing.T) {
	t2 := []sidebar.RoomItem{
		{ID: "C1", Name: "rocketeers", Type: "room"},
		{ID: "C2", Name: "engineering", Type: "room"},
	}
	switchTo := func(a *App, team string, chans []sidebar.RoomItem, def string) string {
		_, cmd := a.Update(WorkspaceSwitchedMsg{TeamID: team, Rooms: chans, FinderItems: finderItemsOf(chans), DefaultRoom: def})
		if cmd == nil {
			return ""
		}
		sel, ok := findRoomSelected(cmd())
		if !ok {
			return ""
		}
		_, _ = a.Update(sel) // make it the active room, as the runtime does
		return sel.ID
	}
	a := newTestApp(t, withWindowSize(200, 60))
	t1 := []sidebar.RoomItem{{ID: "CA", Name: "general", Type: "room"}}
	switchTo(a, "T1", t1, "")

	if got := switchTo(a, "T2", t2, "engineering"); got != "C2" {
		t.Fatalf("first switch to T2: opened %q, want default C2", got)
	}
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "rocketeers", Type: "room"})
	switchTo(a, "T1", t1, "")
	if got := switchTo(a, "T2", t2, "engineering"); got != "C1" {
		t.Errorf("switch back to T2: opened %q, want last viewed C1", got)
	}

	// The room last viewed there is gone (left elsewhere): the
	// default, not the first sidebar row.
	switchTo(a, "T1", t1, "")
	if got := switchTo(a, "T2", t2[1:], "engineering"); got != "C2" {
		t.Errorf("saved room gone: opened %q, want default C2", got)
	}
}

// A default_room that names no sidebar room changes nothing: the
// first switch opens the first sidebar row, as without the setting.
func TestWorkspaceSwitchedUnknownDefaultRoom(t *testing.T) {
	a := newTestApp(t, withWindowSize(200, 60))
	chans := []sidebar.RoomItem{
		{ID: "C1", Name: "rocketeers", Type: "room"},
		{ID: "C2", Name: "engineering", Type: "room"},
	}
	_, cmd := a.Update(WorkspaceSwitchedMsg{TeamID: "T2", Rooms: chans, FinderItems: finderItemsOf(chans), DefaultRoom: "missing"})
	if cmd == nil {
		t.Fatal("switch returned no command")
	}
	if sel, ok := findRoomSelected(cmd()); !ok || sel.ID != "C1" {
		t.Errorf("unknown default: opened ok=%v id=%q, want C1", ok, sel.ID)
	}
}

// finderItemsOf is the finder rows the runtime sends beside a sidebar
// list: one per conversation, same ID, name and type.
func finderItemsOf(chans []sidebar.RoomItem) []core.RoomFinderItem {
	items := make([]core.RoomFinderItem, len(chans))
	for i, ch := range chans {
		items[i] = core.RoomFinderItem{ID: ch.ID, Name: ch.Name, Type: ch.Type, Joined: true}
	}
	return items
}
