# WRKS-023 — Gate de release v0.2

**Prioridade:** P0 — bloqueio de release
**Milestone:** v0.2
**Bloqueada por:** WRKS-014, WRKS-018, WRKS-022

## Objetivo

Validar os três relatórios de insights e impedir regressões de privacidade, arquitetura e desempenho.

## Escopo

- Documentar comandos, semântica, limites, scopes Azure e aviso contra score individual.
- Consolidar fixtures pequenas para reviews, threads, commits e changes.
- Estender integração opcional por tag sem rodá-la no CI padrão.
- Validar imports, paginação, cancelamento, limite de concorrência e ausência de PAT em logs/erros.
- Executar formatação, testes e análise estática no workflow de validação.

## Critérios de aceite

- `go test ./...` e `go vet ./...` passam.
- `report pr`, `flow`, `reviews` e `size` preservam JSON puro e diagnóstico seguro.
- Nenhuma métrica parcial é apresentada como completa sem warning.
- README descreve que indicadores são de fluxo/colaboração, não produtividade ou qualidade.

## Testes

- Auditoria dos cenários de todas as stories v0.2 e execução manual documentada com provider de teste.

## Fora de escopo

Publicação de release, deploy, gráficos, comparação de time e novos providers.
