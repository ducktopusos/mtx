# Architecture

This page describes the code as it exists now. It is not a design plan.

## Entry point

`cmd/mtx/main.go` is the process entry point. It handles:

- `--version` / `-v` / `version`
- `--help` / `-h` / `help`
- `--logout`
- `--import-keys <file>`
- normal startup (`runMatrix()`)

Matrix is the only backend. The `--matrix` flag is accepted for compatibility.

## Build tags

The Matrix engine is compiled only with:

```text
-tags goolm,sqlite_fts5
```

`internal/matrix` and `cmd/mtx/matrix*.go` use these tags. Without them, the
binary builds but `runMatrix()` returns a "built without Matrix support"
error.

## Package layout

| Package | Role |
|---|---|
| `cmd/mtx` | Wiring: config, login, startup, image/avatar setup, clipboard/editor/desktop adapters, Bubble Tea program. |
| `internal/core` | Service interfaces (ports) and shared value types used by the TUI and engine. |
| `internal/ui` | Bubble Tea app, reducers, mode handlers, views, and UI state. |
| `internal/ui/*` | Sub-models for messages, thread, sidebar, compose, pickers, overlays and dialogs. |
| `internal/bubbles/*` | Reusable TUI components and shared rendering helpers. |
| `internal/matrix` | Matrix engine: hicli/mautrix backend implementing core services. |
| `internal/config` | TOML config load/default/clamp logic. |
| `internal/image` | Image protocol detection, probing, fetch/cache/render support. |
| `internal/emoji` | Emoji parsing, frecency, shortcode/glyph handling. |
| `internal/notify` | Desktop notification and status-command helpers. |
| `internal/editor` | External editor temp-file flow. |
| `internal/export` | Save/export helpers. |
| `internal/cache` | Legacy SQLite cache code; currently used by tests, not by the Matrix runtime path. |

## Runtime wiring

`runMatrix()` in `cmd/mtx/matrix.go` does this:

1. Load `~/.config/mtx/config.toml`.
2. Open the Matrix backend (`matrix.Open`) on `~/.local/share/mtx/matrix.db`.
3. Log in if no account is stored.
4. Verify the device / set up encryption if needed.
5. Apply theme and UI settings.
6. Detect terminal image protocol and cell metrics.
7. Create the UI app and install services from `matrix.Backend.Services()`.
8. Start Bubble Tea.
9. Wait for initial sync/rooms, then send `WorkspaceReadyMsg` and rail items.

The engine sends UI messages with `prog.Send(...)` through the backend sender.

## The UI boundary

`internal/ui` does not talk to Matrix, SQLite, the filesystem, the network or
the OS directly. It calls service interfaces from `internal/core`.

`internal/ui/boundary_test.go` enforces import/call boundaries for
`internal/ui` and `internal/bubbles`.

## Matrix engine

The Matrix backend lives in `internal/matrix` and is built on:

- gomuks `hicli` for sync, local database, decryption, receipts and push rules
- `mautrix-go` for Matrix client/API types

Important behaviour:

- **Storage:** hicli owns the Matrix database (`matrix.db`) and encryption
  pickle key (`pickle.key`).
- **Workspace rail:** Home is rooms not in a space. Each top-level space
  becomes a rail item. Space IDs are room IDs; Home uses the user ID.
- **Messages:** TUI message IDs are synthetic timestamps (`tsIndex`) mapped
  back to Matrix event IDs.
- **Sends:** sending waits for the server echo before returning the final
  message item.
- **Edits/reactions/redactions:** applied as in-place message updates.
- **Threads:** replies use Matrix thread relations; thread view/fetch is backed
  by Matrix events.
- **Media:** uploads and downloads go through Matrix media APIs; encrypted
  media is decrypted when needed. `FetchImage` also supports avatar thumbnail
  URLs.
- **Typing/read state:** typing notices and read receipts are sent through the
  Matrix client.
- **Search:** channel search is local FTS over hicli's database.
- **Permalinks:** generated as `https://matrix.to/#/<room>/<event>`.

## Services

`internal/matrix/services.go` wires these core services:

| Service | Matrix implementation |
|---|---|
| Channel | Fetch history, older pages, cache reads, mark read, join, open DM, pending-invite search |
| Message | Send, reply, edit, delete, permalink, forward |
| Thread | Fetch thread, thread cache, send reply, list threads |
| Activity | Mentions/highlights list and hydration |
| Reaction | Add/remove reaction, frecent emoji load/record |
| Presence | Typing only (no status/custom status API) |
| Unread | Read states and unread workspaces |
| Workspace | Switch active space |
| Search | Channel search and workspace search (local FTS) |
| File | Upload and download |
| Profile | User profile lookup |

Not wired by the Matrix backend (left as no-op/default): interaction/button
service, command service, draft service, and app view service.

Local UI state (per-space theme, marks, suppressions) is stored in
`~/.local/share/mtx/state.json` by `cmd/mtx`.

## State and rendering

- The UI keeps message/thread state in Bubble Tea models.
- `App.Update` routes messages through reducers.
- Mode-specific key handling is table-driven in `internal/ui/mode_handlers.go`
  and `mode_*.go`.
- The channel pane and thread pane share rendering helpers in
  `internal/ui/messages` and components in `internal/bubbles`.

## Files and XDG paths

| Path | Purpose |
|---|---|
| `~/.config/mtx/config.toml` | Config |
| `~/.config/mtx/themes/*.toml` | Custom themes |
| `~/.local/share/mtx/matrix.db` | Matrix/hicli database |
| `~/.local/share/mtx/pickle.key` | Pickle key for encrypted secrets |
| `~/.local/share/mtx/recent-emoji.json` | Recent emoji history |
| `~/.cache/mtx/matrix.log` | Matrix engine log |
| `~/.cache/mtx/images/` | Image cache |
