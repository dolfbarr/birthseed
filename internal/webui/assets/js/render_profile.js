/* Profile & Identity, Split Health & Lifestyle, Mobility, Structured Relationships, Person Dossier & Family Tree */

import { $, state } from './state.js';
import { esc, formatMoney, formatAge, formatMonths, formatBlocks, renderSkeleton } from './format.js';
import { t, icon, humanizeEnum, infoTip, explainTypologyCode, localizeCountryISO } from './i18n_ui.js';
import { rpc } from './rpc.js';
import {
  infoPopover,
  confirmDialog,
  gatedActionButton,
  lockedAction,
  segmentedControl,
  emptyState,
  resolveText,
  ensureModalDialog,
  submitModalCommand,
  renderPreviewSummaryHTML,
} from './ui_kit.js';
import { buildFamilyTreeHTML, buildTypologyEmblemSVG } from './render_viz.js';

// Dynamic 10-Metric Custom Goal Definitions (100% aligned with Go modern.AllGoalMetricKinds)
const GOAL_METRIC_SPECS = [
  { id: 'savings_usd', en: 'Liquid Savings', ru: 'Сбережения', unitEn: 'USD', unitRu: 'USD', min: 100, max: 100000000, def: 10000, phEn: 'e.g. 10000', phRu: 'напр. 10000' },
  { id: 'net_worth_usd', en: 'Net Worth', ru: 'Чистый капитал', unitEn: 'USD', unitRu: 'USD', min: 1000, max: 1000000000, def: 100000, phEn: 'e.g. 100000', phRu: 'напр. 100000' },
  { id: 'education', en: 'Education Level', ru: 'Образование', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 80, phEn: '10–100', phRu: '10–100' },
  { id: 'health', en: 'Health Score', ru: 'Здоровье', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 90, phEn: '10–100', phRu: '10–100' },
  { id: 'reputation', en: 'Reputation', ru: 'Репутация', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 75, phEn: '10–100', phRu: '10–100' },
  { id: 'countries_visited', en: 'Countries Visited', ru: 'Посещённые страны', unitEn: 'countries', unitRu: 'стран', min: 1, max: 186, def: 10, phEn: '1–186', phRu: '1–186' },
  { id: 'books_read', en: 'Books Read', ru: 'Прочитано книг', unitEn: 'books', unitRu: 'книг', min: 1, max: 1000, def: 25, phEn: 'e.g. 25', phRu: 'напр. 25' },
  { id: 'hobby_skill', en: 'Top Hobby Mastery', ru: 'Мастерство хобби', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 70, phEn: '10–100', phRu: '10–100' },
  { id: 'whims_fulfilled', en: 'Wishes Fulfilled', ru: 'Исполненные желания', unitEn: 'wishes', unitRu: 'желаний', min: 1, max: 500, def: 10, phEn: 'e.g. 10', phRu: 'напр. 10' },
  { id: 'vow_months', en: 'Life Vow Streak', ru: 'Верность обету', unitEn: 'months', unitRu: 'мес.', min: 6, max: 600, def: 24, phEn: 'e.g. 24', phRu: 'напр. 24' },
];

const POPULAR_HOBBIES = [
  { id: 'running', en: 'Running', ru: 'Бег', minAge: 6 },
  { id: 'painting', en: 'Painting', ru: 'Живопись', minAge: 6 },
  { id: 'guitar', en: 'Guitar', ru: 'Гитара', minAge: 8 },
  { id: 'chess', en: 'Chess', ru: 'Шахматы', minAge: 6 },
  { id: 'cooking', en: 'Cooking', ru: 'Кулинария', minAge: 12 },
  { id: 'photography', en: 'Photography', ru: 'Фотография', minAge: 10 },
  { id: 'creative_writing', en: 'Creative Writing', ru: 'Писательство', minAge: 10 },
  { id: 'coding_oss', en: 'Open-Source Coding', ru: 'Программирование', minAge: 12 },
  { id: 'gardening', en: 'Gardening', ru: 'Садоводство', minAge: 12 },
  { id: 'cycling', en: 'Cycling', ru: 'Велоспорт', minAge: 6 },
  { id: 'swimming', en: 'Swimming', ru: 'Плавание', minAge: 6 },
  { id: 'piano', en: 'Piano', ru: 'Фортепиано', minAge: 6 },
  { id: 'yoga', en: 'Yoga', ru: 'Йога', minAge: 12 },
  { id: 'woodworking', en: 'Woodworking', ru: 'Столярное дело', minAge: 16 },
  { id: 'martial_arts', en: 'Martial Arts', ru: 'Единоборства', minAge: 8 },
];

const CANONICAL_RELIGIONS = [
  { id: 'catholic', en: 'Catholicism', ru: 'Католицизм' },
  { id: 'protestant', en: 'Protestantism', ru: 'Протестантизм' },
  { id: 'orthodox', en: 'Eastern Orthodoxy', ru: 'Православие' },
  { id: 'sunni_islam', en: 'Sunni Islam', ru: 'Суннитский ислам' },
  { id: 'shia_islam', en: 'Shia Islam', ru: 'Шиитский ислам' },
  { id: 'hindu', en: 'Hinduism', ru: 'Индуизм' },
  { id: 'buddhist', en: 'Buddhism', ru: 'Буддизм' },
  { id: 'jewish', en: 'Judaism', ru: 'Иудаизм' },
  { id: 'sikh', en: 'Sikhism', ru: 'Сикхизм' },
  { id: 'shinto_folk', en: 'Shinto & Folk Traditions', ru: 'Синтоизм и народные традиции' },
  { id: 'indigenous_traditional', en: 'Indigenous Traditions', ru: 'Традиционные верования' },
];

// Six strictly distinct semantic chart tokens (PT-38: verified unique across all 8 themes, zero hex literals)
const RHYTHM_SLOT_COLORS = [
  'var(--chart-1)',
  'var(--chart-2)',
  'var(--chart-3)',
  'var(--chart-4)',
  'var(--chart-5)',
  'var(--chart-6)',
];

const MEDICAL_SUB_SLOTS = new Set(['health_plan', 'concierge_medicine']);
const MEDICAL_SUB_RE = /health_plan|concierge_med|medical_ins|dental_ins|private_health/i;

export function isMedicalSubscription(item) {
  if (!item || typeof item !== 'object') return false;
  const slot = String(item.slot || '').toLowerCase().trim();
  if (slot) return MEDICAL_SUB_SLOTS.has(slot);
  const defId = String(item.def_id || item.id || '').toLowerCase().trim();
  if (defId && MEDICAL_SUB_RE.test(defId)) return true;
  const cat = String(item.category || '').toLowerCase().trim();
  if (cat === 'medical' || cat === 'health_insurance') return true;
  return false;
}

function getAvailabilityMap(extra = {}) {
  if (extra && extra.actionsAvailability) return extra.actionsAvailability;
  if (state.actionsAvailability) return state.actionsAvailability;
  if (state.actionsHubData) return state.actionsHubData;
  if (state.bundle && state.bundle.actions) return state.bundle.actions;
  return null;
}

function lookupHubEntry(cmd, availMap) {
  if (!cmd || !availMap) return null;
  if (availMap instanceof Map) return availMap.get(cmd) || null;
  if (Array.isArray(availMap)) {
    return availMap.find((it) => it && (it.cmd_type === cmd || it.id === cmd || it.key === cmd)) || null;
  }
  if (typeof availMap === 'object') {
    if (Array.isArray(availMap.items)) {
      return availMap.items.find((it) => it && (it.cmd_type === cmd || it.id === cmd || it.key === cmd)) || null;
    }
    return availMap[cmd] || null;
  }
  return null;
}

function isExplicitlyAvailable(cmd, availMap) {
  const entry = lookupHubEntry(cmd, availMap);
  if (!entry) return false;
  if (typeof entry === 'boolean') return entry;
  if (typeof entry === 'string') return entry === 'available' || entry === 'ready';
  return entry.available === true || entry.status === 'available' || entry.status === 'ready';
}

function canMountInteractiveDialog(id) {
  if (typeof document === 'undefined') return false;
  if (document.getElementById(id)) return true;
  return typeof globalThis.HTMLDialogElement !== 'undefined';
}

function ensureDialogHost(id, title, sizeClass = 'modal-narrow') {
  const dlg = ensureModalDialog(id, title, { sizeClass });
  if (!dlg || typeof dlg.showModal !== 'function') return null;
  const stem = id.replace(/^dlg-/, '');
  const body = (dlg.querySelector && (dlg.querySelector(`#${id}-body`) || dlg.querySelector(`#${stem}-modal-body`) || dlg.querySelector('.modal-body')))
    || document.getElementById(`${id}-body`)
    || document.getElementById(`${stem}-modal-body`)
    || dlg;
  const foot = (dlg.querySelector && (dlg.querySelector(`#${id}-foot`) || dlg.querySelector(`#${stem}-modal-foot`) || dlg.querySelector('.modal-foot')))
    || document.getElementById(`${id}-foot`)
    || document.getElementById(`${stem}-modal-foot`)
    || null;
  return { dlg, body, foot };
}

function normalizeRoutineScore(raw, fallback = 80) {
  const n = Number(raw);
  if (!Number.isFinite(n) || n <= 0) return fallback;
  if (n <= 1.0) {
    if (n >= 0.95) return 95;
    if (n >= 0.7) return 80;
    return 50;
  }
  if (n >= 90) return 95;
  if (n >= 65) return 80;
  return 50;
}

function routineTierLabels(sleepScore, dietScore, ru) {
  const sScore = normalizeRoutineScore(sleepScore, 80);
  const dScore = normalizeRoutineScore(dietScore, 80);
  const sleepLabel = sScore >= 90
    ? (ru ? 'Идеальный' : 'Optimal')
    : sScore >= 65
      ? (ru ? 'Хороший' : 'Healthy')
      : (ru ? 'Средний' : 'Moderate');
  const dietLabel = dScore >= 90
    ? (ru ? 'Строгий ЗОЖ' : 'Optimal Nutrition')
    : dScore >= 65
      ? (ru ? 'Сбалансированное' : 'Balanced')
      : (ru ? 'Обычное' : 'Standard');
  return { sScore, dScore, sleepLabel, dietLabel };
}

function traitTipHtml(label, ru) {
  const txt = resolveText(label, '');
  return infoPopover({
    label: txt,
    what: ru ? 'Личностная черта, влияющая на стресс, учёбу, отношения и случайные события.' : 'Personality trait shaping stress response, learning velocity, social warmth, and event outcomes.',
    formula: ru ? 'Активна постоянно и комбинируется с другими чертами и жизненным укладом.' : 'Applies continuously alongside innate attributes and lifestyle habits.',
    improve: ru ? 'Новые черты формируются через решения, обеты, хобби и длительный опыт.' : 'Earned traits develop organically through choices, vows, hobbies, and milestones.',
  });
}

function hobbyTipHtml(hb, ru) {
  const isObj = hb && typeof hb === 'object';
  const lbl = resolveText(isObj ? (hb.label || hb.name || humanizeEnum(hb.id)) : hb, '');
  const tier = isObj ? resolveText(hb.tier, ru ? 'базовый' : 'Casual') : (ru ? 'активно' : 'Active');
  const skill = isObj ? Math.round(Number(hb.skill || 0)) : 0;
  return infoPopover({
    label: lbl,
    what: ru ? `Увлечение (${tier} · мастерство ${skill}/100).` : `Active hobby (${tier} · mastery ${skill}/100).`,
    formula: ru ? 'Снижает стресс, даёт пассивное восстановление и открывает клубы, конкурсы и публикации.' : 'Eases monthly stress, builds mastery, and unlocks clubs, competitions, and published works.',
    improve: ru ? 'Повышайте уровень, посещайте клуб и участвуйте в соревнованиях в разделе «Образ жизни».' : 'Upgrade tier, attend hobby clubs, or enter competitions in the Lifestyle tab.',
  });
}

// Display-First Religion & Belief Modal (PT-36 · change_belief)
export function openBeliefModal(idMeta, onApply, lang = state.lang) {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-belief',
    ru ? 'Убеждения и религия' : 'Belief & Religion',
    'modal-narrow',
  );
  if (!host) return;
  const { dlg, body } = host;
  const curSummary = resolveText((idMeta && (idMeta.belief_summary || idMeta.religion_label)) || '', ru ? 'Не указано' : 'Not specified');
  const curRelId = String((idMeta && (idMeta.religion_id || idMeta.religion)) || '').toLowerCase().trim();
  const convertOptions = CANONICAL_RELIGIONS.filter((r) => String(r.id || '').toLowerCase() !== curRelId);

  body.innerHTML = `
    <div class="sub-card">
      <div class="kv-row">
        <span class="muted">${esc(t('prof.belief'))}</span>
        <span class="bold">${esc(curSummary)}</span>
      </div>
      <div class="muted small-note">${esc(ru
        ? 'Вы можете усилить практику, ослабить соблюдение, принять другую религию или полностью отказаться от религии и стать светским.'
        : 'Deepen your observance, step back, convert to another tradition, or leave religion to become secular.')}</div>
    </div>

    <div class="sub-card form-stack">
      <div class="section-title">${esc(ru ? 'Изменить глубину практики' : 'Adjust Observance')}</div>
      <div class="action-row">
        <button class="cmd-btn" data-belief-mode="deepen_practice" type="button">${esc(ru ? 'Углубить практику' : 'Deepen Practice')}</button>
        <button class="cmd-btn" data-belief-mode="step_back" type="button">${esc(ru ? 'Стать менее религиозным' : 'Step Back Practice')}</button>
        <button class="cmd-btn cmd-danger" data-belief-mode="disaffiliate" type="button">${esc(ru ? 'Отказаться от религии (светский)' : 'Leave Religion (Secular)')}</button>
      </div>
    </div>

    <div class="sub-card form-stack">
      <div class="section-title">${esc(ru ? 'Перейти в другую религию' : 'Convert to Another Religion')}</div>
      <label class="field-label" for="belief-target-sel"><span>${esc(ru ? 'Новая традиция' : 'Target Religion')}</span>
        <select id="belief-target-sel" class="select-input">
          ${convertOptions.map((r) => `<option value="${esc(r.id)}">${esc(ru ? r.ru : r.en)}</option>`).join('')}
        </select>
      </label>
      <div class="modal-btn-row modal-footer-inline">
        <button class="cmd-btn" data-close="dlg-belief" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-belief-convert" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Принять веру' : 'Convert')}</button>
      </div>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  body.querySelectorAll('[data-belief-mode]').forEach((b) => {
    b.addEventListener('click', async () => {
      const mode = b.dataset.beliefMode;
      if (mode === 'disaffiliate') {
        const ok = await confirmDialog({
          title: ru ? 'Отказаться от религии?' : 'Leave Religion & Disaffiliate?',
          message: ru ? 'Вы станете светским; в некоторых странах и семьях это может повлиять на отношения и общинные связи.' : 'You will become secular; in some families or countries this may affect community ties and relationships.',
          confirmLabel: ru ? 'Отказаться от веры' : 'Disaffiliate',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (!ok) return;
      }
      submitModalCommand(dlg, onApply, 'change_belief', { mode }, { submitBtn: b });
    });
  });
  const convBtn = body.querySelector('#btn-belief-convert');
  if (convBtn) {
    convBtn.addEventListener('click', () => {
      const target_religion = (body.querySelector('#belief-target-sel') || {}).value || 'catholic';
      submitModalCommand(dlg, onApply, 'change_belief', { mode: 'convert', target_religion }, { submitBtn: convBtn });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// Display-First Aspiration Reflection Modal (SYS-02 · 10 pairwise choices inside <dialog>)
export function openAspirationReflectionModal(typ, aspPairs, onSaveAspiration, lang = state.lang) {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-aspiration-reflection',
    ru ? 'Парная рефлексия «Жизнь, которой я хочу»' : '"The Life I Wish For" Reflection',
    '',
  );
  if (!host) return;
  const { dlg, body } = host;
  const pairs = Array.isArray(aspPairs) ? aspPairs : [];
  body.innerHTML = `
    <div class="muted small-note">${esc(ru
      ? 'Выберите более близкий полюс в каждой из 10 пар — ваш цветок желаний наложится поверх прожитой типологии.'
      : 'Choose the closer pole across 10 pairs to overlay your aspired flower on your lived typology.')}</div>
    <div class="bt-pairs-list" id="bt-pairs-form">
      ${pairs.map((p, idx) => {
        const prev = (typ && typ.aspiration && Array.isArray(typ.aspiration.choices) && typ.aspiration.choices[idx]) || 0;
        return `
          <div class="bt-pair-row">
            <div class="small-note bold">${idx + 1}. ${esc(resolveText(p.prompt, ''))}</div>
            <div class="bt-pair-btns">
              <label class="bt-opt"><input type="radio" name="bt_pair_${idx}" value="-1" ${prev === -1 ? 'checked' : ''}><span>${esc(resolveText(p.left_label, ''))}</span></label>
              <label class="bt-opt"><input type="radio" name="bt_pair_${idx}" value="1" ${prev === 1 ? 'checked' : ''}><span>${esc(resolveText(p.right_label, ''))}</span></label>
            </div>
          </div>`;
      }).join('')}
    </div>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="dlg-aspiration-reflection" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-bt-submit" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить и наложить цветок желаний' : 'Fit & Overlay Aspired Flower')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const btBtn = body.querySelector('#btn-bt-submit');
  if (btBtn) {
    btBtn.addEventListener('click', () => {
      const choices = [];
      for (let i = 0; i < Math.max(10, pairs.length); i++) {
        const sel = body.querySelector(`input[name="bt_pair_${i}"]:checked`);
        choices.push(sel ? Number(sel.value) : 0);
      }
      if (typeof onSaveAspiration === 'function') {
        const res = onSaveAspiration(choices.slice(0, 10));
        if (res && typeof res.then === 'function') {
          res.then((val) => { if (val !== false) dlg.close(); });
          return;
        }
        if (res === false) return;
      }
      dlg.close();
    });
  }
  if (!dlg.open) dlg.showModal();
}

