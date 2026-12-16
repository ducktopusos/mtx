// internal_links.go
//
// Links to mtx itself: the matrix:// addresses rendered for #room
// mentions, and any other Matrix deep link a message carries
// (matrix://user opens the profile dialog, matrix://dm the DM with an
// @user mention's person). They never
// reach the OS launcher - a target mtx cannot open is refused with a
// toast - so the click behaves like an in-app navigation, not like an
// external link.
package ui

import (
	"net/url"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/ids"
	"mtx/internal/ui/roomfinder"
)

// openInternalLink handles a matrix:// link. handled is false for every
// other scheme and true for matrix:// whether or not the target opened,
// so unknown or malformed Matrix links are refused here rather than
// handed to the OS.
func (a *App) openInternalLink(raw string) (cmd tea.Cmd, handled bool) {
	// Recognize the scheme before parsing: url.Parse fails on some
	// Matrix-shaped strings (a legacy attachment's TitleLink, say), and
	// a parse failure must still refuse in-app instead of falling
	// through to the external-link confirmation.
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(raw)), "matrix:") {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return toastWithClear(a, "mtx can't open this Matrix link", 2*time.Second), true
	}
	switch strings.ToLower(u.Host) {
	case "room":
		q := u.Query()
		return a.openRoomLink(q.Get("id"), q.Get("name")), true
	case "user":
		// An app's link to a person (Jira: matrix://user?team=T&id=U).
		// The link's team is not used: on Enterprise Grid it can name
		// the org or another member workspace, and the profile is
		// fetched through the active one.
		//
		// The dialog closes to normal mode, so it opens only over a mode
		// that is fine to come back to that way: insert mode is left
		// first (as Esc does, so no focused composer is left behind),
		// and over any other mode (an app's modal, the : prompt) the
		// link is refused rather than strand what is up.
		id := u.Query().Get("id")
		if !hasProfile(id) {
			return toastWithClear(a, noProfileLinkToast, 2*time.Second), true
		}
		switch a.mode {
		case ModeNormal:
		case ModeInsert:
			a.exitInsert()
		default:
			return toastWithClear(a, "Can't open a profile from here", 2*time.Second), true
		}
		return a.openUserProfileFor(id, noProfileLinkToast), true
	case "dm":
		// An @user mention, from the link picker: open the DM with them.
		id := u.Query().Get("id")
		if !hasProfile(id) {
			return toastWithClear(a, "mtx can't open a DM with this mention", 2*time.Second), true
		}
		return a.openConversation([]string{id}, msgPrefill{stayNormal: true}), true
	default:
		return toastWithClear(a, "mtx can't open this Matrix link yet", 2*time.Second), true
	}
}

// internalLinkLabel names an internal link for display. A bare room
// mention's URL carries no label (extraction has no name map), and a
// resolved name may live only in the renderer's room-name map; a
// bare matrix://user link is named from the user-name map the same way.
func (a *App) internalLinkLabel(raw, label string) string {
	if label != "" || !strings.HasPrefix(strings.ToLower(strings.TrimSpace(raw)), "matrix:") {
		return label
	}
	u, err := url.Parse(raw)
	if err != nil {
		return label
	}
	if strings.EqualFold(u.Host, "user") || strings.EqualFold(u.Host, "dm") {
		// A bare matrix://user link draws the person's name.
		if name := a.userNames[u.Query().Get("id")]; name != "" {
			return "@" + name
		}
		return label
	}
	if !strings.EqualFold(u.Host, "room") {
		return label
	}
	q := u.Query()
	name := q.Get("name")
	if name == "" {
		name = a.roomNames[q.Get("id")]
	}
	if name == "" {
		return label
	}
	return "#" + name
}

// openRoomLink opens roomID in the active workspace, joining it
// when the user is not a member. name is the mention's label, used when
// the room is not in the local store (joining needs a name to show).
func (a *App) openRoomLink(roomID, name string) tea.Cmd {
	if roomID == "" {
		return toastWithClear(a, "This room link has no room", 2*time.Second)
	}
	// The finder knows membership; Lookup alone does not (it also holds
	// browseable rooms the user has not joined).
	if it, ok := a.findRoomByID(roomID); ok {
		if it.Name != "" {
			name = it.Name
		}
		chType := it.Type
		if chType == "" {
			chType = "room"
		}
		return a.openRoom(roomfinder.RoomResult{
			ID: roomID, Name: name, Type: chType, Joined: it.Joined,
		})
	}
	if local, chType, ok := a.rooms.Lookup(ids.RoomID(roomID)); ok {
		if local != "" {
			name = local
		}
		if chType == "" {
			chType = "room"
		}
		// Known to the workspace but not in the finder: membership is
		// unknown here, so let the join path decide. conversations.join
		// succeeds for a room the user is already in.
		return a.openRoom(roomfinder.RoomResult{
			ID: roomID, Name: name, Type: chType,
		})
	}
	if name == "" || name == "unknown" {
		// A resolved bare mention (<#C9>) carries its name in the
		// renderer's map, not in the extracted URL; the keyboard path
		// still needs it to join.
		if resolved := a.roomNames[roomID]; resolved != "" {
			name = resolved
		}
	}
	if name == "" || name == "unknown" {
		// Without a name there is nothing to show while joining (and
		// the mention itself was never resolved).
		return toastWithClear(a, "That room isn't in this workspace", 2*time.Second)
	}
	return a.openRoom(roomfinder.RoomResult{
		ID: roomID, Name: name, Type: "room",
	})
}
