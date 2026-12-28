# ADR-0010: Focused Companion TUI & Explicit Desktop-Only Command Allowlist Policy (`v5.0`–`v5.9`)

- **Status:** Accepted
- **Date:** 2026-12-28
- **Target Release:** `v5.0.0`–`v5.9.0` (AST parity gate landed by `v5.2.1`, enforced continuously thereafter)
- **Deciders:** Pairing Agent, User (explicitly approved Option A on `2026-12-28`)
- **Related Docs:** [`ROADMAP.md`](ROADMAP.md), [`V320_ADVERSARIAL_QA_MASTER_AUDIT.md`](../engineering/V320_ADVERSARIAL_QA_MASTER_AUDIT.md), [`V320_TUI_UI_UX_RESEARCH.md`](../engineering/V320_TUI_UI_UX_RESEARCH.md)

---

## 1. Context & Problem Statement

Birthseed ships two interactive frontends over the single deterministic Go engine:

1. **Desktop WebUI / Electron Workstation (`internal/webui/`, `desktop/electron/`):** Primary visual workstation with 100% strict TypeScript (`ADR-0006`), pure utility-first Tailwind v4 (`ADR-0007`), Stitch-designed Obsidian/Light/WCAG themes, SVG visualizations (Atlas, Sankey, Family Tree, Trajectory), and `v4.8.0` full 6-domain command parity.
2. **Bubble Tea Terminal UI (`internal/tui/`):** Fast, keyboard-first terminal workstation (`>= 95.0%` coverage, `12/12` `TestTUIGoldenFrames`) sharing the same Go binary as CLI and `--serve` headless JSON-RPC/WS modes.

During `v4.8.0` (`+16,196 / -2,910 LOC`, 112 files), Desktop achieved 100% engine parity across all 6 domains without touching `internal/tui/`, leaving `~40` Desktop-only commands without bespoke TUI modals. Furthermore, `internal/server/parity_contract_test.go` currently checks only `TestSettingsPrefsParity`, `TestGenericQueryViewCoverage`, and `TestEvolvedWorldAndPrefsRPCs` — neither `TestTUIAndDesktopCommandParity` nor `TestLaunchOptionsFieldParity` exists.

As Birthseed enters the 12-release `v5.0.0`–`v5.9.0` expansion program (`40+` new commands, 5 new `internal/systems/*` packages, multi-household Living-Town Sandbox, interactive Almanac atlas, `100+` virtualized Family Tree), requiring bespoke 1:1 Bubble Tea modals for every visual workstation feature would roughly double UI engineering and test-maintenance effort per release, while silent unguarded drift would violate governance discipline.

---

## 2. Decision Drivers

- **Sustainable Velocity Across `v5.0`–`v5.9`:** Focus visual UI engineering where it yields maximum player value (Electron Desktop / WebUI) without abandoning terminal/headless users.
- **Zero Accidental Drift:** Any asymmetry between Desktop and TUI must be intentional, documented, and machine-checked in CI — never silent rot.
- **Preserve TUI Quality & Headless Integrity:** Keep `internal/tui` fast, fully playable cradle-to-grave, `>= 90.0%` statement coverage, and cleanly isolated from `internal/domain/` (`SimClient` + `wire` DTOs only).
- **Leverage Existing Actions Hub (`/`):** Reuse TUI's categorized Actions Hub + `wiregen` command catalog to expose non-spatial `v5.x` commands without hand-coding dozens of custom Bubble Tea forms.

---

## 3. Considered Options

1. **Option A (Chosen — User Approved): Focused Companion TUI + Explicit Machine-Checked `DesktopOnlyCommands` Allowlist.** Keep TUI fully playable across all Tier-A core gameplay loops and CLI/`--serve`; build complex visual/spatial workstations Desktop-first; enforce zero accidental drift via AST/registry `TestTUIAndDesktopCommandParity` + `TestLaunchOptionsFieldParity`.
2. **Option B: Strict 1:1 TUI ↔ Desktop Modal Parity.** Catch up all ~40 `v4.8.0` commands in `internal/tui` and require full custom modals in both clients for every `v5.x` PR. Rejected: doubles UI and test-churn cost across 12 releases for features (5-tab Business Cockpit, 6-class CRE builder, pan/zoom 100+ tree, spatial Living-Town) inherently ill-suited to `80×24` terminals.
3. **Option C: Freeze TUI in Maintenance-Only Mode.** Never add any `v5.x` gameplay affordances to TUI. Rejected: would break cradle-to-grave playability in TUI as `v5.0`–`v5.4` introduce core mechanics (gender bans/`underground_study`, discrimination claims, humanitarian aid/camps, era selection, Living-Town launch).

---

## 4. Decision Outcome

**Chosen Option: Option A — Focused Companion TUI + Explicit Allowlist.**

### 4.1 Two-Tier Client Surface Contract

