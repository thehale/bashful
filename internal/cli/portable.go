// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/thehale/bashful/internal/portable"
)

const (
	portableMisuse = "portable takes paths and the flag --group-by"
	portableEmpty  = "Every line runs on macOS and Git Bash."
	byFile         = "file"
	byRule         = "rule"
)

type portableFinding struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
	Rule string `json:"rule"`
}

type unportableLine struct {
	path string
	line portable.Line
}

type ruleGrouping struct {
	found []unportableLine
}

func portableCommand() *cobra.Command {
	var grouping string
	cmd := &cobra.Command{
		Use:     "portable [--group-by file|rule] [<path>...]",
		Short:   "Find spellings that do not run on macOS or Git Bash.",
		GroupID: checks,
		Long: `Names each line that uses an option only GNU tools read, syntax newer than
the bash 3.2 that macOS runs, or a tool Git Bash lacks, as file:line:text on
stdout, and says why on stderr. It names them file by file as it reads them;
--group-by rule gathers them under each rule instead, once it has read every
file.`,
		Example: `bashful portable script.sh
bashful portable --group-by rule *.sh
git ls-files '*.sh' | bashful portable`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			switch grouping {
			case byFile:
				return runCheck(cmd, args, portableEmpty, eachFile(reportUnportable))
			case byRule:
				return runCheck(cmd, args, portableEmpty, &ruleGrouping{})
			default:
				return misuse("--group-by takes file or rule, not '"+grouping+"'", helpHint(cmd))
			}
		},
	}
	cmd.Flags().StringVar(&grouping, "group-by", byFile, "the `grouping` of the findings, file or rule")
	_ = cmd.RegisterFlagCompletionFunc("group-by", cobra.FixedCompletions([]string{byFile, byRule}, cobra.ShellCompDirectiveNoFileComp))
	cmd.SetFlagErrorFunc(flagMisuse(portableMisuse, valueHint{flag: "group-by", message: "--group-by takes file or rule, as in: --group-by rule"}))
	return cmd
}

func reportUnportable(r *report, path string, src []byte) {
	for _, line := range portable.Find(src) {
		reportLine(r, unportableLine{path: path, line: line})
	}
}

func (g *ruleGrouping) inspect(_ *report, path string, src []byte) {
	for _, line := range portable.Find(src) {
		g.found = append(g.found, unportableLine{path: path, line: line})
	}
}

func (g *ruleGrouping) finish(r *report) {
	for _, rule := range portable.Rules() {
		for _, found := range g.found {
			if found.line.Rule.Name == rule.Name {
				reportLine(r, found)
			}
		}
	}
}

func reportLine(r *report, found unportableLine) {
	line := found.line
	r.because(line.Rule.Why)
	r.finding(fmt.Sprintf("%s:%d:%s", found.path, line.Number, line.Text), portableFinding{File: found.path, Line: line.Number, Text: line.Text, Rule: line.Rule.Name})
}
