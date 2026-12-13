> **[Archival Specification Notice — Updated `2026-12-13`]:** This specification preserves the `SimVersion = "0.6.0"` design baseline (`180` countries / `1,080` cities) that scoped `v0.18.0` (`rumorph`) and `v0.18.1` (Life Book). Both milestones shipped alongside subsequent `v0.19.0`–`v0.19.5` expansions (`186` countries / `1,116` cities, `SnapshotFormatVersion = 3`, `PronounPolicy`, and Book Chronicle parity across `+66` live templates).

# Worldline Design Specification: Russian 6-Case Morphology, Gender Agreement & Book-Style Life Chronicle

- **Target Document Path:** `docs/design/RU_GRAMMAR_AND_CHRONICLE_SPEC.md`
- **Target Milestones:** `v0.18.0` (Russian 6-Case Morphology `rumorph`, Gender Agreement & Feminine Slavic Surnames) · `v0.18.1` (Book-Style Chaptered Literary Life Chronicle & Memoir Export) *(builds on `v0.13.1` Sex/Gender & Transition schema)*
- **Status:** Specification & Codebase Audit (Read-Only Research Deliverable)
- **Baseline Audited:** `SimVersion = "0.6.0"` (`internal/sim/engine.go:17`)

> **Repository Path Verification Note:** Two paths referenced in the audit request do not exist at those exact filenames in the current tree; their actual locations were audited in full:
> - `internal/kernel/textref.go` does not exist; `TextRef`, `ParamValue`, and `ParamKind` reside in `internal/kernel/types.go:175-239`.
> - `internal/tui/journal.go` does not exist; Chronicle and Journal views reside in `internal/tui/desk.go:200-336` (Life Story feed), `internal/tui/journal_graph.go:59-261` (Progress Graph & Period Events modal), `internal/tui/diff.go:297-354` (`RenderLifeReviewModal`), and `internal/tui/endscreen.go:113-336` (End-of-Life Biography).

---

## 1. Comprehensive Audit of Current Localization & i18n Defects

### 1.1 Architectural Limitations in `internal/i18n/i18n.go` & `internal/sim/render.go`

1. **Flat string substitution drops all grammatical metadata (`internal/i18n/i18n.go:66, 125-157`)**:
   - `placeholderRe = regexp.MustCompile(\`\{\{\.([A-Za-z0-9_]+)\}\}\`)` only parses flat nominative `{{.Name}}` tokens.
   - `Catalog.Render(lang, key string, params map[string]string, pluralN *int64)` accepts raw `map[string]string` and at most one `*int64` plural selector. Multi-plural sentences (e.g., age + peer count, or years + months) cannot be expressed.
2. **`RenderTextRef` strips entity kind, identity, and integer semantics (`internal/sim/render.go:33-68`)**:
   - At lines `39-44`, `pluralN` is bound only when the parameter key is literally `"Count"` or `"count"`. Integer parameters named `Age`, `Months`, `Years`, `Streak`, or `Peers` never trigger CLDR pluralization.
   - At lines `59-64`, `kernel.ParamEntityRef` recursively renders `ent.NameRef` to a plain string, discarding `ent.Kind` (`KindCity`, `KindCountry`, `KindPerson`, `KindBusiness`), `ent.DefID`, and component attributes (person gender/culture, country ISO3).
   - At lines `20-29`, `core.bilingual` is handled by a hardcoded early-return bypass because `packs/core/locale/ru.yaml:184-185` defines `core.bilingual: { text: "{{.en}}" }`. Direct calls to `Catalog.Render("ru", "core.bilingual", ...)` emit English.
3. **`PersonComponent` has no sex/gender/pronoun schema (`internal/domain/modern/components.go:143-195`)**:
   - No fields exist for assigned sex, gender identity, grammatical gender, pronoun policy, or identity transition history (`v0.13.1` / `v0.18.0` blocker).
4. **Bounded Chronicle ring buffer loses early-life history (`internal/kernel/state.go:118-119, 139, 161-170`)**:
   - `WorldState.Chronicle` is hard-capped at `MaxChronicle = 500`, mixing high-volume global World News with personal milestones. In an 80-year simulation, childhood events are evicted from in-memory state.
   - `internal/sim/bootstrap.go:551-559` appends `modern.chron.born` directly to `ws.Chronicle` using `ws.NextEventSeq()` instead of `ws.NextChronicleSeq()`, bypassing `TickContext.NewChronicle` persistence to SQLite `chronicle_archive`.
   - `internal/tui/journal_graph.go:151` filters only `macro`/`market`/`politics`, diverging from `sim.isWorldNewsEntry` (`internal/sim/queries.go:1324-1339`), which also filters `fx` and specific keys (`modern.chron.tech_wave_phase`, `modern.chron.country_promoted`).

---

### 1.2 Category A: Uninflected Entity Placeholders (Nominative Collisions)

#### Direct Grammatical Violations (Preposition + Nominative)

| File:Line | Key / Context | Current Russian Template / Code | Required Case / Prep | Broken Output Example |
| :--- | :--- | :--- | :--- | :--- |
| `packs/modern-2026/locale/ru.yaml:189` | `modern.chron.relocated` | `Переезд в {{.City}} ({{.Country}}) — началась новая глава жизни.` | `City`: Acc (+ `в/во/на`) | `Переезд в Москва (Россия)` -> `в Москву` |
| `packs/modern-2026/locale/ru.yaml:287` | `modern.chron.rival_reaction` | `Ответ конкурентов для {{.Business}}: {{.Reaction}}` | `Business`: Gen (or `против`) | `для Предприятие: Технологии` |
| `packs/modern-2026/locale/ru.yaml:315` | `modern.chron.social_action` | `Вы укрепили отношения с {{.Target}} ({{.Kind}}).` | `Target`: Ins (+ `с/со`) | `с Анна Смирнов` -> `с Анной Смирновой` |
| `packs/modern-2026/locale/ru.yaml:317` | `modern.chron.married` | `Вы вступили в брак с {{.Target}} и создали семью.` | `Target`: Ins (+ `с/со`) | `с Иван Петров` -> `с Иваном Петровым` |
| `packs/modern-2026/locale/ru.yaml:319` | `modern.chron.divorced` | `Вы разошлись с {{.Target}} и разделили общее имущество.` | `Target`: Ins (+ `с/со`) | `с Лукас Вебер` -> `с Лукасом Вебером` |
| `packs/modern-2026/locale/ru.yaml:353` | `modern.chron.election` | `Выборы в {{.Country}}: к власти пришла коалиция «{{.Coalition}}»` | `Country`: Pre (+ `в/во/на`) | `Выборы в Германия` -> `в Германии` |
| `packs/modern-2026/locale/ru.yaml:361` | `modern.chron.lobby_success` | `Лоббистская кампания в {{.Country}} увенчалась успехом ({{.Target}})` | `Country`: Pre (+ `в/во/на`) | `в Турция` -> `в Турции` |
| `packs/modern-2026/locale/ru.yaml:363` | `modern.chron.lobby_failed` | `Лоббистская кампания в {{.Country}} не прошла` | `Country`: Pre (+ `в/во/на`) | `в Япония` -> `в Японии` |
| `packs/modern-2026/locale/ru.yaml:443` | `modern.chron.world_inflation_hit` | `Инфляция в {{.Country}} ({{.Pct}}%) повысила стоимость жизни в городе {{.City}}` | `Country`: Pre; `City`: Pre | `Инфляция в Германия ... в городе Берлин` |
| `packs/modern-2026/locale/ru.yaml:445` | `modern.chron.world_boom_hit` | `Экономический подъём в {{.Country}} открыл новые возможности в {{.City}}` | `Country`: Pre; `City`: Pre | `в Германия ... в Берлин` -> `в Германии ... в Берлине` |
| `packs/modern-2026/locale/ru.yaml:447` | `modern.chron.world_recession_hit` | `Спад экономики в {{.Country}} усложнил ситуацию в {{.City}}` | `Country`: Pre; `City`: Pre | `в Нигерия ... в Лагос` -> `в Нигерии ... в Лагосе` |
| `packs/modern-2026/locale/ru.yaml:449` | `modern.chron.world_tech_tailwind` | `Бум «{{.Wave}}» усилил спрос в вашей сфере ({{.Sector}}) в {{.City}}` | `City`: Pre (+ `в/во`) | `в Франкфурт` -> `во Франкфурте` |
| `packs/modern-2026/locale/ru.yaml:451` | `modern.chron.world_tech_disrupt` | `Волна «{{.Wave}}» меняет вашу сферу ({{.Sector}}) в {{.City}} (освоены новые навыки)` | `City`: Pre (+ `в/во`) | `в Остин` -> `в Остине` |
| `packs/modern-2026/locale/ru.yaml:843` | `modern.chron.child_school_plan` | `План обучения для {{.Child}} изменён: {{.Plan}}.` | `Child`: Gen | `для Алина Волков` -> `для Алины Волковой` |
| `internal/tui/desk.go:93` | Profile panel | `fmt.Sprintf("%s · %s %s", ..., "Родом из", ch.BirthCityName)` | `BirthCity`: Gen (+ `из/с`) | `Родом из Берлин` -> `Родом из Берлина` |
| `internal/tui/endscreen.go:128` | Memorial header | `fmt.Sprintf("Памяти %s — прожито лет: %d", sum.FullName, ...)` | `FullName`: Gen | `Памяти Анна Соколов` -> `Памяти Анны Соколовой` |

#### Inflection-Dodging Parentheses / Colons / Apposition Workarounds

Templates that avoid declension via bureaucratic brackets/colons instead of natural Russian syntax:
- **Cities (`в городе {{.City}}` / `({{.City}})`):** `ru.yaml:155, 157, 159, 161, 163, 165, 167, 169, 201, 275, 437, 439, 441, 595, 597, 599, 601, 639, 791-815, 819, 821, 823, 825, 837, 839` (e.g., `Начало учёбы в школе (Берлин)` -> `Поступление в школу в Берлине`; `Куплено жильё в ипотеку в городе Нью-Йорк` -> `Куплено жильё в ипотеку в Нью-Йорке`).
- **Countries & Offshore Jurisdictions (`({{.Country}})` / `({{.Jur}})`):** `ru.yaml:45, 47, 49, 191, 193, 195, 273, 417, 419` (e.g., `государственные облигации (Германия)` -> `гособлигации Германии`; `Репатриация капитала из офшора (Каймановы острова)` -> `Репатриация капитала с Каймановых островов`).
- **Career Roles (`на должность «{{.Role}}»` / `: {{.Role}}`):** `ru.yaml:159, 161, 209, 641, 791, 793, 845, 847` (e.g., `на должность ведущего системного архитектора` [Gen]; `повышение до финансового директора` [Gen]; `работа инженером-программистом` [Ins]).
- **Persons (`наследнику: {{.Heir}}` / `: {{.Target}}`):** `ru.yaml:323, 325`.

---

### 1.3 Category B: Hardcoded Grammatical Gender Defects (`v0.18.0` Agreement & `v0.13.1` Sex/Gender Blockers)

#### B1. Identity & Name Generator (`internal/statsdb/names.go`)

