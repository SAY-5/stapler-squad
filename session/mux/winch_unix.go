//go:build !windows
// +build !windows

package mux

import (
	"os"
	"os/signal"
	"syscall"
)

func notifyWinch(c chan<- os.Signal) {
	signal.Notify(c, syscall.SIGWINCH)
}
