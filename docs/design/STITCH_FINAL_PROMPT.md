You are redesigning and unifying the complete terminal UI/UX architecture of WORLDLINE — an institutional-grade real-world life, personal finance, and macroeconomic simulation built with Go Bubble Tea and Lipgloss.

ATTACHED REFERENCE SCREENSHOTS (20 PNGs, v1.0.0 BASELINE):
The 20 attached PNG files (01 through 20) document every current screen of the v1.0.0 terminal interface:
- 01–02: Launch screens (Random Birth 186-Country Explorer & Sandbox 186 Custom Birth)
- 03–06: [1] Life Desk (Wide 120x36 English, Literary Book Mode, Compact 80x24, Russian Cyrillic 120x36)
- 07–11: [2] Career & Money (Career & Lifestyle, Pro Markets 36-Index Sparklines, Monthly Cashflow Ledger, My Businesses w/ Docked Inspector Drawer, My Stuff & Luxury Store)
- 12–13: [3] People & World (Social & Kinship Tree, 186-Country World Macro & City Hazards)
- 14–19: Overlays & Modals (Actions Hub `/`, Education Multi-Step Wizard, Action Preview & Odds Breakdown, Settings Config Form, Family Tree & Dynasty Lineage Graph, Blocking Interrupt Dilemma)
- 20: End Screen & Dynasty Heir Succession

TASK:
Using all 20 attached screenshots as structural and content references, redesign and unify the entire WORLDLINE UI into a single cohesive terminal design system, reusable component kit, and complete suite of core and upcoming roadmap screens (v1.0.2 through v2.0.0), eliminating layout inconsistencies, visual clutter, duplicated modal patterns, and status-truncation bugs while preserving full information density.

================================================================================
1. STRICT TERMINAL FIDELITY & ANTI-SAAS CONSTRAINTS
================================================================================
- Surface & Grid: Authentic modern Linux/macOS desktop terminal emulator window (1184x778 px viewport representing a strict 120x36 monospaced character-cell grid, plus responsive 100x30 Standard and 80x24 Compact layouts; 9.6x20 px uniform character cell ratio; 16 px horizontal and 14 px vertical outer window padding; window bar 30 px tall).
- Typography: 100% monospaced typography everywhere ("DejaVu Sans Mono" or "JetBrains Mono", 15 px regular 400 and bold 700, 20 px line height). Tabular numeric alignment on every financial column, delta, probability, and gauge. Zero proportional sans-serif fonts anywhere in TUI screens (only optional Desktop Companion Screen G uses hybrid sans prose).
- Strict Anti-SaaS Ban: ZERO drop shadows, ZERO blur or glassmorphism, ZERO color gradients, ZERO rounded SaaS cards or pill buttons, ZERO user avatars, ZERO decorative illustrations, ZERO marketing copy. Every clickable action renders as a crisp bracketed terminal command token (`[Space]`, `[2x]`, `[/ Actions]`, `[Tab: Minimize]`).
- Maximum 2 Visual Border Levels: Render 1 px box-drawing hairline borders (`╭─╮│╰─╯`) ONLY around primary top-level panes and Layer-1 modals. NEVER nest a bordered box inside another bordered box.
- Inner Pane Grammar: Separate internal content strictly via clean typographic hierarchy, subtle full-width horizontal hairline rules (`─`), borderless header-rule tables (horizontal divider `─` beneath bold headers, zero vertical column rules), rounded Unicode tree connectors (`├──`, `╰──`, `│`), 1-cell colored vertical left rails (`┃ `) for callout/outcome sub-cards, and 1-cell right-edge scroll rails (`│` track, `┃` thumb — rendered only when content overflows).
- Data Visualization Primitives: 8-subcell precision progress meters (`▏▎▍▌▋▊▉█` + `░`) and 10-cell sparklines (`▁▂▃▄▅▆▇█`).
- Zero Layout Shift: Reserve fixed column widths for cursor indicators (`> ` vs `  `), 4-cell HUD gauges (`████`), priority badges, and scroll rails so navigation never shifts columns.

