(function () {
  'use strict';

  var DEFAULT_TAG = 'v4.8.0';
  var REPO_API = 'https://api.github.com/repos/dolfbarr/birthseed/releases/latest';
  var RELEASES_PAGE = 'https://github.com/dolfbarr/birthseed/releases';

  // Paired Editorial Paper Light & Obsidian Dark workstation captures.
  // Swaps cleanly on BOTH OS prefers-color-scheme changes and manual theme toggle clicks.
  var SHOTS = {
    story: {
      light: './assets/shots/desktop_story_light.png',
      dark: './assets/shots/desktop_story_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed v4.8.0 Desktop Workstation Life Book and Monthly Focus view',
      altRu: 'Рабочая станция Birthseed v4.8.0 — Книга жизни и ежемесячный фокус',
      captionEn: 'Workstation Story & Monthly Focus · Editorial Life Book, 24-month trend delta, and five-pillar vital causality.',
      captionRu: 'Книга жизни и фокус месяца · Редакционная хроника, 24-месячный тренд и диагностика здоровья и стресса.'
    },
    world: {
      light: './assets/shots/desktop_world_light.png',
      dark: './assets/shots/desktop_world_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed Natural Earth 110m 186-Country Vector World Atlas',
      altRu: 'Векторный атлас мира Natural Earth 110m на 186 стран в Birthseed',
      captionEn: 'Natural Earth 110m Vector Atlas · 186 countries, macro GDP, CPI inflation, stability overlays, and visa checks.',
      captionRu: 'Векторный атлас Natural Earth 110m · 186 стран, ВВП, инфляция, стабильность и проверка виз.'
    },
    money: {
      light: './assets/shots/desktop_money_light.png',
      dark: './assets/shots/desktop_money_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed Cashflow Sankey, Waterfall, and Progressive Income Tax analytics',
      altRu: 'Аналитика денежного потока, Sankey и прогрессивных налогов Birthseed',
      captionEn: 'Cashflow Sankey & Progressive Taxes · Monthly income waterfall, savings rate, FIRE horizon, and 128-bit SFC ledger.',
      captionRu: 'Денежный поток и налоги · Структура доходов, Sankey, норма сбережений, горизонт FIRE и учёт SFC.'
    },
    life: {
      light: './assets/shots/desktop_life_light.png',
      dark: './assets/shots/desktop_life_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed Character Profile, Behavioral Typology, Botanical Emblem, and Life Rhythm panel',
      altRu: 'Профиль персонажа, типология поведения, ботаническая эмблема и ритм жизни Birthseed',
      captionEn: 'Profile, Typology & Life Rhythm · 4-axis Behavioral Typology, Botanical Emblem, 40-block rhythm, and Sanctuary.',
      captionRu: 'Профиль, типология и ритм жизни · 4-осевая типология, ботаническая эмблема, 40-блочный ритм и дом.'
    },
    ru: {
      light: './assets/shots/desktop_ru_light.png',
      dark: './assets/shots/desktop_ru_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed Desktop Workstation in full Russian localization',
      altRu: 'Десктопная рабочая станция Birthseed на русском языке',
      captionEn: 'Russian Localization · Live bilingual switching with natural Russian prose and zero raw keys.',
      captionRu: 'Русская локализация · Мгновенное переключение языка, естественная русская проза и склонения.'
    },
    tui: {
      light: './assets/shots/desk_light.png',
      dark: './assets/shots/desk_en.png',
      w: 1236,
      h: 820,
      altEn: 'Birthseed 120x36 Bubble Tea Terminal TUI Life Desk',
      altRu: 'Терминальный TUI Birthseed 120x36',
      captionEn: 'Terminal TUI · Zero-dependency Bubble Tea workspace with keyboard-first navigation and adaptive polarity.',
      captionRu: 'Терминальный TUI · Лёгкий интерфейс Bubble Tea с быстрой навигацией с клавиатуры и светлой темой.'
    }
  };

  var CLI_TARGETS = [
    { key: 'linux-amd64', os: 'linux', arch: 'amd64', ext: '.tar.gz' },
    { key: 'linux-arm64', os: 'linux', arch: 'arm64', ext: '.tar.gz' },
    { key: 'darwin-arm64', os: 'darwin', arch: 'arm64', ext: '.tar.gz' },
    { key: 'darwin-amd64', os: 'darwin', arch: 'amd64', ext: '.tar.gz' },
    { key: 'windows-amd64', os: 'windows', arch: 'amd64', ext: '.zip' },
    { key: 'windows-arm64', os: 'windows', arch: 'arm64', ext: '.zip' }
  ];

  // Built Desktop installer architectures matching .github/workflows/release.yml
  var DESKTOP_BUILT_ARCH = {
    linux: 'x64',
    darwin: 'arm64',
    windows: 'x64'
  };

  var I18N = {
    en: {
      'nav.skip': 'Skip to main content',
      'nav.features': 'Features',
      'nav.showcase': 'Showcase',
      'nav.demo': 'Live Demo',
      'nav.downloads': 'Downloads',
      'nav.roadmap': 'Roadmap',
      'nav.privacy': 'Privacy',
      'nav.menu': 'Menu',
      'nav.back': 'Back to Portal',
      'hero.eyebrow': 'OFFLINE · DETERMINISTIC · PURE-GO ENGINE',
      'hero.title': 'Live any life on Earth — grounded in real world data',
      'hero.lead': 'Simulate an entire human lifespan and multi-generation dynasty inside the Editorial-Analytics Birthseed Desktop Workstation. Powered by a deterministic pure-Go engine with 128-bit double-entry SFC accounting, Cashflow Sankey, Natural Earth 110m atlas, 8 WCAG themes, and branching SQLite timelines.',
      'cta.playDemo': 'Try Live Browser Demo',
      'hero.allInstallers': 'All platforms & SHA-256',
      'hero.previewTitle': 'Birthseed Desktop Workstation · v4.8.0',
      'hero.autoAdapt': 'Auto-adapts to Light & Dark',
      'm1.kicker': 'WORLD COVERAGE',
      'm1.val': '186 Countries',
      'm1.sub': '1,116 cities · UN WPP 2024 weights',
      'm2.kicker': 'GEOGRAPHY',
      'm2.val': 'Natural Earth',
      'm2.sub': '110m vector atlas · 31 microstates',
      'm3.kicker': 'WORKSTATION',
      'm3.val': '100% Offline',
      'm3.sub': '8 WCAG themes · zero telemetry',
      'm4.kicker': 'ECONOMY',
      'm4.val': '128-Bit SFC',
      'm4.sub': 'Double-entry ledger & Cashflow Sankey',
      'feat.kicker': 'CORE SIMULATION PILLARS',
      'feat.title': 'Built like an analytical instrument, played like a novel',
      'feat.sub': 'Every life event, monthly balance sheet, and cross-border relocation resolves through transparent, reproducible rules calibrated to open international datasets.',
      'f1.title': 'Life Rhythm, Action Queue & Sanctuary',
      'f1.body': 'Steer each month with Monthly Focus, a Planned Action Queue, and a 40-block weekly Life Rhythm across Career, Study, Social, Ventures, and Rest. Pursue Whims, lifelong Vows, and Homestead Sanctuary upgrades across 8 WCAG AA/AAA themes.',
      'f1.t1': '40-Block Life Rhythm',
      'f1.t2': 'Planned Action Queue',
      'f1.t3': 'Whims, Vows & Sanctuary',
      'f2.title': 'Natural Earth Atlas & 128-Bit SFC Economy',
      'f2.body': 'Explore an interactive Natural Earth 110m vector atlas across 186 sovereign economies and 1,116 cities. Inspect GDP growth, CPI inflation, visa treaties, progressive taxes, Cashflow Sankey diagrams, and 175+ careers on a conserved 128-bit ledger.',
      'f2.t1': '174 Polygons + 31 Microstates',
      'f2.t2': 'Cashflow Sankey & FIRE',
      'f2.t3': '175+ Careers · PPP 2026',
      'f3.title': 'Family Tree, Behavioral Typology & Branches',
      'f3.body': 'Trace multi-generation dynasties on an SVG Nuclear Family Tree and watch your 4-axis Behavioral Typology shape a procedural Botanical Emblem. Fork any consequential dilemma into an alternate SQLite WAL timeline branch and compare outcomes.',
      'f3.t1': 'Nuclear Family Tree',
      'f3.t2': '4-Axis Typology & Emblem',
      'f3.t3': 'SQLite WAL Branches',
      'f4.title': 'PDF Life Album, Mod SDK & Supply-Chain Proof',
      'f4.body': 'Weave every milestone into a bilingual EN / RU Literary Life Book and export print-ready PDF Life Albums, Markdown, or JSON. Author sandboxed YAML Mod, Locale & Era packs inside an os.OpenRoot jail with keyless Cosign and CycloneDX SBOM releases.',
      'f4.t1': 'Print-Ready PDF Album',
      'f4.t2': 'Sandboxed Mod Pack SDK',
      'f4.t3': 'Keyless Cosign & SBOM',
      's1.kicker': 'LIVE ENGINE CAPTURES',
      's1.title': 'Desktop Workstation & Terminal TUI',
      's1.sub': 'Captured directly from Birthseed v4.8.0. Toggle Light or Dark mode in the navigation bar to preview paired Editorial Paper Light and Obsidian Dark themes.',
      'tab.story': 'Chronicle & Focus',
      'tab.world': 'Natural Earth Map',
      'tab.money': 'Cashflow & Taxes',
      'tab.life': 'Profile & Identity',
      'tab.ru': 'Russian Interface',
      'tab.tui': 'Terminal TUI',
      'dl.kicker': 'RELEASES & VERIFICATION',
      'dl.title': 'Download Birthseed',
      'dl.sub': 'Install the native Desktop App for the full visual workstation, or grab the single-file pure-Go binary for Terminal TUI, embedded --web mode, headless JSON-RPC, and Mod SDK tooling.',
      'dl.desktopHeading': 'Desktop App',
      'dl.recommended': 'Recommended',
      'dl.desktopMeta': 'Electron + Bundled Go Engine',
      'dl.yourOs': 'Your OS',
      'dl.macArch': 'Apple Silicon (arm64)',
      'dl.linuxDesc': 'Portable AppImage plus native Debian, Ubuntu, Fedora, and openSUSE packages. Runs offline on X11, Wayland, and SteamOS.',
      'dl.macDesc': 'Native Apple Silicon disk image and portable zip bundle with automatic macOS Light and Dark appearance sync.',
      'dl.winDesc': 'Per-user NSIS Setup installer and zero-install portable zip archive for Windows 10 and Windows 11.',
      'dl.otherArchNote': 'On Linux ARM64, Intel Mac (x64), or Windows ARM64? Use Tier 2 below — the pure-Go binary ships all 6 OS × architecture builds and launches the full workstation via --web.',
      'dl.jumpCli': 'View all 6 CLI & --web builds',
      'dl.cliHeading': 'Terminal CLI, --web Workstation & Mod SDK',
      'dl.sdkNote': 'Sandboxed YAML Mod, Locale & Era SDK',
      'dl.verifyTitle': 'SHA-256 Verification Checksums, Cosign & CycloneDX SBOM',
      'dl.copySha': 'Copy Command',
      'dl.copiedSha': 'Copied',
      'dl.allReleases': 'All GitHub Releases',
      'tbl.arch': 'Architecture',
      'tbl.artifact': 'Binary Archive',
      'tbl.size': 'Size',
      'cli.colFlag': 'Flag / Command',
      'cli.colValues': 'Values',
      'cli.colDesc': 'Description',
      'cli.web': 'Launch embedded Desktop Workstation on loopback 127.0.0.1',
      'cli.serve': 'Start headless JSON-RPC 2.0, WebSocket, or Stdio simulation sidecar',
      'cli.tokenEnv': 'Read loopback bearer token from environment variable without argv exposure',
      'cli.pack': 'Validate or mount sandboxed external mod, locale, and multi-era packs',
      'cli.scenario': 'Start an adult preset or curated medal scenario directly from CLI',
      'rm.kicker': 'UPCOMING MILESTONES',
      'rm.title': 'Roadmap · v5.0+ Horizon',
      'rm.sub': 'Shipping the v4.x architecture and desktop parity platform prepares the engine for the v5.0–v5.9 global simulation roadmap: structural laws & calibrated salaries, humanitarian & informal economies, vocational loops & talent visas, historical eras, living towns, 100-year dynamic world math, and commercial release.',
      'rm.badge': 'v5.0–v5.9 Roadmap',
      'rm.c1.tag': 'v5.0',
      'rm.c1.title': 'Gender Laws, Bias & Salaries',
      'rm.c1.body': 'Schema v4 foundation, 186-country WB WBL & OECD SIGI institutions, 6-axis bias physics, calibrated PPP salaries, sex-split demography, and 0–17 / 65–105+ arcs.',
      'rm.c2.tag': 'v5.1',
      'rm.c2.title': 'Aid, Informal Economies & Liquidity',
      'rm.c2.body': 'Live UNHCR/WFP/MSF presence, refugee camps, youth 6–15 agency, ROSCAs, PAT-15 subsistence livelihoods, and proactive liquidity waterfall.',
      'rm.c3.tag': 'v5.2',
      'rm.c3.title': 'Vocations, Talent Visas & Micro-Life',
      'rm.c3.body': 'Policing, fire/EMS, military, clinical/legal & diplomacy ops, Global Talent Visas & sponsored foreign hiring, AI displacement, and bureaucratic attrition.',
      'rm.c4.tag': 'v5.3–v5.9',
      'rm.c4.title': 'Eras, Living Towns, L10n & Launch',
      'rm.c4.body': '1960–2000 deflators, Living-Town Sandbox, 100-year Schema v4 dynamic world (65 datasets), Almanac, 15 languages, and signed Steamworks release.',
      'footer.copy': '© 2026 Birthseed · Dolf Barr · EULA / Source-Available · Open data from Natural Earth, World Bank & UN WPP',
      'footer.demo': 'Live Demo',
      'footer.privacy': 'Privacy',
      'footer.releases': 'Releases',
      'footer.license': 'Source License',
      'footer.notices': 'Third-Party Notices',
      'notfound.badge': 'EXIT CODE 404 · UNKNOWN ROUTE',
      'notfound.title': 'Route not found on this portal',
      'notfound.body': 'The requested path does not exist in this static Birthseed release portal. Return to the main download portal or open the offline Privacy Policy.',
      'notfound.portal': 'Return to Portal',
      'notfound.privacy': 'Privacy Policy',
      'priv.badge': 'v4.8.0 Clean-Room · Zero Outbound Telemetry',
      'priv.title': 'Privacy Policy — Birthseed Offline Desktop & Terminal App',
      'priv.meta': 'Effective 2026-12-27 · Pure-Go Deterministic Binary · Outbound Network: None',
      'priv.s1.title': '01. Strict Offline Execution, Opt-In Loopback & Zero Telemetry',
      'priv.s1.body': 'Birthseed is engineered as a local-first, deterministic simulation binary. Once downloaded and verified, both the Electron Desktop App and the Terminal TUI operate strictly locally without an internet connection or user account.',
      'priv.s1.calloutTitle': 'Zero Outbound Telemetry Guarantee',
      'priv.s1.calloutBody': 'The compiled Birthseed runtime collects zero telemetry, zero analytics, zero crash dumps, and zero personal identifiers, and makes zero outbound network connections. When launched with --web or --serve, the local server binds strictly to loopback 127.0.0.1 by default. External mod packs are read inside an os.OpenRoot filesystem jail.',
      'priv.s2.title': '02. Local Files Stored on Your Device',
      'priv.s2.body': 'Configuration, save timelines, and voluntary exports stay strictly on your local filesystem inside standard XDG directories. Pass --no-config --data-dir=off --log-file=off to run statelessly with zero disk writes.',
      'priv.tbl.path': 'Local Path',
      'priv.tbl.purpose': 'Purpose',
      'priv.tbl.retention': 'Retention',
      'priv.row1.purpose': 'User settings, UI language, theme polarity, display currency, and Auto-Invest rules.',
      'priv.row1.ret': 'Persistent until deleted',
      'priv.row2.purpose': 'Local SQLite WAL database storing world seeds, Hall of Fame, and branched timeline keyframes.',
      'priv.row2.ret': 'Persistent until deleted',
      'priv.row3.purpose': 'Legacy pre-v1.0.5 paths mounted strictly read-only on first launch for non-destructive migration.',
      'priv.row3.ret': 'Read-only · never modified',
      'priv.row4.purpose': 'Voluntary Markdown memoir, JSON dossier, and print-ready PDF exports created only on explicit command.',
      'priv.row4.ret': 'User-initiated only',
      'priv.row5.purpose': 'Local SQLite WAL timelines and settings managed by the Electron Desktop App with strict loopback-only CSP and ephemeral 256-bit bearer token.',
      'priv.row5.ret': 'Persistent until deleted',
      'priv.row6.purpose': '10-year Adult Showcase demo running 100% locally inside your browser WebAssembly sandbox with zero server uploads.',
      'priv.row6.ret': 'In-memory session only',
      'priv.s3.title': '03. Log & Cloud Sync Exclusion Contract',
      'priv.s3.body': 'During runtime, Birthseed can write a local debug run log truncated on each launch. Disable logging anytime via --log-file=off or Settings.',
      'priv.s3.calloutTitle': 'Cloud Sync Exclusion · logs/latest.log',
      'priv.s3.calloutBody': 'Runtime log ~/.local/share/birthseed/logs/latest.log contains local OS filesystem paths and session traces. OS cloud-sync profiles should sync only state/timelines.sqlite and config.yaml while excluding logs/latest.log and transient -wal/-shm sidecars.',
      'priv.s4.title': '04. Clean-Room Open-Data Attributions',
      'priv.s4.body': 'Statistical baseline tables are compiled from clean-room, commercial-safe open datasets under Public Domain, CC0, CC BY 3.0 IGO, and CC BY 4.0 licenses with zero scraped personal data. Print the full bundled manifest anytime:',
      'priv.s5.title': '05. Website Hosting & Contact',
      'priv.s5.body': 'This release portal is a static site hosted on GitHub Pages. It sets zero cookies, loads zero external CDN fonts or stylesheets, and runs zero analytics scripts.',
      'priv.s5.item1': 'Optional UI Preferences: The portal and browser demo may store birthseed_lang, birthseed_theme, and birthseed_webui_theme in browser localStorage strictly to keep your language and theme choice across visits.',
      'priv.s5.item2': 'Download Portal API: index.html performs one read-only GET request to the GitHub Releases API to resolve live archive URLs and byte sizes.',
      'priv.contact.title': 'Repository & Issue Tracker',
      'priv.contact.desc': 'Questions or privacy inquiries may be filed directly via the public GitHub issue tracker or repository PRIVACY.md.',
      'priv.contact.btn': 'Open Issue Tracker'
    },
    ru: {
      'nav.skip': 'Перейти к основному содержимому',
      'nav.features': 'Возможности',
      'nav.showcase': 'Скриншоты',
      'nav.demo': 'Живое демо',
      'nav.downloads': 'Скачать',
      'nav.roadmap': 'Дорожная карта',
      'nav.privacy': 'Приватность',
      'nav.menu': 'Меню',
      'nav.back': 'Назад на портал',
      'hero.eyebrow': 'ОФЛАЙН · ДЕТЕРМИНИЗМ · ДВИЖОК НА GO',
      'hero.title': 'Проживите любую жизнь на Земле — на реальных мировых данных',
      'hero.lead': 'Пройдите полную человеческую жизнь и династию в аналитической станции Birthseed Desktop. Внутри — детерминированный чистый Go-движок со 128-битной двойной записью SFC, диаграммой Sankey, векторным атласом Natural Earth 110m, 8 темами WCAG и ветвящимися таймлайнами SQLite.',
      'cta.playDemo': 'Открыть демо в браузере',
      'hero.allInstallers': 'Все платформы и SHA-256',
      'hero.previewTitle': 'Рабочая станция Birthseed · v4.8.0',
      'hero.autoAdapt': 'Автоадаптация светлой и тёмной темы',
      'm1.kicker': 'ОХВАТ МИРА',
      'm1.val': '186 стран',
      'm1.sub': '1 116 городов · веса ООН WPP 2024',
      'm2.kicker': 'ГЕОГРАФИЯ',
      'm2.val': 'Natural Earth',
      'm2.sub': 'Векторный атлас 110m · 31 микрогосударство',
      'm3.kicker': 'СТАНЦИЯ',
      'm3.val': '100% Офлайн',
      'm3.sub': '8 тем WCAG · без телеметрии',
      'm4.kicker': 'ЭКОНОМИКА',
      'm4.val': '128-бит SFC',
      'm4.sub': 'Двойная запись и Cashflow Sankey',
      'feat.kicker': 'КЛЮЧЕВЫЕ СИСТЕМЫ',
      'feat.title': 'Точность аналитической станции и глубина живой биографии',
      'feat.sub': 'Каждое жизненное событие, месячный бюджет и переезд за границу рассчитываются по прозрачным воспроизводимым правилам на базе открытых мировых датасетов.',
      'f1.title': 'Ритм жизни, очередь действий и дом',
      'f1.body': 'Управляйте каждым месяцем через фокус месяца, плановую очередь действий и 40-блочный недельный ритм жизни. Выполняйте желания, жизненные обеты и развивайте дом-убежище в любой из 8 тем WCAG AA/AAA.',
      'f1.t1': '40-блочный ритм жизни',
      'f1.t2': 'Очередь действий',
      'f1.t3': 'Желания, обеты и дом',
      'f2.title': 'Атлас Natural Earth и 128-битная экономика SFC',
      'f2.body': 'Исследуйте интерактивный векторный атлас Natural Earth 110m по 186 странам и 1 116 городам. Сравнивайте рост ВВП, инфляцию, визовые правила, прогрессивные налоги, Cashflow Sankey и 175+ карьер на строгом 128-битном балансе.',
      'f2.t1': '174 полигона + 31 микрогосударство',
      'f2.t2': 'Cashflow Sankey и FIRE',
      'f2.t3': '175+ карьер · ППС 2026',
      'f3.title': 'Семейное древо, типология и ветвление',
      'f3.body': 'Отслеживайте поколения на векторном семейном древе и наблюдайте, как 4-осевая типология поведения формирует процедурную ботаническую эмблему. Разветвляйте ключевые решения в SQLite WAL и сравнивайте исходы.',
      'f3.t1': 'Семейное древо',
      'f3.t2': 'Типология и эмблема',
      'f3.t3': 'Ветки SQLite WAL',
      'f4.title': 'PDF-альбом, Mod SDK и подпись Cosign',
      'f4.body': 'Собирайте вехи в двуязычную литературную Книгу жизни EN / RU и экспортируйте печатный PDF-альбом, Markdown или JSON. Создавайте изолированные YAML-моды и эпохи внутри os.OpenRoot с проверкой Cosign и CycloneDX SBOM.',
      'f4.t1': 'Печатный PDF-альбом',
      'f4.t2': 'Изолированный Mod SDK',
      'f4.t3': 'Cosign и CycloneDX SBOM',
      's1.kicker': 'СНИМКИ РАБОЧЕГО ДВИЖКА',
      's1.title': 'Десктопная станция и терминальный TUI',
      's1.sub': 'Реальные снимки Birthseed v4.8.0. Переключайте светлую и тёмную тему в шапке, чтобы увидеть парные палитры Editorial Paper Light и Obsidian Dark.',
      'tab.story': 'Хроника и фокус',
      'tab.world': 'Карта Natural Earth',
      'tab.money': 'Финансы и налоги',
      'tab.life': 'Профиль и идентичность',
      'tab.ru': 'Русский интерфейс',
      'tab.tui': 'Терминал TUI',
      'dl.kicker': 'РЕЛИЗЫ И ПРОВЕРКА',
      'dl.title': 'Скачать Birthseed',
      'dl.sub': 'Установите нативное десктопное приложение для полной графической станции или скачайте автономный Go-бинарник для терминала, встроенного режима --web, JSON-RPC и Mod SDK.',
      'dl.desktopHeading': 'Десктопное приложение',
      'dl.recommended': 'Рекомендуется',
      'dl.desktopMeta': 'Electron + встроенный Go-движок',
      'dl.yourOs': 'Ваша ОС',
      'dl.macArch': 'Apple Silicon (arm64)',
      'dl.linuxDesc': 'Портативный AppImage и нативные пакеты для Debian, Ubuntu, Fedora и openSUSE. Работает офлайн на X11, Wayland и SteamOS.',
      'dl.macDesc': 'Нативный образ диска .dmg для Apple Silicon и портативный архив .zip с автоматической синхронизацией светлой и тёмной темы macOS.',
      'dl.winDesc': 'Пользовательский установщик NSIS и портативный архив .zip без установки для Windows 10 и Windows 11.',
      'dl.otherArchNote': 'Используете Linux ARM64, Intel Mac (x64) или Windows ARM64? Скачайте чистый Go-бинарник уровня 2 ниже — доступны все 6 сборок ОС × архитектуры с полным интерфейсом через --web.',
      'dl.jumpCli': 'Все 6 сборок CLI и --web',
      'dl.cliHeading': 'Терминальный CLI, --web и Mod SDK',
      'dl.sdkNote': 'Изолированный YAML SDK модов, локалей и эпох',
      'dl.verifyTitle': 'Контрольные суммы SHA-256, Cosign и CycloneDX SBOM',
      'dl.copySha': 'Скопировать команду',
      'dl.copiedSha': 'Скопировано',
      'dl.allReleases': 'Все релизы на GitHub',
      'tbl.arch': 'Архитектура',
      'tbl.artifact': 'Архив бинарника',
      'tbl.size': 'Размер',
      'cli.colFlag': 'Флаг / команда',
      'cli.colValues': 'Значения',
      'cli.colDesc': 'Описание',
      'cli.web': 'Запуск встроенной десктопной станции на локальном адресе 127.0.0.1',
      'cli.serve': 'Запуск headless-сервера JSON-RPC 2.0, WebSocket или Stdio',
      'cli.tokenEnv': 'Чтение Bearer-токена из переменной окружения без утечки в argv',
      'cli.pack': 'Проверка и подключение изолированных модов, локализаций и исторических эпох',
      'cli.scenario': 'Запуск взрослого пресета или кураторского сценария напрямую из CLI',
      'rm.kicker': 'СЛЕДУЮЩИЕ ВЕХИ',
      'rm.title': 'Дорожная карта · Горизонт v5.0+',
      'rm.sub': 'Архитектурная платформа v4.x и полный паритет станции открывают дорожную карту v5.0–v5.9: структурные законы и калибровка зарплат, гуманитарный и неформальный сектор, циклы профессий и визы талантов, эпохи, живые города, 100-летняя динамика мира и коммерческий релиз.',
      'rm.badge': 'План v5.0–v5.9',
      'rm.c1.tag': 'v5.0',
      'rm.c1.title': 'Гендер, дискриминация и зарплаты',
      'rm.c1.body': 'Фундамент Schema v4, институты WB WBL и OECD SIGI для 186 стран, физика 6 осей дискриминации, калибровка зарплат по ППС и дуги 0–17 / 65–105+.',
      'rm.c2.tag': 'v5.1',
      'rm.c2.title': 'Миссии, неформальный сектор и ликвидность',
      'rm.c2.body': 'Присутствие UNHCR/WFP/MSF, лагеря беженцев, агентность 6–15 лет, кассы ROSCA, промыслы PAT-15 и каскад продажи активов при кассовом разрыве.',
      'rm.c3.tag': 'v5.2',
      'rm.c3.title': 'Профессии, визы талантов и микрожизнь',
      'rm.c3.body': 'Операции полиции, МЧС, армии, клиники, суда и дипломатии, визы талантов и релокация от работодателя, давление ИИ и бюрократическое трение.',
      'rm.c4.tag': 'v5.3–v5.9',
      'rm.c4.title': 'Эпохи, живые города, языки и релиз',
      'rm.c4.body': 'Дефляторы 1960–2000 гг., песочница живого города, 100-летний динамический мир (65 датасетов), Альманах, 15 языков и подписанный Steamworks-релиз.',
      'footer.copy': '© 2026 Birthseed · Dolf Barr · EULA / Исходно-доступная лицензия · Открытые данные Natural Earth, World Bank и UN WPP',
      'footer.demo': 'Живое демо',
      'footer.privacy': 'Приватность',
      'footer.releases': 'Релизы',
      'footer.license': 'Лицензия кода',
      'footer.notices': 'Сторонние уведомления',
      'notfound.badge': 'КОД 404 · МАРШРУТ НЕ НАЙДЕН',
      'notfound.title': 'Страница не найдена',
      'notfound.body': 'Запрошенный путь отсутствует на портале релизов Birthseed. Вернитесь на главную страницу загрузок или откройте политику приватности.',
      'notfound.portal': 'На главную',
      'notfound.privacy': 'Политика приватности',
      'priv.badge': 'v4.8.0 Чистые данные · Ноль исходящей телеметрии',
      'priv.title': 'Политика приватности — Офлайн-приложение Birthseed',
      'priv.meta': 'Действует с 2026-12-27 · Чистый Go-бинарник · Исходящая сеть: отсутствует',
      'priv.s1.title': '01. Строго локальный запуск, локальный loopback и ноль телеметрии',
      'priv.s1.body': 'Birthseed спроектирован как локальный детерминированный симулятор. После загрузки и проверки и десктопное приложение Electron, и терминальный TUI работают полностью офлайн без аккаунтов и доступа в интернет.',
      'priv.s1.calloutTitle': 'Гарантия нулевой исходящей телеметрии',
      'priv.s1.calloutBody': 'Собранный бинарник Birthseed не собирает телеметрию, аналитику, дампы сбоев и личные идентификаторы и не выполняет исходящих сетевых запросов. В режимах --web и --serve сервер по умолчанию слушает только 127.0.0.1. Внешние моды открываются строго внутри песочницы os.OpenRoot.',
      'priv.s2.title': '02. Локальные файлы на вашем устройстве',
      'priv.s2.body': 'Настройки, сохранения таймлайнов и добровольные экспорты хранятся только на вашем диске в стандартных каталогах XDG. Флаги --no-config --data-dir=off --log-file=off запускают симулятор без единой записи на диск.',
      'priv.tbl.path': 'Локальный путь',
      'priv.tbl.purpose': 'Назначение',
      'priv.tbl.retention': 'Хранение',
      'priv.row1.purpose': 'Пользовательские настройки, язык интерфейса, тема, валюта отображения и правила автоинвестирования.',
      'priv.row1.ret': 'До удаления пользователем',
      'priv.row2.purpose': 'Локальная база SQLite WAL с сидами мира, Залом славы и ветвящимися сохранениями.',
      'priv.row2.ret': 'До удаления пользователем',
      'priv.row3.purpose': 'Устаревшие каталоги до v1.0.5, подключаемые только для чтения при первом переносе данных.',
      'priv.row3.ret': 'Только чтение · без изменений',
      'priv.row4.purpose': 'Добровольные экспорты мемуаров в Markdown, JSON и печатный PDF по вашей команде.',
      'priv.row4.ret': 'Только по запросу',
      'priv.row5.purpose': 'Локальные таймлайны SQLite WAL и настройки приложения Electron с политикой CSP только для loopback и временным 256-битным токеном.',
      'priv.row5.ret': 'До удаления пользователем',
      'priv.row6.purpose': '10-летнее демо в браузере на WebAssembly работает полностью локально без отправки данных на сервер.',
      'priv.row6.ret': 'Только в памяти вкладки',
      'priv.s3.title': '03. Исключение логов из облачной синхронизации',
      'priv.s3.body': 'Во время работы Birthseed может вести локальный отладочный лог, очищаемый при каждом запуске. Логирование отключается через --log-file=off или Настройки.',
      'priv.s3.calloutTitle': 'Исключение синхронизации · logs/latest.log',
      'priv.s3.calloutBody': 'Файл ~/.local/share/birthseed/logs/latest.log содержит локальные пути вашей ОС и трассировку сессии. Облачной синхронизации подлежат только state/timelines.sqlite и config.yaml без logs/latest.log и временных файлов -wal/-shm.',
      'priv.s4.title': '04. Атрибуция открытых данных',
      'priv.s4.body': 'Статистические таблицы собраны из проверенных открытых датасетов под лицензиями Public Domain, CC0, CC BY 3.0 IGO и CC BY 4.0 без сбора персональных данных. Полный список лицензий доступен офлайн:',
      'priv.s5.title': '05. Хостинг сайта и обратная связь',
      'priv.s5.body': 'Этот портал релизов размещён статически на GitHub Pages. Он не использует cookies, не подгружает внешние шрифты CDN и не запускает скрипты аналитики.',
      'priv.s5.item1': 'Необязательные настройки интерфейса: сайт и браузерное демо могут сохранять birthseed_lang, birthseed_theme и birthseed_webui_theme в localStorage браузера только для запоминания выбранного языка и темы.',
      'priv.s5.item2': 'API портала загрузок: index.html выполняет один GET-запрос только на чтение к GitHub Releases API для подстановки актуальных ссылок и размеров архивов.',
      'priv.contact.title': 'Репозиторий и трекер задач',
      'priv.contact.desc': 'Вопросы и обращения по приватности можно направить через публичный GitHub Issue Tracker или файл PRIVACY.md в репозитории.',
      'priv.contact.btn': 'Открыть Issue Tracker'
    }
  };

  function safeStorageGet(key) {
    try { return localStorage.getItem(key); } catch (_) { return null; }
  }
  function safeStorageSet(key, val) {
    try { localStorage.setItem(key, val); } catch (_) {}
  }
  function safeStorageDel(key) {
    try { localStorage.removeItem(key); } catch (_) {}
  }

  function detectTarget() {
    var ua = (navigator.userAgent || '').toLowerCase();
    var plat = ((navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || '').toLowerCase();
    var os = 'linux';
    if (plat.indexOf('win') >= 0 || ua.indexOf('windows') >= 0) os = 'windows';
    else if (plat.indexOf('mac') >= 0 || ua.indexOf('mac os') >= 0 || ua.indexOf('macintosh') >= 0) os = 'darwin';

    var arch = 'x64';
    if (os === 'darwin' || ua.indexOf('arm64') >= 0 || ua.indexOf('aarch64') >= 0) arch = 'arm64';
    return { os: os, arch: arch };
  }

  var detected = detectTarget();

  var state = {
    tag: DEFAULT_TAG,
    lang: (function () {
      var saved = safeStorageGet('birthseed_lang');
      if (saved === 'en' || saved === 'ru') return saved;
      var nav = (navigator.language || 'en').toLowerCase();
      return nav.indexOf('ru') === 0 ? 'ru' : 'en';
    })(),
    theme: (function () {
      var saved = safeStorageGet('birthseed_theme');
      return (saved === 'dark' || saved === 'light') ? saved : 'auto';
    })(),
    detectedTarget: { os: detected.os, arch: detected.arch },
    cliOs: detected.os,
    shotKey: 'story',
    assets: {},
    hasLiveAssets: false
  };

  function effectiveTheme() {
    if (state.theme === 'dark' || state.theme === 'light') return state.theme;
    if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) return 'dark';
    return 'light';
  }

  function formatBytes(bytes) {
    if (!bytes || bytes <= 0) return '—';
    if (bytes >= 1048576) return (bytes / 1048576).toFixed(1) + ' MB';
    return Math.round(bytes / 1024) + ' KB';
  }

  function releaseAssetURL(filename) {
    if (state.assets[filename] && state.assets[filename].url) {
      return state.assets[filename].url;
    }
    return RELEASES_PAGE + '/download/' + state.tag + '/' + filename;
  }

  function desktopArtifacts(os) {
    var t = state.tag;
    if (os === 'linux') {
      return {
        arch: DESKTOP_BUILT_ARCH.linux,
        primaryFile: 'birthseed_' + t + '_linux_x86_64.AppImage',
        primaryLblEn: 'AppImage',
        primaryLblRu: 'AppImage',
        secondaryFile: 'birthseed_' + t + '_linux_amd64.deb',
        secondaryLblEn: '.deb',
        secondaryLblRu: '.deb',
        tertiaryFile: 'birthseed_' + t + '_linux_x86_64.rpm',
        tertiaryLblEn: '.rpm',
        tertiaryLblRu: '.rpm',
        osLabel: 'Linux'
      };
    }
    if (os === 'darwin') {
      return {
        arch: DESKTOP_BUILT_ARCH.darwin,
        primaryFile: 'birthseed_' + t + '_macos_arm64.dmg',
        primaryLblEn: 'Download .dmg',
        primaryLblRu: 'Скачать .dmg',
        secondaryFile: 'birthseed_' + t + '_macos_arm64.zip',
        secondaryLblEn: 'Portable .zip',
        secondaryLblRu: 'Архив .zip',
        osLabel: 'macOS'
      };
    }
    return {
      arch: DESKTOP_BUILT_ARCH.windows,
      primaryFile: 'birthseed_' + t + '_windows_x64_setup.exe',
      primaryLblEn: 'Installer .exe',
      primaryLblRu: 'Установщик .exe',
      secondaryFile: 'birthseed_' + t + '_windows_x64.zip',
      secondaryLblEn: 'Portable .zip',
      secondaryLblRu: 'Архив .zip',
      osLabel: 'Windows'
    };
  }

  function verifyCommandForOS(os) {
    if (os === 'darwin') return 'shasum -a 256 -c SHA256SUMS.txt --ignore-missing';
    if (os === 'windows') return 'Get-FileHash birthseed_' + state.tag + '_windows_x64_setup.exe -Algorithm SHA256';
    return 'sha256sum -c SHA256SUMS.txt --ignore-missing';
  }

  function cosignVerifyCommand() {
    return 'cosign verify-blob --bundle SHA256SUMS.txt.sigstore.json --certificate-identity "https://github.com/dolfbarr/birthseed/.github/workflows/release.yml@refs/tags/' + state.tag + '" --certificate-oidc-issuer "https://token.actions.githubusercontent.com" SHA256SUMS.txt';
  }

  function syncThemedImageElement(img, lightSrc, darkSrc, mode) {
    if (!img) return;
    img.setAttribute('data-shot-light', lightSrc);
    img.setAttribute('data-shot-dark', darkSrc);
    var targetSrc = mode === 'dark' ? darkSrc : lightSrc;
    if (img.getAttribute('src') !== targetSrc) {
      img.setAttribute('src', targetSrc);
    }
  }

  function updateThemeSyncedScreenshots() {
    var mode = effectiveTheme();
    var isRu = state.lang === 'ru';

    var heroImg = document.getElementById('hero-preview-img');
    if (heroImg) {
      var heroShot = isRu ? SHOTS.ru : SHOTS.story;
      syncThemedImageElement(heroImg, heroShot.light, heroShot.dark, mode);
      heroImg.alt = isRu ? heroShot.altRu : heroShot.altEn;
    }

    var syncPill = document.getElementById('hero-theme-sync-pill');
    if (syncPill) {
      if (state.theme === 'auto') {
        syncPill.textContent = isRu
          ? (mode === 'dark' ? 'Авто · Тёмная тема' : 'Авто · Светлая тема')
          : (mode === 'dark' ? 'Auto · Dark Theme' : 'Auto · Light Theme');
      } else {
        syncPill.textContent = isRu
          ? (mode === 'dark' ? 'Тёмная тема Obsidian' : 'Светлая тема Editorial')
          : (mode === 'dark' ? 'Obsidian Dark Theme' : 'Light Editorial Theme');
      }
    }

    var badge = document.getElementById('showcase-theme-badge');
    if (badge) {
      badge.textContent = isRu
        ? (mode === 'dark' ? 'Снимок · Obsidian Dark' : 'Снимок · Light Editorial')
        : (mode === 'dark' ? 'Obsidian Dark Capture' : 'Light Editorial Capture');
    }

    document.querySelectorAll('img[data-shot-light][data-shot-dark]').forEach(function (img) {
      if (img.id === 'hero-preview-img' || img.id === 'tui-preview-img') return;
      var next = mode === 'dark' ? img.getAttribute('data-shot-dark') : img.getAttribute('data-shot-light');
      if (next && img.getAttribute('src') !== next) img.setAttribute('src', next);
    });

    selectShot(state.shotKey);
  }

  function selectShot(key) {
    var shot = SHOTS[key] || SHOTS.story;
    state.shotKey = SHOTS[key] ? key : 'story';
    var mode = effectiveTheme();
    var src = mode === 'dark' ? shot.dark : shot.light;
    var isRu = state.lang === 'ru';

    document.querySelectorAll('.tui-tab').forEach(function (tab) {
      var active = tab.getAttribute('data-shot') === state.shotKey;
      tab.classList.toggle('is-active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });

    var img = document.getElementById('tui-preview-img');
    if (img) {
      syncThemedImageElement(img, shot.light, shot.dark, mode);
      img.width = shot.w;
      img.height = shot.h;
      img.alt = isRu ? shot.altRu : shot.altEn;
    }

    var cap = document.getElementById('tui-shot-caption');
    if (cap) cap.textContent = isRu ? shot.captionRu : shot.captionEn;

    var meta = document.getElementById('tui-shot-meta');
    if (meta) {
      var base = src.split('/').pop();
      meta.textContent = base + ' · ' + shot.w + 'x' + shot.h;
    }
  }

  function updateThemeControls() {
    var mode = effectiveTheme();
    var isRu = state.lang === 'ru';
    var label;
    if (state.theme === 'auto') {
      label = isRu
        ? (mode === 'dark' ? 'Тёмная · Авто' : 'Светлая · Авто')
        : (mode === 'dark' ? 'Dark · Auto' : 'Light · Auto');
    } else if (state.theme === 'dark') {
      label = isRu ? 'Тёмная' : 'Dark';
    } else {
      label = isRu ? 'Светлая' : 'Light';
    }
    var lblEl = document.getElementById('theme-toggle-lbl');
    if (lblEl) lblEl.textContent = label;
    var mobEl = document.getElementById('mobile-theme-toggle');
    if (mobEl) mobEl.textContent = label;
    var icoUse = document.getElementById('theme-ico-use');
    if (icoUse) icoUse.setAttribute('href', mode === 'dark' ? './assets/icons.svg#i-moon' : './assets/icons.svg#i-sun');
  }

  function applyTheme() {
    var mode = effectiveTheme();
    document.documentElement.setAttribute('data-theme', mode);
    if (state.theme === 'dark' || state.theme === 'light') {
      safeStorageSet('birthseed_theme', state.theme);
    } else {
      safeStorageDel('birthseed_theme');
    }
    updateThemeControls();
    updateThemeSyncedScreenshots();
  }

  function updateLangControls() {
    var dict = I18N[state.lang] || I18N.en;
    document.documentElement.lang = state.lang;
    var lbl = document.getElementById('lang-toggle-lbl');
    if (lbl) lbl.textContent = state.lang.toUpperCase();
    document.querySelectorAll('[data-i18n]').forEach(function (el) {
      var k = el.getAttribute('data-i18n');
      if (dict[k] !== undefined) el.textContent = dict[k];
    });
  }

  function toggleOptionalAssetLink(el, filename) {
    if (!el) return;
    if (state.hasLiveAssets) {
      el.classList.toggle('hidden', !state.assets[filename]);
    } else {
      el.classList.remove('hidden');
    }
  }

  function updateDownloads() {
    var isRu = state.lang === 'ru';
    var detOS = state.detectedTarget.os;
    var detArt = desktopArtifacts(detOS);

    ['release-tag', 'nav-version-pill', 'footer-version-pill'].forEach(function (id) {
      var el = document.getElementById(id);
      if (el) el.textContent = state.tag;
    });
    var mobTitle = document.getElementById('mobile-dialog-title');
    if (mobTitle) mobTitle.textContent = 'BIRTHSEED · ' + state.tag;

    // 1. Primary Hero CTA -> Detected OS Electron Desktop App (built arch only)
    var heroBtn = document.getElementById('hero-download-btn');
    var heroLbl = document.getElementById('hero-download-lbl');
    if (heroBtn) heroBtn.href = releaseAssetURL(detArt.primaryFile);
    if (heroLbl) {
      heroLbl.textContent = isRu
        ? ('Скачать для ' + detArt.osLabel)
        : ('Download for ' + detArt.osLabel);
    }

    var heroNote = document.getElementById('hero-detected-note');
    if (heroNote) {
      var linuxFormats = (state.hasLiveAssets && !state.assets['birthseed_' + state.tag + '_linux_x86_64.rpm'])
        ? 'AppImage · .deb'
        : 'AppImage · .deb · .rpm';
      if (detOS === 'linux') {
        heroNote.textContent = 'Linux x64 · ' + linuxFormats + ' · macOS arm64 · Windows x64 · ' + state.tag;
      } else if (detOS === 'darwin') {
        heroNote.textContent = 'macOS arm64 · .dmg · .zip · Linux x64 · Windows x64 · ' + state.tag;
      } else {
        heroNote.textContent = 'Windows x64 · Setup .exe · .zip · Linux x64 · macOS arm64 · ' + state.tag;
      }
    }

    var detLbl = document.getElementById('detected-label');
    if (detLbl) {
      detLbl.textContent = (isRu ? 'Определена ОС · ' : 'Detected OS · ') + detArt.osLabel + ' ' + detArt.arch;
    }

    // 2. Tier 1: 3 Built Desktop App OS Cards (zero unbuilt arch buttons, zero 404 assets)
    ['linux', 'darwin', 'windows'].forEach(function (os) {
      var card = document.querySelector('[data-desktop-os="' + os + '"]');
      var recBadge = document.querySelector('[data-rec-badge="' + os + '"]');
      var art = desktopArtifacts(os);

      if (card) card.classList.toggle('is-detected', os === detOS);
      if (recBadge) recBadge.classList.toggle('hidden', os !== detOS);

      var pBtn = document.querySelector('[data-desktop-primary="' + os + '"]');
      if (pBtn) {
        pBtn.href = releaseAssetURL(art.primaryFile);
        var pSpan = pBtn.querySelector('span');
        if (pSpan) pSpan.textContent = isRu ? art.primaryLblRu : art.primaryLblEn;
      }
      var sBtn = document.querySelector('[data-desktop-secondary="' + os + '"]');
      if (sBtn) {
        sBtn.href = releaseAssetURL(art.secondaryFile);
        var sSpan = sBtn.querySelector('span');
        if (sSpan) sSpan.textContent = isRu ? art.secondaryLblRu : art.secondaryLblEn;
        toggleOptionalAssetLink(sBtn, art.secondaryFile);
      }
      var tBtn = document.querySelector('[data-desktop-tertiary="' + os + '"]');
      if (tBtn && art.tertiaryFile) {
        tBtn.href = releaseAssetURL(art.tertiaryFile);
        var tSpan = tBtn.querySelector('span');
        if (tSpan) tSpan.textContent = isRu ? art.tertiaryLblRu : art.tertiaryLblEn;
        toggleOptionalAssetLink(tBtn, art.tertiaryFile);
      }
      var fEl = document.querySelector('[data-desktop-file="' + os + '"]');
      if (fEl) fEl.textContent = art.primaryFile;
      var szEl = document.querySelector('[data-desktop-size="' + os + '"]');
      if (szEl) szEl.textContent = formatBytes(state.assets[art.primaryFile] && state.assets[art.primaryFile].size);
    });

    // 3. Tier 2: Terminal CLI & Mod SDK — All 6 OS x Arch builds
    var activeCliOs = state.cliOs || detOS;
    document.querySelectorAll('[data-cli-os]').forEach(function (tab) {
      var active = tab.getAttribute('data-cli-os') === activeCliOs;
      tab.classList.toggle('is-active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });

    var detGoArch = state.detectedTarget.arch === 'arm64' ? 'arm64' : 'amd64';
    CLI_TARGETS.forEach(function (t) {
      var row = document.querySelector('#release-matrix tr[data-target="' + t.key + '"]');
      if (!row) return;
      var visible = t.os === activeCliOs;
      row.classList.toggle('is-hidden', !visible);
      row.classList.toggle('is-detected', t.os === detOS && t.arch === detGoArch);
      var fname = 'birthseed_' + state.tag + '_' + t.os + '_' + t.arch + t.ext;
      var link = row.querySelector('a.link-accent');
      if (link) {
        link.href = releaseAssetURL(fname);
        link.textContent = fname;
      }
      var sz = row.querySelector('[data-size]');
      if (sz) sz.textContent = formatBytes(state.assets[fname] && state.assets[fname].size);
    });

    // 4. Quick-Start CLI snippet synced with selected CLI OS tab & resolved tag
    var qsArch = activeCliOs === 'darwin' ? 'arm64' : (activeCliOs === detOS ? detGoArch : 'amd64');
    var qsShell = document.getElementById('quickstart-shell');
    var qsPlat = document.getElementById('quickstart-platform');
    var qsCode = document.getElementById('quickstart-code');
    if (qsPlat) qsPlat.textContent = activeCliOs + '/' + qsArch;
    if (qsCode) {
      var cliArchFile = 'birthseed_' + state.tag + '_' + activeCliOs + '_' + qsArch + (activeCliOs === 'windows' ? '.zip' : '.tar.gz');
      if (activeCliOs === 'windows') {
        if (qsShell) qsShell.textContent = 'POWERSHELL · WINDOWS';
        qsCode.textContent =
          'PS> Expand-Archive ' + cliArchFile + ' .\n' +
          'PS> cd birthseed_' + state.tag + '_windows_' + qsArch + '\n' +
          'PS> .\\birthseed.exe --lang ' + state.lang + ' --theme auto\n' +
          'PS> .\\birthseed.exe --web';
      } else {
        if (qsShell) qsShell.textContent = 'TERMINAL · BASH / ZSH';
        qsCode.textContent =
          '$ ' + verifyCommandForOS(activeCliOs) + '\n' +
          '$ tar -xzf ' + cliArchFile + '\n' +
          '$ cd birthseed_' + state.tag + '_' + activeCliOs + '_' + qsArch + '\n' +
          '$ ./birthseed --lang ' + state.lang + ' --theme auto\n' +
          '$ ./birthseed --web';
      }
    }

    // 5. SHA-256 & Cosign Verification Accordion links & commands
    var shaCmdEl = document.getElementById('sha-cmd');
    if (shaCmdEl) shaCmdEl.textContent = verifyCommandForOS(activeCliOs);
    var cosignCmdEl = document.getElementById('cosign-cmd');
    if (cosignCmdEl) cosignCmdEl.textContent = cosignVerifyCommand();

    var shaLink = document.getElementById('sha-file-link');
    if (shaLink) {
      shaLink.href = releaseAssetURL('SHA256SUMS.txt');
      toggleOptionalAssetLink(shaLink, 'SHA256SUMS.txt');
    }
    var sigLink = document.getElementById('sigstore-link');
    if (sigLink) {
      sigLink.href = releaseAssetURL('SHA256SUMS.txt.sigstore.json');
      toggleOptionalAssetLink(sigLink, 'SHA256SUMS.txt.sigstore.json');
    }
    var sbomFile = 'birthseed_' + state.tag + '.cdx.json';
    var sbomLink = document.getElementById('sbom-link');
    if (sbomLink) {
      sbomLink.href = releaseAssetURL(sbomFile);
      toggleOptionalAssetLink(sbomLink, sbomFile);
    }
    var sdkFile = 'birthseed_' + state.tag + '_sdk.tar.gz';
    var sdkLink = document.getElementById('sdk-link');
    if (sdkLink) {
      sdkLink.href = releaseAssetURL(sdkFile);
      sdkLink.textContent = sdkFile;
      toggleOptionalAssetLink(sdkLink, sdkFile);
    }
  }

  function wireControls() {
    var langBtn = document.getElementById('lang-toggle');
    if (langBtn) {
      langBtn.addEventListener('click', function () {
        state.lang = state.lang === 'en' ? 'ru' : 'en';
        safeStorageSet('birthseed_lang', state.lang);
        updateLangControls();
        updateThemeControls();
        updateDownloads();
        updateThemeSyncedScreenshots();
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
            applyTheme();
          }
        });
      }
    }

    document.querySelectorAll('[data-cli-os]').forEach(function (tab) {
      tab.addEventListener('click', function () {
        state.cliOs = tab.getAttribute('data-cli-os') || 'linux';
        updateDownloads();
      });
    });

    var copyBtn = document.getElementById('copy-sha-btn');
    if (copyBtn) {
      copyBtn.addEventListener('click', function () {
        var cmd = verifyCommandForOS(state.cliOs || state.detectedTarget.os);
        var dict = I18N[state.lang] || I18N.en;
        var lbl = document.getElementById('copy-sha-lbl');
        if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
          navigator.clipboard.writeText(cmd).catch(function () {});
        }
        if (lbl) lbl.textContent = dict['dl.copiedSha'];
        window.setTimeout(function () {
          if (lbl) lbl.textContent = (I18N[state.lang] || I18N.en)['dl.copySha'];
        }, 1500);
      });
    }

    var tabNodes = Array.prototype.slice.call(document.querySelectorAll('.tui-tab'));
    tabNodes.forEach(function (tab, idx) {
      tab.addEventListener('click', function () {
        selectShot(tab.getAttribute('data-shot') || 'story');
      });
      tab.addEventListener('keydown', function (ev) {
        if (ev.key === 'ArrowRight' || ev.key === 'ArrowLeft') {
          ev.preventDefault();
          var dir = ev.key === 'ArrowRight' ? 1 : -1;
          var next = tabNodes[(idx + dir + tabNodes.length) % tabNodes.length];
          if (next) {
            next.focus();
            selectShot(next.getAttribute('data-shot') || 'story');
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
      if (menuClose) menuClose.addEventListener('click', function () { menuDlg.close(); });
      menuDlg.addEventListener('close', function () { menuToggle.setAttribute('aria-expanded', 'false'); });
      menuDlg.addEventListener('click', function (ev) { if (ev.target === menuDlg) menuDlg.close(); });
      menuDlg.querySelectorAll('a').forEach(function (link) {
        link.addEventListener('click', function () { menuDlg.close(); });
      });
    }
  }

  function fetchLatestRelease() {
    if (!document.getElementById('release-matrix') || typeof fetch !== 'function') return;
    fetch(REPO_API, { headers: { Accept: 'application/vnd.github+json' } })
      .then(function (r) { if (!r.ok) throw new Error('HTTP ' + r.status); return r.json(); })
      .then(function (rel) {
        if (!rel || !rel.tag_name || rel.draft) return;
        var map = {};
        var hasAsset = false;
        if (Array.isArray(rel.assets)) {
          rel.assets.forEach(function (a) {
            if (a && a.name && a.browser_download_url && (a.name.indexOf('birthseed_') === 0 || a.name.indexOf('SHA256SUMS.txt') === 0)) {
              map[a.name] = { url: a.browser_download_url, size: a.size || 0 };
              if (a.name.indexOf('birthseed_') === 0) hasAsset = true;
            }
          });
        }
        if (!hasAsset) return;
        state.tag = rel.tag_name;
        state.assets = map;
        state.hasLiveAssets = true;
        updateDownloads();
      })
      .catch(function () { /* keep static fallback cleanly */ });
  }

  updateLangControls();
  applyTheme();
  updateDownloads();
  wireControls();
  fetchLatestRelease();
})();
