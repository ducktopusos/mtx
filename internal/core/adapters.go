// Adapters, constructors, and closure-bundle types backing the ports
// declared in ports.go. Implementations are wired by cmd/mtx.
//
// Each port can be built from plain closures with its NewXxxService
// constructor; nil closures generally make methods no-op returning the
// zero value, which is how tests fake a single method. Exceptions such as
// MessageService.Forward return an unsupported error.
//
// Constructor shape:
//   - Services with ≤4 methods take positional func args
//     (NewReactionService(add, remove, loadFrecent, recordFrecent)).
//   - Services with ≥5 methods take a struct of named funcs
//     (NewThreadService(ThreadServiceFuncs{Fetch: fn, Mark: fn, ...})).
package core

import (
	"context"
	"errors"
	"io/fs"
	"time"

	"mtx/internal/core/blocks"
	"mtx/internal/ids"
)

// NewReactionService builds a ReactionService from individual
// function closures. Any function may be nil; the resulting service
// no-ops that operation and returns the zero value for read paths.
// Used by both cmd/mtx/main.go (production wiring) and tests (fake
// closures).
func NewReactionService(
	add ReactionAddFunc,
	remove ReactionRemoveFunc,
	loadFrecent FrecentLoadFunc,
	recordFrecent FrecentRecordFunc,
) ReactionService {
	return reactionAdapter{
		add:           add,
		remove:        remove,
		loadFrecent:   loadFrecent,
		recordFrecent: recordFrecent,
	}
}

type reactionAdapter struct {
	add           ReactionAddFunc
	remove        ReactionRemoveFunc
	loadFrecent   FrecentLoadFunc
	recordFrecent FrecentRecordFunc
}

func (r reactionAdapter) Add(roomID ids.RoomID, messageTS ids.MessageTS, emoji string) error {
	if r.add == nil {
		return nil
	}
	return r.add(roomID, messageTS, emoji)
}

func (r reactionAdapter) Remove(roomID ids.RoomID, messageTS ids.MessageTS, emoji string) error {
	if r.remove == nil {
		return nil
	}
	return r.remove(roomID, messageTS, emoji)
}

func (r reactionAdapter) LoadFrecent(limit int) []EmojiEntry {
	if r.loadFrecent == nil {
		return nil
	}
	return r.loadFrecent(limit)
}

func (r reactionAdapter) RecordFrecent(emoji string) {
	if r.recordFrecent == nil {
		return
	}
	r.recordFrecent(emoji)
}

// InteractionServiceFuncs bundles the closures behind an InteractionService.
// A nil func makes its method return errors.ErrUnsupported.
type InteractionServiceFuncs struct {
	PressAttachmentAction func(roomID ids.RoomID, messageTS ids.MessageTS,
		attachmentID int, callbackID, serviceID string, action blocks.LegacyAction, ephemeral bool) error
	PressBlockAction func(teamID string, roomID ids.RoomID, messageTS ids.MessageTS, serviceID, blockID string, action blocks.ActionElement) error
}

// NewInteractionService builds an InteractionService from fns. Used by
// cmd/mtx/main.go (production wiring) and tests.
func NewInteractionService(fns InteractionServiceFuncs) InteractionService {
	return interactionAdapter{fns: fns}
}

type interactionAdapter struct{ fns InteractionServiceFuncs }

func (i interactionAdapter) PressAttachmentAction(roomID ids.RoomID, messageTS ids.MessageTS,
	attachmentID int, callbackID, serviceID string, action blocks.LegacyAction, ephemeral bool) error {
	if i.fns.PressAttachmentAction == nil {
		return errors.ErrUnsupported
	}
	return i.fns.PressAttachmentAction(roomID, messageTS, attachmentID, callbackID, serviceID, action, ephemeral)
}

func (i interactionAdapter) PressBlockAction(teamID string, roomID ids.RoomID, messageTS ids.MessageTS,
	serviceID, blockID string, action blocks.ActionElement) error {
	if i.fns.PressBlockAction == nil {
		return errors.ErrUnsupported
	}
	return i.fns.PressBlockAction(teamID, roomID, messageTS, serviceID, blockID, action)
}

// CommandServiceFuncs bundles the closures behind a CommandService. A nil
// Run makes Run return errors.ErrUnsupported. A nil List makes List
// return nil.
type CommandServiceFuncs struct {
	Run  func(teamID string, roomID ids.RoomID, threadTS ids.ThreadTS, command, args string) error
	List func() []SlashCommand
}

// NewCommandService builds a CommandService from fns. Used by
// cmd/mtx/main.go (production wiring) and tests.
func NewCommandService(fns CommandServiceFuncs) CommandService {
	return commandAdapter{fns: fns}
}

type commandAdapter struct{ fns CommandServiceFuncs }

