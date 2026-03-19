# Rust Profile

Use este perfil quando o projeto adotante estiver organizado em crates, libs ou
binarios Rust com ownership forte por modulo e fronteiras explicitas.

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
crates/
```

## DDD, bounded context e ownership

- `DDD` continua obrigatorio mesmo em bibliotecas, CLIs ou services de infraestrutura.
- Cada bounded context pode virar um crate, um modulo interno ou um subsistema publicado.
- Cada bounded context deve ter ownership claro, traits/ports bem definidos e testes por contexto.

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

O exemplo em [`example/`](./example/) mostra um modulo `catalog` pequeno, com
uma lib e um teste `test.rs` para orientar TDD e regressao minima.
