// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

func noArguments(message string) cobra.PositionalArgs {
	return arguments(0, message)
}

func oneArgument(message string) cobra.PositionalArgs {
	return arguments(1, message)
}

func arguments(count int, message string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) == count {
			return nil
		} else {
			return misuse(message, helpHint(cmd))
		}
	}
}

type valueHint struct {
	flag    string
	message string
}

func flagMisuse(message string, hints ...valueHint) func(*cobra.Command, error) error {
	return func(cmd *cobra.Command, err error) error {
		return misuse(explain(err, message, hints), helpHint(cmd))
	}
}

func explain(err error, message string, hints []valueHint) string {
	for _, hint := range hints {
		if strings.Contains(err.Error(), "needs an argument: --"+hint.flag) {
			message = hint.message
		}
	}
	return message
}

func helpHint(cmd *cobra.Command) string {
	switch {
	case cmd.Annotations[helpOf] == parent:
		return helpHint(cmd.Parent())
	case !cmd.HasParent():
		return "bashful --help"
	case !cmd.Parent().HasParent():
		return "bashful help " + cmd.Name()
	default:
		return cmd.CommandPath() + " --help"
	}
}
