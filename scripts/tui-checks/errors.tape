# Errors, blocked lines and hints: what the line under the cursor says, and how a slip while typing looks.
Output dist/tui-checks/errors.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/errors.cm dist/tui-checks/errors-doc.cm && clear && ${CM:-./cm} dist/tui-checks/errors-doc.cm"
Enter
Wait+Screen /Trip budget/
Show
Sleep 1s
Screenshot dist/tui-checks/errors-opened.png
Sleep 300ms
Down 5
Sleep 700ms
Screenshot dist/tui-checks/errors-undefined.png
Sleep 300ms
Down 1
Sleep 700ms
Screenshot dist/tui-checks/errors-blocked.png
Sleep 300ms
Down 2
Sleep 700ms
Screenshot dist/tui-checks/errors-divide.png
Sleep 300ms
Down 1
Sleep 700ms
Screenshot dist/tui-checks/errors-hint.png
Sleep 300ms
Ctrl+E
Enter
Type "tip = flig"
Sleep 700ms
Screenshot dist/tui-checks/errors-typing.png
Sleep 300ms
Tab
Type " * misc"
Sleep 300ms
Screenshot dist/tui-checks/errors-still-typing.png
Sleep 1500ms
Screenshot dist/tui-checks/errors-after-typing.png
Sleep 300ms
Enter
Type "savings = compound(flights, "
Sleep 700ms
Screenshot dist/tui-checks/errors-signature.png
Sleep 300ms
