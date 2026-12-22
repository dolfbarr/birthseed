/* Profile & Identity, Health & Lifestyle, Mobility, and People/Family Tree Renderers (100% EN/RU, Zero BW, Zero Parentheses) */

import { esc, formatMoney, formatAge, formatMonths, renderSkeleton } from './format.js';
import { t, icon, humanizeEnum, infoTip, explainTypologyCode } from './i18n_ui.js';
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

  const statBar = (lbl, val, cap) => {
    const v = Math.round(Number(val || 0));
    const pct = Math.max(0, Math.min(100, v));
    const capPct = cap ? Math.max(0, Math.min(100, Math.round(Number(cap)))) : 0;
    return `
      <div class="stat-bar-row">
        <div class="kv-row"><span>${esc(lbl)}</span><span class="num bold">${v}/100${cap ? `<span class="meta-inline">${esc(t('prof.cap'))} ${capPct}</span>` : ''}</span></div>
        <div class="bar-track bar-track-cap"><div class="bar-fill accent" style="width:${pct}%"></div>${capPct ? `<span class="cap-tick" style="left:${capPct}%" title="${esc(t('prof.cap'))} ${capPct}"></span>` : ''}</div>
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
        ${statBar(t('prof.intellect'), innate.intellect, innate.edu_soft_cap)}
        ${statBar(t('prof.physique'), innate.physique)}
        ${statBar(t('prof.charisma'), innate.charisma, innate.social_soft_cap)}
        ${statBar(t('prof.willpower'), innate.willpower)}
        ${statBar(t('prof.luck'), innate.luck)}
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
        <div class="section-title">${esc(t('prof.traits'))}</div>
        <div class="kv-row"><span class="muted">${esc(t('prof.lifestyle_lbl'))}</span><span class="bold">${esc(m.lifestyle_label || humanizeEnum(m.lifestyle_tier))}</span></div>
        <div class="chip-row">
          ${[...traits, ...earned].map((tr) => `<span class="pill">${esc(tr)}</span>`).join('') || `<span class="muted small-note">${esc(t('prof.no_traits'))}</span>`}
        </div>
        <div class="divider-top">
          <div class="kpi-lbl">${esc(t('prof.hobbies_lbl'))}</div>
          ${hobbies.map((hb) => `<div class="kv-row"><span>${esc(hb.label)}</span><span class="muted">${esc(hb.tier)} · ${Math.round(hb.skill || 0)}</span></div>`).join('') || `<div class="muted small-note">${esc(t('prof.no_hobbies'))}</div>`}
        </div>
      </div>
    </div>

    ${typ ? `
      <div class="card" id="typology-compass-card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Поведенческая типология и эмблема' : 'Behavioral Typology & Botanical Emblem')}</strong>
          <span class="pill pill-accent typo-code-badge" title="${esc(typExplain)}">${esc(typ.archetype_code || '')} · ${esc(typ.archetype_name || '')} ${icon('info', 'ico-xs')}</span>
        </div>
        ${typExplain ? `<div class="muted small-note">${esc(typExplain)}</div>` : ''}
        <div class="typology-layout">
          <div class="emblem-box">
            ${buildTypologyEmblemSVG(typ.axes, typ.aspiration ? typ.aspiration.axes : null, darkMode)}
            <div class="muted small-note" style="text-align:center;">${esc(typ.aspiration ? (ru ? 'Сплошной: прожитое · Пунктир: желаемое' : 'Solid: Lived · Dashed: Aspired') : (typ.archetype_code || ''))}</div>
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
        ${aspPairs.length ? `
          <details class="divider-top" id="bt-reflection-details">
            <summary class="bold" style="cursor:pointer;">${esc(ru ? 'Пройти парную рефлексию «Жизнь, которой я хочу» · 10 пар' : 'Take "The Life I Wish For" Pairwise Reflection · 10 Pairs')}</summary>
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
          </details>` : ''}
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
    btn.addEventListener('click', () => onOpenActions && onOpenActions(btn.dataset.profOpen));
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

export function renderHealthLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = extra.lang === 'ru';
  if (!idData && !lifeOpts && !extra.agency_rhythm) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const age = Number((idData && idData.meta && idData.meta.age_years) || 0);
  const habits = (idData && idData.meta && idData.meta.habits) || [];
  const opts = (lifeOpts && lifeOpts.items) || [];
  const subs = (subsData && subsData.items) || [];
  const activePlans = subs.filter((s) => s.group === 'active');
  const catPlans = subs.filter((s) => s.group === 'catalog');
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
  const loadWord = ru ? 'Нагрузка' : 'Load';

  // 1. Elevated Living Standard (TOP of Health & Lifestyle!)
  const lifestyleCardHTML = `
    <div class="card" id="lifestyle-tier-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Уровень жизни и ежемесячный бюджет' : 'Living Standard & Monthly Lifestyle Tier')}</strong>
        ${age < 18 ? `<span class="pill">${icon('lock', 'ico-xs')} ${esc(ru ? 'Выбор с 18 лет' : 'Unlocks at 18+')}</span>` : ''}
      </div>
      <div class="card-grid-3">
        ${opts.map((o) => {
          const locked = Boolean(o.age_locked) || age < 18;
          const disabled = o.current || o.unaffordable || locked;
          const btnLbl = o.current
            ? (ru ? 'Активен' : 'Active')
            : locked
              ? (ru ? 'С 18 лет' : 'Age 18+')
              : o.unaffordable
                ? (ru ? 'Недостаточно средств' : 'Insufficient Cash')
                : (ru ? 'Выбрать' : 'Select');
          return `
          <div class="sub-card ${o.current ? 'selected-card' : ''}">
            <div class="kv-row"><strong class="${o.current ? 'accent' : ''}">${esc(o.label)}</strong><span class="num bold">${esc(o.monthly_cost)}</span></div>
            <div class="muted small-note">${esc(loadWord)} ${o.bw_cost} ${infoTip('tip.bw')} · ${esc(ru ? 'Стресс' : 'Stress')} ${o.stress_delta >= 0 ? '+' : ''}${o.stress_delta}</div>
            <div class="small-note">${esc(o.health_cue || '')} ${esc(o.rep_cue || '')}</div>
            <button class="cmd-btn ${o.current ? 'cmd-primary' : ''}" data-set-lifestyle="${esc(o.tier)}" ${disabled ? 'disabled' : ''} type="button">${esc(btnLbl)}</button>
          </div>`;
        }).join('') || `<p class="muted small-note">${esc(ru ? 'Уровни жизни не загружены.' : 'No lifestyle tiers loaded.')}</p>`}
      </div>
    </div>`;

  // 2. Elevated Weekly Life Rhythm (40 Blocks) — Stitch 40-Block Visual Grid + Sliders
  const slotCols = ['var(--accent)', 'var(--secondary, #486178)', 'var(--warning)', 'var(--positive)', 'var(--chart-4, #6d28d9)', 'var(--chart-6, #0f766e)'];
  const visualBlocks = [];
  blocks.forEach((cnt, idx) => {
    for (let k = 0; k < Math.max(0, Math.min(40, cnt)); k++) {
      if (visualBlocks.length < 40) visualBlocks.push(`<div class="rhythm-cell" style="background:${slotCols[idx % slotCols.length]}" title="${esc(slotLabels[idx])}"></div>`);
    }
  });
  while (visualBlocks.length < 40) visualBlocks.push('<div class="rhythm-cell rhythm-cell-empty"></div>');

  const rhythmCardHTML = `
    <div class="card" id="life-rhythm-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Недельный ритм жизни · 40 блоков' : 'Weekly Life Rhythm · 40 Blocks')}</strong>
        <span class="pill pill-accent" id="rhythm-total-pill">${blocks.reduce((a, b) => a + b, 0)}/40 · ${esc(loadWord)} ${ar.rhythm_bw || 14} ${infoTip('tip.bw')}</span>
      </div>
      <div class="rhythm-40-strip" aria-hidden="true">${visualBlocks.join('')}</div>
      <div class="action-row">
        ${['grind_career', 'upskill', 'network', 'scout_deals', 'recover'].map((pf) => `<button class="cmd-btn" data-rhythm-preset="${pf}" type="button">${esc(t('focus.' + pf, humanizeEnum(pf)))}</button>`).join('')}
        ${ar.custom_rhythm_active ? `<button class="cmd-btn" data-rhythm-reset="1" type="button">${esc(ru ? 'Сброс к фокусу' : 'Default Focus')}</button>` : ''}
      </div>
      <div class="rhythm-grid">
        ${blocks.map((val, idx) => `
          <label class="rhythm-row">
            <span class="small-note"><i class="leg-dot" style="background:${slotCols[idx % slotCols.length]};margin-right:5px;"></i>${esc(slotLabels[idx])}</span>
            <input type="range" min="0" max="28" value="${val}" data-rhythm-slot="${idx}">
            <span class="num bold" data-rhythm-val="${idx}">${val}</span>
          </label>`).join('')}
      </div>
      <div class="action-row divider-top">
        <button id="btn-apply-rhythm" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить ритм · 40' : 'Apply Weekly Rhythm · 40')}</button>
        ${moodlets.length ? `<div class="moodlet-strip">${moodlets.map((m) => `<span class="pill ${Number(m.valence || 0) >= 0 ? 'pos' : 'warn'}">${esc(m.label)} · ${esc(formatMonths(m.months_left, extra.lang))}</span>`).join('')}</div>` : ''}
      </div>
    </div>`;

  // 3. Wishes, Fears, Dynamic 10-Metric Custom Goal Builder & Personal Life Vows
  const firstSpec = GOAL_METRIC_SPECS[0];
  const agencyCardHTML = `
    <div class="card-grid-2" id="agency-wishes-vows-card">
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Желания, страхи и личные цели' : 'Wishes, Fears & Custom Goals')}</strong>
          <span class="pill">${icon('star-filled', 'ico-xs')} ${ar.total_whims_done || 0}</span>
        </div>
        ${whims.length ? whims.map((w) => `
          <div class="kv-row">
            <span><span class="pill ${w.kind === 'fear' ? 'warn' : 'pill-accent'}">${esc(w.kind === 'fear' ? (ru ? 'Страх' : 'Fear') : (ru ? 'Желание' : 'Wish'))}</span> ${esc(w.label)}<span class="meta-inline">${esc(formatMonths(w.months_left, extra.lang))}</span></span>
            <span class="footer-btn-group">
              ${w.kind === 'fear' && !w.confronted ? `<button class="cmd-btn cmd-primary" data-confront-fear="${esc(w.id)}" type="button">${esc(ru ? 'Преодолеть' : 'Confront')}</button>` : ''}
              <button class="cmd-btn icon-only" data-dismiss-whim="${esc(w.id)}" type="button" aria-label="${esc(ru ? 'Скрыть' : 'Dismiss')}">${icon('x', 'ico-xs')}</button>
            </span>
          </div>`).join('') : `<p class="muted small-note">${esc(ru ? 'Новые желания появятся в следующем месяце.' : 'Rolling wishes appear as life unfolds.')}</p>`}
        <div class="divider-top">
          <div class="kpi-lbl">${esc(ru ? 'Личные цели' : 'Custom Goals')}</div>
          ${goals.map((g) => `<div class="kv-row"><span>${esc(g.title)}<span class="meta-inline">${esc(g.metric_label)} ≥ ${g.target_value}</span></span><span class="pill ${g.completed ? 'pos' : ''}">${g.completed ? icon('check', 'ico-xs') : (g.deadline_left ? esc(formatMonths(g.deadline_left, extra.lang)) : esc(ru ? 'Активна' : 'Active'))}</span></div>`).join('') || ''}
          <div class="goal-builder-grid divider-top">
            <label class="field-label"><span>${esc(ru ? 'Название цели' : 'Goal Name')}</span>
              <input id="custom-goal-title" class="text-input" type="text" maxlength="80" placeholder="${esc(ru ? 'Напр. Накопить подушку…' : 'e.g. Emergency Fund…')}">
            </label>
            <label class="field-label"><span>${esc(ru ? 'Показатель' : 'Metric')}</span>
              <select id="custom-goal-metric" class="select-input">
                ${GOAL_METRIC_SPECS.map((s) => `<option value="${esc(s.id)}">${esc(ru ? s.ru : s.en)}</option>`).join('')}
              </select>
            </label>
            <label class="field-label"><span id="custom-goal-target-lbl">${esc(ru ? `Цель · ${firstSpec.unitRu}` : `Target · ${firstSpec.unitEn}`)}</span>
              <input id="custom-goal-target" class="text-input" type="number" min="${firstSpec.min}" max="${firstSpec.max}" value="${firstSpec.def}" placeholder="${esc(ru ? firstSpec.phRu : firstSpec.phEn)}">
            </label>
            <button id="btn-add-custom-goal" class="cmd-btn cmd-primary" type="button">${icon('plus', 'ico-xs')} ${esc(ru ? 'Добавить' : 'Add')}</button>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Личные жизненные обеты' : 'Personal Life Vows')}</strong>
          ${age < 18 ? `<span class="pill">${icon('lock', 'ico-xs')} 18+</span>` : ''}
        </div>
        ${vows.map((v) => `
          <div class="kv-row">
            <div>
              <div class="bold">${esc(v.name)} ${v.active ? `<span class="pill pos">${esc(formatMonths(v.sustained_months, extra.lang))}</span>` : ''}</div>
              <div class="muted small-note">${esc(v.desc)}</div>
            </div>
            <div>
              ${!v.active
                ? `<button class="cmd-btn" data-take-vow="${esc(v.id)}" ${age < 18 ? 'disabled' : ''} type="button">${esc(ru ? 'Принять' : 'Adopt')}</button>`
                : v.pending_crossroads
                  ? `<div class="action-row"><button class="cmd-btn cmd-primary" data-resolve-vow="${esc(v.id)}" data-vow-res="make_amends" type="button">${esc(ru ? 'Искупить' : 'Amends')}</button><button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button></div>`
                  : `<button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button>`}
            </div>
          </div>`).join('') || `<p class="muted small-note">—</p>`}
      </div>
    </div>`;

  // 4. Signature Personal Rituals (with live affordability & age gating!)
  const ritualsCardHTML = `
    <div class="card" id="personal-rituals-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Личные ритуалы · 1–2 ед. нагрузки' : 'Signature Personal Rituals · 1–2 Load')} ${infoTip('tip.bw')}</strong>
        <span class="muted small-note">${esc(ru ? 'Формируют главу «Как они жили»' : 'Shapes "How They Lived" Memoir')}</span>
      </div>
      <div class="card-grid-2">
        ${rituals.map((r) => {
          const avail = r.active || r.available !== false;
          const lockTxt = r.lock_reason || '';
          return `
          <div class="sub-card ${r.active ? 'selected-card' : ''}">
            <div class="kv-row"><strong class="${r.active ? 'accent' : ''}">${esc(r.name)}</strong><span class="pill">${esc(loadWord)} ${r.bandwidth} · ${esc(r.cost_text)}</span></div>
            <div class="muted small-note">${esc(r.desc)}</div>
            <button class="cmd-btn ${r.active ? 'cmd-primary' : ''}" data-toggle-ritual="${esc(r.id)}" ${avail ? '' : 'disabled'} title="${esc(lockTxt)}" type="button">${esc(r.active ? (ru ? 'Активен' : 'Active') : (avail ? (ru ? 'Начать' : 'Start') : (lockTxt || (ru ? 'Недоступно' : 'Locked'))))}</button>
          </div>`;
        }).join('') || ''}
      </div>
    </div>`;

  // 5. Magnum Opus Passion Projects & Themed Collections
  const passionColHTML = `
    <div class="card-grid-2" id="passion-collections-card">
      <div class="card">
        <div class="section-title">${esc(ru ? 'Проекты дела жизни · Magnum Opus' : 'Magnum Opus Passion Projects')}</div>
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
    </div>`;

  const hcRegime = (subsData && subsData.meta && subsData.meta.healthcare_regime) || '';

  wrap.innerHTML = `
    ${lifestyleCardHTML}
    ${rhythmCardHTML}
    ${agencyCardHTML}
    ${ritualsCardHTML}
    ${passionColHTML}
    <div class="card-grid-2">
      <div class="card">
        <div class="section-title">${esc(ru ? 'Привычки и восстановление' : 'Habits & Recovery')}</div>
        ${habits.map((h) => `
          <div class="kv-row">
            <span>${esc(h.label)}<span class="meta-inline">${esc(h.stage_text)}</span></span>
            <button class="cmd-btn" data-quit-habit="${esc(h.kind)}" type="button">${esc(ru ? 'Реабилитация' : 'Quit / Rehab')}</button>
          </div>`).join('') || `<p class="muted small-note">${esc(ru ? 'Вредных привычек нет.' : 'No active substance habits.')}</p>`}
        ${age >= 18 ? `<div class="action-row divider-top">
          <button class="cmd-btn" data-health-cmd="preventive_screening" type="button">${esc(ru ? 'Медосмотр' : 'Medical Checkup')}</button>
          <button class="cmd-btn" data-health-cmd="attend_therapy" type="button">${esc(ru ? 'Сеанс терапии' : 'Therapy Session')}</button>
          <button class="cmd-btn" data-health-cmd="take_vacation" type="button">${esc(ru ? 'Отпуск' : 'Take Vacation')}</button>
        </div>` : `<div class="muted small-note divider-top">${esc(ru ? 'Платные медосмотры и отпуск доступны с 18 лет.' : 'Adult screenings, therapy, and vacations unlock at 18+.')}</div>`}
      </div>
      <div class="card">
        <div class="section-title">${esc(ru ? 'Страхование и подписки' : 'Insurance & Recurring Plans')}${hcRegime ? ` · ${esc(hcRegime)}` : ''}</div>
        ${activePlans.map((p) => `
          <div class="kv-row">
            <span class="bold">${esc(p.name)}<span class="meta-inline">${esc(p.upkeep)}</span></span>
            <button class="cmd-btn" data-cancel-sub="${esc(p.entity_id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>
          </div>`).join('') || `<p class="muted small-note">${esc(ru ? 'Активных подписок пока нет.' : 'No active recurring plans.')}</p>`}
        ${catPlans.filter((p) => !p.owned).slice(0, 6).map((p) => `
          <div class="kv-row">
            <span>${esc(p.name)}<span class="meta-inline">${esc(formatMoney(p.upkeep))}/${esc(ru ? 'мес.' : 'mo')}</span></span>
            <button class="cmd-btn cmd-primary" data-buy-sub="${esc(p.def_id)}" ${p.blocked || age < 18 ? 'disabled' : ''} type="button">${esc(ru ? 'Оформить' : 'Subscribe')}</button>
          </div>`).join('')}
      </div>
    </div>`;

  // Wire handlers
  wrap.querySelectorAll('[data-set-lifestyle]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('set_lifestyle', { tier: btn.dataset.setLifestyle }));
  });
  wrap.querySelectorAll('[data-quit-habit]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('quit_habit', { kind: btn.dataset.quitHabit }));
  });
  wrap.querySelectorAll('[data-health-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply(btn.dataset.healthCmd, {}));
  });
  wrap.querySelectorAll('[data-cancel-sub]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('cancel_subscription', { item_id: Number(btn.dataset.cancelSub) }));
  });
  wrap.querySelectorAll('[data-buy-sub]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('buy_item', { item_def_id: btn.dataset.buySub }));
  });

  // Dynamic 10-Metric Custom Goal Builder adaptive target input
  const metricSel = wrap.querySelector('#custom-goal-metric');
  const targetInp = wrap.querySelector('#custom-goal-target');
  const targetLbl = wrap.querySelector('#custom-goal-target-lbl');
  if (metricSel && targetInp && targetLbl) {
    metricSel.addEventListener('change', () => {
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metricSel.value) || firstSpec;
      targetLbl.textContent = ru ? `Цель · ${spec.unitRu}` : `Target · ${spec.unitEn}`;
      targetInp.min = String(spec.min);
      targetInp.max = String(spec.max);
      targetInp.value = String(spec.def);
      targetInp.placeholder = ru ? spec.phRu : spec.phEn;
    });
  }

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
    const pill = wrap.querySelector('#rhythm-total-pill');
    if (pill) pill.textContent = `${sum}/40`;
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
  const addGoalBtn = wrap.querySelector('#btn-add-custom-goal');
  if (addGoalBtn) {
    addGoalBtn.addEventListener('click', () => {
      const title = ((wrap.querySelector('#custom-goal-title') || {}).value || '').trim();
      const metric = (wrap.querySelector('#custom-goal-metric') || {}).value || 'savings_usd';
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metric) || firstSpec;
      const target = Number((wrap.querySelector('#custom-goal-target') || {}).value || spec.def);
      const finalTitle = title || (ru ? `${spec.ru}: ${target}` : `${spec.en}: ${target}`);
      if (onApply) onApply('add_custom_goal', { title: finalTitle, metric_kind: metric, target_value: Math.max(1, target) });
    });
  }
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
}

