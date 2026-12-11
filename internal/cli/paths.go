// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"bufio"
	"io"
	"slices"
	"strings"
)

const stdinPath = "-"

func operands(args []string) []string {
	if len(args) == 0 {
		return []string{stdinPath}
	} else {
		return args
	}
}

func isTerminalInput(in io.Reader, paths []string) bool {
	return isTerminal(in) && slices.Contains(paths, stdinPath)
}

func eachPath(in io.Reader, paths []string, r *report, visit func(path string)) {
	for _, path := range paths {
		if path == stdinPath {
			eachLine(in, r, visit)
		} else {
			visit(path)
		}
	}
}

func eachLine(in io.Reader, r *report, visit func(line string)) {
	lines := bufio.NewScanner(in)
	for lines.Scan() {
		if line := strings.TrimSuffix(lines.Text(), "\r"); line != "" {
			visit(line)
		}
	}
	if lines.Err() != nil {
		r.problem(unreadable("stdin"))
	}
}