func (c commandAdapter) Run(teamID string, roomID ids.RoomID, threadTS ids.ThreadTS, command, args string) error {
	if c.fns.Run == nil {
		return errors.ErrUnsupported
	}
	return c.fns.Run(teamID, roomID, threadTS, command, args)
}

// DraftServiceFuncs bundles the closures behind a DraftService. A nil
// func makes its method return errors.ErrUnsupported.
type DraftServiceFuncs struct {
	Load    func(teamID string) ([]Draft, error)
	Save    func(key DraftKey, text string, edited time.Time, current func() bool) (DraftSaveResult, error)
	Discard func(key DraftKey) error
	Delete  func(teamID, draftID string) error
}

// NewDraftService builds a DraftService from fns. Used by
// cmd/mtx/main.go (production wiring) and tests.
func NewDraftService(fns DraftServiceFuncs) DraftService { return draftAdapter{fns: fns} }

type draftAdapter struct{ fns DraftServiceFuncs }

func (d draftAdapter) Load(teamID string) ([]Draft, error) {
	if d.fns.Load == nil {
		return nil, errors.ErrUnsupported
	}
	return d.fns.Load(teamID)
}

func (d draftAdapter) Save(key DraftKey, text string, edited time.Time, current func() bool) (DraftSaveResult, error) {
	if d.fns.Save == nil {
		return DraftSaveResult{}, errors.ErrUnsupported
	}
	return d.fns.Save(key, text, edited, current)
}

func (d draftAdapter) Discard(key DraftKey) error {
	if d.fns.Discard == nil {
		return errors.ErrUnsupported
	}
	return d.fns.Discard(key)
}

func (d draftAdapter) Delete(teamID, draftID string) error {
	if d.fns.Delete == nil {
		return errors.ErrUnsupported
	}
	return d.fns.Delete(teamID, draftID)
}

func (c commandAdapter) List() []SlashCommand {
	if c.fns.List == nil {
		return nil
	}
	return c.fns.List()
}

// ThreadServiceFuncs is the closure bundle accepted by
// NewThreadService. Any field may be nil; the resulting service
// no-ops that operation (and returns the zero value for read paths).
type ThreadServiceFuncs struct {
	Fetch               ThreadFetchFunc
	CacheRead           ThreadCacheReadFunc
	Mark                ThreadMarkFunc
	SendReply           ThreadReplySendFunc
	ListFetch           ThreadsListFetchFunc
	EnsureSubscriptions func(teamID ids.TeamID)
	ThreadLastRead      func(roomID ids.RoomID, threadTS ids.ThreadTS) string
}

// NewThreadService builds a ThreadService from a ThreadServiceFuncs
// bundle. Used by both cmd/mtx/main.go (production wiring) and tests
// (fake closures).
func NewThreadService(fns ThreadServiceFuncs) ThreadService {
	return threadAdapter{fns: fns}
}

type threadAdapter struct {
	fns ThreadServiceFuncs
}

func (t threadAdapter) Fetch(roomID ids.RoomID, threadTS ids.ThreadTS) Msg {
	if t.fns.Fetch == nil {
		return nil
	}
	return t.fns.Fetch(roomID, threadTS)
}

func (t threadAdapter) CacheRead(roomID ids.RoomID, threadTS ids.ThreadTS) []MessageItem {
	if t.fns.CacheRead == nil {
		return nil
	}
	return t.fns.CacheRead(roomID, threadTS)
}

func (t threadAdapter) Mark(roomID ids.RoomID, threadTS ids.ThreadTS, ts ids.MessageTS) Cmd {
	if t.fns.Mark == nil {
		return nil
	}
	return t.fns.Mark(roomID, threadTS, ts)
}

func (t threadAdapter) SendReply(roomID ids.RoomID, threadTS ids.ThreadTS, text string, broadcast bool) Msg {
	if t.fns.SendReply == nil {
		return nil
	}
	return t.fns.SendReply(roomID, threadTS, text, broadcast)
}

func (t threadAdapter) ListFetch(teamID ids.TeamID) Msg {
	if t.fns.ListFetch == nil {
		return nil
	}
	return t.fns.ListFetch(teamID)
}

func (t threadAdapter) EnsureSubscriptions(teamID ids.TeamID) {
	if t.fns.EnsureSubscriptions == nil {
		return
	}
	t.fns.EnsureSubscriptions(teamID)
}

func (t threadAdapter) ThreadLastRead(roomID ids.RoomID, threadTS ids.ThreadTS) string {
	if t.fns.ThreadLastRead == nil {
		return ""
	}
	return t.fns.ThreadLastRead(roomID, threadTS)
}

// ActivityServiceFuncs is the closure bundle accepted by
// NewActivityService. Any field may be nil; the resulting service
// no-ops that operation (returns a nil Msg).
type ActivityServiceFuncs struct {
	Fetch   ActivityFetchFunc
	Hydrate ActivityHydrateFunc
	SetRead ActivitySetReadFunc
}

