# skald — Roadmap & Plano de Implementação

> **skald** *(nórdico antigo: poeta que preservava e cantava os feitos)* — um
> brag document de linha de comando com TUI elegante, para registrar e narrar
> as suas conquistas profissionais.

Este documento é a fonte da verdade do planejamento. Ele registra as decisões
tomadas, a arquitetura alvo e as tasks divididas em *tracks* paralelizáveis para
implementarmos depois.

---

## 1. Decisões tomadas

| Tema | Decisão |
|------|---------|
| Linguagem | **Go 1.26.5** (o directive subiu de 1.24 → 1.25 na integração, porque `modernc.org/sqlite` exige `go >= 1.25`, e depois para 1.26.5) |
| Módulo | `github.com/carloslimasis/skald` |
| Armazenamento | **SQLite embutido** via `modernc.org/sqlite` (pure Go, **sem CGO** → cross-compile trivial no goreleaser) |
| Busca | **FTS5** (full-text search nativo do SQLite) |
| UX | **Equilibrada** — CLI e TUI são cidadãos de primeira classe, com paridade |
| Modelo de dados | **Rico** — título, descrição, data, categoria, tags, impacto, links/evidências, projeto |
| Categorias de fábrica | Entregas & Projetos · Impacto & Métricas · Aprendizado & Skills · Colaboração & Liderança |
| Export | **Template customizável** — templates Go embutidos, sobrescrevíveis pelo usuário; agrupamento por período + categoria |
| Features extras | Busca & filtros · Estatísticas/dashboard · Preview com glamour · Import & backup |
| Distribuição | GitHub Releases (goreleaser) · Homebrew tap · `go install` · Docker (GHCR) |
| MVP (v1) | **Núcleo usável**: CRUD + TUI (lista/edição) + export .md + persistência. Release automation entra logo em seguida. |

---

## 2. Stack técnica

