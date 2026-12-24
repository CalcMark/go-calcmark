---
title: "Hugo Sites"
summary: "Show live CalcMark results beside the cm fences of a Hugo page, without rewriting the page."
weight: 36
---

A Hugo page can hold CalcMark in ` ```cm ` (or ` ```calcmark `) fences. The page stays ordinary Markdown: Hugo's frontmatter, shortcodes and other code fences are untouched, and no answers are written into the file. The fences are evaluated top to bottom in one shared scope, so a fence sees every name defined in the fences above it.

There are two ways to show the results.

## The Hugo module {#module}

The `hugo-calcmark` module shows each line of a cm fence with its result beside it. There are two parts to it:

- **The module** is templates and a stylesheet. Hugo downloads it for you.
- **The `cm` tool** does the calculating. You run it before `hugo`, and it writes the results to `data/calcmark.json`, which the module reads.

They're separate because a Hugo module can't run a program of its own. So `cm` has to be installed, and run, everywhere the site is built: on your computer and in CI.

### Set up your computer {#local}

You need [Hugo](https://gohugo.io/installation/) 0.156 or later, and [Git and Go](https://gohugo.io/hugo-modules/use-modules/), which Hugo uses to download modules.

**1. Install `cm`.** On a Mac or Linux with [Homebrew](https://brew.sh):

```bash
brew install calcmark/tap/calcmark
```

[Getting Started](/docs/getting-started/#installation) has downloads for Windows and other systems.

**2. Add the module.** If your site has no `go.mod` file yet, make one. Any name works:

```bash
hugo mod init my-site
```

Then add this to `hugo.toml` (or `config.toml`):

```toml
[[module.imports]]
path = "github.com/CalcMark/go-calcmark/integrations/hugo-calcmark"
```

**3. Write a page.** For example `content/posts/rent.md`:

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

**4. Calculate, then start Hugo:**

```bash
cm fences --hugo content -o data/calcmark.json
hugo server
```

The first fence shows `$1,000.00` and `$2,000.00`; the second sees `rent` from the first and shows `$12,000.00`. The `calcmark` shortcode puts a variable's value into prose. A line that fails shows its error in place of a result.

Here is the same calculation as a document you can run with `cm`:

```calcmark
rent = $1000
deposit = rent * 2
year = rent * 12
```

CalcMark settings such as `globals`, `exchange` and `scale` go under the page's `calcmark:` frontmatter key, next to Hugo's own keys. See [Frontmatter](/docs/user-guide/frontmatter/).

### Edit with `hugo server` running {#server}

`hugo server` doesn't recalculate when you save a page. Leave it running and, in a second terminal, run the first command again:

```bash
cm fences --hugo content -o data/calcmark.json
```

Hugo notices the new file and rebuilds the page, with no restart.

Until you do, a fence you edited shows as plain code with no results. Everything else on the page keeps its last results, including later fences that use a name you changed, values in prose, and every fence when you change only the `calcmark:` settings. So run the command after any change to a calculation, and always before you publish.

### Set up CI {#ci}

Add two steps to your workflow before the one that runs `hugo`. This is for GitHub Actions, and it works with [Hugo's own GitHub Pages workflow](https://gohugo.io/host-and-deploy/host-on-github-pages/):

```yaml
- name: Install CalcMark
  env:
    CALCMARK_VERSION: 2.12.0
  run: |
    curl -sSfL "https://github.com/CalcMark/go-calcmark/releases/download/v${CALCMARK_VERSION}/calcmark_${CALCMARK_VERSION}_linux_amd64.tar.gz" |
      sudo tar -xz -C /usr/local/bin cm
- name: Calculate CalcMark results
  run: cm fences --hugo content -o data/calcmark.json
```

The [releases page](https://github.com/CalcMark/go-calcmark/releases) has the latest version number. Use the same version on your computer, so both give the same results.

Commit `go.mod` and `go.sum`, which hold the module's version. Leave the results out of Git, since CI works them out fresh each time:

```text
# .gitignore
/data/calcmark.json
```

If you'd rather install with Go, `go install github.com/CalcMark/go-calcmark/v2/cmd/calcmark@v2.12.0` works too. It names the program `calcmark`, so the command is `calcmark fences` instead of `cm fences`.

### How it works {#how}

`data/calcmark.json` holds every page under `content/` that has a cm fence, keyed by the page's path and then by the fence's position on the page. The module shows a fence's results only while the fence's own text matches the data.

### Change the look {#style}

By default each line is joined to its result by dotted leaders, with the results lined up on the right. In the lines, a name has a light tint where it's defined and a color where it's used, and functions and keywords have a color of their own, as they do on [calcmark.app](https://calcmark.app). Colors are mixed from your page's own text color, so they fit light and dark themes, and the lines use your site's own code font. On a narrow column, such as a phone, a result that doesn't fit beside its line goes under it.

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
| `--calcmark-definition-color` | Background of a name where it's defined | a light green tint |
| `--calcmark-variable-color` | Color of a name where it's used | the page's text color mixed with green |
| `--calcmark-function-color` | Color of function names, such as `avg` | the page's text color mixed with purple |
| `--calcmark-keyword-color` | Color of keywords, such as `as` and `over` | the page's text color mixed with purple |
| `--calcmark-result-color` | Color of results | the page's text color mixed with green |
| `--calcmark-error-color` | Color of errors | the page's text color mixed with red |
| `--calcmark-leader-color` | Color of the dotted leaders | the page's text color, faint |

For lines in one plain color, set the four that color their parts:

```css
:root {
  --calcmark-definition-color: transparent;
  --calcmark-variable-color: inherit;
  --calcmark-function-color: inherit;
  --calcmark-keyword-color: inherit;
}
```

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
| `calcmark-definition` | `span` around the name a line defines |
| `calcmark-variable` | `span` around a name that already has a value, or a global such as `@globals.months` |
| `calcmark-function` | `span` around a function's name |
| `calcmark-keyword` | `span` around a keyword or a phrase such as `this month` |
| `calcmark-result` | `span` around the arrow and the value or error; absent when a line has neither |
| `calcmark-arrow` | `span` with an arrow, hidden by default; it separates line and result where styles don't load, such as a feed reader |
| `calcmark-value` | `span` with the result |
| `calcmark-error` | `span` with a line's error, or `p` with an error for the whole fence |
| `calcmark-no-results` | Added to `calcmark-fence` on the `pre` shown when there are no up-to-date results |
| `calcmark-inline` | `span` around a value the `calcmark` shortcode puts into prose |

The four classes inside a line need results written by a `cm` newer than 2.12.0. With older results the lines show in one color.

One line looks like this, without the extra line breaks:

```html
<div class="calcmark-line" data-variable="deposit">
  <span class="calcmark-source"><code>
    <span class="calcmark-definition">deposit</span> =
    <span class="calcmark-variable">rent</span> * 2
  </code></span>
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

`cm fences page.md` prints the fences of one file as JSON, for any other tool that shows results beside a file's fences. Each fence has `index` (its position among cm fences), `ordinal` (its position among all code fences, as Hugo counts them), `line` (its opening line) and `lines`, one entry per line with `source`, `result`, `variable`, `error` and `blank`. For coloring, `tokens` has one list per line that splits its `source` into pieces, each with its `text` and, if it is one of these, a `kind`: `definition`, `variable`, `function` or `keyword`. In Go, the same data comes from [`calcmark.FenceResults`](/docs/go-package/#fence-results).
