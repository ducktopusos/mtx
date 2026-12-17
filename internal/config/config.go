package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
	"mtx/internal/core"
)

type Config struct {
	General       General       `toml:"general"`
	Appearance    Appearance    `toml:"appearance"`
	Animations    Animations    `toml:"animations"`
	Notifications Notifications `toml:"notifications"`
	Cache         CacheConfig   `toml:"cache"`
	Sidebar       Sidebar       `toml:"sidebar"`
	Compose       Compose       `toml:"compose"`
	Marks         Marks         `toml:"marks"`
	Theme         Theme         `toml:"theme"`
}

type Compose struct {
	// Editor is the Ctrl+E fallback when $VISUAL/$EDITOR are unset.
	Editor string `toml:"editor"`
	// VimMode gives the composer a vi normal mode: Esc in insert mode
	// keeps focus in the composer for vi editing (dd, cw, u...), and a
	// second Esc leaves it.
	VimMode bool `toml:"vim_mode"`
	// StayInInsertAfterSend keeps the composer focused and in insert
	// mode after Enter sends a message, so several messages can be
	// typed in a row without pressing `i` before each one. Default off:
	// sending drops back to normal mode, the vim convention.
	StayInInsertAfterSend bool `toml:"stay_in_insert_after_send"`
}

type General struct {
	// DownloadDir is where file attachments downloaded via the `d`
	// keybinding are saved. Defaults to "~/Downloads". A leading "~"
	// is expanded against the user's home directory at load time;
	// other paths (absolute or relative) are used as-is.
	DownloadDir string `toml:"download_dir"`
	// HideDeactivatedUsers hides deactivated people from the sidebar's DM
	// rows, the room finder, the new-message picker and the @ and #
	// autocompletes, as the Matrix desktop client does. A plain bool:
	// Load decodes over Default(), which sets it to true, so an explicit
	// false reads back correctly.
	HideDeactivatedUsers bool `toml:"hide_deactivated_users"`
	// WorkspacePickerVimKeys opens the :ws picker in navigation mode:
	// j/k move the highlight and / starts the name filter, as in the
	// help overlay. Default off: typing filters straight away.
	WorkspacePickerVimKeys bool `toml:"workspace_picker_vim_keys"`
	// ImageLoading decides which message images (file thumbnails, Block
	// Kit images, link-preview images) load without asking:
	//   "trusted" (default) images Slack serves (files.slack.com,
	//             *.slack-edge.com) and trusted_image_hosts load; any
	//             other host shows a "not loaded" line until allowed
	//             with I
	//   "confirm" every message image waits for I
	//   "off"     no message image loads; each stays a link
	// Avatars and custom emoji are not affected (Slack assigns their
	// URLs). An unrecognised value is treated as "confirm".
	ImageLoading string `toml:"image_loading"`
	// TrustedImageHosts are extra hosts whose images load in "trusted"
	// mode, each also covering its subdomains (e.g. "githubassets.com").
	// Only https URLs load without asking.
	TrustedImageHosts []string `toml:"trusted_image_hosts"`
}

