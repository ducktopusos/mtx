// Service ports the TUI calls. Implementations are wired by cmd/mtx.
//
// Each port's adapter, constructor, and closure-bundle types live in
// adapters.go — this file holds only the interfaces themselves, so the
// package's public contract can be read without the wiring plumbing.
package core

import (
	"context"
	"image"
	"io/fs"
	"time"

	"mtx/internal/core/blocks"
	"mtx/internal/ids"
	imgpkg "mtx/internal/image"
)

// ReactionService is the App's interface to the Matrix reaction API
// and the user's recent-emoji-use history (frecency). Implementations
// are wired by cmd/mtx/main.go.
//
// All methods are best-effort and nil-safe at the adapter level: an
// implementation built via NewReactionService with a nil component
// silently no-ops that operation.
type ReactionService interface {
	// Add adds emoji to messageTS in roomID. Returns an error if
	// the Matrix API call fails; App turns that into a status-bar toast.
	Add(roomID ids.RoomID, messageTS ids.MessageTS, emoji string) error

	// Remove removes the current user's emoji reaction from messageTS
	// in roomID.
	Remove(roomID ids.RoomID, messageTS ids.MessageTS, emoji string) error

	// LoadFrecent returns up to limit emoji entries from the user's
	// recent-use history, ordered by frecency. May return nil; the
	// reaction picker handles an empty slice as "no recents yet".
	LoadFrecent(limit int) []EmojiEntry

	// RecordFrecent records emoji as recently used so future
	// LoadFrecent calls surface it. Called after every successful
	// reaction add.
	RecordFrecent(emoji string)
}

// InteractionService presses interactive message elements. Pressing is
// intent from the action dialog; on success Matrix answers over the
// WebSocket (an ephemeral is deleted), so only the error comes back and App
// turns it into a toast. Blocking: callers run it from a tea.Cmd.
//
// Build one with NewInteractionService.
type InteractionService interface {
	// PressAttachmentAction presses a legacy attachment button, echoing
	// action back as received (chat.attachmentAction). serviceID is the
	// posting app's bot ID.
	PressAttachmentAction(roomID ids.RoomID, messageTS ids.MessageTS,
		attachmentID int, callbackID, serviceID string, action blocks.LegacyAction, ephemeral bool) error

	// PressBlockAction presses a Block Kit button on a message
	// (blocks.actions) in workspace teamID. serviceID is the posting app's
	// bot ID. The app usually answers by editing the message.
	PressBlockAction(teamID string, roomID ids.RoomID, messageTS ids.MessageTS, serviceID, blockID string, action blocks.ActionElement) error
}

// CommandService runs Matrix slash commands and exposes the workspace's
// command list for completion. Run is blocking (callers run it from a
// tea.Cmd). What a command produces arrives over the WebSocket, so only
// the error comes back: *CommandError when Matrix refuses the command,
// any other error for a transport failure. List does not block.
//
// Build one with NewCommandService.
type CommandService interface {
	// Run executes command ("/giphy", with its slash, lowercased) with
	// args in roomID of workspace teamID — the one the command was
	// typed in, which the user may have switched away from since — in
	// threadTS's thread when threadTS is set.
	// args is wire-form text (<@U…>, <#C…|name>); "" for none.
	Run(teamID string, roomID ids.RoomID, threadTS ids.ThreadTS, command, args string) error

	// List returns the active workspace's slash commands, the slice
	// published at connect. It does not block and it does not copy:
	// callers must not mutate the result. Nil before the fetch lands
	// or when the fetch failed.
	List() []SlashCommand
}

// DraftService syncs composer drafts with Matrix's own (drafts.*). Every
// method is blocking; callers run it from a tea.Cmd. teamID / key.TeamID
// names the workspace, which need not be the active one.
//
// Build one with NewDraftService.
type DraftService interface {
	// Load lists the workspace's active drafts.
	Load(teamID string) ([]Draft, error)
	// Save makes text (wire form) the conversation's draft. edited is
	// when the text was last changed. ErrDraftHandsOff when the
	// conversation's draft is one mtx won't overwrite. current, checked
	// under the engine's per-conversation lock before any API call, is
	// an escape hatch for a save built before a later send or delete
	// for the same conversation: when current reports false the call
	// makes no API call and answers ErrDraftStale. nil means always
	// current (the quit flush passes nil).
	Save(key DraftKey, text string, edited time.Time, current func() bool) (DraftSaveResult, error)
	// Discard deletes the conversation's draft, if mtx knows of one.
	Discard(key DraftKey) error
	// Delete deletes one draft by id (the Drafts list).
	Delete(teamID, draftID string) error
}

