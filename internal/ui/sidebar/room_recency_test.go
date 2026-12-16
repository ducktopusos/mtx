package sidebar

import (
	"strings"
	"testing"

	"mtx/internal/core"
)

func roomRecencyModel() Model {
	m := New([]RoomItem{
		{ID: "C-alpha", Name: "alpha", Type: "room"},
		{ID: "C-bravo", Name: "bravo", Type: "private"},
		{ID: "C-charlie", Name: "charlie", Type: "room"},
		{ID: "C-delta", Name: "delta", Type: "room"},
		{ID: "D-zulu", Name: "Zulu", Type: "dm"},
		{ID: "D-yankee", Name: "Yankee", Type: "dm"},
	})
	m.SetReadStateReader(func() map[string]core.ReadState {
		return map[string]core.ReadState{
			"C-alpha":   {LastReadTS: "100.000000"},
			"C-bravo":   {LastReadTS: "200.000000", LatestTS: "300.000000"},
			"C-charlie": {LastReadTS: "250.000000", HasUnread: true},
			"D-zulu":    {LastReadTS: "900.000000"},
		}
	})
	return m
}

func roomNames(m Model) []string {
	var out []string
	for _, item := range m.VisibleItems() {
		if isRoomRow(item) {
			out = append(out, item.Name)
		}
	}
	return out
}

func TestSortRoomsByRecency(t *testing.T) {
	m := roomRecencyModel()
	m.SetRoomSort(true, false)
	// bravo's newest message beats charlie's read mark, then alpha;
	// delta has no read state, so it goes last. charlie's unread does
	// not count without boostUnreads.
	if got := strings.Join(roomNames(m), ","); got != "bravo,charlie,alpha,delta" {
		t.Errorf("room order = %q, want recent then unreadable", got)
	}
	// DMs keep their own setting, alphabetical here.
	if got := strings.Join(dmNames(m), ","); got != "Yankee,Zulu" {
		t.Errorf("DM order = %q, want alphabetical", got)
	}
}

func TestSortRoomsBoostUnreads(t *testing.T) {
	m := roomRecencyModel()
	m.SetRoomSort(true, true)
	if got := strings.Join(roomNames(m), ","); got != "charlie,bravo,alpha,delta" {
		t.Errorf("room order = %q, want unread first then recent", got)
	}
}

func TestSortRoomsOffIsAlphabetical(t *testing.T) {
	m := roomRecencyModel()
	m.SetRoomSort(true, true)
	m.SetRoomSort(false, true)
	if got := strings.Join(roomNames(m), ","); got != "alpha,bravo,charlie,delta" {
		t.Errorf("room order = %q, want alphabetical", got)
	}
}

// A read mark reorders rooms on Invalidate, as it does DMs.
func TestSortRoomsFollowsReadState(t *testing.T) {
	m := roomRecencyModel()
	m.SetRoomSort(true, false)
	m.SetReadStateReader(func() map[string]core.ReadState {
		return map[string]core.ReadState{
			"C-alpha": {LastReadTS: "999.000000"},
		}
	})
	m.Invalidate()
	if got := roomNames(m)[0]; got != "alpha" {
		t.Errorf("first room = %q, want alpha after its read mark", got)
	}
}

// Pinned rooms (RoomOrder > 0) keep their configured place.
func TestSortRoomsKeepsPinned(t *testing.T) {
	m := roomRecencyModel()
	items := m.Items()
	for i := range items {
		if items[i].ID == "C-delta" {
			items[i].RoomOrder = 1
		}
	}
	m.SetItems(items)
	m.SetRoomSort(true, false)
	if got := strings.Join(roomNames(m), ","); got != "delta,bravo,charlie,alpha" {
		t.Errorf("room order = %q, want pinned delta first", got)
	}
}
