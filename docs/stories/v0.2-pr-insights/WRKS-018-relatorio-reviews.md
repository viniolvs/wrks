# WRKS-018 — Relatório de reviews

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-017, WRKS-011, WRKS-009
**Bloqueia:** WRKS-023

## Objetivo

Expor `wrks report pr reviews` com dados de colaboração e primeira interação.

## Escopo

- Orquestrar listagem de PRs como autor e reviewer para o sujeito consultado.
- Solicitar capabilities de review apenas neste comando e emitir warnings estruturados se indisponíveis.
- Renderizar terminal/JSON com participação por papel, votos, comentários, colaboradores únicos e primeira interação.

## Critérios de aceite

- `report pr` não passa a fazer chamadas adicionais de reviews.
- JSON preserva stdout puro e warnings são serializados sem expor dados sensíveis.
- O texto esclarece que indicadores não são score de produtividade ou qualidade.

## Testes

- Fakes de capabilities, warnings, saída JSON/texto, `--output` e cancelamento propagado.

## Fora de escopo

Comparação de time e alteração de reviews remotos.
