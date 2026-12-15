# Keybindings

This page lists the keybindings defined in `internal/ui/keys.go` and the mode
handlers in `internal/ui/`. It is the code-level reference. Press `?` or run
`:help` inside mtx to see the same list in the TUI.

## Modes

| Mode | How to enter | How to leave |
|---|---|---|
| Normal | Default | `i` or `:` or `/` or a modal key |
| Insert | `i`, or click a compose box | `Esc` (or the configured vi normal mode) |
| Compose normal | `Esc` in insert mode when `[compose] vim_mode = true` and the composer is not empty | `i`/`a`/other vi insert commands, or `Esc` on an empty composer |
| Command | `:` | `Enter` runs, `Esc` cancels |
| Search | `/` in the message pane | `Enter` or `Esc` |
| Sidebar filter | `/` with the sidebar focused | `Enter` keeps filter, `Esc` clears it |

Modal overlays (room finder, theme switcher, help, marks, confirmations and
others) capture keys until they close.

## Normal mode

### Movement and focus

| Key | Action |
|---|---|
| `j` / `down` | Move down |
| `k` / `up` | Move up |
| `h` / `left` | Move left / focus previous pane |
| `l` / `right` | Move right / focus next pane |
| `gg` | Go to top |
| `G` | Go to bottom |
| `PgUp` | Page up |
| `PgDn` | Page down |
| `ctrl+u` | Half page up |
| `ctrl+d` | Half page down |
| `tab` | Next panel |
| `shift+tab` | Previous panel |
| `enter` | Open or confirm; in the message pane it starts a direct reply |
| `esc` | Back; clears an active search first, then closes a thread or cancels an edit |

### Switch rooms and spaces

| Key | Action |
|---|---|
| `1`–`9` | Switch to that space in the rail |
| `ctrl+t` / `ctrl+p` | Open the room finder |
| `ctrl+n` | Open the new-message picker |
| `:spaces` | Open the space picker |
| `ctrl+h` | Navigate back |
| `ctrl+l` | Navigate forward |
| `ctrl+k` | Navigate forward (also bound; not shown in the help overlay) |

### Sidebar and layout

| Key | Action |
|---|---|
| `ctrl+b` | Toggle sidebar |
| `ctrl+g` | Toggle the space rail |
| `[` / `]` | Narrow or widen the sidebar |
| `ctrl+]` | Toggle the thread panel |
| `f` | Toggle full screen for the focused pane |
| `space` | Toggle a sidebar section when a section header is selected |
| `/` | Filter the sidebar when the sidebar is focused |
| `a` / `A` | Next / previous unread room |
| `z` / `Z` | Next / previous room with mentions |

### Messages

| Key | Action |
|---|---|
| `i` | Enter insert mode |
| `>` | Quote the selected message into the composer |
| `r` | Add a reaction |
| `R` | Navigate reactions on the selected message |
| `L` | List reactions |
| `E` | Edit your selected message |
| `D` | Delete your selected message |
| `x` | Remove a link preview from your selected message |
| `y` | Copy the selected message text |
| `Y` / `C` | Copy the selected message link |
| `B` | Open the selected message in the browser |
| `F` | Forward the selected message |
| `o` | Open a link from the selected message |
| `O` / `v` | Open an image preview |
| `I` | Load images that the image policy held back |
| `d` | Download a file from the selected message |
| `S` | Save the current thread or messages |
| `b` | Respond to message buttons |
| `K` | Show profile or room info |
| `U` | Mark the selected message unread |
| `p` | Go to the parent message |
| `alt+enter` | Open the thread for the selected message |

### Search and views

| Key | Action |
|---|---|
| `/` | Search the open room (message pane) |
| `n` / `N` | Next / previous search match |
| `ctrl+f` | Open workspace search |
| `ctrl+a` | Open Activity, or return from Activity |
| `u` | In Activity: toggle unread only |
| `d` | In Drafts: delete the selected draft |

### Marks

