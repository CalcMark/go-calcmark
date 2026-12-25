---
title: "The command line and the MCP server must give the same answer"
date: 2026-12-25
problem_type: code-organization
module: cmd/calcmark
tags:
  - cli
  - mcp
  - agents
---

## Context

`cm eval`, `cm check`, `cm fmt` and `cm mcp` do the same four things for
different callers. Written separately, they would drift: a different rounding,
a missing diagnostic, another idea of what a `.md` file calculates.

## What works

- `docrun` evaluates, checks and formats text held in memory. `reference` looks
  up the language. Neither reads a file or prints. Commands and MCP tools only
  read input and shape output.
- Trying another value rewrites that variable's line and reads the document
  again (`assign` in `docrun.go`), so the value follows the same rules as one
  typed there.
- The MCP server takes text and returns data. It never opens a file or a
  connection, which is why every tool can be marked read-only.
- One tool call has a time limit and its own recover, so a bad document ends
  the call and not the session.

## Prevention

- Put a new capability in `docrun` or `reference` first, then expose it in both
  places with a test in each.
- Keep existing piped output byte for byte. New detail is opt-in (`--names`,
  `--format json`) or shown only on a terminal.
- An unknown command must fail and suggest the right one. A program can't guess
  from a hung editor that it misspelled `eval`.