| File:Line | Defect | Concrete Broken Output |
| :--- | :--- | :--- |
| `internal/statsdb/names.go:27-30, 32-471` | `culturePool.first` stores male and female given names in a single flat untagged slice; `GenerateIdentity` (`527-556`) does not accept or emit sex/gender. | Cannot determine grammatical gender of generated protagonist, spouse, children, or peers. |
| `internal/statsdb/names.go:213-242` | `east_slavic.first` mixes male (`Алексей`, `Дмитрий`, `Иван`) and female (`Алина`, `Елена`, `Мария`, `Дарья`, `Полина`, `Анна`) names, while `east_slavic.last` (`228-241`) contains exclusively masculine forms (`Соколов`, `Морозов`, `Волков`, `Орлов`, `Кузнецов`, `Лебедев`, `Смирнов`, `Новиков`, `Фёдоров`, `Петров`, `Васильев`, `Павлов`). | `"Анна Соколов"`, `"Мария Кузнецов"`, `"Елена Фёдоров"`. |
| `internal/statsdb/names.go:243-272` | `balkan_slavic.last:266` contains masculine adjectival surname `"Ковальский"` paired with female names (`"Клара"`, `"Милица"`, `"Йована"`, `"Ана"`, `"Ивана"`, `"Майя"`). | `"Клара Ковальский"`, `"Ивана Ковальский"`. |
| `internal/statsdb/names.go:493-524, 540-542` | `nationalityByISO` and fallback strings are 100% masculine demonyms (`Немец`, `Американец`, `Японец`, `Россиянин`, `Француз`, `Гражданин`). | Female character `"Ханна Вебер"` displays `"Немец"`; `"Анна Соколова"` displays `"Россиянин"`. |

#### B2. Hardcoded Masculine / Feminine Verbs, Adjectives & Nouns in Locales & Go Code

| File:Line | Key / Function | Current String | Defect |
| :--- | :--- | :--- | :--- |
| `packs/modern-2026/locale/ru.yaml:837` | `modern.chron.child_school_enrolled` | `Ваш ребёнок {{.Child}} поступил в школу ({{.City}}).` | Hardcoded masculine `поступил` breaks for daughters (`поступила`) & non-binary (`поступили`). |
| `packs/modern-2026/locale/ru.yaml:839` | `modern.chron.child_school_missed` | `Ваш ребёнок {{.Child}} не получил место в школе...` | Hardcoded masculine `получил` (`получила`/`получили`). |
| `packs/modern-2026/locale/ru.yaml:841` | `modern.chron.child_uni_admitted` | `Ваш ребёнок {{.Child}} поступил в университет.` | Hardcoded masculine `поступил` (`поступила`/`поступили`). |
| `packs/modern-2026/locale/ru.yaml:357` | `modern.chron.capital_controls` | `{{.Country}} усилила валютный контроль до {{.Rate}}%` | **Hardcoded feminine `усилила`** breaks for masculine (`Сингапур`, `Китай`, `Казахстан`, `Египет`, `Израиль`, `Иран`), neuter (`Марокко`, `Чили`, `Перу`, `Монако`), and plural (`США`, `Нидерланды`, `Филиппины`, `ОАЭ`) countries. |
| `packs/modern-2026/locale/ru.yaml:401` | `modern.legal.clean` | `Чист` | Short masculine adjective (`Чиста` / neutral `Без нарушений`). |
| `packs/modern-2026/locale/ru.yaml:538-549, 652-666` | `modern.trait.*` (14 keys) | `Любознательный`, `Амбициозный`, `Смелый`, `Бережливый`, `Надёжный`, `Общительный`, `Уравновешенный`, `Осторожный`, `Усердный`, `Спокойный`, `Практичный`, `Чуткий`, `Расчётливый` | Masculine-only adjectives; break for female (`-ая`) and non-binary (`-ые` or neutral nouns). |
| `packs/modern-2026/locale/ru.yaml:683, 695` | `modern.congenital.lucky` / `unlucky` | `Везунчик` / `Невезучий` | Masculine noun/adjective (`Везучая` / `Невезучая` or neutral `Счастливая судьба` / `Полоса неудач`). |
| `packs/modern-2026/locale/ru.yaml:729` | `modern.school.not_yet` | `Дошкольник` | Masculine noun (`Дошкольница` or neutral `Дошкольный возраст`). |
| `packs/modern-2026/locale/ru.yaml:305-311, 551-563` | `modern.rel.*`, `modern.person.*` | `Друг`, `Наставник`, `Соперник`, `Сверстник`, `Наследник`, `Супруг(а)` | Masculine defaults + bureaucratic `Супруг(а)` instead of gender-agreed forms (`Супруг`/`Супруга`/`Партнёр`, `Подруга`, `Наставница`, `Соперница`, `Сверстница`, `Наследница`). |
| `packs/core/locale/ru.yaml:191` | `ui.status.deceased` | `УМЕР` | Masculine past verb (`УМЕРЛА` / neutral `СКОНЧАЛСЯ|СКОНЧАЛАСЬ|УШЛИ` or `ПОКОЙН.`). |
| `internal/sim/lifereview.go:164, 168` | `ExportDossierMarkdown` | `"Умер"`, `"Активен"` | Hardcoded masculine status strings in Go. |
| `internal/tui/views_v01b.go:123, 341` | `RenderBusinessTab`, `RenderSocialTab` | `"Сам"`, `" (Умер)"` | Hardcoded masculine (`Сама`/`Лично`, `Умерла`). |
| `internal/tui/drawer.go:194, 229, 231` | `buildInspectDrawerLines` | `"Нет (сам)"`, `"Жив"`, `"Умер"` | Hardcoded masculine (`Жива`/`Живы`, `Умерла`). |
| `internal/tui/endscreen.go:57` | `continueWithSelectedHeir` | `"Этот наследник несовершеннолетний или недоступен..."` | Hardcoded masculine demonstrative + noun + adjectives. |

*(Note: Most protagonist chronicle templates currently sidestep gender via formal plural `"Вы"` [`Вы вышли`, `Вы сдали`, `Вы вступили в брак`] or nominalizations [`Переезд`, `Выход на пенсию`, `Рождение`]. While grammatically gender-neutral in compact logs, 3rd-person literary prose for `v0.18.1` requires full protagonist verb/adjective gender agreement (`v0.18.0`) across `masc`, `fem`, and `nb`.)*

---

### 1.4 Category C: Missing Slavic Pluralization (`1 / 2–4 / 5+`)

Although `internal/i18n/i18n.go:31-53` implements CLDR Russian plural categories (`one`/`few`/`many`/`other`) and `packs/core/locale/ru.yaml:42-47` defines `core.time.months`, **`core.time.months` is unused in production code** (only referenced in `internal/sim/engine_test.go:24`).

| File:Line | Key / Function | Current Output | Defect & Grammatical Failure |
| :--- | :--- | :--- | :--- |
| `packs/modern-2026/locale/ru.yaml:211` | `modern.chron.death` | `в возрасте {{.Age}} лет.` | Renders `в возрасте 21 лет`, `в возрасте 61 лет`, `в возрасте 81 лет` (Genitive requires `21 года`, `22–24 лет`, `25 лет`). |
| `packs/modern-2026/locale/ru.yaml:337` | `modern.chron.retired` | `Выход на пенсию в {{.Age}} лет` | Renders `в 61 лет`, `в 62 лет`, `в 64 лет`, `в 71 лет` (Accusative requires `61 год`, `62 года`, `65 лет`). |
| `packs/modern-2026/locale/ru.yaml:313` | `modern.chron.milestone_peers` | `Исполнилось {{.Age}} лет — ... с {{.Peers}} сверстниками` | Fails on `Age % 10 == 1..4` (`21 лет`) and `Peers == 1` (`с 1 сверстниками` -> `с 1 сверстником`). |
| `packs/modern-2026/locale/ru.yaml:69` | `modern.chron.contract_default` | `{{.Streak}} мес.` | Abbreviation dodge instead of `1 месяц / 2 месяца / 5 месяцев`. |
| `packs/modern-2026/locale/ru.yaml:393` | `modern.chron.biotech_therapy` | `снижен на {{.Years}} л.` | Ambiguous/ungrammatical `"4 л."` (reads like liters; requires `на 4 года`). |
| `packs/modern-2026/locale/ru.yaml:427` | `modern.chron.incarcerated` | `заключение на {{.Months}} мес.` | Abbreviation dodge (`на 12 месяцев`). |
| `internal/sim/queries.go:1932-1941` | `FormatHumanDuration` | `"%d г. %d мес."`, `"%d г."`, `"%d мес."` | Hardcoded abbreviations in RU vs full words (`1 year`, `2 months`) in EN. |
| `internal/tui/hud.go:25` | `RenderHUD` | `fmt.Sprintf("%d л.", hud.AgeYears)` | Renders `"0 л."`, `"1 л."`, `"2 л."`, `"21 л."`. Also `endscreen.go:223` (`%dл`), `drawer.go:186` (`+%.0f л.`), `sim/diff.go:356-357` (`%d л.`). |
| `internal/tui/global_search.go:106` & `views.go:580` | City/country counters | `"%d стран · %d гор."` | Unpluralized `"стран"` (breaks for `181`, `182–184`) and truncated `"гор."`. |
| `internal/sim/lifereview.go:192, 221` | `ExportDossierMarkdown` | `(%d мес.)`, `стаж %d мес.` | Abbreviation dodge instead of pluralized `месяц/месяца/месяцев`. |

---

### 1.5 Category D: English Leakage, Missing Locale Keys & Awkward Phrasing

#### D1. Runtime English Leakage into Russian Output

| File:Line | Defect |
| :--- | :--- |
| `internal/sim/commands_education.go:304` | Persists `FormatHumanDuration(p.DurationMo, "en")` into `modern.chron.degree_enrolled` -> RU renders `Зачисление на программу «Бакалавриат» (3 years).` |
| `internal/sim/commands_education.go:683-689` | Persists literal English `"Job Hunt"` / `"Venture Pitch"` into `modern.chron.campaign_launched` -> RU renders `Запущена кампания «Job Hunt»`. |
| `internal/systems/accounting/system.go:205-207` | Persists raw English `c.Kind` (`"mortgage"`, `"childcare"`) into `modern.chron.contract_default`. Raw `d.Kind` also renders in `internal/tui/views.go:203` and `internal/tui/items_view.go:355` (which additionally hardcodes `"/mo"` in RU!). |
| `internal/sim/lifereview.go:193, 315-320, 344` | RU Markdown export leaks `pc.Mode` (`random_birth`), `[spouse]`/`[peer]`, `trust`, `NetW`, and raw `entry.Category` (`[career]`, `[life]`). |
| `internal/sim/diff.go:398, 595` & `internal/tui/diff.go:152-154` | RU Timeline Diff leaks `"%s FX/USD"`, raw `"[%s] %s"` (`c.Relation`), and `"LCA: ... @ t=..."`. |
| `internal/sim/commands_modern.go:1059, 1066-1067, 1224-1226, 1974` | Action Preview `PlanDelta` leaks `"/month"`, `"No offer"`, `"Rejected (keep building skills)"`, and `"en"`-rendered city names into RU. |
| `internal/sim/commands_social.go:100, 203-205, 401, 540-548, 627-629` | Action Preview `PlanDelta` leaks `"Single"`, `"Married"`, `"+Spouse"`, `"+1 child"`, `"Switch perspective"`, `"-X% estate tax, -5% probate"`, and `"en"`-rendered names. |
| `internal/sim/commands_education.go:83, 108, 190-197, 216-224` | Action Preview `PlanDelta` leaks `"+0.16-0.24 Edu/mo"`, `"none"`, `"Full Scholarship ($0)"`, `"(50% scholarship)"`, `"Not admitted"`, `"Tuition refunded..."`, and `"en"` degree/duration. |
| `internal/sim/commands_business.go:151, 170, 177`, `commands_politics.go:121-123`, `commands_legal.go:128, 269-270`, `commands_techwaves.go:117-119`, `simlod.go:559-569`, `lifereview.go:50-52` | Action Preview `PlanDelta` leaks `"%s left"`, `"(+4 Education)"`, `"Policy Shift"`, `"deposit (CHE, fee ...)"`, `"Tier %d"`, `"+%.0fy"`, `"Active SFC"`, `"Already Active"`, `targetCity.NameEN`, `"Active"`, `"Retired"`, `"Life Review Unlocked"`. |
| `internal/kernel/clock.go:108` | `Clock.Format` hardcodes English `"Q%d"` (`"2026-04 (Q2)"`) across RU HUD, feeds, and exports. |
| `internal/tui/drawer.go:258, 301-305`, `internal/tui/modals.go:52` | RU Inspector/Launch leaks `"%.1fM"`, `"INT/PHY/CHA/WIL/LCK"`, `"Edu/Soc"`, and `"Seed #%d"`. |
| `packs/modern-2026/locale/ru.yaml:85, 701` | `"Сертификат Cloud/Sec"`, `"Старший инженер (Staff)"` contain untranslated English parentheticals. |

