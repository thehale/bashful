// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package diff

import "fmt"

const context = 3

type edit struct {
	kind byte
	line string
}

type Hunk struct {
	Header string
	Lines  []string
}

type window struct {
	first, last int
}

func Unified(before, after []string) []Hunk {
	edits := edits(before, after)
	var hunks []Hunk
	for _, w := range windows(edits) {
		hunks = append(hunks, hunk(edits[w.first:w.last], edits[:w.first]))
	}
	return hunks
}

func edits(before, after []string) []edit {
	common := commonLengths(before, after)
	var edits []edit
	i, j := 0, 0
	for i < len(before) || j < len(after) {
		switch {
		case i < len(before) && j < len(after) && before[i] == after[j]:
			edits = append(edits, edit{' ', before[i]})
			i, j = i+1, j+1
		case j == len(after) || (i < len(before) && common[i+1][j] >= common[i][j+1]):
			edits = append(edits, edit{'-', before[i]})
			i++
		default:
			edits = append(edits, edit{'+', after[j]})
			j++
		}
	}
	return edits
}

func commonLengths(before, after []string) [][]int {
	common := make([][]int, len(before)+1)
	for i := range common {
		common[i] = make([]int, len(after)+1)
	}
	for i := len(before) - 1; i >= 0; i-- {
		for j := len(after) - 1; j >= 0; j-- {
			if before[i] == after[j] {
				common[i][j] = common[i+1][j+1] + 1
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}
	return common
}

func windows(edits []edit) []window {
	var windows []window
	for i, e := range edits {
		if e.kind != ' ' {
			windows = widen(windows, window{first: max(0, i-context), last: min(len(edits), i+1+context)})
		}
	}
	return windows
}

func widen(windows []window, next window) []window {
	if len(windows) > 0 && next.first <= windows[len(windows)-1].last {
		windows[len(windows)-1].last = next.last
		return windows
	} else {
		return append(windows, next)
	}
}

func hunk(edits []edit, before []edit) Hunk {
	var lines []string
	for _, e := range edits {
		lines = append(lines, string(e.kind)+e.line)
	}
	header := fmt.Sprintf("@@ -%s +%s @@", lineRange(before, edits, '-'), lineRange(before, edits, '+'))
	return Hunk{Header: header, Lines: lines}
}

func lineRange(before []edit, edits []edit, side byte) string {
	start := countSide(before, side)
	switch length := countSide(edits, side); length {
	case 0:
		return fmt.Sprintf("%d,0", start)
	case 1:
		return fmt.Sprint(start + 1)
	default:
		return fmt.Sprintf("%d,%d", start+1, length)
	}
}

func countSide(edits []edit, side byte) int {
	count := 0
	for _, e := range edits {
		if e.kind == ' ' || e.kind == side {
			count++
		}
	}
	return count
}
