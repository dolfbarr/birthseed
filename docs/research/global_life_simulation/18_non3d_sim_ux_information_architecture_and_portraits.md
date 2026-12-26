# Non-3D Simulator UX, Information Architecture, Onboarding & Portrait Systems

Research specification for complex text, macro-analytics, and life-simulation interfaces operating without a 3D world viewport. All comparative patterns are grounded in primary developer diaries, UX literature, and live codebase inspection of Birthseed (`/home/dolf/Projects/dolfbarr/worldline`). Strictly analytical and release-agnostic.

---

## 1. The "Spreadsheet Fatigue" Problem in Text/Analytics Life Sims

Text- and analytics-driven simulators lack a spatial 3D world to absorb visual attention or encode state implicitly (a burning building, a crowded street, a visibly exhausted character). Instead, every state variable competes for scarce typographic surface area. Without disciplined information architecture, deep simulations degrade into **"spreadsheet fatigue"**: the player spends more working memory locating controls and reconstructing causal state than making meaningful life decisions.

### 1.1 Cognitive Load & Choice-Latency Mechanics

Three empirical UX models explain why exposing raw systemic depth triggers early abandonment:

1. **Extraneous vs. Intrinsic Cognitive Load ([Nielsen Norman Group](https://www.nngroup.com/articles/minimize-cognitive-load/)):** Intrinsic load comes from the domain itself (understanding taxes, health decay, or career tradeoffs). Extraneous load comes from interface friction—hunting across tabs, parsing unlabeled decimals, or reconciling inconsistent panels. Working memory holds roughly 4±1 active chunks; whenever extraneous navigation chrome consumes 3 chunks, the player cannot hold the simulation's causal tradeoffs in mind.
2. **Hick-Hyman Law ([Laws of UX](https://lawsofux.com/hicks-law/)):** Decision latency scales logarithmically with the number of visible alternatives ($T = b \cdot \log_2(n + 1)$), and degrades faster when options are ungrouped or semantically heterogeneous. Presenting 25+ flat sub-views or 300+ uncurated commands forces serial scanning rather than recognition.
3. **Pull-Tax vs. Push-Clarity:** Spreadsheet-style dashboards force a **pull model**—the player must proactively remember to audit 15 subtabs every turn to verify nothing silently deteriorated. In high-entity simulations (*Football Manager*, *Crusader Kings III*, *Dwarf Fortress*), pull-only navigation causes turn-to-turn exhaustion because "safe to advance time" cannot be verified at a glance.

### 1.2 Quantifying Surface Complexity in Deep Life Simulators

Empirical inspection of Birthseed's command and navigation surface illustrates the exact scale at which spreadsheet fatigue emerges if unmitigated:

| Surface Dimension | Verified Birthseed Count | UX Risk Without Gating / Structuring |
| :--- | :--- | :--- |
| Simulation commands (`Cmd*` constants) | 301 across `internal/sim/` | Flat command palettes exceed scannable working sets; newcomers cannot distinguish core monthly verbs from rare edge-case actions. |
| Canonical visibility-gated panels | 26 `Panel*` keys (`internal/sim/ui_visibility.go:15-40`) | Showing adult finance, crime, family office, estate, and civic panels at age 0 produces dead empty states and false affordances. |
| Desktop center sub-views | 5 top tabs, 24 primary subtabs + 4 nested legacy sub-views (`internal/webui/assets/index.html:165-331`) | Exceeds single-glance IA comprehension unless pruned dynamically by life stage and portfolio relevance. |
| Modal dialogs & popovers | 35 `<dialog>` modals + 3 footer popovers + 1 main-menu overlay (`internal/webui/assets/index.html:404-1474`) | Modal proliferation works well for display-first forms, but risks "modal maze" disorientation when cross-referencing state across views. |
| TUI minimizable modal states | 38 `MinimizedModalKind` variants (`internal/tui/model.go:107-144`) | Keyboard users require strict spatial landmarks and predictable escape/minimize semantics to avoid losing context. |

---

## 2. Progressive Disclosure & First-10-Minute Onboarding (FTUE) Patterns

Jakob Nielsen's [Progressive Disclosure](https://www.nngroup.com/articles/progressive-disclosure/) principle resolves the tension between newcomer approachability and veteran depth: expose the primary 80% workflow on the initial surface and defer specialized mechanics to secondary layers—ideally one interaction deep, never buried across opaque menu trees.

### 2.1 Comparative FTUE & Disclosure Patterns in Complex Simulators

| Reference Title | Primary Onboarding / Disclosure Mechanism | Key UX Lesson for Life Sims |
| :--- | :--- | :--- |
| ***Crusader Kings III*** ([CK3 Dev Diary #16](https://ck3.paradoxwikis.com/Developer_diaries)) | Guided starter scenario (Ireland) paired with **action-oriented alert banners** and **nested encyclopedia tooltips**. Non-actionable status reminders were stripped out of top alerts so banners mean *"you can and should resolve this now."* | Replace passive status spam with a single actionable triage queue; let players inspect rules inline without leaving the active decision. |
| ***Football Manager*** ([FM Development Update](https://www.footballmanager.com/news/development-update-football-manager-25)) | Unified **Portal** merging home + inbox via a **Tile -> Card** hierarchy, combined with **Staff Responsibilities** delegation. Tiles show glanceable macro state; clicking expands a Card with full tables. Delegation filters low-priority inbox noise. | Separate *what happens automatically* (autopilot/delegation) from *what requires player intent*. Pacing via an actionable feed beats manual menu polling. |
| ***Suzerain*** ([articy:draft Case Study](https://www.articy.com/en/showcase/suzerain/)) | Strict reading rhythm: **Briefing/Report -> Newspaper ideological feedback -> Dialogue/Bill decision -> Map/State update**. Information arrives diegetically on turn cadence rather than forcing dashboard excavation. | Frame quantitative state changes inside editorial artifacts (briefings, news clippings, memoir beats) so numbers acquire narrative stakes. |
| ***Volcano Princess*** & ***Growing Up*** ([Volcano Princess](https://store.steampowered.com/app/1669980/Volcano_Princess/), [Growing Up](https://store.steampowered.com/app/1191120/Growing_Up/)) | **Life-stage pacing** paired with explicit **turn action economy** (Action Points / schedule slots). Early childhood exposes a small handful of routines; adolescence unlocks classes, careers, and social circles incrementally. | Life stages are a natural progressive-disclosure scaffold: birth-to-childhood should teach time transport, focus, and vitals before introducing balance sheets or visas. |
| ***Dwarf Fortress* Steam** ([Game Developer](https://www.gamedeveloper.com/programming/how-tarn-adams-upgraded-and-optimized-dwarf-fortress-for-its-official-steam-release), [PC Gamer](https://www.pcgamer.com/tutorials-and-mouse-support-could-make-dwarf-fortress-on-steam-vastly-easier-to-play/)) | Replaced pure hotkey memorization with **mouse-clickable contextual menus**, searchable filters, consolidated single-window workshops, clickable hyperlinks in Legends Mode, and a short interactive tutorial. | Never force newcomers to memorize keyboard chords to discover verbs. Pair searchable palettes with visible, context-filtered buttons. |

### 2.2 The First-10-Minute Onboarding Arc for a Birth-to-Death Simulator

A high-retention FTUE in a non-3D life simulator follows four invariants:

1. **Zero-Config First Turn ("Play in 15 Seconds"):** Default entry should present a clean binary choice: *Immediate Random/Curated Start* (1 click) vs. *Custom Sandbox Constructor* (opt-in drawer/tab). Exposing 25+ demographic dropdowns before the player has pressed Play once spikes pre-game cognitive load.
2. **Life-Stage UI Unlocking with Signaled Transitions:** Hide structurally impossible subsystems (investments at age 4, retirement pensions at age 10, family offices at $200 net worth) rather than showing empty tables. When a milestone unlocks a tab (e.g., age 14 part-time work, age 18 markets/civic rights), emit a single milestone notice plus a subtle unseen-dot indicator that clears on visit.
3. **Push-Driven Triage Over Dashboard Pull:** During the first 10 minutes, the player should be able to play almost entirely from three focal zones:
   - **Time Transport + Monthly Focus** (intent setting),
   - **Active Opportunities / Pending Decisions** (push queue of immediate choices),
   - **Life Book / Chronicle** (readable narrative feedback of what just happened).
   Deep analytical tabs (Balance Sheet, World Atlas, Politics) remain pull-on-demand once curiosity is triggered by a narrative event.
4. **Contextual Coaching Over Modal Tour Walls:** Static multi-step spotlight tours (8+ consecutive popups on frame 1) suffer high skip rates because players lack mental models for the controls being pointed at. Pair a minimal 3-step orientation (Time, Vitals, Decisions) with **just-in-time coaching cues** triggered by live state transitions (first workload overload, first adult job eligibility, first cash surplus, first debt).

---

## 3. Causal Legibility Patterns

When a simulation models interacting systems (inflation, health decay, burnout equilibrium, visa scoring, career promotion), opaque outcomes feel arbitrary. Causal legibility answers three player questions in under 3 seconds: **"What changed?", "Why did it change?", and "What lever fixes it?"**

### 3.1 Four Proven Causal Legibility Architectures

#### A. Nested Tooltips with Lock Semantics (*Crusader Kings III* & *Victoria 3*)
Detailed in [CK3 Dev Diary #16](https://ck3.paradoxwikis.com/Developer_diaries) and [Victoria 3 Dev Diary #29](https://forum.paradoxplaza.com/forum/developer-diary/victoria-3-dev-diary-29-user-experience.1506484/):
- **Interaction model:** Domain terms and calculated metrics appear as highlighted inline tokens. Hovering reveals a primary tooltip; after a short configurable timer lock (or explicit middle-click / keyboard focus lock), the tooltip pins so the cursor can enter it and inspect secondary/tertiary terms without collapsing the parent.
- **Anti-frustration geometry:** Sticky hover corridors (safe-triangle bounding boxes) prevent diagonal mouse movement from accidentally dismissing the tooltip stack.
- **Formatted tables inside tooltips:** Later *Victoria 3* UX iterations replaced prose walls inside tooltips with compact key-value / additive-vs-multiplicative breakdown tables.

#### B. Transparent Modifier & Formula Breakdowns (*Victoria 3*)
Rather than displaying a naked scalar (e.g., `Stress: 74` or `Promotion Chance: 18%`), every derived value exposes a three-part provenance stack:
1. **Base value / Equilibrium target** (where the metric naturally settles),
2. **Signed monthly contributors** (grouped by additive flat terms vs. multiplicative penalties/bonuses),
3. **Actionable remediation pointer** (direct link or button to the top negative contributor).

#### C. Interactive Cause-Effect Node Graphs (*Democracy 4*)
Built by Cliff Harris (Positech Games) atop a custom neural-network simulation ([Democracy 4 Update](https://positech.co.uk/cliffsblog/2019/10/03/democracy-4-update/), [Democracy 4 Launch Blog](https://positech.co.uk/cliffsblog/2020/07/30/democracy-4-goes-on-saleomg/)):
- Every policy, metric, demographic group, and crisis is a node connected by directional, color-coded weighted edges (green supportive, red detrimental) rendered in crisp resolution-independent vector graphics.
- Inspecting any node immediately isolates **incoming inputs** (left) and **outgoing consequences** (right), eliminating hidden cross-system surprises.
- **Application to Life Sims:** Full-screen spiderwebs do not scale to 300+ actions, but **focused 2-hop local causal graphs** (or Sankey flow diagrams for money and load allocation) excel at explaining multi-factor loops like *Workload -> Strain -> Stress Equilibrium -> Health Decay -> Bio-Age*.

#### D. Contextual Lenses & News-to-Action Links (*Victoria 3* & *Football Manager*)
- **Lenses (*Victoria 3*):** Bottom/contextual command bars switch the primary spatial canvas (map or atlas) directly into an analytical overlay while exposing only actions valid for that lens—bridging "inspect data" and "act on data" in one view.
- **News-to-Action (*Football Manager* & *Suzerain*):** Every inbox item, chronicle beat, or macro news flash embeds direct deep-links or inline actions (e.g., an inflation surge headline links straight to *Cashflow & Taxes* or *Markets*; a burnout warning links directly to *Rest Focus* or *Vitals Inspector*).

### 3.2 Pre-Commit Preview Parity
In deterministic simulations, the highest-leverage causal pattern is **two-phase previewing**: showing guaranteed resource deltas, cooldowns, and calibrated probability ranges *before* commitment, while gating structurally invalid actions (hide) vs. resource-blocked actions (disable with exact localized shortfall). This removes trial-and-error clicking and turns every modal into a teaching surface.

---

## 4. Portrait & Aging Avatar Architectures Without 3D GPU Overhead

In text-heavy life simulations, portraits are not decorative: they serve as an **emotional anchor** across multi-decade runs, encode **age, health, stress, wealth, and culture pre-attentively**, and make multi-generational family trees scannable without reading every surname.

Birthseed imposes unusually demanding constraints on any offline portrait architecture:
- **Continuous aging `0 -> 100+`** (infant, toddler, child, adolescent, young adult, middle-aged, senior, elder),
- **318 distinct ethnicities** (`packs/modern-2026/heritage.yaml`, verified 318 entries) plus mixed-heritage parents,
- **Disability & assistive gear representation** (verified in `internal/domain/modern/disability_v2190.go`: mobility GMFCS tiers / cerebral palsy / wheelchairs, low vision / blind / canes / glasses, hard-of-hearing / deaf / hearing aids, Down syndrome, neurodivergence),
- **Attire, wealth tier, career, religion/headwear, and climate/weather cues**,
- **Dynamic mood & health cues** (burnout, illness, grief, vitality),
- **Multi-entity performance** (rendering 10–40 simultaneous NPC portraits inside Family Tree, Relationships, and Hall of Fame without GPU shaders or network calls, while preserving strict determinism).

### 4.1 Comparative Analysis of 4 Offline Portrait Architectures

| Architecture | Technical Mechanism | Visual Ceiling & Aging (`0 -> 100`) | Coverage of 318 Ethnicities & Assistive Gear | Determinism, Footprint & Multi-NPC Perf | Primary Tradeoff / Failure Mode |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **1. Parametric Layered SVG (Pure Vector DNA)** | Seeded geometric/Bezier SVG layers (head contour, skin/hair/eye palettes, wrinkle paths, eyewear, collars) composed at runtime in DOM. | **Low–Moderate** unless authored by a dedicated vector illustrator; geometric primitives look "flat icon / placeholder" at `>= 80px` (the exact limitation of simplistic procedural SVGs). Smooth continuous interpolation for age/wrinkles/greying. | **High breadth, low nuance:** Palette + basic feature parameterization scales trivially to 318 ethnicities via regional phenotype distributions and vector overlays for glasses/wheelchair/hearing aids, but naive geometry risks stereotyping or uncanny flatness. | **Best-in-class:** ~50–250 KB total code/SVG defs, zero raster memory, infinite DPI crispness, trivial 100% deterministic seed hashing, renders 50+ portraits in `<5 ms`. | Art direction ceiling is low unless built from hand-crafted modular vector art (similar to *Wildermyth* / *Griftlands* stylized vector illustrations rather than raw `<circle>` primitives). |
| **2. Modular 2D Paper-Doll Sprite Sheets (*CK2* / *RimWorld* / *Volcano Princess* model)** | Ordered Z-stack of pre-authored transparent PNG/WebP or SVG-exported illustrated layers (`BG -> BackHair -> Torso/Attire -> Neck -> Head -> Eyes/Brows -> Nose -> Mouth -> FrontHair -> FacialHair -> Wrinkles/Scars -> Assistive/Headwear -> MoodFX`) with runtime color-mask tinting (skin, hair, iris, fabric). See [CK2 Portrait Modding](https://ck2.paradoxwikis.com/Portrait_modding). | **High:** Illustrated painterly/editorial bust quality. Aging works via **5–6 anatomical age-bracket base heads** (Infant 0–2, Child 3–11, Teen 12–17, Adult 18–44, Mature 45–64, Elder 65+) combined with progressive alpha-blended wrinkle/nasolabial/eye-bag overlays and continuous hair desaturation/silvering + hairline recession. | **Very High via Phenotype Clustering:** Map all 318 ethnicities to ~12–18 overlapping **macro-phenotype trait distributions** (skin Fitzpatrick range, epicanthic/eye shape, nose bridge, lip fullness, hair curl/texture 1A–4C, cultural attire/headwear pools) with mixed-heritage parent gene blending. Assistive gear (glasses, hearing aids/cochlear implants, wheelchair headrest/collar cues, white-cane lapel/foreground badge) slots cleanly into dedicated Z-layers. | **High:** With WebP/AVIF grayscale-masked atlases + Canvas/CSS compositing, a full illustrated library fits in **15–40 MB** offline. Deterministic gene vector (`PortraitDNA`) guarantees identical faces across sessions and inherited likeness in Family Trees. Caching rendered `128x128` bitmaps handles 40+ NPCs smoothly. | Requires disciplined art production (strict anchor alignment across all age brackets so glasses, ears, headwear, and collars never clip). |
| **3. Procedural Canvas / Pixel-Art Generators** | Low-resolution (`32x32` to `64x64`) pixel-art modular assembly or algorithmic raster noise/shading drawn to HTML5 `<canvas>` with nearest-neighbor scaling. | **Moderate (Stylized):** Crisp nostalgic charm at small sizes (`48x48`), pairs decently with terminal aesthetics. Aging relies on discrete palette shifts (grey pixels, few wrinkle pixels) and silhouette swaps. | **Moderate:** Low pixel budgets limit subtle facial structure distinctions across 318 ethnicities and make small assistive gear (hearing aids, subtle fatigue cues) hard to read without clutter. | **Very High:** Tiny footprint (`1–5 MB`), instant `<canvas>` blitting, 100% deterministic. | Clashes visually with Birthseed's Light Editorial / Obsidian Dark workstation typography (editorial print aesthetic vs. retro pixel aesthetic). |
| **4. Generative-Assisted Static Component Library (Offline Curated Parts)** | Use offline/pre-release artist-directed generative tooling *during asset authoring only* to accelerate creating consistent illustrated **modular parts** (never runtime AI inference), then paint-over, normalize lighting/anchors, and ship as a curated Architecture #2 component kit (or fixed portrait pool). | **High (if modularized) / Brittle (if whole-portrait pool):** Whole-portrait static pools break aging continuity (a character jumps to a different person at age 45), break parent-child inheritance, and cannot reflect dynamic clothing/glasses/mood changes. Modularized component extraction solves this but demands heavy manual cleanup. | **Moderate–High (modular) / Low (whole-portrait):** Whole-portrait pools cannot cover `318 ethnicities x 6 age brackets x 2+ genders x assistive gear x wealth tiers` combinatorially (tens of thousands of images, gigabytes of disk). Modularized parts keep asset count bounded (`~300–500` clean layers). | **Moderate:** Runtime is identical to Architecture #2 once compiled into normalized layers; zero runtime GPU or AI dependency. | Whole-portrait static pools fail continuity and licensing/style consistency; only viable when strictly decomposed into artist-cleaned modular layers with unified lighting. |

### 4.2 Architectural Verdict for Non-3D Life Simulators

**Architecture #2 (Modular 2D Illustrated Paper-Doll with Deterministic `PortraitDNA` + Color-Mask Tinting)**—optionally authored as clean high-craft SVG path layers or alpha-masked WebP atlases—is the optimal offline architecture for a 0->100 global life simulator:

1. **Deterministic Inheritance (`PortraitDNA`):** Store a compact, immutable genetic vector on every person entity (inherited from biological parents via Mendelian/blended sampling in `kernel.RNG`, never hashed from mutable display names). Parent-child resemblance in the Family Tree emerges automatically without extra art.
2. **318 Ethnicities Without Combinatorial Explosion:** Never author 318 siloed asset folders. Map each ethnicity in `heritage.yaml` to weighted sampling priors over shared anatomical axes (skin melanin/undertone curve, hair texture `1A–4C`, eye/nose/lip/jaw morphology, and regional attire/headwear tags). Mixed-parentage characters blend priors naturally.
3. **Continuous Aging (`0 -> 100`):** Combine 6 structural head/shoulder silhouettes (`0–2`, `3–11`, `12–17`, `18–44`, `45–64`, `65+`) with continuous procedural modifiers: hair silvering interpolation (`age 40 -> 75`), wrinkle/fold opacity (`0.0 -> 1.0`), hairline shift, and biological-age offset (`bio_age_delta` accelerates or slows visible aging cues).
4. **Dynamic Simulation State Encoding (Pre-Attentive Reading):**
   - **Attire & Climate:** Layer collar/outerwear by `lifestyle_tier` + `career_track` + `seasonal_weather_label` (e.g., coat in winter, medical coat, uniform during conscription, prison tunic during incarceration).
   - **Health & Mood:** Subtle brow/mouth expression variants (`calm`, `stressed/strained`, `exhausted`, `content`, `grieving`) plus under-eye fatigue tint when `stress >= 70` or `chronic_burnout` is active, and a thin perimeter health/vitality ring (or clean monochrome portrait frame with subtle badge).
   - **Disability & Assistive Gear:** Dedicated non-clipping attachment slots for prescription glasses (age/low-vision), tinted glasses/white-cane badge (blindness), subtle behind-the-ear hearing aid / cochlear processor (hard-of-hearing/deaf with assistive gear), and wheelchair backrest/headrest frame behind the torso layer (mobility GMFCS >= 3 with wheelchair).
5. **Performance Across Family Trees:** Render portraits via a tiny deterministic compositor into a memoized LRU cache keyed by `(entityID, ageBracket, expression, attireHash, assistiveMask)`—zero 3D GPU overhead, <2 ms per bust, and identical output in Desktop WebUI and exported PDF Life Albums.

---

## 5. Dual-Client (Desktop Workstation + Terminal TUI) Parity UX Principles

Maintaining a single simulation kernel across both a mouse-rich Desktop Workstation (HTML/CSS/SVG) and a keyboard-first Terminal UI (Bubble Tea, `80x24` to `120x36+`) fails when either client tries to copy the other's layout geometry literally. True parity is **semantic and capability parity**, not pixel-identical layout cloning.

### 5.1 Translation Matrix: Workstation <-> Terminal

| UX Layer | Desktop Workstation Expression | Terminal TUI Expression | Shared Parity Invariant |
| :--- | :--- | :--- | :--- |
| **Navigation Depth** | 3-pane editorial workstation: Left Dossier/Focus rail + Center 5-tab/subtab canvas + Right Opportunities/Vitals/Bonds rail. | Compact 3-top-view hierarchy (`[1] Life`, `[2] Career & Money`, `[3] People & World`) with subtab strips and 2-column (`>=100x30`) vs. stacked (`80x24`) responsive tiers. | Same `UIVisibilityDTO` panel unlocks and unseen-dot cues drive both clients; zero orphaned commands in either client. |
| **Causal Inspection** | Hover/click `infoPopover` cards + inline sparklines/Sankey/Donut SVGs + 5-tab Vitals Inspector modal (`W`). | Single-key `[W]` Vitals Status Modal with structured contributor tables, bar gauges, and `[1..N]` remediation hotkeys; stat provenance drawer. | Both render the exact same signed `VitalDriverView` / `ActionPlan` DTOs from `internal/sim`. |
| **Action Discovery & Forms** | Display-first panels with gated CTA buttons (`gatedActionButton`) opening fixed-height `<dialog>` modals + `Ctrl+K` Action Command Palette. | Direct single-key panel verbs (with Cyrillic ЙЦУКЕН normalization) + `Ctrl+K` Command Palette + minimizable modal stack. | Identical `T1` (hide inapplicable) and `T2` (disable + localized reason) availability contract and pre-commit preview deltas. |
| **Portrait & Identity Anchor** | 2D layered illustrated portrait bust in Dossier, NPC Dossier modal, and Family Tree nodes. | Textual identity monogram / structured trait badge line (or optional Kitty/Sixel inline graphics fallback in capable terminals, strictly non-essential to layout). | Visual cues carried by the portrait (life stage, burnout, regime, assistive status, weather) ALWAYS have explicit localized text/pill equivalents so TUI and screen-reader users lose zero information. |
| **Decision Interrupts** | Minimizable `#dlg-interrupt` modal that parks into `#minimized-decision-banner` so the player can inspect tabs before deciding. | Minimizable modal stack (`MinimizedModal`) that parks into the Opportunities Dock while restoring exact cursor/step state on reopen. | Never trap the player in a blocking modal without an inspect-state escape hatch. |

### 5.2 Anti-Patterns to Avoid in Dual-Client Design
- **Flat Table Porting:** Copying a 9-column desktop financial table into an `80x24` terminal causes horizontal truncation and unreadable wraps. Terminals should promote the top 3 decision columns and push secondary attributes into an expandable row inspector.
- **Hidden Hotkey Dependency vs. Click Fatigue:** Desktop must never require memorizing single-letter TUI keys, and TUI must never require 12 `Tab` presses to reach a primary CTA. Both benefit from **numbered choice bindings (`1–9`)** on interrupts and a **unified searchable Command Palette (`Ctrl+K`)**.

---

## 6. Diagnostic UX Mapping Against Birthseed's Current Desktop & TUI

Direct inspection of Birthseed's current Desktop WebUI (`internal/webui/assets/`) and Terminal TUI (`internal/tui/`) reveals an unusually mature architectural foundation alongside several clear structural UX friction points.

### 6.1 Verified Structural Strengths

1. **Engine-Driven Progressive Disclosure (`internal/sim/ui_visibility.go`, `internal/webui/assets/js/actions.js:90-245`, `internal/tui/views.go:54-62`):**
   - `QueryUIVisibilityWithSeen()` computes 26 canonical panel unlock keys gated by age, ownership, net worth (`$2.5M` Family Office threshold), relationships, and content mode (`classroom`).
   - Both Desktop (`applyUIVisibility()`) and TUI (`queryUIVisibility()` + `unlockDotPlain()`) hide irrelevant minor-age surfaces (hiding the entire `Money` tab, Finance sidebar card, and `<6` Education subtab) and show unseen unlock dots + milestone notifications when new systems open.
   - TUI additionally implements **Easy vs. Pro Markets progressive disclosure** (`RenderMarketsTab`, `internal/tui/views.go:118-125`), defaulting newcomers to 3 guided funds + Auto-Invest with a one-key toggle to the full 36-index terminal.
2. **Display-First Canvas & Centralized Control Kit (`internal/webui/assets/js/ui_kit.js:1-450`):**
   - `gatedActionButton()` (`ui_kit.js:167-220`) enforces a disciplined T1/T2 pre-click availability contract: structurally inapplicable actions return `''` (hidden), while unaffordable or cooling-down actions render disabled via `lockedAction()` with a compact visible status and full localized tooltip.
   - `infoPopover()` (`ui_kit.js:264-284`) standardizes structured *What / Formula / How to Improve* tooltips, and `resolveText()` (`ui_kit.js:14-39`) prevents raw DTO leakage.
   - `horizonBar()` (`ui_kit.js:244-262`) unifies financial time slices (`1M / YTD / 1Y / 5Y / Life`) across charts and cashflow Sankeys.
3. **Strong Causal Legibility in Vitals & Cashflow (`internal/webui/assets/js/render_hud.js:285-695`, `internal/webui/assets/js/render_viz.js:215-360`):**
   - The right-rail Vitals card compacts state to 3 Tier-1 bars (`Health`, `Stress`, `Monthly Load`) with an equilibrium target tick mark, top monthly driver line, and bottleneck-matched urgent remediation CTAs (`render_hud.js:393-431` explicitly avoids offering Therapy when the bottleneck is pure Load overload at low stress).
   - Clicking any vital opens the 5-tab Vitals Inspector (`#dlg-vitals`), including a **3-Layer Stress Reconciliation Model** (`Current Effective Stress` / `Resting Equilibrium Target` / `Projected Monthly Drift`, `render_hud.js:567-600`).
   - Cashflow Sankey (`buildCashflowSankeySVG`, `render_viz.js:228-384`), Balance Sheet Donut (`buildBalanceSheetDonutSVG`, `render_viz.js:416-470`), and Gompertz Survival Curve (`buildGompertzSurvivalSVG`, `render_viz.js:1580-1620`) give high-legibility offline vector visualizations with theme tokens.
4. **Non-Trapping Decision Interruption & Bilingual Keyboard Ergonomics (`internal/webui/assets/index.html:175-182, 439-466`, `internal/tui/model.go:107-230`, `internal/tui/keymap.go:1-108`):**
   - Both clients allow minimizing blocking decision interrupts (`#minimized-decision-banner` in WebUI; `MinimizedModal` preserving cursor/step state in TUI) so players can inspect finances, relationships, or maps before committing.
   - `keymap.go` normalizes Russian ЙЦУКЕН physical keys onto QWERTY commands alongside layout-independent bindings (`Space`, `Ctrl+K`, `F1/F2`, Arrows, `1–9`).
   - Persistent regime banners (`#regime-banner`, `render_hud.js:250-282`) make incarceration and conscription constraints unmistakably visible without relying on the player to remember why career/travel actions are blocked.

### 6.2 Structural UX Friction Points

1. **Retired Placeholder Portrait Leaves the Dossier Without a Visual Identity Anchor (`internal/webui/assets/js/render_viz.js:1440-1508`, `internal/webui/assets/js/render_hud.js:40-46`, `internal/webui/assets/js/render_launch.js:88-93`):**
   - `buildAgingPortraitSVG()` in `render_viz.js` builds a rudimentary geometric circle-head SVG hashed strictly from `ov.full_name` (ignoring ethnicity, parentage, disability/assistive gear, career attire, and weather), using 6 hardcoded RGB skin tones and 6 hair colors.
   - Because that geometric SVG clashed with the editorial workstation aesthetic, both `render_hud.js:40-46` and `render_launch.js:88-93` explicitly hide `#dossier-portrait` and `#studio-portrait-preview` (`classList.add('hidden')`).
   - **UX Consequence:** The Character Dossier, Custom Birth Studio, Person Dossier modal, and Family Tree currently operate as text-only cards, losing pre-attentive aging, lineage resemblance, mood/fatigue, and cultural/attire cues.
2. **Shallow Tooltip & Cross-Panel Causal Navigation (`internal/webui/assets/js/ui_kit.js:264-284`, `internal/webui/assets/index.html:163-336`):**
   - `infoPopover()` is a single-level static tip button (`What / Formula / Improve`) rather than a *CK3/Victoria 3*-style lockable nested concept tooltip. Clicking a concept inside a tooltip or jumping directly from a Chronicle beat / World News headline / Moodlet pill to its governing simulation panel is not uniformly available across surfaces.
   - Similarly, while Vitals have a rich 3-layer causal breakdown (`#dlg-vitals`), other multi-factor scores (career promotion probability, credit score, visa approval odds, political approval) lack an equivalent standardized causal breakdown pattern.
3. **Onboarding Friction: Static 8-Step Spotlight Tour vs. Sparse Coaching Rules (`internal/webui/assets/js/tutorial.js:1-130`):**
   - `TUTORIAL_STEPS` runs an 8-step sequential highlight tour referencing adult-only concepts (Markets, Multi-Country Pensions, Family Tree, Replays) even when a new player starts at age 0 where the `Money` tab is hidden by `applyUIVisibility()`.
   - Conversely, `evaluateCoachingTip()` (`tutorial.js:76-111`) currently contains only 4 heuristic rules (`bw_overload`, `debt_warn`, `job_search`, `investing`), leaving childhood, education, health crises, housing, and social milestones without contextual guidance.
4. **Navigation Asymmetry & Modal Volume Between Clients (`internal/webui/assets/index.html:163-331, 439-1474`, `internal/tui/model.go:16-41`):**
   - Desktop uses a 5-tab top bar with 24 primary subtabs + 4 nested legacy sub-views and 35 `<dialog>` modals; TUI compresses the same world into 3 top views (`Life`, `Career & Money`, `People & World`) and 38 minimizable modal kinds.
   - While TUI's 3-view compression reduces tab-bar width cleanly for 80-column terminals, it increases reliance on modal drill-downs for domains that Desktop surfaces as first-class subtabs (e.g., `Secrets`, `Politics`, `Underground`, `Family Tree`, `Benchmarks`), creating a mental-model split for players switching between clients.
   - On Desktop, `Life` (7 subtabs) and `People & Power` (7 subtabs, with `Legacy` spawning a third horizontal tier of 4 filter pills at `index.html:326-331`) create three-level horizontal pill stacking on desktop widths—a classic Hick's Law / spatial-orientation hazard when all adult panels are unlocked.
5. **Custom Birth Studio Pre-Game Density (`internal/webui/assets/index.html:569-743`):**
   - Collapsing advanced identity (20 controls) and point-buy attributes (5 sliders) inside `<details>` accordions (`index.html:658-724`) is a solid progressive-disclosure start, but the default visible Custom Sandbox pane still stacks a preview bar, preset CRUD bar, 1,116-city searchable table, and 4 name inputs simultaneously inside one modal viewport before the player starts their first life.
6. **Action Command Palette Discovery Scale (`internal/webui/assets/js/render_panels.js:479-595`):**
   - The palette thoughtfully defaults to `Available Now` (hiding locked actions behind an explicit toggle) and supports category filter pills + search. However, with 301 total simulation commands across dozens of adult domains, an uncurated "Available Now" list for a wealthy adult still surfaces dozens of heterogeneous commands at equal visual weight (no "Recommended / Contextual for Current Life Stage" pinning or recent/pinned favorites).

---

## 7. Sources

- Nielsen, Jakob. *Progressive Disclosure*. Nielsen Norman Group: https://www.nngroup.com/articles/progressive-disclosure/
- Whitenton, Kathryn. *Minimize Cognitive Load to Maximize Usability*. Nielsen Norman Group: https://www.nngroup.com/articles/minimize-cognitive-load/
- Yablonski, Jon. *Hick's Law*. Laws of UX: https://lawsofux.com/hicks-law/
- Paradox Interactive. *Crusader Kings III Developer Diaries* (incl. Dev Diary #16: "Tutorials and Tooltips and Encyclopedias, Oh My!"): https://ck3.paradoxwikis.com/Developer_diaries
- Paradox Interactive. *Crusader Kings III Dev Diary #34: It's All About Appearances* (Portrait DNA & Aging Architecture): https://forum.paradoxplaza.com/forum/threads/ck3-dev-diary-34-its-all-about-appearances.1408168/
- Paradox Interactive. *Crusader Kings II Portrait Modding Reference* (2D Layered Sprite-Sheet & DNA Pipeline): https://ck2.paradoxwikis.com/Portrait_modding
- Paradox Interactive. *Victoria 3 Dev Diary #29: User Experience* (Lenses, Nested Tooltips, Modifier Breakdowns): https://forum.paradoxplaza.com/forum/developer-diary/victoria-3-dev-diary-29-user-experience.1506484/
- Paradox Interactive. *Victoria 3 Developer Diaries Index*: https://vic3.paradoxwikis.com/Developer_diaries
- Harris, Cliff (Positech Games). *Democracy 4 Update* (Vector UI & Neural-Network Causal Graph): https://positech.co.uk/cliffsblog/2019/10/03/democracy-4-update/
- Harris, Cliff (Positech Games). *Democracy 4 Launch Notes*: https://positech.co.uk/cliffsblog/2020/07/30/democracy-4-goes-on-saleomg/
- Sports Interactive. *Football Manager Development Update* (Portal, Tile & Card Progressive Disclosure): https://www.footballmanager.com/news/development-update-football-manager-25
- Articy Software / Torpor Games. *Suzerain Showcase & Narrative UI Case Study*: https://www.articy.com/en/showcase/suzerain/
- Game Developer. *How Tarn Adams Upgraded and Optimized Dwarf Fortress for Its Official Steam Release*: https://www.gamedeveloper.com/programming/how-tarn-adams-upgraded-and-optimized-dwarf-fortress-for-its-official-steam-release
- PC Gamer. *Tutorials and Mouse Support Could Make Dwarf Fortress on Steam Vastly Easier to Play*: https://www.pcgamer.com/tutorials-and-mouse-support-could-make-dwarf-fortress-on-steam-vastly-easier-to-play/
- Egg Hatcher / Gamera Games. *Volcano Princess*: https://store.steampowered.com/app/1669980/Volcano_Princess/
- Vile Monarch. *Growing Up*: https://store.steampowered.com/app/1191120/Growing_Up/
- Birthseed Local Codebase References: `internal/webui/assets/index.html`, `internal/webui/assets/js/{ui_kit,render_viz,render_launch,render_hud,actions,render_panels,tutorial}.js`, `internal/sim/ui_visibility.go`, `internal/domain/modern/disability_v2190.go`, `packs/modern-2026/heritage.yaml`, `internal/tui/{model,views,keymap}.go`.