// NewActivityService builds an ActivityService from an
// ActivityServiceFuncs bundle.
func NewActivityService(fns ActivityServiceFuncs) ActivityService {
	return activityAdapter{fns: fns}
}

type activityAdapter struct {
	fns ActivityServiceFuncs
}

func (a activityAdapter) Fetch(teamID ids.TeamID, limit int, unreadOnly bool) Msg {
	if a.fns.Fetch == nil {
		return nil
	}
	return a.fns.Fetch(teamID, limit, unreadOnly)
}

func (a activityAdapter) Hydrate(teamID ids.TeamID, refs map[string][]string) Msg {
	if a.fns.Hydrate == nil {
		return nil
	}
	return a.fns.Hydrate(teamID, refs)
}

func (a activityAdapter) SetRead(teamID ids.TeamID, item ActivityItem, read bool) Msg {
	if a.fns.SetRead == nil {
		return nil
	}
	return a.fns.SetRead(teamID, item, read)
}

// MessageServiceFuncs is the closure bundle accepted by
// NewMessageService. Nil Forward returns an unsupported error; other nil
// fields make the resulting service no-op that operation.
type MessageServiceFuncs struct {
	Send    MessageSendFunc
	Reply   MessageReplyFunc
	Forward MessageForwardFunc
	Edit    MessageEditFunc
	Delete  MessageDeleteFunc
	// RemoveAttachment may be nil: the service then no-ops.
	RemoveAttachment MessageRemoveAttachmentFunc
	MarkUnread       MarkUnreadFunc
	Permalink        PermalinkFetchFunc
}

// NewMessageService builds a MessageService from a MessageServiceFuncs
// bundle. Used by cmd/mtx/main.go (production wiring) and tests.
func NewMessageService(fns MessageServiceFuncs) MessageService {
	return messageAdapter{fns: fns}
}

type messageAdapter struct {
	fns MessageServiceFuncs
}

func (m messageAdapter) Send(roomID ids.RoomID, text string) Msg {
	if m.fns.Send == nil {
		return nil
	}
	return m.fns.Send(roomID, text)
}

func (m messageAdapter) Reply(roomID ids.RoomID, replyToTS ids.MessageTS, text string) Msg {
	if m.fns.Reply == nil {
		return m.Send(roomID, text)
	}
	return m.fns.Reply(roomID, replyToTS, text)
}

func (m messageAdapter) Forward(ctx context.Context, teamID string, sourceRoomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS, destinationRoomID ids.RoomID) (ForwardResult, error) {
	if m.fns.Forward == nil {
		return ForwardResult{}, errors.New("message forwarding is unsupported")
	}
	return m.fns.Forward(ctx, teamID, sourceRoomID, ts, threadTS, destinationRoomID)
}

func (m messageAdapter) Edit(roomID ids.RoomID, ts ids.MessageTS, newText string) Msg {
	if m.fns.Edit == nil {
		return nil
	}
	return m.fns.Edit(roomID, ts, newText)
}

func (m messageAdapter) Delete(roomID ids.RoomID, ts ids.MessageTS) Msg {
	if m.fns.Delete == nil {
		return nil
	}
	return m.fns.Delete(roomID, ts)
}

func (m messageAdapter) RemoveAttachment(teamID string, roomID ids.RoomID, ts ids.MessageTS, attachmentID int) Msg {
	if m.fns.RemoveAttachment == nil {
		return nil
	}
	return m.fns.RemoveAttachment(teamID, roomID, ts, attachmentID)
}

func (m messageAdapter) MarkUnread(roomID ids.RoomID, threadTS ids.ThreadTS, boundaryTS ids.MessageTS, unreadCount int) Msg {
	if m.fns.MarkUnread == nil {
		return nil
	}
	return m.fns.MarkUnread(roomID, threadTS, boundaryTS, unreadCount)
}

func (m messageAdapter) Permalink(ctx context.Context, roomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS) (string, error) {
	if m.fns.Permalink == nil {
		return "", nil
	}
	return m.fns.Permalink(ctx, roomID, ts, threadTS)
}

