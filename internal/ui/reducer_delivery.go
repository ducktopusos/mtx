// internal/ui/reducer_delivery.go
//
// Delivery-status reducer for App.Update.
//
//	MessageDeliveryMsg - a new status for one own message.
//	MessagesReadMsg    - a recipient read the room through a message.
//
// Like reactions, these annotate messages in place: every window
// showing the room, and the thread panel when its thread is in it.
package ui

import tea "charm.land/bubbletea/v2"

var reduceDelivery reducerFunc = func(a *App, msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case MessageDeliveryMsg:
		for _, mm := range a.modelsForRoom(m.RoomID) {
			mm.SetDelivery(m.TS, m.Delivery)
		}
		if a.threadPanel.RoomID() == m.RoomID {
			a.threadPanel.SetDelivery(m.TS, m.Delivery)
		}
		return nil, true

	case MessagesReadMsg:
		for _, mm := range a.modelsForRoom(m.RoomID) {
			mm.MarkReadThrough(m.ThroughTS)
		}
		if a.threadPanel.RoomID() == m.RoomID {
			a.threadPanel.MarkReadThrough(m.ThroughTS)
		}
		return nil, true
	}
	return nil, false
}
