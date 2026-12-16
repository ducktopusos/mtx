// internal/ui/location.go
//
// Location is the shared address type for navigable positions in a
// workspace: the currency of the navigation history, permalink jumps,
// and vim-style marks. It is deliberately the same shape as
// matrixurl.Permalink (internal/matrixurl/matrixurl.go) with the
// workspace subdomain replaced by the team ID, because the team ID is
// what workspaceContext and every cache table key on.
package ui

import "mtx/internal/ids"

// Location identifies a workspace, a room, and optionally a message
// within that room and a thread the message belongs to. A location
// that names only a room remains valid and means "the room, at
// its default position".
type Location struct {
	// TeamID is the workspace the location belongs to. Every recorded
	// location carries it; jump paths assert it matches the active
	// workspace and refuse otherwise.
	TeamID ids.TeamID
	// RoomID is the room the location is in.
	RoomID ids.RoomID
	// MessageTS is the target message timestamp; empty when the
	// location names only a room.
	MessageTS ids.MessageTS
	// ThreadTS is the thread parent ts when the location names a
	// reply inside a thread; empty for room-level locations. A
	// non-empty ThreadTS means "open the thread panel instead of
	// selecting".
	ThreadTS ids.ThreadTS
}

// currentLocation snapshots the message the user is looking at right
// now: the thread panel's selected reply when the thread panel is
// focused; in the Threads view, the parent of the selected thread; and
// otherwise the messages pane's selection. In the Activity view nothing
// is named: the messages pane is hidden behind the list there. ok=false
// when there is nothing to name.
func (a *App) currentLocation() (Location, bool) {
	if a.focusedPanel != PanelThread {
		switch a.view {
		case ViewThreads:
			// The messages pane behind the list still holds the last
			// room, so reading it would name a message the user
			// cannot see.
			s, ok := a.threadsView.SelectedSummary()
			if !ok {
				return Location{}, false
			}
			return Location{
				TeamID:    ids.TeamID(a.activeTeamID),
				RoomID:    ids.RoomID(s.RoomID),
				MessageTS: ids.MessageTS(s.ThreadTS),
				ThreadTS:  ids.ThreadTS(s.ThreadTS),
			}, true
		case ViewDrafts:
			i, ok := a.draftsView.Selected()
			if !ok || i >= len(a.draftListItems) || a.draftListItems[i].Key.RoomID == "" {
				return Location{}, false
			}
			d := a.draftListItems[i]
			loc := Location{TeamID: ids.TeamID(d.Key.TeamID), RoomID: ids.RoomID(d.Key.RoomID)}
			if d.Key.ThreadTS != "" {
				loc.MessageTS = ids.MessageTS(d.Key.ThreadTS)
				loc.ThreadTS = ids.ThreadTS(d.Key.ThreadTS)
			}
			return loc, true
		case ViewActivity:
			return Location{}, false
		}
		return a.roomPaneLocation()
	}
	if a.threadPanel.SelectedReply() == nil {
		return Location{}, false
	}
	return a.threadPanelLocation(), true
}

// threadPanelLocation names the open thread whatever has focus: its
// selected reply, or the parent when no reply is selected.
func (a *App) threadPanelLocation() Location {
	// The thread's own room, NOT activeRoomID. In the Threads
	// view the panel shows a thread from any room while
	// activeRoomID still names whichever room was last
	// opened, so recording the active room here stored a thread
	// ts against a room that has no such thread — the jump then
	// opened an empty panel reading "0 replies".
	roomID := a.threadPanel.RoomID()
	if roomID == "" {
		roomID = a.activeRoomID
	}
	threadTS := a.threadPanel.ThreadTS()
	ts := threadTS
	if reply := a.threadPanel.SelectedReply(); reply != nil {
		ts = reply.TS
	}
	return Location{
		TeamID:    ids.TeamID(a.activeTeamID),
		RoomID:    ids.RoomID(roomID),
		MessageTS: ids.MessageTS(ts),
		ThreadTS:  ids.ThreadTS(threadTS),
	}
}

// roomPaneLocation names the messages pane's selection in the
// active room.
func (a *App) roomPaneLocation() (Location, bool) {
	msg, ok := a.messagepane.SelectedMessage()
	if !ok {
		return Location{}, false
	}
	return Location{
		TeamID:    ids.TeamID(a.activeTeamID),
		RoomID:    ids.RoomID(a.activeRoomID),
		MessageTS: ids.MessageTS(msg.TS),
	}, true
}

// departurePosition is what a mark jump or a back-jump leaves, for the
// back-jump slot: what the user is looking at. In the Threads view that
// is the selected thread (currentLocation), not the hidden room pane
// behind the list that currentPosition reads for history. Where nothing
// on screen is selected it falls back to currentPosition.
func (a *App) departurePosition() Location {
	if loc, ok := a.currentLocation(); ok {
		return loc
	}
	return a.currentPosition()
}

// currentPosition returns the user's current position as a Location,
// falling back to a room-only location when no message is selected.
// The fallback carries just the workspace and room so a
// position-less departure still degrades cleanly instead of being
// dropped. It is what history records for the active room, so
// outside the thread panel it reads the messages pane even from the
// Threads and Activity views: that pane still holds the active
// room's position, which is where walking back should return.
func (a *App) currentPosition() Location {
	var (
		loc Location
		ok  bool
	)
	if a.focusedPanel == PanelThread {
		loc, ok = a.currentLocation()
	} else {
		loc, ok = a.roomPaneLocation()
	}
	if ok {
		return loc
	}
	return Location{
		TeamID: ids.TeamID(a.activeTeamID),
		RoomID: ids.RoomID(a.activeRoomID),
	}
}