// ThreadService is the App's interface to Matrix's thread surfaces:
// fetching replies, marking threads read, posting replies, and loading
// the involved-threads list for the user's threads view. Includes
// ThreadLastRead because the thread panel needs the thread's own
// last-read cursor to render its unread boundary.
//
// Implementations are wired by cmd/mtx/main.go. Build one via
// NewThreadService from a ThreadServiceFuncs struct so unused
// methods can be left nil without trailing positional nils.
type ThreadService interface {
	// Fetch retrieves replies for threadTS in roomID from Matrix.
	// Returns a Msg (typically ThreadRepliesLoadedMsg).
	Fetch(roomID ids.RoomID, threadTS ids.ThreadTS) Msg

	// CacheRead returns cached replies (or nil) so the thread panel
	// can populate without waiting for the network. A non-empty
	// return causes immediate render; the subsequent Fetch result
	// overwrites with authoritative data.
	CacheRead(roomID ids.RoomID, threadTS ids.ThreadTS) []MessageItem

	// Mark marks the thread as read on Matrix's servers
	// (subscriptions.thread.mark) and, on success, advances the local
	// thread_subscriptions cursor. roomID is the parent room,
	// threadTS is the parent message ts, ts is the latest reply ts the
	// user has now seen. Returns a Cmd yielding ThreadMarkedLocalMsg.
	Mark(roomID ids.RoomID, threadTS ids.ThreadTS, ts ids.MessageTS) Cmd

	// SendReply posts a reply to threadTS in roomID. When broadcast
	// is true the reply is also posted to the parent room feed
	// (reply_broadcast=true). Returns a Msg (typically
	// ThreadReplySentMsg or ThreadReplySendFailedMsg).
	SendReply(roomID ids.RoomID, threadTS ids.ThreadTS, text string, broadcast bool) Msg

	// ListFetch loads the involved-threads list for the workspace
	// (Matrix subscriptions.list). Returns a Msg (typically
	// ThreadsListLoadedMsg).
	ListFetch(teamID ids.TeamID) Msg

	// EnsureSubscriptions kicks the workspace's throttled thread-
	// subscription sync (subscriptions.thread.getView) in the
	// background. Called on workspace-ready and on Threads-view
	// activation; the implementation collapses those to at most one
	// network sweep per throttle window, so callers fire
	// unconditionally.
	//
	// Separate from ListFetch because ListFetch is cache-only and runs
	// on workspace-ready (for the sidebar's Threads badge), whereas
	// this may issue subscriptions.thread.getView, which paginates to
	// a 1000-item hard cap — measured at ~62 requests per workspace.
	EnsureSubscriptions(teamID ids.TeamID)

	// ThreadLastRead returns the thread's own last-read cursor from
	// thread_subscriptions so the thread panel can render a "── new ──"
	// boundary. The parent room's cursor is NOT a substitute: plain
	// thread replies never advance it, so it is systematically stale and
	// puts the divider too early. Optional; "" disables the boundary.
	ThreadLastRead(roomID ids.RoomID, threadTS ids.ThreadTS) string
}

// ActivityService is the App's interface to Matrix's Activity feed
// (activity.feed): the notified-items list surfaced by the Activity
// view — @mentions, thread replies, reactions to your messages, and
// DMs. Implementations are wired by cmd/mtx/main.go.
//
// SetRead changes one item's read state in the feed itself; opening an
// item also marks its conversation read through the existing paths.
type ActivityService interface {
	// Fetch loads the first page of the Activity feed for teamID.
	// limit is the max items; unreadOnly requests the server-side
	// unread filter. Returns a Msg (typically ActivityListLoadedMsg).
	Fetch(teamID ids.TeamID, limit int, unreadOnly bool) Msg

	// Hydrate fetches message bodies for the Activity page's refs
	// (activity.feed returns refs only). refs maps room ID to the
	// wanted message timestamps. Returns a Msg (typically
	// ActivityBodiesLoadedMsg), or nil when there's nothing to fetch.
	Hydrate(teamID ids.TeamID, refs map[string][]string) Msg

	// SetRead marks item read (read=true) or unread in teamID's
	// Activity feed. Returns a Msg (typically ActivityReadSetMsg,
	// carrying any error so the caller can undo an optimistic change).
	SetRead(teamID ids.TeamID, item ActivityItem, read bool) Msg
}

