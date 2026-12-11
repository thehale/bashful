// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package order

import "testing"

func TestReorder(t *testing.T) {
	cases := map[string]string{
		"main() {\n\tb\n\ta\n}\n\na() {\n\t:\n}\n\nb() {\n\t:\n}\n\nmain\n":  "main() {\n\tb\n\ta\n}\n\nb() {\n\t:\n}\n\na() {\n\t:\n}\n\nmain\n",
		"main() {\n\tb\n\ta\n}\n\na() {\n\t:\n}\n\nb() {\n\t:\n}":            "main() {\n\tb\n\ta\n}\n\nb() {\n\t:\n}\n\na() {\n\t:\n}",
		"main() { b; a; }\n# Says b.\nb() { :; }\n\n# Says a.\na() { :; }\n": "main() { b; a; }\n# Says b.\nb() { :; }\n\n# Says a.\na() { :; }\n",
		"main() { b; a; }\n# Says a.\na() { :; }\n# Says b.\nb() { :; }\n":   "main() { b; a; }\n\n# Says b.\nb() { :; }\n\n# Says a.\na() { :; }\n",
		"#!/bin/bash\nb() { :; }\na() { b; }\na\n":                           "#!/bin/bash\na() { b; }\n\nb() { :; }\na\n",
	}
	for src, want := range cases {
		file, err := Parse([]byte(src), "script")
		if err != nil {
			t.Fatal(err)
		}
		if got, err := file.Reorder(); err != nil || string(got) != want {
			t.Errorf("Reorder(%q) = %q, %v; want %q", src, got, err, want)
		}
	}
}

func TestReorderRefusesDetachedComment(t *testing.T) {
	file, err := Parse([]byte("a() { :; }\n\n# Helpers.\n\nmain() { a; }\nmain\n"), "script")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Reorder(); err != ErrDetached {
		t.Errorf("Reorder() error = %v; want %v", err, ErrDetached)
	}
}

func TestReorderRefusesSharedLine(t *testing.T) {
	sources := []string{
		"a() { :; }; b() { a; }; echo ran\nb\n",
		"a() { :; }; echo ran\nb() { a; }\nb\n",
	}
	for _, src := range sources {
		file, err := Parse([]byte(src), "script")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Reorder(); err != ErrInterleaved {
			t.Errorf("Reorder(%q) error = %v; want %v", src, err, ErrInterleaved)
		}
	}
}

func TestReorderCarriesDocCommentOnFirstLine(t *testing.T) {
	file, err := Parse([]byte("# Says b.\nb() { :; }\na() { b; }\na\n"), "script")
	if err != nil {
		t.Fatal(err)
	}
	want := "a() { b; }\n\n# Says b.\nb() { :; }\na\n"
	if got, err := file.Reorder(); err != nil || string(got) != want {
		t.Errorf("Reorder() = %q, %v; want %q", got, err, want)
	}
}
