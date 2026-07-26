# Política de Segurança

## Versões suportadas

O skald ainda está antes da 1.0. Correções de segurança saem sempre no topo da
branch `main` e em um novo release — não há backport para versões anteriores.

| Versão | Suportada |
|--------|-----------|
| release mais recente | ✅ |
| anteriores | ❌ |

## Como reportar uma vulnerabilidade

**Não abra uma issue pública.**

Use o canal privado do GitHub: em
[Security → Report a vulnerability](https://github.com/carloslimasis/skald/security/advisories/new)
você abre um *advisory* que só os mantenedores enxergam.

Ajuda muito incluir:

- versão do skald (`skald version`), sistema operacional e arquitetura;
- passos para reproduzir, com um caso mínimo;
- o impacto que você enxerga.

Você recebe uma primeira resposta em até 7 dias. Se a vulnerabilidade for
confirmada, combinamos a divulgação junto com a correção, e o crédito é seu
(salvo se preferir anonimato).

## Modelo de ameaça

O skald é uma aplicação **local, monousuário**: os dados ficam em um SQLite
sob `$XDG_DATA_HOME/skald/`, não há servidor, autenticação nem rede em tempo de
execução. O que mais interessa neste contexto:

- execução de código a partir de dados controlados pelo usuário — arquivos de
  `import`, templates customizados de export, conteúdo Markdown renderizado;
- escrita de arquivos fora do caminho esperado (`export --output`, backups);
- injeção de SQL nas consultas do store, incluindo as expressões FTS5;
- exposição indevida do conteúdo do banco.

Fora de escopo: comprometimento da máquina do usuário por outros meios,
dependências sem impacto explorável aqui e o conteúdo que o próprio usuário
escolhe registrar.
