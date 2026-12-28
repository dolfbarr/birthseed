# Git & GitHub (`gh`) Workflow

## 1. Branching & Worktree Isolation

- Never commit directly to `main` during multi-step feature development once the initial commit is established.
- Create dedicated feature branches in isolated Git worktrees:
  ```bash
  git worktree add -b feat/kernel-ledger .worktrees/feat-kernel-ledger main
  ```
- Branch prefixes: `feat/`, `fix/`, `test/`, `refactor/`, `docs/`, `chore/`.
- Exclude `.worktrees/` in `.gitignore` and test collectors.
- Clean up after merge:
  ```bash
  git worktree remove .worktrees/feat-kernel-ledger
  git worktree prune
  ```

## 2. Atomic Commit & PR Sizing

- Target **1 cohesive package or capability per commit/PR** (typically 200–600 LOC of production code plus matching blind-written tests).
- Never mix unrelated refactors into feature or bugfix commits.
- Stage explicit file paths (`git add path/to/file.go`), never blind `git add -A` when scratch or untracked artifacts exist.

## 3. Conventional Commits (Zero AI Attribution)

Format: `<type>(<scope>): <imperative lowercase subject>`

Allowed types: `feat`, `fix`, `test`, `refactor`, `perf`, `docs`, `chore`, `ci`.

Examples:
- `feat(kernel): implement 128-bit resource ledger and fx clearing pool`
- `fix(economy): enforce ex-dividend price adjustment on quarterly payout`
- `test(sim): add 100-year active-bot soak and redenomination parity tests`

**Strict Ban**: Never include `Co-Authored-By:` AI trailers, `"Generated with ..."`, or emojis in commit messages or PR descriptions.

## 4. GitHub CLI (`gh`) PR Workflow

When a remote repository is configured:
1. Run `make check` locally and verify zero diffs from `gofumpt`.
2. Push feature branch: `git push -u origin <branch>` (only when requested by user).
3. Create structured PR via `gh pr create`:
   ```bash
   gh pr create --title "<conventional title>" --body-file .github/pr_body.md
   ```
4. Monitor CI checks: `gh pr checks <number> --watch`.
5. Merge via signed commit (`-S`) only after all required `verify.yml` checks (`lint`, `vulncheck`, `test-core`, `test-sim-heavy`, `test-sim-rest`, `test-tui-cmd`, `test-balance-mc`, `test-balance-rest`, `test-tools-misc`, `coverage-gate`, `determinism-and-soak`, `balance-and-playthrough`, `fuzz-smoke`, `webui-e2e`, `electron-e2e`, `tui-visual-shots`, `build-and-smoke`, `packaging-dry-run`) pass.
6. For releases, follow the **CI-First Two-Step Policy**: push `main` first (`git push origin main`), wait for remote `CI (main)` to finish `success`, and tag via `./scripts/tag_release.sh vX.Y.Z --push`.
