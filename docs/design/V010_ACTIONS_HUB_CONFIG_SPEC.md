# `v0.10.0` Technical & UX Specification: Categorized Actions Hub, On-Demand Mortgage, Modal Minimize Dock & Persistent Settings (`config.yaml`)

- **Target Document Path:** `docs/design/V010_ACTIONS_HUB_CONFIG_SPEC.md`
- **Target Release:** `v0.10.0` (Sizing: `M`, ~16–20 files)
- **Baseline Audited:** `v0.8.1` (`main`, `SimVersion = "0.8.1"`, 186-country UN WPP birth + SimLOD cohort pool) + `v0.8.2` Single Active Primary Residence contract (`docs/architecture/ROADMAP.md`)
- **Locked Deliverables (`docs/architecture/ROADMAP.md` Section 3.7 & RTM #8, #44, #45, #47):**
  1. Categorized 8-Domain Character Actions Hub (`[/]`) with structured upfront `Preview()` badges & proactive `[V: Подарок]` gating.
  2. **[LOCKED]** On-Demand Home Purchase / Mortgage UI Entrypoint wiring existing `sim.CmdTakeMortgage` into `[5] Items -> Real Estate` and `[/]` Actions Hub Housing/Credit category.
  3. **[LOCKED]** Modal Minimize to Opportunities Dock + Auto-Hide Empty Opportunities Panel in `[1] Life`.
  4. **[LOCKED]** Persistent Settings (`~/.config/worldline/config.yaml`, `internal/config`, `[F2]` Settings Modal) including **Global Display Currency** (`Local`/`USD`/`EUR`/`GBP`/`RUB`/`JPY`/`CHF`/`CNY` via live simulation FX rates) and **Global Measurement Units** (`Metric`/`Imperial`).
- **Invariants Preserved:** Strict acyclic package DAG (`AGENTS.md` / `.golangci.yml` `depguard`), 100% bit-exact simulation determinism (`TestDeterminism -count=5`), read-only zero-RNG `Plan()`/`Preview()`, SFC ledger conservation (`VerifyConservation()`), cell-width safety (`ansi.StringWidth`/`ansi.Truncate`), bilingual `en`/`ru` `packcheck` parity, and coverage thresholds (`>= 85%` `internal/config`, `internal/i18n`, & `internal/sim`, `>= 75%` `internal/tui`, `>= 70%` `cmd/worldline`).

---

## 1. Problem Diagnosis (Live `v0.8.1` Audit)

1. **Unstructured Flat Palette (`internal/tui/palette.go`)**:
   - `BuildPaletteItems()` constructs ~35 flat entries directly inside `internal/tui`, hardcoding simulation payloads (`StartBusinessPayload`, `EnrollEducationPayload`, `SocialActionPayload`, etc.) and duplicating `defaultSeedCapital()` logic in the TUI layer.
   - `RenderCommandPaletteModal()` calls `m.Engine.Preview(m.Lang, *it.Preview)` on every row, but `wire.ActionPreviewDTO` only exposes `Valid bool` + prose `ErrorText`. The UI therefore collapses all failures into a single generic `[Locked]` / `[Недоступно]` tag — players cannot tell upfront whether an action requires Age 18+, more cash, a degree, or is on cooldown.
   - Several existing commands (`divorce`, `have_child`, `mentor_intro`, `take_mortgage`, `sell_bond`, `offshore_transfer:repatriate`, `lobby_policy:pro_market_tilt`, `legal_defense:tier=2`) are omitted from the palette altogether, and there is no scalable registration point for `v0.10.2`–`v0.17.2` domains.
2. **Missing Proactive Affordability Gating on `[V: Подарок]` (`internal/tui/views_v01b.go:282-300`, `internal/tui/model.go:1460-1472`, `internal/sim/commands_social.go:75-85`)**:
   - `RenderSocialTab` enables `[V: Send Gift]` / `[V: Подарок]` for any living contact when `Age >= 18`, ignoring whether the player can afford `gift_support` (`25%` of CPI/redenomination-scaled city median formal wage, min `100` minor units).
   - Clicking or pressing `V` with insufficient cash opens the 3-part Action Preview modal only to render a dead `"Action Blocked"` error.
   - `socialActionHandler.Plan()` (`commands_social.go:55-96`) also lacks the `pc.AgeYears < 18` check for `gift_support`, relying solely on a TUI-side check in `handleSocialKey`.
3. **Orphaned On-Demand Mortgage Command (`internal/sim/commands_modern.go:2032-2225`, `internal/tui/items_view.go`)**:
   - `sim.CmdTakeMortgage` (`take_mortgage`) already implements full 20-year fixed-rate underwriting (`policy_rate + 2.5%`, `>= 20%` down payment, `CreditScore >= 580`, `<= 45%` DTI, recourse collateral, SFC conservation), but has **zero UI entrypoint** anywhere in `internal/tui`.
   - Players can only acquire residential property if a random `discount_property` opportunity rolls (`internal/systems/opportunities/system.go:303-304`).
4. **Blocking Modals Trap Inspection & Permanent Empty Opportunities Box (`internal/tui/model.go:337-353, 852-890`, `internal/tui/desk.go:296-311, 413-476`)**:
   - When a blocking decision modal (`ShowInterrupt`, `ActiveOppID`, `ActivePreview`, `ShowEducationModal`) appears, players cannot park it while keeping simulation time paused to inspect finances, jobs, degrees, markets, or contacts across tabs. Pressing `Esc` on Opportunity closes and auto-resumes playback; pressing `Esc` on Action Preview or Education discards the pending decision; pressing `Esc` on Interrupt leaves only an unobtrusive `! 1` badge.
   - `RenderLifeView` (`desk.go:301-311, 413-428`) permanently reserves `3–4` vertical lines for an empty `Opportunities` strip (`"No active opportunities right now."`), starving the centerpiece Life Story Chronicle feed even when zero opportunities exist.
5. **Ephemeral Session Preferences & Hardcoded Display Currency / Units (`cmd/worldline/main.go`, `internal/tui/model.go`, `internal/sim/queries.go`)**:
   - Display language (`--lang`), icon/ASCII mode (`--ascii`, `--nerd-fonts`), turn cadence (`--cadence`), debug logging (`--log-file`), markets mode (`ProMarketsMode`), auto-invest (`AutoInvestMode`), launch birth region (`v0.8.1`), and storyteller pacing (`v0.10.1`) reset on every restart.
   - Monetary values are hardcoded to local residence currency + USD Net Worth with no uniform display currency converter, and no global `metric`/`imperial` unit system exists for property floor areas, city relocation distances, or upcoming health/weather surfaces.

---

## 2. Deliverable 1 — Categorized Character Actions Hub (`internal/sim/queries_actions.go` + `internal/tui/actions_hub.go`)

### 2.1 Zero-Duplicate-Logic Engine Contract (`internal/sim/wire/dto.go`, `internal/sim/commands.go`, `internal/sim/error_l10n.go`)

Every mutating simulation action's availability, badge, and explanation are derived strictly from `CommandHandler.Plan()` via `Engine.Preview(lang, env)` (pure read-only, zero RNG).

#### A. Structured Availability Status (`internal/sim/wire/dto.go`)

Add backward-compatible `omitempty` fields to `wire.ActionPreviewDTO` (zero kernel imports):

```go
type ActionAvailabilityStatus string

const (
	ActionStatusReady       ActionAvailabilityStatus = "ready"
	ActionStatusAgeLocked   ActionAvailabilityStatus = "age_locked"   // [Age 18+] / [С 18 лет]
	ActionStatusNeedCash    ActionAvailabilityStatus = "need_cash"    // [Need €8.4K] / [Нужно €8.4K]
	ActionStatusCooldown    ActionAvailabilityStatus = "cooldown"     // [Cooldown 3m] / [Пауза 3м]
	ActionStatusInProgress  ActionAvailabilityStatus = "in_progress"  // [In Progress] / [В процессе] or [Queued 2m]
	ActionStatusPrereq      ActionAvailabilityStatus = "prereq"       // [Need Degree] / [Нужен диплом]
	ActionStatusCompleted   ActionAvailabilityStatus = "completed"    // [Owned] / [Уже есть] / [Active]
	ActionStatusSandboxOnly ActionAvailabilityStatus = "sandbox_only" // [Sandbox] / [Песочница]
	ActionStatusBlocked     ActionAvailabilityStatus = "blocked"      // [Locked] / [Недоступно]
)

type ActionPreviewDTO struct {
	CommandType      string                   `json:"command_type"`
	Valid            bool                     `json:"valid"`
	Status           ActionAvailabilityStatus `json:"status,omitempty"`
	BadgeText        string                   `json:"badge_text,omitempty"`
	CostText         string                   `json:"cost_text,omitempty"`
	DurationMonths   int                      `json:"duration_months,omitempty"`
	ErrorText        string                   `json:"error_text,omitempty"`
	GuaranteedDeltas []DeltaLineDTO           `json:"guaranteed_deltas,omitempty"`
	Odds             *OddsBreakdownDTO        `json:"odds,omitempty"`
	OnSuccess        []DeltaLineDTO           `json:"on_success,omitempty"`
	OnFailure        []DeltaLineDTO           `json:"on_failure,omitempty"`
}
```

#### B. Typed `ActionBlockedError` (`internal/sim/commands.go`)

```go
// ActionBlockedError carries structured upfront gating metadata from CommandHandler.Plan().
// Unwrap() returns ErrInvalidCommand so all existing errors.Is(err, ErrInvalidCommand) checks remain valid.
type ActionBlockedError struct {
	Status         wire.ActionAvailabilityStatus
	MinAge         int
	MaxAge         int
	RequiredMinor  kernel.Amount     // optional raw minor amount for live DisplayCurrency formatting
	RequiredCcy    kernel.ResourceID // currency of RequiredMinor
	RequiredAmount string            // fallback pre-formatted amount if RequiredMinor == 0
	CooldownMonths int
	PrereqTextEN   string // short badge suffix, e.g. "Degree", "License", "Credit 580+", "Income/DTI"
	PrereqTextRU   string // e.g. "Диплом", "Лицензия", "Рейтинг 580+", "Доход/DTI"
	Detail         string // passed to FormatCommandErrorText for full ErrorText
}

func (e *ActionBlockedError) Error() string { return ErrInvalidCommand.Error() + ": " + e.Detail }
func (e *ActionBlockedError) Unwrap() error { return ErrInvalidCommand }
```

- **Two-Layer Zero-Gap Classification in `Engine.Preview(lang, env)`**:
  1. If `h.Plan()` succeeds: `Status = ActionStatusReady`, `BadgeText = pickLang(ru, "[Ready]", "[Готово]")`, `DurationMonths = e.CommandDurationMonths(env)` (consolidating `decisionDurationMonths` from `internal/tui/model.go:787` + `EstimateCommandExtraMonths` into `internal/sim`).
  2. If `h.Plan()` returns `*ActionBlockedError` (checked via `errors.As`): build exact localized `BadgeText` directly from typed fields (converting `RequiredMinor`/`RequiredCcy` through `e.FormatDisplayMoney` when set so badges honor `display_currency`!):
     - `ActionStatusAgeLocked`: `[Age 18+]` / `[С 18 лет]`, `[Age 55+]` / `[С 55 лет]`, `[Age 12-17]` / `[12-17 лет]`
     - `ActionStatusNeedCash`: `[Need $50K]` / `[Нужно $50K]` (fallback `[Need cash]` / `[Нет средств]`)
     - `ActionStatusCooldown`: `[Cooldown 3m]` / `[Пауза 3м]`
     - `ActionStatusInProgress`: `[In Progress]` / `[В процессе]`
     - `ActionStatusPrereq`: `[Need <Prereq>]` / `[Нужно: <Prereq>]`
     - `ActionStatusCompleted`: `[Owned]` / `[Уже есть]` (or `[Active]` / `[Активно]`)
     - `ActionStatusSandboxOnly`: `[Sandbox]` / `[Песочница]`
  3. If `h.Plan()` returns a legacy plain `ErrInvalidCommand`: deterministic fallback `classifyCommandError(lang, err)` in `internal/sim/error_l10n.go` maps existing strings (age, insufficient funds, cooldown, already enrolled/married/retired/owned, incarcerated, sandbox-only, degree/license/credit/DTI prereqs) so 100% of commands emit structured badges immediately.
- **High-Traffic `Plan()` Upgrades in `v0.10.0`**: Upgrade `takeMortgageHandler.Plan` (Section 3.1), `socialActionHandler.Plan` (adding `AgeYears < 18` gate + `RequiredMinor`/`RequiredCcy` on `gift_support`), `startBusinessHandler.Plan`, `buyItemHandler.Plan`, `enrollEducationHandler.Plan`, `biotechTherapyHandler.Plan`, `lobbyPolicyHandler.Plan`, `offshoreTransferHandler.Plan`, `legalDefenseHandler.Plan`, `relocateHandler.Plan`, `retireHandler.Plan`, `marryHandler.Plan`, `haveChildHandler.Plan`, and `switchActorHandler.Plan` to return `*ActionBlockedError`.

---

### 2.2 Extensible `ActionRegistry` & `QueryActionsHub` (`internal/sim/queries_actions.go`)

#### A. Canonical 8 Domain Categories (Future-Proof for `v0.10.0` – `v0.17.2`)

| # | `ActionCategoryID` | EN Label | RU Label | Compact Label (EN / RU) | `v0.10.0` Actions (Live Commands + Intents) | Future Domain Plug-ins (`v0.10.1` – `v0.17.2`) |
| :-: | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | `career` | Career & Hustles | Карьера и работа | `Career` / `Карьера` | Apply Selected Role, Toggle Job Search `[H]`, Job Hunt Campaign, Voluntary Resign (`v0.8.2`), Voluntary Retire (55+) | `v0.10.2` Side Hustles/Gigs & RSU Vest; `v0.15.1` Trade Unions; `v0.16.0` Raise Negotiation |
| 2 | `education` | Education & Skills | Учёба и навыки | `Edu` / `Учёба` | University Enrollment Modal `[U]`, Night School, Secondary Track (12–17), Licenses & Exams (Shop focus) | `v0.9.0` 18 Faculties / Publish Paper / File Patent; `v0.10.1` Driver's License; `v0.14.0–1` Languages & Study Abroad |
| 3 | `wellness` | Wellness & Life | Здоровье и быт | `Well` / `Быт` | Cycle Life Focus `[F]`, Change Lifestyle Tier `[S]`, Biotech Longevity Therapy (+4y) | `v0.11.0` Vacations, Screening, Therapy, Med Leave, Burnout Sabbatical, Adopt/Care Pet; `v0.11.1` Quit Habit / Rehab; `v0.11.2` Hobbies & Youth Teams |
| 4 | `people` | People & Family | Люди и семья | `People` / `Люди` | Spend Time `[G]`, Send Gift `[V]`, Mentor Intro, Marry `[M]`, Divorce, Have Child `[H]`, Child Schooling (Tutored/Private), Pass to Heir (55+) | `v0.12.0–1` Dating Apps, Dates/Trips, Couples Counseling, Prenups, Contested Divorce; `v0.13.0–3` Social Circles, Fertility/Pregnancy/IVF/Adoption, Formal Wills |
| 5 | `housing_credit` | Housing, Credit & Shop | Жильё, кредиты и магазин | `Housing` / `Жильё` | **Buy Home w/ Mortgage (20% down)**, **Configure Mortgage (20%/30%/50%)**, Toggle Primary/Rental `[R]`, Open Shop & Real Estate `[5]`, Buy Selected Item, Sell Owned Item | `v0.15.0–2` Housing Tiers, Mortgage Refinance, Consumer Credit/Installments, Youth Shop, Repairs/Trade-In, Commercial Real Estate; `v0.16.1` Welfare/Shelter |
| 6 | `business_money` | Business & Money | Бизнес и деньги | `Biz` / `Бизнес` | Start Venture (Self-Run), Start Venture w/ Manager, Venture Pitch Campaign, Toggle GM, Corporate Credit, Sell Business, Buy/Sell Equity, Buy/Sell Bond, Offshore Deposit & Repatriate | `v0.13.3` Family Business Handover & Term Life; `v0.16.2` State Pension & Tax-Advantaged Retirement (`401k`/`IRA`/`ISA`/`CPF`) |
| 7 | `world_civic` | World & Civic | Мир и право | `World` / `Мир` | Move to Selected City `[R]`, Search 1,116 World Cities `[G]`, Lobby: Tax Relief / Ease Controls / Pro-Market, Legal Counsel T1 & T2 | `v0.14.0–3` Work/Investor/DNV/WHV/Asylum Visas, Residency/Citizenship, MNC Transfer, Conscription Deferment/Buyout; `v0.17.0–2` Criminal Paths/Expungement, Catastrophe Insurance, Civic Office / Elections |
| 8 | `system` | System & Tools | Система | `System` / `Система` | Play/Pause `[Space]`, Step 1m `[.]`, Settings `[F2]` (Currency / Units / Config), Progress Graph `[J]`, Life Dossier `[E]`, Details Inspector `[i]`, Language `[L]`, Icon Style `[V]`, Controls Help `[?]`, Sandbox: Switch Character / Fork / Compare | Future export tools (e.g., `v0.18.1` Book Memoir Reader/Export) |

#### B. Registry & Projection API (`internal/sim/queries_actions.go`)

```go
type ActionCategoryID string
type ActionKind string

const (
	ActionKindCommand ActionKind = "command" // Evaluated via Engine.Preview(); confirmed via Action Preview Modal
	ActionKindIntent  ActionKind = "intent"  // Handled directly by client UI (open modal, switch view, toggle playback)
)

// ActionHubContext supplies client cursor hints and active decision queue state without leaking TUI types into sim.
type ActionHubContext struct {
	SelectedCareerDefID   string
	SelectedBusinessID    kernel.EntityID
	SelectedSectorID      string
	SelectedMarketID      kernel.EntityID
	SelectedBondCountryID kernel.EntityID
	SelectedContactID     kernel.EntityID
	SelectedCityID        kernel.EntityID
	SelectedItemDefID     string
	SelectedPropertyID    kernel.EntityID
	IsSandbox             bool
	QueuedCommandTypes    map[string]int // cmdType -> remaining months in client DecisionQueue
}

type ActionSpec struct {
	ID           string
	Category     ActionCategoryID
	Order        int
	Kind         ActionKind
	Title        string
	Subtitle     string // e.g. "Berlin · €8.4K" or selected contact/role name
	Keywords     string // bilingual EN+RU search keywords
	Shortcut     string // optional hint e.g. "[H]", "[U]", "[M]", "[F2]"
	Command      *kernel.CommandEnvelope
	IntentID     string
	SandboxOnly  bool
	IntentStatus wire.ActionAvailabilityStatus
	IntentBadge  string
	IntentReason string
}

type ActionProvider func(e *Engine, lang string, ctx ActionHubContext) []ActionSpec

type ActionRowView struct {
	ID             string
	Category       ActionCategoryID
	Kind           ActionKind
	Title          string
	Subtitle       string
	Keywords       string
	Shortcut       string
	Command        *kernel.CommandEnvelope
	IntentID       string
	Valid          bool
	Status         wire.ActionAvailabilityStatus
	BadgeText      string // "[Ready]", "[Age 18+]", "[Need €8.4K]", "[Cooldown 3m]", "[In Progress]"
	DetailText     string // Full localized block reason OR concise cost/duration/odds summary
	DurationMonths int
}

type ActionCategoryView struct {
	ID         ActionCategoryID
	Index      int    // 1..8
	Title      string // Localized full category name
	ShortTitle string // Localized compact label for 80x24 grid
	ReadyCount int
	TotalCount int
	Actions    []ActionRowView
}

type ActionsHubView struct {
	Categories []ActionCategoryView // Always length 8 in deterministic canonical order
	TotalReady int
	TotalCount int
}
```

- **Registration on `sim.Engine` (`internal/sim/engine.go`)**:
  - `e.actionProviders []registeredActionProvider` (slice preserving deterministic registration order — zero map iteration).
  - `e.RegisterActionProvider(id string, p ActionProvider)` called during `NewModernEngine()` in `bootstrap.go` for the 8 built-in domain providers (`registerModernActionProviders()`).
  - Any future release (`v0.10.2`–`v0.17.2`) registers its new commands via `e.RegisterActionProvider("wellness", ...)` with **zero TUI file changes**.
- **Evaluation Rules in `QueryActionsHub(lang, ctx)`**:
  - For every `ActionKindCommand`: calls `prev := e.Preview(lang, *spec.Command)` once; maps `prev.Valid`, `prev.Status`, `prev.BadgeText`, `prev.DurationMonths`.
  - If `rem := ctx.QueuedCommandTypes[spec.Command.Type]; rem > 0`: overrides `Status = ActionStatusInProgress`, `Valid = false`, `BadgeText = fmt.Sprintf(pickLang(ru, "[Queued %dm]", "[В плане %dм]"), rem)`, `DetailText = pickLang(ru, "Already scheduled in Planned Queue.", "Уже запланировано в очереди решений.")`.
  - If `prev.Valid`: synthesizes a crisp 1-line `DetailText` from `prev.DurationMonths`, first `GuaranteedDeltas` item, and `Odds.FinalOdds` (if stochastic), e.g., `"2m · Down -€48.0K · €1,320/mo · Opens Action Preview"`.
  - If `!prev.Valid`: sets `DetailText = prev.ErrorText` (zero raw Go errors or internal IDs).
  - Inside each category, rows preserve deterministic `Order` (zero layout shift when cash fluctuates). During cross-category fuzzy search (`HubQuery != ""`), matches rank deterministically by `(FuzzyMatchScore desc, Valid desc, CategoryIndex asc, Order asc)`.
- **Active Context Defaults**: When a client cursor hint is empty (e.g., player opens Hub from `[1] Life` without visiting `[2] Career`), each provider picks a sensible deterministic fallback (e.g., first eligible career on `JobBoardDefIDs`, first alive contact, first non-current active city, current residence city home mortgage quote, home equity/bond) and embeds the target name in `Subtitle` so the player always sees *what* the action targets.

---

### 2.3 Always-Accessible Entry Points & HUD Integration (`internal/tui/hud.go`, `internal/tui/model.go`)

- **Top Bar Line 3 (`Y = 2`) Right-Aligned Tools** (strictly preserves 3-line HUD invariant from `VISUAL_GUIDELINES.md` and leaves Line 1 `Y=0` untouched so existing `[EN]` click coordinates at `X=118, Y=0` never shift):
  - Wide (`width >= 100`): `[/: Actions]` (`[/: Действия]`, 13 cells) + `" "` + `[F2: Settings]` (`[F2: Настройки]`, 15 cells) right-aligned via `joinLeftRight(tabStrip, rightTools, width)`.
    - Width audit at `100x30` RU (worst-case underage lock): `[1] Жизнь   [2] Карьера и финансы (18+)   [3] Люди и мир` (`57`) + `1` + `13` + `1` + `15` = **`87 <= 100`**.
  - Compact (`80 <= width < 100`): `[/ Actions]` (`[/ Действия]`, 12 cells) + `" "` + `[F2]` (`4` cells).
    - Width audit at `80x24` RU (worst-case underage lock): `[1] Жизнь  [2] Карьера и финансы (18+)  [3] Люди и мир` (`55`) + `1` + `12` + `1` + `4` = **`73 <= 80`**.
  - Both buttons register exact `m.addHit(...)` boxes using `ansi.StringWidth`.
- **Bottom Footer (`Y = height - 1`)**:
  - Keeps `[/] Actions · [F2] Settings` visible and registers a clickable `addHit` on both segments.
- **Global Hotkeys**:
  - Open Actions Hub: `/`, `Ctrl+P`, `Ctrl+K` (all layout-independent on QWERTY & Russian ЙЦУКЕН; `Ctrl+P`/`Ctrl+K` work natively on Cyrillic layout without shifting).
  - Open Settings Modal: `F2` (add `case tea.KeyF2: return "f2"` to `NormalizeKey` in `internal/tui/keymap.go`).

---

### 2.4 Keyboard, Cyrillic Parity & Mouse Hit-Testing Contract (`internal/tui/actions_hub.go`, `internal/tui/mouse.go`)

#### Input State Machine (Layer 1 Modal — Traps Raw `tea.KeyMsg` Before `NormalizeKey`)

Model fields added to `tui.Model`:
```go
ShowActionsHub    bool
HubCategoryIdx    int    // 0..7
HubActionCursor   int    // index within active category (or global search results)
HubFocusLeft      bool   // true = left category pane focused (Wide only); false = right actions pane (default)
HubSearchMode     bool   // true when actively typing search query (digits append to query)
HubQuery          string
```

- **Browse Mode (`HubQuery == "" && !HubSearchMode`, default on open)**:
  - `1`..`8`: jump immediately to Category `1..8`, reset `HubActionCursor = 0`, focus actions pane.
  - `Tab` / `Shift+Tab`: cycle Category `+1` / `-1` modulo `8`, reset `HubActionCursor = 0`.
  - `Left` / `Right`: at Wide (`>= 100`), switch focus between Left Category pane and Right Actions pane; at Compact (`< 100`), cycle Category `-1` / `+1`.
  - `Up` / `Down` / `Ctrl+P` / `Ctrl+N`: move cursor in active pane (Left Categories if `HubFocusLeft`, Right Actions otherwise).
  - `/` or `Ctrl+F`: enter explicit Search Mode (`HubSearchMode = true`) so leading digits (`186`, `401k`) type into `HubQuery`.
  - Any Unicode letter rune (`unicode.IsLetter(r)` — Latin OR Cyrillic, raw un-normalized): appends to `HubQuery`, sets `HubSearchMode = true`, resets `HubActionCursor = 0`, switches right pane to ranked cross-category fuzzy search.
  - `Enter`:
    - If `HubFocusLeft`: moves focus to Right Actions pane (`HubFocusLeft = false`).
    - Otherwise executes selected action:
      - `ActionKindCommand` & `Valid`: closes Hub, calls `m.queuePreview(*act.Command)` (always routes through 3-part Action Preview modal).
      - `ActionKindCommand` & `!Valid`: keeps Hub open, flashes `m.StatusMsg = act.DetailText` in Hub detail footer (zero dead error modal).
      - `ActionKindIntent` & `Valid`: closes Hub and dispatches `m.executeHubIntent(act.IntentID)`.
  - `Esc`: closes Hub cleanly, clears `HubQuery`/`HubSearchMode`, restores auto-play via `maybeResumeAutoPlay()`.
- **Search Mode (`HubSearchMode || HubQuery != ""`)**:
  - All printable runes (`tea.KeyRunes`, `tea.KeySpace`) including digits and Cyrillic append directly to `HubQuery` (Layer-1 text trap: never triggers `q`, `l`, `1-8`).
  - `Backspace`: pops last Unicode rune; when `HubQuery` becomes `""`, exits `HubSearchMode` back to Browse Mode.
  - `Ctrl+U`: clears `HubQuery` and exits `HubSearchMode`.
  - `Up` / `Down` / `Ctrl+P` / `Ctrl+N`: navigate ranked search matches.
  - `Tab` / `Shift+Tab`: cycle category scope filter (`All` or stay global while clearing search on category click).
  - `Enter`: executes highlighted match (same Preview/blocked gating rules as Browse Mode).
  - `Esc`: closes Hub immediately and resets `HubQuery = ""` (matches single-Esc modal muscle memory and existing `layout_test.go` expectations).
- **Mouse Support (`actions_hub.go` + `mouse.go`)**:
  - Centered modal coordinates calculated strictly with `modalW := lipgloss.Width(modal)`, `modalH := strings.Count(modal, "\n") + 1`, `startX := maxInt((width-modalW)/2, 0) + 3`, `startY := maxInt((height-modalH)/2, 0) + 2` (matching `ModalBox` border `1` + padding `1, 2`).
  - Click search input bar (`Y = startY + 1`): activates `HubSearchMode = true`.
  - Click any of the 8 Category rows (Wide left pane) or 8 Category cells (Compact 2×4 grid): sets `HubCategoryIdx`, clears `HubQuery`/`HubSearchMode`, resets `HubActionCursor = 0`, sets `HubFocusLeft = false`.
  - Click any visible Action row:
    - If `Valid`: selects and triggers it (opens 3-part Action Preview modal or runs UI intent).
    - If `!Valid`: selects it and sets `m.StatusMsg = act.DetailText` (surfaces exact localized block reason without closing Hub).
  - Click `[Esc: Close]` footer button (or `[Clear]` when searching): closes Hub / clears search.
  - Mouse wheel (`handleWheel`): scrolls `HubActionCursor` (or `HubCategoryIdx` if `HubFocusLeft`).

#### Semantic Badge Color Mapping (`internal/tui/styles.go`)

| `ActionAvailabilityStatus` | Style Token | EN Badge Example | RU Badge Example |
| :--- | :--- | :--- | :--- |
| `ready` | `Theme.Positive` (or `Theme.Badge` for Intents) | `[Ready]` / `[Open]` | `[Готово]` / `[Открыть]` |
| `in_progress` | `Theme.Badge` | `[In Progress]` / `[Queued 2m]` | `[В процессе]` / `[В плане 2м]` |
| `need_cash` | `Theme.Warning` | `[Need €8.4K]` | `[Нужно €8.4K]` |
| `cooldown` | `Theme.Warning` | `[Cooldown 3m]` | `[Пауза 3м]` |
| `age_locked` | `Theme.Locked` | `[Age 18+]` / `[Age 55+]` | `[С 18 лет]` / `[С 55 лет]` |
| `prereq` | `Theme.Locked` | `[Need Degree]` / `[Need Credit 580+]` | `[Нужен диплом]` / `[Рейтинг 580+]` |
| `completed` | `Theme.Muted` | `[Owned]` / `[Active]` | `[Уже есть]` / `[Активно]` |
| `sandbox_only` | `Theme.Locked` | `[Sandbox]` | `[Песочница]` |
| `blocked` | `Theme.Locked` | `[Locked]` | `[Недоступно]` |

---

### 2.5 Wireframe Mockups (`120x36` Wide 2-Pane & `80x24` Compact Responsive)

#### A. Wide Viewport `120x36` (Modal Outer `106×26`, Inner `100×22`: Left `29` + ` │ ` + Right `68`)

```text
╭────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│                                                                                                        │
│  Character Actions Hub [/ · Ctrl+P]                                                 17 ready · 36 all  │
│  > Type to search all actions (EN/RU), or pick a category [1-8]...                                     │
│  ────────────────────────────────────────────────────────────────────────────────────────────────────  │
│  CATEGORIES             29 │ Housing, Credit & Shop — 4 ready / 6                                      │
│    [1] Career & Hustles 3/5│ > Buy Home w/ Mortgage · Berlin (20% down: €42.0K)               [Ready]  │
│    [2] Education        2/4│   Configure Mortgage (20% / 30% / 50% · Primary/Rental) [M]       [Open]  │
│    [3] Wellness & Life  2/3│   Toggle Primary / Rental · Berlin Residence [R]                 [Locked] │
│    [4] People & Family  4/7│   Open Shop & Real Estate Catalog [5]                             [Open]  │
│  > [5] Housing & Credit 4/6│   Buy Selected Item · Laptop (€1,200)                            [Ready]  │
│    [6] Business & Money 4/8│   Sell Owned Item                                                [Locked] │
│    [7] World & Civic    2/6│                                                                           │
│    [8] System & Tools 10/10│                                                                           │
│                            │                                                                           │
│  Berlin · Age 27           │                                                                           │
│  Cash: €54.2K · Queue: 0   │                                                                           │
│  ────────────────────────────────────────────────────────────────────────────────────────────────────  │
│  Ready · 2m · €210,000 (68 m²) · Down -€42,000 · €1,180/mo @ 5.7% (20y) · Opens Action Preview         │
│  ────────────────────────────────────────────────────────────────────────────────────────────────────  │
│  [1-8/Tab] Category · [←/→] Pane · [↑/↓/Click] Select · [Enter] Run · [Type] Filter       [Esc: Close] │
│                                                                                                        │
╰────────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

*(At `100x30`, the same 2-pane layout contracts smoothly to Modal Outer `94×24`, Inner `88×20`: Left `26` + ` │ ` + Right `59`.)*

#### B. Compact Viewport `80x24` (Modal Outer `76×22`, Inner `70×18`: 2×4 Category Grid + Full-Width `70`-Cell List)

```text
╭──────────────────────────────────────────────────────────────────────────╮
│                                                                          │
│  Actions Hub [/]                                            17/36 ready  │
│  > Type to filter all actions (EN/RU)...                                 │
│   [1] Career 3    [2] Edu 2         [3] Well 2        [4] People 4       │
│  >[5] Housing 4   [6] Biz 4         [7] World 2       [8] System 10      │
│  ──────────────────────────────────────────────────────────────────────  │
│  > Buy Home w/ Mortgage · Berlin (€42K down)                   [Ready]   │
│    Configure Mortgage (20%/30%/50%) [M]                         [Open]   │
│    Toggle Primary / Rental [R]                                [Locked]   │
│    Open Shop & Real Estate [5]                                  [Open]   │
│    Buy Selected Item · Laptop (€1,200)                         [Ready]   │
│    Sell Owned Item                                            [Locked]   │
│  ──────────────────────────────────────────────────────────────────────  │
│  Ready · 2m · €210K (68 m²) · Down -€42K · €1,180/mo @ 5.7%              │
│  ──────────────────────────────────────────────────────────────────────  │
│  [1-8/Tab] Cat · [↑/↓] Pick · [Enter] Run · [Type] Filter  [Esc: Close]  │
│                                                                          │
╰──────────────────────────────────────────────────────────────────────────╯
```

---

### 2.6 Proactive `[V: Подарок]` Affordability Gating on `[3] People & Family`

1. **`internal/sim/commands_social.go`**:
   - Extract shared helper `func (e *Engine) giftSupportCost(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent) kernel.Amount` (`25%` of `ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])`, floor `100`).
   - In `socialActionHandler.Plan()`:
     - For `p.Kind == "gift_support"`: check `pc.AgeYears < 18` -> return `&ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}`.
     - If `!canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, gift)` -> return `&ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: gift, RequiredCcy: cc.Currency, Detail: fmt.Sprintf("insufficient funds for gift_support (%s required)", h.eng.FormatDisplayMoney(gift, cc.Currency))}`.
2. **`internal/sim/queries.go` (`SocialView` & `QuerySocial`)**:
   - Add fields to `SocialView`:
     ```go
     GiftCostLocal kernel.Amount
     GiftCurrency  kernel.ResourceID
     GiftCostText  string // formatted via e.FormatDisplayMoney(gift, cc.Currency)
     CanAffordGift bool
     ```
   - Populate using the exact `giftSupportCost` + `canAffordWithAutoFX` helpers (zero duplicated formula).
3. **`internal/tui/views_v01b.go` (`RenderSocialTab`) & `internal/tui/model.go` (`handleSocialKey`)**:
   - Compute `canGift := canInteract && soc.CanAffordGift`.
   - Button text includes upfront gift amount:
     - Wide: `[V: Send Gift · €850]` / `[V: Подарок · €850]`
     - Compact: `[V: Gift €850]` / `[V: Подарок €850]` (total Russian bar width `<= 71` cells at `80x24`).
   - When `!canGift`, render button with `m.Theme.Locked` and omit click hit-box (`enabled: canGift`).
   - In `handleSocialKey("v")`: if `!soc.CanAffordGift`, set localized `m.StatusMsg` (`"Not enough cash to send a gift (need " + soc.GiftCostText + ")."` / `"Недостаточно средств для подарка (нужно " + soc.GiftCostText + ")."`) and return `m, nil` without opening Action Preview.

---

## 3. Deliverable 2 — On-Demand Home Purchase & Mortgage UI (`sim.CmdTakeMortgage`) [LOCKED]

> **Locked Contract (`ROADMAP.md` RTM #47):** Remove the random `discount_property` opportunity bottleneck by wiring existing `sim.CmdTakeMortgage` (`internal/sim/commands_modern.go:2032-2225`) directly into **`[5] Items -> Real Estate`** (`TabItems`) and **`[/]` Actions Hub (`[5] Housing, Credit & Shop`)**. Full multi-tier housing/ARM/refinance deepening remains cleanly scoped to `v0.15.0`.

### 3.1 Canonical Market Quote & Underwriting Contract (`internal/sim/commands_modern.go`, `internal/sim/queries.go`)

1. **Deterministic Residence Home Quote (`EstimateCityHomeQuote` in `internal/sim/commands_modern.go`)**:
   - Computes standard market residential home terms strictly from live city/country state (pure read-only, zero RNG, zero duplicated math in TUI):
     - **Market Purchase Price (local minor units):**
       $$\text{PurchasePrice}_{\text{local}} = \max\!\left(\operatorname{round}\!\left(60 \cdot \text{ScaledNominalAmount}(\text{city.MedianFormalWage},\, \text{cc.CPIIndex},\, \text{redenom}) \cdot \operatorname{clamp}(\text{city.PropertyIndex},\, 0.45,\, 3.50)\right),\, 500\_000\right)$$
       *(60× monthly median formal wage = 5.0× annual local median wage scaled by live `PropertyIndex` and CPI/redenomination, matching the 5× multiple already used by `discount_property` at `opportunities/system.go:303` + `commands_modern.go:1969` without the discount-opportunity RNG gate.)*
     - **Estimated Typical Unit Area (canonical Metric `m²`):**
       $$\text{FloorAreaSqm} = \operatorname{clamp}\!\left(\operatorname{round}\!\left(78.0 - 16.0 \cdot (\text{city.PropertyIndex} - 1.0)\right),\, 42,\, 115\right)$$
       *(Rendered strictly via `i18n.FormatArea(sqm, units, lang)` so `Metric` displays e.g. `68 m²` / `68 м²` and `Imperial` displays `732 sq ft` / `732 кв. футов`.)*
     - **Down-Payment Presets:** `20%` (default statutory minimum), `30%`, and `50%` (enabling cash-rich or moderate-income buyers to pass the `45%` DTI check by reducing monthly debt service).
     - **Interest Rate & Amortization:** Identical to `takeMortgageHandler.Plan()` (`annualRate = clampFloat(policyRate + 0.025, 0.02, 0.45)`, `termMonths = 240`, exact level-payment annuity formula).
     - **Default Occupancy (`DefaultIsPrimary`):** `true` if the actor has no owned primary home in `ResidenceCityID`; `false` (rental investment) otherwise.
2. **Structured `*ActionBlockedError` Gating in `takeMortgageHandler.Plan()` (`commands_modern.go:2058-2135`)**:
   - `pc.AgeYears < 18` -> `ActionStatusAgeLocked` (`MinAge: 18`) -> `[Age 18+]` / `[С 18 лет]`.
   - `pc.LegalStatus == LegalStatusIncarcerated` -> `ActionStatusBlocked`.
   - `Clock.Tick < MortgageLockUntilTick || Clock.Tick < BankruptUntilTick` -> `ActionStatusCooldown` (`CooldownMonths: int(lockUntil - Clock.Tick)`) -> `[Cooldown Nm]` / `[Пауза Nм]`.
   - `CreditScore < 580` -> `ActionStatusPrereq` (`PrereqTextEN: "Credit 580+"`, `PrereqTextRU: "Рейтинг 580+"`).
   - `!canAffordWithAutoFX(..., p.DownPayment)` -> `ActionStatusNeedCash` (`RequiredMinor: p.DownPayment`, `RequiredCcy: cc.Currency`) -> `[Need <Down>]` / `[Нужно <Down>]`.
   - `monthlyPayment + existingDebtLocal > maxAllowedDebt` (including unemployed `monthlyIncomeLocal == 0`) -> `ActionStatusPrereq` (`PrereqTextEN: "Income/DTI"`, `PrereqTextRU: "Доход/DTI"`) with localized `Detail` reporting exact monthly payment vs `45%` salary cap (formatted in `DisplayCurrency`).
3. **Single Active Primary Residence Invariant (`v0.8.2` Parity)**:
   - In `takeMortgageHandler.Execute()` (`commands_modern.go:2171-2225`): when `p.IsPrimary == true`, iterate actor's existing owned `KindProperty` entities in ID-sorted order and demote any prior `IsPrimary == true` property to `IsPrimary = false, ManagedByAgency = true` before attaching the new primary home, guaranteeing at most one active `★ Home` (`★ Наш дом`) at all times.
4. **Projection Extension on `sim.ItemsView` (`internal/sim/queries.go:218`)**:
   ```go
   type MortgagePresetRow struct {
       DownPct            int                   // 20, 30, 50
       DownPaymentLocal   kernel.Amount
       MonthlyPaymentLocal kernel.Amount
       DownPaymentText    string                // formatted via DisplayCurrency
       MonthlyPaymentText string                // formatted via DisplayCurrency
       Preview            wire.ActionPreviewDTO // live Engine.Preview() for this preset
   }

   type HomeMortgageQuoteView struct {
       CityID             kernel.EntityID
       CityName           string
       Currency           kernel.ResourceID
       PurchasePriceLocal kernel.Amount
       PurchasePriceText  string // formatted via DisplayCurrency
       FloorAreaSqm       float64
       FloorAreaText      string // formatted via MeasurementUnits ("68 m²" / "732 sq ft")
       AnnualRate         float64
       TermMonths         int    // 240
       DefaultIsPrimary   bool
       CreditScore        float64
       Presets            []MortgagePresetRow // [20%, 30%, 50%]
   }
   ```
   Attach `HomeQuote *HomeMortgageQuoteView` (populated whenever actor is alive in a valid residence city) and `CashCurrency kernel.ResourceID` onto `sim.ItemsView`.

### 3.2 Entrypoint 1 — `[5] Items -> Real Estate` (`internal/tui/items_view.go`, `internal/tui/mortgage_modal.go`, `internal/tui/model.go`)

*(Note: `TabItems` is the 4th sub-tab under `[2] Career & Money` — `Jobs | Businesses | Markets | Items` — referenced in the roadmap as `[5] Items`. Every adult `Age >= 18` can access Real Estate immediately regardless of whether they already own gear or property.)*

- **Top Action Bar (`RenderItemsTab`, `Y = 4`)**:
  - Add `[M: Buy Home]` (`[M: Купить жильё]`, Compact `80x24`: `[M: Home]` / `[M: Жильё]`) right after `[Enter: Buy Selected]`.
  - Styled `m.Theme.Positive` if any preset in `items.HomeQuote.Presets` is `Preview.Valid`; otherwise `m.Theme.Warning` (still clickable so pressing `M` / clicking opens the Mortgage Configurator showing the exact live underwriting breakdown and whether `30%` or `50%` down qualifies!).
  - Width audit at `80x24` RU: `[Enter: Купить]  [M: Жильё]  [S: Продать]  [R: Аренда]` = **`54 <= 80` cells**.
- **Always-Visible `Homes & Real Estate` Section (Left Pane of `RenderItemsTab`)**:
  - Always renders `Homes & Real Estate` (`Недвижимость`) even when `len(items.OwnedProperties) == 0` (removing the old `if len(items.OwnedProperties) > 0` gate at `items_view.go:93`).
  - Displays owned homes (with `★ Primary` / `Rental` badge + formatted value in `DisplayCurrency`), followed by the live clickable on-demand market card:
    `+ Buy Home · Berlin (€210,000 · 68 m² · 20% down €42,000)  [Ready]`
  - Clicking this row or pressing `M` (Cyrillic `ь` -> `"m"`) calls `m.OpenMortgageModal()`.
- **Compact Home Mortgage Configurator Modal (`internal/tui/mortgage_modal.go`)**:
  - Model fields: `ShowMortgageModal bool`, `MortPresetCursor int` (`0..2` for `20%/30%/50%`), `MortIsPrimary bool` (defaults to `quote.DefaultIsPrimary`).
  - Displays:
    - Residence City, Market Home Price (`DisplayCurrency`), Estimated Floor Area (`MeasurementUnits`), Fixed APR (`policy_rate + 2.5%`, `20y / 240m`), Player Credit Score & Cash.
    - 3 selectable down-payment rows (`20%`, `30%`, `50%`) each showing live Down Payment, Monthly Payment, and live `Engine.Preview()` status badge (`[Ready]`, `[Need €63K]`, `[Need Income/DTI]`, `[Need Credit 580+]`).
    - Occupancy toggle `[T: Primary Home / Rental Investment]` (`[T: Основное жильё / Под аренду]`) — noting when `Primary` replaces an existing primary residence.
  - Controls:
    - `Up`/`Down` (or click preset row): choose `20% / 30% / 50%`.
    - `T` (or click occupancy toggle): switch `MortIsPrimary`.
    - `Tab` / click `[Tab: Minimize]`: parks modal in Opportunities Dock while keeping time paused (Section 4).
    - `Enter` (or click `[✓ Preview Mortgage]`): if selected preset `Preview.Valid`, closes `ShowMortgageModal` and calls `m.queuePreview(CmdTakeMortgage)` -> opens canonical 3-part **Action Preview Modal** (`2m` implementation duration in Planned Queue). If `!Preview.Valid`, flashes localized `Preview.ErrorText` in modal footer without leaving the configurator.
    - `Esc`: closes modal cleanly and calls `maybeResumeAutoPlay()`.
  - Viewport Fit: Outer `76×19` (Compact `80x24`) / `82×20` (Wide `120x36`), zero overflow in EN & RU.

```text
╭────────────────────────────────────────────────────────────────────────────╮
│  Buy Home — Residential Mortgage (Berlin)                [Tab: Minimize]   │
│  ────────────────────────────────────────────────────────────────────────  │
│  Market Price: €210,000 · Area: ~68 m² · Fixed 5.7% APR (20y / 240m)       │
│  Your Cash: €54,200 · Credit Score: 710 (min 580) · Max DTI: 45%           │
│                                                                            │
│  Select Down Payment Tier:                                                 │
│  > [1] 20% Down · €42,000 down · €1,180/mo                        [Ready]  │
│    [2] 30% Down · €63,000 down · €1,032/mo                  [Need €63.0K]  │
│    [3] 50% Down · €105,000 down · €737/mo                  [Need €105.0K]  │
│                                                                            │
│  Occupancy [T]: (●) Primary Home (replaces rent)   ( ) Rental Investment   │
│  ────────────────────────────────────────────────────────────────────────  │
│  [✓ Preview Mortgage (Enter)]   [T: Primary/Rental]   [Esc: Close]         │
╰────────────────────────────────────────────────────────────────────────────╯
```

### 3.3 Entrypoint 2 — `[/]` Actions Hub (`[5] Housing, Credit & Shop`)

- Category `[5]` (`housing_credit`) registers two complementary housing entries via `registerModernActionProviders()`:
  1. **`buy_home_mortgage` (`ActionKindCommand`)**: pre-wired `sim.CmdTakeMortgage` with `20%` down payment and `DefaultIsPrimary` for `ResidenceCityID`; evaluated via `Engine.Preview()` for immediate upfront badges (`[Ready]`, `[Need €42K]`, `[Need Credit 580+]`, `[Need Income/DTI]`, `[Age 18+]`). Selecting when `[Ready]` opens the 3-part Action Preview directly.
  2. **`open_mortgage_picker` (`ActionKindIntent`)**: `"Configure Home Mortgage (20%/30%/50%)"` / `"Настроить ипотеку (20%/30%/50%)"`; opens `ShowMortgageModal` directly from any tab (`[1] Life`, `[2] Career`, `[3] World`) so players can adjust down payment or switch `Primary/Rental` without leaving their current context.

---

## 4. Deliverable 3 — Modal Minimize to Opportunities Dock & Auto-Hide Empty Opportunities Panel [LOCKED]

> **Locked Contract (`ROADMAP.md` Section 3.7 & RTM #44):** Players can minimize **any active blocking decision modal** into the Opportunities Dock while keeping the simulation strictly paused, freely inspect every tab (`[1] Life`, `[2] Career & Money`, `[3] People & World`, `[i]` Drawer, `[J]` Graph, `[E]` Dossier, `[F2]` Settings), and then reopen & resolve the decision from the Opportunities Dock (or HUD pill). Whenever **zero active opportunities AND zero minimized modals** exist, the Opportunities panel in `[1] Life` **automatically hides**, reclaiming its vertical space for the Life Story feed.

### 4.1 Minimizable Modal Scope & UI State Model (`internal/tui/model.go`)

- **Pure UI State (Zero Simulation Mutation):** Minimized modals are stored exclusively on `tui.Model` (never inside `WorldState`), preserving 100% save/replay/determinism parity.
- **Data Structures (`internal/tui/model.go`):**
  ```go
  type MinimizedModalKind string

  const (
      MinModalInterrupt   MinimizedModalKind = "interrupt"   // Blocking Life Event (PendingInterrupts[0])
      MinModalOpportunity MinimizedModalKind = "opportunity" // Multi-choice Opportunity (ActiveOppID)
      MinModalPreview     MinimizedModalKind = "preview"     // 3-part Action Preview (PendingCmd + ActivePreview)
      MinModalEducation   MinimizedModalKind = "education"   // 3-step University Enrollment wizard
      MinModalMortgage    MinimizedModalKind = "mortgage"    // On-demand Home Mortgage configurator
  )

  type eduModalSnapshot struct {
      Step          int
      TierCursor    int
      FacultyCursor int
      SpecCursor    int
      MinorCursor   int
      UseLoan       bool
  }

  type mortModalSnapshot struct {
      PresetCursor int
      IsPrimary    bool
  }

  type MinimizedModal struct {
      Kind           MinimizedModalKind
      RefID          string // Interrupt.ID or Opportunity.ID (empty for singletons)
      TitleEN        string
      TitleRU        string
      Cursor         int // InterruptCursor or OppChoiceCursor
      SavedCmd       *kernel.CommandEnvelope
      SavedPreview   *wire.ActionPreviewDTO
      SavedEdu       *eduModalSnapshot
      SavedMortgage  *mortModalSnapshot
  }
  ```
- Add `MinimizedModals []MinimizedModal` to `tui.Model`.
- **Classification of All Modals:**
  - **Minimizable Blocking Decision Modals (5):**
    1. `ShowInterrupt` (`PendingInterrupts[0]` — Life Events, Interview Outcomes, Layoff Notice, Promotion Fork)
    2. `ActiveOppID != ""` (Multi-choice Opportunity Decision Dialog)
    3. `ActivePreview != nil || PendingCmd != nil` (3-Part Action Preview Modal)
    4. `ShowEducationModal` (3-Step University Enrollment Wizard)
    5. `ShowMortgageModal` (Home Purchase / Mortgage Configurator)
  - **Non-Minimizable Screens / Utility Overlays:** `TooSmall`, `LaunchFork`, `EndScreen` (fullscreen lifecycle gates) and `Help`, `Settings`, `ActionsHub`, `GlobalSearch`, `JournalGraph`, `LifeReview`, `Diff` (inspection/tool overlays that can be freely opened while another decision is minimized!).

### 4.2 Minimize, Pause-Lock & Reopen State Machine (`internal/tui/model.go`, `internal/tui/modals.go`, `internal/tui/education_modal.go`, `internal/tui/mortgage_modal.go`)

1. **Triggering Minimize (Keyboard + Mouse + Cyrillic Parity):**
   - Every minimizable modal renders a clickable right-aligned header pill: **`[Tab: Minimize]`** / **`[Tab: Свернуть]`** (compact `80x24`: `[Tab: Park]` / `[Tab: Свернуть]`).
   - Pressing `Tab` (layout-independent on QWERTY & Russian ЙЦУКЕН) or `-` / `_` inside any of the 5 minimizable modals calls `m.MinimizeActiveModal()`.
   - Additionally, pressing `Esc` inside `RenderInterruptModal` calls `m.MinimizeActiveModal()` (replacing the legacy silent hide at `model.go:856-858` so minimized Life Events always appear prominently in the Opportunities Dock and HUD!).
   - On Opportunity, Action Preview, Education, and Mortgage modals, `Esc` keeps its standard Cancel/Back behavior while `Tab` / click `[Tab: Minimize]` explicitly parks the modal without losing selections.
   - `MinimizeActiveModal()` snapshots active modal state, deduplicates by `(Kind, RefID)` (prepending to `m.MinimizedModals`), clears the active modal display flag, keeps `m.Playing = false` (preserving `m.ResumeAfterModal`!), and sets localized `m.StatusMsg` (`"Decision minimized to Opportunities Dock (paused). Inspect any tab and reopen when ready."` / `"Решение свёрнуто в панель возможностей (пауза). Осмотрите вкладки и откройте снова."`).
2. **Strict Simulation Pause Lock While Minimized:**
   - Update `isModalBlockingClock()` (`internal/tui/model.go:337-353`) to return `true` whenever:
     - Any active modal is open (`ShowLaunchFork`, `ShowHelp`, `ShowActionsHub`, `ShowSettings`, `ShowGlobalSearch`, `ShowInterrupt`, `ActiveOppID != ""`, `ShowEducationModal`, `ShowMortgageModal`, `ShowJournalGraph`, `ShowEndScreen`, `ShowDiff`, `ShowLifeReview`, `ActivePreview != nil`, `PendingCmd != nil`), OR
     - **`len(m.MinimizedModals) > 0`**, OR
     - `len(ws.PendingInterrupts) > 0` or `!actor.Alive`.
   - **Time Advancement Guard (`TogglePlay` on `Space` & `StepOneMonth` on `.`):**
     - If `len(m.MinimizedModals) > 0`: **never advance the clock**; keep `m.Playing = false`, immediately call `m.ReopenMinimizedModal(0)`, and set `m.StatusMsg = pickLang(ru, "Resolve parked decision to resume time.", "Примите отложенное решение, чтобы продолжить время.")`.
   - **Unrestricted Inspection While Paused:**
     - While a decision is parked in `m.MinimizedModals`, the player can freely navigate `[1] Life`, `[2] Career & Money` (`Jobs`, `Businesses`, `Markets`, `Items`), `[3] People & World` (`People`, `World`), toggle `[i]` Details Inspector, open `[J]` Progress Graph, `[E]` Life Dossier, `[?]` Help, and `[F2]` Settings (including toggling currency/units live to evaluate the parked offer!).
     - Note: Opening a second minimizable modal (e.g. clicking an Action Preview while an Interrupt is parked) works safely: if the player cancels or resolves the second modal, the first stays parked; if they minimize the second too, both stack cleanly in `m.MinimizedModals`.
3. **Global HUD Reopen Pill (`internal/tui/hud.go`):**
   - Whenever `len(m.MinimizedModals) > 0` (or `hud.PendingInterrupts > 0`), HUD Line 2 renders a prominent clickable pill **`[Paused: N]`** / **`[Пауза: N]`** styled with `m.Theme.Critical` (if any `MinModalInterrupt` is parked) or `m.Theme.Warning` (otherwise).
   - Clicking this pill from **any** tab (or pressing `!`) immediately calls `m.ReopenMinimizedModal(0)`.
4. **Reopening & Cleanup:**
   - `ReopenMinimizedModal(idx int)`: pops `entry := m.MinimizedModals[idx]`, validates freshness (for `MinModalInterrupt`, verifies `entry.RefID` still exists in `PendingInterrupts`; for `MinModalOpportunity`, verifies `entry.RefID` still exists in `ws.Opportunities`; for `MinModalPreview`, re-runs `m.Engine.Preview(m.Lang, *entry.SavedCmd)` so `DisplayCurrency`/language/state changes made while paused are reflected immediately!), and activates that modal with its exact saved cursor/step.
   - Upon resolving/completing the reopened modal, if `len(m.MinimizedModals) == 0` and `!m.isModalBlockingClock()`, `m.maybeResumeAutoPlay()` resumes live playback cleanly whenever `m.ResumeAfterModal` was true.
   - Lifecycle reset: `m.MinimizedModals = nil` whenever switching timelines (`SwitchNextTimeline`), launching a new character (`launchCharacterFromFork`), or transitioning to `ShowEndScreen` on death.

### 4.3 Opportunities Dock Rendering & Auto-Hide Empty Panel (`internal/tui/desk.go`)

1. **Unified Dock Composition & Deduplication:**
   - Build `dockItems` for the bottom of `[1] Life`'s right-hand Storytelling panel:
     1. First, all entries in `m.MinimizedModals` (in slice order), labeled with `[Paused]` / `[Пауза]` and right-aligned `[Enter/Click: Resume]` / `[Enter/Клик: Открыть]`.
     2. Next, all active `desk.Opportunities` whose `ID` is **not** already present as a `MinModalOpportunity` in `m.MinimizedModals` (zero duplicate rows).
2. **Strict Auto-Hide Empty Invariant:**
   - Let `dockCount := len(dockItems)`.
   - **When `dockCount == 0`:**
     - Set **`oppReserve = 0`** in BOTH Wide (`120x36`, `100x30`) and Compact (`80x24`) layouts!
     - Skip rendering the divider rule, the `Opportunities` header, and `ui.life.empty_opps` (`"No active opportunities right now."`).
     - Reclaim all `3–4` vertical lines directly into `feedBudget` so the Life Story Chronicle displays more story beats cleanly.
   - **When `dockCount > 0`:**
     - Wide (`>= 100`): `oppReserve = minInt(dockCount+2, 7)` (1 rule + 1 header + up to 5 visible rows).
     - Compact (`80x24`): `oppReserve = minInt(dockCount+2, 5)` (1 rule + 1 header + up to 3 visible rows).
     - Header title adapts contextually:
       - Only opportunities: `Opportunities (N)` / `Возможности (N)`
       - Contains minimized modals: `Pending Decisions & Opportunities (N)` / `Отложенные решения и возможности (N)` (Compact: `Decisions & Opps (N)` / `Решения и возм. (N)`).
     - `m.DeskCursor` spans `0 .. dockCount-1`; `Up`/`Down` + `Enter` (or mouse click on any row) either calls `m.ReopenMinimizedModal(i)` for minimized entries or `m.OpenOpportunityModal(oppID)` for regular opportunities.

#### Wireframe Comparison (`[1] Life` Right Panel — Empty Auto-Hidden vs. Parked Modal in Dock)

```text
State A: Zero Opportunities & Zero Minimized Modals (Auto-Hidden -> +4 Feed Lines Reclaimed)
╭──────────────────────────────────────────────────────────────────────────╮
│ Life Story                                                   [Graph · J] │
│ + Apr 2034 · Career — Promoted to Senior Software Engineer (€5,400/mo).  │
│   Strong quarterly performance review and 3y track tenure.               │
│ + Jan 2034 · Finance — Sovereign bond coupon paid (+€420).               │
│ · Nov 2033 · Life — Settled into a comfortable Berlin routine.           │
│ + Sep 2033 · Education — Earned Bachelor's in Computer Science.          │
│ · Jun 2033 · People — Caught up with Hannah over coffee.                 │
│ · Mar 2033 · Career — Passed technical panel interview (74% odds).       │
│                                                                          │
╰──────────────────────────────────────────────────────────────────────────╯

