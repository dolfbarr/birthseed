# Birthseed Headless Launch & JSON-RPC 2.0 Actions Playbook

Technical reference verified live against the compiled Birthseed binary and repository source. Covers launch modes, CLI flags, the JSON-RPC 2.0 stdio lifecycle, wire error semantics, full live command catalog (`297` commands), and recorded end-to-end smoke-test evidence.

---

## 1. Binary vs. Source Version Snapshot

| Attribute | Verified Value | Source / Evidence |
| :--- | :--- | :--- |
| Compiled runnable binary | `/home/dolf/Projects/dolfbarr/worldline/bin/birthseed` | Built `2026-12-23`, size `49 MiB` |
| Compiled binary `--version` | `birthseed 2.23.2` | Live `./bin/birthseed --version` & `session.hello.sim_version` |
| Embedded pack order & hashes | `["core", "modern-2026"]` · `pack_sim_hash: 1a1d49dc3995…` · `locale_hash: 2d83030251a1…` | Live `session.hello` |
| Repository source `SimVersion` | `"3.0.0"` (`HEAD` `339c2d20`) | `internal/sim/engine.go:18` |
| Sandbox `go` toolchain | Unavailable (`which go` -> not found) | Live environment check; `./bin/birthseed` (`2.23.2`) is the active runnable binary |

**Key delta between compiled `v2.23.2` binary and `v3.0.0` source:**
- All CLI flags in `cmd/birthseed/main.go` match the compiled `v2.23.2` binary (`--help` verified 1:1).
- Core JSON-RPC 2.0 wire protocol (`wire_version: 1`) and simulation command handlers are compatible across `2.23.2` and `3.0.0`.
- `v3.0.0` source adds desktop shell/UI endpoints (`query.ui_visibility`, `ui.mark_panels_seen`), RPC DoS caps (`MaxAdvanceTicksRPC = 120`, `MaxStepBoundaryTicksRPC = 240`, `MaxQueryLimitRPC = 500`), scoped chronicle filtering (`personal_feed`/`world`/`all`), `config.yaml` preference persistence hooks, and `v3.0.0` economy/bankruptcy calibration fixes.

---

## 2. Launch Modes & CLI Flag Reference

### 2.1 Primary Execution Modes

| Mode | Command Shape | Use Case & Behavior |
| :--- | :--- | :--- |
| **Headless JSON-RPC 2.0 (Stdio)** *(Recommended for automation)* | `./bin/birthseed --serve stdio --no-config --log-file off --data-dir <dir>` | Newline-delimited JSON-RPC 2.0 over `stdin`/`stdout`. `stdout` is strictly reserved for JSON-RPC frames; diagnostics go to `stderr`. |
| **Headless JSON-RPC 2.0 (WS / HTTP)** | `./bin/birthseed --serve ws --listen 127.0.0.1:7777 --no-config --data-dir <dir>` | Exposes `/healthz`, `/rpc` (HTTP POST), and `/ws` (RFC 6455 WebSocket). Loopback-only unless `--allow-remote` + `--auth-token` (or `--auth-token-env`) are set. |
| **Desktop Companion WebUI** | `./bin/birthseed --web --no-browser --ready-json --no-config --data-dir <dir>` | Shorthand for `--serve web`. Defaults to ephemeral `127.0.0.1:0` and prints a single-line JSON readiness envelope when `--ready-json` is passed. |
| **Interactive Terminal UI (TUI)** | `./bin/birthseed --lang en --cadence 3m` | Default when attached to an interactive TTY. Supports `--theme`, `--color-mode`, `--ascii`, `--nerd-fonts`, `--no-mouse`, `--currency`, `--units`. |
| **Single-Run Headless Sim** | `./bin/birthseed --headless-sim <N> --seed <S> --no-config --log-file off --data-dir off` | Runs `N` atomic monthly ticks non-interactively and prints a 1-line summary. Optional `--export-bio <path> --export-bio-format md\|html\|json`. |
| **Multi-Seed Batch Sim** | `./bin/birthseed --sim-batch <N> --ticks <T> --no-config --log-file off --data-dir off` | Runs `N` deterministic seeds for `T` ticks each (default `120`) for telemetry/balance sweeps. |

