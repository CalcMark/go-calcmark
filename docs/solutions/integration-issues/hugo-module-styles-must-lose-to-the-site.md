---
title: "Styles shipped in a Hugo module must lose to the site they land in"
date: 2026-12-25
problem_type: integration-issues
module: integrations/hugo-calcmark
tags:
  - hugo
  - css
  - specificity
  - theming
---

## Problem

The first version of `hugo-calcmark` rendered fences as a `<table>` with
ordinary class selectors. Every theme's table borders and code tint showed
through, and a site had to fight the module's rules to change anything.

## What works

- **No elements that themes style.** Use `div` and `span` with classes, not
  `table`.
- **No specificity.** Every rule for the look is inside `:where()`, so any
  class rule in the site wins. The one exception resets the theme's inline-code
  style, which has to win.
- **Colors mixed from the page's text color** with `color-mix`, so light and
  dark pages both work.
- **Hugo's own way to replace CSS.** The stylesheet is an asset, so a site
  overrides it with a file at the same path.
- **The HTML is an interface.** `testdata/hugo/module.expected.html` pins it,
  and `TestHugoModule_EveryStyleHookIsDocumented` requires every class and
  variable to be on the Hugo page.

## Prevention

- Build a real site with a real theme before changing the look. That showed two
  faults that the test page missed: values wrapping mid-number on phones, and
  the module overriding the site's code font.
- Test on Hugo's minimum supported version as well as the version CI pins.
- New data in `cm fences` output (such as `tokens`) must be optional, because
  the module and the `cm` binary are upgraded separately.
