# Tradeoffs and non-goals

mtx is a Matrix terminal client. This page lists current limits and behaviour
that is not implemented in the current Matrix backend.

## Scope

- **Matrix only.** There is no Slack backend, token import, or Slack API path.
- **One account at a time.** The local data directory holds one Matrix session.

## Not implemented by the Matrix backend

| Area | Current state |
|---|---|
| Drafts | The Matrix backend does not provide a draft service. The Drafts view exists but stays empty. |
| Remote slash commands | The Matrix backend does not provide a command list or command runner. Built-in slash commands work locally. |
| Interactive message actions | The Matrix backend does not wire an interaction service. The `b` button flow has no Matrix action backend. |
| Link preview removal | `x` exists in the UI, but attachment removal is not wired in the Matrix backend. |
| App views/modals | The Matrix backend does not wire an app-view service. |
| Thread “also send to channel” | Matrix replies are sent as thread replies only. |

## Removed config

`[workspaces.*]` and `[sections.*]` are removed. Spaces come from the Matrix
account's space graph. Per-space theme is stored locally in mtx state, not in
config. See [Configuration](Configuration.md).

## Matrix-specific behaviour

- Encrypted rooms need a verified device and available keys.
- Old encrypted messages can remain undecryptable until keys are imported or
  arrive through sync/backup.
- Message IDs in the TUI are synthetic timestamps mapped to Matrix events.
- Delivery ticks appear only for rooms that expose Beeper delivery receipt
  metadata.
- The room finder includes pending invites. It is not a public room directory
  browser.

## Terminal and media limits

- Image rendering depends on the terminal protocol (kitty, sixel, or
  half-block).
- On Wayland, clipboard reading needs `wl-paste`.
- Native clipboard reading on X11/macOS depends on clipboard initialisation.
- Composer uploads are limited to 10 MB per file.

## Operational limits

- `mtx --logout` keeps local data when server logout fails, so the session can
  be removed safely.
- With `MTX_DEBUG` set, mtx writes `~/.cache/mtx/matrix.log` and
  `mtx-debug.log` in the current working directory.
