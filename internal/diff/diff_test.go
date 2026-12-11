// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package diff

import (
	"reflect"
	"strings"
	"testing"
)

func TestUnified(t *testing.T) {
	cases := []struct {
		before, after string
		want          []Hunk
	}{
		{"a b c", "a b c", nil},
		{"main second first", "main first second", []Hunk{{"@@ -1,3 +1,3 @@", []string{" main", "-second", " first", "+second"}}}},
		{"main work orphan", "main work", []Hunk{{"@@ -1,3 +1,2 @@", []string{" main", " work", "-orphan"}}}},
		{"a", "b", []Hunk{{"@@ -1 +1 @@", []string{"-a", "+b"}}}},
		{"", "a", []Hunk{{"@@ -0,0 +1 @@", []string{"+a"}}}},
		{"x 1 2 3 4 5 6 7 8 y", "X 1 2 3 4 5 6 7 8 Y", []Hunk{
			{"@@ -1,4 +1,4 @@", []string{"-x", "+X", " 1", " 2", " 3"}},
			{"@@ -7,4 +7,4 @@", []string{" 6", " 7", " 8", "-y", "+Y"}},
		}},
		{"x 1 2 3 4 5 6 y", "X 1 2 3 4 5 6 Y", []Hunk{
			{"@@ -1,8 +1,8 @@", []string{"-x", "+X", " 1", " 2", " 3", " 4", " 5", " 6", "-y", "+Y"}},
		}},
	}
	for _, c := range cases {
		got := Unified(strings.Fields(c.before), strings.Fields(c.after))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Unified(%q, %q) = %q, want %q", c.before, c.after, got, c.want)
		}
	}
}
