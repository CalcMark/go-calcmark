---
title: "The CalcMark Editor"
summary: "A terminal-based editor with live results, Markdown preview, autocomplete, and keyboard-driven workflows."
weight: 22
---

The CalcMark editor is a terminal UI (TUI) that runs entirely in your terminal. You write CalcMark on the left, and results appear on the right — instantly, as you type.

```bash
cm                    # New document
cm budget.cm          # Open existing file
cm remote <url>       # Open a remote document
```

<img src="/images/editor-results.png" alt="CalcMark editor showing recipe scaling with Results preview" width="700">

## Preview Modes

The right pane has three modes. Press **Ctrl+P** to cycle through them:

### Results

The default mode. Shows calculation results aligned with their source lines. Headings appear beside them so you can find your place, and other Markdown lines are blank on the right.

<img src="/images/editor-results.png" alt="Results mode — calculation results aligned with source lines" width="700">

### Side-by-Side

Shows rendered Markdown alongside calculation results. Headings, lists, and prose are styled with terminal colors. Links show their text, and you can click them in terminals that support it. This is useful when your document mixes explanatory text with calculations and you want to see both.

<img src="/images/editor-sidebyside.png" alt="Side-by-Side mode — rendered Markdown next to results" width="700">

### Reading Mode

A full-document reading view. Markdown is rendered with styled headings, lists, and emphasis. Calculation results appear inline where the expressions are. Template variables (double-brace syntax) are resolved to their computed values.

Reading Mode has its own scroll position — you can scroll the preview independently of the source. Navigation jumps between sections: each heading, paragraph, list, and calculation is a stop.

<img src="/images/editor-reading.png" alt="Reading Mode — full rendered document with results inline" width="700">

## Keyboard Shortcuts

Press **Ctrl+H** or **F1** to open the command menu. Highlight a command and press **Enter** to run it. The last entry, **Full Help**, lists every shortcut. In a short window, the arrow keys, **PgUp**, **PgDn** and the mouse wheel scroll it.

<img src="/images/editor-help.png" alt="Help overlay showing all keyboard shortcuts" width="700">

### File Operations

| Shortcut | Action |
|----------|--------|
| **Ctrl+S** | Save |
| **Ctrl+N** | New document |
| **Ctrl+O** | Open file (file picker) |
| **Ctrl+T** | Export to Markdown, JSON, or HTML |
| **Ctrl+Q** | Quit |

### Editing

