# WRKS-028 — CLI de criação e consulta de tarefas

**Prioridade:** P0
**Milestone:** v0.3
**Bloqueada por:** WRKS-027
**Bloqueia:** WRKS-029

## Objetivo

Expor o fluxo diário de adicionar e consultar tarefas locais.

## Escopo

- Implementar `wrks add`, `wrks list` e `wrks show local:<ref>`.
- Em `add`, aceitar título posicional e flags `--description`, `--project`, `--priority` e `--due YYYY-MM-DD`.
- Em `list`, aceitar `--all`, `--state`, `--project` e `--json`.
- Exibir tabela humana com referência, estado, prioridade, vencimento, projeto e título; `show` exibe todos os campos.
- Definir envelope JSON com `schema_version: 1` para lista e item individual.

## Critérios de aceite

- `add` retorna a referência criada sem expor dados internos do banco.
- JSON permanece puro em stdout; logs e erros usam stderr.
- Flags inválidas, datas inválidas e referências remotas recebem erro de uso.

## Testes

- CLI com serviço fake para flags, tabela, JSON, filtro e referências inexistentes/ambíguas.

## Fora de escopo

Edição, conclusão, exclusão e visualização unificada.
