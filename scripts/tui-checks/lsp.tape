# The language server in Neovim: errors, hover, go to definition, completion.
Output dist/tui-checks/lsp.gif
Source scripts/tui-checks/settings.tape
Require nvim

Hide
Type "cp scripts/tui-checks/budget.cm dist/tui-checks/lsp.cm && clear && nvim -u scripts/tui-checks/nvim-lsp.lua dist/tui-checks/lsp.cm"
Enter
Wait+Screen /Household budget/
Show
Sleep 1500ms

# Hover on total_income shows its value.
Type "6G"
Sleep 300ms
Type "K"
Wait+Screen /total_income.*5800/
Sleep 700ms
Screenshot dist/tui-checks/lsp-hover.png
Sleep 300ms

# Go to the definition of the last word on line 6, side_work on line 5.
Type "$gd"
Sleep 1s
Type ":echo 'definition on line' line('.')"
Enter
Wait+Screen /definition on line 5/
Sleep 700ms
Screenshot dist/tui-checks/lsp-definition.png
Sleep 300ms

# A misspelled name is reported while typing.
Type "ototal = side_wrk * 2"
Escape
Wait+Screen /undefined variable/
Sleep 700ms
Screenshot dist/tui-checks/lsp-error.png
Sleep 300ms

# Completion offers names from the document.
Type "ccextra = side_"
Ctrl+X
Ctrl+O
Wait+Screen /side_work.*Variable/
Sleep 700ms
Screenshot dist/tui-checks/lsp-completion.png
Sleep 300ms
