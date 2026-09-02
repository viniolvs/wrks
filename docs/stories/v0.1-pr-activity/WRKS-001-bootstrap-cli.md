# WRKS-001 — Bootstrap da CLI

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueia:** WRKS-002, WRKS-003 e WRKS-009

## Objetivo

Criar a fundação executável do projeto Go e a árvore inicial de comandos Cobra, sem implementar regras de relatório.

## Escopo

- Inicializar o módulo Go e o binário `wrks`.
- Implementar `wrks --help`, `wrks --version`, `wrks report --help` e `wrks report pr --help`.
- Estabelecer o composition root para receber dependências nas stories posteriores.

## Critérios de aceite

- O projeto compila e `wrks --version` escreve uma versão sem erro.
- A ajuda descreve `report pr` sem exigir configuração ou acesso de rede.
- Comando/flags ainda não implementados retornam erro de uso coerente, não panic.

## Testes

- Testes do comando raiz e das árvores de ajuda.
- `go test ./...` e `go vet ./...` passam neste estágio.

## Fora de escopo

Configuração, autenticação, chamadas Azure e cálculo de métricas.
