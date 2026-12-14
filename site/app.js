(function () {
  'use strict';

  var DEFAULT_TAG = 'v1.0.6';
  var REPO_API = 'https://api.github.com/repos/dolfbarr/birthseed/releases/latest';
  var RELEASES_PAGE = 'https://github.com/dolfbarr/birthseed/releases';
  var SHA_CMD = 'sha256sum -c SHA256SUMS.txt --ignore-missing';

  var SHOTS = {
    desk_en: {
      src: './assets/shots/desk_en.png',
      alt: 'Birthseed 3-Pane Life Desk TUI with Inspect Drawer in Obsidian Dark theme',
      captionEn: 'Life Desk (120x36, EN) · About You, Life Story chronicle & contextual Inspect Drawer [i].',
      captionRu: 'Главный экран (120x36, EN) · Профиль, хроника жизни и контекстный инспектор [i].',
      meta: 'SHOT: desk_en.png · 1236x852'
    },
    desk_light: {
      src: './assets/shots/desk_light.png',
      alt: 'Birthseed 3-Pane Life Desk TUI in Light Terminal Polarity',
      captionEn: 'Light Terminal Polarity (120x36, EN) · High-contrast daylight surface tokens.',
      captionRu: 'Светлая палитра (120x36, EN) · Контрастная дневная тема терминала.',
      meta: 'SHOT: desk_light.png · 1236x852'
    },
    desk_okabe: {
      src: './assets/shots/desk_okabe_ito.png',
      alt: 'Birthseed Life Desk rendered with Okabe-Ito colorblind-safe palette',
      captionEn: 'Okabe-Ito Palette (120x36, EN) · Colorblind-safe semantic status & graph hues.',
      captionRu: 'Палитра Окабэ–Ито (120x36, EN) · Цветобезопасные семантические индикаторы.',
      meta: 'SHOT: desk_okabe_ito.png · 1236x852'
    },
    markets: {
      src: './assets/shots/markets.png',
      alt: 'Birthseed Pro Markets view showing equities, sparklines, sovereign bonds and selected asset footer',
      captionEn: 'Pro Markets (120x36, EN) · Equities, 24m sparklines, bonds, CDs, VC/PE & pinned asset summary.',
      captionRu: 'Про-рынки (120x36, EN) · Акции, спарклайны, облигации, депозиты и сводка по активу.',
      meta: 'SHOT: markets.png · 1236x852'
    },
    preview: {
      src: './assets/shots/preview.png',
      alt: 'Birthseed Action Preview modal displaying deterministic deltas and odds breakdown',
      captionEn: 'Action Preview (120x36, EN) · Transparent guaranteed deltas, probability drivers & branch outcomes.',
      captionRu: 'Предпросмотр действия (120x36, EN) · Точные дельты, факторы шансов и исходы.',
      meta: 'SHOT: preview.png · 1236x852'
    },
    vital: {
      src: './assets/shots/vital_inspector.png',
      alt: 'Birthseed [W] Vital and Status Causality Inspector showing 4-column summary and drivers',
      captionEn: 'Vital & Status Inspector [W] (120x36, EN) · Bio-age, Stress equilibrium (55/78/95), BW & drivers.',
      captionRu: 'Инспектор здоровья [W] (120x36, EN) · Биовозраст, равновесие стресса (55/78/95) и нагрузка.',
      meta: 'SHOT: vital_inspector.png · 1236x852'
    },
    launch: {
      src: './assets/shots/launch_en.png',
      alt: 'Birthseed 186-country and 1,116-city Sandbox birthplace explorer with custom overrides',
      captionEn: '186-Country Explorer (120x36, EN) · Weighted UN WPP birth distribution & custom origin overrides.',
      captionRu: 'Выбор страны из 186 (120x36, EN) · Мировое распределение рождений и настройки старта.',
      meta: 'SHOT: launch_en.png · 1236x852'
    },
    desk_ru: {
      src: './assets/shots/desk_ru.png',
      alt: 'Birthseed full Russian Cyrillic interface showing inflected Chronicle and localized HUD',
      captionEn: 'Russian Localization (120x36, RU) · Full Cyrillic HUD, declensions & morphology-aware Chronicle.',
      captionRu: 'Русская локализация (120x36, RU) · Полная кириллица, склонения ролей и хроника.',
      meta: 'SHOT: desk_ru.png · 1236x852'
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
      'hero.eyebrow': 'OFFLINE · DETERMINISTIC · PURE-GO LIFE SIMULATION',
      'hero.title': 'One Seed. 186 Countries. Every Month Accounted For.',
      'hero.lead': 'Simulate an entire human lifespan from Age 0 through multi-generation dynasty succession. Built on a double-entry Stock-Flow-Consistent (SFC) monthly economy, deterministic PRNG seeding, and embedded SQLite branching timelines.',
      'chip.countries': '[186 Countries & Territories]',
      'chip.cities': '[1,116 Real Cities]',
      'chip.careers': '[175+ Careers]',
      'chip.sqlite': '[SQLite Branching Timelines]',
      'cta.downloadLatest': '[ ↓ Download Latest ]',
      'cta.inspectTui': '[Inspect TUI Showcase]',
      'tbl.os': 'OS',
      'tbl.arch': 'Arch',
      'tbl.artifact': 'Artifact',
      'tbl.size': 'Size',
      'dl.checksums': '[SHA256SUMS.txt]',
      'dl.copySha': '[Copy SHA256]',
      'dl.copiedSha': '[Copied]',
      'dl.meta': 'Zero telemetry · Pure Go static binary',
      'dl.allReleases': '[All GitHub Releases]',
      's1.title': '[01] Live TUI Showcase',
      's1.spec': '120x36 TERMINAL VIEWPORT · BUBBLETEA RENDER',
      'tab.deskEn': '[Life Desk 3-Pane]',
      'tab.light': '[Light Polarity]',
      'tab.okabe': '[Okabe-Ito]',
      'tab.markets': '[Pro Markets]',
      'tab.preview': '[Action Preview]',
      'tab.vital': '[Vital Inspector W]',
      'tab.launch': '[186-Country Launch]',
      'tab.ru': '[RU Cyrillic]',
      's1.railLead': '┃ 3-Pane TUI Architecture:',
      's1.railBody': 'Every monthly tick executes a deterministic state transition, commits double-entry ledger rows to SQLite, and refreshes the 120x36 Bubbletea TUI viewport.',
      's2.title': '[02] Simulation Architecture',
      'c1.title': '1. 186 Countries & 1,116 Cities',
      'c1.body': 'Macroeconomic baselines, tax brackets, purchasing power parity, and local cost-of-living indices modeled across 1,116 real municipalities weighted by UN WPP 2024 births.',
      'c2.title': '2. 1-Month SFC Economy',
      'c2.body': 'Strict double-entry Stock-Flow-Consistent accounting. Every unit of salary, tax, rent, dividend, and debt service reconciles identically across ledgers.',
      'c3.title': '3. 175+ Careers & Ladders',
      'c3.body': 'Dual contributor and management progression tracks, credential gates, industry cycles, private practices, and skill-decay curves across 8 sectors.',
      'c4.title': '4. [W] Vital Causality & Fair Odds',
      'c4.body': 'Inspectable probability log-odds and causal modifiers. Press [W] at any point to audit bio-age drivers, stress equilibrium, bandwidth load, and promotion odds.',
      'c5.title': '5. SQLite Timelines & EN/RU Chronicles',
      'c5.body': 'Branch your life at any month into an isolated WAL SQLite timeline diff. Built-in bilingual English and morphologically inflected Russian Life Book generation.',
      'c6.title': '6. Clean-Room Open Data & Accessibility',
      'c6.body': 'Compiled from verified commercial-safe open datasets. Ships with Okabe-Ito colorblind-safe palettes, WCAG AAA contrast polarity, full NO_COLOR compliance, and --ascii drawing.',
      's3.title': '[03] Quick-Start & CLI Reference',
      'cli.colFlag': 'Flag',
      'cli.colValues': 'Values',
      'cli.colDesc': 'Description',
      'cli.lang': 'Set UI, Chronicle & Life Book language',
      'cli.theme': 'Select terminal polarity theme',
      'cli.color': 'Select accessible semantic palette',
      'cli.mouse': 'Disable terminal mouse capture for text selection',
      'cli.ascii': 'Force 7-bit ASCII borders & sparklines',
      'cli.dataDir': 'Set custom SQLite state dir or disable disk saves',
      'cli.licenses': 'Print bundled EULA, notices & Privacy Policy',
      's4.title': '[04] Roadmap (v1.0.x -> v2.1.0)',
      'rm.colRelease': 'Release',
      'rm.colStatus': 'Status',
      'rm.colMilestone': 'Milestone',
      'rm.colScope': 'Scope & Deliverables',
      'rm.shipped': '[SHIPPED]',
      'rm.planned': '[PLANNED]',
      'rm.m10': 'Clean-Room Foundation',
      'rm.d10': '186 countries, 1,116 cities, SFC ledger, [W] vital inspector, open-data clean-room & Birthseed portal.',
      'rm.m11': 'Regulated Med & Law',
      'rm.d11': 'Pre-med, residency match, surgical board certification, legal bar/clerkship tracks, judiciary & malpractice liability.',
      'rm.m12': 'Predispositions & Affinity',
      'rm.d12': '7 latent heritable predispositions, socioeconomic university crossroads, campus storylets & organic vocation gravity.',
      'rm.m13': 'Parenting & Dynasty Saga',
      'rm.d13': 'Active minor parenting, schooling, custody, elder care & deeper multi-generation Life Book chronicles.',
      'rm.m14': 'Business & Geopolitics',
      'rm.d14': 'Post-IPO public firms, 2/20 family office carry, land dev/HELOC, estate waterfalls, sanctions & diaspora networks.',
      'rm.m15': 'Espionage, Mod SDK & GUI',
      'rm.d15': 'Secrets & intrigue (v1.5), decision planners & scenarios (v1.6), wire Mod SDK (v2.0), Desktop Companion (v2.1).',
      'footer.copy': '© 2026 Birthseed · Dolf Barr. Deterministic Pure-Go Simulation Engine.',
      'footer.disclaimer': 'Source-Available License (LICENSE / EULA.txt) · Fiction & Non-Advice Disclaimer: Simulation outputs are synthetic and not financial, medical, or legal advice.',
      'footer.privacy': 'Privacy Policy',
      'footer.license': 'Source License',
      'footer.notices': 'Third-Party Notices',
      'priv.badge': '[v1.0.5+ Clean-Room · Zero Telemetry]',
      'priv.title': 'Privacy Policy — Birthseed (Offline Desktop & Terminal Application)',
      'priv.meta': 'EFFECTIVE_DATE: 2026-12-14  |  ENGINE: Pure-Go Deterministic Binary  |  NETWORK_PERM: NONE',
      'priv.s1.title': '01. Strict Offline Execution & Zero Telemetry',
      'priv.s1.body': 'Birthseed is engineered as an offline, deterministic simulation binary (cmd/birthseed). Once downloaded and verified, the terminal application operates strictly offline without requiring an internet connection or user account.',
      'priv.s1.calloutTitle': '┃ ZERO_TELEMETRY_GUARANTEE',
      'priv.s1.calloutBody': 'The compiled Birthseed runtime collects zero telemetry, zero analytics, zero crash dumps, and zero personal identifiers, and makes zero outbound network connections (net/http and net.Dial are unused across simulation and TUI packages).',
      'priv.s2.title': '02. Local Files Stored on Your Device',
      'priv.s2.body': 'Configuration, save timelines, and voluntary exports stay strictly on your local filesystem inside standard XDG directories (0750 directories, 0600 files). Pass --no-config --data-dir=off --log-file=off to run statelessly with zero disk writes.',
      'priv.tbl.purpose': 'PURPOSE',
      'priv.tbl.retention': 'RETENTION',
      'priv.row1.purpose': 'User settings, UI locale, theme polarity, colorblind mode, and Auto-Invest rules (0600).',
      'priv.row1.ret': 'Persistent until deleted',
      'priv.row2.purpose': 'Local SQLite WAL database storing world seeds and branched timeline keyframes (TRUNCATE on exit).',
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
      'hero.eyebrow': 'ОФФЛАЙН · ДЕТЕРМИНИРОВАННЫЙ · PURE-GO СИМУЛЯТОР ЖИЗНИ',
      'hero.title': 'Один сид. 186 стран. Учтён каждый месяц.',
      'hero.lead': 'Пройдите полный жизненный цикл с возраста 0 лет до смены поколений династии. Двойная запись в Stock-Flow-Consistent (SFC) экономике, детерминированный ГПСЧ и ветвящиеся таймлайны в SQLite.',
      'chip.countries': '[186 стран и территорий]',
      'chip.cities': '[1 116 реальных городов]',
      'chip.careers': '[175+ профессий]',
      'chip.sqlite': '[Ветки в SQLite]',
      'cta.downloadLatest': '[ ↓ Скачать релиз ]',
      'cta.inspectTui': '[Смотреть интерфейс]',
      'tbl.os': 'ОС',
      'tbl.arch': 'Арх.',
      'tbl.artifact': 'Архив',
      'tbl.size': 'Размер',
      'dl.checksums': '[SHA256SUMS.txt]',
      'dl.copySha': '[Копировать SHA256]',
      'dl.copiedSha': '[Скопировано]',
      'dl.meta': 'Ноль телеметрии · Статический Go-бинарник',
      'dl.allReleases': '[Все релизы GitHub]',
      's1.title': '[01] Галерея интерфейса TUI',
      's1.spec': 'СЕТКА ТЕРМИНАЛА 120x36 · BUBBLETEA',
      'tab.deskEn': '[Главный экран 3-Pane]',
      'tab.light': '[Светлая тема]',
      'tab.okabe': '[Окабэ–Ито]',
      'tab.markets': '[Рынки]',
      'tab.preview': '[Предпросмотр]',
      'tab.vital': '[Инспектор W]',
      'tab.launch': '[Выбор из 186 стран]',
      'tab.ru': '[Кириллица RU]',
      's1.railLead': '┃ Трёхпанельная архитектура TUI:',
      's1.railBody': 'Каждый месячный тик выполняет детерминированный переход состояния, фиксирует проводки двойной записи в SQLite и обновляет терминал 120x36.',
      's2.title': '[02] Архитектура симуляции',
      'c1.title': '1. 186 стран и 1 116 городов',
      'c1.body': 'Макропоказатели, налоговые шкалы, ППС и локальная стоимость жизни в 1 116 реальных городах по демографическим весам ООН (UN WPP 2024).',
      'c2.title': '2. Месячная SFC-экономика',
      'c2.body': 'Строгий учёт с двойной записью: зарплаты, налоги, аренда, дивиденды и обслуживание долга сходятся по балансу без погрешностей.',
      'c3.title': '3. 175+ профессий и треков',
      'c3.body': 'Ветки специалистов и руководителей, лицензии, циклы отраслей, частная практика и деградация навыков в 8 секторах экономики.',
      'c4.title': '4. [W] Инспектор здоровья и шансов',
      'c4.body': 'Прозрачный разбор лог-шансов и причинных факторов. Нажмите [W], чтобы проверить биовозраст, равновесие стресса, нагрузку и карьерные шансы.',
      'c5.title': '5. Таймлайны SQLite и хроника EN/RU',
      'c5.body': 'Ветвление жизни в любом месяце через SQLite WAL с diff-сравнением. Литературная Книга жизни на английском и склоняемом русском языке.',
      'c6.title': '6. Открытые датасеты и доступность',
      'c6.body': 'Сборка на коммерчески чистых открытых данных. Палитра Окабэ–Ито, контрастная тема AAA, поддержка NO_COLOR и режим --ascii.',
      's3.title': '[03] Быстрый старт и флаги CLI',
      'cli.colFlag': 'Флаг',
      'cli.colValues': 'Значения',
      'cli.colDesc': 'Назначение',
      'cli.lang': 'Язык интерфейса, хроники и Книги жизни',
      'cli.theme': 'Полярность темы терминала',
      'cli.color': 'Выбор доступной цветовой палитры',
      'cli.mouse': 'Отключить перехват мыши для выделения текста',
      'cli.ascii': 'Принудительные 7-битные ASCII-рамки',
      'cli.dataDir': 'Каталог базы SQLite или отключение записи',
      'cli.licenses': 'Вывести лицензии, EULA и политику приватности',
      's4.title': '[04] Дорожная карта (v1.0.x -> v2.1.0)',
      'rm.colRelease': 'Релиз',
      'rm.colStatus': 'Статус',
      'rm.colMilestone': 'Веха',
      'rm.colScope': 'Состав и цели',
      'rm.shipped': '[ВЫПУЩЕНО]',
      'rm.planned': '[В ПЛАНЕ]',
      'rm.m10': 'Clean-Room база',
      'rm.d10': '186 стран, 1 116 городов, SFC-баланс, инспектор [W], чистые датасеты и портал Birthseed.',
      'rm.m11': 'Медицина и право',
      'rm.d11': 'Ординатура, хирургические и судебные треки, адвокатура, судейство и ответственность за ошибки.',
      'rm.m12': 'Предрасположенности',
      'rm.d12': '7 наследуемых склонностей, социоэкономические развилки образования и органический выбор пути.',
      'rm.m13': 'Семья и династии',
      'rm.d13': 'Активное воспитание детей, опека, уход за старшими и сквозные хроники поколений.',
      'rm.m14': 'Бизнес и геополитика',
      'rm.d14': 'Пост-IPO компании, фонды 2/20, девелопмент, наследство, санкции и диаспоры.',
      'rm.m15': 'Интриги, Mod SDK и GUI',
      'rm.d15': 'Секреты (v1.5), планировщики и сценарии (v1.6), Mod SDK over wire (v2.0), Desktop-клиент (v2.1).',
      'footer.copy': '© 2026 Birthseed · Dolf Barr. Детерминированный движок симуляции на Go.',
      'footer.disclaimer': 'Source-Available лицензия (LICENSE / EULA.txt) · Вымысел: результаты симуляции не являются финансовым, медицинским или юридическим советом.',
      'footer.privacy': 'Политика приватности',
      'footer.license': 'Лицензия кода',
      'footer.notices': 'Атрибуции',
      'priv.badge': '[v1.0.5+ Clean-Room · Без телеметрии]',
      'priv.title': 'Политика приватности — Birthseed (Оффлайн-приложение для терминала)',
      'priv.meta': 'ДАТА: 2026-12-14  |  ДВИЖОК: Детерминированный Go-бинарник  |  СЕТЬ: ОТСУТСТВУЕТ',
      'priv.s1.title': '01. Строгий оффлайн-режим и ноль телеметрии',
      'priv.s1.body': 'Birthseed спроектирован как автономный оффлайн-бинарник (cmd/birthseed). После загрузки и проверки приложение работает полностью без доступа к сети и учётных записей.',
      'priv.s1.calloutTitle': '┃ ГАРАНТИЯ ZERO_TELEMETRY',
      'priv.s1.calloutBody': 'Бинарник Birthseed не собирает телеметрию, аналитику, дампы сбоев и идентификаторы и не открывает исходящих сетевых соединений (пакеты симуляции и TUI не используют net/http и net.Dial).',
      'priv.s2.title': '02. Локальные файлы на вашем устройстве',
      'priv.s2.body': 'Настройки, сохранения и добровольные экспорты хранятся только локально в каталогах XDG (права 0750 для папок, 0600 для файлов). Флаги --no-config --data-dir=off --log-file=off полностью отключают запись на диск.',
      'priv.tbl.purpose': 'НАЗНАЧЕНИЕ',
      'priv.tbl.retention': 'ХРАНЕНИЕ',
      'priv.row1.purpose': 'Пользовательские настройки, язык, тема, палитра и правила авто-инвестирования (0600).',
      'priv.row1.ret': 'До удаления пользователем',
      'priv.row2.purpose': 'Локальная база SQLite WAL с сидами миров и ключевыми кадрами ветвлений (TRUNCATE при выходе).',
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
    shotKey: 'desk_en'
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
    var arch = 'amd64';
    if (ua.indexOf('arm64') !== -1 || ua.indexOf('aarch64') !== -1) {
      arch = 'arm64';
    }
    return { os: os, arch: arch };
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

    document.querySelectorAll('.os-tab').forEach(function (tab) {
      var active = tab.getAttribute('data-os') === state.os;
      tab.classList.toggle('is-active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });

    var primaryName = archiveName(state.os, state.arch, state.tag);
    var primaryUrl = state.assets[primaryName] ? state.assets[primaryName].url : RELEASES_PAGE + '/tag/' + state.tag;
    if (state.assets[primaryName]) {
      primaryUrl = state.assets[primaryName].url;
    } else if (Object.keys(state.assets).length === 0) {
      primaryUrl = assetUrl(primaryName);
    }

    var primaryBtn = document.getElementById('primary-download');
    if (primaryBtn) {
      primaryBtn.href = primaryUrl;
      primaryBtn.textContent = '[ ↓ ' + (state.lang === 'ru' ? 'Скачать ' : 'Download ') + primaryName + ' ]';
    }

    var shaLink = document.getElementById('sha-file-link');
    if (shaLink) {
      shaLink.href = state.assets['SHA256SUMS.txt']
        ? state.assets['SHA256SUMS.txt'].url
        : assetUrl('SHA256SUMS.txt');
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
          '> .\\birthseed.exe --lang ' + cliLang + ' --theme ' + cliTheme;
      } else {
        if (quickShell) quickShell.textContent = 'TERMINAL · BASH / ZSH';
        if (quickPlat) quickPlat.textContent = state.os + '/' + state.arch;
        quickCode.textContent =
          '$ sha256sum -c SHA256SUMS.txt --ignore-missing\n' +
          '$ tar -xzf ' + primaryName + '\n' +
          '$ cd birthseed_' + state.tag + '_' + state.os + '_' + state.arch + '\n' +
          '$ ./birthseed --lang ' + cliLang + ' --theme ' + cliTheme;
      }
    }
  }

  function selectShot(key) {
    var shot = SHOTS[key] || SHOTS.desk_en;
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
        selectShot(tab.getAttribute('data-shot') || 'desk_en');
      });
      tab.addEventListener('keydown', function (ev) {
        if (ev.key === 'ArrowRight' || ev.key === 'ArrowLeft') {
          ev.preventDefault();
          var dir = ev.key === 'ArrowRight' ? 1 : -1;
          var next = tabNodes[(idx + dir + tabNodes.length) % tabNodes.length];
          if (next) {
            next.focus();
            selectShot(next.getAttribute('data-shot') || 'desk_en');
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
            if (a && a.name && a.browser_download_url && (a.name.indexOf('birthseed_') === 0 || a.name === 'SHA256SUMS.txt')) {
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
        // Keep verified static v1.0.6 fallback links cleanly.
      });
  }

  var det = detectTarget();
  state.os = det.os;
  state.arch = det.arch;

  updateLangControls();
  updateThemeControls();
  updateDownloads();
  selectShot('desk_en');
  wireControls();
  fetchLatestRelease();
})();
