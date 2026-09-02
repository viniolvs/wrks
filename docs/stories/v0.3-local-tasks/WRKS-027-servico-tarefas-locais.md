# WRKS-027 — Serviço de tarefas locais

**Prioridade:** P0
**Milestone:** v0.3
**Bloqueada por:** WRKS-026
**Bloqueia:** WRKS-028

## Objetivo

Oferecer casos de uso de tarefas locais independentes de SQLite e interface.

## Escopo

- Definir inputs e resultados para criar, listar, mostrar, editar, concluir e excluir tarefas.
- Validar título não vazio, prioridade, data ISO, combinações de flags de limpeza e referências locais.
- Definir ordenação de lista: vencimento ascendente com nulos ao fim, prioridade alta primeiro e criação mais recente como desempate.
- Listar somente tarefas não concluídas e não removidas por padrão; `--all` inclui concluídas.

## Critérios de aceite

- Serviço não conhece Cobra, SQL, JSON nem paths XDG.
- Erros de validação e `not found` são distinguíveis para a CLI.
- Operações de escrita passam por um único contrato transacional de repositório.

## Testes

- Repositório fake para regras de negócio, filtros, ordenação, validação e propagação de erros.

## Fora de escopo

Renderização, sync e agregação com providers remotos.