// RoomServiceFuncs is the closure bundle accepted by
// NewRoomService. Any field may be nil; the resulting service
// no-ops that operation.
type RoomServiceFuncs struct {
	Fetch               RoomFetchFunc
	FetchOlder          OlderMessagesFetchFunc
	FetchAround         func(roomID ids.RoomID, ts ids.MessageTS) Msg
	ReadCache           RoomCacheReadFunc
	ReadCacheRange      func(roomID ids.RoomID, oldestTS, newestTS ids.MessageTS) []MessageItem
	SyncedAt            func(roomID ids.RoomID) int64
	MarkRead            func(roomID ids.RoomID, ts ids.MessageTS) Msg
	Lookup              RoomLookupFunc
	Join                JoinRoomFunc
	Leave               LeaveRoomFunc
	RecordVisit         RoomVisitRecorder
	MembershipFetch     func(roomID ids.RoomID)
	OpenConversation    func(userIDs []string, requestID uint64) Cmd
	SearchRemote        func(query string) []RoomFinderItem
	MessagingCapability func(roomID ids.RoomID) Cmd
	SetFavourite        func(teamID ids.TeamID, roomID ids.RoomID, favourite bool) Cmd
	SetMuted            func(teamID ids.TeamID, roomID ids.RoomID, muted bool) Cmd
	Info                func(ctx context.Context, teamID ids.TeamID, roomID ids.RoomID) (RoomInfo, error)
}

// NewRoomService builds a RoomService from a
// RoomServiceFuncs bundle.
func NewRoomService(fns RoomServiceFuncs) RoomService {
	return roomAdapter{fns: fns}
}

type roomAdapter struct {
	fns RoomServiceFuncs
}

func (c roomAdapter) Fetch(roomID ids.RoomID, roomName string) Msg {
	if c.fns.Fetch == nil {
		return nil
	}
	return c.fns.Fetch(roomID, roomName)
}

func (c roomAdapter) FetchOlder(roomID ids.RoomID, oldestTS ids.MessageTS) Msg {
	if c.fns.FetchOlder == nil {
		return nil
	}
	return c.fns.FetchOlder(roomID, oldestTS)
}

func (c roomAdapter) FetchAround(roomID ids.RoomID, ts ids.MessageTS) Msg {
	if c.fns.FetchAround == nil {
		return nil
	}
	return c.fns.FetchAround(roomID, ts)
}

func (c roomAdapter) ReadCache(roomID ids.RoomID) []MessageItem {
	if c.fns.ReadCache == nil {
		return nil
	}
	return c.fns.ReadCache(roomID)
}

func (c roomAdapter) ReadCacheRange(roomID ids.RoomID, oldestTS, newestTS ids.MessageTS) []MessageItem {
	if c.fns.ReadCacheRange == nil {
		return nil
	}
	return c.fns.ReadCacheRange(roomID, oldestTS, newestTS)
}

func (c roomAdapter) SyncedAt(roomID ids.RoomID) int64 {
	if c.fns.SyncedAt == nil {
		return 0
	}
	return c.fns.SyncedAt(roomID)
}

func (c roomAdapter) MarkRead(roomID ids.RoomID, ts ids.MessageTS) Msg {
	if c.fns.MarkRead == nil {
		return nil
	}
	return c.fns.MarkRead(roomID, ts)
}

func (c roomAdapter) Lookup(roomID ids.RoomID) (name, roomType string, ok bool) {
	if c.fns.Lookup == nil {
		return "", "", false
	}
	return c.fns.Lookup(roomID)
}

func (c roomAdapter) Join(roomID ids.RoomID, roomName string) Msg {
	if c.fns.Join == nil {
		return nil
	}
	return c.fns.Join(roomID, roomName)
}

func (c roomAdapter) Leave(roomID ids.RoomID, roomName string) Msg {
	if c.fns.Leave == nil {
		return nil
	}
	return c.fns.Leave(roomID, roomName)
}

func (c roomAdapter) RecordVisit(roomID ids.RoomID) {
	if c.fns.RecordVisit == nil {
		return
	}
	c.fns.RecordVisit(roomID)
}

func (c roomAdapter) MembershipFetch(roomID ids.RoomID) {
	if c.fns.MembershipFetch == nil {
		return
	}
	c.fns.MembershipFetch(roomID)
}

func (c roomAdapter) SearchRemote(query string) []RoomFinderItem {
	if c.fns.SearchRemote == nil {
		return nil
	}
	return c.fns.SearchRemote(query)
}

func (c roomAdapter) OpenConversation(userIDs []string, requestID uint64) Cmd {
	if c.fns.OpenConversation == nil {
		return nil
	}
	return c.fns.OpenConversation(userIDs, requestID)
}

func (c roomAdapter) MessagingCapability(roomID ids.RoomID) Cmd {
	if c.fns.MessagingCapability == nil {
		return nil
	}
	return c.fns.MessagingCapability(roomID)
}

func (c roomAdapter) SetFavourite(teamID ids.TeamID, roomID ids.RoomID, favourite bool) Cmd {
	if c.fns.SetFavourite == nil {
		return nil
	}
	return c.fns.SetFavourite(teamID, roomID, favourite)
}

func (c roomAdapter) SetMuted(teamID ids.TeamID, roomID ids.RoomID, muted bool) Cmd {
	if c.fns.SetMuted == nil {
		return nil
	}
	return c.fns.SetMuted(teamID, roomID, muted)
}

