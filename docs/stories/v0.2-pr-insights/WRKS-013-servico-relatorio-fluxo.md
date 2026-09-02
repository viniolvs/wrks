# WRKS-013 — Serviço de relatório de fluxo

**Prioridade:** P0
**Milestone:** v0.2
**Bloqueada por:** WRKS-012, WRKS-008
**Bloqueia:** WRKS-014

## Objetivo

Orquestrar `report pr flow` usando apenas a leitura de PR já disponível.

## Escopo

- Reutilizar resolução de provider, usuário, repositório, período e paginação do relatório base.
- Consultar os conjuntos necessários para criação, fechamento e estado histórico.
- Montar DTO de fluxo com recortes por repositório, aging, WIP, distribuição e tendência.

## Critérios de aceite

- Serviço não escreve I/O nem calcula formatação.
- Não aumenta chamadas além das necessárias para obter PRs normalizados.
- Provider/capability ausente retorna erro contextualizado.

## Testes

- Fakes de registry, reader e clock para fluxo feliz, filtro por repositório, período vazio e tendência indisponível.

## Fora de escopo

CLI, JSON, reviews e tamanho.
