// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/thehale/bashful/internal/diff"
	"github.com/thehale/bashful/internal/order"
)

const (
	orderMisuse = "order takes paths and the flag --fix"
	orderEmpty  = "Every file defines its functions in call graph order."
)

type orderFinding struct {
	File        string   `json:"file"`
	Definitions []string `json:"definitions"`
	Callgraph   []string `json:"callgraph"`
}

func orderCommand() *cobra.Command {
	var fix bool
	cmd := &cobra.Command{
		Use:     "order [--fix] [<path>...]",
		Short:   "Find functions defined out of the order the call graph reaches them.",
		GroupID: checks,
		Annotations: map[string]string{
			precondition: "it cannot read or parse a file, or --fix refuses one",
		},
		Long: `Prints a diff on stdout for each file whose functions are out of order,
reading the graph depth first from the function the file hands control to.
--fix moves each function to where the graph reaches it instead, carrying
its doc comment along, and names each file it reordered. It refuses a file
the graph does not reach every function of, one with a statement between
the functions, and one with a comment between them that is no function's
doc comment.`,
		Example: `bashful order script.sh
bashful order --fix lib/*.sh
bashful order callgraph script.sh`,
		Args: cobra.ArbitraryArgs,
		ValidArgsFunction: func(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveDefault
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if fix {
				return runCheck(cmd, args, orderEmpty, parseThen(reorder))
			} else {
				compare := comparer(colors(cmd))
				return runCheck(cmd, args, orderEmpty, parseThen(compare))
			}
		},
	}
	cmd.Flags().BoolVar(&fix, "fix", off, "move each function to where the call graph reaches it")
	cmd.SetFlagErrorFunc(flagMisuse(orderMisuse))
	cmd.AddCommand(
		listCommand("callgraph", "the order the call graph reaches", (*order.File).Callgraph),
		listCommand("definitions", "the order the file defines", (*order.File).Definitions),
	)
	return cmd
}

func parseThen(inspect func(r *report, path string, file *order.File)) eachFile {
	return func(r *report, path string, src []byte) {
		if file, err := order.Parse(src, path); err == nil {
			inspect(r, path, file)
		} else {
			r.problem(unparsable(path, err))
		}
	}
}

func reorder(r *report, path string, file *order.File) {
	reordered, err := file.Reorder()
	switch {
	case err != nil:
		r.problem(refused(path, "reordered", err))
	case !file.IsInOrder():
		writeFix(r, path, reordered, "reordered")
	}
}

func comparer(paint painter) func(r *report, path string, file *order.File) {
	return func(r *report, path string, file *order.File) {
		if !file.IsInOrder() {
			finding := orderFinding{File: path, Definitions: file.Definitions(), Callgraph: file.Callgraph()}
			r.finding(unifiedDiff(finding, paint), finding)
		}
	}
}

func unifiedDiff(finding orderFinding, paint painter) string {
	lines := []string{
		paint("--- "+finding.File+": definition order", bold),
		paint("+++ "+finding.File+": call graph order (expected)", bold),
	}
	for _, hunk := range diff.Unified(finding.Definitions, finding.Callgraph) {
		lines = append(lines, paint(hunk.Header, cyan))
		for _, line := range hunk.Lines {
			lines = append(lines, paint(line, diffColor(line)))
		}
	}
	return strings.Join(lines, "\n")
}

func diffColor(line string) string {
	switch line[0] {
	case '-':
		return red
	case '+':
		return green
	default:
		return ""
	}
}

func listCommand(name string, note string, list func(*order.File) []string) *cobra.Command {
	misuse := name + " takes one file"
	cmd := &cobra.Command{
		Use:         name + " <file>",
		Short:       note,
		Annotations: map[string]string{helpOf: parent},
		Args:        oneArgument(misuse),
		RunE: func(cmd *cobra.Command, args []string) error {
			r := newReport(cmd)
			inspectFile(r, args[0], parseThen(lister(list)))
			return r.close("")
		},
	}
	cmd.SetFlagErrorFunc(flagMisuse(misuse + " and no flag"))
	return cmd
}

func lister(list func(*order.File) []string) func(r *report, path string, file *order.File) {
	return func(r *report, _ string, file *order.File) {
		for _, name := range list(file) {
			r.write(name, name)
		}
	}
}
