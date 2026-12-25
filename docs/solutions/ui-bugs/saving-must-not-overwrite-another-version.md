---
title: "Saving over a file that changed on disk loses the other version"
date: 2026-12-25
problem_type: ui-bugs
module: cmd/calcmark/docfile
tags:
  - tui
  - files
  - agents
  - recovery
---

## Symptom

An agent and a person edited the same document. The editor saved its own text
over the agent's without a word. A crash or a closed terminal lost everything
typed since the last save.

## Root cause

The editor read the file once and assumed it owned it from then on. It also
wrote in place, so a write that stopped half way left half a file.

## Solution

- The editor compares the file on disk with what it last read. With nothing
  unsaved it reloads; otherwise it says so and asks at the next save.
- `docfile.Write` fills a new file in the same directory, syncs it, and renames
  it over the old one.
- `docfile.Recovery` keeps unsaved text in the user's state directory and
  offers it the next time the file opens. Copies that belong to an editor still
  running are left alone.

## Prevention

- Write documents only with `docfile.Write`.
- A new modification time or size only says it is worth reading the file. What
  decides is the content, so a rewrite with the same text asks nothing.
- Tests and tapes need a state directory of their own (`XDG_STATE_HOME`), or
  one run's recovery copy shows up as a question in the next.
