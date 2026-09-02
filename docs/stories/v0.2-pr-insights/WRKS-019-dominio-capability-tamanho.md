# WRKS-019 — Domínio e capability de tamanho de PR

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-011, WRKS-002
**Bloqueia:** WRKS-020

## Objetivo

Criar contratos normalizados para medir tamanho por commits e arquivos alterados.

## Escopo

- Definir referências normalizadas de commit e alteração de arquivo por Pull Request.
- Criar capabilities opcionais para listar commits e alterações de arquivo/iteration.
- Declarar tamanho v0.2 como proxy por commits e arquivos; não inferir linhas alteradas.

## Critérios de aceite

- Nenhum tipo HTTP ou enum Azure atravessa para domínio, métricas ou report.
- PR sem commits/alterações retorna coleção vazia válida.

## Testes

- Tipos normalizados, referências e fakes de capabilities.

## Fora de escopo

Diff de conteúdo, linhas adicionadas/removidas e cálculo de tamanho.
