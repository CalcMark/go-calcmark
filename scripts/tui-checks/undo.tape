# Delete a word, undo it, redo it.
Output dist/tui-checks/undo.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/budget.cm dist/tui-checks/undo.cm && clear && ${CM:-./cm} dist/tui-checks/undo.cm"
Enter
Wait+Screen /Ctrl\+Q/
Show
Sleep 1s
Down 3
Ctrl+E
Sleep 500ms
Ctrl+W
Wait+Screen /undefined variable "salary"/
Sleep 700ms
Screenshot dist/tui-checks/undo-word-deleted.png
Sleep 300ms
Ctrl+Z
Wait+Screen /salary = \$5000/
Sleep 700ms
Screenshot dist/tui-checks/undo-undone.png
Sleep 300ms
Ctrl+S
Sleep 700ms
Ctrl+Q
Sleep 1s
Hide
Type "clear"
Enter
Show
Type `cmp dist/tui-checks/undo.cm scripts/tui-checks/budget.cm && echo "undo put it back: $((6*7))"`
Enter
Wait+Screen /undo put it back: 42/
Sleep 700ms
Screenshot dist/tui-checks/undo-saved.png
Sleep 300ms
