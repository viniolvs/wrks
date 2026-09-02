# WRKS-022 — Relatório de tamanho

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-021, WRKS-011, WRKS-009
**Bloqueia:** WRKS-023

## Objetivo

Expor `wrks report pr size` com distribuição de tamanho e cycle time por bucket.

## Escopo

- Orquestrar capabilities de commits/alterações somente para este comando.
- Renderizar terminal e JSON com buckets, contagens e ciclo por tamanho.
- Indicar explicitamente que tamanho usa commits e arquivos, não linhas modificadas.

## Critérios de aceite

- O relatório base não realiza consultas extras de tamanho.
- JSON, arquivo atômico, stderr e exit codes seguem as convenções de v0.1.
- Campos de cycle time ausentes permanecem ausentes no JSON.

## Testes

- CLI, fakes de capability, output texto/JSON, warnings e cancelamento.

## Fora de escopo

Diff, linhas adicionadas/removidas e mudança do comando base.
