---
title: "decimal.Pow gives wrong fractional powers for numbers stored as 1e6"
date: 2026-12-25
problem_type: logic-errors
module: impl/interpreter
tags:
  - decimal
  - powers
  - precision
  - scientific-notation
---

## Symptom

`1e6 ^ 0.5` was 992.3 and `1e10 ^ 0.5` was 0, while `1000000 ^ 0.5` was 1,000
(#260).

## Root cause

A `shopspring/decimal` value is a coefficient and an exponent, so 1e6 can be
stored as `1 x 10^6` or `1000000 x 10^0`. The two are equal, but for a
fractional power `decimal.Pow` takes a positive stored exponent off the
precision of its logarithm. The larger the exponent, the fewer correct digits.

## Solution

`writtenOut` in `impl/interpreter/bounded_pow.go` rewrites the base with a zero
exponent before a fractional power. Numbers past 1e50 use `powReal`, which
doesn't have the problem.

## Prevention

- All powers go through `boundedPow`. Don't call `decimal.Pow` elsewhere.
- Equal decimals can behave differently. When testing arithmetic, run the same
  value in both forms (`1e6` and `1000000`) and also as a computed value
  (`1e3 * 1e3`), and check a property such as "the square root, squared, gives
  the number back".

Test: `TestFractionalPowersOfScientificNumbers`, exponents 1 to 55.
