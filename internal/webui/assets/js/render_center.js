/* Center Workspace Renderers: Focused Interrupt Modal, Story, Life, Money, World, People & Power, Death Succession */

import { state, UI_COPY, $, isLightTheme, updateNotificationBadge } from './state.js';
import { formatMoney, formatBigIntMinor, formatReserveDeltaMinor, formatAge, formatMonths, formatRuPlural, esc, renderSkeleton } from './format.js';
import { t, icon, humanizeEnum, explainTypologyCode, localizeCountryISO } from './i18n_ui.js';
import { rpc } from './rpc.js';
import {
  buildWorldMapSVG,
  bindWorldMapInteractions,
  buildShareableLifeCardSVG,
  buildGompertzSurvivalSVG,
  buildTypologyEmblemSVG,
  buildMyGrainSparklineSVG,
  buildVillageDioramaSVG,
} from './render_viz.js';
import {
  renderCashflowAndTaxView,
  renderBalanceAndLoansView,
  renderExtendedMarketsSection,
  bindExtendedMarketsEvents,
  renderFIREPlannerEnhanced,
  openFIRECalculatorModal,
} from './render_money.js';
import {
  renderProfileIdentityView,
  renderHealthView,
  renderLifestyleView,
  renderRelationshipsDatingView,
  renderKinshipFamilyView,
  openFamilyPlanningModal as openCanonicalFamilyPlanningModal,
} from './render_profile.js';
import { renderCapitalPanel } from './render_capital.js';
import { renderPowerPanel } from './render_power.js';
import {
  emptyState,
  segmentedControl,
  lockedAction,
  gatedActionButton,
  confirmDialog,
  infoPopover,
  resolveText,
  ensureModalDialog,
  submitModalCommand,
  renderPreviewSummaryHTML,
  openAmountPickerModal,
  setModalError,
} from './ui_kit.js';

export { openFIRECalculatorModal as openFireCalculatorModal, openCanonicalFamilyPlanningModal as openFamilyPlanningModal };

function buildAvailabilityMap() {
  const map = new Map();
  const hub = state && (state.actionsHubData || state.actionsHub);
  if (hub && Array.isArray(hub.items)) {
    for (const it of hub.items) {
      if (it && it.cmd_type) map.set(it.cmd_type, it);
    }
  }
  const cmds = state && state.commands;
  if (Array.isArray(cmds)) {
    for (const c of cmds) {
      if (c && c.type && !map.has(c.type)) map.set(c.type, c);
    }
  }
  return map;
}

export const CAREER_TRACK_LABELS = {
  tech: { en: 'Tech & Software', ru: 'Технологии и IT' },
  finance: { en: 'Finance & Banking', ru: 'Финансы и банкинг' },
  medicine: { en: 'Medicine & Surgery', ru: 'Медицина и хирургия' },
  allied_health: { en: 'Allied Health', ru: 'Смежная медицина' },
  law: { en: 'Law & Judiciary', ru: 'Право и юриспруденция' },
  science: { en: 'Science & Research', ru: 'Наука и исследования' },
  energy: { en: 'Energy & Utilities', ru: 'Энергетика' },
  consumer: { en: 'Retail & Consumer', ru: 'Торговля и сервис' },
  real_estate: { en: 'Real Estate & Development', ru: 'Недвижимость и девелопмент' },
  defense: { en: 'Defense & Aerospace', ru: 'Оборона и аэрокосмос' },
  education: { en: 'Education & Academia', ru: 'Образование и академия' },
  transport: { en: 'Transport & Aviation', ru: 'Транспорт и авиация' },
  policy: { en: 'Public Policy & Civil Service', ru: 'Госслужба и политика' },
  sports: { en: 'Pro Sports', ru: 'Про-спорт' },
  coaching: { en: 'Coaching & Athletics', ru: 'Тренерство и спорт' },
  creative: { en: 'Creative Arts & Design', ru: 'Творчество и дизайн' },
  strategy: { en: 'Strategy & Chess', ru: 'Стратегия и шахматы' },
  hospitality: { en: 'Hospitality & Culinary', ru: 'Гостеприимство и рестораны' },
  trades: { en: 'Skilled Trades', ru: 'Ремёсла и инженерия' },
  media: { en: 'Media & Film', ru: 'Медиа и кино' },
  public_safety: { en: 'Public Safety', ru: 'Безопасность и службы' },
  military: { en: 'Military Service', ru: 'Военная служба' },
  agritech: { en: 'AgriTech & Farming', ru: 'Агротех и сельское хозяйство' },
  esports: { en: 'Esports & Gaming', ru: 'Киберспорт' },
  mining: { en: 'Mining & Extraction', ru: 'Горное дело и добыча' },
};

export function localizeCareerTrack(trackId, lang = state.lang) {
  const key = String(trackId || '').trim().toLowerCase();
  if (!key) return '';
  const entry = CAREER_TRACK_LABELS[key];
  if (entry) return lang === 'ru' ? entry.ru : entry.en;
  return humanizeEnum(key);
}

export const CANONICAL_SIDE_HUSTLES = [
  {
    id: 'teen_part_time',
    en: 'Teen Part-Time Job',
    ru: 'Подработка для подростков',
    descEn: 'Entry part-time shift work for teens (14–17) to build savings and early work habits.',
    descRu: 'Неполный рабочий день для подростков (14–17 лет): первые деньги и опыт.',
    bw_cost: 12,
  },
  {
    id: 'academic_tutoring',
    en: 'Academic Tutoring',
    ru: 'Репетиторство',
    descEn: 'Steady hourly tutoring income backed by your education and earned degrees.',
    descRu: 'Стабильный почасовой доход на базе образования и дипломов.',
    bw_cost: 14,
  },
  {
    id: 'freelance_consulting',
    en: 'Freelance Consulting',
    ru: 'Фриланс и консалтинг',
    descEn: 'Flexible client project income with strong skill scaling and mental load.',
    descRu: 'Гибкий доход от проектов клиентов с ростом навыков и нагрузкой.',
    bw_cost: 16,
  },
  {
    id: 'gig_delivery',
    en: 'Gig Delivery',
    ru: 'Курьерская доставка',
    descEn: 'Fast on-demand delivery earnings with minimal credential barriers.',
    descRu: 'Быстрый заработок на доставке без строгих требований к диплому.',
    bw_cost: 14,
  },
  {
    id: 'rideshare_driver',
    en: 'Rideshare Driver',
    ru: 'Водитель такси',
    descEn: 'Driving passengers on flexible hours; stronger net yield with your own car.',
    descRu: 'Поездки по гибкому графику; выше доход при наличии личного авто.',
    bw_cost: 15,
  },
  {
    id: 'digital_microshop',
    en: 'Digital Microshop',
    ru: 'Интернет-магазин',
    descEn: 'Run an online niche storefront with scalable recurring sales.',
    descRu: 'Нишевый онлайн-магазин с потенциалом масштабирования выручки.',
    bw_cost: 15,
  },
  {
    id: 'skilled_handyman',
    en: 'Skilled Handyman',
    ru: 'Мастер на час',
    descEn: 'Practical repair and trade jobs; boosted by technical skills and certifications.',
    descRu: 'Ремонтные и бытовые работы; выше доход при наличии ремесленных навыков.',
    bw_cost: 15,
  },
  {
    id: 'indie_app_sideproject',
    en: 'Indie App / Side Project',
    ru: 'Инди-приложение / пет-проект',
    descEn: 'Build software or digital tools with compounding product revenue potential.',
    descRu: 'Разработка софта и цифровых продуктов с накопительным доходом.',
    bw_cost: 18,
  },
];

function localizePropertyClass(raw, ru) {
  const k = String(raw || '').trim().toLowerCase();
  const map = {
    residential: ru ? 'Жилая' : 'Residential',
    office: ru ? 'Офис' : 'Office',
    retail: ru ? 'Торговая' : 'Retail',
    warehouse: ru ? 'Склад' : 'Warehouse',
    multifamily: ru ? 'Многоквартирная' : 'Multifamily',
    land: ru ? 'Земля' : 'Land',
    agricultural: ru ? 'Земля' : 'Land',
    commercial: ru ? 'Коммерческая' : 'Commercial',
    industrial: ru ? 'Промышленная' : 'Industrial',
  };
  return map[k] || (ru ? 'Недвижимость' : 'Property');
}

function resolveCountryName(iso3, fallback = '') {
  return localizeCountryISO(iso3, fallback, state.lang);
}

export function stripTUIBrackets(raw) {
  return String(raw || '')
    .replace(/\[(?:Разрешено|Недоступно|Allowed|Unavailable|Locked|Eligible)\]/gi, '')
    .replace(/\[(?:Нужно|Needs?):\s*([^\]]+)\]/gi, '$1')
    .replace(/\s{2,}/g, ' ')
    .trim();
}

const MACRO_LANG_LABELS = {
  english: { en: 'English', ru: 'Английский' },
  spanish: { en: 'Spanish', ru: 'Испанский' },
  french: { en: 'French', ru: 'Французский' },
  german: { en: 'German', ru: 'Немецкий' },
  italian: { en: 'Italian', ru: 'Итальянский' },
  portuguese: { en: 'Portuguese', ru: 'Португальский' },
  russian: { en: 'Russian', ru: 'Русский' },
  mandarin: { en: 'Mandarin Chinese', ru: 'Китайский (мандарин)' },
  japanese: { en: 'Japanese', ru: 'Японский' },
  korean: { en: 'Korean', ru: 'Корейский' },
  arabic: { en: 'Arabic', ru: 'Арабский' },
  hindi: { en: 'Hindi', ru: 'Хинди' },
  turkish: { en: 'Turkish', ru: 'Турецкий' },
  dutch: { en: 'Dutch', ru: 'Нидерландский' },
  polish: { en: 'Polish', ru: 'Польский' },
  swedish: { en: 'Swedish', ru: 'Шведский' },
  vietnamese: { en: 'Vietnamese', ru: 'Вьетнамский' },
  thai: { en: 'Thai', ru: 'Тайский' },
  indonesian: { en: 'Indonesian', ru: 'Индонезийский' },
};

const COUNTRY_MACRO_LANGS = {
  USA: ['english'], GBR: ['english'], CAN: ['english', 'french'], AUS: ['english'], NZL: ['english'], IRL: ['english'], SGP: ['english', 'mandarin'],
  ESP: ['spanish'], MEX: ['spanish'], ARG: ['spanish'], COL: ['spanish'], CHL: ['spanish'], PER: ['spanish'],
  FRA: ['french'], BEL: ['dutch', 'french'], CHE: ['german', 'french', 'italian'], LUX: ['french', 'german'],
  DEU: ['german'], AUT: ['german'],
  ITA: ['italian'],
  PRT: ['portuguese'], BRA: ['portuguese'],
  RUS: ['russian'], BLR: ['russian'], KAZ: ['russian'],
  CHN: ['mandarin'], TWN: ['mandarin'], HKG: ['mandarin', 'english'],
  JPN: ['japanese'],
  KOR: ['korean'],
  SAU: ['arabic'], ARE: ['arabic', 'english'], EGY: ['arabic'], MAR: ['arabic', 'french'], QAT: ['arabic', 'english'], JOR: ['arabic'],
  IND: ['hindi', 'english'],
  TUR: ['turkish'], AZE: ['turkish'],
  NLD: ['dutch'],
  POL: ['polish'],
  SWE: ['swedish'],
  VNM: ['vietnamese'],
  THA: ['thai'],
  IDN: ['indonesian'],
};

export function canonicalLanguagesForCountry(iso3, countryName, ru) {
  const code = String(iso3 || '').toUpperCase().trim();
  const macro = COUNTRY_MACRO_LANGS[code];
  if (macro && macro.length) {
    return macro.map((id) => ({
      id,
      label: (MACRO_LANG_LABELS[id] && (ru ? MACRO_LANG_LABELS[id].ru : MACRO_LANG_LABELS[id].en)) || humanizeEnum(id),
    }));
  }
  const out = [];
  if (/^[A-Z]{3}$/.test(code)) {
    out.push({
      id: `local_national:${code}`,
      label: ru
        ? `Национальный язык (${countryName || code})`
        : `National Language (${countryName || code})`,
    });
  }
  out.push({
    id: 'english',
    label: ru ? 'Английский (международный)' : 'English (International)',
  });
  return out;
}

const CANONICAL_DOMAINS = new Set(['life', 'career', 'finance', 'health', 'social', 'civic', 'world', 'legal', 'education']);

function normalizeChronDomain(c) {
  const raw = String((c && (c.domain || c.category)) || 'life').toLowerCase().trim();
  if (CANONICAL_DOMAINS.has(raw)) return raw;
  if (raw === 'event' || raw === 'milestone' || raw === 'story') return 'life';
  if (raw === 'money' || raw === 'business' || raw === 'market' || raw === 'tax') return 'finance';
  if (raw === 'work' || raw === 'job') return 'career';
  if (raw === 'family' || raw === 'kinship' || raw === 'relationship') return 'social';
  if (raw === 'crime' || raw === 'court' || raw === 'law') return 'legal';
  if (raw === 'politics' || raw === 'government') return 'civic';
  if (raw === 'school' || raw === 'university' || raw === 'study') return 'education';
  if (raw === 'geo' || raw === 'travel' || raw === 'macro') return 'world';
  return 'life';
}

function normalizeSentiment(raw) {
  const s = String(raw || 'neutral').toLowerCase().trim();
  if (s === 'positive' || s === 'good') return 'positive';
  if (s === 'negative' || s === 'bad') return 'negative';
  if (s === 'warning' || s === 'warn' || s === 'caution') return 'warning';
  return 'neutral';
}

function normalizeImportance(raw) {
  const imp = String(raw || 'routine').toLowerCase().trim();
  if (imp === 'milestone' || imp === 'major') return 'milestone';
  if (imp === 'notable' || imp === 'medium') return 'notable';
  return 'routine';
}

// Focused Decision Interrupt Modal (#dlg-interrupt) with 1–9 keyboard shortcuts, Minimize/Park & Disabled Choices
export function renderInterrupts(intrs, onResolve, onForkHere) {
  const dlg = $('dlg-interrupt');
  const banner = $('minimized-decision-banner');
  if (!dlg) return;
  const ov = (state.bundle && state.bundle.overview) || {};
  const ru = state.lang === 'ru';
  if (!intrs || !intrs.length || (state.autopilotEnabled && state.hideDecisionCardsAuto && !state.autopilotPausedByInterrupt)) {
    state.minimizedInterruptId = '';
    if (banner) banner.classList.add('hidden');
    if (dlg.open) dlg.close();
    updateNotificationBadge();
    return;
  }
  const head = intrs[0];
  const titleTxt = (head.title && head.title.text) || humanizeEnum(head.id);
  const cleanDate = String(ov.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  if ($('dlg-interrupt-title')) $('dlg-interrupt-title').textContent = titleTxt;
  if ($('intr-date-badge')) $('intr-date-badge').textContent = cleanDate;
  if ($('intr-body')) $('intr-body').textContent = (head.body && head.body.text) || '';
  if ($('intr-hotkey-hint')) $('intr-hotkey-hint').textContent = t('intr.hotkey_hint');

  const isMinimized = Boolean(state.minimizedInterruptId && state.minimizedInterruptId === (head.id || '__active__'));
  if (banner) {
    if (isMinimized) {
      banner.classList.remove('hidden');
      if ($('min-dec-title')) $('min-dec-title').textContent = titleTxt;
    } else {
      banner.classList.add('hidden');
    }
  }
  updateNotificationBadge();

  const autoPill = $('intr-autoresume-pill');
  if (autoPill) {
    if (state.resumePlayAfterInterrupt) {
      autoPill.classList.add('is-visible');
      autoPill.removeAttribute('aria-hidden');
      autoPill.innerHTML = `${icon('play', 'ico-xs')} ${esc(t('intr.auto_resume'))}`;
    } else {
      autoPill.classList.remove('is-visible');
      autoPill.setAttribute('aria-hidden', 'true');
      autoPill.textContent = '';
    }
  }

  // SA-70: Explain why a decision card appeared while Autopilot is enabled (milestone guardrail / manual choice).
  const apReasonEl = $('intr-autopilot-reason');
  if (apReasonEl) {
    const apOn = Boolean(state.autopilotEnabled || ov.autopilot_enabled || head.autopilot_pause_reason);
    if (apOn) {
      const reasonTxt = (head.autopilot_pause_reason && head.autopilot_pause_reason.text)
        || (ru ? 'Событие требует личного решения (правила паузы на вехах в Автопилоте).' : 'Personal decision required (Autopilot milestone guardrail settings).');
      apReasonEl.classList.remove('hidden');
      apReasonEl.innerHTML = `<div class="kv-row"><span>${icon('bot', 'ico-xs')} <strong>${esc(ru ? 'Автопилот на паузе' : 'Autopilot Paused')}</strong></span><span class="pill pill-accent">${esc(reasonTxt)}</span></div>`;
    } else {
      apReasonEl.classList.add('hidden');
      apReasonEl.innerHTML = '';
    }
  }

  const choices = head.choices && head.choices.length
    ? head.choices
    : [{ id: '', label: { text: ru ? 'Продолжить' : 'Continue' } }];
  const choicesEl = $('intr-choices');
  if (choicesEl) {
    choicesEl.innerHTML = choices.map((ch, idx) => {
      const disabled = Boolean(ch.disabled);
      const costStr = ch.cost ? `<span class="pill ${disabled ? 'warn' : ''}">${esc(formatMoney(ch.cost))}</span>` : '';
      const lockBadge = disabled && ch.disabled_reason ? `<span class="pill pill-crit">${esc(ch.disabled_reason)}</span>` : '';
      const keyBadge = idx < 9 ? `<kbd class="keycap">${idx + 1}</kbd>` : '';
      return `<button class="intr-choice-btn ${disabled ? 'is-disabled' : ''}" data-intr="${esc(head.id)}" data-choice="${esc(ch.id)}" data-choice-idx="${idx + 1}" ${disabled ? 'disabled aria-disabled="true"' : ''} type="button">
        <span class="intr-choice-left">${keyBadge}<span>${esc((ch.label && ch.label.text) || humanizeEnum(ch.id) || (ru ? 'Продолжить' : 'Continue'))}</span></span>
        <span class="footer-btn-group">${costStr}${lockBadge}</span>
      </button>`;
    }).join('');
    choicesEl.querySelectorAll('button[data-intr]').forEach((btn) => {
      btn.addEventListener('click', () => {
        if (btn.disabled) return;
        onResolve(btn.dataset.intr, btn.dataset.choice);
      });
    });
  }

  const secEl = $('intr-secondary-actions');
  if (secEl) {
    secEl.innerHTML = !ov.ironman_mode
      ? `<button id="btn-intr-fork-here" class="cmd-btn" type="button">${icon('git-branch', 'ico-xs')} ${esc(t('intr.fork_here'))}</button>`
      : '';
    const fb = $('btn-intr-fork-here');
    if (fb && onForkHere) {
      fb.addEventListener('click', () => onForkHere(`${ru ? 'Развилка' : 'What-If'}: ${titleTxt}`));
    }
  }

  const mmEl = $('main-menu-overlay');
  const mainMenuVisible = Boolean(state.mainMenuOpen || (mmEl && !mmEl.classList.contains('hidden')));
  if (isMinimized || mainMenuVisible) {
    if (dlg.open) dlg.close();
  } else if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore if another modal is transitioning */ }
  }
}

// 5A.1 Book of Life (UP-54): Header stat_delta strip deduplicating Age/City, .book-milestone for starred moments only, tone & bridge prose
export function renderBook() {
  const art = $('book-article');
  if (!art) return;
  const ru = state.lang === 'ru';
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const book = state.book;
  const ov = (state.bundle && state.bundle.overview) || {};
  if (!book || !book.chapters || !book.chapters.length) {
    if ($('center-badge')) $('center-badge').textContent = t('story.prologue');
    if ($('book-footer-left')) $('book-footer-left').textContent = `${t('story.prologue')} · ${ov.city_name || 'Birthseed'}`;
    art.innerHTML = `
      <div class="card">
        <div class="book-meta">${esc(ov.date || '')} · ${esc(ov.city_name || '')}${ov.country_name ? ', ' + esc(ov.country_name) : ''}</div>
        <h1 class="book-headline">${esc(ov.full_name || 'Birthseed')}</h1>
        <p class="book-prose">${esc(copy.noChapters)}</p>
      </div>`;
    return;
  }
  const ch = book.chapters[state.chapterIdx] || book.chapters[book.chapters.length - 1];
  if ($('center-badge')) $('center-badge').textContent = `${ru ? 'Глава' : 'Ch.'} ${ch.number}`;
  if ($('book-footer-left')) {
    const evCount = Number(book.total_events || 0);
    const chLabel = ru
      ? `Глава ${state.chapterIdx + 1} из ${book.chapters.length}`
      : `Chapter ${state.chapterIdx + 1} of ${book.chapters.length}`;
    if (evCount > 0) {
      const mod10 = evCount % 10;
      const mod100 = evCount % 100;
      const ruUnit = (mod10 === 1 && mod100 !== 11) ? 'веха' : (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14) ? 'вехи' : 'вех');
      const unit = ru ? ruUnit : (evCount === 1 ? 'milestone' : 'milestones');
      $('book-footer-left').textContent = `${chLabel} · ${evCount} ${unit}`;
    } else {
      $('book-footer-left').textContent = chLabel;
    }
  }

  const rawHighlights = Array.isArray(ch.highlights) ? ch.highlights : [];
  const dupMetaRe = /^(age|city|location|возраст|город|место)$/i;
  const statDeltas = [];
  const milestones = [];
  rawHighlights.forEach((hl) => {
    const lbl = String(hl.label || '').trim();
    const kind = String(hl.kind || '').toLowerCase();
    if (dupMetaRe.test(lbl)) return; // Deduplicate Age/City already rendered in .book-meta
    if (kind === 'milestone' || hl.starred || hl.pinned) {
      milestones.push(hl);
    } else if (kind === 'stat_delta' || kind === 'metric' || !kind) {
      statDeltas.push(hl);
    } else {
      milestones.push(hl);
    }
  });

  const statsStripHTML = statDeltas.length ? `
    <div class="book-stats-strip">
      ${statDeltas.map((st) => `
        <div class="book-stat-chip">
          <span class="book-stat-lbl">${esc(st.label)}</span>
          <span class="book-stat-val num">${esc(st.value)}</span>
        </div>`).join('')}
    </div>` : '';

  const paras = (ch.paragraphs || []).map((p) => {
    const cls = ['book-prose'];
    if (p.tone === 'good' || p.tone === 'positive') cls.push('book-prose-good');
    else if (p.tone === 'bad' || p.tone === 'negative') cls.push('book-prose-bad');
    else if (p.tone === 'note') cls.push('book-prose-note');
    if (p.is_bridge) cls.push('book-prose-bridge');
    return `<p class="${cls.join(' ')}">${esc(p.text)}</p>`;
  }).join('');

  const milestoneHTML = milestones.length ? `
    <div class="book-milestones-wrap">
      ${milestones.map((hl) => `<div class="book-milestone">${icon('star-filled', 'ico-xs')} <span><strong>${esc(hl.label)}:</strong> ${esc(hl.value)}</span></div>`).join('')}
    </div>` : '';

  art.innerHTML = `
    <div class="book-meta">${esc(book.title || '')} · ${ch.start_year}–${ch.end_year} · ${esc(ru ? 'Возраст' : 'Age')} ${ch.start_age}–${ch.end_age}${ch.city ? ' · ' + esc(ch.city) : ''}</div>
    <h1 class="book-headline">${esc(ch.title || (ru ? 'Глава' : 'Chapter'))}</h1>
    ${statsStripHTML}
    ${paras || `<p class="book-prose">${esc(copy.noChapters)}</p>`}
    ${milestoneHTML}`;
}

// 5A.1 Graded Chronicle (UP-55 / UP-56 / UP-58): Exact 12-cell Sentiment × Importance CSS Matrix, 9 canonical Domains, yearly milestone pins, no bottom sentinel copy
export function renderChronicle(entries) {
  const el = $('chronicle-list');
  if (!el) return;
  const ru = state.lang === 'ru';
  const cat = state.chronFilter || 'all';
  const query = String(state.chronSearch || '').trim().toLowerCase();
  const milestonesOnly = Boolean(state.chronMilestonesOnly);
  const ov = (state.bundle && state.bundle.overview) || {};

  const starredSet = new Set(state.bookmarkedSeqs || []);
  if (Array.isArray(ov.starred_chronicle_seqs)) {
    ov.starred_chronicle_seqs.forEach((s) => starredSet.add(Number(s)));
  }

  document.querySelectorAll('[data-chron-cat]').forEach((b) => {
    b.classList.toggle('active', b.dataset.chronCat === cat);
  });
  if ($('btn-chron-milestones')) $('btn-chron-milestones').classList.toggle('active-toggle', milestonesOnly);

  const otdStrip = $('on-this-day-strip');
  const otdItems = (state.domainViews.on_this_day && state.domainViews.on_this_day.items) || [];
  if (otdStrip) {
    if (otdItems.length) {
      otdStrip.classList.remove('hidden');
      otdStrip.innerHTML = `<div class="section-title">${esc(ru ? 'В этот день — 10 / 20 / 30 лет назад' : 'On This Day — 10 / 20 / 30 Years Ago')}</div>` +
        otdItems.map((it) => {
          const cleanOtdDate = String(it.date || '').replace(/\s*\([^)]*\)/g, '').trim();
          return `<div class="small-note"><strong>${esc(formatAge(it.years_ago, state.lang))} · ${esc(cleanOtdDate)}:</strong> ${esc(it.text)}</div>`;
        }).join('');
    } else {
      otdStrip.classList.add('hidden');
    }
  }

  const list = (entries || []).filter((c) => {
    const dom = normalizeChronDomain(c);
    if (cat !== 'all' && dom !== cat) return false;
    const imp = normalizeImportance(c.importance);
    if (milestonesOnly && !starredSet.has(Number(c.seq)) && imp !== 'milestone') return false;
    if (query && !String(c.text || '').toLowerCase().includes(query) && !String(c.date || '').toLowerCase().includes(query)) return false;
    return true;
  });

  const playerNotes = (state.domainViews.player_notes || []).filter((n) => {
    if (!n || !n.text) return false;
    if (cat !== 'all' && cat !== 'life') return false;
    if (milestonesOnly) return false;
    if (query && !String(n.text).toLowerCase().includes(query)) return false;
    return true;
  });

  if (!list.length && !playerNotes.length) {
    el.innerHTML = emptyState({
      iconId: 'i-book',
      title: milestonesOnly
        ? (ru ? 'Закладок и вех пока нет' : 'No Milestones or Bookmarks Yet')
        : (ru ? 'Хроника пока пуста' : 'Chronicle Empty'),
      description: milestonesOnly
        ? (ru ? 'Отмечайте важные события звёздочкой, чтобы быстро возвращаться к ним.' : 'Star important events to build your milestone timeline.')
        : t('story.no_chapters'),
    });
    return;
  }
  if (entries && entries.length) state.chronicleBefore = entries[0].seq || 0;

  // Count milestone beats per year so yearly dividers highlight milestone beats cleanly (UP-58)
  const ordered = list.slice().reverse();
  const yearMilestones = new Map();
  ordered.forEach((c) => {
    const cleanDate = String(c.date || '').replace(/\s*\([^)]*\)/g, '').trim();
    const yrMatch = cleanDate.match(/\d{4}/);
    const yr = yrMatch ? yrMatch[0] : '';
    if (yr && (normalizeImportance(c.importance) === 'milestone' || starredSet.has(Number(c.seq)))) {
      yearMilestones.set(yr, (yearMilestones.get(yr) || 0) + 1);
    }
  });

  let lastYear = '';
  const rowsHTML = [];
  if (playerNotes.length) {
    playerNotes.slice().reverse().forEach((n) => {
      rowsHTML.push(`
        <article class="chron-row chron-row-note chron-sent-neutral chron-imp-notable">
          <div class="chron-card-body">
            <div class="chron-meta-line"><span class="chron-date">${esc(ru ? `Мес. ${n.tick ?? 0}` : `M${n.tick ?? 0}`)}</span><span class="chron-sep">·</span><span class="accent bold">${esc(ru ? 'Личная заметка' : 'Personal Note')}</span></div>
            <div class="chron-headline">${esc(n.text)}</div>
          </div>
        </article>`);
    });
  }
  ordered.forEach((c) => {
    const cleanDate = String(c.date || '').replace(/\s*\([^)]*\)/g, '').trim();
    const yrMatch = cleanDate.match(/\d{4}/);
    const yr = yrMatch ? yrMatch[0] : '';
    if (yr && yr !== lastYear) {
      lastYear = yr;
      const msCnt = yearMilestones.get(yr) || 0;
      const msBadge = msCnt > 0
        ? `<span class="pill pill-accent chron-year-ms-badge">${icon('star-filled', 'ico-xs')} ${msCnt} ${esc(ru ? 'вех.' : (msCnt === 1 ? 'milestone' : 'milestones'))}</span>`
        : '';
      rowsHTML.push(`<div class="chron-year-divider"><span class="chron-year-pill">${esc(yr)}</span>${msBadge}<span class="chron-year-line"></span></div>`);
    }
    const isStarred = starredSet.has(Number(c.seq));
    const dom = normalizeChronDomain(c);
    const sent = normalizeSentiment(c.sentiment);
    const imp = normalizeImportance(c.importance);
    const domLbl = t(`story.filter_${dom}`, humanizeEnum(dom));
    const sentIcon = imp === 'milestone'
      ? (sent === 'negative' ? 'alert' : 'star-filled')
      : (sent === 'warning' || sent === 'negative' ? 'alert' : '');
    rowsHTML.push(`
      <article class="chron-row chron-sent-${sent} chron-imp-${imp}" data-domain="${esc(dom)}">
        <div class="chron-card-body">
          <div class="chron-meta-line">
            <span class="chron-date">${esc(cleanDate)}</span>
            <span class="chron-sep">·</span>
            <span class="chron-cat-lbl">${esc(domLbl)}</span>
            ${imp === 'milestone' ? `<span class="pill pill-accent">${icon(sentIcon || 'star-filled', 'ico-xs')} ${esc(ru ? 'Веха' : 'Milestone')}</span>` : ''}
            ${c.world_news ? `<span class="pill">${esc(ru ? 'Мир' : 'World')}</span>` : ''}
          </div>
          <div class="chron-headline">${esc(c.text)}</div>
          ${c.cause ? `<div class="chron-cause">${esc(c.cause)}</div>` : ''}
        </div>
        <button class="chron-star-btn ${isStarred ? 'starred' : ''}" data-star-seq="${esc(String(c.seq || 0))}" type="button" aria-pressed="${isStarred ? 'true' : 'false'}" title="${esc(ru ? 'В закладки' : 'Bookmark entry')}">${icon(isStarred ? 'star-filled' : 'star', 'ico-xs')}</button>
      </article>`);
  });
  el.innerHTML = rowsHTML.join('');

  const sentinel = $('chron-scroll-sentinel');
  if (sentinel) {
    if (state.chronLoadingMore) sentinel.innerHTML = renderSkeleton('cards');
    else sentinel.textContent = '';
  }
}

export function renderStoryGroup(timelines, worldNews) {
  const ru = state.lang === 'ru';
  const sub = state.storySub === 'dag' ? 'book' : (state.storySub || 'book');
  document.querySelectorAll('[data-story-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.storySub === sub);
  });
  ['book', 'chronicle', 'news'].forEach((k) => {
    const el = $(`story-sub-${k}`);
    if (el) el.classList.toggle('hidden', k !== sub);
  });
  if (sub === 'book') renderBook();
  else if (sub === 'chronicle') renderChronicle((state.bundle && state.bundle.chronicle) || []);
  else if (sub === 'news') {
    const nwEl = $('world-news-list');
    if (nwEl) {
      const items = (worldNews && worldNews.items) || [];
      nwEl.innerHTML = items.map((n) => {
        const cleanDate = String(n.date || '').replace(/\s*\([^)]*\)/g, '').trim();
        const sent = normalizeSentiment(n.sentiment);
        const imp = normalizeImportance(n.importance || 'notable');
        return `
        <article class="chron-row chron-sent-${sent} chron-imp-${imp}">
          <div class="chron-card-body">
            <div class="chron-meta-line">
              <span class="chron-date">${esc(cleanDate)}</span>
              <span class="chron-sep">·</span>
              <span class="chron-cat-lbl">${esc(t(`story.filter_${n.domain || n.category || 'world'}`, ru ? ({
                world: 'Мир', macro: 'Макро', economy: 'Экономика', geopolitics: 'Геополитика',
                policy: 'Политика', climate: 'Климат', tech: 'Технологии', market: 'Рынки',
                markets: 'Рынки', health: 'Здоровье', society: 'Общество', finance: 'Финансы',
                career: 'Карьера', family: 'Семья', education: 'Образование', civic: 'Общество',
              }[String(n.domain || n.category || 'world').toLowerCase()] || humanizeEnum(n.domain || n.category || 'world')) : humanizeEnum(n.domain || n.category || 'world')))}</span>
              ${n.affects_actor ? `<span class="pill pill-accent">${esc(ru ? 'Затрагивает вас' : 'Affects You')}</span>` : ''}
            </div>
            <div class="chron-headline">${esc(n.text)}</div>
          </div>
        </article>`;
      }).join('') || emptyState({
        iconId: 'i-globe',
        title: ru ? 'Мировых заголовков пока нет' : 'No Global Headlines Yet',
        description: ru ? 'Крупные события мира появятся здесь по мере развития истории.' : 'Major world events will appear here as history unfolds.',
      });
    }
  }
}

