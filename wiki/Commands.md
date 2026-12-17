# Commands

mtx has two command styles:

- `:` commands are vi-style commands typed in the command prompt.
- `/` commands are typed in a compose box.

## `:` commands

Press `:` in normal mode, type a command, then press `Enter`.

| Command | Action |
|---|---|
| `:spaces` | Open the space picker. |
| `:marks` | Open the marks list. |
| `:delmarks a b c` | Delete marks. Letters can be separated or grouped (`:delmarks abc`). |
| `:sp` | Split the focused window horizontally. |
| `:vsp` | Split the focused window vertically. |
| `:q` | Close the focused window. |
| `:only` | Close all other windows. |
| `:activity` | Open the Activity view. |
| `:help` | Open the keybindings overlay. |
| `:compact` | Toggle compact mode. |
| `:version` | Show the running build in the status bar. |
| `:suppress` | Hide the selected message's author (opens a prompt). |
| `:suppressed` | List hidden-author rules. |

Unknown `:` commands show a status-bar error.

## Slash commands

Type a slash command at the start of a compose box and press `Enter`. A command
is not sent as a normal message.

Rules:

- The first token must look like `/name` where `name` is letters, digits, `_`
  or `-`.
- A leading space disables command parsing.
- A path-like token such as `/tmp/foo` is not treated as a command.
- Commands cannot be sent with attachments.

### Built-in slash commands

| Command | Action |
|---|---|
| `/away` | Toggle away/active. If already away, it becomes active. |
| `/active` | Set presence to active. |
| `/status away` / `/status active` | Set presence. |
| `/open #room` | Open a room. If the room is not joined, mtx joins it first. |
| `/msg @user [message]` | Open or create a DM and optionally pre-fill a message draft. |
| `/fav` | Favourite the current conversation in the sidebar. |
| `/unfav` | Unfavourite the current conversation. |
| `/mute` | Mute the current conversation. |
| `/unmute` | Unmute the current conversation. |
| `/leave` | Leave the current room. |

### Notes about slash commands

- `/open` resolves room names from rooms mtx already knows. If the
  name is not in that list, mtx searches pending invites from the Matrix
  backend.
- `/msg` accepts a Matrix user ID such as `@alice:example.org`. It
  can also resolve a display name or handle that mtx already knows. If the DM
  cannot be opened, the typed command is put back in the composer.
- Remote Matrix app commands are not available. The Matrix backend does not
  provide a command list or a command runner, so the slash-command picker does
  not open from server data.
- `/fav` and `/unfav` toggle a room's Matrix `m.favourite` tag (shown in the Favourites section).
