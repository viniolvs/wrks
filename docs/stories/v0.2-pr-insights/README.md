# Backlog v0.2 — Pull Request Insights

Este milestone amplia o relatório base sem mudar `wrks report pr`. As análises
opt-in são agrupadas em `flow`, `reviews` e `size`.

| Ordem | Story | Prioridade | Bloqueada por | Entrega |
|---:|---|:---:|---|---|
| 11 | [Contratos de reporting v0.2](WRKS-011-contratos-reporting-v02.md) | P0 | WRKS-010 | Base comum para novos relatórios. |
| 12 | [Métricas de fluxo](WRKS-012-metricas-fluxo.md) | P0 | WRKS-011 | Repositório, aging, WIP, distribuição e tendência. |
| 13 | [Serviço de relatório de fluxo](WRKS-013-servico-relatorio-fluxo.md) | P0 | WRKS-012 | Orquestração de `report pr flow`. |
| 14 | [Renderização de fluxo](WRKS-014-renderizacao-fluxo.md) | P0 | WRKS-013 | CLI, terminal e JSON de fluxo. |
| 15 | [Domínio e capabilities de review](WRKS-015-dominio-capabilities-review.md) | P0 | WRKS-011 | Contratos normalizados de review/thread. |
| 16 | [Adapter Azure de reviews](WRKS-016-adapter-azure-reviews.md) | P0 | WRKS-015 | Dados Azure paginados e normalizados. |
| 17 | [Métricas de colaboração](WRKS-017-metricas-colaboracao.md) | P0 | WRKS-016 | Participação, interação e primeira revisão. |
| 18 | [Relatório de reviews](WRKS-018-relatorio-reviews.md) | P0 | WRKS-017 | `report pr reviews`. |
| 19 | [Domínio e capability de tamanho](WRKS-019-dominio-capability-tamanho.md) | P0 | WRKS-011 | Contratos de commits e arquivos. |
| 20 | [Adapter Azure de tamanho](WRKS-020-adapter-azure-tamanho.md) | P0 | WRKS-019 | Commits e alterações de arquivo por PR. |
| 21 | [Métricas de tamanho](WRKS-021-metricas-tamanho.md) | P0 | WRKS-020 | Buckets e correlação com cycle time. |
| 22 | [Relatório de tamanho](WRKS-022-relatorio-tamanho.md) | P0 | WRKS-021 | `report pr size`. |
| 23 | [Gate de release v0.2](WRKS-023-gate-release-v02.md) | P0 | WRKS-014, WRKS-018, WRKS-022 | Hardening e documentação. |

## Regras do milestone

- Relatórios adicionais são opt-in e mantêm `report pr` atual rápido e compatível.
- Enriquecimento remoto cobre todos os PRs no período com concorrência limitada e cancelamento.
- Falha em capability opcional produz warning estruturado; não produz estatísticas silenciosamente parciais.
- Indicadores descrevem fluxo e colaboração; não são score de produtividade ou qualidade individual.
