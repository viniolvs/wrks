# Backlog — WRKS-001: Azure DevOps Pull Request Activity Report

Este backlog transforma a especificação `docs/adr/1787851238_spec.md` em entregas pequenas, incrementais e testáveis. O marco é a primeira versão funcional de `wrks report pr`; tarefas locais, SQLite, sync, GitHub, TUI e métricas enriquecidas são posteriores.

## Ordem de implementação

| Ordem | Story | Prioridade | Bloqueada por | Entrega |
|---:|---|:---:|---|---|
| 1 | [WRKS-001 — Bootstrap da CLI](WRKS-001-bootstrap-cli.md) | P0 | — | Executável Go e comandos de ajuda. |
| 2 | [WRKS-002 — Domínio e capability de PR](WRKS-002-dominio-capability-pr.md) | P0 | WRKS-001 | Contratos normalizados, independentes do Azure. |
| 3 | [WRKS-003 — Configuração e registry](WRKS-003-configuracao-registry.md) | P0 | WRKS-001, WRKS-002 | Provider configurado e PAT lido do ambiente. |
| 4 | [WRKS-004 — Cliente HTTP Azure DevOps](WRKS-004-cliente-http-azure.md) | P0 | WRKS-002, WRKS-003 | Transporte autenticado, erros e paginação. |
| 5 | [WRKS-005 — Resolução de identidade e repositório](WRKS-005-resolucao-identidade-repositorio.md) | P0 | WRKS-004 | Filtros humanos convertidos em IDs Azure sem ambiguidade. |
| 6 | [WRKS-006 — Leitor de Pull Requests Azure](WRKS-006-leitor-pr-azure.md) | P0 | WRKS-002, WRKS-004, WRKS-005 | PRs normalizados e paginados. |
| 7 | [WRKS-007 — Métricas de Pull Requests](WRKS-007-metricas-pr.md) | P0 | WRKS-002 | Cálculos puros de período, duração e semanas. |
| 8 | [WRKS-008 — Serviço de relatório](WRKS-008-servico-relatorio.md) | P0 | WRKS-003, WRKS-005–007 | DTO completo e independente da interface. |
| 9 | [WRKS-009 — Comando e renderização](WRKS-009-comando-renderizacao.md) | P0 | WRKS-001, WRKS-008 | `wrks report pr` em terminal, JSON e arquivo. |
| 10 | [WRKS-010 — Gate de release](WRKS-010-gate-release.md) | P0 | WRKS-001–009 | Documentação, regressão e critérios de aceite do milestone. |

Todas são P0 porque compõem o primeiro vertical slice publicável. A WRKS-010 é o bloqueio de release: as demais podem estar concluídas, mas o milestone não é entregue sem ela.

## Convenções transversais

- PRs, métricas e reports não importam DTOs ou tipos HTTP do Azure DevOps.
- Segredos nunca são persistidos, serializados ou incluídos em logs/erros.
- Logs operacionais vão para `stderr`; JSON puro vai para `stdout` ou para o arquivo solicitado.
- A API Azure é consultada somente para dados utilizados na v0.1; commits, reviews, threads, iterations e `--team` ficam fora deste backlog.
