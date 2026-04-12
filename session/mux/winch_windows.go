//go:build windows
// +build windows

package mux

import (
	"os"
)

func notifyWinch(c chan<- os.Signal) {
	// SIGWINCH doesn't exist on Windows, so we do nothing.
	// Terminal resizing happens differently.
}
