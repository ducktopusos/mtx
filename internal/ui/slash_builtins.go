// internal/ui/slash_builtins.go
//
// Slash built-ins mtx runs itself, because Matrix's web client handles
// them locally instead of through chat.command. Each cites the capture
// in docs/superpowers/specs/2026-10-12-slash-commands-captures/ (or the
// spec §2 table) that shows the web client's behaviour.
package ui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/chatfmt"
	"mtx/internal/core"
	"mtx/internal/ids"
	"mtx/internal/ui/roomfinder"
)

// slashAway toggles presence, as the web client's /away did twice in a
// row (presence_set_away.json, then presence.set active).
func slashAway(a *App, _ commandArgs) tea.Cmd {
	if p, _, _, _ := a.presence.Status(a.activeTeamID); p == "away" {
		a.applyPresenceAction(core.PresenceSetActive, 0)
		return nil
	}
	a.applyPresenceAction(core.PresenceSetAway, 0)
	return nil
}

// slashActive sets presence to active.
func slashActive(a *App, _ commandArgs) tea.Cmd {
	a.applyPresenceAction(core.PresenceSetActive, 0)
	return nil
}

// slashStatus handles "/status away" (captured: the web client called
// presence.set) and, by symmetry, "/status active". Bare /status and a
// custom status are not captured, so they are unsupported for now.
func slashStatus(a *App, args commandArgs) tea.Cmd {
	if len(args.Fields) == 1 {
		switch strings.ToLower(args.Fields[0]) {
		case "away":
			a.applyPresenceAction(core.PresenceSetAway, 0)
			return nil
		case "active":
			a.applyPresenceAction(core.PresenceSetActive, 0)
			return nil
		}
	}
	return slashUnsupported("/status")(a, args)
}

// slashUnsupported is a built-in the web client handles locally that mtx
// does not do yet: it says so rather than sending it to chat.command.
func slashUnsupported(name string) commandFunc {
	return func(a *App, args commandArgs) tea.Cmd {
		return a.refuseCommand(args.Origin, name+" isn't supported in mtx yet")
	}
}

// slashMute mutes the conversation the command was typed in.
func slashMute(a *App, args commandArgs) tea.Cmd { return a.setConversationMuted(args, true) }

// slashUnmute unmutes the conversation.
func slashUnmute(a *App, args commandArgs) tea.Cmd { return a.setConversationMuted(args, false) }

func (a *App) setConversationMuted(args commandArgs, muted bool) tea.Cmd {
	chID := args.Origin.roomID
	if chID == "" {
		chID = a.activeRoomID
	}
	if chID == "" {
		return a.refuseCommand(args.Origin, "No conversation to mute")
	}
	cmd := a.setMutedRoom(chID, muted)
	if cmd == nil {
		return a.refuseCommand(args.Origin, "That conversation isn't in the sidebar")
	}
	return cmd
}

func (a *App) setMutedRoom(roomID string, muted bool) tea.Cmd {
	teamID := a.activeTeamID
	prev, ok := a.sidebar.ItemMuted(roomID)
	if !ok {
		return nil
	}
	key := teamID + "\x00" + roomID
	if a.muteSnapshots == nil {
		a.muteSnapshots = map[string]bool{}
	}
	if _, pending := a.muteSeqs[key]; !pending {
		a.muteSnapshots[key] = prev
	}
	if a.muteSeqs == nil {
		a.muteSeqs = map[string]int{}
	}
	a.muteSeqs[key]++
	seq := a.muteSeqs[key]
	if !a.sidebar.SetItemMuted(roomID, muted) {
		return nil
	}
	inner := teaCmd(a.rooms.SetMuted(ids.TeamID(teamID), ids.RoomID(roomID), muted))
	if inner == nil {
		return func() tea.Msg { return RoomMutedSetMsg{TeamID: teamID, RoomID: roomID, Muted: muted, Seq: seq} }
	}
	return func() tea.Msg {
		msg, _ := inner().(RoomMutedSetMsg)
		if msg.TeamID == "" && msg.RoomID == "" && msg.Err == nil {
			msg = RoomMutedSetMsg{TeamID: teamID, RoomID: roomID, Muted: muted}
		}
		msg.Seq = seq
		return msg
	}
}

// slashLeave leaves the current room (Matrix leave). /close and /part are
// aliases.
func slashLeave(a *App, args commandArgs) tea.Cmd {
	chID := args.Origin.roomID
	if chID == "" {
		chID = a.activeRoomID
	}
	if chID == "" {
		return a.refuseCommand(args.Origin, "No room to leave")
	}
	name, _, _ := a.rooms.Lookup(ids.RoomID(chID))
	if name == "" {
		name = chID
	}
	msg := a.rooms.Leave(ids.RoomID(chID), name)
	if msg == nil {
		return a.refuseCommand(args.Origin, "/leave isn't supported")
	}
	return func() tea.Msg { return msg }
}

