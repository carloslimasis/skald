<h1 align="center">skald</h1>

<p align="center">
  <em>Um brag document de linha de comando com TUI elegante.</em><br>
  Registre, filtre e narre as suas conquistas profissionais — direto do terminal.
</p>

<p align="center">
  <a href="./README.md">English</a> · <b>Português (BR)</b>
</p>

<p align="center">
  <a href="https://github.com/carloslimasis/skald/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/carloslimasis/skald/actions/workflows/ci.yml/badge.svg"></a>
  <img alt="status" src="https://img.shields.io/badge/status-beta-blue">
  <img alt="go" src="https://img.shields.io/badge/go-1.25-00ADD8?logo=go&logoColor=white">
  <img alt="license" src="https://img.shields.io/badge/license-MIT-green">
</p>

---

> **skald** *(nórdico antigo: o poeta que preservava e cantava os feitos)*

Um *brag document* é o registro contínuo das suas realizações — o que você
entregou, o impacto que gerou, o que aprendeu e como colaborou. O `skald` guarda
tudo localmente e transforma isso em um belo Markdown na hora da sua avaliação de
desempenho, atualização de portfólio ou de currículo.

## Demonstração

<p align="center">
  <img src="docs/vhs/demo-tui.pt-BR.gif" alt="TUI do skald: lista, detalhe, filtro por categoria, ordenação, painel e export" width="800"><br>
  <sub>TUI — lista, detalhe (glamour), filtro por categoria, ordenação, painel e preview do export</sub>
</p>

<p align="center">
  <img src="docs/screenshots/detail.pt-BR.svg" alt="Detalhe de uma conquista renderizado com glamour" width="380">
  <img src="docs/screenshots/dashboard.pt-BR.svg" alt="Painel de estatísticas" width="380">
</p>
<p align="center">
  <sub>Detalhe (Markdown via glamour) · Painel de estatísticas com sequências e barras por categoria</sub>
</p>

> Os GIFs são gerados com [VHS](https://github.com/charmbracelet/vhs) a partir
> dos tapes em [`docs/vhs/`](./docs/vhs) — há um par por idioma, regenerados
> com `make demos`.

## Funcionalidades

- 🌍 **Bilíngue** (português do Brasil e inglês), detectado do seu locale
- 📝 **CRUD de conquistas** com modelo rico (categoria, tags, impacto, links, projeto)
- 🏷️ **Categorias gerenciáveis** (`skald category`): crie, renomeie e remova, com aliases próprios
- 🖥️ **TUI elegante** (charm/bubbletea) para navegar, filtrar, ordenar e editar
- ⌨️ **CLI equilibrada** para adição rápida no fluxo de trabalho
- 🔎 **Busca full-text** (SQLite FTS5) e filtros por data/categoria/tag/projeto
- 🗂️ **Filtro por categoria** e **ordenação** (data ↕ / título) na lista
- 📊 **Dashboard** de estatísticas (totais, sequências, distribuição)
- 📤 **Export Markdown** com templates customizáveis, agrupado por período e categoria
- 👀 **Preview** renderizado no terminal (glamour)
- 💾 **Import & backup** do seu histórico

## Instalação

```sh
# go install (requer Go 1.25+)
go install github.com/carloslimasis/skald/cmd/skald@latest

# Homebrew (em breve, após o primeiro release)
# brew install carloslimasis/tap/skald
```

Binários multiplataforma e imagem Docker (GHCR) são publicados a cada tag via
GoReleaser.

## Uso

### TUI

Rode `skald` sem argumentos para abrir a interface interativa:

```sh
skald
```

Atalhos da lista: `enter` abrir · `a` adicionar · `e` editar · `d` excluir ·
`/` buscar · `1`–`9` filtrar categoria · `0` limpar filtro · `o` ordenar ·
`s` painel · `x` exportar · `?` ajuda · `q` sair. `esc` sempre volta para a
lista. Na pré-visualização do export, `s` salva o arquivo em
`~/skald-export-<data>.md`.

### CLI

<p align="center">
  <img src="docs/vhs/demo-cli.pt-BR.gif" alt="CLI do skald: add, category add, list, stats e export com --lang" width="800">
</p>

```sh
# registrar uma conquista (sem flags, abre um formulário interativo)
skald add
skald add -t "Migrei o pipeline pra Go 1.25" -c delivery \
  --impact "build 40% mais rápido" -p Plataforma --tag go --tag ci \
  --link "PR=https://github.com/carloslimasis/skald/pull/1"

skald list                     # tabela das conquistas
skald search pipeline          # busca full-text (FTS5)

# categorias são suas: crie, renomeie e remova (até 9)
skald category list
skald category add open-source --label "Open Source" --alias oss
skald category rename delivery entregas --label "Entregas"
skald category rm learning --reassign open-source
skald stats                    # totais e sequências
skald export --from 2026-01-01 --to 2026-06-30 -o brag.md   # export Markdown
skald export --preview         # pré-visualiza no terminal (glamour)
skald backup -o backup.json    # dump em JSON
skald import --file backup.json
```

Os dados ficam em `$XDG_DATA_HOME/skald/skald.db` (SQLite); templates de export
customizados em `$XDG_CONFIG_HOME/skald/templates/`.

### Idioma

O skald fala **português do Brasil** e **inglês**. Ele segue o seu locale
(`LANGUAGE`, `LC_ALL`, `LC_MESSAGES`, `LANG`) e usa inglês como padrão:

```sh
skald --lang pt-BR list          # força o idioma da interface
LANG=pt_BR.UTF-8 skald           # ou deixe o ambiente decidir

# o documento exportado tem idioma próprio: você lê em inglês
# e entrega o documento em português para o seu gestor
skald export --lang pt-BR -o brag.md
```

Os slugs de categoria aceitam os dois idiomas (`-c delivery` ou `-c entrega`), e
os rótulos das categorias de fábrica acompanham o idioma da interface até você
renomeá-las — a partir daí o seu texto é preservado.

### Autocompletar (shell)

O `skald` gera scripts de autocompletar para bash, zsh, fish e powershell — e
os pacotes de release já os incluem (o Homebrew instala automaticamente). Para
carregar manualmente:

```sh
# bash (sessão atual)
source <(skald completion bash)

# zsh
skald completion zsh > "${fpath[1]}/_skald"

# fish
skald completion fish > ~/.config/fish/completions/skald.fish
```

## Stack

Go 1.25 · SQLite (`modernc.org/sqlite`, sem CGO) · charm (`bubbletea`,
`lipgloss`, `bubbles`, `huh`, `glamour`) · `cobra` + `fang` · GoReleaser.

Consulte o [ROADMAP.md](./ROADMAP.md) para a arquitetura e o planejamento.

## Contribuindo

Contribuições são bem-vindas! Comece pelo [CONTRIBUTING.md](./CONTRIBUTING.md) —
ele cobre o setup, os alvos do `make`, as convenções do projeto (código em
inglês, texto de usuário no catálogo de mensagens) e o que rodar antes de abrir o PR.

Participar implica seguir o [Código de Conduta](./CODE_OF_CONDUCT.md). Para
vulnerabilidades, siga o [SECURITY.md](./SECURITY.md) — nunca abra issue pública.

## Licença

[MIT](./LICENSE) © Carlos Lima
