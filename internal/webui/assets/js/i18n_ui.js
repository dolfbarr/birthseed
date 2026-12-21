/* Complete Bilingual EN/RU UI Localization & Human-Readable Enum Formatters (v2.7.0) */

import { state } from './state.js';

export const UI_DICT = {
  en: {
    // Primary 5-group workspace navigation
    'nav.story': 'Story',
    'nav.life': 'Life',
    'nav.money': 'Money',
    'nav.world': 'World',
    'nav.people': 'People & Power',

    // Sub-tabs
    'sub.book': 'Life Book',
    'sub.chronicle': 'Chronicle',
    'sub.news': 'World News',
    'sub.dag': 'Timelines',
    'sub.profile': 'Profile & Identity',
    'sub.career': 'Career',
    'sub.education': 'Education & Credentials',
    'sub.health': 'Health & Lifestyle',
    'sub.housing': 'Housing',
    'sub.benchmarks': 'Benchmarks',
    'sub.cashflow': 'Cashflow & Taxes',
    'sub.balance': 'Balance Sheet & Loans',
    'sub.markets': 'Markets',
    'sub.businesses': 'Businesses',
    'sub.fo': 'Family Office (2/20)',
    'sub.planners': 'Planners',
    'sub.ledger': 'Audit Ledger',
    'sub.map': 'World Map',
    'sub.macro': '186 Countries',
    'sub.mobility': 'Visas & Languages',
    'sub.geo': 'Geopolitics',
    'sub.remit': 'Remittances',
    'sub.travel': 'Travel',
    'sub.kinship': 'Family Tree & Kin',
    'sub.parenting': 'Parenting & Care',
    'sub.secrets': 'Secrets',
    'sub.crime': 'Crime & Syndicate',
    'sub.civic': 'Civic & Politics',
    'sub.items': 'Inventory',
    'sub.legacy': 'Legacy & Estate',

    // Topbar & Chrome
    'top.health': 'Health',
    'top.stress': 'Stress',
    'top.bandwidth': 'Bandwidth',
    'top.networth': 'Net Worth',
    'top.play': 'Play',
    'top.pause': 'Pause',
    'top.auto_off': 'Autopilot: Off',
    'top.auto_on': 'Autopilot',
    'top.actions': 'Actions',
    'top.launch': 'New / Packs',
    'top.timelines': 'Branches',
    'top.tools': 'Tools',
    'top.settings': 'Settings',
    'top.demo_preset': 'Demo Start',
    'top.live': 'Connected',
    'top.demo': 'Browser Demo (10Y)',
    'top.reconnecting': 'Reconnecting…',

    // Left & Right Pane Headers
    'pane.dossier': 'Character',
    'pane.cashflow': 'Money Snapshot',
    'pane.trajectory': 'Recent Trend',
    'pane.markets': 'Markets Snapshot',
    'pane.vitals': 'Health & Stress Causes',
    'pane.kinship': 'Close Relationships',
    'pane.branches': 'Timeline Branches',
    'pane.opps': 'Active Opportunities',
    'pane.all': 'Open All',
    'pane.export_md': 'Export Memoir',

    // Focus Modes
    'focus.grind_career': 'Career',
    'focus.upskill': 'Upskill',
    'focus.network': 'Network',
    'focus.scout_deals': 'Deals',
    'focus.recover': 'Recover',

    // Cashflow & Money
    'money.cash': 'Liquid Cash',
    'money.inflow': 'Monthly Income',
    'money.outflow': 'Monthly Outflow',
    'money.net': 'Net Surplus',
    'money.portfolio': 'Investments',
    'money.debt': 'Total Debt',
    'money.savings_rate': 'Savings Rate',
    'money.fi_cov': 'Passive FI Coverage',
    'money.dti': 'Debt-to-Income',
    'money.runway': 'Cash Runway',
    'money.months': 'mo',
    'money.unlimited': 'Self-Sustaining',
    'money.waterfall': 'Monthly Cashflow Breakdown',
    'money.tax_title': 'Progressive Income Tax & Capital Gains',
    'money.eff_pit': 'Effective Income Tax',
    'money.cap_gains': 'Capital Gains Rate',
    'money.ytd_pnl': 'YTD Realized P&L',
    'money.loss_cf': 'Loss Carryforward',
    'money.tax_harvest': 'Harvest Tax Losses',
    'money.bracket': 'Bracket',
    'money.range': 'Monthly Range',
    'money.rate': 'Rate',
    'money.taxable': 'Taxable',
    'money.tax_due': 'Tax Due',
    'money.balance_title': 'Balance Sheet Allocation',
    'money.total_assets': 'Total Assets',
    'money.loans_title': 'Active Loans & Credit Facilities',
    'money.no_loans': 'No active mortgages, student loans, or credit lines.',
    'money.refinance': 'Refinance',
    'money.draw_sbloc': 'Draw Portfolio Credit (SBLOC)',
    'money.draw_heloc': 'Draw Home Equity (HELOC)',
    'money.traj_title': 'Net Worth & Vitals History',

    // Profile & Identity
    'prof.identity': 'Identity & Orientation',
    'prof.bio_sex': 'Biological Sex',
    'prof.gender': 'Gender Identity',
    'prof.orientation': 'Romantic & Sexual Orientation',
    'prof.pronouns': 'Chronicle Pronouns',
    'prof.heritage': 'Heritage & Nationality',
    'prof.belief': 'Religion & Belief',
    'prof.legal': 'Host Country Recognition',
    'prof.innate': 'Innate Attributes & Soft Caps',
    'prof.traits': 'Traits, Hobbies & Routine',
    'prof.passports': 'Passports, Tax & Languages',
    'prof.child_act': 'Youth Activity (Ages 6–17)',
    'prof.ret_pursuit': 'Retirement Pursuit (65+ / Retired)',
    'prof.study_lang': 'Study Language',
    'prof.opt_out_church': 'Opt Out of Church Tax',
    'prof.edit_identity': 'Change Identity / Pronouns',

    // Story & Chronicle
    'story.prologue': 'Prologue',
    'story.no_chapters': 'Advance time with Space or +1m to begin your chronicle.',
    'story.load_more': 'Load Older Entries',
    'story.prev': 'Previous',
    'story.next': 'Next',
    'story.toggle_log': 'Switch Book / Log',
    'story.filter_all': 'All',
    'story.filter_career': 'Career',
    'story.filter_finance': 'Finance',
    'story.filter_social': 'Family & Social',
    'story.filter_health': 'Health',
    'story.filter_world': 'World',

    // Opportunities & Interrupts
    'opp.none': 'No active opportunities right now.',
    'opp.accept': 'Accept',
    'opp.pin': 'Pin',
    'opp.unpin': 'Unpin',
    'opp.dismiss': 'Pass',
    'opp.expires': 'Expires in',
    'intr.required': 'Decision Required',

    // Actions Palette
    'act.title': 'Action Command Center',
    'act.search': 'Search actions by name, category, or effect…',
    'act.preview': 'Check Impact',
    'act.execute': 'Execute Action',
    'act.cost': 'Estimated Impact',
    'act.odds': 'Success Odds',
    'act.ready': 'Ready to Execute',
    'act.blocked': 'Blocked',
    'act.no_params': 'No additional options needed.',
    'act.hotkeys': 'Space: +1m · /: Actions · F5: New Life & Packs · B: Book/Log · F2: Settings',

    // Glossaries (toggletips)
    'tip.bw': 'Monthly Bandwidth: energy budget spent on work, study, hobbies, social circles, and businesses. Exceeding capacity causes burnout strain.',
    'tip.fi': 'Passive Financial Independence Coverage: share of monthly living expenses covered by passive dividends, rent, interest, and pensions.',
    'tip.dti': 'Debt-to-Income Ratio: monthly scheduled debt payments divided by gross monthly income.',
    'tip.sfc': 'Stock-Flow Consistent Double-Entry Ledger: every monetary transfer balances to $0.00 across all households, firms, banks, and treasuries.',
  },
  ru: {
    'nav.story': 'История',
    'nav.life': 'Жизнь',
    'nav.money': 'Деньги',
    'nav.world': 'Мир',
    'nav.people': 'Люди и власть',

    'sub.book': 'Книга жизни',
    'sub.chronicle': 'Хроника',
    'sub.news': 'Мировые новости',
    'sub.dag': 'Ветки времени',
    'sub.profile': 'Профиль и идентичность',
    'sub.career': 'Карьера',
    'sub.education': 'Учёба и лицензии',
    'sub.health': 'Здоровье и образ жизни',
    'sub.housing': 'Жильё',
    'sub.benchmarks': 'Сравнение',
    'sub.cashflow': 'Денежный поток и налоги',
    'sub.balance': 'Баланс и кредиты',
    'sub.markets': 'Рынки',
    'sub.businesses': 'Бизнес',
    'sub.fo': 'Семейный офис (2/20)',
    'sub.planners': 'Планировщики',
    'sub.ledger': 'Аудит баланса',
    'sub.map': 'Карта мира',
    'sub.macro': '186 стран',
    'sub.mobility': 'Визы и языки',
    'sub.geo': 'Геополитика',
    'sub.remit': 'Переводы',
    'sub.travel': 'Путешествия',
    'sub.kinship': 'Древо семьи и близкие',
    'sub.parenting': 'Дети и уход',
    'sub.secrets': 'Тайны',
    'sub.crime': 'Теневой мир',
    'sub.civic': 'Политика',
    'sub.items': 'Имущество',
    'sub.legacy': 'Наследие и завещание',

    'top.health': 'Здоровье',
    'top.stress': 'Стресс',
    'top.bandwidth': 'Нагрузка',
    'top.networth': 'Капитал',
    'top.play': 'Старт',
    'top.pause': 'Пауза',
    'top.auto_off': 'Автопилот: выкл',
    'top.auto_on': 'Автопилот',
    'top.actions': 'Действия',
    'top.launch': 'Старт / Моды',
    'top.timelines': 'Ветки',
    'top.tools': 'Инструменты',
    'top.settings': 'Настройки',
    'top.demo_preset': 'Старт демо',
    'top.live': 'Подключено',
    'top.demo': 'Браузерное демо (10 лет)',
    'top.reconnecting': 'Переподключение…',

    'pane.dossier': 'Персонаж',
    'pane.cashflow': 'Финансы в месяц',
    'pane.trajectory': 'Тренд за период',
    'pane.markets': 'Сводка рынков',
    'pane.vitals': 'Состояние и причины',
    'pane.kinship': 'Близкие связи',
    'pane.branches': 'Ветки времени',
    'pane.opps': 'Возможности',
    'pane.all': 'Все',
    'pane.export_md': 'Экспорт мемуаров',

    'focus.grind_career': 'Карьера',
    'focus.upskill': 'Учёба',
    'focus.network': 'Связи',
    'focus.scout_deals': 'Сделки',
    'focus.recover': 'Отдых',

    'money.cash': 'Наличные',
    'money.inflow': 'Доход / мес.',
    'money.outflow': 'Расход / мес.',
    'money.net': 'Остаток / мес.',
    'money.portfolio': 'Инвестиции',
    'money.debt': 'Общий долг',
    'money.savings_rate': 'Норма сбережений',
    'money.fi_cov': 'Пассивное покрытие',
    'money.dti': 'Долг к доходу',
    'money.runway': 'Запас прочности',
    'money.months': 'мес.',
    'money.unlimited': 'Самоокупаемость',
    'money.waterfall': 'Структура месячного денежного потока',
    'money.tax_title': 'Прогрессивный НДФЛ и налог на прирост капитала',
    'money.eff_pit': 'Эффективный НДФЛ',
    'money.cap_gains': 'Налог на капитал',
    'money.ytd_pnl': 'Прибыль/убыток с начала года',
    'money.loss_cf': 'Перенос убытков',
    'money.tax_harvest': 'Зачесть убытки',
    'money.bracket': 'Ступень',
    'money.range': 'Диапазон в месяц',
    'money.rate': 'Ставка',
    'money.taxable': 'База',
    'money.tax_due': 'Налог',
    'money.balance_title': 'Структура капитала по классам активов',
    'money.total_assets': 'Всего активов',
    'money.loans_title': 'Активные кредиты и ипотека',
    'money.no_loans': 'Активных кредитов, ипотек и кредитных линий нет.',
    'money.refinance': 'Рефинансировать',
    'money.draw_sbloc': 'Кредит под портфель',
    'money.draw_heloc': 'Кредит под жильё',
    'money.traj_title': 'Динамика капитала и состояния',

    'prof.identity': 'Идентичность и ориентация',
    'prof.bio_sex': 'Биологический пол',
    'prof.gender': 'Гендерная идентичность',
    'prof.orientation': 'Романтическая и сексуальная ориентация',
    'prof.pronouns': 'Местоимения в хронике',
    'prof.heritage': 'Происхождение и гражданство',
    'prof.belief': 'Религия и взгляды',
    'prof.legal': 'Правовой статус в стране',
    'prof.innate': 'Врождённые качества и потолки',
    'prof.traits': 'Черты, хобби и уклад',
    'prof.passports': 'Паспорта, налоги и языки',
    'prof.child_act': 'Занятие в юности (6–17 лет)',
    'prof.ret_pursuit': 'Занятие на пенсии (65+)',
    'prof.study_lang': 'Учить язык',
    'prof.opt_out_church': 'Отказ от церковного налога',
    'prof.edit_identity': 'Изменить идентичность',

    'story.prologue': 'Пролог',
    'story.no_chapters': 'Нажмите Пробел или +1м, чтобы начать историю персонажа.',
    'story.load_more': 'Загрузить ранние записи',
    'story.prev': 'Назад',
    'story.next': 'Далее',
    'story.toggle_log': 'Книга / Хроника',
    'story.filter_all': 'Все',
    'story.filter_career': 'Карьера',
    'story.filter_finance': 'Финансы',
    'story.filter_social': 'Семья и люди',
    'story.filter_health': 'Здоровье',
    'story.filter_world': 'Мир',

    'opp.none': 'Активных возможностей сейчас нет.',
    'opp.accept': 'Принять',
    'opp.pin': 'Закрепить',
    'opp.unpin': 'Открепить',
    'opp.dismiss': 'Пропустить',
    'opp.expires': 'Истекает через',
    'intr.required': 'Требуется решение',

    'act.title': 'Центр действий',
    'act.search': 'Поиск действий по названию или категории…',
    'act.preview': 'Проверить эффект',
    'act.execute': 'Выполнить действие',
    'act.cost': 'Ожидаемый эффект',
    'act.odds': 'Шанс успеха',
    'act.ready': 'Доступно',
    'act.blocked': 'Недоступно',
    'act.no_params': 'Дополнительные параметры не требуются.',
    'act.hotkeys': 'Пробел: +1м · /: Действия · F5: Новая жизнь · B: Книга/Хроника · F2: Настройки',

    'tip.bw': 'Месячная нагрузка: запас сил на работу, учёбу, хобби, общение и бизнес. Превышение лимита ведёт к выгоранию.',
    'tip.fi': 'Пассивное покрытие расходов: доля месячных трат, закрываемая дивидендами, арендой, процентами и пенсией.',
    'tip.dti': 'Долговая нагрузка: отношение ежемесячных платежей по кредитам к доходу до налогов.',
    'tip.sfc': 'Двойная запись баланса: каждый перевод строго сбалансирован с точностью до $0.00 по всей мировой экономике.',
  },
};