// slashOpen switches to a room, joining it first if needed, as the
// web client's /open did (navigation only, no chat.command). /join is
// its alias (client_app_commands.json: alias_of "/open").
//
// A mention resolves by ID against the finder's rows; one the finder does
// not hold continues as its label, like a typed name. A name resolves
// against the finder first; a name the user is not in is looked up on the
// server, since the finder holds only the user's own conversations until
// a search runs. The answer comes back as roomLookupMsg. name is the
// command as typed (/open or /join), for the usage line.
func slashOpen(name string) commandFunc {
	return func(a *App, args commandArgs) tea.Cmd {
		if strings.TrimSpace(args.Rest) == "" {
			return a.refuseCommand(args.Origin, "Usage: "+name+" #room")
		}
		room := strings.TrimPrefix(args.Fields[0], "#")
		if mentioned := chatfmt.MentionedRooms(args.Rest); len(mentioned) > 0 {
			if item, ok := a.findRoomByID(mentioned[0].ID); ok {
				return a.openRoom(roomResultOf(item))
			}
			if mentioned[0].Label != "" {
				room = mentioned[0].Label
			}
		}
		if item, ok := matchRoomByName(a.roomFinder.Items(), room); ok {
			return a.openRoom(roomResultOf(item))
		}
		rooms, teamID, origin := a.rooms, a.activeTeamID, args.Origin
		return func() tea.Msg {
			item, found := matchRoomByName(rooms.SearchRemote(room), room)
			return roomLookupMsg{teamID: teamID, origin: origin, name: room, item: item, found: found}
		}
	}
}

// roomLookupMsg is the server's answer to a /open name the finder did
// not hold. name is as the user typed it, without the "#"; teamID is the
// workspace the lookup ran in, so an answer that arrives after a switch
// is dropped; origin is where /open was typed, to give the text back when
// nothing matches.
type roomLookupMsg struct {
	teamID string
	origin commandOrigin
	name   string
	item   core.RoomFinderItem
	found  bool
}

// findRoomByID returns the finder's row for a room ID. Synthetic
// destinations never match.
func (a *App) findRoomByID(id string) (core.RoomFinderItem, bool) {
	for _, it := range a.roomFinder.Items() {
		if !it.Synthetic && it.ID == id {
			return it, true
		}
	}
	return core.RoomFinderItem{}, false
}

// matchRoomByName finds the room named name among items, joined or
// not. A leading "#" is ignored and the match is case- and
// accent-insensitive. Only rooms and private rooms match: a DM
// named the same is not a room, and synthetic destinations are never
// one.
func matchRoomByName(items []core.RoomFinderItem, name string) (core.RoomFinderItem, bool) {
	matches := core.RoomNameMatcher(name)
	for _, it := range items {
		if !it.Synthetic && matches(it.Type, it.Name) {
			return it, true
		}
	}
	return core.RoomFinderItem{}, false
}

// roomResultOf is the finder result openRoom takes for a row.
func roomResultOf(it core.RoomFinderItem) roomfinder.RoomResult {
	return roomfinder.RoomResult{ID: it.ID, Name: it.Name, Type: it.Type, Joined: it.Joined}
}

// slashMsg opens the DM with one user. The web client's /msg resolved
// the user and posted with chat.postMessage (spec §2); mtx pre-fills the
// message in the DM's composer instead of sending it (spec §3.3). The
// text is wire form, so a mention inside it shows as <@U…> in the
// composer; it still sends correctly. /dm is its alias. The toasts are
// built only on the error paths: building one sets it.
func slashMsg(name string) commandFunc {
	return func(a *App, args commandArgs) tea.Cmd {
		usage := func() tea.Cmd {
			return a.refuseCommand(args.Origin, "Usage: "+name+" @someone [message]")
		}
		if len(args.Fields) == 0 {
			return usage()
		}
		first := args.Fields[0]
		users := chatfmt.MentionedUserIDs(first)
		if len(users) != 1 || first != "<@"+users[0]+">" {
			if strings.HasPrefix(first, "@") {
				return a.refuseCommand(args.Origin, "No one called "+first)
			}
			return usage()
		}
		// One open at a time: a second would supersede the first and
		// drop its text.
		if a.openingConversation() {
			return a.refuseCommand(args.Origin, "Still opening a conversation; try again in a moment")
		}
		text := strings.TrimLeftFunc(strings.TrimPrefix(args.Rest, first), unicode.IsSpace)
		return a.openConversation([]string{users[0]}, msgPrefill{text: text, origin: args.Origin})
	}
}

