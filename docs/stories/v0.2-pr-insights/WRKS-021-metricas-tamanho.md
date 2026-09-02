# WRKS-021 — Métricas de tamanho e correlação

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-020, WRKS-007
**Bloqueia:** WRKS-022

## Objetivo

Transformar commits e arquivos alterados em distribuição de tamanho e relação com cycle time.

## Escopo

- Classificar PRs em buckets de commits e arquivos alterados.
- Calcular cycle time médio/mediano por bucket para PRs concluídos no período.
- Exibir contagem por bucket para evitar conclusões a partir de amostras pequenas.

## Critérios de aceite

- PR ativo ou abandonado não entra na correlação de cycle time.
- Bucket sem PR concluído tem contagem e cycle time ausente, não zero.
- Métricas não interpretam tamanho como qualidade ou produtividade.

## Testes

- Limites de bucket, dados desordenados, PRs sem changes, conjuntos pequenos e dados vazios.

## Fora de escopo

Linhas alteradas, regressão estatística e gráficos.
