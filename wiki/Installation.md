# Installation

mtx is built from source with the Go toolchain. There is no installer and no
runtime dependency.

## Requirements

- **Go 1.26.1 or newer** (see `go.mod`).
- A Matrix account.
- A terminal that supports at least 256 colours.

On Linux, clipboard *reading* through X11 needs cgo and the X11 development
headers. On macOS, clipboard access also needs cgo. Builds without cgo still
work; the affected clipboard paths are disabled at runtime and mtx falls back
to OSC 52 where possible. On Wayland, mtx reads the clipboard with `wl-paste`,
which does not need cgo.

## Build

```bash
git clone <this repository>
cd <repository>
go build -tags goolm,sqlite_fts5 -trimpath -o mtx ./cmd/mtx
```

Put `mtx` on your `PATH`, or run it from the build directory:

```bash
./mtx
```

### Why the build tags

The Matrix engine lives in `internal/matrix` and needs both tags:

- `goolm` selects mautrix-go's pure-Go Olm implementation instead of cgo
  libolm.
- `sqlite_fts5` is a compile-time requirement of hicli, the Matrix sync and
  storage engine.

Neither tag needs cgo, so the binary stays static on Linux when cgo is off.

Without the tags, `go build ./cmd/mtx` still succeeds, but the resulting
binary has no Matrix engine. Every command that needs it exits with:

```
this mtx was built without Matrix support; rebuild with: go build -tags goolm,sqlite_fts5 ./cmd/mtx
```

### A reproducible build

```bash
CGO_ENABLED=0 go build -tags goolm,sqlite_fts5 -trimpath \
  -ldflags="-s -w" -o mtx ./cmd/mtx
```

`CGO_ENABLED=0` makes the Linux binary fully static. The cost is native
clipboard reading on X11 and macOS; `wl-paste` on Wayland still works.

## First start

Run `mtx` once. It asks for your Matrix user ID and homeserver, logs in, and
verifies the device. See [Setup](Setup.md).

The version and build commit are available without logging in:

```bash
mtx --version
mtx --help
```

## Where files go

| What | Default path |
|---|---|
| Configuration | `~/.config/mtx/config.toml` |
| Account, encryption keys, message database | `~/.local/share/mtx/` |
| Engine log and image cache | `~/.cache/mtx/` |
| Custom themes | `~/.config/mtx/themes/` |

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` and `XDG_CACHE_HOME` override the three base
directories. The directory names stay `mtx`.

## Upgrading

Build a new binary and replace the old one. The account database and its key
file live under `~/.local/share/mtx/` and are reused.

## Uninstalling

Log the session out first. This ends it on the homeserver and removes the local
account database, key file and image cache:

```bash
mtx --logout
```

Then delete the binary, and optionally the configuration:

```bash
rm -rf ~/.config/mtx
```

If `--logout` cannot reach the homeserver, mtx keeps the local data and prints
the address where the session can be removed by hand. Remove that session
first, then delete `~/.local/share/mtx/`.
