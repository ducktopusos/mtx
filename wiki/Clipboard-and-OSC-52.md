# Clipboard and OSC 52

mtx copies text and reads clipboard content through different paths depending
on the platform and terminal.

## Copy

`y` copies the selected message. `Y` or `C` copies a message link.

The copy command is selected at startup:

- On macOS outside SSH, mtx uses `pbcopy`.
- In other cases, mtx uses terminal OSC 52 (`tea.SetClipboard`).

If `pbcopy` fails on macOS, mtx falls back to OSC 52.

## Paste and attachments

In insert mode, `ctrl+v` is a smart paste:

1. If the clipboard contains an image, mtx attaches it as a PNG file named
   `mtx-paste-YYYY-MM-DD-HH-MM-SS.png`.
2. If the clipboard text is a path to an existing regular file, mtx attaches
   that file.
3. Otherwise mtx inserts the clipboard text into the composer.

Attachments are limited to 10 MB. Empty files are refused.

Bracketed paste also goes through the same file/image detection before plain
text insertion.

## Reading the clipboard

Clipboard reading depends on the environment:

| Environment | Read path |
|---|---|
| Wayland (`WAYLAND_DISPLAY` set) | `wl-paste` |
| X11 / macOS native path | `golang.design/x/clipboard` (needs clipboard init; cgo on native builds) |

On Wayland, mtx looks for `wl-paste` on `PATH`. If it is missing, clipboard
reading is disabled.

On non-Wayland systems, mtx initialises the native clipboard library. If that
initialisation fails, clipboard features that depend on reading are disabled.

## SSH and tmux

- Over SSH, macOS `pbcopy` is not used; mtx uses OSC 52 for copy.
- OSC 52 support depends on the terminal and on tmux/terminal settings.
- tmux may need clipboard/OSC 52 passthrough configuration to let the outer
  terminal receive copied text.

## Troubleshooting

| Symptom | Check |
|---|---|
| Copy does nothing over SSH | Use a terminal that accepts OSC 52, and enable tmux passthrough if needed. |
| Image paste does nothing on Wayland | Install `wl-paste` (wl-clipboard) and make sure `WAYLAND_DISPLAY` is set. |
| File-path paste does not attach | The path must resolve to an existing regular file. mtx also accepts quoted and escaped paths. |
| Large attachment refused | The limit is 10 MB. |
