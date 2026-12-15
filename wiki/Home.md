# mtx wiki

mtx is a keyboard-driven Matrix client for the terminal. It connects to one
Matrix account, syncs rooms and encrypted messages into a local SQLite
database, and draws them with bubbletea and lipgloss.

This project is almost entirely based on [slk](https://github.com/gammons/slk).

The first rail entry holds rooms outside any space. Each top-level space
follows it. Switching a rail entry changes the rooms and the sidebar, not the
account.

## Start here

1. [Installation](Installation.md): build mtx from source.
2. [Setup](Setup.md): log in, verify the device, import keys, and log out.
3. [Configuration](Configuration.md): `config.toml`, themes and XDG paths.

## Using mtx

- [Features](Features.md): rooms, threads, Activity, composer, files, images,
  notifications, themes.
- [Keybindings](Keybindings.md): every key in every mode.
- [Commands](Commands.md): `:` commands and slash commands.
- [Terminal Compatibility](Terminal-Compatibility.md): image protocols,
  multiplexers and colours.
- [Clipboard and OSC 52](Clipboard-and-OSC-52.md): making copy and paste work.

## Reference

- [Architecture](Architecture.md): packages, service ports and the Matrix
  engine.
- [Tradeoffs and Non-Goals](Tradeoffs-and-Non-Goals.md): known limits and
  features that are not implemented.

## Requirements at a glance

- A Matrix account on a homeserver that supports the standard login API.
- A terminal with at least 256 colours. Truecolor gives the intended themes.
- For inline images: kitty graphics, sixel, or the half-block fallback that
  every colour terminal can draw.

mtx has no Electron shell, no web view and no Node.js dependency.