#### D2. Broken / Missing Locale Keys in Go Source

- `internal/sim/commands_politics.go:128` references `modern.delta.reputation` — **undefined** in both `en.yaml` and `ru.yaml`; renders `[missing:modern.delta.reputation]`.
- `internal/sim/lifereview.go:57` references `modern.delta.bandwidth` — **undefined** in both `en.yaml` and `ru.yaml`; renders `[missing:modern.delta.bandwidth]`.

#### D3. Calques, Register Mismatches & Inconsistent Copy

- `packs/core/locale/ru.yaml:97`: Tells player to select focus `"Поиск сделок"`, but `core.focus.scout_deals` (`ru.yaml:31`) is `"Поиск возможностей"`.
- `packs/core/locale/ru.yaml:19` vs `packs/modern-2026/locale/ru.yaml:151, 221`: Alternates between `"Деньги"` and Anglicism `"Кэш"`.
- `packs/modern-2026/locale/ru.yaml:51`: `"{{.Sector}} Корп #{{.Num}} ({{.City}})"` produces `"Технологии Корп #1 (Берлин)"` (English word order calque).
- `packs/modern-2026/locale/ru.yaml:53`: `"Индекс {{.Sector}} ({{.Country}})"` produces `"Индекс Технологии (Германия)"`.
- `packs/modern-2026/locale/ru.yaml:171`: `"снизило продуктивность до отдыха"` calques `"until you recover"` -> should be `"пока вы не восстановите силы"`.
- `packs/modern-2026/locale/ru.yaml:205`: `"Вы пропустили возможность"` calques `"Passed on"` -> should be `"Вы отказались от возможности"`.
- `packs/modern-2026/locale/ru.yaml:641`: `"прошло без оффера"` uses slang Anglicism -> `"без предложения о работе"`.
- `packs/modern-2026/locale/ru.yaml:793`: `"Сильная роль"` calques `"stretch role"` -> `"Амбициозная должность"`.
- `packs/modern-2026/locale/ru.yaml:803`: `"Международный обмен лабораторий"` calques `"International Lab Exchange"` -> `"Международная научная стажировка"`.
- `internal/tui/items_view.go:80, 163`: `"Уход "` for monthly item upkeep (`commuter_car`, `health_plan_plus`) -> should be `"Содержание "` or `"Обслуживание "`.
- `internal/storage/fullearth.go:180, 271-275`: Synthetic cohort city names (`"Албания Порт"`, `"Болгария Север"`, `"Германия Центр 3"`) form ungrammatical nominative noun stacks.

---

## 2. Deterministic Zero-Dependency Go Russian Morphology Engine (`internal/i18n/rumorph`)

### 2.1 Design Principles & Architectural Boundaries

1. **Zero external dependencies, zero CGO, 100% deterministic**: Pure Go standard library (`unicode`, `unicode/utf8`, `strings`, `slices`). All string slicing operates strictly on `[]rune`.
2. **Strict package isolation (Interface-Per-Boundary)**:
   - `internal/i18n/rumorph`: Stateless Russian morphological inflector + curated dictionary + preposition euphony resolver. Imports only stdlib.
   - `internal/i18n`: Template parser/AST, `Catalog.RenderCtx`, `RenderContext`, `Param`, `Gender`, `EntityClass`. Imports `internal/i18n/rumorph` via a `MorphEngine` interface (`Inflect`, `AgreePreposition`). Zero imports of `internal/kernel` or `internal/domain/modern`.
   - `internal/sim/render.go`: Bridges `kernel.TextRef` + `kernel.WorldState` -> `i18n.RenderContext`.
3. **100% Backward Compatibility & Save Replay Invariance**:
   - Existing `kernel.TextRef` JSON wire format (`{key, params}`) is unchanged; old saves retroactively render with full Russian grammar when loaded under `v0.18.0`.
   - `packs/loader.go:496-548` (`SimPackHash`) excludes all locale & declension YAML files (`ADR-0002`), so morphological corrections never invalidate saved timelines.
   - Legacy `Catalog.Render(lang, key, map[string]string, *int64)` remains intact as a thin adapter over `Catalog.RenderCtx`.

---

### 2.2 Template DSL Specification

#### Canonical Syntax (Backward-Compatible with Existing `{{.Name}}`)

To preserve 100% compatibility with existing `{{.Param}}` placeholders across `packs/core` and `packs/modern-2026` while supporting every required grammatical transform, the parser (`internal/i18n/template.go`) accepts a strict, non-recursive token grammar inside `{{ ... }}`:

```ebnf
token       := "{{" expr "}}" ;
expr        := param_expr | prep_expr | gender_expr | plural_expr ;

param_expr  := "."? ident ( ":" case_tag )? ;
case_tag    := "nom" | "gen" | "dat" | "acc" | "ins" | "pre" | "loc" ;

prep_expr   := "prep:" prep_kind ":" "."? ident ":" case_tag ;
prep_kind   := "в" | "из" | "с" | "о" ;

gender_expr := "g:" ( ident ":" )? form "|" form "|" form ( "|" form )? ;
               (* 3 forms: masc|fem|nb  ;  4 forms: masc|fem|neut|pl *)

plural_expr := "pl:" ident ":" form "|" form ( "|" form ( "|" form )? )? ;
               (* EN: one|other ; RU: one|few|many [|other] *)

ident       := [A-Za-z][A-Za-z0-9_]* ;
```

*(Leading `.` on parameter identifiers is canonical to match existing `{{.City}}`, while bare `{{City:pre}}` is accepted by the parser and normalized to `City` so both forms work seamlessly.)*

#### Directive Semantics & Concrete Examples

| Directive | Resolution Behavior | Example Template -> Rendered RU Output |
| :--- | :--- | :--- |
| `{{.City:pre}}` | Inflects `City` into Prepositional case using `Param.LexemeKey` (Tier 1) -> `rumorph.Inflect` (Tier 2). | `в {{.City:pre}}` -> `в Берлине`, `в Токио`, `в Москве` |
| `{{prep:в:.City:pre}}` | Selects locative preposition (`в` / `во` / `на`) + Prepositional case of `City`. | `{{prep:в:.City:pre}}` -> `в Берлине`, `во Франкфурте`, `во Львове`, `в Токио`, `на Кипре` |
| `{{prep:в:.Country:acc}}` | Selects directional preposition (`в` / `во` / `на`) + Accusative case. | `Переезд {{prep:в:.City:acc}}` -> `Переезд в Москву`, `Переезд во Франкфурт`, `Переезд в Токио` |
| `{{prep:из:.City:gen}}` | Selects ablative preposition (`из` / `изо` / `с` / `со`) + Genitive case. | `Родом {{prep:из:.City:gen}}` -> `Родом из Берлина`, `Родом из Москвы`, `Родом с Кипра` |
| `{{prep:с:.Target:ins}}` | Selects comitative preposition (`с` / `со`) + Instrumental case. | `в брак {{prep:с:.Target:ins}}` -> `в брак с Анной Соколовой`, `в брак со Светланой Вебер` |
| `{{.Role:gen}}` / `{{.Role:ins}}` | Inflects multi-word career title phrase across all 6 cases. | `на должность {{.Role:gen}}` -> `на должность ведущего системного архитектора`; `стал {{.Role:ins}}` -> `стал ведущим системным архитектором` |
| `{{g:окончил\|окончила\|окончили}}` | Resolves against `RenderContext.ActorGender` (`Masc` -> slot 0, `Fem` -> slot 1, `Plural`/`NB` -> slot 2). | Masc: `окончил`, Fem: `окончила`, NB: `окончили` |
| `{{g:Child:поступил\|поступила\|поступили}}` | Resolves against `Params["Child"].Gender`. | Daughter: `Алина поступила в школу`; Son: `Иван поступил в школу` |
| `{{g:Country:усилил\|усилила\|усилило\|усилили}}` | 4-slot entity gender (`Masc\|Fem\|Neut\|Pl`) resolved from `Params["Country"].Gender`. | `Сингапур усилил`, `Германия усилила`, `Марокко усилило`, `США усилили` |
| `{{pl:Months:месяц\|месяца\|месяцев}}` | Uses `PluralCategoryFor(lang, Params["Months"].IntVal)` (`one`->0, `few`->1, `many`->2, `other`->3 or 1). | `1 месяц`, `3 месяца`, `12 месяцев`, `21 месяц` |
| `{{.Age}} {{pl:Age:год\|года\|лет}}` | Nominative/Accusative age pluralization. | `в 61 год`, `в 62 года`, `в 65 лет` |
| `в возрасте {{.Age}} {{pl:Age:года\|лет\|лет}}` | Genitive age pluralization (exact Russian grammar: `one` -> `года`, `few`/`many` -> `лет`). | `в возрасте 21 года`, `в возрасте 22 лет`, `в возрасте 85 лет` |
| `с {{.Peers}} {{pl:Peers:сверстником\|сверстниками\|сверстниками}}` | Instrumental pluralization. | `с 1 сверстником`, `с 3 сверстниками` |

*(Non-Russian locales: When `lang == "en"`, `:case` tags are transparent pass-throughs returning `Param.Text`, `{{prep:...}}` is never required in `en.yaml`, `{{g:he|she|they}}` works identically for English pronouns, and `{{pl:Months:month|months}}` uses English `one|other` rules.)*

---

### 2.3 Core Go Types & `RenderTextRef` Bridge

#### `internal/i18n/context.go`

