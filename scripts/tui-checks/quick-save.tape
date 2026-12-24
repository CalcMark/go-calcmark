# Saving straight after typing saves the last letters too.
Output dist/tui-checks/quick-save.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/budget.cm dist/tui-checks/quick-save.cm && clear && ${CM:-./cm} dist/tui-checks/quick-save.cm"
Enter
Wait+Screen /Ctrl\+Q/
Show
Sleep 1s
Type@5ms "last words "
Ctrl+S
Sleep 700ms
Ctrl+Q
Sleep 1s
Hide
Type "clear"
Enter
Show
Type `grep -q '^last words # Household' dist/tui-checks/quick-save.cm && echo "saved the last words: $((6*7))"`
Enter
Wait+Screen /saved the last words: 42/
Sleep 700ms
Screenshot dist/tui-checks/quick-save-saved.png
Sleep 300ms
