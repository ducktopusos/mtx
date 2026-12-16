// internal/ui/mode_workspace_search.go
//
// Workspace-search mode key handler: the ctrl+f modal.
//
// Forwards normalized keys to the searchresults overlay and
// translates its actions: Submit dispatches the server-side
// search.messages query via the SearchService, Select closes the
// modal and navigates to the chosen message via the pendingLinkNav
// mechanism (FetchAround completes off-buffer targets). Hits in
// rooms the user isn't a member of toast instead of navigating.
package ui

import (
	tea "charm.land/bubbletea/v2"

	"mtx/internal/ids"
	"mtx/internal/ui/searchresults"
)

func handleWorkspaceSearchMode(a *App, msg tea.KeyMsg) tea.Cmd {
	keyStr := normalizeFinderKey(msg)
	switch action := a.searchResults.HandleKey(keyStr); action {
	case searchresults.ActionClose:
		a.SetMode(ModeNormal)
		return nil
	case searchresults.ActionSubmit:
		// If the service never answers (e.g. the noop service returns
		// a nil msg), the modal isn't stuck: backspace drops the widget
		// back to the input state and Esc closes it.
		query := a.searchResults.Query()
		search := a.searchSvc
		return func() tea.Msg { return search.SearchWorkspace(query) }
	case searchresults.ActionSelect:
		// HandleKey only returns ActionSelect when Selected() reports a
		// hit, so ok is guaranteed here. Read it before Close resets it.
		item, _ := a.searchResults.Selected()
		a.searchResults.Close()
		a.SetMode(ModeNormal)
		if item.RoomID == a.activeRoomID {
			a.pendingLinkNav = &pendingLinkNav{Location: Location{
				TeamID:    ids.TeamID(a.activeTeamID),
				RoomID:    ids.RoomID(item.RoomID),
				MessageTS: ids.MessageTS(item.TS),
				ThreadTS:  ids.ThreadTS(item.ThreadTS),
			}}
			return a.completePendingLinkNav(a.activeRoomID, true)
		}
		// Matrix search also returns hits in public rooms the user
		// hasn't joined. A Lookup miss is the not-a-member signal at
		// this layer: navigating there would fail with not_in_room
		// and strand the user in an empty pane, so don't navigate —
		// tell them how to join instead.
		name, chType, ok := a.rooms.Lookup(ids.RoomID(item.RoomID))
		if !ok {
			chName := item.RoomName
			return func() tea.Msg {
				return ToastMsg{Text: "Not a member of #" + chName + " — join via ctrl+t to view"}
			}
		}
		a.pendingLinkNav = &pendingLinkNav{Location: Location{
			TeamID:    ids.TeamID(a.activeTeamID),
			RoomID:    ids.RoomID(item.RoomID),
			MessageTS: ids.MessageTS(item.TS),
			ThreadTS:  ids.ThreadTS(item.ThreadTS),
		}}
		return func() tea.Msg {
			return RoomSelectedMsg{ID: item.RoomID, Name: name, Type: chType}
		}
	}
	return nil
}

// searchCompletions lists what the modal offers while a modifier is
// typed: the rooms the sidebar holds for in:, and for from:, to: and
// with: everyone with a handle except hidden (deactivated) users. DMs
// are left out of in:, which wants a #name.
func (a *App) searchCompletions() ([]string, []searchresults.Person) {
	var rooms []string
	for _, ch := range a.roomPickItems {
		if ch.Name != "" && (ch.Type == "room" || ch.Type == "channel" || ch.Type == "private") {
			rooms = append(rooms, ch.Name)
		}
	}
	hidden := a.hiddenUsers()
	var people []searchresults.Person
	for id, handle := range a.userHandles {
		if handle != "" && !hidden[id] {
			people = append(people, searchresults.Person{Handle: handle, Name: a.userNames[id]})
		}
	}
	return rooms, people
}
