// internal/ui/read_only.go
//
// Reactive gating for conversations Matrix treats as read-only for the
// user. The app-home probe only covers app DMs; any other read-only
// conversation shows up as a send failing with
// restricted_action_read_only (and suffixes such as _room). The first
// such failure marks the room for the session, so its composer stays
// disabled, including when the user switches away and back.
package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/debuglog"
)

const (
	readOnlyToast      = "This conversation is read-only"
	deactivatedToast   = "You can't send messages to a deactivated account"
	appUnsendableToast = "You can't send messages to this app"
)

// isReadOnlySendError reports whether a send failure reason is Matrix
// refusing the post because the conversation is read-only for the user.
func isReadOnlySendError(reason string) bool {
	return strings.Contains(reason, "restricted_action_read_only")
}

// setComposeDisabled sets composeDisabled, logging every change.
func (a *App) setComposeDisabled(v bool, why string) {
	if a.composeDisabled != v {
		debuglog.General("compose: composeDisabled %v -> %v room=%s why=%s",
			a.composeDisabled, v, a.activeRoomID, why)
	}
	a.composeDisabled = v
}

// sendBlockedReason is why the conversation takes no messages from the
// user, as the toast says it, or "" when it does: a failed send marked
// it read-only, it is a DM with a deactivated account, or the app-home
// probe found the app unsendable.
func (a *App) sendBlockedReason(roomID string) string {
	switch {
	case a.readOnlyRooms[roomID]:
		return readOnlyToast
	case a.peerDeactivated(roomID):
		return deactivatedToast
	case a.unsendableRooms[roomID]:
		return appUnsendableToast
	}
	return ""
}

// syncComposeDisabled points composeDisabled at the active room's
// sendBlockedReason.
func (a *App) syncComposeDisabled(why string) {
	a.setComposeDisabled(a.sendBlockedReason(a.activeRoomID) != "", why)
}

// composeBlockedText is the toast for a refused compose attempt on the
// active room.
func (a *App) composeBlockedText() string {
	if r := a.sendBlockedReason(a.activeRoomID); r != "" {
		return r
	}
	return appUnsendableToast
}

// dropInsertIfComposeDisabled takes the user out of insert mode on the
// room composer when it has just become disabled (the probe and send
// failures are async), so the hidden composer stops taking input.
func (a *App) dropInsertIfComposeDisabled() tea.Cmd {
	if a.composeDisabled && a.mode.composing() && !a.editing.IsActive() &&
		!(a.focusedPanel == PanelThread && a.threadVisible) {
		a.SetMode(ModeNormal)
		a.compose.Blur()
		a.focusedPanel = PanelMessages
		return toastWithClear(a, a.composeBlockedText(), 2*time.Second)
	}
	return nil
}

// sendFailedCmd handles a failed chat.postMessage for chID. A
// read-only refusal marks the room and returns the read-only toast;
// any other reason returns nil so the caller shows the generic failure.
func (a *App) sendFailedCmd(chID, reason string) tea.Cmd {
	debuglog.General("compose: send failed room=%s error=%q", chID, reason)
	if !isReadOnlySendError(reason) {
		return nil
	}
	if a.readOnlyRooms == nil {
		a.readOnlyRooms = map[string]bool{}
	}
	a.readOnlyRooms[chID] = true
	debuglog.General("compose: room marked read-only room=%s", chID)
	if chID == a.activeRoomID {
		a.setComposeDisabled(true, "send_failed_read_only")
		if cmd := a.dropInsertIfComposeDisabled(); cmd != nil {
			return cmd
		}
	}
	return toastWithClear(a, readOnlyToast, 3*time.Second)
}
