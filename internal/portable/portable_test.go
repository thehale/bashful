// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package portable

import "testing"

func TestFindNumbersEachLineWithTheRuleItBreaks(t *testing.T) {
	found := Find([]byte("echo\nrsync -a from to\nmapfile -t lines\n"))

	if len(found) != 2 || found[0].Number != 2 || found[0].Text != "rsync -a from to" || found[1].Rule.Name != "newer-bash" {
		t.Errorf("Find = %+v", found)
	}
}

func TestFindNothingInAnEmptyFile(t *testing.T) {
	if found := Find(nil); found != nil {
		t.Errorf("Find(nil) = %+v", found)
	}
}
