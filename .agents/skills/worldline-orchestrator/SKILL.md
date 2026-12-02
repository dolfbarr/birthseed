---
name: worldline-orchestrator
description: >-
  Orchestrates atomic Worldline development iterations across isolated Git worktrees,
  coordinating Blind TDD test writing, kernel/system implementation, quality & coverage gates,
  playthrough QA, TUI screenshot inspection, and adversarial auditing before merging.
---

# Worldline Iteration Orchestrator

Use this skill to drive every commit/PR milestone in `/home/dolf/Projects/dolfbarr/worldline` via small, atomic, fully verified slices.

## Operating Protocol

1. **Plan the Atomic Slice**:
   - Read `docs/architecture/IMPLEMENTATION_PLAN.md` and `AGENTS.md`.
   - Scope each iteration to 1 cohesive package or capability (~200-600 LOC production code + tests).
   - Never start a new milestone before the prior milestone's hard gate passes.

2. **Isolate in a Git Worktree**:
   - Create an isolated worktree branch from `main`:
     `git worktree add -b <type>/<short-slug> .worktrees/<short-slug> main`
   - Run all subagents that mutate files with `Workspace: "share"` or strictly inside the worktree.

3. **Dispatch Role Pipeline (In Order)**:
   - **Step A (`worldline-blind-tester`)**: Write adversarial contract & invariant tests from the spec/interfaces first (proving Red).
   - **Step B (`worldline-kernel-dev`)**: Implement the minimal, clean Go code to make all tests pass (Green) while respecting the `depguard` DAG and determinism rules.
   - **Step C (Quality & Coverage Gate)**: Run `make check` (`gofumpt`, `go vet`, `golangci-lint`, `go test -race`, `determinism`, `scripts/check_coverage.sh`). Zero exceptions on coverage floors.
   - **Step D (Milestone Gates)**:
     - On economy/sim milestones (Commits 5, 6, 7, 10, 11): run `make soak` and invoke `worldline-playthrough-qa`.
     - On UI milestones (Commits 8, 9, 12, 13, 14): run `make shots` and invoke `worldline-tui-screenshot` to visually inspect every PNG via `read_file`.
   - **Step E (`worldline-economist-auditor`)**: Perform an adversarial diff review for conservation leaks, exploits, nondeterminism, and `en`/`ru` `i18n` parity.

4. **Land Cleanly**:
   - Update `CHANGELOG.md` under `[Unreleased]` for user-visible changes.
   - Stage explicit file paths and commit using Conventional Commits (zero AI attribution trailers).
   - Fast-forward or merge into `main`, remove worktree (`git worktree remove` + `git worktree prune`), and re-run `make check` on `main`.