```go
package i18n

type Case uint8

const (
	CaseNom Case = iota // Именительный (кто? что?)
	CaseGen             // Родительный (кого? чего?)
	CaseDat             // Дательный (кому? чему?)
	CaseAcc             // Винительный (кого? что?)
	CaseIns             // Творительный (кем? чем?)
	CasePre             // Предложный (о ком? о чём?)
)

type Gender uint8

const (
	GenderUnknown Gender = iota
	GenderMasc           // Мужской (also default fallback)
	GenderFem            // Женский
	GenderNeut           // Средний (Марокко, Перу, Чили)
	GenderPlural         // Множественный (США, Нидерланды, non-binary plural)
)

type EntityClass uint8

const (
	ClassGeneric EntityClass = iota
	ClassPersonFirst
	ClassPersonPatronymic
	ClassPersonLast
	ClassPersonFull
	ClassCity
	ClassCountry
	ClassRole
	ClassOrg
	ClassItem
)

type Param struct {
	Text      string
	IntVal    int64
	HasInt    bool
	Gender    Gender
	Class     EntityClass
	LexemeKey string // Canonical key: e.g. "modern.city.berlin", "iso3:DEU", "modern.career.vp_finance"
	Culture   string // e.g. "east_slavic", "germanic", "japanese"
	Animate   bool
}

type RenderContext struct {
	ActorGender Gender
	Params      map[string]Param
	PluralN     *int64 // Legacy fallback for Entry.Forms
}
```

#### `internal/domain/modern/components.go` (`v0.13.1` / `v0.18.0` Additions)

Add backward-compatible `omitempty` fields to `PersonComponent` (`components.go:143-195`):

```go
type IdentityChangeRecord struct {
	Tick              kernel.Tick `json:"tick"`
	FirstNameEN       string      `json:"first_name_en"`
	LastNameEN        string      `json:"last_name_en"`
	FirstNameRU       string      `json:"first_name_ru"`
	LastNameRU        string      `json:"last_name_ru"`
	PatronymicRU      string      `json:"patronymic_ru,omitempty"`
	GrammaticalGender string      `json:"grammatical_gender"` // "masc", "fem", "nb_plural"
}

// Added to PersonComponent:
AssignedSex       string                 `json:"assigned_sex,omitempty"`       // "male", "female"
GenderIdentity    string                 `json:"gender_identity,omitempty"`    // "male", "female", "non_binary"
GrammaticalGender string                 `json:"grammatical_gender,omitempty"` // "masc", "fem", "nb_plural"
PronounPolicy     string                 `json:"pronoun_policy,omitempty"`     // "current" (default), "historical"
Culture           string                 `json:"culture,omitempty"`            // from statsdb.GeneratedIdentity
PatronymicRU      string                 `json:"patronymic_ru,omitempty"`      // east_slavic optional patronymic
IdentityHistory   []IdentityChangeRecord `json:"identity_history,omitempty"`   // chronological transitions
```

- **Legacy save compatibility:** If `GrammaticalGender == ""` on pre-`v0.18.0` snapshots, `sim.resolvePersonGender(pc)` infers it deterministically from `FirstNameRU` via `rumorph.GuessFirstNameGender(firstNameRU)` (falling back to `GenderMasc`), eliminating breakage on old saves.
- **Gender transition support (`v0.13.1` / `v0.18.0`):** When a character transitions at tick `T_tr`, `IdentityHistory` appends the new name/gender record. During Chronicle/Memoir rendering of an entry at tick `T_ev`:
  - If `pc.PronounPolicy == "current"` (default): renders using the character's current affirmed name & `GrammaticalGender`.
  - If `pc.PronounPolicy == "historical"`: resolves the `IdentityHistory` record active at `T_ev`.
  - Both modes are pure read-time projections — toggling `PronounPolicy` immediately re-renders the entire memoir with zero state mutation.

#### `internal/statsdb/names.go` Gender-Aware Identity Refactor

1. Split `culturePool` into `maleFirst []biName`, `femaleFirst []biName`, `unisexFirst []biName`, and `last []surnameEntry` (carrying `mascEN, mascRU, femRU` or inflection flag).
2. Add `GenerateIdentityWithSex(rng *kernel.RNG, iso3, sex string) GeneratedIdentity` (keeping `GenerateIdentity(rng, iso3)` as a deterministic 50/50 sex-sampling wrapper).
3. Automatic Slavic feminine surname derivation:
   - `-ов` -> `-ова` (`Соколов` -> `Соколова`), `-ев` -> `-ева` (`Лебедев` -> `Лебедева`, `Васильев` -> `Васильева`), `-ёв` -> `-ёва` (`Фёдоров` -> `Фёдорова`), `-ин` -> `-ина`, `-ский` -> `-ская` (`Ковальский` -> `Ковальская`), `-цкий` -> `-цкая`.
   - Invariant for women: `-ич` (`Петрович`), `-ак` (`Новак`), non-Slavic consonant-final (`Вебер`, `Брукс`, `Йылмаз`, `Ким`).
4. Optional East Slavic patronymic builder (`PatronymicFromFather(fatherFirstRU, childSex string) string`):
   - `Иван` -> `Иванович` / `Ивановна`; `Алексей` -> `Алексеевич` / `Алексеевна`; `Дмитрий` -> `Дмитриевич` / `Дмитриевна`; `Илья` -> `Ильич` / `Ильинична`; `Никита` -> `Никитич` / `Никитична`; `Кирилл` -> `Кириллович` / `Кирилловна`; `Сергей` -> `Сергеевич` / `Сергеевна`.
5. Expand `nationalityByISO` (`names.go:493-524`) to `{en, ruMasc, ruFem, ruNeutral}` (e.g., `DEU`: `{"German", "Немец", "Немка", "Из Германии"}`; `RUS`: `{"Russian", "Россиянин", "Россиянка", "Из России"}`; `JPN`: `{"Japanese", "Японец", "Японка", "Из Японии"}`; fallback: `{"Citizen", "Гражданин", "Гражданка", "Житель"}`).

#### `packs/loader.go` Optional YAML Morphology Schema (`KnownFields(true)`)

Extend `localeEntryYAML` (`packs/loader.go:127-130`) so scenario packs and modders can declare explicit Russian case paradigms and genders in YAML without modifying Go code:

```go
type localeEntryYAML struct {
	Text   string            `yaml:"text"`
	Forms  map[string]string `yaml:"forms"`
	Gender string            `yaml:"gender,omitempty"` // "masc", "fem", "neut", "pl"
	Prep   string            `yaml:"prep,omitempty"`   // "в" (default), "на"
	Cases  map[string]string `yaml:"cases,omitempty"`  // optional overrides: nom, gen, dat, acc, ins, pre
}
```

Example in `packs/modern-2026/locale/ru.yaml`:

```yaml
  modern.country.usa:
    text: "США"
    gender: "pl"
    cases: { gen: "США", dat: "США", acc: "США", ins: "США", pre: "США" }
  modern.city.tokyo:
    text: "Токио"
    gender: "masc"
    cases: { gen: "Токио", dat: "Токио", acc: "Токио", ins: "Токио", pre: "Токио" }
  modern.career.vp_finance:
    text: "Вице-президент по финансам"
    gender: "masc"
    cases:
      gen: "Вице-президента по финансам"
      dat: "Вице-президенту по финансам"
      acc: "Вице-президента по финансам"
      ins: "Вице-президентом по финансам"
      pre: "Вице-президенте по финансам"
```

---

### 2.4 Hybrid 2-Tier Declension Architecture

```
  Input: (Text, Case, Gender, EntityClass, LexemeKey, Culture, Animate)
        │
        ▼
  ┌─────────────────────────────────────────────────────────────────────┐
  │ TIER 1: Explicit Paradigm Lookup (O(1) map, ~0 alloc)               │
  │   1a. Pack YAML Entry.Cases[case] (by LexemeKey)                    │
  │   1b. Built-in Curated Tables (rumorph/tables_*.go):                │
  │       - All 180 WorldData countries (6 cases + Gender + в/на prep)  │
  │       - All 360+ curated & capital cities (irregulars + indecl.)    │
  │       - All 23 pack career titles + irregular given names           │
  └──────────────────────────────┬──────────────────────────────────────┘
                                 │ miss
                                 ▼
  ┌─────────────────────────────────────────────────────────────────────┐
  │ TIER 2: Deterministic Algorithmic Inflector (rumorph/rules.go)      │
  │   Step 1: Capitalization envelope capture (Title / UPPER / lower)   │
  │   Step 2: Indeclinability classifier (acronyms, -о/-е/-и/-у/-ю/-э,  │
  │           foreign consonant-final female names/surnames, -ко/-их)   │
  │   Step 3: Multi-word / Hyphenated splitter:                         │
  │           - ClassPersonFull -> First + [Patronymic] + Last          │
  │           - Hyphenated toponyms (Нью-*, Сан-*, Сент-*, *-на-Дону)   │
  │           - Multi-word phrases (Adj + Noun agreement)               │
  │   Step 4: Stem + Declension Class Rules (1st/2nd/3rd/Adj/Possessive)│
  │           + 7-letter velar/sibilant rule (г,к,х,ж,ч,ш,щ -> и)      │
  │           + 5-letter sibilant/ц rule (unstressed е vs о in Ins)     │
  │           + Fleeting vowel heuristic (-ец -> -ца, -ок -> -ка)       │
  │           + Animacy Accusative switch (Masc/Pl: Acc=Gen iff anim.)  │
  │   Step 5: Restore capitalization envelope                           │
  └─────────────────────────────────────────────────────────────────────┘
```

#### Tier 1 Curated Table Coverage (Verified Against `internal/storage/fullearth.go` & `packs/modern-2026/`)

1. **Countries (`tables_countries.go` — all 180 ISO3 entries from `fullearth.go:414-620`)**:
   - **Indeclinable abbreviations (`pl`/`neut`):** `США` (`pl`), `ОАЭ` (`pl`), `ЮАР` (`fem`), `КНДР` (`fem`), `ДР Конго` (`fem`).
   - **Indeclinable foreign vowel-final (`neut`):** `Марокко`, `Чили`, `Перу`, `Монако`, `Сан-Марино`, `Мали`, `Того`, `Малави`, `Фиджи`, `Вануату`, `Самоа`, `Макао`, `Пуэрто-Рико`, `Зимбабве`, `Буркина-Фасо`, `Сьерра-Леоне`, `Кабо-Верде`, `Бурунди`, `Сомали`, `Джибути`, `Эсватини`, `Лесото`, `Никарагуа`, `Гаити`.
   - **Plurale tantum (`pl`):** `Нидерланды` (`в Нидерландах`), `Филиппины` (`на Филиппинах`), `Мальдивы` (`на Мальдивах`), `Багамы` (`на Багамах`), `Сейшелы` (`на Сейшелах`), `Соломоновы Острова` (`на Соломоновых Островах`), `Каймановы острова` (`на Каймановых островах`).
   - **Island `на`-preposition countries:** `Кипр` (`на Кипре`/`с Кипра`), `Мальта` (`на Мальте`/`с Мальты`), `Куба` (`на Кубе`/`с Кубы`), `Ямайка` (`на Ямайке`), `Гаити` (`на Гаити`), `Шри-Ланка` (`на Шри-Ланке`/`со Шри-Ланки`), `Тайвань` (`на Тайване`), `Барбадос` (`на Барбадосе`), `Мадагаскар` (`на Мадагаскаре`), `Маврикий` (`на Маврикии`), plus archipelagos above.
   - **Compound / Adjective+Noun countries:** `Южная Корея` (`Южной Кореи` / `в Южной Корее`), `Новая Зеландия` (`Новой Зеландии`), `Саудовская Аравия` (`Саудовской Аравии`), `Северная Македония` (`Северной Македонии`), `Восточный Тимор` (`Восточном Тиморе`), `Южный Судан` (`Южном Судане`), `Доминиканская Республика` (`Доминиканской Республике`), `Республика Конго` (`Республике Конго`), `Босния и Герцеговина` (`Боснии и Герцеговине`), `Тринидад и Тобаго` (`Тринидаде и Тобаго`), `Антигуа и Барбуда` (`Антигуа и Барбуде`), `Папуа — Новая Гвинея` (`Папуа — Новой Гвинее`), `Сент-Китс и Невис` (`Сент-Китсе и Невисе`), `Кот-д'Ивуар` (`Кот-д'Ивуаре`).
