// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package order

import (
	"bytes"
	"cmp"
	"regexp"
	"slices"

	"mvdan.cc/sh/v3/syntax"
)

const (
	withComments = true
	onExit       = ^uint(0)
)

var nonIdentifier = regexp.MustCompile(`[^A-Za-z0-9_]+`)

type File struct {
	src    []byte
	syntax *syntax.File
}

type call struct {
	name string
	at   uint
}

func Parse(src []byte, name string) (*File, error) {
	parser := syntax.NewParser(syntax.KeepComments(withComments), syntax.Variant(syntax.LangBash))
	tree, err := parser.Parse(bytes.NewReader(src), name)
	return &File{src: src, syntax: tree}, err
}

func (f *File) Definitions() []string {
	var names []string
	for _, function := range f.functions() {
		names = append(names, name(function))
	}
	return names
}

func (f *File) functions() []*syntax.Stmt {
	return slices.DeleteFunc(slices.Clone(f.syntax.Stmts), isStatement)
}

func isStatement(stmt *syntax.Stmt) bool {
	return !isFunction(stmt)
}

func isFunction(stmt *syntax.Stmt) bool {
	_, ok := stmt.Cmd.(*syntax.FuncDecl)
	return ok
}

func name(function *syntax.Stmt) string {
	return declaration(function).Name.Value
}

func declaration(function *syntax.Stmt) *syntax.FuncDecl {
	return function.Cmd.(*syntax.FuncDecl)
}

func (f *File) Callgraph() []string {
	return walkAll(f.graph(), f.roots(), nil)
}

func (f *File) graph() map[string][]string {
	graph := map[string][]string{}
	for _, function := range f.functions() {
		graph[name(function)] = callees(declaration(function).Body, f.Definitions(), name(function))
	}
	return graph
}

func callees(body syntax.Node, names []string, caller string) []string {
	calls := slices.DeleteFunc(callsIn(body), func(c call) bool {
		return !slices.Contains(names, c.name) || c.name == caller
	})
	slices.SortStableFunc(calls, func(a, b call) int { return cmp.Compare(a.at, b.at) })
	return firstOfEach(calls)
}

func callsIn(node syntax.Node) []call {
	var calls []call
	for _, command := range commands(node) {
		calls = append(calls, callsBy(command)...)
	}
	return calls
}

func commands(node syntax.Node) []*syntax.CallExpr {
	var commands []*syntax.CallExpr
	syntax.Walk(node, func(node syntax.Node) bool {
		if command, ok := node.(*syntax.CallExpr); ok {
			commands = append(commands, command)
		}
		return true
	})
	return commands
}

func callsBy(command *syntax.CallExpr) []call {
	if commandName(command) == "trap" {
		return handlers(command)
	} else {
		return []call{{name: commandName(command), at: command.Pos().Offset()}}
	}
}

func handlers(trap *syntax.CallExpr) []call {
	var calls []call
	for _, name := range identifiers(action(trap)) {
		calls = append(calls, call{name: name, at: onExit})
	}
	return calls
}

func action(trap *syntax.CallExpr) []*syntax.Word {
	args := trap.Args[1:]
	if len(args) > 0 && args[0].Lit() == "--" {
		args = args[1:]
	}
	return args[:min(1, len(args))]
}

func commandName(command *syntax.CallExpr) string {
	if len(command.Args) == 0 {
		return ""
	} else {
		return literal(command.Args[0].Parts[0])
	}
}

func literal(node syntax.Node) string {
	switch node := node.(type) {
	case *syntax.Lit:
		return node.Value
	case *syntax.SglQuoted:
		return node.Value
	default:
		return ""
	}
}

func identifiers(words []*syntax.Word) []string {
	var names []string
	for _, word := range words {
		syntax.Walk(word, func(node syntax.Node) bool {
			names = append(names, slices.DeleteFunc(nonIdentifier.Split(literal(node), -1), isEmpty)...)
			return true
		})
	}
	return names
}

func isEmpty(name string) bool {
	return name == ""
}

func firstOfEach(calls []call) []string {
	var names []string
	for _, c := range calls {
		if !slices.Contains(names, c.name) {
			names = append(names, c.name)
		}
	}
	return names
}

func (f *File) roots() []string {
	if entry := f.entry(); entry == "" {
		return f.Definitions()
	} else {
		return []string{entry}
	}
}

func (f *File) entry() string {
	for _, stmt := range f.statements() {
		for _, command := range commands(stmt) {
			if name := commandName(command); slices.Contains(f.Definitions(), name) {
				return name
			}
		}
	}
	return ""
}

func (f *File) statements() []*syntax.Stmt {
	return slices.DeleteFunc(slices.Clone(f.syntax.Stmts), isFunction)
}

func walkAll(graph map[string][]string, names []string, order []string) []string {
	for _, name := range names {
		order = walk(graph, name, order)
	}
	return order
}

func walk(graph map[string][]string, name string, order []string) []string {
	if slices.Contains(order, name) {
		return order
	} else {
		return walkAll(graph, graph[name], append(order, name))
	}
}
