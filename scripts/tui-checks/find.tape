# Finding text, going to a definition and back, and going to a line.
Output dist/tui-checks/find.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/trip.cm dist/tui-checks/find-doc.cm && clear && ${CM:-./cm} dist/tui-checks/find-doc.cm"
Enter
Wait+Screen /Trip budget/
Show
Sleep 1s
Ctrl+F
Sleep 500ms
Type@150ms "total"
Sleep 700ms
Screenshot dist/tui-checks/find-first.png
Sleep 400ms
Enter
Sleep 700ms
Enter
Sleep 700ms
Screenshot dist/tui-checks/find-prose.png
Sleep 400ms
Up 1
Sleep 500ms
Escape
Sleep 600ms
Ctrl+]
Sleep 1s
Screenshot dist/tui-checks/find-definition.png
Sleep 600ms
Ctrl+]
Sleep 900ms
Ctrl+L
Sleep 400ms
Type "3"
Sleep 500ms
Screenshot dist/tui-checks/find-go-to-line.png
Sleep 400ms
Enter
Sleep 1s