================================================================================
2. EXACT COLOR TOKENS & 3 ADAPTIVE POLARITIES (WCAG AA >= 4.5:1)
================================================================================
Primary Polarity — Worldline Precision Dark Obsidian:
- Canvas / Backdrop: `#0B1120` | Terminal Window Chrome: `#111827` | Elevated Surface: `#0F172A`
- Selected Row / Active Focus: `#F8FAFC` text on `#1E293B` background | Muted Pill: `#94A3B8` on `#1E293B`
- Hairline Panel Border & Rules & Scroll Track: `#334155` | Scroll Thumb: `#94A3B8`
- Accent / Panel Titles / Active Tab Underline / Layer-1 Modal Border: `#38BDF8`
- Brand Badge (" WORLDLINE "): `#0B1120` text on `#0EA5E9` fill
- Primary Text / Char Identity: `#E2E8F0` | Labels / Secondary / Locked / Muted: `#94A3B8` (never low-contrast dark slate)
- Positive / Inflows / Ready / Healthy: `#4ADE80` (`┃ ` Success Rail: `#34D399`)
- Warning / Medium Strain / Missing Req: `#FBBF24`
- Negative / Health Risk / Deficit / Interrupt Border: `#F87171`
- Critical Banner / Alert Pill: `#0B1120` text on `#EF4444` fill

Light Terminal Polarity Variant:
- Canvas `#F8FAFC`, Window Chrome `#E2E8F0`, Hairline Border `#CBD5E1`, Primary Text `#0F172A`, Labels `#475569`, Muted `#64748B`, Accent/Modal Border `#0369A1`, Brand Badge `#FFFFFF` on `#0369A1`, Selected Row `#0F172A` on `#DBEAFE`, Positive `#15803D`, Warning `#B45309`, Negative `#B91C1C`, Critical `#FFFFFF` on `#B91C1C`. Never place dark-slate selection bars on light backgrounds.

Okabe-Ito Colorblind-Safe Dark Variant:
- Accent/Brand `#D68FB5`, Positive `#56B4E9`, Warning `#F0E442`, Negative `#FF7A3D`, Critical `#0B1120` on `#FF7A3D`.

================================================================================
3. ACCESSIBILITY, NON-COLOR CUES & BILINGUAL CYRILLIC BUDGET
================================================================================
- Mandatory Non-Color Cues: Every semantic color MUST pair with an explicit shape, sign, or label so screenshots remain unambiguous even in monochrome or colorblind modes:
  1. Autopilot pill explicitly reads `[Auto:ON]`, `[Auto:OFF]`, or `[Auto:PAUSE]` (never ambiguous `[Auto]`).
  2. Chronicle and Literary Book entries carry tone markers (`▲ `, `▼ `, or colored `┃ ` rail).
  3. HUD vitals show explicit alert markers and direction deltas (`HP 61! ▼`, `ST 76! ▲`, `BW 114/100!`).
  4. World Macro Inflation cells append regime markers (`18.4%!`, `4.2%~`, `2.1%`).
  5. Probability, Risk, and SBLOC LTV bars pair visual fills with text bands (`86% High`, `48% Med`, `22% Low`).
  6. Disabled buttons or gated tabs carry lock/prerequisite tags (`[⊘ Sell]`, `[⊘ Age 18+]`, `[⊘ Need MD]`, `[! Need €1.2K]`, `[✓ Ready]`, `[● In Progress]`, `[✓ Done]`).
  7. Cashflow KPI strips style each metric independently (`Net/mo: +€2,830` positive, `DTI: 38%!` warning) rather than tinting an entire summary line one color.
- Bilingual Russian Cyrillic Expansion (+25–35% Slack): Preserve 25–35% horizontal margin on every tab strip, HUD bar, modal button row, and footer hint bar so Russian Cyrillic translations render cleanly without wrapping chrome or clipping numbers.

================================================================================
4. GLOBAL PERSISTENT CHROME (3-LINE HUD + 1-LINE FOOTER)
================================================================================
Top HUD (Rows 1–3, zero wrapping, clickable hit-targets clearly delimited):
- Line 1 (Identity & Simulation Clock): Left solid `#0EA5E9` `" WORLDLINE "` badge + `"2027-07 · Age 28 (Adult) · Berlin"`. Right-aligned clickable controls: `[> Playing]`, `[1x]`/`[2x]`/`[4x]`, `[C:1m]`, `[Graph]`, `[EN]`.
- Line 2 (Vitals, Clickable Gauges & Priority-Shedding Pills): Numeric vitals (`Health ████ 84`, `Stress ██░░ 42 ▲`, `BW 68/100`, `Edu 76`, `Rep +32`, `Cash €18.4K`, `NW $214.5K`) NEVER truncate with `...`. Clicking `Health`, `Stress`, or `BW` opens the `[W]` Vital Causality Inspector. Right-aligned status pills compress cleanly (`[Auto:ON]`, `[Queue: 1]`, `[Paused: 1]`, `BURNOUT`, `[! 1]`) with consistent padding.
- Line 3 (3-View Navigation Bar): `[1] Life` · `[2] Career & Money` · `[3] People & World` on left; `[/ Actions]` · `[F2 Settings]` on right.