2. **Cities (`tables_cities.go` — 8 core + 360 curated metros + 120 capitals)**:
   - **Indeclinable cities:** `Токио`, `Осло`, `Чикаго`, `Торонто`, `Сан-Франциско`, `Майами`, `Ватерлоо`, `Бордо`, `Мехико`, `Хельсинки`, `Тбилиси`, `Батуми`, `Кутаиси`, `Рустави`, `Гори`, `Зугдиди`, `Баку`, `Гюмри`, `Алматы`, `Атырау`, `Актобе`, `Мальмё`, `Тромсё`, `Брно`, `Скопье`, `Целе`, `Оденсе`, `Роскилле`, `Эспоо`, `Тампере`, `Турку`, `Оулу`, `Кошице`, `Катовице`, `Тарту`, `Пярну`, `Вильянди`, `Раквере`, `Рио-де-Жанейро`, `Сан-Паулу`, `Порту-Алегри`, `Белу-Оризонти`, `Бразилиа`, `Порту`, `Фару`, `Бильбао`, `Нью-Дели`, `Мумбаи`, `Ченнаи`, `Саппоро`, `Чэнду`, `Гуанчжоу`, `Ханчжоу`, `Тэгу`, `Кванджу`, `Себу`, `Давао`, `Макати`, `Илоило`, `Абу-Даби`, `Кано`, `Энугу`, `Найроби`, `Кисуму`, `Накуру`, `Кумаси`, `Тамале`, `Такоради`, `Росарио`, `Барилоче`, `Сантьяго`, `Вальпараисо`, `Темуко`, `Кали`, `Трухильо`, `Куско`, `Чиклайо`, `Катманду`, `Тхимпху`, `Коломбо`, `Мале`, `Дили`, `Кито`, `Монтевидео`, `Парамарибо`, `Сан-Хосе`, `Манагуа`, `Санто-Доминго`, `Нассау`, `Кастри`, `Розо`, `Кигали`, `Хараре`, `Мапуту`, `Габороне`, `Порт-Луи`, `Антананариву`, `Лилонгве`, `Бамако`, `Уагадугу`, `Котону`, `Ломе`, `Конакри`, `Могадишо`, `Джибути`, `Мбабане`, `Масеру`, `Сува`, `Апиа`, `Брюгге`, `Килкенни`, `Синьчжу`, `Кантхо`, `Джохор-Бару`, `Кота-Кинабалу`, `Монако`, `Сан-Марино`, `Макао`, `Чанги`.
   - **Plurale tantum cities:** `Афины` (`Афин`/`в Афинах`), `Салоники` (`Салоник`/`в Салониках`), `Патры` (`Патр`/`в Патрах`), `Яссы` (`Ясс`/`в Яссах`).
   - **Irregular fleeting-vowel / soft-stem / compound cities:** `Львов` (`Львова`/`во Львове`), `Киев` (`Киева`/`в Киеве`), `Харьков` (`Харькова`/`в Харькове`), `Днепр` (`Днепра`/`в Днепре`), `Краков` (`Кракова`/`в Кракове`), `Вроцлав` (`Вроцлава`/`во Вроцлаве`), `Кишинёв` (`Кишинёва`/`в Кишинёве`), `Дьёр` (`Дьёра`/`в Дьёре`), `Лёвен` (`Лёвена`/`в Лёвене`), `Пльзень` (`Пльзеня`/`в Пльзене`), `Крань` (`Краня`/`в Кране`), `Нови-Сад` (`Нови-Сада`/`в Нови-Саде`), `Нью-Йорк` (`Нью-Йорка`/`в Нью-Йорке`), `Кейп-Кост` (`Кейп-Коста`), `Ла-Плата` (`Ла-Платы`/`в Ла-Плате`), `Эр-Рияд` (`Эр-Рияда`), `Тель-Авив` (`Тель-Авива`), `Улан-Батор` (`Улан-Батора`), `Куала-Лумпур` (`Куала-Лумпура`), `Порт-оф-Спейн` (`Порт-оф-Спейна`), `Порт-о-Пренс` (`Порт-о-Пренса`), `Порт-Харкорт` (`Порт-Харкорта`), `Шарм-эш-Шейх` (`Шарм-эш-Шейха`), `Аддис-Абеба` (`Аддис-Абебы`/`в Аддис-Абебе`), `Андорра-ла-Велья` (`Андорры-ла-Вельи`), `Клуж-Напока` (`Клуж-Напоки`), `Винья-дель-Мар` (`Винья-дель-Мара`), `Дар-эс-Салам` (`Дар-эс-Салама`).
3. **Career Titles (`tables_careers.go` — all 23 careers in `packs/modern-2026/careers.yaml` + `direct_offer`)**:
   - Explicitly tabulated so dependent genitive/prepositional modifiers remain invariant while head nouns + modifying adjectives decline properly:
     - `Ведущий системный архитектор` -> Ins `Ведущим системным архитектором`, Gen `Ведущего системного архитектора`
     - `Управляющий недвижимостью` -> Ins `Управляющим недвижимостью`, Gen `Управляющего недвижимостью`
     - `Вице-президент по финансам` -> Ins `Вице-президентом по финансам`, Gen `Вице-президента по финансам`
     - `Инженер-программист` -> Ins `Инженером-программистом`, Gen `Инженера-программиста`
     - `Специалист IT-поддержки` -> Ins `Специалистом IT-поддержки`, Gen `Специалиста IT-поддержки`
     - `Главный конструктор обороны` -> Ins `Главным конструктором обороны`, Gen `Главного конструктора обороны`

#### Tier 2 Algorithmic Fallback Rules (`internal/i18n/rumorph/rules.go`)

Exact deterministic decision order for any term missing from Tier 1:

1. **Indeclinability Guard (Zero Transformation)**:
   - Empty string, contains digits only, or all-uppercase acronym (`len >= 2`, e.g., `США`, `MBA`, `PhD`).
   - Ends in `-о`, `-е`, `-э`, `-и`, `-у`, `-ю`, `-ё` (except native Russian neuter nouns/surnames not in foreign proper-noun classes).
   - `ClassPersonLast`: ends in `-ко` (`Шевченко`), `-их`/`-ых` (`Черных`), `-аго`/`-яго`/`-ово` (`Живаго`), OR `Gender == GenderFem` and does NOT end in `-а`/`-я` (protects `Клэр Брукс`, `Ханна Вебер`, `Астрид Линдквист`, `Милица Петрович`, `Элиф Йылмаз`, `Клара Новак`, `Прия Патель`, `Лин Ван`).
   - `ClassPersonFirst` with `Gender == GenderFem`: ends in a consonant (hard or soft non-native: `Клэр`, `Грейс`, `Элиф`, `Зейнеп`, `Селин`, `Астрид`, `Ингрид`, `Манон`, `Беатрис`, `Нур`, `Ясмин`, `Линь`, `Мэй`, `Юйсинь`, `Чжиын`, `Соён`) -> indeclinable! (Exception: native Russian 3rd-declension feminine names `Любовь` -> `Любови`/`Любовью`, `Нинель` -> `Нинели`, stored in Tier 1.)
   - `ClassPersonLast` ending in stressed foreign `-а` preceded by a vowel (`Менса`, `Кайя` -> wait: `Кая` declines if unstressed, `Феррейра`/`Силва`/`Алмейда`/`Коста`/`Мендоса`/`Эррера`/`Шарма`/`Гупта`/`Мехта` decline as 1st declension for both sexes in Russian literary norm, whereas French `-а` like `Дюма`/`Золя` are invariant — handled via `Culture == "french"` guard on vowel-final surnames).
2. **Compound / Multi-Token Dispatch**:
   - `ClassPersonFull`: Split on whitespace into tokens:
     - 2 tokens -> `First (ClassPersonFirst)` + `Last (ClassPersonLast)`
     - 3 tokens -> if `Culture == "east_slavic"` or token 2 ends in `-ич`/`-вна`/`-чна`: `First` + `Patronymic` + `Last`; else if `Culture == "southeast_asian"` (`Wei Lin Tan` -> `Вэй Лин Тан`, `Mei Ling Lim`): keep multi-word given name together (`First` + `Last`).
   - Hyphenated proper names (`A-B`):
     - If `A` is in invariant prefix set (`Нью`, `Сан`, `Сент`, `Сен`, `Ла`, `Лос`, `Лас`, `Ле`, `Эль`, `Аль`, `Абу`, `Дар`, `Порт`, `Кейп`, `Улан`, `Куала`, `Белу`, `Нови`, `Кота`, `Рас`, `Шарм`, `Вице`, `Экс`): keep `A-` invariant, inflect `B`.
     - Otherwise (Russian hyphenated titles/surnames like `Инженер-программист`, `Салтыков-Щедрин`): inflect both `A` and `B`.
3. **Possessive / Pronominal Slavic Surnames (`ClassPersonLast`)**:
   - Masculine `-ов`/`-ев`/`-ёв`/`-ин`/`-ын` (stem length >= 2):
     - `Gen`: `+а` (`Соколова`, `Васильева`) · `Dat`: `+у` (`Соколову`) · `Acc`: `+а` (`Соколова`) · `Ins`: `+ым` (`Соколовым`, `Васильевым`, `Фёдоровым`) · `Pre`: `+е` (`Соколове`).
     - *(Crucial distinction: `ClassCity` ending in `-ин` like `Берлин`, `Остин`, `Таллин`, `Дублин`, `Пекин` does NOT enter this branch — it enters Masculine 2nd Declension with Ins `-ом`: `Берлином`, `Остином`!)*
   - Feminine `-ова`/`-ева`/`-ёва`/`-ина`/`-ына`:
     - `Gen/Dat/Ins/Pre`: replace `-а` with `-ой` (`Соколовой`, `Васильевой`) · `Acc`: replace `-а` with `-у` (`Соколову`).
   - Adjectival surnames (`-ский`/`-цкий`/`-ой`/`-ый`/`-ий` masc; `-ская`/`-цкая`/`-ая` fem):
     - Masc (`Ковальский`): `Gen/Acc` `-ого`, `Dat` `-ому`, `Ins` `-им` (after velar/sibilant/soft) or `-ым`, `Pre` `-ом`.
     - Fem (`Ковальская`): `Gen/Dat/Ins/Pre` `-ой`, `Acc` `-ую`.
4. **Patronymics (`ClassPersonPatronymic`)**:
   - Masculine `-ич` (`Иванович`, `Сергеевич`, `Ильич`): `Gen/Acc` `+а`, `Dat` `+у`, `Ins` `+ем` (5-letter sibilant rule!), `Pre` `+е`.
   - Feminine `-вна`/`-чна` (`Ивановна`, `Ильинична`): 1st declension (`-ы`, `-е`, `-у`, `-ой`, `-е`).
