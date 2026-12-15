# Features

This page describes what the Matrix engine implements today. For features that
exist in the interface but are not backed by Matrix yet, see
[Tradeoffs and Non-Goals](Tradeoffs-and-Non-Goals.md).

## Account and spaces

mtx runs one Matrix account. The engine keeps syncing, decrypts encrypted
rooms, and stores rooms, events, receipts and encryption state in SQLite.

The workspace rail has one entry for rooms that are in no space, then one entry
for each top-level space. A room inside a subspace belongs to the top-level
space above it. A room in several spaces appears in each. `1`–`9` switch
entries. `ctrl+g` hides or shows the rail.

Switching an entry filters the sidebar to that space's rooms. The account,
encryption state and background sync do not change.

## Rooms and direct messages

The sidebar groups rooms into **Channels** and **Direct Messages**, with
section headers that collapse with `space`. A one-to-one or group DM appears in
the DM section. Unread rooms show a dot, mentions show a count badge, and muted
rooms are drawn muted and stay off the rail's unread dots.

Selecting a room marks it read and sends a read receipt. A DM with a
deactivated account is hidden when `general.hide_deactivated_users` is on.

`ctrl+t` or `ctrl+p` opens the fuzzy room finder. It lists rooms mtx knows
and pending invites.

## Reading messages

Messages arrive over sync and render newest at the bottom. The pane supports:

- Plain and formatted text: bold, italic, strike-through, inline code, code
  blocks, quotes, lists, headings and links, converted from Matrix HTML.
- Emote messages (`/me`) in italics.
- Replies, with the quoted parent line Matrix puts in the fallback.
- Edits and redactions applied in place.
- Reactions drawn as pills under the message.
- Thread replies counted under the parent.
- File, image, audio and video attachments as rows with a size.
- Inline images, with a full-screen preview.
- Avatars from Matrix member state, or a coloured initial tile when a user has
  none or the image is still loading.
- Day separators and a "new messages" landmark.

`/` searches the room's loaded history and highlights matches. `n` and `N`
move through them. `ctrl+f` opens workspace search across rooms in the active
space. Both use the local Matrix message index; they do not ask the homeserver.

## Writing messages

`i` enters insert mode on the focused composer. Enter sends.

The composer supports:

- Multi-line text, with a configurable vi normal mode.
- `@` user mentions and `#` room autocomplete. Selecting a room inserts a
  clickable room mention; selecting a user inserts a mention.
- Emoji shortcodes such as `:smile:`.
- Markdown-style input that becomes Matrix formatted text.
- Several attachments with one caption. The caption is sent as a text message
  after the files.
- Smart paste with `ctrl+v`: a clipboard image, a file path, or plain text.
- `ctrl+e` to open the draft in `$VISUAL`, `$EDITOR`, or `compose.editor`.
- `ctrl+r` to preview the draft as it will look when sent.
- `>` to quote the selected message into the composer.

An attachment is limited to 10 MB by the composer. Larger files are refused
before upload.

## Threads

A thread opens beside the channel with `ctrl+]`, Enter on a message with
replies, or a click when `appearance.click_opens_thread` is on. The thread pane
has its own composer, its own draft, and its own avatars when
`appearance.thread_avatars` is on.

The sidebar's **Threads** row lists the threads you started or replied in,
newest activity first, across the active space's rooms.

Thread replies are sent as `m.thread` events. The "also send to channel" toggle
(`ctrl+o` / `alt+enter`) is not supported by the Matrix engine; a reply stays in
its thread.

## Activity

The sidebar's **Activity** row lists mentions and highlights from the active
space, newest first. `u` toggles unread-only. Selecting an entry opens the room
and the message.

Activity is answered from the local Matrix database, using the push rules
hicli evaluates. It is not a server-side notification feed.

## Reactions

`r` opens the emoji picker and reacts to the selected message. `R` moves the
reaction cursor; Enter on a pill adds or removes your reaction. `L` lists the
reactions on the selected message with who reacted.