export function renderProfileIdentityView(wrap, idData, onApply, onOpenActions, extra = {}) {
  if (!wrap) return;
  if (!idData || !idData.meta) {
    wrap.innerHTML = renderSkeleton('profile');
    return;
  }
  const m = idData.meta || {};
  const typ = extra.typology || null;
  const aspPairs = (extra.aspiration_pairs && extra.aspiration_pairs.pairs) || [];
  const ru = (extra.lang || state.lang) === 'ru';
  const darkMode = extra.darkMode !== false;
  const availMap = getAvailabilityMap(extra);
  const law = m.host_law || {};
  const innate = m.innate || {};
  const langs = (idData.items || []).filter((i) => i.kind === 'language');
  const traits = Array.isArray(m.traits) ? m.traits : [];
  const earned = Array.isArray(m.earned_traits) ? m.earned_traits : [];
  const congenital = Array.isArray(m.congenital_traits) ? m.congenital_traits : [];
  const hobbies = Array.isArray(m.hobbies) ? m.hobbies : [];
  const passports = Array.isArray(m.passports) ? m.passports : [];

  const age = Number(m.age_years ?? extra.ageYears ?? 0);
  const showAdultIdentity = m.show_adult_identity !== undefined ? Boolean(m.show_adult_identity) : age >= 13;
  const canEditIdentity = m.can_edit_identity !== undefined ? Boolean(m.can_edit_identity) : age >= 13;
  const canChangeBelief = age >= 16;
  const birthRegistered = m.birth_registered !== false;
  const canRegisterBirth = !birthRegistered && (age >= 14 || Boolean(m.can_register_birth));

  const statBar = (lbl, val, cap, tipDesc) => {
    const v = Math.max(0, Math.round(Number(val || 0)));
    const scaleMax = v > 20 ? 100 : 20;
    const pct = Math.max(0, Math.min(100, (v / scaleMax) * 100));
    const capNum = cap ? Math.max(0, Math.min(100, Math.round(Number(cap)))) : 0;
    return `
      <div class="stat-bar-row">
        <div class="kv-row">
          <span class="kv-lbl-with-tip"><span>${esc(lbl)}</span>${infoPopover({ label: lbl, what: tipDesc })}</span>
          <span class="num bold">${v}/${scaleMax}${capNum ? `<span class="meta-inline">${esc(t('prof.cap'))} ${capNum}</span>` : ''}</span>
        </div>
        <div class="bar-track bar-track-cap"><div class="bar-fill accent" style="width:${pct.toFixed(1)}%"></div></div>
      </div>`;
  };

  const childActs = ['sports', 'olympiad', 'arts', 'coding', 'volunteer'];
  const retPursuits = ['board_advisory', 'mentoring', 'civic_volunteering', 'memoir_craft', 'active_wellness'];
  const typExplain = typ ? explainTypologyCode(typ.archetype_code, extra.lang || state.lang) : '';

  const beliefBtnHTML = canChangeBelief
    ? gatedActionButton({
        cmd: 'change_belief',
        label: ru ? 'Сменить убеждения / религию' : 'Change Belief / Religion',
        availabilityMap: availMap,
        id: 'btn-open-belief-modal',
        attrs: 'data-open-belief="1"',
        compact: true,
      })
    : '';

  const regBirthBtnHTML = canRegisterBirth
    ? `<button class="cmd-btn" data-prof-open="register_birth" type="button">${esc(t('prof.register_birth'))}</button>`
    : '';

  wrap.innerHTML = `
    <div class="card-grid-2">
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.identity'))}</strong>
          ${canEditIdentity ? `<button class="cmd-btn" data-prof-open="transition_step" type="button">${esc(t('prof.edit_identity'))}</button>` : ''}
        </div>
        <div class="kv-grid-2">
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.bio_sex'))}</span><span class="bold">${esc(resolveText(m.bio_sex_label || humanizeEnum(m.bio_sex_id), '—'))}</span></div>
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.gender'))}</span><span class="bold">${esc(resolveText(m.gender_label || humanizeEnum(m.gender_id), '—'))}</span></div>
          ${showAdultIdentity ? `<div class="kv-block"><span class="kpi-lbl">${esc(t('prof.orientation'))}</span><span class="pill pill-accent">${esc(resolveText(m.orientation_label || humanizeEnum(m.orientation_id), '—'))}</span></div>` : ''}
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.pronouns'))}</span><span>${esc(resolveText(m.pronoun_policy_label || humanizeEnum(m.pronoun_policy), '—'))}</span></div>
        </div>
        ${(() => {
          if (!showAdultIdentity || !law.summary_chip) return '';
          const legalCrit = Boolean(law.discreet_recommended || (law.public_expr_restricted && law.can_discreet_toggle));
          const legalTone = legalCrit ? 'pill-crit' : (law.public_expr_restricted ? '' : 'pos');
          return `<div class="pill pill-wrap ${legalTone} legal-pill">${esc(t('prof.legal'))}: ${esc(resolveText(law.summary_chip, ''))}</div>`;
        })()}
        <div class="kv-row divider-top"><span class="muted">${esc(t('prof.heritage'))}</span><span>${esc(resolveText(m.heritage_inline || m.nationality, '—'))}</span></div>
        <div class="kv-row" id="profile-belief-row">
          <span class="muted">${esc(t('prof.belief'))}</span>
          <span class="bold">${esc(resolveText(m.belief_summary || m.religion_label, '—'))}</span>
        </div>
        ${beliefBtnHTML ? `<div class="action-row">${beliefBtnHTML}</div>` : ''}
        ${m.church_tax_notice ? `
          <div class="kv-row"><span class="warn small-note">${esc(resolveText(m.church_tax_notice, ''))}</span>
          ${m.can_church_tax_opt_out && age >= 16 ? `<button class="cmd-btn" data-prof-act="opt_out_church_tax" type="button">${esc(t('prof.opt_out_church'))}</button>` : ''}</div>` : ''}
      </div>

      <div class="card">
        <div class="section-title">${esc(t('prof.innate'))}</div>
        ${statBar(t('prof.intellect'), innate.intellect, innate.edu_soft_cap, ru ? 'Ускоряет обучение, поступление в вуз и сложные профессии.' : 'Governs study speed, university admissions, and analytical career ceiling.')}
        ${statBar(t('prof.physique'), innate.physique, 0, ru ? 'Поддерживает здоровье, выносливость и спортивные успехи.' : 'Supports vitality, physical endurance, and athletic performance.')}
        ${statBar(t('prof.charisma'), innate.charisma, innate.social_soft_cap, ru ? 'Улучшает переговоры, социальные связи и политический успех.' : 'Boosts interviews, salary negotiations, relationships, and leadership.')}
        ${statBar(t('prof.willpower'), innate.willpower, 0, ru ? 'Повышает устойчивость к стрессу, привычкам и выгоранию.' : 'Strengthens stress buffer, habit recovery, and vow discipline.')}
        ${statBar(t('prof.luck'), innate.luck, 0, ru ? 'Влияет на редкие удачные события и неожиданные шансы.' : 'Subtly improves serendipitous opportunities and rare windfalls.')}
        ${congenital.length ? `<div class="chip-row divider-top">${congenital.map((c) => `<span class="pill">${esc(resolveText(c, ''))}</span>`).join('')}</div>` : ''}
      </div>

      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.passports'))}</strong>
          <div class="action-row">
            ${regBirthBtnHTML}
            ${age >= 6 ? `<button class="cmd-btn" data-prof-open="take_language_course" type="button">${esc(t('prof.study_lang'))}</button>` : ''}
          </div>
        </div>
        <div class="kv-row"><span class="muted">${esc(t('prof.passports_lbl'))}</span><span class="bold">${esc(passports.map((p) => localizeCountryISO(p, String(p), state.lang)).join(', ') || resolveText(m.nationality, '—'))}</span></div>
        <div class="kv-row"><span class="muted">${esc(t('prof.tax_residency'))}</span><span>${esc(m.tax_residency_iso3 ? localizeCountryISO(m.tax_residency_iso3, m.tax_residency_iso3, state.lang) : resolveText(m.residence_country, '—'))}${m.tax_regime_text ? ` · ${esc(resolveText(m.tax_regime_text, ''))}` : ''}</span></div>
        <div class="chip-row divider-top">
          ${langs.map((lg) => `<span class="pill ${lg.is_native ? 'pos' : lg.is_active ? 'pill-accent' : ''}">${esc(resolveText(lg.name, ''))}${lg.cefr ? `&nbsp;<strong>${esc(lg.cefr)}</strong>` : ''}</span>`).join('') || '<span class="muted">—</span>'}
        </div>
      </div>

      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.traits'))}</strong>
          ${age >= 18 ? `<button class="cmd-btn cmd-ghost" data-jump-lifestyle="1" type="button">${esc(ru ? 'Изменить уклад' : 'Edit Lifestyle')}</button>` : ''}
        </div>
        <div class="kv-row">
          <span class="muted">${esc(t('prof.lifestyle_lbl'))}</span>
          <span class="footer-btn-group">
            <span class="bold">${esc(resolveText(m.lifestyle_label || humanizeEnum(m.lifestyle_tier), '—'))}</span>
            ${age >= 18 ? `<button class="link-btn" data-jump-lifestyle="1" type="button">${esc(ru ? 'Сменить' : 'Change')}</button>` : ''}
          </span>
        </div>
        <div class="chip-row">
          ${[...traits, ...earned].map((tr) => {
            const trTxt = resolveText(tr, '');
            return trTxt ? `<span class="trait-tip-chip"><span class="pill">${esc(trTxt)}</span>${traitTipHtml(trTxt, ru)}</span>` : '';
          }).join('') || `<span class="muted small-note">${esc(t('prof.no_traits'))}</span>`}
        </div>
        <div class="divider-top">
          <div class="kpi-lbl">${esc(t('prof.hobbies_lbl'))}</div>
          ${hobbies.map((hb) => {
            const hbObj = hb && typeof hb === 'object';
            const hbLbl = resolveText(hbObj ? (hb.label || hb.name || humanizeEnum(hb.id)) : hb, '');
            const hbTier = hbObj && hb.tier ? resolveText(hb.tier, '') : '';
            const hbSkill = hbObj && hb.skill !== undefined ? Math.round(Number(hb.skill || 0)) : null;
            const metaTxt = [hbTier, hbSkill !== null ? `${hbSkill}` : ''].filter(Boolean).join(' · ');
            return `<div class="kv-row"><span class="kv-lbl-with-tip"><span>${esc(hbLbl)}</span>${hobbyTipHtml(hb, ru)}</span><span class="muted">${esc(metaTxt || (ru ? 'Активно' : 'Active'))}</span></div>`;
          }).join('') || `<div class="muted small-note">${esc(t('prof.no_hobbies'))}</div>`}
        </div>
      </div>
    </div>

    ${typ ? `
      <div class="card" id="typology-compass-card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Поведенческая типология и эмблема' : 'Behavioral Typology & Botanical Emblem')}</strong>
          <span class="footer-btn-group">
            <span class="pill pill-accent typo-code-badge" title="${esc(typExplain)}">${esc(resolveText(typ.archetype_code, ''))} · ${esc(resolveText(typ.archetype_name, ''))}</span>
            ${infoPopover({ label: resolveText(typ.archetype_name || typ.archetype_code, ''), what: typExplain || resolveText(typ.archetype_desc, '') })}
          </span>
        </div>
        ${typExplain ? `<div class="muted small-note">${esc(typExplain)}</div>` : ''}
        <div class="typology-layout">
          <div class="emblem-box">
            ${buildTypologyEmblemSVG(typ.axes, typ.aspiration ? typ.aspiration.axes : null, darkMode)}
            <div class="muted small-note u-center">${esc(typ.aspiration ? (ru ? 'Сплошной: прожитое · Пунктир: желаемое' : 'Solid: Lived · Dashed: Aspired') : resolveText(typ.archetype_code, ''))}</div>
          </div>
          <div class="typology-axes-col">
            <div class="small-note">${esc(resolveText(typ.archetype_desc, ''))}</div>
            ${(typ.axis_rows || []).map((ax) => {
              const v = Number(ax.value || 0);
              const pct = Math.max(0, Math.min(100, Math.round((v + 100) / 2)));
              return `
                <div class="axis-bar-block">
                  <div class="kv-row">
                    <span><strong>${esc(resolveText(ax.name, ''))}</strong><span class="meta-inline">${esc(resolveText(ax.neg_label, ''))} ↔ ${esc(resolveText(ax.pos_label, ''))}</span></span>
                    <span class="num bold">${v >= 0 ? '+' : ''}${v} <span class="pill">${esc(resolveText(ax.pole_code, ''))}</span></span>
                  </div>
                  <div class="axis-track"><div class="axis-center"></div><div class="axis-dot" style="left:${pct}%"></div></div>
                </div>`;
            }).join('')}
            ${typ.aspiration ? `<div class="sub-card divider-top">
              <div class="kv-row"><strong>${esc(ru ? 'Жизнь, которой я хочу' : 'The Life I Wish For')}</strong><span class="pill pos typo-code-badge" title="${esc(explainTypologyCode(typ.aspiration.archetype_code, extra.lang || state.lang))}">${esc(resolveText(typ.aspiration.archetype_code, ''))} · ${esc(resolveText(typ.aspiration.archetype_name, ''))}</span></div>
              <div class="small-note">${esc(resolveText(typ.aspiration.delta_narrative, ''))}</div>
            </div>` : ''}
          </div>
        </div>
        ${aspPairs.length ? (age >= 13 ? `
          <div class="kv-row divider-top" id="bt-reflection-details">
            <span class="muted small-note">${esc(ru ? 'Парная рефлексия «Жизнь, которой я хочу» · 10 пар' : '"The Life I Wish For" Pairwise Reflection · 10 Pairs')}</span>
            <button id="btn-open-bt-reflection" class="cmd-btn" type="button">${esc(ru ? 'Пройти / обновить рефлексию' : 'Take / Update Reflection')}</button>
          </div>` : `<div class="muted small-note divider-top" id="bt-reflection-locked">${icon('lock', 'ico-xs')} ${esc(ru ? 'Парная рефлексия «Жизнь, которой я хочу» открывается с 13 лет.' : '"The Life I Wish For" aspiration reflection unlocks at age 13.')}</div>`) : ''}
      </div>` : ''}

    ${age >= 6 && age < 18 ? `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.child_act'))}</strong>
          <span class="pill pill-accent">${esc(resolveText(m.childhood_activity_label, ru ? 'Не выбрано' : 'None'))}</span>
        </div>
        <div class="action-row">
          ${childActs.map((a) => `<button class="cmd-btn ${m.childhood_activity_id === a ? 'active-toggle' : ''}" data-child-act="${a}" type="button">${esc(humanizeEnum(a))}</button>`).join('')}
        </div>
      </div>` : ''}

    ${(m.retired || age >= 65) ? `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.ret_pursuit'))}</strong>
          <span class="pill pill-accent">${esc(resolveText(m.retirement_pursuit_label, ru ? 'Не выбрано' : 'None'))}</span>
        </div>
        <div class="action-row">
          ${retPursuits.map((p) => `<button class="cmd-btn ${m.retirement_pursuit_id === p ? 'active-toggle' : ''}" data-ret-pursuit="${p}" type="button">${esc(humanizeEnum(p))}</button>`).join('')}
        </div>
      </div>` : ''}`;

  wrap.querySelectorAll('[data-prof-open]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.profOpen === 'transition_step' && typeof extra.onOpenIdentity === 'function') {
        extra.onOpenIdentity();
        return;
      }
      if (onOpenActions) onOpenActions(btn.dataset.profOpen);
    });
  });
  const beliefBtn = wrap.querySelector('[data-open-belief]');
  if (beliefBtn) {
    beliefBtn.addEventListener('click', () => openBeliefModal(m, onApply, extra.lang || state.lang));
  }
  const openBtBtn = wrap.querySelector('#btn-open-bt-reflection');
  if (openBtBtn) {
    openBtBtn.addEventListener('click', () => openAspirationReflectionModal(typ, aspPairs, extra.onSaveAspiration, extra.lang || state.lang));
  }
  wrap.querySelectorAll('[data-jump-lifestyle]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (typeof extra.onOpenLifestyle === 'function') extra.onOpenLifestyle();
    });
  });
  wrap.querySelectorAll('[data-prof-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.profAct === 'opt_out_church_tax' && onApply) {
        onApply('church_tax_opt_out', {});
      }
    });
  });
  wrap.querySelectorAll('[data-child-act]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('modern:cmd:set_childhood_activity', { activity: btn.dataset.childAct }));
  });
  wrap.querySelectorAll('[data-ret-pursuit]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('modern:cmd:set_retirement_pursuit', { pursuit: btn.dataset.retPursuit }));
  });
}

// Display-First Custom Goal Builder Modal (#dlg-custom-goal · UP-50 / UP-72 / V32-UI-05 / V32-UI-06)
export function openCustomGoalModal(onApply, lang = state.lang) {
  const dlg = $('dlg-custom-goal');
  const body = $('custom-goal-modal-body');
  const foot = $('custom-goal-modal-foot');
  const titleEl = $('dlg-custom-goal-title');
  if (!dlg || !body) return;
  const ru = lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const activeCcy = String((ov.cash_local && ov.cash_local.currency) || ov.currency || 'USD').toUpperCase();
  const unitForSpec = (s) => (s.id === 'savings_usd' || s.id === 'net_worth_usd'
    ? (ru ? `${activeCcy} (в экв. USD)` : `${activeCcy} (USD equiv.)`)
    : (ru ? s.unitRu : s.unitEn));
  const firstSpec = GOAL_METRIC_SPECS[0];
  if (titleEl) titleEl.textContent = ru ? 'Новая личная цель' : 'Add Custom Goal';
  const footBtnsHTML = `
      <button class="cmd-btn" data-close="dlg-custom-goal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-modal-goal-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить цель' : 'Save Goal')}</button>`;
  body.innerHTML = `
    <div id="custom-goal-error" class="modal-inline-error hidden" role="alert"></div>
    <label class="field-label" for="modal-goal-title"><span>${esc(ru ? 'Название цели' : 'Goal Name')}</span>
      <input id="modal-goal-title" class="text-input" type="text" maxlength="80" placeholder="${esc(ru ? 'Напр. Финансовая подушка…' : 'e.g. Reach €150,000 Net Worth…')}">
    </label>
    <label class="field-label" for="modal-goal-metric"><span>${esc(ru ? 'Показатель' : 'Metric')}</span>
      <select id="modal-goal-metric" class="select-input">
        ${GOAL_METRIC_SPECS.map((s) => `<option value="${esc(s.id)}">${esc(ru ? s.ru : s.en)}</option>`).join('')}
      </select>
    </label>
    <label class="field-label" for="modal-goal-target"><span id="modal-goal-target-lbl">${esc(ru ? `Целевое значение · ${unitForSpec(firstSpec)}` : `Target Value · ${unitForSpec(firstSpec)}`)}</span>
      <input id="modal-goal-target" class="text-input" type="number" min="${firstSpec.min}" max="${firstSpec.max}" value="${firstSpec.def}" placeholder="${esc(ru ? firstSpec.phRu : firstSpec.phEn)}">
    </label>
    ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${footBtnsHTML}</div>`}`;
  if (foot) foot.innerHTML = footBtnsHTML;
  const footScope = foot || body;

  footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const metricSel = body.querySelector('#modal-goal-metric');
  const targetInp = body.querySelector('#modal-goal-target');
  const targetLbl = body.querySelector('#modal-goal-target-lbl');
  if (metricSel && targetInp && targetLbl) {
    metricSel.addEventListener('change', () => {
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metricSel.value) || firstSpec;
      targetLbl.textContent = ru ? `Целевое значение · ${unitForSpec(spec)}` : `Target Value · ${unitForSpec(spec)}`;
      targetInp.min = String(spec.min);
      targetInp.max = String(spec.max);
      targetInp.value = String(spec.def);
      targetInp.placeholder = ru ? spec.phRu : spec.phEn;
    });
  }
  const saveBtn = footScope.querySelector('#btn-modal-goal-save');
  const errEl = body.querySelector('#custom-goal-error');
  if (saveBtn) {
    saveBtn.addEventListener('click', () => {
      const title = ((body.querySelector('#modal-goal-title') || {}).value || '').trim();
      const metric = (body.querySelector('#modal-goal-metric') || {}).value || 'savings_usd';
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metric) || firstSpec;
      const target = Number((body.querySelector('#modal-goal-target') || {}).value || spec.def);
      const finalTitle = title || (ru ? `${spec.ru}: ${target}` : `${spec.en}: ${target}`);
      submitModalCommand(dlg, onApply, 'add_custom_goal', { title: finalTitle, metric_kind: metric, target_value: Math.max(1, target) }, { errorEl: errEl, submitBtn: saveBtn });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// Display-First Sleep & Diet Routine Modal (PT-06 / PT-51: canonical 0..100 integer scores 50/80/95!)
export function openRoutineHabitsModal(idMeta, onApply, lang = state.lang) {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-routine-habits',
    ru ? 'Режим сна и питания' : 'Sleep & Diet Routine',
    'modal-narrow',
  );
  if (!host) return;
  const { dlg, body } = host;
  const curSleep = normalizeRoutineScore(idMeta && (idMeta.sleep_quality ?? (idMeta.routine_habits && idMeta.routine_habits.sleep_quality)), 80);
  const curDiet = normalizeRoutineScore(idMeta && (idMeta.diet_quality ?? (idMeta.routine_habits && idMeta.routine_habits.diet_quality)), 80);

  body.innerHTML = `
    <div id="routine-habits-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="muted small-note">${esc(ru
      ? 'Сон и питание снижают риск хронических болезней, замедляют биовозраст и ускоряют обучение и рост хобби (месячную нагрузку не увеличивают).'
      : 'Sleep and diet lower chronic disease risk, slow bio-age wear, and boost learning & hobby speed (zero monthly load penalty).')}</div>
    <label class="field-label" for="health-sleep-sel"><span>${esc(ru ? 'Сон' : 'Sleep Routine')}</span>
      <select id="health-sleep-sel" class="select-input">
        <option value="50" ${curSleep === 50 ? 'selected' : ''}>${esc(ru ? 'Средний (50/100)' : 'Moderate (50/100)')}</option>
        <option value="80" ${curSleep === 80 ? 'selected' : ''}>${esc(ru ? 'Хороший (80/100)' : 'Healthy (80/100)')}</option>
        <option value="95" ${curSleep === 95 ? 'selected' : ''}>${esc(ru ? 'Идеальный (95/100)' : 'Optimal (95/100)')}</option>
      </select>
    </label>
    <label class="field-label" for="health-diet-sel"><span>${esc(ru ? 'Питание' : 'Diet Routine')}</span>
      <select id="health-diet-sel" class="select-input">
        <option value="50" ${curDiet === 50 ? 'selected' : ''}>${esc(ru ? 'Обычное (50/100)' : 'Standard (50/100)')}</option>
        <option value="80" ${curDiet === 80 ? 'selected' : ''}>${esc(ru ? 'Сбалансированное (80/100)' : 'Balanced (80/100)')}</option>
        <option value="95" ${curDiet === 95 ? 'selected' : ''}>${esc(ru ? 'Строгий ЗОЖ (95/100)' : 'Optimal Nutrition (95/100)')}</option>
      </select>
    </label>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="dlg-routine-habits" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-save-routine-habits" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить режим' : 'Save Routine')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const saveBtn = body.querySelector('#btn-save-routine-habits');
  const errEl = body.querySelector('#routine-habits-error');
  if (saveBtn) {
    saveBtn.addEventListener('click', () => {
      const sleep_quality = normalizeRoutineScore((body.querySelector('#health-sleep-sel') || {}).value, 80);
      const diet_quality = normalizeRoutineScore((body.querySelector('#health-diet-sel') || {}).value, 80);
      submitModalCommand(dlg, onApply, 'update_routine_habits', { sleep_quality, diet_quality }, { errorEl: errEl, submitBtn: saveBtn });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// A. Dedicated Health & Clinical Care Panel (UP-66 / UP-57 / PT-06 / PT-07 / PT-40 / PT-51 / SYS-02 / SYS-03)
export function renderHealthView(wrap, idData, subsData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = (extra.lang || state.lang) === 'ru';
  if (!idData && !subsData) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const idMeta = (idData && idData.meta) || {};
  const ov = (state.bundle && state.bundle.overview) || {};
  const vs = (state.bundle && state.bundle.vital_status) || {};
  const availMap = getAvailabilityMap(extra);
  const age = Number(idMeta.age_years ?? extra.ageYears ?? ov.age_years ?? 0);
  const hp = Math.round(Number(ov.health ?? idMeta.health ?? 85));
  const bioAge = Number(vs.bio_age ?? idMeta.biological_age ?? age ?? 0);
  const bioDelta = Number(vs.bio_age_delta ?? vs.bio_age_offset ?? 0);
  const bioCls = bioDelta <= 0 ? 'pos' : bioDelta >= 4 ? 'neg' : 'warn';
  const habits = Array.isArray(idMeta.habits) ? idMeta.habits : [];
  const subs = (subsData && Array.isArray(subsData.items)) ? subsData.items : [];
  // PT-07 / SYS-03: Strict medical-only subscription filtering (zero housing/transit/tax-lawyer/gym leaks!)
  const activeMedicalPlans = subs.filter((s) => s.group === 'active' && isMedicalSubscription(s));
  const catMedicalPlans = subs.filter((s) => s.group === 'catalog' && isMedicalSubscription(s) && !s.owned);
  const hcRegime = resolveText((subsData && subsData.meta && subsData.meta.healthcare_regime) || '', ru ? 'Стандарт' : 'Standard');

  const hpStatusLabel = hp >= 80
    ? (ru ? 'Отличное' : 'Optimal')
    : hp >= 55
      ? (ru ? 'Стабильное' : 'Stable')
      : (ru ? 'Требует внимания' : 'Needs Care');

  const { sleepLabel, dietLabel } = routineTierLabels(
    idMeta.sleep_quality ?? (idMeta.routine_habits && idMeta.routine_habits.sleep_quality),
    idMeta.diet_quality ?? (idMeta.routine_habits && idMeta.routine_habits.diet_quality),
    ru,
  );

  // Live condition & state inference for deep zero-error gating (PT-06 / PT-40)
  const conditions = [
    ...(Array.isArray(idMeta.conditions) ? idMeta.conditions : []),
    ...(Array.isArray(vs.conditions) ? vs.conditions : []),
  ];
  const condStr = conditions.map((c) => resolveText(c && (c.id || c.kind || c.name || c), '').toLowerCase()).join(' ');
  const hasDisability = Boolean(
    (Array.isArray(idMeta.disabilities) && idMeta.disabilities.length > 0)
    || idMeta.has_disability
    || idMeta.disability_id
    || /autis|adhd|dyslex|deaf|blind|mobility|disab|neurodiv/.test(condStr)
    || isExplicitlyAvailable('request_accommodation', availMap),
  );
  const hasPsychCondition = Boolean(
    vs.chronic_burnout
    || idMeta.has_psych_condition
    || idMeta.psych_med_active
    || /depress|burnout|ptsd|anxiety|bipolar|panic/.test(condStr)
    || isExplicitlyAvailable('toggle_psych_med', availMap),
  );
  const canToggleHRT = Boolean(
    idMeta.can_toggle_hrt
    || idMeta.hrt_active
    || isExplicitlyAvailable('toggle_hrt', availMap),
  );
  const onSabbatical = Boolean(
    ov.on_sabbatical
    || idMeta.on_sabbatical
    || vs.on_sabbatical
    || isExplicitlyAvailable('end_sabbatical_early', availMap),
  );
  const hasToxicPeer = Boolean(
    idMeta.has_toxic_peer
    || ov.has_toxic_peer
    || isExplicitlyAvailable('distance_peer', availMap),
  );

  const psychMedActive = Boolean(idMeta.psych_med_active || ov.psych_med_active || vs.psych_med_active);
  const bioSex = String(idMeta.bio_sex_id || ov.biological_sex || '').toLowerCase();
  const heavySmoker = habits.some((h) => /smok/i.test(String((h && (h.kind || h.id)) || '')) && /depend|heavy|завис/i.test(String((h && (h.stage || h.stage_text)) || '')));
  const eligibleCancerPrograms = Array.isArray(idMeta.eligible_cancer_screenings)
    ? idMeta.eligible_cancer_screenings
    : (() => {
        const list = [];
        if (bioSex === 'female') {
          if (age >= 21 && age <= 65) list.push('cervical_pap');
          if (age >= 40 && age <= 74) list.push('mammography');
        }
        if (bioSex === 'male' && age >= 50 && age <= 72) list.push('psa');
        if (age >= 45 && age <= 75) list.push('colonoscopy');
        if (heavySmoker && age >= 50 && age <= 80) list.push('ldct');
        return list;
      })();
  const CANCER_SCREEN_LABELS = {
    cervical_pap: ru ? 'Онкоскрининг (ПАП-тест)' : 'Cervical Screening (Pap)',
    mammography: ru ? 'Маммография' : 'Mammography Screening',
    colonoscopy: ru ? 'Колоноскопия' : 'Colonoscopy Screening',
    psa: ru ? 'ПСА-скрининг' : 'PSA Prostate Screening',
    ldct: ru ? 'КТ-скрининг лёгких' : 'Lung LDCT Screening',
  };
  const cancerScreeningBtns = eligibleCancerPrograms.map((prog) => gatedActionButton({
    cmd: 'cancer_screening',
    label: CANCER_SCREEN_LABELS[prog] || (ru ? 'Онкоскрининг' : 'Cancer Screening'),
    availabilityMap: availMap,
    attrs: `data-cancer-screen="${esc(prog)}"`,
  }));

  // Wire EVERY clinical & mental-health action through ui_kit.gatedActionButton (PT-40)
  const clinicalButtons = [
    age >= 18 ? gatedActionButton({
      cmd: 'preventive_screening',
      label: ru ? 'Годовой чекап' : 'Annual Physical',
      availabilityMap: availMap,
      primary: true,
      attrs: 'data-health-cmd="preventive_screening"',
    }) : '',
    gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Диагностика симптомов' : 'Clinic Workup',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="symptom_workup"',
    }),
    gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Стоматолог' : 'Dental Checkup',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="dental_checkup"',
    }),
    gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Очки / зрение' : 'Vision / Glasses',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="glasses"',
    }),
    age >= 18 ? gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Лазерная коррекция' : 'LASIK Vision',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="lasik"',
    }) : '',
    ...cancerScreeningBtns,
    age >= 25 ? gatedActionButton({
      cmd: 'biotech_therapy',
      label: ru ? 'Биотех-терапия долголетия' : 'Biotech Longevity Therapy',
      availabilityMap: availMap,
      attrs: 'data-health-cmd="biotech_therapy"',
    }) : '',
    gatedActionButton({
      cmd: 'request_accommodation',
      label: ru ? 'Адаптация на работе / учёбе' : 'Request Accommodation',
      availabilityMap: availMap,
      status: hasDisability ? '' : 'blocked',
      attrs: 'data-health-cmd="request_accommodation"',
    }),
    gatedActionButton({
      cmd: 'toggle_psych_med',
      label: psychMedActive
        ? (ru ? 'Отменить психотропные препараты' : 'Pause Psych Meds')
        : (ru ? 'Начать психотерапевтические препараты' : 'Start Psych Meds'),
      availabilityMap: availMap,
      status: hasPsychCondition ? '' : 'blocked',
      attrs: `data-health-cmd="toggle_psych_med" data-psych-med-active="${psychMedActive ? '1' : '0'}"`,
    }),
    gatedActionButton({
      cmd: 'toggle_hrt',
      label: ru ? 'Гормональная терапия (HRT)' : 'Toggle HRT',
      availabilityMap: availMap,
      status: age >= 16 && canToggleHRT ? '' : 'blocked',
      attrs: 'data-health-cmd="toggle_hrt"',
    }),
    age >= 18 ? gatedActionButton({
      cmd: 'set_organ_donor_status',
      label: ru ? 'Донор органов: согласие' : 'Organ Donor: Opt In',
      availabilityMap: availMap,
      attrs: 'data-organ-donor="opt_in"',
    }) : '',
    age >= 65 ? gatedActionButton({
      cmd: 'elect_palliative_care',
      label: ru ? 'Паллиативная помощь' : 'Palliative Directive',
      availabilityMap: availMap,
      attrs: 'data-health-cmd="elect_palliative_care"',
    }) : '',
  ].filter(Boolean);

  const mentalButtons = [
    age >= 16 ? gatedActionButton({
      cmd: 'attend_therapy',
      label: ru ? 'Сеанс психотерапии' : 'Therapy Session',
      availabilityMap: availMap,
      primary: true,
      attrs: 'data-health-cmd="attend_therapy"',
    }) : '',
    age >= 18 ? gatedActionButton({
      cmd: 'take_vacation',
      label: ru ? 'Восстановительный отпуск' : 'Restorative Vacation',
      availabilityMap: availMap,
      attrs: 'data-health-cmd="take_vacation"',
    }) : '',
    gatedActionButton({
      cmd: 'end_sabbatical_early',
      label: ru ? 'Выйти из саббатикала' : 'End Sabbatical Early',
      availabilityMap: availMap,
      status: age >= 18 && onSabbatical ? '' : 'blocked',
      attrs: 'data-health-cmd="end_sabbatical_early"',
    }),
    gatedActionButton({
      cmd: 'distance_peer',
      label: ru ? 'Дистанцироваться от токсичного окружения' : 'Distance Toxic Peer',
      availabilityMap: availMap,
      status: age >= 12 && hasToxicPeer ? '' : 'blocked',
      attrs: 'data-health-cmd="distance_peer"',
    }),
  ].filter(Boolean);

  const insuranceBodyHTML = age < 18
    ? `<p class="muted small-note" id="health-insurance-minor-note">${esc(ru
        ? 'Покрывается семейной / государственной медициной до 18 лет.'
        : 'Covered under family or public healthcare until age 18.')}</p>`
    : `
      ${activeMedicalPlans.map((p) => `
        <div class="kv-row">
          <span class="bold">${esc(resolveText(p.name, ''))}</span>
          <span class="footer-btn-group">
            <span class="pill num">${esc(resolveText(p.upkeep, ''))}</span>
            <button class="cmd-btn" data-cancel-sub="${esc(p.entity_id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>
          </span>
        </div>`).join('') || emptyState({ iconId: 'i-stethoscope', title: ru ? 'Дополнительных частных планов нет' : 'No Active Private Health Plans', description: ru ? 'Оформите дополнительную медицинскую страховку ниже при необходимости.' : 'Enroll in supplemental medical coverage below if needed.' })}
      ${catMedicalPlans.slice(0, 5).map((p) => `
        <div class="kv-row health-plan-row">
          <span class="health-plan-name">${esc(resolveText(p.name, ''))}</span>
          <span class="footer-btn-group">
            <span class="pill num">${esc(formatMoney(p.upkeep))}/${esc(ru ? 'мес.' : 'mo')}</span>
            ${p.blocked
              ? lockedAction({ label: ru ? 'Недоступно' : 'Unavailable', reason: resolveText(p.reason, '') })
              : `<button class="cmd-btn cmd-primary" data-buy-sub="${esc(p.def_id)}" type="button">${esc(ru ? 'Оформить' : 'Enroll')}</button>`}
          </span>
        </div>`).join('')}`;

  const mentalAndHabitsHTML = (mentalButtons.length || habits.length) ? `
    <div class="${mentalButtons.length && habits.length ? 'card-grid-2' : 'form-stack'}">
      ${mentalButtons.length ? `
        <div class="card" id="mental-health-card">
          <div class="section-title">${esc(ru ? 'Ментальное здоровье и восстановление' : 'Mental Health & Restorative Leave')}</div>
          <div class="action-row">${mentalButtons.join('')}</div>
        </div>` : ''}

      ${habits.length ? `
        <div class="card" id="habits-rehab-card">
          <div class="section-title">${esc(ru ? 'Привычки и программы реабилитации' : 'Habits & Rehab Recovery')}</div>
          ${habits.map((h) => {
            const hKind = esc(resolveText(h.kind || h.id, ''));
            const quitBtn = gatedActionButton({
              cmd: 'quit_habit',
              label: ru ? 'Бросить' : 'Quit',
              availabilityMap: availMap,
              attrs: `data-quit-habit="${hKind}"`,
            });
            const outBtn = gatedActionButton({
              cmd: 'rehab_program',
              label: ru ? 'Амбулаторно' : 'Outpatient',
              availabilityMap: availMap,
              attrs: `data-rehab-kind="${hKind}" data-rehab-mode="outpatient"`,
            });
            const inBtn = gatedActionButton({
              cmd: 'rehab_program',
              label: ru ? 'Стационар' : 'Inpatient Rehab',
              availabilityMap: availMap,
              primary: true,
              attrs: `data-rehab-kind="${hKind}" data-rehab-mode="inpatient"`,
            });
            return `
            <div class="kv-row">
              <span>${esc(resolveText(h.label, ''))}<span class="meta-inline">${esc(resolveText(h.stage_text, ''))}</span></span>
              <div class="action-row">${quitBtn}${outBtn}${inBtn}</div>
            </div>`;
          }).join('')}
        </div>` : ''}
    </div>` : '';

  wrap.innerHTML = `
    <div class="card-grid-2" id="health-clinical-panel">
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${icon('stethoscope', 'ico-xs')} ${esc(ru ? 'Клинический статус и биовозраст' : 'Clinical Status & Bio-Age Delta')}</strong>
          <span class="pill ${hp >= 75 ? 'pos' : hp >= 50 ? 'warn' : 'pill-crit'}">${esc(hpStatusLabel)} · ${hp}/100</span>
        </div>
        <div class="sub-card">
          <div class="kv-row">
            <div>
              <div class="bold">${esc(ru ? `Биовозраст ${bioAge.toFixed(1)} лет` : `Effective Bio-Age ${bioAge.toFixed(1)}y`)} · <span class="${bioCls}">${bioDelta >= 0 ? '+' : ''}${bioDelta.toFixed(1)}${ru ? ' лет' : 'y'}</span></div>
              <div class="muted small-note">${esc(ru ? 'Отражает накопленный эффект сна, фитнеса, стресса и профилактики.' : 'Driven by fitness, sleep recovery, preventive care, and chronic stress load.')}</div>
            </div>
            ${infoPopover({
              label: ru ? 'Биологический возраст' : 'Effective Bio-Age',
              what: ru ? 'Разница между фактическим возрастом и состоянием организма.' : 'Gap between chronological age and physiological wear.',
              formula: ru ? 'Фактический возраст + хронический стресс + вредные привычки − фитнес и терапия.' : 'Chronological age − fitness & biotech longevity + stress & habit wear.',
              improve: ru ? 'Улучшайте сон и питание, проходите скрининги и держите стресс ниже 55.' : 'Improve sleep/diet habits, schedule screenings, and avoid chronic burnout.',
            })}
          </div>
        </div>
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.health'))}</div><div class="kpi-val pos">${hp}/100</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Стресс' : 'Stress')}</div><div class="kpi-val">${Math.round(Number(ov.stress ?? idMeta.stress ?? 20))}/100</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Режим медицины' : 'Health System')}</div><div class="kpi-val-text">${esc(hcRegime)}</div></div>
        </div>
      </div>

      <div class="card" id="health-insurance-card">
        <div class="section-header-row">
          <strong class="card-title">${icon('shield', 'ico-xs')} ${esc(ru ? 'Медицинская страховка и планы' : 'Health Insurance & Plans')}</strong>
          ${age >= 18 ? `<span class="pill">${activeMedicalPlans.length} ${esc(ru ? 'акт.' : 'active')}</span>` : ''}
        </div>
        ${insuranceBodyHTML}
      </div>
    </div>

    <div class="card" id="clinical-checkups-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Клинические обследования, скрининги и режим' : 'Clinical Checkups, Screenings & Routine')}</strong>
        <span class="muted small-note">${esc(ru ? 'Профилактика, диагностика и уход' : 'Preventive & clinical interventions')}</span>
      </div>
      ${clinicalButtons.length ? `<div class="action-row">${clinicalButtons.join('')}</div>` : ''}
      <div class="kv-row divider-top" id="health-routine-summary">
        <div class="chip-row">
          <span class="pill">${esc(ru ? `Сон: ${sleepLabel}` : `Sleep: ${sleepLabel}`)}</span>
          <span class="pill">${esc(ru ? `Питание: ${dietLabel}` : `Diet: ${dietLabel}`)}</span>
        </div>
        <button id="btn-open-routine-habits" class="cmd-btn" type="button">${esc(ru ? 'Изменить режим' : 'Edit Routine')}</button>
      </div>
    </div>

    ${mentalAndHabitsHTML}`;

  wrap.querySelectorAll('[data-health-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cmd = btn.dataset.healthCmd;
      if (cmd === 'request_accommodation') onApply('request_accommodation', { mode: 'workplace_iep' });
      else if (cmd === 'elect_palliative_care') onApply('elect_palliative_care', { elect_hospice: true, advance_directive_dnr: false });
      else if (cmd === 'toggle_psych_med') onApply('toggle_psych_med', { enable: btn.dataset.psychMedActive !== '1' });
      else if (cmd === 'toggle_hrt') onApply('toggle_hrt', {});
      else if (cmd === 'biotech_therapy') onApply('biotech_therapy', {});
      else if (cmd === 'distance_peer') onApply('distance_peer', {});
      else if (cmd === 'end_sabbatical_early') onApply('end_sabbatical_early', {});
      else onApply(cmd, {});
    });
  });
  wrap.querySelectorAll('[data-clinic-workup]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('visit_clinic_workup', { mode: btn.dataset.clinicWorkup }));
  });
  wrap.querySelectorAll('[data-cancer-screen]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('cancer_screening', { program: btn.dataset.cancerScreen }));
  });
  wrap.querySelectorAll('[data-organ-donor]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('set_organ_donor_status', { status: btn.dataset.organDonor }));
  });
  const openRoutineBtn = wrap.querySelector('#btn-open-routine-habits');
  if (openRoutineBtn) {
    openRoutineBtn.addEventListener('click', () => openRoutineHabitsModal(idMeta, onApply, extra.lang || state.lang));
  }
  wrap.querySelectorAll('[data-quit-habit]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('quit_habit', { kind: btn.dataset.quitHabit, mode: 'med_assisted' }));
  });
  wrap.querySelectorAll('[data-rehab-kind]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('rehab_program', { kind: btn.dataset.rehabKind, mode: btn.dataset.rehabMode || 'outpatient' }));
  });
  wrap.querySelectorAll('[data-cancel-sub]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('cancel_subscription', { item_id: Number(btn.dataset.cancelSub) }));
  });
  wrap.querySelectorAll('[data-buy-sub]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('buy_item', { item_def_id: btn.dataset.buySub }));
  });
}

