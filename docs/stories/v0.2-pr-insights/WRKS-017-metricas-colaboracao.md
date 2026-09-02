# WRKS-017 — Métricas de colaboração e primeira interação

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-016
**Bloqueia:** WRKS-018

## Objetivo

Calcular participação em review sem converter colaboração em score individual.

## Escopo

- Contar PRs revisados, solicitações recebidas, aprovações, rejeições e comentários publicados.
- Contar autores/revisores únicos com interação no período.
- Calcular primeira interação como o primeiro comentário publicado por pessoa diferente do autor do PR.
- Separar participação como autor da participação como reviewer.

## Critérios de aceite

- Voto neutro ou mera solicitação não é contado como interação.
- PR sem comentário de outra pessoa não contribui para o tempo de primeira interação.
- Métricas vazias são representadas como ausência/zero coerente, sem médias fictícias.

## Testes

- Votos positivos/negativos/neutros, comentários de autor, múltiplos revisores, dados fora do período e datasets vazios.

## Fora de escopo

Avaliação de qualidade de comentários, ranking de pessoas e CLI.
