# Typing part of a function name offers it, then explains its arguments.
Output dist/tui-checks/function-help.gif
Source scripts/tui-checks/settings.tape

Hide
Type "clear && ${CM:-./cm}"
Enter
Wait+Screen /Ctrl\+Q/
Show
Sleep 1s
Type "a = av"
Wait+Screen /avg/
Sleep 700ms
Screenshot dist/tui-checks/function-help-offered.png
Sleep 300ms
Tab
Sleep 700ms
Sleep 700ms
Screenshot dist/tui-checks/function-help-arguments.png
Sleep 300ms
Type "10, 20)"
Wait+Screen /15/
Sleep 700ms
Screenshot dist/tui-checks/function-help-result.png
Sleep 300ms
