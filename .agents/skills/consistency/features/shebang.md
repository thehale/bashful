---
title: shebang
---
<!--
Copyright (c) 2026 Joseph Hale
SPDX-License-Identifier: MPL-2.0
-->

- **`shebang` is a general shebang checker.** It checks that each file's
  shebang is the one expected, whatever the language, and its help,
  README and examples say so rather than present it as Bash's.
- **`--expect` names the shebang to expect**, as in
  `bashful shebang --expect '#!/bin/sh' script.sh`. It is `#!/usr/bin/env bash`
  when not given. The operands are files to check.
