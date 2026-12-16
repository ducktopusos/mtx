// internal/ui/reducer_room_info.go
//
// Reducer for RoomInfoLoadedMsg, the result of the K-opened room
// info prompt's fetch (see App.openRoomInfo).
package ui

import (
	tea "charm.land/bubbletea/v2"
)

var reduceRoomInfo reducerFunc = func(a *App, msg tea.Msg) (tea.Cmd, bool) {
	m, ok := msg.(RoomInfoLoadedMsg)
	if !ok {
		return nil, false
	}
	a.applyRoomInfo(m)
	return nil, true
}
