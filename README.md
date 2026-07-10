<h1 align="center">skald</h1>

<p align="center">
  <em>Um brag document de linha de comando com TUI elegante.</em><br>
  Registre, filtre e narre as suas conquistas profissionais — direto do terminal.
</p>

<p align="center">
  <a href="#status"><img alt="status" src="https://img.shields.io/badge/status-early%20development-yellow"></a>
  <img alt="go" src="https://img.shields.io/badge/go-1.25-00ADD8?logo=go&logoColor=white">
  <img alt="license" src="https://img.shields.io/badge/license-MIT-green">
</p>

---

> **skald** *(nórdico antigo: o poeta que preservava e cantava os feitos)*

Um *brag document* é o registro contínuo das suas realizações — o que você
entregou, o impacto que gerou, o que aprendeu e como colaborou. O `skald` guarda
tudo localmente e transforma isso em um belo Markdown na hora da sua avaliação de
desempenho, atualização de portfólio ou de currículo.

## Status

🚧 **Em desenvolvimento inicial.** Consulte o [ROADMAP.md](./ROADMAP.md) para o
plano completo, as decisões de arquitetura e as tasks.

## Funcionalidades planejadas

- 📝 **CRUD de conquistas** com modelo rico (categoria, tags, impacto, links, projeto)
- 🖥️ **TUI elegante** (charm/bubbletea) para navegar, filtrar e editar
- ⌨️ **CLI equilibrada** para adição rápida no fluxo de trabalho
- 🔎 **Busca full-text** (SQLite FTS5) e filtros por data/categoria/tag
- 📊 **Dashboard** de estatísticas
- 📤 **Export Markdown** com templates customizáveis, agrupado por período e categoria
- 👀 **Preview** renderizado no terminal (glamour)
- 💾 **Import & backup** do seu histórico

## Instalação

> Ainda não há releases. Assim que o pipeline estiver pronto:

```sh
# go install
go install github.com/carloslimasis/skald/cmd/skald@latest

# Homebrew (em breve)
# brew install carloslimasis/tap/skald
```

## Stack

Go 1.24 · SQLite (`modernc.org/sqlite`, sem CGO) · charm (`bubbletea`,
`lipgloss`, `bubbles`, `huh`, `glamour`) · `cobra` + `fang` · goreleaser.

## Licença

[MIT](./LICENSE) © Carlos Lima
