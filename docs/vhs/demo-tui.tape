# Demo da TUI do skald — regenerar com: make demos (requer vhs, ttyd, ffmpeg)
# O binário `skald` precisa estar no PATH e SKALD_DEMO_HOME apontar para um
# diretório descartável (o Makefile cuida disso).
#
# IMPORTANTE: o VHS não digita caracteres acentuados via ttyd — todo texto em
# `Type` deve ser ASCII. Conteúdo acentuado entra pelo docs/vhs/seed.sh.

Output docs/vhs/demo-tui.gif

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

Type "skald"
Sleep 500ms
Enter
Sleep 2.5s

# navega e abre o detalhe (glamour)
Down
Sleep 600ms
Down
Sleep 600ms
Down
Sleep 800ms
Enter
Sleep 3s
Escape
Sleep 1s

# filtro por categoria
Type "1"
Sleep 2s
Type "0"
Sleep 1s

# ordenação
Type "o"
Sleep 1.5s
Type "o"
Sleep 1.5s

# painel de estatísticas
Type "s"
Sleep 3s
Escape
Sleep 800ms

# preview do export
Type "x"
Sleep 3.5s
Escape
Sleep 800ms

Type "q"
Sleep 1s
