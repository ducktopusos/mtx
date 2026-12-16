package ui

import (
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/core"
	"mtx/internal/ui/sidebar"
)

// Ctrl+P lists the conversations the sidebar shows as unread before the
// read ones, and a muted unread room (no sidebar dot) stays in
// recency order.
func TestRoomFinderListsUnreadFirst(t *testing.T) {
	a := newTestApp(t,
		withActiveTeam("T1"),
		withRooms(
			sidebar.RoomItem{ID: "C1", Name: "alpha", Type: "room"},
			sidebar.RoomItem{ID: "C2", Name: "beta", Type: "room"},
			sidebar.RoomItem{ID: "C3", Name: "gamma", Type: "room", IsMuted: true},
			sidebar.RoomItem{ID: "C4", Name: "delta", Type: "room"},
		),
	)
	a.roomFinder.SetItems([]core.RoomFinderItem{
		{ID: "C1", Name: "alpha", Type: "room", Joined: true, LastVisited: 400},
		{ID: "C2", Name: "beta", Type: "room", Joined: true, LastVisited: 300},
		{ID: "C3", Name: "gamma", Type: "room", Joined: true, LastVisited: 200},
		{ID: "C4", Name: "delta", Type: "room", Joined: true, LastVisited: 100},
	})
	a.setReadStateReaderForTest(func() map[string]core.ReadState {
		return map[string]core.ReadState{
			"C3": {HasUnread: true},
			"C4": {HasUnread: true},
		}
	})

	pressKey(t, a, keyMod('p', tea.ModCtrl))
	if a.mode != ModeRoomFinder {
		t.Fatalf("mode = %v, want ModeRoomFinder", a.mode)
	}
	if got, want := finderIDs(a), []string{"C4", "C1", "C2", "C3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("empty query order = %v, want %v", got, want)
	}
}

func finderIDs(a *App) []string {
	var ids []string
	for _, it := range a.roomFinder.FilteredItems() {
		if !it.Synthetic {
			ids = append(ids, it.ID)
		}
	}
	return ids
}
