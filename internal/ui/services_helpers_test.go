// internal/ui/services_helpers_test.go
//
// Test-only helper methods on App that wire single service-method
// closures. The production surface takes a full XxxServiceFuncs
// bundle; most tests only need one closure, and these helpers
// preserve the original per-method SetXxx call style without
// polluting the production API.
//
// For services where tests routinely chain multiple SetXxx calls
// (notably RoomService — many tests wire ReadCache + SyncedAt +
// Fetch + MarkRead together), the helpers remember the closures each
// App was last wired with, so each helper call preserves previously-set
// funcs.
//
// File name ends in _test.go so these are invisible outside the test
// binary.
package ui

import (
	"context"
	"os"
	"sync"

	tea "charm.land/bubbletea/v2"
	"golang.design/x/clipboard"

	"mtx/internal/core"
	"mtx/internal/core/blocks"
	"mtx/internal/editor"
	"mtx/internal/ids"
)

func (a *App) setThreadFetcherForTest(fn core.ThreadFetchFunc) {
	a.SetThreadService(core.NewThreadService(core.ThreadServiceFuncs{Fetch: fn}))
}

func (a *App) setThreadsListFetcherForTest(fn core.ThreadsListFetchFunc) {
	a.SetThreadService(core.NewThreadService(core.ThreadServiceFuncs{ListFetch: fn}))
}

func (a *App) setPermalinkFetcherForTest(fn core.PermalinkFetchFunc) {
	a.SetMessageService(core.NewMessageService(core.MessageServiceFuncs{Permalink: fn}))
}

var (
	roomFuncsMu sync.Mutex
	roomFuncs   = map[*App]core.RoomServiceFuncs{}
)

// setRoomFuncsForTest installs a RoomService built from fns and
// remembers fns, so the per-method helpers below can add one closure at
// a time without dropping the others.
func setRoomFuncsForTest(a *App, fns core.RoomServiceFuncs) {
	roomFuncsMu.Lock()
	roomFuncs[a] = fns
	roomFuncsMu.Unlock()
	a.SetRoomService(core.NewRoomService(fns))
}

// roomFuncsForTest returns the closures a's RoomService was last
// built from via setRoomFuncsForTest.
func roomFuncsForTest(a *App) core.RoomServiceFuncs {
	roomFuncsMu.Lock()
	defer roomFuncsMu.Unlock()
	return roomFuncs[a]
}

func (a *App) setRoomFetcherForTest(fn core.RoomFetchFunc) {
	fns := roomFuncsForTest(a)
	fns.Fetch = fn
	setRoomFuncsForTest(a, fns)
}

func (a *App) setRoomReadMarkerForTest(fn func(roomID ids.RoomID, ts ids.MessageTS) core.Msg) {
	fns := roomFuncsForTest(a)
	fns.MarkRead = fn
	setRoomFuncsForTest(a, fns)
}

func (a *App) setRoomCacheReaderForTest(fn core.RoomCacheReadFunc) {
	fns := roomFuncsForTest(a)
	fns.ReadCache = fn
	setRoomFuncsForTest(a, fns)
}

func (a *App) setRoomSyncedAtReaderForTest(fn func(roomID ids.RoomID) int64) {
	fns := roomFuncsForTest(a)
	fns.SyncedAt = fn
	setRoomFuncsForTest(a, fns)
}

func (a *App) setOlderMessagesFetcherForTest(fn core.OlderMessagesFetchFunc) {
	fns := roomFuncsForTest(a)
	fns.FetchOlder = fn
	setRoomFuncsForTest(a, fns)
}

func setRoomFetchAroundForTest(a *App, fn func(roomID ids.RoomID, ts ids.MessageTS) core.Msg) {
	fns := roomFuncsForTest(a)
	fns.FetchAround = fn
	setRoomFuncsForTest(a, fns)
}

func (a *App) setRoomLookupFuncForTest(fn core.RoomLookupFunc) {
	fns := roomFuncsForTest(a)
	fns.Lookup = fn
	setRoomFuncsForTest(a, fns)
}

func (a *App) setRoomVisitRecorderForTest(fn core.RoomVisitRecorder) {
	fns := roomFuncsForTest(a)
	fns.RecordVisit = fn
	setRoomFuncsForTest(a, fns)
}

func (a *App) setRoomMembershipFetcherForTest(fn func(roomID ids.RoomID)) {
	fns := roomFuncsForTest(a)
	fns.MembershipFetch = fn
	setRoomFuncsForTest(a, fns)
}

// wiring holds the closures a test App's single-closure-built services
// were given, so helpers for sibling methods don't drop each other.
type wiring struct {
	upload           func(roomID, threadTS, caption string, attachments []core.PendingAttachment) core.Cmd
	desktop          core.DesktopServiceFuncs
	saveTheme        func(teamID, name string, scope core.ThemeScope)
	saveSidebarWidth func(width int)
	readStates       func() map[string]core.ReadState
	unreadWorkspaces func() []string
}

var (
	wiringsMu sync.Mutex
	wirings   = map[*App]*wiring{}
)