function buildVisualRhythmBlocks(arr, slotLabels) {
  const out = [];
  arr.forEach((cnt, idx) => {
    for (let k = 0; k < Math.max(0, Math.min(40, cnt)); k++) {
      if (out.length < 40) {
        out.push(`<div class="rhythm-cell" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}" title="${esc(resolveText(slotLabels[idx], ''))}"></div>`);
      }
    }
  });
  while (out.length < 40) out.push('<div class="rhythm-cell rhythm-cell-empty"></div>');
  return out.join('');
}

// Display-First Weekly Life Rhythm Modal (PT-38 / SYS-02)
export function openLifeRhythmModal(ar, onApply, lang = state.lang) {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-life-rhythm',
    ru ? 'Настройка недельного ритма · 40 блоков' : 'Configure Weekly Life Rhythm · 40 Blocks',
    '',
  );
  if (!host) return;
  const { dlg, body } = host;
  const meta = ar || {};
  const blocks = Array.isArray(meta.routine_blocks) && meta.routine_blocks.length === 6 ? meta.routine_blocks.map(Number) : [10, 10, 6, 5, 5, 4];
  const slotLabels = Array.isArray(meta.rhythm_slot_labels) && meta.rhythm_slot_labels.length === 6
    ? meta.rhythm_slot_labels
    : (ru
      ? ['Работа / Учёба', 'Отдых / Сон', 'Семья / Общение', 'Хобби / Ремесло', 'Спорт / Природа', 'Проекты']
      : ['Work / Study', 'Rest / Sleep', 'Family / Social', 'Hobbies / Craft', 'Fitness / Outdoors', 'Side Ventures']);
  const loadWord = ru ? 'Нагрузка' : 'Load';
  const curSum = blocks.reduce((a, b) => a + b, 0);

  body.innerHTML = `
    <div class="section-header-row">
      <span class="muted small-note">${esc(ru ? 'Распределите ровно 40 блоков (1 блок ≈ 2 часа в неделю).' : 'Allocate exactly 40 blocks (1 block ≈ 2 hours/week).')}</span>
      <span class="pill pill-accent" id="rhythm-modal-total-pill">${curSum}/40 · ${esc(loadWord)} ${meta.rhythm_bw || 14}</span>
    </div>
    <div class="rhythm-40-strip" id="rhythm-modal-40-strip" aria-hidden="true">${buildVisualRhythmBlocks(blocks, slotLabels)}</div>
    <div class="sub-card form-stack">
      <div class="kpi-lbl">${esc(ru ? 'Готовые пресеты' : 'Quick Presets')}</div>
      <div class="action-row">
        ${['grind_career', 'upskill', 'network', 'scout_deals', 'recover'].map((pf) => `<button class="cmd-btn" data-rhythm-preset="${pf}" type="button">${esc(t('focus.' + pf, humanizeEnum(pf)))}</button>`).join('')}
        ${meta.custom_rhythm_active ? `<button class="cmd-btn" data-rhythm-reset="1" type="button">${esc(ru ? 'Сброс к фокусу' : 'Default Focus')}</button>` : ''}
      </div>
    </div>
    <div class="rhythm-grid">
      ${blocks.map((val, idx) => `
        <label class="rhythm-row">
          <span class="small-note"><i class="leg-dot u-dot-mr" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}"></i>${esc(resolveText(slotLabels[idx], ''))}</span>
          <input type="range" min="0" max="28" value="${val}" data-rhythm-slot="${idx}">
          <span class="num bold" data-rhythm-val="${idx}">${val}</span>
        </label>`).join('')}
    </div>
    <div id="rhythm-modal-budget-hint" class="muted small-note"></div>
    <div class="modal-btn-row modal-btn-end divider-top">
      <button class="cmd-btn" data-close="dlg-life-rhythm" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-apply-rhythm" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить ритм' : 'Apply Weekly Rhythm')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const syncRhythmSum = () => {
    const vals = [];
    let sum = 0;
    for (let i = 0; i < 6; i++) {
      const inp = body.querySelector(`[data-rhythm-slot="${i}"]`);
      const v = inp ? Number(inp.value || 0) : 0;
      vals.push(v);
      sum += v;
      const lbl = body.querySelector(`[data-rhythm-val="${i}"]`);
      if (lbl) lbl.textContent = String(v);
    }
    const strip = body.querySelector('#rhythm-modal-40-strip');
    if (strip) strip.innerHTML = buildVisualRhythmBlocks(vals, slotLabels);
    const estBW = Math.round(vals[0] * 0.5 + vals[5] * 0.4 + vals[2] * 0.25 + vals[3] * 0.2 + vals[4] * 0.2);
    const pill = body.querySelector('#rhythm-modal-total-pill');
    if (pill) pill.textContent = `${sum}/40 · ${loadWord} ${estBW}`;
    const hint = body.querySelector('#rhythm-modal-budget-hint');
    if (hint) {
      const diff = 40 - sum;
      hint.textContent = diff === 0
        ? (ru ? 'Бюджет сбалансирован: 40 из 40 блоков.' : 'Budget balanced: 40 of 40 blocks.')
        : diff > 0
          ? (ru ? `Осталось распределить: ${formatBlocks(diff, 'ru')} (~${diff * 2} ч)` : `Remaining to allocate: ${formatBlocks(diff, 'en')} (~${diff * 2}h)`)
          : (ru ? `Превышение бюджета на ${formatBlocks(Math.abs(diff), 'ru')} — уменьшите один из слотов.` : `Over budget by ${formatBlocks(Math.abs(diff), 'en')} — reduce a slot.`);
    }
    const btn = body.querySelector('#btn-apply-rhythm');
    if (btn) btn.disabled = sum !== 40;
    return vals;
  };
  body.querySelectorAll('[data-rhythm-slot]').forEach((inp) => inp.addEventListener('input', syncRhythmSum));
  syncRhythmSum();

  const applyBtn = body.querySelector('#btn-apply-rhythm');
  if (applyBtn) {
    applyBtn.addEventListener('click', () => {
      const vals = syncRhythmSum();
      if (vals.reduce((a, b) => a + b, 0) === 40 && onApply) {
        submitModalCommand(dlg, onApply, 'set_life_rhythm', { blocks: vals }, { submitBtn: applyBtn });
      }
    });
  }
  body.querySelectorAll('[data-rhythm-preset]').forEach((btn) => {
    btn.addEventListener('click', () => {
      submitModalCommand(dlg, onApply, 'set_life_rhythm', { preset_focus: btn.dataset.rhythmPreset }, { submitBtn: btn });
    });
  });
  body.querySelectorAll('[data-rhythm-reset]').forEach((btn) => {
    btn.addEventListener('click', () => {
      submitModalCommand(dlg, onApply, 'set_life_rhythm', { reset_legacy: true }, { submitBtn: btn });
    });
  });
  if (!dlg.open) dlg.showModal();
}

// Display-First Living Standard Modal (PT-08 / SYS-02)
export function openLivingStandardModal(idMeta, opts, onApply, lang = state.lang) {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-living-standard',
    ru ? 'Уровень жизни и ежемесячный бюджет' : 'Living Standard & Monthly Tier',
    '',
  );
  if (!host) return;
  const { dlg, body } = host;
  const loadWord = ru ? 'Нагрузка' : 'Load';
  const list = Array.isArray(opts) ? opts : [];

  body.innerHTML = `
    <div id="living-std-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="card-grid-3">
      ${list.map((o) => {
        const tierId = o.tier || o.id || '';
        const isCurrent = Boolean(o.current || o.active);
        const unaffordable = Boolean(o.unaffordable) && tierId !== 'frugal';
        const cleanCue = `${o.health_cue || ''} ${o.rep_cue || ''}`.replace(/^0\s+/g, '').trim();
        const costStr = typeof o.monthly_cost === 'object' ? formatMoney(o.monthly_cost) : resolveText(o.monthly_cost || o.cost_text, '');
        const actionBtn = isCurrent
          ? `<button class="cmd-btn active-toggle" disabled type="button">${esc(ru ? 'Активен' : 'Active')}</button>`
          : unaffordable
            ? lockedAction({ label: ru ? 'Недостаточно средств' : 'Insufficient funds', reason: ru ? 'Недостаточно наличных для этого уровня жизни' : 'Insufficient cash for this living standard' })
            : `<button class="cmd-btn" data-set-lifestyle="${esc(tierId)}" type="button">${esc(ru ? 'Выбрать' : 'Select')}</button>`;
        return `
        <div class="sub-card ${isCurrent ? 'selected-card' : ''}">
          <div class="kv-row"><strong class="${isCurrent ? 'accent' : ''}">${esc(resolveText(o.label, humanizeEnum(tierId)))}</strong><span class="pill num">${esc(costStr)}</span></div>
          ${o.bw_cost !== undefined ? `<div class="muted small-note">${esc(loadWord)} ${o.bw_cost} · ${esc(ru ? 'Стресс' : 'Stress')} ${o.stress_delta >= 0 ? '+' : ''}${o.stress_delta}</div>` : ''}
          ${cleanCue ? `<div class="small-note">${esc(cleanCue)}</div>` : ''}
          ${actionBtn}
        </div>`;
      }).join('') || emptyState({ title: ru ? 'Уровни жизни не загружены' : 'No living standards loaded' })}
    </div>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="dlg-living-standard" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
      <span></span>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const errEl = body.querySelector('#living-std-error');
  body.querySelectorAll('[data-set-lifestyle]').forEach((btn) => {
    btn.addEventListener('click', () => {
      submitModalCommand(dlg, onApply, 'set_lifestyle', { tier: btn.dataset.setLifestyle }, { errorEl: errEl, submitBtn: btn });
    });
  });
  if (!dlg.open) dlg.showModal();
}

