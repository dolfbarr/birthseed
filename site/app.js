(function () {
  'use strict';

  var DEFAULT_TAG = 'v2.23.2';
  var REPO_API = 'https://api.github.com/repos/dolfbarr/birthseed/releases/latest';
  var RELEASES_PAGE = 'https://github.com/dolfbarr/birthseed/releases';

  // Paired Light Editorial & Obsidian Dark v2.23.2 screenshots.
  // Swaps cleanly on BOTH OS prefers-color-scheme changes and manual theme toggle clicks.
  var SHOTS = {
    story: {
      light: './assets/shots/desktop_story_light.png',
      dark: './assets/shots/desktop_story_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed v2.23.2 Desktop Workstation Life Book and Monthly Focus view',
      altRu: 'Рабочая станция Birthseed v2.23.2 — Книга жизни и ежемесячный фокус',
      captionEn: 'Workstation Story & Monthly Focus · Editorial Life Book, 24-month trend delta, and five-pillar vital causality.',
      captionRu: 'Книга жизни и фокус месяца · Редакционная хроника, 24-месячный тренд и диагностика здоровья и стресса.'
    },
    world: {
      light: './assets/shots/desktop_world_light.png',
      dark: './assets/shots/desktop_world_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed Natural Earth 110m 186-Country Vector World Map',
      altRu: 'Векторная карта мира Natural Earth 110m на 186 стран в Birthseed',
      captionEn: 'Natural Earth 110m Vector Map · 186 countries, macro GDP, CPI inflation, stability overlays, and visa checks.',
      captionRu: 'Векторная карта Natural Earth 110m · 186 стран, ВВП, инфляция, стабильность и проверка виз.'
    },
    money: {
      light: './assets/shots/desktop_money_light.png',
      dark: './assets/shots/desktop_money_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed Cashflow Waterfall and Progressive Income Tax analytics',
      altRu: 'Аналитика денежного потока и прогрессивных налогов Birthseed',
      captionEn: 'Cashflow & Progressive Taxes · Monthly income waterfall, savings rate, FIRE horizon, and 128-bit SFC ledger.',
      captionRu: 'Денежный поток и налоги · Структура доходов и расходов, норма сбережений, горизонт FIRE и учёт SFC.'
    },
    life: {
      light: './assets/shots/desktop_life_light.png',
      dark: './assets/shots/desktop_life_dark.png',
      w: 1280,
      h: 800,
      altEn: 'Birthseed Character Profile, Identity, and Languages panel',
      altRu: 'Профиль персонажа, идентичность и языки Birthseed',
      captionEn: 'Profile & Identity · Acquired CEFR languages, innate attributes, living standard, and life rhythm.',
      captionRu: 'Профиль и идентичность · Освоенные языки CEFR, врождённые задатки, уровень жизни и недельный ритм.'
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

  var I18N = {
    en: {
      'nav.skip': 'Skip to main content',
      'nav.features': 'Features',
      'nav.showcase': 'Showcase',
      'nav.demo': 'Live Demo',
      'nav.downloads': 'Downloads',
      'nav.privacy': 'Privacy',
      'nav.menu': 'Menu',
      'nav.back': 'Back to Portal',
      'hero.eyebrow': 'OFFLINE · DETERMINISTIC · PURE-GO ENGINE',
      'hero.title': 'Live any life on Earth — grounded in real world data',
      'hero.lead': 'Simulate an entire human lifespan and multi-generation dynasty inside the offline Birthseed Desktop App. Powered by a deterministic pure-Go engine with double-entry Stock-Flow-Consistent monthly accounting, progressive taxes, 175+ careers, and branching SQLite timelines.',
      'cta.playDemo': 'Try Live Browser Demo',
      'hero.allInstallers': 'All platforms & SHA-256',
      'hero.previewTitle': 'Birthseed Desktop Workstation · v2.23.2',
      'hero.autoAdapt': 'Auto-adapts to Light & Dark',
      'm1.kicker': 'WORLD COVERAGE',
      'm1.val': '186 Countries',
      'm1.sub': '1,116 cities · UN WPP 2024 weights',
      'm2.kicker': 'GEOGRAPHY',
      'm2.val': 'Natural Earth',
      'm2.sub': '110m vector choropleth · 31 microstates',
      'm3.kicker': 'RUNTIME',
      'm3.val': '100% Offline',
      'm3.sub': 'Deterministic pure-Go · zero telemetry',
      'm4.kicker': 'ECONOMY',
      'm4.val': '128-Bit SFC',
      'm4.sub': 'Stock-flow double-entry verified every tick',
      'feat.kicker': 'CORE SIMULATION PILLARS',
      'feat.title': 'Built like an analytical instrument, played like a novel',
      'feat.sub': 'Every life event, monthly balance sheet, and cross-border relocation resolves through transparent, reproducible rules calibrated to open international datasets.',
      'f1.title': 'Monthly Focus & Life Rhythm',
      'f1.body': 'Steer each month across Career, Study, Social Connections, Side Projects, and Rest. Balance weekly load, living standards, and five-pillar vital causality without micromanaging spreadsheets.',
      'f1.t1': '175+ Careers',
      'f1.t2': 'Age-Adapted Agency',
      'f1.t3': 'Vital Causality',
      'f2.title': 'Global Mobility & Natural Earth Map',
      'f2.body': 'Explore an interactive Natural Earth 110m vector world map spanning 186 sovereign economies. Compare GDP growth, CPI inflation, stability, visa treaties, and purchasing-power living costs before relocating.',
      'f2.t1': '174 Country Polygons',
      'f2.t2': 'Visa & City Planners',
      'f2.t3': 'PPP 2026 Constant Prices',
      'f3.title': 'Decision Dilemmas & What-If Branches',
      'f3.body': 'Confront consequential life crossroads inside a focused decision modal with clear impact previews. Fork any moment into an alternate SQLite WAL timeline branch and diff outcomes side by side.',
      'f3.t1': 'SQLite WAL Branches',
      'f3.t2': 'Deterministic Replays',
      'f3.t3': 'Ironman & Scenarios',
      'f4.title': 'Literary Life Book & PDF Album',
      'f4.body': 'Watch every milestone weave into a bilingual EN / RU narrative chronicle with personal memoir notes and bookmarked moments. Export complete biographies as print-ready PDF albums, Markdown, or structured JSON.',
      'f4.t1': 'Print-Ready PDF',
      'f4.t2': 'Markdown & JSON',
      'f4.t3': 'Full EN / RU Parity',
      's1.kicker': 'LIVE ENGINE CAPTURES',
      's1.title': 'Desktop Workstation & Terminal TUI',
      's1.sub': 'Captured directly from Birthseed v2.23.2. Toggle Light or Dark mode in the navigation bar to preview paired Editorial Light and Obsidian Dark themes.',
      'tab.story': 'Chronicle & Focus',
      'tab.world': 'Natural Earth Map',
      'tab.money': 'Cashflow & Taxes',
      'tab.life': 'Profile & Identity',
      'tab.ru': 'Russian Interface',
      'tab.tui': 'Terminal TUI',
      'dl.kicker': 'RELEASES & VERIFICATION',
      'dl.title': 'Download Birthseed',
      'dl.sub': 'Install the native Desktop App for the full visual workstation, or grab the single-file pure-Go binary for Terminal TUI, headless JSON-RPC, and Mod SDK tooling.',
      'dl.desktopHeading': 'Desktop App',
      'dl.recommended': 'Recommended',
      'dl.desktopMeta': 'Electron + Bundled Go Engine',
      'dl.yourOs': 'Your OS',
      'dl.linuxDesc': 'Portable AppImage plus native Debian, Ubuntu, Fedora, and openSUSE packages. Runs offline on X11, Wayland, and SteamOS.',
      'dl.macDesc': 'Native disk image and portable zip bundle with automatic macOS Light and Dark appearance sync.',
      'dl.winDesc': 'Per-user NSIS Setup installer and zero-install portable zip archive for Windows 10 and Windows 11.',
      'dl.cliHeading': 'Terminal CLI & Mod SDK',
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
      'priv.badge': 'v2.23.2 Clean-Room · Zero Outbound Telemetry',
      'priv.title': 'Privacy Policy — Birthseed Offline Desktop & Terminal App',
      'priv.meta': 'Effective 2026-12-22 · Pure-Go Deterministic Binary · Outbound Network: None',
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
      'priv.s5.item1': 'Optional UI Preferences: The portal may store birthseed_lang and birthseed_theme in browser localStorage strictly to keep your language and theme choice across visits.',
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
      'nav.privacy': 'Приватность',
      'nav.menu': 'Меню',
      'nav.back': 'Назад на портал',
      'hero.eyebrow': 'ОФЛАЙН · ДЕТЕРМИНИЗМ · ДВИЖОК НА GO',
      'hero.title': 'Проживите любую жизнь на Земле — на реальных мировых данных',
      'hero.lead': 'Пройдите полную человеческую жизнь и династию в офлайн-приложении Birthseed Desktop. Внутри — детерминированный чистый Go-движок со строгой двойной записью SFC, прогрессивными налогами, 175+ карьерами и ветвящимися таймлайнами SQLite.',
      'cta.playDemo': 'Открыть демо в браузере',
      'hero.allInstallers': 'Все платформы и SHA-256',
      'hero.previewTitle': 'Рабочая станция Birthseed · v2.23.2',
      'hero.autoAdapt': 'Автоадаптация светлой и тёмной темы',
      'm1.kicker': 'ОХВАТ МИРА',
      'm1.val': '186 стран',
      'm1.sub': '1 116 городов · веса ООН WPP 2024',
      'm2.kicker': 'ГЕОГРАФИЯ',
      'm2.val': 'Natural Earth',
      'm2.sub': 'Векторная карта 110m · 31 микрогосударство',
      'm3.kicker': 'РАБОТА ОФЛАЙН',
      'm3.val': '100% Офлайн',
      'm3.sub': 'Детерминированный Go · без телеметрии',
      'm4.kicker': 'ЭКОНОМИКА',
      'm4.val': '128-бит SFC',
      'm4.sub': 'Двойная запись проверяется на каждом шаге',
      'feat.kicker': 'КЛЮЧЕВЫЕ СИСТЕМЫ',
      'feat.title': 'Точность аналитической станции и глубина живой биографии',
      'feat.sub': 'Каждое жизненное событие, месячный бюджет и переезд за границу рассчитываются по прозрачным воспроизводимым правилам на базе открытых мировых датасетов.',
      'f1.title': 'Фокус месяца и ритм жизни',
      'f1.body': 'Направляйте каждый месяц на карьеру, учёбу, связи, сторонние проекты или восстановление. Балансируйте недельную нагрузку, уровень жизни и пять факторов самочувствия без рутины таблиц.',
      'f1.t1': '175+ карьер',
      'f1.t2': 'Возрастная автономия',
      'f1.t3': 'Причины состояния',
      'f2.title': 'Глобальная мобильность и карта Natural Earth',
      'f2.body': 'Исследуйте интерактивную векторную карту мира Natural Earth 110m по 186 странам. Сравнивайте рост ВВП, инфляцию, стабильность, визовые правила и стоимость жизни по ППС перед переездом.',
      'f2.t1': '174 полигона стран',
      'f2.t2': 'Планировщики виз и городов',
      'f2.t3': 'Постоянные цены 2026 ППС',
      'f3.title': 'Дилеммы решений и ветвление сценариев',
      'f3.body': 'Принимайте ключевые жизненные решения в сфокусированном окне с прозрачным предпросмотром последствий. Создавайте альтернативные ветки в SQLite WAL и сравнивайте исходы.',
      'f3.t1': 'Ветки SQLite WAL',
      'f3.t2': 'Воспроизводимые реплеи',
      'f3.t3': 'Ironman и сценарии',
      'f4.title': 'Литературная Книга жизни и PDF-альбом',
      'f4.body': 'Наблюдайте, как вехи складываются в двуязычную хронику EN / RU с личными заметками и закладками. Экспортируйте готовые биографии в печатный PDF-альбом, Markdown или JSON.',
      'f4.t1': 'Печатный PDF-альбом',
      'f4.t2': 'Markdown и JSON',
      'f4.t3': 'Полный паритет EN / RU',
      's1.kicker': 'СНИМКИ РАБОЧЕГО ДВИЖКА',
      's1.title': 'Десктопная станция и терминальный TUI',
      's1.sub': 'Реальные снимки Birthseed v2.23.2. Переключайте светлую и тёмную тему в шапке, чтобы увидеть парные палитры Light Editorial и Obsidian Dark.',
      'tab.story': 'Хроника и фокус',
      'tab.world': 'Карта Natural Earth',
      'tab.money': 'Финансы и налоги',
      'tab.life': 'Профиль и идентичность',
      'tab.ru': 'Русский интерфейс',
      'tab.tui': 'Терминал TUI',
      'dl.kicker': 'РЕЛИЗЫ И ПРОВЕРКА',
      'dl.title': 'Скачать Birthseed',
      'dl.sub': 'Установите нативное десктопное приложение для полной графической станции или скачайте автономный Go-бинарник для терминала, JSON-RPC и Mod SDK.',
      'dl.desktopHeading': 'Десктопное приложение',
      'dl.recommended': 'Рекомендуется',
      'dl.desktopMeta': 'Electron + встроенный Go-движок',
      'dl.yourOs': 'Ваша ОС',
      'dl.linuxDesc': 'Портативный AppImage и нативные пакеты для Debian, Ubuntu, Fedora и openSUSE. Работает офлайн на X11, Wayland и SteamOS.',
      'dl.macDesc': 'Образ диска .dmg и портативный архив .zip с автоматической синхронизацией светлой и тёмной темы macOS.',
      'dl.winDesc': 'Пользовательский установщик NSIS и портативный архив .zip без установки для Windows 10 и Windows 11.',
      'dl.cliHeading': 'Терминальный CLI и Mod SDK',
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
      'priv.badge': 'v2.23.2 Чистые данные · Ноль исходящей телеметрии',
      'priv.title': 'Политика приватности — Офлайн-приложение Birthseed',
      'priv.meta': 'Действует с 2026-12-22 · Чистый Go-бинарник · Исходящая сеть: отсутствует',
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
      'priv.s5.item1': 'Необязательные настройки интерфейса: сайт может сохранять birthseed_lang и birthseed_theme в localStorage браузера только для запоминания выбранного языка и темы.',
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
    desktopArch: {
      linux: detected.os === 'linux' ? detected.arch : 'x64',
      darwin: detected.os === 'darwin' ? detected.arch : 'arm64',
      windows: detected.os === 'windows' ? detected.arch : 'x64'
    },
    cliOs: detected.os,
    shotKey: 'story',
    assets: {}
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

  function desktopArtifacts(os, arch) {
    var t = state.tag;
    if (os === 'linux') {
      var appImgArch = arch === 'x64' ? 'x86_64' : arch;
      var debArch = arch === 'x64' ? 'amd64' : arch;
      var rpmArch = arch === 'x64' ? 'x86_64' : (arch === 'arm64' ? 'aarch64' : arch);
      return {
        primaryFile: 'birthseed_' + t + '_linux_' + appImgArch + '.AppImage',
        primaryLblEn: 'AppImage',
        primaryLblRu: 'AppImage',
        secondaryFile: 'birthseed_' + t + '_linux_' + debArch + '.deb',
        secondaryLblEn: '.deb',
        secondaryLblRu: '.deb',
        tertiaryFile: 'birthseed_' + t + '_linux_' + rpmArch + '.rpm',
        tertiaryLblEn: '.rpm',
        tertiaryLblRu: '.rpm',
        osLabel: 'Linux'
      };
    }
    if (os === 'darwin') {
      return {
        primaryFile: 'birthseed_' + t + '_macos_' + arch + '.dmg',
        primaryLblEn: 'Download .dmg',
        primaryLblRu: 'Скачать .dmg',
        secondaryFile: 'birthseed_' + t + '_macos_' + arch + '.zip',
        secondaryLblEn: 'Portable .zip',
        secondaryLblRu: 'Архив .zip',
        osLabel: 'macOS'
      };
    }
    return {
      primaryFile: 'birthseed_' + t + '_windows_' + arch + '_setup.exe',
      primaryLblEn: 'Installer .exe',
      primaryLblRu: 'Установщик .exe',
      secondaryFile: 'birthseed_' + t + '_windows_' + arch + '.zip',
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

    // 1. Update Hero preview screenshot (light/dark + EN/RU aware)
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

    // 2. Sync any other declarative [data-shot-light][data-shot-dark] images
    document.querySelectorAll('img[data-shot-light][data-shot-dark]').forEach(function (img) {
      if (img.id === 'hero-preview-img' || img.id === 'tui-preview-img') return;
      var next = mode === 'dark' ? img.getAttribute('data-shot-dark') : img.getAttribute('data-shot-light');
      if (next && img.getAttribute('src') !== next) img.setAttribute('src', next);
    });

    // 3. Update active Showcase tab image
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
    if (state.theme === 'dark' || state.theme === 'light') {
      document.documentElement.setAttribute('data-theme', state.theme);
      safeStorageSet('birthseed_theme', state.theme);
    } else {
      document.documentElement.removeAttribute('data-theme');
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

  function updateDownloads() {
    var isRu = state.lang === 'ru';
    var detOS = state.detectedTarget.os;
    var detArch = state.desktopArch[detOS] || state.detectedTarget.arch;
    var detArt = desktopArtifacts(detOS, detArch);

    ['release-tag', 'nav-version-pill', 'footer-version-pill'].forEach(function (id) {
      var el = document.getElementById(id);
      if (el) el.textContent = state.tag;
    });

    // 1. Primary Hero CTA -> Detected OS Electron Desktop App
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
      if (detOS === 'linux') {
        heroNote.textContent = 'Linux ' + detArch + ' · AppImage · .deb · .rpm · macOS · Windows · ' + state.tag;
      } else if (detOS === 'darwin') {
        heroNote.textContent = 'macOS ' + detArch + ' · .dmg · .zip · Linux · Windows · ' + state.tag;
      } else {
        heroNote.textContent = 'Windows ' + detArch + ' · Setup .exe · .zip · Linux · macOS · ' + state.tag;
      }
    }

    var detLbl = document.getElementById('detected-label');
    if (detLbl) {
      detLbl.textContent = (isRu ? 'Определена ОС · ' : 'Detected OS · ') + detArt.osLabel + ' ' + detArch;
    }

    // 2. Tier 1: 3 Equal Side-by-Side Desktop App OS Cards
    ['linux', 'darwin', 'windows'].forEach(function (os) {
      var card = document.querySelector('[data-desktop-os="' + os + '"]');
      var recBadge = document.querySelector('[data-rec-badge="' + os + '"]');
      var arch = state.desktopArch[os] || (os === 'darwin' ? 'arm64' : 'x64');
      var art = desktopArtifacts(os, arch);

      if (card) card.classList.toggle('is-detected', os === detOS);
      if (recBadge) recBadge.style.display = (os === detOS) ? 'inline-flex' : 'none';

      document.querySelectorAll('[data-card-arch^="' + os + ':"]').forEach(function (btn) {
        var bArch = btn.getAttribute('data-card-arch').split(':')[1];
        btn.classList.toggle('is-active', bArch === arch);
      });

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
      }
      var tBtn = document.querySelector('[data-desktop-tertiary="' + os + '"]');
      if (tBtn && art.tertiaryFile) {
        tBtn.href = releaseAssetURL(art.tertiaryFile);
        var tSpan = tBtn.querySelector('span');
        if (tSpan) tSpan.textContent = isRu ? art.tertiaryLblRu : art.tertiaryLblEn;
      }
      var fEl = document.querySelector('[data-desktop-file="' + os + '"]');
      if (fEl) fEl.textContent = art.primaryFile;
      var szEl = document.querySelector('[data-desktop-size="' + os + '"]');
      if (szEl) szEl.textContent = formatBytes(state.assets[art.primaryFile] && state.assets[art.primaryFile].size);
    });

    // 3. Tier 2: Terminal CLI & Mod SDK — Clean OS Selector Tabs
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

    // 4. Quick-Start CLI snippet synced with selected CLI OS tab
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

    // 5. SHA-256 Verification Accordion links & command
    var shaCmdEl = document.getElementById('sha-cmd');
    if (shaCmdEl) shaCmdEl.textContent = verifyCommandForOS(activeCliOs);

    var shaLink = document.getElementById('sha-file-link');
    if (shaLink) shaLink.href = releaseAssetURL('SHA256SUMS.txt');
    var sigLink = document.getElementById('sigstore-link');
    if (sigLink) sigLink.href = releaseAssetURL('SHA256SUMS.txt.sigstore.json');
    var sbomLink = document.getElementById('sbom-link');
    if (sbomLink) sbomLink.href = releaseAssetURL('birthseed_' + state.tag + '.cdx.json');
    var sdkLink = document.getElementById('sdk-link');
    if (sdkLink) {
      var sdkFile = 'birthseed_' + state.tag + '_sdk.tar.gz';
      sdkLink.href = releaseAssetURL(sdkFile);
      sdkLink.textContent = sdkFile;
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

    // Live OS prefers-color-scheme auto-swap (CSS + every screenshot on page)
    if (window.matchMedia) {
      var mq = window.matchMedia('(prefers-color-scheme: dark)');
      if (typeof mq.addEventListener === 'function') {
        mq.addEventListener('change', function () {
          if (state.theme === 'auto') {
            updateThemeControls();
            updateThemeSyncedScreenshots();
          }
        });
      }
    }

    document.querySelectorAll('[data-card-arch]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var parts = btn.getAttribute('data-card-arch').split(':');
        if (parts.length === 2) {
          state.desktopArch[parts[0]] = parts[1];
          updateDownloads();
        }
      });
    });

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

  function parseSemver(tag) {
    var m = String(tag || '').match(/(\d+)\.(\d+)\.(\d+)/);
    return m ? [parseInt(m[1], 10), parseInt(m[2], 10), parseInt(m[3], 10)] : [0, 0, 0];
  }

  function compareSemver(a, b) {
    var pa = parseSemver(a);
    var pb = parseSemver(b);
    for (var i = 0; i < 3; i++) {
      if (pa[i] !== pb[i]) return pa[i] - pb[i];
    }
    return 0;
  }

  function fetchLatestRelease() {
    if (!document.getElementById('release-matrix') || typeof fetch !== 'function') return;
    fetch(REPO_API, { headers: { Accept: 'application/vnd.github+json' } })
      .then(function (r) { if (!r.ok) throw new Error('HTTP ' + r.status); return r.json(); })
      .then(function (rel) {
        if (!rel || !rel.tag_name) return;
        if (compareSemver(rel.tag_name, DEFAULT_TAG) < 0) return;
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
        updateDownloads();
      })
      .catch(function () { /* keep static v2.23.2 fallback cleanly */ });
  }

  updateLangControls();
  updateThemeControls();
  updateDownloads();
  updateThemeSyncedScreenshots();
  wireControls();
  fetchLatestRelease();
})();