func (c roomAdapter) Info(ctx context.Context, teamID ids.TeamID, roomID ids.RoomID) (RoomInfo, error) {
	if c.fns.Info == nil {
		return RoomInfo{}, errors.ErrUnsupported
	}
	return c.fns.Info(ctx, teamID, roomID)
}

// SearchServiceFuncs is the closure bundle accepted by
// NewSearchService. Any field may be nil; that operation no-ops.
type SearchServiceFuncs struct {
	SearchRoom      func(roomID ids.RoomID, query string) Msg
	SearchWorkspace func(query string) Msg
}

// NewSearchService builds a SearchService from a SearchServiceFuncs
// bundle. Used by cmd/mtx/main.go (production wiring) and tests.
func NewSearchService(fns SearchServiceFuncs) SearchService { return searchAdapter{fns: fns} }

type searchAdapter struct{ fns SearchServiceFuncs }

func (s searchAdapter) SearchRoom(roomID ids.RoomID, query string) Msg {
	if s.fns.SearchRoom == nil {
		return nil
	}
	return s.fns.SearchRoom(roomID, query)
}

func (s searchAdapter) SearchWorkspace(query string) Msg {
	if s.fns.SearchWorkspace == nil {
		return nil
	}
	return s.fns.SearchWorkspace(query)
}

// NewFileService builds a FileService from closures.
func NewFileService(
	upload func(roomID, threadTS, caption string, attachments []PendingAttachment) Cmd,
	download func(ctx context.Context, url, name string) (string, error),
) FileService {
	return fileAdapter{upload: upload, download: download}
}

type fileAdapter struct {
	upload   func(roomID, threadTS, caption string, attachments []PendingAttachment) Cmd
	download func(ctx context.Context, url, name string) (string, error)
}

func (f fileAdapter) Upload(roomID, threadTS, caption string, attachments []PendingAttachment) Cmd {
	if f.upload == nil {
		return nil
	}
	return f.upload(roomID, threadTS, caption, attachments)
}

func (f fileAdapter) Download(ctx context.Context, url, name string) (string, error) {
	if f.download == nil {
		return "", nil
	}
	return f.download(ctx, url, name)
}

// DesktopServiceFuncs is the closure bundle accepted by
// NewDesktopService. Any field may be nil; that operation no-ops, and a
// nil Stat reports every path as missing.
type DesktopServiceFuncs struct {
	Open          func(target string) error
	ReadClipboard func(f ClipboardFormat) []byte
	Stat          func(path string) (fs.FileInfo, error)
	SaveThread    func(parent MessageItem, replies []MessageItem, userNames, roomNames map[string]string, roomName string) (string, error)
	ReportStatus  func(unread, otherUnread, mentions int, workspace, title string)
}

// NewDesktopService builds a DesktopService from a DesktopServiceFuncs bundle.
func NewDesktopService(fns DesktopServiceFuncs) DesktopService {
	return desktopAdapter{fns: fns}
}

type desktopAdapter struct{ fns DesktopServiceFuncs }

func (d desktopAdapter) Open(target string) error {
	if d.fns.Open == nil {
		return nil
	}
	return d.fns.Open(target)
}

func (d desktopAdapter) ReadClipboard(f ClipboardFormat) []byte {
	if d.fns.ReadClipboard == nil {
		return nil
	}
	return d.fns.ReadClipboard(f)
}

func (d desktopAdapter) Stat(path string) (fs.FileInfo, error) {
	// Not (nil, nil): callers read info whenever err is nil.
	if d.fns.Stat == nil {
		return nil, fs.ErrNotExist
	}
	return d.fns.Stat(path)
}

func (d desktopAdapter) SaveThread(parent MessageItem, replies []MessageItem, userNames, roomNames map[string]string, roomName string) (string, error) {
	if d.fns.SaveThread == nil {
		return "", nil
	}
	return d.fns.SaveThread(parent, replies, userNames, roomNames, roomName)
}

func (d desktopAdapter) ReportStatus(unread, otherUnread, mentions int, workspace, title string) {
	if d.fns.ReportStatus == nil {
		return
	}
	d.fns.ReportStatus(unread, otherUnread, mentions, workspace, title)
}

// NewEditorService builds an EditorService from closures. A nil
// writeDraft or takeDraft fails with errors.ErrUnsupported.
func NewEditorService(
	writeDraft func(text string) (string, error),
	edit func(argv []string, path string, done func(err error) Msg) Cmd,
	takeDraft func(path string) (string, error),
) EditorService {
	return editorAdapter{writeDraft: writeDraft, edit: edit, takeDraft: takeDraft}
}

type editorAdapter struct {
	writeDraft func(text string) (string, error)
	edit       func(argv []string, path string, done func(err error) Msg) Cmd
	takeDraft  func(path string) (string, error)
}

