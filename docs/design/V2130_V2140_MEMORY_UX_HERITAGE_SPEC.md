# Birthseed `v2.14.0` – `v2.15.0` Specification: Personal Memory UX, Death-Screen Epilogue, Bilateral Historical Memory, 57-Country Cultural/Caste Depth & Family Law

**Status:** Approved Roadmap Specification (`2026-12-21`; shifted cleanly to `v2.14.0` Wave E & `v2.15.0` Wave F after `v2.11.0` Foundation promotion)  
**Target Releases:** `v2.14.0` (Wave E), `v2.15.0` (Wave F)  
**Predecessor:** [`V2100_V2120_VERTICAL_DEPTH_SPEC.md`](./V2100_V2120_VERTICAL_DEPTH_SPEC.md)  
**Successors:** [`V2150_ONOMASTICS_BIOLOGY_MULTIPLES_SPEC.md`](./V2150_ONOMASTICS_BIOLOGY_MULTIPLES_SPEC.md), [`V2160_EDUCATION_CAREERS_MILITARY_SPEC.md`](./V2160_EDUCATION_CAREERS_MILITARY_SPEC.md), [`V2170_FINANCE_INCLUSION_HOUSING_BENEFITS_SPEC.md`](./V2170_FINANCE_INCLUSION_HOUSING_BENEFITS_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 100% offline zero-telemetry execution, 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0` golden fixtures, and full TUI + WebUI/Electron parity.

---

## 1. Design Principles & Guardrails

1. **100% Offline & Privacy-First**: All bookmarks, journal notes, Hall of Fame dashboards, Life Compass emblems, blocked-name filters, and external-AI clipboard prompt exports stay strictly local. Zero outbound HTTP calls, zero third-party API keys, zero analytics.
2. **Institutional, Symmetric Historical & Structural Modeling (Zero Stereotyping)**:
   - Bilateral historical ties and tensions (`v2.15.0`) model verifiable institutional, diplomatic, linguistic, and legal-ancestry structures (visa barriers, diplomatic recognition, trade blocs, *jus sanguinis* repatriation, shared lingua franca, multi-decade sanction scars, generational family reconciliation). Every tension is dynamic, symmetric across 186 countries, and capable of decaying across peaceful decades or escalating after simulation wars/sanctions.
   - Ethnic, minority, caste, Indigenous, and subnational disparities model **strictly structural/socioeconomic environments** (access to schooling, formal credit, registration, regional life expectancy, and traditional livelihoods) with **zero innate attribute bias**.
3. **Positive-Capability Neurodivergence**: Neurodivergent profiles (consolidated in `v2.19.0` [`V2180`](./V2180_CLINICAL_DISABILITY_JUSTICE_MIGRATION_SPEC.md)) never act as flat statistical debuffs; every profile pairs realistic country-dependent diagnosis/accommodation friction with distinct aptitude upsides.
4. **Content Safety, Rating Compliance & Classroom Mode**:
   - Excludes graphic wartime atrocities, player-selectable self-harm, and any depiction or framing of sexual violence to protect multi-region age ratings (`ACB`/`USK`/`PEGI`/`ESRB`/Steam) and classroom usability.
   - Severe untreated mental-health crisis mortality (non-interactive statistical tail after repeated treatment/support off-ramps, phrased neutrally as sudden/undetermined passing) and non-graphic severe personal trauma (`ptsd_grief` with zero sexual or graphic-violence wording) are **completely disabled** when `ContentFilter == "classroom"`, as are acute ethno-political household-friction storylets.
5. **Progressive Disclosure**: Zero new top-level navigation tabs in TUI or WebUI/Electron. All controls mount cleanly inside existing Story, Life, Money, World, People, Settings, Death/Succession, and Hall of Fame panels.

---

## 2. `v2.14.0` (Wave E) — Personal Memory UX, Death-Screen Epilogue, Age-5 Temperament, Tutorial, `2026` Prices & Romance Polish

### D1. Chronicle Bookmarks (`★`), 1-Line Player Notes (`✎`) & Death-Screen Epilogue
- **State (`internal/domain/modern/components.go`)**:
  - Add `StarredChronicleSeqs []uint64` (`json:"starred_chronicle_seqs,omitempty"`, cap `32`) and `PlayerNotes []PlayerJournalNote` (`json:"player_notes,omitempty"`, cap `64`: `{Tick, Seq, Text string <= 160 runes}`) on `PersonComponent`.
- **Commands (`internal/sim/`)**:
  - `toggle_star_chronicle` (`{seq}`): toggles bookmark on any personal chronicle entry (deterministic, zero RNG).
  - `add_journal_note` (`{text, seq}`): appends a UTF-8 rune-capped (`<= 160` runes) personal note at current tick.
  - **In-Life `"Pause & Reflect"` Prompts (Ages `5` / `15` / `30` / `50` / `70`)**: Optional, toggleable low-friction reflective milestone cards summarizing the era just lived (with 1-click bookmark/note hook).
  - **Per-Device Cross-Life Storylet Deduplication (`seen_storylets` in `config.yaml` / SQLite)**: Softly down-weights recently seen non-essential ambient storylets across consecutive runs on the same machine while preserving deterministic seed replay when `Ironman`/Challenge mode is active.
- **Explicit Death-Screen Summary (`internal/sim/reflection_v2100.go`, `internal/tui/endscreen.go`, `internal/webui/assets/js/render_center.js`)**:
  - Extend `LifeReflectionView` (`query.life_reflection`) with three dedicated epilogue sections rendered **directly on the Death Screen** (both TUI `EndScreen` and WebUI/Electron `renderDeathModal`):
    1. **`UnachievedDreams []string`**: Uncompleted Bucket List goals, unfulfilled `ChildhoodDreamTrack`, and un-echoed high-weight `MemoryAnchors`.
    2. **`EstrangedKin []string`**: Living or deceased close relatives (`RelParent`/`RelChild`/`RelSibling`/`RelExSpouse`) with severed/low-opinion ties (`Strength < 25` or prolonged estrangement) at time of passing.
    3. **`Farewells []string`**: Final farewell reflections from closest living spouse/partner, children, and confidants (`Strength >= 65`) — or a quiet solitude note if none remain.
  - Add **Player-Authored Farewell Letter / Ethical Will & Funeral Wishes (`CmdWriteHeirLetter`)** surfaced to the chosen heir upon `CmdPassToHeir`, **Custom Character Nickname & End-of-Life Epitaph Editor** (`omitempty` on `PersonComponent`, rendered on Life Card & Memorial), **Death Screen `"Life in Quirky Numbers"` Fun Trivia Card** (cups of coffee/tea, books read, flights, years worked, pets loved), and **1-Click `"Copy Plain-Text Life Summary"`** for Discord/forums alongside `"Copy Prompt for External AI"`.
- **Chronicle & Offline AI Clipboard Prompt Export**:
  - `internal/chronicle` elevates starred beats into chapter highlights and weaves player notes into the corresponding chapter prose and `.md`/`.html`/`.json` biography exports.
  - Add `BuildBiographyPrompt(lang)` returning a compact, structured plain-text summary + literary prompt that users copy locally with one click (`Copy Prompt for External AI`) with zero built-in LLM APIs.

### D2. Cross-Life Hall of Fame Dashboard (3,000+ Lives) & Enhanced Charts / World Map / Survival Curve
- **Hall of Fame Aggregate, Side-by-Side Comparison & Derived Trophy Wall (`internal/sim/hall_of_fame_summary.go`, `internal/sim/trophies.go`)**:
  - Compute local SQLite aggregate summary (`query.hall_of_fame_summary`) scaling cleanly to `3,000+` archived local lives with pagination/filtering + **Side-by-Side `"Compare Two Lives"`** diff modal + **Derived Cross-Life Trophy & Rare Milestones Wall** (`~20` rare feats derived purely from `[]HallOfFameRecord` + active `WorldState`, zero save bloat).
- **UX Delight Quick-Wins**:
  - **`"What If? Fork Here"` 1-Click Button** directly on blocking interrupt modals (`!IronmanMode`, calling existing `timeline.fork`).
  - **`"On This Day — 10 / 20 / 30 Years Ago"` Chronicle Memory Flash** on the Life Desk, **Chronicle Quick-Search, `"Milestones Only"` Filter & Year-Boundary Dividers**, **Mood- & Context-Reactive Aging SVG Portrait**, **Hemisphere-Aware Seasonal Weather & Climate Strip in HUD** (`CityComponent.Latitude` + `Tick%12`), and **Reduced-Motion-Safe Milestone Celebration Toast**.
  - **Great-Grandchildren (4th Living Generation)**: extend `WireExtendedKinEdges` (`dynasty_v0212.go`) beyond `RelGrandchild` and wire the dead `"great_grandparent"` case in `views_v01b.go:1569`.
  - **Procedural WebAudio Soundscape (`V2220` §1)** ships alongside `v2.14.0` UX/Speeds so players immediately get state-reactive ambient music & `4x–16x` throttled micro-SFX.
- **Annual Income/Wealth Chart, Personal Migration World Map & Gompertz Survival Curve (`internal/webui/assets/js/render_viz.js`, `state.js`, `internal/tui/journal_graph.go`)**:
  - Hydrate `JournalPoint` `IncomeUSD`, `ExpensesUSD`, `PassiveIncomeUSD`, and `DebtUSD` into WebUI `state.js` & render an interactive **Annual Income vs. Expenses vs. Net Worth Trajectory SVG** alongside TUI sparklines.
  - Add a **Personal Migration Overlay** on `buildWorldMapSVG` showing birth-origin pin, lived/visited country highlights, and curved **migration arcs** between cities lived in.
  - Add a **Gompertz Country Survival Curve SVG (`S(age)` `0–100y`)** plotting the character's birth/residence country cohort survival curve, current age marker, and exact longevity survival percentile.

### D3. Emergent Age-5 Temperament, 6 Hidden Childhood Gifts & Childhood Dream
- **Blank-Slate Infancy -> Emergent Age-5 Temperament (`internal/domain/modern/temperament_v2130.go`, `internal/systems/household/`)**:
  - Grounded in Rothbart's Children's Behavior Questionnaire (CBQ; Rothbart et al., 2001, *Child Development* 72(5):1394–1408) & Thomas-Chess goodness-of-fit:
  - Replace hardcoded Age-0 starter trait pairs (`bootstrap.go:860-864`) and hardcoded `["curious"]` newborns (`reproduction_v132.go:494`, `npc_autonomy_v0212.go:540`) with blank-slate infancy (`0–4`) where 3 continuous temperament dimensions (**Surgency/Extraversion**, **Negative Affectivity**, **Effortful Control**, `1..100`) emerge by Age `5` from moderate parental heritability + early household stability/parenting goodness-of-fit, mapping smoothly into starting `Traits` at Age `5` (`r = 0.48–0.79` stability).
- **6 Hidden Childhood Gifts & Childhood Dream (`internal/domain/modern/components.go`)**:
  - Roll `0..2` of 6 latent childhood gifts (`musical_ear`, `spatial_eye`, `number_sense`, `storyteller`, `kinesthetic_grace`, `social_magnet`) linked to the top `LatentAptitudes` axes (discovered via Fog-of-Discovery beats at ages `5–14`, granting early hobby/school velocity).
  - Set an optional formative `ChildhoodDreamTrack` (`omitempty`) at age `6–10` shown on the Character Dossier; reaching `Rung >= 3` in that track grants a one-shot fulfillment milestone + `MemoryAnchor`, while leaving it unfulfilled surfaces in Death Screen `UnachievedDreams`.

### D4. Playback Speeds (`1x–16x`), Accessibility, Safety Controls, Finance & Romance Polish
- **Unified `1x / 2x / 4x / 8x / 16x` Playback Speeds & `Next Decision / Milestone »`**:
  - Expand TUI (`internal/tui/model.go`) from `1x/2x/4x` to `1x/2x/4x/8x/16x` and add a full **`1x / 2x / 4x / 8x / 16x` Speed Selector + hotkeys** in WebUI/Electron (replacing hardcoded `650ms` `setTimeout` in `actions.js:56`), persisted via `DefaultPlaySpeed` in `config.yaml`.
  - Add deterministic `StepUntilBoundary(maxTicks=24)` (`Next Decision / Milestone »`) advancing `StepOneTick` until a `PendingInterrupt`, milestone birthday, major life shock, death, or guardrail fires, plus optional **`"Hide decision cards"` in Auto mode** and a gentle **long-session break reminder** toggle in Settings (`config.yaml`).
- **Desktop App Interactive UI & Gameplay Tutorial (`internal/webui/assets/js/tutorial.js`, `internal/config/config.go`)**:
  - **Guided Spotlight UI Tour (WebUI & Electron, EN/RU)**: 8-step interactive, skippable (`Esc`), replayable (`Help -> Replay Tutorial`) spotlight tour covering Topbar/Time/Speeds (`1x–16x`, `Next »`, `Nominal` vs `2026` Prices), Character Vitals/Bandwidth (`[W]`), 5-Tab Workspace (`Story`/`Life`/`Money`/`World`/`People & Power`), Chronicle & Interrupts (`Preview()` odds + `"What If? Fork Here"`), `⌘K` Command Palette & Actions Hub, Money/Cashflow/Markets, People/Visas, and Timeline Forking/Dynasties (full keyboard focus, zero overlap, all 6 WCAG themes, Playwright E2E verified; compact quick-start card parity in TUI `Help`).
  - **Just-in-Time Contextual Coaching Tips**: Non-intrusive, dismissible, first-encounter 1-line tips (first BW overload, job search, university, investing, visa/relocation, debt warning) persisted via `TutorialCompleted` & `TutorialHintsEnabled` in `config.yaml`.
- **Accessibility, Display Price Basis (`Nominal` vs `Real 2026`), Localized Crisis Helplines & `"Leave out frightening scenes"` Toggle**:
  - **Inflation-Adjusted Price Basis Toggle (`DisplayPriceBasis`: `"nominal"` | `"real_2026"` in `config.yaml`, `[F2]` Settings & clickable HUD pill)**: Pure presentation-layer deflator in `internal/sim/currency_display.go` dividing displayed amounts by `CPIIndex / RedenomFactor` (zero simulation mutation, zero RNG, zero snapshot break) so players in `1960` or `2153` can instantly read every balance, salary, price, and net worth in intuitive **2026 constant purchasing power** (with clear `2026` basis badge & hover/drawer nominal counterpart; extends cleanly to `ppp_2026` in `v2.18.0`).
  - WebUI/Electron Font Scale (`90%`/`100%`/`115%`/`130%`) and Local Name Blocklist (`BlockedNames []string`, cap `64` in `config.yaml`).
  - Wire `Config.ContentFilter` parity into TUI Settings (`internal/tui/settings_modal.go`) AND add an independent **`LeaveOutFrighteningScenes bool`** toggle (`config.yaml` + TUI/WebUI Settings) softening/suppressing distressing events (disasters, kinetic wars, severe medical/trauma scares) independently of `classroom` crime filtering.
  - Add an offline **Country-Localized Crisis Helpline Footer** (`988` US/CA, `116 123` Samaritans UK/IE, national EU/JP/KR/RU lines + `findahelpline.com`) on Help, MH Crisis, and Death screens with zero network calls.
- **Reverse Mortgage (`65+` Homeowners)**: Two-phase `open_reverse_mortgage` for `AgeYears >= 65` with low-LTV primary residence drawing SFC-conserved tax-free monthly equity up to `60%` LTV, settled cleanly on sale or estate liquidation.
- **Multi-Country Pension Breakdown UI**: Surface existing `v0.16.2` `PensionContribMonthsByISO`, bilateral totalization (`IsPensionTotalizationISO`), and per-country FX pension entitlements cleanly in Money / Retirement Planner (zero duplicate engine rewrite).
- **Custom Pet Naming, Breeds/Coat Colors, Shelter Ages, Litters & `RequireHasPets` Quirks**: Add `rename_pet` (`<= 32` runes), `Breed` & `CoatColor` on `PetRecord`, adoptable puppy/adult/senior shelter ages (replacing hardcoded `AgeMonths: 12` at `commands_health.go:971`), optional litters & lost-pet search storylet, plus `RequireHasPets` QBN predicate + 4 joyful pet quirk/trick/mischief vignettes (pet count runs on `v2.11.0` organic soft-cap).
- **Vehicle Trade-In (`CompGarage` car/motorbike trade-in UI surfaced cleanly from `v2.13.0`)** and **Destination Legal-Safety Badges** (`IdentityFamilyLaw`) in the 186-country Visa Matrix.
- **Romance & Pre-Wedding Enhancements**:
  - **Pre-Wedding Financial Disclosure Card** inside `CmdMarry` preview & `OpenWeddingModal` (partner savings, debt/liabilities carried into marriage, credit score, joint-pool/prenup projection).
  - **Post-Affair Open Relationship Option**: Add 4th direct choice (`negotiate_open_relationship`, governed by `ComputeOpenPolyConsentOdds`) inside `affair_discovery_confrontation` (`expanded_v122.go:165-167`).
  - **Matchmaking Agencies (`DatingPlatformMatchmaker = "matchmaking_agency"`)**: Paid vetted marriage-broker tier (regional formats: *Kekkon Sōdanjo*, *Gyeolhon Jeongbo Hoesa*, family matchmaker) with upfront fee, verified income/education/marriage-intent filters, and higher compatibility baseline; plus 3 dedicated late-life (`65+`) widowed/senior romance storylets.

---

## 3. `v2.15.0` (Wave F) — Bilateral Historical Memory, 57-Country Structural/Caste Depth, Statelessness, Cultural Family Law & Seasonal Festivals

### E1. Bilateral Historical Memory & Evolving Geopolitical Scars (`BilateralHistory`)
- **Static Seed Table (`packs/modern-2026/world_earth.yaml` / `internal/domain/modern/bilateral_history_v2140.go`)**:
  - Curated institutional & diplomatic ties (`BilateralTieDef`) covering:
    - **Linguistic / Institutional / Post-Colonial Blocs**: `post_soviet` (`rus` lingua franca, mutual networks, divergent EU/CIS paths), `ex_yugoslav` (`hbs` mutual intelligibility + bilateral friction), `ibero_america` & `lusophone` (fast-track Spain/Portugal naturalization), `commonwealth`, `francophonie`, `nordic`, `eu_eea`, `gcc`, `asean`.
    - **Documented Diplomatic / Border Frictions**: verifiable passport/visa bans, non-recognition, or elevated sanction risk (`ISR` <-> non-recognizing MENA states, `IND` <-> `PAK`, `ARM` <-> `AZE`, `PRK` <-> `KOR`/`USA`/`JPN`, `RUS` <-> sanctioned EU/Baltic corridors, `GRC`/`CYP` <-> `TUR`, `SRB` <-> `XKX`/`HRV`/`BIH`).
- **Dynamic Runtime Graph Memory (`internal/kernel/graph.go`, `internal/systems/macro/geopolitics.go`)**:
  - Add `RelHistoricalScar` (`Strength` in `[-1.0, +1.0]`) seeded from `BilateralHistory` and scaled by `BirthEra` (`1960`/`1980`/`2000`/`2026`). Active `RelSanctions`/crises deposit `30–50`y decaying scars into Gen 2+ and `Evolved World 2070+`; sustained `RelTradePact`/peace heals scars (`+0.02/yr`).
- **Gameplay Consumers**: Visa/border corridors, *Jus Sanguinis* Ancestry Repatriation (`>= 25%` `HeritageShare` unlocking `VisaAncestryRepatriation` in `ISR`/`DEU`/`POL`/`HUN`/`ITA`/`IRL`/`ESP`/`PRT`/`ARM`/`GRC`), defense/diplomatic security clearances, replacing the 8 hardcoded Western sanction initiator ISOs (`macro/geopolitics.go:12-15`) with data-driven `BilateralHistory` alliance/sanction blocs, and 12 cross-border family reconciliation storylets (suppressed in `classroom`).

### E2. 57-Country Ethnicities, Minorities, Caste, Subnational Disparities & Traditional Livelihoods
- **Empirical Grounding (Zero NC/SA Databases)**: Grounded in primary national censuses and surveys (India NFHS-5 2019–21 & SRS; Nepal NSO 2021; Pakistan PBS 2023; Bangladesh BBS 2022; Sri Lanka DCS 2012; China NBS 2020; Stats SA 2022; KNBS 2019; GSS 2021; CSA Ethiopia; NPC Nigeria; US Census 2020; StatCan 2021; IBGE Censo 2022; INEGI 2020; INE Guatemala 2018; DANE/INEC/INEI/INE Bolivia 2024/INE Chile/INDEC 2022; ABS 2021; Stats NZ 2023; ONS 2021; Destatis; INSEE; INE Spain; GUS Poland; INS Romania; NSI Bulgaria; KSH Hungary; Rosstat 2021; Israel CBS; HCP Morocco 2024; UNESCO ICH; Council of Europe / EU FRA; DellaPergola AJYB).
- **Schema & Structural Mechanics (`packs/modern-2026/heritage.yaml`, `world_earth.yaml`, `internal/domain/modern/subnational_v2140.go`)**:
  - Extend `CityComponent` / `world_earth.yaml` with `AdminRegion`, `SettlementTier` (`metro` | `urban` | `peri_urban` | `rural`), and subnational structural scalars (`SubnationalLEDeltaYears`, `SubnationalLiteracyMult`, `SubnationalInformalMult`) — e.g., India Kerala (LE `>75y`, literacy `96–99%`) vs UP/Bihar (LE `64–66y`), China Shanghai (`84y`) vs Tibet/Qinghai & Xinjiang/Uyghur (`70–75y`), Japan Hokkaido Ainu & Taiwan Indigenous (`2.7%`) regional heritage cohorts, and Australia Indigenous LE gap (`-8.1..-8.8y`).
  - Add optional `SocialStratum` (`omitempty`: India `general`/`obc`/`sc`/`st` with NFHS-5 state weights + affirmative-action *Reservation* university/civil-service quotas; Nepal `khas_arya`/`janajati`/`madhesi`/`dalit`; South Africa `black_african`/`coloured`/`white`/`indian_asian` + BEE/linguistic profiles; Brazil `parda`/`branca`/`preta`/`indigena`/`quilombola` + public-uni quotas).
  - Add **Traditional Livelihoods** (`TraditionalLivelihoodID`, `omitempty` on `PersonComponent` / rural-heritage cohorts): *Jeju haenyeo* (Korea, UNESCO ICH), Sámi reindeer herding (`NOR`/`SWE`/`FIN`), Maasai pastoralism (`KEN`/`TZA`), Inuit Arctic subsistence (`CAN`/`GRL`/`USA`), Mongolian *malchin* herding (`MNG`, *dzud* climate risk), Quechua/Aymara Andean agro-pastoralism (`PER`/`BOL`), Maya (`GTM`/`MEX`), Māori (`NZL`), First Nations/Métis (`CAN`), Adivasi/ST (`IND`), plus transnational **Roma**, **Jewish**, **Armenian**, **Kurdish**, and **Amazigh** diaspora networks (wiring previously unused `HeritageOverlap` into diaspora mutual-aid, language preservation, and community storylets — strictly zero innate stat bias).

### E3. Unregistered Births & Statelessness (UNICEF 2024 & UNHCR 2024–2025)
- **Empirical Parameters (`packs/modern-2026/world_earth.yaml`)**:
  - Add `BirthRegistrationRate` per country + `30%` urban-rural ratio (`UNICEF 2024`: global `77%`, SSA `51%` [Eastern/Middle `41%`, Southern `88%`], Central/Southern Asia `78%`, E/SE Asia `94%`, LatAm `95%`, HIC `99%+`).
  - Replace hardcoded universal *jus soli* in `bootstrap.go:944-945` and `reproduction_v132.go:485` with country citizenship acquisition rules (*jus soli* vs *jus sanguinis* vs GCC citizen-only rules) + `BirthRegistered bool` and `StatelessCohortID string` (`omitempty` on `PersonComponent`, default `true` for pre-`v2.15.0` saves).
- **Documented Stateless Cohorts & Legal Remedies**:
  - Model verifiable UNHCR 2024–2025 stateless populations: **Rohingya** (`BGD` / `MMR` / `MYS`), **Côte d'Ivoire** non-displaced, **Thailand** hill-tribe & unregistered minorities (incl. 2024 Cabinet naturalization pathway), **Latvia** (*nepilsoņi*) & **Estonia** ("grey passport") non-citizens, **Kuwait** Bidoon, and **Dominican Republic** undocumented cohorts.
  - **Concrete Gameplay Friction & Remedies**: Unregistered births block issuing a passport, Study Abroad, formal university exams in strict states, and formal bank KYC (`v2.18.0`) until resolved via **`CmdRegisterBirth`** (late civil registration with document fee/wait + local legal aid), administrative naturalization amnesties, or UNHCR asylum/resettlement pathways.

### E4. Cultural Marriage Law, Polygyny (Where Legal), *Mahr*/*Khula*, *Kafala* & Surname Choice
- **Bride Price / Dowry**: Optional culturally gated SFC transfer in `CmdMarry` (*lobola*, *mahari*, *caili*, regional dowry) with family-opinion impact and negotiation choice.
- **Statutory Legal Polygyny (`<= 4` Wives Where Legal)**: Generalize `ValidateNoBigamyInvariant` (`relationships_v122.go:196`) -> `ValidateLegalMarriageLimit(ws, actorID, cc, pc)` preserving strict `<= 1` legal spouse in all monogamous jurisdictions while allowing up to `4` wives where permitted by statutory Islamic or customary personal-status law (`SAU`, `ARE`, `EGY`, `IDN`, `MYS`, `NGA` customary/Sharia, `SEN`, `KEN`, `ZAF` customary, etc.), subject to financial maintenance minimums, first-wife notification/consent laws, and household `Strain` dynamics.
- **Islamic *Mahr* & *Khula***: Add prompt + deferred *mahr* marital dower contract (`MahrDeferredAmount` in SFC obligation) on Islamic personal-status weddings and wife-initiated *khula* divorce option (waiving/returning *mahr*).
- ***Kafala* Legal Guardianship**: In MENA/Islamic personal-status jurisdictions where plenary adoption is prohibited, offer *kafala* sponsorship/guardianship preserving the child's birth lineage and surname while allowing voluntary testamentary bequests (`<= 1/3` *wasiyya* compatible with *Faraid*).
- **Kinship Guardianship, Non-Kin Foster Care & Symmetric Marital/Divorce Surnames**:
  - Add `accept_kinship_guardianship` for orphaned minor nieces/nephews/grandchildren, route orphaned minor protagonists to living adult kin (grandparents -> aunts/uncles -> adult siblings) before institutional foster care, add **`CmdBecomeFosterParent`** (fostering non-kin children on `RelGuardian` with state foster stipend + optional adoption), and add an **Age-18 Foster Aging-Out Crossroads** (transition stipend vs housing crunch / adult adoption).
  - Extend wedding (`MarryPayload`, `EnterCivilUnionPayload`), divorce, and childbirth with explicit **gender-symmetric `SurnameChoice`** (`keep`, `take_partner`, `partner_takes_actor`, `both_hyphenate`, `revert_birth`, `matrilineal`) lifting the female-only `BioSexFemale` check (`commands_social.go:625`), supporting same-sex shared/hyphenated surnames, fixing the dead `"matrilineal"` branch (`reproduction_v132.go:369`) for matrilineal communities (Minangkabau, Khasi, Akan), and recording every change in `IdentityHistory`.
- **Explicit Parental Estrangement & In-Law Elder Care**:
  - Add two-phase **`CmdEstrangeRelative`** (allowing explicit adult estrangement/reconciliation with abusive/estranged parents or kin, pausing obligations and surfacing cleanly on Death-Screen `EstrangedKin`) and **In-Law Elder Care** dilemmas/support choices when a spouse's aging parent needs care (`parenting_elder_v130.go`).

### E5. Seasonal Festivals (`30+`), Returning-Day Micro-Choices, Wellbeing Guardrails & Environmental Hazards
- **Seasonal Festivals (`30+`), Returning-Day Micro-Choices, Homeland Pilgrimage, DNA Secrets & Diaspora Care Packages**: `30+` bilingual, month/faith/region-gated cultural festivals + `40` Top-20 everyday cultural vignettes + Returning-Day Micro-Choices (suppressed during crisis/war/illness/incarceration) + **Ancestral Homeland Pilgrimage & 20–40y First-Love/Childhood-Friend Reunion** + **Uncovered Generational Family Secrets & Consumer DNA Tests** + **`RequireExpat` Diaspora Care Package & Holiday Call Home** vignettes. *(Positive-Capability Neurodivergence & Para-Sports are consolidated cleanly into `v2.19.0` [`V2180_CLINICAL_DISABILITY_JUSTICE_MIGRATION_SPEC.md`](./V2180_CLINICAL_DISABILITY_JUSTICE_MIGRATION_SPEC.md).)*
- **Safe Mental-Health Crisis Tail & Non-Graphic Trauma (`ptsd_grief`)**:
  - Involuntary statistical mortality tail ONLY under prolonged severe untreated `depression` + extreme `stress >= 90` + isolation AFTER multiple therapy/medication/intervention warnings, rendered neutrally (`Unexpected passing during a severe personal crisis`) — zero player action, zero self-harm prose, **100% disabled in `classroom`** (replaced by medical-leave hospitalization).
  - Abstract non-graphic severe personal trauma storylet (`personal_trauma_crisis`) triggering existing `ptsd_grief` + therapy/legal recovery with zero sexual or graphic-violence wording — **100% disabled in `classroom`**.
- **3 Deterministic Offline Cohort Peers & Offline Humanitarian NGO Directory ("The World This Life Met")**:
  - 3 seed-derived same-tick contemporaries across Low / Middle / High income countries surfacing comparative check-ins at Ages `18`, `35`, `60`, and End-of-Life Reflection.
  - Static offline directory of verified international humanitarian/SDG organizations (e.g., UNHCR, UNICEF, MSF, WaterAid, IRC, GiveDirectly) contextually matched to challenges experienced during the run (statelessness, disasters, WASH/poverty, health) on the End-of-Life Reflection card with zero outbound tracking.
- **Environmental Hazards, Historical/Regional Wars (`1960–2026`), Air Quality, Grid Outages & WASH Infrastructure**:
  - **Dedicated Wildfire Channel & NOAA Seismic Intensity Tiers**: Split `wildfire` out from `drought_heat` (`queries_planners.go:839`) with wildfire smoke/evacuation events and tiered seismic severity.
  - **World Bank WDI Fine-Dust Haze (`PM2.5`, `EN.ATM.PM25.MC.M3`, CC BY 4.0) & Clean-Cooking Smoke (`EG.CFT.ACCS.ZS`, CC BY 4.0)**: Country/city seasonal haze episodes + rural solid-fuel indoor smoke exposure coupled to respiratory NCD risk and mitigated by `water_air_filtration` / clean-cookstove upgrade *(strictly commercial-safe World Bank WDI — zero WHO GHO NC/SA data)*.
  - **World Bank Power Outages / Load-Shedding & WASH Infrastructure**: Empirical country/city outage frequency (rolling blackouts impacting remote work & SMEs, mitigated by `solar_backup`) + clean piped water & sanitation/toilet access tiers (`WASH` rural/urban split affecting waterborne CMNN risk & household plumbing upgrades).
  - **Regional & Historical Kinetic Wars (`1960–2026`)**: Non-graphic macro/geopolitical war shocks across supported birth eras (`1960`–`2026`) modeling mobilization/draft surges, rationing, infrastructure damage, currency shocks, and refugee/asylum waves (respecting `LeaveOutFrighteningScenes` & `classroom` guardrails).

---

## 4. Verification & Release Contract (Per Wave)

Every wave (`v2.14.0`, `v2.15.0`) MUST pass before merging to `main`:
1. `make check` (`0` `golangci-lint` issues incl. `depguard`, `TestDeterminism -count=5`, all per-package coverage gates).
2. `go test -race ./internal/sim -run TestGolden` verifying 100% backward compatibility with frozen `v1.0.0` & `v2.0.0` snapshots.
3. `go run ./tools/balance -mc -seeds 200 -strict` & `ArchOptimizerBot` wealth/burnout envelopes + `Ledger.VerifyConservation()` = `0` leaks.
4. `packs/l10n_ast_test.go` (`0` new hardcoded Cyrillic Go literals, `100%` EN/RU parity in `packs/modern-2026/locale/`).
5. Headless Playwright Chromium E2E (`workstation.spec.mjs` + `promo_site.spec.mjs`) with zero fluid overlaps across 5 viewports and zero `axe-core` critical/serious violations across all 6 WCAG themes + visual inspection of fresh TUI/WebUI PNGs.
6. CI-first two-step forward-only release tagging (`git push origin main` -> wait `CI (main)` `success` -> `./scripts/tag_release.sh vX.Y.Z --push`).
