# Shared by every check. About 80 columns by 24 rows, the smallest common terminal.
Set Shell "bash"
Set FontSize 16
Set Width 860
Set Height 565
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Set Framerate 12
Set WaitTimeout 10s
# Each check starts without recovery copies: one from an earlier run would be offered.
Hide
Type "export XDG_STATE_HOME=$(mktemp -d) && clear"
Enter
Show
