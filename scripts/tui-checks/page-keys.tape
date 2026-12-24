# Page Down, then typing, changes one line and keeps every other line.
Output dist/tui-checks/page-keys.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/budget.cm dist/tui-checks/page-keys.cm && clear && ${CM:-./cm} dist/tui-checks/page-keys.cm"
Enter
Wait+Screen /Ctrl\+Q/
Show
Sleep 1s
PageDown
Sleep 500ms
PageDown
Sleep 700ms
Type "9"
Sleep 700ms
Screenshot dist/tui-checks/page-keys-typed.png
Sleep 300ms
PageUp
Sleep 700ms
Ctrl+S
Sleep 700ms
Ctrl+Q
Sleep 1s
Hide
Type "clear"
Enter
Show
Type `sed 's/^9//' dist/tui-checks/page-keys.cm | cmp - scripts/tui-checks/budget.cm && echo "kept every line: $((6*7))"`
Enter
Wait+Screen /kept every line: 42/
Sleep 700ms
Screenshot dist/tui-checks/page-keys-saved.png
Sleep 300ms