| Tier | Scope | Desktop (WebUI/Electron) | Terminal (`internal/tui`) |
| :--- | :--- | :---: | :---: |
| **Tier-A: Core Playability & Systemic Loops** | Launch/Quick-Start/Ironman/Eras, Playback/Autopilot/Queue, Storylets/Interrupts/Opportunities, Core Life/Career/Edu/Health/Housing/Marriage/Children/Death/Heir, Core Markets/Banking/Loans/Taxes/Retirement, Visas/Migration, Legal/Crime/Politics/Discrimination Recourse (`v5.0`), Humanitarian/Aid/ROSCAs/Liquidity (`v5.1`), Core `vocation_ops`/`VisaTalent` (`v5.2`), Almanac (`F8`, `v5.7`), Decision Planners (`[V]`/`[M]`/`[T]`), Actions Hub (`/`) | Full visual workstation | **Required** (direct modal OR categorized Actions Hub `/` via `wiregen` schema) |
| **Tier-B: Visual-First / Multi-Pane Spatial Workstations** | Stitch 5-tab Business Venture Cockpit micro-levers, 6-class Non-Residential CRE & Land Development builder, interactive World Atlas overlays, pan/zoom virtualized `100+` Family Tree canvas, Living-Town spatial household inspector, `PortraitDNA` 2D paper-doll renderer, visual Shareable Story Card PNG exporter | Full visual workstation | **Desktop-first** (explicitly registered in `DesktopOnlyCommands` allowlist; summary telemetry/read-only inspection still visible where practical) |

### 4.2 Machine-Checked Parity Gates (`internal/server/parity_contract_test.go`)
1. **`TestTUIAndDesktopCommandParity`:** Inspects every registered production command in `sim.Engine` against:
   - Static references in `internal/webui/src/**/*.ts` (every non-internal command MUST be reachable in Desktop WebUI — zero Desktop omissions allowed).
   - Static references in `internal/tui/**/*.go` + Actions Hub catalog reachability, minus the explicit typed `DesktopOnlyCommands map[string]string` allowlist (where every key MUST carry a non-empty rationale and belong to Tier-B visual/multi-pane scope).
   - Any unregistered command missing from TUI OR any stale entry in `DesktopOnlyCommands` that is no longer registered fails CI immediately.
2. **`TestLaunchOptionsFieldParity`:** Reflects `sim.LaunchOptions` vs `wire.LaunchOptionsDTO`, Desktop Launch Studio (`render_launch.ts`), and TUI Launch Screen (`launch_modal.go`), allowing only explicitly allowlisted visual-only options (zero silent launch drift like `LaunchEvolved2070`).
3. **`TestSettingsPrefsParity` (Existing):** Continues enforcing 1:1 parity between `config.Config` and `wire.SessionPrefsDTO` with explicit terminal-native allowlist.

### 4.3 TUI Quality Invariants Unchanged
- `internal/tui` retains `>= 90.0%` statement coverage (`95.0%` live), `12/12` `TestTUIGoldenFrames`, `tui_isolation` `depguard` (zero `internal/domain/` or `internal/storage/` imports), and `80×24` / `100×30` / `120×36` EN/RU layout tests.
- `UP-UX` TUI kit cleanup (`mouse.go` `m.hitRegistry` switchover, `RenderModalShell`, `RenderTooSmallGate`, 3 raw `lipgloss.Color` fixes) stays valid and lowers TUI maintenance cost further.

---

## 5. Consequences & Trade-Offs

- **Positive:** Saves ~40% UI engineering overhead across `v5.0.0`–`v5.9.0`; eliminates silent parity drift via explicit CI-enforced allowlists; keeps TUI fast, clean, and 100% cradle-to-grave playable; updates `ROADMAP.md` §1d.5 Governance Invariant `#3` cleanly to reference `ADR-0010`.
- **Trade-Off / Mitigation:** Power users on terminal-only SSH sessions cannot access Tier-B visual micro-levers without `--web` or Desktop. Mitigated by exposing non-spatial Tier-A commands automatically through TUI's categorized Actions Hub (`/`) and ensuring `--serve` / `--web` remain first-class in the same static binary.

---

## 6. Implementation Checklist & Test Contract

- [ ] Reference `ADR-0010` in `ROADMAP.md` §1d.5 Invariant `#3` (done in `17b1dc4d`).
- [ ] Require every `v5.0.0+` PR adding a new `sim` command to classify it as Tier-A (TUI + Desktop) or Tier-B (`DesktopOnlyCommands` entry with rationale).
- [ ] Implement `TestTUIAndDesktopCommandParity` (pre-populated with the verified `v4.8.0` Tier-B `DesktopOnlyCommands` allowlist) and `TestLaunchOptionsFieldParity` in `internal/server/parity_contract_test.go` (`v5.2.1` or earlier).
- [ ] Verify `go test -race ./internal/server/... ./internal/tui/...` passes 100% with `>= 90.0%` coverage.
