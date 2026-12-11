// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"os"

	"github.com/mattn/go-isatty"
	"golang.org/x/sys/windows"
)

func rendersEscapes(stream any) bool {
	file, _ := stream.(*os.File)
	return isTerminal(stream) && (isatty.IsCygwinTerminal(file.Fd()) || acceptsEscapes(windows.Handle(file.Fd())))
}

func acceptsEscapes(console windows.Handle) bool {
	var mode uint32
	err := windows.GetConsoleMode(console, &mode)
	if err == nil {
		err = windows.SetConsoleMode(console, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	}
	return err == nil
}
