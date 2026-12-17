# Configuration

mtx reads one TOML file at startup:

```
~/.config/mtx/config.toml
```

An absent file means defaults. A parse error stops startup with the error on
stderr. `$XDG_CONFIG_HOME` changes the base directory; the file stays
`mtx/config.toml`.

Reload behaviour: themes in `~/.config/mtx/themes/` reload on `SIGUSR1`
(`kill -USR1 $(pidof mtx)`). Other settings are read at startup only. Several
settings can be changed live from the TUI: `:compact`, `ctrl+y` for themes,
`]`/`[` for sidebar width, `ctrl+b` and `ctrl+g` for panes.

## A minimal configuration

```toml
[general]
download_dir = "~/Downloads"
image_loading = "trusted"
trusted_image_hosts = ["githubusercontent.com"]

[appearance]
theme = "nord"
timestamp_format = "3:04 PM"
show_workspace_rail = true
image_protocol = "auto"
compact = false

[notifications]
enabled = true
notify_command = 'notify-send "$MTX_TITLE" "$MTX_BODY"'

[sidebar]
sort_dms_by_recency = true
sort_rooms = "auto"

[compose]
vim_mode = false
stay_in_insert_after_send = false
```

## `[general]`

| Key | Default | Meaning |
|---|---|---|
| `download_dir` | `~/Downloads` | Where the `d` key saves an attachment. A leading `~` is expanded. |
| `hide_deactivated_users` | `true` | Hide deactivated accounts from the sidebar, the room finder, the new-message picker and the `@`/`#` autocompletes. |
| `workspace_picker_vim_keys` | `false` | Open the `:spaces` picker in navigation mode: `j`/`k` move, `/` filters. When off, typing filters at once. |
| `image_loading` | `"trusted"` | `trusted`: media from your homeserver and from `trusted_image_hosts` loads; other hosts show a "not loaded" line until you press `I`. `confirm`: every message image waits for `I`. `off`: no message image loads. An unknown value is treated as `confirm`. |
| `trusted_image_hosts` | `[]` | Extra hosts whose images load without asking in `trusted` mode. Each entry also covers its subdomains. Only `https` URLs are loaded. |

Avatars are not governed by `image_loading`.

## `[appearance]`

| Key | Default | Meaning |
|---|---|---|
| `theme` | `"nord"` | Built-in or custom theme name. The list is case-insensitive. |
| `transparent_background` | `false` | Use the terminal's background for the panes, sidebar, rail, status bar and splash. Selection, badges, the composer and dialogs keep their colours. |
| `timestamp_format` | `"3:04 PM"` | Go time layout for clocks: message `<date>` tokens, the profile dialog's local time, and DND end times. |
| `thread_avatars` | `true` | Draw avatars in the thread pane. Needs avatars, which are on. |
| `show_workspace_rail` | `true` | Draw the space rail. `ctrl+g` toggles it. With one space the rail is not drawn. |
| `image_protocol` | `"auto"` | `auto`, `kitty`, `sixel`, `halfblock` or `off`. See [Terminal Compatibility](Terminal-Compatibility.md). |
| `kitty_placement` | `"auto"` | `auto`, `native` or `emulated`. `auto` emulates on WezTerm and uses native placement elsewhere. Always native under tmux and zellij. |
| `max_image_rows` | `20` | Maximum height of an inline image, in terminal rows. |
| `max_image_cols` | `60` | Maximum width of an inline image, in terminal columns. A narrow pane reduces it further. |
| `mouse_wheel_lines` | `3` | Lines scrolled per wheel notch. Values below 1 fall back to 3. |
| `click_opens_thread` | `true` | A plain click on a message opens its thread. When off, a click only selects the message. |
| `colored_usernames` | `false` | Colour each author by a hash of their user ID. When off, the theme's username colour is used. |
| `reply_avatars` | `false` | Draw repliers' avatars under a thread parent, kitty graphics only. |
| `compact` | `false` | IRC-like layout: no avatars, author name on the message line, less spacing. |

## `[animations]`

| Key | Default | Meaning |
|---|---|---|
| `typing_indicators` | `true` | Show and send typing indicators. |

## `[notifications]`

