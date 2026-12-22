# Birthseed `v2.23.0` Specification: Daily Agency, Wishes, Life Rhythm & Sanctuary Living

**Status:** Approved Roadmap Specification (`2026-12-22`; Wave N = `v2.23.0`)  
**Target Release:** `v2.23.0` (Wave N)  
**Predecessor:** [`V2210_BEHAVIORAL_TYPOLOGY_NPC_DIORAMA_SPEC.md`](./V2210_BEHAVIORAL_TYPOLOGY_NPC_DIORAMA_SPEC.md) (`v2.22.0` Wave M)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, YAML-driven content via `packs.Loader` + `SimPackHash`, and full TUI + WebUI/Electron parity with zero new top-level tabs.

---

## 1. Wishes, Fears, Custom Goals & Personal Codes (`O1`)

Gives players constant, self-authored short- and medium-term expression between major life milestones:
- **Dynamic Whims, Fears & Self-Authored Custom Goals**:
  - Add `Whims []ActiveWhim` (`omitempty`, cap `4`) on `PersonComponent`: 2–3 rolling 3–12m character-voiced wishes derived deterministically via `kernel.SplitRNG` from traits, `v2.22` typology, active contacts, and recent beats (e.g., *cook for an aging parent*, *learn a song*, *apologize to a rival*), plus 1 active **Fear** (*stagnant career*, *outliving friends*) that can be actively confronted.
  - Add a **Custom Goal Builder (`CmdAddCustomGoal`)**: players pick a target metric/milestone + optional deadline to track their own self-authored life aims. Fulfilling Whims/Goals awards bounded Micro-Moodlets and `MemoryAnchors` (strictly zero cash minting).
- **Personal Life Vows & Codes of Living (`LifeVows []ActiveVow`, cap `3`, `omitempty`)**:
  - Opt-in self-imposed adult commitments (*Zero-Debt Vow*, *Minimalist `<= 4` Items*, *Zero-Flight Climate Pledge*, *10% Radical Generosity*, *Lifelong Learner*) checked deterministically each tick; sustaining a vow builds resilience & unique Memoir titles, while breaking it triggers a crisp moral crossroads (*Renounce* vs *Make Amends*).

---

## 2. Customizable Weekly Life Rhythm, Micro-Moodlets & Signature Rituals (`O2`)

- **40-Block Customizable Weekly Life-Rhythm Sliders (`RoutineAlloc *[6]uint8`, `omitempty`)**:
  - Optional replacement for rigid single-choice `FocusMode` (`nil` = legacy `FocusMode` for 100% golden-save compat; existing presets act as 1-click templates): distribute 40 weekly blocks across *Work/Study*, *Rest/Sleep*, *Family/Social*, *Hobbies/Craft*, *Fitness/Outdoors*, and *Side Ventures* via two-phase `set_life_rhythm` (compact bar widget in `Life` Desk: numeric keys in TUI, sliders in WebUI).
- **Situational Micro-Moodlets & Everyday Seasonal Weather Atmosphere (`Moodlets []Moodlet`, cap `8`, `omitempty`)**:
  - Short-lived (`1–6m`) positive and negative emotional weather chips (*Creative Flow*, *Fresh Nest*, *First Harvest Joy*, *Homesick*, *Sleep-Deprived New Parent*, *Heartbroken*, *Post-Concert Euphoria*, *Cabin Fever*) triggered via `EventBus`, plus **hemisphere/latitude seasonal weather atmosphere** (winter heating spikes, heatwave AC costs, first snow, monsoon/spring-allergy moodlets), with net stat/stress nudges strictly clamped inside `MaxStackedAfterglow` / `PassiveStressBuffer` bounds and reflected subtly in portrait mood & `Life` HUD chips.
- **Signature Personal Rituals (`Rituals []string`, `packs/modern-2026/rituals.yaml`)**:
  - Choose personal recurring rhythms (*Dawn 5K Run*, *Evening Journaling* enriching Memoir prose, *Sunday Family Dinner*, *Coffee-Shop Regular* spawning neighborhood acquaintances, *Weekly Farmers' Market*, *Vinyl Listening Hour*, *Letter-Writing to Distant Kin*, *Digital Sabbath*) with soft-capped `1–2 BW` + modest SFC upkeep (`HouseholdPoolID`) feeding `"How They Lived"` Memoir passages.

---

## 3. Sanctuary Homes, Magnum Opus Projects, Collections, Homesteading & Alternative Living (`O3`)

- **Long-Term Passion Projects ("Magnum Opus" Builds)**:
  - Add `PassionProjects []PassionProject` (`omitempty`) for multi-year non-commercial labors of love (restoring a wooden sailboat, writing a family cookbook, hand-building a violin, restoring a stone cottage, building a backyard observatory) with optional spouse/child/friend co-builders (`2–6 BW` + material outlays via `HouseholdPoolID`), yielding a named, inheritable **Crafted Artifact** with custom inscription.
- **Home Rooms, Renovations & Sanctuary Aura**:
  - Extend `PropertyComponent` with `Rooms []RoomUpgrade` (scaled by `BaseAreaSqm`: *Home Library*, *Soundproof Studio*, *Sunroom Greenhouse*, *Chef's Kitchen*, *Maker Workshop*, *Home Sauna/Gym*, *Guest Suite*) and `DecorStyle` (*Minimalist*, *Warm Rustic*, *Heritage*, *Bohemian*), granting targeted skill/hosting perks and modest appraisal lift while clamping stress relief within `PassiveStressBuffer`.
- **Themed Collections & Personal Gallery (`packs/modern-2026/collections.yaml`)**:
  - Collect affordable or luxury 5-piece sets (*First-Edition Books*, *Vinyl Records*, *Fossils & Minerals*, *Mechanical Watches*, *Stamps*, *Botanical Specimens*, *Vintage Cameras*) via flea markets, travel (`VisitedISO3s`), auctions, or NPC gifts. Completing a set unlocks a **Home Gallery / Museum Loan** prestige beat and unified heirloom dynasty inheritance (sub-inflation resale cap preventing arbitrage).
- **Homesteading, Smallholding, Vineyard / Orchard & Animal Rescue Sanctuary**:
  - Optional `Homestead *HomesteadState` (`omitempty`) on owned rural/suburban land (*Permaculture Garden*, *Artisanal Vineyard*, *Heritage Orchard*, *Apiary*, *Animal Rescue Sanctuary*) with seasonal planting/harvest cycles tied to `Clock.Month` and Schema v3 climate/hazards, direct household grocery offset, and capped farmers'-market micro-sales (`HouseholdPoolID`).
- **Alternative & Nomadic Dwellings**:
  - Extend `HousingMode` + `DwellingMeta` (`omitempty`) with **Camper-Van / RV** (low-cost domestic city hopping), **Liveaboard Sailboat** (coastal hubs, mooring fees, sailing synergy, storm risk), **Off-Grid Cabin** (low utility bills, solitude calm, commute friction), and **Intentional Co-Housing** (shared meals & upkeep, built-in community vs privacy trade-offs).

---

## 4. Verification & Acceptance Gate (`v2.23.0`)
1. `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compat (`RoutineAlloc == nil` legacy `FocusMode` parity), `packcheck` EN/RU parity for `rituals.yaml` & `collections.yaml`.
2. `tools/balance -mc -seeds 200 -strict` (`ArchOptimizerBot`) confirming zero stress-buffer bypass or collection/homestead arbitrage (`Ledger.VerifyConservation() == 0`).
3. Playwright Chromium E2E + `axe-core` + visual TUI/WebUI PNG inspection across `Life` Desk & `Money -> Housing`.
