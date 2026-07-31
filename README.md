<h1 align="center">skald</h1>

<p align="center">
  <em>A brag document for your terminal, with an elegant TUI.</em><br>
  Capture, filter and narrate your professional wins — without leaving the shell.
</p>

<p align="center">
  <b>English</b> · <a href="./README.pt-BR.md">Português (BR)</a>
</p>

<p align="center">
  <a href="https://github.com/carloslimasis/skald/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/carloslimasis/skald/actions/workflows/ci.yml/badge.svg"></a>
  <img alt="status" src="https://img.shields.io/badge/status-beta-blue">
  <img alt="go" src="https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white">
  <img alt="license" src="https://img.shields.io/badge/license-MIT-green">
</p>

---

> **skald** *(Old Norse: the poet who preserved and sang of deeds)*

A *brag document* is the running record of what you accomplished — what you
shipped, the impact it had, what you learned and how you collaborated. `skald`
keeps all of it locally and turns it into well-formatted Markdown when
performance review, portfolio or résumé season arrives.

## Demo

<p align="center">
  <img src="docs/vhs/demo-tui.gif" alt="skald TUI: list, detail, category filter, sorting, dashboard and export" width="800"><br>
  <sub>TUI — list, detail (glamour), category filter, sorting, dashboard and export preview</sub>
</p>

<p align="center">
  <img src="docs/screenshots/detail.svg" alt="An entry rendered with glamour" width="380">
  <img src="docs/screenshots/dashboard.svg" alt="Statistics dashboard" width="380">
</p>
<p align="center">
  <sub>Detail (Markdown via glamour) · Dashboard with streaks and per-category bars</sub>
</p>

> The GIFs are generated with [VHS](https://github.com/charmbracelet/vhs) from
> the tapes in [`docs/vhs/`](./docs/vhs) — one pair per language, regenerated
> with `make demos`.

## Features

- 🌍 **Bilingual** (English and Brazilian Portuguese), picked up from your locale
- 📝 **Full CRUD** over a rich entry model (category, tags, impact, links, project)
- 🏷️ **User-managed categories** (`skald category`): create, rename and remove, each with its own aliases
- 🖥️ **Elegant TUI** (charm/bubbletea) to browse, filter, sort and edit
- ⌨️ **A CLI of equal standing**, for quick capture mid-workflow
- 🔎 **Full-text search** (SQLite FTS5) plus date/category/tag/project filters
- 🗂️ **Category filtering** and **sorting** (date ↕ / title) in the list
- 📊 **Dashboard** with totals, streaks and distribution
- 📤 **Markdown export** with customizable templates, grouped by period and category
- 👀 **Terminal preview** rendered with glamour
- 💾 **Import & backup** of your history

## Installation

```sh
# go install (requires Go 1.26+)
go install github.com/carloslimasis/skald/cmd/skald@latest

# Homebrew (coming soon)
# brew install carloslimasis/tap/skald
```

Cross-platform binaries and a Docker image (GHCR) are published on every tag
via GoReleaser.

## Usage

### TUI

Run `skald` with no arguments to open the interactive interface:

```sh
skald
```

List keybindings: `enter` open · `a` add · `e` edit · `d` delete · `/` search ·
`1`–`9` filter by category · `0` clear the filter · `o` sort · `s` dashboard ·
`x` export · `?` help · `q` quit. `esc` always takes you back to the list. In
the export preview, `s` writes the file to `~/skald-export-<date>.md`.

### CLI

<p align="center">
  <img src="docs/vhs/demo-cli.gif" alt="skald CLI: add, category add, list, stats, and an export in another language" width="800">
</p>

```sh
# record an entry (with no flags it opens an interactive form)
skald add
skald add -t "Migrated the CI pipeline to Go 1.25" -c delivery \
  --impact "40% faster builds" -p Platform --tag go --tag ci \
  --link "PR=https://github.com/carloslimasis/skald/pull/1"

skald list                     # table of entries
skald search pipeline          # full-text search (FTS5)

# categories are yours: create, rename and remove (up to 9)
skald category list
skald category add open-source --label "Open Source" --alias oss
skald category rename delivery shipping --label "Shipping"
skald category rm learning --reassign open-source
skald stats                    # totals and streaks
skald export --from 2026-01-01 --to 2026-06-30 -o brag.md   # Markdown export
skald export --preview         # preview in the terminal (glamour)
skald backup -o backup.json    # JSON dump
skald import --file backup.json
```

Data lives in `$XDG_DATA_HOME/skald/skald.db` (SQLite); custom export templates
in `$XDG_CONFIG_HOME/skald/templates/`.

### Language

skald speaks **English** and **Brazilian Portuguese**. It follows your locale
(`LANGUAGE`, `LC_ALL`, `LC_MESSAGES`, `LANG`) and falls back to English:

```sh
skald --lang pt-BR list          # override the interface language
LANG=pt_BR.UTF-8 skald           # or let the environment decide

# the exported document has its own language: read English,
# hand your manager a document in Portuguese
skald export --lang pt-BR -o brag.md
```

Category slugs accept either language (`-c delivery` or `-c entrega`), and the
built-in category labels follow the interface language until you rename them —
after that your wording is kept verbatim.

### Shell completion

`skald` generates completion scripts for bash, zsh, fish and powershell — the
release archives already bundle them (Homebrew installs them automatically). To
load one manually:

```sh
# bash (current session)
source <(skald completion bash)

# zsh
skald completion zsh > "${fpath[1]}/_skald"

# fish
skald completion fish > ~/.config/fish/completions/skald.fish
```

## Stack

Go 1.26 · SQLite (`modernc.org/sqlite`, CGO-free) · charm (`bubbletea`,
`lipgloss`, `bubbles`, `huh`, `glamour`) · `cobra` + `fang` · GoReleaser.

See [ROADMAP.md](./ROADMAP.md) for the architecture and the plan.

## Contributing

Contributions are welcome! Start with [CONTRIBUTING.md](./CONTRIBUTING.md) — it
covers the setup, the `make` targets, the project conventions (code in English,
user-facing text in the message catalog) and what to run before opening a PR.

Taking part means following the [Code of Conduct](./CODE_OF_CONDUCT.md). For
vulnerabilities, follow [SECURITY.md](./SECURITY.md) — never open a public issue.

## License

[MIT](./LICENSE) © Carlos Lima
