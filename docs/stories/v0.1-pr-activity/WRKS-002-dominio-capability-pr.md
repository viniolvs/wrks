# WRKS-002 — Domínio e capability de Pull Requests

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-001  
**Bloqueia:** WRKS-003, WRKS-004, WRKS-006 e WRKS-007

## Objetivo

Definir contratos normalizados para Pull Requests, reutilizáveis por futuros providers, sem importar Azure DevOps.

## Escopo

- Modelar `PullRequest`, `PullRequestRef`, `Identity`, `RepositoryRef` e status normalizado.
- Definir `PullRequestFilter`, seu campo temporal (`created`/`closed`) e a capability `PullRequestReader`.
- Fixar invariantes mínimos de mapeamento: `ClosedAt` é opcional e referências carregam provider, repositório e ID.

## Critérios de aceite

- O contrato permite listar PRs por autor, repositório, status e intervalo temporal sem expor query strings Azure.
- Os tipos de domínio e capability não importam nem mencionam DTOs Azure.
- Um provider GitHub hipotético pode implementar a mesma capability sem alterar métricas ou report.

## Testes

- Testes de construção/invariantes dos tipos e de valores de status/filtro.
- Checagem de compilação que garanta a conformidade futura de implementações com `PullRequestReader`.

## Fora de escopo

Persistência, renderização e endpoints remotos.
