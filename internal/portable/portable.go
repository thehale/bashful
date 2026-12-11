// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package portable

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
)

const (
	posixTools   = `awk|basename|cat|chmod|chown|cmp|comm|cp|cut|date|df|diff|dirname|du|expr|find|grep|head|install|join|ln|ls|mkdir|mktemp|mv|nl|paste|readlink|rm|rmdir|sed|seq|sort|split|stat|tail|tee|touch|tr|uniq|wc|xargs`
	commandStart = `(^|[|;&(]|\$\()[[:space:]]*`
)

type Rule struct {
	Name    string
	Why     string
	pattern *regexp.Regexp
}

var rules = []Rule{
	{
		Name: "gnu-option",
		Why:  "These spellings are GNU's. A BSD userland, which is what macOS has, rejects them. Use the short option both accept.",
		pattern: alternatives(
			commandStart+`(`+posixTools+`)( +-[^ -][^ ]*)* +--[a-z]`,
			`find .*-printf`,
			`find .*-regextype`,
			`sed +(-[a-zA-Z]+ +)*-[a-zA-Z]*[si]\b`,
			`grep +(-[a-zA-Z]+ +)*-[a-zA-Z]*P\b`,
			`date +-d\b`,
			`stat +-c\b`,
			`xargs +(-[a-zA-Z]+ +)*-[a-zA-Z]*d\b`,
			`cp +-T\b`,
			`mv +-T\b`,
		),
	},
	{
		Name: "newer-bash",
		Why:  "These need a bash newer than 3.2, which is the bash macOS runs these scripts with.",
		pattern: alternatives(
			`(declare|local|typeset) +-[a-zA-Z]*[Agn]`,
			`\b(mapfile|readarray|coproc)\b`,
			`&>>`,
			`\|&`,
			`wait +-n\b`,
			`\[\[ +-v `,
			`\$\{[a-zA-Z_]+(,,?|\^\^?|@[a-zA-Z])\}`,
			`\$\{[a-zA-Z_]+\[-[0-9]+\]\}`,
			`\$\{[a-zA-Z_]+//?[^}/]*/[^}]*\\/`,
		),
	},
	{
		Name:    "missing-in-git-bash",
		Why:     "Git Bash on Windows does not ship this tool. tar copies a tree on every machine.",
		pattern: alternatives(commandStart + `rsync\b`),
	},
}

type Line struct {
	Number int
	Text   string
	Rule   Rule
}

func alternatives(patterns ...string) *regexp.Regexp {
	return regexp.MustCompile(strings.Join(patterns, "|"))
}

func Rules() []Rule {
	return slices.Clone(rules)
}

func Find(src []byte) []Line {
	var found []Line
	for i, text := range lines(src) {
		for _, rule := range rules {
			if rule.pattern.MatchString(text) {
				found = append(found, Line{Number: i + 1, Text: text, Rule: rule})
			}
		}
	}
	return found
}

func lines(src []byte) []string {
	return strings.Split(string(bytes.TrimSuffix(src, []byte("\n"))), "\n")
}
