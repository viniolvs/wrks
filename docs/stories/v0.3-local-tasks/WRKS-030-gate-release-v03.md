# WRKS-030 — Gate de release v0.3

**Prioridade:** P0 — bloqueio de release
**Milestone:** v0.3
**Bloqueada por:** WRKS-029

## Objetivo

Validar o Local Task Manager como entrega offline segura e preparada para sync futuro.

## Escopo

- Documentar instalação, localização XDG do banco, comandos, formato de data, prioridades, tombstones e limitações.
- Documentar que o outbox local ainda não transmite dados: `wrks sync` não existe neste milestone.
- Auditar que dados de providers, credenciais e cache não entram em `tasks` ou `changes`.
- Executar formatação, testes SQLite reais, análise estática e workflow de CI.

## Critérios de aceite

- `go test ./...` e `go vet ./...` passam.
- Migrations e alterações de tarefa são transacionais e recuperáveis após falha.
- README explica que sync futuro troca mudanças por entidade; não sincroniza o arquivo SQLite.
- Nenhum comando local exige rede ou configuração de provider.

## Testes

- Auditoria de regressão das stories WRKS-024 a WRKS-029 e execução manual em diretório XDG temporário.

## Fora de escopo

Servidor de sync, autenticação de conta, cursor, push/pull, conflitos e backups remotos.
