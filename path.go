// Package fagusbin carries the Fagus HTML-to-PDF program for the platform it
// is built for, and unpacks it on first use. The result is the path of a
// program that the application runs itself. PATH is never searched.
//
// This is an unofficial package, not a Go client of Fagus.
//
// Programs are carried for darwin, linux (amd64 and arm64) and windows
// (amd64). Elsewhere the package builds, and Path and PathIn return an error.
package fagusbin

import (
	"fmt"
	"os"
	"path/filepath"
)

// Path returns the path of the bundled Fagus program, unpacked below
// os.UserCacheDir(). It checks the SHA-256 of the program on every call,
// so call it once, when the application starts.
//
// The cache folder can be cleared while the application runs; the path is then
// invalid until the next call. A long-running process should use PathIn with a
// data folder of its own.
func Path() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("fagusbin: %w; use PathIn with a folder of your own", err)
	}
	return unpack(filepath.Join(cache, "fagusbin"))
}

// PathIn is Path with the unpack folder chosen by the caller. Only the
// user that runs the application should be able to write to dir.
func PathIn(dir string) (string, error) {
	return unpack(dir)
}
