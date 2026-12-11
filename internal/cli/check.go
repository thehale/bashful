// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/thehale/bashful/internal/rewrite"
)

type eachFile func(r *report, path string, src []byte)

func runCheck(cmd *cobra.Command, args []string, empty string, inspect eachFile) error {
	paths := operands(args)
	if isTerminalInput(cmd.InOrStdin(), paths) {
		return misuse(cmd.Name()+" takes the paths to check, as in: bashful "+cmd.Name()+" script.sh", helpHint(cmd))
	} else {
		r := newReport(cmd)
		eachPath(cmd.InOrStdin(), paths, r, func(path string) { inspectFile(r, path, inspect) })
		return r.close(empty)
	}
}

func inspectFile(r *report, path string, inspect eachFile) {
	if src, err := read(path); err == nil {
		inspect(r, path, src)
	} else {
		r.problem(unreadable(path))
	}
}

func read(path string) ([]byte, error) {
	file, err := os.Stat(path)
	switch {
	case err != nil:
		return nil, err
	case !file.Mode().IsRegular():
		return nil, os.ErrInvalid
	default:
		return os.ReadFile(path)
	}
}

func writeFix(r *report, path string, src []byte, outcome string) {
	if err := rewrite.Replace(path, src); err == nil {
		r.fixed(path, outcome)
	} else {
		r.problem(unwritten(path, outcome, err))
	}
}
