# WRKS-026 — Repositório local e change tracking

**Prioridade:** P0
**Milestone:** v0.3
**Bloqueada por:** WRKS-025
**Bloqueia:** WRKS-027

## Objetivo

Persistir tarefas e seu histórico de mudanças de forma atômica, preparando sync futuro.

## Escopo

- Implementar criação, leitura, listagem, atualização de estado/campos e soft-delete.
- Aplicar filtro de tombstones por padrão e permitir consultas internas que os incluam.
- Incrementar `version` da tarefa por mutação local.
- Inserir em `changes` uma operação `upsert` ou `delete` na mesma transação de cada mutação.
- Armazenar `mutation_id` idempotente, tipo de entidade, ID, versão local e payload serializado no outbox.

## Critérios de aceite

- Não existe tarefa alterada sem change correspondente, nem change sem a alteração confirmada.
- Delete não remove a linha física.
- Referência curta é resolvida de forma determinística antes da mutação.

## Testes

- Transações, rollback, concorrência, listagem sem tombstones, delete, reabertura do banco e registros de change.

## Fora de escopo

Push/pull, cursor, dispositivos, conflitos e limpeza de tombstones.
