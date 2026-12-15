package core

import (
	"fmt"
	"time"

	"mtx/internal/core/blocks"
	"mtx/internal/ids"
)

// The values that cross between the engine and the TUI. Most began life
// in a TUI package, which still exposes them under their old names as
// aliases.

// ForwardResult identifies the message Matrix posted in the destination.
// Text is the source permalink; preview attachments arrive via WebSocket.
type ForwardResult struct {
	TS   ids.MessageTS
	Text string
}

// MessageItem is one message as the TUI displays it.
type MessageItem struct {
	TS         string
	UserName   string
	UserID     string
	Text       string
	Timestamp  string // formatted display time (e.g. "3:04 PM")
	DateStr    string // date string for grouping (e.g. "2026-04-23")
	ThreadTS   string
	ReplyCount int
	// ReplyUsers are the thread's repliers, drawn as small avatars on
	// the channel pane's reply row.
	ReplyUsers  []string
	Reactions   []ReactionItem
	Attachments []Attachment
	IsEdited    bool
	// Delivery is how far one of the user's own messages has got, on
	// services that report it (bridged networks such as Signal). The
	// zero value shows nothing.
	Delivery Delivery
	// Subtype is an optional engine-supplied message kind. The Matrix
	// engine leaves it empty; the field is kept for other engines and
	// for stored data.
	Subtype string

	// Blocks holds parsed rich blocks for engines that send them (Slack
	// Block Kit, as used by some bridges). The Matrix engine does not
	// populate it.
	Blocks []blocks.Block

	// LegacyAttachments holds parsed entries from a legacy `attachments`
	// field (color stripe + title + fields style bot cards). The Matrix
	// engine does not populate it.
	LegacyAttachments []blocks.LegacyAttachment

	// Ephemeral marks a message only the current user can see. The
	// Matrix engine does not emit ephemeral timeline events.
	Ephemeral bool

	// BotID is the app or bot ID that posted the message, empty for a
	// person's message.
	BotID string
}

// ApplyChange takes the content fields of c, a message_changed echo of
// this message: Text, IsEdited, Blocks, LegacyAttachments and
// Attachments. Everything else (reactions, reply count, author, time) is
// kept, because the echo does not carry it. The one place that decides
// which fields a change replaces; both panes call it.
func (m *MessageItem) ApplyChange(c MessageItem) {
	m.Text = c.Text
	m.IsEdited = c.IsEdited
	m.Blocks = c.Blocks
	m.LegacyAttachments = c.LegacyAttachments
	m.Attachments = c.Attachments
}

// Delivery is the progress of an own message toward its recipients.
type Delivery uint8

const (
	DeliveryNone      Delivery = iota // not reported: no indicator
	DeliverySent                      // accepted by the server
	DeliveryDelivered                 // reached a recipient's device
	DeliveryRead                      // a recipient has read it
	DeliveryFailed                    // the service rejected it
)

// Update is d after a status report of next. Reports normally only
// advance a message, but a bridge may report failure after "sent" (or
// success after a retry), so they replace d — except that nothing
// undoes a read, which reports for earlier stages can arrive after.
func (d Delivery) Update(next Delivery) Delivery {
	if d == DeliveryRead || next == DeliveryNone {
		return d
	}
	return next
}

// Read is d once a recipient has read past the message. A message with
// no status, or one that failed, is unaffected.
func (d Delivery) Read() Delivery {
	if d == DeliverySent || d == DeliveryDelivered {
		return DeliveryRead
	}
	return d
}

// Attachment represents a file or image attached to a message.
// Kind is "image" for image/* mimetypes, "file" otherwise.
// URL is the user-facing permalink (preferred) or fallback to url_private.
type Attachment struct {
	Kind string // "image" or "file"
	Name string // display filename / title
	URL  string // permalink (preferred) or url_private

	// DownloadURL is the auth-gated url_private, used by the `d`
	// download keybinding. Size is the file size in bytes (0 when
	// Matrix didn't provide one); shown in the file picker.
	DownloadURL string
	Size        int64

	// Populated only for Kind == "image":
	FileID string      // Matrix file ID for cache key
	Mime   string      // e.g. "image/png"
	Thumbs []ThumbSpec // sorted ascending; empty for non-image
}