### Núcleo
- **CLI**: [`spf13/cobra`](https://github.com/spf13/cobra) estilizado com [`charmbracelet/fang`](https://github.com/charmbracelet/fang) (help/erros bonitos, consistência visual com o resto)
- **TUI**: [`bubbletea`](https://github.com/charmbracelet/bubbletea) + [`bubbles`](https://github.com/charmbracelet/bubbles) (list, textinput, viewport, spinner, help)
- **Formulários**: [`huh`](https://github.com/charmbracelet/huh) (add/edit de entradas)
- **Estilo**: [`lipgloss`](https://github.com/charmbracelet/lipgloss) (tema próprio, light/dark)
- **Render Markdown**: [`glamour`](https://github.com/charmbracelet/glamour) (preview no terminal)
- **Log**: [`charmbracelet/log`](https://github.com/charmbracelet/log)

### Dados
- **Driver**: `modernc.org/sqlite` (pure Go)
- **Queries type-safe**: [`sqlc`](https://sqlc.dev) (gera Go a partir de SQL) — ou repositório escrito à mão se preferirmos zero codegen
- **Migrations**: SQL embutido via `embed` + runner simples (ou [`pressly/goose`](https://github.com/pressly/goose))
- **Config/paths**: XDG Base Dir → dados em `$XDG_DATA_HOME/skald/skald.db`, config em `$XDG_CONFIG_HOME/skald/config.toml`

### Qualidade & Release
- **Lint**: `golangci-lint`
- **Testes TUI**: [`teatest`](https://github.com/charmbracelet/x/tree/main/exp/teatest) (charm) + golden files
- **Build/tasks**: `Makefile`
- **Release**: `goreleaser` (multiplataforma, homebrew, docker, checksums, changelog)
- **CI/CD**: GitHub Actions
- **Commits**: Conventional Commits (alimenta changelog do goreleaser)

---

## 3. Arquitetura alvo

```
skald/
├── cmd/skald/main.go              # entrypoint (fang + cobra)
├── internal/
│   ├── model/                     # tipos de domínio: Entry, Category, Tag, Link (CONTRATO)
│   ├── store/                     # SQLite: conexão, migrations, repositório
│   │   ├── migrations/            # *.sql embutidos
│   │   └── queries/               # *.sql (sqlc)
│   ├── config/                    # XDG paths, leitura de config
│   ├── version/                   # info de versão (ldflags do goreleaser)
│   ├── cli/                       # comandos cobra: add, list, edit, rm, export, search, stats, import, backup, tui
│   ├── tui/                       # bubbletea: router + views (list, form, detail, dashboard, export)
│   │   ├── styles/                # tema lipgloss
│   │   └── components/
│   └── export/                    # engine de markdown + templates embutidos + glamour
│       └── templates/            # default.md.tmpl (sobrescrevível)
├── .github/workflows/             # ci.yml, release.yml
├── .goreleaser.yaml
├── Makefile
├── go.mod / go.sum
├── README.md · LICENSE · CONTRIBUTING.md
└── ROADMAP.md
```

### Modelo de domínio (rico)

```
Entry
├── ID          int64
├── Title       string
├── Description string        (markdown)
├── OccurredAt  time.Time     (data do feito)
├── Category    Category      (delivery | impact | learning | collaboration)
├── Impact      string        (resultado/métrica)
├── Project     string
├── Tags        []Tag         (N:N)
├── Links       []Link        ({Label, URL} — evidências)
├── CreatedAt   time.Time
└── UpdatedAt   time.Time
```

**Schema SQLite**: `entries`, `tags`, `entry_tags`, `links`, + tabela virtual
`entries_fts` (FTS5) sincronizada por triggers.

### Princípio de desacoplamento
`internal/model` define os tipos **e** a interface `Repository`. As tracks de
CLI, TUI e Export programam contra essa interface — não contra o SQLite — então
podem desenvolver em paralelo com um repositório em memória/mock antes da track
de dados estar pronta.

---

## 4. Tasks — divididas em tracks paralelizáveis

### Fase 0 — Fundação ✅ *(concluída)*

| # | Task | Entrega | Status |
|---|------|---------|--------|
| **F0.1** | Scaffolding do repo | `go mod init` (go 1.24.7), layout de diretórios, `.gitignore`, `.editorconfig`, `LICENSE` (MIT), `README.md` | ✅ |
| **F0.2** | Modelo de domínio + interface `Repository` | `internal/model`: `Entry`, `Category`, `Tag`, `Link`, `Filter`, `Stats`, `Repository` + testes | ✅ |
| **F0.3** | Config + paths + version | `internal/config` (XDG + fallbacks), `internal/version` (ldflags), `cmd/skald` placeholder | ✅ |

> ✅ Fase 0 concluída — **Tracks A–E estão liberadas para rodar em paralelo.**

### Fase 1 — Tracks paralelas ✅ *(todas concluídas — executadas em paralelo via worktrees)*

#### 🅰 Track A — Camada de dados ✅ *(depende de F0.2)*
| # | Task |
|---|------|
| A1 | Conexão `modernc.org/sqlite` + runner de migrations (embed) + schema inicial (`entries`, `tags`, `entry_tags`, `links`) |
| A2 | FTS5: tabela virtual `entries_fts` + triggers de sync |
| A3 | Repositório concreto: CRUD, gestão de tags, busca (FTS), filtros (data/categoria/tag), agregações de stats |
| A4 | Testes do store (com DB temporário) |

#### 🅱 Track B — Comandos CLI ✅ *(depende de F0.2; usa a interface `Repository`)*
| # | Task |
|---|------|
| B1 | Setup cobra + fang, root command, flags globais, wiring de config |
| B2 | `add`, `edit`, `rm`, `list` |
| B3 | `export` (flags `--from --to --category --tag --template --output`) |
| B4 | `search` (FTS) |
| B5 | `stats` |
| B6 | `import` (JSON/CSV) + `backup`/`restore` |
| B7 | Testes de CLI (golden) |

#### 🅲 Track C — TUI ✅ *(depende de F0.2; usa a interface `Repository`)*
| # | Task |
|---|------|
| C1 | Tema lipgloss (`internal/tui/styles`) light/dark |
| C2 | Esqueleto bubbletea: app root + roteamento entre views + help/keybindings |
| C3 | View de lista (`bubbles/list`) com filtros por categoria/tag/data |
| C4 | Formulário de entrada (`huh`) para add/edit |
| C5 | View de detalhe + render com glamour |
| C6 | Dashboard/estatísticas |
| C7 | View de preview/export |
| C8 | Testes de TUI (`teatest`) |

#### 🅳 Track D — Engine de export ✅ *(depende só de F0.2)*
| # | Task |
|---|------|
| D1 | Templates Go embutidos + mecanismo de override (dir do usuário / `--template`) |
| D2 | Modelo de dados do template (agrupar por período + categoria) + template default bonito |
| D3 | Integração glamour para preview |
| D4 | Testes (golden files) |

#### 🅴 Track E — DevEx & Release ✅ *(independente; só precisa do go.mod da F0.1)*
| # | Task |
|---|------|
| E1 | `Makefile` (`build`, `run`, `test`, `lint`, `fmt`, `tidy`, `cover`, `snapshot`) |
| E2 | Config do `golangci-lint` |
| E3 | GitHub Actions **CI**: lint + test + build matrix (linux/mac/win) |
| E4 | `.goreleaser.yaml`: builds multiplataforma (amd64/arm64), archives, checksums, changelog, **homebrew tap**, **Docker/GHCR** |
| E5 | GitHub Actions **release** (on tag `v*`) |
| E6 | `Dockerfile` (scratch/distroless) — ou via goreleaser `ko` |
| E7 | `README` completo, `CONTRIBUTING`, badges, `LICENSE` |
| E8 | *(opcional)* SessionStart hook p/ Claude Code na web (roda testes/lint nas sessões) |

### Fase 2 — Integração & polish ✅ *(concluída)*
| # | Task |
|---|------|
| G1 | Ligar CLI + TUI ao repositório real; `skald` sem args abre a TUI |
| G2 | Tratamento de erros, mensagens, `--help` polido (fang) |
| G3 | E2E: fluxo completo add → list → search → export |
| G4 | Primeira tag `v0.1.0` → valida pipeline de release ponta a ponta |

---

## 5. Grafo de dependências & paralelização

```
F0.1 ─► F0.2 ─► F0.3
          │
          ├──────► Track A (dados)   ─┐
          ├──────► Track B (CLI)     ─┤
          ├──────► Track C (TUI)     ─┼─► Fase 2 (integração) ─► v0.1.0
          └──────► Track D (export)  ─┘
F0.1 ───────────► Track E (release)  ─┘  (independente das demais)
```

**Como paralelizar (ex.: 4–5 agentes/pessoas):**
- Fase 0 é curta e sequencial — um único responsável.
- Depois, **A, B, C, D, E rodam simultaneamente**. E é 100% independente. B/C/D dependem apenas do *contrato* (`model.Repository`), não da implementação de A — usam um repositório em memória enquanto A não fica pronto.
- Ponto de sincronização único: **Fase 2**, quando trocamos o mock pelo store real.

**Sugestão de ondas:**
1. **Onda 1**: F0.1 → F0.2 → F0.3
2. **Onda 2** (paralela): A + B + C + D + E
3. **Onda 3**: G1–G4 (integração e primeira release)

---

## 6. Ideias/decisões em aberto (para revisitar)

- **Licença**: MIT? (assumido no plano)
- **sqlc vs. repositório à mão**: sqlc dá type-safety, mas adiciona codegen ao fluxo. Decidir na F0.2/A1.
- **release-please vs. changelog do goreleaser** para versionamento automático.
- **Lembretes/nudges** (ex.: "faz X dias sem registrar nada") — fase futura.
- **Sync/multi-máquina** (git-backed export, ou export do DB) — fase futura.
- ~~**Shell completions**~~ ✅ feito (empacotadas no release, `make completions`).

### Categorias gerenciáveis pelo usuário ✅ (avaliado e implementado em 2026-07-11)

Hoje as 4 categorias são consts em `internal/model`. A arquitetura já está
meio pronta para torná-las dinâmicas: o schema guarda `category` como TEXT
livre (sem FK/CHECK), o export agrupa categorias desconhecidas graciosamente,
`Label()` tem fallback para o valor cru e a cor da TUI tem tom default. Todo o
acoplamento passa por um funil de 5 funções (`AllCategories`, `Valid`,
`Label`, `ParseCategory`, `CategoryColor`).

**Abordagem recomendada — tabela `categories` no SQLite (fonte única):**
1. Migration `0002`: tabela `categories(slug PK, label, position, aliases)`,
   *seed* com as 4 atuais → DBs existentes continuam válidos.
2. `model`: trocar as funções-funil por um registro (`CategorySet`) carregado
   do repositório na inicialização; `Repository` ganha
   `Categories/CreateCategory/RenameCategory/DeleteCategory`.
3. CLI: grupo `skald category list|add|rename|rm` (rename cascateia nas
   entries; delete bloqueia se em uso ou exige `--reassign`).
4. TUI: filtro `1..9` e cores derivadas da posição na rampa monocromática.
5. Backup/import passam a incluir as categorias.

Alternativas descartadas: config file (estado separado do DB, quebra o
backup único) e categorias livres estilo tags (perde curadoria/estrutura).
Decisões pendentes: limite prático (9, pelas hotkeys da TUI?); aliases
customizados; semântica de delete.
