// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/thehale/bashful/internal/cli"
	"github.com/thehale/bashful/internal/rewrite"
)

func main() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go exitOn(signals)
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func exitOn(signals chan os.Signal) {
	received := <-signals
	rewrite.Abandon()
	os.Exit(128 + int(received.(syscall.Signal)))
}
