# skald CLI demo (English) — regenerate with: make demos
# Requires vhs, ttyd and ffmpeg. `skald` must be on PATH and SKALD_DEMO_HOME
# must point at a throwaway directory (the Makefile handles both).
#
# NOTE: VHS cannot type non-ASCII characters through ttyd, so everything in a
# `Type` must stay ASCII. Accented content is seeded via docs/vhs/seed.sh.
# LANG is pinned so the recording never depends on the host's locale.

Output docs/vhs/demo-cli.gif

Set FontSize 15
Set Width 1000
Set Height 600
Set Padding 12
Set Theme "Catppuccin Mocha"
Set TypingSpeed 35ms

Hide
Type `export LANG=en_US.UTF-8 XDG_DATA_HOME="$SKALD_DEMO_HOME/data" XDG_CONFIG_HOME="$SKALD_DEMO_HOME/cfg" && sh docs/vhs/seed.sh en >/dev/null && clear`
Enter
Show

Type "skald add -t 'Wrote the design system proposal' -c collaboration --tag design"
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

# skald speaks two languages: the document can differ from the interface
Type "skald export --lang pt-BR | head -12"
Sleep 500ms
Enter
Sleep 4.5s
