// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func emit(out io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(out, format, args...)
}

func wantsJSON(cmd *cobra.Command) bool {
	asJSON, _ := cmd.Flags().GetBool("json")
	return asJSON
}

func jsonRequested(args []string) bool {
	if end := slices.Index(args, "--"); end >= 0 {
		args = args[:end]
	}
	return slices.ContainsFunc(args, isJSONFlag)
}

func isJSONFlag(arg string) bool {
	setting, isSet := strings.CutPrefix(arg, "--json=")
	on, _ := strconv.ParseBool(setting)
	return arg == "--json" || isSet && on
}
