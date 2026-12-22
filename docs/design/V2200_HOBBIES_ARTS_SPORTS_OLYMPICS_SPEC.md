# Birthseed `v2.21.0` Specification: Soft-Capped Lifelong Hobbies (`30+` Pastimes), Performing Arts/Idol/Symphony & Global Sports/Olympics/Go/Chess

**Status:** Approved Roadmap Specification (`2026-12-21`; Wave L = `v2.21.0`, running natively on `v2.11.0` organic soft-caps)  
**Target Release:** `v2.21.0` (Wave L)  
**Predecessor:** [`V2190_POLITICAL_OVERHAUL_SPEC.md`](./V2190_POLITICAL_OVERHAUL_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation, two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, `ArchOptimizerBot` Pareto balance compliance, and full TUI + WebUI/Electron parity.

---

## 1. Lifelong Hobbies & Pastimes Expansion (`K1`)

Upgrades `internal/domain/modern/hobbies.go` (running natively atop the `v2.11.0` organic soft-cap overhaul that already lifted `MaxActiveHobbies = 2`):
- **Organic Soft-Cap Tuning (`BW` + Upkeep + Diminishing Returns)**:
  - Ensure all 11 newly added pastimes plug cleanly into `v2.11.0`'s rank-indexed bandwidth (`6 * (1 + 0.25*(k-1))` for serious pursuits, `1–2 BW` for restorative pastimes), monthly gear/club upkeep, and skill-gain diminishing returns (`1 / (1 + 0.35*(k-1))`).
- **Expand Catalog from `19 -> 30+` Pastimes**:
  - Add all 11 requested cultural & everyday pastimes with authentic skill/restoration/social hooks and bilingual EN/RU locales:
    - `calligraphy` (mindfulness/aesthetic/East Asian & Arabic arts), `diy_woodworking` (home maintenance savings & craft), `camping` (nature stress relief & family trips), `stargazing` (curiosity/STEM & quiet joy), `birdwatching` (outdoor health & longevity), `sauna` (Nordic/Russian/Korean cardiovascular/stress recovery), `bowling` (social league & neighborhood friends), `golf` (networking with executives/clients + senior activity), `tea_ceremony` (cultural refinement & calm), `manga_comics` (creative inspiration & subculture community), `walking` (zero-cost lifelong aerobic health & low-injury senior fitness).

---

## 2. Dedicated Performing & Creative Arts Careers (`K2`)

Splits the generic 4-rung `creative` ladder (`careers.yaml:1979-2029`) into distinct artistic career ladders integrated with `v2.10.0` `CompCreative` Studio:
- **6 Dedicated Creative Career Tracks**:
  1. **Musician** (Session Player -> Touring Artist -> Recording Headliner -> Hall-of-Fame Virtuoso)
  2. **Visual Artist** (Gallery Exhibitor -> Represented Fine Artist -> Museum Retrospective -> Master Sculptor/Painter)
  3. **Actor** (Stage/Extra -> Supporting Cast -> Lead Actor -> Acclaimed Screen/Stage Icon)
  4. **Dancer** (Corps de Ballet / Company -> Soloist -> Principal Dancer -> Choreographer/Artistic Director; realistic physical peak curve)
  5. **Published Writer** (Freelance Essayist -> Debut Novelist -> Bestselling Author -> Literary Laureate)
  6. **Film Director** (Indie Short Filmmaker -> Feature Director -> Festival Auteur -> Studio Visionary)
- **K-Pop / Pop Idol Lifecycle (`idol_trainee` Track)**:
  - Audition & **Trainee Contract** (ages `13–21`: intense vocal/dance BW, trainee debt/living stipend, debut evaluation checks) -> **Group Debut & Promotions** (comebacks, fanclub growth, touring revenue split, dating/public-scrutiny storylets) -> **7-Year Contract Renewal, Solo Pivot, or Group Disbandment** -> post-idol transition (acting, producing, business).
- **Symphony Orchestra Conservatory & Audition Path**:
  - Blind orchestral audition (`CmdAuditionSymphony`) -> Section Musician -> Principal Chair -> Concertmaster / Touring Soloist / Conductor, linked to `music` hobby & conservatory degrees.

---

## 3. Global Pro Sports Leagues, Martial Arts, Olympics/Paralympics, Go/Chess & Fandom (`K3`)

Extends `v2.12.0` Wave C `SportsCareerState` with full discipline authenticity:
- **Major Regional Pro Team Leagues & Drafts/Transfers**:
  - Authentic league archetypes (baseball, American football, basketball, ice hockey, global football/soccer promotion-relegation pyramids): rookie drafts, multi-year free-agency/transfer contracts, trade rumors, playoff runs, and franchise legend status.
- **New Sports & Distinct Martial Arts Disciplines**:
  - Add **Competitive Swimming** (`swimming` `DisciplineID`: freestyle/stroke/distance meets, national records, Olympic trials/medals), **Figure Skating** (early technical peak `16–24`, artistry vs jump wear), and **Track & Field** (sprints, distance, field events).
  - Split umbrella `martial_arts` into **5 distinct disciplines with authentic belt/dan grading**: **Judo**, **Karate**, **Taekwondo**, **Kendo**, and **Sambo** (each with regional prestige multipliers, national championships, and dojo coaching transition).
- **Quadrennial Olympic & Paralympic Games + Medallist Pensions**:
  - 48-month Olympic & Paralympic cycle (integrating `v2.19.0` Para-sports classifications): national trials, Games selection, Gold/Silver/Bronze medal storylets & `MemoryAnchors`, and **country-authentic national Olympic/Paralympic medallist lifetime pensions & bonuses** (e.g., `KOR` pension points, `USA` USOPC bonuses, `RUS`/`CHN`/`EU` state stipends, 100% SFC via `TreasuryID`).
- **Go (Baduk / Weiqi) & `1-Dan..9-Dan` / Elo Ranking System**:
  - Add `go_baduk` hobby + pro Go career ladder (`insei` -> `1-dan` .. `9-dan` title matches) AND upgrade `chess` with explicit Elo rating + `FM` / `IM` / `GM` / `Super-GM` title progression.
- **Local Sports Team Fandom (`FavoriteClub` on `PersonComponent`, `omitempty`)**:
  - Pick or inherit a local hometown club, buy season tickets, attend derbies/championships with friends/family, and experience shared joy/heartbreak emotional beats across decades.

---

## 4. Verification & Acceptance Gate (`v2.21.0`)
1. `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compat (`MaxActiveHobbies` increase is strictly backward-compatible), `packcheck` EN/RU parity.
2. `tools/balance -mc -seeds 200 -strict` (`ArchOptimizerBot`) verifying Pareto earnings across idols, directors, pro leagues, and Olympic medallist pensions (`Ledger.VerifyConservation() == 0`).
3. Playwright Chromium E2E + `axe-core` + visual TUI/WebUI PNG inspection.
