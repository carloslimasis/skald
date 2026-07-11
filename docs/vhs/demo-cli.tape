# Demo da CLI do skald — regenerar com: make demos (requer vhs, ttyd, ffmpeg)
# O binário `skald` precisa estar no PATH e SKALD_DEMO_HOME apontar para um
# diretório descartável (o Makefile cuida disso).
#
# IMPORTANTE: o VHS não digita caracteres acentuados via ttyd — todo texto em
# `Type` deve ser ASCII. Conteúdo acentuado entra pelo docs/vhs/seed.sh.

Output docs/vhs/demo-cli.gif

Set FontSize 15
Set Width 1000
Set Height 600
Set Padding 12
Set Theme "Catppuccin Mocha"
Set TypingSpeed 35ms

Hide
Type `export XDG_DATA_HOME="$SKALD_DEMO_HOME/data" XDG_CONFIG_HOME="$SKALD_DEMO_HOME/cfg" && sh docs/vhs/seed.sh >/dev/null && clear`
Enter
Show

Type "skald add -t 'Escrevi a proposta do novo design system' -c colaboracao --tag design"
Sleep 500ms
Enter
Sleep 1.5s

Type "skald category add open-source --label 'Open Source' --alias oss"
Sleep 500ms
Enter
Sleep 1.2s

Type "skald add -t 'Colaborei com o bubbletea' -c oss --date 2026-06-20"
Sleep 500ms
Enter
Sleep 1.5s

Type "skald list"
Sleep 500ms
Enter
Sleep 3s

Type "skald search pipeline"
Sleep 500ms
Enter
Sleep 2.5s

Type "skald export --group quarter"
Sleep 500ms
Enter
Sleep 4.5s