export function renderKinshipFamilyView(wrap, treeData, contacts, parentingData, elderData, familyPlanData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = extra.lang === 'ru';
  if (!treeData && !parentingData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const ftm = (treeData && treeData.meta) || {};
  const children = (parentingData && parentingData.items) || [];
  const parents = (elderData && elderData.items) || [];
  const fpm = (familyPlanData && familyPlanData.meta) || {};
  const age = Number(extra.ageYears || 0);
  const isAdult = age >= 18;

  wrap.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Поколение' : 'Dynasty Gen')}</div><div class="kpi-val accent">${esc(ru ? `Пок. ${ftm.dynasty_gen || 1}` : `Gen ${ftm.dynasty_gen || 1}`)}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Живых родных' : 'Living Kin')}</div><div class="kpi-val pos">${ftm.living_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Ушедших' : 'Deceased')}</div><div class="kpi-val muted">${ftm.deceased_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Реликвии' : 'Heirlooms')}</div><div class="kpi-val">${ftm.heirloom_count || 0}</div></div>
    </div>
    <div class="card">
      <div class="section-title">${esc(ru ? 'Семейное древо · 5 поколений' : '5-Generation Family Tree')}</div>
      ${buildFamilyTreeHTML(treeData)}
    </div>
    <div class="card-grid-2">
      <div class="card">
        <div class="section-title">${esc(ru ? 'Дети и планирование семьи' : 'Parenting & Minor Children')}</div>
        ${children.map((c) => `
          <div class="sub-card">
            <div class="kv-row"><span><span class="bold">${esc(c.name)}</span><span class="meta-inline">${esc(formatAge(c.age_years, extra.lang))}</span></span><span class="pill">${esc(c.focus_text || humanizeEnum(c.focus))}</span></div>
            <div class="muted small-note">${esc(ru ? 'Вовлечённость' : 'Involvement')} ${c.involvement}% · ${esc(ru ? 'Доверие' : 'Trust')} ${c.trust}%${c.school_plan ? ` · ${esc(c.school_plan)}` : ''}</div>
          </div>`).join('') || `<p class="muted small-note">${esc(ru ? 'Несовершеннолетних детей в семье пока нет.' : 'No minor children in household.')}</p>`}
        ${isAdult ? `<div class="action-row divider-top">
          <button class="cmd-btn" data-fam-act="toggle_ttc" type="button">${esc(ru ? 'Планировать ребёнка' : 'Try to Conceive')}</button>
          ${fpm.can_start_ivf ? `<button class="cmd-btn" data-fam-act="start_ivf" type="button">${esc(ru ? 'ЭКО' : 'IVF')} · ${esc(fpm.ivf_cost)}</button>` : ''}
          <button class="cmd-btn" data-fam-act="start_adoption" type="button">${esc(ru ? 'Усыновление' : 'Adopt / Kafala')}</button>
          <button class="cmd-btn" data-fam-act="become_foster_parent" type="button">${esc(ru ? 'Приёмная семья' : 'Become Foster Parent')}</button>
          <button class="cmd-btn" data-fam-act="accept_kinship_guardianship" type="button">${esc(ru ? 'Опека над роднёй' : 'Kinship Guardianship')}</button>
        </div>` : `<div class="muted small-note divider-top">${esc(ru ? 'Планирование семьи открывается с 18 лет.' : 'Family planning unlocks at age 18.')}</div>`}
      </div>
      <div class="card">
        <div class="section-title">${esc(ru ? 'Уход за пожилыми родителями' : 'Elder Care & Aging Parents')}</div>
        ${parents.map((p) => {
          const pid = p.parent_id || p.person_id || '';
          return `
          <div class="sub-card">
            <div class="kv-row"><span><span class="bold">${esc(p.name)}</span><span class="meta-inline">${esc(formatAge(p.age_years, extra.lang))}</span></span><span class="pill">${esc(p.care_mode_tx || humanizeEnum(p.care_mode))}</span></div>
            <div class="muted small-note">${esc(p.care_need || '')} · ${esc(ru ? 'Качество' : 'Quality')} ${p.care_quality}%${p.monthly_cost ? ` · ${esc(p.monthly_cost)}` : ''}</div>
            ${pid && isAdult ? `<div class="action-row"><button class="cmd-btn" data-estrange-id="${esc(String(pid))}" type="button">${esc(ru ? 'Прекратить общение' : 'Estrange / Cut Ties')}</button></div>` : ''}
          </div>`;
        }).join('') || `<p class="muted small-note">${esc(ru ? 'Пожилых родителей, нуждающихся в уходе, сейчас нет.' : 'No parents currently requiring elder care.')}</p>`}
      </div>
    </div>`;

  wrap.querySelectorAll('[data-fam-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const a = btn.dataset.famAct;
      if (a === 'toggle_ttc') onApply('modern:family_plan', { kind: 'toggle_ttc' });
      else if (a === 'start_ivf') onApply('modern:family_plan', { kind: 'start_ivf' });
      else if (a === 'start_adoption') onApply('modern:family_plan', { kind: 'start_adoption' });
      else if (a === 'become_foster_parent') onApply('become_foster_parent', {});
      else if (a === 'accept_kinship_guardianship') onApply('accept_kinship_guardianship', {});
    });
  });
  wrap.querySelectorAll('[data-estrange-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) onApply('estrange_relative', { target_id: Number(btn.dataset.estrangeId) });
    });
  });
}

export function renderMobilityAndTravelView(wrap, mobData, travelData, onApply, extra = {}) {
  if (!wrap) return;
  const ru = extra.lang === 'ru';
  if (!mobData && !travelData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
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

  wrap.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Паспорта' : 'Passports')}</div><div class="kpi-val accent">${esc((mm.passports || []).join(', ') || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Налоговое резид.' : 'Tax Residency')}</div><div class="kpi-val">${esc(mm.tax_residency_iso3 || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Путь к ПМЖ' : 'PR Progress')}</div><div class="kpi-val">${mm.stay_months || 0}/${mm.pr_req_months || 60} ${esc(ru ? 'мес.' : 'm')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Активные визы' : 'Active Visas')}</div><div class="kpi-val">${visas.length}</div></div>
    </div>
    <div class="card">
      <div class="section-title">${esc(ru ? 'Визы и пути переезда' : 'Visa & Residency Pathways')}${targetLbl ? ` · ${esc(targetLbl)}` : ''}</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Программа' : 'Pathway')}</th><th>${esc(ru ? 'Сбор' : 'Fee')}</th><th>${esc(ru ? 'Капитал' : 'Capital Req.')}</th><th class="num">${esc(ru ? 'Шанс' : 'Odds')}</th><th>${esc(ru ? 'Действие / Статус' : 'Action / Status')}</th></tr></thead>
          <tbody>${pathways.map((p) => `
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
            </tr>`).join('') || `<tr><td colspan="5" class="muted">${esc(ru ? 'Выберите страну на карте мира, чтобы изучить визовые программы.' : 'Select a country on the World Map to inspect visa pathways.')}</td></tr>`}</tbody>
        </table>
      </div>
    </div>
    ${filteredCities.length ? `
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
    <div class="card">
      <div class="section-title">${esc(ru ? 'Путешествия и штампы в паспорте' : 'Destination Travel & Passport Stamps')}</div>
      <div class="card-grid-3">
        ${dests.slice(0, 12).map((d) => `
          <div class="sub-card">
            <div class="kv-row"><span><span class="bold">${esc(d.country)}</span><span class="meta-inline">${esc(d.iso3)}</span></span><span class="pill ${d.visited ? 'pos' : ''}">${d.visited ? esc(ru ? 'Посещено' : 'Visited') : esc(d.cost_text)}</span></div>
            <button class="cmd-btn" data-travel-iso="${esc(d.iso3)}" type="button">${esc(ru ? 'Поехать' : 'Travel')}</button>
          </div>`).join('') || `<p class="muted small-note">${esc(ru ? 'Направления путешествий не загружены.' : 'No travel destinations loaded.')}</p>`}
      </div>
    </div>`;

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
      if (btn.dataset.langStop === '1') onApply('take_language_course', { language_id: '', stop: true });
      else onApply('take_language_course', { language_id: btn.dataset.langCourse });
    });
  });
  wrap.querySelectorAll('[data-travel-iso]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('take_vacation', { mode: 'abroad', target_iso3: btn.dataset.travelIso }));
  });
}
