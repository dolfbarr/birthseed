---
trigger: always_on
description: Require an Architecture Decision Record (ADR) under docs/architecture/ before implementing architectural changes.
---

## Birthseed ADR-First Governance Rule

Architectural decisions must be recorded explicitly before code is written so trade-offs, invariants, and rollback boundaries remain auditable.

### Mandatory Rules
1. **ADR-First for Architectural Changes:** Any architectural change—including a new subsystem or package, a package DAG or boundary change, a JSON-RPC/wire protocol or schema change, a SQLite storage migration, or a build/bundling/tooling shift—MUST author and commit an Architecture Decision Record (`docs/architecture/ADR-NNNN-<slug>.md`) **before** writing implementation code.
2. **Required ADR Contents:** State the context and problem statement, the chosen decision, rejected alternatives with trade-offs, affected package boundaries / wire contracts, verification gates, and operational/rollback consequences.
3. **Immutable History:** Never silently rewrite an accepted ADR to hide a reversal; supersede it with a new numbered ADR (`ADR-NNNN`) linking back to the original decision.
