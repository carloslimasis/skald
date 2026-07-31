# Contribuindo com o skald

Obrigado pelo interesse! Este guia cobre o essencial para rodar o projeto,
manter o padrão da base de código e abrir uma boa contribuição.

## Antes de começar

- **Bugs e ideias**: abra uma [issue](https://github.com/carloslimasis/skald/issues)
  antes de escrever código. Para mudanças pequenas (typo, ajuste de texto),
  pode ir direto ao pull request.
- **Vulnerabilidades**: não abra issue pública — siga o [SECURITY.md](./SECURITY.md).
- Participar deste projeto implica seguir o [Código de Conduta](./CODE_OF_CONDUCT.md).

## Ambiente

Você precisa de **Go 1.26+**. Para o desenvolvimento completo:

```sh
git clone https://github.com/carloslimasis/skald.git
cd skald
make build          # binário em ./bin/skald
make help           # lista todos os alvos
```

Ferramentas opcionais, conforme o que você for mexer:

| Ferramenta | Para quê | Alvo |
|-----------|----------|------|
| [golangci-lint](https://golangci-lint.run) v2.12+ | lint (o CI usa a mesma versão) | `make lint` |
| [goreleaser](https://goreleaser.com) v2 | validar empacotamento | `make snapshot` |
| [vhs](https://github.com/charmbracelet/vhs) + `ttyd` + `ffmpeg` | regerar os GIFs do README | `make demos` |

## Antes de abrir o PR

```sh
make fmt      # gofmt + goimports
make vet
make lint
make test     # go test -race ./...
```

O CI roda lint, testes com `-race` e cross-compile dos 6 alvos. Se passar
localmente, passa lá.

## Convenções

### Idioma: código em inglês, texto de usuário no catálogo

Esta é a regra mais importante do projeto:

- **Em inglês**: nomes de identificadores, comentários, mensagens de commit e
  descrições de PR.
- **No catálogo**: *tudo* que o usuário final lê. Nada de literal traduzido no
  código — textos da TUI, `Short`/`Long` dos comandos, descrições de flags e
  mensagens de erro passam por `internal/i18n`.

```go
// não faça isso
Short: "Registra uma nova conquista",

// faça isso
Short: i18n.T("cmd.add.short"),
```

Adicionar uma mensagem significa adicionar o id nos **dois** catálogos
(`internal/i18n/locales/en.toml` e `pt-BR.toml`). Um teste percorre o catálogo
em inglês e falha se algum id estiver faltando no outro, então o CI pega o
esquecimento.

Detalhes que valem saber:

- **Plurais** usam `i18n.N("id", n)`, com as formas `one`/`other` no TOML — não
  monte plural com `if` no código. A concordância segue o idioma: em
  "1 de 4 conquistas" o substantivo concorda com o total, não com a contagem.
- **Chaves com ponto ficam entre aspas** no TOML (`"cmd.add.short" = "…"`) e
  plurais são tabelas *inline*; um cabeçalho `[tabela]` engoliria todas as
  chaves seguintes.
- Os **erros de domínio** (`internal/model`) permanecem em inglês e são
  traduzidos num único ponto, `cli.TranslateError` — eles continuam
  desembrulhando para os *sentinels* originais, então `errors.Is` segue
  funcionando.
- O **documento exportado** tem idioma próprio (`skald export --lang`): o
  engine recebe um `*i18n.Printer` explícito em vez de usar o global. Se você
  mexer no export, propague esse Printer.
- Nos testes, fixe o idioma (veja `TestMain` em `internal/cli` e `internal/tui`)
  para as asserções não dependerem do locale de quem roda.

### Commits

Usamos [Conventional Commits](https://www.conventionalcommits.org/pt-br/) —
eles alimentam o changelog gerado pelo goreleaser:

```
feat(tui): filter the list by category
fix(store): keep created_at on update
docs: document the export template override
```

Tipos usados: `feat`, `fix`, `perf`, `refactor`, `docs`, `test`, `chore`.

### Arquitetura

O acoplamento passa por `internal/model`, que define os tipos de domínio **e** a
interface `Repository`. As camadas de CLI, TUI e export programam contra essa
interface — nunca importam `internal/store` diretamente. Mantenha esse
desacoplamento: ele é o que permite testar tudo com um repositório em memória.

```
cmd/skald/     entrypoint: junta config, store, CLI, TUI e export
internal/
  model/       tipos de domínio + interface Repository (o contrato)
  store/       implementação SQLite (migrations, FTS5)
  cli/         árvore de comandos cobra + fang
  tui/         bubbletea (+ styles/ com o tema)
  export/      engine de Markdown com templates
  config/      caminhos XDG
```

### Testes

Toda mudança de comportamento vem com teste. Os padrões da casa:

- **store**: banco temporário via `t.TempDir()`.
- **cli**: `fakeRepo` em memória, executando os comandos e conferindo a saída.
- **tui**: [`teatest`](https://github.com/charmbracelet/x/tree/main/exp/teatest)
  para dirigir a interface e asserir o que foi renderizado.
- **export**: golden files (`go test ./internal/export -update` regenera).

### Migrations

São arquivos `.sql` numerados e embutidos em `internal/store/migrations/`,
aplicados de forma idempotente via `PRAGMA user_version`. Nunca edite uma
migration já publicada — crie a próxima. Bancos existentes precisam continuar
abrindo sem intervenção.

### Categorias

As categorias são gerenciadas pelo usuário (tabela `categories`), não
constantes. Se seu código precisa iterá-las, use `model.AllCategories()` /
`model.Categories()` — o registro é carregado sob demanda, para que comandos
como `completion` e `version` não abram o banco.

## Pull request

- Um assunto por PR; descreva o *porquê*, não só o *o quê*.
- Se mudar algo visual da TUI, inclua uma captura ou GIF.
- Se mudar o comportamento da CLI, atualize os **dois** READMEs
  (`README.md` em inglês e `README.pt-BR.md` em português).

## Release

O corpo da release é montado pelo goreleaser: os destaques escritos à mão vêm
de [`.github/release-notes.md`](./.github/release-notes.md) e o changelog
gerado a partir dos commits entra logo abaixo. O fluxo é:

1. Reescreva `.github/release-notes.md` para a versão que vai sair (o arquivo
   sempre descreve a **próxima** release, em inglês).
2. Faça o merge dessa mudança na `main`.
3. Crie e empurre a tag: `git tag v0.3.0 && git push origin v0.3.0`.

O workflow de release carrega o arquivo na variável `RELEASE_HEADER`, que o
`release.header` do `.goreleaser.yaml` interpola. Nada precisa ser colado na
interface do GitHub. Como o changelog filtra `docs:`, `test:` e `chore:`, é nas
notas escritas à mão que essas mudanças aparecem, se merecerem menção.
