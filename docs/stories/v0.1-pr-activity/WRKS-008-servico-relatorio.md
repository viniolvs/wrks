# WRKS-008 — Serviço de relatório de PRs

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-003, WRKS-005, WRKS-006, WRKS-007  
**Bloqueia:** WRKS-009

## Objetivo

Orquestrar configuração, provider e métricas em um DTO de relatório que não conheça Cobra, terminal ou JSON Azure.

## Escopo

- Definir query e resultado do relatório, incluindo provider, sujeito, período/timezone, summary, cycle time e série semanal.
- Resolver provider e capability, usuário e repositório opcionais.
- Fazer as consultas necessárias para preservar a semântica de criados, fechados e ativos no fim do período.
- Usar `Clock` injetável para o default de `--to` e produzir warnings somente para capacidades parciais futuras.

## Critérios de aceite

- O serviço recebe query válida e retorna um relatório completo sem formatar strings nem escrever I/O.
- Provider inexistente ou sem capability produz erro contextualizado.
- A estratégia de consulta não confunde data de criação com data de fechamento e não depende de tipos Azure.

## Testes

- Fakes de registry/reader/clock para fluxo feliz, provider ausente, capability indisponível, `to` omitido e dados vazios.
- Testes que validem que o DTO contém os valores de WRKS-007 sem arredondamentos de apresentação.

## Fora de escopo

Renderização, persistência, `--team` e enriquecimento por endpoint adicional.
