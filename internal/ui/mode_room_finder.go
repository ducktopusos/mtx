// internal/ui/mode_room_finder.go
//
// Room-finder mode key handler (Phase 5h).
//
// Forwards normalised keys to the room-finder overlay. On a
// result:
//   - Synthetic "threads" destination -> activate the threads
//     view (ThreadsViewActivatedMsg).
//   - Synthetic "drafts" destination -> activate the drafts
//     view (DraftsViewActivatedMsg).
//   - Already-joined room -> select it (RoomSelectedMsg).
//   - Not yet joined -> fire a Join via the rooms service;
//     RoomJoinedMsg (reducer_rooms) folds it into the
//     sidebar and dispatches the RoomSelectedMsg.
package ui

import (
	tea "charm.land/bubbletea/v2"
)

func handleRoomFinderMode(a *App, msg tea.KeyMsg) tea.Cmd {
	// Map tea.KeyMsg to string for the finder.
	before := a.roomFinder.Query()
	result := a.roomFinder.HandleKey(normalizeFinderKey(msg))
	if result != nil {
		if a.pendingForward != nil {
			return a.forwardToRoom(*result)
		}
		a.roomFinder.Close()
		a.SetMode(ModeNormal)
		// Synthetic destinations live alongside rooms in the finder.
		if result.Type == "threads" {
			return func() tea.Msg { return ThreadsViewActivatedMsg{} }
		}
		if result.Type == "drafts" {
			return nil
		}
		return a.openRoom(*result)
	}

	// Check if finder closed itself (Esc).
	if !a.roomFinder.IsVisible() {
		a.SetMode(ModeNormal)
		return nil
	}

	// The local filter has already run inside HandleKey, so the list
	// on screen is up to date before anything touches the network.
	// Only the server query is deferred.
	if after := a.roomFinder.Query(); after != before && a.pendingForward == nil {
		return a.scheduleRoomSearch(after)
	}
	return nil
}
