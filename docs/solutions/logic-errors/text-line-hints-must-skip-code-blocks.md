---
title: "Hints about text lines must skip code blocks in other languages"
date: 2026-12-25
problem_type: logic-errors
module: spec/document
tags:
  - diagnostics
  - code-fences
  - strict
  - markdown
---

## Symptom

A Go or YAML block in a document drew warnings such as `LIKELY_CALCULATION`
and `hyphenated_name`, and made `cm --strict` fail (#254).

## Root cause

To the detector everything outside a calculation is text, including the
inside of a ```` ```go ```` block. Each hint looked at text lines without
asking what kind of text it was. Only the `@name` hint skipped code blocks.

## Solution

`spec/document/code_lines.go` is the one place that decides whether a line is
code. An unclosed fence runs to the end of the document, as in CommonMark. An
unclosed `cm` fence is the exception: its lines keep their hints, because
someone is probably still typing it.

## Prevention

A new hint on text lines uses `fenceKinds` or `CodeLines`, and adds its case to
`TestCodeBlocksInOtherLanguagesHaveNoWarnings`. Test the whole range: another
language, no language, an unclosed fence, and an unclosed `cm` fence.