Strict 1-Line Global Footer (Row 36):
- Left muted `#94A3B8`: `[Space] Play · [+/-] Speed · [.] Step · [J] Graph · [I] Info · [/] Actions · [F2] Settings · [?] Help`.
- Right anchored slot: compact typed Toast pill (`Auto-invested €420` in `#38BDF8` / Warning in `#FBBF24`) + version tag (`v1.0.2`). Toasts occupy their own non-destructive slot on the footer or modal toast strip and NEVER overwrite modal action buttons or crush `[?] Help` off-screen.

================================================================================
5. UNIFIED WORKSPACE SCREENS & 6 CANONICAL MODAL ARCHETYPES
================================================================================
Primary Views:
1. `[1] Life Desk`:
   - Wide 3-pane layout (`About You` + `World News` stacked left ~30%, `Life Story` + anchored `Planned Queue` + `Opportunities & Paused Dock` center, optional docked `[i] Details Inspector` right with `#38BDF8` border and live Vital Drivers + `[W: Full Status Diagnostics]` link). Compact `80x24` gracefully stacks the profile summary above Life Story and switches Inspector to an overlay.
   - Include clickable `[Comfortable]` Lifestyle pill, 5-item fixed-width `Current Focus` radio selector (`Recover`, `Upskill`, `● Grind Career`, `Network`, `Scout Deals`), Chronicle category filter strip (`All · Career · Money · Family · Health · World`) alongside `[Log | Book · B]` toggle, and scrollable history.
2. `[2] Career & Money`:
   - Sub-tab strip: `Jobs & Lifestyle` · `My Businesses` · `Markets & Bonds` · `My Stuff & Shop` · `Monthly Cashflow`.
   - `Markets & Bonds` (Pro): Action bar (`[M: Easy Mode] [B: Buy] [S: Sell / Liquidate] [A: Auto-Invest Config] [O: Buy Bond] [T: 10Y] [X: Sell Bond]`), live Auto-Invest & SBLOC LTV rule strip, left 36-index borderless table with 10-cell sparklines & pinned 3-line Selected Asset Detail Footer, right Sovereign Bonds table + Trade Liquidation (`1 sh / 25% / 50% / Max Sellable / Sell All` with lockup/LTV guards) & Auto-Invest Config (`Net Income` vs `Cash Surplus`, `%`, `Reserve Months`, `Asset`).
   - `My Businesses`: Owned-venture `┃ ` left-rail cards supporting co-founder selection, M&A targets, post-IPO live public governance & buybacks/retained earnings, multi-class cap tables, `2/20` Family Office fund management, and R&D/pricing levers alongside Start New Venture picker.
   - `Monthly Cashflow`: Per-metric color-coded KPI bar (`Net/mo`, `Savings %`, `Passive Cov %`, `DTI %`, `Runway`), balanced Inflows vs Outflows hairline panes, and Land Dev / HELOC / Loan prepay shortcuts.
3. `[3] People & World`:
   - Sub-tab strip: `People & Family` · `World & Cities`.
   - `People & Family`: Rounded kinship tree (`├──`, `╰──`, `│`) grouped into Family & Kin (including minor children custody/schooling tags and elder-care indicators), Work/Mentors, Friends/Circles, and `Memorial (Deceased)` showing explicit Death Year & Cause of Death (`† Elena Weber · Mother · Age 54 · Deceased 2026 · Cardiovascular Disease`). Right pane shows Selected Contact / Memorial Dossier + Heirloom provenance + Wedding/Partner Relocation hooks + `[F: Dynasty Tree]`.
   - `World & Cities`: Borderless 186-country macroeconomic table with inflation `!`/`~` cues, sanctions/geopolitical regime risk, diaspora network reach, remittance corridor fees, and 1,116-city relocation cards with visa odds & partner plan selector.

