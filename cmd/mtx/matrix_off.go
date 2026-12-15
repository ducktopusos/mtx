//go:build !(goolm && sqlite_fts5)

package main

import "errors"

// errNoMatrix is what mtx --matrix says in a build without the Matrix
// engine. internal/matrix needs two build tags: goolm (mautrix's pure-Go
// Olm, instead of cgo and libolm) and sqlite_fts5 (hicli refuses to
// build without it). `make build`, the releases and the Nix package set
// both.
var errNoMatrix = errors.New("this mtx was built without Matrix support; rebuild with: go build -tags goolm,sqlite_fts5 ./cmd/mtx")

func runMatrix() error              { return errNoMatrix }
func matrixLogout() error           { return errNoMatrix }
func matrixImportKeys(string) error { return errNoMatrix }
