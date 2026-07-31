skald now speaks two languages, and the categories are yours to shape.

## Highlights

### 🌍 Bilingual interface

Every string skald shows you — command help, flag descriptions, CLI output,
error messages and the whole TUI — now comes from a message catalog rather than
being hardcoded. skald picks the language up from your locale (`LANGUAGE`,
`LC_ALL`, `LC_MESSAGES`, `LANG`) and falls back to English.

```sh
skald --lang pt-BR list      # override the interface language
LANG=pt_BR.UTF-8 skald       # or let the environment decide
```

The exported document carries its **own** language, so you can read English and
hand your manager a document in Portuguese:

```sh
skald export --lang pt-BR -o brag.md
```

Dates, plurals and period headings all follow the document, not the interface.

### 🏷️ User-managed categories

Categories are no longer fixed. Create, rename and remove them, each with its
own aliases:

```sh
skald category list
skald category add open-source --label "Open Source" --alias oss
skald category rename delivery shipping --label "Shipping"
skald category rm learning --reassign open-source
```

Renaming cascades to existing entries; removing a category that still holds
entries requires `--reassign` to say who absorbs them. Built-in category labels
follow your interface language until you rename them — after that your wording
is kept verbatim. Slugs accept either language (`-c delivery` or `-c entrega`).

### ⌨️ A friendlier terminal

- `skald add` with no flags opens an interactive form.
- The `list`/`search` table now fits your terminal, truncating long titles
  instead of wrapping; piped output keeps the full data for scripts.
- `stats --json` for scripting, and a next-step hint on an empty list.
- In the TUI's export preview, `s` writes the document to
  `~/skald-export-<date>.md`.
- `ctrl+c` always quits the TUI, including from inside the delete modal.
- Errors are clearer: an invalid category now lists the accepted values.

## Fixes

- The CI lint job had been failing on every push since the workflows landed —
  the action installed golangci-lint v1 against a v2 config and a Go 1.25
  target. It runs green now.
- The full help (`?`) no longer overflows the terminal, and a stale status
  message can no longer wipe a newer one.

## Under the hood

- Built with **Go 1.26.5**; the module now requires it. Building from source
  needs Go 1.26.5 or newer (or a toolchain download, which is the default).
- Dependencies: `modernc.org/sqlite` 1.54.0 (SQLite 3.53.3),
  `golang.org/x/term` 0.45.0, plus the GitHub Actions used by CI and release.
- Backups are now a document (`version: 2`) that bundles your categories
  alongside the entries. Older bare-array backups still import unchanged.
- Two schema migrations are applied automatically on first run; existing
  databases keep working without any action.
- The repository gained CONTRIBUTING, SECURITY, a code of conduct, issue forms
  and Dependabot, plus bilingual READMEs with recorded demos.

## Install

```sh
go install github.com/carloslimasis/skald/cmd/skald@v0.3.0
```

Or grab a binary below — the archives bundle shell completions for bash, zsh
and fish. A container image is published to `ghcr.io/carloslimasis/skald`.
