// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
)

const (
	exitFound        = 1
	exitFailed       = 1
	exitUsage        = 2
	exitPrecondition = 5
)

type problem struct {
	Code     string `json:"code"`
	ExitCode int    `json:"exit_code"`
	Message  string `json:"message"`
	File     string `json:"file,omitempty"`
	Run      string `json:"run,omitempty"`
}

type exitStatus int

func (p *problem) Error() string {
	return p.Message
}

func (s exitStatus) Error() string {
	return fmt.Sprintf("exit status %d", int(s))
}

func misuse(message string, help string) *problem {
	return &problem{Code: "USAGE", ExitCode: exitUsage, Message: message, Run: help}
}

func unreadable(file string) *problem {
	return &problem{Code: "UNREADABLE", ExitCode: exitPrecondition, Message: "cannot read " + file, File: file}
}

func unparsable(file string, err error) *problem {
	return &problem{Code: "UNPARSABLE", ExitCode: exitPrecondition, Message: "cannot parse " + err.Error(), File: file}
}

func refused(file string, outcome string, err error) *problem {
	message := fmt.Sprintf("%s: not %s, %v", file, outcome, err)
	return &problem{Code: "REFUSED", ExitCode: exitPrecondition, Message: message, File: file}
}

func unwritten(file string, outcome string, err error) *problem {
	message := fmt.Sprintf("%s: not %s, %v", file, outcome, reason(err))
	return &problem{Code: "NOT_WRITTEN", ExitCode: exitFailed, Message: message, File: file}
}

func reason(err error) error {
	var path *fs.PathError
	if errors.As(err, &path) {
		return path.Err
	} else {
		return err
	}
}

func (p *problem) print(stderr io.Writer, asJSON bool) {
	if asJSON {
		line, _ := json.Marshal(map[string]*problem{"error": p})
		emit(stderr, "%s\n", line)
	} else {
		emit(stderr, "bashful: %s\n", p.Message)
		p.printUsageHint(stderr)
	}
}

func (p *problem) printUsageHint(stderr io.Writer) {
	if p.Run != "" {
		emit(stderr, "Run '%s' for usage.\n", p.Run)
	}
}
