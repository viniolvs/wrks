# WRKS-003 — Configuração, credenciais e registry de providers

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-001, WRKS-002  
**Bloqueia:** WRKS-004 e WRKS-008

## Objetivo

Carregar um provider Azure DevOps configurado por ID e construir seu adapter sem gravar segredos no arquivo de configuração.

## Escopo

- Ler `config.yaml` em `$XDG_CONFIG_HOME/wrks/config.yaml`, com fallback `~/.config/wrks/config.yaml`.
- Validar `version`, ID único, tipo `azure-devops`, organização, projeto, usuário e `auth.token_env`.
- Resolver o PAT exclusivamente com `os.LookupEnv` e construir um registry que localiza providers por ID.
- Implementar `wrks provider list` para exibir providers configurados sem revelar credenciais.

## Critérios de aceite

- Um provider `azure-work` é resolvido pelo ID e chega ao composition root como provider, não por condicionais de negócio na CLI.
- YAML não aceita nem persiste PAT literal; PAT ausente gera erro de autenticação sem revelar o nome/valor secreto além do necessário.
- Provider ausente, duplicado ou inválido falha com contexto acionável.

## Testes

- Fixtures de YAML válido, inválido, IDs duplicados e arquivo ausente.
- Testes de resolução de variável de ambiente e de registry, incluindo ID inexistente.

## Fora de escopo

Cadastro interativo, keyring e suporte a providers além de Azure DevOps.
