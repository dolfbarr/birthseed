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
   - Ends in `-о`, `-е`, `-э`, `-и`, `-у`, `-ю`, `-ё` (except native Russian neuter nouns/surnames not in foreign proper-noun clas
<truncated 35521 bytes>

NOTE: The output was truncated because it was too long. Use a more targeted query or a smaller range to get the information you need.