// MessageService is the App's interface to Matrix's per-message
// operations: send, forward, edit, delete, mark-unread, and permalink lookup.
// Implementations are wired by cmd/mtx/main.go.
//
// Methods are nil-safe at the adapter level. A nil Forward component
// returns an unsupported error; other nil components silently no-op
// (returning nil Msg or ("", nil) for Permalink).
type MessageService interface {
	// Send posts a message to roomID.
	// Returns a Msg (typically MessageSentMsg or
	// MessageSendFailedMsg).
	Send(roomID ids.RoomID, text string) Msg

	// Reply sends a direct reply to replyToTS.
	// Returns a Msg (typically MessageSentMsg or MessageSendFailedMsg).
	Reply(roomID ids.RoomID, replyToTS ids.MessageTS, text string) Msg

	// Forward posts the source message's permalink to destinationRoomID
	// with Matrix's native preview. teamID is captured when forwarding begins,
	// not read from the active workspace when this synchronous call executes.
	// Callers run it off the Update loop; it does not produce send/compose events.
	// On success, returns the actual posted timestamp and permalink text.
	// threadTS is the source's thread when it is a reply (see Permalink).
	Forward(ctx context.Context, teamID string, sourceRoomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS, destinationRoomID ids.RoomID) (ForwardResult, error)

	// Edit dispatches chat.update for the message identified by
	// (roomID, ts), replacing its text with newText.
	// Returns a Msg (typically MessageEditedMsg).
	Edit(roomID ids.RoomID, ts ids.MessageTS, newText string) Msg

	// Delete dispatches chat.delete for the message identified by
	// (roomID, ts). Returns a Msg (typically MessageDeletedMsg).
	Delete(roomID ids.RoomID, ts ids.MessageTS) Msg

	// RemoveAttachment dispatches chat.deleteAttachment: it removes the
	// legacy attachment (link preview) numbered attachmentID from the
	// message identified by (roomID, ts). teamID is the workspace the
	// key was pressed in, which the user may have switched away from
	// since; it, not the active workspace, names the client to use.
	// Returns a Msg (typically AttachmentRemovedMsg) whose error is
	// *AttachmentRefusedError when the preview was certainly not removed.
	// Never retried.
	RemoveAttachment(teamID string, roomID ids.RoomID, ts ids.MessageTS, attachmentID int) Msg

	// MarkUnread marks a room or thread as unread.
	// subscriptions.thread.mark (when threadTS != "") with the
	// rolled-back boundaryTS. unreadCount is forwarded to the result
	// for the sidebar's badge update. Returns a Msg (typically
	// MessageMarkedUnreadMsg).
	MarkUnread(roomID ids.RoomID, threadTS ids.ThreadTS, boundaryTS ids.MessageTS, unreadCount int) Msg

	// Permalink resolves the Matrix permalink URL for the message
	// identified by (roomID, ts). Used by the copy-permalink
	// keybind. threadTS is the message's thread when it is a reply
	// (empty, or ts itself, for a room message): where Matrix refuses
	// the API call (Enterprise Grid) the link is built locally, and a
	// reply's link needs its thread. Synchronous (HTTP); callers wrap in a
	// goroutine to avoid blocking the Update loop.
	Permalink(ctx context.Context, roomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS) (string, error)
}