| Key | Action |
|---|---|
| `m` + letter | Set a mark |
| `'` + letter | Jump to a mark (or open the marks overlay, depending on config) |
| `` ` `` + letter | Jump to a mark |
| `''` | Jump back to where you jumped from |
| `:marks` | List marks |
| `:delmarks` | Delete marks |

### Windows

`ctrl+w` starts a window command.

| Keys | Action |
|---|---|
| `ctrl+w s` | Split window horizontally |
| `ctrl+w v` | Split window vertically |
| `ctrl+w h/j/k/l` | Focus window in that direction |
| `ctrl+w w` | Cycle windows |
| `ctrl+w q` | Close window |
| `ctrl+w o` | Close other windows |

### Themes, status and help

| Key | Action |
|---|---|
| `ctrl+y` | Switch theme for the active space |
| `ctrl+shift+y` | Set the default theme |
| `alt+y` | Next theme for the active space |
| `alt+shift+y` | Previous theme for the active space |
| `ctrl+s` | Set status |
| `?` | Show keybindings |
| `:help` | Show keybindings and commands |
| `:version` | Show the running build |
| `Q` | Quit (confirmation) |
| `ctrl+c` | Quit (confirmation) |

## Insert mode

| Key | Action |
|---|---|
| `Enter` | Send, or save the current edit |
| `Shift+Enter` / `ctrl+j` | Insert a newline |
| `Alt+Enter` | Send a thread reply and also send it to the room (UI action; Matrix thread broadcast is not supported) |
| `Esc` | Close a picker first; otherwise cancel edit or leave insert mode. With `compose.vim_mode`, a non-empty composer enters vi normal mode first. |
| `ctrl+v` | Smart paste: image from clipboard, file path, or text |
| `ctrl+u` | Clear the composer |
| `ctrl+e` | Edit the draft in `$VISUAL`, `$EDITOR`, or `compose.editor` |
| `ctrl+r` | Show or hide the draft preview |
| `ctrl+o` | Toggle “also send to channel” in the thread composer (UI toggle) |
| `Up` / `Down` | Move in the picker when one is open; otherwise move in the text, or jump to start/end at the first/last line |

While an upload is in progress, insert-mode keys are blocked until the upload
finishes.

## Compose normal mode

This mode is active only when `[compose] vim_mode = true`.

| Key | Action |
|---|---|
| `h/j/k/l`, `w/b/e`, `0/$`, `^`, `gg`, `G` | Move |
| `x`, `dd`, `dw`, `cw`, `cc`, `D`, `C` and other vi edits | Edit the draft |
| `u` | Undo |
| `ctrl+r` | Redo |
| `.` | Repeat last change |
| `i`, `a`, `I`, `A`, `o`, `O` | Return to insert mode |
| `Esc` | Leave compose normal mode; on an empty composer this leaves insert mode |

## Command mode

| Key | Action |
|---|---|
| text | Edit the command line |
| `Tab` / `Shift+Tab` | Complete command names |
| `Enter` | Run the command |
| `Esc` | Cancel |

## Search mode

| Key | Action |
|---|---|
| text | Edit the search query |
| `Backspace` | Delete a character |
| `Enter` | Keep the current search |
| `Esc` | Clear the search |

## Room finder

| Key | Action |
|---|---|
| text | Filter rooms |
| `Up` / `Down` or `ctrl+p` / `ctrl+n` | Move selection |
| `Enter` | Open the selected room |
| `Esc` | Close |
| `Backspace` | Delete a character |

The room finder also lists pending room invites when the Matrix account has
them. Selecting an invite joins the room.

## Notes

- Some keys are context-sensitive. For example, `/` filters the sidebar when
  the sidebar is focused and searches messages when the message pane is focused.
- `P` is shown in the key list as “open a pasted message link”, but it is not
  wired to an action in the current UI.
- `b` opens the button-response flow. The Matrix backend does not wire an
  interactive button service, so button actions are not supported.
- `x` removes a link preview in the UI, but the Matrix backend does not wire
  attachment-preview removal.