### 2.2 State Isolation & Launch Modifiers

Always pass these flags during automated testing so user saves (`~/.local/share/birthseed`) and user config (`~/.config/birthseed/config.yaml`) are never touched:
- `--no-config`: Ignore disk `config.yaml` and disable writing preferences.
- `--log-file off`: Disable `~/.local/share/birthseed/logs/latest.log`.
- `--data-dir <isolated_dir>` (or `--data-dir off` for pure in-memory runs without SQLite persistence).

Additional launch & content flags:
- `--seed <uint64>` (default `42`), `--cadence 1m|3m|12m` (default `3m`), `--lang en|ru` (default `en`).
- `--scenario <id>`: Curated scenario ID (e.g. `refugee_to_founder`, `high_fx_survivor`, `three_gen_dynasty`, `clean_hands_politician`).
- `--quick-start <preset>`: `age18_uni_trade`, `age25_early_career`, `age35_mid_family`, `age50_late_pivot`.
- `--birth-era <year>`: `1960`, `1980`, `2000`, `2026`.
- `--evolve-to-year <year>`: Pre-evolve world headlessly (`2027..2150`) before spawning.
- `--ironman`: Disable timeline forks, rewinds, and actor switching.
- `--challenge-code <BS25-...>`: Launch deterministic weekly/community challenge seed.
- `--pack-dir <dir>` (repeatable), `--packs <csv>`, `--allow-builtin-override`: Load disk mod/locale/scenario packs.
- CLI utility subcommands: `birthseed packcheck`, `birthseed pack`, `birthseed challenge`, `birthseed export-replay`, `birthseed verify-replay`.

---

## 3. JSON-RPC 2.0 Stdio Playbook & Protocol Invariants

Every request is a single line of JSON terminated by `\n`:
```json
{"jsonrpc":"2.0","id":1,"method":"<method>","params":{...}}
```

### 3.1 Critical Protocol Invariants (Verified Live)

1. **Server Push Notifications Have No `id`:** Every `sim.advance` and `sim.step_until_boundary` emits an asynchronous `{"jsonrpc":"2.0","method":"sim.tick_delta","params":{...}}` notification frame on `stdout` in addition to the response frame with matching `id`. Stdio clients **must** read lines in a loop and route/ignore frames lacking a matching `id`.
2. **Exact `launch.mode` Enum Values:** In `timeline.create`, `launch.mode` **must** be one of:
   - `"random_birth"` — population-weighted random birth (`birth_region`: `"whole_world"`, `"europe"`, `"asia"`, `"africa"`, `"americas"`, `"mena"`, `"core_6"`).
   - `"custom_birth"` — honors `country_iso3`, `city_def_id`, `starting_age`, `birth_era`, `family_wealth_class`, `starting_cash_minor`, `starting_education`, identity/heritage/disability/innate overrides.
   - `"scenario"` — launches a curated `scenario_id`.
   - **Gotcha verified live:** Passing `"mode": "custom"` (instead of `"custom_birth"`) does **not** error; it silently falls back to a random birth country/city while still applying `starting_age` and `starting_cash_minor`.
3. **Monetary Type Split (`string` vs. `int64`):**
   - `LaunchOptionsDTO.starting_cash_minor` is a **JSON string** (`"500000"` = `$5,000.00` USD in cents) and wire response `MoneyDTO.minor_units` is a **JSON string** (safe for 64-bit JS integers).
   - Command payloads accepting `kernel.Amount` (e.g., `deposit_savings.amount_local`) expect a **JSON integer** (`100000` = `$1,000.00` in local minor units).
4. **Optimistic Concurrency & Idempotency:** Pass `expected_seq` (equal to current `head_seq`) and `idempotency_key` on `sim.apply` and `sim.advance`. Re-sending an already-committed `idempotency_key` returns the cached receipt with `"deduplicated": true` without mutating state.
5. **Strict FIFO Interrupt Blocking (`-32005`):** When `pending_interrupts > 0`, `sim.advance` fails with JSON-RPC error `-32005` (`sim: cannot advance while pending interrupts remain unresolved`). Resolve head index `0` via `resolve_interrupt` first.
6. **Flat `query.overview` Shape:** `query.overview` returns actor vitals, location, cash (`cash_local`), net worth (`net_worth_reserve`), focus, and counters directly at top level of `result` (not nested under `.actor` or `.hud`).

