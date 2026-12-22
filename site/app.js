(function () {
  'use strict';

  var DEFAULT_TAG = 'v2.15.0';
  var REPO_API = 'https://api.github.com/repos/dolfbarr/birthseed/releases/latest';
  var RELEASES_PAGE = 'https://github.com/dolfbarr/birthseed/releases';

  // Paired Dark & Light screenshots — auto-swap cleanly on OS prefers-color-scheme and manual theme toggle!
  var SHOTS = {
    story: {
      dark: './assets/shots/desktop_story_dark.png',
      light: './assets/shots/desktop_story_light.png',
      w: 1440,
      h: 900,
      altEn: 'Birthseed Desktop Workstation Life Book and Story view',
      altRu: 'Рабочая станция Birthseed — Книга жизни и история',
      captionEn: 'Workstation Story & Life Book (1440x900) · Live literary chapters, 3-way dilemmas, compact trend sparkline & 5-pillar vital causality.',
      captionRu: 'Книга жизни и хроника (1440x900) · Живые главы, дилеммы, компактный график трендов и 5-факторная диагностика состояния.'
    },
    money: {
      dark: './assets/shots/desktop_money_dark.png',
      light: './assets/shots/desktop_money_light.png',
      w: 1440,
      h: 900,
      altEn: 'Birthseed Cashflow Waterfall and Progressive Income Tax analytics',
      altRu: 'Аналитика денежного потока и прогрессивных налогов Birthseed',
      captionEn: 'Cashflow & Progressive Taxes (1440x900) · Monthly income/outflow waterfall, savings rate, FIRE coverage & 4-bracket PIT/capital gains.',
      captionRu: 'Денежный поток и налоги (1440x900) · Диаграмма доходов и расходов, норма сбережений, покрытие FIRE и прогрессивная шкала.'
    },
    world: {
      dark: './assets/shots/desktop_world_dark.png',
      light: './assets/shots/desktop_world_light.png',
      w: 1440,
      h: 900,
      altEn: 'Birthseed 186-Country Interactive Vector World Map',
      altRu: 'Интерактивная векторная карта 186 стран мира Birthseed',
      captionEn: '186-Country Interactive Vector Map (1440x900) · Macro GDP growth, CPI inflation, stability overlays & instant visa/relocation checks.',
      captionRu: 'Интерактивная карта 186 стран (1440x900) · Макроэкономика, инфляция, стабильность и проверка визовых требований.'
    },
    life: {
      dark: './assets/shots/desktop_life_dark.png',
      light: './assets/shots/desktop_life_light.png',
      w: 1440,
      h: 900,
      altEn: 'Birthseed Character Profile, Identity, Orientation and Languages panel',
      altRu: 'Профиль персонажа, идентичность, ориентация и языки Birthseed',
      captionEn: 'Profile, Identity & Languages (1440x900) · Biological sex, gender identity, orientation, legal recognition, innate caps & CEFR languages.',
      captionRu: 'Профиль и идентичность (1440x900) · Биологический пол, гендер, ориентация, правовой статус, задатки и языки CEFR.'
    },
    ru: {
      dark: './assets/shots/desktop_ru_dark.png',
      light: './assets/shots/desktop_ru_light.png',
      w: 1440,
      h: 900,
      altEn: 'Birthseed Desktop Workstation in full Russian Cyrillic localization',
      altRu: 'Десктопная рабочая станция Birthseed полностью на русском языке',
      captionEn: 'Russian Localization (1440x900, RU) · Live bilingual switching with natural Russian prose, morphology, and zero raw keys.',
      captionRu: 'Русская локализация (1440x900, RU) · Мгновенное переключение языка, естественная русская проза и склонения.'
    },
    tui: {
      dark: './assets/shots/desk_en.png',
      light: './assets/shots/desk_light.png',
      w: 1236,
      h: 820,
      altEn: 'Birthseed 120x36 Bubble Tea Terminal TUI Life Desk',
      altRu: 'Терминальный TUI Birthseed (120x36)',
      captionEn: 'Terminal TUI Life Desk (120x36) · Zero-dependency Bubble Tea interface with Inspect Drawer [I], OKabe-Ito & Light polarity.',
      captionRu: 'Терминальный TUI (120x36) · Лёгкий интерфейс Bubble Tea с инспектором [I], палитрой Окабэ–Ито и светлой темой.'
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
      'nav.overview': 'Overview',
      'nav.downloads': 'Downloads',
      'nav.showcase': 'Showcase',
      'nav.architecture': 'Architecture',
      'nav.cli': 'CLI & SDK',
      'nav.privacy': 'Privacy',
      'nav.menu': 'Menu',
      'nav.back': 'Back to Portal',
      'hero.eyebrow': 'OFFLINE · DETERMINISTIC · DESKTOP APP & TERMINAL TUI',
      'hero.title': 'One Seed. 186 Countries. Every Month Accounted For.',
      'hero.lead': 'Simulate a complete human lifespan and multi-generation dynasty in the native Birthseed Desktop App or 120x36 Terminal TUI. Backed by a zero-CGO pure-Go engine with double-entry Stock-Flow-Consistent monthly accounting, progressive taxes, 175+ careers, Mod Pack SDK, and SQLite branching timelines.',
      'chip.desktop': 'Desktop App (Electron + Go)',
      'chip.countries': '186 Countries · 1,116 Cities',
      'chip.careers': '175+ Careers · 10 Scenarios',
      'chip.offline': '100% Offline · Zero Telemetry',
      'cta.playDemo': 'Play 10-Year Browser Demo',
      'cta.cliOther': 'CLI & Other Platforms',
      'hero.allInstallers': 'All installers & SHA256 verification',
      'dl.title': 'Download Birthseed',
      'dl.sub': 'Choose the native Desktop App for the full visual workstation, or grab the single-file pure-Go CLI binary for terminal play, headless RPC, and Mod SDK tooling.',
      'dl.desktopHeading': 'Desktop App (Electron + Bundled Go Engine)',
      'dl.recommended': 'Recommended',
      'dl.forYourOs': 'Your OS',
      'dl.linuxDesc': 'Portable AppImage, Debian/Ubuntu .deb & Fedora/RHEL/openSUSE .rpm packages. Works offline on X11, Wayland, and SteamOS.',
      'dl.macDesc': 'Native .dmg disk image and portable .zip bundle. Unsigned ad-hoc build (right-click → Open on first launch).',
      'dl.winDesc': 'Per-user NSIS Setup installer (.exe) and zero-install portable .zip archive. Windows 10 & 11 supported.',
      'dl.cliHeading': 'Terminal CLI, Headless Server & Mod Pack SDK',
      'dl.filterAll': 'All',
      'dl.verifyTitle': 'Verify Downloads (SHA256 Checksums, Cosign & CycloneDX SBOM)',
      'dl.copySha': 'Copy Command',
      'dl.copiedSha': 'Copied',
      'dl.allReleases': 'All GitHub Releases',
      'tbl.os': 'OS',
      'tbl.arch': 'Arch',
      'tbl.artifact': 'Binary Archive',
      'tbl.size': 'Size',
      's1.title': 'Live Desktop Workstation & TUI Showcase',
      's1.sub': 'Real captures rendered by the Birthseed engine. Screenshots automatically adapt to your system Dark or Light theme.',
      'tab.story': 'Life Book & Story',
      'tab.money': 'Cashflow & Taxes',
      'tab.world': '186-Country Map',
      'tab.life': 'Profile & Identity',
      'tab.ru': 'Russian UI (RU)',
      'tab.tui': 'Terminal TUI',
      's2.title': 'Simulation Platform Architecture',
      'c1.title': '186 Countries & 1,116 Cities',
      'c1.body': 'Macroeconomic baselines, progressive tax brackets, visa & relocation regimes, PPP living costs, regulated professions, and geopolitical shocks weighted by UN WPP 2024 births.',
      'c2.title': '128-Bit SFC Monthly Economy',
      'c2.body': 'Strict double-entry Stock-Flow-Consistent accounting verified every tick across salaries, equities, sovereign bonds, post-IPO corporations, 2/20 Family Offices, and estate waterfalls.',
      'c3.title': 'Native Desktop App + Terminal TUI',
      'c3.body': 'Run the native Electron Desktop Workstation with OS Dark/Light sync and local file dialogs, or launch the zero-dependency 120x36 Bubble Tea TUI directly in any terminal.',
      'c4.title': 'Scenarios, Planners & Branching',
      'c4.body': '4 medal scenarios, Adult Quick-Starts, Ironman permadeath, Visa/City/FIRE decision planners, covert secrets, and instant SQLite WAL timeline forking and diffing.',
      'c5.title': 'Mod Pack SDK & JSON-RPC Engine',
      'c5.body': 'Sandboxed (--pack-dir via os.OpenRoot) YAML mod, locale, and multi-era packs validated by birthseed packcheck, plus typed JSON-RPC 2.0 / WebSocket / Stdio APIs.',
      'c6.title': 'Clean-Room Data & 6-Theme WCAG',
      'c6.body': 'Compiled from verified commercial-safe open datasets. Ships with Obsidian Dark, Light, Okabe-Ito Dark/Light, and High-Contrast Dark/Light themes with full EN/RU parity.',
      's3.title': 'CLI Quick-Start & Headless Server',
      'cli.colFlag': 'Flag / Command',
      'cli.colValues': 'Values',
      'cli.colDesc': 'Description',
      'cli.web': 'Launch embedded 1440x900 Desktop Workstation on loopback 127.0.0.1',
      'cli.serve': 'Start headless JSON-RPC 2.0 / WebSocket / Stdio simulation sidecar',
      'cli.tokenEnv': 'Read loopback bearer token from env var (zero argv secret exposure)',
      'cli.pack': 'Validate or load external mod, locale, and multi-era scenario packs',
      'cli.scenario': 'Launch Adult Quick-Start (age18/25/35/50) or curated medal scenario',
      'footer.copy': '© 2026 Birthseed · Dolf Barr. Offline Deterministic Simulation Platform.',
      'footer.demo': 'Browser Demo',
      'footer.privacy': 'Privacy Policy',
      'footer.releases': 'Releases',
      'notfound.badge': 'EXIT CODE 404 · UNKNOWN ROUTE',
      'notfound.title': 'Route not found on this portal',
      'notfound.body': 'The requested path does not exist in this static Birthseed release portal. Return to the main download portal or open the offline Privacy Policy.',
      'notfound.portal': 'Return to Portal',
      'notfound.privacy': 'Privacy Policy'
    },
    ru: {
      'nav.overview': 'Обзор',
      'nav.downloads': 'Скачать',
      'nav.showcase': 'Скриншоты',
      'nav.architecture': 'Архитектура',
      'nav.cli': 'CLI и SDK',
      'nav.privacy': 'Приватность',
      'nav.menu': 'Меню',
      'nav.back': 'Назад на портал',
      'hero.eyebrow': 'ОФЛАЙН · ДЕТЕРМИНИЗМ · ДЕСКТОПНОЕ ПРИЛОЖЕНИЕ И TUI',
      'hero.title': 'Один сид. 186 стран. Учтён каждый месяц.',
      'hero.lead': 'Проживите полную человеческую жизнь и династию в нативном десктопном приложении Birthseed или терминальном TUI 120x36. Внутри — чистый Go-движок с двойной записью SFC, прогрессивными налогами, 175+ карьерами, Mod Pack SDK и ветвящимися сохранениями SQLite.',
      'chip.desktop': 'Desktop App (Electron + Go)',
      'chip.countries': '186 стран · 1 116 городов',
      'chip.careers': '175+ карьер · 10 сценариев',
      'chip.offline': '100% Офлайн · Без телеметрии',
      'cta.playDemo': 'Демо в браузере (10 лет)',
      'cta.cliOther': 'CLI и другие платформы',
      'hero.allInstallers': 'Все установщики и проверка SHA256',
      'dl.title': 'Скачать Birthseed',
      'dl.sub': 'Выберите нативное десктопное приложение для полной графической станции или автономный CLI-бинарник для терминала, сервера JSON-RPC и Mod SDK.',
      'dl.desktopHeading': 'Десктопное приложение (Electron + встроенный Go-движок)',
      'dl.recommended': 'Рекомендуется',
      'dl.forYourOs': 'Ваша ОС',
      'dl.linuxDesc': 'Портативный AppImage, пакеты .deb (Debian/Ubuntu) и .rpm (Fedora/RHEL/openSUSE). Работает офлайн на X11, Wayland и SteamOS.',
      'dl.macDesc': 'Образ .dmg и портативный .zip. Неподписанная сборка (при первом запуске: правый клик → Открыть).',
      'dl.winDesc': 'Установщик NSIS (.exe) и портативный архив .zip без установки. Поддержка Windows 10 и 11.',
      'dl.cliHeading': 'Терминальный CLI, Headless-сервер и Mod Pack SDK',
      'dl.filterAll': 'Все',
      'dl.verifyTitle': 'Проверить загрузки (SHA256, Cosign и CycloneDX SBOM)',
      'dl.copySha': 'Скопировать команду',
      'dl.copiedSha': 'Скопировано',
      'dl.allReleases': 'Все релизы на GitHub',
      'tbl.os': 'ОС',
      'tbl.arch': 'Архитектура',
      'tbl.artifact': 'Архив бинарника',
      'tbl.size': 'Размер',
      's1.title': 'Живая витрина десктопного клиента и TUI',
      's1.sub': 'Настоящие снимки движка Birthseed. Скриншоты автоматически подстраиваются под тёмную или светлую тему вашей системы.',
      'tab.story': 'Книга жизни',
      'tab.money': 'Финансы и налоги',
      'tab.world': 'Карта 186 стран',
      'tab.life': 'Профиль',
      'tab.ru': 'Русский интерфейс',
      'tab.tui': 'Терминал TUI',
      's2.title': 'Архитектура симулятора',
      'c1.title': '186 стран и 1 116 городов',
      'c1.body': 'Макроэкономика, прогрессивные налоги, визовые режимы, паритет покупательной способности, лицензируемые профессии и геополитика по данным ООН WPP 2024.',
      'c2.title': '128-битная экономика SFC',
      'c2.body': 'Строгая двойная запись на каждом месячном шаге: зарплаты, акции, гособлигации, компании после IPO, семейные офисы 2/20 и наследование.',
      'c3.title': 'Десктопный клиент + TUI',
      'c3.body': 'Нативное десктопное приложение Electron с синхронизацией системной темы и диалогами сохранения, либо лёгкий Bubble Tea TUI в любом терминале.',
      'c4.title': 'Сценарии, планировщики и ветки',
      'c4.body': '4 сценария с медалями, быстрый старт во взрослом возрасте, режим Ironman, планировщики виз/городов/FIRE и ветвление таймлайнов в SQLite WAL.',
      'c5.title': 'Mod Pack SDK и JSON-RPC',
      'c5.body': 'Песочница (--pack-dir через os.OpenRoot) для YAML-модов, локализаций и исторических эпох с проверкой birthseed packcheck и API JSON-RPC 2.0 / WebSocket.',
      'c6.title': 'Открытые данные и 6 тем WCAG',
      'c6.body': 'Только проверенные открытые датасеты. Темы Obsidian Dark, Light, Okabe-Ito Dark/Light и High-Contrast Dark/Light с полной двуязычностью EN/RU.',
      's3.title': 'Быстрый старт CLI и сервер',
      'cli.colFlag': 'Флаг / команда',
      'cli.colValues': 'Значения',
      'cli.colDesc': 'Описание',
      'cli.web': 'Запуск встроенной веб-станции 1440x900 на 127.0.0.1',
      'cli.serve': 'Запуск headless-сервера JSON-RPC 2.0 / WebSocket / Stdio',
      'cli.tokenEnv': 'Чтение Bearer-токена из переменной окружения без утечки в argv',
      'cli.pack': 'Проверка и загрузка внешних модов, локализаций и сценариев',
      'cli.scenario': 'Быстрый старт (age18/25/35/50) или кураторский сценарий',
      'footer.copy': '© 2026 Birthseed · Dolf Barr. Офлайн-симулятор на чистом Go.',
      'footer.demo': 'Браузерное демо',
      'footer.privacy': 'Приватность',
      'footer.releases': 'Релизы',
      'notfound.badge': 'КОД 404 · МАРШРУТ НЕ НАЙДЕН',
      'notfound.title': 'Страница не найдена',
      'notfound.body': 'Запрошенный путь отсутствует на портале релизов Birthseed. Вернитесь на главную страницу загрузок или откройте политику приватности.',
      'notfound.portal': 'На главную',
      'notfound.privacy': 'Политика приватности'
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
    cliFilter: 'all',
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
        primaryLblEn: 'Download .AppImage',
        primaryLblRu: 'Скачать .AppImage',
        secondaryFile: 'birthseed_' + t + '_linux_' + debArch + '.deb',
        secondaryLblEn: 'Download .deb Package',
        secondaryLblRu: 'Скачать .deb пакет',
        tertiaryFile: 'birthseed_' + t + '_linux_' + rpmArch + '.rpm',
        tertiaryLblEn: 'Download .rpm Package',
        tertiaryLblRu: 'Скачать .rpm пакет',
        osLabel: 'Linux'
      };
    }
    if (os === 'darwin') {
      return {
        primaryFile: 'birthseed_' + t + '_macos_' + arch + '.dmg',
        primaryLblEn: 'Download .dmg',
        primaryLblRu: 'Скачать .dmg',
        secondaryFile: 'birthseed_' + t + '_macos_' + arch + '.zip',
        secondaryLblEn: 'Download .zip Archive',
        secondaryLblRu: 'Скачать .zip архив',
        osLabel: 'macOS'
      };
    }
    return {
      primaryFile: 'birthseed_' + t + '_windows_' + arch + '_setup.exe',
      primaryLblEn: 'Download Setup (.exe)',
      primaryLblRu: 'Скачать Setup (.exe)',
      secondaryFile: 'birthseed_' + t + '_windows_' + arch + '.zip',
      secondaryLblEn: 'Download Portable .zip',
      secondaryLblRu: 'Скачать Portable .zip',
      osLabel: 'Windows'
    };
  }

  function verifyCommandForOS(os) {
    if (os === 'darwin') return 'shasum -a 256 -c SHA256SUMS.txt --ignore-missing';
    if (os === 'windows') return 'Get-FileHash birthseed_' + state.tag + '_windows_x64_setup.exe -Algorithm SHA256';
    return 'sha256sum -c SHA256SUMS.txt --ignore-missing';
  }

  function updateThemeSyncedScreenshots() {
    var mode = effectiveTheme(); // 'dark' | 'light'
    var isRu = state.lang === 'ru';

    // 1. Update Hero preview screenshot to match active theme (and RU capture when RU locale is active)
    var heroImg = document.getElementById('hero-preview-img');
    if (heroImg) {
      var heroKey = isRu ? 'ru' : 'story';
      var heroShot = SHOTS[heroKey] || SHOTS.story;
      var heroSrc = mode === 'light' ? heroShot.light : heroShot.dark;
      if (heroImg.getAttribute('src') !== heroSrc) heroImg.setAttribute('src', heroSrc);
      heroImg.alt = isRu ? heroShot.altRu : heroShot.altEn;
    }

    var syncPill = document.getElementById('hero-theme-sync-pill');
    if (syncPill) {
      syncPill.textContent = isRu
        ? (mode === 'light' ? 'Светлая тема' : 'Тёмная тема')
        : (mode === 'light' ? 'Light Theme' : 'Dark Theme');
    }

    var badge = document.getElementById('showcase-theme-badge');
    if (badge) {
      badge.textContent = isRu
        ? (mode === 'light' ? 'Показано: светлая тема' : 'Показано: тёмная тема')
        : (mode === 'light' ? 'Showing: Light Capture' : 'Showing: Dark Capture');
    }

    // 2. Update active Showcase tab screenshot cleanly to match Dark/Light theme!
    selectShot(state.shotKey);
  }

  function selectShot(key) {
    var shot = SHOTS[key] || SHOTS.story;
    state.shotKey = SHOTS[key] ? key : 'story';
    var mode = effectiveTheme();
    var src = mode === 'light' ? shot.light : shot.dark;
    var isRu = state.lang === 'ru';

    document.querySelectorAll('.tui-tab').forEach(function (tab) {
      var active = tab.getAttribute('data-shot') === state.shotKey;
      tab.classList.toggle('is-active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });

    var img = document.getElementById('tui-preview-img');
    if (img) {
      if (img.getAttribute('src') !== src) img.setAttribute('src', src);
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
        ? (mode === 'dark' ? 'Тема: Авто (Тёмн.)' : 'Тема: Авто (Светл.)')
        : (mode === 'dark' ? 'Theme: Auto (Dark)' : 'Theme: Auto (Light)');
    } else if (state.theme === 'dark') {
      label = isRu ? 'Тема: Тёмная' : 'Theme: Dark';
    } else {
      label = isRu ? 'Тема: Светлая' : 'Theme: Light';
    }
    var lblEl = document.getElementById('theme-toggle-lbl');
    if (lblEl) lblEl.textContent = label;
    var mobEl = document.getElementById('mobile-theme-toggle');
    if (mobEl) mobEl.textContent = label;
    var icoUse = document.getElementById('theme-ico-use');
    if (icoUse) icoUse.setAttribute('href', mode === 'light' ? './assets/icons.svg#i-sun' : './assets/icons.svg#i-moon');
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

    var tagEl = document.getElementById('release-tag');
    if (tagEl) tagEl.textContent = state.tag;

    // 1. Primary Hero CTA -> Detected OS Electron Desktop Installer
    var heroBtn = document.getElementById('hero-download-btn');
    var heroLbl = document.getElementById('hero-download-lbl');
    if (heroBtn) heroBtn.href = releaseAssetURL(detArt.primaryFile);
    if (heroLbl) {
      heroLbl.textContent = isRu
        ? ('Скачать для ' + detArt.osLabel + ' (' + state.tag + ')')
        : ('Download for ' + detArt.osLabel + ' (' + state.tag + ')');
    }
    var heroNote = document.getElementById('hero-detected-note');
    if (heroNote) {
      heroNote.textContent = (isRu ? 'Определена ОС: ' : 'Detected: ') + detArt.osLabel + ' (' + detArch + ') · ' + state.tag;
    }
    var detLbl = document.getElementById('detected-label');
    if (detLbl) {
      detLbl.textContent = (isRu ? 'Ваша система: ' : 'Detected system: ') + detArt.osLabel + ' (' + detArch + ')';
    }

    // 2. Track 1: 3 Equal OS Desktop Cards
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

    // 3. Track 2: Terminal CLI Matrix (with working OS filter!)
    document.querySelectorAll('[data-cli-filter]').forEach(function (tab) {
      var active = tab.getAttribute('data-cli-filter') === state.cliFilter;
      tab.classList.toggle('is-active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });

    var detGoArch = state.detectedTarget.arch === 'arm64' ? 'arm64' : 'amd64';
    CLI_TARGETS.forEach(function (t) {
      var row = document.querySelector('#release-matrix tr[data-target="' + t.key + '"]');
      if (!row) return;
      var visible = state.cliFilter === 'all' || state.cliFilter === t.os;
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

    // 4. Verify Downloads Accordion & Quick-Start CLI snippet
    var shaCmdEl = document.getElementById('sha-cmd');
    if (shaCmdEl) shaCmdEl.textContent = verifyCommandForOS(detOS);

    var shaLink = document.getElementById('sha-file-link');
    if (shaLink) shaLink.href = releaseAssetURL('SHA256SUMS.txt');
    var sigLink = document.getElementById('sigstore-link');
    if (sigLink) sigLink.href = releaseAssetURL('SHA256SUMS.txt.sigstore.json');
    var sbomLink = document.getElementById('sbom-link');
    if (sbomLink) sbomLink.href = releaseAssetURL('birthseed_' + state.tag + '.cdx.json');
    var sdkLink = document.getElementById('sdk-link');
    if (sdkLink) sdkLink.href = releaseAssetURL('birthseed_' + state.tag + '_sdk.tar.gz');

    var qsShell = document.getElementById('quickstart-shell');
    var qsPlat = document.getElementById('quickstart-platform');
    var qsCode = document.getElementById('quickstart-code');
    if (qsPlat) qsPlat.textContent = detOS + '/' + detGoArch;
    if (qsCode) {
      var cliArchFile = 'birthseed_' + state.tag + '_' + detOS + '_' + detGoArch + (detOS === 'windows' ? '.zip' : '.tar.gz');
      if (detOS === 'windows') {
        if (qsShell) qsShell.textContent = 'POWERSHELL · WINDOWS';
        qsCode.textContent =
          'PS> Expand-Archive ' + cliArchFile + ' .\n' +
          'PS> cd birthseed_' + state.tag + '_windows_' + detGoArch + '\n' +
          'PS> .\\birthseed.exe --lang ' + state.lang + ' --theme auto   # Terminal TUI\n' +
          'PS> .\\birthseed.exe --web                       # Browser Workstation';
      } else {
        if (qsShell) qsShell.textContent = 'TERMINAL · BASH / ZSH';
        qsCode.textContent =
          '$ ' + verifyCommandForOS(detOS) + '\n' +
          '$ tar -xzf ' + cliArchFile + '\n' +
          '$ cd birthseed_' + state.tag + '_' + detOS + '_' + detGoArch + '\n' +
          '$ ./birthseed --lang ' + state.lang + ' --theme auto     # Terminal TUI\n' +
          '$ ./birthseed --web                      # Browser Workstation';
      }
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

    // Live OS theme auto-swap (swaps CSS AND all screenshots immediately!)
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

    document.querySelectorAll('[data-cli-filter]').forEach(function (tab) {
      tab.addEventListener('click', function () {
        state.cliFilter = tab.getAttribute('data-cli-filter') || 'all';
        updateDownloads();
      });
    });

    var copyBtn = document.getElementById('copy-sha-btn');
    if (copyBtn) {
      copyBtn.addEventListener('click', function () {
        var cmd = verifyCommandForOS(state.detectedTarget.os);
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
        if (!rel || !rel.tag_name) return;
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
      .catch(function () { /* keep static v2.9.1 fallback cleanly */ });
  }

  updateLangControls();
  updateThemeControls();
  updateDownloads();
  updateThemeSyncedScreenshots();
  wireControls();
  fetchLatestRelease();
})();