// rewire applies change to a's recorded closures and returns a copy.
func rewire(a *App, change func(w *wiring)) wiring {
	wiringsMu.Lock()
	defer wiringsMu.Unlock()
	w := wirings[a]
	if w == nil {
		w = &wiring{}
		wirings[a] = w
	}
	change(w)
	return *w
}

// coreCmd is teaCmd in reverse, for tests written against tea.Cmd.
func coreCmd(c tea.Cmd) core.Cmd {
	if c == nil {
		return nil
	}
	return func() core.Msg { return c() }
}

func (a *App) setUploaderForTest(fn func(roomID, threadTS, caption string, attachments []core.PendingAttachment) tea.Cmd) {
	w := rewire(a, func(w *wiring) {
		w.upload = func(roomID, threadTS, caption string, attachments []core.PendingAttachment) core.Cmd {
			return coreCmd(fn(roomID, threadTS, caption, attachments))
		}
	})
	a.SetFileService(core.NewFileService(w.upload, nil))
}

func (a *App) setDesktopForTest(change func(d *core.DesktopServiceFuncs)) {
	w := rewire(a, func(w *wiring) { change(&w.desktop) })
	a.SetDesktopService(core.NewDesktopService(w.desktop))
}

// setClipboardReaderForTest keeps the x/clipboard-shaped fakes tests
// were written with.
func (a *App) setClipboardReaderForTest(fn func(format clipboard.Format) []byte) {
	a.setDesktopForTest(func(d *core.DesktopServiceFuncs) {
		d.ReadClipboard = func(f core.ClipboardFormat) []byte {
			if f == core.ClipboardImage {
				return fn(clipboard.FmtImage)
			}
			return fn(clipboard.FmtText)
		}
	})
}

// setFilesystemForTest lets paste-a-path see real files.
func (a *App) setFilesystemForTest() {
	a.setDesktopForTest(func(d *core.DesktopServiceFuncs) { d.Stat = os.Stat })
}

// setEditorForTest gives Ctrl+E the real temp file and editor process.
func (a *App) setEditorForTest() {
	a.SetEditorService(core.NewEditorService(editor.WriteDraft, editor.Edit, editor.TakeDraft))
}

func (a *App) setStatusReporterForTest(fn func(unread, otherUnread, mentions int, workspace, title string)) {
	a.setDesktopForTest(func(d *core.DesktopServiceFuncs) { d.ReportStatus = fn })
}

func (a *App) setStatusSetterForTest(fn func(action core.PresenceAction, snoozeMinutes int)) {
	a.SetPresenceService(core.NewPresenceService(fn, nil, nil, nil))
}

func (a *App) setThemeSaverForTest(fn func(teamID, name string, scope core.ThemeScope)) {
	w := rewire(a, func(w *wiring) { w.saveTheme = fn })
	a.SetSettingsService(core.NewSettingsService(w.saveTheme, w.saveSidebarWidth))
}

func (a *App) setWidthSaverForTest(fn func(width int)) {
	w := rewire(a, func(w *wiring) { w.saveSidebarWidth = fn })
	a.SetSettingsService(core.NewSettingsService(w.saveTheme, w.saveSidebarWidth))
}

func (a *App) setReadStateReaderForTest(fn func() map[string]core.ReadState) {
	w := rewire(a, func(w *wiring) { w.readStates = fn })
	a.SetUnreadService(core.NewUnreadService(w.readStates, w.unreadWorkspaces))
}

func (a *App) setWorkspaceUnreadReaderForTest(fn func() []string) {
	w := rewire(a, func(w *wiring) { w.unreadWorkspaces = fn })
	a.SetUnreadService(core.NewUnreadService(w.readStates, w.unreadWorkspaces))
}

func (a *App) setWorkspaceSwitcherForTest(fn func(teamID string) tea.Msg) {
	a.SetWorkspaceService(core.NewWorkspaceService(func(teamID string) core.Msg { return fn(teamID) }))
}

// setProfileFetcherForTest wires a ProfileService built from fn, for
// the K-opened user-profile dialog.
func (a *App) setProfileFetcherForTest(fn func(ctx context.Context, teamID, userID string) (core.UserProfile, error)) {
	a.SetProfileService(core.NewProfileService(core.ProfileServiceFuncs{Profile: fn}))
}

// setAttachmentRemoverForTest wires a MessageService whose only function
// is chat.deleteAttachment's.
func (a *App) setAttachmentRemoverForTest(fn core.MessageRemoveAttachmentFunc) {
	a.SetMessageService(core.NewMessageService(core.MessageServiceFuncs{RemoveAttachment: fn}))
}

func (a *App) setInteractionPressForTest(fn func(ids.RoomID, ids.MessageTS, int, string, string, blocks.LegacyAction, bool) error) {
	a.SetInteractionService(core.NewInteractionService(core.InteractionServiceFuncs{PressAttachmentAction: fn}))
}

func (a *App) setCommandRunnerForTest(fn func(string, ids.RoomID, ids.ThreadTS, string, string) error) {
	a.SetCommandService(core.NewCommandService(core.CommandServiceFuncs{Run: fn}))
}

func (a *App) setDraftServiceForTest(fns core.DraftServiceFuncs) {
	a.SetDraftService(core.NewDraftService(fns))
}