type Appearance struct {
	Theme string `toml:"theme"`
	// TransparentBackground drops the background colour of the base
	// surfaces (panes, sidebar, rail, status bar, startup splash), so the
	// terminal's own background, and its opacity and blur, show through.
	// Selection, badges, the composer and dialogs keep their colours.
	// Default off.
	TransparentBackground bool   `toml:"transparent_background"`
	TimestampFormat       string `toml:"timestamp_format"`
	ShowAvatars           bool   `toml:"show_avatars"`
	// ThreadAvatars also draws avatars in the thread pane (needs
	// ShowAvatars). Default on.
	ThreadAvatars bool `toml:"thread_avatars"`
	// ShowWorkspaceRail draws the workspace rail on the left. false hides
	// it at startup (ctrl+g toggles it), and the status bar then shows the
	// active workspace's initials. With one workspace the rail is never
	// drawn. Default on.
	ShowWorkspaceRail bool `toml:"show_workspace_rail"`
	// ImageProtocol controls how inline images are rendered.
	// One of: "auto", "kitty", "sixel", "halfblock", "off".
	ImageProtocol string `toml:"image_protocol"`
	// KittyPlacement says who turns kitty image placeholders into
	// pixels when the protocol is kitty: "native" (the terminal, as on
	// kitty and Ghostty), "emulated" (mtx paints direct placements, for
	// terminals with kitty graphics but no unicode placeholders, such
	// as WezTerm), or "auto" (default: emulated on WezTerm, native
	// elsewhere). Always native under tmux or zellij. Clamped to those
	// three at load time.
	KittyPlacement string `toml:"kitty_placement"`
	// MaxImageRows caps the height of inline images in terminal rows.
	MaxImageRows int `toml:"max_image_rows"`
	// MaxImageCols caps the width of inline images in terminal columns.
	// If 0 or unset, defaults to 60. The image is also bounded by the
	// available message-pane width when narrower.
	MaxImageCols int `toml:"max_image_cols"`
	// MouseWheelLines controls how many lines the viewport scrolls per
	// mouse-wheel notch. Higher = faster scroll. Defaults to 3 (typical
	// terminal behavior). Clamped to >= 1 at load time.
	MouseWheelLines int `toml:"mouse_wheel_lines"`
	// ClickOpensThread makes a plain click on a message open its
	// thread, like Enter. Off: a click only selects the message, for
	// people who read with the cursor (#197). Default on; Load decodes
	// over Default(), so an explicit false reads back.
	ClickOpensThread bool `toml:"click_opens_thread"`
	// ColoredUsernames, when true, colors each user's name deterministically
	// by hashing their user ID — mirroring how Matrix clients assign stable
	// per-user colors. Default off.
	ColoredUsernames bool `toml:"colored_usernames"`
	// ReplyAvatars draws the reply row under a thread parent as Matrix
	// does: the repliers' avatars (kitty graphics only), then "N
	// replies". Default off.
	ReplyAvatars bool `toml:"reply_avatars"`
	// Compact makes everything more compact: hides avatars, renders
	// user name on the same line as the message, disables extra space
	// between messages, and reduces padding wherever possible.
	Compact bool `toml:"compact"`
}

type Animations struct {
	TypingIndicators bool `toml:"typing_indicators"`
}

type Notifications struct {
	Enabled bool `toml:"enabled"`
	// OnActiveChannel also notifies for messages in the currently open room.
	OnActiveChannel bool `toml:"on_active_channel"`
	// NotifyCommand, when set, runs instead of the built-in OS notification.
	// It is executed via `sh -c` with the notification's title and body exposed
	// as $MTX_TITLE and $MTX_BODY. Example:
	//   notify_command = 'terminal-notifier -title "$MTX_TITLE" -message "$MTX_BODY"'
	NotifyCommand string `toml:"notify_command"`
	// StatusCommand, when set, runs on every unread-state change (a message
	// arrives, a room is read) so an external surface (a status bar, tmux, a
	// multiplexer sidebar) can mirror mtx's unread state. Executed via `sh -c`
	// with these variables set:
	//   $MTX_UNREAD        unread rooms in the active workspace (mute-filtered)
	//   $MTX_OTHER_UNREAD  unread count across other workspaces
	//   $MTX_MENTIONS      mentions, @here/@room and unread DM messages
	//                      in the active workspace (the sidebar's mention
	//                      badges added up, muted rooms included)
	//   $MTX_WORKSPACE     active workspace name
	//   $MTX_TITLE         the window-title string, e.g. "mtx SW (3) +1"
	StatusCommand string `toml:"status_command"`
}

type CacheConfig struct {
	MessageRetentionDays int `toml:"message_retention_days"`
	MaxDBSizeMB          int `toml:"max_db_size_mb"`
	// MaxImageCacheMB caps the on-disk/in-memory image cache size in MB.
	MaxImageCacheMB int64 `toml:"max_image_cache_mb"`
	// IdentityTTLDays is how long a resolved user or bot identity (name
	// and avatar) is trusted before the next sighting refetches it, so
	// renames and new avatars show up. 0 never refreshes.
	IdentityTTLDays int `toml:"identity_ttl_days"`
}