export function t(key, fallback = '') {
  const lang = state.lang || 'en';
  const dict = UI_DICT[lang] || UI_DICT.en;
  if (dict[key] !== undefined) return dict[key];
  if (state.localeCatalog && state.localeCatalog[key]) return state.localeCatalog[key];
  if (UI_DICT.en[key] !== undefined) return UI_DICT.en[key];
  return fallback || key;
}

export function icon(id, cls = 'ico') {
  return `<svg class="${cls}" aria-hidden="true" focusable="false"><use href="icons.svg#i-${id}"></use></svg>`;
}

export function humanizeEnum(raw) {
  if (!raw) return '—';
  const s = String(raw);
  if (state.localeCatalog) {
    const prefixes = [
      'modern.stage.', 'modern.lifestyle.', 'modern.housing.', 'modern.tax_regime.',
      'modern.child_act.', 'modern.ret_pursuit.', 'modern.hobby.', 'modern.gender.',
      'modern.orientation.', 'modern.bio_sex.', 'modern.rel.',
    ];
    for (const p of prefixes) {
      if (state.localeCatalog[p + s]) return state.localeCatalog[p + s];
    }
  }
  return s.replace(/^modern:[a-z]+:/, '').replace(/_/g, ' ').replace(/\b\w/g, (m) => m.toUpperCase());
}

export function formatCompactMoney(m) {
  if (!m) return '--';
  const full = (m.display && m.display.formatted) || m.formatted || '--';
  const minorStr = (m.display && m.display.minor_units) || m.minor_units;
  const sym = (m.display && m.display.symbol) || m.symbol || '$';
  if (!minorStr) return full;
  const n = Number(minorStr) / 100;
  if (!Number.isFinite(n)) return full;
  const sign = n < 0 ? '-' : '';
  const abs = Math.abs(n);
  if (abs >= 1e9) return `${sign}${sym}${(abs / 1e9).toFixed(2)}B`;
  if (abs >= 1e6) return `${sign}${sym}${(abs / 1e6).toFixed(2)}M`;
  if (abs >= 1e4) return `${sign}${sym}${(abs / 1e3).toFixed(1)}k`;
  return full;
}

export function infoTip(tipKey) {
  const text = t(tipKey);
  return `<button class="tip-btn" type="button" aria-label="${text.replace(/"/g, '&quot;')}" title="${text.replace(/"/g, '&quot;')}">${icon('info', 'ico-xs')}</button>`;
}
