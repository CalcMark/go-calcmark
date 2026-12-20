---
title: "Embedded Datacenter Cost"
summary: "CalcMark's embedded mode: live calculations inside a standard Markdown file, designed for Hugo and static-site pipelines."
weight: 95
calcmark_source: testdata/examples/embedded-datacenter-cost.md
---

This example demonstrates **embedded mode** — CalcMark blocks inside a standard Markdown file. Instead of writing a `.cm` document, you write normal Markdown and tag calculation blocks with ` ```cm ` or ` ```calcmark `. Blocks are evaluated top to bottom, and the results replace the original blocks. Everything else passes through unchanged.

The complete Markdown file is available at {{< repo-file path="testdata/examples/embedded-datacenter-cost.md" >}}.

---

## How It Works

Run `cm convert --embedded` on any `.md` file:

```bash
cm convert report.md --embedded            # stdout
cm convert report.md --embedded -o out.md  # file
```

CalcMark scans for ` ```cm ` and ` ```calcmark ` fenced code blocks, evaluates them in document order, and replaces each one with the evaluated Markdown output. Hugo frontmatter, footnotes, tables, HTML — everything else is byte-for-byte unchanged.

---

## Sharing Between Blocks

Blocks are evaluated top to bottom, and a block can use any variable defined in a block above it.

````text
```cm
servers = 12
cost_per_server = 450 USD
monthly_server_cost = servers * cost_per_server
```

Some prose in between...

```cm
yearly_server_cost = monthly_server_cost * 12
```
````

The second block reads `monthly_server_cost` from the first.

---

## CalcMark Settings in the Document Frontmatter

The file has one YAML frontmatter block. Hugo reads its title, date and tags, and CalcMark reads only what sits under the `calcmark:` key. CalcMark settings such as `exchange` apply to every block in the file:

````text
---
title: "My Blog Post"      ← Hugo's — passed through unchanged
date: 2026-03-18
calcmark:                  ← CalcMark's — applies to every block
  exchange:
    EUR_USD: 1.09
---

# My Post

```cm
eu_cooling = €45000
cooling_usd = eu_cooling in USD
```
````

Older documents put settings inside a block, after a `---` line. Those blocks still evaluate on their own, but the form is going away: `cm convert` prints a warning with the block's line, and the CalcMark editor offers a quick fix that moves the settings to the top.

---

## Error Handling

If a block has an error (undefined variable, syntax error), CalcMark replaces it with an inline error blockquote and continues processing the rest of the document:

```text
> **CalcMark Error:** line 1: undefined_variable: undefined variable "x" (line 42)
```

The exit code is 1 if any block had errors, but output is always produced. This means your build pipeline can detect problems without blocking the entire site build.

---

## Fence Variants

CalcMark recognizes all CommonMark fence styles:

| Fence | Accepted? |
|-------|-----------|
| ` ```cm ` | Yes |
| ` ```calcmark ` | Yes |
| `~~~cm` | Yes |
| `~~~calcmark` | Yes |
| ` ```cm {.highlight} ` | Yes (extra attributes OK) |
| ` ```python ` | No — passed through unchanged |
| ` ```cmake ` | No — `cmake` is not `cm` |

---

## Pipeline Integration

Embedded mode is designed for static-site build pipelines — like [D2](https://d2lang.com) for diagrams, but for calculations. Wire it into your Hugo build:

```bash
# Process all .md files with embedded CalcMark blocks
for f in content/posts/*.md; do
  cm convert "$f" --embedded -o "processed/$(basename "$f")"
done

# Or use it as a single-file preprocessor
cm convert content/cost-analysis.md --embedded -o content/cost-analysis.md
```

---

## Features Demonstrated

- **Embedded mode** — ` ```cm ` and ` ```calcmark ` blocks inside standard Markdown
- **Shared scope** — each block sees the variables defined in the blocks above it
- **Document frontmatter** — exchange rates under `calcmark:`, next to Hugo's own keys
- **Currency conversion** — EUR→USD, GBP→USD via `in` keyword
- **Growth functions** — `compound`, `depreciate`, `grow`
- **Fleet modeling** — multiplying earlier results by a facility count
- **Error tolerance** — inline error blockquotes, non-zero exit code

---

## Try It

{{< repo-file path="testdata/examples/embedded-datacenter-cost.md" >}}

```bash
cm convert testdata/examples/embedded-datacenter-cost.md --embedded
```