5. **1st Declension (`-а` / `-я` — feminine nouns/cities/countries, 1st-decl male names like `Никола`, `Лука`, `Эмека`, `Арда`)**:
   - `-ия` (`Германия`, `Япония`, `Мария`, `София`, `Оливия`): `Gen` `-ии`, `Dat` `-ии`, `Acc` `-ию`, `Ins` `-ией`, `Pre` `-ии`.
   - `-ья` (`Дарья`, `Ананья`, `Наталья`, `Дерья`): `Gen` `-ьи`, `Dat` `-ье`, `Acc` `-ью`, `Ins` `-ьей`, `Pre` `-ье`.
   - `-ея` / `-оя` / `-айя` (`Майя`, `Фрейя`, `Хлоя`, `Линнея`): `Gen` `-и`, `Dat` `-е`, `Acc` `-ю`, `Ins` `-ей`, `Pre` `-е`.
   - Regular `-а` (`Москва`, `Анна`, `Клара`, `Милица`, `Прага`, `Анкара`):
     - `Gen`: `-и` if stem ends in 7-letter set (`г, к, х, ж, ч, ш, щ`), else `-ы`.
     - `Dat` / `Pre`: `-е`.
     - `Acc`: `-у`.
     - `Ins`: `-ей` if stem ends in 5-letter set (`ж, ч, ш, щ, ц`) and unstressed (e.g., `Милицей`, `Ниццей`, `Сашей`, `Катей`), else `-ой` (`Москвой`, `Анной`, `Кларой`).
   - Regular `-я` (`Катя`, `Надя`, `Таня`): `Gen` `-и`, `Dat/Pre` `-е`, `Acc` `-ю`, `Ins` `-ей`.
6. **2nd Declension (Masculine Consonant-Final, `-й`, `-ь` — cities, countries, male names, roles, items)**:
   - `-ий` (`Дмитрий`, `Маврикий`): `Gen` `-ия`, `Dat` `-ию`, `Acc` animate `-ия` / inanimate `-ий`, `Ins` `-ием`, `Pre` `-ии`.
   - `-ей` / `-ай` / `-ой` (`Алексей`, `Сергей`, `Андрей`, `Дубай`, `Ханой`, `Шанхай`, `Уругвай`): `Gen` `-я`, `Dat` `-ю`, `Acc` animate `-я` / inanimate Nom, `Ins` `-ем`, `Pre` `-е`.
   - `-ь` (`Брюссель`, `Марсель`, `Игорь`, `Камиль`, `Израиль`, `Тайвань`, `Рязань`):
     - If `Gender == GenderFem` (3rd declension, e.g. `Беларусь`, `Казань`, `Тверь`, `Астрахань`, `Пермь`, `Сибирь`, `Недвижимость`): `Gen/Dat/Pre` `-и`, `Acc` Nom, `Ins` `-ью`.
     - Else (Masculine soft 2nd declension: `Брюссель`, `Израиль`, `Игорь`, `Патель` [masc]): `Gen` `-я`, `Dat` `-ю`, `Acc` animate `-я` / inanimate Nom, `Ins` `-ем`, `Pre` `-е`.
   - Hard consonant (`Берлин`, `Стамбул`, `Лагос`, `Остин`, `Лукас`, `Иван`, `Томаш`, `Мориц`, `Инженер`):
     - Fleeting-vowel check for `-ец` (`Немец` -> `Немц-`, `Американец` -> `Американц-`, `Либерец` -> `Либерц-`, `Крагуевац` -> `Крагуевц-`) and `-ок` (`Владивосток` exempt via `len`/`-сток`).
     - `Gen`: `+а` · `Dat`: `+у` · `Acc`: animate `+а` / inanimate Nom · `Ins`: `+ем` if stem ends in 5-letter sibilant/ц (`ж, ч, ш, щ, ц`) unstressed (`Томашем`, `Морицем`, `Петровичем`, `Шульцем`), else `+ом` (`Берлином`, `Лукасом`, `Стамбулом`) · `Pre`: `+е`.
7. **Preposition Euphony Resolver (`ResolvePrep(prep, inflected, lexemeKey string) string`)**:
   - `в`:
     - If `lexemeKey` or base stem is in `naLocativeSet` (`Кипр`, `Мальта`, `Куба`, `Шри-Ланка`, `Тайвань`, `Филиппины`, `Мальдивы`, `Багамы`, `Сейшелы`, `Ямайка`, `Гаити`, `Барбадос`, `Мадагаскар`, `Каймановы острова`, `Соломоновы Острова`) -> `"на " + inflected`.
     - Else if `inflected` begins with (`в` or `ф`) + consonant (e.g., `Франции`, `Франкфурте`, `Вьетнаме`, `Флоренции`, `Львове` [also `л`/`р` + `ь` cluster!], `Вроцлаве`) -> `"во " + inflected`.
     - Else -> `"в " + inflected`.
   - `из`:
     - If in `naLocativeSet`: `"со " + inflected` if starts with sibilant cluster (`Шри-Ланки`), else `"с " + inflected` (`с Кипра`, `с Мальты`, `с Каймановых островов`).
     - Else -> `"из " + inflected`.
   - `с`:
     - If `inflected` starts with (`с`, `з`, `ш`, `ж`) + consonant (`Светланой`, `Смирновым`, `Швейцарией`, `Станиславом`, `Стамбулом`, `Словакией`, `Словенией`, `США`) or `ль`/`мн` (`Львовом`) -> `"со " + inflected`.
     - Else -> `"с " + inflected`.
   - `о`:
     - If `inflected` starts with non-iotated vowel (`а`, `и`, `о`, `у`, `э`: `Австрии`, `Остине`, `Иване`, `Эстонии`) -> `"об " + inflected`.
     - Else -> `"о " + inflected`.

---

### 2.5 Deterministic Validation Invariants (`packs/packcheck.go` & CI Gates)

Extend `packs/packcheck.go:191-262` and add `internal/i18n/rumorph/rumorph_test.go`:

1. **Extended DSL Parser & Parity Check (`packs/packcheck.go:220-239`)**:
   - Update `i18n.Placeholders(tmpl)` to parse every `{{...}}` expression and return the sorted, deduplicated set of referenced parameter names from `{{.P}}`, `{{.P:case}}`, `{{prep:...:P:case}}`, `{{g:P:...}}`, `{{pl:P:...}}`.
   - `packcheck` fails on: syntax errors, unknown case tags, unknown preposition tags, parameterless `{{g:...}}` with `!= 3` forms, param-bound `{{g:P:...}}` with `< 3` or `> 4` forms, `{{pl:...}}` in `ru` with `< 3` forms, or `en`/`ru` parameter set mismatch.
   - Extend `i18n.HasUnresolvedMarkers(s)` (`internal/i18n/i18n.go:181-183`) to detect `[missing:`, `[missing-plural:`, `{{`, and `}}`.
2. **Code-to-Locale Static Reference Audit (`packs/packcheck_test.go`)**:
   - AST test scanning `internal/sim/` and `internal/systems/` for literal string keys passed to `kernel.NewTextRef("modern....")` / `kernel.NewTextRef("core....")` and verifying 100% existence in the loaded bundle. (Immediately catches `modern.delta.reputation` and `modern.delta.bandwidth`.)
3. **Exhaustive Russian Render Matrix Test (`TestRussianMorphologyMatrix`)**:
   - Renders every key in `packs/core/locale/ru.yaml` and `packs/modern-2026/locale/ru.yaml` across a deterministic Cartesian fixture suite:
     - Actor genders: `{Masc, Fem, Plural(NB)}`
     - Target persons: `{Алексей Соколов (M), Анна Соколова (F), Клара Ковальская (F), Лукас Вебер (M), Клэр Брукс (F), Харуки Сато (M), Элиф Йылмаз (F), Светлана Новикова (F)}`
     - Cities: `{Берлин, Франкфурт, Москва, Токио, Нью-Йорк, Осло, Афины, Львов}`
     - Countries: `{Германия (F), США (Pl), Сингапур (M), Марокко (N), Кипр (M+на), Филиппины (Pl+на), Франция (F+во)}`
     - Counts: `{0, 1, 2, 4, 5, 11, 14, 21, 22, 25, 61, 62, 65}`
     - All 23 career roles from `careers.yaml`
   - Asserts: (a) zero unresolved markers (`!HasUnresolvedMarkers`), (b) zero double spaces or broken punctuation, (c) zero unallowlisted ASCII words in Russian rendered strings (allowlist: `USD`, `EUR`, `GBP`, `JPY`, `SGD`, `TRY`, `NGN`, `MBA`, `PhD`, `IT`, `STEM`, `ISO3`, `WORLDLINE`, `EN`, `RU`, `ASCII`, `Nerd Fonts`, `[Space]`, `[Enter]`, `[Esc]`, `[Tab]`, `[Ctrl+P]`, `[A-Z]`).
4. **Full-Earth 180-Country & 1,080-City Golden Suite**:
   - Iterates `storage.DefaultFullEarthDataset()` and `statsdb` culture pools verifying every country, capital, curated metro, and generated identity produces valid Cyrillic across all 6 cases and prepositions with zero panics and 100% determinism (`go test -count=5 -race ./internal/i18n/... ./packs/...`).

---

## 3. Book-Style Chaptered Literary Life Chronicle Architecture (`v0.15.0`)

### 3.1 Data Retention & Storage Prerequisites

Before synthesizing a full-life memoir, three storage/state gaps identified in Section 1.1 must be closed:

1. **Zero Eviction of Personal Life History (`internal/kernel/state.go:118-170`)**:
   - Change `WorldState.AppendChronicle(e ChronicleEntry)` so eviction at `MaxChronicle = 500` applies **only to World News entries** (or maintain a separate `MaxWorldNews = 200` cap while keeping all personal life entries unbounded — ~80–250 entries / ~25 KB over a 100-year life).
   - Add `ActorID kernel.EntityID` (`json:"actor_id,omitempty"`) to `kernel.ChronicleEntry` (`internal/kernel/bus.go:114-120`) so dynastic playthroughs (`PassToHeir` / `SwitchActor`) cleanly partition each character's own chapters from their parents' or heirs' entries (empty `ActorID` on legacy saves defaults to the root actor).
2. **Fix Birth Entry Persistence (`internal/sim/bootstrap.go:551-559`)**:
   - Record `modern.chron.born` with `Seq: ws.NextChronicleSeq()` and `ActorID: person.ID`, and expose initial chronicle entries so SQLite `chronicle_archive` captures tick 0.
3. **Unify History Source (`Engine.FullChronicleForActor`)**:
   - Expose `Engine.QueryLifeBook(lang string, opts chronicle.Options) chronicle.LifeBook` which reads from `TimelineStore.QueryChronicle` (if attached) or `ws.Chronicle` (in-memory TUI), ensuring complete life coverage from Age 0 to Death/Retirement.

---

### 3.2 Package Architecture & Data Model (`internal/chronicle`)

`internal/chronicle` is a **pure, stateless, zero-mutation read projection package** (Interface-Per-Boundary):