6 Canonical Modal Archetypes (Unifying All Overlays & Future v1.0.2–v2.0.0 Features):
1. **Command Palette / Search** (`Actions Hub /` & `Global Search G`): Centered modal with `[Esc: Close]`, live `Search: _` filter, 2-pane split (left 8 numbered categories w/ ready counts `│` right action list w/ right-aligned `[✓ Ready]` / `[! Need $X]` / `[● In Progress]` / `[⊘ Need MD]` status badges), plus dedicated bottom Warning/Block Reason strip cleanly separated above footer actions.
2. **Selectable List Picker** (`Direct 5-Tier Lifestyle Picker`, `Trade Liquidation`, `Job Search`, `Credentials`, `Plans`, `Housing`, `Travel`, `Wedding`, `Pets`, `Bucket List`): Filter bar, single-line scrollable rows comparing key stats side by side (e.g., all 5 Lifestyle tiers `Frugal` -> `Ultra` with Cost/mo, BW delta, Monthly effects, and `[Current]` / `[! Runway <1m]` badge), pinned Selected Detail Footer, and action bar.
3. **Form / Option-Cycler Configurator** (`Settings [F2]`, `Auto-Invest [A]`, `Autopilot`, `Estate & Wills`, `Credit & Debt Prepay`, `Retirement Withdrawals`, `Finance`, `Identity`, `Family Plan`, `Crime`, `Civic & Lobbying`): Unsaved indicator (`· modified`), 2-column aligned rows (`Label` 42% · `< Value >` 58% with live local FX preview), explicit Color Mode (`Default` / `Okabe-Ito` / `High Contrast`) & Polarity (`Dark` / `Light`) controls, non-destructive Toast slot, and `[Save / Reset / Close]`.
4. **Multi-Step Wizard** (`Education & Residency Enrollment [U]`, `Mortgage`, `Mobility [V]`, `Launch / Curated Scenarios / Adult Quick-Starts`): `#0EA5E9` Brand step header (`Step N/M`), country/preset selector (`[<] Germany (DEU) [>]`), `lipgloss/tree` prerequisite hierarchy showing high-school -> BA -> `Master / Conversion` -> `Medical Residency (Ординатура / ACGME) & Board Specialty` / `Legal Clerkship & Judicial Track`, Career Path Roadmap preview, and `[F: Financing]` / `[Enter: Next]` / `[Esc: Back]` bar.
5. **5-Zone Action Preview & Blocking Interrupt** (`Action Preview`, `Opportunity`, `Blocking Crisis Interrupt`): Pinned header + `[◷ Duration]` pill + `[Tab: Minimize]`; Zone 2 borderless `Guaranteed Effects` table; Zone 3 8-subcell `Success Odds` meter + 2-col `Positive Drivers` vs `Penalties & Risks` (`│` separator); Zone 4 side-by-side `┃ ` Left-Rail `On Success` (`#34D399`) vs `On Failure` (`#F87171`) sub-cards; Zone 5 pinned `[✓ Confirm (Enter)] [Tab: Minimize] [Esc: Cancel]`. Blocking crises use `#F87171` outer hairline border.
6. **Tabbed Reader / Diagnostics / Tree** (`Vital & Status Causality Inspector [W]`, `Family Tree [F]`, `Timeline Diff [D]`, `Life Book & Dynasty Biography`, `Strategic Decision Planners` [Tax/Retirement, Career/Visa, Financial Stress-Test], `Secrets & Fog-of-War Dossier`, `Help [?]`): Sub-section tab strip (`[1]..[4]`), 4-column top Vital Summary strip (`Health`, `Stress -> Eq.`, `Bandwidth Load`, `Efficiency`), 2-column split diagnostic body (itemized stressors/buffers, Bio-Age decomposition, BW consumers, `┃ ` warning modifier rail, recent shocks), and 1-click remediation action bar at bottom.

================================================================================
6. REQUIRED OUTPUT DELIVERABLES
================================================================================
Produce a cohesive multi-screen design system and gallery covering:
A. **Unified Token & Component Architecture Sheet:** Complete Obsidian Dark, Light Terminal, and Okabe-Ito Colorblind tokens, border/rail hierarchy, HUD & non-crushing Toast footer, badges/meters/sparklines, and all 6 canonical modal archetypes.
B. **[1] Life Desk Redesign (120x36 Dark + Light + Okabe-Ito Variants):** Including docked `[i]` Inspector Drawer, Chronicle filters, clickable Lifestyle pill, and compact `80x24` responsive adaptation.
C. **[2] Career & Money (Markets & Cashflow + Trade Liquidation & Auto-Invest Modals):** Plus Business ownership `┃ ` rail card pattern.
D. **[3] People & World (Kinship Tree + Memorial Cause of Death + 186-Country Macro):** Including `[F]` Dynasty Tree continuity.
E. **Unified Modal Showcase Grid:** Actions Hub (`/`), 5-Zone Action Preview, Education & Regulated Residency/Law Wizard (`Step 1/4`), and Direct 5-Tier Lifestyle Picker.
F. **[W] Vital & Status Causality Inspector:** Full 4-pillar Health / Stress Equilibrium / Bandwidth Overload / Efficiency breakdown with 1-click remediation controls.
G. **Next-Gen Desktop Companion Screen (1440x900):** Evolves the exact Obsidian Dark (`#0B1120` / `#38BDF8` / `#4ADE80`) visual DNA, keycap badges (`[1]`, `[/]`, `[W]`, `[I]`), tabular monospace telemetry, and 2 px sharp hairline panels into a live multi-pane desktop/web workstation using crisp editorial sans-serif ONLY for Literary Life Book chapters.
