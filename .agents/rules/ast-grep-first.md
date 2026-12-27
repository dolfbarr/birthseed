---
trigger: always_on
description: Encode recurring LLM defects and code anti-patterns as fast structural ast-grep YAML rules instead of prose instructions.
---

## Birthseed `ast-grep`-First Enforcement Rule

Prose reminders decay across sessions and context windows; structural AST rules run in milliseconds on every commit and CI job.

### Mandatory Rules
1. **Encode Recurring Defects as AST Rules:** Whenever a recurring code anti-pattern, security flaw, determinism hazard, localization leak, or architectural boundary violation is identified in Go, JavaScript, or TypeScript, add a focused YAML rule under `rules/ast-grep/<lang>-<slug>.yml` (wired via root `sgconfig.yml`) instead of adding another prose bullet to `AGENTS.md` or skill docs.
2. **Ship Positive & Negative Rule Tests Together:** Every new YAML rule under `rules/ast-grep/` MUST include a matching test specification in `rules/ast-grep-tests/` with both `valid` and `invalid` examples verified by `ast-grep test --config sgconfig.yml`.
3. **Zero-Violation Baseline:** Every rule committed to `rules/ast-grep/` MUST pass `ast-grep scan --config sgconfig.yml` with **0 violations** on `HEAD` (fix existing violations in the same PR rather than weakening the rule).
