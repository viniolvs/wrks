# WRKS-004 — Cliente HTTP Azure DevOps

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-002, WRKS-003  
**Bloqueia:** WRKS-005 e WRKS-006

## Objetivo

Fornecer transporte Azure DevOps autenticado, cancelável e testável, mantendo detalhes HTTP dentro do adapter.

## Escopo

- Implementar base URL, API 7.1, Basic Auth via PAT, timeout, `User-Agent` e propagação de `context.Context` com `net/http`.
- Traduzir respostas não-2xx em erros com provider/operação/status, distinguindo autenticação e indisponibilidade.
- Implementar paginação comum para `$skip`/`$top` e `continuationToken`, sem paralelismo.
- Garantir que logs debug nunca incluam headers de autorização nem segredo.

## Critérios de aceite

- Requests autenticados e cancelados respeitam contexto e timeout.
- Erros 401/403, 404, 429, 5xx e JSON inválido são distinguíveis e contextualizados.
- Paginação devolve todas as páginas, interrompe em resposta vazia/sem token e falha corretamente na página com erro.

## Testes

- `httptest.Server` para request, autenticação, status HTTP, JSON inválido, timeout/cancelamento e paginação de uma/múltiplas páginas.

## Fora de escopo

Abstração HTTP genérica para múltiplos providers ou chamadas de detalhes de PR.
