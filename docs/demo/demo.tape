# VHS tape for the README demo. Regenerate: cd docs/demo && vhs demo.tape
# Output content is replayed from a real captured clawx session — see replay.sh.

Output ../demo.gif

Set Shell "bash"
Set FontSize 17
Set Width 1060
Set Height 720
Set Padding 16
Set Theme "Dracula"
Set TypingSpeed 45ms

Hide
Type "source ./replay.sh && clear"
Enter
Show

Sleep 600ms
Type "clawx search modernize"
Sleep 300ms
Enter
Sleep 2400ms

Type "clawx info go-modernize"
Sleep 300ms
Enter
Sleep 3000ms
Type "y"
Enter
Sleep 5200ms

Type "clawx run go-modernize"
Sleep 300ms
Enter
Sleep 4600ms
Type "y"
Enter
Sleep 10500ms

Type "clawx history --limit 3"
Sleep 300ms
Enter
Sleep 3200ms
