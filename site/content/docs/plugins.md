---
title: "Plugins"
summary: "Install CalcMark in Obsidian, a Hugo site, or a code editor, step by step."
weight: 24
---

CalcMark works inside other tools as well as in [calcmark.app](https://calcmark.app) and the `cm` command line tool. This page explains how to install each one.

| Tool | What you get | Needs the `cm` command line tool? |
|------|--------------|-----------------------------------|
| [Obsidian](#obsidian) | Results beside the cm fences of a note, autocomplete, error underlines, and a form for the note's CalcMark settings | No. The engine is built into the plugin. |
| [Hugo](#hugo) | Results beside the cm fences of a page on your site | Yes, when the site builds |
| [VS Code, Zed and other editors](#code-editors) | Errors, autocomplete, hover and more in `.cm` files | Yes, on your computer |

## Obsidian {#obsidian}

[Obsidian](https://obsidian.md) is a free note-taking app that keeps notes as Markdown files in a folder on your computer. Obsidian calls that folder a *vault*. The CalcMark plugin calculates every ` ```cm ` fence in a note and shows each line's result beside it. Nothing is written into the note itself.

<img src="/images/obsidian-results.png" alt="An Obsidian note with two cm fences and each line's result beside it" width="700">

The plugin isn't in Obsidian's community plugin directory yet, so you install it by hand. It takes about five minutes and you only do it once per vault. You don't need Homebrew, the `cm` tool, or anything else.

These steps were checked with Obsidian 1.15 on the desktop. The plugin hasn't been tested on Obsidian's phone apps.

### 1. Install Obsidian and make a vault

1. Download Obsidian from [obsidian.md/download](https://obsidian.md/download) and install it.
2. Open Obsidian. Click **Create new vault**, give it a name, choose where to keep it, and click **Create**.

If you already use Obsidian, open the vault you want CalcMark in.

### 2. Download the plugin

Download **[calcmark-obsidian.zip](https://github.com/CalcMark/go-calcmark/releases/latest/download/calcmark-obsidian.zip)**. It comes from the latest [CalcMark release](https://github.com/CalcMark/go-calcmark/releases/latest). Every CalcMark release after v2.8.0 includes it, and its version number matches the release.

Unzip it. You get a folder named `calcmark` with three files in it: `main.js`, `manifest.json` and `styles.css`.

### 3. Allow community plugins

Obsidian starts in *Restricted mode*, which blocks every plugin that isn't part of Obsidian.

1. Click the gear icon at the bottom of the left sidebar to open **Settings**.
2. Choose **Community plugins** in the list on the left.
3. Click **Exit Restricted mode**.

### 4. Put the plugin in the vault's plugins folder

1. Still in **Community plugins**, find **Installed plugins**. Click the folder icon beside it (**Open plugins folder**). Your file manager opens the vault's plugins folder, `<your vault>/.obsidian/plugins/`.
2. Move the `calcmark` folder from step 2 into it. You should end up with `<your vault>/.obsidian/plugins/calcmark/main.js`.

The `.obsidian` folder is hidden. If you'd rather find it yourself, show hidden files first: press <kbd>Cmd</kbd>+<kbd>Shift</kbd>+<kbd>.</kbd> in the Finder on a Mac, or choose **View → Show → Hidden items** in File Explorer on Windows.

### 5. Turn CalcMark on

1. Back in **Community plugins**, click the circular arrow beside **Installed plugins** (**Reload plugins**). **CalcMark** appears in the list.
2. Turn on the switch beside **CalcMark**.

<img src="/images/obsidian-community-plugins.png" alt="Obsidian's Community plugins settings with CalcMark listed under Installed plugins and turned on" width="700">

You don't need to restart Obsidian.

### 6. Try it

Make a new note and paste this into it:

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

Switch to Reading view (the book icon at the top right of the note) and you see `$13.00` beside `lunch` and `$156.00` beside `month`. The second fence can use `lunch` because every fence sees the names defined in the fences above it. Results also show in Live Preview whenever the cursor isn't inside the fence.

The same calculation as one CalcMark document:

```calcmark
sandwich = $9
coffee = $4
lunch = sandwich + coffee
month = lunch * 3 * 4
```

While you type inside a fence, the plugin suggests names, functions and units, shows a function's arguments, and puts a wavy underline under anything it can't calculate. Hover over the underline to see why. For a note's settings, such as values shared by every fence or exchange rates, click the calculator icon at the top right of the note. [IDE & Editor Setup](/docs/ide-setup/#obsidian) lists everything the plugin does.

### Updating

Download the zip again, replace the `calcmark` folder in `<your vault>/.obsidian/plugins/` with the new one, and click **Reload plugins** (or restart Obsidian). **Installed plugins** shows the version beside the plugin's name.

### If no results appear

- The fence must be closed, and its first line must be exactly ` ```cm ` or ` ```calcmark `. Any other fence, such as ` ```python `, stays ordinary code.
- Check that the switch beside **CalcMark** in **Settings → Community plugins** is on.
- A line CalcMark can't calculate shows its error in red where the result would be.

## Hugo {#hugo}

The `hugo-calcmark` module shows results beside the cm fences of a page on a [Hugo](https://gohugo.io) site. The `cm` tool works out the results before Hugo builds the site, so it must be installed wherever the site builds: on your computer to preview it, and in your deploy workflow. [Hugo Sites](/docs/hugo/) has the full setup. In a GitHub Actions workflow, install `cm` with Go:

```bash
go install github.com/CalcMark/go-calcmark/v2/cmd/calcmark@latest
```

`go install` names the binary `calcmark`, so run `calcmark fences` instead of `cm fences` there.

## VS Code, Zed and other editors {#code-editors}

Code editors get CalcMark's language server (errors, autocomplete, hover, go-to-definition and more) from the `cm` tool, so install it first. On a Mac or Linux with [Homebrew](https://brew.sh):

```bash
brew install calcmark/tap/calcmark
```

[Getting Started](/docs/getting-started/#installation) has downloads for Windows and other systems. Then:

- **VS Code:** install the [CalcMark extension](https://marketplace.visualstudio.com/items?itemName=calcmark.vscode-calcmark) from the Marketplace.
- **Zed, Neovim, Helix, Emacs and others:** follow [IDE & Editor Setup](/docs/ide-setup/).
