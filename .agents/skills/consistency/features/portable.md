---
title: portable
---
<!--
Copyright (c) 2026 Joseph Hale
SPDX-License-Identifier: MPL-2.0
-->

- **Findings come file by file by default.** `portable` names each line as it
  reads the file, in line order, so its output streams. It says why on
  stderr whenever the rule changes from the line before.
- **`--group-by rule` gathers them under each rule.** It is the one other
  grouping, and it waits until it has read every file.
