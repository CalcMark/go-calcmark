---
title: "Raising the go directive reaches importers, tool caches and linters"
date: 2026-12-25
problem_type: infrastructure
module: go.mod
tags:
  - go-version
  - dependencies
  - ci-cache
  - charm
---

## What happened

Moving to the current Charm libraries (Bubble Tea 2.4, Lip Gloss 2.1) forced
`go 1.26.0` in `go.mod`. The build was fine. These were not:

- **Importers.** Any module that uses go-calcmark as a library now needs that
  Go version, even if it never touches the TUI. The directive covers the whole
  module.
- **Cached CI tools.** `staticcheck` and `modernize` were cached under a key
  naming Go 1.25.1. A tool built with an older Go refuses a newer module, so
  the quality check broke with an unrelated message.
- **New lint findings.** `modernize` suggests forms that the new version
  allows, which touches files the upgrade had nothing to do with.

## Prevention

- Put the Go version in use in the tool cache key
  (`steps.go.outputs.go-version` in `presubmit.yml`), never a literal.
- Say in the changelog that importers need the new version.
- Before a dependency upgrade, check what it requires with
  `go list -m -json <module>@<version>`, which prints its `GoVersion`.
- Do the `modernize` changes in a separate commit.
