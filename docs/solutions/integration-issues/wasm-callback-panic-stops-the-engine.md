---
title: "An exception in a JavaScript callback stops the WebAssembly engine for good"
date: 2026-12-25
problem_type: integration-issues
module: cmd/calcmark-wasm
tags:
  - wasm
  - obsidian
  - codemirror
  - callbacks
  - panic
---

## Symptom

In Obsidian, results and autocomplete stopped until the app was restarted. The
console said "Go program has already exited".

## Root cause

The engine pushed diagnostics to JavaScript while CodeMirror was in the middle
of an update, and CodeMirror threw. In WebAssembly a JavaScript exception
surfaces in Go as a panic at the call. Nothing recovered it, so the Go program
ended and every later call failed.

## Solution

Both sides, because either can be at fault:

- **Go:** `guardNotify` in `cmd/calcmark-wasm/bridge.go` recovers, logs, and
  drops that one notification.
- **Plugin:** `LanguageClient` delivers diagnostics after the call has
  returned, and catches a listener that fails.

## Prevention

- Wrap every call from Go into a host's code in a `recover`.
- Never call into an editor synchronously from inside a request that the
  editor made.
- Unit tests with a fake editor can't show this. The end-to-end tests in
  `editors/obsidian-calcmark/e2e` run the real app and found it.

Test: `TestLSPJSON_SurvivesANotifyHandlerThatPanics`.
