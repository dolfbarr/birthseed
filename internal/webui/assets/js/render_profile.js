/* Profile & Identity, Split Health & Lifestyle, Mobility, Structured Relationships, Person Dossier & Interactive SVG Family Tree */

import { $, state } from './state.js';
import { esc, formatMoney, formatAge, formatMonths, renderSkeleton } from './format.js';
import { t, icon, humanizeEnum, infoTip, explainTypologyCode } from './i18n_ui.js';
import { infoPopover, confirmDialog } from './ui_kit.js';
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
  { id: 'running', en: 'Running', ru: 'Бег' },
  { id: 'painting', en: 'Painting', ru: 'Живопись' },
  { id: 'guitar', en: 'Guitar', ru: 'Гитара' },
  { id: 'chess', en: 'Chess', ru: 'Шахматы' },
  { id: 'cooking', en: 'Cooking', ru: 'Кулинария' },
  { id: 'photography', en: 'Photography', ru: 'Фотография' },
  { id: 'creative_writing', en: 'Creative Writing', ru: 'Писательство' },
  { id: 'coding_oss', en: 'Open-Source Coding', ru: 'Программирование' },
  { id: 'gardening', en: 'Gardening', ru: 'Садоводство' },
  { id: 'cycling', en: 'Cycling', ru: 'Велоспорт' },
  { id: 'swimming', en: 'Swimming', ru: 'Плавание' },
  { id: 'piano', en: 'Piano', ru: 'Фортепиано' },
  { id: 'yoga', en: 'Yoga', ru: 'Йога' },
  { id: 'woodworking', en: 'Woodworking', ru: 'Столярное дело' },
  { id: 'martial_arts', en: 'Martial Arts', ru: 'Единоборства' },
];

function traitTipHtml(label, ru) {
  return infoPopover({
    label,
    what: ru ? 'Личностная черта, влияющая на стресс, учёбу, отношения и случайные события.' : 'Personality trait shaping stress response, learning velocity, social warmth, and event outcomes.',
    formula: ru ? 'Активна постоянно и комбинируется с другими чертами и жизненным укладом.' : 'Applies continuously alongside innate attributes and lifestyle habits.',
    improve: ru ? 'Новые черты формируются через решения, обеты, хобби и длительный опыт.' : 'Earned traits develop organically through choices, vows, hobbies, and milestones.',
  });
}

function hobbyTipHtml(hb, ru) {
  const lbl = hb.label || humanizeEnum(hb.id);
  return infoPopover({
    label: lbl,
    what: ru ? `Увлечение (${hb.tier || 'базовый'} · мастерство ${Math.round(hb.skill || 0)}/100).` : `Active hobby (${hb.tier || 'Casual'} · mastery ${Math.round(hb.skill || 0)}/100).`,
    formula: ru ? 'Снижает стресс, даёт пассивное восстановление и открывает клубы, конкурсы и публикации.' : 'Eases monthly stress, builds mastery, and unlocks clubs, competitions, and published works.',
    improve: ru ? 'Повышайте уровень, посещайте клуб и участвуйте в соревнованиях в разделе «Образ жизни».' : 'Upgrade tier, attend hobby clubs, or enter competitions in the Lifestyle tab.',
  });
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
  const ru = extra.lang === 'ru';
  const darkMode = extra.darkMode !== false;
  const law = m.host_law || {};
  const innate = m.innate || {};
  const langs = (idData.items || []).filter((i) => i.kind === 'language');
  const traits = Array.isArray(m.traits) ? m.traits : [];
  const earned = Array.isArray(m.earned_traits) ? m.earned_traits : [];
  const congenital = Array.isArray(m.congenital_traits) ? m.congenital_traits : [];
  const hobbies = Array.isArray(m.hobbies) ? m.hobbies : [];
  const passports = Array.isArray(m.passports) ? m.passports : [];

  const age = Number(m.age_years || 0);
  const showAdultIdentity = m.show_adult_identity !== undefined ? Boolean(m.show_adult_identity) : age >= 13;
  const canEditIdentity = m.can_edit_identity !== undefined ? Boolean(m.can_edit_identity) : age >= 13;
  const birthRegistered = m.birth_registered !== false;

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
  const typExplain = typ ? explainTypologyCode(typ.archetype_code, extra.lang) : '';

  wrap.innerHTML = `
    <div class="card-grid-2">
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.identity'))}</strong>
          ${canEditIdentity ? `<button class="cmd-btn" data-prof-open="transition_step" type="button">${esc(t('prof.edit_identity'))}</button>` : ''}
        </div>
        <div class="kv-grid-2">
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.bio_sex'))}</span><span class="bold">${esc(m.bio_sex_label || humanizeEnum(m.bio_sex_id))}</span></div>
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.gender'))}</span><span class="bold">${esc(m.gender_label || humanizeEnum(m.gender_id))}</span></div>
          ${showAdultIdentity ? `<div class="kv-block"><span class="kpi-lbl">${esc(t('prof.orientation'))}</span><span class="pill pill-accent">${esc(m.orientation_label || humanizeEnum(m.orientation_id))}</span></div>` : ''}
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.pronouns'))}</span><span>${esc(m.pronoun_policy_label || humanizeEnum(m.pronoun_policy))}</span></div>
        </div>
        ${showAdultIdentity && law.summary_chip ? `<div class="pill ${law.public_expr_restricted ? 'pill-crit' : 'pos'} legal-pill">${esc(t('prof.legal'))}: ${esc(law.summary_chip)}</div>` : ''}
        <div class="kv-row divider-top"><span class="muted">${esc(t('prof.heritage'))}</span><span>${esc(m.heritage_inline || m.nationality || '—')}</span></div>
        <div class="kv-row"><span class="muted">${esc(t('prof.belief'))}</span><span>${esc(m.belief_summary || m.religion_label || '—')}</span></div>
        ${m.church_tax_notice ? `
          <div class="kv-row"><span class="warn small-note">${esc(m.church_tax_notice)}</span>
          ${m.can_church_tax_opt_out && age >= 16 ? `<button class="cmd-btn" data-prof-act="opt_out_church_tax" type="button">${esc(t('prof.opt_out_church'))}</button>` : ''}</div>` : ''}
      </div>

      <div class="card">
        <div class="section-title">${esc(t('prof.innate'))}</div>
        ${statBar(t('prof.intellect'), innate.intellect, innate.edu_soft_cap, ru ? 'Ускоряет обучение, поступление в вуз и сложные профессии.' : 'Governs study speed, university admissions, and analytical career ceiling.')}
        ${statBar(t('prof.physique'), innate.physique, 0, ru ? 'Поддерживает здоровье, выносливость и спортивные успехи.' : 'Supports vitality, physical endurance, and athletic performance.')}
        ${statBar(t('prof.charisma'), innate.charisma, innate.social_soft_cap, ru ? 'Улучшает переговоры, социальные связи и политический успех.' : 'Boosts interviews, salary negotiations, relationships, and leadership.')}
        ${statBar(t('prof.willpower'), innate.willpower, 0, ru ? 'Повышает устойчивость к стрессу, привычкам и выгоранию.' : 'Strengthens stress buffer, habit recovery, and vow discipline.')}
        ${statBar(t('prof.luck'), innate.luck, 0, ru ? 'Влияет на редкие удачные события и неожиданные шансы.' : 'Subtly improves serendipitous opportunities and rare windfalls.')}
        ${congenital.length ? `<div class="chip-row divider-top">${congenital.map((c) => `<span class="pill">${esc(c)}</span>`).join('')}</div>` : ''}
      </div>

      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.passports'))}</strong>
          <div class="action-row">
            ${!birthRegistered ? `<button class="cmd-btn" data-prof-open="register_birth" type="button">${esc(t('prof.register_birth'))}</button>` : ''}
            ${age >= 6 ? `<button class="cmd-btn" data-prof-open="take_language_course" type="button">${esc(t('prof.study_lang'))}</button>` : ''}
          </div>
        </div>
        <div class="kv-row"><span class="muted">${esc(t('prof.passports_lbl'))}</span><span class="bold">${esc(passports.join(', ') || m.nationality || '—')}</span></div>
        <div class="kv-row"><span class="muted">${esc(t('prof.tax_residency'))}</span><span>${esc(m.tax_residency_iso3 || '—')}${m.tax_regime_text ? ` · ${esc(m.tax_regime_text)}` : ''}</span></div>
        <div class="chip-row divider-top">
          ${langs.map((lg) => `<span class="pill ${lg.is_native ? 'pos' : lg.is_active ? 'pill-accent' : ''}">${esc(lg.name)}${lg.cefr ? `&nbsp;<strong>${esc(lg.cefr)}</strong>` : ''}</span>`).join('') || '<span class="muted">—</span>'}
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
            <span class="bold">${esc(m.lifestyle_label || humanizeEnum(m.lifestyle_tier))}</span>
            ${age >= 18 ? `<button class="link-btn" data-jump-lifestyle="1" type="button">${esc(ru ? 'Сменить' : 'Change')}</button>` : ''}
          </span>
        </div>
        <div class="chip-row">
          ${[...traits, ...earned].map((tr) => `<span class="trait-tip-chip"><span class="pill">${esc(tr)}</span>${traitTipHtml(tr, ru)}</span>`).join('') || `<span class="muted small-note">${esc(t('prof.no_traits'))}</span>`}
        </div>
        <div class="divider-top">
          <div class="kpi-lbl">${esc(t('prof.hobbies_lbl'))}</div>
          ${hobbies.map((hb) => `<div class="kv-row"><span class="kv-lbl-with-tip"><span>${esc(hb.label)}</span>${hobbyTipHtml(hb, ru)}</span><span class="muted">${esc(hb.tier)} · ${Math.round(hb.skill || 0)}</span></div>`).join('') || `<div class="muted small-note">${esc(t('prof.no_hobbies'))}</div>`}
        </div>
      </div>
    </div>

    ${typ ? `
      <div class="card" id="typology-compass-card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Поведенческая типология и эмблема' : 'Behavioral Typology & Botanical Emblem')}</strong>
          <span class="footer-btn-group">
            <span class="pill pill-accent typo-code-badge" title="${esc(typExplain)}">${esc(typ.archetype_code || '')} · ${esc(typ.archetype_name || '')}</span>
            ${infoPopover({ label: typ.archetype_name || typ.archetype_code || '', what: typExplain || typ.archetype_desc || '' })}
          </span>
        </div>
        ${typExplain ? `<div class="muted small-note">${esc(typExplain)}</div>` : ''}
        <div class="typology-layout">
          <div class="emblem-box">
            ${buildTypologyEmblemSVG(typ.axes, typ.aspiration ? typ.aspiration.axes : null, darkMode)}
            <div class="muted small-note u-center">${esc(typ.aspiration ? (ru ? 'Сплошной: прожитое · Пунктир: желаемое' : 'Solid: Lived · Dashed: Aspired') : (typ.archetype_code || ''))}</div>
          </div>
          <div class="typology-axes-col">
            <div class="small-note">${esc(typ.archetype_desc || '')}</div>
            ${(typ.axis_rows || []).map((ax) => {
              const v = Number(ax.value || 0);
              const pct = Math.max(0, Math.min(100, Math.round((v + 100) / 2)));
              return `
                <div class="axis-bar-block">
                  <div class="kv-row">
                    <span><strong>${esc(ax.name)}</strong><span class="meta-inline">${esc(ax.neg_label)} ↔ ${esc(ax.pos_label)}</span></span>
                    <span class="num bold">${v >= 0 ? '+' : ''}${v} <span class="pill">${esc(ax.pole_code)}</span></span>
                  </div>
                  <div class="axis-track"><div class="axis-center"></div><div class="axis-dot" style="left:${pct}%"></div></div>
                </div>`;
            }).join('')}
            ${typ.aspiration ? `<div class="sub-card divider-top">
              <div class="kv-row"><strong>${esc(ru ? 'Жизнь, которой я хочу' : 'The Life I Wish For')}</strong><span class="pill pos typo-code-badge" title="${esc(explainTypologyCode(typ.aspiration.archetype_code, extra.lang))}">${esc(typ.aspiration.archetype_code)} · ${esc(typ.aspiration.archetype_name)}</span></div>
              <div class="small-note">${esc(typ.aspiration.delta_narrative || '')}</div>
            </div>` : ''}
          </div>
        </div>
        ${aspPairs.length ? (age >= 13 ? `
          <details class="divider-top" id="bt-reflection-details">
            <summary class="bold u-pointer">${esc(ru ? 'Пройти парную рефлексию «Жизнь, которой я хочу» · 10 пар' : 'Take "The Life I Wish For" Pairwise Reflection · 10 Pairs')}</summary>
            <div class="bt-pairs-list" id="bt-pairs-form">
              ${aspPairs.map((p, idx) => {
                const prev = (typ.aspiration && Array.isArray(typ.aspiration.choices) && typ.aspiration.choices[idx]) || 0;
                return `
                  <div class="bt-pair-row">
                    <div class="small-note bold">${idx + 1}. ${esc(p.prompt)}</div>
                    <div class="bt-pair-btns">
                      <label class="bt-opt"><input type="radio" name="bt_pair_${idx}" value="-1" ${prev === -1 ? 'checked' : ''}><span>${esc(p.left_label)}</span></label>
                      <label class="bt-opt"><input type="radio" name="bt_pair_${idx}" value="1" ${prev === 1 ? 'checked' : ''}><span>${esc(p.right_label)}</span></label>
                    </div>
                  </div>`;
              }).join('')}
              <div class="action-row divider-top">
                <button id="btn-bt-submit" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить и наложить цветок желаний' : 'Fit & Overlay Aspired Flower')}</button>
              </div>
            </div>
          </details>` : `<div class="muted small-note divider-top" id="bt-reflection-locked">${icon('lock', 'ico-xs')} ${esc(ru ? 'Парная рефлексия «Жизнь, которой я хочу» открывается с 13 лет.' : '"The Life I Wish For" aspiration reflection unlocks at age 13.')}</div>`) : ''}
      </div>` : ''}

    ${age >= 6 && age < 18 ? `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.child_act'))}</strong>
          <span class="pill pill-accent">${esc(m.childhood_activity_label || (ru ? 'Не выбрано' : 'None'))}</span>
        </div>
        <div class="action-row">
          ${childActs.map((a) => `<button class="cmd-btn ${m.childhood_activity_id === a ? 'cmd-primary' : ''}" data-child-act="${a}" type="button">${esc(humanizeEnum(a))}</button>`).join('')}
        </div>
      </div>` : ''}

    ${(m.retired || age >= 65) ? `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.ret_pursuit'))}</strong>
          <span class="pill pill-accent">${esc(m.retirement_pursuit_label || (ru ? 'Не выбрано' : 'None'))}</span>
        </div>
        <div class="action-row">
          ${retPursuits.map((p) => `<button class="cmd-btn ${m.retirement_pursuit_id === p ? 'cmd-primary' : ''}" data-ret-pursuit="${p}" type="button">${esc(humanizeEnum(p))}</button>`).join('')}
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
  const btBtn = wrap.querySelector('#btn-bt-submit');
  if (btBtn && extra.onSaveAspiration) {
    btBtn.addEventListener('click', () => {
      const choices = [];
      for (let i = 0; i < 10; i++) {
        const sel = wrap.querySelector(`input[name="bt_pair_${i}"]:checked`);
        choices.push(sel ? Number(sel.value) : 0);
      }
      extra.onSaveAspiration(choices);
    });
  }
}