// slashFav stars the conversation the command was typed in
// (stars.add, the call behind the web client's "Favourite room"). The
// sidebar row moves into the Favourites section optimistically; a refusal
// (RoomFavouriteSetMsg with Err set) moves it back.
func slashFav(a *App, args commandArgs) tea.Cmd {
	return a.setConversationFavourite(args, true)
}

// slashUnfav unfavourites it (stars.remove).
func slashUnfav(a *App, args commandArgs) tea.Cmd {
	return a.setConversationFavourite(args, false)
}

// setConversationFavourite is the body of /fav and /unfav. The
// conversation is the one the composer belongs to: a thread composer
// favourites its parent room, since Matrix stars are conversation-level.
func (a *App) setConversationFavourite(args commandArgs, favourite bool) tea.Cmd {
	chID := args.Origin.roomID
	if chID == "" {
		chID = a.activeRoomID
	}
	if chID == "" {
		return a.refuseCommand(args.Origin, "No conversation to favourite")
	}
	cmd := a.setFavouriteRoom(chID, favourite)
	if cmd == nil {
		return a.refuseCommand(args.Origin, "That conversation isn't in the sidebar")
	}
	return cmd
}

// favouriteSnapshot is a sidebar row's favourite state before an optimistic
// move, restored when Matrix refuses the change.
type favouriteSnapshot struct {
	favourite bool
	section   string
}

// setFavouriteRoom is the shared body of every path that sets a star:
// /fav, /unfav, and a click on the header glyph. It moves the sidebar
// row optimistically, updates the header glyph, and dispatches the
// SetFavourite command whose RoomFavouriteSetMsg arm reverts both on a
// refusal, restoring the row's pre-request state (not merely the
// opposite of the request) and ignoring replies a newer request
// superseded. nil means the room isn't in the sidebar (or there is
// nothing to send); the caller words its own refusal.
func (a *App) setFavouriteRoom(roomID string, favourite bool) tea.Cmd {
	// Everything below is scoped to the workspace the request runs in:
	// on a grid the same room ID exists in sibling workspaces, and a
	// reply arriving after a workspace switch must not touch the
	// workspace now on screen.
	teamID := a.activeTeamID
	key := teamID + "\x00" + roomID
	// The row's pre-request state, kept until the request settles; a
	// second request while one is pending keeps the FIRST snapshot, so
	// the restore lands on what Matrix actually held before the burst.
	if a.favouriteSnapshots == nil {
		a.favouriteSnapshots = map[string]favouriteSnapshot{}
	}
	if _, pending := a.favouriteSnapshots[key]; !pending {
		if prev, section, ok := a.sidebar.ItemFavouriteState(roomID); ok {
			a.favouriteSnapshots[key] = favouriteSnapshot{favourite: prev, section: section}
		}
	}
	if a.favouriteSeqs == nil {
		a.favouriteSeqs = map[string]int{}
	}
	a.favouriteSeqs[key]++
	seq := a.favouriteSeqs[key]

	if !a.sidebar.SetItemFavourite(roomID, favourite) {
		return nil
	}
	a.syncHeaderFavourite()
	inner := teaCmd(a.rooms.SetFavourite(ids.TeamID(teamID), ids.RoomID(roomID), favourite))
	if inner == nil {
		return nil
	}
	return func() tea.Msg {
		msg, ok := inner().(RoomFavouriteSetMsg)
		if !ok {
			return nil
		}
		msg.TeamID, msg.Seq = teamID, seq
		return msg
	}
}

// syncHeaderFavourite pushes each open window's room favourite state to that
// window's header glyph - every split, not only the focused pane, so
// two windows showing conversations whose stars differ (or changed)
// never disagree. Called wherever the active room, a sidebar item
// swap, or a favourite change can move a glyph.
func (a *App) syncHeaderFavourite() {
	for _, id := range a.wins.Leaves() {
		winChID := ""
		if id == a.focusedWin {
			winChID = a.activeRoomID
		} else if ch, ok := a.wins.Room(id); ok {
			winChID = ch.ID
		}
		if winChID == "" {
			continue
		}
		favourite, _ := a.sidebar.IsItemFavourite(winChID)
		if model := a.winModels[id]; model != nil {
			model.SetRoomFavourite(favourite)
		}
	}
}