export function renderTradeTicket(onApply) {
  const inlineBox = $('trade-ticket');
  const m = state.tradeMarket;
  const dlg = $('dlg-trade-ticket');
  const modalBody = $('trade-ticket-modal-body');
  const modalFoot = $('trade-ticket-modal-foot');
  const titleEl = $('dlg-trade-ticket-title');
  if (!m) {
    if (inlineBox) {
      inlineBox.classList.add('hidden');
      inlineBox.innerHTML = '';
    }
    if (dlg && dlg.open) dlg.close();
    return;
  }
  const ru = state.lang === 'ru';
  const useModal = Boolean(dlg && modalBody);
  const targetBox = useModal ? modalBody : inlineBox;
  if (!targetBox) return;
  if (useModal) {
    if (inlineBox) {
      inlineBox.classList.add('hidden');
      inlineBox.innerHTML = '';
    }
    if (titleEl) titleEl.textContent = `${ru ? 'Торговая заявка' : 'Trade Ticket'}: ${m.ticker || humanizeEnum(m.sector_id)}`;
    if (!dlg.dataset.tradeCloseBound) {
      dlg.dataset.tradeCloseBound = '1';
      dlg.addEventListener('close', () => {
        state.tradeMarket = null;
        state.tradeLiq = null;
      });
    }
  } else {
    inlineBox.classList.remove('hidden');
  }
  const pf = (state.bundle && state.bundle.portfolio) || {};
  const ov = (state.bundle && state.bundle.overview) || {};
  const priceObj = (m.price && m.price.display && m.price.display.minor_units) ? m.price.display : (m.price || {});
  const activeCcy = String(priceObj.currency || (m.price && m.price.currency) || (ov.cash_local && ov.cash_local.currency) || ov.currency || 'USD').toUpperCase();
  const priceSym = String(priceObj.symbol || (activeCcy === 'EUR' ? '€' : activeCcy === 'GBP' ? '£' : activeCcy === 'JPY' ? '¥' : '$'));
  const unitPriceMinor = Number(priceObj.minor_units ?? priceObj.minor ?? 0);
  const fmtEstCost = (sharesCount) => {
    if (unitPriceMinor <= 0) return formatMoney(m.price);
    const totalMajor = (unitPriceMinor * sharesCount) / 100;
    return `${priceSym}${totalMajor.toLocaleString(ru ? 'ru-RU' : 'en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
  };
  const liq = state.tradeLiq;
  const sellBtns = (liq && liq.items && liq.items.length)
    ? liq.items.map((p) => `<button class="cmd-btn" data-sell-millis="${esc(String(p.qty_millis))}" type="button">${esc(ru ? 'Продать' : 'Sell')} ${esc(p.label)} · ${esc(p.gross_text || '')}</button>`).join('')
    : `<span class="muted small-note">${esc(ru ? 'Нет акций для продажи.' : 'No sellable shares held.')}</span>`;

  const footerHTML = `
    <button id="btn-close-ticket" class="cmd-btn" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
    <button id="btn-trade-buy" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Купить акции' : 'Buy Shares')}</button>`;

  targetBox.innerHTML = `
    <div id="trade-ticket-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="sub-card form-stack">
      <div class="kv-row">
        <strong><span data-ticker="1">${esc(m.ticker || humanizeEnum(m.sector_id))}</span> · ${esc(m.name)}</strong>
        <span class="pill pill-accent num">${esc(formatMoney(m.price))}</span>
      </div>
      <div class="kv-row small-note muted">
        <span>${esc(ru ? 'В портфеле' : 'Held')}: <strong class="num">${m.held_shares || 0}</strong></span>
        <span>${esc(ru ? 'Доступно' : 'Available Cash')}: <strong class="num">${esc(formatMoney(pf.total_cash_reserve || ov.cash_local))}</strong></span>
      </div>
      <label class="field-label" for="trade-buy-qty"><span>${esc(ru ? 'Количество акций' : 'Shares to Buy')}</span>
        <input id="trade-buy-qty" class="text-input num" type="number" min="1" step="1" value="1">
      </label>
      <div class="kv-row small-note">
        <span class="muted">${esc(ru ? 'Расчётная стоимость' : 'Estimated Cost')}</span>
        <strong id="trade-est-cost" class="num">${esc(formatMoney(m.price))}</strong>
      </div>
      <div id="trade-preview-box" class="preview-box muted small-note">${esc(ru ? 'Расчёт эффекта сделки…' : 'Calculating order preview…')}</div>
      ${useModal && modalFoot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${footerHTML}</div>`}
    </div>
    <div class="sub-card form-stack">
      <div class="section-title">${esc(ru ? 'Продажа позиции' : 'Sell Position')}</div>
      <div class="action-row">${sellBtns}</div>
    </div>`;

  if (useModal && modalFoot) {
    modalFoot.classList.remove('hidden');
    modalFoot.innerHTML = footerHTML;
  }

  const errEl = targetBox.querySelector('#trade-ticket-error');
  const qtyEl = targetBox.querySelector('#trade-buy-qty');
  const estCostEl = targetBox.querySelector('#trade-est-cost');
  const prevBox = targetBox.querySelector('#trade-preview-box');

  const refreshTradePreview = async () => {
    const shares = Math.max(1, parseInt((qtyEl && qtyEl.value) || '1', 10));
    if (estCostEl) {
      estCostEl.textContent = fmtEstCost(shares);
    }
    if (!prevBox) return;
    try {
      const res = await rpc('sim.preview', {
        lang: state.lang,
        type: 'buy_asset',
        payload: { market_id: Number(m.entity_id), millis: shares * 1000 },
      });
      prevBox.innerHTML = renderPreviewSummaryHTML(res, state.lang);
    } catch {
      prevBox.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
    }
  };
  if (qtyEl) qtyEl.addEventListener('input', refreshTradePreview);
  refreshTradePreview();

  const closeTicket = () => {
    state.tradeMarket = null;
    state.tradeLiq = null;
    if (useModal && dlg.open) dlg.close();
    if (inlineBox) inlineBox.classList.add('hidden');
  };
  const rootForBtns = (useModal && modalFoot) ? modalFoot : targetBox;
  const closeBtn = rootForBtns.querySelector('#btn-close-ticket');
  if (closeBtn) closeBtn.addEventListener('click', closeTicket);
  const buyBtn = rootForBtns.querySelector('#btn-trade-buy');
  if (buyBtn && onApply) {
    buyBtn.addEventListener('click', async () => {
      const shares = Math.max(1, parseInt((qtyEl && qtyEl.value) || '1', 10));
      const ok = await submitModalCommand(
        useModal ? dlg : null,
        onApply,
        'buy_asset',
        { market_id: Number(m.entity_id), millis: shares * 1000 },
        { errorEl: errEl, submitBtn: buyBtn, closeOnSuccess: false },
      );
      if (ok) closeTicket();
    });
  }
  targetBox.querySelectorAll('[data-sell-millis]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const ok = await submitModalCommand(
        useModal ? dlg : null,
        onApply,
        'sell_asset',
        { market_id: Number(m.entity_id), millis: Number(btn.dataset.sellMillis) },
        { errorEl: errEl, submitBtn: btn, closeOnSuccess: false },
      );
      if (ok) closeTicket();
    });
  });
  if (useModal && !dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

export function openAutoInvestModal(onApply) {
  const dlg = $('dlg-auto-invest');
  const body = $('auto-invest-modal-body');
  const foot = $('auto-invest-modal-foot');
  const titleEl = $('dlg-auto-invest-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const aiMode = state.autoInvestMode || 'off';
  const aiBasis = state.autoInvestBasis || 'net_income';
  const aiPct = Number(state.autoInvestPct || 15);
  const aiRes = Number(state.autoInvestReserveMonths || 6);
  if (titleEl) titleEl.textContent = ru ? 'Автоинвестирование (DCA)' : 'Automated Monthly Investing (DCA)';

  const aiFootHTML = `
        <button class="cmd-btn" data-close="dlg-auto-invest" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-ai-save" class="cmd-btn cmd-primary" type="button">${icon('check', 'ico-xs')} ${esc(ru ? 'Сохранить правило' : 'Save Rule')}</button>`;
  body.innerHTML = `
    <div id="ai-modal-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="muted small-note">${esc(ru
      ? 'Настройте автоматическое ежемесячное пополнение инвестиционного портфеля с сохранением подушки безопасности.'
      : 'Configure automated monthly market contributions while preserving your emergency cash reserve.')}</div>
    <div class="form-stack">
      <label class="field-label" for="ai-mode-sel"><span>${esc(ru ? 'Портфель' : 'Target Strategy')}</span>
        <select id="ai-mode-sel" class="select-input">
          <option value="off" ${aiMode === 'off' ? 'selected' : ''}>${esc(ru ? 'Выключено' : 'Off')}</option>
          <option value="bonds" ${aiMode === 'bonds' ? 'selected' : ''}>${esc(ru ? 'Надёжные облигации' : 'Safe Sovereign Bonds')}</option>
          <option value="index" ${aiMode === 'index' ? 'selected' : ''}>${esc(ru ? 'Индексный фонд' : 'Broad Index Fund')}</option>
          <option value="tech" ${aiMode === 'tech' ? 'selected' : ''}>${esc(ru ? 'Технологии и рост' : 'Tech / Growth')}</option>
          <option value="balanced_50_50" ${aiMode === 'balanced_50_50' ? 'selected' : ''}>${esc(ru ? 'Сбалансированный 50/50' : 'Balanced 50/50')}</option>
        </select>
      </label>
      <label class="field-label" for="ai-basis-sel"><span>${esc(ru ? 'База расчёта' : 'Funding Basis')}</span>
        <select id="ai-basis-sel" class="select-input">
          <option value="net_income" ${aiBasis === 'net_income' ? 'selected' : ''}>${esc(ru ? '% от чистого дохода' : '% of Net Income')}</option>
          <option value="cash_surplus" ${aiBasis === 'cash_surplus' ? 'selected' : ''}>${esc(ru ? '% от свободного кэша' : '% of Cash Above Reserve')}</option>
        </select>
      </label>
      <div class="card-grid-2">
        <label class="field-label" for="ai-pct-sel"><span>${esc(ru ? 'Доля взноса' : 'Allocation %')}</span>
          <select id="ai-pct-sel" class="select-input">
            ${[5, 10, 15, 25, 50, 75].map((p) => `<option value="${p}" ${aiPct === p ? 'selected' : ''}>${p}%</option>`).join('')}
          </select>
        </label>
        <label class="field-label" for="ai-res-sel"><span>${esc(ru ? 'Подушка безопасности' : 'Emergency Reserve')}</span>
          <select id="ai-res-sel" class="select-input">
            ${[3, 6, 12, 24].map((r) => `<option value="${r}" ${aiRes === r ? 'selected' : ''}>${esc(ru ? `${r} мес. расходов` : `${r}m Expenses`)}</option>`).join('')}
          </select>
        </label>
      </div>
      ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${aiFootHTML}</div>`}
    </div>`;
  if (foot) foot.innerHTML = aiFootHTML;
  const footScope = foot || body;

  const closeBtn = footScope.querySelector('[data-close="dlg-auto-invest"]');
  if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const errEl = body.querySelector('#ai-modal-error');
  const saveAIBtn = footScope.querySelector('#btn-ai-save');
  if (saveAIBtn && onApply) {
    saveAIBtn.addEventListener('click', async () => {
      const mode = (body.querySelector('#ai-mode-sel') && body.querySelector('#ai-mode-sel').value) || 'off';
      const basis = (body.querySelector('#ai-basis-sel') && body.querySelector('#ai-basis-sel').value) || 'net_income';
      const pct = Number((body.querySelector('#ai-pct-sel') && body.querySelector('#ai-pct-sel').value) || 15);
      const reserve = Number((body.querySelector('#ai-res-sel') && body.querySelector('#ai-res-sel').value) || 6);
      state.autoInvestMode = mode;
      state.autoInvestBasis = basis;
      state.autoInvestPct = pct;
      state.autoInvestReserveMonths = reserve;
      await submitModalCommand(
        dlg,
        onApply,
        '__save_prefs__',
        {
          auto_invest_mode: mode,
          auto_invest_basis: basis,
          auto_invest_pct: pct,
          auto_invest_reserve_months: reserve,
        },
        { errorEl: errEl, submitBtn: saveAIBtn },
      );
    });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// 5B.3 Exchange / Brokerage Terminal + Display-First Auto-Invest Summary Card (PT-20 / SYS-02 / UP-26)
export function renderFullMarkets(pf, markets, extData, onSelectTrade, onApply) {
  const ru = state.lang === 'ru';
  const vis = (state.bundle && state.bundle.ui_visibility) || {};
  const hasDebt = vis.show_total_debt !== false && Number((pf && pf.total_debt_reserve && (pf.total_debt_reserve.minor_units || pf.total_debt_reserve.minor)) || 0) > 0;
  const sum = $('portfolio-summary');
  if (sum) {
    sum.innerHTML = `
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.networth'))}</div><div class="kpi-val pos">${esc(formatMoney(pf.net_worth_reserve))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.cash'))}</div><div class="kpi-val">${esc(formatMoney(pf.total_cash_reserve))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.portfolio'))}</div><div class="kpi-val accent">${esc(formatMoney(pf.total_equity_value))}</div></div>
      ${hasDebt ? `<div class="kpi-box"><div class="kpi-lbl">${esc(t('money.debt'))}</div><div class="kpi-val warn">${esc(formatMoney(pf.total_debt_reserve))}</div></div>` : ''}`;
  }
  renderTradeTicket(onApply);
  const tbl = $('markets-full-table');
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const aiMode = state.autoInvestMode || 'off';
  const aiBasis = state.autoInvestBasis || 'net_income';
  const aiPct = Number(state.autoInvestPct || 15);
  const aiRes = Number(state.autoInvestReserveMonths || 6);
  const modeLabels = {
    off: ru ? 'Выключено' : 'Off',
    bonds: ru ? 'Надёжные облигации' : 'Safe Sovereign Bonds',
    index: ru ? 'Индексный фонд' : 'Broad Index Fund',
    tech: ru ? 'Технологии и рост' : 'Tech / Growth',
    balanced_50_50: ru ? 'Сбалансированный 50/50' : 'Balanced 50/50',
  };
  const basisLabel = aiBasis === 'cash_surplus'
    ? (ru ? 'от свободного кэша' : 'of surplus cash')
    : (ru ? 'от чистого дохода' : 'of net income');

  const autoInvestHTML = age >= 18 ? `
    <div class="card auto-invest-summary ${aiMode !== 'off' ? 'is-active' : ''}" id="auto-invest-card">
      <div class="section-header-row">
        <div class="kv-lbl-with-tip">
          <strong class="card-title">${icon('chart', 'ico-xs')} ${esc(ru ? 'Автоинвестирование (DCA)' : 'Automated Investing (DCA)')}</strong>
          ${infoPopover({
            label: ru ? 'Автоинвестирование (DCA)' : 'Dollar-Cost Averaging (Auto-Invest)',
            what: ru ? 'Автоматически направляет заданную долю дохода или свободного кэша на рынок каждый месяц.' : 'Automatically allocates a set share of net income or surplus cash into chosen assets each month.',
            formula: ru ? 'Ежемесячный взнос после сохранения резервной подушки расходов.' : 'Monthly allocation executed above your emergency reserve floor.',
            improve: ru ? 'Сохраняет подушку безопасности и снижает риск неудачного времени входа.' : 'Maintains your emergency reserve while building long-term compounding wealth.',
          })}
          <span class="pill ${aiMode !== 'off' ? 'pos' : ''}">${esc(aiMode !== 'off' ? `${modeLabels[aiMode] || aiMode} · ${aiPct}% ${basisLabel}` : (ru ? 'Выкл.' : 'Off'))}</span>
        </div>
        <button id="btn-open-auto-invest" class="cmd-btn ${aiMode === 'off' ? '' : 'cmd-primary'}" type="button">${esc(ru ? 'Настроить' : 'Configure')}</button>
      </div>
      ${aiMode !== 'off' ? `<div class="muted small-note">${esc(ru ? `Подушка безопасности: ${aiRes} мес. расходов` : `Emergency Reserve: ${aiRes}m expenses`)}</div>` : ''}
    </div>` : '';

  if (tbl) {
    const allMkts = Array.isArray(markets) ? markets : [];
    const hasAnyHeld = allMkts.some((m) => Number(m.held_shares || 0) > 0);
    const sectors = Array.from(new Set(allMkts.map((m) => m.sector_id).filter(Boolean))).sort();
    const curSector = state.marketsSectorFilter || 'all';
    const curSort = state.marketsSortBy || 'ticker';
    let viewMkts = curSector === 'all' ? allMkts.slice() : allMkts.filter((m) => m.sector_id === curSector);
    viewMkts.sort((a, b) => {
      if (curSort === 'change_desc') return Number(b.change_1m_pct || 0) - Number(a.change_1m_pct || 0);
      if (curSort === 'held_desc') return Number(b.held_shares || 0) - Number(a.held_shares || 0);
      return String(a.ticker || a.sector_id || '').localeCompare(String(b.ticker || b.sector_id || ''));
    });
    const secRu = {
      tech: 'Технологии', energy: 'Энергетика', finance: 'Финансы', real_estate: 'Недвижимость',
      consumer: 'Потребительский сектор', defense: 'Оборона', healthcare: 'Здравоохранение', legal: 'Юриспруденция',
      etf_world: 'Глобальный ETF мира', etf_us500: 'ETF США 500', etf_eu: 'ETF Европы', etf_apac: 'ETF Азии и Тихоокеанья',
      etf_em: 'ETF развивающихся рынков', etf_domestic: 'Национальные индексные ETF',
      etf_balanced_6040: 'Сбалансированный фонд 60/40', etf_target_date_2050: 'Фонд целевой даты 2050',
      reit_domestic: 'Внутренние фонды REIT', reit_global: 'Глобальный фонд REIT',
      gold: 'Физическое золото', commodities: 'Сырьевые товары', crypto_majors: 'Крупные криптовалюты',
    };
    const locSector = (s) => (ru ? (secRu[String(s || '').toLowerCase()] || humanizeEnum(s)) : humanizeEnum(s));
    const rows = viewMkts.slice(0, 60).map((m) => {
      const origIdx = allMkts.indexOf(m);
      const ch = Number(m.change_1m_pct || 0);
      const cls = ch >= 0 ? 'pos' : 'neg';
      const trendPts = ch >= 0 ? '2,14 14,11 26,12 38,5 50,3' : '2,4 14,7 26,6 38,12 50,14';
      const sparkSVG = `<svg class="mkt-mini-spark" viewBox="0 0 52 18" width="40" height="16" aria-hidden="true"><polyline fill="none" stroke="${ch >= 0 ? 'var(--positive)' : 'var(--negative)'}" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" points="${trendPts}"/></svg>`;
      const tickerLabel = m.ticker || locSector(m.sector_id);
      const mktCountry = resolveCountryName(m.country_iso3, ru ? 'Глобальный' : 'Global');
      return `<tr>
        <td>
          <div class="mkt-inst-cell" title="${esc(`${m.name} · ${mktCountry}`)}">
            <span class="mkt-ticker-badge"${m.ticker ? ' data-ticker="1"' : ''}>${esc(tickerLabel)}</span>
            <span class="mkt-inst-name">${esc(m.name)}</span>
          </div>
        </td>
        <td class="num">${esc(formatMoney(m.price))}</td>
        <td class="num ${cls}">${ch >= 0 ? '+' : ''}${ch.toFixed(2)}%</td>
        <td>${sparkSVG}</td>
        <td class="num bold">${m.held_shares || 0}</td>
        <td>${age >= 18 ? `<button class="cmd-btn cmd-primary cmd-compact" data-trade-idx="${origIdx}" type="button">${esc(ru ? 'Торговать' : 'Trade')}</button>` : `<span class="muted small-note">18+</span>`}</td>
      </tr>`;
    }).join('');
    tbl.innerHTML = `
      ${autoInvestHTML}
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Биржевой терминал · Акции и ETF' : 'Exchange Terminal · Equities & ETFs')}</strong>
          <div class="form-row">
            <select id="markets-sector-filter" class="compact-select" data-filter-control="true" aria-label="${esc(ru ? 'Фильтр по сектору' : 'Sector Filter')}">
              <option value="all" ${curSector === 'all' ? 'selected' : ''}>${esc(ru ? 'Все секторы' : 'All Sectors')}</option>
              ${sectors.map((s) => `<option value="${esc(s)}" ${curSector === s ? 'selected' : ''}>${esc(locSector(s))}</option>`).join('')}
            </select>
            <select id="markets-sort-sel" class="compact-select" data-filter-control="true" aria-label="${esc(ru ? 'Сортировка рынков' : 'Sort Markets')}">
              <option value="ticker" ${curSort === 'ticker' ? 'selected' : ''}>${esc(ru ? 'По тикеру' : 'Sort: Ticker')}</option>
              <option value="change_desc" ${curSort === 'change_desc' ? 'selected' : ''}>${esc(ru ? 'По росту 1M %' : 'Sort: 1M %')}</option>
              <option value="held_desc" ${curSort === 'held_desc' ? 'selected' : ''}>${esc(ru ? 'По доле в портфеле' : 'Sort: Held')}</option>
            </select>
            ${age >= 18 && hasAnyHeld ? `<button id="btn-sell-all-assets" class="cmd-btn cmd-danger" type="button">${esc(ru ? 'Продать все акции' : 'Sell All Assets')}</button>` : ''}
          </div>
        </div>
        ${rows ? `<div class="data-table-wrap"><table class="data-table mkt-table"><thead><tr><th>${esc(ru ? 'Инструмент' : 'Instrument')}</th><th class="num">${esc(ru ? 'Цена' : 'Price')}</th><th class="num">1M %</th><th>${esc(ru ? 'Тренд' : 'Trend')}</th><th class="num">${esc(ru ? 'Шт.' : 'Qty')}</th><th>${esc(ru ? 'Сделка' : 'Trade')}</th></tr></thead><tbody>${rows}</tbody></table></div>` : emptyState({ iconId: 'i-chart', title: ru ? 'Нет доступных инструментов' : 'No Market Instruments', description: ru ? 'По выбранному фильтру инструменты не найдены.' : 'No instruments match the selected filter.' })}
      </div>`;
    const openAIBtn = tbl.querySelector('#btn-open-auto-invest');
    if (openAIBtn) {
      openAIBtn.addEventListener('click', () => openAutoInvestModal(onApply));
    }
    const secSel = tbl.querySelector('#markets-sector-filter');
    if (secSel) {
      secSel.addEventListener('change', () => {
        state.marketsSectorFilter = secSel.value || 'all';
        renderFullMarkets(pf, markets, extData, onSelectTrade, onApply);
      });
    }
    const sortSel = tbl.querySelector('#markets-sort-sel');
    if (sortSel) {
      sortSel.addEventListener('change', () => {
        state.marketsSortBy = sortSel.value || 'ticker';
        renderFullMarkets(pf, markets, extData, onSelectTrade, onApply);
      });
    }
    const sellAllBtn = tbl.querySelector('#btn-sell-all-assets');
    if (sellAllBtn && onApply) {
      sellAllBtn.addEventListener('click', async () => {
        const ok = await confirmDialog({
          title: ru ? 'Продать все акции?' : 'Sell All Market Assets?',
          message: ru ? 'Все открытые позиции на фондовом рынке будут ликвидированы по текущей цене.' : 'All held market positions will be liquidated at current market prices.',
          confirmLabel: ru ? 'Продать всё' : 'Sell All',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (!ok) return;
        const sector_id = state.marketsSectorFilter && state.marketsSectorFilter !== 'all' ? state.marketsSectorFilter : '';
        onApply('modern:sell_all_assets', sector_id ? { sector_id } : {});
      });
    }
    if (onSelectTrade) {
      tbl.querySelectorAll('[data-trade-idx]').forEach((btn) => {
        btn.addEventListener('click', () => onSelectTrade(allMkts[Number(btn.dataset.tradeIdx)]));
      });
    }
  }
  const extWrap = $('markets-extended-wrap');
  if (extWrap) {
    extWrap.innerHTML = renderExtendedMarketsSection(extData, onApply);
    bindExtendedMarketsEvents(extWrap, onApply);
  }
}