### 3.2 End-to-End Lifecycle Sequence

#### Step 1 — Handshake & Discovery
```json
{"jsonrpc":"2.0","id":1,"method":"session.hello","params":{}}
{"jsonrpc":"2.0","id":2,"method":"query.launch_catalog","params":{"lang":"en"}}
{"jsonrpc":"2.0","id":3,"method":"commands.catalog","params":{"lang":"en"}}
```

#### Step 2 — Create a Timeline (`random_birth`, `custom_birth`, or `scenario`)
```json
{"jsonrpc":"2.0","id":4,"method":"timeline.create","params":{"id":"run-random","name":"Random Birth","seed":"20260401","cadence":"3m","launch":{"mode":"random_birth","birth_region":"whole_world"}}}
{"jsonrpc":"2.0","id":5,"method":"timeline.create","params":{"id":"run-usa-24","name":"NYC Adult 24","seed":"424242","cadence":"3m","launch":{"mode":"custom_birth","country_iso3":"USA","city_def_id":"modern:city:nyc","starting_age":24,"birth_era":"2026","family_wealth_class":"working_class","starting_cash_minor":"500000","starting_education":65,"storyteller_preset":"intense"}}}
```
`timeline.create` returns a full `ResyncBundleDTO` (`wire_version`, `timeline_id`, `head_seq`, `head_tick`, `date`, `workstation`).

#### Step 3 — Inspect State & Available Actions
```json
{"jsonrpc":"2.0","id":6,"method":"query.overview","params":{"lang":"en"}}
{"jsonrpc":"2.0","id":7,"method":"commands.catalog","params":{"lang":"en"}}
```
`commands.catalog` evaluates live availability (`available: true|false`, `status`, `lock_reason`, `min_age`, typed `fields[]`) for the active character at the current tick.

#### Step 4 — Two-Phase Action (`sim.preview` -> `sim.apply`)
```json
{"jsonrpc":"2.0","id":8,"method":"sim.preview","params":{"lang":"en","type":"deposit_savings","payload":{"amount_local":100000}}}
{"jsonrpc":"2.0","id":9,"method":"sim.apply","params":{"timeline_id":"run-usa-24","expected_seq":0,"idempotency_key":"dep-1","type":"deposit_savings","payload":{"amount_local":100000}}}
```
- `sim.preview` is pure read-only (zero RNG touch) and returns `valid`, `status` (`ready`, `need_cash`, `age_locked`, `prereq`, `blocked`, etc.), `badge_text`, `cost_text`, `guaranteed_deltas`, `odds`, and localized `error_text` when invalid.
- `sim.apply` commits the command, increments `head_seq` (`new_seq`), persists to SQLite (when `--data-dir` is enabled), and returns `CommandReceiptDTO`.

#### Step 5 — Advance Time & Handle Interrupts
```json
{"jsonrpc":"2.0","id":10,"method":"sim.step_until_boundary","params":{"max_ticks":24}}
{"jsonrpc":"2.0","id":11,"method":"sim.advance","params":{"timeline_id":"run-usa-24","ticks":3}}
{"jsonrpc":"2.0","id":12,"method":"query.interrupts","params":{"lang":"en"}}
{"jsonrpc":"2.0","id":13,"method":"sim.apply","params":{"timeline_id":"run-usa-24","expected_seq":4,"idempotency_key":"intr-1","type":"resolve_interrupt","payload":{"interrupt_id":"<head_id>","choice_id":"<enabled_choice_id>"}}}
```
- `sim.advance` may execute fewer ticks than requested and return `paused_reason: "interrupt"` or `"opportunity"`.
- Check `choices[].disabled` in `query.interrupts` before selecting a `choice_id`.

