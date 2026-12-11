// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"errors"
	"io"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

const issues = "https://github.com/thehale/bashful/issues"

func Run(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) (status int) {
	defer func() {
		if crash := recover(); crash != nil {
			status = reportCrash(stderr, args, crash)
		}
	}()
	cmd, err := execute(args, stdin, stdout, stderr)
	return statusOf(cmd, err, stderr, jsonRequested(args))
}

func execute(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) (*cobra.Command, error) {
	root := rootCommand()
	root.SetArgs(args)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)
	return root.ExecuteC()
}

func statusOf(cmd *cobra.Command, err error, stderr io.Writer, asJSON bool) int {
	var status exitStatus
	switch {
	case err == nil:
		return 0
	case errors.As(err, &status):
		return int(status)
	default:
		p := asProblem(cmd, err)
		p.print(stderr, asJSON)
		return p.ExitCode
	}
}

func asProblem(cmd *cobra.Command, err error) *problem {
	var known *problem
	if errors.As(err, &known) {
		return known
	} else {
		return misuse(err.Error(), helpHint(cmd))
	}
}

func reportCrash(stderr io.Writer, args []string, crash any) int {
	emit(stderr, "bashful: crashed, which is a bug in bashful, not in how you ran it: %v\n", crash)
	emit(stderr, "Please report it at %s with this:\n", issues)
	emit(stderr, "  %s\n  bashful %s\n\n%s", readBuild(), strings.Join(args, " "), debug.Stack())
	return exitFailed
}
