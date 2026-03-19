# gh-multiagent

Extensao `gh` para materializar, sincronizar e validar uma camada canonicamente
governada de multi-agent em qualquer repositorio, sem obrigar o projeto
adotante a herdar `Node`, `pnpm` ou o harness interno do template de origem.

## Comandos

- `gh multiagent init`
- `gh multiagent sync`
- `gh multiagent doctor`
- `gh multiagent profile list`
- `gh multiagent profile use`
- `gh multiagent version`

## Defaults recomendados

- `gh multiagent init` nasce com `preset=strong` e `allowPlaceholders=false`.
- `python` usa `uv`, `rust` usa `cargo`, `java` usa `maven` e `csharp` usa
  `dotnet` como toolchains default.
- `Clean Architecture`, `Feature Flags`, `Swagger/OpenAPI` e `microservices`
  entram de forma condicional por `archetype`.
- Use `--allow-placeholders` apenas quando quiser manter um bootstrap
  explicitamente incompleto.

## Fluxo local de desenvolvimento

1. Garanta um toolchain Go no ambiente.
2. Rode `make test`.
3. Rode `make build-local`.
4. Rode `gh extension install . --force`.
5. Use `gh multiagent version` para confirmar que o install local ficou ativo.

O `gh extension install .` em desenvolvimento local espera um executavel chamado
`gh-multiagent` na raiz do repositorio. Por isso `make build-local` gera esse
binario antes do install.

## Fluxo de adocao

1. Entre no repositorio alvo.
2. Rode `gh multiagent init --profile <name> --archetype <name>`.
3. Edite `AGENTS.md` conforme o dominio real.
4. Rode `gh multiagent sync`.
5. Rode `gh multiagent doctor`.

O repositório adotante recebe apenas `AGENTS.md`, arquivos derivados para
Claude/Copilot/Cursor e a area `.multiagent/` com manifesto e assets do profile
ativo.

## Release

Releases tagged com `v*` publicam binarios precompiled usando
`cli/gh-extension-precompile`, deixando o repositorio pronto para
`gh extension install owner/gh-multiagent`.