```
WorldState + TextRef Stream + JournalHistory + WorldSeed
                        │
                        ▼
     ┌──────────────────────────────────────┐
     │ Stage 1: Filter, Scope & Collapse    │  (Actor filter, drop WorldNews,
     │          (beats.go)                  │   aggregate micro-trades/raises,
     └──────────────────┬───────────────────┘   assign Significance Tier 0..3)
                        │ []LifeBeat
                        ▼
     ┌──────────────────────────────────────┐
     │ Stage 2: Chapter Segmentation        │  (Prologue, Ch I Childhood,
     │          (chapters.go)               │   Dynamic Adult Chapters via
     └──────────────────┬───────────────────┘   Hard/Soft triggers, Archetype
                        │ []ChapterPlan         scoring, Min-Merge, Epilogue)
                        ▼
     ┌──────────────────────────────────────┐
     │ Stage 3: Literary Prose Stitcher     │  (SplitRNG(ws.Seed, ...),
     │          (stitcher.go)               │   2-4 sentence paragraphs,
     └──────────────────┬───────────────────┘   temporal/causal connectors,
                        │                       quiet-year bridges, rumorph)
                        ▼
                   LifeBook DTO
              ┌─────────┴──────────┐
              ▼                    ▼
     TUI Dual-Mode View     Markdown Exporter
   ([Log | Book] + Modal)   (Save Biography .md)
```

#### Core Structs (`internal/chronicle/model.go`)

```go
type VoiceMode uint8

const (
	VoiceThirdPerson VoiceMode = iota // Default literary memoir ("Анна окончила школу...", "Anna graduated...")
	VoiceSecondPerson                 // Classic chronicle ("Вы окончили школу...", "You graduated...")
)

type ChapterArchetype string

const (
	ArchPrologue     ChapterArchetype = "prologue"
	ArchChildhood    ChapterArchetype = "childhood"
	ArchUniversity   ChapterArchetype = "university"
	ArchEarlyCareer  ChapterArchetype = "early_career"
	ArchFounder      ChapterArchetype = "founder"
	ArchExpat        ChapterArchetype = "expat"
	ArchFamily       ChapterArchetype = "family"
	ArchScience      ChapterArchetype = "science"
	ArchExecutive    ChapterArchetype = "executive"
	ArchCrisis       ChapterArchetype = "crisis"
	ArchInfluence    ChapterArchetype = "influence"
	ArchGoldenYears  ChapterArchetype = "golden_years"
	ArchEpilogue     ChapterArchetype = "epilogue"
)

type Paragraph struct {
	StartTick kernel.Tick
	EndTick   kernel.Tick
	YearLabel string   // e.g. "2044" or "2044–2047"
	Tone      string   // "good", "bad", ""
	Text      string   // Fully inflected, stitched prose paragraph
	SourceSeq []uint64 // Traceability back to raw ChronicleEntry.Seq
}

type Chapter struct {
	Number     int              // 1..N (0 for Prologue, -1 for Epilogue)
	Roman      string           // "I", "II", "III", ...
	Archetype  ChapterArchetype
	Title      string           // e.g. "Глава I. Детство в Берлине (2026–2044)"
	Subtitle   string           // e.g. "Ages 0–18 · Berlin, Germany"
	StartTick  kernel.Tick
	EndTick    kernel.Tick
	StartYear  int
	EndYear    int
	CityName   string
	Epigraph   string           // Optional 1-line thematic summary
	Paragraphs []Paragraph
	KeyStats   ChapterStatDelta // Start/End NetWorth, Edu, Health, Stress
}

type LifeBook struct {
	Title      string    // e.g. "Жизнь Анны Соколовой" / "The Life of Anna Sokolova"
	Subtitle   string    // e.g. "2026–2104 · Берлин — Токио"
	Seed       uint64
	Lang       string
	ActorName  string
	Alive      bool
	Retired    bool
	Prologue   *Chapter
	Chapters   []Chapter
	Epilogue   *Chapter
	WordCount  int
}
```

---

### 3.3 Stage 1 — Noise Collapsing & Significance Scoring

Monthly ticks generate noisy operational entries alongside genuine biographical turning points. `beats.go` maps raw `ChronicleEntry` records into structured `LifeBeat` items:

| Tier | Priority | Event Keys | Memoir Treatment |
| :---: | :--- | :--- | :--- |
| **Tier 3** | **Chapter Anchor** | `born`, `started_school`, `graduated_secondary`, `came_of_age`, `degree_enrolled`, `degree_graduated`, `hired` (first job or sector switch), `relocated`, `business_started`, `business_exit`, `married`, `divorced`, `child_born`, `incarcerated`, `bankruptcy`, `retired`, `death`, `passed_to_heir` | Always retained verbatim as primary narrative sentences; eligible to open/close chapters. |
| **Tier 2** | **Major Beat** | `rung_promoted`, `laid_off`, `job_lost`, `exam_honors`, `exam_struggled`, `school_missed_primary`, `school_missed_secondary`, `night_school_enrolled`, `mortgage`, `burnout`, `tax_audit`, `trial_acquitted`, `released_prison`, `lobby_success`, `lobby_failed`, `biotech_therapy`, `talent_discovered`, `child_uni_admitted`, `business_failed`, `core.chron.event_resolved` (critical storylets) | Always included in chapter prose, stitched with causal clauses (`entry.Cause`). |
| **Tier 1** | **Aggregated / Context Beat** | `promoted` (merit raises), `equity_trade`, `bond_bought`, `bond_sold`, `social_action`, `item_trade`, `opportunity`, `world_inflation_hit`, `world_boom_hit`, `world_recession_hit`, `world_tech_tailwind`, `world_tech_disrupt`, `milestone_peers`, `child_school_enrolled`, `child_school_missed`, `rival_reaction`, `offshore_deposit`, `offshore_repatriate`, `legal_defense` | **Collapsed per chapter/24-month window** into single thematic sentences (e.g., 14 equity trades -> 1 investing beat; 4 merit raises -> 1 career-growth beat; 6 `social_action` entries with Lukas -> 1 friendship-deepening beat). World shocks weave in as macro backdrops. |
| **Tier 0** | **Log-Only (Omitted from Book)** | `opportunity_passed`, `business_levers`, `property_rental`, `campaign_launched`, `lifestyle` (unless 2+ tier jump like `frugal -> luxury`), `job_rejected` (collapsed only if `>= 3` rejections in 12m -> "tough job search"), `core.cmd.set_cadence`, `core.cmd.set_focus`, all pure World News (`policy_rate`, `election`, `firm_bankrupt`, `redenom`, `country_promoted`) | Kept exclusively in **Chronicle Log (Compact)**; omitted from Book prose to eliminate clutter. |

---

### 3.4 Stage 2 — Deterministic Chapter Segmentation Algorithm

