# WRKS-007 — Métricas de Pull Requests

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-002  
**Bloqueia:** WRKS-008

## Objetivo

Construir funções puras que transformam PRs normalizados em indicadores quantitativos reproduzíveis.

## Escopo

- Aplicar a semântica inclusiva de criados, concluídos e abandonados no período.
- Calcular PRs ativos no fim histórico do período, sem depender do status atual.
- Calcular throughput por semana usando `duration_days / 7.0`.
- Calcular cycle time de PRs concluídos, incluindo média, mediana, P75 e P90 pela convenção nearest-rank.
- Agrupar atividade semanal a partir de segunda-feira, preencher semanas vazias e usar a timezone informada.

## Critérios de aceite

- Ausência de cycle time é representada como ausência de dado, nunca como duração zero.
- PR criado antes de `from` e fechado dentro do período é contado como concluído, não criado.
- PR fechado após `to` ou ainda aberto pode ser ativo no fim do período histórico.

## Testes

- Média, mediana par/ímpar, percentis, slice vazio, um valor e entradas não ordenadas.
- Limites inclusivos, abandonado, ativo histórico, semanas parciais/vazias, transição de mês/ano e timezone.

## Fora de escopo

Score de produtividade, comparação entre pessoas e métricas de review/retrabalho.
