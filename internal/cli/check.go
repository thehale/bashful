// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/thehale/bashful/internal/rewrite"
)

type inspector interface {
	inspect(r *report, path string, src []byte)
	finish(r *report)
}

type eachFile func(r *report, path string, src []byte)

func (each eachFile) inspect(r *report, path string, src []byte) {
	each(r, path, src)
}

func (eachFile) finish(*report) {}

func runCheck(cmd *cobra.Command, args []string, empty string, c inspector) error {
	paths := operands(args)
	if isTerminalInput(cmd.InOrStdin(), paths) {
		return misuse(cmd.Name()+" takes the paths to check, as in: bashful "+cmd.Name()+" script.sh", helpHint(cmd))
	} else {
		r := newReport(cmd)
		eachPath(cmd.InOrStdin(), paths, r, func(path string) { inspectFile(r, path, c) })
		c.finish(r)
		return r.close(empty)
	}
}

func inspectFile(r *report, path string, c inspector) {
	if src, err := read(path); err == nil {
		c.inspect(r, path, src)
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
