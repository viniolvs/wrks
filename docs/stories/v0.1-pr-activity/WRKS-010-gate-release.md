# WRKS-010 — Gate de release do WRKS-001

**Prioridade:** P0 — bloqueio de release
**Milestone:** v0.1
**Bloqueada por:** WRKS-001 a WRKS-009

## Objetivo

Validar o vertical slice como primeira entrega do `wrks`, documentando seu uso e impedindo regressões nas garantias arquiteturais e de segurança.

## Escopo

- Consolidar fixtures pequenas e legíveis para identities, repositórios e páginas de PRs.
- Criar teste de integração opcional, isolado por tag, usando variáveis de ambiente e sem execução padrão no CI.
- Documentar instalação, configuração Azure, escopo mínimo de PAT de leitura, exemplo, semântica das métricas, JSON, limitações e privacidade.
- Validar arquitetura: `metrics` não importa Azure e `report` não depende de DTOs HTTP.
- Executar formatação, testes e análise estática como gate de entrega.

## Critérios de aceite

- `go test ./...` e `go vet ./...` passam.
- A integração, quando habilitada, depende de `AZURE_DEVOPS_PAT`, organização e projeto de teste, e não roda por padrão.
- README afirma que os números são indicadores quantitativos, não score de produtividade ou qualidade.
- PAT não aparece em configuração, report, fixtures, logs, mensagens de erro ou documentação de exemplo.
- Todos os critérios de aceite da seção 101 da especificação estão cobertos por implementação, teste ou documentação verificável.

## Testes

- Auditoria de regressão dos cenários de todas as stories anteriores.
- Execução manual documentada com provider de teste e verificação de saída terminal/JSON.

## Fora de escopo

Novas capacidades de v0.2, publicação de release e automação de deploy.
