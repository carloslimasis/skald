# Demo da TUI do skald (pt-BR) — regenerate with: make demos
# Requires vhs, ttyd and ffmpeg. `skald` must be on PATH and SKALD_DEMO_HOME
# must point at a throwaway directory (the Makefile handles both).
#
# NOTE: VHS cannot type non-ASCII characters through ttyd, so everything in a
# `Type` must stay ASCII. Accented content is seeded via docs/vhs/seed.sh.
# LANG is pinned so the recording never depends on the host's locale.

Output docs/vhs/demo-tui.pt-BR.gif

Set FontSize 15
Set Width 1000
Set Height 600
Set Padding 12
Set Theme "Catppuccin Mocha"
Set TypingSpeed 35ms

Hide
Type `export LANG=pt_BR.UTF-8 XDG_DATA_HOME="$SKALD_DEMO_HOME/data" XDG_CONFIG_HOME="$SKALD_DEMO_HOME/cfg" && sh docs/vhs/seed.sh pt >/dev/null && clear`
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

# ordenacao
Type "o"
Sleep 1.5s
Type "o"
Sleep 1.5s

# painel de estatisticas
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
