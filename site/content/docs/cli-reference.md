---
title: "CLI Reference"
summary: "Complete reference for CalcMark CLI commands, flags, and shell completion."
weight: 35
---

## Overview

The CalcMark CLI (`cm`) provides commands for editing, evaluating, converting, and exploring CalcMark documents.

```bash
cm [file]            # Open editor (default command)
cm eval [file]       # Evaluate and print results
cm check <file>...   # List the problems in documents
cm fmt [file]...     # Tidy the spacing of calculations
cm convert <file.cm> # Convert to another format
cm remote            # Open a remote document
cm open [file]       # Hand a document to the calcmark.app web editor
cm config            # Print or create configuration
cm help              # Show available topics and flags
cm help functions    # List all CalcMark functions
cm help constants    # List all unit constants
cm help frontmatter  # List all frontmatter directives
cm help --all        # Show everything at once
cm watch <file.cm>   # Live HTML preview in browser
cm lsp               # Start language server (stdio)
cm mcp               # Start the MCP server for AI agents (stdio)
cm version           # Print version info
cm completion [shell] # Generate shell completions
```

### Global Flags

| Flag | Values | Description |
|------|--------|-------------|
| `--color-mode` | `auto`, `light`, `dark` | Override terminal color detection |
| `--locale` | `en-US`, `de-DE`, `fr-FR` | Display locale for number formatting |
| `--format` | `text`, `json`, `html`, `md`, `cm` | Output format when stdin is piped (default: `text`) |
| `--verbose` / `-v` | | Show all intermediate values when stdin is piped |
| `--strict` | | Exit non-zero when a line looks like a calculation but was treated as prose (stdin piped) |

The `--color-mode` flag is available on all commands. Use `light` or `dark` to match your terminal background. The value `auto` is accepted but deprecated and treated as `dark`.

