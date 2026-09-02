# WRKS-025 — SQLite e migrations de tarefas locais

**Prioridade:** P0
**Milestone:** v0.3
**Bloqueada por:** WRKS-024
**Bloqueia:** WRKS-026

## Objetivo

Inicializar o banco SQLite local de maneira previsível, portátil e migrável.

## Escopo

- Usar `modernc.org/sqlite` para não exigir CGO na distribuição da CLI.
- Resolver caminho XDG de dados, criar diretório com permissões restritas e abrir o banco com pragmas adequados.
- Criar migrations transacionais e tabela de controle de versão.
- Criar tabela `tasks` com ID global, campos do domínio, `version`, timestamps UTC e `deleted_at`.
- Criar tabela `changes` para o outbox futuro, sem backend ou transporte remoto.

## Critérios de aceite

- Banco novo e banco já migrado chegam ao mesmo schema sem perda de dados.
- Falha em migration deixa o banco em estado consistente.
- O caminho do banco não conflita com a configuração de providers.

## Testes

- Banco temporário real para criação, reabertura, migration incremental, rollback e caminho XDG.

## Fora de escopo

CRUD, sync HTTP, criptografia de banco e backup.
