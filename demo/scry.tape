# The README screencast. Run it with `just demo`, which builds scry and puts
# it on DEMO_BIN.
Output assets/demo.gif
Output store/demo.mp4

Set Shell bash
Set FontFamily "JetBrains Mono"
Set FontSize 16
Set LineHeight 1.25
Set Width 1280
Set Height 800
Set Padding 28
Set WindowBar Colorful
Set BorderRadius 10
Set TypingSpeed 20ms
Set WaitPattern /\$\s*$/
Set WaitTimeout 60s
# Dracula on the logo's slate, as in the listing screenshots.
Set Theme { "name": "scry", "background": "#0F172A", "foreground": "#F8F8F2", "cursor": "#F59E0B", "selection": "#44475A", "black": "#21222C", "red": "#FF5555", "green": "#50FA7B", "yellow": "#F1FA8C", "blue": "#BD93F9", "magenta": "#FF79C6", "cyan": "#8BE9FD", "white": "#F8F8F2", "brightBlack": "#6272A4", "brightRed": "#FF6E6E", "brightGreen": "#69FF94", "brightYellow": "#FFFFA5", "brightBlue": "#D6ACFF", "brightMagenta": "#FF92DF", "brightCyan": "#A4FFFF", "brightWhite": "#FFFFFF" }

# Commands in the share image's amber (PS1 leaves the colour on, PS0 resets it).
# CLICOLOR_FORCE keeps scry's colours through the pipe into less.
Hide
Type `export PATH="$DEMO_BIN:$PATH" HISTFILE=/dev/null TZ=UTC CLICOLOR_FORCE=1 PS1=$'\e[1;38;2;245;158;11m$ ' PS0=$'\e[0m'; clear`
Enter
Show

Type "scry -l warn crawl https://meysam.io --max-pages 30 | less -R"
Sleep 300ms
Enter
# Half a second of the real wait, then a cut to the report; its Duration line
# says how long the crawl actually took.
Sleep 500ms
Hide
Wait+Screen /SEVERITY/
Show
Sleep 5s
Screenshot store/demo.png
Type "/missing-content-security-policy"
Sleep 400ms
Enter
Sleep 4s
Type "q"
Sleep 1s
