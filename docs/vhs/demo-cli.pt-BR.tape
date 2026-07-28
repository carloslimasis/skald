# Demo da CLI do skald (pt-BR) — regenerate with: make demos
# Requires vhs, ttyd and ffmpeg. `skald` must be on PATH and SKALD_DEMO_HOME
# must point at a throwaway directory (the Makefile handles both).
#
# NOTE: VHS cannot type non-ASCII characters through ttyd, so everything in a
# `Type` must stay ASCII. Accented content is seeded via docs/vhs/seed.sh.
# LANG is pinned so the recording never depends on the host's locale.

Output docs/vhs/demo-cli.pt-BR.gif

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

Type "skald add -t 'Escrevi a proposta do design system' -c colaboracao --tag design"
Sleep 500ms
Enter
Sleep 1.5s

Type "skald category add open-source --label 'Open Source' --alias oss"
Sleep 500ms
Enter
Sleep 1.2s

Type "skald list"
Sleep 500ms
Enter
Sleep 3s

Type "skald stats"
Sleep 500ms
Enter
Sleep 2.5s

# o skald fala dois idiomas: o documento pode diferir da interface
Type "skald export --lang en | head -12"
Sleep 500ms
Enter
Sleep 4.5s
