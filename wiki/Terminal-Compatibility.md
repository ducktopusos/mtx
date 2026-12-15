# Terminal compatibility

mtx runs in a terminal that supports at least 256 colours. Truecolor gives the
intended theme colours.

## Image rendering

Inline images, image previews and avatars use the image protocol selected at
startup.

`[appearance] image_protocol` values:

| Value | Meaning |
|---|---|
| `auto` | Detect a protocol. |
| `kitty` | Use kitty graphics. |
| `sixel` | Use sixel. |
| `halfblock` | Use Unicode half blocks. |
| `off` | Do not render images. |

### Auto detection

In `auto` mode, mtx:

1. Uses kitty graphics when `KITTY_WINDOW_ID` is set, `TERM=xterm-kitty`, or
   `TERM_PROGRAM` is `ghostty`, `Nash` or `rex`.
2. Under tmux, asks tmux for the attached client's term name. Kitty graphics
   are selected only when that outer terminal looks like kitty or ghostty.
3. Uses sixel for `foot*` and `mlterm*` terminals.
4. Uses kitty on WezTerm outside zellij, with emulated placement (see below).
5. Uses sixel on iTerm2.
6. Falls back to half-block.

When `auto` selects half-block, mtx also probes the terminal for sixel support
before giving up, unless it is running under tmux or zellij.

## Kitty placement

`[appearance] kitty_placement` controls how kitty placeholders become pixels:

| Value | Meaning |
|---|---|
| `auto` | Native placement, except WezTerm uses emulated placement. |
| `native` | The terminal places the image. |
| `emulated` | mtx places the image itself. |

Under tmux or zellij, placement is forced to native. Emulated placement needs a
measured cell size; if mtx cannot measure it, it falls back.

At startup mtx probes kitty graphics before bubbletea takes the terminal. If
the probe fails, it falls back to half-block.

## Sixel

Sixel gives real pixel images on terminals that support it. In auto mode mtx
prefers sixel for some terminals (for example foot, mlterm and iTerm2). It can
also upgrade from half-block after a successful sixel probe.

Sixel is not auto-selected under tmux because tmux passthrough is conservative
for sixel.

## Multiplexers

### tmux

- mtx asks tmux for the outer client terminal name.
- Kitty graphics are used only for kitty/ghostty outer terminals.
- Kitty probes run before bubbletea starts.
- Sixel is kept conservative under tmux.

### zellij

- WezTerm falls back to sixel instead of emulated kitty placement.
- Kitty/sixel startup probes are skipped in the same guarded paths as tmux.

## Text width

mtx probes DECRQM mode 2027 at startup (outside tmux/zellij) to learn whether
the terminal measures text by grapheme cluster. It also tells bubbletea to use
grapheme-width rendering for consistent layout.

## Mouse and keyboard

- Mouse wheel scroll is enabled.
- Mouse clicks can select messages, open links, and resize the sidebar when
  `[sidebar] mouse_resize = true`.
- Some keys depend on terminal modifier support. `alt+shift+y` has extra
  bindings for terminals with extended key reporting.

## Colours

- Themes use lipgloss colours. Truecolor terminals show them as designed.
- `appearance.transparent_background = true` uses the terminal default
  background for main surfaces.
