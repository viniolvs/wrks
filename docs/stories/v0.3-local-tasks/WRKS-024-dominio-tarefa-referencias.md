# WRKS-024 — Domínio de tarefa local e referências

**Prioridade:** P0
**Milestone:** v0.3
**Bloqueada por:** WRKS-010
**Bloqueia:** WRKS-025

## Objetivo

Definir o domínio de tarefas locais sem acoplamento a SQLite ou Cobra.

## Escopo

- Modelar tarefa com UUIDv7, título, descrição opcional, estado, prioridade opcional, projeto opcional, vencimento, criação, atualização e tombstone.
- Reutilizar estados normalizados `todo`, `in_progress` e `done`.
- Definir prioridades `low`, `medium` e `high`; ausência significa sem prioridade.
- Implementar parsing e resolução de `local:<uuid>` e prefixo curto, falhando em referência ausente ou ambígua.
- Converter `YYYY-MM-DD` de CLI em limite de data no timezone local e persistir instantes em UTC.

## Critérios de aceite

- Nenhum tipo de banco, provider ou CLI aparece no domínio.
- IDs globais não dependem de autoincremento.
- Prefixos ambíguos nunca escolhem tarefa silenciosamente.

## Testes

- Estados, prioridades, UUIDs, parsing de referência, ambiguidade, datas inválidas e conversão de timezone.

## Fora de escopo

SQLite, comandos, tags, notas e sincronização remota.
