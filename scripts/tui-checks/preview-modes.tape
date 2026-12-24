# Ctrl+P steps through narrow results, Side-by-Side and Reading Mode. The status
# bar stays on a wrapped last line, and a link shows its text.
Output dist/tui-checks/preview-modes.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/budget.cm dist/tui-checks/preview-modes.cm && clear && ${CM:-./cm} dist/tui-checks/preview-modes.cm"
Enter
Wait+Screen /Ctrl\+Q/
Show
Sleep 1s
Ctrl+P
Sleep 1s
Sleep 700ms
Screenshot dist/tui-checks/preview-modes-narrow.png
Sleep 300ms
PageDown 3
Wait+Screen /L46:1/
Sleep 700ms
Screenshot dist/tui-checks/preview-modes-narrow-end.png
Sleep 300ms
Ctrl+P
Wait+Screen /See the worked examples for more/
Sleep 700ms
Screenshot dist/tui-checks/preview-modes-side-by-side.png
Sleep 300ms
Ctrl+P
Sleep 1s
Sleep 700ms
Screenshot dist/tui-checks/preview-modes-reading.png
Sleep 300ms
