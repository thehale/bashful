// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package rewrite

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceKeepsTheMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script")
	write(t, path, "before", 0o750)

	if err := Replace(path, []byte("after")); err != nil {
		t.Fatal(err)
	}

	file, _ := os.Stat(path)
	if file.Mode().Perm() != 0o750 {
		t.Errorf("mode = %v, want 0750", file.Mode().Perm())
	}
}

func TestReplaceWritesThroughASymlink(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "target"), "before", 0o644)
	if err := os.Symlink("target", filepath.Join(dir, "link")); err != nil {
		t.Skip("no symlinks here:", err)
	}

	if err := Replace(filepath.Join(dir, "link"), []byte("after")); err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(filepath.Join(dir, "target")); string(got) != "after" {
		t.Errorf("target holds %q, want %q", got, "after")
	}
}

func TestAbandonRemovesACopyInProgress(t *testing.T) {
	copy, err := os.CreateTemp(t.TempDir(), "script.*")
	if err != nil {
		t.Fatal(err)
	}
	_ = copy.Close()
	copies.Store(copy.Name(), struct{}{})

	Abandon()

	if _, err := os.Stat(copy.Name()); !os.IsNotExist(err) {
		t.Errorf("the copy %s is still there", copy.Name())
	}
}

func write(t *testing.T, path string, text string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}
