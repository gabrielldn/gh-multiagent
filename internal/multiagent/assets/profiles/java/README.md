# Java Profile

Use este perfil quando o projeto adotante estiver em Java com packages,
modulos ou services que precisem de contratos estaveis e ownership por dominio.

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
src/main/java/
src/test/java/
docs/
build/
```

## DDD, bounded context e ownership

- `DDD` continua obrigatorio mesmo em APIs, workers ou bibliotecas internas.
- Cada bounded context pode virar um package raiz, um modulo do build ou um service separado.
- Cada bounded context deve manter ownership explicito, ports claros e testes no contexto correspondente.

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

O exemplo em [`example/`](./example/) mostra um package `catalog` com service
simples e um `Test.java` para demonstrar o contrato minimo esperado.