func (e editorAdapter) WriteDraft(text string) (string, error) {
	if e.writeDraft == nil {
		return "", errors.ErrUnsupported
	}
	return e.writeDraft(text)
}

func (e editorAdapter) Edit(argv []string, path string, done func(err error) Msg) Cmd {
	if e.edit == nil {
		return nil
	}
	return e.edit(argv, path, done)
}

func (e editorAdapter) TakeDraft(path string) (string, error) {
	if e.takeDraft == nil {
		return "", errors.ErrUnsupported
	}
	return e.takeDraft(path)
}

// NewPresenceService builds a PresenceService from closures.
func NewPresenceService(
	setStatus func(action PresenceAction, snoozeMinutes int),
	sendTyping func(roomID string),
	setCustomStatus func(text, emoji string, expiration int64),
	recentStatuses func(teamID string) ([]RecentStatus, error),
) PresenceService {
	return presenceAdapter{setStatus: setStatus, sendTyping: sendTyping, setCustomStatus: setCustomStatus, recentStatuses: recentStatuses}
}

type presenceAdapter struct {
	setStatus       func(action PresenceAction, snoozeMinutes int)
	sendTyping      func(roomID string)
	setCustomStatus func(text, emoji string, expiration int64)
	recentStatuses  func(teamID string) ([]RecentStatus, error)
}

func (p presenceAdapter) RecentStatuses(teamID string) ([]RecentStatus, error) {
	if p.recentStatuses == nil {
		return nil, nil
	}
	return p.recentStatuses(teamID)
}

func (p presenceAdapter) SetCustomStatus(text, emoji string, expiration int64) {
	if p.setCustomStatus != nil {
		p.setCustomStatus(text, emoji, expiration)
	}
}

func (p presenceAdapter) SetStatus(action PresenceAction, snoozeMinutes int) {
	if p.setStatus != nil {
		p.setStatus(action, snoozeMinutes)
	}
}

func (p presenceAdapter) SendTyping(roomID string) {
	if p.sendTyping != nil {
		p.sendTyping(roomID)
	}
}

// NewSettingsService builds a SettingsService from closures.
func NewSettingsService(
	saveTheme func(teamID, name string, scope ThemeScope),
	saveSidebarWidth func(width int),
) SettingsService {
	return settingsAdapter{saveTheme: saveTheme, saveSidebarWidth: saveSidebarWidth}
}

type settingsAdapter struct {
	saveTheme        func(teamID, name string, scope ThemeScope)
	saveSidebarWidth func(width int)
}

func (s settingsAdapter) SaveTheme(teamID, name string, scope ThemeScope) {
	if s.saveTheme != nil {
		s.saveTheme(teamID, name, scope)
	}
}

func (s settingsAdapter) SaveSidebarWidth(width int) {
	if s.saveSidebarWidth != nil {
		s.saveSidebarWidth(width)
	}
}

// NewSuppressionService builds a SuppressionService from closures. A
// nil rules hides nothing; a nil add or remove reports
// ErrSuppressionUnsupported.
func NewSuppressionService(
	rules func(teamID string) *Suppression,
	add func(teamID string, rule SuppressRule) error,
	remove func(teamID string, rule SuppressRule) error,
) SuppressionService {
	return suppressionAdapter{rules: rules, add: add, remove: remove}
}

// ErrSuppressionUnsupported is what a SuppressionService built without
// add or remove returns from them.
var ErrSuppressionUnsupported = errors.New("suppression rules cannot be saved")

// ErrSuppressRuleNotEditable is Remove's answer for a rule its store
// holds in a form it cannot remove (config.toml written by hand): the
// user removes it there.
var ErrSuppressRuleNotEditable = errors.New("rule is not in a form mtx can remove; edit config.toml")

type suppressionAdapter struct {
	rules       func(teamID string) *Suppression
	add, remove func(teamID string, rule SuppressRule) error
}

func (s suppressionAdapter) Rules(teamID string) *Suppression {
	if s.rules == nil {
		return nil
	}
	return s.rules(teamID)
}

func (s suppressionAdapter) Add(teamID string, rule SuppressRule) error {
	if s.add == nil {
		return ErrSuppressionUnsupported
	}
	return s.add(teamID, rule)
}

func (s suppressionAdapter) Remove(teamID string, rule SuppressRule) error {
	if s.remove == nil {
		return ErrSuppressionUnsupported
	}
	return s.remove(teamID, rule)
}

// NewUnreadService builds an UnreadService from closures.
func NewUnreadService(
	roomReadStates func() map[string]ReadState,
	unreadWorkspaces func() []string,
) UnreadService {
	return unreadAdapter{roomReadStates: roomReadStates, unreadWorkspaces: unreadWorkspaces}
}

type unreadAdapter struct {
	roomReadStates   func() map[string]ReadState
	unreadWorkspaces func() []string
}