The `--locale` flag controls decimal and thousands separators in output. See [Configuration: Display Locale](/docs/configuration/#locale) for details.

---

## `cm [file]` {#cm}

Open the CalcMark editor. With no arguments, starts with an empty document. With a file argument, opens that file for editing.

When stdin is piped, `cm` automatically evaluates the input and prints results to stdout instead of launching the editor. This makes CalcMark usable in shell pipelines and by AI agents.

### Flags (piped mode)

| Flag | Short | Description |
|------|-------|-------------|
| `--format` | | Output format: `text` (default), `json`, `html`, `md`, `cm` |
| `--verbose` | `-v` | Show all intermediate values, not just the final result |
| `--strict` | | Exit non-zero when a line looks like a calculation but was treated as prose |

### Examples

```bash
cm                              # New document (interactive editor)
cm budget.cm                    # Edit existing file
cm --color-mode=dark            # Force dark mode

echo "x = 42" | cm             # Evaluate piped input (text output)
echo "x = 42" | cm --format json  # JSON output for scripting/agents
echo "x = 10" | cm -v          # Verbose output with all values
cat budget.cm | cm --format json   # Pipe a file through cm
```

See [Editor Shortcuts](/docs/user-guide/#editor-shortcuts) in the User Guide for keyboard shortcuts.

---

## `cm eval [file]` {#eval}

Evaluate a CalcMark file (`.cm`), the `cm` fences of a Markdown file (`.md`), or stdin, and print the results.

### Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--verbose` | `-v` | Show all intermediate values, not just the final result |
| `--set name=value` | | Use this value instead of the document's. Repeatable. The file doesn't change |
| `--get name` | | Print only this variable or global. Repeatable |
| `--names` | | Print each value's name beside it. The default in a terminal |
| `--strict` | | Exit non-zero when a line looks like a calculation but was treated as prose |
| `--format` | | Output format: `text` (default), `json`, `html`, `md`, `cm` |

### Examples

```bash
cm eval budget.cm                    # Print final results
cm eval budget.cm --set rent=2000    # What if rent were 2000?
cm eval budget.cm --set rent=2000 --get remaining   # Just that answer
cm eval notes.md                     # The cm fences of a Markdown file
cm eval -v budget.cm                 # Show all intermediate values
echo "x = 10" | cm eval             # Evaluate from stdin
echo "5 miles in km" | cm eval
cm eval --locale=de-DE budget.cm     # German number formatting
cm eval --format json budget.cm      # JSON output with type decomposition
cm eval --format html doc.cm         # HTML document
cm eval --format md budget.cm        # Markdown with embedded results
```

In a terminal, each value has its name beside it:

```text
nights  3
rate    $120.00
total   $360.00
```

When the output goes to a pipe or a file, it is the bare values, one per line, so scripts can read them. `--names` adds the names there too. With `-v`, the whole document is shown with each result after its line.

### Trying Another Value {#what-if}

`--set` answers "what if?" without editing the document. It replaces a variable or a frontmatter global, even one the document calculates, and everything that depends on it follows. The value can be any CalcMark expression. In a shell, put single quotes around a value with a `$` in it: `--set 'rate=$140'`. When both a variable and a global have the name, `@name` means the global.

`--get` prints one value per line, in the order you ask. With `--format json` it prints one object, keyed by name:

```json
{
  "total": {
    "source": "total = nights * rate",
    "value": "$720.00",
    "type": "currency",
    "numeric_value": 720,
    "unit": "USD",
    "variable": "total"
  }
}
```

A name that isn't in the document, in either flag, is an error that suggests the closest one.

Use `--format` to select the output format. The available formats are the same as `cm convert --to` (see [Output Formats](#convert)). The default format can be changed in [Configuration](/docs/configuration/) via `default_format`.

Use `--locale` to format output with locale-specific separators (e.g., `1.500,00` instead of `1,500.00` for de-DE).

---

## `cm check <file>...` {#check}

List the problems in CalcMark and Markdown files: the same errors, warnings and hints the editor underlines. `-` reads stdin.

```text
$ cm check budget.cm
budget.cm:12:9: error: undefined variable "rnt" — did you mean "rent"? [undefined_variable]
Error: 1 file checked: 1 error
```

The exit code is 1 when there is an error, so it works in a script or a pre-commit hook.

| Flag | Description |
|------|-------------|
| `--strict` | Fail on warnings too, such as a line that looks like a calculation but reads as text |
| `--format` | `text` (default) or `json` |

With `--format json`, each diagnostic has `line`, `column`, `severity`, `code` and `message`, and `fix` when the text to put there is known:

```json
{
  "files": [
    {
      "file": "budget.cm",
      "ok": false,
      "diagnostics": [
        {
          "line": 12,
          "column": 9,
          "severity": "error",
          "code": "undefined_variable",
          "message": "undefined variable \"rnt\" — did you mean \"rent\"?",
          "fix": "rent"
        }
      ]
    }
  ],
  "errors": 1,
  "warnings": 0
}
```

---

## `cm fmt [file]...` {#fmt}

Tidy the spacing of the calculations in a document: one space around operators, none inside parentheses, one after a comma. Prose, frontmatter and other code stay exactly as they are. A line whose result would change is left alone, and so is the spacing of `/`, because `100 MB/s` and `1/3` mean something different from `1 / 3`.

| Flag | Short | Description |
|------|-------|-------------|
| `--write` | `-w` | Write the result back to each file |
| `--check` | | List the files that aren't tidy and exit 1, without changing them |

```bash
cm fmt budget.cm         # Print the tidied document
cm fmt -w *.cm           # Rewrite the files that need it
cm fmt --check *.cm      # For a pre-commit hook or CI
```

---

## `cm mcp` {#mcp}

Run a [Model Context Protocol](https://modelcontextprotocol.io) server on stdin and stdout, so an AI agent can calculate with CalcMark. The agent starts the command itself; see [Agents](/docs/agent-integration/#mcp) for the settings and the tools. The server works on the text the agent sends it and never opens a file or the network.

---

## `cm convert <file.cm>` {#convert}

Convert a CalcMark file to another format. Requires the `--to` flag.

### Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--to` | `-t` | **(required)** Output format: `html`, `md`, `json`, `text`, `cm` |
| `--output` | `-o` | Write to file instead of stdout |
| `--template` | `-T` | Custom Go template (html format only) |
| `--show-template` | | Print the default HTML template and exit |
| `--embedded` | | Process a Markdown file with embedded `cm`/`calcmark` blocks |
| `--raw` | | Write live source in the target's mode instead of rendered output (`--to=md` or `--to=cm`) |
| `--keep-fences` | | With `--raw --to=cm`, keep `cm` fences instead of unwrapping them |

### Examples

```bash
cm convert doc.cm --to=html              # HTML to stdout
cm convert doc.cm --to=md -o doc.md      # Markdown to file
cm convert doc.cm --to=json              # JSON to stdout
cm convert doc.cm --to=text              # Plain text
cm convert doc.cm --to=html -T tpl.html  # Custom HTML template
cm convert --show-template               # Print default HTML template
cm convert doc.cm --to=json --locale=de-DE  # JSON with German formatting
cm convert report.md --embedded          # Evaluate embedded CalcMark blocks
cm convert report.md --embedded -o out.md  # Write processed output to file
cm convert doc.cm --to=md --raw -o doc.md  # Freeform source as embedded Markdown source
cm convert doc.md --embedded --to=cm --raw  # Embedded Markdown source as freeform source
```

### Switching Between Freeform and Embedded Source {#raw}

A CalcMark document comes in two source forms. **Freeform** (`.cm`) treats bare calculation lines and `cm` fences as calculations. **Embedded** (`.md`) treats only closed `cm`/`calcmark` fences as calculations, so any Markdown editor or site generator can open the file. `--raw` switches between them without evaluating anything, and every result stays the same:

- **`.cm` → `.md`** (`--to=md --raw`): each run of calculation lines is wrapped in a ` ```cm ` fence. Blank lines between two calculations stay in the fence; prose ends it.
- **`.md` → `.cm`** (`--embedded --to=cm --raw`): each `cm` fence is unwrapped, leaving bare calculations. `--keep-fences` leaves them in place. A prose line that a freeform document would read as a calculation goes into a ` ```text ` block, and its line is reported on stderr.

A `.cm` file whose frontmatter sets `calcmark:` `mode: embedded`, such as one exported from the CalcMark web editor, is already embedded source: `cm convert doc.cm --to=cm --raw` unwraps its fences the same way and removes the `mode` key.

Other code blocks, such as ` ```python ` or a fence with no language, pass through both directions untouched. Source files never hold answers: results are live in a CalcMark editor, or rendered by `cm convert` without `--raw`.

### Embedded Mode {#embedded-mode}

Use `--embedded` to process a standard Markdown file that contains ` ```cm ` or ` ```calcmark ` fenced code blocks. Blocks are evaluated in document order, each seeing the variables defined in the blocks above it, and each result replaces the original block. Everything else — prose, Hugo frontmatter, footnotes, tables, HTML — passes through unchanged.

This is designed for static-site preprocessor pipelines (like [D2](https://d2lang.com) for diagrams). Wire it into your Hugo or Jekyll build to add live calculations to blog posts and reports. The output is a build artifact: keep editing the source `.md`, not the processed copy.

```bash
# Process a Markdown file with embedded CalcMark blocks
cm convert report.md --embedded

# In a Hugo build script
cm convert content/post.md --embedded -o content/post.processed.md
```

**Key behaviors:**

- `--to md` is implied — other output formats are not supported with `--embedded`
- Blocks share variables top-down: a block sees what earlier blocks defined, never what later blocks define
- CalcMark settings (`exchange`, `globals`, `scale`, ...) go under the `calcmark:` key of the document's frontmatter and apply to every block
- The rest of the document frontmatter (Hugo's title, date, tags) passes through untouched
- A block that opens with its own `---` frontmatter is still evaluated on its own, as an island, but islands are going away: `cm` prints a warning with the line, and the editor offers to move the settings to the top frontmatter
- On block error: an inline error blockquote replaces the block and processing continues
- Exit code is 1 if any block had errors; output is always produced
- Backtick (`` ` ``) and tilde (`~`) fences are both supported per CommonMark spec
- File must have a `.md` or `.markdown` extension

### Output Formats

| Format | Description |
|--------|-------------|
| `html` | Full HTML document with evaluated results |
| `md` | Markdown with calculation results inline |
| `json` | Structured JSON with type-aware decomposition fields |
| `text` | Plain text output (same as `cm eval -v`) |
| `cm` | Normalized CalcMark source (always locale-independent) |

> **Note:** The `cm` format is always locale-independent to ensure portability. All other formats respect the `--locale` flag.

### Custom HTML Templates {#custom-templates}

CalcMark uses Go's `html/template` package for HTML output. You can provide your own template to control the HTML structure and styling.

**Get the default template as a starting point:**

```bash
cm convert --show-template > my-template.html
```

**Use your custom template:**

```bash
cm convert doc.cm --to=html -T my-template.html
```

#### Template Data Model

The template receives a root object with two fields:

| Field | Type | Description |
|-------|------|-------------|
| `.Frontmatter` | object (nil if absent) | Document frontmatter (globals, exchange rates) |
| `.Blocks` | list | Ordered list of content blocks |

**Block fields** (each item in `.Blocks`):

| Field | Type | Description |
|-------|------|-------------|
| `.Type` | string | `"calculation"` or `"text"` |
| `.SourceLines` | list | Calculation lines (only for `calculation` blocks) |
| `.Error` | string | Error message (only for `calculation` blocks) |
| `.HTML` | HTML | Rendered Markdown (only for `text` blocks) |

**SourceLine fields** (each item in `.SourceLines`):

| Field | Type | Description |
|-------|------|-------------|
| `.Source` | string | The CalcMark source expression |
| `.Result` | string | Locale-formatted evaluation result (empty if line has no result) |
| `.RawResult` | string | Machine-readable ASCII result, always en-US format (HTML templates only) |

> **JSON output:** In JSON format, each result includes `value` (locale-formatted for display), `type` (CalcMark type name), `numeric_value` (machine-readable number), and `unit` (unit identifier). Use `type` for dispatch, `numeric_value` + `unit` for computation. A value past the range of a JSON number, about 1.8e308, has no `numeric_value`; `value` still holds it as text. See [Configuration: JSON Output and Locale](/docs/configuration/#json-raw-value).

**Frontmatter fields** (when `.Frontmatter` is non-nil):

| Field | Type | Description |
|-------|------|-------------|
| `.Frontmatter.Globals` | list | Global variables (`@var = value`) |
| `.Frontmatter.Exchange` | list | Exchange rates |

Each global has `.Name` and `.Value`. Each exchange rate has `.From`, `.To`, and `.Rate`.

#### Minimal Custom Template

```html
<!DOCTYPE html>
<html>
<body>
  {{range .Blocks}}
    {{if eq .Type "calculation"}}
      <pre>
      {{range .SourceLines}}
        {{.Source}}{{if .Result}} = {{.Result}}{{end}}
      {{end}}
      </pre>
    {{else}}
      <div>{{.HTML}}</div>
    {{end}}
  {{end}}
</body>
</html>
```

---

## `cm fences <file.md>` {#fences}

Prints the results of a Markdown file's ` ```cm ` fences as JSON, without changing the file. The fences are evaluated top to bottom in one shared scope, like `--embedded`. This is for tools that show results beside the fences, such as the [Hugo module](/docs/hugo/).

### Flags

| Flag | Description |
|------|-------------|
| `--hugo` | Treat the argument as a Hugo content directory and write one object for all its pages, keyed by page path and fence ordinal |
| `-o, --output` | Write to a `.json` file instead of stdout |

### Examples

```bash
cm fences post.md                              # One file's fences as JSON
cm fences --hugo content -o data/calcmark.json # Data file for the Hugo module
```

Each fence has `index`, `ordinal` (its position among all code fences, as Hugo's `.Ordinal` counts), `line` and `lines`; each line has `source`, and `result` or `error`, plus `variable` and `blank` where they apply. `tokens` splits each line's `source` into names, functions, keywords and the text between them, for coloring; see [Results as JSON](/docs/hugo/#json).

## `cm open` {#open}

Open a CalcMark or Markdown file in the [calcmark.app](https://calcmark.app) web editor. The command builds an open link and opens it in your default browser. The web app shows the text and creates a document only when you click **Create document**. If you are not signed in, it opens the try-it editor instead, and the text survives signing in.

### Flags

| Flag | Description |
|------|-------------|
| `--print` | Print the link instead of opening a browser |
| `--title` | Document title. Without it, the first heading is the title |
| `--app` | Web app URL. Defaults to `$CALCMARK_APP_URL`, then `https://calcmark.app` |

### Examples

```bash
cm open budget.cm                          # Open in the browser
cat notes.md | cm open --title "Trip" -    # Read from standard input
cm open --print estimate.cm                # Print the link (for agents and scripts)
cm open --app http://localhost:8080 a.cm   # Use a self-hosted cmw server
```

### The open link

The link has the form `https://calcmark.app/new#text=<text>&title=<title>`. Both values are percent-encoded the way JavaScript's `encodeURIComponent` encodes them, so a space is `%20` and `+` is `%2B`. The text sits in the URL fragment, which browsers never send to a server. Links longer than 2,000,000 characters are refused; use **Import files** on the web app's Files page for larger documents, up to 1 MB.

---

## `cm remote` {#remote}

Fetch a CalcMark document from a remote source and open it in the editor.

### Flags

| Flag | Description |
|------|-------------|
| `--gist` | GitHub Gist URL or ID (requires `gh` CLI) |
| `--http` | Public HTTP(S) URL to fetch via GET |

Exactly one of `--gist` or `--http` must be provided.

### Examples

```bash
cm remote --gist abc123def                           # Open by gist ID
cm remote --gist https://gist.github.com/user/abc123 # Open by gist URL
cm remote --http https://example.com/budget.cm        # Open from any public URL
```

### Gist Mode (`--gist`)

The `--gist` flag accepts any identifier that `gh gist view` supports: a gist ID, a full gist URL, or a URL to any user's public gist. For multi-file gists, the first `.cm` file is opened (or the first file if no `.cm` file exists).

Requires the [GitHub CLI](https://cli.github.com) (`gh`) to be installed and authenticated (`gh auth login`).

### HTTP Mode (`--http`)

The `--http` flag fetches content from a public URL via HTTP GET. Only `http://` and `https://` URLs are accepted.

**Safety limits:**

- Maximum response size: 1 MB
- Binary content is rejected
- Empty responses are rejected
- Redirect targets must stay on HTTP(S)
- Connection timeout: 30 seconds

---

## `cm config` {#config}

Print the current effective configuration or create a starter config file.

### Flags

| Flag | Description |
|------|-------------|
| `--create` | Create a starter config file at the XDG config path |
| `--check` | Validate config files and report errors (exit 0 = ok, exit 1 = errors) |

### Examples

```bash
cm config                    # Print effective configuration as TOML
cm config > backup.toml      # Save current config to a file
cm config --create           # Create ~/.config/calcmark/config.toml
cm config --check            # Validate all config files
```

Without flags, `cm config` prints the fully-resolved effective configuration (embedded defaults merged with user overrides and CLI flag overrides) as valid TOML to stdout.

With `--create`, a starter config file is written to `~/.config/calcmark/config.toml` (or `$XDG_CONFIG_HOME/calcmark/config.toml` if set) with all values commented out and descriptive comments included. The command refuses to overwrite an existing file.

With `--check`, all config files are validated for TOML syntax, valid hex colors (`#RGB` or `#RRGGBB`), valid `color_mode` values (`light`, `dark`, `auto`), valid `default_format` values, and unknown keys. File discovery results and any errors are printed to stderr. Exits with code 0 if everything is valid, or code 1 if any errors were found.

---

## `cm help` {#help}

Browse CalcMark's built-in reference — functions, unit constants, and frontmatter directives.

| Command | Description |
|---------|-------------|
| `cm help` | Show available topics and flags |
| `cm help functions` | All built-in functions with descriptions and usage patterns |
| `cm help constants` | All unit constants grouped by quantity type |
| `cm help frontmatter` | All frontmatter directives with valid options and examples |
| `cm help --all` | All sections combined |
| `cm help eval` | Help for the eval command |

Topics are also available as flags:

```bash
cm help                  # Show available topics
cm help functions        # Functions only
cm help constants        # Unit constants only
cm help frontmatter      # Frontmatter directives only
cm help --functions      # Same as cm help functions
cm help --constants      # Same as cm help constants
cm help --frontmatter    # Same as cm help frontmatter
cm help --all            # Everything at once
cm help eval             # Help for a specific command
cm help functions --format json   # Any topic as JSON
```

`--format json` prints one object with `functions`, `constants` and `frontmatter`, for the topics you ask for. Each function has its `name`, `syntax`, `description` and an `example` with its result. `cm version --format json` prints the version the same way.

---

## `cm watch <file.cm>` {#watch}

Watch a CalcMark file for changes and serve a live HTML preview in the browser. The preview updates automatically on every save via WebSocket.

### Flags

| Flag | Description |
|------|-------------|
| `--port int` | Port to listen on (default 3141) |

### Security

The watch server binds to `127.0.0.1` only (never exposed to the network), generates a random session token in the URL, and validates WebSocket origins.

### Examples

```bash
cm watch budget.cm                  # Open http://127.0.0.1:3141/<token>
cm watch budget.cm --port 8080      # Use a custom port
```

---

## `cm lsp` {#lsp}

Start the CalcMark language server over stdio. Editor extensions (such as the VS Code extension) spawn this command automatically to provide language intelligence for `.cm` files.

This command is not typically invoked directly by users.

### Capabilities

- Diagnostics
- Autocomplete
- Hover
- Go-to-definition
- Document symbols
- Semantic tokens
- Code actions
- Signature help

### Example

```bash
cm lsp    # Start the language server (called by editor extensions)
```

---

## `cm version` {#version}

Print the CalcMark version and build time.

```bash
cm version
# CalcMark v1.5.0
#   built: 2026-03-06T19:40:55Z
```

The version and build time reflect the installed release. Development builds show `CalcMark dev`.

---

## `cm completion [shell]` {#completion}

Generate shell completion scripts. Supports `bash`, `zsh`, `fish`, and `powershell`.

### Setup

**Bash:**
```bash
source <(cm completion bash)
# Or persist in ~/.bashrc:
cm completion bash >> ~/.bashrc
```

**Zsh:**
```bash
cm completion zsh > "${fpath[1]}/_cm"
# Then restart shell or run: compinit
```

**Fish:**
```bash
cm completion fish > ~/.config/fish/completions/cm.fish
```

**PowerShell:**
```powershell
cm completion powershell | Out-String | Invoke-Expression
```
