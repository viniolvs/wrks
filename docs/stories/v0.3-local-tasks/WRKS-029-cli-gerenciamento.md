# WRKS-029 — CLI de gerenciamento de tarefas

**Prioridade:** P0
**Milestone:** v0.3
**Bloqueada por:** WRKS-028
**Bloqueia:** WRKS-030

## Objetivo

Completar o ciclo de gerenciamento de uma tarefa local.

## Escopo

- Implementar `wrks edit`, `wrks done` e `wrks delete` para referências `local:<ref>`.
- `edit` aceita os campos de `add` e flags mutuamente exclusivas `--clear-description`, `--clear-project`, `--clear-priority` e `--clear-due`.
- `done` altera somente o estado para `done`; `edit --state` permite voltar para `todo` ou `in_progress`.
- `delete` cria tombstone e confirma a referência removida sem mostrar dados apagados.

## Critérios de aceite

- Operações remotas ou prefixos ambíguos não são aceitos.
- Uma tarefa removida deixa de aparecer em `list`, inclusive com `--all`.
- Cada mutação produz exatamente um registro no outbox.

## Testes

- CLI e serviço para edição parcial, flags incompatíveis, done, delete, reabertura de estado, not found e ambiguidade.

## Fora de escopo

Restaurar tombstone, tags, notas, sync e conflitos.