func (u unreadAdapter) RoomReadStates() map[string]ReadState {
	if u.roomReadStates == nil {
		return nil
	}
	return u.roomReadStates()
}

func (u unreadAdapter) UnreadWorkspaces() []string {
	if u.unreadWorkspaces == nil {
		return nil
	}
	return u.unreadWorkspaces()
}

// ProfileServiceFuncs is the closure bundle accepted by
// NewProfileService. A nil Profile func returns errors.ErrUnsupported;
// a nil Cached func never has a cached profile.
type ProfileServiceFuncs struct {
	Profile func(ctx context.Context, teamID, userID string) (UserProfile, error)
	Cached  func(teamID, userID string) (UserProfile, bool)
}

// NewProfileService builds a ProfileService from a ProfileServiceFuncs
// bundle. Used by cmd/mtx/main.go (production wiring) and tests.
func NewProfileService(fns ProfileServiceFuncs) ProfileService {
	return profileAdapter{fns: fns}
}

type profileAdapter struct{ fns ProfileServiceFuncs }

func (p profileAdapter) Profile(ctx context.Context, teamID, userID string) (UserProfile, error) {
	if p.fns.Profile == nil {
		return UserProfile{}, errors.ErrUnsupported
	}
	return p.fns.Profile(ctx, teamID, userID)
}

func (p profileAdapter) Cached(teamID, userID string) (UserProfile, bool) {
	if p.fns.Cached == nil {
		return UserProfile{}, false
	}
	return p.fns.Cached(teamID, userID)
}

// NewWorkspaceService builds a WorkspaceService from a closure.
func NewWorkspaceService(switchTo func(teamID string) Msg) WorkspaceService {
	return workspaceAdapter{switchTo: switchTo}
}

type workspaceAdapter struct{ switchTo func(teamID string) Msg }

func (w workspaceAdapter) Switch(teamID string) Msg {
	if w.switchTo == nil {
		return nil
	}
	return w.switchTo(teamID)
}

// NewAvatarService builds an AvatarService from closures; replyAvatar
// may be nil.
func NewAvatarService(avatar, replyAvatar func(userID string) string) AvatarService {
	return avatarAdapter{avatar: avatar, replyAvatar: replyAvatar}
}

type avatarAdapter struct{ avatar, replyAvatar func(userID string) string }

// NewSixelAvatarService is NewAvatarService with sixel avatars: sixel
// returns userID's avatar as sixel bytes and their placement key, or
// ok false while it isn't available. A nil sixel makes it the plain
// AvatarService.
func NewSixelAvatarService(avatar, replyAvatar func(userID string) string, sixel func(userID string) (key string, bytes []byte, ok bool)) AvatarService {
	if sixel == nil {
		return NewAvatarService(avatar, replyAvatar)
	}
	return sixelAvatarAdapter{avatarAdapter{avatar: avatar, replyAvatar: replyAvatar}, sixel}
}

type sixelAvatarAdapter struct {
	avatarAdapter
	sixel func(userID string) (key string, bytes []byte, ok bool)
}

func (a sixelAvatarAdapter) SixelAvatar(userID string) (string, []byte, bool) {
	return a.sixel(userID)
}

func (a avatarAdapter) Avatar(userID string) string {
	if a.avatar == nil {
		return ""
	}
	return a.avatar(userID)
}

func (a avatarAdapter) ReplyAvatar(userID string) string {
	if a.replyAvatar == nil {
		return ""
	}
	return a.replyAvatar(userID)
}

// Closure types accepted by the service constructors.

// RoomFetchFunc is called when the user selects a room.
type RoomFetchFunc func(roomID ids.RoomID, roomName string) Msg

// RoomCacheReadFunc is called synchronously when the user selects a
// room; it returns cached messages from local storage. Returning a
// non-empty slice causes the messagepane to render immediately without
// the loading spinner. Returning nil falls through to the network
// fetcher.
type RoomCacheReadFunc func(roomID ids.RoomID) []MessageItem

// OlderMessagesFetchFunc is called when the user scrolls to the top of a room.
type OlderMessagesFetchFunc func(roomID ids.RoomID, oldestTS ids.MessageTS) Msg

// MessageSendFunc is called when the user sends a message. Returns a Msg with the result.
type MessageSendFunc func(roomID ids.RoomID, text string) Msg

// MessageReplyFunc sends a direct reply to a message.
type MessageReplyFunc func(roomID ids.RoomID, replyToTS ids.MessageTS, text string) Msg

// MessageForwardFunc forwards a message within the captured workspace,
// without producing normal send/compose events.
type MessageForwardFunc func(ctx context.Context, teamID string, sourceRoomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS, destinationRoomID ids.RoomID) (ForwardResult, error)