// Display-First Start Hobby Modal (PT-09 / SYS-02)
export function openHobbiesModal(hobbies, age, onApply, lang = state.lang) {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-hobbies',
    ru ? 'Начать новое хобби' : 'Start a New Hobby',
    'modal-narrow',
  );
  if (!host) return;
  const { dlg, body } = host;
  const activeIds = new Set((Array.isArray(hobbies) ? hobbies : []).map((h) => String((h && h.id) || h || '')));
  const eligible = POPULAR_HOBBIES.filter((h) => age >= (h.minAge || 6) && !activeIds.has(h.id));
  const list = eligible.length ? eligible : POPULAR_HOBBIES;

  body.innerHTML = `
    <div id="hobby-modal-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="muted small-note">${esc(ru
      ? 'Хобби снижают ежемесячный стресс, развивают мастерство и открывают клубы и конкурсы.'
      : 'Hobbies lower monthly stress, build mastery, and unlock clubs and competitions.')}</div>
    <label class="field-label" for="hobby-start-sel"><span>${esc(ru ? 'Выберите направление' : 'Choose Discipline')}</span>
      <select id="hobby-start-sel" class="select-input">
        ${list.map((h) => `<option value="${esc(h.id)}">${esc(ru ? h.ru : h.en)}</option>`).join('')}
      </select>
    </label>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="dlg-hobbies" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-start-hobby" class="cmd-btn cmd-primary" type="button">${icon('plus', 'ico-xs')} ${esc(ru ? 'Начать хобби' : 'Start Hobby')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const startBtn = body.querySelector('#btn-start-hobby');
  const errEl = body.querySelector('#hobby-modal-error');
  if (startBtn) {
    startBtn.addEventListener('click', () => {
      const discipline = (body.querySelector('#hobby-start-sel') || {}).value || 'running';
      submitModalCommand(dlg, onApply, 'start_hobby', { discipline }, { errorEl: errEl, submitBtn: startBtn });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// Display-First Pets Modal: Adopt OR Train/Rename (PT-09 / SYS-02 / SYS-03)
export function openPetsModal(mode, idMeta, onApply, lang = state.lang) {
  const ru = lang === 'ru';
  const isManage = mode === 'manage';
  const host = ensureDialogHost(
    'dlg-pets',
    isManage ? (ru ? 'Уход, дрессировка и кличка питомца' : 'Train & Rename Pet') : (ru ? 'Завести питомца' : 'Adopt a Pet'),
    'modal-narrow',
  );
  if (!host) return;
  const { dlg, body } = host;

  if (!isManage) {
    body.innerHTML = `
      <div id="pets-modal-error" class="modal-inline-error hidden" role="alert"></div>
      <label class="field-label" for="pet-species-sel"><span>${esc(ru ? 'Вид питомца' : 'Species')}</span>
        <select id="pet-species-sel" class="select-input">
          <option value="dog">${esc(ru ? 'Собака' : 'Dog')}</option>
          <option value="cat">${esc(ru ? 'Кошка' : 'Cat')}</option>
          <option value="bird">${esc(ru ? 'Птица' : 'Bird')}</option>
          <option value="small_pet">${esc(ru ? 'Мелкий питомец' : 'Small Pet')}</option>
          <option value="horse">${esc(ru ? 'Лошадь' : 'Horse')}</option>
        </select>
      </label>
      <label class="field-label" for="pet-origin-sel"><span>${esc(ru ? 'Откуда взять' : 'Origin')}</span>
        <select id="pet-origin-sel" class="select-input">
          <option value="shelter">${esc(ru ? 'Приют' : 'Shelter')}</option>
          <option value="breeder">${esc(ru ? 'Питомник' : 'Breeder')}</option>
        </select>
      </label>
      <div class="modal-btn-row modal-footer-inline divider-top">
        <button class="cmd-btn" data-close="dlg-pets" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-adopt-pet" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Завести питомца' : 'Adopt Pet')}</button>
      </div>`;
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const adoptBtn = body.querySelector('#btn-adopt-pet');
    const errEl = body.querySelector('#pets-modal-error');
    if (adoptBtn) {
      adoptBtn.addEventListener('click', () => {
        const species = (body.querySelector('#pet-species-sel') || {}).value || 'dog';
        const origin = (body.querySelector('#pet-origin-sel') || {}).value || 'shelter';
        submitModalCommand(dlg, onApply, 'adopt_pet', { species, origin }, { errorEl: errEl, submitBtn: adoptBtn });
      });
    }
  } else {
    const sancMeta = (state.domainViews && state.domainViews.sanctuary && state.domainViews.sanctuary.meta) || {};
    const petsList = Array.isArray(idMeta && idMeta.pets) && idMeta.pets.length
      ? idMeta.pets
      : (Array.isArray(sancMeta.pets) ? sancMeta.pets : []);
    const petIdOf = (pt) => String((pt && (pt.id || pt.ID || pt.pet_id)) || '').trim();
    const firstPetId = petsList.length ? petIdOf(petsList[0]) : '';
    const petSelectHTML = petsList.length > 1
      ? `<label class="field-label" for="pet-rename-sel"><span>${esc(ru ? 'Выберите питомца' : 'Select Pet')}</span>
          <select id="pet-rename-sel" class="select-input">
            ${petsList.map((pt, idx) => `<option value="${esc(petIdOf(pt))}">${esc(resolveText(pt.name || pt.custom_name || pt.species_label || pt.species, `${ru ? 'Питомец' : 'Pet'} #${idx + 1}`))}</option>`).join('')}
          </select>
        </label>`
      : '';
    body.innerHTML = `
      <div id="pets-modal-error" class="modal-inline-error hidden" role="alert"></div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Дрессировка и выставки' : 'Training & Shows')}</div>
        <div class="action-row">
          <button class="cmd-btn" data-train-pet="obedience" type="button">${esc(ru ? 'Дрессировка' : 'Train Obedience')}</button>
          <button class="cmd-btn" data-train-pet="therapy_cert" type="button">${esc(ru ? 'Сертификат терапевта' : 'Therapy Cert')}</button>
          <button class="cmd-btn" data-train-pet="enter_show" type="button">${esc(ru ? 'Выставка' : 'Enter Show')}</button>
        </div>
      </div>
      <div class="sub-card form-stack">
        ${petSelectHTML}
        <label class="field-label" for="pet-rename-input"><span>${esc(ru ? 'Новая кличка питомца' : 'Rename Active Pet')}</span>
          <input id="pet-rename-input" class="text-input" type="text" maxlength="24" placeholder="${esc(ru ? 'Введите кличку…' : 'Enter new name…')}">
        </label>
        <div class="modal-btn-row modal-footer-inline">
          <button class="cmd-btn" data-close="dlg-pets" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
          <button id="btn-rename-pet" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Переименовать' : 'Rename')}</button>
        </div>
      </div>`;
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const errEl = body.querySelector('#pets-modal-error');
    body.querySelectorAll('[data-train-pet]').forEach((b) => {
      b.addEventListener('click', () => {
        submitModalCommand(dlg, onApply, 'train_pet', { mode: b.dataset.trainPet }, { errorEl: errEl, submitBtn: b });
      });
    });
    const renameBtn = body.querySelector('#btn-rename-pet');
    if (renameBtn) {
      renameBtn.addEventListener('click', () => {
        const custom_name = ((body.querySelector('#pet-rename-input') || {}).value || '').trim();
        if (!custom_name) return;
        const petSel = body.querySelector('#pet-rename-sel');
        const pet_id = petSel ? String(petSel.value || '') : firstPetId;
        submitModalCommand(dlg, onApply, 'rename_pet', { pet_id, custom_name }, { errorEl: errEl, submitBtn: renameBtn });
      });
    }
  }
  if (!dlg.open) dlg.showModal();
}

// B. Dedicated Lifestyle, Weekly Rhythm, Hobbies, Pets & Personal Goals Panel (PT-08 / PT-09 / PT-38 / SYS-02 / SYS-03)
export function renderLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = (extra.lang || state.lang) === 'ru';
  if (!idData && !lifeOpts && !extra.agency_rhythm) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const idMeta = (idData && idData.meta) || {};
  const ov = (state.bundle && state.bundle.overview) || {};
  const age = Number(idMeta.age_years ?? extra.ageYears ?? ov.age_years ?? 0);
  const opts = (lifeOpts && Array.isArray(lifeOpts.items)) ? lifeOpts.items : [];
  const subs = (subsData && Array.isArray(subsData.items)) ? subsData.items : [];
  // Non-medical subscriptions belong cleanly in Lifestyle (PT-07 / SYS-03)
  const activeNonMedPlans = subs.filter((s) => s.group === 'active' && !isMedicalSubscription(s));
  const catNonMedPlans = subs.filter((s) => s.group === 'catalog' && !isMedicalSubscription(s) && !s.owned);
  const ar = (extra.agency_rhythm && extra.agency_rhythm.meta) || (extra.agency && extra.agency.meta) || {};
  const sanc = (extra.sanctuary && extra.sanctuary.meta) || {};
  const rawBlocks = Array.isArray(ar.routine_blocks) && ar.routine_blocks.length === 6
    ? ar.routine_blocks
    : (Array.isArray(ar.rhythm_blocks) && ar.rhythm_blocks.length === 6 ? ar.rhythm_blocks : [10, 10, 6, 5, 5, 4]);
  const blocks = rawBlocks.map(Number);
  const slotLabels = Array.isArray(ar.rhythm_slot_labels) && ar.rhythm_slot_labels.length === 6
    ? ar.rhythm_slot_labels
    : (ru
      ? ['Работа / Учёба', 'Отдых / Сон', 'Семья / Общение', 'Хобби / Ремесло', 'Спорт / Природа', 'Проекты']
      : ['Work / Study', 'Rest / Sleep', 'Family / Social', 'Hobbies / Craft', 'Fitness / Outdoors', 'Side Ventures']);
  const whims = Array.isArray(ar.whims) ? ar.whims : [];
  const goals = Array.isArray(ar.custom_goals) ? ar.custom_goals : [];
  const vows = Array.isArray(ar.life_vows) ? ar.life_vows : [];
  const moodlets = Array.isArray(ar.moodlets) ? ar.moodlets : [];
  const rituals = Array.isArray(ar.rituals) ? ar.rituals : [];
  // PT-09: Hide ALL age-locked / unavailable ritual cards; hide entire section when 0 eligible rituals exist
  const eligibleRituals = rituals.filter((r) => Boolean(r.active) || r.available !== false);
  const passions = Array.isArray(sanc.passion_projects) ? sanc.passion_projects : [];
  const passionOpts = Array.isArray(sanc.passion_options) ? sanc.passion_options : [];
  const collections = Array.isArray(sanc.collections) ? sanc.collections : [];
  const hobbies = Array.isArray(idMeta.hobbies) ? idMeta.hobbies : [];
  const petsList = Array.isArray(idMeta.pets) ? idMeta.pets : (Array.isArray(sanc.pets) ? sanc.pets : []);
  const petCount = petsList.length || Number(idMeta.pet_count || ov.pet_count || 0);
  const loadWord = ru ? 'Нагрузка' : 'Load';
  const curYouthPolicy = idMeta.youth_allowance_policy_id || idMeta.youth_allowance_policy || 'balanced';

  // 1. Display-First Living Standard (18+) OR Youth Pocket Money Policy (6-17, UP-16 / PT-08)
  const curTierObj = opts.find((o) => o.current || o.active || (o.tier || o.id) === idMeta.lifestyle_tier) || opts[0] || null;
  const curTierCost = curTierObj
    ? (typeof curTierObj.monthly_cost === 'object' ? formatMoney(curTierObj.monthly_cost) : resolveText(curTierObj.monthly_cost || curTierObj.cost_text, ''))
    : '';
  const lifestyleCardHTML = age >= 18 ? `
    <div class="card" id="lifestyle-tier-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${esc(ru ? 'Уровень жизни и ежемесячный бюджет' : 'Living Standard & Monthly Lifestyle Tier')}</strong>
          <div class="muted small-note">
            ${esc(resolveText(idMeta.lifestyle_label || (curTierObj && curTierObj.label) || humanizeEnum(idMeta.lifestyle_tier), ru ? 'Скромный' : 'Modest'))}
            ${curTierCost ? ` · ${esc(curTierCost)}` : ''}
            ${curTierObj && curTierObj.bw_cost !== undefined ? ` · ${esc(loadWord)} ${curTierObj.bw_cost} · ${esc(ru ? 'Стресс' : 'Stress')} ${curTierObj.stress_delta >= 0 ? '+' : ''}${curTierObj.stress_delta}` : ''}
          </div>
        </div>
        <button id="btn-open-living-standard" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Изменить уровень жизни' : 'Change Living Standard')}</button>
      </div>
    </div>` : (age >= 6 ? `
    <div class="card" id="youth-allowance-policy-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Карманные деньги · стратегия (6–17 лет)' : 'Youth Pocket Money Policy (Ages 6–17)')}</strong>
        <span class="pill pill-accent">${esc(resolveText(idMeta.youth_allowance_policy_label || humanizeEnum(curYouthPolicy), ''))}</span>
      </div>
      <div class="card-grid-4">
        ${[
          ['save', ru ? 'Копить (90% в копилку)' : 'Save Most (90% saved)', ru ? 'Быстрый старт к 18 годам' : 'Builds nest egg for age 18'],
          ['balanced', ru ? 'Сбалансировано (50/50)' : 'Balanced (50/50)', ru ? 'Умеренные траты и сбережения' : 'Steady savings + mood boost'],
          ['fun_friends', ru ? 'Друзья и прогулки' : 'Fun & Friends', ru ? 'Крепче дружба и настроение' : 'Higher friend warmth & mood'],
          ['books_hobbies', ru ? 'Книги и хобби' : 'Books & Hobbies', ru ? 'Ускоряет учёбу и хобби' : 'Boosts aptitude & hobby skill'],
        ].map(([pid, plbl, pdesc]) => `
          <div class="sub-card ${curYouthPolicy === pid ? 'selected-card' : ''}">
            <div class="bold">${esc(plbl)}</div>
            <div class="muted small-note">${esc(pdesc)}</div>
            <button class="cmd-btn ${curYouthPolicy === pid ? 'active-toggle' : ''}" data-youth-policy="${pid}" ${curYouthPolicy === pid ? 'disabled' : ''} type="button">${esc(curYouthPolicy === pid ? (ru ? 'Выбрано' : 'Active') : (ru ? 'Выбрать' : 'Select'))}</button>
          </div>`).join('')}
      </div>
    </div>` : '');

  // 2. Display-First 40-Block Weekly Life Rhythm (PT-08 / PT-38: Hidden for age < 14, 6 distinct colors, sliders in modal!)
  const rhythmCardHTML = age >= 14 ? `
    <div class="card" id="life-rhythm-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${esc(ru ? 'Недельный ритм жизни · 40 блоков' : 'Weekly Life Rhythm · 40 Blocks')}</strong>
          <div class="muted small-note">${esc(ru ? 'Баланс времени на неделю (1 блок ≈ 2 ч)' : 'Weekly time allocation (1 block ≈ 2 hrs)')}</div>
        </div>
        <div class="footer-btn-group">
          <span class="pill pill-accent" id="rhythm-total-pill">${blocks.reduce((a, b) => a + b, 0)}/40 · ${esc(loadWord)} ${ar.rhythm_bw || 14} ${infoTip('tip.bw')}</span>
          <button id="btn-open-life-rhythm" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Настроить ритм' : 'Configure Rhythm')}</button>
        </div>
      </div>
      <div class="rhythm-40-strip" id="rhythm-40-strip" aria-hidden="true">${buildVisualRhythmBlocks(blocks, slotLabels)}</div>
      <div class="card-grid-3 divider-top">
        ${blocks.map((val, idx) => `
          <div class="kv-row small-note">
            <span><i class="leg-dot u-dot-mr" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}"></i>${esc(resolveText(slotLabels[idx], ''))}</span>
            <span class="num bold">${esc(formatBlocks(val, extra.lang || state.lang))}</span>
          </div>`).join('')}
      </div>
      ${moodlets.length ? `<div class="moodlet-strip divider-top">${moodlets.map((m) => `<span class="pill ${Number(m.valence || 0) >= 0 ? 'pos' : 'warn'}">${esc(resolveText(m.label, ''))} · ${esc(formatMonths(m.months_left, extra.lang || state.lang))}</span>`).join('')}</div>` : ''}
    </div>` : '';

  // 3. Wishes, Fears & Personal Goals (Display-First Modal Builder UP-72)
  const agencyCardHTML = (age >= 6 || whims.length || goals.length) ? `
    <div class="${age >= 18 ? 'card-grid-2' : 'form-stack'}" id="agency-wishes-vows-card">
      <div class="card">
        <div class="section-header-row">
          <div>
            <strong class="card-title">${esc(ru ? 'Желания, страхи и личные цели' : 'Wishes, Fears & Personal Goals')}</strong>
            <div class="muted small-note">${esc(ru ? `Исполнено желаний: ${ar.total_whims_done || 0}` : `Wishes fulfilled: ${ar.total_whims_done || 0}`)}</div>
          </div>
          ${age >= 12 ? `<button id="btn-open-custom-goal" class="cmd-btn cmd-primary" type="button">${icon('plus', 'ico-xs')} ${esc(ru ? 'Добавить цель' : 'Add Custom Goal')}</button>` : ''}
        </div>
        ${whims.length ? whims.map((w) => `
          <div class="kv-row">
            <span><span class="pill ${w.kind === 'fear' ? 'warn' : 'pill-accent'}">${esc(w.kind === 'fear' ? (ru ? 'Страх' : 'Fear') : (ru ? 'Желание' : 'Wish'))}</span> ${esc(resolveText(w.label, ''))}<span class="meta-inline">${esc(formatMonths(w.months_left, extra.lang || state.lang))}</span></span>
            <span class="footer-btn-group">
              ${w.kind === 'fear' && !w.confronted && age >= 18 ? `<button class="cmd-btn cmd-primary" data-confront-fear="${esc(w.id)}" type="button">${esc(ru ? 'Преодолеть' : 'Confront')}</button>` : ''}
              <button class="cmd-btn icon-only" data-dismiss-whim="${esc(w.id)}" type="button" aria-label="${esc(ru ? 'Скрыть' : 'Dismiss')}">${icon('x', 'ico-xs')}</button>
            </span>
          </div>`).join('') : emptyState({ iconId: 'i-spark', title: ru ? 'Новые желания появятся скоро' : 'Rolling Wishes', description: ru ? 'Новые желания появятся в следующем месяце.' : 'Rolling wishes appear as life unfolds.' })}
        ${goals.length ? `
          <div class="divider-top form-stack">
            <div class="kpi-lbl">${esc(ru ? 'Активные личные цели' : 'Active Custom Goals')}</div>
            ${goals.map((g) => `<div class="sub-card"><div class="kv-row"><strong>${esc(resolveText(g.title, ''))}</strong><span class="pill ${g.completed ? 'pos' : ''}">${g.completed ? icon('check', 'ico-xs') : (g.deadline_left ? esc(formatMonths(g.deadline_left, extra.lang || state.lang)) : esc(ru ? 'Активна' : 'Active'))}</span></div><div class="muted small-note">${esc(resolveText(g.metric_label, ''))} ≥ ${g.target_value}</div></div>`).join('')}
          </div>` : ''}
      </div>

      ${age >= 18 ? `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Личные жизненные обеты' : 'Personal Life Vows')}</strong>
        </div>
        ${vows.map((v) => `
          <div class="kv-row">
            <div>
              <div class="bold">${esc(resolveText(v.name || v.title, ''))} ${v.active ? `<span class="pill pos">${esc(formatMonths(v.sustained_months, extra.lang || state.lang))}</span>` : ''}</div>
              <div class="muted small-note">${esc(resolveText(v.desc, ''))}</div>
            </div>
            <div>
              ${!v.active
                ? `<button class="cmd-btn" data-take-vow="${esc(v.id)}" type="button">${esc(ru ? 'Принять' : 'Adopt')}</button>`
                : v.pending_crossroads
                  ? `<div class="action-row"><button class="cmd-btn cmd-primary" data-resolve-vow="${esc(v.id)}" data-vow-res="make_amends" type="button">${esc(ru ? 'Искупить' : 'Amends')}</button><button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button></div>`
                  : `<button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button>`}
            </div>
          </div>`).join('') || emptyState({ iconId: 'i-shield', title: ru ? 'Обетов пока нет' : 'No Vows Available', description: ru ? 'Личные обеты появятся по мере взросления.' : 'Personal life vows unlock as life progresses.' })}
      </div>` : ''}
    </div>` : '';

  // 4. Display-First Hobbies & Pets (PT-09 / SYS-02 / SYS-03: Zero inline selects; hide toddler pets; hide pet actions when 0 pets!)
  const hobbiesCardHTML = age >= 6 ? `
    <div class="card" id="hobbies-clubs-card">
      <div class="section-header-row">
        <strong class="card-title">${icon('spark', 'ico-xs')} ${esc(ru ? 'Хобби и клубы' : 'Hobbies & Clubs')}</strong>
        <div class="footer-btn-group">
          <span class="pill">${hobbies.length} ${esc(ru ? 'акт.' : 'active')}</span>
          <button id="btn-open-hobbies-modal" class="cmd-btn cmd-primary" type="button">${icon('plus', 'ico-xs')} ${esc(ru ? 'Начать хобби' : 'Start Hobby')}</button>
        </div>
      </div>
      ${hobbies.length ? hobbies.map((hb) => {
        const hbObj = hb && typeof hb === 'object';
        const hbId = hbObj ? (hb.id || '') : String(hb);
        const hbLbl = resolveText(hbObj ? (hb.label || hb.name || humanizeEnum(hbId)) : hb, '');
        const hbTier = hbObj ? resolveText(hb.tier, '') : '';
        const hbTierKey = hbObj ? String(hb.tier_id || hb.tier_key || hb.tier || '').toLowerCase() : '';
        const hbSkill = hbObj ? Math.round(Number(hb.skill || 0)) : 0;
        const hbMedals = hbObj ? Number(hb.medals || 0) : 0;
        const isEliteTier = /elite|нац|академ|national/.test(hbTierKey);
        const isCompTier = !isEliteTier && /comp|клубн|турнир|youth|regional|сборн/.test(hbTierKey);
        let upgradeBtnHTML = '';
        if (!isEliteTier) {
          const guaranteedTip = ru
            ? 'Повышение гарантировано (100%) при выполнении условий'
            : 'Guaranteed promotion (100%) once requirements are met';
          if (!isCompTier && (age < 10 || hbSkill < 35)) {
            upgradeBtnHTML = lockedAction({
              label: ru ? 'Повысить ур.' : 'Upgrade Tier',
              shortReason: age < 10 ? (ru ? 'С 10 лет' : 'Age 10+') : (ru ? 'Навык 35+' : 'Skill 35+'),
              reason: ru ? 'Для клубных турниров нужен возраст 10+ и навык ≥ 35. Повышение гарантировано (100%) при выполнении условий.' : 'Club / Regional League requires age 10+ and skill >= 35. Guaranteed promotion (100%) once requirements are met.',
            });
          } else if (isCompTier && (age < 14 || hbSkill < 70 || (hbMedals < 1 && hbSkill < 80))) {
            upgradeBtnHTML = lockedAction({
              label: ru ? 'В сборную' : 'National Squad',
              shortReason: age < 14 ? (ru ? 'С 14 лет' : 'Age 14+') : (ru ? 'Навык 70+ и медаль' : 'Skill 70+ & Medal'),
              reason: ru ? 'Отбор в национальную сборную требует возраст 14+, навык ≥ 70 и турнирную медаль (или навык ≥ 80). Повышение гарантировано (100%) при выполнении условий.' : 'National Squad requires age 14+, skill >= 70 and a tournament medal (or skill >= 80). Guaranteed promotion (100%) once requirements are met.',
            });
          } else {
            upgradeBtnHTML = `<button class="cmd-btn" data-hobby-cmd="upgrade_hobby_tier" data-hobby-id="${esc(hbId)}" type="button" title="${esc(guaranteedTip)}">${esc(isCompTier ? (ru ? 'Отбор в сборную (100%)' : 'National Tryout (100%)') : (ru ? 'В клубную лигу (100%)' : 'Join Club League (100%)'))}</button>`;
          }
        }
        return `
        <div class="sub-card">
          <div class="kv-row">
            <span class="kv-lbl-with-tip"><strong>${esc(hbLbl)}</strong>${hobbyTipHtml(hb, ru)}</span>
            <span class="pill pill-accent">${esc(hbTier ? `${hbTier} · ` : '')}${hbSkill}/100</span>
          </div>
          <div class="action-row divider-top">
            ${upgradeBtnHTML}
            <button class="cmd-btn" data-hobby-cmd="attend_hobby_club" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Клуб' : 'Club')}</button>
            <button class="cmd-btn" data-hobby-cmd="enter_competition" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Конкурс' : 'Compete')}</button>
            <button class="cmd-btn" data-hobby-cmd="publish_work" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Опубликовать' : 'Publish')}</button>
            <button class="cmd-btn cmd-ghost" data-hobby-cmd="drop_hobby" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Бросить' : 'Drop')}</button>
          </div>
        </div>`;
      }).join('') : emptyState({
        iconId: 'i-spark',
        title: ru ? 'Активных хобби пока нет' : 'No active hobbies yet',
        description: ru ? 'Выберите хобби, чтобы снижать стресс, развивать мастерство и открывать клубы.' : 'Pick a hobby to ease stress, build mastery, and join clubs.',
      })}
    </div>` : '';

  const petsCardHTML = age >= 16 ? `
    <div class="card" id="pets-companions-card">
      <div class="section-header-row">
        <strong class="card-title">${icon('paw', 'ico-xs')} ${esc(ru ? 'Питомцы' : 'Pets & Companions')}</strong>
        <div class="action-row">
          <button id="btn-open-adopt-pet" class="cmd-btn cmd-primary" type="button">${icon('plus', 'ico-xs')} ${esc(ru ? 'Завести питомца' : 'Adopt Pet')}</button>
          ${petCount > 0 ? `<button id="btn-open-manage-pet" class="cmd-btn" type="button">${esc(ru ? 'Уход и кличка' : 'Train & Rename')}</button>` : ''}
        </div>
      </div>
      ${petCount > 0
        ? (petsList.length
          ? petsList.map((pt) => `<div class="kv-row"><span class="bold">${esc(resolveText(pt.name || pt.species, ru ? 'Питомец' : 'Pet'))}</span><span class="pill pos">${esc(resolveText(pt.species_label || pt.species, ''))}</span></div>`).join('')
          : `<div class="muted small-note">${esc(ru ? `Активных питомцев: ${petCount}.` : `Active companions: ${petCount}.`)}</div>`)
        : emptyState({
          iconId: 'i-paw',
          title: ru ? 'Питомцев пока нет' : 'No companions yet',
          description: ru ? 'Питомцы снижают ежемесячный стресс и дарят тепло дома.' : 'Companions ease monthly stress and brighten daily life.',
        })}
    </div>` : (age >= 6 ? `
    <div class="card" id="pets-companions-card">
      <div class="section-header-row">
        <strong class="card-title">${icon('paw', 'ico-xs')} ${esc(ru ? 'Питомцы' : 'Pets & Companions')}</strong>
      </div>
      <div class="muted small-note">${esc(ru ? 'Самостоятельно завести питомца можно с 16 лет.' : 'Independent pet adoption unlocks at age 16.')}</div>
    </div>` : '');

  const hobbiesAndPetsHTML = (hobbiesCardHTML || petsCardHTML)
    ? `<div class="${hobbiesCardHTML && petsCardHTML ? 'card-grid-2' : 'form-stack'}" id="hobbies-pets-grid">${hobbiesCardHTML}${petsCardHTML}</div>`
    : '';

  // 5. Signature Personal Rituals (PT-09: strictly eligible/active only; hide whole section if 0!)
  const ritualsCardHTML = eligibleRituals.length ? `
    <div class="card" id="personal-rituals-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Личные ритуалы · 1–2 ед. нагрузки' : 'Daily Rituals · 1–2 Load')} ${infoTip('tip.bw')}</strong>
        <span class="muted small-note">${esc(ru ? 'Формируют главу «Как они жили»' : 'Shapes "How They Lived" Memoir')}</span>
      </div>
      <div class="card-grid-2">
        ${eligibleRituals.map((r) => `
          <div class="sub-card ${r.active ? 'selected-card' : ''}">
            <div class="kv-row">
              <span class="kv-lbl-with-tip"><strong class="${r.active ? 'accent' : ''}">${esc(resolveText(r.name || r.title, ''))}</strong>${infoPopover({ label: resolveText(r.name || r.title, ''), what: resolveText(r.desc, ''), formula: `${loadWord} ${r.bandwidth || 1} · ${resolveText(r.cost_text, '')}` })}</span>
              <span class="pill">${esc(loadWord)} ${r.bandwidth || 1}${r.cost_text ? ` · ${esc(resolveText(r.cost_text, ''))}` : ''}</span>
            </div>
            ${r.desc ? `<div class="muted small-note">${esc(resolveText(r.desc, ''))}</div>` : ''}
            <button class="cmd-btn ${r.active ? 'active-toggle' : ''}" data-toggle-ritual="${esc(r.id)}" type="button">${esc(r.active ? (ru ? 'Активен' : 'Active') : (ru ? 'Начать' : 'Start'))}</button>
          </div>`).join('')}
      </div>
    </div>` : '';

  // 6. Magnum Opus Passion Projects & Collections (18+, V32-UI-24: collapsed in <details> until started)
  const hasStartedPassionOrCol = passions.length > 0 || collections.some((c) => Number(c.owned_count || 0) > 0);
  const passionColInnerHTML = `
    <div class="card-grid-2" id="passion-collections-card">
      <div class="card">
        <div class="section-title">${esc(ru ? 'Проекты дела жизни' : 'Magnum Opus Passion Projects')}</div>
        ${passions.map((p) => `
          <div class="sub-card">
            <div class="kv-row"><strong>${esc(resolveText(p.title || p.name, ''))}</strong><span class="pill ${p.completed ? 'pos' : 'pill-accent'}">${p.completed ? esc(ru ? 'Реликвия' : 'Heirloom') : `${p.progress_months}/${p.target_months} ${esc(ru ? 'мес.' : 'm')}`}</span></div>
            ${p.inscription ? `<div class="muted small-note">“${esc(resolveText(p.inscription, ''))}”</div>` : ''}
            ${!p.completed ? `<button class="cmd-btn cmd-primary" data-advance-passion="${esc(p.id)}" type="button">${esc(ru ? 'Продвинуть проект' : 'Workshop Sprint')}</button>` : ''}
          </div>`).join('')}
        ${passionOpts.length ? `<div class="action-row divider-top">
          ${passionOpts.slice(0, 5).map((opt) => `<button class="cmd-btn" data-start-passion="${esc(opt.kind)}" type="button">${esc(resolveText(opt.name, ''))} · ${esc(resolveText(opt.cost_text, ''))}</button>`).join('')}
        </div>` : ''}
      </div>

      <div class="card">
        <div class="section-title">${esc(ru ? 'Коллекции и личная галерея · 5/5' : 'Themed Collections & Gallery · 5/5')}</div>
        ${collections.slice(0, 7).map((col) => {
          const nextPiece = (col.pieces || []).find((pc) => !pc.owned);
          return `
            <div class="kv-row">
              <div>
                <div class="bold">${esc(resolveText(col.name || col.title, ''))} <span class="pill ${col.completed ? 'pos' : ''}">${col.owned_count || 0}/${col.total_count || 5}</span></div>
                <div class="muted small-note">${nextPiece ? `${esc(resolveText(nextPiece.name, ''))} · ${esc(resolveText(nextPiece.price_text || nextPiece.cost_text, ''))}` : (col.museum_loan ? esc(ru ? 'В музейной галерее' : 'On Museum Loan') : esc(ru ? 'Коллекция собрана' : 'Set Complete'))}</div>
              </div>
              <div>
                ${nextPiece ? `<button class="cmd-btn" data-acq-col="${esc(col.id)}" data-acq-piece="${esc(nextPiece.piece_id || nextPiece.id)}" type="button">${esc(ru ? 'Купить' : 'Acquire')}</button>` : ''}
                ${col.completed && !col.museum_loan ? `<button class="cmd-btn cmd-primary" data-loan-col="${esc(col.id)}" type="button">${esc(ru ? 'В музей' : 'Museum Loan')}</button>` : ''}
              </div>
            </div>`;
        }).join('') || emptyState({ iconId: 'i-gem', title: ru ? 'Коллекций пока нет' : 'No collections started yet' })}
      </div>
    </div>`;
  const passionColHTML = age >= 18 && (passions.length || passionOpts.length || collections.length)
    ? (hasStartedPassionOrCol
      ? passionColInnerHTML
      : `<details class="studio-adv-details" id="lifestyle-magnum-details">
          <summary class="studio-adv-summary">${esc(ru ? 'Проекты дела жизни и коллекции (необязательно)' : 'Magnum Opus Projects & Collections (Optional)')}</summary>
          ${passionColInnerHTML}
        </details>`)
    : '';

  // 7. Non-Medical Recurring Subscriptions (PT-07 / SYS-03: surfaced cleanly here for 18+ instead of leaking into Health!)
  const nonMedSubsHTML = age >= 18 && (activeNonMedPlans.length || catNonMedPlans.length) ? `
    <div class="card" id="lifestyle-subscriptions-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Бытовые, транспортные и сервисные подписки' : 'Lifestyle, Transit & Service Subscriptions')}</strong>
        <span class="pill">${activeNonMedPlans.length} ${esc(ru ? 'акт.' : 'active')}</span>
      </div>
      ${activeNonMedPlans.map((p) => `
        <div class="kv-row">
          <span class="bold">${esc(resolveText(p.name, ''))}</span>
          <span class="footer-btn-group">
            <span class="pill num">${esc(resolveText(p.upkeep, ''))}</span>
            <button class="cmd-btn" data-cancel-sub="${esc(p.entity_id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>
          </span>
        </div>`).join('')}
      ${catNonMedPlans.slice(0, 6).map((p) => `
        <div class="kv-row">
          <span>${esc(resolveText(p.name, ''))}</span>
          <span class="footer-btn-group">
            <span class="pill num">${esc(formatMoney(p.upkeep))}/${esc(ru ? 'мес.' : 'mo')}</span>
            ${p.blocked
              ? lockedAction({ label: ru ? 'Недоступно' : 'Unavailable', reason: resolveText(p.reason, '') })
              : `<button class="cmd-btn" data-buy-sub="${esc(p.def_id)}" type="button">${esc(ru ? 'Оформить' : 'Subscribe')}</button>`}
          </span>
        </div>`).join('')}
    </div>` : '';

  const fallbackEarlyHTML = (!lifestyleCardHTML && !rhythmCardHTML && !agencyCardHTML && !hobbiesAndPetsHTML && !ritualsCardHTML)
    ? emptyState({
      iconId: 'i-spark',
      title: ru ? 'Раннее детство' : 'Early Childhood',
      description: ru ? 'Увлечения, карманные деньги и личный ритм откроются по мере взросления.' : 'Hobbies, allowance policies, and weekly rhythm unlock as you grow up.',
    })
    : '';

  const dailyLivingGroupHTML = (lifestyleCardHTML || rhythmCardHTML || nonMedSubsHTML)
    ? `<div class="panel-body-stack" id="lifestyle-daily-living">
        <div class="section-title">${esc(ru ? 'Повседневная жизнь и ритм' : 'Daily Living & Routine')}</div>
        ${lifestyleCardHTML}
        ${rhythmCardHTML}
        ${nonMedSubsHTML}
      </div>` : '';

  const personalPursuitsGroupHTML = (agencyCardHTML || hobbiesAndPetsHTML || ritualsCardHTML || passionColHTML)
    ? `<div class="panel-body-stack" id="lifestyle-personal-pursuits">
        <div class="section-title">${esc(ru ? 'Личные цели и увлечения' : 'Personal Pursuits')}</div>
        ${agencyCardHTML}
        ${hobbiesAndPetsHTML}
        ${ritualsCardHTML}
        ${passionColHTML}
      </div>` : '';

  wrap.innerHTML = `
    ${fallbackEarlyHTML}
    ${dailyLivingGroupHTML}
    ${personalPursuitsGroupHTML}`;

  // Wire handlers
  const openLivingBtn = wrap.querySelector('#btn-open-living-standard');
  if (openLivingBtn) {
    openLivingBtn.addEventListener('click', () => openLivingStandardModal(idMeta, opts, onApply, extra.lang || state.lang));
  }
  const openRhythmBtn = wrap.querySelector('#btn-open-life-rhythm');
  if (openRhythmBtn) {
    openRhythmBtn.addEventListener('click', () => openLifeRhythmModal(ar, onApply, extra.lang || state.lang));
  }
  const openHobbiesBtn = wrap.querySelector('#btn-open-hobbies-modal');
  if (openHobbiesBtn) {
    openHobbiesBtn.addEventListener('click', () => openHobbiesModal(hobbies, age, onApply, extra.lang || state.lang));
  }
  const openAdoptPetBtn = wrap.querySelector('#btn-open-adopt-pet');
  if (openAdoptPetBtn) {
    openAdoptPetBtn.addEventListener('click', () => openPetsModal('adopt', idMeta, onApply, extra.lang || state.lang));
  }
  const openManagePetBtn = wrap.querySelector('#btn-open-manage-pet');
  if (openManagePetBtn) {
    openManagePetBtn.addEventListener('click', () => openPetsModal('manage', idMeta, onApply, extra.lang || state.lang));
  }
  wrap.querySelectorAll('[data-youth-policy]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('modern:cmd:set_youth_allowance_policy', { policy: btn.dataset.youthPolicy }));
  });
  const openGoalBtn = wrap.querySelector('#btn-open-custom-goal');
  if (openGoalBtn) {
    openGoalBtn.addEventListener('click', () => openCustomGoalModal(onApply, extra.lang || state.lang));
  }
  wrap.querySelectorAll('[data-dismiss-whim]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('dismiss_whim', { whim_id: btn.dataset.dismissWhim }));
  });
  wrap.querySelectorAll('[data-confront-fear]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('confront_fear', { whim_id: btn.dataset.confrontFear }));
  });
  wrap.querySelectorAll('[data-take-vow]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('take_life_vow', { vow_id: btn.dataset.takeVow }));
  });
  wrap.querySelectorAll('[data-resolve-vow]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('resolve_vow_crossroads', { vow_id: btn.dataset.resolveVow, resolution: btn.dataset.vowRes }));
  });
  wrap.querySelectorAll('[data-toggle-ritual]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('toggle_ritual', { ritual_id: btn.dataset.toggleRitual }));
  });
  wrap.querySelectorAll('[data-start-passion]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('start_passion_project', { kind: btn.dataset.startPassion }));
  });
  wrap.querySelectorAll('[data-advance-passion]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('advance_passion_project', { project_id: btn.dataset.advancePassion }));
  });
  wrap.querySelectorAll('[data-acq-col]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('acquire_collection_piece', { collection_id: btn.dataset.acqCol, piece_id: btn.dataset.acqPiece }));
  });
  wrap.querySelectorAll('[data-loan-col]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('loan_collection_to_museum', { collection_id: btn.dataset.loanCol }));
  });
  wrap.querySelectorAll('[data-cancel-sub]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('cancel_subscription', { item_id: Number(btn.dataset.cancelSub) }));
  });
  wrap.querySelectorAll('[data-buy-sub]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('buy_item', { item_def_id: btn.dataset.buySub }));
  });
  wrap.querySelectorAll('[data-hobby-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      onApply(btn.dataset.hobbyCmd, { discipline: btn.dataset.hobbyId });
    });
  });
}

// Backward-compatible export for unit tests that call renderHealthLifestyleView directly
export function renderHealthLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra = {}) {
  if (extra && extra.mode === 'health') {
    return renderHealthView(wrap, idData, subsData, onApply, extra);
  }
  return renderLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra);
}

// Display-First Option Picker Modal helper for Parenting / Elder Care / Contraception (SYS-02)
function openSingleSelectModal({ id, title, label, options, current, confirmLabel, onSubmit }) {
  const ru = state.lang === 'ru';
  const host = ensureDialogHost(id, title, 'modal-narrow');
  if (!host) return false;
  const { dlg, body } = host;
  body.innerHTML = `
    <div id="${esc(id)}-error" class="modal-inline-error hidden" role="alert"></div>
    <label class="field-label" for="${esc(id)}-select"><span>${esc(label)}</span>
      <select id="${esc(id)}-select" class="select-input">
        ${options.map(([v, l]) => `<option value="${esc(v)}" ${String(current) === String(v) ? 'selected' : ''}>${esc(l)}</option>`).join('')}
      </select>
    </label>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="${esc(id)}" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="${esc(id)}-confirm" class="cmd-btn cmd-primary" type="button">${esc(confirmLabel || (ru ? 'Применить' : 'Apply'))}</button>
    </div>`;
  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const okBtn = body.querySelector(`#${id}-confirm`);
  const errEl = body.querySelector(`#${id}-error`);
  if (okBtn) {
    okBtn.addEventListener('click', () => {
      const val = (body.querySelector(`#${id}-select`) || {}).value || current;
      if (onSubmit) {
        submitModalCommand(dlg, () => onSubmit(val), id, {}, { errorEl: errEl, submitBtn: okBtn });
      } else {
        dlg.close();
      }
    });
  }
  if (!dlg.open) dlg.showModal();
  return true;
}

// Canonical Display-First Family Planning Modal (PT-18 / PT-43 / V32-UI-05 / V32-UI-07)
export function openFamilyPlanningModal(fpmOrData = {}, partnerOrHasPartner = false, onApply = null, lang = state.lang) {
  const ru = lang === 'ru';
  const fpm = (fpmOrData && fpmOrData.meta) ? fpmOrData.meta : (fpmOrData || {});
  const partnerObj = (partnerOrHasPartner && typeof partnerOrHasPartner === 'object') ? partnerOrHasPartner : null;
  const hasPartner = Boolean(partnerOrHasPartner);
  const partnerName = (partnerObj && (partnerObj.full_name || partnerObj.name)) || '';
  const partnerId = Number((partnerObj && (partnerObj.person_id || partnerObj.entity_id)) || 0);
  const modalTitle = partnerName
    ? `${ru ? 'Семья и дети' : 'Family Planning'} · ${partnerName}`
    : (ru ? 'Планирование семьи и дети' : 'Family Planning & Children');
  const host = ensureDialogHost('dlg-family-planning', modalTitle, '');
  if (!host) return;
  const { dlg, body } = host;
  const availMap = getAvailabilityMap();
  const curContra = fpm.contraception_stance || fpm.contraception || 'none';
  const onParentalLeave = Boolean(fpm.on_parental_leave);
  const leaveMonths = Number(fpm.parental_leave_months_left || 0);
  const ttcActive = Boolean(fpm.trying_to_conceive || fpm.ttc);
  const contraLabels = {
    none: ru ? 'Без контрацепции' : 'None',
    barrier_pill: ru ? 'Барьерная / таблетки' : 'Barrier / Pill',
    larc: ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)',
  };

  body.innerHTML = `
    <div id="fp-modal-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Статус планирования' : 'Conception Stance')}</div><div class="kpi-val-text ${ttcActive ? 'pos' : ''}">${esc(ttcActive ? (ru ? 'Планируем ребёнка' : 'Trying to Conceive') : (ru ? 'Не активно' : 'Not Actively Trying'))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Контрацепция' : 'Contraception')}</div><div class="kpi-val-text">${esc(resolveText(fpm.contraception_text, contraLabels[curContra] || contraLabels.none))}</div></div>
      ${onParentalLeave ? `<div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Декретный отпуск' : 'Parental Leave')}</div><div class="kpi-val accent">${esc(formatMonths(leaveMonths, lang))}</div></div>` : ''}
    </div>
    <div class="sub-card form-stack">
      <div class="section-title">${esc(ru ? 'Пути к родительству' : 'Pathways to Parenthood')}</div>
      <div class="action-row">
        ${hasPartner ? gatedActionButton({ cmd: 'modern:family_plan', label: ttcActive ? (ru ? 'Приостановить попытки' : 'Pause Trying') : (ru ? 'Планировать ребёнка' : 'Try to Conceive'), availabilityMap: availMap, attrs: 'data-fp-act="toggle_ttc"' }) : ''}
        ${fpm.can_start_ivf ? `<button class="cmd-btn" data-fp-act="start_ivf" type="button">${esc(ru ? 'ЭКО' : 'IVF')}${fpm.ivf_cost ? ` · ${esc(resolveText(fpm.ivf_cost, ''))}` : ''}</button>` : ''}
        ${fpm.can_start_surrogacy !== false ? `<button class="cmd-btn" data-fp-act="start_surrogacy" type="button">${esc(ru ? 'Суррогатное материнство' : 'Surrogacy')}</button>` : ''}
        ${fpm.can_preserve_fertility !== false ? `<button class="cmd-btn" data-fp-act="preserve_fertility" type="button">${esc(ru ? 'Сохранение фертильности' : 'Fertility Preservation')}</button>` : ''}
        <button class="cmd-btn" data-fp-act="start_adoption" type="button">${esc(ru ? 'Усыновление' : 'Adopt / Kafala')}</button>
        <button class="cmd-btn" data-fp-act="become_foster_parent" type="button">${esc(ru ? 'Приёмная семья' : 'Become Foster Parent')}</button>
        <button class="cmd-btn" data-fp-act="accept_kinship_guardianship" type="button">${esc(ru ? 'Опека над роднёй' : 'Kinship Guardianship')}</button>
        ${onParentalLeave ? `<button class="cmd-btn" data-fp-act="end_parental_leave_early" data-fp-cmd="modern:end_parental_leave_early" type="button">${esc(ru ? 'Завершить декрет раньше' : 'End Parental Leave Early')}</button>` : ''}
      </div>
    </div>
    <div class="sub-card form-stack">
      <label class="field-label" for="fp-contraception-sel"><span>${esc(ru ? 'Контрацепция' : 'Contraception')}</span>
        <select id="fp-contraception-sel" class="select-input">
          <option value="none" ${curContra === 'none' ? 'selected' : ''}>${esc(ru ? 'Без контрацепции' : 'None')}</option>
          <option value="barrier_pill" ${curContra === 'barrier_pill' ? 'selected' : ''}>${esc(ru ? 'Барьерная / таблетки' : 'Barrier / Pill')}</option>
          <option value="larc" ${curContra === 'larc' ? 'selected' : ''}>${esc(ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)')}</option>
        </select>
      </label>
    </div>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="dlg-family-planning" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
      <button id="btn-fp-contra-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить' : 'Apply')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const errEl = body.querySelector('#fp-modal-error');
  body.querySelectorAll('[data-fp-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const a = btn.dataset.fpAct;
      if (a === 'toggle_ttc' || a === 'start_ivf' || a === 'start_surrogacy' || a === 'preserve_fertility' || a === 'start_adoption') {
        const payload = { kind: a };
        if (partnerId > 0) payload.partner_id = partnerId;
        submitModalCommand(dlg, onApply, 'modern:family_plan', payload, { errorEl: errEl, submitBtn: btn });
      } else if (a === 'end_parental_leave_early') {
        submitModalCommand(dlg, onApply, 'modern:end_parental_leave_early', {}, { errorEl: errEl, submitBtn: btn });
      } else {
        submitModalCommand(dlg, onApply, a, {}, { errorEl: errEl, submitBtn: btn });
      }
    });
  });
  const saveContra = body.querySelector('#btn-fp-contra-save');
  if (saveContra) {
    saveContra.addEventListener('click', () => {
      const stance = (body.querySelector('#fp-contraception-sel') || {}).value || 'none';
      submitModalCommand(dlg, onApply, 'set_contraception', { stance }, { errorEl: errEl, submitBtn: saveContra });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// C. Interactive Family Tree, Dynasty Lineage, Parenting & Elder Care (PT-12 / PT-18 / PT-43 / SYS-02)
export function renderKinshipFamilyView(wrap, treeData, contacts, parentingData, elderData, familyPlanData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = (extra.lang || state.lang) === 'ru';
  if (!treeData && !parentingData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const ftm = (treeData && treeData.meta) || {};
  const ancestors = Array.isArray(ftm.ancestors) ? ftm.ancestors : [];
  const children = (parentingData && parentingData.items) || [];
  const parents = (elderData && elderData.items) || [];
  const fpm = (familyPlanData && familyPlanData.meta) || {};
  const em = (elderData && elderData.meta) || {};
  const age = Number(extra.ageYears || 0);
  const isAdult = age >= 18;
  const vis = (state.bundle && state.bundle.ui_visibility) || {};
  const availMap = getAvailabilityMap(extra);
  const socialMeta = (state.domainViews && state.domainViews.social_hub && state.domainViews.social_hub.meta) || {};
  const hasPartner = Number(socialMeta.committed_partner_count || 0) > 0
    || (Array.isArray(contacts) && contacts.some((c) => ['spouse', 'civil_partner', 'partner'].includes(c.relation) && c.alive !== false));
  // PT-43: Hide standalone Parenting/Family Planning card when single with 0 children
  const showParenting = children.length > 0 || (hasPartner && (vis.show_parenting !== undefined ? Boolean(vis.show_parenting) : isAdult));
  const showElderCare = vis.show_elder_care !== undefined ? Boolean(vis.show_elder_care) : (parents.length > 0 || age >= 65);
  const treeTab = state.familyTreeTab || 'tree';

  const curContra = fpm.contraception_stance || fpm.contraception || 'none';
  const curSelfCare = em.self_care_mode || 'independent';
  const showEndParentalLeave = fpm.on_parental_leave !== undefined
    ? Boolean(fpm.on_parental_leave)
    : !availMap || isExplicitlyAvailable('modern:end_parental_leave_early', availMap);

  const childFocusOpts = [
    ['balanced', ru ? 'Баланс' : 'Balanced'],
    ['academics', ru ? 'Учёба' : 'Academics'],
    ['stem_craft', ru ? 'STEM / Ремесло' : 'STEM & Craft'],
    ['arts_culture', ru ? 'Искусство' : 'Arts & Culture'],
    ['athletics', ru ? 'Спорт' : 'Athletics'],
    ['social_leadership', ru ? 'Лидерство' : 'Social Leadership'],
    ['practical_trade', ru ? 'Профессия' : 'Practical Trade'],
  ];
  const childSchoolOpts = [
    ['public', ru ? 'Государственная' : 'Public'],
    ['tutored', ru ? 'С репетиторами' : 'Tutored'],
    ['private', ru ? 'Частная' : 'Private'],
  ];
  const childExtraOpts = [
    ['robotics_coding', ru ? 'Робототехника' : 'Robotics'],
    ['music_arts', ru ? 'Музыка / Арт' : 'Music & Arts'],
    ['youth_sports', ru ? 'Спортсекция' : 'Youth Sports'],
    ['debate_mun', ru ? 'Дебаты' : 'Debate / MUN'],
    ['community_scout', ru ? 'Скауты' : 'Scouts'],
    ['language_club', ru ? 'Языки' : 'Languages'],
  ];
  const mentorOpts = [
    ['homework_tutor', ru ? 'Уроки' : 'Homework'],
    ['shared_hobby', ru ? 'Хобби' : 'Hobby'],
    ['life_counsel', ru ? 'Беседа' : 'Counsel'],
    ['weekend_outing', ru ? 'Прогулка' : 'Outing'],
  ];
  const parentCareOpts = [
    ['none', ru ? 'Без ухода' : 'None'],
    ['family_hands_on', ru ? 'Личный уход' : 'Family Hands-On'],
    ['sibling_split', ru ? 'С братьями/сёстрами' : 'Sibling Split'],
    ['in_home_aide', ru ? 'Сиделка на дому' : 'In-Home Aide'],
    ['assisted_facility', ru ? 'Пансионат' : 'Assisted Facility'],
  ];
  const selfCareOpts = [
    ['independent', ru ? 'Самостоятельно' : 'Independent'],
    ['in_home_aide', ru ? 'Помощь на дому' : 'In-Home Aide'],
    ['assisted_living', ru ? 'Резиденция ухода' : 'Assisted Living'],
    ['family_co_residence', ru ? 'Жить с семьёй' : 'Family Co-Residence'],
  ];
  const contraOpts = [
    ['none', ru ? 'Без контрацепции' : 'None'],
    ['barrier_pill', ru ? 'Барьерная / таблетки' : 'Barrier / Pill'],
    ['larc', ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)'],
  ];
  const labelFor = (opts, val) => {
    const hit = opts.find(([k]) => k === val);
    return hit ? hit[1] : humanizeEnum(val);
  };

  const dynastyHTML = ancestors.length
    ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Пок.' : 'Gen')}</th><th>${esc(ru ? 'Имя' : 'Ancestor')}</th><th>${esc(ru ? 'Годы' : 'Lifespan')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Карьера' : 'Career')}</th><th class="num">${esc(ru ? 'Итоговый капитал' : 'Final Net Worth')}</th></tr></thead><tbody>${ancestors.map((a) => `
      <tr class="u-pointer" data-person-id="${esc(String(a.entity_id || ''))}">
        <td class="num bold">G${a.generation || 1}</td>
        <td class="bold">${esc(resolveText(a.name, ''))}</td>
        <td class="num">${esc(resolveText(a.lifespan, '—'))}</td>
        <td>${esc(resolveText(a.country, '—'))}</td>
        <td>${esc(resolveText(a.career, '—'))}</td>
        <td class="num pos">${esc(resolveText(a.final_nw, '—'))}</td>
      </tr>`).join('')}</tbody></table></div>`
    : emptyState({
      iconId: 'i-tree',
      title: ru ? 'История династии пуста' : 'No prior dynasty generations yet',
      description: ru ? 'Записи о прошлых поколениях появятся после передачи наследия наследнику.' : 'Prior generations appear here after passing your legacy to an heir.',
    });

  const treeSegHTML = segmentedControl(
    [
      { key: 'tree', label: ru ? 'Древо семьи' : 'Family Tree' },
      { key: 'dynasty', label: ru ? `Династия (${ancestors.length})` : `Dynasty Lineage (${ancestors.length})` },
    ],
    treeTab,
    'data-ftree-tab',
    { ariaLabel: ru ? 'Вид семейного древа' : 'Family tree view' },
  );

  wrap.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Поколение' : 'Dynasty Gen')}</div><div class="kpi-val-text accent">${esc(ru ? `Пок. ${ftm.dynasty_gen || 1}` : `Gen ${ftm.dynasty_gen || 1}`)}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Живых родных' : 'Living Kin')}</div><div class="kpi-val pos">${ftm.living_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Ушедших' : 'Deceased')}</div><div class="kpi-val muted">${ftm.deceased_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Реликвии' : 'Heirlooms')}</div><div class="kpi-val">${ftm.heirloom_count || 0}</div></div>
    </div>

    <div class="card" id="family-tree-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${icon('tree', 'ico-xs')} ${esc(ru ? 'Семейное древо и династия' : 'Family Tree & Dynasty Lineage')}${ftm.dynasty_surname ? ` · ${esc(ftm.dynasty_surname)}` : ''}</strong>
        </div>
        ${treeSegHTML}
      </div>
      ${treeTab === 'dynasty' ? dynastyHTML : buildFamilyTreeHTML(treeData)}
    </div>

    ${(showParenting || showElderCare) ? `
    <div class="${showParenting && showElderCare ? 'card-grid-2' : 'form-stack'}">
      ${showParenting ? `
      <div class="card" id="parenting-studio-card">
        <div class="section-title">${esc(ru ? 'Дети и планирование семьи' : 'Parenting & Minor Children')}</div>
        ${children.map((c) => {
          const cid = c.child_id || c.person_id || c.entity_id || '';
          const extras = Array.isArray(c.extracurriculars) ? c.extracurriculars : [];
          const schoolVal = c.school_plan_id || c.school_plan || 'public';
          const focusVal = c.focus || 'balanced';
          return `
          <div class="sub-card" data-child-card="${esc(String(cid))}">
            <div class="kv-row"><span><strong class="bold u-pointer" data-person-id="${esc(String(cid))}">${esc(resolveText(c.name, ''))}</strong><span class="meta-inline">${esc(formatAge(c.age_years, extra.lang || state.lang))}</span></span><span class="pill">${esc(resolveText(c.focus_text || labelFor(childFocusOpts, focusVal), ''))}</span></div>
            <div class="muted small-note">${esc(ru ? 'Вовлечённость' : 'Involvement')} ${c.involvement || 0}% · ${esc(ru ? 'Доверие' : 'Trust')} ${c.trust || 0}% · ${esc(labelFor(childSchoolOpts, schoolVal))}</div>
            ${cid && isAdult ? `
              <div class="action-row divider-top">
                <button class="cmd-btn" data-child-school-btn="${esc(String(cid))}" data-cur-school="${esc(schoolVal)}" type="button">${esc(ru ? 'Изменить школу' : 'Set School')}</button>
                <button class="cmd-btn" data-child-focus-btn="${esc(String(cid))}" data-cur-focus="${esc(focusVal)}" type="button">${esc(ru ? 'Изменить фокус' : 'Set Focus')}</button>
              </div>
              <div class="action-row">
                ${childExtraOpts.map(([eid, lbl]) => {
                  const enrolled = extras.includes(eid);
                  return `<button class="cmd-btn ${enrolled ? 'active-toggle' : ''}" data-child-extra-cid="${esc(String(cid))}" data-child-extra-id="${eid}" data-child-extra-enroll="${enrolled ? '0' : '1'}" type="button">${esc(lbl)}</button>`;
                }).join('')}
              </div>
              <div class="action-row">
                ${mentorOpts.map(([mk, ml]) => `<button class="cmd-btn" data-mentor-cid="${esc(String(cid))}" data-mentor-kind="${mk}" type="button">${esc(ru ? 'Наставник:' : 'Mentor:')} ${esc(ml)}</button>`).join('')}
              </div>` : ''}
          </div>`;
        }).join('') || emptyState({ iconId: 'i-users', title: ru ? 'Несовершеннолетних детей нет' : 'No minor children in household' })}
        ${isAdult ? `
          <div class="divider-top" id="family-planning-controls">
            <div class="action-row">
              <button class="cmd-btn" data-fam-act="toggle_ttc" type="button">${esc(ru ? 'Планировать ребёнка' : 'Try to Conceive')}</button>
              ${fpm.can_start_ivf ? `<button class="cmd-btn" data-fam-act="start_ivf" type="button">${esc(ru ? 'ЭКО' : 'IVF')} · ${esc(resolveText(fpm.ivf_cost, ''))}</button>` : ''}
              <button class="cmd-btn" data-fam-act="start_surrogacy" type="button">${esc(ru ? 'Суррогатное материнство' : 'Surrogacy')}</button>
              <button class="cmd-btn" data-fam-act="preserve_fertility" type="button">${esc(ru ? 'Сохранение фертильности' : 'Fertility Preservation')}</button>
              <button class="cmd-btn" data-fam-act="start_adoption" type="button">${esc(ru ? 'Усыновление' : 'Adopt / Kafala')}</button>
              <button class="cmd-btn" data-fam-act="become_foster_parent" type="button">${esc(ru ? 'Приёмная семья' : 'Become Foster Parent')}</button>
              <button class="cmd-btn" data-fam-act="accept_kinship_guardianship" type="button">${esc(ru ? 'Опека над роднёй' : 'Kinship Guardianship')}</button>
              ${showEndParentalLeave ? `<button class="cmd-btn" data-fam-act="end_parental_leave_early" type="button">${esc(ru ? 'Завершить декрет раньше' : 'End Parental Leave Early')}</button>` : ''}
            </div>
            <div class="kv-row divider-top">
              <span class="small-note">${esc(ru ? 'Контрацепция' : 'Contraception')}: <strong>${esc(resolveText(fpm.contraception_text, labelFor(contraOpts, curContra)))}</strong></span>
              <button id="btn-contraception-save" class="cmd-btn" type="button">${esc(ru ? 'Изменить контрацепцию' : 'Edit Contraception')}</button>
            </div>
          </div>` : ''}
      </div>` : ''}

      ${showElderCare ? `
      <div class="card" id="elder-care-studio-card">
        <div class="section-title">${esc(ru ? 'Уход за пожилыми родителями' : 'Elder Care & Aging Parents')}</div>
        ${parents.map((p) => {
          const pid = p.parent_id || p.person_id || '';
          const curMode = p.care_mode || 'family_hands_on';
          return `
          <div class="sub-card" data-parent-card="${esc(String(pid))}">
            <div class="kv-row"><span><strong class="bold u-pointer" data-person-id="${esc(String(pid))}">${esc(resolveText(p.name, ''))}</strong><span class="meta-inline">${esc(formatAge(p.age_years, extra.lang || state.lang))}</span></span><span class="pill">${esc(resolveText(p.care_mode_tx || labelFor(parentCareOpts, curMode), ''))}</span></div>
            <div class="muted small-note">${esc(resolveText(p.care_need, ''))} · ${esc(ru ? 'Качество' : 'Quality')} ${p.care_quality || 0}%${p.monthly_cost ? ` · ${esc(resolveText(p.monthly_cost, ''))}` : ''}</div>
            ${pid && isAdult ? `
              <div class="action-row divider-top">
                <button class="cmd-btn cmd-primary" data-parent-care-btn="${esc(String(pid))}" data-cur-care="${esc(curMode)}" type="button">${esc(ru ? 'Настроить уход' : 'Set Care')}</button>
                <button class="cmd-btn cmd-danger" data-estrange-id="${esc(String(pid))}" type="button">${esc(ru ? 'Прекратить общение' : 'Estrange')}</button>
              </div>` : ''}
          </div>`;
        }).join('') || emptyState({ iconId: 'i-heart', title: ru ? 'Уход за родителями не требуется' : 'No parents currently requiring elder care' })}
        ${age >= 65 ? `
          <div class="sub-card divider-top" id="self-elder-care-card">
            <div class="kv-row"><strong>${esc(ru ? 'Личный уход (65+)' : 'Self Elder Care (65+)')}</strong><span class="pill pill-accent">${esc(labelFor(selfCareOpts, curSelfCare))}</span></div>
            <div class="action-row divider-top">
              <button id="btn-self-elder-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Изменить режим ухода' : 'Change Care Mode')}</button>
              <button id="btn-self-elder-physio" class="cmd-btn" type="button">${esc(ru ? 'Физиотерапия' : 'Toggle Physio')}</button>
            </div>
          </div>` : ''}
      </div>` : ''}
    </div>` : ''}`;

  // Family Tree tab switching & zoom/click handlers
  wrap.querySelectorAll('[data-ftree-tab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.familyTreeTab = btn.dataset.ftreeTab || 'tree';
      renderKinshipFamilyView(wrap, treeData, contacts, parentingData, elderData, familyPlanData, onApply, extra);
    });
  });

  const treeSvg = wrap.querySelector('#family-tree-svg');
  if (treeSvg) {
    let curScale = 1;
    wrap.querySelectorAll('[data-ftree-zoom]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const act = btn.dataset.ftreeZoom;
        if (act === 'in') curScale = Math.min(2.0, curScale + 0.2);
        else if (act === 'out') curScale = Math.max(0.65, curScale - 0.2);
        else curScale = 1;
        treeSvg.style.transform = `scale(${curScale.toFixed(2)})`;
      });
    });
  }

  wrap.querySelectorAll('[data-person-id]').forEach((node) => {
    const open = () => {
      const pid = Number(node.dataset.personId || 0);
      if (pid > 0 && typeof extra.onOpenPersonDossier === 'function') {
        extra.onOpenPersonDossier(pid);
      }
    };
    node.addEventListener('click', open);
    node.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        open();
      }
    });
  });

  wrap.querySelectorAll('[data-child-school-btn]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cid = Number(btn.dataset.childSchoolBtn);
      const cur = btn.dataset.curSchool || 'public';
      if (canMountInteractiveDialog('dlg-child-school')) {
        openSingleSelectModal({
          id: 'dlg-child-school',
          title: ru ? 'Школа ребёнка' : 'Child School Plan',
          label: ru ? 'Формат обучения' : 'Schooling Format',
          options: childSchoolOpts,
          current: cur,
          onSubmit: (plan) => onApply('set_child_school', { child_id: cid, plan }),
        });
      } else {
        onApply('set_child_school', { child_id: cid, plan: cur });
      }
    });
  });
  wrap.querySelectorAll('[data-child-focus-btn]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cid = Number(btn.dataset.childFocusBtn);
      const cur = btn.dataset.curFocus || 'balanced';
      if (canMountInteractiveDialog('dlg-child-focus')) {
        openSingleSelectModal({
          id: 'dlg-child-focus',
          title: ru ? 'Фокус развития ребёнка' : 'Child Development Focus',
          label: ru ? 'Приоритет' : 'Focus Priority',
          options: childFocusOpts,
          current: cur,
          onSubmit: (focus) => onApply('set_child_focus', { child_id: cid, focus }),
        });
      } else {
        onApply('set_child_focus', { child_id: cid, focus: cur });
      }
    });
  });
  wrap.querySelectorAll('[data-child-extra-cid]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      onApply('toggle_child_extra', {
        child_id: Number(btn.dataset.childExtraCid),
        extra_id: btn.dataset.childExtraId,
        enroll: btn.dataset.childExtraEnroll === '1',
      });
    });
  });
  wrap.querySelectorAll('[data-mentor-cid]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      onApply('mentor_child', { child_id: Number(btn.dataset.mentorCid), kind: btn.dataset.mentorKind });
    });
  });
  wrap.querySelectorAll('[data-parent-care-btn]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const pid = Number(btn.dataset.parentCareBtn);
      const cur = btn.dataset.curCare || 'family_hands_on';
      if (canMountInteractiveDialog('dlg-parent-care')) {
        openSingleSelectModal({
          id: 'dlg-parent-care',
          title: ru ? 'Уход за родителем' : 'Parent Care Mode',
          label: ru ? 'Формат ухода' : 'Care Arrangement',
          options: parentCareOpts,
          current: cur,
          onSubmit: (mode) => onApply('set_parent_care', { parent_id: pid, mode }),
        });
      } else {
        onApply('set_parent_care', { parent_id: pid, mode: cur });
      }
    });
  });
  const selfCareBtn = wrap.querySelector('#btn-self-elder-save');
  if (selfCareBtn && onApply) {
    selfCareBtn.addEventListener('click', () => {
      if (canMountInteractiveDialog('dlg-self-elder-care')) {
        openSingleSelectModal({
          id: 'dlg-self-elder-care',
          title: ru ? 'Личный уход (65+)' : 'Self Elder Care (65+)',
          label: ru ? 'Режим ухода' : 'Care Mode',
          options: selfCareOpts,
          current: curSelfCare,
          onSubmit: (mode) => onApply('set_self_elder_care', { mode }),
        });
      } else {
        onApply('set_self_elder_care', { mode: curSelfCare });
      }
    });
  }
  const selfPhysioBtn = wrap.querySelector('#btn-self-elder-physio');
  if (selfPhysioBtn && onApply) {
    selfPhysioBtn.addEventListener('click', () => onApply('set_self_elder_care', { toggle_physio: true }));
  }
  const contraBtn = wrap.querySelector('#btn-contraception-save');
  if (contraBtn && onApply) {
    contraBtn.addEventListener('click', () => {
      if (canMountInteractiveDialog('dlg-contraception')) {
        openSingleSelectModal({
          id: 'dlg-contraception',
          title: ru ? 'Контрацепция' : 'Contraception',
          label: ru ? 'Метод' : 'Method',
          options: contraOpts,
          current: curContra,
          onSubmit: (stance) => onApply('set_contraception', { stance }),
        });
      } else {
        onApply('set_contraception', { stance: curContra });
      }
    });
  }
  wrap.querySelectorAll('[data-fam-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const a = btn.dataset.famAct;
      if (a === 'toggle_ttc') onApply('modern:family_plan', { kind: 'toggle_ttc' });
      else if (a === 'start_ivf') onApply('modern:family_plan', { kind: 'start_ivf' });
      else if (a === 'start_surrogacy') onApply('modern:family_plan', { kind: 'start_surrogacy' });
      else if (a === 'preserve_fertility') onApply('modern:family_plan', { kind: 'preserve_fertility' });
      else if (a === 'start_adoption') onApply('modern:family_plan', { kind: 'start_adoption' });
      else if (a === 'end_parental_leave_early') onApply('modern:end_parental_leave_early', {});
      else if (a === 'become_foster_parent') onApply('become_foster_parent', {});
      else if (a === 'accept_kinship_guardianship') onApply('accept_kinship_guardianship', {});
    });
  });
  wrap.querySelectorAll('[data-estrange-id]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const ok = await confirmDialog({
        title: ru ? 'Прекратить общение?' : 'Estrange Relative?',
        message: ru ? 'Вы разорвёте близкую связь с этим родственником.' : 'This will sever close contact with this relative.',
        confirmLabel: ru ? 'Прекратить' : 'Estrange',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) onApply('estrange_relative', { target_id: Number(btn.dataset.estrangeId) });
    });
  });
}

