// Package mapdata holds the boards this app plays, copied from /countryclicker/map/boards by `make map`: this app's
// half of that source, the way generated/proto is its half of /countryclicker/proto. A board is a directory: its
// manifest (board-<hash>.json) and the files the manifest names. internal/shared/cpboards reads them.
//
// It is embedded rather than read from disk: cmd/api is a self-contained container with no startup dependencies.
package mapdata

import (
	"embed"
	"io/fs"
)

//go:embed boards
var files embed.FS

// FS is every board this app carries, a directory each.
func FS() fs.FS {
	tree, err := fs.Sub(files, "boards")
	if err != nil {
		panic(err) // a constant path, which fs.Sub refuses only when it is malformed.
	}
	return tree
}