// MessageEditFunc performs the chat.update API call. Returns a Msg
// (typically MessageEditedMsg) describing the result.
type MessageEditFunc func(roomID ids.RoomID, ts ids.MessageTS, newText string) Msg

// MessageDeleteFunc performs the chat.delete API call. Returns a Msg
// (typically MessageDeletedMsg) describing the result.
type MessageDeleteFunc func(roomID ids.RoomID, ts ids.MessageTS) Msg

// MessageRemoveAttachmentFunc performs the chat.deleteAttachment API
// call against workspace teamID's client. Returns a Msg (typically
// AttachmentRemovedMsg) describing the result.
type MessageRemoveAttachmentFunc func(teamID string, roomID ids.RoomID, ts ids.MessageTS, attachmentID int) Msg

// MarkUnreadFunc performs the conversations.mark or
// subscriptions.thread.mark HTTP call (with the rolled-back ts /
// read=0 form), updates SQLite + in-memory caches if the call
// succeeded, and returns a Msg (typically MessageMarkedUnreadMsg)
// describing the result. ThreadTS == "" means room-level.
type MarkUnreadFunc func(roomID ids.RoomID, threadTS ids.ThreadTS, boundaryTS ids.MessageTS, unreadCount int) Msg

// ThreadFetchFunc is called when the user opens a thread.
type ThreadFetchFunc func(roomID ids.RoomID, threadTS ids.ThreadTS) Msg

// ThreadCacheReadFunc is called synchronously when a thread is opened;
// returns cached replies (or nil) so the thread panel can populate
// without waiting for the network. Returning a non-empty slice causes
// the thread panel to render immediately; the subsequent network
// response overwrites with authoritative data.
type ThreadCacheReadFunc func(roomID ids.RoomID, threadTS ids.ThreadTS) []MessageItem

// ThreadMarkFunc is called to mark a thread as read on Matrix's servers
// (subscriptions.thread.mark) and, on success, to advance the local
// thread_subscriptions cursor. Returns a Cmd yielding
// ThreadMarkedLocalMsg, or nil when no workspace is active.
type ThreadMarkFunc func(roomID ids.RoomID, threadTS ids.ThreadTS, ts ids.MessageTS) Cmd

// ThreadReplySendFunc is called when the user sends a thread reply.
// broadcast is Matrix's "Also send to #room" (reply_broadcast=true).
type ThreadReplySendFunc func(roomID ids.RoomID, threadTS ids.ThreadTS, text string, broadcast bool) Msg

// ThreadsListFetchFunc loads the involved-threads list for a workspace.
// Returns the resulting Msg (typically ThreadsListLoadedMsg).
type ThreadsListFetchFunc func(teamID ids.TeamID) Msg

// ActivityFetchFunc loads the first page of the Activity feed for a
// workspace. Returns the resulting Msg (typically
// ActivityListLoadedMsg).
type ActivityFetchFunc func(teamID ids.TeamID, limit int, unreadOnly bool) Msg

// ActivityHydrateFunc fetches message bodies for a page's refs.
// Returns the resulting Msg (typically ActivityBodiesLoadedMsg).
type ActivityHydrateFunc func(teamID ids.TeamID, refs map[string][]string) Msg

// ActivitySetReadFunc marks one Activity item read (read=true) or
// unread in teamID's feed.
type ActivitySetReadFunc func(teamID ids.TeamID, item ActivityItem, read bool) Msg

type ReactionAddFunc func(roomID ids.RoomID, messageTS ids.MessageTS, emoji string) error
type ReactionRemoveFunc func(roomID ids.RoomID, messageTS ids.MessageTS, emoji string) error

// PermalinkFetchFunc is called to fetch the Matrix permalink for a message.
// For thread replies, pass the reply's ts; Matrix returns a thread-aware URL.
type PermalinkFetchFunc func(ctx context.Context, roomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS) (string, error)
type FrecentLoadFunc func(limit int) []EmojiEntry
type FrecentRecordFunc func(emoji string)

// JoinRoomFunc is called to join a public room by ID. Returns a Msg
// describing the result (typically RoomJoinedMsg or RoomJoinFailedMsg).
type JoinRoomFunc func(roomID ids.RoomID, roomName string) Msg
type LeaveRoomFunc func(roomID ids.RoomID, roomName string) Msg

// RoomVisitRecorder is invoked from case RoomSelectedMsg to let
// main.go persist the visit (SQLite write + in-memory map update on
// the WorkspaceContext). Always called regardless of FromHistory.
type RoomVisitRecorder func(roomID ids.RoomID)

// RoomLookupFunc returns metadata for a room that the App has
// in its navigation history. Used by navigateBack / navigateForward
// to skip stale entries (rooms the user has left, archived, or
// kicked from). Returns ok=false when the room is no longer
// available in the active workspace.
type RoomLookupFunc func(roomID ids.RoomID) (name, roomType string, ok bool)
