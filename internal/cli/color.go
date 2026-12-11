// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"os"

	"github.com/spf13/cobra"
)

const (
	bold  = "\x1b[1m"
	red   = "\x1b[31m"
	green = "\x1b[32m"
	cyan  = "\x1b[36m"
	reset = "\x1b[0m"
)

type painter func(text string, color string) string

func colors(cmd *cobra.Command) painter {
	if isColorful(cmd) {
		return func(text string, color string) string { return color + text + reset }
	} else {
		return func(text string, _ string) string { return text }
	}
}

func isColorful(cmd *cobra.Command) bool {
	plain, _ := cmd.Flags().GetBool("no-color")
	return !plain && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && rendersEscapes(cmd.OutOrStdout())
}
