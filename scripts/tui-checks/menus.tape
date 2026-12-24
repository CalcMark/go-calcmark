# Every menu fits a small terminal, and its last entry can be reached.
Output dist/tui-checks/menus.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/budget.cm dist/tui-checks/menus.cm && clear && ${CM:-./cm} dist/tui-checks/menus.cm"
Enter
Wait+Screen /Ctrl\+Q/
Show
Sleep 1s
Ctrl+H
Wait+Screen /Esc close/
Sleep 700ms
Screenshot dist/tui-checks/menus-commands-top.png
Sleep 300ms
Down 30
Wait+Screen /Full Help/
Sleep 700ms
Screenshot dist/tui-checks/menus-commands-last.png
Sleep 300ms
Escape
Sleep 500ms
Ctrl+T
Wait+Screen /Export/
Sleep 700ms
Screenshot dist/tui-checks/menus-export.png
Sleep 300ms
Escape
Sleep 500ms
Ctrl+O
Wait+Screen /Open/
Sleep 700ms
Screenshot dist/tui-checks/menus-open.png
Sleep 300ms
Escape
Sleep 500ms
Type "x"
Sleep 500ms
Ctrl+Q
Sleep 1s
Sleep 700ms
Screenshot dist/tui-checks/menus-unsaved.png
Sleep 300ms
