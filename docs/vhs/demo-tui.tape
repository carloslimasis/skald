# skald TUI demo (English) — regenerate with: make demos
# Requires vhs, ttyd and ffmpeg. `skald` must be on PATH and SKALD_DEMO_HOME
# must point at a throwaway directory (the Makefile handles both).
#
# NOTE: VHS cannot type non-ASCII characters through ttyd, so everything in a
# `Type` must stay ASCII. Accented content is seeded via docs/vhs/seed.sh.
# LANG is pinned so the recording never depends on the host's locale.

Output docs/vhs/demo-tui.gif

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

Type "skald"
Sleep 500ms
Enter
Sleep 2.5s

# browse and open the detail view (glamour)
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

# filter by category
Type "1"
Sleep 2s
Type "0"
Sleep 1s

# sorting
Type "o"
Sleep 1.5s
Type "o"
Sleep 1.5s

# statistics dashboard
Type "s"
Sleep 3s
Escape
Sleep 800ms

# export preview
Type "x"
Sleep 3.5s
Escape
Sleep 800ms

Type "q"
Sleep 1s
