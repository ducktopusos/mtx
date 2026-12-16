// internal/ui/open_room.go
//
// Switching to a room the user picked, shared by the room finder
// and /open.
package ui

import (
	tea "charm.land/bubbletea/v2"

	"mtx/internal/ids"
	"mtx/internal/ui/roomfinder"
)

// openRoom switches to a room the user picked. One they are in is
// selected at once; one they are not is joined first, and
// RoomJoinedMsg (reducer_rooms) folds it into the sidebar and
// selects it.
func (a *App) openRoom(r roomfinder.RoomResult) tea.Cmd {
	if r.Joined {
		// Active first: a row the sidebar hides (a deactivated peer's
		// DM, a stale one) is only shown, and so selectable, while it
		// is the active conversation. Not during an upload:
		// reduceRoomSelected refuses the switch then (and says so),
		// and the conversation on screen must stay the active row.
		if !a.compose.Uploading() && !a.threadCompose.Uploading() {
			a.sidebar.SetActiveRoomID(r.ID)
			a.sidebar.SelectByID(r.ID)
		}
		return func() tea.Msg {
			return RoomSelectedMsg{ID: r.ID, Name: r.Name, Type: r.Type}
		}
	}
	rooms := a.rooms
	id, name := ids.RoomID(r.ID), r.Name
	return func() tea.Msg {
		return rooms.Join(id, name)
	}
}
