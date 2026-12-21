# Birthseed `v2.21.0` Specification: 4-Axis Behavioral Typology (Player & NPCs), Generative Botanical Emblem, "My Grain", Pairwise Reflection, Village Diorama & PDF Life Album

**Status:** Approved Roadmap Specification (`2026-12-21`; Wave M = `v2.22.0`, running natively atop `v2.11.0` live NPC careers & NPC-NPC graph)  
**Target Release:** `v2.22.0` (Wave M)  
**Predecessor:** [`V2200_HOBBIES_ARTS_SPORTS_OLYMPICS_SPEC.md`](./V2200_HOBBIES_ARTS_SPORTS_OLYMPICS_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 100% offline zero-telemetry computation, zero hidden RNG in typology scoring, `[4]int8` `omitzero` zero-bloat snapshot storage preserving `v1.0.0`/`v2.0.0` golden fixtures, and full TUI + WebUI/Electron parity.

---

## 1. Psychometric 4-Axis Behavioral Typology (`L1`)

Grounded in **Schwartz's Circumplex of Basic Human Values** (Schwartz 1992, 2012) and **HEXACO** (Ashton & Lee 2007), stored compactly as `Typology [4]int8` (`json:"typology,omitzero"`, `[-100, +100]`):

| Axis (`idx`) | Poles (`-100` <-> `+100`) | Deterministic Live Signals |
| :--- | :--- | :--- |
| **`0`: Horizon** | **`R` Rooted** <-> **`G` Global** | Migrations, `VisitedISO3s`, extra citizenships, B2 foreign languages, Study Abroad/WHV vs settled birth-city tenure, hometown property, heritage language & elder co-residence. |
| **`1`: Venture** | **`S` Steadfast** <-> **`B` Bold** | Founded firms, angel/LP deals, side hustles, equity/crypto share, patents/spinouts, risk traits vs bonds/CDs, retirement accounts, stable tenure, union & term life. |
| **`2`: Devotion** | **`K` Kinship** <-> **`A` Ambition** | Peak career/civic/pro-sport rung, degrees, publications/patents, sustained work bandwidth vs kin/partner strength, parenting/parental leave, elder care, remittances, child trusts. |
| **`3`: Purpose** | **`M` Material** <-> **`C` Civic-Creative** | Charity/foundation share, `CompCreative` catalog/awards, civic office, volunteering/arts hobbies vs luxury/ultra lifestyle, net worth/PPP, family office & offshore capital. |

- **Monotonic Saturation Formula**: Blend temperament prior $p_i \in [-35,+35]$ and lived telemetry $\ell_i$ via age ramp $\alpha(\text{age}) = \text{clamp}((\text{age}-12)/30, 0, 0.85)$ and $s_i = \operatorname{round}(100\cdot\tanh(z_i/\tau_i))$ so extreme late-game wealth cannot distort other axes.

---

## 2. 16 Original Cleanroom Archetypes (`L2`)

| Code | EN Name | RU Name | Core Life & NPC Behavioral Pattern |
| :--- | :--- | :--- | :--- |
| `RSKM` | **Hearthkeeper** | **Хранитель очага** | Anchors home equity, household savings, and local multi-gen family security. |
| `RSKC` | **Parish Steward** | **Хранитель общины** | Sustains kin, elder care, volunteering, and local craft/tradition without uprooting. |
| `RSAM` | **Guild Master** | **Мастер цеха** | Climbs domestic career ladders steadily via tenure, credentials, and conservative assets. |
| `RSAC` | **Civic Pillar** | **Опора города** | Rises through hometown governance, academia, or public service to shape local institutions. |
| `RBKM` | **Local Founder** | **Основатель династии** | Builds hometown businesses and property portfolios to lift extended family wealth. |
| `RBKC` | **Neighborhood Patron** | **Меценат земли** | Takes local creative/business bets to fund community arts, trusts, and kin uplift. |
| `RBAM` | **Homegrown Tycoon** | **Доморощенный магнат** | Scales domestic firms, M&A, and industrial capital within their native market. |
| `RBAC` | **Reformer** | **Преобразователь** | Runs insurgent civic campaigns, deep-tech spinouts, or landmark domestic cultural works. |
| `GSKM` | **Remittance Builder** | **Опора на чужбине** | Migrates methodically for stable wages abroad, funding remittances and family visas. |
| `GSKC` | **Bridgekeeper** | **Хранитель мостов** | Sustains heritage languages, diaspora mutual aid, and cross-border kinship across countries. |
| `GSAM` | **Global Specialist** | **Мировой эксперт** | Advances steadily across international firms, graduate degrees, and diversified portfolios. |
| `GSAC` | **Envoy** | **Посланник** | Builds cross-border scholarly, diplomatic, or cultural authority via steady institutional craft. |
| `GBKM` | **Diaspora Merchant** | **Купец диаспоры** | Launches cross-border ventures and family offices anchored by kin networks. |
| `GBKC` | **Wayfarer Storyteller** | **Странствующий летописец** | Roams widely while chronicling human ties via film, books, music, and solidarity. |
| `GBAM` | **Frontier Magnate** | **Магнат рубежей** | Chases high-beta global markets, multi-jurisdiction ventures, and executive power. |
| `GBAC` | **Horizon Architect** | **Зодчий горизонтов** | Pursues global breakthroughs—patents, foundations, international office, or acclaimed art. |

---

## 3. Deterministic Generative Botanical/Compass Emblem & Color Signature (`L3`)

Shared pure math across Go (`internal/domain/modern/typology_emblem.go`) and JS (`internal/webui/assets/js/render_viz.js`):
- **WCAG-Safe OKLCH Palette** (Ottosson Oklab -> sRGB hex): Primary hue $H = (\operatorname{atan2}(s_3, s_0)\cdot\frac{180}{\pi} + 25^\circ) \bmod 360^\circ$ mapping quadrants to Ochre/Amber (`R+M`), Sage/Forest (`R+C`), Teal/Indigo (`G+C`), Terracotta/Garnet (`G+M`), chroma scaled by $\|\vec{s}\|_2$, lightness clamped for `>= 7.5:1` dark / `>= 6.0:1` light WCAG contrast.
- **Inline SVG Flower (`viewBox="0 0 120 120"`, `< 1.4 KB` via `<use>` instancing)**: Outer petals (`4..10` from Devotion), Bézier petal curvature/sharpness (Venture: rounded botanical vs compass blades), solid vs dashed meridian orbit rings (Horizon), solid faceted diamond vs open seed-rosette core (Purpose).
- **TUI Width-1 3-Char Badge**: `[▣|◎][●|❀|◆|✿][◈|▲]` colored with `primaryHex` (zero 2-cell width drift).

---

## 4. Full NPC Behavioral Typology Integration (`L4`)

Applies to every significant NPC (parents, partners, siblings, children, mentors, friends, rivals, co-founders, political allies/opponents):
- **Inheritance & Annual Drift**: Children inherit `0.45 * parental_midpoint + 0.55 * prior(Innate, Latent, Traits, Heritage)`; spawned adults backfill lazily via `EnsurePersonTypology` (zero RNG stream drift); annual `±1..3` drift in `tickAutonomousNPCLife` (`internal/systems/social/npc_autonomy_v0212.go`).
- **Compatibility Factor 8 (`ComputeCompatibility` in `romance.go`)**: Bounded `[-12, +12]` alignment score across Horizon/Devotion/Purpose + mild Venture complementarity (`|Δs_1| ∈ [15,45] -> +4`, extremes `>75 -> -6`), influencing romance, marriage stability, co-founder ventures, and mentorship.
- **Autonomous NPC Decision Modulation (`npc_autonomy_v0212.go`)**:
  - `Horizon` modulates emigration probability & domestic-vs-abroad split (`0.35..0.92`).
  - `Venture` scales startup/venture invite rates vs bond/savings conservatism.
  - `Devotion` & `Horizon` shift adult-child elder co-residence offers vs paid-aide cost-sharing.
  - `Purpose` shapes civic/philanthropic/creative NPC chronicles.
- **"Apple & Tree" Generational Contrast Storylets**: Triggered at ages `16–28` when `|parent.Typology[i] - child.Typology[i]| >= 85`.
- **UI Surfacing**: Progressive Fog-of-Discovery (axes unlock at `Relation.Strength >= 25/50/70`) showing 28px inline SVG emblem (WebUI) or 3-char badge (TUI) in `[3] People`, `[i]` Drawer, Family Tree lineage nodes, and typology-shaped Death Farewells.

---

## 5. Cross-Life "My Grain", "The Life I Wish For" Pairwise Reflection, Village Diorama & PDF Life Album (`L5`)

- **SQLite Migration v7 (`internal/storage/migrations.go`)**: Add `axis_horizon`, `axis_venture`, `axis_devotion`, `axis_purpose`, `archetype_id` columns on `hall_of_fame` + local `player_aspiration_profile` table.
- **Cross-Life "My Grain" (`Мой почерк`)**: Age-weighted centroid archetype + emblem, consistency band (*Steadfast Grain* / *Adaptive* / *Protean Explorer*), dominant Signature Pull, and 20-life evolution sparkline across all archived local lives.
- **"The Life I Wish For" Pairwise Reflection**: Offline 10-pair D-optimal **Bradley–Terry (1952)** comparison flow (`L2` $\lambda=0.35$, 15 Newton–Raphson steps `< 0.1 ms`) computing the player's **Aspired** 4-axis vector and rendering a solid **Lived** SVG flower overlaid with a dashed **Aspired** ghost flower + localized delta narrative.
- **"Village of Past Lives" Visual Diorama (WebUI/Electron)**: 100% offline interactive SVG/Canvas diorama populated from SQLite `hall_of_fame` — every archived life renders as a procedural dwelling/monument/garden paired with its generative archetype flower styled by birth era and region, clickable to open that life's Life Card & Memoir.
- **Printable PDF Life Album**: Zero-dependency multi-page printable album (`@media print` HTML/SVG layout + Electron `webContents.printToPDF()`) assembling Cover Portrait, Typology Flower & Life Compass, Chapters, World Migration Map, Annual Income/Wealth & Survival Curves, and Family Tree. *(Excludes video film export by design.)*

---

## 6. Verification & Acceptance Gate (`v2.21.0`)
1. `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compat (`[4]int8` `omitzero` + SQLite v6->v7 migration tests), `packcheck` EN/RU parity for all 16 archetypes & 10 pairwise trade-offs.
2. Unit tests verifying Go/JS OKLCH hex parity, `< 1.4 KB` SVG size, Bradley–Terry bounded MLE convergence on unanimous/mixed picks, NPC compatibility/autonomy bounds, and 3,000-life Village Diorama virtualized render speed.
3. Playwright Chromium E2E + `axe-core` WCAG AA/AAA across all 6 themes + visual TUI/WebUI PNG inspection.