| Key | Default | Meaning |
|---|---|---|
| `enabled` | `true` | Show desktop notifications. |
| `on_active_channel` | `false` | Also notify for messages in the currently open room. |
| `notify_command` | `""` | Run this instead of the built-in notification. Executed with `sh -c`; title and body arrive as `$MTX_TITLE` and `$MTX_BODY`. |
| `status_command` | `""` | Run on every unread-state change, with `$MTX_UNREAD`, `$MTX_OTHER_UNREAD`, `$MTX_MENTIONS`, `$MTX_WORKSPACE` and `$MTX_TITLE`. |

The engine does not notify for the room currently open (unless `on_active_channel` is true), nor for a muted room
unless hicli marks the event as a highlight. Opening Activity does not clear the active room, so notifications for that room stay suppressed there too unless `on_active_channel` is true.

## `[cache]`

| Key | Default | Meaning |
|---|---|---|
| `max_image_cache_mb` | `200` | Cap for the on-disk image cache. |

## `[sidebar]`

| Key | Default | Meaning |
|---|---|---|
| `mention_pills` | `false` | Float unread-mention pills at the top or bottom while the mentioning room is scrolled out of view. |
| `hide_inactive_after_days` | `30` | Hide rooms whose last read time is older than this. `0` disables it. Rooms with unread messages and the open room are never hidden. |
| `sort_dms_by_recency` | `true` | Order DMs and group DMs by recent activity and unread state, else by name. |
| `sort_rooms` | `"alphabetical"` | `recent` or `alphabetical`. |
| `right_align_badges` | `false` | Put mention badges and the Threads and Activity counts at the right edge of their rows. |
| `room_indent` | `0` | Indent room rows under a section header, 0–6 cells. |
| `matrix_style` | `false` | Matrix-like sidebar: no `▾` on expanded headers, regular-weight headers, no unread dot, punctuation-insensitive name order. |
| `private_glyph` | unset | Glyph before a private room. The default is `◆`. |
| `active_only` | `false` | Hide rooms with no activity in 30 days, in every section. |
| `mouse_resize` | `false` | Drag the sidebar's right border to resize it. |
| `start_collapsed` | `false` | Start every section collapsed. |
| `show_unread_in_collapsed` | `false` | Keep unread rooms of a collapsed section visible under its header. |
| `enter_keeps_focus` | `false` | Enter opens the selected room but leaves focus in the sidebar. `l` moves to the messages. |

## `[compose]`

| Key | Default | Meaning |
|---|---|---|
| `editor` | `""` | Editor used by `ctrl+e` when neither `$VISUAL` nor `$EDITOR` is set. |
| `vim_mode` | `false` | Vi normal mode in the composer: `Esc` enters it, `dd`, `cw`, `u` work, a second `Esc` leaves. |
| `stay_in_insert_after_send` | `false` | Keep the composer focused after Enter sends, so several messages can be typed in a row. |

## `[marks]`

| Key | Default | Meaning |
|---|---|---|
| `show_jump_overlay` | `true` | `'` opens the marks overlay. When false, `'` uses the silent pending-key flow. `:marks` always opens the overlay. |
| `persist_all` | `false` | When `false`, only uppercase marks are stored. When `true`, lowercase marks are stored too. |

## `[theme]`

Overrides individual colours of the selected theme. Every key is a colour
string accepted by lipgloss: `#RRGGBB`, an ANSI name, or an ANSI number.

```toml
[theme]
primary = "#4A9EFF"
accent = "#50C878"
background = "#1A1A2E"
text = "#E0E0E0"
```

The full key set is the `ThemeColors` struct in
`internal/ui/styles/themes.go`. Missing keys keep the theme's value.

## Custom themes

Put a `.toml` file in `~/.config/mtx/themes/`:

```toml
name = "My Theme"

[colors]
background = "#101018"
surface = "#161622"
primary = "#7AA2F7"
accent = "#9ECE6A"
text = "#C0CAF5"
text_muted = "#565F89"
border = "#2A2E42"
```

`name` is required; a file without it is ignored. Missing colours are filled
from the built-in Dark theme. The theme appears in `ctrl+y` and can be used as
`appearance.theme`. Reload the files with `SIGUSR1`.

## Workspace and section config

`[workspaces.*]` and `[sections.*]` are not supported. Spaces come from the
Matrix account's space graph, not from configuration. Per-space theme is stored
locally in mtx state (`~/.local/share/mtx/state.json`), not in config.
