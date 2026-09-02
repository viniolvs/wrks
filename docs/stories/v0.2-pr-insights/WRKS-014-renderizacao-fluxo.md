# WRKS-014 — Renderização do relatório de fluxo

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-013, WRKS-009
**Bloqueia:** WRKS-023

## Objetivo

Expor `wrks report pr flow` em terminal e JSON automatizável.

## Escopo

- Herdar flags comuns de `report pr`, `--json`, `--output`, `--verbose` e `--debug`.
- Renderizar repositórios, aging, WIP, distribuição e tendência de forma progressiva.
- Serializar JSON puro, versionado e com ausência explícita de tendência indisponível.

## Critérios de aceite

- Diagnósticos ficam em stderr e JSON permanece exclusivo em stdout/arquivo.
- Terminal não apresenta seção enganosa quando não houver dados aplicáveis.

## Testes

- CLI, renderer texto, renderer JSON, arquivo atômico e warnings.

## Fora de escopo

Gráficos, TUI e alteração do output do relatório base.
