# WRKS-005 — Resolução de identidade e repositório

**Prioridade:** P0
**Milestone:** v0.1
**Bloqueada por:** WRKS-004  
**Bloqueia:** WRKS-006 e WRKS-008

## Objetivo

Converter usuário configurado/fornecido e nome opcional de repositório nos identificadores Azure necessários à consulta, sem escolha silenciosa.

## Escopo

- Consultar identities Azure com busca pelo valor informado e preferir match exato.
- Falhar explicitamente para identidade inexistente ou ambígua.
- Listar repositórios e resolver `--repository <name>` para ID, com erro claro em inexistência/ambiguidade.
- Normalizar os resultados para os tipos de domínio apropriados.

## Critérios de aceite

- O usuário não precisa conhecer UUID Azure para rodar o relatório.
- O adapter nunca escolhe uma pessoa/repositório entre múltiplos candidatos.
- Sem filtro de repositório, nenhuma resolução desnecessária é executada.

## Testes

- Fixtures HTTP para match exato, nenhum match e múltiplos matches de identidade.
- Testes equivalentes para repositórios, inclusive o caminho sem filtro.

## Fora de escopo

Cache persistente de identidades/repositórios e seleção interativa.
