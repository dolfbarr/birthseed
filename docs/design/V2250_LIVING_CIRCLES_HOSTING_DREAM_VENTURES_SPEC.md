# Birthseed `v5.5.0` Specification: Living Circles, Intentional Hosting, Passion Ventures & Eccentric Moonshots

**Status:** Approved Active Roadmap Specification (re-targeted to `v5.5.0` per [`ROADMAP.md`](../architecture/ROADMAP.md))  
**Target Release:** `v5.5.0` (formerly Wave O `v2.24.0`)  
**Predecessor:** [`V2240_AGENCY_WISHES_RHYTHM_SANCTUARY_SPEC.md`](./V2240_AGENCY_WISHES_RHYTHM_SANCTUARY_SPEC.md), `v4.8.0` Business Command Center, and `v5.4.x` Episodic Memory / Living-Town hooks  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`/`v4.8.0` golden corpora, YAML-driven content via `packs.Loader` + `SimPackHash`, strict TypeScript (`ADR-0006`) + Tailwind CSS v4 (`ADR-0007`), uniform `>= 90.0%` Go and `>= 90%` WebUI/Electron coverage, and [`ADR-0010`](../architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md) Focused Companion TUI + `DesktopOnlyCommands` policy.

---

## 1. Custom Social Clubs, Intentional Hosting & Found Family (`P1`)

- **Founding & Leading Custom Social Clubs ("Third Places")**:
  - Add `SocialClubs []CustomClub` (`omitempty`, soft-capped via `2–4 BW` + venue dues to `HouseholdPoolID`): found, name, and run a recurring local circle (*Book Club*, *Tabletop RPG Campaign*, *Garage Band*, *Running Crew*, *Supper Club*, *Mutual-Aid Chapter*, *Film Society*, or persistent *Hobby Club* officer tier) inviting up to 8 real `KindPerson` contacts.
  - Tracks **Cohesion** and **Tradition**, spawns organic hobby/club peers (`OriginHobby`), and triggers emergent member cross-drama (members dating, creative splits, local exhibitions/tournaments, charity drives).
- **Intentional Hosting & Guest Chemistry Matrix (`CmdHostGathering`)**:
  - Two-phase proactive hosting command (*Dinner Party*, *Housewarming*, *Holiday Reunion*, *Listening Salon*, *Circle Salon*, *Farewell Toast*) letting players invite 2–8 guests across circles, pick budget & home-cooked vs catered (`Chef's Kitchen` / `Guest Suite` bonuses from `v2.23.0`), and resolve a deterministic **Guest Chemistry Matrix** using `ComputeCompatibility` + `v2.22` NPC Typology — forging real **NPC-to-NPC graph edges** and warm introductions (`OriginMutual`).
- **Named Neighbors (`RelNeighbor`), Local Barista/Neighbor Chain, Roommate House Rules & Found-Family Households**:
  - Add persistent named neighbor links (`RelNeighbor` in `kernel/graph.go`, 1–2 local neighbors: spare key, noise dispute, borrowing tools, local block warmth) + a recurring **Local Barista / Corner-Shop Owner & Neighbor** 3-beat chain (`min_residency_months: 12`, gentle stress relief during tough periods).
  - Extend `v2.18` named roommates with compatibility/tidiness screening, **House Rules** (*Quiet*, *Communal Meals*, *Loose*), and chore/lease storylets.
  - Allow promoting long-term close friends/housemates (`Strength >= 80`, `>= 36m`) to **`FoundFamily`** (`Relation.Tags`, zero extra entities): unlocks shared holidays, hospital/elder caregiving, and optional will/heirloom inclusion without romance.
- **Organic Relationship Arcs**:
  - Three two-phase commands operating on existing `RelationGraph` edges + `MemoryAnchors`: **Confess to Best Friend** (slow-burn romance vs awkward rift), **Propose Rival Truce** (convert rival into ally/co-founder), and **Convene Mentorship Circle** (late-career players guide protégés whose autonomous wins feed Chronicle pride).

---

## 2. Boutique Passion Ventures, Modern Medici Patronage, Pilgrimages & Moonshots (`P2`)

- **Boutique Passion-Venture Micro-Shops (`BizArchetypePassionVenture`, `packs/modern-2026/passion_ventures.yaml`)**:
  - Distinct low-headcount (`1–8` staff), high-fulfillment dream shops with neighborhood regulars and realistic profit ceilings (zero `ArchOptimizerBot` infinite scaling), integrating cleanly with `v4.8.0` Stitch Business Command Center archetypes & non-residential premises: **Indie Bookstore**, **Indie Game Studio**, **Craft Microbrewery / Coffee Roaster**, **Boutique B&B / Mountain Lodge**, **Private Dojo / Dance Studio** (linking `v2.21`), **Indie Record Label**, and **Vinyl/Curio Shop**. Reuses 100% of existing SFC `FirmComponent` accounting & `Money -> Businesses`.
- **Midlife Reinvention, Sabbatical Pilgrimages & Great Expeditions (`ActiveExpedition`, `CmdLaunchExpedition`)**:
  - Deliberate 3–12m identity resets (continental thru-hike, overland rail/bike crossing, silent monastery retreat, solo ocean circumnavigation, citizen-science polar trek) pausing active employment via sabbatical hooks, running 3–5 trail dilemmas, awarding an earned-trait swap + permanent `v2.22` Typology shift, and unlocking a **"Second Act" Career-Pivot Bridge** reducing mid-career lateral entry friction on one chosen track.
- **Private Arts, Science & Civic Patronage ("Modern Medici")**:
  - Add `PatronWorks []PatronageRecord` (`omitempty`) + two-phase `commission_patronage`: commission an NPC artist/composer/architect for a public work, sponsor an open-source/field-research grant, endow a neighborhood library or memorial park bench named after a late relative, or host an annual **Local Arts Prize** (pure expressive wealth sink via SFC logged to Memoir & `LifeReflection`).
- **Eccentric Moonshot Dreams (`packs/modern-2026/moonshots.yaml`)**:
  - Multi-year, high-commitment late-game or obsessive adventures reusing `ActiveExpedition`/`PassionProject` state machines and multi-tranche SFC escrow (`CapPoolID`/`HouseholdPoolID`): **Commercial Orbital/Suborbital Spaceflight Seat**, **Deep-Sea Trench Research Dive**, **Historic Lighthouse / Steam Locomotive / Ruined Manor Restoration**, and **Unsupported Polar / Seven-Summits Expedition** (physical screening, staged financing, dramatic outcome rolls, zero positive-EV farming).

---

## 3. Verification & Acceptance Gate (`v5.5.0`)
1. `make verify`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0`/`v4.8.0` golden save compat, `packcheck` EN/RU parity for `passion_ventures.yaml` & `moonshots.yaml`, uniform `>= 90.0%` Go & `>= 90%` WebUI/Electron V8 coverage, and `ADR-0010` command tier classification.
2. `tools/balance -mc -seeds 200 -strict` (`ArchOptimizerBot`) verifying zero positive-EV exploits across boutique ventures, patronage, hosting relief bounds, and moonshots (`Ledger.VerifyConservation() == 0`).
3. Playwright Chromium & Electron E2E + `axe-core` + Storybook `100.0%` coverage across `People`, `Money -> Businesses`, and `World -> Travel`.