// RoomService is the App's interface to the Matrix rooms API,
// the local SQLite room cache, and per-room session bookkeeping
// (visit timestamps, navigation-history lookups, membership fetches).
// Implementations are wired by cmd/mtx/main.go.
//
// Largest service in the App. Mixes three concerns that happen to
// share the room-as-domain-object boundary:
//   - Matrix API: Fetch, FetchOlder, MarkRead, Join.
//   - Local cache: ReadCache, SyncedAt.
//   - Session bookkeeping: Lookup, RecordVisit, MembershipFetch.
//
// All methods are best-effort and nil-safe at the adapter level.
type RoomService interface {
	// Fetch loads the most-recent messages for roomID from Matrix.
	// roomName is for log context. Returns a Msg (typically
	// MessagesLoadedMsg).
	Fetch(roomID ids.RoomID, roomName string) Msg

	// FetchOlder loads messages older than oldestTS for the
	// room-history backfill triggered by scroll-past-top.
	// Returns a Msg (typically OlderMessagesLoadedMsg).
	FetchOlder(roomID ids.RoomID, oldestTS ids.MessageTS) Msg

	// FetchAround loads a history window centered on ts for
	// jump-to-message navigation. Returns a Msg (typically
	// MessagesAroundLoadedMsg).
	FetchAround(roomID ids.RoomID, ts ids.MessageTS) Msg

	// ReadCache returns the local-cache snapshot of roomID's
	// recent messages, or nil if no cache exists. Used by
	// RoomSelectedMsg's tiered render policy.
	ReadCache(roomID ids.RoomID) []MessageItem

	// ReadCacheRange returns the local-cache snapshot of roomID's
	// messages with oldestTS <= ts <= newestTS (an empty newestTS has
	// no upper bound), oldest first, or nil. Unlike ReadCache it is not
	// the most recent page, so a pane can be reloaded across exactly
	// the history it has loaded (used when a suppression rule is
	// removed). It enriches every row, so call it from a Cmd.
	ReadCacheRange(roomID ids.RoomID, oldestTS, newestTS ids.MessageTS) []MessageItem

	// SyncedAt returns the unix-seconds timestamp of the room's
	// last authoritative cache-from-network sync, or 0 if never
	// synced. Used by RoomSelectedMsg's tiered render policy to
	// decide between cache-only, cache-and-verify, and spinner-only
	// render.
	SyncedAt(roomID ids.RoomID) int64

	// MarkRead marks roomID read through the given message.
	// to bring the room's last_read_ts up to ts. Used by Tier 1
	// of RoomSelectedMsg when cache is provably fresh. Returns
	// a Msg (typically RoomMarkedReadMsg).
	MarkRead(roomID ids.RoomID, ts ids.MessageTS) Msg

	// Lookup returns metadata (name, roomType) for roomID, or
	// ok=false if the room is no longer available in the active
	// workspace. Used by navHistoryStore.Walk to skip stale entries.
	Lookup(roomID ids.RoomID) (name, roomType string, ok bool)

	// Join joins roomID. roomName is
	// for log context. Returns a Msg (typically RoomJoinedMsg
	// or RoomJoinFailedMsg).
	Join(roomID ids.RoomID, roomName string) Msg

	// Leave leaves roomID. roomName is for log context. Returns a
	// Msg (typically RoomLeftMsg or RoomLeaveFailedMsg).
	Leave(roomID ids.RoomID, roomName string) Msg

	// RecordVisit persists a visit to roomID (SQLite write +
	// WorkspaceContext last-visited map update). Fired once per
	// RoomSelectedMsg regardless of FromHistory.
	RecordVisit(roomID ids.RoomID)

	// MembershipFetch asks membership.Manager to ensure-fresh the
	// member set for roomID. Fire-and-forget; results arrive
	// asynchronously via RoomMembershipMsg.
	MembershipFetch(roomID ids.RoomID)

	// OpenConversation opens or creates a DM for userIDs (1
	// recipient = IM, 2-8 recipients = MPIM). Returns a Cmd whose
	// resolved Msg is NewMessageOpenedMsg on success or
	// NewMessageFailedMsg on error; both carry requestID so the
	// reducer can drop late results from cancelled submits.
	OpenConversation(userIDs []string, requestID uint64) Cmd

	// SearchRemote asks the server which rooms match query,
	// including ones the user has not joined, and blocks until it
	// answers. Callers run it from a Cmd, debounced — see
	// App.scheduleRoomSearch.
	//
	// It replaced a background full-conversation scan that ran at
	// boot on every workspace, whether or not the finder was ever
	// opened. Returning nil (no client, or a failed request) leaves
	// the finder showing local matches only, which is what it showed
	// before this existed.
	SearchRemote(query string) []RoomFinderItem

	// MessagingCapability probes whether roomID can be sent a
	// message at all. Returns a Cmd whose resolved Msg is
	// RoomMessagingCapabilityMsg. Costs a round trip, so only call
	// it for a room already known to be an app/bot DM.
	MessagingCapability(roomID ids.RoomID) Cmd

	// SetFavourite stars or un-stars roomID's conversation in teamID's
	// workspace (stars.add / stars.remove). The team is the one the
	// user was LOOKING at when the request was made, not whichever the
	// backend holds active by the time the command runs. Returns a Cmd
	// whose resolved Msg is RoomFavouriteSetMsg; the requesting path
	// applies the sidebar move optimistically and reverts on the error.
	SetFavourite(teamID ids.TeamID, roomID ids.RoomID, favourite bool) Cmd

	// SetMuted mutes or unmutes roomID's conversation in teamID's workspace.
	// Returns a Cmd whose resolved Msg is RoomMutedSetMsg.
	SetMuted(teamID ids.TeamID, roomID ids.RoomID, muted bool) Cmd

	// Info fetches roomID's details in workspace teamID (the one the
	// user is looking at). Blocking; callers run it from a tea.Cmd with
	// a bounded context.
	Info(ctx context.Context, teamID ids.TeamID, roomID ids.RoomID) (RoomInfo, error)
}

