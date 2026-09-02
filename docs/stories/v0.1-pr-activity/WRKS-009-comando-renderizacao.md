# WRKS-009 — Comando e renderização do relatório

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-001, WRKS-008  
**Bloqueia:** WRKS-010

## Objetivo

Expor o primeiro fluxo funcional ao usuário: `wrks report pr`, com saída humana, JSON automatizável e gravação segura em arquivo.

## Escopo

- Implementar flags `--provider`, `--user`, `--repository`, `--from`, `--to`, `--json`, `--output`, `--verbose` e `--debug`.
- Validar `YYYY-MM-DD`, `--from` obrigatório e `from <= to`; interpretar limites na timezone do relatório.
- Renderizar resumo, throughput, cycle time e atividade semanal no terminal sem depender de cores.
- Serializar JSON com `schema_version: 1`, campos de duração em segundos e timezone explícita.
- Gravar `--output` atomicamente; com `--json --output`, não misturar confirmação no arquivo nem JSON/log em stdout.

## Critérios de aceite

- O exemplo `wrks report pr --provider azure-work --from 2026-06-22 --to 2026-08-27` executa o fluxo completo.
- `--json` escreve apenas JSON válido em stdout; logs vão para stderr.
- Flags/datas inválidas retornam erro de uso; falhas de autenticação e provider indisponível recebem exit codes distintos.
- Sem dados de cycle time, a saída humana exibe ausência de dados e JSON não inventa zero.

## Testes

- Testes de CLI para validação, default de `--to`, stdout/stderr, JSON, arquivo de saída e erros mapeados a exit codes.
- Snapshot/assertions estruturadas do renderer terminal, incluindo atividade semanal vazia.

## Fora de escopo

`--team`, cores obrigatórias, gráficos, TUI e formatos além de texto/JSON.
