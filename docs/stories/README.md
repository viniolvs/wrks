# Backlog de stories do wrks

| Release | Objetivo | Stories |
|---|---|---|
| [v0.1 — PR Activity](v0.1-pr-activity/README.md) | Relatório base de atividade de Pull Requests Azure DevOps. | WRKS-001 a WRKS-010 |
| [v0.2 — PR Insights](v0.2-pr-insights/README.md) | Relatórios opt-in de fluxo, reviews e tamanho de Pull Requests. | WRKS-011 a WRKS-023 |
| [v0.3 — Local Tasks](v0.3-local-tasks/README.md) | Gerenciador offline de tarefas locais em SQLite, preparado para sync futuro. | WRKS-024 a WRKS-030 |

## Convenções transversais

- Domínio, métricas e reports não importam DTOs ou tipos HTTP do Azure DevOps.
- Segredos nunca são persistidos, serializados ou incluídos em logs, erros ou fixtures.
- Logs operacionais vão para `stderr`; JSON puro vai para `stdout` ou arquivo solicitado.
- Consultas remotas adicionais têm paginação, cancelamento, concorrência limitada e avisos explícitos para falhas parciais.
