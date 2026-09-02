# WRKS-012 — Métricas de fluxo de Pull Requests

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-011, WRKS-007
**Bloqueia:** WRKS-013

## Objetivo

Calcular indicadores puros de fluxo a partir de Pull Requests normalizados.

## Escopo

- Agrupar criados, concluídos, abandonados e cycle time por repositório.
- Calcular aging dos PRs ativos no fim do período nas faixas 3, 7 e 14 dias.
- Calcular WIP diário, média e pico no intervalo.
- Distribuir cycle time em até 1, 3 e 7 dias, e acima de 7 dias.
- Comparar a última semana-calendário completa com a média das quatro anteriores.

## Critérios de aceite

- Sem cinco semanas completas, tendência é indisponível, não zero.
- Sem PRs ativos, aging e WIP retornam conjuntos vazios/zero coerentes.
- Semana inicia segunda-feira e limites de período continuam inclusivos.

## Testes

- Troca de mês/ano, timezone, repositórios múltiplos, períodos parciais e dados vazios.

## Fora de escopo

I/O, dados de review e enriquecimento Azure por PR.
