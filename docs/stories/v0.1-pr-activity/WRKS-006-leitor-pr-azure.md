# WRKS-006 — Leitor de Pull Requests Azure DevOps

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-002, WRKS-004, WRKS-005  
**Bloqueia:** WRKS-008

## Objetivo

Implementar `PullRequestReader` para Azure DevOps, listando PRs do projeto ou repositório e traduzindo-os integralmente para o domínio.

## Escopo

- Consultar endpoint de PRs por projeto; usar o endpoint de repositório somente quando o filtro o justificar.
- Traduzir filtros de autor, status, intervalo e campo temporal para a API Azure.
- Paginar até obter o conjunto completo e mapear DTOs para `domain.PullRequest`.
- Encapsular modelos, mapper e endpoints dentro de `internal/provider/azuredevops`.

## Critérios de aceite

- A implementação satisfaz `PullRequestReader` e retorna apenas modelos normalizados.
- Título, referência, autor, repositório, URL, status, criação e fechamento são preservados corretamente.
- Nenhum tipo HTTP Azure escapa para `domain`, `metrics`, `report` ou `ui`.

## Testes

- `httptest` e fixtures pequenas para query/filtros, uma e múltiplas páginas, status, timestamps e `closedDate` ausente.
- Teste de conformidade de interface e testes de mapper isolados.

## Fora de escopo

Commits, reviewers, threads, iterations, comparação de time e concorrência por PR.
