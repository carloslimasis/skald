#!/bin/sh
# Seeds demo data for the VHS tapes. Accented content lives here (read from
# disk) because VHS cannot type non-ASCII characters through ttyd.
# Usage: seed.sh [en|pt]  — expects XDG_DATA_HOME/XDG_CONFIG_HOME to point at a
# throwaway location. Category slugs are language-independent, so the same
# entries work in either catalog.
set -e
lang="${1:-en}"
rm -rf "$XDG_DATA_HOME"

if [ "$lang" = "pt" ]; then
  skald add -t 'Migrei o pipeline de CI para Go 1.25' -c delivery \
    --impact 'build 40% mais rápido' -p Plataforma --tag go --tag ci \
    -d 'Reduzi o tempo de build em **40%**, sem CGO.' --date 2026-03-01
  skald add -t 'Reduzi custo de infra em 22%' -c impact -p Plataforma \
    --impact '-22% AWS' --tag custo --date 2026-05-20
  skald add -t 'Certificação CKAD' -c learning --tag k8s --date 2026-06-02
  skald add -t 'Mentoria de dois juniores' -c collaboration --date 2026-04-12
else
  skald add -t 'Migrated the CI pipeline to Go 1.25' -c delivery \
    --impact '40% faster builds' -p Platform --tag go --tag ci \
    -d 'Cut build time by **40%**, with no CGO.' --date 2026-03-01
  skald add -t 'Cut infrastructure cost by 22%' -c impact -p Platform \
    --impact '-22% AWS' --tag cost --date 2026-05-20
  skald add -t 'CKAD certification' -c learning --tag k8s --date 2026-06-02
  skald add -t 'Mentored two junior engineers' -c collaboration --date 2026-04-12
fi
