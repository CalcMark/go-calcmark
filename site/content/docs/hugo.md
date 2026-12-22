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

### Change the look {#style}

By default each line is joined to its result by dotted leaders, with the results lined up on the right. Colors are mixed from your page's own text color, so they fit light and dark themes. On a narrow column, such as a phone, a result that doesn't fit beside its line goes under it.

**CSS variables** are the quickest way to change it. Set them in your site's stylesheet, on `:root` or any element around the fence:

```css
:root {
  --calcmark-result-color: rebeccapurple;
  --calcmark-width: 100%;
}
```

| Variable | What it sets | Default |
| --- | --- | --- |
| `--calcmark-width` | Narrowest a block of lines gets; a longer line widens it, up to the column | `32rem` |
| `--calcmark-source-color` | Color of the lines you wrote | the page's text color |
| `--calcmark-source-font` | Font of the lines you wrote | the system's monospace font |
| `--calcmark-result-color` | Color of results | the page's text color mixed with green |
| `--calcmark-error-color` | Color of errors | the page's text color mixed with red |
| `--calcmark-leader-color` | Color of the dotted leaders | the page's text color, faint |

**Classes** let you change anything else. The module's look has no CSS specificity, so a plain class rule in your stylesheet wins without `!important`:

```css
.calcmark-result::before { border: 0; }          /* no leaders */
.calcmark-line[data-variable="total"] {          /* rule off the total */
  border-top: 1px solid;
}
```

| Class | Element |
| --- | --- |
| `calcmark-fence` | `div` around one fence |
| `calcmark-lines` | `div` around the fence's lines |
| `calcmark-line` | `div` for one line; `data-variable` holds the name it defines, if any |
| `calcmark-blank` | Added to a `calcmark-line` that is empty |
| `calcmark-has-error` | Added to a `calcmark-line` that failed |
| `calcmark-source` | `span` around the line you wrote, which is in a `code` element |
| `calcmark-result` | `span` around the arrow and the value or error; absent when a line has neither |
| `calcmark-arrow` | `span` with an arrow, hidden by default; it separates line and result where styles don't load, such as a feed reader |
| `calcmark-value` | `span` with the result |
| `calcmark-error` | `span` with a line's error, or `p` with an error for the whole fence |
| `calcmark-no-results` | Added to `calcmark-fence` on the `pre` shown when there are no up-to-date results |
| `calcmark-inline` | `span` around a value the `calcmark` shortcode puts into prose |

One line looks like this:

```html
<div class="calcmark-line" data-variable="deposit">
  <span class="calcmark-source"><code>deposit = rent * 2</code></span>
  <span class="calcmark-result">
    <span class="calcmark-arrow"> → </span>
    <span class="calcmark-value">$2,000.00</span>
  </span>
</div>
```

These names, the variables and the nesting are fixed: the module's tests compare its output with a saved copy, and a change to it is listed in the [changelog](https://github.com/CalcMark/go-calcmark/blob/main/CHANGELOG.md). There is no `<table>`, so your theme's table borders and stripes don't apply.

**The stylesheet** is an ordinary Hugo asset, `assets/css/calcmark.css`, so Hugo's own ways of handling a module's CSS work:

- **Replace it.** Hugo [looks in your site before its modules](https://gohugo.io/hugo-modules/theme-components/), so your own `assets/css/calcmark.css` is used instead. [Start from the module's](https://github.com/CalcMark/go-calcmark/blob/main/integrations/hugo-calcmark/assets/css/calcmark.css), or leave the file empty for no styles.
- **Link it from `<head>`.** The first fence on a page links the stylesheet, minified and fingerprinted, so pages without a fence don't load it. To link it from your base template instead, add `{{ partial "calcmark/style.html" . }}` to its `<head>`. The fences then don't link it again.
- **Bundle it.** Load it with [`resources.Get "css/calcmark.css"`](https://gohugo.io/functions/resources/get/) in your own asset pipeline, and add an empty `layouts/_partials/calcmark/style.html` to your site so it isn't linked twice.

## Converting the page instead {#convert}

`cm convert page.md --embedded` writes a copy of the page with each fence replaced by its rendered results, and `{{ name }}` tags in prose filled in. Use it when you'd rather build from processed copies than add a module. See [Embedded Mode](/docs/cli-reference/#embedded-mode).

## Results as JSON {#json}

`cm fences page.md` prints the fences of one file as JSON, for any other tool that shows results beside a file's fences. Each fence has `index` (its position among cm fences), `ordinal` (its position among all code fences, as Hugo counts them), `line` (its opening line) and `lines`, one entry per line with `source`, `result`, `variable`, `error` and `blank`. In Go, the same data comes from [`calcmark.FenceResults`](/docs/go-package/#fence-results).
