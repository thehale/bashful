---
name: consistency
title: Consistency
description: >-
  The durable record of this project's major design choices, and the
  principles behind them. Use before changing anything a person using the
  project sees or relies on.
license: MPL-2.0
---
<!--
Copyright (c) 2026 Joseph Hale
SPDX-License-Identifier: MPL-2.0
-->

Keep every choice recorded here true. If your change needs to break one, stop
and ask the operator. Where the code disagrees with a choice, the choice is the
intent, so raise the gap rather than copying the code.

## Principles

A principle is a governing idea that applies across the whole project.

- **bashful follows cli.style in full.** Every principle at
  <https://cli.style/> that applies to a check tool holds, ergonomic ones
  included: help with examples at every depth, `--json` for findings and
  errors, a version command, shell completions, distinct exit codes, and
  terminal detection on each stream. A change to the command line is measured
  against it.
- **Exit codes follow cli.style.** 0 finds nothing, 1 finds something or
  cannot write a fix, 2 is a usage error, and 5 is a file bashful cannot read
  or parse, or one `--fix` refuses.
- **The JSON output may change until 1.0.** bashful is a personal tool and its
  releases are pre-1.0, so a change to a JSON shape is allowed.
- **Every check works on stock macOS, Windows and Linux.** That is macOS's
  bash 3.2 and BSD tools, Git Bash on Windows, and Linux, with `order --fix`
  among them. A run on the real machines shows it. CI runs on Linux alone,
  with no macOS or Windows runner.
- **bashful is written in Go, and the bats suite is its specification.** The
  suite in `.tests` runs the built binary as a user would, and a change to
  what it pins is a change to the interface.
- **The README presents bashful as a standalone tool.** Its tagline is
  "Simple tools for better bash", and its examples check a single file, with
  no piping and no filelike.
- **bashful keeps the intent and capability of the scripts it replaces.** Each
  check still does what its script was for, and a user can still do everything
  the script let them do: it catches the same lines and files, refuses or skips
  no file the script handled whole, and keeps every option. Its presentation,
  such as the stream or wording of a line, may differ.
- **bashful is a project of its own.** It owns its interface and its releases,
  apart from thehale/template, which installs it like any other user.

## Where to look

Read the files that cover what your change touches.

- [features.md](features.md): the parts a person using the project meets by
  name, such as a component, a command or a mode.
- [input.md](input.md): how every check takes the paths it checks.
- [glossary.md](glossary.md): the project's domain language.
- [history.md](history.md): how changes land as commits.

## Updating this skill

Change this skill only when the operator settles a lasting choice in their own
words, whether it's new or replaces one recorded here. A commit isn't their
words, even one they wrote or merged, since code can hold a shortcut meant to
be cleaned up later.

Write each choice as a rule in force, in plain words and the project's
spelling, without exceptions, history, or how the code carries it out. Call
each thing by the operator's name for it, and give the code's name as a synonym
where it differs. Where commits on the default branch settled the choice, end
with them, written as `abcdef12`.

Put each choice in the file that covers it, and follow that file's own Updating
this skill section if it has one. A choice that reaches across features gets a
top-level `<subject>.md`, listed under Where to look, and each of its kinds a
`<subject>/<kind>.md`.