// Display-First Custom Goal Builder Modal (#dlg-custom-goal · UP-50 / UP-72)
export function openCustomGoalModal(onApply, lang = state.lang) {
  const dlg = $('dlg-custom-goal');
  const body = $('custom-goal-modal-body');
  const titleEl = $('dlg-custom-goal-title');
  if (!dlg || !body) return;
  const ru = lang === 'ru';
  const firstSpec = GOAL_METRIC_SPECS[0];
  if (titleEl) titleEl.textContent = ru ? 'Новая личная цель' : 'Add Custom Goal';
  body.innerHTML = `
    <label class="field-label" for="modal-goal-title"><span>${esc(ru ? 'Название цели' : 'Goal Name')}</span>
      <input id="modal-goal-title" class="text-input" type="text" maxlength="80" placeholder="${esc(ru ? 'Напр. Финансовая подушка…' : 'e.g. Reach €150,000 Net Worth…')}">
    </label>
    <label class="field-label" for="modal-goal-metric"><span>${esc(ru ? 'Показатель' : 'Metric')}</span>
      <select id="modal-goal-metric" class="select-input">
        ${GOAL_METRIC_SPECS.map((s) => `<option value="${esc(s.id)}">${esc(ru ? s.ru : s.en)}</option>`).join('')}
      </select>
    </label>
    <label class="field-label" for="modal-goal-target"><span id="modal-goal-target-lbl">${esc(ru ? `Целевое значение · ${firstSpec.unitRu}` : `Target Value · ${firstSpec.unitEn}`)}</span>
      <input id="modal-goal-target" class="text-input" type="number" min="${firstSpec.min}" max="${firstSpec.max}" value="${firstSpec.def}" placeholder="${esc(ru ? firstSpec.phRu : firstSpec.phEn)}">
    </label>
    <div class="modal-btn-row modal-btn-end divider-top">
      <button class="cmd-btn" data-close="dlg-custom-goal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-modal-goal-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить цель' : 'Save Goal')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const metricSel = body.querySelector('#modal-goal-metric');
  const targetInp = body.querySelector('#modal-goal-target');
  const targetLbl = body.querySelector('#modal-goal-target-lbl');
  if (metricSel && targetInp && targetLbl) {
    metricSel.addEventListener('change', () => {
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metricSel.value) || firstSpec;
      targetLbl.textContent = ru ? `Целевое значение · ${spec.unitRu}` : `Target Value · ${spec.unitEn}`;
      targetInp.min = String(spec.min);
      targetInp.max = String(spec.max);
      targetInp.value = String(spec.def);
      targetInp.placeholder = ru ? spec.phRu : spec.phEn;
    });
  }
  const saveBtn = body.querySelector('#btn-modal-goal-save');
  if (saveBtn) {
    saveBtn.addEventListener('click', () => {
      const title = ((body.querySelector('#modal-goal-title') || {}).value || '').trim();
      const metric = (body.querySelector('#modal-goal-metric') || {}).value || 'savings_usd';
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metric) || firstSpec;
      const target = Number((body.querySelector('#modal-goal-target') || {}).value || spec.def);
      const finalTitle = title || (ru ? `${spec.ru}: ${target}` : `${spec.en}: ${target}`);
      if (onApply) onApply('add_custom_goal', { title: finalTitle, metric_kind: metric, target_value: Math.max(1, target) });
      dlg.close();
    });
  }
  if (!dlg.open) dlg.showModal();
}

// A. Dedicated Health & Clinical Care Panel (UP-66 / UP-57 / UP-69)
export function renderHealthView(wrap, idData, subsData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = (extra.lang || state.lang) === 'ru';
  if (!idData && !subsData) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const ov = (state.bundle && state.bundle.overview) || {};
  const vs = (state.bundle && state.bundle.vital_status) || {};
  const age = Number((idData && idData.meta && idData.meta.age_years) ?? ov.age_years ?? 0);
  const hp = Math.round(Number(ov.health ?? 85));
  const bioAge = Number(vs.bio_age || age || 0);
  const bioDelta = Number(vs.bio_age_delta ?? vs.bio_age_offset ?? 0);
  const bioCls = bioDelta <= 0 ? 'pos' : bioDelta >= 4 ? 'neg' : 'warn';
  const habits = (idData && idData.meta && idData.meta.habits) || [];
  const subs = (subsData && subsData.items) || [];
  const activePlans = subs.filter((s) => s.group === 'active');
  const catPlans = subs.filter((s) => s.group === 'catalog');
  const hcRegime = (subsData && subsData.meta && subsData.meta.healthcare_regime) || '';

  const hpStatusLabel = hp >= 80
    ? (ru ? 'Отличное' : 'Optimal')
    : hp >= 55
      ? (ru ? 'Стабильное' : 'Stable')
      : (ru ? 'Требует внимания' : 'Needs Care');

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
              <div class="bold">${esc(ru ? `Биовозраст ${bioAge.toFixed(1)} г.` : `Effective Bio-Age ${bioAge.toFixed(1)}y`)} · <span class="${bioCls}">${bioDelta >= 0 ? '+' : ''}${bioDelta.toFixed(1)}${ru ? ' г.' : 'y'}</span></div>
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
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Стресс' : 'Stress')}</div><div class="kpi-val">${Math.round(Number(ov.stress ?? 20))}/100</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Режим медицины' : 'Health System')}</div><div class="kpi-val-text">${esc(hcRegime || (ru ? 'Стандарт' : 'Standard'))}</div></div>
        </div>
      </div>

      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${icon('shield', 'ico-xs')} ${esc(ru ? 'Медицинская страховка и планы' : 'Health Insurance & Plans')}</strong>
          <span class="pill">${activePlans.length} ${esc(ru ? 'акт.' : 'active')}</span>
        </div>
        ${activePlans.map((p) => `
          <div class="kv-row">
            <span class="bold">${esc(p.name)}<span class="meta-inline">${esc(p.upkeep)}</span></span>
            <button class="cmd-btn" data-cancel-sub="${esc(p.entity_id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>
          </div>`).join('') || `<p class="muted small-note">${esc(ru ? 'Дополнительных частных планов пока нет.' : 'No active private plans or subscriptions.')}</p>`}
        ${catPlans.filter((p) => !p.owned).slice(0, 5).map((p) => `
          <div class="kv-row">
            <span>${esc(p.name)}<span class="meta-inline">${esc(formatMoney(p.upkeep))}/${esc(ru ? 'мес.' : 'mo')}</span></span>
            <button class="cmd-btn cmd-primary" data-buy-sub="${esc(p.def_id)}" ${p.blocked || age < 18 ? 'disabled' : ''} type="button">${esc(ru ? 'Оформить' : 'Enroll')}</button>
          </div>`).join('')}
      </div>
    </div>

    <div class="card" id="clinical-checkups-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Клинические обследования, скрининги и терапия' : 'Clinical Checkups, Screenings & Interventions')}</strong>
        <span class="muted small-note">${esc(ru ? 'Профилактика, диагностика и уход' : 'Preventive & clinical interventions')}</span>
      </div>
      <div class="action-row">
        ${age >= 18 ? `<button class="cmd-btn cmd-primary" data-health-cmd="preventive_screening" type="button">${esc(ru ? 'Годовой чекап' : 'Annual Physical')}</button>` : ''}
        <button class="cmd-btn" data-clinic-workup="symptom_workup" type="button">${esc(ru ? 'Диагностика симптомов' : 'Clinic Workup')}</button>
        <button class="cmd-btn" data-clinic-workup="dental_checkup" type="button">${esc(ru ? 'Стоматолог' : 'Dental Checkup')}</button>
        <button class="cmd-btn" data-clinic-workup="glasses" type="button">${esc(ru ? 'Очки / зрение' : 'Vision / Glasses')}</button>
        ${age >= 18 ? `<button class="cmd-btn" data-clinic-workup="lasik" type="button">${esc(ru ? 'Лазерная коррекция' : 'LASIK Vision')}</button>` : ''}
        ${age >= 30 ? `<button class="cmd-btn" data-cancer-screen="colonoscopy" type="button">${esc(ru ? 'Онкоскрининг' : 'Cancer Screening')}</button>` : ''}
        ${age >= 25 ? `<button class="cmd-btn" data-health-cmd="biotech_therapy" type="button">${esc(ru ? 'Биотех-терапия долголетия' : 'Biotech Longevity Therapy')}</button>` : ''}
        <button class="cmd-btn" data-health-cmd="request_accommodation" type="button">${esc(ru ? 'Адаптация на работе / учёбе' : 'Request Accommodation')}</button>
        <button class="cmd-btn" data-health-cmd="toggle_psych_med" type="button">${esc(ru ? 'Психотерапевтические препараты' : 'Toggle Psych Meds')}</button>
        ${age >= 16 ? `<button class="cmd-btn" data-health-cmd="toggle_hrt" type="button">${esc(ru ? 'Гормональная терапия (HRT)' : 'Toggle HRT')}</button>` : ''}
        ${age >= 18 ? `<button class="cmd-btn" data-organ-donor="opt_in" type="button">${esc(ru ? 'Донор органов: согласие' : 'Organ Donor: Opt In')}</button>` : ''}
        ${age >= 65 ? `<button class="cmd-btn" data-health-cmd="elect_palliative_care" type="button">${esc(ru ? 'Паллиативная помощь' : 'Palliative Directive')}</button>` : ''}
      </div>
      <div class="form-row divider-top">
        <label class="field-label-inline" for="health-sleep-sel"><span>${esc(ru ? 'Качество сна' : 'Sleep Routine')}</span>
          <select id="health-sleep-sel" class="compact-select">
            <option value="0.5">${esc(ru ? 'Средний' : 'Moderate')}</option>
            <option value="0.8" selected>${esc(ru ? 'Хороший' : 'Healthy')}</option>
            <option value="1.0">${esc(ru ? 'Идеальный' : 'Optimal')}</option>
          </select>
        </label>
        <label class="field-label-inline" for="health-diet-sel"><span>${esc(ru ? 'Питание' : 'Diet Routine')}</span>
          <select id="health-diet-sel" class="compact-select">
            <option value="0.5">${esc(ru ? 'Обычное' : 'Standard')}</option>
            <option value="0.8" selected>${esc(ru ? 'Сбалансированное' : 'Balanced')}</option>
            <option value="1.0">${esc(ru ? 'Строгое ЗОЖ' : 'Optimal Nutrition')}</option>
          </select>
        </label>
        <button id="btn-save-routine-habits" class="cmd-btn" type="button">${esc(ru ? 'Обновить режим сна и питания' : 'Update Sleep & Diet')}</button>
      </div>
    </div>

    <div class="card-grid-2">
      <div class="card">
        <div class="section-title">${esc(ru ? 'Ментальное здоровье и восстановление' : 'Mental Health & Restorative Leave')}</div>
        <div class="action-row">
          ${age >= 16 ? `<button class="cmd-btn cmd-primary" data-health-cmd="attend_therapy" type="button">${esc(ru ? 'Сеанс психотерапии' : 'Therapy Session')}</button>` : ''}
          ${age >= 18 ? `<button class="cmd-btn" data-health-cmd="take_vacation" type="button">${esc(ru ? 'Восстановительный отпуск' : 'Restorative Vacation')}</button>` : ''}
          ${age >= 18 ? `<button class="cmd-btn" data-health-cmd="end_sabbatical_early" type="button">${esc(ru ? 'Выйти из саббатикала' : 'End Sabbatical Early')}</button>` : ''}
          <button class="cmd-btn" data-health-cmd="distance_peer" type="button">${esc(ru ? 'Дистанцироваться от токсичного окружения' : 'Distance Toxic Peer')}</button>
        </div>
      </div>

      <div class="card">
        <div class="section-title">${esc(ru ? 'Привычки и программы реабилитации' : 'Habits & Rehab Recovery')}</div>
        ${habits.map((h) => `
          <div class="kv-row">
            <span>${esc(h.label)}<span class="meta-inline">${esc(h.stage_text)}</span></span>
            <div class="action-row">
              <button class="cmd-btn" data-quit-habit="${esc(h.kind)}" type="button">${esc(ru ? 'Бросить' : 'Quit')}</button>
              <button class="cmd-btn" data-rehab-kind="${esc(h.kind)}" data-rehab-mode="outpatient" type="button">${esc(ru ? 'Амбулаторно' : 'Outpatient')}</button>
              <button class="cmd-btn cmd-primary" data-rehab-kind="${esc(h.kind)}" data-rehab-mode="inpatient" type="button">${esc(ru ? 'Стационар' : 'Inpatient Rehab')}</button>
            </div>
          </div>`).join('') || `<p class="muted small-note">${esc(ru ? 'Активных зависимостей нет.' : 'No active substance habits.')}</p>`}
      </div>
    </div>`;

  wrap.querySelectorAll('[data-health-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cmd = btn.dataset.healthCmd;
      if (cmd === 'request_accommodation') onApply('request_accommodation', { mode: 'workplace_iep' });
      else if (cmd === 'elect_palliative_care') onApply('elect_palliative_care', { elect_hospice: true, advance_directive_dnr: false });
      else if (cmd === 'toggle_psych_med') onApply('toggle_psych_med', { enable: true });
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
  const habitSave = wrap.querySelector('#btn-save-routine-habits');
  if (habitSave && onApply) {
    habitSave.addEventListener('click', () => {
      const sleep_quality = Number((wrap.querySelector('#health-sleep-sel') || {}).value || 0.8);
      const diet_quality = Number((wrap.querySelector('#health-diet-sel') || {}).value || 0.8);
      onApply('update_routine_habits', { sleep_quality, diet_quality });
    });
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

// B. Dedicated Lifestyle, Weekly Rhythm, Hobbies, Pets & Personal Goals Panel (UP-66 / UP-75 / UP-72 / UP-69 / UP-16)
export function renderLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = (extra.lang || state.lang) === 'ru';
  if (!idData && !lifeOpts && !extra.agency_rhythm) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const idMeta = (idData && idData.meta) || {};
  const age = Number(idMeta.age_years || (state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const opts = (lifeOpts && lifeOpts.items) || [];
  const subs = (subsData && subsData.items) || [];
  const activePlans = subs.filter((s) => s.group === 'active');
  const ar = (extra.agency_rhythm && extra.agency_rhythm.meta) || {};
  const sanc = (extra.sanctuary && extra.sanctuary.meta) || {};
  const blocks = Array.isArray(ar.routine_blocks) && ar.routine_blocks.length === 6 ? ar.routine_blocks.map(Number) : [10, 10, 6, 5, 5, 4];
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
  const passions = Array.isArray(sanc.passion_projects) ? sanc.passion_projects : [];
  const passionOpts = Array.isArray(sanc.passion_options) ? sanc.passion_options : [];
  const collections = Array.isArray(sanc.collections) ? sanc.collections : [];
  const hobbies = Array.isArray(idMeta.hobbies) ? idMeta.hobbies : [];
  const loadWord = ru ? 'Нагрузка' : 'Load';
  const curYouthPolicy = idMeta.youth_allowance_policy_id || 'balanced';

  // 1. Living Standard (18+) OR Youth Pocket Money Policy (6-17, UP-16)
  const lifestyleCardHTML = age >= 18 ? `
    <div class="card" id="lifestyle-tier-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Уровень жизни и ежемесячный бюджет' : 'Living Standard & Monthly Lifestyle Tier')}</strong>
        <span class="pill pill-accent">${esc(idMeta.lifestyle_label || humanizeEnum(idMeta.lifestyle_tier))}</span>
      </div>
      <div class="card-grid-3">
        ${opts.map((o) => {
          const unaffordable = Boolean(o.unaffordable) && o.tier !== 'frugal';
          const disabled = o.current || unaffordable;
          const btnLbl = o.current
            ? (ru ? 'Активен' : 'Active')
            : unaffordable
              ? (ru ? 'Недостаточно средств' : 'Insufficient Cash')
              : (ru ? 'Выбрать' : 'Select');
          const cleanCue = `${o.health_cue || ''} ${o.rep_cue || ''}`.replace(/^0\s+/g, '').trim();
          return `
          <div class="sub-card ${o.current ? 'selected-card' : ''}">
            <div class="kv-row"><strong class="${o.current ? 'accent' : ''}">${esc(o.label)}</strong><span class="num bold">${esc(o.monthly_cost)}</span></div>
            <div class="muted small-note">${esc(loadWord)} ${o.bw_cost} ${infoTip('tip.bw')} · ${esc(ru ? 'Стресс' : 'Stress')} ${o.stress_delta >= 0 ? '+' : ''}${o.stress_delta}</div>
            ${cleanCue ? `<div class="small-note">${esc(cleanCue)}</div>` : ''}
            <button class="cmd-btn ${o.current ? 'cmd-primary' : ''}" data-set-lifestyle="${esc(o.tier)}" ${disabled ? 'disabled' : ''} type="button">${esc(btnLbl)}</button>
          </div>`;
        }).join('') || `<p class="muted small-note">${esc(ru ? 'Уровни жизни не загружены.' : 'No lifestyle tiers loaded.')}</p>`}
      </div>
    </div>` : (age >= 6 ? `
    <div class="card" id="youth-allowance-policy-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Карманные деньги · стратегия (6–17 лет)' : 'Youth Pocket Money Policy (Ages 6–17)')}</strong>
        <span class="pill pill-accent">${esc(idMeta.youth_allowance_policy_label || humanizeEnum(curYouthPolicy))}</span>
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
            <button class="cmd-btn ${curYouthPolicy === pid ? 'cmd-primary' : ''}" data-youth-policy="${pid}" ${curYouthPolicy === pid ? 'disabled' : ''} type="button">${esc(curYouthPolicy === pid ? (ru ? 'Выбрано' : 'Active') : (ru ? 'Выбрать' : 'Select'))}</button>
          </div>`).join('')}
      </div>
    </div>` : '');

  // 2. Interactive 40-Block Weekly Life Rhythm
  const slotCols = ['var(--accent)', 'var(--secondary)', 'var(--warning)', 'var(--positive)', 'var(--chart-4)', 'var(--chart-6)'];
  const buildVisualBlocks = (arr) => {
    const out = [];
    arr.forEach((cnt, idx) => {
      for (let k = 0; k < Math.max(0, Math.min(40, cnt)); k++) {
        if (out.length < 40) out.push(`<div class="rhythm-cell" style="background:${slotCols[idx % slotCols.length]}" title="${esc(slotLabels[idx])}"></div>`);
      }
    });
    while (out.length < 40) out.push('<div class="rhythm-cell rhythm-cell-empty"></div>');
    return out.join('');
  };

  const rhythmCardHTML = `
    <div class="card" id="life-rhythm-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Недельный ритм жизни · 40 блоков' : 'Weekly Life Rhythm · 40 Blocks')}</strong>
        <span class="pill pill-accent" id="rhythm-total-pill">${blocks.reduce((a, b) => a + b, 0)}/40 · ${esc(loadWord)} ${ar.rhythm_bw || 14} ${infoTip('tip.bw')}</span>
      </div>
      <div class="rhythm-40-strip" id="rhythm-40-strip" aria-hidden="true">${buildVisualBlocks(blocks)}</div>
      <div class="action-row">
        ${['grind_career', 'upskill', 'network', 'scout_deals', 'recover'].map((pf) => `<button class="cmd-btn" data-rhythm-preset="${pf}" type="button">${esc(t('focus.' + pf, humanizeEnum(pf)))}</button>`).join('')}
        ${ar.custom_rhythm_active ? `<button class="cmd-btn" data-rhythm-reset="1" type="button">${esc(ru ? 'Сброс к фокусу' : 'Default Focus')}</button>` : ''}
      </div>
      <div class="rhythm-grid">
        ${blocks.map((val, idx) => `
          <label class="rhythm-row">
            <span class="small-note"><i class="leg-dot u-dot-mr" style="background:${slotCols[idx % slotCols.length]}"></i>${esc(slotLabels[idx])}</span>
            <input type="range" min="0" max="28" value="${val}" data-rhythm-slot="${idx}">
            <span class="num bold" data-rhythm-val="${idx}">${val}</span>
          </label>`).join('')}
      </div>
      <div class="action-row divider-top">
        <button id="btn-apply-rhythm" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить ритм · 40' : 'Apply Weekly Rhythm · 40')}</button>
        ${moodlets.length ? `<div class="moodlet-strip">${moodlets.map((m) => `<span class="pill ${Number(m.valence || 0) >= 0 ? 'pos' : 'warn'}">${esc(m.label)} · ${esc(formatMonths(m.months_left, extra.lang))}</span>`).join('')}</div>` : ''}
      </div>
    </div>`;

  // 3. Wishes, Fears & Personal Goals (Display-First Modal Builder UP-72 — eliminates .goal-builder-grid overflow!)
  const agencyCardHTML = `
    <div class="card-grid-2" id="agency-wishes-vows-card">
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
            <span><span class="pill ${w.kind === 'fear' ? 'warn' : 'pill-accent'}">${esc(w.kind === 'fear' ? (ru ? 'Страх' : 'Fear') : (ru ? 'Желание' : 'Wish'))}</span> ${esc(w.label)}<span class="meta-inline">${esc(formatMonths(w.months_left, extra.lang))}</span></span>
            <span class="footer-btn-group">
              ${w.kind === 'fear' && !w.confronted && age >= 18 ? `<button class="cmd-btn cmd-primary" data-confront-fear="${esc(w.id)}" type="button">${esc(ru ? 'Преодолеть' : 'Confront')}</button>` : ''}
              <button class="cmd-btn icon-only" data-dismiss-whim="${esc(w.id)}" type="button" aria-label="${esc(ru ? 'Скрыть' : 'Dismiss')}">${icon('x', 'ico-xs')}</button>
            </span>
          </div>`).join('') : `<p class="muted small-note">${esc(ru ? 'Новые желания появятся в следующем месяце.' : 'Rolling wishes appear as life unfolds.')}</p>`}
        ${goals.length ? `
          <div class="divider-top form-stack">
            <div class="kpi-lbl">${esc(ru ? 'Активные личные цели' : 'Active Custom Goals')}</div>
            ${goals.map((g) => `<div class="sub-card"><div class="kv-row"><strong>${esc(g.title)}</strong><span class="pill ${g.completed ? 'pos' : ''}">${g.completed ? icon('check', 'ico-xs') : (g.deadline_left ? esc(formatMonths(g.deadline_left, extra.lang)) : esc(ru ? 'Активна' : 'Active'))}</span></div><div class="muted small-note">${esc(g.metric_label)} ≥ ${g.target_value}</div></div>`).join('')}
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
              <div class="bold">${esc(v.name)} ${v.active ? `<span class="pill pos">${esc(formatMonths(v.sustained_months, extra.lang))}</span>` : ''}</div>
              <div class="muted small-note">${esc(v.desc)}</div>
            </div>
            <div>
              ${!v.active
                ? `<button class="cmd-btn" data-take-vow="${esc(v.id)}" type="button">${esc(ru ? 'Принять' : 'Adopt')}</button>`
                : v.pending_crossroads
                  ? `<div class="action-row"><button class="cmd-btn cmd-primary" data-resolve-vow="${esc(v.id)}" data-vow-res="make_amends" type="button">${esc(ru ? 'Искупить' : 'Amends')}</button><button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button></div>`
                  : `<button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button>`}
            </div>
          </div>`).join('') || `<p class="muted small-note">—</p>`}
      </div>` : ''}
    </div>`;

  // 4. Hobbies & Clubs Card + Pets Card (UP-69 direct UI!)
  const hobbiesAndPetsHTML = `
    <div class="card-grid-2" id="hobbies-pets-grid">
      <div class="card" id="hobbies-clubs-card">
        <div class="section-header-row">
          <strong class="card-title">${icon('spark', 'ico-xs')} ${esc(ru ? 'Хобби и клубы' : 'Hobbies & Clubs')}</strong>
          <span class="pill">${hobbies.length} ${esc(ru ? 'акт.' : 'active')}</span>
        </div>
        ${hobbies.length ? hobbies.map((hb) => `
          <div class="sub-card">
            <div class="kv-row">
              <span class="kv-lbl-with-tip"><strong>${esc(hb.label)}</strong>${hobbyTipHtml(hb, ru)}</span>
              <span class="pill pill-accent">${esc(hb.tier)} · ${Math.round(hb.skill || 0)}/100</span>
            </div>
            <div class="action-row divider-top">
              <button class="cmd-btn" data-hobby-cmd="upgrade_hobby_tier" data-hobby-id="${esc(hb.id)}" type="button">${esc(ru ? 'Повысить ур.' : 'Upgrade Tier')}</button>
              <button class="cmd-btn" data-hobby-cmd="attend_hobby_club" data-hobby-id="${esc(hb.id)}" type="button">${esc(ru ? 'Клуб' : 'Club')}</button>
              <button class="cmd-btn" data-hobby-cmd="enter_competition" data-hobby-id="${esc(hb.id)}" type="button">${esc(ru ? 'Конкурс' : 'Compete')}</button>
              <button class="cmd-btn" data-hobby-cmd="publish_work" data-hobby-id="${esc(hb.id)}" type="button">${esc(ru ? 'Опубликовать' : 'Publish')}</button>
              <button class="cmd-btn cmd-ghost" data-hobby-cmd="drop_hobby" data-hobby-id="${esc(hb.id)}" type="button">${esc(ru ? 'Бросить' : 'Drop')}</button>
            </div>
          </div>`).join('') : `<p class="muted small-note">${esc(ru ? 'Выберите хобби, чтобы снижать стресс и открывать клубы.' : 'Pick a hobby to ease stress, gain mastery, and join clubs.')}</p>`}
        <div class="form-row divider-top">
          <select id="hobby-start-sel" class="select-input" aria-label="${esc(ru ? 'Новое хобби' : 'Start Hobby')}">
            ${POPULAR_HOBBIES.map((h) => `<option value="${esc(h.id)}">${esc(ru ? h.ru : h.en)}</option>`).join('')}
          </select>
          <button id="btn-start-hobby" class="cmd-btn cmd-primary" type="button">${icon('plus', 'ico-xs')} ${esc(ru ? 'Начать хобби' : 'Start Hobby')}</button>
        </div>
      </div>

      <div class="card" id="pets-companions-card">
        <div class="section-header-row">
          <strong class="card-title">${icon('paw', 'ico-xs')} ${esc(ru ? 'Питомцы' : 'Pets & Companions')}</strong>
        </div>
        <div class="muted small-note">${esc(ru ? 'Питомцы снижают ежемесячный стресс и дарят тепло дома. Можно взять из приюта, дрессировать или переименовать.' : 'Companions ease monthly stress and brighten daily life. Adopt from a shelter, train obedience/therapy, or rename.')}</div>
        ${age >= 16 ? `
        <div class="form-row divider-top">
          <select id="pet-species-sel" class="compact-select" aria-label="${esc(ru ? 'Вид питомца' : 'Pet Species')}">
            <option value="dog">${esc(ru ? 'Собака' : 'Dog')}</option>
            <option value="cat">${esc(ru ? 'Кошка' : 'Cat')}</option>
            <option value="bird">${esc(ru ? 'Птица' : 'Bird')}</option>
            <option value="small_pet">${esc(ru ? 'Мелкий питомец' : 'Small Pet')}</option>
            <option value="horse">${esc(ru ? 'Лошадь' : 'Horse')}</option>
          </select>
          <select id="pet-origin-sel" class="compact-select" aria-label="${esc(ru ? 'Происхождение' : 'Origin')}">
            <option value="shelter">${esc(ru ? 'Приют' : 'Shelter')}</option>
            <option value="breeder">${esc(ru ? 'Питомник' : 'Breeder')}</option>
          </select>
          <button id="btn-adopt-pet" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Завести' : 'Adopt Pet')}</button>
        </div>
        <div class="action-row divider-top">
          <button class="cmd-btn" data-train-pet="obedience" type="button">${esc(ru ? 'Дрессировка' : 'Train Obedience')}</button>
          <button class="cmd-btn" data-train-pet="therapy_cert" type="button">${esc(ru ? 'Серт. терапевта' : 'Therapy Cert')}</button>
          <button class="cmd-btn" data-train-pet="enter_show" type="button">${esc(ru ? 'Выставка' : 'Enter Show')}</button>
        </div>
        <div class="form-row divider-top">
          <input id="pet-rename-input" class="text-input" type="text" maxlength="24" placeholder="${esc(ru ? 'Новая кличка питомца…' : 'Rename active pet…')}">
          <button id="btn-rename-pet" class="cmd-btn" type="button">${esc(ru ? 'Переименовать' : 'Rename')}</button>
        </div>` : `<div class="muted small-note divider-top">${icon('lock', 'ico-xs')} 16+</div>`}
      </div>
    </div>`;

  // 5. Signature Personal Rituals (with (i) infoPopovers UP-75)
  const ritualsCardHTML = `
    <div class="card" id="personal-rituals-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Личные ритуалы · 1–2 ед. нагрузки' : 'Daily Rituals · 1–2 Load')} ${infoTip('tip.bw')}</strong>
        <span class="muted small-note">${esc(ru ? 'Формируют главу «Как они жили»' : 'Shapes "How They Lived" Memoir')}</span>
      </div>
      <div class="card-grid-2">
        ${rituals.map((r) => {
          const avail = r.active || r.available !== false;
          const lockTxt = r.lock_reason || '';
          return `
          <div class="sub-card ${r.active ? 'selected-card' : ''}">
            <div class="kv-row">
              <span class="kv-lbl-with-tip"><strong class="${r.active ? 'accent' : ''}">${esc(r.name)}</strong>${infoPopover({ label: r.name, what: r.desc || '', formula: `${loadWord} ${r.bandwidth} · ${r.cost_text}` })}</span>
              <span class="pill">${esc(loadWord)} ${r.bandwidth} · ${esc(r.cost_text)}</span>
            </div>
            <div class="muted small-note">${esc(r.desc)}</div>
            <button class="cmd-btn ${r.active ? 'cmd-primary' : ''}" data-toggle-ritual="${esc(r.id)}" ${avail ? '' : 'disabled'} title="${esc(lockTxt)}" type="button">${esc(r.active ? (ru ? 'Активен' : 'Active') : (avail ? (ru ? 'Начать' : 'Start') : (lockTxt || (ru ? 'Недоступно' : 'Locked'))))}</button>
          </div>`;
        }).join('') || ''}
      </div>
    </div>`;

  // 6. Magnum Opus Passion Projects & Collections (18+)
  const passionColHTML = age >= 18 ? `
    <div class="card-grid-2" id="passion-collections-card">
      <div class="card">
        <div class="section-title">${esc(ru ? 'Проекты дела жизни' : 'Magnum Opus Passion Projects')}</div>
        ${passions.map((p) => `
          <div class="sub-card">
            <div class="kv-row"><strong>${esc(p.title || p.name)}</strong><span class="pill ${p.completed ? 'pos' : 'pill-accent'}">${p.completed ? esc(ru ? 'Реликвия' : 'Heirloom') : `${p.progress_months}/${p.target_months} ${esc(ru ? 'мес.' : 'm')}`}</span></div>
            ${p.inscription ? `<div class="muted small-note">“${esc(p.inscription)}”</div>` : ''}
            ${!p.completed ? `<button class="cmd-btn cmd-primary" data-advance-passion="${esc(p.id)}" type="button">${esc(ru ? 'Продвинуть проект' : 'Workshop Sprint')}</button>` : ''}
          </div>`).join('')}
        <div class="action-row divider-top">
          ${passionOpts.slice(0, 5).map((opt) => `<button class="cmd-btn" data-start-passion="${esc(opt.kind)}" type="button">${esc(opt.name)} · ${esc(opt.cost_text)}</button>`).join('')}
        </div>
      </div>

      <div class="card">
        <div class="section-title">${esc(ru ? 'Коллекции и личная галерея · 5/5' : 'Themed Collections & Gallery · 5/5')}</div>
        ${collections.slice(0, 7).map((col) => {
          const nextPiece = (col.pieces || []).find((pc) => !pc.owned);
          return `
            <div class="kv-row">
              <div>
                <div class="bold">${esc(col.name)} <span class="pill ${col.completed ? 'pos' : ''}">${col.owned_count}/${col.total_count}</span></div>
                <div class="muted small-note">${nextPiece ? `${esc(nextPiece.name)} · ${esc(nextPiece.price_text)}` : (col.museum_loan ? esc(ru ? 'В музейной галерее' : 'On Museum Loan') : esc(ru ? 'Коллекция собрана' : 'Set Complete'))}</div>
              </div>
              <div>
                ${nextPiece ? `<button class="cmd-btn" data-acq-col="${esc(col.id)}" data-acq-piece="${esc(nextPiece.piece_id)}" type="button">${esc(ru ? 'Купить' : 'Acquire')}</button>` : ''}
                ${col.completed && !col.museum_loan ? `<button class="cmd-btn cmd-primary" data-loan-col="${esc(col.id)}" type="button">${esc(ru ? 'В музей' : 'Museum Loan')}</button>` : ''}
              </div>
            </div>`;
        }).join('') || ''}
      </div>
    </div>` : '';

  const activeSubsStrip = age >= 18 && activePlans.length ? `
    <div class="card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Активные подписки' : 'Active Recurring Subscriptions')}</strong>
        <span class="pill">${activePlans.length}</span>
      </div>
      ${activePlans.map((p) => `<div class="kv-row"><span>${esc(p.name)}<span class="meta-inline">${esc(p.upkeep)}</span></span><button class="cmd-btn" data-cancel-sub="${esc(p.entity_id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button></div>`).join('')}
    </div>` : '';

  wrap.innerHTML = `
    ${lifestyleCardHTML}
    ${rhythmCardHTML}
    ${agencyCardHTML}
    ${hobbiesAndPetsHTML}
    ${ritualsCardHTML}
    ${passionColHTML}
    ${activeSubsStrip}`;

  // Wire handlers
  wrap.querySelectorAll('[data-set-lifestyle]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('set_lifestyle', { tier: btn.dataset.setLifestyle }));
  });
  wrap.querySelectorAll('[data-youth-policy]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('modern:cmd:set_youth_allowance_policy', { policy: btn.dataset.youthPolicy }));
  });
  const openGoalBtn = wrap.querySelector('#btn-open-custom-goal');
  if (openGoalBtn) {
    openGoalBtn.addEventListener('click', () => openCustomGoalModal(onApply, extra.lang || state.lang));
  }

  // Live 40-Block Life Rhythm preview (updates both strip & total+Load pill!)
  const syncRhythmSum = () => {
    const vals = [];
    let sum = 0;
    for (let i = 0; i < 6; i++) {
      const inp = wrap.querySelector(`[data-rhythm-slot="${i}"]`);
      const v = inp ? Number(inp.value || 0) : 0;
      vals.push(v);
      sum += v;
      const lbl = wrap.querySelector(`[data-rhythm-val="${i}"]`);
      if (lbl) lbl.textContent = String(v);
    }
    const strip = wrap.querySelector('#rhythm-40-strip');
    if (strip) strip.innerHTML = buildVisualBlocks(vals);
    const estBW = Math.round(vals[0] * 0.5 + vals[5] * 0.4 + vals[2] * 0.25 + vals[3] * 0.2 + vals[4] * 0.2);
    const pill = wrap.querySelector('#rhythm-total-pill');
    if (pill) pill.textContent = `${sum}/40 · ${loadWord} ${estBW}`;
    const btn = wrap.querySelector('#btn-apply-rhythm');
    if (btn) btn.disabled = sum !== 40;
    return vals;
  };
  wrap.querySelectorAll('[data-rhythm-slot]').forEach((inp) => inp.addEventListener('input', syncRhythmSum));
  const applyRhythmBtn = wrap.querySelector('#btn-apply-rhythm');
  if (applyRhythmBtn) {
    applyRhythmBtn.addEventListener('click', () => {
      const vals = syncRhythmSum();
      if (vals.reduce((a, b) => a + b, 0) === 40 && onApply) onApply('set_life_rhythm', { blocks: vals });
    });
  }
  wrap.querySelectorAll('[data-rhythm-preset]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('set_life_rhythm', { preset_focus: btn.dataset.rhythmPreset }));
  });
  wrap.querySelectorAll('[data-rhythm-reset]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('set_life_rhythm', { reset_legacy: true }));
  });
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
  // Hobbies & Pets handlers (UP-69)
  const startHobbyBtn = wrap.querySelector('#btn-start-hobby');
  if (startHobbyBtn && onApply) {
    startHobbyBtn.addEventListener('click', () => {
      const discipline = (wrap.querySelector('#hobby-start-sel') || {}).value || 'running';
      onApply('start_hobby', { discipline });
    });
  }
  wrap.querySelectorAll('[data-hobby-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      onApply(btn.dataset.hobbyCmd, { discipline: btn.dataset.hobbyId });
    });
  });
  const adoptPetBtn = wrap.querySelector('#btn-adopt-pet');
  if (adoptPetBtn && onApply) {
    adoptPetBtn.addEventListener('click', () => {
      const species = (wrap.querySelector('#pet-species-sel') || {}).value || 'dog';
      const origin = (wrap.querySelector('#pet-origin-sel') || {}).value || 'shelter';
      onApply('adopt_pet', { species, origin });
    });
  }
  wrap.querySelectorAll('[data-train-pet]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('train_pet', { mode: btn.dataset.trainPet }));
  });
  const renamePetBtn = wrap.querySelector('#btn-rename-pet');
  if (renamePetBtn && onApply) {
    renamePetBtn.addEventListener('click', () => {
      const custom_name = ((wrap.querySelector('#pet-rename-input') || {}).value || '').trim();
      if (!custom_name) return;
      onApply('rename_pet', { pet_id: 'active', custom_name });
    });
  }
}

// Backward-compatible export for unit tests that call renderHealthLifestyleView directly
export function renderHealthLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra = {}) {
  if (extra && extra.mode === 'health') {
    return renderHealthView(wrap, idData, subsData, onApply, extra);
  }
  return renderLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra);
}

// C. Interactive SVG Family Tree, Dynasty Lineage, Parenting & Elder Care (UP-40 / UP-41 / UP-42 / UP-39)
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
  const showParenting = vis.show_parenting !== undefined ? Boolean(vis.show_parenting) : (isAdult || children.length > 0);
  const showElderCare = vis.show_elder_care !== undefined ? Boolean(vis.show_elder_care) : (parents.length > 0 || age >= 65);
  const treeTab = state.familyTreeTab || 'tree';

  const curContra = fpm.contraception_stance || fpm.contraception || 'none';
  const curSelfCare = em.self_care_mode || 'independent';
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

  const dynastyHTML = ancestors.length
    ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Пок.' : 'Gen')}</th><th>${esc(ru ? 'Имя' : 'Ancestor')}</th><th>${esc(ru ? 'Годы' : 'Lifespan')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Карьера' : 'Career')}</th><th class="num">${esc(ru ? 'Итог NW' : 'Final NW')}</th></tr></thead><tbody>${ancestors.map((a) => `
      <tr class="u-pointer" data-person-id="${esc(String(a.entity_id || ''))}">
        <td class="num bold">G${a.generation || 1}</td>
        <td class="bold">${esc(a.name)}</td>
        <td class="num">${esc(a.lifespan || '—')}</td>
        <td>${esc(a.country || '—')}</td>
        <td>${esc(a.career || '—')}</td>
        <td class="num pos">${esc(a.final_nw || '—')}</td>
      </tr>`).join('')}</tbody></table></div>`
    : `<p class="muted small-note">${esc(ru ? 'Записей о прошлых поколениях династии пока нет.' : 'No prior dynasty generations archived yet.')}</p>`;

  wrap.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Поколение' : 'Dynasty Gen')}</div><div class="kpi-val accent">${esc(ru ? `Пок. ${ftm.dynasty_gen || 1}` : `Gen ${ftm.dynasty_gen || 1}`)}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Живых родных' : 'Living Kin')}</div><div class="kpi-val pos">${ftm.living_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Ушедших' : 'Deceased')}</div><div class="kpi-val muted">${ftm.deceased_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Реликвии' : 'Heirlooms')}</div><div class="kpi-val">${ftm.heirloom_count || 0}</div></div>
    </div>

    <div class="card" id="family-tree-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${icon('tree', 'ico-xs')} ${esc(ru ? 'Семейное древо и династия' : 'Visual Family Tree & Dynasty Lineage')}${ftm.dynasty_surname ? ` · ${esc(ftm.dynasty_surname)}` : ''}</strong>
        </div>
        <div class="btn-seg">
          <button class="seg-btn ${treeTab === 'tree' ? 'seg-active' : ''}" data-ftree-tab="tree" type="button">${esc(ru ? 'Древо (SVG)' : 'Family Tree')}</button>
          <button class="seg-btn ${treeTab === 'dynasty' ? 'seg-active' : ''}" data-ftree-tab="dynasty" type="button">${esc(ru ? `Династия (${ancestors.length})` : `Dynasty Lineage (${ancestors.length})`)}</button>
        </div>
      </div>
      ${treeTab === 'dynasty' ? dynastyHTML : buildFamilyTreeHTML(treeData)}
    </div>

    ${(showParenting || showElderCare) ? `
    <div class="card-grid-2">
      ${showParenting ? `
      <div class="card" id="parenting-studio-card">
        <div class="section-title">${esc(ru ? 'Дети и планирование семьи' : 'Parenting & Minor Children')}</div>
        ${children.map((c) => {
          const cid = c.child_id || c.person_id || c.entity_id || '';
          const extras = Array.isArray(c.extracurriculars) ? c.extracurriculars : [];
          return `
          <div class="sub-card" data-child-card="${esc(String(cid))}">
            <div class="kv-row"><span><strong class="bold u-pointer" data-person-id="${esc(String(cid))}">${esc(c.name)}</strong><span class="meta-inline">${esc(formatAge(c.age_years, extra.lang))}</span></span><span class="pill">${esc(c.focus_text || humanizeEnum(c.focus))}</span></div>
            <div class="muted small-note">${esc(ru ? 'Вовлечённость' : 'Involvement')} ${c.involvement}% · ${esc(ru ? 'Доверие' : 'Trust')} ${c.trust}%${c.school_plan ? ` · ${esc(c.school_plan)}` : ''}</div>
            ${cid && isAdult ? `
              <div class="form-row divider-top">
                <select class="select-input" data-child-school-sel="${esc(String(cid))}" aria-label="${esc(ru ? 'Школа ребёнка' : 'Child School Plan')}">
                  ${childSchoolOpts.map(([v, l]) => `<option value="${v}" ${(c.school_plan_id || c.school_plan) === v ? 'selected' : ''}>${esc(l)}</option>`).join('')}
                </select>
                <button class="cmd-btn" data-child-school-btn="${esc(String(cid))}" type="button">${esc(ru ? 'Школа' : 'Set School')}</button>
                <select class="select-input" data-child-focus-sel="${esc(String(cid))}" aria-label="${esc(ru ? 'Фокус развития' : 'Child Focus')}">
                  ${childFocusOpts.map(([v, l]) => `<option value="${v}" ${c.focus === v ? 'selected' : ''}>${esc(l)}</option>`).join('')}
                </select>
                <button class="cmd-btn" data-child-focus-btn="${esc(String(cid))}" type="button">${esc(ru ? 'Фокус' : 'Set Focus')}</button>
              </div>
              <div class="action-row">
                ${childExtraOpts.map(([eid, lbl]) => {
                  const enrolled = extras.includes(eid);
                  return `<button class="cmd-btn ${enrolled ? 'cmd-primary' : ''}" data-child-extra-cid="${esc(String(cid))}" data-child-extra-id="${eid}" data-child-extra-enroll="${enrolled ? '0' : '1'}" type="button">${esc(lbl)}</button>`;
                }).join('')}
              </div>
              <div class="action-row">
                ${mentorOpts.map(([mk, ml]) => `<button class="cmd-btn" data-mentor-cid="${esc(String(cid))}" data-mentor-kind="${mk}" type="button">${esc(ru ? 'Наставник:' : 'Mentor:')} ${esc(ml)}</button>`).join('')}
              </div>` : ''}
          </div>`;
        }).join('') || `<p class="muted small-note">${esc(ru ? 'Несовершеннолетних детей в семье пока нет.' : 'No minor children in household.')}</p>`}
        ${isAdult ? `
          <div class="divider-top" id="family-planning-controls">
            <div class="action-row">
              <button class="cmd-btn" data-fam-act="toggle_ttc" type="button">${esc(ru ? 'Планировать ребёнка' : 'Try to Conceive')}</button>
              ${fpm.can_start_ivf ? `<button class="cmd-btn" data-fam-act="start_ivf" type="button">${esc(ru ? 'ЭКО' : 'IVF')} · ${esc(fpm.ivf_cost)}</button>` : ''}
              <button class="cmd-btn" data-fam-act="start_surrogacy" type="button">${esc(ru ? 'Суррогатное материнство' : 'Surrogacy')}</button>
              <button class="cmd-btn" data-fam-act="preserve_fertility" type="button">${esc(ru ? 'Сохранение фертильности' : 'Fertility Preservation')}</button>
              <button class="cmd-btn" data-fam-act="start_adoption" type="button">${esc(ru ? 'Усыновление' : 'Adopt / Kafala')}</button>
              <button class="cmd-btn" data-fam-act="become_foster_parent" type="button">${esc(ru ? 'Приёмная семья' : 'Become Foster Parent')}</button>
              <button class="cmd-btn" data-fam-act="accept_kinship_guardianship" type="button">${esc(ru ? 'Опека над роднёй' : 'Kinship Guardianship')}</button>
              <button class="cmd-btn" data-fam-act="end_parental_leave_early" type="button">${esc(ru ? 'Завершить декрет раньше' : 'End Parental Leave Early')}</button>
            </div>
            <div class="form-row divider-top">
              <label class="field-label-inline" for="contraception-stance-sel"><span>${esc(ru ? 'Контрацепция' : 'Contraception')}</span>
                <select id="contraception-stance-sel" class="select-input">
                  <option value="none" ${curContra === 'none' ? 'selected' : ''}>${esc(ru ? 'Без контрацепции' : 'None')}</option>
                  <option value="barrier_pill" ${curContra === 'barrier_pill' ? 'selected' : ''}>${esc(ru ? 'Барьерная / таблетки' : 'Barrier / Pill')}</option>
                  <option value="larc" ${curContra === 'larc' ? 'selected' : ''}>${esc(ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)')}</option>
                </select>
              </label>
              <button id="btn-contraception-save" class="cmd-btn" type="button">${esc(ru ? 'Применить' : 'Apply')}</button>
            </div>
          </div>` : ''}
      </div>` : ''}

      ${showElderCare ? `
      <div class="card" id="elder-care-studio-card">
        <div class="section-title">${esc(ru ? 'Уход за пожилыми родителями' : 'Elder Care & Aging Parents')}</div>
        ${parents.map((p) => {
          const pid = p.parent_id || p.person_id || '';
          return `
          <div class="sub-card" data-parent-card="${esc(String(pid))}">
            <div class="kv-row"><span><strong class="bold u-pointer" data-person-id="${esc(String(pid))}">${esc(p.name)}</strong><span class="meta-inline">${esc(formatAge(p.age_years, extra.lang))}</span></span><span class="pill">${esc(p.care_mode_tx || humanizeEnum(p.care_mode))}</span></div>
            <div class="muted small-note">${esc(p.care_need || '')} · ${esc(ru ? 'Качество' : 'Quality')} ${p.care_quality}%${p.monthly_cost ? ` · ${esc(p.monthly_cost)}` : ''}</div>
            ${pid && isAdult ? `
              <div class="form-row divider-top">
                <select class="select-input" data-parent-care-sel="${esc(String(pid))}" aria-label="${esc(ru ? 'Режим ухода за родителем' : 'Parent Care Mode')}">
                  ${parentCareOpts.map(([v, l]) => `<option value="${v}" ${p.care_mode === v ? 'selected' : ''}>${esc(l)}</option>`).join('')}
                </select>
                <button class="cmd-btn cmd-primary" data-parent-care-btn="${esc(String(pid))}" type="button">${esc(ru ? 'Уход' : 'Set Care')}</button>
                <button class="cmd-btn cmd-danger" data-estrange-id="${esc(String(pid))}" type="button">${esc(ru ? 'Прекратить общение' : 'Estrange')}</button>
              </div>` : ''}
          </div>`;
        }).join('') || `<p class="muted small-note">${esc(ru ? 'Пожилых родителей, нуждающихся в уходе, сейчас нет.' : 'No parents currently requiring elder care.')}</p>`}
        ${age >= 65 ? `
          <div class="sub-card divider-top" id="self-elder-care-card">
            <div class="kv-row"><strong>${esc(ru ? 'Личный уход (65+)' : 'Self Elder Care (65+)')}</strong><span class="pill pill-accent">${esc(humanizeEnum(curSelfCare))}</span></div>
            <div class="form-row divider-top">
              <select id="self-elder-care-sel" class="select-input" aria-label="${esc(ru ? 'Режим личного ухода' : 'Self Elder Care Mode')}">
                ${selfCareOpts.map(([v, l]) => `<option value="${v}" ${curSelfCare === v ? 'selected' : ''}>${esc(l)}</option>`).join('')}
              </select>
              <button id="btn-self-elder-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить' : 'Apply')}</button>
              <button id="btn-self-elder-physio" class="cmd-btn" type="button">${esc(ru ? 'Физиотерапия' : 'Toggle Physio')}</button>
            </div>
          </div>` : ''}
      </div>` : ''}
    </div>` : ''}`;

  // Family Tree tab switching & SVG zoom/click handlers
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
      const cid = btn.dataset.childSchoolBtn;
      const sel = wrap.querySelector(`[data-child-school-sel="${cid}"]`);
      onApply('set_child_school', { child_id: Number(cid), plan: (sel && sel.value) || 'public' });
    });
  });
  wrap.querySelectorAll('[data-child-focus-btn]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cid = btn.dataset.childFocusBtn;
      const sel = wrap.querySelector(`[data-child-focus-sel="${cid}"]`);
      onApply('set_child_focus', { child_id: Number(cid), focus: (sel && sel.value) || 'balanced' });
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
      const pid = btn.dataset.parentCareBtn;
      const sel = wrap.querySelector(`[data-parent-care-sel="${pid}"]`);
      onApply('set_parent_care', { parent_id: Number(pid), mode: (sel && sel.value) || 'family_hands_on' });
    });
  });
  const selfCareBtn = wrap.querySelector('#btn-self-elder-save');
  if (selfCareBtn && onApply) {
    selfCareBtn.addEventListener('click', () => {
      const mode = (wrap.querySelector('#self-elder-care-sel') && wrap.querySelector('#self-elder-care-sel').value) || 'independent';
      onApply('set_self_elder_care', { mode });
    });
  }
  const selfPhysioBtn = wrap.querySelector('#btn-self-elder-physio');
  if (selfPhysioBtn && onApply) {
    selfPhysioBtn.addEventListener('click', () => onApply('set_self_elder_care', { toggle_physio: true }));
  }
  const contraBtn = wrap.querySelector('#btn-contraception-save');
  if (contraBtn && onApply) {
    contraBtn.addEventListener('click', () => {
      const stance = (wrap.querySelector('#contraception-stance-sel') && wrap.querySelector('#contraception-stance-sel').value) || 'none';
      onApply('set_contraception', { stance });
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

  wrap.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Паспорта' : 'Passports')}</div><div class="kpi-val accent">${esc((mm.passports || []).join(', ') || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Налоговое резид.' : 'Tax Residency')}</div><div class="kpi-val">${esc(mm.tax_residency_iso3 || '—')}</div></div>
      ${isCitizen
        ? `<div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Статус в стране' : 'Country Status')}</div><div class="kpi-val-text pos">${esc(ru ? 'Гражданин' : 'Citizen')}</div></div>`
        : `<div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Путь к ПМЖ' : 'PR Progress')}</div><div class="kpi-val">${mm.stay_months || 0}/${mm.pr_req_months || 60} ${esc(ru ? 'мес.' : 'm')}</div></div>`}
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Активные визы' : 'Active Visas')}</div><div class="kpi-val">${visas.length}</div></div>
    </div>
    ${isAdult ? `
    <div class="card">
      <div class="section-title">${esc(ru ? 'Визы и пути переезда' : 'Visa & Residency Pathways')}${targetLbl ? ` · ${esc(targetLbl)}` : ''}</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Программа' : 'Pathway')}</th><th>${esc(ru ? 'Сбор' : 'Fee')}</th><th>${esc(ru ? 'Капитал' : 'Capital Req.')}</th><th class="num">${esc(ru ? 'Шанс' : 'Odds')}</th><th>${esc(ru ? 'Действие / Статус' : 'Action / Status')}</th></tr></thead>
          <tbody>${visiblePathways.map((p) => `
            <tr>
              <td class="bold">${esc(p.name)}</td>
              <td>${esc(p.fee_text || '—')}</td>
              <td>${esc(p.min_capital || '—')}</td>
              <td class="num">${esc(p.odds_text || '—')}</td>
              <td>${p.already_held
                ? `<span class="pill pos">${esc(ru ? 'Оформлена' : 'Held')}</span>`
                : p.eligible && p.command_type
                  ? `<button class="cmd-btn cmd-primary" data-mob-cmd="${esc(p.command_type)}" data-mob-kind="${esc(p.kind || '')}" data-mob-iso="${esc(targetISO)}" type="button">${esc(p.command_type === 'apply_naturalization' ? (ru ? 'Подать на гражданство' : 'Naturalize') : (ru ? 'Подать на визу' : 'Apply Visa'))}</button>`
                  : `<span class="pill">${esc(p.blocked || (ru ? 'Недоступна' : 'Locked'))}</span>`}</td>
            </tr>`).join('') || `<tr><td colspan="5" class="muted">${esc(isCitizen
              ? (ru ? 'Вы уже являетесь гражданином этой страны — визы и ПМЖ не требуются.' : 'You already hold citizenship here — no visa or residency pathway is required.')
              : (ru ? 'Выберите страну на карте мира, чтобы изучить визовые программы.' : 'Select a country on the World Atlas to inspect visa pathways.'))}</td></tr>`}</tbody>
        </table>
      </div>
    </div>` : ''}
    ${isAdult && filteredCities.length ? `
    <div class="card" id="relocate-cities-card">
      <div class="section-title">${esc(ru ? 'Переезд в другой город' : 'Relocate to Another City')}</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Город' : 'City')}</th><th>ISO3</th><th>${esc(ru ? 'Переезд' : 'Move Cost')}</th><th>${esc(ru ? 'Виза' : 'Visa Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${filteredCities.map((c) => `
            <tr>
              <td class="bold">${esc(c.name)}</td>
              <td>${esc(c.country_iso3)}</td>
              <td class="num">${esc(c.move_cost_text || '—')}</td>
              <td><span class="pill ${c.eligible_now ? 'pos' : ''}">${esc(c.visa_status_text || '—')}</span></td>
              <td>${c.is_current
                ? `<span class="pill">${esc(ru ? 'Текущий' : 'Current')}</span>`
                : c.eligible_now
                  ? `<button class="cmd-btn cmd-primary" data-relocate-city-id="${esc(c.city_id)}" type="button">${esc(ru ? 'Переехать' : 'Relocate')}</button>`
                  : `<span class="muted small-note">${esc(c.block_reason || (ru ? 'Нужна виза' : 'Visa Required'))}</span>`}</td>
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
            <div class="kv-row"><strong>${esc(lg.Name || lg.name || lg.LangID || lg.lang_id)}</strong><span class="pill ${(lg.IsActiveCourse || lg.is_active_course) ? 'pos' : ''}">${esc(lg.CEFR || lg.cefr || 'A0')}</span></div>
            <div class="muted small-note">${esc(lg.TuitionText || lg.tuition_text || '')}</div>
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
        <input id="global-city-search-input" class="text-input" type="search" value="${esc(extra.globalCityQuery || '')}" placeholder="${esc(ru ? 'Город или код страны (например, Токио, DEU)…' : 'Search city or ISO3 (e.g. Tokyo, DEU)…')}">
        <button id="btn-global-city-search" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Найти' : 'Search')}</button>
      </div>
      ${Array.isArray(extra.globalCityResults) && extra.globalCityResults.length ? `
        <div class="data-table-wrap divider-top">
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Город' : 'City')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>ISO3</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
            <tbody>${extra.globalCityResults.slice(0, 20).map((gc) => `
              <tr>
                <td class="bold">${esc(gc.name || gc.city_name || gc.id)}</td>
                <td>${esc(gc.country_name || gc.country || '')}</td>
                <td>${esc(gc.country_iso3 || gc.iso3 || '')}</td>
                <td><button class="cmd-btn cmd-primary" data-promote-city="${esc(gc.id || gc.global_city_id || '')}" type="button">${esc(ru ? 'Переехать' : 'Promote & Relocate')}</button></td>
              </tr>`).join('')}</tbody>
          </table>
        </div>` : ''}
    </div>
    <div class="card">
      <div class="section-title">${esc(ru ? 'Путешествия и штампы в паспорте' : 'Destination Travel & Passport Stamps')}</div>
      <div class="card-grid-3">
        ${dests.slice(0, 12).map((d) => `
          <div class="sub-card">
            <div class="kv-row"><span><span class="bold">${esc(d.country)}</span><span class="meta-inline">${esc(d.iso3)}</span></span><span class="pill ${d.visited ? 'pos' : ''}">${d.visited ? esc(ru ? 'Посещено' : 'Visited') : esc(d.cost_text)}</span></div>
            <button class="cmd-btn" data-travel-iso="${esc(d.iso3)}" type="button">${esc(ru ? 'Поехать' : 'Travel')}</button>
          </div>`).join('') || `<p class="muted small-note">${esc(ru ? 'Направления путешествий не загружены.' : 'No travel destinations loaded.')}</p>`}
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

// D. Display-First Social Modals: Dating / Joint Budget / Wedding Planner / Dispute Resolution (UP-77 / UP-69)
export function openSocialActionModal(kind, m, partner, onApply) {
  const dlg = $('dlg-social-modal');
  const body = $('social-modal-body');
  const titleEl = $('dlg-social-modal-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const dp = (m && m.dating_profile) || {};

  if (kind === 'dating') {
    if (titleEl) titleEl.textContent = ru ? 'Онлайн-знакомства и свахи' : 'Dating & Matchmaking';
    const curPlatform = dp.platform || 'serious_site';
    const curIntent = dp.intent || 'long_term';
    const curMinAge = Number(dp.min_age || 18);
    const curMaxAge = Number(dp.max_age || 45);
    const curRadius = dp.search_radius || 'local';
    const curBio = dp.bio_presentation || 'authentic';
    body.innerHTML = `
      <div class="form-stack">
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
        <div class="modal-btn-row modal-btn-end divider-top">
          <button id="btn-dating-toggle" class="cmd-btn" type="button">${esc(dp.active ? (ru ? 'Пауза' : 'Pause') : (ru ? 'Включить' : 'Activate'))}</button>
          ${dp.active ? `<button id="btn-dating-boost" class="cmd-btn" type="button">${esc(dp.boost_active ? (ru ? 'Стоп буст' : 'Stop Boost') : (ru ? 'Буст анкеты' : 'Boost'))}</button>` : ''}
          <button id="btn-dating-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить' : 'Save Profile')}</button>
        </div>
      </div>`;
    const saveBtn = body.querySelector('#btn-dating-save');
    if (saveBtn && onApply) {
      saveBtn.addEventListener('click', () => {
        onApply('manage_dating_profile', {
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
        });
        dlg.close();
      });
    }
    const togBtn = body.querySelector('#btn-dating-toggle');
    if (togBtn && onApply) togBtn.addEventListener('click', () => { onApply('manage_dating_profile', { action: 'toggle' }); dlg.close(); });
    const boostBtn = body.querySelector('#btn-dating-boost');
    if (boostBtn && onApply) boostBtn.addEventListener('click', () => { onApply('manage_dating_profile', { action: 'toggle_boost' }); dlg.close(); });
  } else if (kind === 'budget') {
    if (titleEl) titleEl.textContent = ru ? 'Совместный бюджет пары' : 'Joint Household Budget';
    const curFinMode = (m && m.household_finance_mode) || 'separate';
    body.innerHTML = `
      <div class="form-stack">
        <p class="muted small-note">${esc(ru ? 'Выберите, как распределяются доходы, аренда и общие расходы с партнёром.' : 'Choose how income, housing, and household expenses are shared with your partner.')}</p>
        <label class="field-label" for="hh-finance-mode-sel"><span>${esc(ru ? 'Модель бюджета' : 'Budget Mode')}</span>
          <select id="hh-finance-mode-sel" class="select-input">
            <option value="separate" ${curFinMode === 'separate' ? 'selected' : ''}>${esc(ru ? 'Раздельный бюджет' : 'Separate Finances')}</option>
            <option value="proportional_split" ${curFinMode === 'proportional_split' ? 'selected' : ''}>${esc(ru ? 'Пропорционально доходу' : 'Proportional Split')}</option>
            <option value="joint_pool" ${curFinMode === 'joint_pool' ? 'selected' : ''}>${esc(ru ? 'Общий семейный котёл' : 'Joint Pool')}</option>
            <option value="partner_supported" ${curFinMode === 'partner_supported' ? 'selected' : ''}>${esc(ru ? 'Поддержка партнёра' : 'Partner Supported')}</option>
          </select>
        </label>
        ${m && m.marital_prop_text ? `<div class="muted small-note">${esc(m.marital_prop_text)}</div>` : ''}
        <div class="modal-btn-row modal-btn-end divider-top">
          <button class="cmd-btn" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-hh-finance-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить' : 'Save Budget')}</button>
        </div>
      </div>`;
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const saveFin = body.querySelector('#btn-hh-finance-save');
    if (saveFin && onApply) {
      saveFin.addEventListener('click', () => {
        const mode = (body.querySelector('#hh-finance-mode-sel') || {}).value || 'separate';
        onApply('set_household_finance', { mode });
        dlg.close();
      });
    }
  } else if (kind === 'wedding' && partner) {
    if (titleEl) titleEl.textContent = ru ? `Планировщик свадьбы · ${partner.name}` : `Wedding Planner · ${partner.name}`;
    body.innerHTML = `
      <div class="form-stack">
        <p class="muted small-note">${esc(ru ? 'Выберите формат церемонии и брачного договора перед заключением брака.' : 'Choose ceremony scale and prenup option before tying the knot.')}</p>
        <label class="field-label" for="wedding-tier-sel"><span>${esc(ru ? 'Масштаб церемонии' : 'Ceremony Tier')}</span>
          <select id="wedding-tier-sel" class="select-input">
            <option value="courthouse">${esc(ru ? 'ЗАГС / Скромная регистрация' : 'Courthouse / Intimate')}</option>
            <option value="standard" selected>${esc(ru ? 'Семейное торжество' : 'Classic Celebration')}</option>
            <option value="grand">${esc(ru ? 'Пышная свадьба' : 'Grand Gala Wedding')}</option>
          </select>
        </label>
        <label class="schema-field-inline"><input id="wedding-prenup-chk" type="checkbox"> <span>${esc(ru ? 'Подписать брачный договор' : 'Include Prenuptial Agreement')}</span></label>
        <div class="modal-btn-row modal-btn-end divider-top">
          <button class="cmd-btn" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-wedding-submit" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Пожениться' : 'Confirm Marriage')}</button>
        </div>
      </div>`;
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const wedBtn = body.querySelector('#btn-wedding-submit');
    if (wedBtn && onApply) {
      wedBtn.addEventListener('click', () => {
        const ceremony_tier = (body.querySelector('#wedding-tier-sel') || {}).value || 'standard';
        const prenup = Boolean(body.querySelector('#wedding-prenup-chk') && body.querySelector('#wedding-prenup-chk').checked);
        onApply('social_action', { target_id: Number(partner.person_id || partner.entity_id || 0), kind: 'marry', ceremony_tier, prenup });
        dlg.close();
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
    body.innerHTML = `
      <div class="form-stack">
        ${partner.dispute_topic_text ? `<div class="pill warn">${esc(partner.dispute_topic_text)}</div>` : ''}
        <div class="form-stack">
          ${opts.map(([ak, al]) => `<button class="cmd-btn ${ak === 'compromise' || ak === 'talk_it_out' ? 'cmd-primary' : ak === 'ultimatum_or_escalate' ? 'cmd-danger' : ''}" data-dispute-act="${ak}" type="button">${esc(al)}</button>`).join('')}
        </div>
      </div>`;
    body.querySelectorAll('[data-dispute-act]').forEach((b) => {
      b.addEventListener('click', () => {
        if (onApply) onApply('resolve_dispute', { partner_id: Number(partner.person_id || partner.entity_id || 0), action_kind: b.dataset.disputeAct });
        dlg.close();
      });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// E. Detailed Person / NPC Dossier Modal (#dlg-person-detail · UP-39 / UP-37)
export function renderPersonDossierModal(detailData, onApply) {
  const dlg = $('dlg-person-detail');
  const body = $('person-detail-modal-body');
  const titleEl = $('dlg-person-detail-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if (!detailData || !detailData.meta) {
    body.innerHTML = renderSkeleton('profile');
    if (!dlg.open) dlg.showModal();
    return;
  }
  const m = detailData.meta;
  const name = m.full_name || '—';
  const relTxt = m.relation_text || humanizeEnum(m.relation) || '';
  const loc = [m.city, m.country].filter(Boolean).join(', ');
  const headerSub = [relTxt, formatAge(m.age_years || 0, state.lang), loc, m.occupation].filter(Boolean).join(' · ');
  if (titleEl) titleEl.textContent = `${name}${relTxt ? ` · ${relTxt}` : ''}`;

  const compat = Math.round(Number(m.compatibility || 0));
  const compatCls = compat >= 75 ? 'pos' : compat >= 50 ? 'pill-accent' : 'warn';
  const factors = Array.isArray(m.compat_factors) ? m.compat_factors : [];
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
            ${m.gender_text ? esc(m.gender_text) : esc(humanizeEnum(m.gender))}
            ${m.nationality ? ` · ${esc(m.nationality)}` : ''}
            ${m.employer ? ` · ${esc(m.employer)}` : ''}
            ${degrees.length ? ` · ${esc(degrees.map((d) => humanizeEnum(d.tier)).join(', '))}` : ''}
          </div>
        </div>
        <span class="pill ${m.alive === false ? '' : 'pos'}">${esc(m.alive === false ? `${m.birth_year || '?'}–${m.death_year || '?'}` : `${ru ? 'Здоровье' : 'Health'} ${Math.round(m.health || 0)}`)}</span>
      </div>
    </div>

    <div class="card-grid-2">
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Оси отношений' : 'Relationship Axes')}</div>
        ${axisRow(ru ? 'Близость и доверие' : 'Closeness & Trust', m.strength ?? m.trust ?? 0, 'healthy')}
        ${Number(m.romance || 0) > 0 ? axisRow(ru ? 'Романтика' : 'Romance', m.romance, 'accent') : ''}
        ${axisRow(ru ? 'Влияние / Уважение' : 'Influence & Respect', m.influence ?? 50, 'accent')}
        ${Number(m.strain || 0) > 0 ? axisRow(ru ? 'Напряжение' : 'Strain', m.strain, 'caution') : ''}
      </div>

      <div class="sub-card form-stack">
        <div class="section-header-row">
          <span class="kv-lbl-with-tip">
            <strong class="section-title">${esc(ru ? 'Совместимость' : 'Compatibility')}</strong>
            ${infoPopover({
              label: ru ? 'Совместимость' : 'Compatibility',
              what: ru ? 'Интегральная оценка совпадения ценностей, уклада, интересов и химии.' : 'Composite alignment across core values, lifestyle cadence, shared interests, and chemistry.',
            })}
          </span>
          <span class="pill ${compatCls}">${compat}% ${esc(m.compat_tier_text || '')}</span>
        </div>
        ${factors.length
          ? factors.map((f) => `<div class="kv-row small-note"><span>${esc(f.label || humanizeEnum(f.key))}</span><span class="num bold ${Number(f.delta || 0) >= 0 ? 'pos' : 'neg'}">${esc(f.delta_text || `${Number(f.delta || 0) >= 0 ? '+' : ''}${Math.round(f.delta || 0)}`)}</span></div>`).join('')
          : `<div class="muted small-note">${esc(ru ? 'Подробные факторы раскрываются по мере сближения.' : 'Detailed compatibility factors reveal as you spend more time together.')}</div>`}
      </div>
    </div>

    ${traits.length ? `
    <div class="sub-card">
      <div class="section-title">${esc(ru ? 'Черты характера' : 'Personality Traits')}</div>
      <div class="chip-row">${traits.map((tr) => `<span class="pill">${esc(tr)}</span>`).join('')}</div>
    </div>` : ''}

    <div class="card-grid-2">
      <div class="sub-card">
        <div class="section-title">${esc(ru ? 'Общая история' : 'Shared History & Milestones')}</div>
        ${shared.length
          ? shared.slice(0, 6).map((h) => `<div class="small-note"><span class="num muted">${esc(h.date)}</span> · ${esc(h.text)}</div>`).join('')
          : `<div class="muted small-note">${esc(ru ? 'Общих записей в хронике пока нет.' : 'No shared chronicle memories yet.')}</div>`}
      </div>
      <div class="sub-card">
        <div class="section-title">${esc(ru ? 'Семья и связи' : 'Family & Financial Ties')}</div>
        ${m.finances_text ? `<div class="small-note bold">${esc(m.finances_text)}</div>` : ''}
        ${ties.length
          ? ties.slice(0, 6).map((ti) => `<div class="kv-row small-note"><span>${esc(ti.name)}${ti.is_player ? ` (${esc(ru ? 'Вы' : 'You')})` : ''}</span><span class="muted">${esc(humanizeEnum(ti.relation))}</span></div>`).join('')
          : `<div class="muted small-note">${esc(ru ? 'Дополнительных связей не записано.' : 'No other close ties listed.')}</div>`}
      </div>
    </div>

    ${m.alive !== false && pid > 0 ? `
    <div class="modal-btn-row modal-btn-end divider-top">
      <button class="cmd-btn" data-dossier-cmd="social_action" data-dossier-payload="${esc(JSON.stringify({ target_id: pid, kind: 'deepen_bond' }))}" type="button">${esc(ru ? 'Провести время' : 'Spend Quality Time')}</button>
      ${acts.slice(0, 6).map((a) => `<button class="cmd-btn ${a.kind === 'marry' || a.kind === 'propose' || a.kind === 'date_night' ? 'cmd-primary' : ''}" data-dossier-cmd="${esc(a.command_type)}" data-dossier-payload="${esc(JSON.stringify(a.payload || {}))}" ${a.enabled === false ? 'disabled' : ''} type="button">${esc(a.title || humanizeEnum(a.kind))}</button>`).join('')}
      <button class="cmd-btn" data-close="dlg-person-detail" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
    </div>` : `
    <div class="modal-btn-row modal-btn-end divider-top">
      <button class="cmd-btn" data-close="dlg-person-detail" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
    </div>`}`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  body.querySelectorAll('[data-dossier-cmd]').forEach((b) => {
    b.addEventListener('click', () => {
      if (!onApply) return;
      let payload = {};
      try { payload = JSON.parse(b.dataset.dossierPayload || '{}'); } catch { payload = {}; }
      onApply(b.dataset.dossierCmd, payload);
      dlg.close();
    });
  });
  if (!dlg.open) dlg.showModal();
}

// F. Structured Relationships, Compatibility, Spotlight & Social Circle Priority (UP-36 / UP-37 / UP-39 / UP-77 / UP-69)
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
  const disputePartner = living.find((r) => r.has_active_dispute) || null;
  const circlePriorities = m.circle_priorities || {};

  const spotlightHTML = (primaryPartner || showDating || showJointBudget) ? `
    <div class="card spotlight-card" id="social-spotlight-card">
      <div class="section-header-row">
        <div>
          <div class="footer-btn-group">
            <span class="pill pill-subtle">${esc(primaryPartner ? (ru ? 'Партнёр и семья' : 'Household Spotlight') : (ru ? 'Личная жизнь' : 'Social & Dating'))}</span>
            ${primaryPartner && Number(primaryPartner.compatibility || 0) > 0 ? `<span class="pill pos">${Math.round(primaryPartner.compatibility)}% ${esc(ru ? 'совм.' : 'Match')}</span>` : ''}
          </div>
          <strong class="card-title u-pointer" ${primaryPartner ? `data-open-dossier="${esc(String(primaryPartner.person_id || 0))}"` : ''}>
            ${primaryPartner
              ? `${esc(primaryPartner.name)} · ${esc(primaryPartner.relation_text || humanizeEnum(primaryPartner.relation))} · ${esc(formatAge(primaryPartner.age_years || 0, extra.lang))}`
              : esc(ru ? 'Свободен / Свободна' : 'Single · Open to Connections')}
          </strong>
          <div class="muted small-note">
            ${primaryPartner
              ? `${esc(primaryPartner.city || m.city_hub_text || '')}${primaryPartner.occupation ? ` · ${esc(primaryPartner.occupation)}` : ''}${m.household_finance_mode_text ? ` · ${esc(m.household_finance_mode_text)}` : ''}`
              : esc(dp.active ? `${dp.platform_text || humanizeEnum(dp.platform)} · ${dp.active_matches || 0}/${dp.match_cap || 16}` : (ru ? 'Управляйте знакомствами и кругом общения через компактные диалоги.' : 'Manage dating preferences and household finances on demand.'))}
          </div>
        </div>
        <div class="action-row">
          ${showJointBudget ? `<button class="cmd-btn" data-open-soc-modal="budget" type="button">${esc(ru ? 'Совместный бюджет' : 'Joint Household Budget')}</button>` : ''}
          ${primaryPartner && primaryPartner.can_marry_direct ? `<button class="cmd-btn cmd-primary" data-open-soc-modal="wedding" type="button">${esc(ru ? 'Планировщик свадьбы' : 'Wedding Planner')}</button>` : ''}
          ${disputePartner ? `<button class="cmd-btn cmd-danger" data-open-soc-modal="dispute" type="button">${esc(ru ? 'Разрешить конфликт' : 'Resolve Dispute')}</button>` : ''}
          ${showDating ? `<button class="cmd-btn ${primaryPartner ? '' : 'cmd-primary'}" data-open-soc-modal="dating" type="button">${esc(ru ? 'Знакомства и свахи' : 'Dating & Matchmaking')}</button>` : ''}
        </div>
      </div>
    </div>` : '';

  const renderContactCard = (c) => {
    const acts = Array.isArray(c.available_actions) ? c.available_actions : [];
    const seenCmds = new Set(acts.map((a) => `${a.command_type}:${a.kind}`));
    const btnHTML = [];
    if (c.alive !== false && c.person_id > 0) {
      if (!seenCmds.has('social_action:deepen_bond')) {
        btnHTML.push(`<button class="cmd-btn" data-soc-cmd="social_action" data-soc-payload="${esc(JSON.stringify({ target_id: c.person_id, kind: 'deepen_bond' }))}" type="button">${esc(ru ? 'Провести время' : 'Hang Out')}</button>`);
      }
      if (isAdult && !seenCmds.has('social_action:gift_support')) {
        btnHTML.push(`<button class="cmd-btn" data-soc-cmd="social_action" data-soc-payload="${esc(JSON.stringify({ target_id: c.person_id, kind: 'gift_support' }))}" type="button">${esc(ru ? 'Подарок' : 'Gift')}</button>`);
      }
      acts.slice(0, 4).forEach((a) => {
        btnHTML.push(`<button class="cmd-btn ${a.kind === 'marry' || a.kind === 'propose' || a.kind === 'ask_out' || a.kind === 'date_night' ? 'cmd-primary' : ''}" data-soc-cmd="${esc(a.command_type)}" data-soc-payload="${esc(JSON.stringify(a.payload || {}))}" ${a.enabled === false ? 'disabled' : ''} type="button">${esc(a.title || humanizeEnum(a.kind))}</button>`);
      });
    }
    const trustPct = Math.max(0, Math.min(100, Math.round(Number(c.strength || 0))));
    const compat = Math.round(Number(c.compatibility || 0));
    const compatCls = compat >= 75 ? 'pos' : compat >= 50 ? 'pill-subtle' : 'warn';
    return `
      <div class="sub-card contact-card" data-contact-id="${esc(String(c.person_id || 0))}">
        <div class="kv-row">
          <span class="u-pointer" data-open-dossier="${esc(String(c.person_id || 0))}">
            <strong class="bold">${esc(c.name)}</strong>
            <span class="meta-inline">${esc(formatAge(c.age_years || 0, extra.lang))}${c.city ? ` · ${esc(c.city)}` : ''}</span>
          </span>
          <span class="footer-btn-group">
            ${compat > 0 ? `<span class="pill ${compatCls}" title="${esc(c.compat_tier_text || '')}">${compat}%</span>` : ''}
            <span class="pill ${romanceRels.has(c.relation) ? 'pill-accent' : ''}">${esc(c.relation_text || humanizeEnum(c.relation))}</span>
          </span>
        </div>
        ${c.alive !== false ? `
          <div class="kv-row small-note muted">
            <span>${esc(ru ? 'Доверие' : 'Closeness')} ${trustPct}%${c.romance ? ` · ${esc(ru ? 'Романтика' : 'Romance')} ${Math.round(c.romance)}%` : ''}${c.occupation ? ` · ${esc(c.occupation)}` : ''}</span>
            <button class="link-btn" data-open-dossier="${esc(String(c.person_id || 0))}" type="button">${esc(ru ? 'Досье' : 'Dossier')}</button>
          </div>
          <div class="bar-track"><div class="bar-fill accent" style="width:${trustPct}%"></div></div>
          ${btnHTML.length ? `<div class="action-row">${btnHTML.join('')}</div>` : ''}
        ` : `<div class="muted small-note">${esc(c.death_cause || (ru ? 'Ушёл из жизни' : 'Deceased'))}${c.death_year ? ` · ${c.death_year}` : ''}</div>`}
      </div>`;
  };

  // Redesigned 4-Card Social Circle Priority Selector (UP-77)
  const circleCards = [
    { key: 'family', name: ru ? 'Семья' : 'Family', bw: ru ? '+6% нагр.' : '+6% BW', decay: ru ? '-35% угасание семьи' : '-35% Family decay', net: ru ? 'Базовый шанс связей' : 'Base network odds' },
    { key: 'friends', name: ru ? 'Друзья' : 'Friends', bw: ru ? '+8% нагр.' : '+8% BW', decay: ru ? '-40% угасание друзей' : '-40% Friends decay', net: ru ? '+12% к шансам' : '+12% Network odds' },
    { key: 'work', name: ru ? 'Карьерная сеть' : 'Career Network', bw: ru ? '+14% нагр.' : '+14% BW', decay: ru ? '-30% угасание коллег' : '-30% Work decay', net: ru ? '+35% карьерных связей' : '+35% Career odds' },
    { key: 'useful', name: ru ? 'Сообщество' : 'Community', bw: ru ? '+10% нагр.' : '+10% BW', decay: ru ? '-15% общее угасание' : '-15% All decay', net: ru ? '+20% обществ. связей' : '+20% Civic odds' },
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
          <input id="social-contact-search" class="text-input u-mw-180" type="search" value="${esc(state.socialSearch || '')}" placeholder="${esc(ru ? 'Поиск контакта…' : 'Search contact…')}">
          <select id="social-sort-sel" class="compact-select" aria-label="${esc(ru ? 'Сортировка' : 'Sort contacts')}">
            <option value="closeness" ${curSort === 'closeness' ? 'selected' : ''}>${esc(ru ? 'По близости' : 'Sort: Closeness')}</option>
            <option value="compatibility" ${curSort === 'compatibility' ? 'selected' : ''}>${esc(ru ? 'По совместимости' : 'Sort: Compatibility')}</option>
            <option value="age" ${curSort === 'age' ? 'selected' : ''}>${esc(ru ? 'По возрасту' : 'Sort: Age')}</option>
          </select>
        </div>
      </div>
      <div class="card-grid-2">
        ${filtered.map(renderContactCard).join('') || `<p class="muted small-note">${esc(ru ? 'В этой категории пока нет контактов.' : 'No contacts in this category yet.')}</p>`}
      </div>
    </div>

    ${isAdult ? `
    <div class="card" id="social-circles-priority-panel">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${esc(ru ? 'Приоритет социальных кругов' : 'Social Circle Priority')}</strong>
          <div class="muted small-note">${esc(ru ? 'Определяет, на какой круг направляется основное время и нагрузка в месяц.' : 'Anchor your monthly social bandwidth. Adjusts Load (BW), bond decay, and networking odds.')}</div>
        </div>
      </div>
      <div class="card-grid-4">
        ${circleCards.map((cc) => {
          const isHigh = (circlePriorities[cc.key] || 'norm') === 'high';
          return `
          <button class="priority-select-card ${isHigh ? 'is-selected' : ''}" data-circle-prio="${cc.key}" data-circle-next="${isHigh ? 'norm' : 'high'}" type="button">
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
