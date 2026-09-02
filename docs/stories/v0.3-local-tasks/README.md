# Backlog v0.3 — Local Task Manager

Este milestone entrega tarefas locais offline-first no SQLite. O banco é
preparado para sincronização futura por change tracking, mas não há backend nem
comando `wrks sync` nesta versão.

| Ordem | Story | Prioridade | Bloqueada por | Entrega |
|---:|---|:---:|---|---|
| 24 | [Domínio de tarefa e referências](WRKS-024-dominio-tarefa-referencias.md) | P0 | WRKS-010 | Tipos locais, estados, prioridade, datas e IDs globais. |
| 25 | [SQLite e migrations](WRKS-025-sqlite-migrations.md) | P0 | WRKS-024 | Banco XDG e schema versionado. |
| 26 | [Repositório e change tracking](WRKS-026-repositorio-change-tracking.md) | P0 | WRKS-025 | CRUD transacional, tombstones e outbox. |
| 27 | [Serviço de tarefas locais](WRKS-027-servico-tarefas-locais.md) | P0 | WRKS-026 | Casos de uso independentes de CLI. |
| 28 | [CLI de criação e consulta](WRKS-028-cli-criacao-consulta.md) | P0 | WRKS-027 | `add`, `list` e `show`. |
| 29 | [CLI de gerenciamento](WRKS-029-cli-gerenciamento.md) | P0 | WRKS-028 | `edit`, `done` e `delete`. |
| 30 | [Gate de release v0.3](WRKS-030-gate-release-v03.md) | P0 | WRKS-029 | Documentação, regressão e hardening. |

## Regras do milestone

- O banco fica em `$XDG_DATA_HOME/wrks/wrks.db`, com fallback em `~/.local/share/wrks/wrks.db`.
- IDs são UUIDv7; a CLI aceita `local:<uuid>` ou prefixo curto não ambíguo.
- Due date aceita somente `YYYY-MM-DD` na CLI e é persistida em UTC.
- Exclusão é tombstone; uma mudança e seu registro no outbox são persistidos na mesma transação.
- Tags, notas, tarefas remotas, linguagem natural para datas e sync remoto ficam fora de v0.3.
