---
title: "Plugins"
summary: "Install CalcMark in Obsidian, a Hugo site, or a code editor, step by step."
weight: 24
---

CalcMark works inside other tools as well as in [calcmark.app](https://calcmark.app) and the `cm` command line tool. This page explains how to install each one.

| Tool | What you get | Needs the `cm` command line tool? |
|------|--------------|-----------------------------------|
| [Obsidian](#obsidian) | Results beside the cm fences of a note, colors, autocomplete, error underlines, and a form for the note's CalcMark settings | No. The engine is built into the plugin. |
| [Hugo](#hugo) | Results beside the cm fences of a page on your site | Yes, when the site builds |
| [VS Code, Zed and other editors](#code-editors) | Errors, autocomplete, hover and more in `.cm` files | Yes, on your computer |

## Obsidian {#obsidian}

[Obsidian](https://obsidian.md) is a free note-taking app that keeps notes as Markdown files in a folder on your computer. Obsidian calls that folder a *vault*. The CalcMark plugin calculates every ` ```cm ` fence in a note and shows each line's result beside it. Nothing is written into the note itself.

<img src="/images/obsidian/8-results.png" alt="An Obsidian note with two cm fences and each line's result beside it" width="700">

The plugin isn't in Obsidian's community plugin directory yet, so you install it by hand. It takes about five minutes, and you only do it once per vault. You don't need Homebrew, the `cm` tool, or anything else. A red ring in each screenshot marks what to click.

These steps and screenshots come from Obsidian 1.15 on the desktop. The plugin hasn't been tested on Obsidian's phone apps.

### 1. Install Obsidian and make a vault

Download Obsidian from [obsidian.md/download](https://obsidian.md/download) and install it. Open it, click **Create** beside **Create new vault**, give the vault a name, choose where to keep it, and click **Create** again.

<img src="/images/obsidian/1-create-vault.png" alt="Obsidian's first screen, with the Create button beside Create new vault ringed" width="700">

If you already use Obsidian, open the vault you want CalcMark in instead.

### 2. Download the plugin

Download **[calcmark-obsidian.zip](https://github.com/CalcMark/go-calcmark/releases/latest/download/calcmark-obsidian.zip)**. It comes from the latest [CalcMark release](https://github.com/CalcMark/go-calcmark/releases/latest). Every CalcMark release after v2.8.0 includes it, and its version number matches the release.

Unzip it. You get a folder named `calcmark` with three files in it: `main.js`, `manifest.json` and `styles.css`.

### 3. Open Settings

Click the gear icon at the bottom of the left sidebar. Settings opens in a window of its own.

<img src="/images/obsidian/2-settings-gear.png" alt="The Obsidian window with the settings gear at the bottom of the left sidebar ringed" width="700">

### 4. Allow community plugins

Obsidian starts in *Restricted mode*, which blocks every plugin that isn't part of Obsidian. Choose **Community plugins** in the list on the left, then click **Exit Restricted mode**.

<img src="/images/obsidian/3-restricted-mode.png" alt="Settings, Community plugins, with Exit Restricted mode ringed" width="700">

### 5. Put the plugin in the vault's plugins folder

Under **Installed plugins**, click the folder icon (**Open plugins folder**). Your file manager opens the vault's plugins folder, `<your vault>/.obsidian/plugins/`. Move the `calcmark` folder from step 2 into it, so that you have `<your vault>/.obsidian/plugins/calcmark/main.js`.

<img src="/images/obsidian/4-open-plugins-folder.png" alt="Installed plugins, still empty, with the Open plugins folder icon ringed" width="700">

The `.obsidian` folder is hidden. If you'd rather find it yourself, show hidden files first: press <kbd>Cmd</kbd>+<kbd>Shift</kbd>+<kbd>.</kbd> in the Finder on a Mac, or choose **View → Show → Hidden items** in File Explorer on Windows.

### 6. Turn CalcMark on

Back in Settings, click the circular arrow beside **Installed plugins** (**Reload plugins**). **CalcMark** appears in the list. Turn on the switch beside it.

<img src="/images/obsidian/5-reload-and-turn-on.png" alt="CalcMark listed under Installed plugins, with Reload plugins and its switch ringed" width="700">

The switch turns purple when the plugin is on. You don't need to restart Obsidian, and you can close the Settings window.

<img src="/images/obsidian/6-turned-on.png" alt="CalcMark under Installed plugins with its switch on" width="700">

### 7. Try it

Make a new note (<kbd>Ctrl</kbd>+<kbd>N</kbd>, or <kbd>Cmd</kbd>+<kbd>N</kbd> on a Mac) and paste this into it:

````markdown
What a work lunch costs over a month.

```cm
sandwich = $9
coffee = $4
lunch = sandwich + coffee
```

I buy lunch three days a week.

```cm
month = lunch * 3 * 4
```
````

While the cursor is in a fence you see its text. Results show beside every fence the cursor isn't in. To see them all, switch to Reading view with the book icon at the top right of the note.

<img src="/images/obsidian/7-switch-to-reading-view.png" alt="The note being edited, with the Reading view book icon ringed" width="700">

In Reading view, `lunch` shows `$13.00` and `month` shows `$156.00`. The second fence can use `lunch` because every fence sees the names defined in the fences above it. The pencil icon in the same place takes you back to editing.

The same calculation as one CalcMark document:

```calcmark
sandwich = $9
coffee = $4
lunch = sandwich + coffee
month = lunch * 3 * 4
```

### Help while you type

Inside a fence, CalcMark suggests names you've defined above, with their values, and functions and units as you type. Press <kbd>Enter</kbd> to take the one that's highlighted.

<img src="/images/obsidian/9-autocomplete.png" alt="Typing lun in a fence, with lunch $13.00 suggested" width="700">

Anything CalcMark can't calculate gets a wavy red underline. Point at it to see why.

<img src="/images/obsidian/10-error.png" alt="An underlined name, chips, with the message undefined variable chips" width="700">

### The note's CalcMark settings

Values that every fence can use, exchange rates and unit settings live in the note's frontmatter, under `calcmark:`. To edit them without typing YAML, click the calculator icon at the top right of the note.

<img src="/images/obsidian/11-settings-button.png" alt="The calculator icon at the top right of the note ringed" width="700">

The form shows how CalcMark reads each value as you type, and flags one it can't read. Click **Save** to write them into the note. Use a value in a fence as `@name`, such as `@days_a_week`, or in full as `@globals.days_a_week`.

<img src="/images/obsidian/12-settings-form.png" alt="The CalcMark settings form with a value named days_a_week set to 3, which reads as 3" width="700">

### Colors {#obsidian-colors}

CalcMark puts a light tint behind a name where it gets its value, and colors the names, functions and keywords in each line, both in Reading view and while you edit. To change that, open Settings (the gear icon at the bottom of the left sidebar) and choose **CalcMark** under **Community plugins** at the bottom of the list on the left.

<img src="/images/obsidian/13-color-settings.png" alt="CalcMark in Obsidian's Settings, with a sample fence and a color and a switch for definitions, variables, functions and keywords" width="700">

Each part has a color to click and a switch that turns its color off. The sample at the top and your open notes change as you choose. The round arrow, which appears once you pick a color, brings back the default.

The default colors adjust to light and dark themes. A color you pick is used in both, so check it in the theme you use at night too.

If you write [CSS snippets](https://help.obsidian.md/snippets), you can set these variables instead, for example to use a different color in each theme. A snippet written for `.theme-dark` or `.theme-light`, like the one below, wins over a color chosen in Settings.

| Variable | Colors |
|----------|--------|
| `--calcmark-definition-color` | The background behind a name where it is defined |
| `--calcmark-variable-color` | A name where it is used, and globals such as `@days_a_week` |
| `--calcmark-function-color` | Functions, such as `avg` |
| `--calcmark-keyword-color` | Keywords, such as `over` and `napkin` |

```css
.theme-dark { --calcmark-variable-color: #7ee787; }
.theme-light { --calcmark-variable-color: #116329; }
```

[IDE & Editor Setup](/docs/ide-setup/#obsidian) lists everything the plugin does.

### Updating

Download the zip again, replace the `calcmark` folder in `<your vault>/.obsidian/plugins/` with the new one, and click **Reload plugins** (or restart Obsidian). **Installed plugins** shows the version beside the plugin's name.

### If no results appear

- The fence must be closed, and its first line must be exactly ` ```cm ` or ` ```calcmark `. Any other fence, such as ` ```python `, stays ordinary code.
- Check that the switch beside **CalcMark** in **Settings → Community plugins** is on.
- A line CalcMark can't calculate shows its error in red where the result would be.
- Still stuck? [Report a bug](/docs/report-a-bug/).

## Hugo {#hugo}

The `hugo-calcmark` module shows results beside the cm fences of a page on a [Hugo](https://gohugo.io) site. The `cm` tool works out the results before Hugo builds the site, so you install it and run one command before `hugo`, both on your computer and in CI:

```bash
cm fences --hugo content -o data/calcmark.json
hugo server
```

[Hugo Sites](/docs/hugo/) has each step: [your computer](/docs/hugo/#local), [editing with `hugo server`](/docs/hugo/#server) and [CI](/docs/hugo/#ci).

## VS Code, Zed and other editors {#code-editors}

Code editors get CalcMark's language server (errors, autocomplete, hover, go-to-definition and more) from the `cm` tool, so install it first. On a Mac or Linux with [Homebrew](https://brew.sh):

```bash
brew install calcmark/tap/calcmark
```

[Getting Started](/docs/getting-started/#installation) has downloads for Windows and other systems. Then:

- **VS Code:** install the [CalcMark extension](https://marketplace.visualstudio.com/items?itemName=calcmark.vscode-calcmark) from the Marketplace.
- **Zed, Neovim, Helix, Emacs and others:** follow [IDE & Editor Setup](/docs/ide-setup/).
