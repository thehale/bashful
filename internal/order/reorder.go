// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package order

import (
	"bytes"
	"cmp"
	"errors"
	"maps"
	"slices"

	"mvdan.cc/sh/v3/syntax"
)

var (
	ErrUnreached   = errors.New("the call graph does not reach every function")
	ErrInterleaved = errors.New("a statement sits between the functions")
	ErrDetached    = errors.New("a comment between the functions belongs to none of them")
)

type span struct {
	first, last uint
}

type spans map[string]span

func (f *File) IsInOrder() bool {
	return slices.Equal(f.Callgraph(), f.Definitions())
}

func (f *File) Reorder() ([]byte, error) {
	switch {
	case f.IsInOrder():
		return f.src, nil
	case !f.reachesEveryFunction():
		return nil, ErrUnreached
	case f.isInterleaved():
		return nil, ErrInterleaved
	case f.hasDetachedLines():
		return nil, ErrDetached
	default:
		return f.arrange(f.Callgraph()), nil
	}
}

func (f *File) reachesEveryFunction() bool {
	return len(f.Callgraph()) == len(f.Definitions())
}

func (f *File) isInterleaved() bool {
	spans := f.spans()
	outer := spans.outer()
	return spans.overlap() || slices.ContainsFunc(f.statements(), func(stmt *syntax.Stmt) bool {
		return stmt.End().Line() >= outer.first && stmt.Pos().Line() <= outer.last
	})
}

func (f *File) hasDetachedLines() bool {
	return slices.ContainsFunc(f.spans().gaps(f.lines()), isNonBlank)
}

func isNonBlank(line []byte) bool {
	return len(bytes.TrimSpace(line)) > 0
}

func (f *File) lines() [][]byte {
	return bytes.SplitAfter(f.src, []byte("\n"))
}

func (f *File) arrange(order []string) []byte {
	lines, spans, ending := f.lines(), f.spans(), lineEnding(f.src)
	text := slices.Concat(spans.head(lines), spans.body(lines, order, ending), spans.tail(lines))
	return matchFinalNewline(text, f.src, ending)
}

func (s spans) head(lines [][]byte) []byte {
	return bytes.Join(lines[:s.outer().first-1], nil)
}

func (s spans) body(lines [][]byte, order []string, ending []byte) []byte {
	return bytes.Join(s.texts(lines, order, ending), ending)
}

func (s spans) tail(lines [][]byte) []byte {
	return bytes.Join(lines[s.outer().last:], nil)
}

func (f *File) spans() spans {
	spans := spans{}
	for _, function := range f.functions() {
		spans[name(function)] = span{first: start(function, f.shebangLines()), last: function.End().Line()}
	}
	return spans
}

func (f *File) shebangLines() uint {
	if bytes.HasPrefix(f.src, []byte("#!")) {
		return 1
	} else {
		return 0
	}
}

func start(function *syntax.Stmt, shebangLines uint) uint {
	comments := commentLines(function)
	first := function.Pos().Line()
	for first-1 > shebangLines && slices.Contains(comments, first-1) {
		first--
	}
	return first
}

func commentLines(function *syntax.Stmt) []uint {
	var lines []uint
	for _, comment := range function.Comments {
		lines = append(lines, comment.Pos().Line())
	}
	return lines
}

func (s spans) outer() span {
	outer := span{first: ^uint(0)}
	for _, function := range s {
		outer = span{first: min(outer.first, function.first), last: max(outer.last, function.last)}
	}
	return outer
}

func (s spans) overlap() bool {
	ordered := slices.SortedFunc(maps.Values(s), func(a, b span) int { return cmp.Compare(a.first, b.first) })
	overlap := false
	for i := 1; i < len(ordered); i++ {
		overlap = overlap || ordered[i].first <= ordered[i-1].last
	}
	return overlap
}

func (s spans) gaps(lines [][]byte) [][]byte {
	var gaps [][]byte
	outer := s.outer()
	for line := outer.first; line <= outer.last; line++ {
		if !s.cover(line) {
			gaps = append(gaps, lines[line-1])
		}
	}
	return gaps
}

func (s spans) cover(line uint) bool {
	return slices.ContainsFunc(slices.Collect(maps.Values(s)), func(function span) bool {
		return function.first <= line && line <= function.last
	})
}

func (s spans) texts(lines [][]byte, order []string, ending []byte) [][]byte {
	var texts [][]byte
	for _, name := range order {
		text := bytes.Join(lines[s[name].first-1:s[name].last], nil)
		texts = append(texts, withEnding(text, ending))
	}
	return texts
}

func withEnding(text []byte, ending []byte) []byte {
	if bytes.HasSuffix(text, []byte("\n")) {
		return text
	} else {
		return slices.Concat(text, ending)
	}
}

func matchFinalNewline(text []byte, src []byte, ending []byte) []byte {
	if bytes.HasSuffix(src, []byte("\n")) {
		return text
	} else {
		return bytes.TrimSuffix(text, ending)
	}
}

func lineEnding(src []byte) []byte {
	if bytes.Contains(src, []byte("\r\n")) {
		return []byte("\r\n")
	} else {
		return []byte("\n")
	}
}