State B: Minimized Life Event + 1 Active Opportunity (Dock Visible, Simulation Paused)
╭──────────────────────────────────────────────────────────────────────────╮
│ Life Story                                                   [Graph · J] │
│ + Apr 2034 · Career — Promoted to Senior Software Engineer (€5,400/mo).  │
│ + Jan 2034 · Finance — Sovereign bond coupon paid (+€420).               │
│ · Nov 2033 · Life — Settled into a comfortable Berlin routine.           │
│ ──────────────────────────────────────────────────────────────────────── │
│ Pending Decisions & Opportunities (2)                                    │
│ > [Paused] Life Event: Career Promotion Fork       [Enter/Click: Resume] │
│   [Business · Stretch] Micro-Venture Pitch                 €1,200 · 3m   │
╰──────────────────────────────────────────────────────────────────────────╯
```

---

## 5. Deliverable 4 — Persistent Settings (`internal/config`, `config.yaml`), Global Display Currency & Measurement Units [LOCKED]

### 5.1 Package Isolation & DAG Compliance

- **New Leaf Package:** `internal/config` (`config.go`, `config_test.go`).
- **Imports Allowed:** Go stdlib (`errors`, `fmt`, `os`, `path/filepath`, `strings`) + `gopkg.in/yaml.v3` (already in `go.mod`). **Zero imports from `internal/kernel`, `internal/sim`, `internal/domain`, `internal/systems`, `internal/storage`, `packs`, or `internal/tui`.**
- **Allowed Consumers:** `cmd/worldline` and `internal/tui` ONLY. Simulation packages (`kernel`, `systems/*`, `sim`) never read filesystem config, guaranteeing 100% deterministic headless execution.
- **Linter Enforcement:** Add `config_isolation` rule to `.golangci.yml` `depguard` denying `worldline/internal/`, `worldline/packs`, `github.com/charmbracelet/`, and `modernc.org/sqlite` inside `**/internal/config/**`, and document `internal/config` in `AGENTS.md` Section 1.

### 5.2 XDG Path Resolution, Schema & Validation (`internal/config/config.go`)

#### A. Path Resolution (mirrors `internal/sim/runlog.go:29-39`)

```go
// DefaultPath resolves $XDG_CONFIG_HOME/worldline/config.yaml with ~/.config/worldline/config.yaml fallback.
func DefaultPath() string {
	base := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			base = filepath.Join(home, ".config")
		} else {
			base = "."
		}
	}
	return filepath.Join(base, "worldline", "config.yaml")
}
```

#### B. Persisted YAML Schema (`Config` — 10 User Settings + `schema_version`)

```go
const CurrentSchemaVersion = 1

type Config struct {
	SchemaVersion      int    `yaml:"schema_version"`
	Language           string `yaml:"language"`             // "en" | "ru"
	DisplayCurrency    string `yaml:"display_currency"`     // "local" | "usd" | "eur" | "gbp" | "rub" | "jpy" | "chf" | "cny"
	MeasurementUnits   string `yaml:"measurement_units"`    // "metric" | "imperial"
	ASCIIMode          bool   `yaml:"ascii_mode"`           // true forces 7-bit ASCII borders/icons
	NerdFonts          bool   `yaml:"nerd_fonts"`           // true enables patched Nerd Font glyphs (unless ascii_mode=true)
	DefaultCadence     string `yaml:"default_cadence"`      // "1m" | "3m" | "12m"
	StorytellerPreset  string `yaml:"storyteller_preset"`   // "calm" | "balanced" | "intense" (hooked by v0.10.1 director)
	DefaultBirthRegion string `yaml:"default_birth_region"` // "whole_world" | "europe" | "asia" | "africa" | "americas" | "mena" | "core_6"
	ProMarketsMode     bool   `yaml:"pro_markets_mode"`     // false = Easy Investing, true = Pro Manual 36-index
	AutoInvestMode     string `yaml:"auto_invest_mode"`     // "off" | "bonds" | "index" | "tech"
	LogFileMode        string `yaml:"log_file_mode"`        // "default" | "off" (or explicit custom file path)
}
```

**Built-In Defaults (`config.Default()`):**
```yaml
# Worldline persistent user settings (edit via [F2] Settings or directly).
schema_version: 1
language: en
display_currency: local
measurement_units: metric
ascii_mode: false
nerd_fonts: false
default_cadence: 3m
storyteller_preset: balanced
default_birth_region: whole_world
pro_markets_mode: false
auto_invest_mode: off
log_file_mode: default
```

**Normalization (`(c Config) Normalized() Config`)**:
- Unknown or empty enum values silently fall back to built-in defaults (never panic, never fail startup):
  - `Language`: `"ru"` -> `"ru"`, else `"en"`.
  - `DisplayCurrency`: lowercase trimmed; `"local" | "usd" | "eur" | "gbp" | "rub" | "jpy" | "chf" | "cny"`, else `"local"`.
  - `MeasurementUnits`: lowercase trimmed; `"imperial"` -> `"imperial"`, else `"metric"`.
  - `DefaultCadence`: `"1m" | "3m" | "12m"`, else `"3m"`.
  - `StorytellerPreset`: `"calm" | "balanced" | "intense"`, else `"balanced"`.
  - `DefaultBirthRegion`: `"whole_world" | "europe" | "asia" | "africa" | "americas" | "mena" | "core_6"`, else `"whole_world"`.
  - `AutoInvestMode`: `"off" | "bonds" | "index" | "tech"` (also accepts `"0".."3"` defensively), else `"off"`. Includes helpers `AutoInvestIndex() int` (`0..3`) and `AutoInvestModeFromIndex(int) string` matching `internal/tui/items_view.go:408-419`.
  - `LogFileMode`: trimmed string; `""` -> `"default"`; `"off"` (case-insensitive) -> `"off"`; any other non-empty string preserved as explicit custom path.
  - `ASCIIMode && NerdFonts`: `ASCIIMode` takes precedence at render time (`IconASCII`), matching `internal/tui/model.go:238-245`.

#### C. Safe Load & Atomic Save

- **`Load(path string) (cfg Config, status LoadStatus, err error)`**:
  - `LoadStatus`: `LoadOK`, `LoadMissing`, `LoadCorrupt`.
  - Missing file (`errors.Is(err, os.ErrNotExist)`): returns `Default(), LoadMissing, nil` (does **not** auto-create file on startup).
  - Unreadable or malformed YAML: returns `Default(), LoadCorrupt, fmt.Errorf("parse config %s: %w", clean, err)`. Caller logs warning to `RunLogger` and displays a non-blocking `StatusMsg` warning; **never overwrites the corrupt file automatically**.
  - Valid YAML: unmarshals onto `cfg := Default()` (so partial YAML files inherit defaults for omitted keys) and returns `cfg.Normalized(), LoadOK, nil`.
- **`Save(path string, cfg Config) error`**:
  1. `clean := filepath.Clean(path)`; `dir := filepath.Dir(clean)`.
  2. `os.MkdirAll(dir, 0o750)`.
  3. Marshal `cfg.Normalized()` via `yaml.Marshal` prefixed with header comment.
  4. `tmp, err := os.CreateTemp(dir, "config-*.yaml.tmp")` (same directory guarantees atomic same-FS rename).
  5. `tmp.Chmod(0o600)`, `tmp.Write(data)`, `tmp.Sync()`, `tmp.Close()`.
  6. `os.Rename(tmp.Name(), clean)`. On any error prior to successful rename, `os.Remove(tmp.Name())` and return wrapped error.

---

### 5.3 Explicit CLI Override Precedence (`cmd/worldline/main.go`)

**Precedence Chain:** `CLI flags > config.yaml > built-in defaults`

- Add optional flags to `cmd/worldline/main.go`:
  - `--config <path>`: explicit config file path override (default `config.DefaultPath()`).
  - `--no-config`: skip loading/saving disk config for ephemeral runs or CI/screenshots.
  - `--currency <local|usd|eur|gbp|rub|jpy|chf|cny>`: optional session display currency override.
  - `--units <metric|imperial>`: optional session measurement units override.
- **Headless/Batch Determinism Guard**: `--headless-sim` and `--sim-batch` skip reading `$XDG_CONFIG_HOME/worldline/config.yaml` unless `--config <path>` is explicitly passed, ensuring local user preferences never alter deterministic CLI batch outputs.
- **Exact Flag Visit Merge** (extending existing `fs.Visit` at `cmd/worldline/main.go:39-43`):
  1. Start with `cfg := config.Default()`.
  2. If interactive mode (or `--config` passed) and `!*noConfig`: load `cfg, status, loadErr = config.Load(cfgPath)`.
  3. Record `visited := map[string]bool{}` via `fs.Visit(func(f *flag.Flag) { visited[f.Name] = true })`.
  4. Overlay ONLY visited CLI flags onto effective runtime values:
     - `visited["lang"]` -> `effLang = *lang`
     - `visited["currency"]` -> `effCurrency = *currency`
     - `visited["units"]` -> `effUnits = *units`
     - `visited["cadence"]` -> `effCadence = *cadenceStr`
     - `visited["ascii"]` -> `effASCII = *ascii` (if true, takes precedence over `cfg.NerdFonts`)
     - `visited["nerd-fonts"]` -> `effNerd = *nerdFonts` (if true and `!visited["ascii"]`, forces `effASCII = false`)
     - `visited["log-file"]` -> `effLogMode = *logFile` (`""` -> `"default"`, `"off"` -> `"off"`, else custom path)
  5. Pass resolved values + `ConfigPath` (empty when `--no-config`) into `tui.Options`:
     ```go
     type Options struct {
         // existing fields...
         ConfigPath         string
         ConfigWarning      string // non-empty if LoadCorrupt
         DisplayCurrency    string // "local" | "usd" | "eur" | "gbp" | "rub" | "jpy" | "chf" | "cny"
         MeasurementUnits   string // "metric" | "imperial"
         StorytellerPreset  string
         DefaultBirthRegion string
         ProMarketsMode     bool
         AutoInvestMode     int
         LogFileMode        string
     }
     ```
  6. `NewModel` initializes `m.DisplayCurrency`, `m.MeasurementUnits`, `m.ProMarketsMode`, `m.AutoInvestMode`, `m.StorytellerPreset`, `m.DefaultBirthRegion`, `m.LaunchBirthRegion`, `m.LogFileMode`, and `m.ConfigPath` directly from `opts`, and calls `eng.SetDisplayCurrency(m.DisplayCurrency)` + `eng.SetMeasurementUnits(m.MeasurementUnits)`.

---

### 5.4 Global Display Currency Conversion (`display_currency`) [LOCKED]

> **Locked Contract (`ROADMAP.md` Section 3.7 & RTM #45):** Supported choices: **`Local`** (default), **`USD`**, **`EUR`**, **`GBP`**, **`RUB`**, **`JPY`**, **`CHF`**, **`CNY`**. When any explicit currency is selected, **every monetary value across the entire UI** converts uniformly using live simulation FX rates — with **zero mutation** to underlying `WorldState` balances, ledger transfers, FX spreads, or simulation determinism.

#### A. Live FX Rate Resolution Hierarchy (`internal/sim/currency_display.go`)

Because the core SFC ledger (`packs/modern-2026/resources.yaml`) starts with `usd`, `eur`, `jpy`, `sgd`, `try`, `ngn` while `gbp`, `rub`, `chf`, `cny` live in `SimLODComponent.Countries` (`GBR`, `RUS`, `CHE`, `CHN`) until those economies are promoted, `Engine.LiveFXRatePerUSD(ccy kernel.ResourceID) (rate float64, symbol string)` resolves live FX rates deterministically in 4 tiers:

1. **Reserve Currency (`usd`):** Always `(1.0, "$")`.
2. **Active SFC Ledger (`ws.Ledger.FXRates[ccy] > 0`):** Authoritative live exchange rate for all core and promoted economies (including post-redenomination rates).
3. **Live SimLOD Cohort Pool (`SimLODComponent.Countries`):** For non-promoted display currencies, reads the live PPP-drifting `FXRate` updated every tick by `internal/systems/simlod/system.go:81-88` from canonical issuer ISO3 (`gbp -> GBR`, `rub -> RUS`, `chf -> CHE`, `cny -> CHN`, `eur -> DEU`, `jpy -> JPN`).
4. **Static 2026 Baseline Fallback** (only for minimal unit-test engines initialized without SimLOD): mirrors `internal/storage/fullearth.go` (`USD: 1.0`, `EUR: 0.92`, `GBP: 0.79`, `RUB: 92.0`, `JPY: 152.0`, `CHF: 0.88`, `CNY: 7.22`).

#### B. Canonical Symbols & Exact 128-Bit Mid-Market Conversion

| Config Value | Code | Display Symbol | Canonical Issuer ISO3 | 2026 Baseline FX (per 1 USD) |
| :--- | :---: | :---: | :---: | ---: |
| `local` | Local | Source currency symbol | Residence / Asset native | `1:1` (no conversion) |
| `usd` | USD | `$` | `USA` | `1.00` |
| `eur` | EUR | `€` | `DEU` | `0.92` |
| `gbp` | GBP | `£` | `GBR` | `0.79` |
| `rub` | RUB | `₽` | `RUS` | `92.00` |
| `jpy` | JPY | `¥` | `JPN` | `152.00` |
| `chf` | CHF | `CHF ` | `CHE` | `0.88` |
| `cny` | CNY | `CN¥` | `CHN` | `7.22` |

*(Distinct symbols `¥` for JPY vs `CN¥` for CNY and trailing-spaced `CHF ` prevent cross-currency ambiguity.)*

- **Conversion Formula (`Engine.ConvertForDisplay(minor kernel.Amount, sourceCcy kernel.ResourceID) (kernel.Amount, string)`):**
  - When `e.displayCurrency == "local"` or `kernel.ResourceID(e.displayCurrency) == sourceCcy`: return `(minor, e.currencySymbol(sourceCcy))` untouched.
  - Otherwise compute mid-market spot cross-rate (`sourceCcy -> USD -> displayCcy`, **zero 50 bps swap spread**) using 128-bit `kernel.MulDiv` (`fxRateScale = 1_000_000`, mirroring `internal/kernel/ledger.go:197-260`, converting `|minor|` and restoring sign for negative balances/cashflows):
    $$\text{displayMinor} = \operatorname{sign}(m)\cdot\operatorname{MulDiv}\!\left(\operatorname{MulDiv}(|m|,\, 10^6,\, \operatorname{round}(\text{srcFX}\cdot 10^6)),\, \operatorname{round}(\text{dstFX}\cdot 10^6),\, 10^6\right)$$
  - `Engine.FormatDisplayMoney(minor kernel.Amount, sourceCcy kernel.ResourceID) string` converts and formats via `FormatHumanMoney(displayMinor, displaySymbol)`.
- **Determinism Isolation:** `e.displayCurrency` is strictly non-serialized presentation state on `sim.Engine` (default `"local"`). `WorldState`, `ResourceLedger`, `EncodeSnapshot()`, and `CommandHandler.Execute()` never read `e.displayCurrency`.

#### C. Uniform UI Surface Coverage Matrix (Zero Mixed-Currency Stragglers)

Every monetary display across `internal/sim` queries/previews and `internal/tui` views MUST route through `e.FormatDisplayMoney(minor, sourceCcy)` (via helper `m.formatMoney(minor, sourceCcy)` in `internal/tui`):

| Surface / File | Source Currency | Behavior under `display_currency: local` | Behavior under Explicit Currency (e.g. `eur`, `rub`) |
| :--- | :--- | :--- | :--- |
| **HUD Line 2** (`hud.go`) | Cash: `hud.CashCurrency`; Net Worth: `usd` | Cash local, Net Worth `$` | Both Cash & Net Worth converted to target currency |
| **`[1] Life` Budget, Opps & `[i]` Drawer** (`desk.go`, `drawer.go`, `queries.go`) | Residence `cc.Currency` / `opp.Resource` | Native local / opp currency | All income, living, net, opp prices converted |
| **`[2] Career` & `[U]` Education Modal** (`views.go`, `education_modal.go`, `queries_education.go`) | Job / Residence `cc.Currency` | Native job / country currency | Salaries, severance, tuition & loan payments converted |
| **`[2] Businesses` & `[2] Markets`** (`views_v01b.go`, `views.go`, `items_view.go`) | Firm / Market / Bond / Debt `Currency` | Native asset / debt currency | Seed capital, revenue, debt, share prices, holdings, bonds converted |
| **`[5] Items` & Home Mortgage** (`items_view.go`, `mortgage_modal.go`) | Item / Property / Residence `Currency` | Native local currency | Shop prices, upkeep, home value, mortgage price/down/monthly converted |
| **`[3] People` & `[3] World` / `[G]` Search / Launch Picker** (`views_v01b.go`, `views.go`, `modals.go`) | Contacts/Peers: `usd`; Cities: city `Currency` | Peer NW `$`; City wage local | Peer/contact NW, gift cost, city median wages converted |
| **Actions Hub, Action Preview, Interrupts** (`queries_actions.go`, `commands*.go`, `modals.go`) | Command native `Currency` | Command native currency | `[Need <amt>]` badges, `GuaranteedDeltas`, `OnSuccess`/`OnFailure`, error strings converted |
| **Progress Graph `[J]`, Life Dossier `[E]`, End Screen, Diff** (`journal_graph.go`, `lifereview.go`, `endscreen.go`, `diff.go`) | `usd` / asset `Currency` | `$` / native asset currency | Graph Cash/NW axis & readout, Dossier report, Heir NW, Timeline Diff converted |

---

### 5.5 Global Measurement Units (`measurement_units`) [LOCKED]

> **Locked Contract (`ROADMAP.md` Section 3.7 & RTM #45):** Supported choices: **`Metric`** (default: `km`, `m²`, `cm`, `kg`, `°C`, `km/h`) and **`Imperial`** (`mi`, `sq ft`, `ft'in"`, `lb`, `°F`, `mph`), persisted in `config.yaml` and toggleable live inside `[F2]` Settings.

#### A. Canonical SI Storage & Layer-0 Formatter (`internal/i18n/units.go`)

- **Simulation Storage Invariant:** All physical dimensions in YAML packs, `worlddata.sqlite`, and `domain/modern` components are ALWAYS stored in canonical **Metric (SI)** units. Conversion to Imperial happens exclusively at render time via pure stateless functions in `internal/i18n/units.go` (Layer-0 package with zero internal imports, callable by both `internal/sim` and `internal/tui`).
- **Standardized Unit Conversion API (`internal/i18n/units.go`):**

| Function | SI Input | Conversion to Imperial | Metric Format (`en` / `ru`) | Imperial Format (`en` / `ru`) |
| :--- | :--- | :--- | :--- | :--- |
| `FormatArea(sqm, units, lang)` | `m²` | `sqm * 10.7639` | `68 m²` / `68 м²` | `732 sq ft` / `732 кв. футов` |
| `FormatDistance(km, units, lang)` | `km` | `km * 0.621371` | `1,050 km` / `1 050 км` | `652 mi` / `652 миль` |
| `FormatHeight(cm, units, lang)` | `cm` | `round(cm / 2.54)` -> `ft'in"` | `178 cm` / `178 см` | `5'10"` / `5 фт 10 д.` |
| `FormatWeight(kg, units, lang)` | `kg` | `kg * 2.20462` | `74 kg` / `74 кг` | `163 lb` / `163 фунтов` |
| `FormatTemp(celsius, units, lang)` | `°C` | `celsius*9/5 + 32` | `22°C` / `22°C` | `72°F` / `72°F` |
| `FormatSpeed(kmh, units, lang)` | `km/h` | `kmh * 0.621371` | `110 km/h` / `110 км/ч` | `68 mph` / `68 миль/ч` |

#### B. Immediate Live `v0.10.0` Consumer Surfaces (Testable & Visible on Day 1)

1. **`[5] Items -> Real Estate` & Home Mortgage Modal (`items_view.go`, `mortgage_modal.go`, `queries.go`):**
   - Renders estimated city residential property area via `i18n.FormatArea(q.FloorAreaSqm, units, lang)` (`~68 m²` <-> `~732 sq ft`), switching instantaneously when toggled in `[F2]` Settings.
2. **`[3] People & World -> World & Cities` & `[G]` Global City Search (`views.go`, `modals.go`, `simlod.go`):**
   - Computes deterministic Haversine great-circle distance (km) from the character's current residence city (`Lat`/`Lon` coordinates already stored on all 186 countries / 1,116 cities in `internal/storage/fullearth.go:428-624`) to each destination city and displays it via `i18n.FormatDistance(distKm, units, lang)` (`Berlin -> Tokyo · 8,920 km` <-> `5,543 mi`).
3. **Forward Compatibility (`v0.10.1`–`v0.17.1`):**
   - Driver's license/vehicle speeds (`v0.10.1`), health/biometrics/pets (`v0.11.0`), expanded housing/commercial square footage (`v0.15.0–v0.15.2`), and city weather/cyclone/heatwave hazard alerts (`v0.17.1`) consume `internal/i18n/units.go` directly with zero extra config wiring.

---

### 5.6 In-Game & Launch-Screen Settings Modal (`internal/tui/settings_modal.go`)

- **Access**: `[F2]` hotkey (global in-game AND on Launch Screen), HUD Line 3 `[F2: Settings]` button, Launch Screen `[F2: Settings]` button, and Actions Hub `[8] System -> Settings [F2]`.
- **Clock Guard**: `isModalBlockingClock()` returns `true` when `m.ShowSettings` is active (auto-pauses live time and resumes via `maybeResumeAutoPlay()` on close unless a parked modal remains in `m.MinimizedModals`).
- **10 Editable Rows (Live-Applied + Explicit Atomic Save)**:
  1. `Language / Язык`: `< English (en) | Русский (ru) >` — applies live immediately.
  2. `Display Currency / Валюта`: `< Local | USD ($) | EUR (€) | GBP (£) | RUB (₽) | JPY (¥) | CHF | CNY (CN¥) >` — applies live immediately across the entire UI via live simulation FX rates (hint line displays active live spot rate vs USD when non-local).
  3. `Measurement Units / Единицы`: `< Metric (km, m², °C) | Imperial (mi, sq ft, °F) >` — applies live immediately across Real Estate areas, World distances, and future measurement panels.
  4. `Icon & Border Style / Стиль иконок`: `< Unicode | Nerd Fonts | ASCII >` — updates `IconMode` + `Theme` live immediately.
  5. `Turn Cadence / Шаг времени`: `< 1m | 3m | 12m >` — updates `Engine.State.Clock.Cadence` live immediately.
  6. `Storyteller Pacing / Темп событий`: `< Calm | Balanced | Intense >` — persisted immediately (consumed by `v0.10.1` Wave Director; subtitle notes `v0.10.1` pacing hook).
  7. `Default Birth Region / Регион рождения`: `< Whole World | Europe | Asia | Africa | Americas | MENA | Core 6 >` — updates Launch Screen default immediately.
  8. `Markets View / Режим рынков`: `< Easy Investing | Pro Manual >` — updates `m.ProMarketsMode` live immediately.
  9. `Monthly Auto-Invest / Автоинвест`: `< Off | Safe Bonds | Index Fund | Tech Growth >` — updates `m.AutoInvestMode` live immediately.
  10. `Debug Run Log / Журнал отладки`: `< Default | Off >` — takes effect on next launch (shows active `m.LogPath`).
- **Controls**:
  - `Up` / `Down` (or click row): move cursor across all 10 rows.
  - `Left` / `Right` / `Space` / `Enter` (or click `< value >` pill): cycle option value.
  - `[S]` / click `[✓ Save to config.yaml]`: calls `config.Save(m.ConfigPath, m.buildConfigSnapshot())`, sets confirmation `SettingsStatus` (`"Saved to ~/.config/worldline/config.yaml"` / `"Сохранено в ~/.config/worldline/config.yaml"`).
  - `[R]` / click `[Reset Defaults]`: restores `config.Default()` values into session (prompts save).
  - `[Esc]` / `[F2]` / click `[Close]`: closes modal cleanly.
- **Viewport Fit (Zero Scroll Required, Strict Fit at `80x24`)**:
  - Compact (`80x24`, `height <= 25`): `Padding(0, 2)` -> `1` top border + `1` title + `1` rule + `10` rows + `1` live hint/FX line + `1` rule + `1` button bar + `1` footer + `1` bottom border = **`18` lines (`<= 22`)**, outer `76×18`.
  - Wide (`100x30` / `120x36`): `Padding(1, 2)` -> outer `82×20`, zero overflow in EN & RU.

---

## 6. Planned File Touch List

| File | Action | Purpose |
| :--- | :---: | :--- |
| `internal/config/config.go` | New | XDG `DefaultPath()`, `Config` schema (incl. `display_currency`, `measurement_units`), `Default()`, `Normalized()`, `Load()`, atomic `Save()` |
| `internal/config/config_test.go` | New | Round-trip across all 11 keys, XDG override, missing/corrupt fallback, partial merge, atomic `0o600` save (`>= 90%` cov) |
| `internal/i18n/units.go` & `units_test.go` | New | Layer-0 pure bilingual (`en`/`ru`) Metric/Imperial formatters (`Area`, `Distance`, `Height`, `Weight`, `Temp`, `Speed`) (`>= 95%` cov) |
| `internal/sim/wire/dto.go` | Edit | `ActionAvailabilityStatus` enum + `Status`, `BadgeText`, `CostText`, `DurationMonths` on `ActionPreviewDTO` |
| `internal/sim/currency_display.go` | New | `LiveFXRatePerUSD` (Ledger -> SimLOD -> baseline), 128-bit `ConvertForDisplay`, `FormatDisplayMoney`, `SetDisplayCurrency`, `SetMeasurementUnits` |
| `internal/sim/commands.go` | Edit | `ActionBlockedError` (with `RequiredMinor`/`RequiredCcy`), structured `Engine.Preview()` status/badge population, `CommandDurationMonths()` |
| `internal/sim/error_l10n.go` | Edit | Deterministic fallback `classifyCommandError()` for legacy `ErrInvalidCommand` strings (incl. mortgage credit/DTI/lock) |
| `internal/sim/commands_modern.go` | Edit | `EstimateCityHomeQuote()`, upgrade `takeMortgageHandler.Plan()` to `*ActionBlockedError`, enforce single active primary residence on `Execute()` |
| `internal/sim/commands_social.go` | Edit | Shared `giftSupportCost()`, `AgeYears < 18` + `ActionBlockedError` with `RequiredMinor`/`RequiredCcy` in `Plan()` |
| `internal/sim/commands_{business,education,legal,politics,techwaves}.go` | Edit | Return `*ActionBlockedError` for high-traffic cost/age/cooldown/in-progress/prereq checks |
| `internal/sim/queries.go` & `queries_education.go` & `simlod.go` | Edit | Add `HomeQuote` to `ItemsView`, `GiftCost*`/`CanAffordGift` to `SocialView`, Haversine city distances (`FormatDistance`), route all money strings via `FormatDisplayMoney` |
| `internal/sim/queries_actions.go` | New | `ActionCategoryID` (incl. `housing_credit`), `ActionProvider`, `RegisterActionProvider()`, 8 built-in domain providers (incl. `buy_home_mortgage` & `open_mortgage_picker`), `QueryActionsHub()` |
| `internal/sim/actions_hub_test.go` | New | Registry determinism, zero-RNG `Preview()` parity, all status badges, on-demand mortgage quote/underwriting, live DisplayCurrency FX conversion across all 8 currencies, gift affordability |
| `internal/sim/bootstrap.go`, `engine.go`, `lifereview.go`, `diff.go` | Edit | Wire `actionProviders`, `displayCurrency`/`measurementUnits` presentation state, uniform currency conversion in Dossier & Diff |
| `internal/tui/actions_hub.go` | New | Replaces `palette.go`: 2-pane Wide + 2×4 Compact Categorized Actions Hub, fuzzy search, full mouse hit-testing |
| `internal/tui/mortgage_modal.go` | New | Compact On-Demand Home Purchase / Mortgage Configurator (`20%/30%/50%` down + Primary/Rental toggle, live underwriting, `[Tab: Minimize]`) |
| `internal/tui/settings_modal.go` | New | `[F2]` bilingual 10-row Settings Modal (incl. live Display Currency + Measurement Units), atomic Save, Reset Defaults, full mouse hit-testing |
| `internal/tui/palette.go` | Remove / Slim | Migrate `FuzzyMatchScore` to `actions_hub.go` and remove duplicate flat builder |
| `internal/tui/{model,desk,hud,mouse,keymap,modals,education_modal,items_view,views,views_v01b,endscreen,journal_graph,drawer,help}.go` | Edit | Wire `ShowActionsHub`, `ShowSettings`, `ShowMortgageModal`, `MinimizedModals` Dock + Pause Lock + Auto-Hide Empty Opportunities Panel, `[5] Items -> Real Estate` `[M: Buy Home]`, `KeyF2`, HUD Line 2 `[Paused: N]` & Line 3 tools, uniform `m.formatMoney`, `[V: Подарок]` gating |
| `cmd/worldline/main.go` & `main_test.go` | Edit | `--config`, `--no-config`, `--currency`, `--units` flags, `CLI > config.yaml > defaults` merge, headless isolation tests |
| `packs/core/locale/{en,ru}.yaml` | Edit | New `ui.hub.*`, `ui.settings.*`, `ui.badge.*`, `ui.mortgage.*`, `ui.dock.*` bilingual keys (verified by `packcheck`) |
| `.golangci.yml` & `AGENTS.md` | Edit | Add `config_isolation` `depguard` rule and Layer-0 `internal/config` DAG entry |
| `internal/tui/layout_test.go` & `tools/tuishot/main.go` | Edit | Full geometry/interaction/mouse tests for all 4 locked features + fresh `tuishot` PNGs |

---

## 7. Verification Plan

1. **Unit & Contract Tests (`internal/config`, `internal/i18n`, `internal/sim`, `cmd/worldline`)**:
   - `internal/config/config_test.go`:
     - Exact YAML round-trip across all 10 user settings (including `display_currency` & `measurement_units`) + `schema_version`.
     - `XDG_CONFIG_HOME` override vs `$HOME/.config` fallback (`t.Setenv`).
     - Missing file returns `Default(), LoadMissing, nil` without creating a file.
     - Corrupt YAML returns `Default(), LoadCorrupt, err` and leaves corrupt file intact on disk.
     - Partial YAML merges cleanly onto `Default()`; invalid enums (e.g. `display_currency: "xyz"`, `measurement_units: "cubits"`) normalize deterministically to `"local"` / `"metric"`.
     - Atomic `Save()` writes `0o600` file, leaves zero leftover `.tmp` files, and replaces existing file cleanly.
   - `internal/i18n/units_test.go`:
     - Exact bilingual (`en`/`ru`) Metric vs Imperial conversion accuracy across `Area`, `Distance`, `Height`, `Weight`, `Temp`, `Speed` (including edge cases: `0`, large distances, negative temperatures, `5'11"` -> `6'0"` inch rounding carry).
   - `internal/sim/actions_hub_test.go`:
     - Determinism check: `QueryActionsHub`, `EstimateCityHomeQuote`, and `SetDisplayCurrency("eur"|"rub"|"jpy"|"gbp"|"chf"|"cny")` leave `WorldState` + `RNG` byte-identical (`EncodeSnapshot` equality).
     - Status badge matrix: verifies `AgeLocked` (Age 10 minor), `NeedCash` ($100 cash -> `StartBusiness`, `GiftSupport`, `BiotechTherapy`, `OffshoreTransfer`, `TakeMortgage`), `Cooldown` (failed license exam / mortgage lock), `InProgress` (enrolled degree + `QueuedCommandTypes`), `Prereq` (unlicensed regulated role / credit `< 580` / DTI `> 45%`), `Completed` (owned credential / active counsel), `SandboxOnly` (`SwitchActor` in random birth mode).
     - On-demand mortgage contract: `EstimateCityHomeQuote` matches `takeMortgageHandler.Plan()` across `20%`/`30%`/`50%` presets; executing `CmdTakeMortgage` with `IsPrimary: true` demotes any prior primary residence so only 1 primary home exists; SFC `Ledger.VerifyConservation()` passes.
     - Display Currency FX parity: verifies all 8 currency modes (`local`, `usd`, `eur`, `gbp`, `rub`, `jpy`, `chf`, `cny`) convert using live `Ledger.FXRates` for promoted economies and live `SimLODCountry.FXRate` for cohort economies (`GBR`/`RUS`/`CHE`/`CHN`) after advancing ticks, with zero spread leakage and distinct symbols (`¥` vs `CN¥` vs `CHF `).
     - `SocialView.CanAffordGift` parity with `Engine.Preview(lang, gift_support)`.
   - `cmd/worldline/main_test.go`:
     - Full precedence matrix: `config.yaml` loads when flags omitted; explicit `--lang`, `--currency`, `--units`, `--cadence`, `--ascii`, `--nerd-fonts`, `--log-file` override `config.yaml`; `--no-config` ignores disk config; `--headless-sim` / `--sim-batch` ignore `$XDG_CONFIG_HOME` unless `--config` is passed.
2. **TUI Geometry, Keyboard, Cyrillic & Mouse Tests (`internal/tui/layout_test.go`)**:
   - **Actions Hub**: `assertFrameGeometry` across `en`/`ru` × `120x36`/`100x30`/`80x24` × `Unicode`/`Nerd`/`ASCII`; Browse Mode (`1-8`, `Tab`/`Shift+Tab`) & Search Mode (Latin `"mortg"`, Cyrillic `"жильё"`, digit-leading `"1080"` via `/`); `Enter` on `[Ready]` routes strictly through Action Preview; blocked rows stay in Hub with localized reason; mouse clicks on HUD Line 3 `[/: Actions]`, categories, and rows.
   - **On-Demand Home Purchase / Mortgage**: `[5] Items -> Real Estate` renders live market home quote even with `0` owned properties; pressing `M`/`ь` or clicking `[M: Buy Home]` opens Mortgage Configurator; switching `20%/30%/50%` and `[T: Primary/Rental]` updates live underwriting badges; confirming opens Action Preview -> schedules `CmdTakeMortgage` (2m) -> executes with zero errors; `[5] Housing, Credit & Shop` in Actions Hub exposes both direct `buy_home_mortgage` and `open_mortgage_picker`.
   - **Modal Minimize Dock & Auto-Hide Empty Opportunities**:
     - With `0` opportunities and `0` minimized modals, `[1] Life` renders ZERO `Opportunities` header and ZERO `ui.life.empty_opps` text at `120x36` and `80x24`, expanding Life Story feed lines.
     - Minimizing each of the 5 blocking modals (`Interrupt`, `Opportunity`, `ActionPreview`, `EducationModal`, `MortgageModal`) via `Tab` or click parks it in the Opportunities Dock, keeps `m.Playing == false`, blocks `Space` and `.` (auto-reopening the parked modal instead of advancing `Clock.Tick`), allows free switching across `[1]`/`[2]`/`[3]`/`[F2]`/`[i]`, displays clickable HUD Line 2 `[Paused: N]`, and restores exact step/cursor on reopen; resolving the last parked modal auto-resumes playback if `ResumeAfterModal` was true.
   - **Global Display Currency & Measurement Units**:
     - Opening `[F2]` Settings from Launch Screen & gameplay, cycling `Display Currency` through all 8 values immediately updates rendered symbols/numbers across HUD, Life, Career, Markets, Items, People, World, Actions Hub, and Action Preview (`assertFrameGeometry` clean at `80x24` & `120x36` even with wide `RUB` / `JPY` / `CHF` / `CN¥` formatted figures).
     - Toggling `Measurement Units` (`Metric` <-> `Imperial`) immediately switches `[5] Items -> Real Estate` / Mortgage modal (`m²` <-> `sq ft`) and `[3] World & Cities` distances (`km` <-> `mi`).
     - `[S]` writes valid 10-setting YAML to `t.TempDir()/config.yaml` and reloads identically.
   - **Proactive `[V: Подарок]` Gating**: with `$100` cash in Berlin on `[3] People & Family`, `[V: Подарок · €...]` renders dimmed (`Theme.Locked`), clicking does nothing, and pressing `v`/`м` sets localized `"Недостаточно средств для подарка"` without opening Action Preview.
3. **Full CI & Visual Verification Gate**:
   - `make check` (`gofumpt`, `go vet`, `golangci-lint` incl. `depguard`, `go test -race ./...`, `TestDeterminism -count=5`, `scripts/check_coverage.sh`).
   - `make shots` (`tools/tuishot`) capturing & visually inspecting via `read_file`:
     - `12_actions_hub_en_120x36.png`, `12_actions_hub_ru_120x36.png`, `12_actions_hub_ru_80x24.png`
     - `19_settings_modal_en_120x36.png`, `19_settings_modal_ru_120x36.png`, `19_settings_modal_ru_80x24.png`
     - `20_mortgage_modal_en_120x36.png`, `20_mortgage_modal_ru_80x24.png`
     - `21_minimized_dock_en_120x36.png` & `02_desk_empty_opps_en_120x36.png` (verifying both parked modal dock and auto-hidden empty Opportunities panel)
     - Refreshed `09_social_peers_en_120x36.png`, `09_social_peers_ru_120x36.png`, `01_dossier_*`, `02_desk_*` (verifying HUD Line 3 `[/: Actions]` + `[F2: Settings]` spacing and non-local Display Currency rendering).

---

## 8. Open Micro-UX Alignment Questions (3 Decisions Before Implementation)

*(All 4 core `v0.10.0` UX features — On-Demand Home Purchase/Mortgage, Modal Minimize Dock + Auto-Hide Empty Opportunities, Global Display Currency, and Global Measurement Units — are **LOCKED** per `docs/architecture/ROADMAP.md` Section 3.7. Only 3 micro-UX defaults remain for quick confirmation before coding:)*

1. **Quick Hotkeys (`[L]`, `[V]`, `[M]`, `[A]`) vs Explicit Save in `[F2]` Settings:** Should in-game quick toggles stay session-only (persisting to `config.yaml` only when explicitly saving inside `[F2]` Settings so temporary CLI launches like `--ascii --lang en` never overwrite defaults), or should quick hotkeys auto-persist immediately? *(Spec default: explicit save in `[F2]` Settings.)*
2. **Mouse Click on `[Ready]` Action Rows in Actions Hub:** Should a single click on a `[Ready]` action row immediately trigger its 3-part Action Preview modal (consistent with `[2] Jobs` and `[2] Businesses`, zero accidental state mutation), or require Click 1 to select and Click 2 / `Enter` to open Preview? *(Spec default: 1-click opens Action Preview / intent; clicking a blocked row selects it and displays the localized block reason in the Hub footer.)*
3. **Actions Hub Default Category on Open:** Should opening the Actions Hub (`[/]` / `Ctrl+P`) remember the last visited category within the session or contextualize to the currently active tab (e.g., opening on `[5] Housing, Credit & Shop` when triggered from `[5] Items`, `[4] People & Family` from `[3] People`)? *(Spec default: remember last visited category in session, defaulting to `[1] Career & Hustles` on first open.)*