| Shortcut | Action |
|----------|--------|
| **Ctrl+Z** / **⌘Z** | Undo |
| **Ctrl+Y** / **⌘⇧Z** | Redo |
| **Ctrl+K** | Delete line |
| **Ctrl+G** | Wrap the line or selection in a `cm` fence |
| **Ctrl+R** | Take the fix suggested for the line. See [Errors](#errors) |
| **Ctrl+U** | Adjust a number. See [Try Other Numbers](#adjust) |
| **Ctrl+↑** / **Ctrl+↓** | Change the number at the cursor by one step |
| **Ctrl+B** | Insert frontmatter template |
| **Ctrl+C** / **⌘C** | Copy selection |
| **Ctrl+X** / **⌘X** | Cut selection |
| **Ctrl+V** / **⌘V** | Paste |
| **⌘A** | Select all |
| **Ctrl+W** / **Opt+Backspace** / **Ctrl+Backspace** | Delete the word before the cursor |

Typing ```` ```cm ```` (or ```` ```calcmark ````) on a line and pressing **Enter** closes the fence for you: the editor adds an empty line and the closing ```` ``` ````, and puts the cursor inside. A single **Ctrl+Z** takes both lines back out. If the fence already has a closing line, **Enter** just splits the line as usual.

### Navigation

| Shortcut | Action |
|----------|--------|
| **↑ ↓** | Move cursor up/down |
| **← →** | Move cursor left/right |
| **Opt+←** / **Opt+B** | Word left |
| **Opt+→** / **Opt+F** | Word right |
| **⌘←** / **Ctrl+A** / **Home** | Line start |
| **⌘→** / **Ctrl+E** / **End** | Line end |
| **PgUp** / **PgDn** | Page up/down |
| **⌘↑** / **Opt+↑** | Document start |
| **⌘↓** / **Opt+↓** | Document end |
| **F8** / **Shift+F8** | Next / previous error |
| **Ctrl+F** | Find text |
| **Ctrl+L** | Go to a line number |
| **F12** / **Ctrl+]** | Go to where the name at the cursor is defined. The same key goes back |

### Mouse

| Action | Result |
|--------|--------|
| Click | Place the cursor. On a result, go to its line |
| Drag, or **Shift**+click | Select |
| Double click | Select a word |
| **Ctrl**+click | Go to where a name is defined |
| Wheel | Scroll |

Some terminals keep Shift+click or Ctrl+click for themselves.

### View

| Shortcut | Action |
|----------|--------|
| **Ctrl+P** | Cycle preview mode (Results → Side-by-Side → Reading Mode) |
| **Ctrl+H** / **F1** | Toggle command menu |
| **Esc** | Close any overlay or popup |

## Try Other Numbers {#adjust}

Put the cursor on a line with a number and press **Ctrl+U**. The number is highlighted, and the results follow as you change it:

```calcmark
nights = 4
food = $60 * nights
```

- **↑** and **↓** change the number by one step. The footer shows the step.
- **←** makes the step ten times bigger, **→** ten times smaller.
- **Enter** keeps the new number. **Ctrl+Z** then takes the whole change back.
- **Esc** puts the old number back.

Any other key keeps the number and does what it always does. The number keeps the way it is written: `$9,900` becomes `$10,000`, `1.5M` becomes `1.6M`. It never goes below 0, and dates aren't changed.

On a line with several numbers, the one at the cursor is used, or else the next one. It also works in the frontmatter, for a value in `globals` or `exchange`.

## Find {#find}

**Ctrl+F** opens the find bar below the document. It goes to the first match as you type, whatever its case, and marks the others on screen. **Enter** or **↓** goes to the next match and **↑** to the previous one. **Esc** closes the bar and leaves the cursor at the match.

If text is selected, the bar opens with it. Press **Enter** in an empty bar to look for the last text again.

## Autocomplete

Start typing a function name, unit, or variable, including one you defined a moment ago. After two characters, a popup appears with matching suggestions. Each suggestion says what it is:

- **function**: a built-in function (`compound`, `throughput`, `read`, etc.)
- **phrase**: a calculation written in words, such as `average of 1, 2, 3`
- **variable**: a variable defined earlier in your document
- **directive**: a frontmatter value you can use, such as `@scale`
- **unit**: a unit of measure

Use **↑** and **↓** to choose a suggestion, **Tab** or **Enter** to insert it, and **Esc** to close the popup.

Inside a function call, the context footer (below the editor) shows the whole signature with the argument you're typing highlighted, and example values for it.

## Errors

Take this document, where line 3 misspells `nights`:

```text
flights = $640
nights = 4
food = $60 * night
total = flights + food
```

- The Results pane says what is wrong in a few words: `⚠ undefined variable "night"`. The part of the line it is about is underlined in the source.
- A line that only fails because of another one names the variable it waits for: `⊘ needs food`.
- With the cursor on line 3, the context footer shows the whole message and how to fix it. On line 4 it points at the cause: `Fix line 3 first`.
- When there is one likely fix, the footer offers it: `Ctrl+R changes it to nights`. Press **Ctrl+R** on the line to take it.
- The status bar counts the errors to fix, leaving out waiting lines: `1 error (F8)`. **F8** goes to the next error and **Shift+F8** to the previous one.

A line you're still typing shows `…` instead of an error. The error appears once you stop for a second, press **Esc**, or move to another line.

## Your Files Are Safe {#safe-files}

You and another program, such as a coding agent or a second editor, can work on the same file:

- **The file changes and you have no unsaved edits.** The editor shows the new version within a second or two and keeps your cursor where it was. **Ctrl+Z** brings back what was there before.
- **The file changes and you do have unsaved edits.** Nothing on screen changes. The status bar says `changed on disk`, and saving asks which version to keep: yours or theirs. If you take theirs, **Ctrl+Z** brings yours back.
- **Save As over a file that exists.** The editor asks before replacing it.

A save replaces the file in one step, so a full disk or a power cut leaves you with the old version or the new one, never half of one.

While a document has unsaved text, the editor keeps a recovery copy and updates it every second. If the editor is killed or the computer goes down, open the same file again and it offers to restore the text. For a document you never saved, run `cm` with no file. The copy is removed when you save or quit.

Copies are readable only by you and stay on your computer, in `$XDG_STATE_HOME/calcmark/recovery` (by default `~/.local/state/calcmark/recovery`).

## File Picker

**Ctrl+O** opens a file browser overlay. Navigate directories with arrow keys, press **←** to go up a directory, and **Enter** to open a `.cm` file. Press **Tab** to switch focus to the filename field where you can type a name directly.

The same picker appears for **Save As** and **Export**, with context-appropriate titles and hints.

## Export

**Ctrl+T** opens the export dialog. Choose a format:

- **Markdown** (`.md`) — Rendered Markdown with results inline
- **JSON** (`.json`) — Structured output with values, types, and units
- **HTML** (`.html`) — Styled HTML document

Pick a destination directory and filename, then press **Enter** to export.

## Context Footer

The bottom of the editor shows context-sensitive information:

- **Variable references** — When your cursor is on a calculation line, the footer shows the current values of variables referenced in that expression.
- **Error diagnostics** — When a line has a parse or evaluation error, the footer shows the whole message and how to fix it. See [Errors](#errors).
- **Function parameter help** — When typing inside a function call, the footer shows the signature, with the current parameter highlighted, and example values.
- **Autocomplete details** — When the autocomplete popup is open, the footer shows the full description of the selected suggestion.

## Status Bar

The status bar at the bottom shows:

- Current filename (or `[New]` for unsaved documents)
- `[+]` indicator when the document has unsaved changes
- Cursor position (`L5:12`) and calc block count, or the number of errors when there are any
- Selection character count when text is selected
- `EVAL...` indicator during evaluation
- Save confirmation and error messages

## Color Modes

CalcMark detects your terminal's color scheme automatically. Override it with:

```bash
cm --color-mode dark    # Force dark mode
cm --color-mode light   # Force light mode
```

Or set it permanently in your [configuration file]({{< ref "docs/configuration" >}}).
