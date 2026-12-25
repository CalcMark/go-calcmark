---
title: "A host that redraws only the edited fence shows stale results below it"
date: 2026-12-25
problem_type: integration-issues
module: editors/obsidian-calcmark, integrations/hugo-calcmark
tags:
  - obsidian
  - hugo
  - fences
  - scope
  - stale-results
---

## Symptom

In Obsidian, changing `mpg = 32` to `40` in the first fence updated that fence
and left `total` in the second fence at its old value.

## Root cause

All cm fences in a document share one scope, read from top to bottom. Markdown
hosts assume that a code block depends only on its own text, so they redraw
only the block that changed.

## Solution

The Obsidian plugin remembers the fences it has drawn. When the note changes,
it evaluates the whole note once and redraws each of them. It finds a fence by
its text, with its line as a hint, because lines added above it move it.

## Still open in Hugo

`cm fences` writes results to a data file before the build, and the module
checks only that a fence's own text matches. A changed fence loses its results,
but later fences, the shortcode and every fence after a `calcmark:` change keep
the old numbers until `cm fences` runs again. Run it before every build,
including in CI.

## Prevention

For any new host, the first test is two fences where the second uses a name
from the first: edit the first and check the second. Then change a frontmatter
global.