// Sidebar holds preferences governing what appears in the room
// sidebar.
type Sidebar struct {
	// MentionPills floats Matrix's "Unread mentions" pills on the
	// sidebar's top/bottom row while a room with an unread mention
	// is scrolled out of view. Default off.
	MentionPills bool `toml:"mention_pills"`
	// HideInactiveAfterDays auto-hides rooms (of any type) whose
	// last_read_ts is older than this many days. Set to 0 to disable.
	// Rooms with unread messages and the currently-selected room
	// are never hidden regardless of this setting.
	HideInactiveAfterDays int `toml:"hide_inactive_after_days"`
	// SortDMsByRecency orders DMs and group DMs by recent activity
	// (unread first) instead of by name, as Matrix does. Default on.
	SortDMsByRecency bool `toml:"sort_dms_by_recency"`
	// SortRooms orders rooms within each section: "recent" by
	// recent activity or "alphabetical" (default) by name.
	SortRooms string `toml:"sort_rooms"`
	// RightAlignBadges puts mention badges, and the Threads and Activity
	// counts drawn as badges, at the right end of their rows, as Slack
	// does. Default off.
	RightAlignBadges bool `toml:"right_align_badges"`
	Width            int  `toml:"width"`
	// RoomIndent indents the rows under each section header by this
	// many cells, as Matrix does (0-6). Default 0.
	RoomIndent int `toml:"room_indent"`
	// MatrixStyle draws the sidebar as Matrix does: no "▾" on expanded
	// headers, regular-weight headers, no unread dot, and names sorted
	// ignoring punctuation. Default off.
	MatrixStyle bool `toml:"matrix_style"`
	// PrivateGlyph replaces "◆" before private rooms (e.g. a lock).
	PrivateGlyph string `toml:"private_glyph"`
	// ActiveOnly hides conversations with no activity in 30 days, in
	// every section, like Matrix's "Active only" filter. Default off.
	ActiveOnly bool `toml:"active_only"`
	// MouseResize lets a drag of the sidebar's right border resize it.
	// Default off.
	MouseResize bool `toml:"mouse_resize"`
	// StartCollapsed starts every sidebar section collapsed. Default off.
	StartCollapsed bool `toml:"start_collapsed"`
	// ShowUnreadInCollapsed keeps a collapsed section's unread rooms
	// (and the open room) visible under its header. Default off.
	ShowUnreadInCollapsed bool `toml:"show_unread_in_collapsed"`
	// EnterKeepsFocus leaves focus where it is when Enter opens a
	// conversation, the Threads or Activity row, or (in the workspace
	// rail) a workspace, so j/k and Enter can skim them; l moves on.
	// Default off: focus moves to the messages pane.
	EnterKeepsFocus bool `toml:"enter_keeps_focus"`
}

// Marks holds preferences for vim-style marks.
//
// The two options default in OPPOSITE directions, and the defaults are
// deliberately expressed differently:
//
//   - persist_all is a plain bool whose zero value (false) is already
//     the right default — lowercase marks are session-only unless
//     explicitly persisted.
//   - show_jump_overlay is a *bool so "unset" (nil, resolved to true
//     by EffectiveShowJumpOverlay) is distinguishable from an explicit
//     false, A plain bool would give the wrong default for it.
type Marks struct {
	// PersistAll, when true, writes lowercase marks to the marks table
	// as well as the session tier, so they survive a restart. Default
	// off.
	PersistAll bool `toml:"persist_all"`
	// ShowJumpOverlay, when false, runs the ' chord as the silent
	// pending-key flow instead of opening the marks overlay. It never
	// affects :marks, which always shows the overlay. Default on.
	ShowJumpOverlay *bool `toml:"show_jump_overlay"`
}

type Theme = core.Theme