// ThumbSpec is one Matrix thumbnail variant.
//
// This is intentionally distinct from image.ThumbSpec in the internal/image
// package to avoid coupling message data to the image package's internal
// type. A converter helper bridges the two where needed.
type ThumbSpec struct {
	URL string
	W   int
	H   int
}

type ReactionItem struct {
	Emoji      string // emoji name without colons, e.g. "thumbsup"
	Count      int
	HasReacted bool     // whether the current user has reacted with this emoji
	UserIDs    []string // user IDs who reacted with this emoji
}

// ChannelFinderItem represents a searchable channel/DM entry.
type ChannelFinderItem struct {
	ID       string
	Name     string
	Type     string // channel, dm, group_dm, private, threads
	Presence string // for DMs: active, away
	Joined   bool   // true if the user is already a member; false for browseable public channels
	// DMUserID is the peer's user ID for a one-to-one DM or app DM, empty
	// for everything else. Hiding deactivated users matches on it.
	DMUserID string
	// LastVisited is the unix timestamp (seconds) of the user's most
	// recent visit to this channel; 0 means never visited. Drives the
	// recency-based sort used by filter(): empty-query order is by
	// LastVisited DESC, and on a query LastVisited breaks ties within
	// a match tier.
	LastVisited int64
	// Synthetic marks non-channel destinations (e.g. "Threads") that
	// the finder pins above real channels under empty-query and that
	// callers route differently (e.g. activating a view rather than
	// opening a channel). These items are preserved across SetItems
	// and SetBrowseable mutations so the finder always offers them.
	Synthetic bool
}

// EmojiEntry represents an emoji with its name and Unicode character.
type EmojiEntry struct {
	Name    string // e.g. "thumbsup"
	Unicode string // e.g. "\U0001f44d"
}

// PendingAttachment is a file (or in-memory image) waiting to be
// uploaded with the next send. Bytes and Path are mutually exclusive:
// Bytes is set for clipboard-pasted images; Path is set for
// file-path-pasted files (read at upload time, not at attach time).
type PendingAttachment struct {
	Filename string
	Bytes    []byte // non-nil for clipboard images
	Path     string // non-empty for file-path attachments
	Mime     string
	Size     int64
}

// PresenceAction is the high-level operation the user picked in the
// presence menu.
type PresenceAction int

const (
	PresenceSetActive PresenceAction = iota
	PresenceSetAway
	PresenceSnooze       // SnoozeMinutes is set
	PresenceCustomSnooze // opens the custom-snooze input; never reaches the engine
	PresenceEndDND
	PresenceSetWFH      // custom status preset: "Working from home"
	PresenceSetVacation // custom status preset: "On vacation"
	PresenceClearStatus // clears the profile status text/emoji; leaves presence/DND alone
	PresenceSetCustom   // opens the status dialog; the status itself goes through SetCustomStatus
	PresenceSetRecent   // re-applies a recent status from Matrix's list; goes through SetCustomStatus
)

// ThemeScope identifies whether a theme selection should be saved to
// the active workspace or to the global default.
type ThemeScope int

const (
	ThemeScopeGlobal ThemeScope = iota
	ThemeScopeWorkspace
)

// ReadState captures the per-channel read-state values that drive the
// unread dot, the mention badge, and the "new messages" line. It is the
// canonical type for passing read state across package boundaries.
type ReadState struct {
	LastReadTS string
	HasUnread  bool
	// LatestTS is the newest message timestamp the cache recorded for
	// the conversation (channels.latest_synced_ts), or empty when none
	// is known. DM ordering uses it before LastReadTS so a recent
	// message outranks an older read mark.
	LatestTS string
	// MentionCount is the number of unread direct mentions: an explicit
	// @user or an @here/@channel/@everyone broadcast. For DMs and group
	// DMs (Matrix's ims and mpims), client.counts is believed to report
	// every unread message here, which is what makes the sidebar badge
	// match the official client without a client-side branch — that
	// reading is unverified against a live capture; see UnreadInfo's doc
	// in internal/matrix/client.go. Rendering gates it on HasUnread.
	MentionCount int
}

// ThreadSummary is one row in the Threads view: a thread the user is
// involved in (authored, replied to, or @-mentioned in). Computed from
// the local cache; v1 has no Matrix-side authoritative data.
type ThreadSummary struct {
	ChannelID    string
	ChannelName  string
	ChannelType  string // "channel" | "private" | "dm" | "group_dm"
	ThreadTS     string
	ParentUserID string
	ParentText   string
	ParentTS     string
	ReplyCount   int // number of replies (does not count the parent)
	LastReplyTS  string
	LastReplyBy  string
	Unread       bool
}

