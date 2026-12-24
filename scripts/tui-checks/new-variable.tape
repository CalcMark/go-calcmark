# A variable typed in this session is offered straight away, and the results are right.
Output dist/tui-checks/new-variable.gif
Source scripts/tui-checks/settings.tape

Hide
Type "clear && ${CM:-./cm}"
Enter
Wait+Screen /Ctrl\+Q/
Show
Sleep 1s
Type "price = $1200"
Enter
Sleep 1s
Type "tax = pri"
Wait+Screen /price\s.*\$1,200/
Sleep 700ms
Screenshot dist/tui-checks/new-variable-offered.png
Sleep 300ms
Tab
Sleep 300ms
Type " * 8%"
Wait+Screen /\$96\.00/
Sleep 700ms
Screenshot dist/tui-checks/new-variable-result.png
Sleep 300ms
