# Adjusting a number while the results follow, then putting it back, and a one-key fix.
Output dist/tui-checks/adjust.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/trip.cm dist/tui-checks/adjust-doc.cm && clear && ${CM:-./cm} dist/tui-checks/adjust-doc.cm"
Enter
Wait+Screen /Trip budget/
Show
Sleep 1s
Down 3
Sleep 500ms
Ctrl+U
Sleep 900ms
Screenshot dist/tui-checks/adjust-opened.png
Sleep 400ms
Up@350ms 4
Sleep 700ms
Screenshot dist/tui-checks/adjust-more-nights.png
Sleep 400ms
Enter
Sleep 700ms
Up 1
Ctrl+U
Sleep 500ms
Left
Sleep 700ms
Up@350ms 3
Sleep 700ms
Screenshot dist/tui-checks/adjust-flights.png
Sleep 400ms
Escape
Sleep 900ms
Screenshot dist/tui-checks/adjust-put-back.png
Sleep 400ms
Down 3
Ctrl+E
Backspace 1
Sleep 1600ms
Screenshot dist/tui-checks/adjust-fix-offered.png
Sleep 600ms
Ctrl+R
Sleep 1s
Screenshot dist/tui-checks/adjust-fixed.png
Sleep 1s