#### Step 6 — Persistence, Branching & Export
```json
{"jsonrpc":"2.0","id":14,"method":"timeline.save","params":{}}
{"jsonrpc":"2.0","id":15,"method":"timeline.list","params":{}}
{"jsonrpc":"2.0","id":16,"method":"timeline.load","params":{"timeline_id":"run-usa-24"}}
{"jsonrpc":"2.0","id":17,"method":"timeline.fork","params":{"parent_id":"run-usa-24","child_id":"branch-b","name":"Branch B"}}
{"jsonrpc":"2.0","id":18,"method":"timeline.diff","params":{"branch_a_id":"run-usa-24","branch_b_id":"branch-b","latest_heads":true,"lang":"en"}}
{"jsonrpc":"2.0","id":19,"method":"export.biography","params":{"lang":"en","format":"markdown","scope":"actor","voice":"auto"}}
```

### 3.3 Core RPC Methods & Domain Query Views

- **Session / Meta / Packs:** `session.hello`, `session.get_prefs`, `session.set_prefs`, `locale.catalog`, `commands.catalog`, `presets.list`, `presets.save`, `presets.delete`, `packs.list`, `packs.validate`, `packs.apply`, `challenge.weekly`, `challenge.decode`, `challenge.start`, `replay.export`, `replay.verify`, `meta.licenses`.
- **Timelines & Simulation:** `timeline.list`, `timeline.create`, `timeline.evolved_world`, `timeline.load`, `timeline.fork`, `timeline.diff`, `timeline.save`, `timeline.export_snapshot`, `sim.preview`, `sim.apply`, `sim.advance`, `sim.step_until_boundary`, `sim.resync`, `sim.save_aspiration_profile`.
- **Primary & Generic `query.*` Views (60+ views):**
  - *Core & Character:* `query.overview`, `query.workstation_bundle`, `query.vital_status`, `query.character`, `query.identity`, `query.typology`, `query.agency_rhythm`, `query.my_grain`, `query.aspiration_pairs`, `query.actions_hub`, `query.in_progress`, `query.credentials`, `query.bucket_list`.
  - *Launch & World:* `query.launch_catalog`, `query.name_pool`, `query.wildcard_roll`, `query.scenarios`, `query.world_map`, `query.global_cities`, `query.geopolitics`, `query.world_news`, `query.seasonal_weather`, `query.migration_arcs`, `query.mobility`, `query.travel`, `query.planner_visa`, `query.planner_city_compare`, `query.planner_tax_fire`.
  - *Finance, Markets & Property:* `query.portfolio`, `query.markets`, `query.markets_extended`, `query.ledger`, `query.sfc_ledger`, `query.balance_sheet`, `query.cashflow`, `query.tax_breakdown`, `query.loans`, `query.housing`, `query.property_quote`, `query.businesses`, `query.family_office`, `query.retirement`, `query.multi_country_pensions`, `query.remittances`, `query.subscriptions`, `query.items`, `query.asset_liquidation`.
  - *Social, Family & Civic:* `query.social`, `query.social_hub`, `query.social_person_detail`, `query.family_tree`, `query.family_plan`, `query.parenting`, `query.elder_care`, `query.estate`, `query.civic`, `query.civic_office`, `query.crime_legal`, `query.civil_legal`, `query.secrets`.
  - *Lifestyle, Story & Telemetry:* `query.education`, `query.lifestyle`, `query.sanctuary`, `query.creative_studio`, `query.inventor_lab`, `query.sports_career`, `query.garage`, `query.gambling`, `query.interrupts`, `query.opportunities`, `query.chronicle`, `query.telemetry`, `query.benchmarks`, `query.autopilot`, `query.life_summary`, `query.life_album`, `query.life_reflection`, `query.journal_trajectory`, `query.on_this_day`, `query.survival_curve`, `query.hall_of_fame`, `query.hall_of_fame_summary`, `query.compare_lives`, `query.trophy_wall`, `query.biography` / `export.biography`.

### 3.4 JSON-RPC 2.0 Error Codes (`internal/sim/wire/protocol.go`)

