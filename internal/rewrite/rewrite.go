// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package rewrite

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

var copies sync.Map

func Replace(path string, contents []byte) error {
	target, err := filepath.EvalSymlinks(path)
	if err == nil {
		err = replaceTarget(target, contents)
	}
	return err
}

func replaceTarget(target string, contents []byte) error {
	original, err := os.Stat(target)
	if err == nil {
		err = writeBeside(target, contents, original.Mode())
	}
	return err
}

func writeBeside(target string, contents []byte, mode os.FileMode) error {
	replacement, err := os.CreateTemp(filepath.Dir(target), filepath.Base(target)+".*")
	if err == nil {
		copies.Store(replacement.Name(), struct{}{})
		defer discard(replacement.Name())
		err = swapIn(replacement, target, contents, mode)
	}
	return err
}

func swapIn(replacement *os.File, target string, contents []byte, mode os.FileMode) error {
	_, err := replacement.Write(contents)
	if err == nil {
		err = replacement.Sync()
	}
	err = errors.Join(err, replacement.Close())
	if err == nil {
		err = os.Chmod(replacement.Name(), mode)
	}
	if err == nil {
		err = os.Rename(replacement.Name(), target)
	}
	return err
}

func discard(name string) {
	copies.Delete(name)
	_ = os.Remove(name)
}

func Abandon() {
	copies.Range(func(name, _ any) bool {
		_ = os.Remove(name.(string))
		return true
	})
}