// 5A.2 Display-First University Enrollment Modal (#dlg-education-enroll, PT-26 / UP-13 / UP-72)
export function openEducationEnrollModal(eduData, onApply, onRefreshEducation) {
  const dlg = $('dlg-education-enroll');
  const body = $('edu-enroll-modal-body');
  const foot = $('edu-enroll-modal-foot');
  const titleEl = $('dlg-edu-enroll-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if (titleEl) titleEl.textContent = ru ? 'Поступление в университет · Пошаговый выбор' : 'University Enrollment & Financing';

  const items = (eduData && eduData.items) || [];
  const allDegrees = items.filter((i) => i.kind === 'degree');
  // PT-26: Filter ineligible degrees (e.g. PhD/MBA at age 18) out of the selectable dropdown!
  const eligibleDegrees = allDegrees.filter((d) => d.eligible !== false);
  const ineligibleDegrees = allDegrees.filter((d) => d.eligible === false);
  const degrees = eligibleDegrees.length ? eligibleDegrees : allDegrees;
  const faculties = items.filter((i) => i.kind === 'faculty');
  const eduMeta = (eduData && eduData.meta) || {};
  const uniOpts = Array.isArray(eduMeta.uni_options) ? eduMeta.uni_options : [];
  // PT-26: Sync Wave 1 study_abroad & study_abroad_destinations keys
  const abroadDests = Array.isArray(eduMeta.study_abroad)
    ? eduMeta.study_abroad
    : (Array.isArray(eduMeta.study_abroad_destinations) ? eduMeta.study_abroad_destinations : []);
  const parentSup = eduMeta.parent_support || {};
  const draft = state.eduDraft || {};
  const preferredDeg = draft.degreeTier || eduMeta.selected_degree || '';
  const selDegObj = degrees.find((d) => d.tier === preferredDeg && d.eligible !== false)
    || degrees.find((d) => d.eligible !== false)
    || degrees[0]
    || null;
  const selDeg = (selDegObj && selDegObj.tier) || 'bachelors';
  const selMajor = draft.majorId || eduMeta.selected_major || (faculties[0] && faculties[0].id) || '';
  const selFacObj = faculties.find((f) => f.id === selMajor) || faculties[0] || null;
  const specs = (selFacObj && Array.isArray(selFacObj.specializations)) ? selFacObj.specializations : [];
  const selSpec = draft.specId && specs.some((s) => s.id === draft.specId) ? draft.specId : ((specs[0] && specs[0].id) || '');
  const selUniIdx = Math.max(0, Math.min(Math.max(0, uniOpts.length - 1), Number(draft.uniIdx || 0)));
  const selUni = uniOpts[selUniIdx] || null;
  const selStudyMode = draft.studyMode || 'full_time';
  const selCountry = draft.targetISO3 || eduMeta.country_iso3 || '';
  const canLoan = Boolean(eduMeta.can_student_loan || (selDegObj && selDegObj.can_use_loan));
  const canICL = Boolean(eduMeta.can_icl_loan || (selUni && selUni.icl_eligible));
  const canParentsFull = Boolean(parentSup.full_eligible);
  const canParentsCopay = Boolean(parentSup.copay_eligible);
  const selPayment = draft.paymentMode || (canLoan ? 'loan' : 'cash');

  const payOptions = [
    { id: 'cash', label: ru ? 'Оплата наличными' : 'Pay Cash Upfront', ok: true },
    { id: 'loan', label: ru ? 'Студенческий кредит (отсрочка)' : 'Deferred Student Loan', ok: canLoan },
    { id: 'icl_loan', label: ru ? 'Кредит от дохода (ICL)' : 'Income-Contingent Loan (ICL)', ok: canICL },
    { id: 'parents_full', label: ru ? 'Оплата родителями (100%)' : 'Parents Pay Tuition (100%)', ok: canParentsFull },
    { id: 'parents_copay', label: ru ? 'Софинансирование с родителями' : 'Parents Co-Pay Tuition', ok: canParentsCopay },
  ];

  const isForeignTarget = Boolean(selCountry && eduMeta.country_iso3 && String(selCountry).toUpperCase() !== String(eduMeta.country_iso3).toUpperCase());
  const targetCountryName = resolveCountryName(selCountry || eduMeta.country_iso3, ru ? 'Дома' : 'Home');

  const eduSummaryHTML = `
        <div class="small-note">
          <strong>${esc(selDegObj ? selDegObj.label : selDeg)}</strong>
          ${selUni ? ` · ${esc(selUni.cost_text || '')} · ${esc(selUni.payoff_line || '')}` : (selDegObj ? ` · ${esc(selDegObj.tuition_text || '')}` : '')}
          ${selDegObj && selDegObj.eligible === false && selDegObj.prereq_text ? ` · <span class="warn">${esc(selDegObj.prereq_text)}</span>` : ''}
        </div>
        <div class="footer-btn-group">
          <button class="cmd-btn" data-close="dlg-education-enroll" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-edu-enroll-submit" class="cmd-btn cmd-primary" ${selDegObj && selDegObj.eligible !== false ? '' : 'disabled'} type="button">${esc(ru ? 'Подать заявление и поступить' : 'Submit Enrollment')}</button>
        </div>`;
  body.innerHTML = `
    <div id="education-enrollment-studio" class="form-stack">
      <div class="section-header-row">
        <span class="muted small-note">${esc(eduMeta.country_note || (ru ? 'Выберите программу, вуз и способ финансирования.' : 'Choose your program, university tier, and tuition financing.'))}</span>
        <div class="footer-btn-group">
          <span class="pill pill-accent">${esc(targetCountryName)}${isForeignTarget ? (ru ? ' · За рубежом' : ' · Abroad') : (ru ? ' · Дома' : ' · Home')}</span>
          ${isForeignTarget
            ? `<button id="btn-edu-reset-home" class="cmd-btn cmd-compact" type="button">${esc(ru ? 'Домашние вузы' : 'Domestic Unis')}</button>`
            : `<button id="btn-edu-open-atlas" class="cmd-btn cmd-compact" type="button">${icon('globe', 'ico-xs')} ${esc(ru ? 'Учёба за рубежом → Атлас' : 'Study Abroad → Atlas')}</button>`}
        </div>
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? '1. Программа и направление' : '1. Program & Field')}</div>
        <div class="edu-studio-grid">
          <label class="field-label" for="edu-deg-select"><span>${esc(ru ? 'Степень / Программа' : 'Degree Tier')}</span>
            <select id="edu-deg-select" class="select-input">
              ${degrees.map((d) => `<option value="${esc(d.tier)}" ${d.tier === selDeg ? 'selected' : ''} ${d.eligible === false ? 'disabled' : ''}>${esc(resolveText(d.label, d.tier))} · ${esc(formatMonths(d.months || 0, state.lang))}${d.enrolled ? ` (${esc(ru ? 'Обучается' : 'Enrolled')})` : ''}</option>`).join('')}
            </select>
          </label>
          <label class="field-label" for="edu-major-select"><span>${esc(ru ? 'Факультет' : 'Faculty / Major')}</span>
            <select id="edu-major-select" class="select-input">
              ${faculties.map((f) => `<option value="${esc(f.id)}" ${f.id === selMajor ? 'selected' : ''}>${esc(f.label)}</option>`).join('')}
            </select>
          </label>
          <label class="field-label" for="edu-spec-select"><span>${esc(ru ? 'Специализация' : 'Specialization')}</span>
            <select id="edu-spec-select" class="select-input">
              ${specs.length ? specs.map((sp) => `<option value="${esc(sp.id)}" ${sp.id === selSpec ? 'selected' : ''}>${esc(sp.label)}</option>`).join('') : `<option value="">${esc(ru ? 'Общий поток' : 'General Track')}</option>`}
            </select>
          </label>
        </div>
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? '2. Вуз, формат и оплата' : '2. University, Format & Financing')}</div>
        <div class="edu-studio-grid">
          ${uniOpts.length ? `
          <label class="field-label" for="edu-uni-select"><span>${esc(ru ? 'Престиж вуза и квота' : 'University Tier & Seat')}</span>
            <select id="edu-uni-select" class="select-input">
              ${uniOpts.map((u, idx) => `<option value="${idx}" ${idx === selUniIdx ? 'selected' : ''}>${esc(stripTUIBrackets(u.title || ''))} · ${esc(u.cost_text || '')} · ${Math.round(u.odds_pct || 0)}%</option>`).join('')}
            </select>
          </label>` : ''}
          <label class="field-label" for="edu-study-mode-select"><span>${esc(ru ? 'Формат обучения' : 'Study Mode')}</span>
            <select id="edu-study-mode-select" class="select-input">
              <option value="full_time" ${selStudyMode === 'full_time' ? 'selected' : ''}>${esc(ru ? 'Очное' : 'Full-Time')}</option>
              <option value="part_time_evening" ${selStudyMode === 'part_time_evening' ? 'selected' : ''}>${esc(ru ? 'Вечернее / заочное' : 'Part-Time / Evening')}</option>
              <option value="open_university" ${selStudyMode === 'open_university' ? 'selected' : ''}>${esc(ru ? 'Открытый университет' : 'Open University')}</option>
            </select>
          </label>
          <label class="field-label" for="edu-payment-select"><span>${esc(ru ? 'Оплата обучения' : 'Tuition Financing')}</span>
            <select id="edu-payment-select" class="select-input">
              ${payOptions.map((po) => `<option value="${esc(po.id)}" ${po.id === selPayment ? 'selected' : ''} ${po.ok ? '' : 'disabled'}>${esc(po.label)}${po.ok ? '' : (ru ? ' — недоступно' : ' — unavailable')}</option>`).join('')}
            </select>
          </label>
        </div>
      </div>
      ${ineligibleDegrees.length ? `
      <details class="studio-adv-details">
        <summary class="studio-adv-summary">${esc(ru ? `Недоступные пока программы (${ineligibleDegrees.length})` : `Locked Higher Degrees (${ineligibleDegrees.length})`)}</summary>
        <div class="form-stack">${ineligibleDegrees.map((d) => `<div class="kv-row"><span class="muted">${esc(resolveText(d.label, d.tier))}</span><span class="small-note warn">${esc(d.prereq_text || (ru ? 'Требуется предыдущая степень' : 'Requires prior degree'))}</span></div>`).join('')}</div>
      </details>` : ''}
      <div id="edu-enroll-error" class="modal-inline-error hidden" role="alert"></div>
      ${foot ? '' : `<div class="edu-summary-bar">${eduSummaryHTML}</div>`}
    </div>`;
  if (foot) foot.innerHTML = eduSummaryHTML;
  const footScope = foot || body;

  const degSel = body.querySelector('#edu-deg-select');
  const majSel = body.querySelector('#edu-major-select');
  const specSel = body.querySelector('#edu-spec-select');
  const uniSel = body.querySelector('#edu-uni-select');
  const modeSel = body.querySelector('#edu-study-mode-select');
  const paySel = body.querySelector('#edu-payment-select');
  const resetHomeBtn = body.querySelector('#btn-edu-reset-home');
  const openAtlasBtn = body.querySelector('#btn-edu-open-atlas');
  const closeEduBtn = footScope.querySelector('[data-close="dlg-education-enroll"]');
  if (closeEduBtn) closeEduBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });

  const rehydrateModal = async (patch) => {
    if (onRefreshEducation) {
      await onRefreshEducation(patch);
      openEducationEnrollModal(state.domainViews.education || eduData, onApply, onRefreshEducation);
    }
  };
  if (degSel) degSel.addEventListener('change', () => rehydrateModal({ degreeTier: degSel.value, uniIdx: 0 }));
  if (majSel) majSel.addEventListener('change', () => rehydrateModal({ majorId: majSel.value, specId: '' }));
  if (resetHomeBtn) resetHomeBtn.addEventListener('click', () => rehydrateModal({ targetISO3: eduMeta.country_iso3 || '', uniIdx: 0 }));
  if (openAtlasBtn) {
    openAtlasBtn.addEventListener('click', () => {
      if (dlg.open) dlg.close();
      const tabWorld = $('tab-world');
      if (tabWorld) tabWorld.click();
    });
  }
  if (specSel) specSel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), specId: specSel.value }; });
  if (uniSel) uniSel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), uniIdx: Number(uniSel.value || 0) }; });
  if (modeSel) modeSel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), studyMode: modeSel.value }; });
  if (paySel) paySel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), paymentMode: paySel.value }; });

  const eduErrEl = body.querySelector('#edu-enroll-error');
  const submitBtn = footScope.querySelector('#btn-edu-enroll-submit');
  if (submitBtn && onApply) {
    submitBtn.addEventListener('click', async () => {
      const payMode = (paySel && paySel.value) || 'cash';
      const chosenUni = uniOpts[Number((uniSel && uniSel.value) || 0)] || null;
      const payload = {
        kind: 'degree',
        degree_tier: (degSel && degSel.value) || selDeg,
        major_id: (majSel && majSel.value) || selMajor,
        specialization_id: (specSel && specSel.value) || selSpec,
        study_mode: (modeSel && modeSel.value) || 'full_time',
        payment_mode: payMode,
        use_loan: payMode === 'loan' || payMode === 'icl_loan',
      };
      if (chosenUni) {
        if (chosenUni.tier) payload.institution_tier = chosenUni.tier;
        if (chosenUni.seat) payload.seat_track = chosenUni.seat;
      }
      if (isForeignTarget && selCountry) {
        payload.target_country_iso3 = selCountry;
      }
      await submitModalCommand(dlg, onApply, 'enroll_education', payload, { errorEl: eduErrEl, submitBtn });
    });
  }

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// 5A.4 Display-First Property & Mortgage Purchase Modal (#dlg-property-buy, PT-39 / UP-72)
export function openPropertyBuyModal(housingMeta, pqData, onApply, onRefreshPropertyQuote) {
  const dlg = $('dlg-property-buy');
  const body = $('property-buy-modal-body');
  const foot = $('property-buy-modal-foot');
  const titleEl = $('dlg-property-buy-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if (titleEl) titleEl.textContent = ru ? 'Покупка недвижимости и ипотечный калькулятор' : 'Buy Property & Mortgage Calculator';

  const reCities = Array.isArray(housingMeta && housingMeta.re_cities) ? housingMeta.re_cities : [];
  const pqMeta = (pqData && pqData.meta) || {};
  const pqPresets = (pqData && pqData.items) || [];
  const pqDraft = state.propQuoteDraft || {};
  const fullCashPreset = pqPresets.find((p) => Number(p.down_pct || 0) >= 100) || null;
  const cashAffordable = pqMeta.can_cash_purchase !== undefined
    ? Boolean(pqMeta.can_cash_purchase)
    : (fullCashPreset ? Boolean(fullCashPreset.valid) : true);

  const firstValidPresetIdx = pqPresets.findIndex((p) => p && p.valid);

  body.innerHTML = `
    <div id="property-mortgage-studio" class="form-stack">
      <div id="prop-buy-error" class="modal-inline-error hidden" role="alert"></div>
      <div class="section-header-row">
        <span class="muted small-note">${esc(ru ? 'Настройте город, тип жилья и условия ипотеки перед покупкой.' : 'Configure city, tier, and mortgage terms before committing.')}</span>
        ${pqMeta.purchase_price_text ? `<span class="pill pill-accent">${esc(pqMeta.purchase_price_text)} · ${Number(pqMeta.annual_rate_pct || 0).toFixed(2)}% ${esc(ru ? 'годовых' : 'APR')}</span>` : ''}
      </div>
      <div class="edu-studio-grid">
        <label class="field-label" for="pq-city-select"><span>${esc(ru ? 'Город' : 'City')}</span>
          <select id="pq-city-select" class="select-input">
            ${reCities.map((c) => {
              const val = c.city_id && c.city_id !== '0' ? `id:${c.city_id}` : `def:${c.city_def_id}`;
              const sel = (pqDraft.cityId && c.city_id === pqDraft.cityId) || (pqDraft.cityDefId && c.city_def_id === pqDraft.cityDefId) || (!pqDraft.cityId && !pqDraft.cityDefId && c.is_local);
              const ctryLbl = c.country_name || resolveCountryName(c.country_iso3);
              return `<option value="${esc(val)}" ${sel ? 'selected' : ''}>${esc(c.city_name)}${ctryLbl ? ` · ${esc(ctryLbl)}` : ''}${c.is_local ? (ru ? ' · Текущий' : ' · Local') : ''}</option>`;
            }).join('')}
          </select>
        </label>
        <label class="field-label" for="pq-tier-select"><span>${esc(ru ? 'Тип жилья' : 'Property Tier')}</span>
          <select id="pq-tier-select" class="select-input">
            ${[
              ['studio', ru ? 'Студия' : 'Studio'],
              ['apartment_1br', ru ? 'Квартира 1-комн.' : '1BR Apartment'],
              ['family_home', ru ? 'Семейный дом' : 'Family Home'],
              ['suburban_house', ru ? 'Загородный дом' : 'Suburban House'],
              ['luxury_penthouse', ru ? 'Пентхаус / Люкс' : 'Luxury Penthouse'],
            ].map(([tid, lbl]) => `<option value="${tid}" ${(pqDraft.propTier || 'apartment_1br') === tid ? 'selected' : ''}>${esc(lbl)}</option>`).join('')}
          </select>
        </label>
        <label class="field-label" for="pq-rate-select"><span>${esc(ru ? 'Ставка' : 'Rate Type')}</span>
          <select id="pq-rate-select" class="select-input">
            <option value="fixed" ${(pqDraft.rateType || 'fixed') === 'fixed' ? 'selected' : ''}>${esc(ru ? 'Фиксированная' : 'Fixed Rate')}</option>
            <option value="variable" ${pqDraft.rateType === 'variable' ? 'selected' : ''}>${esc(ru ? 'Плавающая (ARM)' : 'Variable (ARM)')}</option>
          </select>
        </label>
        <label class="field-label" for="pq-term-select"><span>${esc(ru ? 'Срок ипотеки' : 'Mortgage Term')}</span>
          <select id="pq-term-select" class="select-input">
            <option value="180" ${Number(pqDraft.termMonths || 360) === 180 ? 'selected' : ''}>15 ${esc(ru ? 'лет' : 'Years')}</option>
            <option value="240" ${Number(pqDraft.termMonths || 360) === 240 ? 'selected' : ''}>20 ${esc(ru ? 'лет' : 'Years')}</option>
            <option value="360" ${Number(pqDraft.termMonths || 360) === 360 ? 'selected' : ''}>30 ${esc(ru ? 'лет' : 'Years')}</option>
          </select>
        </label>
      </div>
      ${pqPresets.length ? `
      <div class="card-grid-2 divider-top">
        ${pqPresets.map((pr, idx) => {
          const isFullCash = Number(pr.down_pct || 0) >= 100;
          const errTxt = resolveText(pr.error_text, ru ? 'Недостаточно средств' : 'Insufficient funds');
          const shortErr = errTxt.length > 34 ? `${errTxt.slice(0, 33).trim()}…` : errTxt;
          return `
          <div class="sub-card">
            <div class="kv-row"><strong>${pr.down_pct}% ${esc(ru ? 'взнос' : 'Down')}</strong><span class="num bold">${esc(pr.down_payment_text)}</span></div>
            <div class="muted small-note">${isFullCash ? esc(ru ? 'Без ипотеки (наличные)' : 'All-Cash · No Mortgage') : `${esc(ru ? 'Платёж' : 'Monthly')}: ${esc(pr.monthly_payment_text)}`}</div>
            ${pr.valid
              ? `<button class="cmd-btn${idx === firstValidPresetIdx ? ' cmd-primary' : ''}" data-mort-down="${esc(String(pr.down_payment_minor || 0))}" ${isFullCash ? 'data-mort-cash-preset="1"' : ''} type="button">${esc(isFullCash ? (ru ? 'Купить за наличные' : 'Buy All-Cash') : (ru ? 'Оформить ипотеку' : 'Take Mortgage'))}</button>`
              : lockedAction({ shortReason: shortErr, reason: errTxt })}
          </div>`;
        }).join('')}
      </div>` : ''}
      ${pqMeta.cash_purchase_text ? `<div class="action-row divider-top">
        ${cashAffordable && !fullCashPreset
          ? `<button class="cmd-btn${firstValidPresetIdx === -1 ? ' cmd-primary' : ''}" data-mort-cash="1" type="button">${esc(ru ? 'Купить за наличные' : 'Buy All-Cash')} · ${esc(pqMeta.cash_purchase_text)}</button>`
          : (!fullCashPreset && !cashAffordable)
            ? lockedAction({ shortReason: ru ? 'Недостаточно наличных' : 'Insufficient cash', reason: (fullCashPreset && fullCashPreset.error_text) || (ru ? `Нужно ${pqMeta.cash_purchase_text}` : `Requires ${pqMeta.cash_purchase_text}`) })
            : ''}
        ${pqMeta.est_monthly_rent_text ? `<span class="muted small-note">${esc(ru ? 'Оценка аренды' : 'Est. Rent')}: ${esc(pqMeta.est_monthly_rent_text)}${pqMeta.floor_area_text ? ` · ${esc(pqMeta.floor_area_text)}` : ''}</span>` : ''}
      </div>` : ''}
      ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top"><button class="cmd-btn" data-close="dlg-property-buy" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button></div>`}
    </div>`;
  if (foot) {
    foot.innerHTML = `<button class="cmd-btn" data-close="dlg-property-buy" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
  }
  const footScope = foot || body;

  const pqCloseBtn = footScope.querySelector('[data-close="dlg-property-buy"]');
  if (pqCloseBtn) pqCloseBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const pqErrEl = body.querySelector('#prop-buy-error');
  const pqCitySel = body.querySelector('#pq-city-select');
  const pqTierSel = body.querySelector('#pq-tier-select');
  const pqRateSel = body.querySelector('#pq-rate-select');
  const pqTermSel = body.querySelector('#pq-term-select');
  const triggerPQ = async () => {
    if (!onRefreshPropertyQuote) return;
    const rawC = (pqCitySel && pqCitySel.value) || '';
    const cityId = rawC.startsWith('id:') ? rawC.slice(3) : '';
    const cityDefId = rawC.startsWith('def:') ? rawC.slice(4) : '';
    await onRefreshPropertyQuote({
      cityId,
      cityDefId,
      propTier: (pqTierSel && pqTierSel.value) || 'apartment_1br',
      rateType: (pqRateSel && pqRateSel.value) || 'fixed',
      termMonths: Number((pqTermSel && pqTermSel.value) || 360),
    });
    openPropertyBuyModal(housingMeta, state.propQuoteData || pqData, onApply, onRefreshPropertyQuote);
  };
  [pqCitySel, pqTierSel, pqRateSel, pqTermSel].forEach((sel) => { if (sel) sel.addEventListener('change', triggerPQ); });

  if (onApply) {
    body.querySelectorAll('[data-mort-down]').forEach((btn) => btn.addEventListener('click', async () => {
      const isCashPreset = btn.dataset.mortCashPreset === '1';
      await submitModalCommand(
        dlg,
        onApply,
        'take_mortgage',
        {
          city_id: Number(pqMeta.city_id || 0),
          target_city_def_id: pqMeta.city_def_id || '',
          property_class: pqMeta.property_class || 'residential',
          property_tier: pqMeta.property_tier || 'apartment_1br',
          purchase_price: Number(pqMeta.purchase_price_minor || 0),
          down_payment: isCashPreset ? Number(pqMeta.purchase_price_minor || 0) : Number(btn.dataset.mortDown || 0),
          ...(isCashPreset ? { cash_purchase: true } : {
            rate_type: (pqRateSel && pqRateSel.value) || 'fixed',
            term_months: Number((pqTermSel && pqTermSel.value) || 360),
          }),
          use_mode: pqMeta.use_mode || 'primary',
        },
        { errorEl: pqErrEl, submitBtn: btn },
      );
    }));
    body.querySelectorAll('[data-mort-cash]').forEach((btn) => btn.addEventListener('click', async () => {
      await submitModalCommand(
        dlg,
        onApply,
        'take_mortgage',
        {
          city_id: Number(pqMeta.city_id || 0),
          target_city_def_id: pqMeta.city_def_id || '',
          property_class: pqMeta.property_class || 'residential',
          property_tier: pqMeta.property_tier || 'apartment_1br',
          purchase_price: Number(pqMeta.purchase_price_minor || 0),
          down_payment: Number(pqMeta.purchase_price_minor || 0),
          cash_purchase: true,
          use_mode: pqMeta.use_mode || 'primary',
        },
        { errorEl: pqErrEl, submitBtn: btn },
      );
    }));
  }

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// PT-28: Interactive Career Guide Modal (#dlg-career-guide) — replaces static inline wall
export function openCareerGuideModal(eduData, onApply, onRefreshEducation) {
  const dlg = $('dlg-career-guide');
  const body = $('career-guide-modal-body');
  const foot = $('career-guide-modal-foot');
  const titleEl = $('dlg-career-guide-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const tab = state.careerGuideTab || 'regulated';
  if (titleEl) titleEl.textContent = ru ? 'Гид по профессиям и траекториям' : 'Career Path & Requirements Guide';

  const regulated = [
    { id: 'medicine', degreeTier: 'professional', majorId: 'medicine', title: ru ? 'Медицина и хирургия' : 'Medicine & Surgery', degree: ru ? 'Медицина (MD / MBBS)' : 'Medical Degree (MD / MBBS)', cred: ru ? 'Медицинская лицензия' : 'Medical Board License', tip: ru ? 'Высокий интеллект, профильная школа, экзамен и ординатура.' : 'High intellect, science track, medical school, and board exam.' },
    { id: 'law', degreeTier: 'professional', majorId: 'law', title: ru ? 'Юриспруденция и адвокатура' : 'Law & Judiciary', degree: ru ? 'Право (LLB / JD)' : 'Law Degree (LLB / JD)', cred: ru ? 'Экзамен на статус адвоката' : 'Bar Admission Exam', tip: ru ? 'Сильная риторика, диплом юриста и сдача адвокатского экзамена.' : 'Strong charisma/intellect, law faculty, and bar exam qualification.' },
    { id: 'aviation', degreeTier: 'bachelors', majorId: 'engineering', title: ru ? 'Коммерческая авиация' : 'Commercial Aviation', degree: ru ? 'Авиация / Технический' : 'STEM / Aviation Track', cred: ru ? 'Лицензия пилота (CPL/ATPL)' : 'Commercial Pilot License (ATPL)', tip: ru ? 'Отличное здоровье, лётная сертификация и налёт часов.' : 'Clean medical exam, flight certification, and commercial hours.' },
    { id: 'engineering', degreeTier: 'bachelors', majorId: 'engineering', title: ru ? 'Инженерия и архитектура' : 'Engineering & Architecture', degree: ru ? 'Инженерия / Архитектура' : 'Engineering / Architecture BSc/MSc', cred: ru ? 'Лицензия инженера или архитектора' : 'PE / Chartered Architect License', tip: ru ? 'Математика, диплом бакалавра/магистра и профессиональная аттестация.' : 'STEM faculty degree plus chartered engineering or architecture exam.' },
    { id: 'finance', degreeTier: 'bachelors', majorId: 'finance_econ', title: ru ? 'Инвестбанкинг и финансы' : 'Investment Banking & Finance', degree: ru ? 'Экономика / Финансы / MBA' : 'Economics / Finance / MBA', cred: ru ? 'Сертификат CFA / CPA' : 'CFA / CPA Charter', tip: ru ? 'Финансовый факультет, аттестат CFA/CPA и карьера в секторе.' : 'Finance major, CFA/CPA credential, and corporate networking.' },
    { id: 'academia', degreeTier: 'bachelors', majorId: 'cs_ict', title: ru ? 'Наука и профессура' : 'Research & Tenure Track', degree: ru ? 'Бакалавр → Магистр → PhD' : 'Bachelor → Master → PhD', cred: ru ? 'Научные статьи и патенты' : 'Peer-Reviewed Papers & Patents', tip: ru ? 'Развивайте индекс Хирша через публикации и международные гранты.' : 'Build h-index via published papers, patents, and fellowships.' },
  ];
  const nontrad = [
    { id: 'writer', title: ru ? 'Писатель и сценарист' : 'Author & Screenwriter', path: ru ? 'Творческая студия → Книги / Сценарии' : 'Creative Studio → Books & Scripts', tip: ru ? 'Запускайте проекты в Творческой студии и накапливайте роялти.' : 'Produce manuscripts in Creative Studio to build lifetime royalties.' },
    { id: 'musician', title: ru ? 'Музыкант и дирижёр' : 'Musician & Symphony', path: ru ? 'Слепое прослушивание / Альбомы' : 'Symphony Audition / Albums', tip: ru ? 'Развивайте музыкальное хобби и проходите отбор в оркестр.' : 'Develop music mastery and pass blind symphony auditions.' },
    { id: 'director', title: ru ? 'Кинорежиссёр' : 'Film Director', path: ru ? 'Медиа-студия → Инди и кино' : 'Media Studio → Indie & Feature Films', tip: ru ? 'Начните с короткометражек и масштабируйте бюджеты фильмов.' : 'Start with indie productions and scale into theatrical features.' },
    { id: 'creator', title: ru ? 'Медиа-креатор и айдол' : 'Creator & Idol', path: ru ? 'Канал / Прослушивание в агентство' : 'Creator Channel / Idol Agency', tip: ru ? 'Настройте политику канала или пройдите прослушивание айдола.' : 'Set channel policy for subscriber growth or audition for an agency.' },
    { id: 'athlete', title: ru ? 'Профессиональный спорт' : 'Pro Athlete & Olympian', path: ru ? 'Драфт лиги / Олимпиада' : 'Pro Draft / Olympic Games', tip: ru ? 'Ранняя физическая подготовка, бои/сезоны и переход в тренеры.' : 'High physique, schedule seasons/bouts, then transition to coaching.' },
    { id: 'entrepreneur', title: ru ? 'Предприниматель и политик' : 'Founder & Statesperson', path: ru ? 'Бизнес → IPO / Выборы' : 'Venture → IPO / Civic Ladder R1–R5', tip: ru ? 'Откройте компанию в разделе Деньги или начните кампанию в Политике.' : 'Launch a venture under Money or enter public office under Politics.' },
  ];
  const list = tab === 'regulated' ? regulated : nontrad;
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);

  body.innerHTML = `
    <div class="section-header-row">
      <span class="muted small-note">${esc(ru ? 'Выберите профессию, чтобы увидеть путь и сразу перейти к поступлению.' : 'Pick a career track to inspect prerequisites and jump straight into enrollment.')}</span>
      ${segmentedControl([
        { key: 'regulated', label: ru ? 'Регулируемые профессии' : 'Regulated Ladders' },
        { key: 'nontrad', label: ru ? 'Творчество, спорт и власть' : 'Non-Traditional Tracks' },
      ], tab, 'data-guide-tab')}
    </div>
    <div class="card-grid-2">
      ${list.map((r) => `
        <div class="sub-card">
          <strong class="small-note">${esc(r.title)}</strong>
          <div class="chip-row">
            ${r.degree ? `<span class="pill pill-accent">${esc(r.degree)}</span>` : ''}
            ${r.cred ? `<span class="pill">${esc(r.cred)}</span>` : ''}
            ${r.path ? `<span class="pill pill-accent">${esc(r.path)}</span>` : ''}
          </div>
          <div class="muted small-note">${esc(r.tip)}</div>
          ${r.degreeTier && age >= 16 && eduData ? `<button class="cmd-btn" data-guide-prefill-deg="${esc(r.degreeTier)}" data-guide-prefill-maj="${esc(r.majorId)}" type="button">${esc(ru ? 'Подобрать программу' : 'Select Program')}</button>` : ''}
        </div>`).join('')}
    </div>`;

  body.querySelectorAll('[data-guide-tab]').forEach((btn) => btn.addEventListener('click', () => {
    state.careerGuideTab = btn.dataset.guideTab || 'regulated';
    openCareerGuideModal(eduData, onApply, onRefreshEducation);
  }));
  body.querySelectorAll('[data-guide-prefill-deg]').forEach((btn) => btn.addEventListener('click', async () => {
    const patch = { degreeTier: btn.dataset.guidePrefillDeg, majorId: btn.dataset.guidePrefillMaj };
    state.eduDraft = { ...(state.eduDraft || {}), ...patch };
    if (dlg.open) dlg.close();
    if (onRefreshEducation) await onRefreshEducation(patch);
    openEducationEnrollModal(state.domainViews.education || eduData, onApply, onRefreshEducation);
  }));
  if (foot) {
    foot.innerHTML = `<button class="cmd-btn" data-close="dlg-career-guide" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
    const cgClose = foot.querySelector('[data-close="dlg-career-guide"]');
    if (cgClose) cgClose.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

function buildCareerRoadmapTriggerHTML(ru) {
  return `
    <div class="card" id="career-roadmap-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${icon('briefcase', 'ico-xs')} ${esc(ru ? 'Гид по профессиям' : 'Career Path Guide')}</strong>
          <div class="muted small-note">${esc(ru ? 'Медицина, право, авиация, инженерия, финансы, наука, творчество и спорт — требования и быстрый подбор программы.' : 'Medicine, law, aviation, engineering, finance, research, arts & sports — prerequisites and quick degree matching.')}</div>
        </div>
        <button id="btn-open-career-guide" class="cmd-btn" type="button">${icon('compass', 'ico-xs')} ${esc(ru ? 'Открыть гид' : 'Open Guide')}</button>
      </div>
    </div>`;
}

// SYS-02 / PT-23 / PT-24 / PT-39: Display-First Modals for Side Hustle, Creator Channel, Pro Sports & Commute
export function openCareerToolsModal(kind, ctx, onApply) {
  const dlg = $('dlg-career-modal');
  const body = $('career-modal-body');
  const foot = $('career-modal-foot');
  const titleEl = $('dlg-career-modal-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const footScope = foot || body;

  if (kind === 'hustle') {
    const activeHustle = (ctx && ctx.activeHustle) || '';
    const age = Number((ctx && ctx.age) || 18);
    if (titleEl) titleEl.textContent = ru ? 'Подработка и фриланс' : 'Side Hustle & Freelancing';
    const backendHustles = (ctx && Array.isArray(ctx.sideHustles) && ctx.sideHustles.length)
      ? ctx.sideHustles
      : null;
    const opts = backendHustles
      ? backendHustles.map((h) => {
          const id = String(h.id || h.hustle_id || '');
          const fb = CANONICAL_SIDE_HUSTLES.find((c) => c.id === id);
          const lbl = resolveText(h.label || h.name || h.title, fb ? (ru ? fb.ru : fb.en) : humanizeEnum(id));
          const desc = resolveText(h.description || h.desc || h.summary, fb ? (ru ? fb.descRu : fb.descEn) : '');
          return {
            id,
            lbl,
            desc,
            eligible: h.eligible !== false,
            error_text: resolveText(h.error_text || h.block_reason, ''),
            bw_cost: Number(h.bw_cost ?? (fb ? fb.bw_cost : 0)),
          };
        }).filter((o) => o.id)
      : CANONICAL_SIDE_HUSTLES.map((c) => ({
          id: c.id,
          lbl: ru ? c.ru : c.en,
          desc: ru ? c.descRu : c.descEn,
          eligible: c.id === 'teen_part_time' ? (age >= 12 && age <= 17) : (age >= 16),
          error_text: c.id === 'teen_part_time' && age > 17
            ? (ru ? 'Только до 17 лет' : 'Ages 12–17 only')
            : '',
          bw_cost: c.bw_cost,
        }));
    const firstEligible = opts.find((o) => o.eligible) || opts[0];
    let chosenHustle = (activeHustle && opts.some((o) => o.id === activeHustle))
      ? activeHustle
      : ((firstEligible && firstEligible.id) || 'gig_delivery');
    const loadWord = ru ? 'Нагрузка' : 'Load';
    const hustleFootHTML = `
          <button class="cmd-btn" data-close="dlg-career-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          ${activeHustle ? `<button id="btn-modal-stop-hustle" class="cmd-btn cmd-danger" type="button">${esc(ru ? 'Остановить подработку' : 'Stop Hustle')}</button>` : ''}
          ${activeHustle && age >= 18 ? `<button id="btn-modal-incorp-hustle" class="cmd-btn" type="button">${esc(ru ? 'Оформить в бизнес' : 'Incorporate Hustle')}</button>` : ''}
          <button id="btn-modal-save-hustle" class="cmd-btn cmd-primary" type="button">${esc(activeHustle ? (ru ? 'Сменить подработку' : 'Switch Hustle') : (ru ? 'Начать подработку' : 'Start Side Hustle'))}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="modal-inline-error hidden" role="alert"></div>
        <div class="muted small-note">${esc(ru ? 'Выберите направление подработки:' : 'Select a side hustle direction:')}</div>
        <div class="card-grid-2">
          ${opts.map((o) => `
            <button type="button" class="launch-region-card ${chosenHustle === o.id ? 'selected' : ''}" data-pick-hustle="${esc(o.id)}" aria-pressed="${chosenHustle === o.id ? 'true' : 'false'}"${!o.eligible ? ' disabled' : ''}${o.error_text ? ` title="${esc(o.error_text)}"` : ''}>
              <div class="kv-row">
                <strong>${esc(o.lbl)}</strong>
                ${o.bw_cost > 0 ? `<span class="pill">${esc(loadWord)} +${Math.round(o.bw_cost)}</span>` : ''}
              </div>
              <div class="muted small-note">${esc(o.desc)}</div>
              ${!o.eligible && o.error_text ? `<div class="neg small-note">${esc(o.error_text)}</div>` : ''}
            </button>`).join('')}
        </div>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${hustleFootHTML}</div>`}
      </div>`;
    if (foot) foot.innerHTML = hustleFootHTML;
    const errEl = body.querySelector('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    body.querySelectorAll('[data-pick-hustle]').forEach((card) => {
      card.addEventListener('click', () => {
        if (card.disabled) return;
        chosenHustle = card.dataset.pickHustle || 'gig_delivery';
        body.querySelectorAll('[data-pick-hustle]').forEach((c) => {
          const on = c.dataset.pickHustle === chosenHustle;
          c.classList.toggle('selected', on);
          c.setAttribute('aria-pressed', on ? 'true' : 'false');
        });
      });
    });
    const saveBtn = footScope.querySelector('#btn-modal-save-hustle');
    if (saveBtn && onApply) {
      saveBtn.addEventListener('click', () => submitModalCommand(dlg, onApply, 'toggle_side_hustle', { hustle_id: chosenHustle }, { errorEl: errEl, submitBtn: saveBtn }));
    }
    const stopBtn = footScope.querySelector('#btn-modal-stop-hustle');
    if (stopBtn && onApply) {
      stopBtn.addEventListener('click', async () => {
        const ok = await confirmDialog({
          title: ru ? 'Остановить подработку?' : 'Stop Side Hustle?',
          message: ru ? 'Вы прекратите текущую подработку и потеряете её ежемесячный доход и наработанный прогресс.' : 'You will stop your active side hustle and forfeit its monthly income and momentum.',
          confirmLabel: ru ? 'Остановить' : 'Stop Hustle',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) submitModalCommand(dlg, onApply, 'toggle_side_hustle', { hustle_id: '' }, { errorEl: errEl, submitBtn: stopBtn });
      });
    }
    const incBtn = footScope.querySelector('#btn-modal-incorp-hustle');
    if (incBtn && onApply) {
      incBtn.addEventListener('click', () => submitModalCommand(dlg, onApply, 'incorporate_side_hustle', { hire_manager: false }, { errorEl: errEl, submitBtn: incBtn }));
    }
  } else if (kind === 'school_track') {
    // SA-61: Full 5-track School Track selector with canonical Go enum values & real admission effects.
    const curTrack = String((ctx && ctx.currentTrack) || '').toLowerCase();
    if (titleEl) titleEl.textContent = ru ? 'Профиль старшей школы' : 'Secondary School Track';
    const tracks = [
      ['stem', ru ? 'STEM (Математика и науки)' : 'STEM (Math & Sciences)', ru ? '+8% к поступлению на IT, инженерию, естественные науки и медицину.' : '+8% university admission odds for CS, Engineering, Science & Medicine.'],
      ['economics', ru ? 'Экономика и бизнес' : 'Economics & Business', ru ? '+8% к поступлению на финансы, экономику и менеджмент.' : '+8% university admission odds for Finance, Business & Economics.'],
      ['humanities', ru ? 'Гуманитарный и право' : 'Humanities & Law', ru ? '+8% к поступлению на право, госслужбу, медиа и искусства.' : '+8% university admission odds for Law, Public Policy, Media & Arts.'],
      ['trades', ru ? 'Техникум и ремесло' : 'Vocational & Trades', ru ? '+10% к поступлению в прикладные колледжи и на стажировки.' : '+10% odds for vocational colleges, applied tech & trade apprenticeships.'],
      ['athletics', ru ? 'Спортивный профиль' : 'Athletics Track', ru ? 'Ускоряет рост спортивных навыков и доступ к юношеским лигам.' : 'Boosts athletic progression and competitive youth sports pathways.'],
    ];
    let chosenTrack = tracks.some(([id]) => id === curTrack) ? curTrack : 'stem';
    const trackFootHTML = `
          <button class="cmd-btn" data-close="dlg-career-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-modal-save-track" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Выбрать профиль' : 'Confirm Track')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="modal-inline-error hidden" role="alert"></div>
        <div class="muted small-note">${esc(ru ? 'Профиль школы влияет на шансы поступления в профильные факультеты вузов и старт карьеры:' : 'Your secondary track boosts admission odds into matching university faculties and career paths:')}</div>
        <div class="card-grid-2">
          ${tracks.map(([id, lbl, desc]) => `
            <button type="button" class="launch-region-card ${chosenTrack === id ? 'selected' : ''}" data-pick-track="${esc(id)}" aria-pressed="${chosenTrack === id ? 'true' : 'false'}">
              <strong>${esc(lbl)}</strong>
              <div class="muted small-note">${esc(desc)}</div>
            </button>`).join('')}
        </div>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${trackFootHTML}</div>`}
      </div>`;
    if (foot) foot.innerHTML = trackFootHTML;
    const errEl = body.querySelector('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    body.querySelectorAll('[data-pick-track]').forEach((card) => {
      card.addEventListener('click', () => {
        chosenTrack = card.dataset.pickTrack || 'stem';
        body.querySelectorAll('[data-pick-track]').forEach((c) => {
          const on = c.dataset.pickTrack === chosenTrack;
          c.classList.toggle('selected', on);
          c.setAttribute('aria-pressed', on ? 'true' : 'false');
        });
      });
    });
    const saveBtn = footScope.querySelector('#btn-modal-save-track');
    if (saveBtn && onApply) {
      saveBtn.addEventListener('click', () => submitModalCommand(dlg, onApply, 'enroll_education', { kind: 'secondary_track', track: chosenTrack }, { errorEl: errEl, submitBtn: saveBtn }));
    }
  } else if (kind === 'creator') {
    const ch = (ctx && ctx.channel) || null;
    const niches = (ctx && ctx.niches) || [];
    const policies = (ctx && ctx.policies) || [];
    if (titleEl) titleEl.textContent = ru ? 'Настройки медиа-канала' : 'Creator Channel Settings';
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="modal-inline-error hidden" role="alert"></div>
        <label class="field-label" for="creator-niche-select"><span>${esc(ru ? 'Ниша канала' : 'Channel Niche')}</span>
          <select id="creator-niche-select" class="select-input">
            ${niches.map((n) => `<option value="${esc(n.niche)}"${ch && ch.niche === n.niche ? ' selected' : ''}>${esc(n.label)}</option>`).join('')}
          </select>
        </label>
        <div class="section-title">${esc(ru ? 'Политика публикаций и монетизации' : 'Publishing & Monetization Policy')}</div>
        <div class="action-row">
          ${policies.map((pol) => `<button class="cmd-btn${pol.current ? ' active-toggle' : ''}" data-creator-policy="${esc(pol.policy)}" type="button">${esc(pol.label)}</button>`).join('')}
        </div>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top"><button class="cmd-btn" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button></div>`}
      </div>`;
    if (foot) foot.innerHTML = `<button class="cmd-btn" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
    const errEl = body.querySelector('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    body.querySelectorAll('[data-creator-policy]').forEach((btn) => btn.addEventListener('click', () => {
      const nicheEl = body.querySelector('#creator-niche-select');
      submitModalCommand(dlg, onApply, 'set_creator_channel_policy', { policy: btn.dataset.creatorPolicy, niche: (nicheEl && nicheEl.value) || '' }, { errorEl: errEl, submitBtn: btn });
    }));
  } else if (kind === 'sports') {
    const spMeta = (ctx && ctx.spMeta) || {};
    const spDiscs = (ctx && ctx.spDiscs) || [];
    const proLeagues = spMeta.pro_leagues || [];
    const bg = spMeta.board_games || null;
    const fc = spMeta.favorite_club || null;
    if (titleEl) titleEl.textContent = ru ? 'Спортивная карьера, Олимпиада и клубы' : 'Pro Sports, Olympics, Go/Chess & Fandom';
    const discSel = spDiscs.map((d) => `<option value="${esc(d.id)}"${spMeta.discipline_id === d.id ? ' selected' : ''}>${esc(resolveText(d.label, d.id))} · ${esc(formatMoney(d.camp_fee))}</option>`).join('');
    const leagueSel = proLeagues.map((pl) => `<option value="${esc(pl.id)}"${spMeta.pro_team_league_id === pl.id ? ' selected' : ''}>${esc(pl.label)}</option>`).join('');

    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="modal-inline-error hidden" role="alert"></div>
        ${!spMeta.retired ? `
        <div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Индивидуальные дисциплины и Олимпиада' : 'Individual Disciplines & Olympics')}</div>
          <label class="field-label" for="sports-discipline-select"><span>${esc(ru ? 'Дисциплина' : 'Discipline')}</span>
            <select id="sports-discipline-select" class="select-input">${discSel}</select>
          </label>
          ${spMeta.suspended ? `<span class="pill neg">${esc(ru ? 'Отстранён' : 'Suspended')} · ${esc(formatMonths(spMeta.suspension_months_left || 0, state.lang))}</span>` : spMeta.cooldown_months_left > 0 ? `<span class="muted small-note">${esc(ru ? 'Восстановление' : 'Recovery')}: ${esc(formatMonths(spMeta.cooldown_months_left, state.lang))}</span>` : ''}
          <div class="action-row">
            ${spMeta.can_compete
              ? `<button class="cmd-btn cmd-primary" data-sports-bout="0" type="button">${esc(ru ? 'Назначить бой / сезон' : 'Schedule Bout / Season')}</button>`
              : lockedAction({
                  shortReason: spMeta.suspended ? (ru ? 'Отстранение' : 'Suspended') : (ru ? 'На восстановлении' : 'Recovering'),
                  reason: spMeta.suspended
                    ? (ru ? 'Дождитесь окончания дисквалификации.' : 'Wait until suspension ends.')
                    : (ru ? 'Дождитесь окончания восстановления перед новым стартом.' : 'Complete recovery before scheduling the next bout or season.'),
                })}
            ${spMeta.can_title_bout ? `<button class="cmd-btn" data-sports-bout="1" type="button">${esc(ru ? 'Титульный бой' : 'Championship Bout')}</button>` : ''}
            ${spMeta.can_compete_olympics ? `<button class="cmd-btn" data-sports-olympics="1" type="button">${esc(ru ? 'Олимпиада / Паралимпиада' : 'Olympic / Paralympic Games')}</button>` : ''}
            ${spMeta.can_sign_endorsement ? `<button class="cmd-btn" data-sports-endorse="1" type="button">${esc(ru ? 'Подписать спонсорство' : 'Sign Endorsement')} · ${esc(formatMoney(spMeta.next_endorsement_monthly))}/${esc(ru ? 'мес.' : 'm')}</button>` : ''}
            ${spMeta.active ? `<button class="cmd-btn" data-sports-retire="coach" type="button">${esc(ru ? 'Завершить → Тренер' : 'Retire → Coach')}</button>
            <button class="cmd-btn" data-sports-retire="commentator" type="button">${esc(ru ? 'Завершить → Комментатор' : 'Retire → Commentator')}</button>` : ''}
          </div>
        </div>
        ${leagueSel ? `<div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Командные профессиональные лиги' : 'Pro Team Leagues')}</div>
          <label class="field-label" for="pro-league-select"><span>${esc(ru ? 'Командная лига' : 'Pro Team League')}</span>
            <select id="pro-league-select" class="select-input">${leagueSel}</select>
          </label>
          <div class="action-row">
            <button class="cmd-btn" data-pro-draft="1" type="button">${esc(ru ? 'Драфт лиги' : 'Enter Pro Draft')}</button>
            ${spMeta.pro_team_league_id ? `<button class="cmd-btn" data-pro-contract="renew" type="button">${esc(ru ? 'Контракт / Трансфер' : 'Negotiate Contract')}</button>` : ''}
          </div>
        </div>` : ''}` : ''}
        <div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Шахматы, Го и поддержка клуба' : 'Chess, Go & Club Fandom')}</div>
          <div class="kv-row">
            <span class="small-note muted">${esc(ru ? 'Шахматы / Го' : 'Chess / Go')}: ${bg ? `${ru ? 'Эло' : 'Elo'} ${bg.chess_elo || 0} ${esc(bg.chess_title || '')} · ${ru ? 'Го' : 'Go'} ${esc(bg.go_rank || '—')}` : '—'}</span>
            <span class="small-note muted">${esc(ru ? 'Любимый клуб' : 'Favorite Club')}: ${fc ? `${esc(humanizeEnum(fc.club_id || ''))} · ${fc.matches_attended || 0}` : '—'}</span>
          </div>
          <div class="action-row">
            <button class="cmd-btn" data-board-tourney="chess" type="button">${esc(ru ? 'Турнир по шахматам' : 'Chess Elo Tournament')}</button>
            <button class="cmd-btn" data-board-tourney="go_baduk" type="button">${esc(ru ? 'Турнир по го' : 'Go Dan Tournament')}</button>
            <button class="cmd-btn" data-adopt-club="football" type="button">${esc(ru ? 'Выбрать родной клуб' : 'Adopt Local Club')}</button>
            ${fc ? `<button class="cmd-btn" data-attend-match="derby" type="button">${esc(ru ? 'Пойти на дерби' : 'Attend Derby Match')}</button>` : ''}
          </div>
        </div>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top"><button class="cmd-btn" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button></div>`}
      </div>`;
    if (foot) foot.innerHTML = `<button class="cmd-btn" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;

    const errEl = body.querySelector('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    const fireAndClose = (cmd, payload, btn) => submitModalCommand(dlg, onApply, cmd, payload, { errorEl: errEl, submitBtn: btn });
    body.querySelectorAll('[data-sports-bout]').forEach((btn) => btn.addEventListener('click', () => {
      const discEl = body.querySelector('#sports-discipline-select');
      fireAndClose('schedule_bout_or_season', { discipline_id: (discEl && discEl.value) || 'pro_combat_mma', title_bout: btn.dataset.sportsBout === '1' }, btn);
    }));
    body.querySelectorAll('[data-sports-endorse]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('sign_sports_endorsement', {}, btn)));
    body.querySelectorAll('[data-sports-retire]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('retire_from_sport', { transition_role: btn.dataset.sportsRetire || 'coach' }, btn)));
    body.querySelectorAll('[data-sports-olympics]').forEach((btn) => btn.addEventListener('click', () => {
      const discEl = body.querySelector('#sports-discipline-select');
      fireAndClose('compete_olympics', { discipline_id: (discEl && discEl.value) || 'swimming' }, btn);
    }));
    body.querySelectorAll('[data-pro-draft]').forEach((btn) => btn.addEventListener('click', () => {
      const lgEl = body.querySelector('#pro-league-select');
      fireAndClose('enter_pro_draft', { league_id: (lgEl && lgEl.value) || 'soccer_pyramid' }, btn);
    }));
    body.querySelectorAll('[data-pro-contract]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('negotiate_sports_contract', { mode: btn.dataset.proContract || 'renew' }, btn)));
    body.querySelectorAll('[data-board-tourney]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('compete_board_tournament', { game: btn.dataset.boardTourney || 'chess', tier: 'local' }, btn)));
    body.querySelectorAll('[data-adopt-club]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('adopt_favorite_club', { sport: btn.dataset.adoptClub || 'football' }, btn)));
    body.querySelectorAll('[data-attend-match]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('attend_club_match', { with_friends: true, match_kind: btn.dataset.attendMatch || 'derby' }, btn)));
  } else if (kind === 'commute') {
    const curMode = (ctx && ctx.commuteMode) || 'transit';
    if (titleEl) titleEl.textContent = ru ? 'Способ дороги на работу' : 'Commute Mode';
    const commuteFootHTML = `
          <button class="cmd-btn" data-close="dlg-career-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-set-commute" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить' : 'Apply Commute')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="modal-inline-error hidden" role="alert"></div>
        <label class="field-label" for="commute-mode-select"><span>${esc(ru ? 'Транспорт и зона' : 'Commute Option')}</span>
          <select id="commute-mode-select" class="select-input">
            <option value="walk" ${curMode === 'walk' ? 'selected' : ''}>${esc(ru ? 'Пешком' : 'Walk')}</option>
            <option value="transit" ${curMode === 'transit' ? 'selected' : ''}>${esc(ru ? 'Общественный транспорт' : 'Public Transit')}</option>
            <option value="car" ${curMode === 'car' ? 'selected' : ''}>${esc(ru ? 'Автомобиль' : 'Personal Car')}</option>
            <option value="remote" ${curMode === 'remote' ? 'selected' : ''}>${esc(ru ? 'Удалённо' : 'Remote')}</option>
          </select>
        </label>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${commuteFootHTML}</div>`}
      </div>`;
    if (foot) foot.innerHTML = commuteFootHTML;
    const errEl = body.querySelector('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    const applyBtn = footScope.querySelector('#btn-set-commute');
    if (applyBtn && onApply) {
      applyBtn.addEventListener('click', () => {
        const sel = body.querySelector('#commute-mode-select');
        submitModalCommand(dlg, onApply, 'set_commute_mode', { mode: (sel && sel.value) || 'transit', zone: 'downtown' }, { errorEl: errEl, submitBtn: applyBtn });
      });
    }
  }

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

export function renderLifeGroup(sub, views, onApply, onOpenActions, extraHandlers = {}) {
  const el = $('life-content');
  if (!el) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const vis = (state.bundle && state.bundle.ui_visibility) || {};
  const age = Number(ov.age_years || 0);
  const darkMode = !isLightTheme(state.theme);

  document.querySelectorAll('[data-life-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.lifeSub === sub);
  });
  if (sub === 'profile') {
    renderProfileIdentityView(el, views.identity, onApply, onOpenActions, {
      typology: views.typology,
      aspiration_pairs: views.aspiration_pairs,
      lang: state.lang,
      darkMode,
      onSaveAspiration: extraHandlers.onSaveAspiration,
      onExportAlbum: extraHandlers.onExportAlbum,
      onOpenIdentity: extraHandlers.onOpenIdentity,
      onOpenLifestyle: extraHandlers.onOpenLifestyle,
    });
    return;
  }
  if (sub === 'health') {
    renderHealthView(el, views.identity, views.subscriptions, onApply, { lang: state.lang });
    return;
  }
  if (sub === 'lifestyle') {
    renderLifestyleView(el, views.identity, views.lifestyle, views.subscriptions, onApply, {
      agency_rhythm: views.agency_rhythm,
      sanctuary: views.sanctuary,
      lang: state.lang,
    });
    return;
  }
  const data = views[sub];
  if (!data) {
    el.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  if (sub === 'benchmarks') {
    const rows = (data.rows || []).map((r) => `
      <tr>
        <td class="bold">${esc(r.label)}</td>
        <td class="num">${esc(r.value_text)}</td>
        <td class="num">P${Math.round(r.cohort_pct || 0)}</td>
        <td class="num">P${Math.round(r.country_pct || 0)}</td>
        <td class="num">P${Math.round(r.global_pct || 0)}</td>
        <td class="accent">${esc(r.summary_label || '')}</td>
      </tr>`).join('');
    const survSVG = buildGompertzSurvivalSVG(views.survival_curve, state.lang);
    el.innerHTML = `<div class="muted small-note">${esc(ru ? 'Сравнение со сверстниками' : 'Benchmarks')} · ${esc(resolveCountryName(data.country_iso3))} · ${esc(formatAge(data.age_years || 0, state.lang))}</div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th class="num">${esc(ru ? 'Значение' : 'Value')}</th><th class="num">${esc(ru ? 'Сверстники' : 'Cohort')}</th><th class="num">${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Мир' : 'Global')}</th><th>${esc(ru ? 'Уровень' : 'Standing')}</th></tr></thead><tbody>${rows}</tbody></table></div>
      ${survSVG}`;
    return;
  }
  const items = data.items || [];
  const loadWord = ru ? 'Нагрузка' : 'Load';
  if (sub === 'career') {
    const meta = data.meta || {};
    const conscriptionCard = (ov.in_conscription || meta.in_conscription) ? `
      <div class="card conscription-card" id="conscription-status-panel">
        <div class="section-header-row">
          <strong class="card-title">${icon('shield', 'ico-xs')} ${esc(ru ? 'Срочная военная служба' : 'Active Conscription Service')}</strong>
          <span class="pill warn">${esc(formatMonths(ov.conscription_months_left || meta.conscription_months_left || 0, state.lang))}</span>
        </div>
        <div class="muted small-note">${esc(ru ? 'Гражданское трудоустройство приостановлено на время прохождения обязательной службы. Сохраняйте здоровье и дисциплину.' : 'Civilian employment is paused during mandatory service. Maintain health and discipline until discharge.')}</div>
      </div>` : '';

    const rows = items.slice(0, 30).map((r) => {
      const trackDisplay = resolveText(r.track_text, '') || localizeCareerTrack(r.track_id, state.lang) || r.sector || '';
      return `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(trackDisplay)}</td>
        <td class="num">${esc(r.salary_text || '')}</td>
        <td>${r.eligible ? `<button class="cmd-btn cmd-primary" data-apply-job="${esc(r.def_id)}" type="button">${esc(ru ? 'Откликнуться' : 'Apply')}</button>` : `<span class="muted small-note">${esc(r.block_reason || (ru ? 'Недоступно' : 'Locked'))}</span>`}</td>
      </tr>`;
    }).join('');

    // Card-Based Studios (UP-64 / SYS-02: Display-First — zero inline <select> forms)
    const cs = views.creative_studio;
    const csMeta = (cs && cs.meta) || {};
    const csCatalog = (cs && cs.items) || [];
    let studioHTML = '';
    if (cs && csMeta.unlocked) {
      const ch = csMeta.channel || null;
      const proj = csMeta.active_project || null;
      const policies = csMeta.channel_policies || [];
      const niches = csMeta.channel_niches || [];
      const projOpts = csMeta.project_options || [];
      const curNicheObj = niches.find((n) => ch && n.niche === ch.niche) || niches[0] || null;
      const curPolObj = policies.find((p) => p.current) || null;
      const projBlock = proj
        ? `<div class="sub-card selected-card"><div class="kv-row"><span>${icon('film', 'ico-xs')} ${esc(ru ? 'В производстве' : 'In Production')}: <strong>${esc(proj.medium_label)}</strong></span><span class="num accent">${proj.months_done}/${proj.months_total} ${esc(ru ? 'мес.' : 'm')} · ${esc(ru ? 'Качество' : 'Quality')} ${Math.round(proj.quality_score || 0)}</span></div></div>`
        : `<div class="studio-card-grid">${projOpts.map((opt) => `
            <div class="sub-card studio-tile">
              <div class="kv-row"><strong>${icon('film', 'ico-xs')} ${esc(opt.label)}</strong><span class="pill">${esc(formatMonths(opt.months, state.lang))}</span></div>
              <div class="muted small-note">${esc(ru ? 'Бюджет' : 'Budget')}: ${esc(formatMoney(opt.min_budget))}</div>
              ${opt.can_start
                ? `<button class="cmd-btn" data-start-creative="${esc(opt.medium)}" data-creative-budget="${esc(String(opt.min_budget_usd || 0))}" type="button">${esc(ru ? 'Запустить проект' : 'Produce')}</button>`
                : lockedAction({ shortReason: ru ? 'Недоступно' : 'Locked', reason: opt.block_reason || (ru ? 'Недостаточно средств или свободного времени для запуска проекта.' : 'Insufficient budget or bandwidth to launch this project.') })}
            </div>`).join('')}</div>`;
      const catRows = csCatalog.slice(0, 8).map((w) => `<tr><td class="bold">${esc(w.medium_label)}</td><td>${esc(w.award_label)}</td><td class="num">${Math.round(w.quality_score || 0)}</td><td class="num pos">${w.rights_sold ? esc(ru ? 'Продано' : 'Sold') : esc(formatMoney(w.monthly_royalty))}</td><td class="num">${esc(formatMoney(w.lifetime_revenue))}</td></tr>`).join('');
      const buyoutAmt = csMeta.buyout_value && Number(csMeta.buyout_value.minor_units || csMeta.buyout_value.minor || 0) > 0;
      const idol = csMeta.idol || {};
      const sym = csMeta.symphony || {};
      const idolHTML = `
        <div class="sub-card divider-top" id="idol-symphony-panel">
          <div class="kv-row">
            <strong>${icon('music', 'ico-xs')} ${esc(ru ? 'Сценическое искусство: Айдол и Симфония' : 'Performing Arts: Idol & Symphony')}</strong>
            <span class="pill">${idol.active ? `${esc(idol.stage_label || idol.stage)} · ${(idol.fanclub_size || 0).toLocaleString()} ${esc(ru ? 'фанатов' : 'fans')}` : sym.active ? `${esc(sym.chair_label || sym.chair_rank)}${sym.tier_label ? ` · ${esc(sym.tier_label)}` : ''}` : esc(ru ? 'Доступно к отбору' : 'Auditions Open')}</span>
          </div>
          ${idol.active ? `<div class="small-note muted">${esc(ru ? 'Вокал/Танцы' : 'Vocal/Dance')}: ${Math.round(idol.vocal_skill || 0)}/${Math.round(idol.dance_skill || 0)} · ${esc(ru ? 'Контракт' : 'Contract')}: ${esc(formatMonths(idol.contract_months_left || 0, state.lang))} · ${esc(ru ? 'Долг стажёра' : 'Trainee Debt')}: ${esc(formatMoney(idol.trainee_debt))}</div>` : ''}
          ${sym.active ? `<div class="small-note muted">${esc(ru ? 'Симфония' : 'Symphony')}: ${esc(sym.chair_label || '')} · ${esc(formatMoney(sym.monthly_stipend))}/${esc(ru ? 'мес.' : 'm')} · ${sym.concerts_played || 0} ${esc(ru ? 'концертов' : 'concerts')}</div>` : ''}
          <div class="action-row">
            ${idol.can_audition ? `<button class="cmd-btn" data-idol-audition="mid_tier" type="button">${esc(ru ? 'Прослушивание айдола' : 'Audition Idol Agency')}</button>` : ''}
            ${idol.can_debut ? `<button class="cmd-btn cmd-primary" data-idol-act="debut_eval" type="button">${esc(ru ? 'Оценка дебюта' : 'Debut Evaluation')}</button>` : ''}
            ${idol.can_comeback ? `<button class="cmd-btn${idol.can_debut ? '' : ' cmd-primary'}" data-idol-act="comeback_tour" type="button">${esc(ru ? 'Камбэк и тур' : 'Comeback & Tour')}</button>` : ''}
            ${idol.active && idol.stage === 'group_active' ? `<button class="cmd-btn" data-idol-act="solo_pivot" type="button">${esc(ru ? 'Соло-дебют' : 'Solo Pivot')}</button>` : ''}
            ${idol.active ? `<button class="cmd-btn" data-idol-act="disband_transition" type="button">${esc(ru ? 'Пост-айдол переход' : 'Post-Idol Transition')}</button>` : ''}
            ${sym.can_audition ? `<button class="cmd-btn" data-symphony-audition="violin" type="button">${esc(ru ? 'Слепое прослушивание в оркестр' : 'Blind Symphony Audition')}</button>` : ''}
          </div>
        </div>`;
      studioHTML = `
      <div class="card" id="creative-studio-panel">
        <div class="section-header-row">
          <strong class="card-title">${icon('film', 'ico-xs')} ${esc(ru ? 'Творческая и медиа-студия' : 'Creative & Media Studio')}</strong>
          <div class="action-row">
            <span class="pill pill-accent">${esc(loadWord)} ${csMeta.active_bandwidth || 0} · ${esc(formatMoney(csMeta.total_royalties))}</span>
            <button id="btn-open-creator-modal" class="cmd-btn" type="button">${esc(ru ? 'Настроить канал' : 'Configure Channel')}</button>
          </div>
        </div>
        <div class="sub-card">
          <div class="kv-row">
            <span>${esc(ru ? 'Медиа-канал' : 'Creator Channel')}: <strong>${esc((curNicheObj && curNicheObj.label) || (ru ? 'Не настроен' : 'Not configured'))}</strong>${curPolObj ? ` · ${esc(curPolObj.label)}` : ''}</span>
            ${ch ? `<span class="num muted small-note">${(ch.subscribers || 0).toLocaleString()} ${esc(ru ? 'подписчиков' : 'subs')} · ${esc(formatMoney(ch.ad_rev))}/${esc(ru ? 'мес.' : 'm')}</span>` : ''}
          </div>
        </div>
        ${projBlock}
        ${catRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Проект' : 'Work')}</th><th>${esc(ru ? 'Оценка' : 'Reception')}</th><th class="num">${esc(ru ? 'Качество' : 'Quality')}</th><th class="num">${esc(ru ? 'Роялти / мес.' : 'Royalty / mo')}</th><th class="num">${esc(ru ? 'Всего' : 'Lifetime')}</th></tr></thead><tbody>${catRows}</tbody></table></div>` : ''}
        ${buyoutAmt ? `<div class="action-row"><button class="cmd-btn" data-sell-catalog="1" type="button">${esc(ru ? 'Продать права на каталог' : 'Sell Catalog IP Rights')} · ${esc(formatMoney(csMeta.buyout_value))}</button></div>` : ''}
        ${idolHTML}
      </div>`;
    }
    const inv = views.inventor_lab;
    const invMeta = (inv && inv.meta) || {};
    const invItems = (inv && inv.items) || [];
    let inventorHTML = '';
    if (inv && invMeta.unlocked) {
      const invOpts = invMeta.options || [];
      const protoCards = `<div class="studio-card-grid">${invOpts.map((opt) => `
        <div class="sub-card studio-tile">
          <div class="kv-row"><strong>${icon('flask', 'ico-xs')} ${esc(opt.label)}</strong><span class="pill">${esc(formatMonths(opt.months, state.lang))}</span></div>
          <div class="muted small-note">${esc(ru ? 'Грант/бюджет' : 'R&D Cost')}: ${esc(formatMoney(opt.min_budget))}</div>
          ${opt.can_start
            ? `<button class="cmd-btn" data-start-proto="${esc(opt.domain)}" data-proto-budget="${esc(String(opt.min_budget_usd || 0))}" type="button">${esc(ru ? 'Разработать' : 'Prototype')}</button>`
            : lockedAction({ shortReason: ru ? 'Недоступно' : 'Locked', reason: opt.block_reason || (ru ? 'Недостаточно бюджета или пропускной способности лаборатории.' : 'Insufficient budget or lab bandwidth.') })}
        </div>`).join('')}</div>`;
      const protoRows = invItems.slice(0, 8).map((pr) => `<tr><td class="bold">${esc(pr.domain_label)}</td><td>${esc(pr.stage_label)}</td><td class="num">${pr.months_done}/${pr.months_total} ${esc(ru ? 'мес.' : 'm')}</td><td class="num">${Math.round(pr.quality_score || 0)}</td><td class="num pos">${esc(formatMoney(pr.monthly_royalty))}</td><td>${pr.can_commercialize ? `<button class="cmd-btn" data-comm-proto="${esc(pr.id)}" data-comm-mode="license" type="button">${esc(ru ? 'Лицензия' : 'License')}</button> <button class="cmd-btn" data-comm-proto="${esc(pr.id)}" data-comm-mode="product_launch" type="button">${esc(ru ? 'Запуск' : 'Launch')}</button>` : esc(formatMoney(pr.lifetime_revenue))}</td></tr>`).join('');
      inventorHTML = `
      <div class="card" id="inventor-lab-panel">
        <div class="section-header-row">
          <strong class="card-title">${icon('flask', 'ico-xs')} ${esc(ru ? 'Лаборатория изобретателя' : "Inventor's Lab")}</strong>
          <span class="pill">${esc(loadWord)} ${invMeta.active_bandwidth || 0} · ${invMeta.total_count || 0}/${invMeta.max_prototypes || 16} · ${esc(formatMoney(invMeta.monthly_royalty))}/${esc(ru ? 'мес.' : 'm')}</span>
        </div>
        ${protoCards}
        ${protoRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Прототип' : 'Prototype')}</th><th>${esc(ru ? 'Этап' : 'Stage')}</th><th class="num">${esc(ru ? 'Срок' : 'Term')}</th><th class="num">${esc(ru ? 'Качество' : 'Quality')}</th><th class="num">${esc(ru ? 'Роялти / мес.' : 'Royalty / mo')}</th><th>${esc(ru ? 'Итог / Действие' : 'Action / Total')}</th></tr></thead><tbody>${protoRows}</tbody></table></div>` : ''}
      </div>`;
    }
    const sp = views.sports_career;
    const spMeta = (sp && sp.meta) || {};
    const spDiscs = (sp && sp.items) || [];
    let sportsHTML = '';
    if (sp && (spMeta.unlocked || spMeta.active || spMeta.retired || spMeta.board_games || spMeta.favorite_club)) {
      const bg = spMeta.board_games || null;
      const fc = spMeta.favorite_club || null;
      const medalsTotal = (spMeta.olympic_gold || 0) + (spMeta.olympic_silver || 0) + (spMeta.olympic_bronze || 0);
      sportsHTML = `
      <div class="card" id="sports-career-panel">
        <div class="section-header-row">
          <strong class="card-title">${icon('trophy', 'ico-xs')} ${esc(ru ? 'Профессиональный спорт, Олимпиада, Го/Шахматы и клуб' : 'Pro Sports, Olympics, Go/Chess & Fandom')}</strong>
          <div class="action-row">
            <span class="pill">${spMeta.active ? `#${spMeta.division_rank || 65} · ${spMeta.wins || 0}-${spMeta.losses || 0}` : spMeta.retired ? esc(spMeta.post_career_role_label || (ru ? 'В отставке' : 'Retired')) : esc(ru ? 'Любитель' : 'Amateur')}</span>
            <button id="btn-open-sports-modal" class="cmd-btn" type="button">${esc(ru ? 'Открыть спортивную карьеру' : 'Open Sports Career')}</button>
          </div>
        </div>
        ${spMeta.active || spMeta.retired || medalsTotal > 0 ? `<div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Лига / Пояс' : 'League / Belt')}</div><div class="kpi-val-text">${esc(spMeta.pro_team_league_label || spMeta.belt_dan_label || spMeta.league_label || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пик / Износ' : 'Peak / Wear')}</div><div class="kpi-val">${Math.round((spMeta.athletic_peak_factor || 1) * 100)}% / ${Math.round(spMeta.peak_wear || 0)}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Медали / Пенсия' : 'Olympics / Pension')}</div><div class="kpi-val-text pos">${ru ? `${spMeta.olympic_gold || 0}З ${spMeta.olympic_silver || 0}С ${spMeta.olympic_bronze || 0}Б` : `${spMeta.olympic_gold || 0}G ${spMeta.olympic_silver || 0}S ${spMeta.olympic_bronze || 0}B`} · ${esc(formatMoney(spMeta.olympic_pension_monthly))}/${esc(ru ? 'мес.' : 'm')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Гонорары' : 'Career Purse')}</div><div class="kpi-val pos">${esc(formatMoney(spMeta.lifetime_purse))}</div></div>
        </div>` : `<div class="kv-row small-note muted">
          <span>${esc(ru ? 'Шахматы / Го' : 'Chess / Go')}: ${bg ? `${ru ? 'Эло' : 'Elo'} ${bg.chess_elo || 0} ${esc(bg.chess_title || '')} · ${ru ? 'Го' : 'Go'} ${esc(bg.go_rank || '—')}` : '—'}</span>
          <span>${esc(ru ? 'Любимый клуб' : 'Favorite Club')}: ${fc ? `${esc(humanizeEnum(fc.club_id || ''))} · ${fc.matches_attended || 0}` : '—'}</span>
        </div>`}
      </div>`;
    }
    const jsActive = Boolean(meta.job_search_active);
    const activeHustle = meta.side_hustle_id || '';
    const hustleLabels = {
      teen_part_time: ru ? 'Подработка для подростков' : 'Teen Part-Time Job',
      academic_tutoring: ru ? 'Репетиторство' : 'Academic Tutoring',
      freelance_consulting: ru ? 'Фриланс и консалтинг' : 'Freelance Consulting',
      gig_delivery: ru ? 'Курьерская доставка' : 'Gig Delivery',
      rideshare_driver: ru ? 'Водитель такси' : 'Rideshare Driver',
      digital_microshop: ru ? 'Интернет-магазин' : 'Digital Microshop',
      skilled_handyman: ru ? 'Мастер на час' : 'Skilled Handyman',
      indie_app_sideproject: ru ? 'Инди-приложение / пет-проект' : 'Indie App / Side Project',
      creator_channel: ru ? 'Медиа-канал' : 'Creator Channel',
      licensed_advisory: ru ? 'Лицензированная практика' : 'Licensed Advisory',
    };
    const availMap = buildAvailabilityMap();
    const canRetire = age >= 55 || Boolean(meta.can_early_fire);

    el.innerHTML = `
      ${conscriptionCard}
      <div class="kpi-strip kpi-strip-4">
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Текущая роль' : 'Current Role')}</div><div class="kpi-val-text">${esc(meta.career_name || (ru ? 'Нет' : 'None'))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Зарплата' : 'Salary')}</div><div class="kpi-val pos">${esc(meta.salary_text || '—')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Образование' : 'Education')}</div><div class="kpi-val">${Math.round(meta.education || 0)}/100</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Кредитный рейтинг' : 'Credit Score')}</div><div class="kpi-val accent">${Math.round(meta.credit_score || 0)}</div></div>
      </div>
      ${age >= 16 ? `<div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Управление карьерой и поиском работы' : 'Career & Job Search Controls')}</strong>
          <span class="pill ${jsActive ? 'pos' : ''}">${jsActive ? esc(ru ? 'Поиск работы активен' : 'Job Search Active') : esc(ru ? 'Поиск выключен' : 'Not Searching')}</span>
        </div>
        <div class="action-row">
          <button class="cmd-btn ${jsActive ? '' : 'cmd-primary'}" id="btn-toggle-job-search" data-next-active="${jsActive ? '0' : '1'}" type="button">${jsActive ? esc(ru ? 'Остановить поиск работы' : 'Pause Job Search') : esc(ru ? 'Включить поиск работы' : 'Start Active Job Search')}</button>
          ${gatedActionButton({ cmd: 'run_campaign', label: ru ? 'Кампания поиска работы' : 'Run Job Hunt Campaign', availabilityMap: availMap, attrs: 'data-career-act="run_job_hunt"' })}
          ${meta.employed ? `
            ${gatedActionButton({ cmd: 'negotiate_cola_raise', label: ru ? 'Попросить повышение' : 'Negotiate Raise', availabilityMap: availMap, attrs: 'data-career-act="negotiate_cola_raise"' })}
            <button class="cmd-btn" data-career-act="manage_union" data-union-member="${meta.in_union || meta.union_member ? '1' : '0'}" type="button">${esc(meta.in_union || meta.union_member ? (ru ? 'Выйти из профсоюза' : 'Leave Union') : (ru ? 'Вступить в профсоюз' : 'Join Union'))}</button>
            <button class="cmd-btn cmd-danger" data-career-act="resign_job" type="button">${esc(ru ? 'Уволиться' : 'Resign')}</button>` : ''}
          ${canRetire ? `<button class="cmd-btn" data-career-act="retire" type="button">${esc(ru ? 'Выйти на пенсию' : 'Retire')}</button>` : ''}
        </div>
        <div class="kv-row divider-top">
          <span class="small-note">${esc(ru ? 'Подработка / фриланс' : 'Side Hustle')}: <strong>${esc(activeHustle ? (hustleLabels[activeHustle] || humanizeEnum(activeHustle)) : (ru ? 'Не активна' : 'None'))}</strong></span>
          <div class="action-row">
            <button id="btn-open-hustle-modal" class="cmd-btn" type="button">${esc(activeHustle ? (ru ? 'Изменить подработку' : 'Manage Hustle') : (ru ? 'Начать подработку' : 'Start Side Hustle'))}</button>
            ${activeHustle && age >= 18 ? `<button class="cmd-btn cmd-primary" id="btn-incorp-hustle" type="button">${esc(ru ? 'Оформить в бизнес' : 'Incorporate Hustle')}</button>` : ''}
          </div>
        </div>
      </div>` : emptyState({
        iconId: 'i-briefcase',
        title: ru ? 'Карьера и рынок труда' : 'Career & Labor Market',
        description: ru ? 'Официальное трудоустройство и карьера открываются в старшем подростковом возрасте. Пока сосредоточьтесь на учёбе и развитии талантов.' : 'Formal employment unlocks in late adolescence. Focus on schooling and developing innate talents first.',
        badgeHtml: '<span class="pill">16+</span>',
      })}
      ${age >= 14 ? `<div class="card">
        <div class="section-title">${esc(ru ? 'Доступные вакансии и профессии' : 'Career Openings & Tracks')}</div>
        ${rows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Профессия' : 'Role')}</th><th>${esc(ru ? 'Сектор' : 'Sector')}</th><th class="num">${esc(ru ? 'Оценка дохода' : 'Est. Salary')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${rows}</tbody></table></div>` : emptyState({
          iconId: 'i-briefcase',
          title: ru ? 'Вакансий пока нет' : 'No Open Listings Yet',
          description: jsActive
            ? (ru ? 'Поиск работы активен — свежие предложения появятся в начале следующего месяца.' : 'Job search is active — fresh openings refresh at the start of next month.')
            : (ru ? 'Включите активный поиск работы, чтобы рынок подобрал подходящие вакансии.' : 'Start an active job search to receive fresh local and sector openings.'),
          actionHtml: !jsActive && age >= 16 ? `<button class="cmd-btn cmd-primary" id="btn-empty-start-search" type="button">${esc(ru ? 'Включить поиск работы' : 'Start Job Search')}</button>` : '',
        })}
      </div>` : ''}
      ${studioHTML}
      ${inventorHTML}
      ${sportsHTML}`;
    if (onApply) {
      const jsBtn = el.querySelector('#btn-toggle-job-search');
      if (jsBtn) {
        jsBtn.addEventListener('click', () => onApply('toggle_job_search', { active: jsBtn.dataset.nextActive === '1' }));
      }
      const emptySearchBtn = el.querySelector('#btn-empty-start-search');
      if (emptySearchBtn) {
        emptySearchBtn.addEventListener('click', () => onApply('toggle_job_search', { active: true }));
      }
      const openHustleBtn = el.querySelector('#btn-open-hustle-modal');
      if (openHustleBtn) {
        openHustleBtn.addEventListener('click', () => openCareerToolsModal('hustle', { activeHustle, age, sideHustles: meta.side_hustles }, onApply));
      }
      const openCreatorBtn = el.querySelector('#btn-open-creator-modal');
      if (openCreatorBtn) {
        openCreatorBtn.addEventListener('click', () => openCareerToolsModal('creator', {
          channel: csMeta.channel,
          niches: csMeta.channel_niches || [],
          policies: csMeta.channel_policies || [],
        }, onApply));
      }
      const openSportsBtn = el.querySelector('#btn-open-sports-modal');
      if (openSportsBtn) {
        openSportsBtn.addEventListener('click', () => openCareerToolsModal('sports', { spMeta, spDiscs }, onApply));
      }
      const incBtn = el.querySelector('#btn-incorp-hustle');
      if (incBtn) {
        incBtn.addEventListener('click', () => onApply('incorporate_side_hustle', { hire_manager: false }));
      }
      el.querySelectorAll('[data-apply-job]').forEach((btn) => btn.addEventListener('click', () => onApply('apply_job', { career_def_id: btn.dataset.applyJob })));
      el.querySelectorAll('[data-career-act]').forEach((btn) => btn.addEventListener('click', async () => {
        const act = btn.dataset.careerAct;
        if (act === 'run_job_hunt') {
          onApply('run_campaign', { kind: 'job_hunt' });
        } else if (act === 'manage_union') {
          const isMember = btn.dataset.unionMember === '1';
          onApply('manage_union', { join: !isMember });
        } else if (act === 'resign_job') {
          const ok = await confirmDialog({
            title: ru ? 'Уволиться с текущей работы?' : 'Resign from Current Job?',
            message: ru ? 'Вы потеряете ежемесячную зарплату и рабочий стаж на текущей позиции.' : 'You will leave your current role and forfeit its monthly salary.',
            confirmLabel: ru ? 'Уволиться' : 'Resign',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (ok) onApply('resign_job', {});
        } else if (act === 'retire') {
          const ok = await confirmDialog({
            title: ru ? 'Выйти на пенсию?' : 'Retire from Workforce?',
            message: ru ? 'Вы завершите активную карьеру и перейдёте на пенсионное обеспечение.' : 'You will leave active employment and transition into retirement.',
            confirmLabel: ru ? 'Выйти на пенсию' : 'Retire',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (ok) onApply('retire', {});
        } else {
          onApply(act, {});
        }
      }));
      el.querySelectorAll('[data-start-creative]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('start_creative_project', { medium: btn.dataset.startCreative, budget_usd: Number(btn.dataset.creativeBudget || 0) });
      }));
      el.querySelectorAll('[data-sell-catalog]').forEach((btn) => btn.addEventListener('click', async () => {
        const ok = await confirmDialog({
          title: ru ? 'Продать права на каталог?' : 'Sell Catalog Rights?',
          message: ru ? 'Вы получите единовременную выплату, но навсегда откажетесь от будущих авторских роялти.' : 'You will receive a lump sum buyout and permanently forfeit all future catalog royalties.',
          confirmLabel: ru ? 'Продать права' : 'Sell Catalog Rights',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply('sell_catalog_rights', {});
      }));
      el.querySelectorAll('[data-start-proto]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('start_prototype', { domain: btn.dataset.startProto, budget_usd: Number(btn.dataset.protoBudget || 0) });
      }));
      el.querySelectorAll('[data-comm-proto]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('commercialize_prototype', { prototype_id: btn.dataset.commProto, mode: btn.dataset.commMode || 'license' });
      }));
      el.querySelectorAll('[data-idol-audition]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('audition_idol', { agency_tier: btn.dataset.idolAudition || 'mid_tier' });
      }));
      el.querySelectorAll('[data-idol-act]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('idol_lifecycle_action', { mode: btn.dataset.idolAct || 'comeback_tour' });
      }));
      el.querySelectorAll('[data-symphony-audition]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('audition_symphony', { instrument: btn.dataset.symphonyAudition || 'violin' });
      }));
    }
    return;
  }

  // 5A.2 Education Overview + Modal Enrollment + Interactive Career Guide + Deduplicated Credentials (PT-04 / PT-25..PT-28)
  if (sub === 'education') {
    if (age < 6) {
      el.innerHTML = emptyState({
        iconId: 'i-graduation',
        title: ru ? 'Раннее детство' : 'Early Childhood',
        description: ru ? 'Школьное обучение начнётся с 6 лет. Сейчас ребёнок растёт и развивает базовые склонности.' : 'Formal schooling begins at age 6. Early childhood focuses on growth and foundational development.',
        badgeHtml: '<span class="pill">6+</span>',
      });
      return;
    }
    const degrees = items.filter((i) => i.kind === 'degree');
    const eduMeta = data.meta || {};
    const eduBadges = [];
    if (eduMeta.secondary_track_label) eduBadges.push(`<span class="pill">${esc(eduMeta.secondary_track_label)}</span>`);
    if (eduMeta.magnet_school_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.magnet_school_label)}</span>`);
    if (eduMeta.national_exam_score > 0) eduBadges.push(`<span class="pill pos">${esc(eduMeta.national_exam_label || (ru ? 'Экзамен' : 'Exam'))}: ${Math.round(eduMeta.national_exam_score)}</span>`);
    if (eduMeta.semester_exchange_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.semester_exchange_label)}</span>`);
    if (eduMeta.h_index > 0) eduBadges.push(`<span class="pill">h-index: ${eduMeta.h_index}</span>`);
    if (eduMeta.military_service_months > 0) eduBadges.push(`<span class="pill ${eduMeta.military_pension_vested ? 'pos' : ''}">${esc(ru ? 'Служба' : 'Military')}: ${esc(formatMonths(eduMeta.military_service_months, state.lang))}${eduMeta.military_officer_grade > 0 ? ` · ${ru ? 'Оф.-' : 'O-'}${eduMeta.military_officer_grade}` : ''}${eduMeta.military_pension_vested ? (ru ? ' · Воен. пенсия (20 л.)' : ' · 20y DB') : ''}</span>`);
    if (eduMeta.military_academy_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.military_academy_label)}</span>`);

    // School-only view for ages 6-13 (PT-04: no adult university tuition copy, diplomas, or career wall!)
    if (age < 14) {
      el.innerHTML = `
        <div class="card" id="education-overview-card">
          <div class="section-header-row">
            <strong class="card-title">${icon('graduation', 'ico-xs')} ${esc(ru ? 'Школьное обучение' : 'Primary & Secondary Schooling')}</strong>
            <span class="pill pill-accent">${esc(ru ? 'Школьник' : 'In School')}</span>
          </div>
          ${eduBadges.length ? `<div class="chip-row">${eduBadges.join('')}</div>` : ''}
          <div class="muted small-note">${esc(ru
            ? 'Персонаж учится в школе. Выбор профильного класса, экзамены, университет и профессиональные лицензии откроются в подростковом возрасте (14–16+).'
            : 'Currently attending school. Secondary tracks, national exams, university enrollment, and licenses unlock in adolescence (14–16+).')}</div>
        </div>`;
      return;
    }

    const enrolledDegs = Array.isArray(eduMeta.enrolled_degrees) ? eduMeta.enrolled_degrees : [];
    const earnedDegs = Array.isArray(eduMeta.earned_degrees) ? eduMeta.earned_degrees : [];
    const canUni = vis.show_university !== false && age >= 16;
    const isEnrolled = enrolledDegs.length > 0;
    const availMap = buildAvailabilityMap();

    // PT-28: Deduplicate credentials by def_id, auto-select Earned when Eligible is 0, hide empty tables!
    const rawCreds = (views.credentials && views.credentials.items) || [];
    const seenCredIds = new Set();
    const allCreds = rawCreds.filter((c) => {
      const id = String((c && c.def_id) || '');
      if (!id) return true;
      if (seenCredIds.has(id)) return false;
      seenCredIds.add(id);
      return true;
    });
    const ownedCreds = allCreds.filter((c) => c.owned || c.group === 'owned');
    const catalogCreds = allCreds.filter((c) => c.group !== 'owned');
    const eligibleCreds = catalogCreds.filter((c) => !c.owned && (c.eligible_now || !c.blocked));
    const showCredsCard = (age >= 16 || ownedCreds.length > 0) && (ownedCreds.length > 0 || catalogCreds.length > 0);
    const defaultCredTab = eligibleCreds.length > 0 ? 'eligible' : (ownedCreds.length > 0 ? 'earned' : 'all');
    const credTab = state.credTab || defaultCredTab;
    const shownCreds = credTab === 'earned' ? ownedCreds : credTab === 'eligible' ? eligibleCreds : catalogCreds;

    const credsCardHTML = showCredsCard ? `
      <div class="card" id="credentials-3tab-card">
        <div class="section-header-row">
          <strong class="card-title">${icon('award', 'ico-xs')} ${esc(ru ? 'Профессиональные лицензии и сертификаты' : 'Professional Licenses & Certificates')}</strong>
          ${segmentedControl([
            { key: 'earned', label: `${ru ? 'Получено' : 'Earned'} (${ownedCreds.length})` },
            { key: 'eligible', label: `${ru ? 'Доступно сейчас' : 'Eligible Now'} (${eligibleCreds.length})` },
            { key: 'all', label: `${ru ? 'Все' : 'Browse All'} (${catalogCreds.length})` },
          ], credTab, 'data-cred-tab')}
        </div>
        ${shownCreds.length ? `<div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Лицензия' : 'Credential')}</th><th class="num">${esc(ru ? 'Сбор' : 'Fee')}</th><th class="num">${esc(ru ? 'Шанс' : 'Odds')}</th><th>${esc(ru ? 'Статус / Действие' : 'Status / Action')}</th></tr></thead>
            <tbody>${shownCreds.map((l) => `
              <tr>
                <td class="bold">${esc(l.name)}</td>
                <td class="num">${esc(formatMoney(l.price))}</td>
                <td class="num muted">${l.exam_odds ? `${Math.round(Number(l.exam_odds) * 100)}%` : '—'}</td>
                <td>${l.owned
                  ? `<span class="pill pos">${esc(ru ? 'Есть' : 'Held')}</span>`
                  : l.blocked
                    ? lockedAction({ shortReason: ru ? 'Недоступно' : 'Locked', reason: l.reason || (ru ? 'Не выполнены требования' : 'Requirements not met') })
                    : `<button class="cmd-btn cmd-primary" data-buy-cred="${esc(l.def_id)}" type="button">${esc(ru ? 'Сдать экзамен' : 'Take Exam')}</button>`}</td>
              </tr>`).join('')}</tbody>
          </table>
        </div>` : emptyState({
          iconId: 'i-award',
          title: credTab === 'earned' ? (ru ? 'Полученных лицензий пока нет' : 'No Licenses Earned Yet') : (ru ? 'Нет доступных лицензий' : 'No Eligible Licenses Right Now'),
          description: credTab === 'eligible' && ownedCreds.length > 0
            ? (ru ? 'Все доступные сейчас лицензии уже получены — переключитесь на вкладку «Получено» или «Все».' : 'Switch to Earned or Browse All to inspect requirements for higher credentials.')
            : (ru ? 'Повышайте образование и навыки, чтобы открыть профессиональные экзамены.' : 'Advance your education and skills to unlock professional board exams.'),
        })}
      </div>` : '';

    const inSecondarySchool = age >= 14 && age <= 18 && !isEnrolled && !earnedDegs.length;
    const extraEduActions = [
      ...(inSecondarySchool ? [`<button class="cmd-btn" data-edu-act="secondary_track" type="button">${esc(ru ? 'Выбрать профиль школы' : 'Choose School Track')}</button>`] : []),
      ...(age >= 16 ? [
        gatedActionButton({ cmd: 'enroll_education', label: ru ? 'Вечерняя школа' : 'Enroll Night School', availabilityMap: availMap, attrs: 'data-edu-act="night_school"' }),
        gatedActionButton({ cmd: 'enroll_apprenticeship', label: ru ? 'Стажировка (ЧПУ / IT)' : 'Trade Apprenticeship', availabilityMap: availMap, attrs: 'data-edu-act="apprenticeship"' }),
        gatedActionButton({ cmd: 'publish_paper', label: ru ? 'Опубликовать статью' : 'Publish Paper', availabilityMap: availMap, attrs: 'data-edu-act="publish_paper"' }),
        gatedActionButton({ cmd: 'file_patent', label: ru ? 'Подать патент' : 'File Patent', availabilityMap: availMap, attrs: 'data-edu-act="file_patent"' }),
        gatedActionButton({ cmd: 'enter_exam_retake_year', label: ru ? 'Год пересдачи' : 'Exam Retake Year', availabilityMap: availMap, attrs: 'data-v217-cmd="enter_exam_retake_year"' }),
        gatedActionButton({ cmd: 'apply_semester_exchange', label: ru ? 'Семестр по обмену' : 'Semester Exchange', availabilityMap: availMap, attrs: 'data-v217-cmd="apply_semester_exchange"' }),
        gatedActionButton({ cmd: 'start_gap_year', label: ru ? 'Академ. год' : 'Gap Year', availabilityMap: availMap, attrs: 'data-v217-cmd="start_gap_year"' }),
        gatedActionButton({ cmd: 'take_civil_service_exam', label: ru ? 'Экзамен госслужбы' : 'Civil-Service Exam', availabilityMap: availMap, attrs: 'data-v217-cmd="take_civil_service_exam"' }),
        gatedActionButton({ cmd: 'apply_military_academy', label: ru ? 'Военная академия' : 'Military Academy', availabilityMap: availMap, attrs: 'data-v217-cmd="apply_military_academy"' }),
      ] : []),
    ].filter(Boolean).join('');

    el.innerHTML = `
      <div class="card" id="education-overview-card">
        <div class="section-header-row">
          <strong class="card-title">${icon('graduation', 'ico-xs')} ${esc(ru ? 'Образование, дипломы и поступление' : 'Education Overview & Academic Status')}</strong>
          <div class="footer-btn-group">
            <span class="pill ${isEnrolled ? 'pill-accent' : ''}">${esc(isEnrolled ? (ru ? `Обучается (${enrolledDegs.length})` : `Enrolled (${enrolledDegs.length})`) : (ru ? 'Сейчас не учится' : 'Not Enrolled'))}</span>
            ${canUni && degrees.length && !isEnrolled ? `<button id="btn-open-edu-enroll" class="cmd-btn cmd-primary" type="button">${icon('graduation', 'ico-xs')} ${esc(ru ? 'Поступить в университет' : 'Enroll / Apply to University')}</button>` : ''}
            ${canUni && degrees.length && isEnrolled ? `<button id="btn-open-edu-enroll" class="cmd-btn" type="button">${esc(ru ? 'Программы обучения' : 'Degree Programs')}</button>` : ''}
          </div>
        </div>
        ${eduBadges.length ? `<div class="chip-row">${eduBadges.join('')}</div>` : ''}
        ${isEnrolled ? `<div class="form-stack">${enrolledDegs.map((d) => `
          <div class="kv-row">
            <span><strong>${esc(d.tier_label || humanizeEnum(d.tier))}</strong>${d.major_label ? ` · ${esc(d.major_label)}` : ''}${d.country_iso3 ? ` <span class="meta-inline">${esc(d.country_name || resolveCountryName(d.country_iso3))}</span>` : ''}</span>
            <span class="pill pill-accent">${esc(ru ? 'Осталось' : 'Remaining')}: ${esc(formatMonths(d.months_left || 0, state.lang))}</span>
          </div>`).join('')}</div>` : `<div class="muted small-note">${esc(eduMeta.country_note || (ru ? 'В данный момент персонаж не обучается в вузе.' : 'Not currently enrolled in a university program.'))}</div>`}
        <div class="divider-top">
          <div class="kpi-lbl">${esc(ru ? 'Полученные дипломы' : 'Earned Degrees')}</div>
          ${earnedDegs.length ? `<div class="chip-row">${earnedDegs.map((d) => `<span class="pill pos">${esc(d.tier_label || humanizeEnum(d.tier))}${d.major_label ? ` · ${esc(d.major_label)}` : ''}${d.country_iso3 ? ` (${esc(d.country_name || resolveCountryName(d.country_iso3))})` : ''}</span>`).join('')}</div>` : emptyState({
            iconId: 'i-graduation',
            title: ru ? 'Полученных дипломов пока нет' : 'No Degrees Earned Yet',
            description: ru ? 'Завершённые программы высшего и профессионального образования появятся здесь.' : 'Completed higher and professional education programs will appear here.',
          })}
        </div>
        ${extraEduActions ? `<div class="action-row divider-top">${extraEduActions}</div>` : ''}
      </div>
      ${buildCareerRoadmapTriggerHTML(ru)}
      ${credsCardHTML}`;

    const openEnrollBtn = el.querySelector('#btn-open-edu-enroll');
    if (openEnrollBtn) {
      openEnrollBtn.addEventListener('click', () => openEducationEnrollModal(data, onApply, extraHandlers.onRefreshEducation));
    }
    const openGuideBtn = el.querySelector('#btn-open-career-guide');
    if (openGuideBtn) {
      openGuideBtn.addEventListener('click', () => openCareerGuideModal(data, onApply, extraHandlers.onRefreshEducation));
    }
    el.querySelectorAll('[data-cred-tab]').forEach((btn) => btn.addEventListener('click', () => {
      state.credTab = btn.dataset.credTab || 'all';
      renderLifeGroup(sub, views, onApply, onOpenActions, extraHandlers);
    }));
    if (onApply) {
      el.querySelectorAll('[data-buy-cred]').forEach((btn) => btn.addEventListener('click', () => onApply('buy_item', { item_def_id: btn.dataset.buyCred })));
      el.querySelectorAll('[data-edu-act]').forEach((btn) => btn.addEventListener('click', () => {
        const act = btn.dataset.eduAct;
        if (act === 'publish_paper') onApply('publish_paper', { topic: 'applied_research' });
        else if (act === 'file_patent') onApply('file_patent', { sector_id: 'tech' });
        else if (act === 'apprenticeship') onApply('enroll_apprenticeship', { trade_spec: 'elec_hvac' });
        else if (act === 'night_school') onApply('enroll_education', { kind: 'night_school' });
        else if (act === 'secondary_track') openCareerToolsModal('school_track', { currentTrack: eduMeta.secondary_track || '' }, onApply);
      }));
      el.querySelectorAll('[data-v217-cmd]').forEach((btn) => btn.addEventListener('click', () => {
        const cmd = btn.dataset.v217Cmd;
        if (cmd === 'apply_semester_exchange' || cmd === 'start_gap_year') {
          const curISO = String(ov.country_iso3 || eduMeta.country_iso3 || '').toUpperCase();
          const worldList = Array.isArray(state.worldCountries) && state.worldCountries.length
            ? state.worldCountries
            : (state.bundle && Array.isArray(state.bundle.countries) ? state.bundle.countries : []);
          const fallbackISOs = ['GBR', 'DEU', 'FRA', 'JPN', 'CAN', 'AUS', 'USA', 'NLD', 'CHE', 'SGP', 'KOR', 'ESP', 'ITA', 'SWE'];
          const seen = new Set();
          const dests = [];
          const pushIso = (isoRaw, labelRaw = '') => {
            const iso = String(isoRaw || '').toUpperCase().trim();
            if (!iso || iso === curISO || seen.has(iso)) return;
            seen.add(iso);
            dests.push({ iso, label: labelRaw || resolveCountryName(iso, iso) });
          };
          (Array.isArray(eduMeta.study_abroad) ? eduMeta.study_abroad : []).forEach((d) => pushIso(d && (d.iso3 || d.country_iso3), d && (d.country_name || d.name)));
          worldList.forEach((c) => pushIso(c && c.iso3, c && (c.country_name || c.name)));
          fallbackISOs.forEach((iso) => pushIso(iso));
          const defaultIso = (dests[0] && dests[0].iso) || (curISO === 'GBR' ? 'DEU' : 'GBR');
          const canModal = typeof document !== 'undefined' && typeof globalThis.HTMLDialogElement !== 'undefined';
          if (canModal) {
            const isExch = cmd === 'apply_semester_exchange';
            const dlg = ensureModalDialog(
              'dlg-edu-dest-picker',
              isExch ? (ru ? 'Семестр по обмену · Выбор страны' : 'Semester Exchange · Choose Destination') : (ru ? 'Академический год · Выбор страны' : 'Gap Year · Choose Destination'),
              { sizeClass: 'modal-narrow' },
            );
            const body = document.getElementById('dlg-edu-dest-picker-body');
            const foot = document.getElementById('dlg-edu-dest-picker-foot');
            if (dlg && body) {
              body.innerHTML = `
                <div id="edu-dest-err" class="modal-inline-error hidden" role="alert"></div>
                <label class="field-label" for="edu-dest-iso-sel"><span>${esc(ru ? 'Страна назначения' : 'Destination Country')}</span>
                  <select id="edu-dest-iso-sel" class="select-input">
                    ${dests.slice(0, 60).map((d) => `<option value="${esc(d.iso)}">${esc(resolveText(d.label, d.iso))}</option>`).join('')}
                  </select>
                </label>
                ${isExch ? `<label class="field-label" for="edu-dest-months-sel"><span>${esc(ru ? 'Длительность' : 'Duration')}</span>
                  <select id="edu-dest-months-sel" class="select-input">
                    <option value="6" selected>${esc(ru ? '1 семестр (6 мес.)' : '1 Semester (6m)')}</option>
                    <option value="12">${esc(ru ? '2 семестра (12 мес.)' : '2 Semesters (12m)')}</option>
                  </select>
                </label>` : ''}`;
              const destFootHTML = `
                <button class="cmd-btn" data-close="dlg-edu-dest-picker" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
                <button id="btn-edu-dest-submit" class="cmd-btn cmd-primary" type="button">${esc(isExch ? (ru ? 'Подать на обмен' : 'Apply for Exchange') : (ru ? 'Начать академ. год' : 'Start Gap Year'))}</button>`;
              if (foot) {
                foot.classList.remove('hidden');
                foot.innerHTML = destFootHTML;
              } else {
                body.innerHTML += `<div class="modal-btn-row modal-footer-inline divider-top">${destFootHTML}</div>`;
              }
              const fScope = foot || body;
              fScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
              const goBtn = fScope.querySelector('#btn-edu-dest-submit');
              if (goBtn) {
                goBtn.addEventListener('click', () => {
                  const target_iso3 = (body.querySelector('#edu-dest-iso-sel') || {}).value || defaultIso;
                  const payload = isExch
                    ? { target_iso3, months: Number((body.querySelector('#edu-dest-months-sel') || {}).value || 6) }
                    : { target_iso3 };
                  submitModalCommand(dlg, onApply, cmd, payload, { errorEl: body.querySelector('#edu-dest-err'), submitBtn: goBtn });
                });
              }
              if (!dlg.open) dlg.showModal();
              return;
            }
          }
          onApply(cmd, cmd === 'apply_semester_exchange' ? { target_iso3: defaultIso, months: 6 } : { target_iso3: defaultIso });
        } else if (cmd === 'apply_military_academy') {
          onApply(cmd, { branch: 'officer' });
        } else {
          onApply(cmd, {});
        }
      }));
    }
    return;
  }

  // 5A.4 Housing: Display-First Property & Commute Modals (PT-39 / SYS-02 / UP-72), Homestead Land Gating (UP-73)
  const meta = data.meta || {};
  const rentOpts = Array.isArray(meta.rental_options) ? meta.rental_options : [];
  const pqData = views.property_quote || null;
  const pqMeta = (pqData && pqData.meta) || {};
  const sanc = (views.sanctuary && views.sanctuary.meta) || {};
  const sancProps = Array.isArray(sanc.properties) ? sanc.properties : [];
  const roomOpts = Array.isArray(sanc.room_options) ? sanc.room_options : [];
  const decorOpts = Array.isArray(sanc.decor_options) ? sanc.decor_options : [];
  const hs = sanc.homestead || {};
  const hsOpts = Array.isArray(sanc.homestead_options) ? sanc.homestead_options : [];
  const altDwell = Array.isArray(sanc.alt_dwellings) ? sanc.alt_dwellings : [];
  const propRows = items.filter((i) => i.kind === 'property');
  const loanRowsH = items.filter((i) => i.kind === 'loan');
  const hasOwnedLandOrProp = Boolean(hs.active || sancProps.length > 0 || propRows.length > 0);
  const showHomestead = vis.show_homestead === false ? false : hasOwnedLandOrProp;
  const availMapH = buildAvailabilityMap();

  const isOwnedHousing = meta.mode_id === 'owned';
  let housingCostLbl = ru ? 'Аренда / мес.' : 'Monthly Rent';
  let housingCostVal = meta.current_rent_text || '—';
  let housingCostCls = 'warn';
  if (isOwnedHousing) {
    housingCostLbl = ru ? 'Ипотека / мес.' : 'Mortgage / mo';
    const nonZeroMortgages = [];
    let mortSumMinor = 0n;
    let useDisp = false;
    let sampleMp = null;
    for (const ln of loanRowsH) {
      const mp = ln && ln.monthly_payment;
      if (!mp) continue;
      const hasDisp = Boolean(mp.display && (mp.display.minor_units !== undefined || mp.display.minor !== undefined));
      const rawMinor = hasDisp
        ? Number(mp.display.minor_units ?? mp.display.minor ?? 0)
        : Number(mp.minor_units ?? mp.minor ?? 0);
      if (Number.isFinite(rawMinor) && rawMinor > 0) {
        if (!sampleMp) {
          sampleMp = mp;
          useDisp = hasDisp;
        }
        mortSumMinor += BigInt(Math.round(rawMinor));
        nonZeroMortgages.push(mp);
      }
    }
    if (mortSumMinor > 0n && sampleMp) {
      housingCostVal = nonZeroMortgages.length === 1 && (sampleMp.formatted || (sampleMp.display && sampleMp.display.formatted))
        ? formatMoney(sampleMp)
        : formatBigIntMinor(mortSumMinor, sampleMp, useDisp).replace(/^\+/, '');
      housingCostCls = 'warn';
    } else {
      housingCostVal = ru ? 'Выплачена' : 'Paid off';
      housingCostCls = 'pos';
    }
  }

  const formatFloorArea = (sqm) => {
    const n = Number(sqm || 0);
    if (state.units === 'imperial') {
      const sqft = Math.round(n * 10.7639);
      return `${sqft.toLocaleString(ru ? 'ru-RU' : 'en-US')} ${ru ? 'кв. фут.' : 'sq ft'}`;
    }
    return `${Math.round(n)} ${ru ? 'м²' : 'm²'}`;
  };

  const rows = propRows.map((i) => {
    const curRenoLvl = Math.max(0, Math.min(2, Number(i.renovation_level || 0)));
    const nextRenoLvl = Math.min(2, curRenoLvl + 1);
    const maxRenoReached = curRenoLvl >= 2;
    return `
      <tr>
        <td>${esc(localizePropertyClass(i.property_class, ru))}</td>
        <td class="bold">${esc(i.name || i.label)}</td>
        <td>${esc(i.city || '—')} · ${esc(i.use_mode || '—')} · ${Math.round(i.condition || 100)}%</td>
        <td class="num">${esc(i.value_text || '—')}</td>
        <td class="num">${esc(i.loan_text || '—')}</td>
        <td>
          <div class="action-row">
            <button class="cmd-btn" data-prop-act="toggle_property_rental" data-prop-id="${esc(i.entity_id)}" data-prop-primary="${i.is_primary ? '1' : '0'}" data-prop-agency="${i.managed_by_agency ? '1' : '0'}" type="button">${esc(i.is_primary ? (ru ? 'Сдать в аренду' : 'List as Rental') : (ru ? 'Сделать основным' : 'Set Primary'))}</button>
            ${!i.is_primary ? `<button class="cmd-btn" data-prop-act="set_property_rent" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Аренда +10%' : 'Set Rent 1.1x')}</button>` : ''}
            <button class="cmd-btn" data-prop-act="repair_property" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Ремонт' : 'Repair')}</button>
            <button class="cmd-btn" data-prop-act="renovate_property" data-prop-id="${esc(i.entity_id)}" data-prop-reno-lvl="${curRenoLvl}" ${maxRenoReached ? 'disabled' : ''} type="button">${esc(maxRenoReached ? (ru ? 'Макс. ремонт' : 'Max Renovated') : (ru ? `Реновация (ур. ${nextRenoLvl})` : `Renovate (L${nextRenoLvl})`))}</button>
            <button class="cmd-btn cmd-danger" data-prop-act="sell_property" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button>
          </div>
        </td>
      </tr>`;
  }).join('');

  const commuteLabels = {
    walk: ru ? 'Пешком' : 'Walk',
    transit: ru ? 'Общественный транспорт' : 'Public Transit',
    car: ru ? 'Автомобиль' : 'Personal Car',
    remote: ru ? 'Удалённо' : 'Remote',
  };
  const curCommute = meta.commute_mode || (state.bundle && state.bundle.overview && state.bundle.overview.commute_mode) || 'transit';
  const leaseSwitcherHTML = age >= 18 ? `
    <div class="card" id="housing-lease-switcher">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Аренда, транспорт и социальная поддержка' : 'Lease, Commute & Safety Net')}</strong>
        ${meta.lease_lock_months > 0 ? `<span class="pill warn">${esc(ru ? `Договор ещё ${meta.lease_lock_months} мес.` : `Lease lock ${meta.lease_lock_months}m`)}${meta.early_break_fee_text ? ` · ${esc(meta.early_break_fee_text)}` : ''}</span>` : ''}
      </div>
      <div class="action-row">
        ${meta.has_living_local_parent ? `<button class="cmd-btn ${meta.mode_id === 'parents' ? 'active-toggle' : ''}" data-lease-mode="parents" data-lease-tier="" ${meta.mode_id === 'parents' ? 'disabled' : ''} type="button">${esc(ru ? 'Жить с родителями' : 'Live with Parents')}</button>` : ''}
        <button class="cmd-btn ${meta.mode_id === 'roommates' ? 'active-toggle' : ''}" data-lease-mode="roommates" data-lease-tier="studio" ${meta.mode_id === 'roommates' ? 'disabled' : ''} type="button">${esc(ru ? 'Снять комнату / соседи' : 'Roommates')}</button>
        ${meta.can_family_shelter ? `<button class="cmd-btn" data-housing-cmd="request_family_shelter" type="button">${esc(ru ? 'Приют у родных' : 'Request Family Shelter')}</button>` : ''}
        ${meta.can_apply_basic_aid ? gatedActionButton({ cmd: 'apply_welfare', label: ru ? 'Социальная помощь' : 'Apply Basic Aid', availabilityMap: availMapH, attrs: 'data-housing-cmd="apply_welfare"' }) : ''}
        ${gatedActionButton({ cmd: 'apply_welfare', label: ru ? 'Пособие по безработице' : 'Unemployment Aid', availabilityMap: availMapH, attrs: 'data-housing-cmd="apply_unemployment"' })}
        ${gatedActionButton({ cmd: 'day_labor', label: ru ? 'Подённая работа' : 'Day Labor', availabilityMap: availMapH, attrs: 'data-housing-cmd="day_labor"' })}
        ${(meta.mode_id === 'homeless' || meta.can_enter_shelter) ? gatedActionButton({ cmd: 'enter_shelter', label: ru ? 'Муниципальный приют' : 'Enter Shelter', availabilityMap: availMapH, attrs: 'data-housing-cmd="enter_shelter"' }) : ''}
      </div>
      <div class="kv-row divider-top">
        <span class="small-note">${esc(ru ? 'Способ дороги на работу' : 'Commute Mode')}: <strong>${esc(commuteLabels[curCommute] || humanizeEnum(curCommute))}</strong></span>
        <button id="btn-open-commute-modal" class="cmd-btn" type="button">${esc(ru ? 'Изменить дорогу' : 'Change Commute')}</button>
      </div>
      ${rentOpts.length ? `
      <div class="card-grid-3 divider-top">
        ${rentOpts.map((ro) => {
          const isCur = meta.mode_id === 'rent' && meta.tier_id === ro.tier;
          return `
            <div class="sub-card ${isCur ? 'selected-card' : ''}">
              <div class="kv-row"><strong>${esc(ro.label)}</strong><span class="num bold">${esc(ro.monthly_rent_text)}</span></div>
              <div class="muted small-note">${esc(formatFloorArea(ro.area_sqm || 0))} · ${esc(ru ? 'Залог' : 'Deposit')} ${esc(ro.deposit_text || '—')}</div>
              <button class="cmd-btn ${isCur ? 'active-toggle' : ''}" data-lease-mode="rent" data-lease-tier="${esc(ro.tier)}" ${isCur ? 'disabled' : ''} type="button">${isCur ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Арендовать' : 'Sign Lease')}</button>
            </div>`;
        }).join('')}
      </div>` : ''}
    </div>` : '';

  const propertyAcquisitionCard = age >= 18 ? `
    <div class="card" id="property-acquisition-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${icon('home', 'ico-xs')} ${esc(ru ? 'Покупка недвижимости и самострой' : 'Property Purchase, Mortgage & Self-Build')}</strong>
          <div class="muted small-note">${pqMeta.purchase_price_text ? `${esc(ru ? 'Ориентир рынка' : 'Market Benchmark')}: ${esc(pqMeta.purchase_price_text)} · ${Number(pqMeta.annual_rate_pct || 0).toFixed(2)}% ${esc(ru ? 'годовых' : 'APR')}` : esc(ru ? 'Рассчитайте ипотеку или покупку за наличные в отдельном окне.' : 'Calculate down payments, APR, and cash purchase options in a focused modal.')}</div>
        </div>
        <div class="action-row">
          <button id="btn-open-property-buy" class="cmd-btn cmd-primary" type="button">${icon('home', 'ico-xs')} ${esc(ru ? 'Купить недвижимость / Ипотека' : 'Buy Property / Mortgage')}</button>
          ${meta.self_build_active
            ? `<button class="cmd-btn" data-housing-cmd="advance_self_build_stage" type="button">${esc(ru ? 'Продвинуть этап стройки' : 'Advance Self-Build Stage')}</button>`
            : (hasOwnedLandOrProp ? gatedActionButton({ cmd: 'start_self_build', label: ru ? 'Начать самострой' : 'Start Self-Build', availabilityMap: availMapH, attrs: 'data-housing-cmd="start_self_build"' }) : '')}
        </div>
      </div>
    </div>` : '';

  const sanctuaryHTML = `
    ${altDwell.length ? `<div class="card" id="sanctuary-housing-card">
      <div class="section-title">${esc(ru ? 'Альтернативное и кочевое жильё' : 'Alternative & Nomadic Dwellings')}</div>
      <div class="card-grid-2">
        ${altDwell.map((ad) => `
          <div class="sub-card ${ad.current ? 'selected-card' : ''}">
            <div class="kv-row"><strong>${esc(ad.label)}</strong><span class="pill">${esc(ad.cost_text)}</span></div>
            <div class="muted small-note">${esc(ad.desc)}</div>
            <button class="cmd-btn ${ad.current ? 'active-toggle' : ''}" data-alt-dwelling="${esc(ad.mode)}" ${ad.current || age < 18 ? 'disabled' : ''} type="button">${ad.current ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Переехать' : 'Switch')}</button>
          </div>`).join('')}
      </div>
    </div>` : ''}
    ${sancProps.length ? `
    <div class="card" id="sanctuary-rooms-card">
      <div class="section-title">${esc(ru ? 'Комнаты-убежища и стиль интерьера' : 'Sanctuary Rooms & Interior Decor')}</div>
      ${sancProps.map((pr) => `
        <div class="sub-card">
          <div class="kv-row"><strong>${esc(pr.name)}</strong><span class="pill">${(pr.rooms || []).length}/${pr.max_rooms || 1} ${esc(ru ? 'комн.' : 'rooms')} · ${esc(pr.decor_label || '—')}</span></div>
          <div class="chip-row">${(pr.room_labels || []).map((rl) => `<span class="pill pos">${esc(rl)}</span>`).join('') || `<span class="muted small-note">${esc(ru ? 'Комнаты ещё не обустроены' : 'No custom rooms yet')}</span>`}</div>
          <div class="action-row divider-top">
            ${roomOpts.filter((ro) => !(pr.rooms || []).includes(ro.kind)).slice(0, 4).map((ro) => `<button class="cmd-btn" data-reno-prop="${esc(pr.property_id)}" data-reno-room="${esc(ro.kind)}" type="button">+ ${esc(ro.name)} · ${esc(ro.cost_text)}</button>`).join('')}
          </div>
          <div class="action-row">
            ${decorOpts.map((dc) => `<button class="cmd-btn ${pr.decor_style === dc.style ? 'active-toggle' : ''}" data-decor-prop="${esc(pr.property_id)}" data-decor-style="${esc(dc.style)}" type="button">${esc(dc.name)}</button>`).join('')}
          </div>
        </div>`).join('')}
    </div>` : ''}
    ${showHomestead ? `
    <div class="card" id="sanctuary-homestead-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Подворье, сад, виноградник и приют' : 'Homesteading, Smallholding & Sanctuary')}</strong>
        ${hs.active ? `<span class="pill pos">${esc(hs.name)} · -${hs.grocery_offset_pct || 0}% ${esc(ru ? 'прод.' : 'groceries')}</span>` : ''}
      </div>
      ${hs.active
        ? `<div class="kv-row"><span>${esc(ru ? 'Почва' : 'Soil')}: ${Math.round(hs.soil_health || 0)}% · ${esc(ru ? 'Урожаев' : 'Harvests')}: ${hs.total_harvests || 0}${hs.lifetime_market_text ? ` · ${esc(hs.lifetime_market_text)}` : ''}</span><button class="cmd-btn cmd-primary" data-tend-homestead="1" type="button">${esc(ru ? 'Ухаживать в сезон' : 'Tend Homestead')}</button></div>`
        : sancProps.length
          ? `<div class="action-row">${hsOpts.map((ho) => `<button class="cmd-btn" data-est-hs-prop="${esc(sancProps[0].property_id)}" data-est-hs-kind="${esc(ho.kind)}" type="button">${esc(ho.name)} · ${esc(ho.cost_text)}</button>`).join('')}</div>`
          : ''}
    </div>` : ''}`;

  el.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Тип жилья' : 'Housing Mode')}</div><div class="kpi-val-text">${esc(meta.housing_mode || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Уровень' : 'Residence Tier')}</div><div class="kpi-val-text">${esc(meta.tier || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(housingCostLbl)}</div><div class="kpi-val ${housingCostCls}">${esc(housingCostVal)}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Недвижимость' : 'Owned Properties')}</div><div class="kpi-val pos">${meta.owned_count || 0}</div></div>
    </div>
    ${leaseSwitcherHTML}
    ${propertyAcquisitionCard}
    ${propRows.length ? `<div class="card">
      <div class="section-title">${esc(ru ? 'Недвижимость' : 'Owned Real Estate')}</div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Тип' : 'Type')}</th><th>${esc(ru ? 'Объект' : 'Property')}</th><th>${esc(ru ? 'Детали' : 'Details')}</th><th class="num">${esc(ru ? 'Стоимость' : 'Value')}</th><th class="num">${esc(ru ? 'Ипотечный долг' : 'Mortgage Debt')}</th><th>${esc(ru ? 'Действия' : 'Actions')}</th></tr></thead><tbody>${rows}</tbody></table></div>
    </div>` : ''}
    ${sanctuaryHTML}`;

  const openBuyBtn = el.querySelector('#btn-open-property-buy');
  if (openBuyBtn) {
    openBuyBtn.addEventListener('click', () => openPropertyBuyModal(meta, pqData, onApply, extraHandlers.onRefreshPropertyQuote));
  }
  const openCommuteBtn = el.querySelector('#btn-open-commute-modal');
  if (openCommuteBtn) {
    openCommuteBtn.addEventListener('click', () => openCareerToolsModal('commute', { commuteMode: curCommute }, onApply));
  }
  if (onApply) {
    el.querySelectorAll('[data-lease-mode]').forEach((btn) => btn.addEventListener('click', () => {
      const payload = { mode: btn.dataset.leaseMode };
      if (btn.dataset.leaseTier) payload.tier = btn.dataset.leaseTier;
      onApply('change_housing', payload);
    }));
    el.querySelectorAll('[data-housing-cmd]').forEach((btn) => btn.addEventListener('click', () => {
      const cmd = btn.dataset.housingCmd;
      if (cmd === 'apply_welfare') onApply('apply_welfare', { program: 'basic_aid' });
      else if (cmd === 'apply_unemployment') onApply('apply_welfare', { program: 'unemployment' });
      else if (cmd === 'enter_shelter') onApply('enter_shelter', { target_stage: 'public_shelter' });
      else onApply(cmd, {});
    }));
    el.querySelectorAll('[data-prop-act]').forEach((btn) => btn.addEventListener('click', async () => {
      const act = btn.dataset.propAct;
      const pid = Number(btn.dataset.propId);
      if (act === 'renovate_property') {
        const curLvl = Number(btn.dataset.propRenoLvl || 0);
        const targetLvl = Math.min(2, Math.max(1, curLvl + 1));
        onApply(act, { property_id: pid, target_level: targetLvl });
      } else if (act === 'set_property_rent') {
        onApply('set_property_rent', { property_id: pid, rent_ask_mult: 1.1 });
      } else if (act === 'toggle_property_rental') {
        const isPrimary = btn.dataset.propPrimary === '1';
        const managed = btn.dataset.propAgency === '1';
        onApply(act, {
          property_id: pid,
          is_primary: !isPrimary,
          use_mode: isPrimary ? 'rental' : 'primary',
          managed_by_agency: managed,
        });
      } else if (act === 'sell_property') {
        const ok = await confirmDialog({
          title: ru ? 'Продать недвижимость?' : 'Sell Property?',
          message: ru ? 'Объект будет продан по рыночной цене за вычетом остатка ипотеки и комиссии.' : 'This property will be sold at market value, settling any attached mortgage balance.',
          confirmLabel: ru ? 'Продать' : 'Sell Property',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply(act, { property_id: pid });
      } else {
        onApply(act, { property_id: pid });
      }
    }));
    el.querySelectorAll('[data-alt-dwelling]').forEach((btn) => btn.addEventListener('click', () => onApply('switch_alternative_dwelling', { mode: btn.dataset.altDwelling })));
    el.querySelectorAll('[data-reno-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('renovate_property_room', { property_id: Number(btn.dataset.renoProp), room_kind: btn.dataset.renoRoom })));
    el.querySelectorAll('[data-decor-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('set_property_decor', { property_id: Number(btn.dataset.decorProp), decor_style: btn.dataset.decorStyle })));
    el.querySelectorAll('[data-est-hs-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('establish_homestead', { property_id: Number(btn.dataset.estHsProp), kind: btn.dataset.estHsKind })));
    el.querySelectorAll('[data-tend-homestead]').forEach((btn) => btn.addEventListener('click', () => onApply('tend_homestead', {})));
  }
}

// SYS-02: Display-First Hospitality Operations Modal (#dlg-hospitality-modal)
export function openHospitalityModal(biz, onApply) {
  const dlg = $('dlg-hospitality-modal');
  const body = $('hospitality-modal-body');
  const titleEl = $('dlg-hospitality-modal-title');
  if (!dlg || !body || !biz) return;
  const ru = state.lang === 'ru';
  if (titleEl) titleEl.textContent = `${biz.name} · ${ru ? 'Кухня и сервис' : 'Hospitality Operations'}`;
  const originISOs = ['LOCAL', 'USA', 'JPN', 'KOR', 'ITA', 'MEX', 'FRA', 'IND', 'CHN', 'TUR', 'THA', 'GEO', 'DEU', 'BRA'];
  const originOpts = originISOs
    .map((iso) => `<option value="${iso}"${(biz.origin_cuisine_iso3 || 'LOCAL') === iso ? ' selected' : ''}>${esc(iso === 'LOCAL' ? (ru ? 'Местная кухня' : 'Local Cuisine') : resolveCountryName(iso))}</option>`)
    .join('');

  body.innerHTML = `
    <div class="form-stack">
      <div id="hosp-modal-error" class="modal-inline-error hidden" role="alert"></div>
      <label class="field-label" for="hosp-cuisine-modal"><span>${esc(ru ? 'Направление кухни' : 'Origin Cuisine')}</span>
        <select id="hosp-cuisine-modal" class="select-input">${originOpts}</select>
      </label>
      <div class="section-title">${esc(ru ? 'Уровень меню' : 'Menu Tier')}</div>
      <div class="action-row">
        ${[['casual', ru ? 'Демократичное' : 'Casual'], ['bistro', ru ? 'Бистро' : 'Bistro'], ['fine_dining', ru ? 'Высокая кухня' : 'Fine Dining']].map(([tier, lbl]) => `<button class="cmd-btn${biz.menu_tier === tier ? ' active-toggle' : ''}" data-hosp-menu="${tier}" type="button">${esc(lbl)}</button>`).join('')}
      </div>
      <div class="section-title">${esc(ru ? 'Бюджет на гигиену и кухню' : 'Hygiene Standards')}</div>
      <div class="action-row">
        ${[['minimal', ru ? 'Минимум' : 'Minimal'], ['standard', ru ? 'Стандарт' : 'Standard'], ['strict', ru ? 'Строгий' : 'Strict']].map(([hyg, lbl]) => `<button class="cmd-btn${biz.hygiene_budget_tier === hyg ? ' active-toggle' : ''}" data-hosp-hyg="${hyg}" type="button">${esc(lbl)}</button>`).join('')}
      </div>
      <div class="modal-btn-row modal-footer-inline divider-top">
        <button class="cmd-btn" data-close="dlg-hospitality-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
        <span></span>
      </div>
    </div>`;

  const errEl = body.querySelector('#hosp-modal-error');
  const closeBtn = body.querySelector('[data-close="dlg-hospitality-modal"]');
  if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const applyHosp = (patch, btn) => {
    const cuiEl = body.querySelector('#hosp-cuisine-modal');
    const payload = { business_id: Number(biz.entity_id), ...patch };
    if (cuiEl && cuiEl.value) payload.origin_cuisine_iso3 = cuiEl.value;
    return submitModalCommand(dlg, onApply, 'set_restaurant_ops', payload, { errorEl: errEl, submitBtn: btn });
  };
  body.querySelectorAll('[data-hosp-menu]').forEach((btn) => btn.addEventListener('click', () => applyHosp({ menu_tier: btn.dataset.hospMenu }, btn)));
  body.querySelectorAll('[data-hosp-hyg]').forEach((btn) => btn.addEventListener('click', () => applyHosp({ hygiene_budget_tier: btn.dataset.hospHyg }, btn)));

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// PT-63: World Atlas Relocation & Visas Modal (#dlg-relocate-country)
export function openRelocateCountryModal(country, mobData, onApply) {
  const dlg = $('dlg-relocate-country');
  const body = $('relocate-country-modal-body');
  const foot = $('relocate-country-modal-foot');
  const titleEl = $('dlg-relocate-country-title');
  if (!dlg || !body || !country) return;
  const ru = state.lang === 'ru';
  const cName = country.country_name || country.name || resolveCountryName(country.iso3);
  if (titleEl) titleEl.textContent = `${ru ? 'Переезд и визы' : 'Relocation & Visas'} · ${cName}`;

  const mobMeta = (mobData && mobData.meta) || {};
  const relCitiesAll = Array.isArray(mobMeta.relocate_cities) ? mobMeta.relocate_cities : [];
  const activeCountryCities = relCitiesAll.filter((rc) => String(rc.country_iso3 || '').toUpperCase() === String(country.iso3 || '').toUpperCase() && !rc.is_current);
  const catalogCities = Array.isArray(country.cities) ? country.cities : [];
  const pathways = (mobData && Array.isArray(mobData.items)) ? mobData.items : [];

  const visaStatusStr = String(country.visa_status || '');
  const activeVisas = Array.isArray(country.active_visas) ? country.active_visas : [];
  // SA-72 / V32-UI-13: Tourist short-stay visa-free access does NOT grant permanent relocation eligibility;
  // citizenship, free-movement blocs (EU/EEA, EAEU, Mercosur, Trans-Tasman, CTA, GCC), or an active residence/work/study/nomad/golden visa does.
  const hasVisaAccess = /citizen|граждан|свобода|свободн.*перемещ|free\s*move|freedom|eu\s*\/?\s*eea|ес\s*\/?\s*еэз|еаэс|меркосур|domestic|родная|внутренн|оформ|active|held|permit|внж|пмж/i.test(visaStatusStr)
    || activeVisas.length > 0
    || Boolean(mobMeta.is_citizen)
    || pathways.some((p) => p && p.already_held);

  // Merge active cities with Wave 1 country.cities[] metadata (col_index, median_wage_text, move_months)
  const mergedCities = [];
  const seenCityDef = new Set();
  for (const rc of activeCountryCities) {
    const matchCat = catalogCities.find((cc) => cc && ((cc.def_id && cc.def_id === rc.def_id) || (cc.name && cc.name === rc.name))) || {};
    if (rc.def_id) seenCityDef.add(rc.def_id);
    mergedCities.push({
      name: rc.name || matchCat.name || cName,
      city_id: rc.city_id,
      def_id: rc.def_id || matchCat.def_id || '',
      col_index: matchCat.col_index || country.col_index || 0,
      median_wage_text: matchCat.median_wage_text || '',
      move_cost_text: rc.move_cost_text || '',
      move_months: Number(matchCat.move_months || 2),
      eligible_now: rc.eligible_now !== false || hasVisaAccess,
      block_reason: stripTUIBrackets(rc.block_reason || ''),
    });
  }
  for (const cc of catalogCities) {
    if (!cc || (cc.def_id && seenCityDef.has(cc.def_id))) continue;
    mergedCities.push({
      name: cc.name || cName,
      city_id: cc.entity_id || '',
      def_id: cc.def_id || '',
      col_index: cc.col_index || country.col_index || 0,
      median_wage_text: cc.median_wage_text || '',
      move_cost_text: '',
      move_months: Number(cc.move_months || 2),
      eligible_now: hasVisaAccess,
      block_reason: hasVisaAccess ? '' : (ru ? 'Требуется виза или ВНЖ' : 'Visa or permit required'),
    });
  }

  // Separate eligible / held visas upfront vs ineligible tucked inside <details> (PT-63: ZERO raw TUI brackets, ZERO duplicate columns!)
  const eligiblePathways = pathways.filter((p) => p && (p.already_held || (p.eligible && !p.is_closed)));
  const lockedPathways = pathways.filter((p) => p && !p.already_held && (!p.eligible || p.is_closed));

  const renderPathwayRow = (p) => {
    const cleanOdds = stripTUIBrackets(p.odds_text || '');
    const cleanBlocked = stripTUIBrackets(p.blocked || '');
    const statusOrBtn = p.already_held
      ? `<span class="pill pos">${icon('check', 'ico-xs')} ${esc(ru ? 'Оформлена' : 'Held')}</span>`
      : p.eligible && !p.is_closed
        ? `<button class="cmd-btn cmd-primary" data-rel-visa-cmd="${esc(p.command_type || 'apply_visa')}" data-rel-visa-kind="${esc(p.kind || '')}" type="button">${esc(ru ? 'Подать на визу' : 'Apply')}</button>`
        : lockedAction({ shortReason: ru ? 'Недоступно' : 'Locked', reason: cleanBlocked || (ru ? 'Не выполнены требования программы' : 'Requirements not met') });
    return `
      <tr>
        <td class="bold">${esc(p.name || humanizeEnum(p.kind))}</td>
        <td class="num">${esc(p.fee_text || '—')}</td>
        <td class="num">${esc(cleanOdds || '—')}</td>
        <td>${statusOrBtn}</td>
      </tr>`;
  };

  body.innerHTML = `
    <div class="section-header-row">
      <div>
        <strong>${esc(cName)}</strong>
        <div class="muted small-note">${esc(ru ? 'Режим въезда' : 'Entry Status')}: ${esc(stripTUIBrackets(visaStatusStr) || (ru ? 'Требуется виза' : 'Visa Required'))}</div>
      </div>
      ${activeVisas.length ? `<span class="pill pos">${esc(activeVisas.join(', '))}</span>` : ''}
    </div>
    <div id="relocate-modal-error" class="modal-inline-error hidden" role="alert"></div>

    <div class="sub-card form-stack">
      <div class="section-title">${esc(ru ? 'Города назначения' : 'Destination Cities')}</div>
      ${mergedCities.length ? `<div class="relocate-city-grid">
        ${mergedCities.slice(0, 8).map((ct) => `
          <div class="sub-card relocate-city-card">
            <div class="kv-row">
              <strong>${esc(ct.name)}</strong>
              <span class="pill">${esc(ru ? `Переезд ~${ct.move_months} мес.` : `Move ~${ct.move_months}m`)}</span>
            </div>
            <div class="muted small-note">
              ${ct.col_index ? `${esc(ru ? 'Индекс жизни' : 'CoL')}: ${Math.round(ct.col_index)}` : ''}
              ${ct.median_wage_text ? ` · ${esc(ru ? 'Медиан. зарплата' : 'Median Wage')}: ${esc(ct.median_wage_text)}` : ''}
              ${ct.move_cost_text ? ` · ${esc(ru ? 'Переезд' : 'Cost')}: ${esc(ct.move_cost_text)}` : ''}
            </div>
            <div class="action-row">
              ${ct.eligible_now
                ? `<button class="cmd-btn cmd-primary" data-rel-city-id="${esc(String(ct.city_id || ''))}" data-rel-city-def="${esc(ct.def_id || '')}" type="button">${esc(ru ? 'Запланировать переезд' : 'Plan Relocation')}</button>`
                : lockedAction({ shortReason: ru ? 'Нужна виза' : 'Visa needed', reason: ct.block_reason || (ru ? 'Сначала оформите визу ниже' : 'Apply for an eligible visa below first') })}
            </div>
          </div>`).join('')}
      </div>` : emptyState({
        iconId: 'i-map',
        title: ru ? 'Нет доступных городов' : 'No Destination Cities Listed',
        description: ru ? 'Выберите другую страну на Атласе мира.' : 'Select another country on the World Atlas.',
      })}
    </div>

    <div class="sub-card form-stack">
      <div class="section-title">${esc(ru ? 'Доступные и действующие визовые программы' : 'Eligible & Held Visa Pathways')}</div>
      ${eligiblePathways.length ? `<div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Программа' : 'Program')}</th><th class="num">${esc(ru ? 'Сбор' : 'Fee')}</th><th class="num">${esc(ru ? 'Шанс' : 'Odds')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${eligiblePathways.map(renderPathwayRow).join('')}</tbody>
        </table>
      </div>` : `<div class="muted small-note">${esc(hasVisaAccess
        ? (ru ? 'Дополнительная виза не требуется — можно планировать переезд напрямую.' : 'No additional visa needed — you can plan relocation directly.')
        : (ru ? 'Сейчас нет сразу доступных визовых программ. Раскройте список ниже, чтобы увидеть требования.' : 'No visa programs currently eligible. Expand the list below to inspect requirements.'))}</div>`}
      ${lockedPathways.length ? `
      <details class="studio-adv-details">
        <summary class="studio-adv-summary">${esc(ru ? `Недоступные программы (${lockedPathways.length})` : `Ineligible Programs (${lockedPathways.length})`)}</summary>
        <div class="form-stack">
          ${lockedPathways.map((p) => `<div class="kv-row"><span class="muted">${esc(p.name || humanizeEnum(p.kind))}</span><span class="small-note warn">${esc(stripTUIBrackets(p.blocked || '') || (ru ? 'Требования не выполнены' : 'Requirements not met'))}</span></div>`).join('')}
        </div>
      </details>` : ''}
    </div>
    ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top"><button class="cmd-btn" data-close="dlg-relocate-country" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button></div>`}`;
  if (foot) foot.innerHTML = `<button class="cmd-btn" data-close="dlg-relocate-country" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
  const footScope = foot || body;

  const relCloseBtn = footScope.querySelector('[data-close="dlg-relocate-country"]');
  if (relCloseBtn) relCloseBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const relErrBox = body.querySelector('#relocate-modal-error');
  body.querySelectorAll('[data-rel-city-id]').forEach((btn) => btn.addEventListener('click', async () => {
    if (!onApply) return;
    setModalError(relErrBox, '');
    const cid = Number(btn.dataset.relCityId || 0);
    const defId = btn.dataset.relCityDef || '';
    const cmdType = cid > 0 ? 'relocate' : (defId ? 'promote_and_relocate' : '');
    const cmdPayload = cid > 0 ? { target_city_id: cid } : (defId ? { global_city_id: defId } : null);
    if (!cmdType || !cmdPayload) {
      setModalError(relErrBox, ru ? 'Город назначения недоступен для переезда.' : 'Destination city is unavailable for relocation.');
      return;
    }
    await submitModalCommand(dlg, onApply, cmdType, cmdPayload, {
      errorEl: relErrBox,
      submitBtn: btn,
      fallbackError: ru ? 'Переезд не выполнен: проверьте требования визы и доступные средства.' : 'Relocation failed: verify visa requirements and available funds.',
    });
  }));
  body.querySelectorAll('[data-rel-visa-cmd]').forEach((btn) => btn.addEventListener('click', async () => {
    if (!onApply) return;
    const cmd = btn.dataset.relVisaCmd || 'apply_visa';
    const kind = btn.dataset.relVisaKind || '';
    if (cmd === 'apply_naturalization') {
      await submitModalCommand(dlg, onApply, 'apply_naturalization', { target_iso3: country.iso3 }, { errorEl: relErrBox, submitBtn: btn });
    } else {
      await submitModalCommand(dlg, onApply, 'apply_visa', { target_iso3: country.iso3, kind }, { errorEl: relErrBox, submitBtn: btn });
    }
  }));

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// PT-64: World Atlas Side-by-Side City Compare Modal (#dlg-city-compare)
export function openCityCompareModal(country, compareData, onOpenRelocate) {
  const dlg = $('dlg-city-compare');
  const body = $('city-compare-modal-body');
  const foot = $('city-compare-modal-foot');
  const titleEl = $('dlg-city-compare-title');
  if (!dlg || !body || !country) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const curISO = String(ov.country_iso3 || '').toUpperCase();
  const curCityName = ov.city_name || (ru ? 'Текущий город' : 'Current City');
  const targetName = country.country_name || country.name || resolveCountryName(country.iso3);
  if (titleEl) titleEl.textContent = `${ru ? 'Сравнение городов' : 'City Comparison'} · ${curCityName} vs ${targetName}`;

  const cmpItems = (compareData && Array.isArray(compareData.items)) ? compareData.items : [];
  const curRow = cmpItems.find((c) => String(c.country_iso3 || '').toUpperCase() === curISO) || null;
  const tgtRow = cmpItems.find((c) => String(c.country_iso3 || '').toUpperCase() === String(country.iso3 || '').toUpperCase()) || null;
  const tgtCity = (Array.isArray(country.cities) && country.cities[0]) || null;

  const worldList = Array.isArray(state.worldCountries)
    ? state.worldCountries
    : (state.bundle && Array.isArray(state.bundle.countries) ? state.bundle.countries : []);
  const curCountry = worldList.find((c) => c && String(c.iso3 || '').toUpperCase() === curISO) || null;
  const rawCurTax = curRow ? Number(curRow.eff_tax_pct || 0) : 0;
  const fallbackCurTax = curCountry ? Number(curCountry.effective_tax_pct || (Number(curCountry.income_tax || 0) * 100) || 0) : 0;
  const curTax = rawCurTax > 0 ? rawCurTax : fallbackCurTax;

  const targetCol = Math.round(Number((tgtCity && tgtCity.col_index) || country.col_index || 0));
  const rawTgtTax = tgtRow ? Number(tgtRow.eff_tax_pct || 0) : 0;
  const fallbackCountryTax = Number(country.effective_tax_pct || (Number(country.income_tax || 0) * 100) || 0);
  const targetTax = rawTgtTax > 0 ? rawTgtTax : fallbackCountryTax;

  body.innerHTML = `
    <div class="city-compare-grid">
      <div class="sub-card form-stack">
        <div class="kv-row"><strong>${esc(curCityName)}</strong><span class="pill">${esc(ru ? 'Текущий город' : 'Current')}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Доход / мес.' : 'Est. Income / mo')}</span><span class="num bold">${esc(curRow ? formatMoney(curRow.gross_income) : '—')}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Расходы / мес.' : 'Cost of Living / mo')}</span><span class="num">${esc(curRow ? formatMoney(curRow.living_cost) : '—')}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Остаток / мес.' : 'Monthly Surplus')}</span><span class="num pos bold">${esc(curRow ? formatMoney(curRow.net_surplus) : '—')}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Эффективный налог' : 'Effective Tax')}</span><span class="num">${curTax > 0 ? `${curTax.toFixed(1)}%` : '—'}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Визовый статус' : 'Visa Status')}</span><span>${esc(ru ? 'Текущая резиденция' : 'Current Residence')}</span></div>
      </div>
      <div class="sub-card form-stack selected-card">
        <div class="kv-row"><strong>${esc((tgtRow && tgtRow.city_name) || (tgtCity && tgtCity.name) || targetName)}</strong><span class="pill pill-accent">${esc(targetName)}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Доход / мес.' : 'Est. Income / mo')}</span><span class="num bold">${esc(tgtRow ? formatMoney(tgtRow.gross_income) : ((tgtCity && tgtCity.median_wage_text) || '—'))}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Расходы / мес. · Индекс' : 'CoL / mo · Index')}</span><span class="num">${esc(tgtRow ? formatMoney(tgtRow.living_cost) : (targetCol ? `${targetCol}` : '—'))}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Остаток / мес.' : 'Monthly Surplus')}</span><span class="num pos bold">${esc(tgtRow ? formatMoney(tgtRow.net_surplus) : '—')}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Эффективный налог' : 'Effective Tax')}</span><span class="num">${targetTax.toFixed(1)}%</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Визовый статус' : 'Visa Status')}</span><span>${esc(stripTUIBrackets((tgtRow && tgtRow.visa_status) || country.visa_status || (ru ? 'Требуется виза' : 'Visa Required')))}</span></div>
        <div class="kv-row"><span class="muted">${esc(ru ? 'Срок переезда' : 'Move Lead-Time')}</span><span class="num">${esc(ru ? `~${(tgtCity && tgtCity.move_months) || 2} мес.` : `~${(tgtCity && tgtCity.move_months) || 2}m`)}</span></div>
      </div>
    </div>
    ${(() => {
      const cmpFootHTML = `
      <button class="cmd-btn" data-close="dlg-city-compare" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
      ${onOpenRelocate ? `<button id="btn-cmp-open-relocate" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Перейти к переезду и визам' : 'Open Relocation & Visas')}</button>` : ''}`;
      if (foot) {
        foot.innerHTML = cmpFootHTML;
        return '';
      }
      return `<div class="modal-btn-row modal-btn-end divider-top">${cmpFootHTML}</div>`;
    })()}`;
  const footScope = foot || body;

  const closeBtn = footScope.querySelector('[data-close="dlg-city-compare"]');
  if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const relBtn = footScope.querySelector('#btn-cmp-open-relocate');
  if (relBtn && onOpenRelocate) {
    relBtn.addEventListener('click', () => {
      if (dlg.open) dlg.close();
      onOpenRelocate();
    });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// PT-32 / PT-33: World Atlas Trip / Vacation Planner Modal (#dlg-trip)
export function openTripModal(country, travelData, isOwnCountry, onApply) {
  const dlg = $('dlg-trip');
  const body = $('trip-modal-body');
  const foot = $('trip-modal-foot');
  const titleEl = $('dlg-trip-title');
  if (!dlg || !body || !country) return;
  const ru = state.lang === 'ru';
  const cName = country.country_name || country.name || resolveCountryName(country.iso3);
  if (titleEl) titleEl.textContent = `${ru ? 'Поездка и отпуск' : 'Trip & Vacation Planner'} · ${cName}`;

  const travelItems = (travelData && Array.isArray(travelData.items)) ? travelData.items : [];
  const travelHit = travelItems.find((d) => String(d.iso3 || '').toUpperCase() === String(country.iso3 || '').toUpperCase()) || null;
  const isActiveTarget = Boolean(country.active || travelHit);

  body.innerHTML = `
    <div class="form-stack">
      <div id="trip-modal-error" class="modal-inline-error hidden" role="alert"></div>
      <div class="sub-card">
        <div class="kv-row">
          <strong>${esc(cName)}</strong>
          <span class="pill ${travelHit && travelHit.visa_required ? 'warn' : 'pos'}">${esc(isOwnCountry ? (ru ? 'Внутренняя поездка' : 'Domestic Trip') : (travelHit && travelHit.visa_required ? (ru ? 'Нужна турвиза' : 'Tourist Visa Fee') : (ru ? 'Туристическая поездка' : 'Abroad Trip')))}</span>
        </div>
        ${travelHit && travelHit.cost_text ? `<div class="muted small-note">${esc(ru ? 'Базовая оценка' : 'Base Estimate')}: ${esc(travelHit.cost_text)}</div>` : `<div class="muted small-note">${esc(ru ? 'Снижает стресс, восстанавливает здоровье и оставляет штамп в загранпаспорте.' : 'Relieves stress, restores wellbeing, and adds a passport travel memory.')}</div>`}
      </div>
      <label class="field-label" for="trip-style-select"><span>${esc(ru ? 'Формат поездки' : 'Trip Style')}</span>
        <select id="trip-style-select" class="select-input">
          <option value="budget">${esc(ru ? 'Бюджетный отдых' : 'Budget Getaway')}</option>
          <option value="standard" selected>${esc(ru ? 'Стандартный отпуск' : 'Standard Vacation')}</option>
          <option value="luxury">${esc(ru ? 'Премиум / Люкс' : 'Luxury Retreat')}</option>
        </select>
      </label>
      <label class="field-label" for="trip-companions-select"><span>${esc(ru ? 'С кем поехать' : 'Companions')}</span>
        <select id="trip-companions-select" class="select-input">
          <option value="solo" selected>${esc(ru ? 'В одиночку' : 'Solo')}</option>
          <option value="partner">${esc(ru ? 'С партнёром' : 'With Partner')}</option>
          <option value="family">${esc(ru ? 'С семьёй' : 'With Family')}</option>
        </select>
      </label>
      <div id="trip-preview-box" class="preview-box muted small-note">${esc(ru ? 'Расчёт стоимости и эффекта поездки…' : 'Calculating trip cost & effects…')}</div>
      ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">
        <button class="cmd-btn" data-close="dlg-trip" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-submit-trip" class="cmd-btn cmd-primary" type="button">${icon('plane', 'ico-xs')} ${esc(ru ? 'Отправиться в поездку' : 'Book Trip')}</button>
      </div>`}
    </div>`;
  if (foot) {
    foot.innerHTML = `
      <button class="cmd-btn" data-close="dlg-trip" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-submit-trip" class="cmd-btn cmd-primary" type="button">${icon('plane', 'ico-xs')} ${esc(ru ? 'Отправиться в поездку' : 'Book Trip')}</button>`;
  }
  const footScope = foot || body;

  const buildTripPayload = () => {
    const style = (body.querySelector('#trip-style-select') && body.querySelector('#trip-style-select').value) || 'standard';
    const companions = (body.querySelector('#trip-companions-select') && body.querySelector('#trip-companions-select').value) || 'solo';
    const payload = {
      mode: isOwnCountry ? 'domestic' : 'abroad',
      trip_style: style,
      companions,
    };
    if (isActiveTarget && country.iso3) {
      payload.target_iso3 = String(country.iso3).toUpperCase();
    }
    return payload;
  };
  const tripPrevEl = body.querySelector('#trip-preview-box');
  const refreshTripPreview = async () => {
    if (!tripPrevEl) return;
    try {
      const res = await rpc('sim.preview', { lang: state.lang, type: 'take_vacation', payload: buildTripPayload() });
      tripPrevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
    } catch {
      tripPrevEl.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
    }
  };
  const styleSel = body.querySelector('#trip-style-select');
  const compSel = body.querySelector('#trip-companions-select');
  if (styleSel) styleSel.addEventListener('change', refreshTripPreview);
  if (compSel) compSel.addEventListener('change', refreshTripPreview);
  refreshTripPreview();

  const errEl = body.querySelector('#trip-modal-error');
  const closeBtn = footScope.querySelector('[data-close="dlg-trip"]');
  if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const submitBtn = footScope.querySelector('#btn-submit-trip');
  if (submitBtn && onApply) {
    submitBtn.addEventListener('click', async () => {
      // PT-32: Emit schema-valid payload! Only attach target_iso3 when country is active in simulation entities.
      const tripPayload = buildTripPayload();
      await submitModalCommand(dlg, onApply, 'take_vacation', tripPayload, { errorEl: errEl, submitBtn });
    });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// PT-33: World Atlas Language Course Modal (#dlg-lang-course) — canonical language IDs, NEVER raw ISO3 like "RUS"!
export function openLanguageCourseModal(country, mobData, onApply) {
  const dlg = $('dlg-lang-course');
  const body = $('lang-course-modal-body');
  const foot = $('lang-course-modal-foot');
  const titleEl = $('dlg-lang-course-title');
  if (!dlg || !body || !country) return;
  const ru = state.lang === 'ru';
  const cName = country.country_name || country.name || resolveCountryName(country.iso3);
  if (titleEl) titleEl.textContent = `${ru ? 'Изучение языка' : 'Language Courses'} · ${cName}`;

  const mobMeta = (mobData && mobData.meta) || {};
  const knownLangs = Array.isArray(mobMeta.languages) ? mobMeta.languages : [];
  const candidates = canonicalLanguagesForCountry(country.iso3, cName, ru);

  const fluencyFor = (langId) => {
    const hit = knownLangs.find((l) => l && (l.id === langId || l.language_id === langId));
    return hit ? Number(hit.fluency ?? hit.score ?? 0) : 0;
  };
  const firstActionableLangIdx = candidates.findIndex((lang) => fluencyFor(lang.id) < 85);

  body.innerHTML = `
    <div class="form-stack">
      <div id="lang-course-error" class="modal-inline-error hidden" role="alert"></div>
      <div class="muted small-note">${esc(ru
        ? 'Уровень B2 и выше открывает учёбу за рубежом, рабочие визы и карьерные надбавки. Выберите язык этой страны:'
        : 'Reaching B2+ unlocks study abroad, skilled work visas, and local salary premiums. Select a language spoken in this country:')}</div>
      <div class="form-stack">
        ${candidates.map((lang, idx) => {
          const flu = fluencyFor(lang.id);
          const isFluent = flu >= 85;
          const cefr = flu >= 85 ? 'C2' : flu >= 70 ? 'C1' : flu >= 55 ? 'B2' : flu >= 35 ? 'B1' : flu >= 15 ? 'A2' : flu > 0 ? 'A1' : 'A0';
          return `
            <div class="sub-card">
              <div class="kv-row">
                <strong>${esc(lang.label)}</strong>
                <span class="pill ${isFluent ? 'pos' : ''}">${esc(cefr)} · ${Math.round(flu)}%</span>
              </div>
              <div class="action-row">
                ${isFluent
                  ? lockedAction({ shortReason: ru ? 'Свободное владение (C2)' : 'Fluent / Native (C2)', reason: ru ? 'Вы уже свободно владеете этим языком' : 'You are already fluent in this language', iconId: 'i-check' })
                  : `<button class="cmd-btn${idx === firstActionableLangIdx ? ' cmd-primary' : ''}" data-pick-lang-id="${esc(lang.id)}" type="button">${esc(ru ? 'Записаться на курс' : 'Start Language Course')}</button>`}
              </div>
            </div>`;
        }).join('')}
      </div>
      ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top"><button class="cmd-btn" data-close="dlg-lang-course" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button></div>`}
    </div>`;
  if (foot) foot.innerHTML = `<button class="cmd-btn" data-close="dlg-lang-course" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
  const footScope = foot || body;

  const errEl = body.querySelector('#lang-course-error');
  const closeBtn = footScope.querySelector('[data-close="dlg-lang-course"]');
  if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  body.querySelectorAll('[data-pick-lang-id]').forEach((btn) => btn.addEventListener('click', () => {
    submitModalCommand(dlg, onApply, 'take_language_course', { language_id: btn.dataset.pickLangId }, { errorEl: errEl, submitBtn: btn });
  }));

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// SYS-02: Display-First Will & Estate Modal (#dlg-will-modal)
export function openWillModal(estData, onApply) {
  const dlg = $('dlg-will-modal');
  const body = $('will-modal-body');
  const titleEl = $('dlg-will-modal-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const m = (estData && estData.meta) || {};
  const heirs = (estData && estData.items) || [];
  const curWill = m.will_preset || 'equal_family';
  if (titleEl) titleEl.textContent = ru ? 'Настройка завещания' : 'Configure Will & Estate';

  body.innerHTML = `
    <div class="form-stack">
      <div id="will-modal-error" class="modal-inline-error hidden" role="alert"></div>
      <label class="field-label" for="est-will-preset"><span>${esc(ru ? 'Схема распределения наследства' : 'Estate Distribution Preset')}</span>
        <select id="est-will-preset" class="select-input">
          <option value="equal_family" ${curWill === 'equal_family' ? 'selected' : ''}>${esc(ru ? 'Поровну семье' : 'Equal Family Split')}</option>
          <option value="primary_heir" ${curWill === 'primary_heir' ? 'selected' : ''}>${esc(ru ? 'Главному наследнику' : 'Primary Heir')}</option>
          <option value="charity_legacy" ${curWill === 'charity_legacy' ? 'selected' : ''}>${esc(ru ? 'Благотворительное наследие' : 'Charity Legacy')}</option>
          <option value="intestate" ${curWill === 'intestate' ? 'selected' : ''}>${esc(ru ? 'По закону (без завещания)' : 'Statutory / Intestate')}</option>
        </select>
      </label>
      ${heirs.length ? `<label class="field-label" for="est-primary-heir"><span>${esc(ru ? 'Главный наследник (опционально)' : 'Primary Heir (optional)')}</span>
        <select id="est-primary-heir" class="select-input">
          <option value="0">${esc(ru ? 'Автоматически' : 'Automatic')}</option>
          ${heirs.map((h) => `<option value="${esc(String(h.entity_id || h.person_id || 0))}">${esc(h.name)} · ${esc(h.relation)}</option>`).join('')}
        </select>
      </label>` : ''}
      <div class="modal-btn-row modal-footer-inline divider-top">
        <button class="cmd-btn" data-close="dlg-will-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-save-will-modal" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить завещание' : 'Save Will')}</button>
      </div>
    </div>`;

  const errEl = body.querySelector('#will-modal-error');
  const closeBtn = body.querySelector('[data-close="dlg-will-modal"]');
  if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const saveBtn = body.querySelector('#btn-save-will-modal');
  if (saveBtn && onApply) {
    saveBtn.addEventListener('click', () => {
      const preset = (body.querySelector('#est-will-preset') && body.querySelector('#est-will-preset').value) || 'equal_family';
      const heirSel = body.querySelector('#est-primary-heir');
      const heirId = heirSel ? Number(heirSel.value || 0) : 0;
      const payload = { preset };
      if (heirId > 0) payload.primary_heir_id = heirId;
      submitModalCommand(dlg, onApply, 'set_will', payload, { errorEl: errEl, submitBtn: saveBtn });
    });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

export function renderMoneyGroup(sub, pf, markets, views, onSelectTrade, onApply, onOpenActions, extraHandlers = {}) {
  const ru = state.lang === 'ru';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  document.querySelectorAll('[data-money-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.moneySub === sub);
  });
  const mkWrap = $('money-markets-wrap');
  const plSub = $('money-planners-sub');
  const el = $('money-content');
  if (mkWrap) mkWrap.classList.toggle('hidden', sub !== 'markets');
  if (plSub) plSub.classList.toggle('hidden', sub !== 'planners');
  if (el) el.classList.toggle('hidden', sub === 'markets');

  if (sub === 'markets') {
    renderFullMarkets(pf, markets, views.markets_ext, onSelectTrade, onApply);
    return;
  }
  if (!el) return;
  if (sub === 'cashflow') {
    renderCashflowAndTaxView(el, views.cashflow, views.tax, onApply);
    return;
  }
  if (sub === 'balance') {
    renderBalanceAndLoansView(el, views.balance, views.loans, onApply, onOpenActions);
    return;
  }
  if (sub === 'businesses') {
    const items = (views.businesses && views.businesses.items) || [];
    const bizMeta = (views.businesses && views.businesses.meta) || {};
    const contacts = (state.bundle && state.bundle.contacts) || [];
    const firstLiving = contacts.find((c) => c.alive !== false && Number(c.entity_id) > 0);
    const availMap = buildAvailabilityMap();
    const spinEntry = availMap.get('spinout_deep_tech');
    const spinExplicitAvail = Boolean(spinEntry && (spinEntry.available === true || spinEntry.status === 'available' || spinEntry.status === 'ready'));
    const hasPatents = Number(bizMeta.granted_patents_count || bizMeta.patents_count || 0) > 0 || spinExplicitAvail;
    const spinoutBtnHTML = gatedActionButton({
      cmd: 'spinout_deep_tech',
      label: ru ? 'Техно-спин-офф' : 'Spinout Deep-Tech',
      availabilityMap: availMap,
      status: hasPatents ? '' : 'blocked',
      attrs: 'data-biz-global="spinout_deep_tech"',
    });
    if (!items.length) {
      el.innerHTML = `
        <div class="discover-card">
          <div class="discover-card-copy">
            <strong class="card-title">${icon('briefcase', 'ico')} ${esc(ru ? 'Собственный бизнес и заведения' : 'Businesses & Ventures')}</strong>
            <div class="muted small-note">${esc(ru
              ? 'Основывайте компании, рестораны, магазины или технологические стартапы, нанимайте сотрудников и расширяйте сеть точек.'
              : 'Found companies, hospitality venues, retail stores, or tech startups, hire staff, and expand across locations.')}</div>
          </div>
          ${age >= 18
            ? `<div class="action-row">
                <button class="cmd-btn cmd-primary" data-biz-start="1" type="button">${esc(ru ? 'Основать бизнес' : 'Found New Business')}</button>
                ${spinoutBtnHTML}
              </div>`
            : `<span class="pill">${icon('lock', 'ico-xs')} 18+</span>`}
        </div>`;
      el.querySelectorAll('[data-biz-start]').forEach((btn) => btn.addEventListener('click', () => {
        if (extraHandlers && typeof extraHandlers.onOpenBusinessLaunch === 'function') {
          extraHandlers.onOpenBusinessLaunch();
          return;
        }
        const cityId = Number((state.bundle && state.bundle.overview && state.bundle.overview.city_id) || 0);
        if (onApply) onApply('start_business', { city_id: cityId, sector_id: 'tech', seed_capital: 2500000 });
      }));
      el.querySelectorAll('[data-biz-global]').forEach((btn) => btn.addEventListener('click', () => {
        if (onApply && btn.dataset.bizGlobal === 'spinout_deep_tech') onApply('spinout_deep_tech', { seed_capital: 5000000 });
      }));
      return;
    }
    const taxRetainerActive = Boolean(bizMeta.tax_retainer_active);
    const hospCards = items.filter((b) => b.is_hospitality || b.can_expand_venue).map((b) => `
      <div class="card" id="hospitality-ops-panel">
        <div class="section-header-row">
          <div>
            <strong class="card-title">${esc(b.name)} · ${esc(b.archetype_text || humanizeEnum(b.archetype))}</strong>
            <div class="muted small-note">${b.is_hospitality ? `${esc(ru ? 'Кухня' : 'Cuisine')}: ${esc(b.origin_cuisine_iso3 && b.origin_cuisine_iso3 !== 'LOCAL' ? resolveCountryName(b.origin_cuisine_iso3) : (ru ? 'Местная' : 'Local'))} · ${esc(b.menu_tier_text || humanizeEnum(b.menu_tier || ''))} · ${esc(ru ? 'Репутация' : 'Rep')} ${Math.round(b.reputation_score || 0)}` : ''}</div>
          </div>
          <div class="action-row">
            <span class="pill">${b.venue_count || 1} ${esc(ru ? 'точек' : 'venues')}${b.is_hospitality ? ` · ${esc(ru ? 'Гигиена' : 'Hygiene')} ${Math.round(b.hygiene_score || 0)}` : ''}</span>
            ${b.is_hospitality ? `<button class="cmd-btn" data-open-hosp-modal="${esc(b.entity_id)}" type="button">${esc(ru ? 'Настроить кухню и сервис' : 'Configure Hospitality')}</button>` : ''}
            ${b.can_expand_venue ? `<button class="cmd-btn cmd-primary" data-expand-venue="${esc(b.entity_id)}" type="button">${esc(ru ? 'Открыть новую точку' : 'Expand New Location')}</button>` : ''}
          </div>
        </div>
      </div>`).join('');
    el.innerHTML = `
      <div class="action-row">
        <button class="cmd-btn cmd-primary" data-biz-start="1" type="button">${esc(ru ? 'Основать бизнес' : 'Found New Business')}</button>
        ${spinoutBtnHTML}
        <button class="cmd-btn${taxRetainerActive ? ' active-toggle' : ''}" data-biz-global="set_tax_retainer" type="button">${esc(taxRetainerActive ? (ru ? 'Налоговый консультант: вкл.' : 'Tax Retainer: On') : (ru ? 'Налоговый консультант' : 'Tax Retainer'))}</button>
        <button class="cmd-btn" data-biz-global="offshore_transfer" type="button">${esc(ru ? 'Офшорный перевод' : 'Offshore Transfer')}</button>
      </div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Компания' : 'Business')}</th><th>${esc(ru ? 'Тип' : 'Type')}</th><th class="num">${esc(ru ? 'Штат' : 'Staff')}</th><th class="num">${esc(ru ? 'Точки' : 'Venues')}</th><th class="num">${esc(ru ? 'Выручка / мес.' : 'Rev / mo')}</th><th class="num">EBITDA</th><th class="num">${esc(ru ? 'Доля' : 'Equity')}</th><th>${esc(ru ? 'Управление' : 'Actions')}</th></tr></thead><tbody>${items.map((b) => `
        <tr>
          <td class="bold">${esc(b.name)}</td>
          <td>${esc(b.archetype_text || humanizeEnum(b.archetype))}${b.is_casino ? ` <span class="pill ${b.casino_suspended ? 'neg' : ''}">${Math.round(b.casino_compliance || 0)}/100</span>` : ''}</td>
          <td class="num">${b.headcount || 0}</td>
          <td class="num">${b.venue_count || 1}${b.is_hospitality && b.star_rating ? ` · ${b.star_rating} ${icon('star-filled', 'ico-xs')}` : ''}</td>
          <td class="num">${esc(formatMoney(b.revenue))}</td>
          <td class="num">${esc(formatMoney(b.trailing_ebitda))}</td>
          <td class="num pos">${esc(formatMoney(b.owner_equity))}</td>
          <td>
            <div class="action-row">
              <button class="cmd-btn" data-biz-cmd="manage" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Управлять' : 'Manage')}</button>
              <button class="cmd-btn cmd-danger" data-biz-cmd="exit_business" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Exit')}</button>
            </div>
          </td>
        </tr>`).join('')}</tbody></table></div>${hospCards}`;
    el.querySelectorAll('[data-biz-start]').forEach((btn) => btn.addEventListener('click', () => {
      if (extraHandlers && typeof extraHandlers.onOpenBusinessLaunch === 'function') {
        extraHandlers.onOpenBusinessLaunch();
        return;
      }
      const cityId = Number((state.bundle && state.bundle.overview && state.bundle.overview.city_id) || 0);
      if (onApply) onApply('start_business', { city_id: cityId, sector_id: 'tech', seed_capital: 2500000 });
    }));
    if (onApply) {
      el.querySelectorAll('[data-biz-global]').forEach((btn) => btn.addEventListener('click', () => {
        const g = btn.dataset.bizGlobal;
        if (g === 'spinout_deep_tech') onApply('spinout_deep_tech', { seed_capital: 5000000 });
        else if (g === 'set_tax_retainer') onApply('set_tax_retainer', { enable: !taxRetainerActive });
        else if (g === 'offshore_transfer') {
          const dlg = openAmountPickerModal({
            id: 'dlg-offshore-transfer',
            title: ru ? 'Офшорный перевод' : 'Offshore Transfer',
            subtitle: ru ? 'Выберите направление, юрисдикцию и сумму перевода.' : 'Choose transfer direction, jurisdiction, and amount.',
            currency: 'USD',
            defaultMajor: 25000,
            minMajor: 1000,
            stepMajor: 1000,
            presets: [10000, 25000, 100000, 500000],
            extraFieldsHtml: `
              <div class="card-grid-2">
                <label class="field-label" for="offshore-dir-sel"><span>${esc(ru ? 'Направление' : 'Direction')}</span>
                  <select id="offshore-dir-sel" class="select-input">
                    <option value="deposit">${esc(ru ? 'Внести в офшор' : 'Deposit Offshore')}</option>
                    <option value="withdraw">${esc(ru ? 'Вывести обратно' : 'Withdraw Back')}</option>
                  </select>
                </label>
                <label class="field-label" for="offshore-jur-sel"><span>${esc(ru ? 'Юрисдикция' : 'Jurisdiction')}</span>
                  <select id="offshore-jur-sel" class="select-input">
                    <option value="CHE">${esc(resolveCountryName('CHE'))}</option>
                    <option value="SGP">${esc(resolveCountryName('SGP'))}</option>
                    <option value="LUX">${esc(resolveCountryName('LUX'))}</option>
                    <option value="CYM">${esc(resolveCountryName('CYM'))}</option>
                    <option value="ARE">${esc(resolveCountryName('ARE'))}</option>
                  </select>
                </label>
              </div>`,
            confirmLabel: ru ? 'Выполнить перевод' : 'Execute Transfer',
            buildPayload: (_major, minor, bodyEl) => ({
              direction: (bodyEl.querySelector('#offshore-dir-sel') && bodyEl.querySelector('#offshore-dir-sel').value) || 'deposit',
              amount_usd: minor,
              jurisdiction: (bodyEl.querySelector('#offshore-jur-sel') && bodyEl.querySelector('#offshore-jur-sel').value) || 'CHE',
            }),
            onPreview: (payload) => rpc('sim.preview', { lang: state.lang, type: 'offshore_transfer', payload }),
            onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'offshore_transfer', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
            lang: state.lang,
          });
          if (!dlg) onApply('offshore_transfer', { direction: 'deposit', amount_usd: 2500000, jurisdiction: 'CHE' });
        }
      }));
      el.querySelectorAll('[data-biz-cmd]').forEach((btn) => btn.addEventListener('click', async () => {
        const cmd = btn.dataset.bizCmd;
        const bid = Number(btn.dataset.bizId);
        const biz = items.find((x) => Number(x.entity_id) === bid) || null;
        if (cmd === 'manage' || cmd === 'set_business_levers' || cmd === 'inject_business_capital') {
          if (extraHandlers && typeof extraHandlers.onOpenBusinessLevers === 'function' && biz) {
            extraHandlers.onOpenBusinessLevers(biz, cmd === 'inject_business_capital' ? 'capital' : 'ops');
            return;
          }
          onApply('set_business_levers', {
            business_id: bid,
            headcount: Number((biz && biz.headcount) || 1) + 1,
            pricing_lever: Number((biz && biz.pricing_lever) ?? 0),
            marketing_lever: Number((biz && biz.marketing_lever) ?? 0.1),
            reinvest_lever: Number((biz && biz.reinvest_lever) ?? 0.2),
            has_gm: Boolean(biz && biz.has_gm),
          });
        } else if (cmd === 'exit_business') {
          const ok = await confirmDialog({
            title: ru ? 'Продать или закрыть бизнес?' : 'Exit Business?',
            message: ru ? 'Компания будет продана или ликвидирована, а ваша доля переведена в ликвидные средства.' : 'This venture will be exited and your owner equity settled to cash.',
            confirmLabel: ru ? 'Продать бизнес' : 'Exit Business',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (ok) onApply(cmd, { business_id: bid });
        }
      }));
      el.querySelectorAll('[data-open-hosp-modal]').forEach((btn) => btn.addEventListener('click', () => {
        const bid = Number(btn.dataset.openHospModal);
        const biz = items.find((x) => Number(x.entity_id) === bid);
        if (biz) openHospitalityModal(biz, onApply);
      }));
      el.querySelectorAll('[data-expand-venue]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('expand_venue_location', { business_id: Number(btn.dataset.expandVenue) });
      }));
    }
    return;
  }
  if (sub === 'items') {
    renderPowerPanel(el, 'items', views.items, onApply, { garage: views.garage });
    return;
  }
  if (sub === 'fo' || sub === 'ledger') {
    renderCapitalPanel(el, sub, views[sub], onApply);
    return;
  }
  if (sub === 'planners') {
    // Retired standalone planners subtab — show Cashflow / FIRE calculator view cleanly
    renderCashflowAndTaxView(el, views.cashflow, views.tax, onApply);
  }
}

// 5C.1 Stitch 1:1 Interactive World Atlas + Passports/Visas Strip + 4 Clean Modals (PT-32 / PT-33 / PT-63 / PT-64)
export function renderWorldGroup(sub, countries, views, onApply, onSelectMapISO, onOpenActions) {
  const el = $('world-content');
  const plSub = $('world-planners-sub');
  if (!el) return;
  const ru = state.lang === 'ru';
  const ovData = (state.bundle && state.bundle.overview) || {};
  const age = Number(ovData.age_years || 0);
  const homeISO = String(ovData.country_iso3 || '').toUpperCase();

  // PT-63 / PT-64: Delete orphaned 'mobility' & standalone 'planners' views — redirect cleanly to World Atlas!
  const effectiveSub = (sub === 'planners' || sub === 'mobility' || sub === 'macro') ? 'map' : (sub || 'map');
  if (sub === 'macro') state.atlasView = 'table';

  document.querySelectorAll('[data-world-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.worldSub === effectiveSub);
  });
  if (plSub) plSub.classList.add('hidden');

  if (effectiveSub === 'map') {
    const ov = state.mapOverlay || 'gdp';
    const atlasView = state.atlasView || 'map';
    const visaFilter = state.atlasVisaFilter || 'all';
    const q = (state.atlasSearch || '').trim().toLowerCase();
    const list = countries || [];
    if (!list.length) {
      el.innerHTML = renderSkeleton('map');
      return;
    }
    const isVisaFreeStatus = (vs) => /без виз|visa-free|visa_free|citizen|граждан|home|дом|eu|оформ|held|active/i.test(String(vs || ''));
    const filteredList = list.filter((c) => {
      const nameStr = String(c.country_name || c.name || '').toLowerCase();
      const matchQ = !q || nameStr.includes(q) || String(c.iso3 || '').toLowerCase().includes(q) || String(c.region || '').toLowerCase().includes(q);
      if (!matchQ) return false;
      if (visaFilter === 'visa_free') return isVisaFreeStatus(c.visa_status);
      if (visaFilter === 'visa_req') return !isVisaFreeStatus(c.visa_status);
      if (visaFilter === 'active') return Boolean(c.active);
      return true;
    });
    const migMeta = (views.migration_arcs && views.migration_arcs.meta) || {};
    const defaultISO = state.mapSelectedIso || migMeta.current_iso3 || migMeta.birth_iso3 || (list[0] && list[0].iso3) || '';
    const sel = list.find((c) => c.iso3 === defaultISO) || filteredList[0] || list[0] || null;
    const isOwnCountry = Boolean(sel && homeISO && String(sel.iso3 || '').toUpperCase() === homeISO);
    const impactTxt = ov === 'geo'
      ? (ru ? 'Конфликты, санкции и геополитический риск по регионам.' : 'Active conflicts, sanctions corridors, and geopolitical exposure.')
      : ov === 'visa'
        ? (ru ? 'Визовый доступ по вашему паспорту и действующим разрешениям.' : 'Visa-free access, e-Visas, and held permits based on your passport.')
        : ov === 'col'
          ? (ru ? 'Индекс стоимости жизни по странам мира.' : 'Relative cost-of-living index across 186 countries.')
          : t(`map.impact_${ov}`, '');

    // Stitch "Ваши паспорта, визы и резиденция" Strip (PT-64)
    const geoMeta = (views.geo && views.geo.meta) || {};
    const mobMeta = (views.mobility && views.mobility.meta) || {};
    const hasFrozen = Number((geoMeta.escrow_total && (geoMeta.escrow_total.minor_units || geoMeta.escrow_total.minor)) || 0) > 0;
    const firstWithPassports = list.find((c) => Array.isArray(c.passports) && c.passports.length) || sel || {};
    const rawPassports = (Array.isArray(firstWithPassports.passports) && firstWithPassports.passports.length)
      ? firstWithPassports.passports
      : (Array.isArray(mobMeta.passports) && mobMeta.passports.length)
        ? mobMeta.passports
        : (Array.isArray(mobMeta.citizenships) && mobMeta.citizenships.length)
          ? mobMeta.citizenships
          : (homeISO ? [homeISO] : []);
    const passportNames = rawPassports.map((p) => resolveCountryName(p, String(p))).join(', ') || '—';
    const visaFreeCount = Number(firstWithPassports.visa_free_count || (sel && sel.visa_free_count) || 0);
    const heldVisaCountries = list.filter((c) => Array.isArray(c.active_visas) && c.active_visas.length > 0);
    const taxResName = resolveCountryName(mobMeta.tax_residency_iso3 || homeISO);
    const activeAlertsCount = Number(geoMeta.active_corridors ?? geoMeta.active_crises ?? 0);
    const localizeWorldRegion = (raw) => {
      const k = String(raw || '').trim().toLowerCase().replace(/[\s-]+/g, '_');
      if (!k) return '';
      if (!ru) {
        const enMap = {
          south_southeast_asia: 'South & Southeast Asia',
          middle_east_north_africa: 'Middle East & North Africa',
          mena: 'Middle East & North Africa',
          sub_saharan_africa: 'Sub-Saharan Africa',
          latin_america: 'Latin America & Caribbean',
          latin_america_caribbean: 'Latin America & Caribbean',
          latin_america_oceania: 'Latin America & Oceania',
          east_asia: 'East Asia',
          east_asia_pacific: 'East Asia & Pacific',
          north_america: 'North America',
          western_europe: 'Western Europe',
          eastern_europe: 'Eastern Europe',
          europe_central_asia: 'Europe & Central Asia',
          central_asia: 'Central Asia',
        };
        return enMap[k] || humanizeEnum(raw);
      }
      const ruMap = {
        europe: 'Европа',
        western_europe: 'Западная Европа',
        eastern_europe: 'Восточная Европа',
        northern_europe: 'Северная Европа',
        southern_europe: 'Южная Европа',
        europe_central_asia: 'Европа и Центральная Азия',
        north_america: 'Северная Америка',
        americas: 'Америка',
        latin_america: 'Латинская Америка',
        latin_america_caribbean: 'Латинская Америка и Карибы',
        latin_america_oceania: 'Латинская Америка и Океания',
        south_america: 'Южная Америка',
        asia: 'Азия',
        east_asia: 'Восточная Азия',
        east_asia_pacific: 'Восточная Азия и Тихоокеанский регион',
        south_asia: 'Южная Азия',
        southeast_asia: 'Юго-Восточная Азия',
        south_southeast_asia: 'Южная и Юго-Восточная Азия',
        central_asia: 'Центральная Азия',
        middle_east: 'Ближний Восток',
        mena: 'Ближний Восток и Северная Африка',
        middle_east_north_africa: 'Ближний Восток и Северная Африка',
        africa: 'Африка',
        sub_saharan_africa: 'Африка южнее Сахары',
        oceania: 'Океания',
      };
      return ruMap[k] || humanizeEnum(raw);
    };
    const selRegionTxt = localizeWorldRegion(sel && sel.region);
    const cityResults = Array.isArray(state.globalCityResults) ? state.globalCityResults : [];

    const passportStripHTML = `
      <div class="world-passport-strip" id="world-passport-strip">
        <span class="world-passport-strip-title">${icon('globe', 'ico-xs')} ${esc(ru ? 'Ваши паспорта, визы и резиденция:' : 'Your Passports, Visas & Residency:')}</span>
        <span class="world-passport-item">
          <span>${esc(ru ? 'Гражданство' : 'Citizenship')}:</span>
          <strong>${esc(passportNames)}${visaFreeCount > 0 ? ` · ${visaFreeCount} ${esc(ru ? 'без виз' : 'Visa-Free')}` : ''}</strong>
        </span>
        <span class="world-passport-item">
          <span>${esc(ru ? 'Налоговая резиденция' : 'Tax Residency')}:</span>
          <strong>${esc(taxResName || '—')}${mobMeta.tax_regime_text ? ` · ${esc(mobMeta.tax_regime_text)}` : ''}</strong>
        </span>
        ${heldVisaCountries.length ? `
          <span class="world-passport-item">
            <span>${esc(ru ? 'Активные визы' : 'Active Visas')}:</span>
            ${heldVisaCountries.slice(0, 3).map((hc) => `<button class="cmd-btn" data-open-relocate-iso="${esc(hc.iso3)}" type="button">${esc(hc.country_name || hc.name)} · ${esc(ru ? 'Переехать' : 'Relocate')}</button>`).join('')}
          </span>` : ''}
        <span class="world-passport-item">
          <span>${esc(ru ? 'Санкции / риски' : 'Sanctions / Alerts')}:</span>
          <strong class="${hasFrozen ? 'warn' : 'pos'}">${hasFrozen ? esc(formatMoney(geoMeta.escrow_total)) : esc(activeAlertsCount > 0 ? (ru ? `${activeAlertsCount} кор. · активы не затронуты` : `${activeAlertsCount} corridors · 0 assets affected`) : (ru ? '0 затрагивают ваши активы' : '0 affecting your assets'))}</strong>
        </span>
      </div>`;

    const fmtGDPPerCap = (c) => {
      const v = Number(c && c.gdp_per_capita_usd || 0);
      if (v > 0) return `$${Math.round(v).toLocaleString('en-US')}`;
      const g = Number(c && c.gdp_growth || 0) * 100;
      return `${g >= 0 ? '+' : ''}${g.toFixed(1)}%`;
    };
    const visaToneClass = (vs) => {
      const s = String(vs || '').toLowerCase();
      if (/без виз|visa-free|visa_free|citizen|граждан|home|дом|eu|оформ|held|active/.test(s)) return 'pos';
      if (/closed|ban|restrict|закр|огран/.test(s)) return 'neg';
      return 'warn';
    };

    const mainAtlasLeft = atlasView === 'table'
      ? `<div class="card world-atlas-map-card">
          <div class="world-table-filters">
            <strong class="small-note">${esc(ru ? `Страны мира (${filteredList.length})` : `Global Countries (${filteredList.length})`)}</strong>
            ${segmentedControl([
              { key: 'all', label: ru ? 'Все' : 'All' },
              { key: 'visa_free', label: ru ? 'Без виз / ВНЖ' : 'Visa-Free / Held' },
              { key: 'visa_req', label: ru ? 'Нужна виза' : 'Visa Required' },
              { key: 'active', label: ru ? 'Активные' : 'Active' },
            ], visaFilter, 'data-atlas-visa-filter')}
          </div>
          ${filteredList.length ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Визовый режим' : 'Visa Access')}</th><th class="num">${esc(ru ? 'ВВП / душу' : 'GDP / cap')}</th><th class="num">${esc(ru ? 'Индекс жизни' : 'CoL')}</th><th class="num">${esc(ru ? 'Налог' : 'Eff. Tax')}</th><th class="num">${esc(ru ? 'Безопасность' : 'Safety')}</th></tr></thead><tbody>${filteredList.slice(0, 100).map((c) => {
            const effTax = c.effective_tax_pct !== undefined && c.effective_tax_pct > 0 ? Number(c.effective_tax_pct) : (Number(c.income_tax || 0) * 100);
            const safetyVal = Number(c.safety_score || Math.round(c.stability || 0));
            return `
            <tr data-pick-country="${esc(c.iso3)}" class="u-pointer ${sel && sel.iso3 === c.iso3 ? 'selected-row' : ''}">
              <td class="bold">${esc(c.country_name || c.name)}</td>
              <td><span class="pill ${visaToneClass(c.visa_status)}">${esc(stripTUIBrackets(c.visa_status || (ru ? 'Требуется виза' : 'Visa Required')))}</span></td>
              <td class="num">${esc(fmtGDPPerCap(c))}</td>
              <td class="num">${c.col_index ? Math.round(c.col_index) : '—'}</td>
              <td class="num">${effTax > 0 ? `${effTax.toFixed(1)}%` : '—'}</td>
              <td class="num">${safetyVal}/100</td>
            </tr>`;
          }).join('')}</tbody></table></div>` : emptyState({
            iconId: 'i-globe',
            title: ru ? 'Страны не найдены' : 'No Matching Countries',
            description: ru ? 'Попробуйте изменить поисковый запрос или визовый фильтр.' : 'Try adjusting your search query or visa access filter.',
          })}
        </div>`
      : `<div class="card world-atlas-map-card">
          ${buildWorldMapSVG(list, ov === 'geo' ? 'stability' : ov, sel ? sel.iso3 : '', views.migration_arcs)}
        </div>`;

    const cityHitsHTML = q && cityResults.length ? `
      <div class="card">
        <div class="section-title">${esc(ru ? 'Найденные города (1 116 городов)' : 'Matching Global Cities (1,116-City Directory)')}</div>
        <div class="card-grid-3">${cityResults.slice(0, 6).map((ct) => `
          <div class="sub-card">
            <div class="kv-row"><strong>${esc(ct.city_name || ct.name)}</strong><span class="pill">${esc(resolveCountryName(ct.country_iso3))}</span></div>
            <div class="action-row">
              <button class="cmd-btn" data-pick-country="${esc(ct.country_iso3)}" type="button">${esc(ru ? 'Инспектор' : 'Inspect')}</button>
              ${age >= 18 ? `<button class="cmd-btn cmd-primary" data-atlas-relocate-city="${esc(ct.city_def_id || ct.id || '')}" data-atlas-iso="${esc(ct.country_iso3)}" type="button">${esc(ru ? 'Переехать' : 'Relocate')}</button>` : ''}
            </div>
          </div>`).join('')}</div>
      </div>` : '';

    const selEffTax = sel
      ? (sel.effective_tax_pct !== undefined && sel.effective_tax_pct > 0 ? Number(sel.effective_tax_pct) : (Number(sel.income_tax || 0) * 100))
      : 0;
    const selHealth = sel ? Number(sel.healthcare_score || 0) : 0;
    const selSafety = sel ? Number(sel.safety_score || Math.round(sel.stability || 0)) : 0;
    const selVisaTxt = sel
      ? (isOwnCountry ? (ru ? 'Гражданство · Дом' : 'Citizenship · Home') : stripTUIBrackets(sel.visa_status || (ru ? 'Требуется виза' : 'Visa Required')))
      : '';

    el.innerHTML = `
      <div class="sub-nav-inline u-flex-between">
        <div class="form-row">
          <input id="atlas-unified-search" class="text-input u-mw-340" data-filter-control="true" type="search" value="${esc(state.atlasSearch || '')}" placeholder="${esc(ru ? 'Поиск по 186 странам и 1 116 городам…' : 'Search 186 countries & 1,116 cities…')}" />
          ${segmentedControl([
            { key: 'map', label: ru ? 'Карта' : 'Map View' },
            { key: 'table', label: ru ? 'Таблица 186 стран' : '186-Country Table' },
          ], atlasView, 'data-atlas-view')}
        </div>
        <div class="form-row">
          <button class="filter-pill ${ov === 'gdp' ? 'active' : ''}" data-map-ov="gdp" type="button">${esc(t('map.ov_gdp'))}</button>
          <button class="filter-pill ${ov === 'col' ? 'active' : ''}" data-map-ov="col" type="button">${esc(ru ? 'Стоимость жизни' : 'Cost of Living')}</button>
          <button class="filter-pill ${ov === 'visa' ? 'active' : ''}" data-map-ov="visa" type="button">${esc(ru ? 'Визовый доступ' : 'Visa Access')}</button>
          <button class="filter-pill ${ov === 'inflation' ? 'active' : ''}" data-map-ov="inflation" type="button">${esc(t('map.ov_inflation'))}</button>
          <button class="filter-pill ${ov === 'stability' ? 'active' : ''}" data-map-ov="stability" type="button">${esc(t('map.ov_stability'))}</button>
          <button class="filter-pill ${ov === 'geo' ? 'active' : ''}" data-map-ov="geo" type="button">${esc(ru ? 'Конфликты и санкции' : 'Conflicts & Sanctions')}</button>
        </div>
      </div>
      ${impactTxt ? `<div class="map-impact-banner">${esc(impactTxt)}</div>` : ''}
      ${cityHitsHTML}
      <div class="world-atlas-grid${atlasView === 'table' ? ' world-atlas-grid-table' : ''}">
        <div class="form-stack">
          ${mainAtlasLeft}
          ${passportStripHTML}
        </div>
        ${sel ? `
          <div class="card world-atlas-inspector" id="world-country-inspector">
            <div class="section-header-row">
              <div>
                <strong class="card-title">${esc(sel.country_name || sel.name)}</strong>
                <div class="muted small-note">${esc(selRegionTxt)}${sel.cities_count ? ` · ${esc(ru ? `${sel.cities_count} ${formatRuPlural(sel.cities_count, 'город', 'города', 'городов')}` : `${sel.cities_count} ${Number(sel.cities_count) === 1 ? 'city' : 'cities'}`)}` : ''}</div>
              </div>
              <span class="pill ${visaToneClass(selVisaTxt)}">${esc(selVisaTxt)}</span>
            </div>
            <div class="inspector-metrics">
              <div class="kv-row"><span class="muted">${esc(ru ? 'ВВП / душу' : 'GDP / cap')}</span><span class="num bold">${esc(fmtGDPPerCap(sel))}</span></div>
              <div class="kv-row"><span class="muted">${esc(ru ? 'Индекс стоимости жизни' : 'CoL Index')}</span><span class="num bold">${sel.col_index ? Math.round(sel.col_index) : '—'}</span></div>
              <div class="kv-row"><span class="muted">${esc(ru ? 'Эффективный налог' : 'Effective Tax')}</span><span class="num bold">${selEffTax > 0 ? `${selEffTax.toFixed(1)}%` : '—'}</span></div>
              <div class="kv-row"><span class="muted">${esc(ru ? 'Медицина' : 'Healthcare')}</span><span class="num bold ${selHealth >= 75 ? 'pos' : ''}">${selHealth > 0 ? `${selHealth}/100` : '—'}</span></div>
              <div class="kv-row"><span class="muted">${esc(ru ? 'Безопасность' : 'Safety')}</span><span class="num bold ${selSafety >= 75 ? 'pos' : ''}">${selSafety}/100</span></div>
            </div>
            <div class="form-stack divider-top">
              ${age >= 12 ? `<button class="cmd-btn cmd-primary" data-atlas-lang="${esc(sel.iso3)}" type="button">${esc(ru ? 'Изучать язык' : 'Study Language')}</button>` : ''}
              ${age >= 16 && !isOwnCountry ? `<button class="cmd-btn" data-atlas-study-abroad="${esc(sel.iso3)}" type="button">${icon('graduation', 'ico-xs')} ${esc(ru ? 'Поступить в вуз страны' : 'Study Abroad Here')}</button>` : ''}
              ${age >= 18 ? `<button class="cmd-btn" data-atlas-trip="${esc(sel.iso3)}" type="button">${icon('plane', 'ico-xs')} ${esc(ru ? 'Поездка / Отпуск' : 'Book Trip / Vacation')}</button>` : ''}
              ${age >= 18 && !isOwnCountry ? `
                <button class="cmd-btn" data-atlas-compare="${esc(sel.iso3)}" type="button">${icon('scale', 'ico-xs')} ${esc(ru ? 'Сравнить с текущим городом' : 'Compare With Current City')}</button>
                <button class="cmd-btn" data-atlas-relocate-modal="${esc(sel.iso3)}" type="button">${icon('globe', 'ico-xs')} ${esc(ru ? 'Переезд и визы' : 'Relocation & Visas')}</button>`
                : age < 18
                  ? `<div class="muted small-note">${esc(ru ? 'Самостоятельные поездки, визы и переезд доступны с 18 лет.' : 'Independent travel, visas, and relocation unlock at age 18.')}</div>`
                  : `<div class="muted small-note">${esc(ru ? 'Вы уже являетесь гражданином этой страны.' : 'You already hold citizenship in this country.')}</div>`}
            </div>
          </div>` : ''}
      </div>`;

    const searchInp = el.querySelector('#atlas-unified-search');
    if (searchInp) {
      searchInp.addEventListener('input', () => {
        state.atlasSearch = searchInp.value;
        if (searchInp.value.trim().length >= 2 && views.onSearchGlobalCities) {
          views.onSearchGlobalCities(searchInp.value.trim());
        }
        renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
        const again = el.querySelector('#atlas-unified-search');
        if (again) { again.focus(); again.setSelectionRange(again.value.length, again.value.length); }
      });
    }
    el.querySelectorAll('[data-atlas-view]').forEach((btn) => btn.addEventListener('click', () => {
      state.atlasView = btn.dataset.atlasView || 'map';
      renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
    }));
    el.querySelectorAll('[data-atlas-visa-filter]').forEach((btn) => btn.addEventListener('click', () => {
      state.atlasVisaFilter = btn.dataset.atlasVisaFilter || 'all';
      renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
    }));
    el.querySelectorAll('[data-map-ov]').forEach((btn) => {
      btn.addEventListener('click', () => { state.mapOverlay = btn.dataset.mapOv; renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions); });
    });
    bindWorldMapInteractions(el, list, ov === 'geo' ? 'stability' : ov, (iso) => {
      state.mapSelectedIso = iso;
      renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
    });
    el.querySelectorAll('[data-pick-country]').forEach((row) => row.addEventListener('click', () => {
      state.mapSelectedIso = row.dataset.pickCountry;
      state.worldSub = 'map';
      renderWorldGroup('map', countries, views, onApply, onSelectMapISO, onOpenActions);
    }));
    el.querySelectorAll('[data-atlas-lang]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasLang) || sel;
      if (!target) return;
      if (views.onOpenLangCourseModal) views.onOpenLangCourseModal(target);
      else openLanguageCourseModal(target, views.mobility, onApply);
    }));
    el.querySelectorAll('[data-atlas-study-abroad]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasStudyAbroad) || sel;
      if (!target) return;
      if (views.onOpenStudyAbroadModal) views.onOpenStudyAbroadModal(target);
    }));
    el.querySelectorAll('[data-atlas-trip]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasTrip) || sel;
      if (!target) return;
      const own = Boolean(homeISO && String(target.iso3 || '').toUpperCase() === homeISO);
      if (views.onOpenTripModal) views.onOpenTripModal(target, own);
      else openTripModal(target, views.travel, own, onApply);
    }));
    el.querySelectorAll('[data-atlas-relocate-modal], [data-open-relocate-iso]').forEach((btn) => btn.addEventListener('click', () => {
      const iso = btn.dataset.atlasRelocateModal || btn.dataset.openRelocateIso;
      const target = list.find((c) => c.iso3 === iso) || sel;
      if (!target) return;
      if (views.onOpenRelocateModal) views.onOpenRelocateModal(target);
      else openRelocateCountryModal(target, views.mobility, onApply);
    }));
    el.querySelectorAll('[data-atlas-compare]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasCompare) || sel;
      if (!target) return;
      if (views.onOpenCityCompareModal) views.onOpenCityCompareModal(target);
      else openCityCompareModal(target, views.planner_city, () => openRelocateCountryModal(target, views.mobility, onApply));
    }));
    el.querySelectorAll('[data-atlas-relocate-city]').forEach((btn) => btn.addEventListener('click', () => {
      const iso = btn.dataset.atlasIso || '';
      const defId = btn.dataset.atlasRelocateCity || '';
      const foundCountry = list.find((c) => c.iso3 === iso) || null;
      const target = foundCountry || { iso3: iso, country_name: resolveCountryName(iso), cities: defId ? [{ def_id: defId, name: defId }] : [] };
      if (views.onOpenRelocateModal) views.onOpenRelocateModal(target);
      else openRelocateCountryModal(target, views.mobility, onApply);
    }));
    return;
  }
  if (effectiveSub === 'news') {
    const items = (views.world_news && views.world_news.items) || [];
    const newsHTML = items.map((n) => {
      const cleanDate = String(n.date || '').replace(/\s*\([^)]*\)/g, '').trim();
      const sent = normalizeSentiment(n.sentiment);
      const imp = normalizeImportance(n.importance || 'notable');
      return `
      <article class="chron-row chron-sent-${sent} chron-imp-${imp}">
        <div class="chron-card-body">
          <div class="chron-meta-line">
            <span class="chron-date">${esc(cleanDate)}</span>
            <span class="chron-sep">·</span>
            <span class="chron-cat-lbl">${esc(t(`story.filter_${n.domain || n.category || 'world'}`, ru ? ({
              world: 'Мир', macro: 'Макро', economy: 'Экономика', geopolitics: 'Геополитика',
              policy: 'Политика', climate: 'Климат', tech: 'Технологии', market: 'Рынки',
              markets: 'Рынки', health: 'Здоровье', society: 'Общество', finance: 'Финансы',
              career: 'Карьера', family: 'Семья', education: 'Образование', civic: 'Общество',
            }[String(n.domain || n.category || 'world').toLowerCase()] || humanizeEnum(n.domain || n.category || 'world')) : humanizeEnum(n.domain || n.category || 'world')))}</span>
            ${n.affects_actor ? `<span class="pill pill-accent">${esc(ru ? 'Затрагивает вас' : 'Affects You')}</span>` : ''}
          </div>
          <div class="chron-headline">${esc(n.text)}</div>
        </div>
      </article>`;
    }).join('');

    el.innerHTML = `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${icon('globe', 'ico-xs')} ${esc(ru ? 'Мировые новости и макрособытия' : 'World Macro News & Personal Exposure')}</strong>
          <span class="pill">${items.length}</span>
        </div>
        ${newsHTML ? `<div class="chronicle-list">${newsHTML}</div>` : emptyState({
          iconId: 'i-globe',
          title: ru ? 'Мировых новостей пока нет' : 'No World Headlines Yet',
          description: ru ? 'Крупные макроэкономические и геополитические события появятся здесь по ходу симуляции.' : 'Major macroeconomic and geopolitical events will appear here as time advances.',
        })}
      </div>
      <div id="world-news-geo-wrap" class="panel-body-stack"></div>`;
    const geoWrap = el.querySelector('#world-news-geo-wrap');
    if (geoWrap && views.geo) {
      renderCapitalPanel(geoWrap, 'geo', views.geo, onApply);
    }
    return;
  }
  if (effectiveSub === 'geo' || effectiveSub === 'remit') {
    renderCapitalPanel(el, effectiveSub, views[effectiveSub], onApply);
  }
}

function buildProgressRingSVG(pct, unlocked) {
  const p = Math.max(0, Math.min(100, Number(pct || 0)));
  const r = 16;
  const c = 2 * Math.PI * r;
  const dash = ((p / 100) * c).toFixed(1);
  return `<svg class="ach-ring-svg" viewBox="0 0 40 40" width="40" height="40" aria-hidden="true">
    <circle cx="20" cy="20" r="${r}" fill="none" stroke="var(--surface-3)" stroke-width="3.5" />
    <circle cx="20" cy="20" r="${r}" fill="none" stroke="${unlocked ? 'var(--positive)' : 'var(--accent)'}" stroke-width="3.5" stroke-dasharray="${dash} ${c.toFixed(1)}" stroke-linecap="round" transform="rotate(-90 20 20)" />
    <text x="20" y="23" text-anchor="middle" font-size="9.5" font-weight="700" fill="var(--text)">${Math.round(p)}%</text>
  </svg>`;
}

export function renderPeopleGroup(sub, contacts, views, onApply, extraHandlers = {}) {
  const el = $('people-content');
  const legSub = $('people-legacy-sub');
  if (!el) return;
  const ru = state.lang === 'ru';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const darkMode = !isLightTheme(state.theme);

  document.querySelectorAll('[data-people-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.peopleSub === sub);
  });
  if (legSub) legSub.classList.toggle('hidden', sub !== 'legacy');

  if (sub === 'social') {
    renderRelationshipsDatingView(el, views.social_hub, contacts, onApply, {
      lang: state.lang,
      ageYears: age,
      onOpenPersonDossier: extraHandlers.onOpenPersonDossier,
      onOpenFamilyPlanning: extraHandlers.onOpenFamilyPlanning,
    });
    return;
  }
  if (sub === 'kinship') {
    renderKinshipFamilyView(el, views.family_tree, contacts, views.parenting, views.elder_care, views.family_plan, onApply, {
      lang: state.lang,
      ageYears: age,
      onOpenPersonDossier: extraHandlers.onOpenPersonDossier,
      onOpenFamilyPlanning: extraHandlers.onOpenFamilyPlanning,
    });
    return;
  }
  if (sub === 'secrets' || sub === 'crime' || sub === 'civic' || sub === 'items') {
    renderPowerPanel(el, sub, views[sub], onApply, {
      garage: views.garage,
      gambling: views.gambling,
      civil_legal: views.civil_legal,
    });
    return;
  }
  if (sub === 'legacy') {
    const lSub = state.legacySub || 'estate';
    document.querySelectorAll('[data-legacy-sub]').forEach((b) => b.classList.toggle('active', b.dataset.legacySub === lSub));

    // 5C.3 Legacy & Will (UP-49): Editorial Heir & Inheritance Split stacked bar + Estate Tax Preview
    if (lSub === 'estate') {
      const est = views.estate;
      if (!est) { el.innerHTML = renderSkeleton('kpi-table'); return; }
      const m = (est && est.meta) || {};
      const heirs = (est && est.items) || [];
      const curWill = m.will_preset || 'equal_family';
      const splitParts = curWill === 'charity_legacy'
        ? [{ lbl: ru ? 'Благотворительность' : 'Charity', pct: 80, cls: 'seg-chart-1' }, { lbl: ru ? 'Наследники' : 'Family', pct: 20, cls: 'seg-chart-2' }]
        : curWill === 'primary_heir'
          ? [{ lbl: m.primary_heir_name || (ru ? 'Главный наследник' : 'Primary Heir'), pct: 85, cls: 'seg-chart-1' }, { lbl: ru ? 'Прочие' : 'Statutory', pct: 15, cls: 'seg-chart-3' }]
          : [{ lbl: ru ? 'Семья поровну' : 'Equal Family Split', pct: 100, cls: 'seg-chart-1' }];

      const availMap = buildAvailabilityMap();
      const childHeirs = heirs.filter((h) => h && (h.is_child === true || String(h.relation_kind || '').toLowerCase() === 'child'));
      const pf = (state.bundle && state.bundle.portfolio) || {};
      const ov = (state.bundle && state.bundle.overview) || {};
      const activeCcy = String((ov.cash_local && ov.cash_local.currency) || ov.currency || (pf.total_cash_reserve && pf.total_cash_reserve.currency) || 'USD').toUpperCase();
      // V32-UI-13: Strictly read USD reserve minor units; never mix local currency minor units via Math.max
      const cashReserveMinor = Number((pf.total_cash_reserve && (pf.total_cash_reserve.minor_units ?? pf.total_cash_reserve.minor)) || 0);
      const foundationMinMinor = Number((m.foundation_min_local && (m.foundation_min_local.minor_units ?? m.foundation_min_local.minor)) || 25000000);
      const hasHubAvail = Boolean(state && (state.actionsHubData || state.actionsHub));
      const donateHasHub = hasHubAvail && availMap.has('donate_charity');
      const foundationHasHub = hasHubAvail && availMap.has('create_foundation');
      const fmtCashThreshold = (usdMinor, localMoney) => {
        if (localMoney && ((localMoney.display && localMoney.display.formatted) || localMoney.formatted)) {
          return formatMoney(localMoney);
        }
        return formatReserveDeltaMinor(usdMinor, pf.total_cash_reserve || ov.net_worth_reserve).replace(/^\+/, '');
      };
      const childTrustMinTxt = fmtCashThreshold(1000000, m.child_trust_min_local);
      const donateMinTxt = fmtCashThreshold(500000, m.donate_min_local);
      const foundationMinTxt = fmtCashThreshold(foundationMinMinor, m.foundation_min_local);
      const childTrustBtn = childHeirs.length
        ? gatedActionButton({
            cmd: 'create_child_trust',
            label: ru ? 'Создать траст ребёнку' : 'Create Child Trust',
            availabilityMap: availMap,
            status: cashReserveMinor >= 1000000 ? '' : 'need_cash',
            reason: ru ? `Требуется не менее ${childTrustMinTxt} наличными` : `Requires at least ${childTrustMinTxt} liquid cash`,
            attrs: 'data-est-cmd="create_child_trust"',
          })
        : '';
      const donateBtn = gatedActionButton({
        cmd: 'donate_charity',
        label: ru ? 'Пожертвовать на благотворительность' : 'Donate to Charity',
        availabilityMap: donateHasHub ? availMap : null,
        status: donateHasHub ? '' : (cashReserveMinor >= 500000 ? 'available' : 'need_cash'),
        reason: ru ? `Требуется не менее ${donateMinTxt} наличными` : `Requires at least ${donateMinTxt} liquid cash`,
        attrs: 'data-est-cmd="donate_charity"',
      });
      const foundationBtn = gatedActionButton({
        cmd: 'create_foundation',
        label: ru ? 'Учредить частный фонд' : 'Create Private Foundation',
        availabilityMap: foundationHasHub ? availMap : null,
        status: foundationHasHub ? '' : (cashReserveMinor >= foundationMinMinor ? 'available' : 'need_cash'),
        reason: ru ? `Требуется не менее ${foundationMinTxt} ликвидных средств` : `Requires at least ${foundationMinTxt} liquid cash`,
        attrs: `data-est-cmd="create_foundation" data-foundation-min="${esc(String(foundationMinMinor))}"`,
      });

      el.innerHTML = `
        <div class="kpi-strip kpi-strip-4">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Режим наследования' : 'Heirship Regime')}</div><div class="kpi-val-text">${esc(m.heirship_label || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Завещание' : 'Will Preset')}</div><div class="kpi-val-text accent">${esc(m.will_preset_label || humanizeEnum(m.will_preset))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пошлина' : 'Probate Fee')}</div><div class="kpi-val warn">${m.probate_pct || 0}%</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Налог на наследство' : 'Est. Estate Tax')}</div><div class="kpi-val neg">${esc(formatMoney(m.est_estate_tax))}</div></div>
        </div>
        <div class="card">
          <div class="section-header-row">
            <strong class="card-title">${esc(ru ? 'Распределение наследства и завещание' : 'Heir Split, Will & Term Life Coverage')}</strong>
            <span class="pill">${esc(m.primary_heir_name || (ru ? 'По закону' : 'Auto / Statutory'))}</span>
          </div>
          <div class="heir-split-bar" role="img" aria-label="${esc(ru ? 'Доли наследства' : 'Inheritance distribution')}">
            ${splitParts.map((sp) => `<div class="heir-split-seg ${sp.cls}" style="width:${sp.pct}%"><span>${esc(sp.lbl)} ${sp.pct}%</span></div>`).join('')}
          </div>
          <div class="kv-row"><span>${esc(ru ? 'Срочное страхование жизни' : 'Term Life Insurance')}</span><span class="${m.term_life_active ? 'pos bold' : 'muted'}">${m.term_life_active ? `${esc(formatMoney(m.term_life_face))} · ${esc(formatMoney(m.term_life_monthly))}/${esc(ru ? 'мес.' : 'mo')}` : esc(ru ? 'Не оформлено' : 'Not Active')}</span></div>
          ${age >= 18 ? `<div class="action-row divider-top">
            <button id="btn-open-will-modal" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Изменить завещание' : 'Edit Will & Distribution')}</button>
            ${m.can_enroll_term_life ? `<button class="cmd-btn" data-est-cmd="manage_term_life" data-tl-tier="5x" type="button">${esc(ru ? 'Страхование жизни · 5x' : 'Enroll Term Life · 5x')}</button>` : ''}
            ${m.term_life_active ? `<button class="cmd-btn" data-est-cmd="cancel_term_life" type="button">${esc(ru ? 'Отменить полис' : 'Cancel Policy')}</button>` : ''}
          </div>
          <div class="action-row divider-top" id="estate-philanthropy-trusts">
            ${childTrustBtn}
            ${donateBtn}
            ${foundationBtn}
          </div>` : `<div class="muted small-note divider-top">${esc(ru ? 'Завещание и страхование жизни доступны с 18 лет.' : 'Wills and term life insurance unlock at age 18.')}</div>`}
          ${heirs.length ? `<div class="divider-top"><div class="kpi-lbl">${esc(ru ? 'Возможные наследники' : 'Eligible Heirs')}</div>${heirs.map((h) => `<div class="kv-row"><span>${esc(h.name)}<span class="meta-inline">${esc(h.relation)}</span></span><span class="muted">${esc(formatAge(h.age_years, state.lang))}</span></div>`).join('')}</div>` : ''}
        </div>`;
      const openWillBtn = el.querySelector('#btn-open-will-modal');
      if (openWillBtn) {
        openWillBtn.addEventListener('click', () => openWillModal(est, onApply));
      }
      el.querySelectorAll('[data-est-cmd]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (!onApply) return;
          const cmd = btn.dataset.estCmd;
          if (cmd === 'manage_term_life') {
            onApply('manage_term_life', { action: 'enroll', tier: btn.dataset.tlTier || '5x' });
          } else if (cmd === 'cancel_term_life') {
            onApply('manage_term_life', { action: 'cancel' });
          } else if (cmd === 'create_child_trust') {
            const childOpts = childHeirs.map((c) => `<option value="${esc(String(c.entity_id || c.person_id || 0))}">${esc(c.name)} · ${esc(formatAge(c.age_years || 0, state.lang))}</option>`).join('');
            const dlg = openAmountPickerModal({
              id: 'dlg-child-trust',
              title: ru ? 'Создать детский траст' : 'Create Child Trust',
              subtitle: ru ? 'Выберите ребёнка, возраст разблокировки и сумму взноса.' : 'Select beneficiary child, unlock age, and trust funding amount.',
              currency: activeCcy,
              defaultMajor: 10000,
              minMajor: 1000,
              stepMajor: 1000,
              presets: [10000, 25000, 50000, 100000],
              extraFieldsHtml: `
                <div class="card-grid-2">
                  <label class="field-label" for="trust-child-sel"><span>${esc(ru ? 'Ребёнок' : 'Beneficiary')}</span>
                    <select id="trust-child-sel" class="select-input">${childOpts}</select>
                  </label>
                  <label class="field-label" for="trust-unlock-age"><span>${esc(ru ? 'Возраст разблокировки' : 'Unlock Age')}</span>
                    <select id="trust-unlock-age" class="select-input">
                      <option value="18">18</option>
                      <option value="21" selected>21</option>
                      <option value="25">25</option>
                    </select>
                  </label>
                </div>`,
              confirmLabel: ru ? 'Создать траст' : 'Create Trust',
              buildPayload: (_major, minor, bodyEl) => ({
                child_id: Number((bodyEl.querySelector('#trust-child-sel') && bodyEl.querySelector('#trust-child-sel').value) || 0),
                amount: minor,
                unlock_age: Number((bodyEl.querySelector('#trust-unlock-age') && bodyEl.querySelector('#trust-unlock-age').value) || 21),
              }),
              onPreview: (payload) => rpc('sim.preview', { lang: state.lang, type: 'create_child_trust', payload }),
              onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'create_child_trust', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
              lang: state.lang,
            });
            if (!dlg && childHeirs.length) {
              onApply('create_child_trust', { child_id: Number(childHeirs[0].entity_id || childHeirs[0].person_id || 0), amount: 1000000, unlock_age: 21 });
            }
          } else if (cmd === 'donate_charity') {
            const dlg = openAmountPickerModal({
              id: 'dlg-donate-charity',
              title: ru ? 'Пожертвование на благотворительность' : 'Charitable Donation',
              subtitle: ru ? 'Выберите направление и сумму пожертвования.' : 'Select a cause and donation amount.',
              currency: activeCcy,
              defaultMajor: 5000,
              minMajor: 100,
              stepMajor: 500,
              presets: [1000, 5000, 25000, 100000],
              extraFieldsHtml: `
                <label class="field-label" for="charity-cause-sel"><span>${esc(ru ? 'Направление' : 'Cause')}</span>
                  <select id="charity-cause-sel" class="select-input">
                    <option value="education">${esc(ru ? 'Образование' : 'Education')}</option>
                    <option value="healthcare">${esc(ru ? 'Здравоохранение' : 'Healthcare')}</option>
                    <option value="climate">${esc(ru ? 'Климат и экология' : 'Climate & Environment')}</option>
                    <option value="poverty">${esc(ru ? 'Борьба с бедностью' : 'Poverty Relief')}</option>
                  </select>
                </label>`,
              confirmLabel: ru ? 'Пожертвовать' : 'Donate',
              buildPayload: (_major, minor, bodyEl) => ({
                amount: minor,
                cause: (bodyEl.querySelector('#charity-cause-sel') && bodyEl.querySelector('#charity-cause-sel').value) || 'education',
              }),
              onPreview: (payload) => rpc('sim.preview', { lang: state.lang, type: 'donate_charity', payload }),
              onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'donate_charity', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
              lang: state.lang,
            });
            if (!dlg) onApply('donate_charity', { amount: 500000, cause: 'education' });
          } else if (cmd === 'create_foundation') {
            const minMajor = Math.max(10000, Math.round(Number(btn.dataset.foundationMin || 25000000) / 100));
            const dlg = openAmountPickerModal({
              id: 'dlg-create-foundation',
              title: ru ? 'Учредить частный благотворительный фонд' : 'Create Private Foundation',
              subtitle: ru ? 'Выберите миссию фонда и размер первоначального эндаумента.' : 'Choose foundation focus and initial endowment.',
              currency: activeCcy,
              defaultMajor: minMajor,
              minMajor,
              stepMajor: 25000,
              presets: [minMajor, minMajor * 2, minMajor * 4],
              extraFieldsHtml: `
                <label class="field-label" for="foundation-focus-sel"><span>${esc(ru ? 'Миссия фонда' : 'Foundation Focus')}</span>
                  <select id="foundation-focus-sel" class="select-input">
                    <option value="education">${esc(ru ? 'Образование и наука' : 'Education & Science')}</option>
                    <option value="healthcare">${esc(ru ? 'Медицина' : 'Healthcare')}</option>
                    <option value="arts">${esc(ru ? 'Культура и искусство' : 'Arts & Culture')}</option>
                    <option value="climate">${esc(ru ? 'Экология' : 'Climate')}</option>
                  </select>
                </label>`,
              confirmLabel: ru ? 'Учредить фонд' : 'Create Foundation',
              buildPayload: (_major, minor, bodyEl) => ({
                amount: minor,
                focus: (bodyEl.querySelector('#foundation-focus-sel') && bodyEl.querySelector('#foundation-focus-sel').value) || 'education',
              }),
              onPreview: (payload) => rpc('sim.preview', { lang: state.lang, type: 'create_foundation', payload }),
              onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'create_foundation', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
              lang: state.lang,
            });
            if (!dlg) onApply('create_foundation', { amount: Number(btn.dataset.foundationMin || 25000000), focus: 'education' });
          }
        });
      });
      return;
    }
    const data = views[`legacy_${lSub}`];
    if (!data) { el.innerHTML = renderSkeleton('kpi-table'); return; }
    if (lSub === 'hof') {
      const hofSum = views.hof_summary || {};
      const hofMeta = hofSum.meta || {};
      const hofRows = Array.isArray(hofSum.items) && hofSum.items.length ? hofSum.items : (Array.isArray(data) ? data : []);
      const tw = views.trophy_wall || {};
      const twMeta = tw.meta || {};
      const twItems = tw.items || [];
      const achFilter = state.achFilter || 'all';
      const filteredTrophies = twItems.filter((tr) => {
        if (achFilter === 'unlocked') return Boolean(tr.unlocked);
        if (achFilter === 'in_progress') return !tr.unlocked;
        return true;
      });
      const rows = hofRows.map((r) => `
        <tr><td class="bold">${esc(r.full_name || r.full_name_en)}</td><td>${esc(resolveCountryName(r.birth_country_iso3))}→${esc(resolveCountryName(r.final_country_iso3))}</td><td class="num">${esc(formatAge(r.age_years, state.lang))}</td><td class="num pos">${esc(formatMoney(r.peak_net_worth))}</td><td class="num">${r.children_count || 0}</td><td class="num">${r.countries_lived || 0}</td></tr>`).join('');
      const trophyHTML = twItems.length ? `
        <div class="card">
          <div class="section-header-row">
            <strong class="card-title">${icon('trophy', 'ico-xs')} ${esc(ru ? 'Зал достижений всех жизней' : 'Hall of Achievements & Trophy Wall')}</strong>
            ${segmentedControl([
              { key: 'all', label: `${ru ? 'Все' : 'All'} (${twItems.length})` },
              { key: 'unlocked', label: `${ru ? 'Открыты' : 'Unlocked'} (${twMeta.unlocked_count || 0})` },
              { key: 'in_progress', label: ru ? 'В процессе' : 'In Progress' },
            ], achFilter, 'data-ach-filter')}
          </div>
          <div class="trophy-grid">${filteredTrophies.map((tr) => {
            const curN = Number(tr.current || 0);
            const tgtN = Number(tr.target || 0);
            const computedPct = tgtN > 0 ? Math.min(100, Math.round((curN * 100) / tgtN)) : 0;
            const pct = tr.unlocked ? 100 : (Number(tr.progress_pct) > 0 ? Number(tr.progress_pct) : computedPct);
            return `<div class="trophy-card ach-ring-card ${tr.unlocked ? 'unlocked' : ''}">
              ${buildProgressRingSVG(pct, tr.unlocked)}
              <div class="ach-ring-copy">
                <div class="bold">${esc(tr.title)}</div>
                <div class="muted small-note">${esc(tr.description)}</div>
                <div class="ach-ring-foot"><span class="small-note accent">${esc(tr.progress || '')}</span></div>
              </div>
            </div>`;
          }).join('')}</div>
        </div>` : '';
      const opts = hofRows.map((r) => `<option value="${esc(r.id)}">${esc(r.full_name || r.full_name_en)} · ${esc(formatAge(r.age_years, state.lang))}</option>`).join('');
      const cmp = views.hof_compare && views.hof_compare.meta && views.hof_compare.meta.found ? views.hof_compare.meta : null;
      const cmpHTML = hofRows.length >= 2 ? `
        <div class="card">
          <div class="section-title">${esc(ru ? 'Сравнить две жизни' : 'Compare Two Lives')}</div>
          <div class="form-row">
            <select id="hof-cmp-a" class="text-input" data-filter-control="true">${opts}</select>
            <select id="hof-cmp-b" class="text-input" data-filter-control="true">${opts}</select>
            <button id="btn-hof-compare" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сравнить' : 'Compare')}</button>
          </div>
          ${cmp ? `<div class="kv-row"><span>${esc(ru ? 'Разница возраста' : 'Age Δ')}</span><span class="num bold">${cmp.age_delta >= 0 ? '+' : ''}${cmp.age_delta}${ru ? ' лет' : 'y'}</span></div><div class="kv-row"><span>${esc(ru ? 'Пик капитала Δ' : 'Peak NW Δ')}</span><span class="num bold">${esc(formatMoney(cmp.peak_nw_delta))}</span></div><div class="kv-row"><span>${esc(ru ? 'Дети Δ' : 'Children Δ')}</span><span class="num">${cmp.children_delta >= 0 ? '+' : ''}${cmp.children_delta}</span></div>` : ''}
        </div>` : '';
      const grain = views.my_grain || null;
      const grainHTML = grain && grain.total_lives > 0 ? `
        <div class="card" id="my-grain-card">
          <div class="section-header-row">
            <strong class="card-title">${esc(ru ? 'Мой почерк — кросс-жизненный профиль' : 'My Grain — Cross-Life Behavioral Signature')}</strong>
            <span class="pill pill-accent">${esc(grain.consistency_band || '')} · ${esc(ru ? 'Разброс' : 'Spread')} ${Number(grain.dispersion_rms || 0).toFixed(1)}</span>
          </div>
          <div class="typology-layout">
            <div class="emblem-box">
              ${buildTypologyEmblemSVG(grain.centroid_axes, null, darkMode)}
              <div class="small-note bold typo-code-badge u-center" title="${esc(explainTypologyCode(grain.centroid_archetype, state.lang))}">${esc(grain.centroid_archetype)} · ${esc(grain.centroid_name)}</div>
            </div>
            <div class="typology-axes-col">
              <div class="small-note">${esc(grain.centroid_desc || '')}</div>
              <div class="kv-row"><span>${esc(ru ? 'Доминирующий вектор' : 'Signature Pull')}</span><span class="pill pos">${esc(grain.signature_axis_name || '')}: ${esc(grain.signature_pole_label || '')} · ${esc(grain.signature_pole_key || '')}</span></div>
              ${buildMyGrainSparklineSVG(grain.sparkline, state.lang)}
            </div>
          </div>
        </div>` : '';
      const villagePlots = (grain && Array.isArray(grain.village_plots) && grain.village_plots.length) ? grain.village_plots : hofRows;
      const villagePage = Number(state.villagePage || 0);
      const villageTotal = Number((grain && grain.total_lives) || villagePlots.length);
      const villageHTML = villageTotal > 0 && villagePlots.length > 0 ? `
        <div class="card" id="village-diorama-card">
          ${buildVillageDioramaSVG(villagePlots, { page: villagePage, pageSize: 36, totalCount: villageTotal, darkMode, lang: state.lang })}
          <div class="action-row divider-top">
            <button id="btn-village-prev" class="cmd-btn" type="button" ${villagePage <= 0 ? 'disabled' : ''}>${icon('chevron-left', 'ico-xs')} ${esc(ru ? 'Пред. квартал' : 'Prev District')}</button>
            <button id="btn-village-next" class="cmd-btn" type="button" ${(villagePage + 1) * 36 >= villageTotal ? 'disabled' : ''}>${esc(ru ? 'След. квартал' : 'Next District')} ${icon('chevron-right', 'ico-xs')}</button>
          </div>
          <div id="village-plot-inspector" class="sub-card divider-top hidden"></div>
        </div>` : '';
      el.innerHTML = `
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Архивных жизней' : 'Archived Lives')}</div><div class="kpi-val">${hofMeta.total_lives || hofRows.length}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Средний возраст' : 'Avg Age')}</div><div class="kpi-val">${esc(formatAge(hofMeta.average_age || 0, state.lang))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Макс. поколение' : 'Max Gen')}</div><div class="kpi-val accent">${hofMeta.max_dynasty_gen || 1}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Стран рождения' : 'Birth Countries')}</div><div class="kpi-val">${hofMeta.unique_birth_countries || 0}</div></div>
        </div>
        ${trophyHTML}
        ${grainHTML}
        ${villageHTML}
        ${rows ? `<div class="data-table-wrap divider-top"><table class="data-table"><thead><tr><th>${esc(ru ? 'Персонаж' : 'Character')}</th><th>${esc(ru ? 'Путь' : 'Path')}</th><th class="num">${esc(ru ? 'Возраст' : 'Age')}</th><th class="num">${esc(ru ? 'Пик капитала' : 'Peak NW')}</th><th class="num">${esc(ru ? 'Дети' : 'Kids')}</th><th class="num">${esc(ru ? 'Страны' : 'Countries')}</th></tr></thead><tbody>${rows}</tbody></table></div>` : emptyState({
          iconId: 'i-trophy',
          title: ru ? 'Зал славы пока пуст' : 'Hall of Fame Empty',
          description: ru ? 'Завершённые жизни вашей династии появятся здесь.' : 'Completed lives in your dynasty will be archived here.',
        })}
        ${cmpHTML}`;
      el.querySelectorAll('[data-ach-filter]').forEach((btn) => btn.addEventListener('click', () => {
        state.achFilter = btn.dataset.achFilter || 'all';
        renderPeopleGroup(sub, contacts, views, onApply, extraHandlers);
      }));
      const vInsp = el.querySelector('#village-plot-inspector');
      el.querySelectorAll('[data-village-id]').forEach((node) => {
        const showPlot = () => {
          const p = villagePlots.find((x) => x.id === node.dataset.villageId);
          if (!p || !vInsp) return;
          vInsp.classList.remove('hidden');
          const pAxes = Array.isArray(p.axes) ? p.axes : [p.axis_horizon || 0, p.axis_venture || 0, p.axis_devotion || 0, p.axis_purpose || 0];
          const hl = Array.isArray(p.highlights) ? p.highlights : [];
          vInsp.innerHTML = `
            <div class="typology-layout">
              <div class="emblem-box u-mw-96">${buildTypologyEmblemSVG(pAxes, null, darkMode)}</div>
              <div class="typology-axes-col">
                <div class="kv-row"><strong>${esc(p.full_name || p.full_name_en)}</strong><span class="pill pill-accent typo-code-badge" title="${esc(explainTypologyCode(p.archetype_code || p.archetype_id, state.lang))}">${esc(p.archetype_code || p.archetype_id || '')} ${esc(p.archetype_name || '')}</span></div>
                <div class="muted small-note">${esc(resolveCountryName(p.birth_country_iso3))} → ${esc(resolveCountryName(p.final_country_iso3))} · ${p.birth_year || ''}–${p.end_year || ''} · ${esc(formatAge(p.age_years || 0, state.lang))} · ${esc(typeof p.peak_net_worth === 'string' ? p.peak_net_worth : formatMoney(p.peak_net_worth))}</div>
                ${hl.length ? `<div class="small-note divider-top">${hl.slice(0, 3).map((s) => `<div>• ${esc(s)}</div>`).join('')}</div>` : ''}
              </div>
            </div>`;
        };
        node.addEventListener('click', showPlot);
        node.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); showPlot(); } });
      });
    } else if (lSub === 'bucket') {
      // 5C.3 Bucket List & Goals as Uniform Flex-Column Progress-Ring Cards with Real Wave 1 Math (PT-44 / UP-50)
      const gItems = data.items || [];
      el.innerHTML = `
        <div class="card">
          <div class="section-header-row">
            <strong class="card-title">${icon('target', 'ico-xs')} ${esc(ru ? 'Список жизненных целей' : 'Bucket List & Life Goals')}</strong>
            <span class="pill pos">${gItems.filter((g) => g.completed).length} / ${gItems.length}</span>
          </div>
          <div class="trophy-grid">${gItems.map((g) => {
            const curN = Number(g.current || 0);
            const tgtN = Number(g.target || 0);
            const derivedPct = tgtN > 0 ? Math.min(100, Math.round((curN * 100) / tgtN)) : 0;
            const pct = g.completed ? 100 : (typeof g.progress_pct === 'number' ? Math.max(0, Math.min(100, g.progress_pct)) : derivedPct);
            const catRu = {
              wealth: 'Богатство', finance: 'Финансы', career: 'Карьера', education: 'Образование',
              family: 'Семья', social: 'Общество', health: 'Здоровье', travel: 'Путешествия',
              legacy: 'Наследие', culture: 'Культура', civic: 'Общество', business: 'Бизнес',
              personal: 'Личное', mastery: 'Мастерство', lifestyle: 'Образ жизни',
            };
            const catLbl = g.category_label || (ru ? (catRu[String(g.category || '').toLowerCase()] || humanizeEnum(g.category)) : humanizeEnum(g.category));
            return `<div class="trophy-card ach-ring-card ${g.completed ? 'unlocked' : ''}">
              ${buildProgressRingSVG(pct, g.completed)}
              <div class="ach-ring-copy">
                <div class="bold">${esc(g.title)}</div>
                <div class="muted small-note">${esc(catLbl)}${g.progress ? ` · ${esc(g.progress)}` : ''}</div>
                <div class="ach-ring-foot">
                  ${!g.completed
                    ? `<button class="cmd-btn ${g.selected ? 'active-toggle' : ''}" data-toggle-bucket="${esc(g.id)}" type="button">${g.selected ? esc(ru ? 'Отслеживается' : 'Tracking') : esc(ru ? 'Взять цель' : 'Track Goal')}</button>`
                    : `<span class="pill pos">${esc(ru ? 'Выполнено' : 'Done')}</span>`}
                </div>
              </div>
            </div>`;
          }).join('')}</div>
        </div>`;
      if (onApply) {
        el.querySelectorAll('[data-toggle-bucket]').forEach((btn) => btn.addEventListener('click', () => onApply('toggle_bucket_goal', { goal_id: btn.dataset.toggleBucket })));
      }
    } else {
      // 5C.3 Stage-Aware Pension & Retirement + FIRE Calculator CTA (PT-64 / UP-51)
      const meta = data.meta || {};
      const isPayoutPhase = age >= 55 || Boolean(meta.retired);
      const rows = (data.items || []).map((a) => `<tr><td class="bold">${esc(a.label)}</td><td>${esc(resolveCountryName(a.country))}</td><td class="num pos">${esc(formatMoney(a.balance))}</td><td class="num">${esc(a.ytd_text || '')}</td><td>${Number(a.withdraw_25_amount || 0) > 0 && age >= 18 ? `<button class="cmd-btn" data-ret-wd-iso="${esc(a.country)}" data-ret-wd-amt="${esc(String(a.withdraw_25_amount))}" type="button">${esc(ru ? 'Снять 25%' : 'Withdraw 25%')} · ${esc(a.withdraw_25_text || '')}</button>` : '—'}</td></tr>`).join('');
      const multiP = (views.multi_country_pensions && views.multi_country_pensions.items) || [];
      const multiRows = multiP.map((mp) => `<tr><td class="bold">${esc(resolveCountryName(mp.iso3))}</td><td class="num">${mp.months}/${mp.vest_months} ${esc(ru ? 'мес.' : 'm')}</td><td>${mp.totalized ? `<span class="pill pos">${esc(ru ? 'Суммировано' : 'Totalized')}</span>` : '—'}</td><td>${mp.vested ? `<span class="pill pos">${esc(ru ? 'Заслужена' : 'Vested')}</span>` : `<span class="muted">${esc(ru ? 'Накопление' : 'Accruing')}</span>`}</td><td class="num">${esc(mp.est_monthly_display || '—')}</td></tr>`).join('');
      el.innerHTML = `<div class="card">
        <div class="section-header-row">
          <div class="kv-lbl-with-tip">
            <strong class="card-title">${esc(isPayoutPhase ? (ru ? 'Выход на пенсию и выплаты' : 'Retirement Transition & Payout Phase') : (ru ? 'Накопление пенсионного капитала' : 'Pension Accumulation Phase'))}</strong>
            ${infoPopover({
              label: ru ? 'Пенсионная система' : 'State & Private Pensions',
              what: ru ? 'Объединяет государственный стаж по странам (с учётом договоров) и личные налоговые пенсионные счета.' : 'Combines sovereign pension credits (including bilateral totalization treaties) with private tax-advantaged wrappers.',
              formula: ru ? 'Зависит от накопленных месяцев стажа, среднего дохода и баланса пенсионных счетов.' : 'Calculated from credited tenure months, career earnings, and tax-advantaged wrapper balances.',
              improve: ru ? 'Регулярные взносы в фазе накопления повышают коэффициент замещения дохода на пенсии.' : 'Consistent contributions during accumulation raise your projected retirement income replacement rate.',
            })}
          </div>
          <div class="action-row">
            <button id="btn-open-fire-calc" class="cmd-btn" type="button">${icon('trending-up', 'ico-xs')} ${esc(ru ? 'Калькулятор FIRE' : 'FIRE Calculator')}</button>
            <span class="pill ${isPayoutPhase ? 'pos' : 'pill-accent'}">${esc(isPayoutPhase ? (ru ? 'Фаза выплат · 55+' : 'Payout Phase · 55+') : (ru ? 'Фаза накопления' : 'Accumulation Phase'))}</span>
          </div>
        </div>
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пенсионный возраст' : 'Statutory Retire Age')}</div><div class="kpi-val">${meta.stat_retire_age || 65}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Накопленный стаж' : 'Credited Tenure')}</div><div class="kpi-val">${esc(formatMonths(meta.contrib_months || 0, state.lang))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Прогноз госпенсии' : 'Projected State Pension')}</div><div class="kpi-val pos">${esc(formatMoney(meta.projected_pension))}</div></div>
        </div>
        ${meta.has_wrapper && age >= 18 ? `<div class="action-row">
          ${Number(meta.quick_10_amount || 0) > 0 ? `<button class="cmd-btn cmd-primary" data-ret-contrib="${esc(String(meta.quick_10_amount))}" type="button">${esc(ru ? 'Внести' : 'Contribute')} ${esc(meta.quick_10_text || '')}</button>` : ''}
          ${Number(meta.quick_max_amount || 0) > 0 ? `<button class="cmd-btn" data-ret-contrib="${esc(String(meta.quick_max_amount))}" type="button">${esc(ru ? 'Макс. взнос' : 'Contribute Max')} ${esc(meta.quick_max_text || '')}</button>` : ''}
          <span class="muted small-note">${esc(meta.wrapper_name || '')}${meta.remaining_cap_text ? ` · ${esc(ru ? 'Лимит' : 'Cap left')}: ${esc(meta.remaining_cap_text)}` : ''}</span>
        </div>` : ''}
        ${rows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Пенсионный счёт' : 'Wrapper')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Баланс' : 'Balance')}</th><th class="num">${esc(ru ? 'С начала года' : 'YTD')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${rows}</tbody></table></div>` : emptyState({
          iconId: 'i-wallet',
          title: ru ? 'Пенсионных счетов пока нет' : 'No Active Retirement Wrappers',
          description: ru ? 'Личные налоговые пенсионные счета открываются после начала официальной карьеры.' : 'Tax-advantaged retirement accounts become available once you earn formal income.',
        })}
      </div>
      <div class="card">
        <div class="section-title">${esc(ru ? 'Международный пенсионный стаж и суммирование' : 'Multi-Country Pension Contributions & Bilateral Totalization')}</div>
        ${multiRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Месяцы' : 'Months')}</th><th>${esc(ru ? 'Договор' : 'Treaty')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th class="num">${esc(ru ? 'Оценка / мес.' : 'Est. / mo')}</th></tr></thead><tbody>${multiRows}</tbody></table></div>` : emptyState({
          iconId: 'i-globe',
          title: ru ? 'Пенсионный стаж ещё не накоплен' : 'No Sovereign Pension Credits Yet',
          description: ru ? 'Стаж начисляется автоматически за месяцы официальной занятости.' : 'Sovereign pension credits accrue automatically during formal employment.',
        })}
      </div>`;
      const fireBtn = el.querySelector('#btn-open-fire-calc');
      if (fireBtn) {
        fireBtn.addEventListener('click', () => {
          if (extraHandlers && typeof extraHandlers.onOpenFireModal === 'function') extraHandlers.onOpenFireModal();
          else openFIRECalculatorModal(views.planner_fire);
        });
      }
      if (onApply) {
        el.querySelectorAll('[data-ret-contrib]').forEach((btn) => btn.addEventListener('click', () => onApply('contribute_retirement', { amount: Number(btn.dataset.retContrib) })));
        el.querySelectorAll('[data-ret-wd-iso]').forEach((btn) => btn.addEventListener('click', () => onApply('withdraw_retirement', { country_iso3: btn.dataset.retWdIso, amount: Number(btn.dataset.retWdAmt) })));
      }
    }
  }
}

export function renderDeathModal(summary, reflection, onHeir, onNewLife, onEvolvedWorld) {
  if (typeof reflection === 'function') {
    onEvolvedWorld = onNewLife;
    onNewLife = onHeir;
    onHeir = reflection;
    reflection = null;
  }
  const body = $('death-summary-body');
  const foot = $('death-modal-foot');
  if (!body) return;
  const ru = state.lang === 'ru';
  const meta = (summary && summary.meta) || {};
  const ov = (state.bundle && state.bundle.overview) || {};
  const heirs = (summary && summary.items) || [];
  const eligibleHeirs = heirs.filter((h) => h.eligible);
  const cardSVG = buildShareableLifeCardSVG(summary, ov, state.lang);
  const heirBtns = eligibleHeirs.map((h, idx) =>
    `<button class="cmd-btn${idx === 0 ? ' cmd-primary' : ''}" data-heir-id="${esc(h.entity_id)}" type="button">${esc(ru ? 'Продолжить за' : 'Continue as')} ${esc(h.name)} · ${esc(h.relation)} · ${esc(formatAge(h.age_years, state.lang))}</button>`
  ).join('');
  const refMeta = (reflection && reflection.meta) || {};
  const refItems = (reflection && reflection.items) || [];
  const refAlbum = Array.isArray(refMeta.album) ? refMeta.album : [];
  const unachieved = Array.isArray(refMeta.unachieved_dreams) ? refMeta.unachieved_dreams : [];
  const estranged = Array.isArray(refMeta.estranged_kin) ? refMeta.estranged_kin : [];
  const farewells = Array.isArray(refMeta.farewells) ? refMeta.farewells : [];
  const trivia = Array.isArray(refMeta.quirky_trivia) ? refMeta.quirky_trivia : [];
  const helplines = Array.isArray(refMeta.crisis_helplines) ? refMeta.crisis_helplines : [];
  const cohortPeers = Array.isArray(refMeta.cohort_peers) ? refMeta.cohort_peers : [];
  const ngos = Array.isArray(refMeta.humanitarian_ngos) ? refMeta.humanitarian_ngos : [];
  let reflectionHTML = '';
  const isNumericCell = (val) => /^[+\-−]?\d[\d.,\s/%a-zA-Zа-яА-ЯёЁ]*$/.test(String(val || '').trim()) && /\d/.test(String(val || '')) && !/[а-яА-ЯёЁa-zA-Z]{4,}/.test(String(val || ''));
  if (refItems.length > 0 || farewells.length > 0) {
    const refRows = refItems.map((m) => `<tr>
      <td class="bold">${esc(m.label)}</td>
      <td class="${isNumericCell(m.actor_value) ? 'num' : ''}">${esc(m.actor_value)}</td>
      <td class="${isNumericCell(m.benchmark_text) ? 'num' : ''}">${esc(m.benchmark_text)}</td>
      <td class="${isNumericCell(m.delta_text) ? 'num ' : ''}accent">${esc(m.delta_text)}</td>
      <td class="muted">${esc(m.source_note)}</td>
    </tr>`).join('');
    const albumChips = refAlbum.slice(0, 8).map((a) => `<span class="pill${a.echoed ? ' pos' : ''}">${esc(a.title)} · ${esc(formatAge(a.age_years, state.lang))}${a.detail ? ' · ' + esc(a.detail) : ''}</span>`).join(' ');
    const peersHTML = cohortPeers.length
      ? `<div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Сверстники по миру' : 'Global Cohort Peers')}</div>
          ${cohortPeers.map((p) => {
            const pCountry = p.country_iso3 ? localizeCountryISO(p.country_iso3, '', state.lang) : '';
            return `<div class="small-note"><strong>${esc(p.name)}</strong>${pCountry ? ` · <span class="muted">${esc(pCountry)}</span>` : ''} — ${esc(p.summary_text || '')}</div>`;
          }).join('')}
        </div>`
      : '';
    const ngosHTML = ngos.length
      ? `<div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Мир этой жизни · офлайн-справочник' : 'The World This Life Met · Offline Directory')}</div>
          ${ngos.map((n) => `<div class="muted small-note"><strong>${esc(n.name)}</strong> · ${esc(n.domain_hint)} — ${esc(n.focus_text || '')}</div>`).join('')}
        </div>`
      : '';
    const epilogueHTML = `
      <div class="form-stack divider-top">
        ${refMeta.custom_epitaph ? `<div class="sub-card small-note"><em>“${esc(refMeta.custom_epitaph)}”</em></div>` : ''}
        ${farewells.length ? `<div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Прощальные слова' : 'Farewells')}</div>
          ${farewells.map((f) => `<div class="small-note">${esc(f)}</div>`).join('')}
        </div>` : ''}
        ${unachieved.length ? `<div class="form-stack">
          <div class="section-title">${esc(ru ? 'Несбывшиеся мечты' : 'Unachieved Dreams')}</div>
          <div class="action-row">${unachieved.map((u) => `<span class="pill pill-subtle">${esc(u)}</span>`).join('')}</div>
        </div>` : ''}
        ${estranged.length ? `<div class="sub-card small-note warn"><strong>${esc(ru ? 'Отчуждённые близкие' : 'Estranged Kin')}:</strong> ${estranged.map((k) => esc(k)).join(' · ')}</div>` : ''}
        ${trivia.length ? `<div class="kpi-strip">${trivia.map((q) => `<div class="kpi-box"><div class="kpi-lbl">${esc(q.label)}</div><div class="kpi-val">${esc(q.value)}</div></div>`).join('')}</div>` : ''}
        ${peersHTML}
        ${ngosHTML}
        <div class="action-row divider-top">
          <button id="btn-copy-ai-prompt" class="cmd-btn" type="button">${esc(ru ? 'Копировать промпт для внешнего ИИ' : 'Copy Prompt for External AI')}</button>
          <button id="btn-copy-plain-summary" class="cmd-btn" type="button">${esc(ru ? 'Копировать сводку текстом' : 'Copy Plain-Text Life Summary')}</button>
        </div>
        ${helplines.length ? `<div class="muted small-note divider-top">${esc(ru ? 'Кризисная поддержка · офлайн: ' : 'Crisis Support · Offline: ')}${helplines.map((h) => `${esc(h.name)} · ${esc(h.phone)} · ${esc(h.url)}`).join(' · ')}</div>` : ''}
      </div>`;
    reflectionHTML = `
      <div class="card form-stack" id="death-reflection-panel">
        <div class="section-title">${esc(ru ? 'Офлайн-рефлексия и эпилог' : 'Offline Birth-Cohort Reflection & Death Epilogue')}</div>
        <div class="muted small-note">${esc(refMeta.summary_note || '')}</div>
        ${refRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th>${esc(ru ? 'Итог' : 'Life')}</th><th>${esc(ru ? 'Ориентир' : 'Cohort')}</th><th>Δ</th><th>${esc(ru ? 'Источник' : 'Source')}</th></tr></thead><tbody>${refRows}</tbody></table></div>` : ''}
        ${albumChips ? `<div class="action-row">${albumChips}</div>` : ''}
        ${epilogueHTML}
        <div class="muted small-note">${esc(refMeta.offline_privacy_footnote || '')}</div>
      </div>`;
  }
  const deathFootHTML = `
    <label class="field-label-inline" for="death-pet-custody"><span>${esc(ru ? 'Питомцы' : 'Pet Custody')}</span>
      <select id="death-pet-custody" class="compact-select">
        <option value="transfer_to_heir">${esc(ru ? 'Наследнику' : 'Transfer to Heir')}</option>
        <option value="rehome_shelter">${esc(ru ? 'В приют' : 'Rehome / Shelter')}</option>
        <option value="keep_with_retiree">${esc(ru ? 'Оставить в семье' : 'Keep with Retiree')}</option>
      </select>
    </label>
    <div class="footer-btn-group">
      <button id="btn-death-newlife" class="cmd-btn" type="button">${esc(ru ? 'Начать новую жизнь' : 'Start New Life')}</button>
      <button id="btn-death-evolved-world" class="cmd-btn${eligibleHeirs.length ? '' : ' cmd-primary'}" type="button">${esc(ru ? 'Новая жизнь в развившемся мире' : 'Start New Life in Evolved World')}</button>
      ${heirBtns}
    </div>`;
  body.innerHTML = `
    <div class="form-stack">
      <div class="life-card-preview">${cardSVG}</div>
      <div class="action-row">
        <button id="btn-lifecard-svg" class="cmd-btn" type="button">${esc(ru ? 'Скачать векторную карточку' : 'Download Vector Card')}</button>
        <button id="btn-lifecard-png" class="cmd-btn" type="button">${esc(ru ? 'Скачать карточку PNG' : 'Download Life Card PNG')}</button>
        <button id="btn-death-pdf-album" class="cmd-btn" type="button">${esc(ru ? 'Печатный альбом PDF' : 'Printable Life Album PDF')}</button>
      </div>
      ${reflectionHTML}
      ${!eligibleHeirs.length ? `<div class="muted small-note">${esc(ru ? 'Подходящих наследников для продолжения нет.' : 'No eligible heirs for succession.')}</div>` : ''}
      ${foot ? '' : `<div class="card form-stack">${deathFootHTML}</div>`}
    </div>`;
  if (foot) foot.innerHTML = deathFootHTML;
  const footScope = foot || body;
  const svgBtn = body.querySelector('#btn-lifecard-svg') || $('btn-lifecard-svg');
  if (svgBtn) {
    svgBtn.addEventListener('click', async () => {
      const fn = `birthseed_lifecard_${state.timelineId}.svg`;
      if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
        await globalThis.birthseedDesktop.saveTextFile(fn, cardSVG);
      } else {
        const blob = new Blob([cardSVG], { type: 'image/svg+xml' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = fn;
        a.click();
        URL.revokeObjectURL(url);
      }
    });
  }
  const pngBtn = body.querySelector('#btn-lifecard-png') || $('btn-lifecard-png');
  if (pngBtn) {
    pngBtn.addEventListener('click', () => {
      const blob = new Blob([cardSVG], { type: 'image/svg+xml;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const img = new Image();
      img.onload = () => {
        const canvas = document.createElement('canvas');
        canvas.width = 800;
        canvas.height = 420;
        const ctx = canvas.getContext('2d');
        if (ctx) ctx.drawImage(img, 0, 0);
        URL.revokeObjectURL(url);
        const a = document.createElement('a');
        a.href = canvas.toDataURL('image/png');
        a.download = `birthseed_lifecard_${state.timelineId}.png`;
        a.click();
      };
      img.src = url;
    });
  }
  footScope.querySelectorAll('[data-heir-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const petSel = $('death-pet-custody') || footScope.querySelector('select');
      const petCustody = (petSel && petSel.value) || 'transfer_to_heir';
      if (onHeir) onHeir(Number(btn.dataset.heirId), petCustody);
    });
  });
  const evolvedBtn = footScope.querySelector('#btn-death-evolved-world') || $('btn-death-evolved-world');
  if (evolvedBtn && onEvolvedWorld) evolvedBtn.addEventListener('click', onEvolvedWorld);
  const newBtn = footScope.querySelector('#btn-death-newlife') || $('btn-death-newlife');
  if (newBtn && onNewLife) newBtn.addEventListener('click', onNewLife);
  const aiBtn = $('btn-copy-ai-prompt');
  if (aiBtn) {
    aiBtn.addEventListener('click', () => {
      if (navigator.clipboard && refMeta.biography_prompt) navigator.clipboard.writeText(refMeta.biography_prompt).catch(() => {});
    });
  }
  const plainBtn = $('btn-copy-plain-summary');
  if (plainBtn) {
    plainBtn.addEventListener('click', () => {
      if (navigator.clipboard && refMeta.plain_text_summary) navigator.clipboard.writeText(refMeta.plain_text_summary).catch(() => {});
    });
  }
}