// SearchService runs message searches. SearchRoom queries the local
// FTS cache for one room; SearchWorkspace queries Matrix's
// workspace search for the active workspace.
type SearchService interface {
	// SearchRoom returns a RoomSearchResultsMsg for query in
	// roomID's cached history.
	SearchRoom(roomID ids.RoomID, query string) Msg
	// SearchWorkspace returns a WorkspaceSearchResultsMsg for query
	// across the active workspace (server-side).
	SearchWorkspace(query string) Msg
}

// FileService moves files between the user and Matrix.
type FileService interface {
	// Upload sends attachments to roomID (threadTS for a thread
	// reply); caption goes on the last one. The returned Cmd yields
	// UploadResultMsg; progress arrives separately as UploadProgressMsg.
	Upload(roomID, threadTS, caption string, attachments []PendingAttachment) Cmd

	// Download saves the auth-gated file at url locally and returns its
	// path. name is the file's display name.
	Download(ctx context.Context, url, name string) (string, error)
}

// ClipboardFormat selects what DesktopService.ReadClipboard returns.
type ClipboardFormat int

const (
	ClipboardText ClipboardFormat = iota
	ClipboardImage
)

// DesktopService is the host OS: launching apps, the system clipboard,
// the filesystem, and the external status command.
type DesktopService interface {
	// Open hands target (a URL or file path) to the OS default handler.
	Open(target string) error

	// ReadClipboard returns the clipboard contents in format f, or nil.
	ReadClipboard(f ClipboardFormat) []byte

	// Stat describes the file at path.
	Stat(path string) (fs.FileInfo, error)

	// SaveThread writes the thread as Markdown to the export directory
	// and returns the file's path.
	SaveThread(parent MessageItem, replies []MessageItem, userNames, roomNames map[string]string, roomName string) (string, error)

	// ReportStatus mirrors the unread state onto the user's configured
	// status command, if any.
	ReportStatus(unread, otherUnread, mentions int, workspace, title string)
}

// EditorService runs the user's external editor over a compose draft,
// handed over in a temp file.
type EditorService interface {
	// WriteDraft saves text to a new temp file and returns its path.
	WriteDraft(text string) (path string, err error)

	// Edit returns a Cmd that suspends the TUI while argv edits path.
	// done builds the message delivered once the editor exits; its
	// error has an ExitCode method when the editor ran and exited
	// non-zero.
	Edit(argv []string, path string, done func(err error) Msg) Cmd

	// TakeDraft reads the edited draft back and removes the file, even
	// when the read fails.
	TakeDraft(path string) (string, error)
}

// PresenceService sets the user's own status and broadcasts typing.
type PresenceService interface {
	// SetStatus applies a presence-menu choice; snoozeMinutes is set
	// for PresenceSnooze.
	SetStatus(action PresenceAction, snoozeMinutes int)

	// SetCustomStatus sets the user's own status text and emoji on the
	// active workspace; expiration is Unix seconds, 0 for no expiry.
	SetCustomStatus(text, emoji string, expiration int64)

	// RecentStatuses fetches the user's recent statuses in workspace
	// teamID, newest first. Blocking; call it from a tea.Cmd.
	RecentStatuses(teamID string) ([]RecentStatus, error)

	// SendTyping broadcasts a typing indicator for roomID. Called off
	// the Update goroutine.
	SendTyping(roomID string)
}

// SettingsService persists the user's display preferences.
type SettingsService interface {
	// SaveTheme persists a theme choice. For ThemeScopeWorkspace, teamID
	// is the workspace the choice belongs to: the one the UI showed when
	// the user chose. It can differ from the active workspace, which
	// changes before the UI shows a switch. ThemeScopeGlobal ignores it.
	SaveTheme(teamID, name string, scope ThemeScope)
	SaveSidebarWidth(width int)
}

