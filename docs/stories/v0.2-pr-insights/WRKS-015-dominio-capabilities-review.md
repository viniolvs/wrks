# WRKS-015 — Domínio e capabilities de review

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-011, WRKS-002
**Bloqueia:** WRKS-016

## Objetivo

Modelar dados de review sem acoplar o domínio a votes, DTOs ou endpoints Azure.

## Escopo

- Definir reviewer, voto normalizado e thread/comentário publicado com autor e timestamp.
- Criar capabilities opcionais para listar reviewers e threads por Pull Request.
- Definir interação de review como voto não neutro ou comentário publicado por pessoa diferente do autor do PR.

## Critérios de aceite

- Provider sem capability continua compatível com o relatório base.
- Tipos normalizados distinguem solicitação de review, voto e comentário.
- Métricas futuras podem obter primeira interação sem DTO Azure.

## Testes

- Construção de tipos, invariantes temporais e fakes das capabilities.

## Fora de escopo

Adapter Azure, cálculo de métricas e comandos CLI.