1. **Prologue (Conditional):** Emitted only if the character inherited control via `modern.chron.passed_to_heir` (summarizing the predecessor's name, era, and estate passed down).
2. **Chapter I — Childhood (`Age 0` to `Age 18`):**
   - Opens on `born` (or tick 0 if Sandbox adult start, in which case Chapter I skips straight to Adult Archetype).
   - Closes deterministically at `came_of_age` (`Age 18`) or `graduated_secondary` (whichever is latest within `Age 18`).
   - Title rule:
     - Single city: `Chapter I: Childhood in {{.City}} ({{.Y1}}–{{.Y2}})` / `Глава I. Детство {{prep:в:.City:pre}} ({{.Y1}}–{{.Y2}})`
     - Relocated during youth (`CityA != CityB`): `Глава I. Детство между {{.CityA:ins}} и {{.CityB:ins}} ({{.Y1}}–{{.Y2}})`
3. **Dynamic Adult Chapters (`Age 18+`):**
   - Scan chronological `LifeBeat` stream maintaining `curChapter` (`StartTick`, `AnchorCount`, `ThemeWeights map[ChapterArchetype]float64`):
   - **Hard Cut Triggers** (always open a new chapter if `curChapter` has `>= 1` beat):
     - Cross-border `relocated` (target `CountryID != curChapter.CountryID`).
     - First `business_started` (if previous chapter was non-entrepreneurial and lasted `>= 2 years`).
     - `incarcerated` (opens Crisis/Reckoning chapter).
     - `retired` (opens Golden Years chapter).
     - `death` (closes final chapter and opens **Epilogue & Legacy**).
   - **Soft Cut Triggers** (open a new chapter only if `elapsedYears >= 3` AND `tier23Beats >= 3`, preventing micro-chapters):
     - `degree_graduated` (transitions from University -> Early Career / Science).
     - `hired` into a different career track (`TrackID` change) or reaching Executive rung (`Rung >= 4`).
     - `married` or first `child_born` (when `curChapter` is career/university focused and `>= 4 years` old).
     - `bankruptcy` (opens Reckoning/Recovery chapter).
     - **Max-Span Split:** If `elapsedYears >= 15` and `tier23Beats >= 5`, split cleanly on the nearest decade boundary (`Age 35 / 50 / 65`) so long stable eras still read as distinct chapters.
4. **Minimum-Merge Post-Pass:**
   - Any intermediate chapter with `< 2` non-trivial beats and duration `< 24` ticks merges into the preceding chapter (unless it is `ArchCrisis` or `ArchGoldenYears`).
   - Target envelope: a typical 75–85 year life produces **5–8 balanced chapters** + **Epilogue**.
5. **Archetype & Title Resolution:**
   - Score each chapter by weighted beat tags (`degree_*` -> `ArchUniversity`, `business_*` -> `ArchFounder`, `relocated` abroad -> `ArchExpat`, `married`/`child_*` -> `ArchFamily`, `postdoc`/`principal_investigator`/`lab_director`/`phd` -> `ArchScience`, `rung >= 4` -> `ArchExecutive`, `bankruptcy`/`incarcerated`/`burnout` -> `ArchCrisis`, `lobby_*` -> `ArchInfluence`, `retired`/`biotech_therapy` -> `ArchGoldenYears`, default -> `ArchEarlyCareer`).
   - Select from a deterministic title pool keyed by `(Archetype, hasCityChange)` via `SplitRNG(ws.Seed, "chronicle:title", actorID, chapter.StartTick)`.
   - Sample bilingual chapter titles:
     - EN: `Chapter I: Childhood in Berlin (2026–2044)` · `Chapter II: University & First Steps (2044–2049)` · `Chapter III: The Founder Years in Tokyo (2050–2062)` · `Chapter IV: A New Horizon in Zurich (2063–2078)` · `Chapter V: Quiet Mastery & Golden Years (2079–2098)` · `Epilogue & Legacy`
     - RU: `Глава I. Детство в Берлине (2026–2044)` · `Глава II. Университет и первые шаги (2044–2049)` · `Глава III. Годы предпринимательства в Токио (2050–2062)` · `Глава IV. Новый горизонт в Цюрихе (2063–2078)` · `Глава V. Спокойная зрелость (2079–2098)` · `Эпилог и наследие`

---

### 3.5 Stage 3 — Paragraph Stitching, Prose Variation Pools & Determinism

1. **Isolated Deterministic Seeding (`internal/kernel/rng.go:34-46`)**:
   - Each chapter instantiates `rng := kernel.SplitRNG(ws.Seed, "chronicle:chapter", actorID, ch.StartTick)`.
   - Zero calls to `ws.RNG`; reading or exporting the memoir in EN or RU never perturbs simulation determinism.
   - Variant selection uses a per-chapter **no-immediate-repeat draw**: if pool size `N >= 2`, skip `lastVariantIdx[beatKey]` so back-to-back sentences never echo.
2. **Prose Variation Pools (`packs/modern-2026/locale/chronicle_{en,ru}.yaml`)**:
   - Loaded into `LoadedBundle.Catalog` alongside `en.yaml`/`ru.yaml` (validated by `packcheck`, excluded from `SimPackHash`).
   - Each beat key defines `3–5` curated literary variants (`chron.book.<key>.v0` .. `.v3`), authored with full morphology directives:
     ```yaml
     chron.book.born.v0:
       text: "{{.SeasonYear}} {{prep:в:.City:pre}} {{g:родился|родилась|появились на свет}} {{.Actor}}."
     chron.book.born.v1:
       text: "История {{.Actor:gen}} началась {{.SeasonYear}} {{prep:в:.City:pre}}, в {{.Background:pre}}."
     chron.book.graduated_secondary.v0:
       text: "{{.SeasonYear}} {{.ActorRef}} {{g:окончил|окончила|окончили}} среднюю школу {{prep:в:.City:pre}}, открыв дорогу во взрослую жизнь."
     chron.book.married.v0:
       text: "{{.SeasonYear}} {{.ActorRef}} {{g:вступил|вступила|вступили}} в брак {{prep:с:.Target:ins}}, создав собственную семью."
     chron.book.business_started.v0:
       text: "Решившись на самостоятельный путь, {{.ActorRef}} {{g:основал|основала|основали}} дело «{{.Business}}» {{prep:в:.City:pre}}."
     chron.book.hired.v0:
       text: "{{.SeasonYear}} {{.ActorRef}} {{g:вышел|вышла|вышли}} на работу {{.Role:ins}}."
     chron.book.death.v0:
       text: "{{.SeasonYear}}, в возрасте {{.Age}} {{pl:Age:года|лет|лет}}, жизненный путь {{.Actor:gen}} завершился {{prep:в:.City:pre}} ({{.DeathCause}})."
     ```
3. **Subject Reference Alternation (`ActorRef` Anti-Repetition)**:
   - Sentence 1 of a chapter uses `FullName` (`Анна Соколова`), Sentence 2 uses `Pronoun` (`она`), Sentence 3 uses `FirstName` (`Анна`) or omits redundant subject in Russian coordinated clauses, resetting on paragraph break or after mentioning another named person (`Target`, `Child`) to eliminate pronoun ambiguity!
4. **Localized Calendar & Seasonal Anchors**:
   - Replace raw `"2026-04 (Q2)"` (`clock.go:108`) in literary prose with localized seasonal/monthly anchors derived from `Clock.SubUnit(tick)`:
     - `12, 1, 2` -> `Зимой 2026 года` / `In the winter of 2026`
     - `3, 4, 5` -> `Весной 2026 года` / `In the spring of 2026`
     - `6, 7, 8` -> `Летом 2026 года` / `In the summer of 2026`
     - `9, 10, 11` -> `Осенью 2026 года` / `In the autumn of 2026`
   - Compact Log keeps terse `2026-04 (2 кв.)` (RU) / `2026-04 (Q2)` (EN) via a locale-aware `FormatClock(clock, tick, lang)` helper.
5. **Paragraph Stitching Rules (`2–4` sentences per paragraph)**:
   - Beats within `<= 24` months sharing a cluster (`education`, `career`, `business`, `family`, `crisis`) stitch into a single paragraph separated by temporal/contrastive connectors:
     - `Δticks == 0`: `"В то же время..."` / `"At the same time..."`
     - `1 <= Δticks <= 6`: `"Несколько месяцев спустя..."` / `"Months later..."`
     - `7 <= Δticks <= 18`: `"В следующем году..."` / `"The following year..."`
     - `Tone` inversion (`good <-> bad`): `"Однако..."` / `"Yet..."`, `"Тем не менее..."` / `"Even so..."`
   - **Quiet-Years Bridge (`Δticks >= 30` with no Tier 2/3 beat):** Samples `JournalHistory` (`modern.JournalPoint` at `t1` and `t2`) to synthesize a 1-sentence bridge describing real trajectory change (net worth growth/drawdown, education gain, or calm recovery) so multi-year plateaus feel alive rather than abruptly jumping dates.
   - **Epilogue & Legacy Generator:** Synthesizes lifespan, geographic arc (`родилась в Берлине и провела последние годы в Токио`), career/business legacy, family/children, wealth peak vs final net worth, cause of death or voluntary retirement reflection, and dynastic heir handoff (if `PassToHeir` occurred).

---

### 3.6 Stage 4 — TUI Dual-Mode Toggle & Markdown Export (`Save Biography`)

#### TUI Integration (Compliant with `docs/design/VISUAL_GUIDELINES.md`)

1. **Inline Dual-Mode Toggle on View 1 (`[1] Life` — `internal/tui/desk.go:208-336`)**:
   - Add `ChronicleBookMode bool` and `BookChapterIdx int` / `BookScroll int` to `tui.Model` (`internal/tui/model.go:144-193`).
   - Life Story panel header renders a clickable mode pill beside `[Graph · J]`:
     - Wide (`>=100x30`): `Life Story   [Log | Book · B] [Progress Graph · J]` (RU: `История жизни   [Лента | Книга · B] [График жизни · J]`)
     - Compact (`80x24`): `[Book · B]` toggles inline between compact log and scrollable chapter prose.
   - Keybinding: `[B]` (Cyrillic `[И]` via `keymap.go:14`) on `viewLife` (`model.go:943-971`, currently unbound on `viewLife` — zero collision).
   - **Chronicle Log (Compact):** Default during active 2x/4x play; reverse-chronological scannable entries with tone markers (`▲`/`▼`) and exact `YYYY-MM` dates.
   - **Life Memoir (Book View):** Chronological chaptered prose with clean typographic chapter headers (`Theme.PanelTitle` + subtle horizontal `─` rule, never nested borders per `VISUAL_GUIDELINES.md:9-11`), wrapped with `WrapText` / `ansi.StringWidth`, scrollable via mouse wheel or `↑/↓`, with `[←/→]` jumping between chapters.
2. **Full-Screen Life Memoir Reader & End-of-Life Integration**:
   - Accessible anytime via Command Palette (`/` -> `"Open Life Memoir"` / `"Открыть книгу жизни"`), from the End-of-Life screen (`internal/tui/endscreen.go`), and as a `[Memoir | Dossier]` view toggle (`[Tab]`) inside `RenderLifeReviewModal` (`internal/tui/diff.go:297-354`).
   - **Wide layout (`>=100x30`)**: Left 28% Table of Contents column (clickable chapter list with year ranges) + right 72% literary reader pane; strictly 1 outer `ModalBox` border + clean vertical gutter (no nested boxes).
   - **Compact layout (`80x24`)**: Single-column reader with top chapter switcher bar `[← Ch II / V →]`.
3. **Save Biography (`[S]` / Russian `[Ы]` inside Memoir/Review Modal & Command Palette)**:
   - Writes deterministic UTF-8 Markdown atomically (`os.WriteFile` to `.tmp` + `os.Rename`, matching `worlddata.go:252`):
     - Default directory: `<XDG_DATA_HOME>/worldline/biographies/` (fallback `~/.local/share/worldline/biographies/`).
     - Filename: `<rune_safe_slug>_seed<Seed>_<lang>.md` (UTF-8 rune-safe truncation <= 120 bytes per Btrfs filename safety).
     - Toast confirmation in `m.StatusMsg`: `Biography saved: ~/.local/share/worldline/biographies/anna_sokolova_seed42_ru.md`.
   - CLI support in `cmd/worldline/main.go`: add `--export-bio <path>` flag for headless playthrough biography generation (`cmd/playthrough` integration).
   - Wire DTO (`internal/sim/wire/dto.go`): add `LifeBookDTO` mirroring `chronicle.LifeBook` so future Web/Godot clients render the identical chaptered memoir without duplicating prose logic.

#### Exported Markdown Structure (`Save Biography`)

```markdown
# Жизнь Анны Соколовой

> *Берлин — Токио · 2026–2104 (78 лет) · Сид #42*

## Содержание
- [Глава I. Детство в Берлине (2026–2044)](#глава-i-детство-в-берлине-20262044)
- [Глава II. Университет и первые шаги (2044–2049)](#глава-ii-университет-и-первые-шаги-20442049)
- [Глава III. Годы предпринимательства в Токио (2050–2064)](#глава-iii-годы-предпринимательства-в-токио-20502064)
- [Эпилог и наследие](#эпилог-и-наследие)
- [Приложение: Досье и показатели жизни](#приложение-досье-и-показатели-жизни)

---

## Глава I. Детство в Берлине (2026–2044)

Зимой 2026 года в Берлине родилась Анна Соколова, выросшая в семье среднего достатка. В девять лет проявилась её природная черта — быстрая обучаемость.

Осенью 2032 года Анна поступила в школу в Берлине, а через шесть лет перешла в среднюю школу на физмат-профиль. Весной 2044 года она с отличием сдала выпускные экзамены и окончила школу, открыв дорогу во взрослую жизнь.

---

## Эпилог и наследие

Осенью 2104 года, в возрасте 78 лет, жизненный путь Анны Соколовой завершился в Токио по естественным причинам в преклонном возрасте. Наследие и накопленный капитал ($2.45M) перешли её дочери Кларе Вебер.
```

---

## 4. Phased Implementation & Verification Roadmap

| Phase | Target Release | Deliverables | Verification Gate |
| :--- | :---: | :--- | :--- |
| **Phase 1: Gender & Identity Foundation** | `v0.13.1` | `PersonComponent` gender/identity/transition fields; sex-aware `statsdb.GenerateIdentityWithSex` + Slavic feminine surnames/patronymics + gendered `nationalityByISO`; `{{g:...}}` & `{{pl:...}}` DSL in `internal/i18n`; fix all English leakages & missing keys (`modern.delta.reputation`, `modern.delta.bandwidth`, `degree_enrolled`, `campaign_launched`, `PlanDelta` refs, `ExportDossierMarkdown`). | `go test -race -count=5 ./internal/statsdb/... ./internal/i18n/... ./internal/sim/...`; zero English leakage in RU `packcheck`. |
| **Phase 2: Russian 6-Case Morphology Engine** | `v0.18.0` | `internal/i18n/rumorph` (Tier 1 curated tables for 180 countries, 360+ cities, 23 careers + Tier 2 algorithmic fallback + `в/во/на`, `из/с`, `с/со`, `о/об` euphony); `RenderTextRef` -> `RenderContext` metadata bridge; refactor all `ru.yaml` templates from nominative/parenthetical workarounds to natural 6-case Russian; `packcheck` extended DSL + Full-Earth matrix lint. | `TestRussianMorphologyMatrix` across all 180 countries, 1,080 cities, 23 careers, 3 genders, and all RU plural forms; `SimPackHash` invariance test passes. |
| **Phase 3: Book-Style Life Chronicle** | `v0.18.1` | Unbounded personal chronicle retention + `ChronicleEntry.ActorID` + `bootstrap.go` `NextChronicleSeq` fix; `internal/chronicle` 4-stage synthesizer + `chronicle_{en,ru}.yaml` prose pools; TUI `[Log | Book · B]` toggle + full-screen Memoir Reader + atomic `Save Biography` Markdown export + `wire.LifeBookDTO`. | Bit-exact determinism test (`TestDeterminism -count=5`); `internal/tui/layout_test.go` across `120x36`/`100x30`/`80x24` × `en`/`ru` × `Log`/`Book`; `make shots` visual inspection. |
