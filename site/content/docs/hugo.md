---
title: "Hugo Sites"
summary: "Show live CalcMark results beside the cm fences of a Hugo page, without rewriting the page."
weight: 36
---

A Hugo page can hold CalcMark in ` ```cm ` (or ` ```calcmark `) fences. The page stays ordinary Markdown: Hugo's frontmatter, shortcodes and other code fences are untouched, and no answers are written into the file. The fences are evaluated top to bottom in one shared scope, so a fence sees every name defined in the fences above it.

There are two ways to show the results.

## The Hugo module {#module}

The `hugo-calcmark` module renders each cm fence as its lines with their results beside them. The results come from a data file that `cm fences` writes before Hugo builds.

**1. Add the module.** In your site's `hugo.toml`:

```toml
[module]
[[module.imports]]
path = "github.com/CalcMark/go-calcmark/integrations/hugo-calcmark"
```

Your site must be a Hugo module itself (`hugo mod init <your-site>`). Hugo 0.156 or later is needed.

**2. Write the results before each build:**

```bash
cm fences --hugo content -o data/calcmark.json
hugo build
```

`cm fences` makes the `data` directory if the site doesn't have one yet. `data/calcmark.json` holds every page under `content/` that has a cm fence, keyed by the page's path and then by the fence's position on the page. Run the command again whenever a page changes. A fence whose text no longer matches the data shows as plain code, never with an old result.

**3. Write the page.** For example `content/posts/rent.md`:

````markdown
---
title: "Rent"
calcmark:
  globals:
    months: 12
---

The flat costs {{</* calcmark "rent" */>}} a month.

```cm
rent = $1000
deposit = rent * 2
```

```cm
year = rent * @globals.months
```
````

The first fence shows `$1,000.00` and `$2,000.00`; the second sees `rent` from the first and shows `$12,000.00`. The `calcmark` shortcode puts a variable's value into prose. A line that fails shows its error in place of a result.

Here is the same calculation as a document you can run with `cm`:

```calcmark
rent = $1000
deposit = rent * 2
year = rent * 12
```

CalcMark settings such as `globals`, `exchange` and `scale` go under the page's `calcmark:` frontmatter key, next to Hugo's own keys. See [Frontmatter](/docs/user-guide/frontmatter/).

On a narrow column, such as a phone, each result moves under its line instead of running off the right edge. The module's styles use classes you can override: `calcmark-fence`, `calcmark-source`, `calcmark-value`, `calcmark-error` and `calcmark-inline`.

## Converting the page instead {#convert}

`cm convert page.md --embedded` writes a copy of the page with each fence replaced by its rendered results, and `{{ name }}` tags in prose filled in. Use it when you'd rather build from processed copies than add a module. See [Embedded Mode](/docs/cli-reference/#embedded-mode).

## Results as JSON {#json}

`cm fences page.md` prints the fences of one file as JSON, for any other tool that shows results beside a file's fences. Each fence has `index` (its position among cm fences), `ordinal` (its position among all code fences, as Hugo counts them), `line` (its opening line) and `lines`, one entry per line with `source`, `result`, `variable`, `error` and `blank`. In Go, the same data comes from [`calcmark.FenceResults`](/docs/go-package/#fence-results).
