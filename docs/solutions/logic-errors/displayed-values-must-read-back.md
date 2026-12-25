---
title: "CalcMark must be able to read every value that it prints"
date: 2026-12-25
problem_type: logic-errors
module: spec/lexer
tags:
  - dates
  - frontmatter
  - round-trip
  - diagnostics
---

## Symptom

A result showed `Sun, Jan 3, 2027`. Typing that same text back was an error,
and `2027-01-03` was worse: it calculated 2027 minus 1 minus 3 and printed
2,023 (#224).

## Root cause

Display and input were written separately, and no test connected them. ISO
dates failed silently because they are also valid arithmetic.

## Solution

`spec/lexer/date_forms.go` reads the comma form, the weekday form and ISO
dates as date literals. A weekday that doesn't match its date is an error.
`2027 - 1 - 3`, with spaces, is still a subtraction.

## Prevention

- When a display form is added or changed, add a test that evaluates the
  printed text and gets the same value (`TestDateForms_PrintedDateRoundTrips`).
- Look for input with two meanings. A wrong number with no message does more
  harm than an error.
- Report a bad value where it was typed. Globals are read only when used, so
  the message used to appear on some other line, in terms of parser columns.
  `semantic.CheckFrontmatter` now checks every global on its own line, and the
  message shows a form that works.
