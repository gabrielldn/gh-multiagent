# CSharp Profile

Use este perfil quando o projeto adotante estiver em C# e quiser refletir os
bounded contexts em namespaces, projetos ou solutions com ownership claro.

## Runtime defaults

- `Profile`: `[PROFILE]`
- `Archetype`: `[ARCHETYPE]`
- `Toolchain`: `[TOOLCHAIN]`
- `Preset`: `[PRESET]`
- `Allow Placeholders`: `[ALLOW_PLACEHOLDERS]`

## Quality Gates

- `[SETUP_COMMAND]`
- `[LINT_COMMAND]`
- `[TEST_COMMAND]`
- `[BUILD_COMMAND]`

## Estrutura recomendada

```text
src/
  Catalog/
  Issuance/
tests/
docs/
```

## DDD, bounded context e ownership

- `DDD` continua obrigatorio mesmo em APIs, workers, desktop apps ou libraries.
- Cada bounded context pode virar um projeto, um namespace ou um subsistema com fronteiras claras.
- Cada bounded context deve ter ownership explicito, contratos estaveis e testes do proprio contexto.

## Politicas condicionais

- `[CLEAN_ARCHITECTURE_POLICY]`
- `[FEATURE_FLAGS_POLICY]`
- `[OPENAPI_POLICY]`
- `[MICROSERVICES_POLICY]`

## CI sugerido

O snippet base fica em [`ci-snippet.yml`](./ci-snippet.yml). Os comandos sao
renderizados a partir de `AGENTS.md`; use `--allow-placeholders` apenas quando
quiser manter o bootstrap incompleto de forma explicita.

## Exemplo minimo

O exemplo em [`example/`](./example/) mostra um namespace `Catalog`, um service
pequeno e um arquivo `Tests.cs` para sustentar regressao minima.
