# WRKS-011 — Contratos de reporting v0.2

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-010
**Bloqueia:** WRKS-012, WRKS-015, WRKS-019

## Objetivo

Criar contratos normalizados e extensíveis para relatórios opt-in sem alterar o
contrato ou JSON de `wrks report pr`.

## Escopo

- Definir queries e DTOs independentes de CLI e Azure para fluxo, reviews e tamanho.
- Padronizar provider, sujeito, período, timezone, warnings e `schema_version` por relatório.
- Reservar comandos `wrks report pr flow`, `reviews` e `size`, todos com flags comuns de provider, usuário, repositório e período.

## Critérios de aceite

- O relatório base mantém saída e schema atuais.
- Nenhum DTO novo importa tipos HTTP Azure ou renderer.
- Warnings identificam capability indisponível sem inventar dados.

## Testes

- Compilação de contratos, serialização dos campos comuns e teste arquitetural de imports.

## Fora de escopo

Métricas, chamadas adicionais à API e renderização final.
