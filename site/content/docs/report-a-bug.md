---
title: "Report a Bug"
summary: "How to tell us when CalcMark gives a wrong answer or doesn't work, and how to suggest a feature."
weight: 85
---

If CalcMark gives a wrong answer, shows an error you didn't expect, or doesn't work at all, please tell us. Bugs and ideas are tracked as GitHub issues on the [go-calcmark repository](https://github.com/CalcMark/go-calcmark/issues). You need a free GitHub account to file one.

<p>
<a class="btn btn-primary" href="https://github.com/CalcMark/go-calcmark/issues/new?template=bug_report.yml">Report a bug</a>
&nbsp;
<a class="btn" href="https://github.com/CalcMark/go-calcmark/issues/new?template=feature_request.yml">Suggest a feature</a>
</p>

Both links open a short form. It asks for the same things wherever the problem happened, whether that's calcmark.app, the `cm` command line tool, the Obsidian plugin, a Hugo site or a code editor.

## What makes a bug quick to fix

1. **The exact text that goes wrong.** Copy the lines from your document and paste them into the form. If the document is long, cut it down to the fewest lines that still show the problem. Leave out anything private.
2. **What you expected,** such as "`lunch` should be $13.00".
3. **What happened instead:** the result or the error message, word for word. A screenshot helps too: drag it into the form's text box.
4. **The version.** Run `cm version` in a terminal, or look beside **CalcMark** in Obsidian's **Settings → Community plugins**. calcmark.app always runs the latest version, so there's nothing to look up there.

A report can be as short as this:

````markdown
Where: Obsidian plugin

What I typed:
```cm
price = $40
discount = 15%
sale = price - discount
```

Expected: sale = $34.00
Got: (the result or error you saw, word for word)
Version: 2.9.0
````

To check a calculation from the command line before you report it, pipe it to `cm`:

```bash
echo 'sale = $40 - 15%' | cm
```

It prints each line's result, so you can see whether the problem is in CalcMark itself or in the app you were using.

## Before you file

- Search the [open issues](https://github.com/CalcMark/go-calcmark/issues) to see whether someone has already reported it. If they have, add a 👍 or a comment with your example.
- If you're not sure whether something is a bug, the [Language Reference](/docs/language-reference/) and [Worked Examples & Tips](/docs/user-guide/examples/) cover most of what CalcMark can do. File it anyway if they don't answer it.

## Security problems

Please don't file security problems as public issues. Follow the [security policy](https://github.com/CalcMark/go-calcmark/blob/main/SECURITY.md) instead.
