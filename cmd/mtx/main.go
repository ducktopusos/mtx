package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"mtx/internal/debuglog"
	versionpkg "mtx/internal/version"
)

// Build-time version info, injected via -ldflags by GoReleaser.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	// Debug log: when MTX_DEBUG is set, debuglog.Init opens
	// mtx-debug.log in cwd (truncating any prior session) and routes
	// both the package-internal logger and the global stdlib log to
	// it. When unset, stdlib log is routed to io.Discard so spurious
	// log.Printf calls don't bleed into the user's altscreen TUI.
	if debugFile, err := debuglog.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "mtx: could not open debug log: %v\n", err)
	} else if debugFile != nil {
		defer debugFile.Close()
		debuglog.General("=== mtx debug session started ===")
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v", "version":
			fmt.Println(versionpkg.Line(version, commit, date))
			return
		case "--help", "-h", "help":
			printHelp()
			return
		case "--logout":
			if err := matrixLogout(); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			return
		case "--import-keys":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: mtx --import-keys <element-keys.txt>")
				os.Exit(1)
			}
			if err := matrixImportKeys(os.Args[2]); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			return
		case "--matrix":
			// Accepted for compatibility; Matrix is the default.
		default:
			fmt.Fprintf(os.Stderr, "Unknown option: %s\nRun 'mtx --help' for usage.\n", os.Args[1])
			os.Exit(1)
		}
	}

	// Matrix is the default and only backend.
	if err := runMatrix(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`mtx %s -- a fast Matrix TUI

Usage:
  mtx                    Launch the Matrix TUI
  mtx --import-keys <file>
                         Import Megolm keys from an Element key export file
  mtx --logout            Log the device out and delete its local data
  mtx --version           Print version and exit
  mtx --help              Show this help

Config:  ~/.config/mtx/config.toml
Data:    ~/.local/share/mtx/ (account, encryption keys, messages),
         ~/.cache/mtx/ (log, decrypted images)

`, version)
}

// Ensure io and log imports stay meaningful if debuglog init changes.
var _ = io.Discard
var _ = log.Printf
