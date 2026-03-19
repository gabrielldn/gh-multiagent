# Python Profile

Use este perfil quando o projeto adotante operar em Python e quiser manter o
core institucional do template enquanto especializa os comandos reais do stack.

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
  catalog/
  issuance/
tests/
docs/
```

## DDD, bounded context e ownership

- `DDD` continua obrigatorio mesmo em apps de automacao, CLI ou integrações.
- Cada bounded context pode virar um package, um modulo ou um service interno.
- Cada bounded context deve ter ownership explicito, contratos claros e testes do proprio contexto.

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

O exemplo em [`example/`](./example/) mostra um contexto `catalog` pequeno, com
um service simples e um teste `_test.py` para sustentar o fluxo `red -> green -> refactor`.