// ActivityItem is a flattened, UI-friendly representation of one entry
// in the Activity view. The Matrix engine answers it from the local
// database (mentions and highlights), so the UI never touches raw event
// JSON.
type ActivityItem struct {
	Key       string // stable dedupe/selection id
	Type      string // entry kind; the Matrix engine reports "at_user"
	IsUnread  bool
	IsBot     bool
	FeedTS    string // sort key (newest first)
	ChannelID string // resolved target channel
	TS        string // resolved target message ts
	ThreadTS  string // set when the event is a thread reply (thread root)
	AuthorID  string // message author; "" when unknown
	Reaction  string // emoji short name, for a reaction entry
	Subtype   string // engine-specific subtype; "" for Matrix
}

// ActivityMessage is a hydrated message body for one activity ref
// (channel + ts). The Matrix engine resolves the body from the event
// it already stores; other engines may fetch it separately.
type ActivityMessage struct {
	Text   string
	UserID string
}

// ActivityMsgKey is the map key for a hydrated activity message,
// combining channel ID and message ts. Shared by the Matrix client and
// the activity view so both sides agree on the lookup key.
func ActivityMsgKey(channelID, ts string) string {
	return channelID + "\x00" + ts
}

// UserProfile is a Matrix user's profile, as returned by
// ProfileService. Handle, RealName and DisplayName are the identity
// fields; the UI caches only display names it already has locally.
type UserProfile struct {
	UserID, TeamID, Handle, RealName, DisplayName string
	Title, Pronouns, Email, Phone                 string
	TZ                                            string // IANA name; "" = unknown
	TZAbbrev                                      string // "PDT"; "" when none or numeric
	TZOffset                                      int    // seconds east of UTC
	IsBot, Deleted                                bool
}

// ChannelInfo is a conversation's details, as fetched by
// ChannelService.Info. Topic and Purpose are Matrix mrkdwn; zero fields
// are unknown or unset.
type ChannelInfo struct {
	Topic, Purpose string
	Members        int
	Created        time.Time
}

// RateLimitedError is how adapters report Matrix rate limiting, so the
// UI never imports matrix-go.
type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("rate limited, retry after %s", e.RetryAfter)
}

// CommandError is how adapters report Matrix refusing a slash command
// (chat.command's {"ok":false,"error":Code}), so the UI never parses
// Matrix error strings. Code is Matrix's, e.g. "unknown_command".
type CommandError struct {
	Code string
}

func (e *CommandError) Error() string { return e.Code }

// AttachmentRefusedError is how adapters report that a link preview was
// certainly not removed: Matrix refused (an ok:false that leaves nothing
// done), rate limited the call, or the call was never sent. Reason is
// Matrix's error code, or a few words when there is none. Any other error
// from MessageService.RemoveAttachment leaves it unknown whether Matrix
// acted.
type AttachmentRefusedError struct {
	Reason string
}

func (e *AttachmentRefusedError) Error() string { return e.Reason }

// Theme holds the user's color overrides from config.
type Theme struct {
	Primary     string `toml:"primary"`
	Accent      string `toml:"accent"`
	Warning     string `toml:"warning"`
	Error       string `toml:"error"`
	Background  string `toml:"background"`
	Surface     string `toml:"surface"`
	SurfaceDark string `toml:"surface_dark"`
	Text        string `toml:"text"`
	TextMuted   string `toml:"text_muted"`
	Border      string `toml:"border"`
}

// RecentStatus is one entry of the user's recent statuses, as Matrix's
// own clients list them (users.customStatus.list). Emoji is ":name:" or
// "". Created and Expire are Unix seconds; Expire is 0 when the status
// never cleared.
type RecentStatus struct {
	Text, Emoji     string
	Created, Expire int64
}

// Expiry is when this status clears if set again at now: the same
// length as the first time, or 0 when it had none.
func (r RecentStatus) Expiry(now time.Time) int64 {
	if r.Created <= 0 || r.Expire <= r.Created {
		return 0
	}
	return now.Unix() + r.Expire - r.Created
}
