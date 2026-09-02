# WRKS-020 — Adapter Azure DevOps de tamanho

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-019, WRKS-004, WRKS-006
**Bloqueia:** WRKS-021

## Objetivo

Ler commits e alterações de arquivo dos Pull Requests Azure selecionados.

## Escopo

- Consultar commits e changes de iterations, com paginação quando disponível.
- Deduplicar arquivos alterados no mesmo PR e normalizar identificadores/paths necessários.
- Processar todos os PRs da query com concorrência baixa, cancelamento e propagação de rate limit.

## Critérios de aceite

- Contagens de commits e arquivos são estáveis mesmo com múltiplas iterations.
- Falha de uma consulta não retorna relatório parcialmente completo sem warning explícito.
- Adapter não busca conteúdo de diff nem calcula linhas modificadas.

## Testes

- `httptest.Server` para paginação, deduplicação, campos desconhecidos, falhas HTTP e cancelamento.

## Fora de escopo

Métricas, renderização e análise textual de diffs.