Reaction keys are sent as Matrix `m.reaction` events. Removing your reaction
redacts it.

## Files and images

`d` downloads the selected message's file or image to
`general.download_dir`, creating the directory when needed. A duplicate name
gets a numeric suffix.

`O` or `v` opens the selected image in a full-screen preview. Images in a
message are laid out side by side and wrap when the pane is narrow.

Image loading follows `general.image_loading`:

- `trusted`: the homeserver's media and `trusted_image_hosts` load. Other hosts
  show a "not loaded" line.
- `confirm`: every message image waits.
- `off`: images stay links.

`I` allows the images in the selected message. An image the user asked to
preview can be allowed from the same prompt.

Avatars and inline images are fetched through the Matrix client, so encrypted
media is decrypted as part of the fetch.

## Notifications

With `notifications.enabled`, mtx shows a desktop notification for events
hicli marks as notifications: mentions, highlights, and direct messages. The
room currently open is exempt, and a muted room notifies only for a highlight.

`notifications.notify_command` replaces the built-in notification. The title
and body are passed as `$MTX_TITLE` and `$MTX_BODY`, never interpolated into
the shell command.

`notifications.status_command` runs whenever unread state changes. It receives
`$MTX_UNREAD`, `$MTX_OTHER_UNREAD`, `$MTX_MENTIONS`, `$MTX_WORKSPACE` and
`$MTX_TITLE`.

## Delivery indicators

On portals that advertise `read_receipts` in their
`com.beeper.room_features` state, an own message shows:

- ✓ sent
- ✓✓ delivered
- ✓✓ in the accent colour when read
- ✗ failed

Delivered and failed states come from the bridge bot's message send status.
Read state comes from the recipients' read receipts, never the bridge bot's.
Other rooms show no indicator.

## Typing

mtx sends a typing notice while you type and shows who is typing under the
message pane. `animations.typing_indicators = false` turns both off.

## Themes

`ctrl+y` opens the theme switcher for the active space. `ctrl+shift+y` sets the
default theme. `alt+y` and `alt+shift+y` step through themes without opening the
switcher. Per-space theme choices are stored locally in
`~/.local/share/mtx/state.json`.

There are 59 built-in themes, including Dark, Light, Nord, Gruvbox, Catppuccin,
Tokyo Night, Rosé Pine, Solarized, Kanagawa, Everforest, GitHub, ANSI and
Monokai variants. Custom themes are TOML files in `~/.config/mtx/themes/`; see
[Configuration](Configuration.md).

## Windows

`ctrl+w` starts a window command:

| Keys | Action |
|---|---|
| `ctrl+w s` | Split the focused window horizontally. |
| `ctrl+w v` | Split it vertically. |
| `ctrl+w h/j/k/l` | Move focus to the window in that direction. |
| `ctrl+w w` | Cycle windows. |
| `ctrl+w q` | Close the focused window. |
| `ctrl+w o` | Close every other window. |

The same actions are available as `:sp`, `:vsp`, `:q` and `:only`.

## Marks and navigation

`m` followed by a letter sets a mark. Uppercase letters and the same letter in
lowercase are separate marks. `'` or `` ` `` jumps to a mark; `''` jumps back
to where you came from. `:marks` lists them and `:delmarks` deletes them.

`ctrl+h` and `ctrl+l` walk backward and forward through rooms and messages you
visited.

Marks are stored locally in `~/.local/share/mtx/state.json`.

## Hiding authors

`:suppress` hides the selected message's author either in the current room or
in the whole space. Their messages stop rendering, stop notifying and stop
marking rooms unread. `:suppressed` lists the rules and can remove them.

The rules are stored locally in `~/.local/share/mtx/state.json`.

## Compact mode

`:compact` (or `appearance.compact = true`) switches to an IRC-like layout:
no avatars, author and text share a line, and the space between messages is
reduced.