func Default() Config {
	return Config{
		General: General{
			DownloadDir:          "~/Downloads",
			HideDeactivatedUsers: true,
			ImageLoading:         "trusted",
		},
		Appearance: Appearance{
			Theme:            "nord",
			TimestampFormat:  "3:04 PM",
			ThreadAvatars:    true,
			ImageProtocol:    "auto",
			KittyPlacement:   "auto",
			MaxImageRows:     20,
			MaxImageCols:     60,
			MouseWheelLines:  3,
			ClickOpensThread: true,
			// Hidden with one workspace regardless (#216).
			ShowWorkspaceRail: true,
		},
		Animations: Animations{
			TypingIndicators: true,
		},
		Notifications: Notifications{
			Enabled: true,
		},
		Cache: CacheConfig{
			MessageRetentionDays: 30,
			MaxDBSizeMB:          500,
			MaxImageCacheMB:      200,
			IdentityTTLDays:      7,
		},
		Sidebar: Sidebar{
			HideInactiveAfterDays: 30,
			SortDMsByRecency:      true,
			SortRooms:             "alphabetical",
		},
	}
}

func Load(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	// Clamp MouseWheelLines: 0 (unset, after a user supplied a partial
	// [appearance] block without this key) and negative values both fall
	// back to the default. >= 1 to guarantee scroll progress per notch.
	if cfg.Appearance.MouseWheelLines < 1 {
		cfg.Appearance.MouseWheelLines = 3
	}

	// Clamp KittyPlacement to {"auto", "native", "emulated"}, ignoring
	// case and spaces. Empty (unset) and any unrecognized value fall
	// back to "auto".
	switch p := strings.ToLower(strings.TrimSpace(cfg.Appearance.KittyPlacement)); p {
	case "auto", "native", "emulated":
		cfg.Appearance.KittyPlacement = p
	default:
		cfg.Appearance.KittyPlacement = "auto"
	}

	// Clamp SortRooms to {"recent", "alphabetical"}, ignoring case
	// and spaces. Empty (unset) and any unrecognized value fall back to
	// "alphabetical".
	switch v := strings.ToLower(strings.TrimSpace(cfg.Sidebar.SortRooms)); v {
	case "recent", "alphabetical":
		cfg.Sidebar.SortRooms = v
	default:
		cfg.Sidebar.SortRooms = "alphabetical"
	}

	// Normalise ImageLoading. Unset means the default; an unknown value
	// (a typo of "off", say) takes the strict side, so a mistake shows
	// prompts instead of silently loading images.
	switch il := strings.ToLower(strings.TrimSpace(cfg.General.ImageLoading)); il {
	case "":
		cfg.General.ImageLoading = "trusted"
	case "trusted", "confirm", "off":
		cfg.General.ImageLoading = il
	default:
		cfg.General.ImageLoading = "confirm"
	}

	// Expand a leading "~" in download_dir against the real home
	// directory. If the home directory can't be resolved (e.g. $HOME
	// unset), fall back to the pre-configurable-directory default
	// rather than writing downloads into a literal "~" folder.
	if expanded, err := expandHome(cfg.General.DownloadDir); err == nil {
		cfg.General.DownloadDir = expanded
	} else {
		cfg.General.DownloadDir = filepath.Join(os.TempDir(), "slk-files")
	}

	return cfg, nil
}

// expandHome expands a leading "~" in path to the user's home
// directory (e.g. "~/Downloads" -> "/home/alice/Downloads"). Paths
// not beginning with "~" or "~/" are returned unchanged. Returns an
// error if path needs expansion but the home directory can't be
// resolved.
func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, path[2:]), nil
}

// EffectiveShowJumpOverlay returns whether the ' chord shows the marks
// overlay: an explicit [marks].show_jump_overlay wins when set,
// otherwise the default is on. The :marks command ignores this — it
// always opens the overlay.
func (c Config) EffectiveShowJumpOverlay() bool {
	if c.Marks.ShowJumpOverlay != nil {
		return *c.Marks.ShowJumpOverlay
	}
	return true
}
