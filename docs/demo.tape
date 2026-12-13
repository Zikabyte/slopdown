# Records docs/demo.gif with VHS (https://github.com/charmbracelet/vhs).
#
#   go build -o slopdown .      # VHS needs `slopdown` on the PATH
#   vhs docs/demo.tape
#
# It runs on the built-in sample data, so the GIF shows no real numbers.

Output docs/demo.gif

Require slopdown

Set Shell "bash"
Set FontSize 16
Set Width 1200
Set Height 720
Set Padding 24
Set Theme "Dracula"
Set TypingSpeed 70ms
Set Framerate 30

Type "slopdown --demo"
Sleep 500ms
Enter

# The welcome boot screen, then one key press per slide. Each slide gets a
# little longer than its entrance animation so the finished frame is seen.
Sleep 4.5s
# hours
Right
Sleep 3s
# activity
Right
Sleep 3.5s
# favorite model
Right
Sleep 3.5s
# language
Right
Sleep 4s
# water
Right
Sleep 3.5s
# words
Right
Sleep 3.5s
# late night
Right
Sleep 3.5s
# other stats
Right
Sleep 3.5s
# slop index
Right
Sleep 4.5s
# closing slide
Right
Sleep 4s
Type "q"
Sleep 500ms
