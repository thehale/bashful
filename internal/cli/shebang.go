// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/thehale/bashful/internal/shebang"
)

const shebangMisuse = "shebang takes paths and the flags --fix and --expect"

type shebangFinding struct {
	File     string `json:"file"`
	Shebang  string `json:"shebang"`
	Expected string `json:"expected"`
}

func shebangCommand() *cobra.Command {
	var fix bool
	var expected string
	cmd := &cobra.Command{
		Use:     "shebang [--fix] [--expect <shebang>] [<path>...]",
		Short:   "Find files whose shebang is not the one expected.",
		GroupID: checks,
		Long: `Names each file whose first line is a shebang other than the expected one,
one path per line on stdout. A file without a shebang passes, and a shebang's
line that ends in CR is wrong unless --expect ends in CR too. --fix writes the
expected shebang over the first line instead, changing nothing past it, and
names each file it rewrote.`,
		Example: `bashful shebang --expect '#!/bin/sh' script.sh
bashful shebang --fix *.sh
git ls-files | bashful shebang --expect '#!/usr/bin/env python3'`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			empty := "Every shebang is " + expected + "."
			if err := checkExpect(cmd, expected); err != nil {
				return err
			} else if fix {
				return runCheck(cmd, args, empty, rewriter(expected))
			} else {
				return runCheck(cmd, args, empty, reporter(expected))
			}
		},
	}
	cmd.Flags().BoolVar(&fix, "fix", off, "rewrite each wrong shebang")
	cmd.Flags().StringVar(&expected, "expect", "#!/usr/bin/env bash", "the `shebang` to expect")
	cmd.SetFlagErrorFunc(flagMisuse(shebangMisuse, valueHint{flag: "expect", message: "--expect takes a shebang, as in: --expect '#!/bin/sh'"}))
	return cmd
}

func checkExpect(cmd *cobra.Command, expected string) error {
	if strings.HasPrefix(expected, "#!") && !strings.Contains(expected, "\n") {
		return nil
	} else {
		return misuse("--expect takes a shebang, one line that starts with #!, not '"+expected+"'", helpHint(cmd))
	}
}

func rewriter(expected string) eachFile {
	return func(r *report, path string, src []byte) {
		if shebang.IsWrong(src, expected) {
			writeFix(r, path, shebang.Replace(src, expected), "rewritten")
		}
	}
}

func reporter(expected string) eachFile {
	return func(r *report, path string, src []byte) {
		if shebang.IsWrong(src, expected) {
			r.because("Wrong shebang, expected '" + expected + "':")
			r.finding(path, shebangFinding{File: path, Shebang: shebang.FirstLine(src), Expected: expected})
		}
	}
}
