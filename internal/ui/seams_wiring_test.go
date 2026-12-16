package ui

import (
	"os"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/cache"
	"mtx/internal/core"
	"mtx/internal/export"
	"mtx/internal/ids"
)

// How seams_test.go installs each collaborator on the App. The scenarios
// there must not change when the wiring does; this file is the only one
// that should.

func wireStatusSetter(a *App, fn func(action core.PresenceAction, mins int)) {
	a.SetPresenceService(core.NewPresenceService(fn, nil, nil, nil))
}

func wireTypingSender(a *App, fn func(roomID string)) {
	a.SetPresenceService(core.NewPresenceService(nil, fn, nil, nil))
}

func wireThemeSaver(a *App, fn func(teamID, name string, scope core.ThemeScope)) {
	a.SetSettingsService(core.NewSettingsService(fn, nil))
}

func wireWidthSaver(a *App, fn func(width int)) {
	a.SetSettingsService(core.NewSettingsService(nil, fn))
}

func wireUploader(a *App, fn func(roomID, threadTS, caption string, atts []core.PendingAttachment) tea.Cmd) {
	a.SetFileService(core.NewFileService(func(roomID, threadTS, caption string, atts []core.PendingAttachment) core.Cmd {
		return coreCmd(fn(roomID, threadTS, caption, atts))
	}, nil))
}

func wireWorkspaceSwitcher(a *App, fn func(teamID string) tea.Msg) {
	a.SetWorkspaceService(core.NewWorkspaceService(func(teamID string) core.Msg { return fn(teamID) }))
}

func wireUnreadReaders(a *App, rooms func() map[string]cache.ReadState, workspaces func() []string) {
	a.SetUnreadService(core.NewUnreadService(rooms, workspaces))
}

func wireStatusReporter(a *App, fn func(unread, otherUnread, mentions int, workspace, title string)) {
	a.setDesktopForTest(func(d *core.DesktopServiceFuncs) { d.ReportStatus = fn })
}

func wireAvatars(a *App, fn func(userID string) string) {
	a.SetAvatarService(core.NewAvatarService(fn, nil))
}

// wireClipboard makes the clipboard hold text and/or PNG bytes.
func wireClipboard(a *App, text string, png []byte) {
	a.SetClipboardAvailable(true)
	a.setDesktopForTest(func(d *core.DesktopServiceFuncs) {
		d.ReadClipboard = func(f core.ClipboardFormat) []byte {
			if f == core.ClipboardImage {
				return png
			}
			return []byte(text)
		}
	})
}

// wireFilesystem gives the App the real filesystem for paste-a-path.
func wireFilesystem(a *App) {
	a.setDesktopForTest(func(d *core.DesktopServiceFuncs) { d.Stat = os.Stat })
}

// wireThreadExport gives the App the real thread exporter.
func wireThreadExport(a *App) {
	a.setDesktopForTest(func(d *core.DesktopServiceFuncs) { d.SaveThread = export.SaveThread })
}

// wireEditor gives the App the real external-editor plumbing, launching
// argv. nil leaves the editor unconfigured.
func wireEditor(a *App, argv []string) {
	a.SetComposeEditor(argv)
	a.setEditorForTest()
}

func wireRoomFetch(a *App, fn func(roomID ids.RoomID, roomName string) tea.Msg) {
	a.SetRoomService(core.NewRoomService(core.RoomServiceFuncs{
		Fetch: func(ch ids.RoomID, name string) core.Msg { return fn(ch, name) },
	}))
}

func wireOpenConversation(a *App, fn func(userIDs []string, requestID uint64) tea.Cmd) {
	a.SetRoomService(core.NewRoomService(core.RoomServiceFuncs{
		OpenConversation: func(userIDs []string, requestID uint64) core.Cmd { return coreCmd(fn(userIDs, requestID)) },
	}))
}

func wireMessageSend(a *App, fn func(roomID ids.RoomID, text string) tea.Msg) {
	a.SetMessageService(core.NewMessageService(core.MessageServiceFuncs{
		Send: func(ch ids.RoomID, text string) core.Msg { return fn(ch, text) },
	}))
}

func wireThreadMark(a *App, fn func(roomID ids.RoomID, threadTS ids.ThreadTS, ts ids.MessageTS) tea.Cmd) {
	a.SetThreadService(core.NewThreadService(core.ThreadServiceFuncs{
		Mark: func(ch ids.RoomID, thread ids.ThreadTS, ts ids.MessageTS) core.Cmd {
			return coreCmd(fn(ch, thread, ts))
		},
	}))
}