export function renderMobilityAndTravelView(wrap, mobData, travelData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = (extra.lang || state.lang) === 'ru';
  if (!mobData && !travelData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) ?? 18);
  const isAdult = age >= 18;
  const mm = (mobData && mobData.meta) || {};
  const pathways = (mobData && mobData.items) || [];
  const visas = Array.isArray(mm.visas) ? mm.visas : [];
  const langs = Array.isArray(mm.languages) ? mm.languages : [];
  const relCities = Array.isArray(mm.relocate_cities) ? mm.relocate_cities : [];
  const dests = (travelData && travelData.items) || [];
  const targetISO = mm.target_iso3 || '';
  const targetLbl = mm.target_name || targetISO || '';
  const filteredCities = targetISO
    ? relCities.filter((c) => c.country_iso3 === targetISO || !c.is_current).slice(0, 14)
    : relCities.filter((c) => !c.is_current).slice(0, 14);

  const isCitizen = Boolean(mm.is_citizen) || (targetISO && Array.isArray(mm.passports) && mm.passports.includes(targetISO));
  const visiblePathways = isCitizen
    ? pathways.filter((p) => p.kind !== 'permanent_res' && p.command_type !== 'apply_naturalization')
    : pathways;

  const stripBrackets = (txt) => String(txt || '').replace(/^\[|\]$/g, '').trim();

  wrap.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Паспорта' : 'Passports')}</div><div class="kpi-val-text accent">${esc((mm.passports || []).map((p) => localizeCountryISO(p, String(p), state.lang)).join(', ') || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Налоговое резидентство' : 'Tax Residency')}</div><div class="kpi-val-text">${esc(mm.tax_residency_iso3 ? localizeCountryISO(mm.tax_residency_iso3, '', state.lang) : '—')}</div></div>
      ${isCitizen
        ? `<div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Статус в стране' : 'Country Status')}</div><div class="kpi-val-text pos">${esc(ru ? 'Гражданин' : 'Citizen')}</div></div>`
        : `<div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Путь к ПМЖ' : 'PR Progress')}</div><div class="kpi-val">${mm.stay_months || 0}/${mm.pr_req_months || 60} ${esc(ru ? 'мес.' : 'm')}</div></div>`}
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Активные визы' : 'Active Visas')}</div><div class="kpi-val">${visas.length}</div></div>
    </div>
    ${isAdult ? `
    <div class="card">
      <div class="section-title">${esc(ru ? 'Визы и пути переезда' : 'Visa & Residency Pathways')}${targetLbl ? ` · ${esc(targetLbl)}` : ''}</div>
      ${visiblePathways.length ? `<div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Программа' : 'Pathway')}</th><th>${esc(ru ? 'Сбор' : 'Fee')}</th><th>${esc(ru ? 'Капитал' : 'Capital Req.')}</th><th class="num">${esc(ru ? 'Шанс' : 'Odds')}</th><th>${esc(ru ? 'Действие / Статус' : 'Action / Status')}</th></tr></thead>
          <tbody>${visiblePathways.map((p) => `
            <tr>
              <td class="bold">${esc(resolveText(p.name, ''))}</td>
              <td>${esc(resolveText(p.fee_text, '—'))}</td>
              <td>${esc(resolveText(p.min_capital, '—'))}</td>
              <td class="num">${esc(stripBrackets(resolveText(p.odds_text, '—')))}</td>
              <td>${p.already_held
                ? `<span class="pill pos">${esc(ru ? 'Оформлена' : 'Held')}</span>`
                : p.eligible && p.command_type
                  ? `<button class="cmd-btn cmd-primary" data-mob-cmd="${esc(p.command_type)}" data-mob-kind="${esc(p.kind || '')}" data-mob-iso="${esc(targetISO)}" type="button">${esc(p.command_type === 'apply_naturalization' ? (ru ? 'Подать на гражданство' : 'Naturalize') : (ru ? 'Подать на визу' : 'Apply Visa'))}</button>`
                  : `<span class="pill">${esc(stripBrackets(resolveText(p.blocked, ru ? 'Недоступна' : 'Locked')))}</span>`}</td>
            </tr>`).join('')}</tbody>
        </table>
      </div>` : emptyState({
        iconId: 'i-globe',
        title: isCitizen
          ? (ru ? 'Гражданство уже оформлено' : 'Citizenship Already Held')
          : (ru ? 'Выберите страну на карте мира' : 'Select a Country on the World Atlas'),
        description: isCitizen
          ? (ru ? 'Визы и ПМЖ в этой стране не требуются.' : 'No visa or residency pathway is required here.')
          : (ru ? 'Откройте Атлас мира, чтобы изучить визовые программы и переезд.' : 'Pick a destination in World Atlas to inspect visa pathways.'),
      })}
    </div>` : ''}
    ${isAdult && filteredCities.length ? `
    <div class="card" id="relocate-cities-card">
      <div class="section-title">${esc(ru ? 'Переезд в другой город' : 'Relocate to Another City')}</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Город' : 'City')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Переезд' : 'Move Cost')}</th><th>${esc(ru ? 'Виза' : 'Visa Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${filteredCities.map((c) => `
            <tr>
              <td class="bold">${esc(resolveText(c.name, ''))}</td>
              <td>${esc(resolveText(c.country_name, '') || localizeCountryISO(c.country_iso3, '', state.lang))}</td>
              <td class="num">${esc(resolveText(c.move_cost_text, '—'))}</td>
              <td><span class="pill ${c.eligible_now ? 'pos' : ''}">${esc(resolveText(c.visa_status_text, '—'))}</span></td>
              <td>${c.is_current
                ? `<span class="pill">${esc(ru ? 'Текущий' : 'Current')}</span>`
                : c.eligible_now
                  ? `<button class="cmd-btn cmd-primary" data-relocate-city-id="${esc(c.city_id)}" type="button">${esc(ru ? 'Переехать' : 'Relocate')}</button>`
                  : `<span class="muted small-note">${esc(resolveText(c.block_reason, ru ? 'Нужна виза' : 'Visa Required'))}</span>`}</td>
            </tr>`).join('')}</tbody>
        </table>
      </div>
    </div>` : ''}
    ${langs.length ? `
    <div class="card" id="language-courses-card">
      <div class="section-title">${esc(ru ? 'Языковые курсы и уровень CEFR' : 'Language Courses & CEFR Proficiency')}</div>
      <div class="card-grid-3">
        ${langs.slice(0, 9).map((lg) => `
          <div class="sub-card ${lg.IsActiveCourse || lg.is_active_course ? 'selected-card' : ''}">
            <div class="kv-row"><strong>${esc(resolveText(lg.Name || lg.name || lg.LangID || lg.lang_id, ''))}</strong><span class="pill ${(lg.IsActiveCourse || lg.is_active_course) ? 'pos' : ''}">${esc(lg.CEFR || lg.cefr || 'A0')}</span></div>
            <div class="muted small-note">${esc(resolveText(lg.TuitionText || lg.tuition_text, ''))}</div>
            <button class="cmd-btn ${(lg.IsActiveCourse || lg.is_active_course) ? '' : 'cmd-primary'}" data-lang-course="${esc(lg.LangID || lg.lang_id)}" data-lang-stop="${(lg.IsActiveCourse || lg.is_active_course) ? '1' : '0'}" type="button">${(lg.IsActiveCourse || lg.is_active_course) ? esc(ru ? 'Остановить курс' : 'Stop Course') : esc(ru ? 'Учить язык' : 'Enroll Course')}</button>
          </div>`).join('')}
      </div>
    </div>` : ''}
    ${isAdult ? `
    <div class="card" id="global-city-search-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Поиск по 1 116 городам мира' : 'Global 1,116-City Search & Relocation')}</strong>
        <span class="pill">186 ${esc(ru ? 'стран' : 'countries')}</span>
      </div>
      <div class="form-row">
        <input id="global-city-search-input" class="text-input" data-filter-control="true" type="search" value="${esc(extra.globalCityQuery || '')}" placeholder="${esc(ru ? 'Город или страна (например, Токио, Германия)…' : 'Search city or country (e.g. Tokyo, Germany)…')}">
        <button id="btn-global-city-search" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Найти' : 'Search')}</button>
      </div>
      ${Array.isArray(extra.globalCityResults) && extra.globalCityResults.length ? `
        <div class="data-table-wrap divider-top">
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Город' : 'City')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
            <tbody>${extra.globalCityResults.slice(0, 20).map((gc) => `
              <tr>
                <td class="bold">${esc(resolveText(gc.name || gc.city_name || gc.id, ''))}</td>
                <td>${esc(resolveText(gc.country_name || gc.country, '') || localizeCountryISO(gc.country_iso3 || gc.iso3, '', state.lang))}</td>
                <td><button class="cmd-btn" data-promote-city="${esc(gc.id || gc.global_city_id || '')}" type="button">${esc(ru ? 'Переехать' : 'Promote & Relocate')}</button></td>
              </tr>`).join('')}</tbody>
          </table>
        </div>` : ''}
    </div>
    <div class="card">
      <div class="section-title">${esc(ru ? 'Путешествия и штампы в паспорте' : 'Destination Travel & Passport Stamps')}</div>
      <div class="card-grid-3">
        ${dests.slice(0, 12).map((d) => `
          <div class="sub-card">
            <div class="kv-row"><span class="bold">${esc(resolveText(d.country || d.country_name, '') || localizeCountryISO(d.iso3, '', state.lang))}</span><span class="pill ${d.visited ? 'pos' : ''}">${d.visited ? esc(ru ? 'Посещено' : 'Visited') : esc(resolveText(d.cost_text, ''))}</span></div>
            <button class="cmd-btn" data-travel-iso="${esc(d.iso3)}" type="button">${esc(ru ? 'Поехать' : 'Travel')}</button>
          </div>`).join('') || emptyState({ iconId: 'i-globe', title: ru ? 'Направления путешествий не загружены' : 'No travel destinations loaded' })}
      </div>
    </div>` : ''}`;

  wrap.querySelectorAll('[data-mob-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cmd = btn.dataset.mobCmd;
      if (cmd === 'apply_naturalization') onApply('apply_naturalization', { target_iso3: btn.dataset.mobIso });
      else onApply('apply_visa', { target_iso3: btn.dataset.mobIso, kind: btn.dataset.mobKind || 'work_skilled' });
    });
  });
  wrap.querySelectorAll('[data-relocate-city-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) onApply('relocate', { target_city_id: Number(btn.dataset.relocateCityId) });
    });
  });
  wrap.querySelectorAll('[data-lang-course]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      if (btn.dataset.langStop === '1') onApply('take_language_course', { language_id: '' });
      else onApply('take_language_course', { language_id: btn.dataset.langCourse });
    });
  });
  wrap.querySelectorAll('[data-travel-iso]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('take_vacation', { mode: 'abroad', target_iso3: btn.dataset.travelIso }));
  });
  const gcSearchBtn = wrap.querySelector('#btn-global-city-search');
  if (gcSearchBtn && extra.onSearchGlobalCities) {
    gcSearchBtn.addEventListener('click', () => {
      const q = (wrap.querySelector('#global-city-search-input') && wrap.querySelector('#global-city-search-input').value) || '';
      extra.onSearchGlobalCities(q.trim());
    });
  }
  wrap.querySelectorAll('[data-promote-city]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply && btn.dataset.promoteCity) {
        onApply('promote_and_relocate', { global_city_id: btn.dataset.promoteCity });
      }
    });
  });
}

// D. Display-First Social Modals: Dating / Joint Budget / Wedding Planner / Dispute Resolution (PT-31 / UP-77)
export function openSocialActionModal(kind, m, partner, onApply) {
  const dlg = $('dlg-social-modal');
  const body = $('social-modal-body');
  const foot = $('social-modal-foot');
  const titleEl = $('dlg-social-modal-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const dp = (m && m.dating_profile) || {};
  const footScope = foot || body;

  if (kind === 'dating') {
    if (titleEl) titleEl.textContent = ru ? 'Онлайн-знакомства и свахи' : 'Dating & Matchmaking';
    const curPlatform = dp.platform || 'serious_site';
    const curIntent = dp.intent || 'long_term';
    const curMinAge = Number(dp.min_age || 18);
    const curMaxAge = Number(dp.max_age || 45);
    const curRadius = dp.search_radius || 'local';
    const curBio = dp.bio_presentation || 'authentic';
    const datingFootHTML = `
          <button class="cmd-btn" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          ${dp.active ? `<button id="btn-dating-boost" class="cmd-btn" type="button">${esc(dp.boost_active ? (ru ? 'Стоп буст' : 'Stop Boost') : (ru ? 'Буст анкеты' : 'Boost'))}</button>` : ''}
          <button id="btn-dating-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить настройки' : 'Save Profile')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div class="sub-card">
          <div class="kv-row">
            <div>
              <div class="bold">${esc(ru ? 'Статус анкеты' : 'Profile Status')}</div>
              <div class="muted small-note">${esc(dp.active
                ? (ru ? 'Анкета активна и подбирает новые знакомства каждый месяц.' : 'Profile is live and matching new connections monthly.')
                : (ru ? 'Анкета на паузе — новые матчи не приходят.' : 'Profile is paused — no new matches will arrive.'))}</div>
            </div>
            <div class="action-row">
              <span class="pill ${dp.active ? 'pos' : ''}">${esc(dp.active ? (ru ? 'Активна' : 'Active') : (ru ? 'На паузе' : 'Paused'))}</span>
              <button id="btn-dating-toggle" class="cmd-btn ${dp.active ? '' : 'cmd-primary'}" type="button">${esc(dp.active ? (ru ? 'Поставить на паузу' : 'Pause') : (ru ? 'Включить анкету' : 'Activate'))}</button>
            </div>
          </div>
        </div>
        <label class="field-label" for="dating-platform-sel"><span>${esc(ru ? 'Платформа знакомств' : 'Platform')}</span>
          <select id="dating-platform-sel" class="select-input">
            <option value="casual_app" ${curPlatform === 'casual_app' ? 'selected' : ''}>${esc(ru ? 'Приложение для свиданий' : 'Casual Dating App')}</option>
            <option value="serious_site" ${curPlatform === 'serious_site' ? 'selected' : ''}>${esc(ru ? 'Серьёзный сайт знакомств' : 'Serious Relationship Site')}</option>
            <option value="matchmaking_agency" ${curPlatform === 'matchmaking_agency' ? 'selected' : ''}>${esc(ru ? 'Брачное агентство' : 'Matchmaking Agency')}</option>
          </select>
        </label>
        <label class="field-label" for="dating-intent-sel"><span>${esc(ru ? 'Цель знакомств' : 'Intent')}</span>
          <select id="dating-intent-sel" class="select-input">
            <option value="casual" ${curIntent === 'casual' ? 'selected' : ''}>${esc(ru ? 'Лёгкие встречи' : 'Casual')}</option>
            <option value="long_term" ${curIntent === 'long_term' ? 'selected' : ''}>${esc(ru ? 'Серьёзные отношения' : 'Long-Term')}</option>
            <option value="marriage_minded" ${curIntent === 'marriage_minded' ? 'selected' : ''}>${esc(ru ? 'Создание семьи' : 'Marriage-Minded')}</option>
          </select>
        </label>
        <div class="card-grid-2">
          <label class="field-label" for="dating-min-age"><span>${esc(ru ? 'Мин. возраст' : 'Min Age')}</span><input id="dating-min-age" class="text-input" type="number" min="18" max="99" value="${curMinAge}"></label>
          <label class="field-label" for="dating-max-age"><span>${esc(ru ? 'Макс. возраст' : 'Max Age')}</span><input id="dating-max-age" class="text-input" type="number" min="18" max="99" value="${curMaxAge}"></label>
        </div>
        <div class="card-grid-2">
          <label class="field-label" for="dating-radius-sel"><span>${esc(ru ? 'Радиус поиска' : 'Search Radius')}</span>
            <select id="dating-radius-sel" class="select-input">
              <option value="local" ${curRadius === 'local' ? 'selected' : ''}>${esc(ru ? 'Город' : 'Local City')}</option>
              <option value="metro" ${curRadius === 'metro' ? 'selected' : ''}>${esc(ru ? 'Агломерация' : 'Metro Area')}</option>
              <option value="national" ${curRadius === 'national' ? 'selected' : ''}>${esc(ru ? 'Вся страна' : 'Nationwide')}</option>
              <option value="international" ${curRadius === 'international' ? 'selected' : ''}>${esc(ru ? 'Весь мир' : 'International')}</option>
            </select>
          </label>
          <label class="field-label" for="dating-bio-sel"><span>${esc(ru ? 'Стиль анкеты' : 'Bio Style')}</span>
            <select id="dating-bio-sel" class="select-input">
              <option value="authentic" ${curBio === 'authentic' ? 'selected' : ''}>${esc(ru ? 'Искренний' : 'Authentic')}</option>
              <option value="ambitious" ${curBio === 'ambitious' ? 'selected' : ''}>${esc(ru ? 'Амбициозный' : 'Ambitious')}</option>
              <option value="humorous" ${curBio === 'humorous' ? 'selected' : ''}>${esc(ru ? 'С юмором' : 'Humorous')}</option>
              <option value="reserved" ${curBio === 'reserved' ? 'selected' : ''}>${esc(ru ? 'Сдержанный' : 'Reserved')}</option>
            </select>
          </label>
        </div>
        <div class="action-row">
          <label class="schema-field-inline"><input id="dating-filter-hobby" type="checkbox" ${dp.filter_shared_hobby ? 'checked' : ''}> <span>${esc(ru ? 'Общее хобби' : 'Shared Hobby')}</span></label>
          <label class="schema-field-inline"><input id="dating-filter-edu" type="checkbox" ${dp.filter_education ? 'checked' : ''}> <span>${esc(ru ? 'Образование' : 'Education Match')}</span></label>
          <label class="schema-field-inline"><input id="dating-filter-family" type="checkbox" ${dp.filter_family_plans ? 'checked' : ''}> <span>${esc(ru ? 'Планы на семью' : 'Family Plans')}</span></label>
        </div>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${datingFootHTML}</div>`}
      </div>`;
    if (foot) foot.innerHTML = datingFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const saveBtn = footScope.querySelector('#btn-dating-save');
    if (saveBtn && onApply) {
      saveBtn.addEventListener('click', () => {
        submitModalCommand(dlg, onApply, 'manage_dating_profile', {
          action: 'configure',
          platform_style: (body.querySelector('#dating-platform-sel') || {}).value || 'serious_site',
          intent: (body.querySelector('#dating-intent-sel') || {}).value || 'long_term',
          min_age: Number((body.querySelector('#dating-min-age') || {}).value || 18),
          max_age: Number((body.querySelector('#dating-max-age') || {}).value || 45),
          search_radius: (body.querySelector('#dating-radius-sel') || {}).value || 'local',
          bio_presentation: (body.querySelector('#dating-bio-sel') || {}).value || 'authentic',
          filter_shared_hobby: Boolean(body.querySelector('#dating-filter-hobby') && body.querySelector('#dating-filter-hobby').checked),
          filter_education: Boolean(body.querySelector('#dating-filter-edu') && body.querySelector('#dating-filter-edu').checked),
          filter_family_plans: Boolean(body.querySelector('#dating-filter-family') && body.querySelector('#dating-filter-family').checked),
        }, { submitBtn: saveBtn });
      });
    }
    const togBtn = body.querySelector('#btn-dating-toggle');
    if (togBtn && onApply) togBtn.addEventListener('click', () => submitModalCommand(dlg, onApply, 'manage_dating_profile', { action: 'toggle' }, { submitBtn: togBtn }));
    const boostBtn = footScope.querySelector('#btn-dating-boost');
    if (boostBtn && onApply) boostBtn.addEventListener('click', () => submitModalCommand(dlg, onApply, 'manage_dating_profile', { action: 'toggle_boost' }, { submitBtn: boostBtn }));
  } else if (kind === 'budget') {
    if (titleEl) titleEl.textContent = ru ? 'Совместный бюджет пары' : 'Joint Household Budget';
    const curFinMode = (m && m.household_finance_mode) || 'separate';
    const budgetFootHTML = `
          <button class="cmd-btn" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-hh-finance-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить' : 'Save Budget')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="social-modal-error" class="modal-inline-error hidden" role="alert"></div>
        <p class="muted small-note">${esc(ru ? 'Выберите, как распределяются доходы, аренда и общие расходы с партнёром.' : 'Choose how income, housing, and household expenses are shared with your partner.')}</p>
        <label class="field-label" for="hh-finance-mode-sel"><span>${esc(ru ? 'Модель бюджета' : 'Budget Mode')}</span>
          <select id="hh-finance-mode-sel" class="select-input">
            <option value="separate" ${curFinMode === 'separate' ? 'selected' : ''}>${esc(ru ? 'Раздельный бюджет' : 'Separate Finances')}</option>
            <option value="proportional_split" ${curFinMode === 'proportional_split' ? 'selected' : ''}>${esc(ru ? 'Пропорционально доходу' : 'Proportional Split')}</option>
            <option value="joint_pool" ${curFinMode === 'joint_pool' ? 'selected' : ''}>${esc(ru ? 'Общий семейный котёл' : 'Joint Pool')}</option>
            <option value="partner_supported" ${curFinMode === 'partner_supported' ? 'selected' : ''}>${esc(ru ? 'Поддержка партнёра' : 'Partner Supported')}</option>
          </select>
        </label>
        ${m && m.marital_prop_text ? `<div class="muted small-note">${esc(resolveText(m.marital_prop_text, ''))}</div>` : ''}
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${budgetFootHTML}</div>`}
      </div>`;
    if (foot) foot.innerHTML = budgetFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const saveFin = footScope.querySelector('#btn-hh-finance-save');
    if (saveFin && onApply) {
      saveFin.addEventListener('click', () => {
        const mode = (body.querySelector('#hh-finance-mode-sel') || {}).value || 'separate';
        submitModalCommand(dlg, onApply, 'set_household_finance', { mode }, { errorEl: body.querySelector('#social-modal-error'), submitBtn: saveFin });
      });
    }
  } else if (kind === 'wedding' && partner) {
    const ov = (state.bundle && state.bundle.overview) || {};
    const localCcy = String((ov.cash_local && ov.cash_local.currency) || ov.currency || 'USD').toUpperCase();
    const targetId = Number(partner.person_id || partner.entity_id || 0);
    if (titleEl) titleEl.textContent = ru ? `Планировщик свадьбы · ${partner.name}` : `Wedding Planner · ${partner.name}`;
    const wedFootHTML = `
          <button class="cmd-btn" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-wedding-submit" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Пожениться' : 'Confirm Marriage')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="social-modal-error" class="modal-inline-error hidden" role="alert"></div>
        <div class="kv-row">
          <p class="muted small-note">${esc(ru ? 'Выберите формат церемонии и брачного договора перед заключением брака.' : 'Choose ceremony scale and prenup option before tying the knot.')}</p>
          <span class="pill pill-subtle" data-currency="1">${esc(localCcy)}</span>
        </div>
        <label class="field-label" for="wedding-tier-sel"><span>${esc(ru ? 'Масштаб церемонии' : 'Ceremony Tier')}</span>
          <select id="wedding-tier-sel" class="select-input">
            <option value="courthouse">${esc(ru ? 'ЗАГС / Скромная регистрация' : 'Courthouse / Intimate')}</option>
            <option value="modest" selected>${esc(ru ? 'Семейное торжество' : 'Classic Celebration')}</option>
            <option value="lavish">${esc(ru ? 'Пышная свадьба' : 'Grand Gala Wedding')}</option>
          </select>
        </label>
        <label class="schema-field-inline"><input id="wedding-prenup-chk" type="checkbox"> <span>${esc(ru ? 'Подписать брачный договор' : 'Include Prenuptial Agreement')}</span></label>
        <div id="wedding-modal-preview" class="preview-box muted small-note">${esc(ru ? 'Расчёт стоимости церемонии…' : 'Calculating ceremony cost…')}</div>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${wedFootHTML}</div>`}
      </div>`;
    if (foot) foot.innerHTML = wedFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const tierSel = body.querySelector('#wedding-tier-sel');
    const prenupChk = body.querySelector('#wedding-prenup-chk');
    const wedPrev = body.querySelector('#wedding-modal-preview');
    const refreshWeddingPreview = async () => {
      if (!wedPrev) return;
      const wedding_tier = (tierSel && tierSel.value) || 'modest';
      const prenup = Boolean(prenupChk && prenupChk.checked);
      try {
        const res = await rpc('sim.preview', { lang: state.lang, type: 'marry', payload: { target_id: targetId, wedding_tier, prenup } });
        wedPrev.innerHTML = renderPreviewSummaryHTML(res, state.lang);
      } catch {
        wedPrev.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
      }
    };
    if (tierSel) tierSel.addEventListener('change', refreshWeddingPreview);
    if (prenupChk) prenupChk.addEventListener('change', refreshWeddingPreview);
    refreshWeddingPreview();
    const wedBtn = footScope.querySelector('#btn-wedding-submit');
    if (wedBtn && onApply) {
      wedBtn.addEventListener('click', () => {
        const wedding_tier = (tierSel && tierSel.value) || 'modest';
        const prenup = Boolean(prenupChk && prenupChk.checked);
        submitModalCommand(dlg, onApply, 'marry', { target_id: targetId, wedding_tier, prenup }, { errorEl: body.querySelector('#social-modal-error'), submitBtn: wedBtn });
      });
    }
  } else if (kind === 'dispute' && partner) {
    if (titleEl) titleEl.textContent = ru ? `Разрешение конфликта · ${partner.name}` : `Resolve Dispute · ${partner.name}`;
    const opts = [
      ['talk_it_out', ru ? 'Спокойно обсудить' : 'Talk It Out'],
      ['compromise', ru ? 'Найти компромисс' : 'Compromise'],
      ['apologize', ru ? 'Извиниться' : 'Apologize'],
      ['couples_counseling', ru ? 'Семейная терапия' : 'Couples Counseling'],
      ['trial_separation', ru ? 'Временная пауза' : 'Trial Separation'],
      ['ultimatum_or_escalate', ru ? 'Ультиматум' : 'Ultimatum'],
    ];
    const dispFootHTML = `<button class="cmd-btn" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="social-modal-error" class="modal-inline-error hidden" role="alert"></div>
        ${partner.dispute_topic_text ? `<div class="pill warn">${esc(resolveText(partner.dispute_topic_text, ''))}</div>` : ''}
        <div class="form-stack">
          ${opts.map(([ak, al]) => `<button class="cmd-btn ${ak === 'talk_it_out' ? 'cmd-primary' : ak === 'ultimatum_or_escalate' ? 'cmd-danger' : ''}" data-dispute-act="${ak}" type="button">${esc(al)}</button>`).join('')}
        </div>
        ${foot ? '' : `<div class="modal-btn-row modal-footer-inline divider-top">${dispFootHTML}</div>`}
      </div>`;
    if (foot) foot.innerHTML = dispFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const errEl = body.querySelector('#social-modal-error');
    body.querySelectorAll('[data-dispute-act]').forEach((b) => {
      b.addEventListener('click', async () => {
        const actionKind = b.dataset.disputeAct;
        if (actionKind === 'ultimatum_or_escalate') {
          const ok = await confirmDialog({
            title: ru ? 'Поставить ультиматум партнёру?' : 'Issue Ultimatum to Partner?',
            message: ru ? 'Жёсткая эскалация конфликта может немедленно привести к разрыву отношений или разводу.' : 'Escalating with an ultimatum risks immediate breakup or divorce.',
            confirmLabel: ru ? 'Поставить ультиматум' : 'Issue Ultimatum',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (!ok) return;
        }
        submitModalCommand(dlg, onApply, 'resolve_dispute', { partner_id: Number(partner.person_id || partner.entity_id || 0), action_kind: actionKind }, { errorEl: errEl, submitBtn: b });
      });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// E. Detailed Person / NPC Dossier Modal (#dlg-person-detail · PT-22 / PT-43)
export function renderPersonDossierModal(detailData, onApply, extra = {}) {
  const dlg = $('dlg-person-detail');
  const body = $('person-detail-modal-body');
  const foot = $('person-detail-modal-foot');
  const titleEl = $('dlg-person-detail-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if (!detailData || !detailData.meta) {
    body.innerHTML = renderSkeleton('profile');
    if (!dlg.open) dlg.showModal();
    return;
  }
  const m = detailData.meta;
  const name = resolveText(m.full_name, '—');
  const relTxt = resolveText(m.relation_text || humanizeEnum(m.relation), '');
  const loc = [m.city, m.country].filter(Boolean).join(', ');
  const headerSub = [relTxt, formatAge(m.age_years || 0, state.lang), loc, m.occupation].filter(Boolean).join(' · ');
  if (titleEl) titleEl.textContent = `${name}${relTxt ? ` · ${relTxt}` : ''}`;

  const compat = Math.round(Number(m.compatibility || 0));
  const compatCls = compat >= 75 ? 'pos' : compat >= 50 ? 'pill-accent' : 'warn';
  const factors = Array.isArray(m.compat_factors) ? m.compat_factors : [];
  const bloodRelSet = new Set(['parent', 'mother', 'father', 'sibling', 'child', 'grandparent', 'grandchild', 'aunt_uncle', 'cousin']);
  const isBloodRelative = bloodRelSet.has(String(m.relation || '').toLowerCase());
  const isCommittedPartner = ['spouse', 'civil_partner', 'partner'].includes(String(m.relation || '').toLowerCase());
  const hasExplicitEmptyCompat = m.compatibility_label !== undefined && String(m.compatibility_label || '').trim() === '';
  const showCompat = m.alive !== false && !isBloodRelative && !hasExplicitEmptyCompat && (compat > 0 || factors.length > 0);
  const traits = Array.isArray(m.traits_text) && m.traits_text.length ? m.traits_text : (Array.isArray(m.traits) ? m.traits.map(humanizeEnum) : []);
  const shared = Array.isArray(m.shared_history) ? m.shared_history : [];
  const ties = Array.isArray(m.ties) ? m.ties : [];
  const acts = Array.isArray(m.available_actions) ? m.available_actions : [];
  const degrees = Array.isArray(m.earned_degrees) ? m.earned_degrees : [];
  const pid = Number(m.person_id || m.entity_id || 0);

  const axisRow = (lbl, val, fillCls = 'accent') => {
    const clamped = Math.max(0, Math.min(100, Math.round(Number(val || 0))));
    return `
      <div class="stat-bar-row">
        <div class="kv-row"><span>${esc(lbl)}</span><span class="num bold">${clamped}/100</span></div>
        <div class="bar-track"><div class="bar-fill ${fillCls}" style="width:${clamped}%"></div></div>
      </div>`;
  };

  body.innerHTML = `
    <div class="sub-card">
      <div class="kv-row">
        <div>
          <div class="bold">${esc(headerSub || name)}</div>
          <div class="muted small-note">
            ${esc(resolveText(m.gender_text || humanizeEnum(m.gender), ''))}
            ${m.nationality ? ` · ${esc(resolveText(m.nationality, ''))}` : ''}
            ${m.employer ? ` · ${esc(resolveText(m.employer, ''))}` : ''}
            ${degrees.length ? ` · ${esc(degrees.map((d) => humanizeEnum(d.tier)).join(', '))}` : ''}
          </div>
        </div>
        <span class="pill ${m.alive === false ? '' : 'pos'}">${esc(m.alive === false ? `${m.birth_year || '?'}–${m.death_year || '?'}` : `${ru ? 'Здоровье' : 'Health'} ${Math.round(m.health || 0)}`)}</span>
      </div>
    </div>

    <div class="${showCompat ? 'card-grid-2' : 'form-stack'}">
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Оси отношений' : 'Relationship Axes')}</div>
        ${axisRow(ru ? 'Близость и доверие' : 'Closeness & Trust', m.strength ?? m.trust ?? 0, 'healthy')}
        ${Number(m.romance || 0) > 0 ? axisRow(ru ? 'Романтика' : 'Romance', m.romance, 'accent') : ''}
        ${axisRow(ru ? 'Влияние / Уважение' : 'Influence & Respect', m.influence ?? 50, 'accent')}
        ${Number(m.strain || 0) > 0 ? axisRow(ru ? 'Напряжение' : 'Strain', m.strain, 'caution') : ''}
      </div>

      ${showCompat ? `
      <div class="sub-card form-stack">
        <div class="section-header-row">
          <span class="kv-lbl-with-tip">
            <strong class="section-title">${esc(ru ? 'Совместимость' : 'Compatibility')}</strong>
            ${infoPopover({
              label: ru ? 'Совместимость' : 'Compatibility',
              what: ru ? 'Интегральная оценка совпадения ценностей, уклада, интересов и химии.' : 'Composite alignment across core values, lifestyle cadence, shared interests, and chemistry.',
            })}
          </span>
          <span class="pill ${compatCls}">${compat}% ${esc(resolveText(m.compat_tier_text, ''))}</span>
        </div>
        ${factors.length
          ? factors.map((f) => `<div class="kv-row small-note"><span>${esc(resolveText(f.label || humanizeEnum(f.key), ''))}</span><span class="num bold ${Number(f.delta || 0) >= 0 ? 'pos' : 'neg'}">${esc(resolveText(f.delta_text, `${Number(f.delta || 0) >= 0 ? '+' : ''}${Math.round(f.delta || 0)}`))}</span></div>`).join('')
          : `<div class="muted small-note">${esc(ru ? 'Подробные факторы раскрываются по мере сближения.' : 'Detailed compatibility factors reveal as you spend more time together.')}</div>`}
      </div>` : ''}
    </div>

    ${traits.length ? `
    <div class="sub-card">
      <div class="section-title">${esc(ru ? 'Черты характера' : 'Personality Traits')}</div>
      <div class="chip-row">${traits.map((tr) => `<span class="pill">${esc(resolveText(tr, ''))}</span>`).join('')}</div>
    </div>` : ''}

    <div class="card-grid-2">
      <div class="sub-card">
        <div class="section-title">${esc(ru ? 'Общая история' : 'Shared History & Milestones')}</div>
        ${shared.length
          ? shared.slice(0, 6).map((h) => `<div class="small-note"><span class="num muted">${esc(resolveText(h.date || h.year, ''))}</span> · ${esc(resolveText(h.text, ''))}</div>`).join('')
          : `<div class="muted small-note">${esc(ru ? 'Общих записей в хронике пока нет.' : 'No shared chronicle memories yet.')}</div>`}
      </div>
      <div class="sub-card">
        <div class="section-title">${esc(ru ? 'Семья и связи' : 'Family & Financial Ties')}</div>
        ${m.finances_text ? `<div class="kv-row small-note"><span class="muted">${esc(ru ? 'Личные финансы' : 'Personal Finances')}</span><span class="num bold">${esc(resolveText(m.finances_text, ''))}</span></div>` : ''}
        ${ties.length
          ? ties.slice(0, 6).map((ti) => `<div class="kv-row small-note"><span>${esc(resolveText(ti.name, ''))}${ti.is_player ? ` (${esc(ru ? 'Вы' : 'You')})` : ''}</span><span class="muted">${esc(resolveText(ti.relation_text || humanizeEnum(ti.relation), ''))}</span></div>`).join('')
          : `<div class="muted small-note">${esc(ru ? 'Дополнительных связей не записано.' : 'No other close ties listed.')}</div>`}
      </div>
    </div>

    <div id="person-detail-error" class="modal-inline-error hidden" role="alert"></div>`;

  const dossierFootHTML = (m.alive !== false && pid > 0) ? (() => {
    const secondaryBtns = [
      `<button class="cmd-btn" data-close="dlg-person-detail" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`,
    ];
    if (isCommittedPartner) {
      secondaryBtns.push(`<button class="cmd-btn" id="btn-dossier-family-plan" type="button">${esc(ru ? 'Обсудить семью и детей' : 'Family Planning')}</button>`);
    }
    let primaryBtn = '';
    for (const a of acts.slice(0, 6)) {
      const lbl = resolveText(a.title || a.label || humanizeEnum(a.kind), '');
      if (a.enabled === false) {
        secondaryBtns.push(lockedAction({
          label: lbl,
          shortReason: ru ? 'Недоступно' : 'Locked',
          reason: resolveText(a.reason || a.lock_reason || a.blocked_reason, ru ? 'Действие пока недоступно' : 'Action currently unavailable'),
        }));
        continue;
      }
      const wantPrimary = !primaryBtn && (a.kind === 'marry' || a.kind === 'propose' || a.kind === 'date_night');
      const btnHtml = `<button class="cmd-btn ${wantPrimary ? 'cmd-primary' : ''}" data-dossier-cmd="${esc(a.command_type || a.cmd || '')}" data-dossier-payload="${esc(JSON.stringify(a.payload || {}))}" type="button">${esc(lbl)}</button>`;
      if (wantPrimary) primaryBtn = btnHtml;
      else secondaryBtns.push(btnHtml);
    }
    const spendTimeBtn = `<button class="cmd-btn ${!primaryBtn ? 'cmd-primary' : ''}" data-dossier-cmd="social_action" data-dossier-payload="${esc(JSON.stringify({ target_id: pid, kind: 'deepen_bond' }))}" type="button">${esc(ru ? 'Провести время' : 'Spend Quality Time')}</button>`;
    if (!primaryBtn) {
      primaryBtn = spendTimeBtn;
    } else {
      secondaryBtns.push(spendTimeBtn);
    }
    return `${secondaryBtns.join('')}${primaryBtn}`;
  })() : `<button class="cmd-btn" data-close="dlg-person-detail" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;

  if (foot) {
    foot.innerHTML = dossierFootHTML;
  } else {
    body.innerHTML += `<div class="modal-btn-row modal-footer-inline divider-top">${dossierFootHTML}</div>`;
  }
  const footScope = foot || body;

  footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const fpBtn = footScope.querySelector('#btn-dossier-family-plan');
  if (fpBtn) {
    fpBtn.addEventListener('click', () => {
      dlg.close();
      if (typeof extra.onOpenFamilyPlanning === 'function') {
        extra.onOpenFamilyPlanning(m);
        return;
      }
      const fpm = (state.domainViews && state.domainViews.family_plan && state.domainViews.family_plan.meta) || {};
      openFamilyPlanningModal(fpm, true, onApply, state.lang);
    });
  }
  const errEl = body.querySelector('#person-detail-error');
  footScope.querySelectorAll('[data-dossier-cmd]').forEach((b) => {
    b.addEventListener('click', () => {
      if (!onApply) return;
      let payload = {};
      try { payload = JSON.parse(b.dataset.dossierPayload || '{}'); } catch { payload = {}; }
      submitModalCommand(dlg, onApply, b.dataset.dossierCmd, payload, { errorEl: errEl, submitBtn: b });
    });
  });
  if (!dlg.open) dlg.showModal();
}

// F. Structured Relationships, Compatibility, Spotlight & Social Circle Priority (PT-30 / PT-31 / PT-43 / SYS-02)
export function renderRelationshipsDatingView(wrap, socialData, contacts, onApply, extra = {}) {
  if (!wrap) return;
  const ru = (extra.lang || state.lang) === 'ru';
  if (!socialData && (!Array.isArray(contacts) || contacts.length === 0)) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m = (socialData && socialData.meta) || {};
  const dp = m.dating_profile || {};
  const age = Number(extra.ageYears || 0);
  const isAdult = age >= 18;
  const vis = (state.bundle && state.bundle.ui_visibility) || {};
  const showDating = vis.show_dating !== undefined ? Boolean(vis.show_dating) : isAdult;
  const hasPartner = Number(m.committed_partner_count || 0) > 0;
  const showJointBudget = vis.show_joint_budget !== undefined ? Boolean(vis.show_joint_budget) : (isAdult && hasPartner);

  const rawItems = (socialData && Array.isArray(socialData.items) && socialData.items.length)
    ? socialData.items
    : (Array.isArray(contacts) ? contacts.map((c) => ({
        group: c.alive === false ? 'memorial' : 'contact',
        person_id: Number(c.entity_id || 0),
        name: c.full_name || '—',
        relation: c.relation || '',
        relation_text: c.relation_label || humanizeEnum(c.relation),
        age_years: c.age_years || 0,
        city: c.city_name || '',
        strength: Math.round(Number(c.trust ?? c.affinity ?? 0)),
        compatibility: Math.round(Number(c.compatibility ?? 0)),
        alive: c.alive !== false,
        typology_badge: c.typology_badge || '',
        typology_archetype_name: c.typology_archetype_name || '',
        available_actions: [],
      })) : []);

  const romanceRels = new Set(['spouse', 'civil_partner', 'partner', 'dating', 'fling', 'app_match', 'ex_spouse', 'ex_partner']);
  const committedRels = new Set(['spouse', 'civil_partner', 'partner']);
  const familyRels = new Set(['parent', 'mother', 'father', 'sibling', 'child', 'grandparent', 'grandchild', 'aunt_uncle', 'cousin']);
  const workRels = new Set(['mentor', 'boss', 'coworker', 'colleague', 'business_partner', 'client', 'investor']);
  const living = rawItems.filter((r) => r.group !== 'memorial' && r.alive !== false);
  const romanceList = living.filter((r) => romanceRels.has(r.relation) || r.is_secret_affair);
  const familyList = living.filter((r) => familyRels.has(r.relation));
  const workList = living.filter((r) => workRels.has(r.relation) || r.circle === 'work' || r.circle === 'useful');
  const rivalList = living.filter((r) => r.relation === 'rival' || Number(r.rivalry_score || 0) >= 40);
  const friendsList = living.filter((r) => !romanceRels.has(r.relation) && !familyRels.has(r.relation) && !workList.includes(r) && !rivalList.includes(r));
  const memorialList = rawItems.filter((r) => r.group === 'memorial' || r.alive === false);

  const curFilter = (typeof extra.filter === 'string' ? extra.filter : state.socialFilter) || 'all';
  const curSort = state.socialSort || 'closeness';
  const curSearch = String(state.socialSearch || '').trim().toLowerCase();

  let filtered = curFilter === 'romance'
    ? romanceList
    : curFilter === 'family'
      ? familyList
      : curFilter === 'friends'
        ? friendsList
        : curFilter === 'work'
          ? workList
          : curFilter === 'rivals'
            ? rivalList
            : curFilter === 'memorial'
              ? memorialList
              : living;

  if (curSearch) {
    filtered = filtered.filter((c) => String(c.name || '').toLowerCase().includes(curSearch) || String(c.relation_text || '').toLowerCase().includes(curSearch) || String(c.occupation || '').toLowerCase().includes(curSearch));
  }
  filtered = filtered.slice().sort((a, b) => {
    if (curSort === 'compatibility') return Number(b.compatibility || 0) - Number(a.compatibility || 0);
    if (curSort === 'age') return Number(b.age_years || 0) - Number(a.age_years || 0);
    return Number(b.strength || 0) - Number(a.strength || 0);
  });

  const primaryPartner = romanceList.find((r) => ['spouse', 'civil_partner', 'partner', 'dating'].includes(r.relation)) || romanceList[0] || null;
  const isCommittedSpotlight = Boolean(primaryPartner && committedRels.has(primaryPartner.relation));
  const disputePartner = living.find((r) => r.has_active_dispute) || null;
  const circlePriorities = m.circle_priorities || {};

  const spotlightTag = primaryPartner
    ? (isCommittedSpotlight ? (ru ? 'Партнёр и семья' : 'Household Spotlight') : (ru ? 'Симпатия и знакомства' : 'Dating & Match'))
    : (ru ? 'Личная жизнь' : 'Social & Dating');

  const spotlightHTML = (primaryPartner || showDating || showJointBudget) ? `
    <div class="card spotlight-card" id="social-spotlight-card">
      <div class="section-header-row">
        <div>
          <div class="footer-btn-group">
            <span class="pill pill-subtle">${esc(spotlightTag)}</span>
            ${primaryPartner && Number(primaryPartner.compatibility || 0) > 0 ? `<span class="pill pos">${esc(ru ? 'Совместимость' : 'Compatibility')} ${Math.round(primaryPartner.compatibility)}%</span>` : ''}
            ${showDating ? `<span class="pill ${dp.active ? 'pos' : ''}">${esc(dp.active ? (ru ? 'Анкета: Активна' : 'Dating: Active') : (ru ? 'Анкета: На паузе' : 'Dating: Paused'))}</span>` : ''}
          </div>
          <strong class="card-title u-pointer" ${primaryPartner ? `data-open-dossier="${esc(String(primaryPartner.person_id || 0))}"` : ''}>
            ${primaryPartner
              ? `${esc(resolveText(primaryPartner.name, ''))} · ${esc(resolveText(primaryPartner.relation_text || humanizeEnum(primaryPartner.relation), ''))} · ${esc(formatAge(primaryPartner.age_years || 0, extra.lang || state.lang))}`
              : (() => {
                if (!ru) return esc('Single · Open to Connections');
                const idv = (state.domainViews && state.domainViews.identity && state.domainViews.identity.meta) || {};
                const ov = (state.bundle && state.bundle.overview) || {};
                const g = String(idv.gender_id || ov.gender_id || idv.bio_sex_id || ov.bio_sex_id || '').toLowerCase();
                if (g === 'woman' || g === 'female' || g === 'girl') return esc('Свободна');
                return esc('Свободен');
              })()}
          </strong>
          <div class="muted small-note">
            ${primaryPartner
              ? `${esc(primaryPartner.city || m.city_hub_text || '')}${primaryPartner.occupation ? ` · ${esc(primaryPartner.occupation)}` : ''}${isCommittedSpotlight && m.household_finance_mode_text ? ` · ${esc(resolveText(m.household_finance_mode_text, ''))}` : ''}`
              : esc(dp.active ? `${resolveText(dp.platform_text || humanizeEnum(dp.platform), '')} · ${dp.active_matches || 0}/${dp.match_cap || 16}` : (ru ? 'Управляйте знакомствами и кругом общения через компактные диалоги.' : 'Manage dating preferences and household finances on demand.'))}
          </div>
        </div>
        <div class="action-row">
          ${isCommittedSpotlight && isAdult ? `<button class="cmd-btn" id="btn-spotlight-family-plan" type="button">${esc(ru ? 'Обсудить семью и детей' : 'Family Planning')}</button>` : ''}
          ${showJointBudget ? `<button class="cmd-btn" data-open-soc-modal="budget" type="button">${esc(ru ? 'Совместный бюджет' : 'Joint Household Budget')}</button>` : ''}
          ${primaryPartner && primaryPartner.can_marry_direct ? `<button class="cmd-btn cmd-primary" data-open-soc-modal="wedding" type="button">${esc(ru ? 'Планировщик свадьбы' : 'Wedding Planner')}</button>` : ''}
          ${disputePartner ? `<button class="cmd-btn cmd-danger" data-open-soc-modal="dispute" type="button">${esc(ru ? 'Разрешить конфликт' : 'Resolve Dispute')}</button>` : ''}
          ${showDating ? `<button class="cmd-btn" data-dating-quick-toggle="1" type="button">${esc(dp.active ? (ru ? 'Пауза анкеты' : 'Pause Dating') : (ru ? 'Включить анкету' : 'Enable Dating'))}</button>` : ''}
          ${showDating ? `<button class="cmd-btn ${primaryPartner ? '' : 'cmd-primary'}" data-open-soc-modal="dating" type="button">${esc(ru ? 'Знакомства и свахи' : 'Dating & Matchmaking')}</button>` : ''}
        </div>
      </div>
    </div>` : '';

  const renderContactCard = (c) => {
    const acts = Array.isArray(c.available_actions) ? c.available_actions : [];
    const btnHTML = [];
    if (c.alive !== false && c.person_id > 0) {
      // V32-UI-25: Cap inline contact card actions to 2 crisp buttons (+ Dossier click for full actions)
      btnHTML.push(`<button class="cmd-btn" data-soc-cmd="social_action" data-soc-payload="${esc(JSON.stringify({ target_id: c.person_id, kind: 'deepen_bond' }))}" type="button">${esc(ru ? 'Провести время' : 'Spend Time')}</button>`);
      const topCtxAct = acts.find((a) => a && a.kind !== 'deepen_bond' && a.enabled !== false)
        || acts.find((a) => a && a.kind !== 'deepen_bond');
      if (topCtxAct) {
        const lbl = resolveText(topCtxAct.title || humanizeEnum(topCtxAct.kind), '');
        if (topCtxAct.enabled === false) {
          btnHTML.push(lockedAction({
            label: lbl,
            shortReason: ru ? 'Недоступно' : 'Locked',
            reason: resolveText(topCtxAct.reason || topCtxAct.lock_reason || topCtxAct.blocked_reason, ru ? 'Действие пока недоступно' : 'Action currently unavailable'),
          }));
        } else {
          const isKeyRomantic = topCtxAct.kind === 'marry' || topCtxAct.kind === 'propose' || topCtxAct.kind === 'ask_out' || topCtxAct.kind === 'date_night';
          btnHTML.push(`<button class="cmd-btn ${isKeyRomantic ? 'cmd-primary' : ''}" data-soc-cmd="${esc(topCtxAct.command_type)}" data-soc-payload="${esc(JSON.stringify(topCtxAct.payload || {}))}" type="button">${esc(lbl)}</button>`);
        }
      } else if (isAdult) {
        btnHTML.push(`<button class="cmd-btn" data-soc-cmd="social_action" data-soc-payload="${esc(JSON.stringify({ target_id: c.person_id, kind: 'gift_support' }))}" type="button">${esc(ru ? 'Подарок' : 'Gift')}</button>`);
      }
    }
    const trustPct = Math.max(0, Math.min(100, Math.round(Number(c.strength || 0))));
    const compat = Math.round(Number(c.compatibility || 0));
    const compatCls = compat >= 75 ? 'pos' : compat >= 50 ? 'pill-subtle' : 'warn';
    const isBloodRel = familyRels.has(c.relation);
    const hasExplicitEmptyCompat = c.compatibility_label !== undefined && String(c.compatibility_label || '').trim() === '';
    const showCardCompat = c.alive !== false && !isBloodRel && compat > 0 && !hasExplicitEmptyCompat;
    const compatBadgeTitle = resolveText(c.compatibility_label || c.compat_tier_text, '');
    return `
      <div class="sub-card contact-card" data-contact-id="${esc(String(c.person_id || 0))}">
        <div class="kv-row">
          <span class="u-pointer" data-open-dossier="${esc(String(c.person_id || 0))}">
            <strong class="bold">${esc(resolveText(c.name, ''))}</strong>
            <span class="meta-inline">${esc(formatAge(c.age_years || 0, extra.lang || state.lang))}${c.city ? ` · ${esc(c.city)}` : ''}</span>
          </span>
          <span class="footer-btn-group">
            ${showCardCompat ? `<span class="pill ${compatCls}" title="${esc(compatBadgeTitle)}">${esc(ru ? 'Совместимость' : 'Compatibility')} ${compat}%</span>` : ''}
            <span class="pill ${romanceRels.has(c.relation) ? 'pill-accent' : ''}">${esc(resolveText(c.relation_text || humanizeEnum(c.relation), ''))}</span>
          </span>
        </div>
        ${c.alive !== false ? `
          <div class="kv-row small-note muted">
            <span>${esc(ru ? 'Доверие' : 'Closeness')} ${trustPct}%${c.romance ? ` · ${esc(ru ? 'Романтика' : 'Romance')} ${Math.round(c.romance)}%` : ''}${c.occupation ? ` · ${esc(c.occupation)}` : ''}</span>
            <button class="link-btn" data-open-dossier="${esc(String(c.person_id || 0))}" type="button">${esc(ru ? 'Досье' : 'Dossier')}</button>
          </div>
          <div class="bar-track"><div class="bar-fill accent" style="width:${trustPct}%"></div></div>
          ${btnHTML.length ? `<div class="action-row">${btnHTML.join('')}</div>` : ''}
        ` : `<div class="muted small-note">${esc(resolveText(c.death_cause, ru ? 'Ушёл из жизни' : 'Deceased'))}${c.death_year ? ` · ${c.death_year}` : ''}</div>`}
      </div>`;
  };

  // Redesigned 4-Card Social Circle Priority Selector (UP-77 / V32-L10N-19)
  const circleCards = [
    { key: 'family', name: ru ? 'Семья' : 'Family', bw: ru ? '+6% Нагрузка' : '+6% Load', decay: ru ? '-35% угасание семьи' : '-35% Family decay', net: ru ? 'Базовый шанс связей' : 'Base network odds' },
    { key: 'friends', name: ru ? 'Друзья' : 'Friends', bw: ru ? '+8% Нагрузка' : '+8% Load', decay: ru ? '-40% угасание друзей' : '-40% Friends decay', net: ru ? '+12% к шансам' : '+12% Network odds' },
    { key: 'work', name: ru ? 'Карьерная сеть' : 'Career Network', bw: ru ? '+14% Нагрузка' : '+14% Load', decay: ru ? '-30% угасание коллег' : '-30% Work decay', net: ru ? '+35% карьерных связей' : '+35% Career odds' },
    { key: 'useful', name: ru ? 'Сообщество' : 'Community', bw: ru ? '+10% Нагрузка' : '+10% Load', decay: ru ? '-15% общее угасание' : '-15% All decay', net: ru ? '+20% обществ. связей' : '+20% Civic odds' },
  ];
  const prioRu = { off: 'Выкл.', low: 'Низкий', norm: 'Обычный', normal: 'Обычный', high: 'Высокий' };
  const locPrio = (p) => (ru ? (prioRu[String(p || 'norm').toLowerCase()] || humanizeEnum(p)) : humanizeEnum(p));

  wrap.innerHTML = `
    ${spotlightHTML}
    <div class="card" id="social-hub-panel">
      <div class="section-header-row">
        <div class="sub-nav-inline">
          <button class="filter-pill ${curFilter === 'all' ? 'active' : ''}" data-soc-filter="all" type="button">${esc(ru ? 'Все' : 'All')} (${living.length})</button>
          <button class="filter-pill ${curFilter === 'family' ? 'active' : ''}" data-soc-filter="family" type="button">${esc(ru ? 'Семья' : 'Family')} (${familyList.length})</button>
          <button class="filter-pill ${curFilter === 'romance' ? 'active' : ''}" data-soc-filter="romance" type="button">${esc(ru ? 'Романтика' : 'Romantic')} (${romanceList.length})</button>
          <button class="filter-pill ${curFilter === 'friends' ? 'active' : ''}" data-soc-filter="friends" type="button">${esc(ru ? 'Друзья' : 'Friends')} (${friendsList.length})</button>
          <button class="filter-pill ${curFilter === 'work' ? 'active' : ''}" data-soc-filter="work" type="button">${esc(ru ? 'Работа / Наставники' : 'Work / Mentors')} (${workList.length})</button>
          ${rivalList.length ? `<button class="filter-pill ${curFilter === 'rivals' ? 'active' : ''}" data-soc-filter="rivals" type="button">${esc(ru ? 'Соперники' : 'Rivals')} (${rivalList.length})</button>` : ''}
          ${memorialList.length ? `<button class="filter-pill ${curFilter === 'memorial' ? 'active' : ''}" data-soc-filter="memorial" type="button">${esc(ru ? 'Память' : 'Memorial')} (${memorialList.length})</button>` : ''}
        </div>
        <div class="footer-btn-group">
          <input id="social-contact-search" class="text-input u-mw-180" data-filter-control="true" type="search" value="${esc(state.socialSearch || '')}" placeholder="${esc(ru ? 'Поиск контакта…' : 'Search contact…')}">
          <select id="social-sort-sel" class="compact-select" data-filter-control="true" aria-label="${esc(ru ? 'Сортировка' : 'Sort contacts')}">
            <option value="closeness" ${curSort === 'closeness' ? 'selected' : ''}>${esc(ru ? 'По близости' : 'Sort: Closeness')}</option>
            <option value="compatibility" ${curSort === 'compatibility' ? 'selected' : ''}>${esc(ru ? 'По совместимости' : 'Sort: Compatibility')}</option>
            <option value="age" ${curSort === 'age' ? 'selected' : ''}>${esc(ru ? 'По возрасту' : 'Sort: Age')}</option>
          </select>
        </div>
      </div>
      <div class="card-grid-2">
        ${filtered.map(renderContactCard).join('') || emptyState({ iconId: 'i-users', title: ru ? 'Контактов не найдено' : 'No contacts in this category yet' })}
      </div>
    </div>

    ${isAdult ? `
    <div class="card" id="social-circles-priority-panel">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${esc(ru ? 'Приоритет социальных кругов' : 'Social Circle Priority')}</strong>
          <div class="muted small-note">${esc(ru ? 'Определяет, на какой круг направляется основное время и нагрузка в месяц.' : 'Anchor your monthly social bandwidth. Adjusts Load, bond decay, and networking odds.')}</div>
        </div>
      </div>
      <div class="card-grid-4">
        ${circleCards.map((cc) => {
          const isHigh = (circlePriorities[cc.key] || 'norm') === 'high';
          return `
          <button class="priority-select-card ${isHigh ? 'active' : ''}" data-circle-prio="${cc.key}" data-circle-next="${isHigh ? 'norm' : 'high'}" type="button">
            <div class="kv-row"><strong>${esc(cc.name)}</strong>${isHigh ? `<span class="pill pos">${icon('check', 'ico-xs')}</span>` : `<span class="pill">${esc(locPrio(circlePriorities[cc.key] || 'norm'))}</span>`}</div>
            <div class="small-note num muted">${esc(cc.bw)}</div>
            <div class="small-note pos">${esc(cc.decay)}</div>
            <div class="small-note muted">${esc(cc.net)}</div>
          </button>`;
        }).join('')}
      </div>
    </div>` : ''}`;

  wrap.querySelectorAll('[data-soc-filter]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.socialFilter = btn.dataset.socFilter || 'all';
      renderRelationshipsDatingView(wrap, socialData, contacts, onApply, { ...extra, filter: state.socialFilter });
    });
  });
  const searchInp = wrap.querySelector('#social-contact-search');
  if (searchInp) {
    searchInp.addEventListener('input', () => {
      state.socialSearch = searchInp.value;
      renderRelationshipsDatingView(wrap, socialData, contacts, onApply, extra);
      const ag = wrap.querySelector('#social-contact-search');
      if (ag) { ag.focus(); ag.setSelectionRange(ag.value.length, ag.value.length); }
    });
  }
  const sortSel = wrap.querySelector('#social-sort-sel');
  if (sortSel) {
    sortSel.addEventListener('change', () => {
      state.socialSort = sortSel.value || 'closeness';
      renderRelationshipsDatingView(wrap, socialData, contacts, onApply, extra);
    });
  }
  const fpSpotlightBtn = wrap.querySelector('#btn-spotlight-family-plan');
  if (fpSpotlightBtn) {
    fpSpotlightBtn.addEventListener('click', () => {
      if (typeof extra.onOpenFamilyPlanning === 'function') {
        extra.onOpenFamilyPlanning(primaryPartner);
        return;
      }
      const fpm = (state.domainViews && state.domainViews.family_plan && state.domainViews.family_plan.meta) || {};
      openFamilyPlanningModal(fpm, true, onApply, extra.lang || state.lang);
    });
  }
  wrap.querySelectorAll('[data-dating-quick-toggle]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('manage_dating_profile', { action: 'toggle' }));
  });
  wrap.querySelectorAll('[data-open-dossier]').forEach((el) => {
    el.addEventListener('click', () => {
      const pid = Number(el.dataset.openDossier || 0);
      if (pid > 0 && typeof extra.onOpenPersonDossier === 'function') {
        extra.onOpenPersonDossier(pid);
      }
    });
  });
  wrap.querySelectorAll('[data-open-soc-modal]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const kind = btn.dataset.openSocModal;
      const target = kind === 'dispute' ? disputePartner : primaryPartner;
      openSocialActionModal(kind, m, target, onApply);
    });
  });
  wrap.querySelectorAll('[data-soc-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      let payload = {};
      try { payload = JSON.parse(btn.dataset.socPayload || '{}'); } catch { payload = {}; }
      onApply(btn.dataset.socCmd, payload);
    });
  });
  wrap.querySelectorAll('[data-circle-prio]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      onApply('set_social_priority', { circle: btn.dataset.circlePrio, priority: btn.dataset.circleNext || 'high' });
    });
  });
}
