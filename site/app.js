(function () {
  'use strict';

  var DEFAULT_TAG = 'v2.5.0';
  var REPO_API = 'https://api.github.com/repos/dolfbarr/birthseed/releases/latest';
  var RELEASES_PAGE = 'https://github.com/dolfbarr/birthseed/releases';
  var SHA_CMD = 'sha256sum -c SHA256SUMS.txt --ignore-missing';

  var SHOTS = {
    desktop_en: {
      src: './assets/shots/desktop_obsidian_en.png',
      alt: 'Birthseed embedded 1440x900 Desktop Companion GUI in Obsidian Dark theme',
      captionEn: 'Desktop Companion GUI (1440x900, EN) · Embedded zero-CGO workstation with Literary Life Book, SVG charts & live WebSocket telemetry.',
      captionRu: 'Десктопный клиент GUI (1440x900, EN) · Встроенный интерфейс с Книгой жизни, SVG-графиками и WebSocket-телеметрией.',
      meta: 'SHOT: desktop_obsidian_en.png · 1440x900'
    },
    desktop_light: {
      src: './assets/shots/desktop_light_en.png',
      alt: 'Birthseed embedded 1440x900 Desktop Companion GUI in Light Editorial theme',
      captionEn: 'Desktop Companion GUI — Light Editorial (1440x900, EN) · High-contrast daylight layout & live markets panel.',
      captionRu: 'Десктопный клиент — Светлая тема (1440x900, EN) · Контрастная дневная палитра и панель рынков.',
      meta: 'SHOT: desktop_light_en.png · 1440x900'
    },
    desktop_okabe: {
      src: './assets/shots/desktop_okabe_ito_en.png',
      alt: 'Birthseed embedded 1440x900 Desktop Companion GUI in Okabe-Ito colorblind-safe theme',
      captionEn: 'Desktop Companion GUI — Okabe-Ito (1440x900, EN) · Colorblind-safe semantic status & world map indicators.',
      captionRu: 'Десктопный клиент — Окабэ–Ито (1440x900, EN) · Цветобезопасная палитра для графиков и карты мира.',
      meta: 'SHOT: desktop_okabe_ito_en.png · 1440x900'
    },
    desktop_ru: {
      src: './assets/shots/desktop_obsidian_ru.png',
      alt: 'Birthseed embedded 1440x900 Desktop Companion GUI in Russian Cyrillic localization',
      captionEn: 'Desktop Companion GUI — Russian (1440x900, RU) · Live bilingual switch with morphologically inflected Russian prose.',
      captionRu: 'Десктопный клиент — Русский (1440x900, RU) · Мгновенное переключение языка и склоняемая русская проза.',
      meta: 'SHOT: desktop_obsidian_ru.png · 1440x900'
    },
    desk_en: {
      src: './assets/shots/desk_en.png',
      alt: 'Birthseed 3-Pane Life Desk TUI with Inspect Drawer in Obsidian Dark theme',
      captionEn: 'Terminal TUI — Life Desk (120x36, EN) · About You, Life Story chronicle & contextual Inspect Drawer [i].',
      captionRu: 'Терминальный TUI — Главный экран (120x36, EN) · Профиль, хроника жизни и контекстный инспектор [i].',
      meta: 'SHOT: desk_en.png · 1236x820'
    },
    markets: {
      src: './assets/shots/markets.png',
      alt: 'Birthseed Pro Markets TUI view showing equities, sparklines, sovereign bonds and selected asset footer',
      captionEn: 'Terminal TUI — Pro Markets (120x36, EN) · Equities, 24m sparklines, bonds, CDs, VC/PE & pinned asset summary.',
      captionRu: 'Терминальный TUI — Про-рынки (120x36, EN) · Акции, спарклайны, облигации, депозиты и сводка по активу.',
      meta: 'SHOT: markets.png · 1236x820'
    },
    vital: {
      src: './assets/shots/vital_inspector.png',
      alt: 'Birthseed [W] Vital and Status Causality Inspector showing 4-column summary and drivers',
      captionEn: 'Terminal TUI — Vital Inspector [W] (120x36, EN) · Bio-age, Stress equilibrium (55/78/95), BW & drivers.',
      captionRu: 'Терминальный TUI — Инспектор здоровья [W] (120x36, EN) · Биовозраст, равновесие стресса (55/78/95) и нагрузка.',
      meta: 'SHOT: vital_inspector.png · 1236x820'
    },
    desk_ru: {
      src: './assets/shots/desk_ru.png',
      alt: 'Birthseed full Russian Cyrillic TUI interface showing inflected Chronicle and localized HUD',
      captionEn: 'Terminal TUI — Russian Localization (120x36, RU) · Full Cyrillic HUD, declensions & morphology-aware Chronicle.',
      captionRu: 'Терминальный TUI — Русская локализация (120x36, RU) · Полная кириллица, склонения ролей и хроника.',
      meta: 'SHOT: desk_ru.png · 1236x820'
    }
  };

  var TARGETS = [
    { key: 'linux-amd64', os: 'linux', arch: 'amd64', label: 'Linux', ext: '.tar.gz' },
    { key: 'linux-arm64', os: 'linux', arch: 'arm64', label: 'Linux', ext: '.tar.gz' },
    { key: 'darwin-arm64', os: 'darwin', arch: 'arm64', label: 'macOS', ext: '.tar.gz' },
    { key: 'darwin-amd64', os: 'darwin', arch: 'amd64', label: 'macOS', ext: '.tar.gz' },
    { key: 'windows-amd64', os: 'windows', arch: 'amd64', label: 'Windows', ext: '.zip' },
    { key: 'windows-arm64', os: 'windows', arch: 'arm64', label: 'Windows', ext: '.zip' }
  ];

  var I18N = {
    en: {
      'nav.overview': '[Overview]',
      'nav.showcase': '[Showcase]',
      'nav.downloads': '[Downloads]',
      'nav.downloadCta': '[ ↓ Downloads ]',
      'nav.roadmap': '[Roadmap]',
      'nav.cli': '[CLI]',
      'nav.privacy': '[Privacy]',
      'nav.menu': '[≡ Menu]',
      'nav.back': '[ ← Back to Portal ]',
      'hero.eyebrow': 'OFFLINE · DETERMINISTIC · TUI + DESKTOP GUI + MOD SDK',
      'hero.title': 'One Seed. 186 Countries. Every Month Accounted For.',
      'hero.lead': 'Simulate an entire human lifespan from Age 0 through multi-generation dynasty succession in either a 120x36 Terminal TUI or the embedded 1440x900 Desktop Companion GUI (--web). Powered by a double-entry Stock-Flow-Consistent (SFC) monthly economy, Mod Pack SDK, JSON-RPC/WebSocket server, and branching SQLite timelines.',
      'chip.ui': '[TUI + Desktop GUI --web]',
      'chip.countries': '[186 Countries · 1,116 Cities]',
      'chip.careers': '[175+ Careers · 10 Scenarios]',
      'chip.sdk': '[Mod SDK + JSON-RPC/WS]',
      'cta.downloadLatest': '[ ↓ Download Latest ]',
      'cta.playDemo': '[ ▶ Play 10-Year Browser Demo ]',
      'cta.inspectTui': '[Inspect GUI & TUI Showcase]',
      'tbl.os': 'OS',
      'tbl.arch': 'Arch',
      'tbl.artifact': 'Artifact',
      'tbl.size': 'Size',
      'dl.checksums': '[SHA256SUMS.txt]',
      'dl.copySha': '[Copy SHA256]',
      'dl.copiedSha': '[Copied]',
      'dl.meta': 'Zero outbound telemetry · Pure Go static binary · Cosign signed',
      'dl.allReleases': '[All GitHub Releases]',
      's1.title': '[01] Live Desktop GUI & TUI Showcase',
      's1.spec': '1440x900 DESKTOP COMPANION (--web) · 120x36 BUBBLETEA TUI',
      'tab.desktopEn': '[Desktop GUI Obsidian]',
      'tab.desktopLight': '[Desktop Light]',
      'tab.desktopOkabe': '[Desktop Okabe-Ito]',
      'tab.desktopRu': '[Desktop RU]',
      'tab.deskEn': '[TUI Life Desk]',
      'tab.markets': '[TUI Pro Markets]',
      'tab.vital': '[TUI Vital W]',
      'tab.ru': '[TUI RU Cyrillic]',
      's1.railLead': '┃ Dual-Interface Architecture:',
      's1.railBody': 'One static Go binary runs either the 120x36 Bubble Tea TUI, the embedded 1440x900 Desktop Companion GUI (--web), or a headless JSON-RPC 2.0 / WebSocket / Stdio server (--serve) backed by deterministic WAL SQLite timelines.',
      's2.title': '[02] Simulation Platform Architecture',
      'c1.title': '1. 186 Countries & 1,116 Cities',
      'c1.body': 'Macroeconomic baselines, tax & visa regimes, purchasing power parity, regulated medicine/law ladders, and geopolitical shocks weighted by UN WPP 2024 births.',
      'c2.title': '2. 1-Month SFC Economy & Endgame',
      'c2.body': 'Strict 128-bit double-entry Stock-Flow-Consistent accounting spanning salaries, progressive markets, post-IPO corporations, 2/20 Family Offices, HELOC/SBLOC, and estate waterfalls.',
      'c3.title': '3. Embedded Desktop GUI + TUI',
      'c3.body': 'Launch straight into the 120x36 Bubble Tea terminal or pass --web for the embedded 1440x900 workstation with Literary Life Book prose, SVG charts, and timeline branching.',
      'c4.title': '4. Scenarios, Planners & Secrets',
      'c4.body': '4 curated medal scenarios, Adult Quick-Starts, Ironman permadeath, Legacy Hall of Fame, 3 read-only Decision Planners (Visa/City/FIRE), and covert secrets & fog-of-war.',
      'c5.title': '5. Mod Pack SDK & Multi-Era Kernel',
      'c5.body': 'Sandboxed (--pack-dir via os.OpenRoot) YAML mod, locale, and multi-era total-conversion packs validated via birthseed packcheck, plus MIT-licensed TypeScript JSON-RPC wire contracts.',
      'c6.title': '6. Clean-Room Open Data & Accessibility',
      'c6.body': 'Compiled from verified commercial-safe open datasets. Ships with Okabe-Ito colorblind-safe palettes, WCAG AAA contrast polarity, full NO_COLOR compliance, --ascii drawing, and EN/RU morphology.',
      's3.title': '[03] Quick-Start & CLI Reference',
      'cli.colFlag': 'Flag / Subcommand',
      'cli.colValues': 'Values',
      'cli.colDesc': 'Description',
      'cli.web': 'Launch embedded 1440x900 Desktop Companion GUI on loopback 127.0.0.1',
      'cli.serve': 'Start headless JSON-RPC 2.0 / WebSocket / Stdio simulation server',
      'cli.pack': 'Validate or load external mod, locale, and multi-era scenario packs',
      'cli.scenario': 'Launch curated medal scenario or adult quick-start (--ironman supported)',
      'cli.lang': 'Set UI & Life Book language, live FX display currency, and units',
      'cli.theme': 'Select polarity, colorblind palette, --no-mouse, or --ascii mode',
      'cli.dataDir': 'Custom SQLite dir, stateless mode, or headless biography export (--licenses)',
      's4.title': '[04] Roadmap (v1.0.0 -> v2.5.0)',
      'rm.colRelease': 'Release',
      'rm.colStatus': 'Status',
      'rm.colMilestone': 'Milestone',
      'rm.colScope': 'Scope & Deliverables',
      'rm.shipped': '[SHIPPED]',
      'rm.planned': '[PLANNED]',
      'rm.m10': 'Global Life & Dynasty Engine',
      'rm.d10': '186 countries, regulated Med/Law (v1.1), predispositions (v1.2), Parenting & Dynasty Saga (v1.3), Business/FO/Geopolitics (v1.4), Secrets (v1.5), Scenarios & Planners (v1.6), YAML SSoT (v1.7).',
      'rm.m20': 'Mod SDK, Wire Server & Desktop GUI',
      'rm.d20': 'Sandboxed Mod Pack SDK, JSON-RPC/WS/Stdio server, Multi-Era WorldRuleset, embedded 1440x900 Desktop Companion GUI (--web) & v2.1.1 P0 integrity fixes.',
      'rm.m212': 'Perf, Persistence & Verification',
      'rm.d212': 'Lazy snapshots, annual entity GC, SQLite v5 HoF indexes, Playwright WebUI E2E, Go fuzz targets, 181-command Plan/Execute parity & v2.0 golden saves.',
      'rm.m220': 'Empirical Balance & Real-World ETL',
      'rm.d220': 'Equity/ETF risk premiums, 4-bracket progressive PIT, passive-income tax parity, GeoNames 1,116-city overhaul, UN WPP 2024/OWID/WDI/IMF re-ingestion & Schema v3 wiring.',
      'rm.m230': 'WebUI Parity, Multi-Era & Depth',
      'rm.d230': 'Hybrid schema-driven WebUI parity, full telemetry & percentiles, multi-era/locale wiring, Childhood/Retirement/Proxy-Fight loops, +50 storylets & +6 scenarios.',
      'rm.m250': 'Shared Seeds & WASM Browser Demo',
      'rm.d250': 'Deterministic Weekly Challenge Seed Codes, cryptographic command-log replay verifier & zero-install stateless 10-year js/wasm browser demo.',
      'footer.copy': '© 2026 Birthseed · Dolf Barr. Deterministic Pure-Go Simulation Engine.',
      'footer.disclaimer': 'Source-Available License (LICENSE / EULA.txt, MIT Mod Wire SDK) · Fiction & Non-Advice Disclaimer: Simulation outputs are synthetic and not financial, medical, or legal advice.',
      'footer.privacy': 'Privacy Policy',
      'footer.license': 'Source License',
      'footer.notices': 'Third-Party Notices',
      'priv.badge': '[v2.1+ Clean-Room · Zero Outbound Telemetry]',
      'priv.title': 'Privacy Policy — Birthseed (Offline Desktop & Terminal Application)',
      'priv.meta': 'EFFECTIVE_DATE: 2026-12-21  |  ENGINE: Pure-Go Deterministic Binary  |  OUTBOUND_NET: NONE (OPT-IN LOOPBACK 127.0.0.1)',
      'priv.s1.title': '01. Strict Offline Execution, Opt-In Loopback & Zero Telemetry',
      'priv.s1.body': 'Birthseed is engineered as a local-first, deterministic simulation binary (cmd/birthseed). Once downloaded and verified, both the terminal TUI and the opt-in Desktop Companion GUI (--web) operate strictly locally without requiring an internet connection or user account.',
      'priv.s1.calloutTitle': '┃ ZERO_OUTBOUND_TELEMETRY_GUARANTEE',
      'priv.s1.calloutBody': 'The compiled Birthseed runtime collects zero telemetry, zero analytics, zero crash dumps, and zero personal identifiers, and makes zero outbound network connections. When explicitly launched with --web or --serve http|ws, the local server binds strictly to loopback 127.0.0.1 by default (--allow-remote requires an explicit --auth-token). External mod packs (--pack-dir) are read strictly inside an os.OpenRoot filesystem jail.',
      'priv.s2.title': '02. Local Files Stored on Your Device',
      'priv.s2.body': 'Configuration, save timelines, and voluntary exports stay strictly on your local filesystem inside standard XDG directories (0750 directories, 0600 files). Pass --no-config --data-dir=off --log-file=off to run statelessly with zero disk writes.',
      'priv.tbl.purpose': 'PURPOSE',
      'priv.tbl.retention': 'RETENTION',
      'priv.row1.purpose': 'User settings, UI locale, theme polarity, colorblind mode, and Auto-Invest rules (0600).',
      'priv.row1.ret': 'Persistent until deleted',
      'priv.row2.purpose': 'Local SQLite WAL database storing world seeds, Hall of Fame, and branched timeline keyframes (TRUNCATE on exit).',
      'priv.row2.ret': 'Persistent until deleted',
      'priv.row3.purpose': 'Legacy pre-v1.0.5 paths mounted strictly read-only on first launch for non-destructive migration.',
      'priv.row3.ret': 'Read-only; never modified',
      'priv.row4.purpose': 'Voluntary Markdown memoir ([S]) and life dossier exports created only on explicit command.',
      'priv.row4.ret': 'User-initiated only',
      'priv.s3.title': '03. Log & Cloud Sync Exclusion Contract',
      'priv.s3.body': 'During runtime, Birthseed can write a local debug run log truncated on each launch (--log-file=off or [F2] Settings disables logging).',
      'priv.s3.calloutTitle': '┃ CLOUD_SYNC_EXCLUSION: logs/latest.log',
      'priv.s3.calloutBody': 'Runtime log ~/.local/share/birthseed/logs/latest.log contains local OS filesystem paths and session traces. Storefront and OS cloud-sync profiles must sync only state/timelines.sqlite and config.yaml while strictly excluding logs/latest.log and transient -wal/-shm sidecars.',
      'priv.s4.title': '04. Clean-Room Open-Data Attributions',
      'priv.s4.body': 'Statistical baseline tables are compiled from clean-room, commercial-safe open datasets (Public Domain, CC0, CC BY 3.0 IGO, CC BY 4.0) with zero scraped personal data. Print the full offline bundled license and attribution manifest anytime:',
      'priv.s5.title': '05. Website Hosting & Contact',
      'priv.s5.body': 'This release portal is a static site hosted on GitHub Pages. It sets zero cookies, loads zero external CDN fonts or stylesheets, and runs zero analytics scripts.',
      'priv.s5.item1': 'Optional UI Preferences: The portal may store birthseed_lang (en/ru) and birthseed_theme (dark/light) in browser localStorage strictly to keep your toggle choice across visits.',
      'priv.s5.item2': 'Download Portal API: index.html performs one read-only GET request to https://api.github.com/repos/dolfbarr/birthseed/releases/latest to resolve live release archives and byte sizes.',
      'priv.contact.title': 'REPOSITORY & ISSUE TRACKER',
      'priv.contact.desc': 'Questions or privacy inquiries may be filed directly via the public GitHub issue tracker or repository PRIVACY.md.',
      'priv.contact.btn': '[ Open Issue Tracker ]',
      'notfound.badge': '[EXIT CODE 404 · UNKNOWN ROUTE]',
      'notfound.title': 'Route not found on this portal',
      'notfound.body': 'The requested path does not exist in this static Birthseed release portal. Return to the main download portal or open the offline Privacy Policy.',
      'notfound.portal': '[Return to Portal]',
      'notfound.privacy': '[Privacy Policy]'
    },
    ru: {
      'nav.overview': '[Обзор]',
      'nav.showcase': '[Интерфейс]',
      'nav.downloads': '[Скачать]',
      'nav.downloadCta': '[ ↓ Скачать ]',
      'nav.roadmap': '[План]',
      'nav.cli': '[CLI]',
      'nav.privacy': '[Приватность]',
      'nav.menu': '[≡ Меню]',
      'nav.back': '[ ← На портал ]',
      'hero.eyebrow': 'ОФФЛАЙН · ДЕТЕРМИНИРОВАННЫЙ · TUI + DESKTOP GUI + MOD SDK',
      'hero.title': 'Один сид. 186 стран. Учтён каждый месяц.',
      'hero.lead': 'Пройдите полный жизненный цикл с 0 лет до смены поколений династии в терминальном TUI (120x36) или встроенном Desktop Companion GUI (1440x900, --web). Двойная запись в SFC-экономике, Mod Pack SDK, сервер JSON-RPC/WebSocket и ветвящиеся таймлайны в SQLite.',
      'chip.ui': '[TUI + Desktop GUI --web]',
      'chip.countries': '[186 стран · 1 116 городов]',
      'chip.careers': '[175+ профессий · 10 сценариев]',
      'chip.sdk': '[Mod SDK + JSON-RPC/WS]',
      'cta.downloadLatest': '[ ↓ Скачать релиз ]',
      'cta.playDemo': '[ ▶ Играть в демо в браузере (10 лет) ]',
      'cta.inspectTui': '[Смотреть GUI и TUI]',
      'tbl.os': 'ОС',
      'tbl.arch': 'Арх.',
      'tbl.artifact': 'Архив',
      'tbl.size': 'Размер',
      'dl.checksums': '[SHA256SUMS.txt]',
      'dl.copySha': '[Копировать SHA256]',
      'dl.copiedSha': '[Скопировано]',
      'dl.meta': 'Ноль телеметрии · Статический Go-бинарник · Подпись Cosign',
      'dl.allReleases': '[Все релизы GitHub]',
      's1.title': '[01] Галерея Desktop GUI и TUI',
      's1.spec': '1440x900 DESKTOP COMPANION (--web) · 120x36 BUBBLETEA TUI',
      'tab.desktopEn': '[Desktop Obsidian]',
      'tab.desktopLight': '[Desktop Светлая]',
      'tab.desktopOkabe': '[Desktop Окабэ–Ито]',
      'tab.desktopRu': '[Desktop RU]',
      'tab.deskEn': '[TUI Главный]',
      'tab.markets': '[TUI Рынки]',
      'tab.vital': '[TUI Инспектор W]',
      'tab.ru': '[TUI Кириллица RU]',
      's1.railLead': '┃ Двойная архитектура интерфейса:',
      's1.railBody': 'Один статический Go-бинарник запускает терминальный TUI (120x36), встроенный Desktop Companion GUI (1440x900, --web) или headless JSON-RPC 2.0 / WebSocket / Stdio сервер (--serve) поверх детерминированных таймлайнов SQLite WAL.',
      's2.title': '[02] Архитектура платформы',
      'c1.title': '1. 186 стран и 1 116 городов',
      'c1.body': 'Макропоказатели, налоги и визы, ППС, регулируемые треки медицины и права, а также геополитические шоки по демографическим весам ООН (UN WPP 2024).',
      'c2.title': '2. Месячная SFC-экономика и эндгейм',
      'c2.body': 'Строгий 128-битный учёт двойной записи: зарплаты, рынки, пост-IPO компании, Family Office 2/20, HELOC/SBLOC и каскады наследования.',
      'c3.title': '3. Встроенный Desktop GUI + TUI',
      'c3.body': 'Запускайте терминальный Bubble Tea TUI или передайте --web для встроенного 1440x900 интерфейса с Книгой жизни, SVG-графиками и графом таймлайнов.',
      'c4.title': '4. Сценарии, планировщики и секреты',
      'c4.body': '4 сценария с медалями, взрослые быстрые старты, Ironman, Зал славы, 3 read-only планировщика (Визы/Города/FIRE), а также система секретов и контрразведки.',
      'c5.title': '5. Mod Pack SDK и муль эпоха',
      'c5.body': 'Изолированные (--pack-dir через os.OpenRoot) YAML-паки модов, локализаций и сценариев с проверкой birthseed packcheck + MIT-контракты TypeScript wire API.',
      'c6.title': '6. Чистые открытые данные и доступность',
      'c6.body': 'Коммерчески чистые открытые датасеты, палитра Окабэ–Ито, контраст AAA, полная поддержка NO_COLOR, --ascii и морфологически склоняемый русский язык.',
      's3.title': '[03] Быстрый старт и CLI',
      'cli.colFlag': 'Флаг / Команда',
      'cli.colValues': 'Значения',
      'cli.colDesc': 'Назначение',
      'cli.web': 'Запуск встроенного 1440x900 Desktop Companion GUI на 127.0.0.1',
      'cli.serve': 'Запуск headless-сервера JSON-RPC 2.0 / WebSocket / Stdio',
      'cli.pack': 'Проверка или подключение внешних модов, локализаций и сценариев',
      'cli.scenario': 'Запуск сценария с медалями или взрослого старта (поддержка --ironman)',
      'cli.lang': 'Язык интерфейса и Книги жизни, валюта отображения и единицы',
      'cli.theme': 'Полярность темы, цветобезопасная палитра, --no-mouse и --ascii',
      'cli.dataDir': 'Каталог SQLite, режим без записи на диск или экспорт биографии (--licenses)',
      's4.title': '[04] Дорожная карта (v1.0.0 -> v2.5.0)',
      'rm.colRelease': 'Релиз',
      'rm.colStatus': 'Статус',
      'rm.colMilestone': 'Веха',
      'rm.colScope': 'Состав и результаты',
      'rm.shipped': '[ВЫПУЩЕНО]',
      'rm.planned': '[В ПЛАНЕ]',
      'rm.m10': 'Глобальный движок жизни и династий',
      'rm.d10': '186 стран, медицина и право (v1.1), склонности (v1.2), семья и династии (v1.3), пост-IPO/FO/геополитика (v1.4), секреты (v1.5), сценарии и планировщики (v1.6), YAML SSoT (v1.7).',
      'rm.m20': 'Mod SDK, Wire-сервер и Desktop GUI',
      'rm.d20': 'Изолированный Mod Pack SDK, JSON-RPC/WS/Stdio сервер, мульти-эпоха WorldRuleset, встроенный 1440x900 Desktop GUI (--web) и P0-фиксы v2.1.1.',
      'rm.m212': 'Производительность и верификация',
      'rm.d212': 'Ленивые снапшоты, годовой GC сущностей, SQLite v5 индексы, Playwright E2E, Go-фаззинг, паритет 181 команды и эталоны v2.0.',
      'rm.m220': 'Эмпирический баланс и ETL данных',
      'rm.d220': 'Премии за риск ETF/акций, 4-ступенчатый прогрессивный НДФЛ, налоги на пассивный доход, GeoNames 1 116 городов, UN WPP 2024/OWID/WDI/IMF и подключение Schema v3.',
      'rm.m230': 'Паритет WebUI, эпохи и глубина',
      'rm.d230': 'Гибридный паритет WebUI, полная телеметрия и перцентили, подключение локалей/эпох, механики детства/пенсии/борьбы за совет, +50 ивентов и +6 сценариев.',
      'rm.m250': 'Общие сиды и WASM-демо в браузере',
      'rm.d250': 'Еженедельные коды челленджей, криптографическая проверка реплеев по command_log и автономное 10-летнее js/wasm демо прямо в браузере.',
      'footer.copy': '© 2026 Birthseed · Dolf Barr. Детерминированный движок симуляции на Go.',
      'footer.disclaimer': 'Source-Available лицензия (LICENSE / EULA.txt, MIT Mod Wire SDK) · Вымысел: результаты симуляции не являются финансовым, медицинским или юридическим советом.',
      'footer.privacy': 'Политика приватности',
      'footer.license': 'Лицензия кода',
      'footer.notices': 'Атрибуции',
      'priv.badge': '[v2.1+ Clean-Room · Без исходящей телеметрии]',
      'priv.title': 'Политика приватности — Birthseed (Оффлайн-приложение для терминала и десктопа)',
      'priv.meta': 'ДАТА: 2026-12-21  |  ДВИЖОК: Детерминированный Go-бинарник  |  ИСХОДЯЩАЯ СЕТЬ: ОТСУТСТВУЕТ (ЛОКАЛЬНЫЙ 127.0.0.1 ПО ЗАПРОСУ)',
      'priv.s1.title': '01. Локальное выполнение, опциональный loopback и ноль телеметрии',
      'priv.s1.body': 'Birthseed спроектирован как автономный оффлайн-бинарник (cmd/birthseed). После загрузки и проверки терминальный TUI и опциональный Desktop Companion GUI (--web) работают полностью локально без доступа в интернет и учётных записей.',
      'priv.s1.calloutTitle': '┃ ГАРАНТИЯ ZERO_OUTBOUND_TELEMETRY',
      'priv.s1.calloutBody': 'Бинарник Birthseed не собирает телеметрию, аналитику, дампы сбоев и идентификаторы и не открывает исходящих сетевых соединений. При явном запуске --web или --serve http|ws локальный сервер слушает строго 127.0.0.1 (--allow-remote требует явный --auth-token). Внешние мод-паки (--pack-dir) читаются строго внутри песочницы os.OpenRoot.',
      'priv.s2.title': '02. Локальные файлы на вашем устройстве',
      'priv.s2.body': 'Настройки, сохранения и добровольные экспорты хранятся только локально в каталогах XDG (права 0750 для папок, 0600 для файлов). Флаги --no-config --data-dir=off --log-file=off полностью отключают запись на диск.',
      'priv.tbl.purpose': 'НАЗНАЧЕНИЕ',
      'priv.tbl.retention': 'ХРАНЕНИЕ',
      'priv.row1.purpose': 'Пользовательские настройки, язык, тема, палитра и правила авто-инвестирования (0600).',
      'priv.row1.ret': 'До удаления пользователем',
      'priv.row2.purpose': 'Локальная база SQLite WAL с сидами миров, Залом славы и ветвлениями таймлайнов (TRUNCATE при выходе).',
      'priv.row2.ret': 'До удаления пользователем',
      'priv.row3.purpose': 'Устаревшие каталоги pre-v1.0.5; открываются строго на чтение для безопасной миграции.',
      'priv.row3.ret': 'Только чтение',
      'priv.row4.purpose': 'Добровольные экспорты мемуаров ([S]) и досье жизни в Markdown по команде пользователя.',
      'priv.row4.ret': 'По запросу пользователя',
      'priv.s3.title': '03. Контракт логов и исключения облачной синхронизации',
      'priv.s3.body': 'Во время работы приложение ведёт локальный журнал запуска, очищаемый при старте (отключается через --log-file=off или в [F2] Настройках).',
      'priv.s3.calloutTitle': '┃ ИСКЛЮЧЕНИЕ ОБЛАКА: logs/latest.log',
      'priv.s3.calloutBody': 'Файл ~/.local/share/birthseed/logs/latest.log содержит локальные пути ОС и трассировку сеанса. Профили облачных сохранений должны синхронизировать только state/timelines.sqlite и config.yaml, строго исключая logs/latest.log и временные -wal/-shm файлы.',
      'priv.s4.title': '04. Открытые коммерчески чистые датасеты',
      'priv.s4.body': 'Демографические и макроэкономические таблицы собраны исключительно из коммерчески совместимых открытых наборов данных (Public Domain, CC0, CC BY 3.0 IGO, CC BY 4.0) без персональных данных. Вывести полный офлайн-реестр атрибуций:',
      'priv.s5.title': '05. Хостинг веб-портала и обратная связь',
      'priv.s5.body': 'Портал размещён как статический сайт на GitHub Pages, не устанавливает cookie, не грузит внешние шрифты/CDN-скрипты и не запускает стороннюю аналитику.',
      'priv.s5.item1': 'Необязательные настройки UI: сайт может сохранять birthseed_lang (en/ru) и birthseed_theme (dark/light) только в localStorage браузера.',
      'priv.s5.item2': 'API релизов: главная страница выполняет один read-only GET-запрос к GitHub Releases API для подстановки актуальных архивов и размеров.',
      'priv.contact.title': 'РЕПОЗИТОРИЙ И ТРЕКЕР ЗАДАЧ',
      'priv.contact.desc': 'Вопросы и обращения по приватности можно направить через публичный GitHub Issue Tracker или сверить с PRIVACY.md в репозитории.',
      'priv.contact.btn': '[ Открыть Issue Tracker ]',
      'notfound.badge': '[КОД 404 · МАРШРУТ НЕ НАЙДЕН]',
      'notfound.title': 'Страница не найдена на портале',
      'notfound.body': 'Запрошенный адрес отсутствует в статическом портале релизов Birthseed. Вернитесь на главную страницу загрузки или откройте политику приватности.',
      'notfound.portal': '[На главную]',
      'notfound.privacy': '[Политика приватности]'
    }
  };

  var state = {
    lang: document.documentElement.lang === 'ru' ? 'ru' : 'en',
    theme: document.documentElement.getAttribute('data-theme') || 'auto',
    os: 'linux',
    arch: 'amd64',
    tag: DEFAULT_TAG,
    assets: {},
    shotKey: 'desktop_en'
  };

  function detectTarget() {
    var ua = (navigator.userAgent || '').toLowerCase();
    var plat = ((navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || ua).toLowerCase();
    var os = 'linux';
    if (plat.indexOf('win') !== -1 || ua.indexOf('windows') !== -1) {
      os = 'windows';
    } else if (plat.indexOf('mac') !== -1 || ua.indexOf('mac os') !== -1) {
      os = 'darwin';
    }
    // Modern macOS browsers freeze UA as Intel Mac OS X on Apple Silicon; default darwin to arm64.
    var arch = os === 'darwin' ? 'arm64' : 'amd64';
    if (ua.indexOf('arm64') !== -1 || ua.indexOf('aarch64') !== -1) {
      arch = 'arm64';
    }
    return { os: os, arch: arch };
  }

  function probeHighEntropyArch() {
    if (navigator.userAgentData && typeof navigator.userAgentData.getHighEntropyValues === 'function') {
      navigator.userAgentData.getHighEntropyValues(['architecture']).then(function (vals) {
        if (!vals || !vals.architecture) return;
        var a = String(vals.architecture).toLowerCase();
        if (a.indexOf('arm') !== -1) {
          state.arch = 'arm64';
          updateDownloads();
        } else if (a.indexOf('x86') !== -1) {
          state.arch = 'amd64';
          updateDownloads();
        }
      }).catch(function () {});
    }
  }

  function effectiveTheme() {
    if (state.theme === 'dark' || state.theme === 'light') {
      return state.theme;
    }
    return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }

  function formatBytes(bytes) {
    if (!bytes || typeof bytes !== 'number') {
      return '—';
    }
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  }

  function archiveName(os, arch, tag) {
    var ext = os === 'windows' ? '.zip' : '.tar.gz';
    return 'birthseed_' + tag + '_' + os + '_' + arch + ext;
  }

  function assetUrl(fileName) {
    if (state.assets[fileName] && state.assets[fileName].url) {
      return state.assets[fileName].url;
    }
    return 'https://github.com/dolfbarr/birthseed/releases/download/' + state.tag + '/' + fileName;
  }

  function updateThemeControls() {
    var eff = effectiveTheme();
    var label;
    if (state.lang === 'ru') {
      label = state.theme === 'auto'
        ? '[Тема: Авто (' + (eff === 'dark' ? 'Тёмн.' : 'Светл.') + ')]'
        : '[Тема: ' + (state.theme === 'dark' ? 'Тёмная' : 'Светлая') + ']';
    } else {
      label = state.theme === 'auto'
        ? '[Theme: Auto]'
        : '[Theme: ' + (state.theme === 'dark' ? 'Dark' : 'Light') + ']';
    }
    ['theme-toggle', 'mobile-theme-toggle'].forEach(function (id) {
      var btn = document.getElementById(id);
      if (btn) {
        btn.textContent = label;
      }
    });
  }

  function updateLangControls() {
    var btn = document.getElementById('lang-toggle');
    if (btn) {
      btn.textContent = state.lang === 'ru' ? '[RU | EN]' : '[EN | RU]';
    }
    document.documentElement.lang = state.lang;
    var dict = I18N[state.lang] || I18N.en;
    document.querySelectorAll('[data-i18n]').forEach(function (el) {
      var key = el.getAttribute('data-i18n');
      if (dict[key] !== undefined) {
        el.textContent = dict[key];
      }
    });
  }

  function updateDownloads() {
    var osNames = { linux: 'Linux', darwin: 'macOS', windows: 'Windows' };
    var archLabel = state.arch === 'arm64' ? 'arm64' : 'x86_64 · amd64';
    var detected = document.getElementById('detected-label');
    if (detected) {
      detected.textContent = (state.lang === 'ru' ? 'ОС: ' : 'Detected: ') + osNames[state.os] + ' (' + archLabel + ')';
    }

    var tagEl = document.getElementById('release-tag');
    if (tagEl) {
      tagEl.textContent = state.tag;
    }

    var archToggle = document.getElementById('arch-toggle');
    if (archToggle) {
      archToggle.textContent = '[arch: ' + state.arch + ']';
    }

    document.querySelectorAll('.os-tab').forEach(function (tab) {
      var active = tab.getAttribute('data-os') === state.os;
      tab.classList.toggle('is-active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });

    var primaryName = archiveName(state.os, state.arch, state.tag);
    var primaryUrl = assetUrl(primaryName);
    var primaryBtn = document.getElementById('primary-download');
    if (primaryBtn) {
      primaryBtn.href = primaryUrl;
      primaryBtn.textContent = '[ ↓ ' + (state.lang === 'ru' ? 'Скачать ' : 'Download ') + primaryName + ' ]';
    }

    var shaLink = document.getElementById('sha-file-link');
    if (shaLink) {
      shaLink.href = assetUrl('SHA256SUMS.txt');
    }
    var sigLink = document.getElementById('sigstore-link');
    if (sigLink) {
      sigLink.href = assetUrl('SHA256SUMS.txt.sigstore.json');
    }
    var sbomLink = document.getElementById('sbom-link');
    if (sbomLink) {
      sbomLink.href = assetUrl('birthseed_' + state.tag + '.cdx.json');
    }
    var sdkLink = document.getElementById('sdk-link');
    if (sdkLink) {
      sdkLink.href = assetUrl('birthseed_' + state.tag + '_sdk.tar.gz');
    }

    var matrix = document.getElementById('release-matrix');
    if (matrix) {
      TARGETS.forEach(function (t) {
        var row = matrix.querySelector('tr[data-target="' + t.key + '"]');
        if (!row) {
          return;
        }
        var fname = archiveName(t.os, t.arch, state.tag);
        var info = state.assets[fname];
        row.classList.toggle('is-detected', t.os === state.os && t.arch === state.arch);
        var link = row.querySelector('a');
        if (link) {
          link.href = info ? info.url : assetUrl(fname);
        }
        var sizeCell = row.querySelector('[data-size]');
        if (sizeCell) {
          sizeCell.textContent = info ? formatBytes(info.size) : '—';
        }
      });
    }

    var quickCode = document.getElementById('quickstart-code');
    var quickPlat = document.getElementById('quickstart-platform');
    var quickShell = document.getElementById('quickstart-shell');
    if (quickCode) {
      var cliTheme = effectiveTheme();
      var cliLang = state.lang;
      if (state.os === 'windows') {
        if (quickShell) quickShell.textContent = 'TERMINAL · POWERSHELL';
        if (quickPlat) quickPlat.textContent = 'windows/' + state.arch;
        quickCode.textContent =
          '> Expand-Archive birthseed_' + state.tag + '_windows_' + state.arch + '.zip -DestinationPath birthseed\n' +
          '> cd birthseed\\birthseed_' + state.tag + '_windows_' + state.arch + '\n' +
          '> .\\birthseed.exe --lang ' + cliLang + ' --theme ' + cliTheme + '  # Terminal TUI\n' +
          '> .\\birthseed.exe --web                                 # Desktop GUI';
      } else {
        if (quickShell) quickShell.textContent = 'TERMINAL · BASH / ZSH';
        if (quickPlat) quickPlat.textContent = state.os + '/' + state.arch;
        quickCode.textContent =
          '$ sha256sum -c SHA256SUMS.txt --ignore-missing\n' +
          '$ tar -xzf ' + primaryName + '\n' +
          '$ cd birthseed_' + state.tag + '_' + state.os + '_' + state.arch + '\n' +
          '$ ./birthseed --lang ' + cliLang + ' --theme ' + cliTheme + '     # Terminal TUI\n' +
          '$ ./birthseed --web                      # 1440x900 Desktop GUI';
      }
    }
  }

  function selectShot(key) {
    var shot = SHOTS[key] || SHOTS.desktop_en;
    state.shotKey = key;
    document.querySelectorAll('.tui-tab').forEach(function (tab) {
      var active = tab.getAttribute('data-shot') === key;
      tab.classList.toggle('is-active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });
    var img = document.getElementById('tui-preview-img');
    if (img && img.getAttribute('src') !== shot.src) {
      img.src = shot.src;
      img.alt = shot.alt;
    }
    var cap = document.getElementById('tui-shot-caption');
    if (cap) {
      cap.textContent = state.lang === 'ru' ? shot.captionRu : shot.captionEn;
    }
    var meta = document.getElementById('tui-shot-meta');
    if (meta) {
      meta.textContent = shot.meta;
    }
  }

  function applyTheme() {
    if (state.theme === 'dark' || state.theme === 'light') {
      document.documentElement.setAttribute('data-theme', state.theme);
      try { localStorage.setItem('birthseed_theme', state.theme); } catch (_) {}
    } else {
      document.documentElement.removeAttribute('data-theme');
      try { localStorage.removeItem('birthseed_theme'); } catch (_) {}
    }
    updateThemeControls();
    updateDownloads();
  }

  function wireControls() {
    var langBtn = document.getElementById('lang-toggle');
    if (langBtn) {
      langBtn.addEventListener('click', function () {
        state.lang = state.lang === 'en' ? 'ru' : 'en';
        try { localStorage.setItem('birthseed_lang', state.lang); } catch (_) {}
        updateLangControls();
        updateThemeControls();
        updateDownloads();
        selectShot(state.shotKey);
      });
    }

    var archBtn = document.getElementById('arch-toggle');
    if (archBtn) {
      archBtn.addEventListener('click', function () {
        state.arch = state.arch === 'arm64' ? 'amd64' : 'arm64';
        updateDownloads();
      });
    }

    ['theme-toggle', 'mobile-theme-toggle'].forEach(function (id) {
      var btn = document.getElementById(id);
      if (btn) {
        btn.addEventListener('click', function () {
          state.theme = effectiveTheme() === 'dark' ? 'light' : 'dark';
          applyTheme();
        });
      }
    });

    if (window.matchMedia) {
      var mq = window.matchMedia('(prefers-color-scheme: dark)');
      if (typeof mq.addEventListener === 'function') {
        mq.addEventListener('change', function () {
          if (state.theme === 'auto') {
            updateThemeControls();
            updateDownloads();
          }
        });
      }
    }

    document.querySelectorAll('.os-tab').forEach(function (tab) {
      tab.addEventListener('click', function () {
        var nextOs = tab.getAttribute('data-os');
        if (nextOs) {
          state.os = nextOs;
          if (nextOs === 'darwin') {
            state.arch = 'arm64';
          }
          updateDownloads();
        }
      });
    });

    var copyBtn = document.getElementById('copy-sha-btn');
    if (copyBtn) {
      copyBtn.addEventListener('click', function () {
        var dict = I18N[state.lang] || I18N.en;
        if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
          navigator.clipboard.writeText(SHA_CMD).catch(function () {});
        }
        copyBtn.textContent = dict['dl.copiedSha'];
        window.setTimeout(function () {
          copyBtn.textContent = (I18N[state.lang] || I18N.en)['dl.copySha'];
        }, 1500);
      });
    }

    var tabNodes = Array.prototype.slice.call(document.querySelectorAll('.tui-tab'));
    tabNodes.forEach(function (tab, idx) {
      tab.addEventListener('click', function () {
        selectShot(tab.getAttribute('data-shot') || 'desktop_en');
      });
      tab.addEventListener('keydown', function (ev) {
        if (ev.key === 'ArrowRight' || ev.key === 'ArrowLeft') {
          ev.preventDefault();
          var dir = ev.key === 'ArrowRight' ? 1 : -1;
          var next = tabNodes[(idx + dir + tabNodes.length) % tabNodes.length];
          if (next) {
            next.focus();
            selectShot(next.getAttribute('data-shot') || 'desktop_en');
          }
        }
      });
    });

    var menuDlg = document.getElementById('mobile-menu');
    var menuToggle = document.getElementById('menu-toggle');
    var menuClose = document.getElementById('menu-close');
    if (menuDlg && menuToggle) {
      menuToggle.addEventListener('click', function () {
        if (typeof menuDlg.showModal === 'function') {
          menuDlg.showModal();
          menuToggle.setAttribute('aria-expanded', 'true');
        }
      });
      if (menuClose) {
        menuClose.addEventListener('click', function () {
          menuDlg.close();
        });
      }
      menuDlg.addEventListener('close', function () {
        menuToggle.setAttribute('aria-expanded', 'false');
      });
      menuDlg.addEventListener('click', function (ev) {
        if (ev.target === menuDlg) {
          menuDlg.close();
        }
      });
      menuDlg.querySelectorAll('a').forEach(function (link) {
        link.addEventListener('click', function () {
          menuDlg.close();
        });
      });
    }
  }

  function fetchLatestRelease() {
    if (!document.getElementById('release-matrix') || typeof fetch !== 'function') {
      return;
    }
    fetch(REPO_API, { headers: { Accept: 'application/vnd.github+json' } })
      .then(function (resp) {
        if (!resp.ok) {
          throw new Error('HTTP ' + resp.status);
        }
        return resp.json();
      })
      .then(function (rel) {
        if (!rel || !rel.tag_name) {
          return;
        }
        var map = {};
        var hasBirthseedAsset = false;
        if (Array.isArray(rel.assets)) {
          rel.assets.forEach(function (a) {
            if (a && a.name && a.browser_download_url && (a.name.indexOf('birthseed_') === 0 || a.name.indexOf('SHA256SUMS.txt') === 0)) {
              map[a.name] = { url: a.browser_download_url, size: a.size || 0 };
              if (a.name.indexOf('birthseed_') === 0) {
                hasBirthseedAsset = true;
              }
            }
          });
        }
        if (!hasBirthseedAsset) {
          return;
        }
        state.tag = rel.tag_name;
        state.assets = map;
        updateDownloads();
      })
      .catch(function () {
        // Keep verified static v2.1.1 fallback links cleanly.
      });
  }

  var det = detectTarget();
  state.os = det.os;
  state.arch = det.arch;

  updateLangControls();
  updateThemeControls();
  updateDownloads();
  selectShot('desktop_en');
  wireControls();
  probeHighEntropyArch();
  fetchLatestRelease();
})();
