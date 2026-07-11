#!/bin/sh
# Seeds demo data for the VHS tapes. Accented content lives here (read from
# disk) because VHS cannot type non-ASCII characters through ttyd.
# Expects XDG_DATA_HOME/XDG_CONFIG_HOME to point at a throwaway location.
set -e
rm -rf "$XDG_DATA_HOME"
skald add -t 'Migrei o pipeline de CI para Go 1.25' -c delivery \
  --impact 'build 40% mais rápido' -p Plataforma --tag go --tag ci \
  -d 'Reduzi o tempo de build em **40%**, sem CGO.' --date 2026-03-01
skald add -t 'Reduzi custo de infra em 22%' -c impact -p Plataforma \
  --impact '-22% AWS' --tag custo --date 2026-05-20
skald add -t 'Certificação CKAD' -c learning --tag k8s --date 2026-06-02
skald add -t 'Mentoria de dois juniores' -c collaboration --date 2026-04-12