| Code | Constant | Meaning |
| :--- | :--- | :--- |
| `-32700` .. `-32603` | Standard JSON-RPC | Parse error, invalid request, method not found, invalid params, internal error |
| `-32001` | `CodeSimBlocked` | Action blocked by `ActionBlockedError` (age, cash, prerequisite, cooldown) |
| `-32002` | `CodeSeqMismatch` | `expected_seq != head_seq` (resync via `sim.resync`) |
| `-32003` | `CodeIronmanForbidden` | Action disallowed on Ironman timeline (e.g., `timeline.fork`) |
| `-32004` | `CodePackHashMismatch` | Snapshot/replay pack hash does not match loaded packs |
| `-32005` | `CodeInterruptPending` | Cannot advance while FIFO interrupts remain unresolved |
| `-32006` | `CodeTimelineNotFound` | Unknown `timeline_id` |
| `-32007` | `CodeNotAuthenticated` | Missing/invalid bearer token on HTTP/WS |
| `-32008` | `CodeInvalidInput` | Invalid enum/parameter input |
| `-32009` | `CodeConflict` | `timeline_id` mismatch or state conflict |
| `-32010` | `CodePersistenceFailed` | SQLite persistence error (in-memory state rolled back deterministically) |

---

## 4. Live Smoke-Test Evidence

### 4.1 Invocation & Isolation
All live tests ran inside the sandbox against `/home/dolf/Projects/dolfbarr/worldline/bin/birthseed` (`2.23.2`) with zero writes to `~/.local/share/birthseed`, `~/.config/birthseed`, or any repository file:
- **Headless batch check:** `./bin/birthseed --headless-sim 6 --seed 42 --no-config --log-file off --data-dir off`
  - Exit `0`: `headless-sim complete: seed=42 lang=en ticks=6/6 date=2026-07 (Q3) countries=6 firms=64 pack=1a1d49dc3995`
- **Stdio JSON-RPC server check (3 sequential runs across restart):**
  - `./bin/birthseed --serve stdio --no-config --log-file off --data-dir /home/dolf/.gemini/antigravity-cli/brain/42349f0f-3a63-4f2c-b2fc-b2eb934f9ea1/scratch/smoke_probe`
  - *(Note: The sandbox isolates `run_command` filesystem access to the subagent's own scratch directory rather than the parent conversation's scratch directory, so `--data-dir` was scoped there cleanly without needing sandbox bypass.)*
  - Exit `0` on all 3 runs; `stderr` completely empty (`0` bytes).

### 4.2 Verified End-to-End Call Trace