// SuppressionService holds the rules that hide authors' messages
// (see SuppressRule), per workspace. Rules is a local read, called
// whenever a pane takes messages. Add and Remove persist the change
// (config.toml) and make it effective for notifications and unread
// marking; on error nothing changed.
type SuppressionService interface {
	Rules(teamID string) *Suppression
	Add(teamID string, rule SuppressRule) error
	Remove(teamID string, rule SuppressRule) error
}

// UnreadService reads the unread state the sidebar and workspace rail
// render. Both methods are local reads, called at render time.
type UnreadService interface {
	// RoomReadStates returns the active workspace's per-room read
	// state, keyed by room ID.
	RoomReadStates() map[string]ReadState

	// UnreadWorkspaces returns the IDs of workspaces with at least one
	// room their sidebar would show as unread.
	UnreadWorkspaces() []string
}

// ProfileService fetches other users' full profiles for the user
// profile dialog: the fields the App's own cached identity data (e.g.
// display names) doesn't carry — title, pronouns, timezone, email,
// phone. Implementations are wired by cmd/mtx/main.go.
type ProfileService interface {
	// Profile fetches userID's profile in workspace teamID. Blocking;
	// callers run it from a tea.Cmd with a bounded context. Returns a
	// *RateLimitedError (wrapped) when Matrix rate-limits the request.
	Profile(ctx context.Context, teamID, userID string) (UserProfile, error)
	// Cached returns userID's profile if a recent fetch is on hand, with
	// no network call. The dialog shows it at once and still runs
	// Profile as a refresh, because parts of a profile (the presence a
	// person is in) change faster than the cache's lifetime.
	Cached(teamID, userID string) (UserProfile, bool)
}

// WorkspaceService switches the active workspace.
type WorkspaceService interface {
	// Switch makes teamID active and returns WorkspaceSwitchedMsg (or
	// nil if the workspace isn't connected).
	Switch(teamID string) Msg
}

// AvatarService renders user avatars for the message panes.
type AvatarService interface {
	// Avatar returns the rendered half-block avatar for userID, or ""
	// while it isn't available yet.
	Avatar(userID string) string
	// ReplyAvatar is the small avatar of a thread's reply row, or ""
	// while it isn't available (or the protocol can't draw one).
	ReplyAvatar(userID string) string
}

// SixelAvatarService is an AvatarService that can also hand out an
// avatar as a sixel image, on a terminal that draws sixel. Optional:
// the App checks for it, and without it avatars stay half-block there.
type SixelAvatarService interface {
	AvatarService
	// SixelAvatar returns userID's avatar as sixel bytes and the key
	// that identifies them to the painter, or ok false while it isn't
	// available. Avatar keeps returning the half-block form, which the
	// panes draw where the sixel image cannot be (a pane edge cuts it).
	SixelAvatar(userID string) (key string, bytes []byte, ok bool)
}

// ImageFetcher downloads and caches remote images for inline rendering
// and keeps pre-encoded renders of them. *image.Fetcher implements it.
//
// Deliberate exemption from the boundary internal/ui/boundary_test.go
// enforces elsewhere: this port's vocabulary
// (imgpkg.FetchRequest/FetchResult/Protocol/Render/KittyRenderer) is
// borrowed directly from internal/image rather than mirrored as core
// types, because internal/image's own protocol-negotiation surface
// (sixel/Kitty capability detection, incremental decode) would have to
// be duplicated in core to avoid it. Revisit if that cost stops being
// worth it — see TestCoreDoesNotImportTUIOrDirectIO.
type ImageFetcher interface {
	Fetch(ctx context.Context, req imgpkg.FetchRequest) (imgpkg.FetchResult, error)
	Cached(key string, target image.Point) (image.Image, bool)
	Prerendered(key string, cellTarget image.Point, proto imgpkg.Protocol) (imgpkg.Render, bool)
	ConfigurePrerender(proto imgpkg.Protocol)
	ConfigurePrerenderKitty(kr *imgpkg.KittyRenderer)
	// InvalidatePrerender drops the prerendered encoded-image cache.
	// The cache is keyed by (key, cellTarget, proto), so a cell-size
	// change in pixels leaves entries whose encoded bytes no longer
	// match their cell footprint; the host calls this when it
	// re-points the image encoders (CellMetricsChangedMsg's handler).
	InvalidatePrerender()
}
