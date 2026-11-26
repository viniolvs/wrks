# wrks

`wrks` é uma CLI experimental para consultar e organizar trabalho vindo de
fontes diferentes. Hoje ela gera relatórios quantitativos de Pull Requests e
consulta work items atribuídos no Azure DevOps; a visão de longo prazo inclui
uma camada pessoal de trabalho, independente das fontes remotas.

## Instalação

É necessário Go 1.26 ou superior.

```bash
go install github.com/viniolvs/wrks/cmd/wrks@latest
wrks --version
```

Para desenvolver a partir deste repositório, use `go run ./cmd/wrks --help`.

## Configuração do Azure DevOps

Crie `$XDG_CONFIG_HOME/wrks/config.yaml`. Quando `XDG_CONFIG_HOME` não estiver
definida, o caminho é `~/.config/wrks/config.yaml`.

```yaml
version: 1

providers:
  - id: azure-work
    type: azure-devops
    organization: company
    project: backend
    user: usuario@empresa.com
    auth:
      token_env: AZURE_DEVOPS_PAT
```

O arquivo guarda apenas o nome da variável de ambiente. Defina o valor do PAT
fora dele, por exemplo `export AZURE_DEVOPS_PAT='<token>'`. Para este uso
somente leitura, conceda ao PAT apenas os escopos **Code (Read)**,
**Identity (Read)** e **Work Items (Read)** necessários ao projeto. Eles leem
Pull Requests/repositórios, resolvem o usuário configurado e consultam work
items. Não use nem compartilhe um token com permissões de escrita.

Confira os providers configurados com:

```bash
wrks provider list
```

## Relatório de Pull Requests

```bash
wrks report pr --provider azure-work --from 2026-06-22 --to 2026-08-27
wrks report pr --provider azure-work --from 2026-06-22 --json
wrks report pr --provider azure-work --from 2026-06-22 --output report.txt
```

`--from` é obrigatório. `--to` é hoje quando omitido. As datas usam o fuso
horário local, incluem o dia inicial e o final, e são convertidas para o início
e o fim precisos desses dias. `--user` substitui o usuário do provider e
`--repository` limita a consulta a um repositório.

Com `--json`, a saída é JSON puro com `schema_version: 1`; durações são
expressas em segundos. Com `--output`, o conteúdo é gravado de forma atômica.

## Work items do Azure DevOps

Liste os work items atribuídos ao usuário configurado no projeto do provider:

```bash
wrks work list --provider azure-work
wrks work list -p azure-work --type Task --type Bug --state "Active" --state "PR Aberta"
wrks w list --provider azure-work --all --json
wrks work show azure-work:4821
wrks w open azure-work:4821
```

`work` e `w` são formas equivalentes. `--provider` também aceita `-p`. Os
filtros `--type` e `--state` podem ser repetidos; valores no mesmo filtro são
combinados com OR, e tipo com estado usa AND. Um filtro explícito de estado
inclui os itens correspondentes mesmo quando concluídos. Sem `--state`, a
listagem oculta estados normalmente concluídos; `--all` os inclui. `show` exibe
os detalhes e a URL do item. `open` tenta abrir essa URL no navegador e a
imprime caso não consiga.

## Semântica das métricas

- **Criados, concluídos e abandonados no período** usam, respectivamente, a
  data de criação ou de encerramento dentro do intervalo.
- **Ativos no fim do período** são PRs criados até o fim do intervalo que ainda
  estavam ativos naquele instante.
- **Criados/concluídos por semana** dividem os eventos entre semanas iniciadas
  na segunda-feira, incluindo semanas sem atividade.
- **Cycle time** é o tempo entre criação e conclusão para PRs concluídos no
  período; inclui média, mediana, P75 e P90. Ele não é exibido quando não há
  PRs concluídos aplicáveis.

Os números são indicadores quantitativos de atividade. Volume de PRs, cycle
time e métricas de review não equivalem, isoladamente, à qualidade ou à
produtividade de uma pessoa.

## Limitações e privacidade

Esta versão suporta Azure DevOps para relatórios de Pull Requests e consulta de
work items atribuídos. Não há escrita de work items, comparação de time,
persistência local, sincronização, GitHub ou cache. O
comando consulta a API remota durante a execução; não armazene tokens em YAML,
relatórios, fixtures, logs ou tickets. Revogue o PAT imediatamente se ele for
exposto.

## Validação e contribuição

Antes de enviar mudanças, execute:

```bash
gofmt -w $(git ls-files '*.go')
go test ./...
go vet ./...
```

O teste de integração é intencionalmente separado da suíte padrão. Ele requer
um projeto de teste Azure DevOps e as variáveis abaixo; `WRKS_TEST_AZURE_USER`
deve ser uma identidade resolvível naquele projeto.

```bash
export AZURE_DEVOPS_PAT='<token>'
export WRKS_TEST_AZURE_ORG='company'
export WRKS_TEST_AZURE_PROJECT='backend'
export WRKS_TEST_AZURE_USER='usuario@empresa.com'
go test -tags=integration ./cmd/wrks
```

O teste gera um relatório para os últimos sete dias e pode retornar métricas
vazias. Ele não é executado pelo CI.
