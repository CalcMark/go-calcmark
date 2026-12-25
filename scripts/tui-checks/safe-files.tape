# Another program changes the open file: the editor follows, or asks.
Output dist/tui-checks/safe-files.gif
Source scripts/tui-checks/settings.tape

Hide
Type "cp scripts/tui-checks/budget.cm dist/tui-checks/safe-files.cm && clear"
Enter
# Stands in for an agent that edits the file twice.
Type "(sleep 5; sed -i.bak 's/5000/5200/' dist/tui-checks/safe-files.cm; sleep 6; sed -i.bak 's/5200/6100/' dist/tui-checks/safe-files.cm) & clear && ${CM:-./cm} dist/tui-checks/safe-files.cm"
Enter
Wait+Screen /Ctrl\+Q/
Show
Wait+Screen /Reloaded/
Sleep 2s
Down 1
Type@80ms "My own note. "
Wait+Screen@15s /changed on disk/
Sleep 400ms
Screenshot dist/tui-checks/safe-files-notice.png
Sleep 1500ms
Ctrl+S
Wait+Screen /keep mine/
Sleep 400ms
Screenshot dist/tui-checks/safe-files-choice.png
Sleep 2500ms
Type "t"
Sleep 2s
Ctrl+Z
Sleep 2s