| Step | RPC Method | Parameters / Action | Verified Live Outcome |
| :--- | :--- | :--- | :--- |
| 1 | `session.hello` | `{}` | `wire_version: 1`, `sim_version: "2.23.2"`, `packs: ["core","modern-2026"]`, `14` capabilities, `en`/`ru` |
| 2 | `commands.catalog` | `{"lang":"en"}` | Returned **`297` commands** across `8` categories (`194` available for age-24 adult) |
| 3 | `query.launch_catalog` | `{"lang":"en"}` | **`186` countries**, **`1,116` cities**, `7` regions, `10` curated scenarios, `4` birth eras (`1960/1980/2000/2026`), `5` quick-starts, `6` wealth classes, `13` religions, `13` disabilities |
| 4 | `timeline.create` + `query.overview` | `mode: "random_birth"`, `seed: "20260401"` | Spawned **Wu Ruoxi** (age `0`, `CHN` / Shanghai, `2026-01`, `¥0.00`, `childhood`) |
| 5 | `timeline.create` + `query.overview` | `mode: "custom_birth"`, `USA` / `modern:city:nyc`, `starting_age: 24`, `starting_cash_minor: "500000"` | Spawned **Zuri Powell** (age `24`, `USA` / New York, `2026-01`, `$5,000.00` cash, `education: 65`, `focus: "recover"`) |
| 6 | `timeline.create` + `query.overview` | `mode: "custom_birth"`, `DEU` / `modern:city:berlin`, `starting_age: 18`, `birth_era: "1980"` | Spawned **Marko Djordjevic** (age `18`, `DEU` / Berlin, **`1980-01 (Q1)`**, `€346.45`) |
| 7 | `timeline.load` | `timeline_id: "smoke-custom-usa-24"` | Switched cleanly back to Zuri Powell (`head_seq: 0`) |
| 8 | `sim.preview` + `sim.apply` (#1) | `set_focus` (`{"focus":"grind_career"}`, `expected_seq: 0`) | Preview `valid: true`, `[Ready]`. Applied `new_seq: 1`; overview confirmed `focus: "grind_career"` |
| 9 | `sim.preview` + `sim.apply` (#2) | `deposit_savings` (`{"amount_local":100000}`, `expected_seq: 1`) | Preview `+$1,000` HYSA. Applied `new_seq: 2`; monthly passive income rose to `$3.08` |
| 10 | `sim.preview` + `sim.apply` (#3) | `adopt_pet` (`{"species":"cat","origin":"shelter"}`, `expected_seq: 2`) | Preview `+1 pet (-$192)`. Applied `new_seq: 3`; cash `$3,808.12`, net worth `$4,808.12` |
| 11 | `sim.preview` (blocked case) | `deposit_savings` (`{"amount_local":999999999}`) | Returned `valid: false`, `status: "need_cash"`, `badge_text: "[Need $10.00M]"`, `error_text: "Not enough cash for this action (need $10.00M)."` |
| 12 | `sim.step_until_boundary` | `{"max_ticks":24}` | Executed `2` ticks (`2026-01` -> `2026-03`), paused with `paused_by_interrupt: true`, emitted `sim.tick_delta` push notification. Triggered storylet `intr_pet_care_warning_pet_0_1_1` ("Missed Pet Upkeep Notice" for cat Sora; NYC expenses `$4,324.80/mo` drained cash) |
| 13 | `query.interrupts` & `query.opportunities` | `{"lang":"en"}` | Returned `1` pending interrupt with `catch_up` choice `disabled: true` (`"Not enough cash"`) and `1` opportunity (`opp_0_0`, Local Micro-Venture in New York) |
| 14 | `sim.advance` (while blocked) | `{"ticks":6}` | Properly rejected with `-32005` (`sim: cannot advance while pending interrupts remain unresolved`) |
| 15 | `timeline.save` + Cold Restart + `timeline.list` | Restarted `--serve stdio` on same `--data-dir` | Reopened SQLite cleanly; listed all `4` persisted timelines (`smoke-custom-usa-24` at `head_tick: 2, head_seq: 4`) |
| 16 | `sim.preview` + `sim.apply` (#4) | `resolve_interrupt` (`intr_pet_care_warning_pet_0_1_1`, `choice_id: "defer"`, `expected_seq: 4`, `idempotency_key: "act-resolve-intr-1"`) | Applied `new_seq: 5`, cleared `query.interrupts` to `[]`. Re-sending identical frame returned `deduplicated: true` |
| 17 | `sim.advance` (post-resolve) | `{"ticks":3}` | Executed `2` ticks (`2026-03` -> `2026-05`), paused on next interrupt `intr_desire_pick_hobby_3` ("Restless Evenings") |
| 18 | `timeline.fork` + `timeline.diff` | Forked `smoke-fork-b` at `tick: 4, seq: 6` | Created branch & returned `TimelineDiffWireDTO` (`lca_tick: 4`, `9` scalar metrics) |

---

## 5. Complete Live Command Catalog (`297` Registered Commands)

Extracted verbatim from live `commands.catalog` (`birthseed 2.23.2`).

### 5.1 Category Counts

| Raw `category` | Display Label (`category_label`) | Count |
| :--- | :--- | ---: |
| `business` | Business & Ventures | 14 |
| `career_education` | Career & Education | 11 |
| `civic_crime` | Civic & Underworld | 10 |
| `finance` | Finance & Wealth | 21 |
| `health_lifestyle` | Health & Lifestyle | 16 |
| `housing_mobility` | Housing & Mobility | 15 |
| `social_family` | Social & Family | 19 |
| `core` | Core & System *(broad umbrella for newer/specialized domain commands)* | 191 |
| **Total** | | **297** |

### 5.2 Domain Categories (`106` Commands)

- **`business` (14):** `acquire_firm`, `assign_business_heir`, `assign_business_premises`, `exit_business`, `handover_business`, `modern:cmd:establish_family_office`, `modern:cmd:fund_family_office`, `modern:cmd:launch_proxy_fight`, `modern:cmd:refinance_business_debt`, `modern:cmd:repay_business_debt`, `modern:cmd:take_private_lbo`, `set_business_levers`, `start_business`, `take_business_debt`.
- **`career_education` (11):** `accept_opportunity`, `apply_job`, `enter_civil_union`, `incorporate_side_hustle`, `manage_union`, `modern:cmd:apply_sanctions_license`, `modern:cmd:set_childhood_activity`, `pin_opportunity`, `resign_job`, `toggle_job_search`, `toggle_side_hustle`.
- **`civic_crime` (10):** `apply_civic_appointment`, `cast_election_vote`, `enact_civic_policy`, `found_syndicate_crew`, `join_syndicate`, `lobby_policy`, `manage_syndicate_racket`, `promote_syndicate_rank`, `resign_civic_office`, `syndicate_buyout_clean`.
- **`finance` (21):** `buy_bond`, `church_tax_opt_out`, `contribute_retirement`, `deposit_savings`, `file_bankruptcy`, `invest_angel`, `loan_collection_to_museum`, `modern:cmd:draw_heloc`, `modern:cmd:harvest_tax_loss`, `modern:cmd:repay_heloc`, `modern:cmd:send_remittance_one_off`, `modern:cmd:set_remittance`, `modern:cmd:set_retirement_pursuit`, `pitch_investor`, `prepay_loan`, `refinance_loan`, `retire`, `retire_from_sport`, `sell_bond`, `set_tax_retainer`, `withdraw_retirement`.
- **`health_lifestyle` (16):** `adopt_pet`, `attend_hobby_club`, `attend_therapy`, `biotech_therapy`, `compete_board_tournament`, `compete_olympics`, `drop_hobby`, `enter_competition`, `quit_habit`, `rename_pet`, `set_lifestyle`, `start_hobby`, `toggle_hrt`, `train_pet`, `update_routine_habits`, `upgrade_hobby_tier`.
- **`housing_mobility` (15):** `apply_visa`, `change_housing`, `co_own_property`, `modern:cmd:sponsor_relative_visa`, `open_reverse_mortgage`, `promote_and_relocate`, `relocate`, `renovate_property`, `renovate_property_room`, `repair_property`, `sell_property`, `set_property_decor`, `set_property_rent`, `take_mortgage`, `toggle_property_rental`.
- **`social_family` (19):** `create_child_trust`, `designate_heirloom`, `divorce`, `have_child`, `marry`, `mentor_child`, `modern:cmd:set_child_heritage_plan`, `modern:family_plan`, `pass_to_heir`, `recruit_party_candidate`, `request_family_shelter`, `resolve_child_milestone`, `set_child_care`, `set_child_focus`, `set_child_school`, `set_social_priority`, `social_action`, `toggle_child_extra`, `write_heir_letter`.

### 5.3 Commands Registered Under `core` (`191` Commands, Grouped Functionally)

All commands below carry `"category": "core"` in `commands.catalog`:

- **Simulation Loop, Focus, Agency & Rhythm (14):** `set_cadence`, `set_focus`, `set_life_rhythm`, `resolve_interrupt`, `toggle_autopilot`, `switch_actor`, `add_custom_goal`, `toggle_bucket_goal`, `dismiss_whim`, `confront_fear`, `take_life_vow`, `resolve_vow_crossroads`, `toggle_ritual`, `pin_memory_anchor`.
- **Chronicle, Identity, Belief & Legal Status (14):** `add_journal_note`, `toggle_star_chronicle`, `set_nickname_epitaph`, `change_name`, `change_belief`, `set_pronoun_policy`, `transition_step`, `toggle_discreet_mode`, `register_birth`, `apply_regularization`, `apply_naturalization`, `appeal_deportation`, `attempt_irregular_crossing`, `attempt_defection`.
- **Education, Exams, Research & Career Moves (17):** `enroll_education`, `enroll_apprenticeship`, `set_school_option`, `enter_exam_retake_year`, `apply_semester_exchange`, `start_gap_year`, `take_language_course`, `take_civil_service_exam`, `apply_military_academy`, `publish_paper`, `file_patent`, `spinout_deep_tech`, `negotiate_cola_raise`, `request_ict`, `request_accommodation`, `day_labor`, `apply_welfare`.
- **Finance, Markets, Banking & Estate (26):** `open_mobile_wallet`, `open_bank_account`, `withdraw_savings`, `open_cd`, `redeem_cd`, `swap_retail_fx`, `buy_asset`, `sell_asset`, `modern:sell_all_assets`, `draw_credit_line`, `repay_credit_line`, `draw_sbloc`, `repay_sbloc`, `borrow_moneylender`, `commit_lp_fund`, `offshore_transfer`, `set_household_finance`, `manage_term_life`, `set_will`, `draft_prenup`, `donate_charity`, `create_foundation`, `direct_foundation_grant`, `cancel_subscription`, `buy_item`, `sell_item`.
- **Ventures, Corporate, Real Estate & Operational Verticals (22):** `raise_funding_round`, `recruit_cofounder`, `take_company_public`, `open_foreign_subsidiary`, `launch_franchise_network`, `expand_venue_location`, `set_restaurant_ops`, `start_prototype`, `commercialize_prototype`, `modern:cmd:corporate_buyback`, `modern:cmd:fo_allocate`, `modern:cmd:launch_rd_program`, `modern:cmd:raise_fo_lp_capital`, `modern:cmd:secondary_offering`, `modern:cmd:set_corporate_governance`, `modern:cmd:start_land_development`, `start_self_build`, `advance_self_build_stage`, `establish_homestead`, `tend_homestead`, `switch_alternative_dwelling`, `enter_shelter`.
- **Politics, Governance & Diplomacy (14):** `found_political_party`, `set_party_platform`, `contest_primary`, `declare_candidacy`, `run_campaign`, `campaign_action`, `accept_illicit_campaign_funds`, `draft_legislation`, `negotiate_amendment`, `veto_legislation`, `set_national_budget`, `accept_envoy_mission`, `establish_presidential_foundation`, `publish_political_memoir`.
- **Crime, Legal Defense & Covert Secrets (20):** `commit_offense`, `bribe_official`, `recruit_crew`, `launder_proceeds`, `legal_defense`, `appeal_wrongful_conviction`, `expunge_record`, `set_prison_routine`, `accept_witness_protection`, `file_civil_lawsuit`, `settle_civil_lawsuit`, `resolve_dispute`, `hire_pi`, `corporate_espionage`, `leak_to_press`, `demand_blackmail`, `negotiate_nda`, `counter_intel`, `preemptive_confess`, `cancel_covert_op`.
- **Romance, Family & Social Network (20):** `manage_dating_profile`, `dating_message`, `romance_action`, `fling_encounter`, `start_affair`, `propose_open_relationship`, `add_poly_partner`, `close_relationship`, `separate`, `set_contraception`, `modern:end_parental_leave_early`, `become_foster_parent`, `accept_kinship_guardianship`, `estrange_relative`, `distance_peer`, `set_contact_pin`, `network_give`, `ask_recommendation`, `request_intro`, `respond_reciprocal_care`.
- **Health, Care, Leave & Wellbeing (15):** `preventive_screening`, `cancer_screening`, `visit_clinic_workup`, `toggle_psych_med`, `rehab_program`, `take_medical_leave`, `take_vacation`, `start_sabbatical`, `end_sabbatical_early`, `set_parent_care`, `set_self_elder_care`, `manage_special_needs_care`, `elect_palliative_care`, `donate_blood`, `set_organ_donor_status`.
- **Creative, Sports, Vehicles, Collections & Gambling (25):** `start_creative_project`, `publish_work`, `sell_catalog_rights`, `incorporate_creator_channel`, `set_creator_channel_policy`, `audition_idol`, `idol_lifecycle_action`, `audition_symphony`, `start_passion_project`, `advance_passion_project`, `acquire_collection_piece`, `adopt_favorite_club`, `attend_club_match`, `enter_pro_draft`, `negotiate_sports_contract`, `schedule_bout_or_season`, `sign_sports_endorsement`, `set_commute_mode`, `maintain_vehicle`, `tune_vehicle`, `trade_in_vehicle`, `enter_circuit_race`, `enter_street_race`, `gamble_session`, `toggle_gambling_self_exclusion`.
- **Sandbox Dev Tools (4, Custom Birth non-Ironman only):** `sandbox_adjust_stat`, `sandbox_grant_cash`, `sandbox_teleport_city`, `sandbox_trigger_storylet`.

*(Note: Functional subgroup sums above match the exact `191` `core` commands returned by live `commands.catalog`.)*
