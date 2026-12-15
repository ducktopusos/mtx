# mtx

**A fast Matrix terminal client.** Keyboard-driven, themed, and built as one
static Go binary. It runs on Matrix only: rooms, direct messages, spaces,
encryption, threads, files and images all go through a real Matrix account.

> This project is almost entirely based on [slk](https://github.com/gammons/slk). mtx keeps the frontend and changes the backend from Slack to Matrix.

![mtx demo: moving through rooms, reading messages, splitting the window and switching spaces](.github/hero.gif)

> This is `slk` demo, but they are the same frontend

mtx is built with [bubbletea](https://github.com/charmbracelet/bubbletea) and
[lipgloss](https://github.com/charmbracelet/lipgloss). The Matrix engine is
[gomuks](https://github.com/gomuks/gomuks)' hicli on
[mautrix-go](https://github.com/mautrix/go): it syncs, decrypts and stores
rooms locally in SQLite.

## Features

- **Matrix only, with end-to-end encryption.** Rooms, DMs, spaces, edits,
  deletes, reactions, replies and threads. Encrypted rooms work after you
  verify the device or set up key backup.
- **Spaces in the workspace rail.** The first rail entry holds rooms that are
  in no space. Each top-level space follows. `1`–`9` switch between them.
- **Threads.** Open a thread beside the channel, or list the threads you
  started or replied in from the sidebar.
- **Activity.** Mentions and highlights collected from the rooms in the
  active space.
- **A real composer.** Replying, quoting, editing, forwarding, uploading
  several files at once, and a draft preview before you send.
- **Images.** Inline image messages, full-screen preview, and avatars, drawn
  with kitty graphics, sixel, or a half-block fallback.
- **Search.** `/` searches messages in the open room, and `ctrl+f` searches
  across the active space. Both use the local Matrix index.
- **Keyboard-first.** Vim-style movement, marks, split windows, a fuzzy room
  finder and a full keybinding overlay.
- **Themes.** 59 built-in themes plus drop-in custom TOML themes, with a live
  theme switcher.
- **Desktop notifications.** On mentions and highlights, with an optional
  custom `notify_command`.
- **TOML configuration** and XDG paths.

## Build

You need Go 1.26.1 or newer. The Matrix engine uses two build tags:
`goolm` selects mautrix's pure-Go Olm implementation, and `sqlite_fts5` is
required by hicli. Neither tag needs cgo.

```bash
git clone <this repository>
cd <repository>
mise run build
```

Run it:

```bash
./bin/mtx
```

A build made without the tags compiles, but exits with a message that Matrix
support is missing. Use the command above.

## First run

The first run asks for your Matrix user ID and homeserver. mtx discovers the
homeserver from the user ID and offers these login methods:

1. **Browser login by device code**, when the homeserver supports it. Open the
   printed URL on any device and approve the login.
2. **Password login**, when the homeserver allows it.
3. **SSO login**, when the homeserver only offers browser login.

Next, mtx makes this device trusted. If the account already has secret storage
and key backup, enter your recovery key. If it has none, mtx offers to set up
cross-signing and key backup and prints a new recovery key. The Matrix engine
cannot read encrypted rooms from an untrusted device.

The session and its encryption keys stay in `~/.local/share/mtx/`. Later runs
reuse them.

To import Megolm keys from an Element key export:

```bash
mtx --import-keys element-keys.txt
```

To end the session on the server and delete the local account data:

```bash
mtx --logout
```

See [Setup](wiki/Setup.md) for the full walkthrough.

## Configuration and data

| What | Where |
|---|---|
| Configuration | `~/.config/mtx/config.toml` |
| Account, keys and message database | `~/.local/share/mtx/` |
| Engine log and image cache | `~/.cache/mtx/` |
| Custom themes | `~/.config/mtx/themes/*.toml` |

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` and `XDG_CACHE_HOME` are honoured.

Every setting is listed in [Configuration](wiki/Configuration.md).

## Debugging

Set `MTX_DEBUG=1` before starting mtx. The Matrix engine then writes debug
lines to `~/.cache/mtx/matrix.log`. The TUI's own debug log is
`mtx-debug.log` in the current working directory; it is truncated on every
run. Reproduce the problem, quit mtx, and copy the files before restarting.

```bash
MTX_DEBUG=1 mtx
```

## Documentation

- [Installation](wiki/Installation.md): requirements and build options.
- [Setup](wiki/Setup.md): login, verification, key import and logout.
- [Features](wiki/Features.md): what mtx does and how it works.
- [Keybindings](wiki/Keybindings.md): every key and mode.
- [Commands](wiki/Commands.md): `:` commands and slash commands.
- [Configuration](wiki/Configuration.md): every `config.toml` key.
- [Architecture](wiki/Architecture.md): packages, ports and the Matrix engine.
- [Terminal Compatibility](wiki/Terminal-Compatibility.md): images, colours and
  multiplexers.
- [Clipboard and OSC 52](wiki/Clipboard-and-OSC-52.md): copy and paste.
- [Tradeoffs and Non-Goals](wiki/Tradeoffs-and-Non-Goals.md): what is not
  supported yet.

## License

MIT. See [LICENSE](LICENSE).
