# WRKS-016 — Adapter Azure DevOps de reviews

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-015, WRKS-004, WRKS-006
**Bloqueia:** WRKS-017

## Objetivo

Implementar as capabilities de reviewers e threads no provider Azure DevOps.

## Escopo

- Consultar reviewers e threads de cada PR e mapear somente campos normalizados necessários.
- Paginar quando a API suportar paginação e preservar contexto/cancelamento.
- Enriquecer todos os PRs selecionados com concorrência baixa e limitada.
- Produzir erro/warning contextualizado por capability sem logar PAT, cabeçalhos ou payloads sensíveis.

## Critérios de aceite

- DTOs HTTP ficam em `internal/provider/azuredevops`.
- Dados de voto, autores e datas de comentários publicados são normalizados corretamente.
- Nenhuma goroutine fica pendente após cancelamento ou falha.

## Testes

- `httptest.Server` para 200, paginação, JSON inválido, 401/403, rate limit e cancelamento.
- Teste de limite de concorrência e de ausência de segredo em logs/erros.

## Fora de escopo

Renderização e cálculo de colaboração.
