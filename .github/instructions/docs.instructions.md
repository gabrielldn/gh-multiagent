---
applyTo: "**/*.md"
---
<!-- agents-source-hash: f278985a5b63 -->

# Documentation Instructions

This file is derived from [AGENTS.md](../../AGENTS.md). If there is a conflict,
AGENTS.md wins.

- Documentation must reflect the same DDD, Design Patterns, and TDD policy
  defined in AGENTS.md.
- Describe commands, ownership, and contracts using the same ubiquitous
  language as the canonical bounded contexts.
- When governance-layer documentation changes, regenerate the derived files
  with gh multiagent sync.
- Validate pending placeholders, drift, and inconsistencies with
  gh multiagent doctor.
