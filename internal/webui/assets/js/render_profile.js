/* Profile & Identity, Health & Lifestyle, Mobility, and People/Family Tree Renderers (v2.7.0) */

import { esc, formatMoney } from './format.js';
import { t, humanizeEnum } from './i18n_ui.js';
import { buildFamilyTreeHTML, buildTypologyEmblemSVG } from './render_viz.js';

export function renderProfileIdentityView(wrap, idData, onApply, onOpenActions, extra = {}) {
  if (!wrap) return;
  if (!idData || !idData.meta) {
    wrap.innerHTML = `<p class="muted">Loading profile…</p>`;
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

  const statBar = (lbl, val, cap) => {
    const v = Math.round(Number(val || 0));
    const pct = Math.max(0, Math.min(100, v));
    return `
      <div class="stat-bar-row">
        <div class="kv-row"><span>${esc(lbl)}</span><span class="num bold">${v}/100${cap ? ` <span class="muted small-note">(cap ${Math.round(cap)})</span>` : ''}</span></div>
        <div class="bar-track"><div class="bar-fill healthy" style="width:${pct}%"></div></div>
      </div>`;
  };

  const age = Number(m.age_years || 0);
  const childActs = ['sports', 'olympiad', 'arts', 'coding', 'volunteer'];
  const retPursuits = ['board_advisory', 'mentoring', 'civic_volunteering', 'memoir_craft', 'active_wellness'];

  wrap.innerHTML = `
    <div class="card-grid-2">
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.identity'))}</strong>
          <button class="cmd-btn" data-prof-open="change_gender_identity" type="button">${esc(t('prof.edit_identity'))}</button>
        </div>
        <div class="kv-grid-2">
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.bio_sex'))}</span><span class="bold">${esc(m.bio_sex_label || humanizeEnum(m.bio_sex_id))}</span></div>
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.gender'))}</span><span class="bold">${esc(m.gender_label || humanizeEnum(m.gender_id))}</span></div>
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.orientation'))}</span><span class="pill pill-accent">${esc(m.orientation_label || humanizeEnum(m.orientation_id))}</span></div>
          <div class="kv-block"><span class="kpi-lbl">${esc(t('prof.pronouns'))}</span><span>${esc(m.pronoun_policy_label || humanizeEnum(m.pronoun_policy))}</span></div>
        </div>
        ${law.summary_chip ? `<div class="pill ${law.public_expr_restricted ? 'pill-crit' : 'pos'} legal-pill">${esc(t('prof.legal'))}: ${esc(law.summary_chip)}</div>` : ''}
        <div class="kv-row divider-top"><span class="muted">${esc(t('prof.heritage'))}</span><span>${esc(m.heritage_inline || m.nationality || '—')}</span></div>
        <div class="kv-row"><span class="muted">${esc(t('prof.belief'))}</span><span>${esc(m.belief_summary || m.religion_label || '—')}</span></div>
        ${m.church_tax_notice ? `
          <div class="kv-row"><span class="warn small-note">${esc(m.church_tax_notice)}</span>
          ${m.can_church_tax_opt_out ? `<button class="cmd-btn" data-prof-act="opt_out_church_tax" type="button">${esc(t('prof.opt_out_church'))}</button>` : ''}</div>` : ''}
      </div>

      <div class="card">
        <div class="section-title">${esc(t('prof.innate'))}</div>
        ${statBar('Intellect', innate.intellect, innate.edu_soft_cap)}
        ${statBar('Physique', innate.physique)}
        ${statBar('Charisma', innate.charisma, innate.social_soft_cap)}
        ${statBar('Willpower', innate.willpower)}
        ${statBar('Luck', innate.luck)}
        ${congenital.length ? `<div class="chip-row divider-top">${congenital.map((c) => `<span class="pill">${esc(c)}</span>`).join('')}</div>` : ''}
      </div>

      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.passports'))}</strong>
          <div class="action-row">
            <button class="cmd-btn" data-prof-open="register_birth" type="button">Register Birth</button>
            <button class="cmd-btn" data-prof-open="take_language_course" type="button">${esc(t('prof.study_lang'))}</button>
          </div>
        </div>
        <div class="kv-row"><span class="muted">Passports</span><span class="bold">${esc(passports.join(', ') || m.nationality || '—')}</span></div>
        <div class="kv-row"><span class="muted">Tax Residency</span><span>${esc(m.tax_residency_iso3 || '—')} · ${esc(m.tax_regime_text || '')}</span></div>
        <div class="chip-row divider-top">
          ${langs.map((lg) => `<span class="pill ${lg.is_native ? 'pos' : lg.is_active ? 'pill-accent' : ''}">${esc(lg.name)}&nbsp;<strong>${esc(lg.cefr || '')}</strong></span>`).join('') || '<span class="muted">—</span>'}
        </div>
      </div>

      <div class="card">
        <div class="section-title">${esc(t('prof.traits'))}</div>
        <div class="kv-row"><span class="muted">Lifestyle</span><span class="bold">${esc(m.lifestyle_label || humanizeEnum(m.lifestyle_tier))}</span></div>
        <div class="chip-row">
          ${[...traits, ...earned].map((tr) => `<span class="pill">${esc(tr)}</span>`).join('') || '<span class="muted">No traits recorded yet.</span>'}
        </div>
        <div class="divider-top">
          <div class="kpi-lbl">Hobbies</div>
          ${hobbies.map((hb) => `<div class="kv-row"><span>${esc(hb.label)}</span><span class="muted">${esc(hb.tier)} · ${Math.round(hb.skill || 0)}</span></div>`).join('') || '<div class="muted small-note">No active hobbies.</div>'}
        </div>
      </div>
    </div>

    ${typ ? `
      <div class="card" id="typology-compass-card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Поведенческая типология и эмблема' : 'Behavioral Typology & Botanical Emblem')}</strong>
          <div class="action-row">
            <span class="pill pill-accent">${esc(typ.archetype_code || '')} · ${esc(typ.archetype_name || '')}</span>
            <button id="btn-export-life-album" class="cmd-btn" type="button">${esc(ru ? 'Печатный PDF-альбом' : 'Printable PDF Life Album')}</button>
          </div>
        </div>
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
                    <span><strong>${esc(ax.name)}</strong> <span class="muted small-note">(${esc(ax.neg_label)} ↔ ${esc(ax.pos_label)})</span></span>
                    <span class="num bold">${v >= 0 ? '+' : ''}${v} <span class="pill">${esc(ax.pole_code)}</span></span>
                  </div>
                  <div class="axis-track"><div class="axis-center"></div><div class="axis-dot" style="left:${pct}%"></div></div>
                </div>`;
            }).join('')}
            ${typ.aspiration ? `<div class="sub-card divider-top">
              <div class="kv-row"><strong>${esc(ru ? 'Жизнь, которой я хочу' : 'The Life I Wish For')}</strong><span class="pill pos">${esc(typ.aspiration.archetype_code)} · ${esc(typ.aspiration.archetype_name)}</span></div>
              <div class="small-note">${esc(typ.aspiration.delta_narrative || '')}</div>
            </div>` : ''}
          </div>
        </div>
        ${aspPairs.length ? `
          <details class="divider-top" id="bt-reflection-details">
            <summary class="bold" style="cursor:pointer;">${esc(ru ? 'Пройти парную рефлексию «Жизнь, которой я хочу» (10 пар · Брэдли — Терри)' : 'Take "The Life I Wish For" Pairwise Reflection (10 Pairs · Bradley–Terry)')}</summary>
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
          <span class="pill pill-accent">${esc(m.childhood_activity_label || 'None')}</span>
        </div>
        <div class="action-row">
          ${childActs.map((a) => `<button class="cmd-btn ${m.childhood_activity_id === a ? 'cmd-primary' : ''}" data-child-act="${a}" type="button">${esc(humanizeEnum(a))}</button>`).join('')}
        </div>
      </div>` : ''}

    ${(m.retired || age >= 65) ? `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('prof.ret_pursuit'))}</strong>
          <span class="pill pill-accent">${esc(m.retirement_pursuit_label || 'None')}</span>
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
        onApply('change_belief', { mode: 'opt_out_church_tax' });
      }
    });
  });
  wrap.querySelectorAll('[data-child-act]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('modern:cmd:set_childhood_activity', { activity: btn.dataset.childAct }));
  });
  wrap.querySelectorAll('[data-ret-pursuit]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('modern:cmd:set_retirement_pursuit', { pursuit: btn.dataset.retPursuit }));
  });
  const albBtn = wrap.querySelector('#btn-export-life-album');
  if (albBtn && extra.onExportAlbum) {
    albBtn.addEventListener('click', () => extra.onExportAlbum());
  }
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
  const habits = (idData && idData.meta && idData.meta.habits) || [];
  const opts = (lifeOpts && lifeOpts.items) || [];
  const subs = (subsData && subsData.items) || [];
  const activePlans = subs.filter((s) => s.group === 'active');
  const catPlans = subs.filter((s) => s.group === 'catalog');
  const ar = (extra.agency_rhythm && extra.agency_rhythm.meta) || {};
  const sanc = (extra.sanctuary && extra.sanctuary.meta) || {};
  const ru = extra.lang === 'ru';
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

  const rhythmCardHTML = `
    <div class="card" id="life-rhythm-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Недельный ритм жизни (40 блоков)' : 'Weekly Life Rhythm (40 Blocks)')}</strong>
        <span class="pill pill-accent" id="rhythm-total-pill">${blocks.reduce((a, b) => a + b, 0)}/40 · ${ar.rhythm_bw || 14} BW</span>
      </div>
      <div class="action-row">
        ${['grind_career', 'upskill', 'network', 'scout_deals', 'recover'].map((pf) => `<button class="cmd-btn" data-rhythm-preset="${pf}" type="button">${esc(t('focus.' + pf, humanizeEnum(pf)))}</button>`).join('')}
        ${ar.custom_rhythm_active ? `<button class="cmd-btn" data-rhythm-reset="1" type="button">${esc(ru ? 'Сброс к фокусу' : 'Legacy Focus')}</button>` : ''}
      </div>
      <div class="rhythm-grid">
        ${blocks.map((val, idx) => `
          <label class="rhythm-row">
            <span class="small-note">${esc(slotLabels[idx])}</span>
            <input type="range" min="0" max="28" value="${val}" data-rhythm-slot="${idx}">
            <span class="num bold" data-rhythm-val="${idx}">${val}</span>
          </label>`).join('')}
      </div>
      <div class="action-row divider-top">
        <button id="btn-apply-rhythm" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить ритм (40)' : 'Apply Weekly Rhythm (40)')}</button>
        ${moodlets.length ? `<div class="moodlet-strip">${moodlets.map((m) => `<span class="pill ${Number(m.valence || 0) >= 0 ? 'pos' : 'warn'}">${esc(m.label)} (${m.months_left}m)</span>`).join('')}</div>` : ''}
      </div>
    </div>`;

  const agencyCardHTML = `
    <div class="card-grid-2" id="agency-wishes-vows-card">
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Желания, страхи и личные цели' : 'Wishes, Fears & Custom Goals')}</strong>
          <span class="pill">${ar.total_whims_done || 0} ★</span>
        </div>
        ${whims.length ? whims.map((w) => `
          <div class="kv-row">
            <span><span class="pill ${w.kind === 'fear' ? 'warn' : 'pill-accent'}">${esc(w.kind === 'fear' ? (ru ? 'Страх' : 'Fear') : (ru ? 'Желание' : 'Wish'))}</span> ${esc(w.label)} <span class="muted small-note">(${w.months_left}m)</span></span>
            <span>
              ${w.kind === 'fear' && !w.confronted ? `<button class="cmd-btn cmd-primary" data-confront-fear="${esc(w.id)}" type="button">${esc(ru ? 'Преодолеть' : 'Confront')}</button>` : ''}
              <button class="cmd-btn" data-dismiss-whim="${esc(w.id)}" type="button">×</button>
            </span>
          </div>`).join('') : `<p class="muted small-note">${esc(ru ? 'Новые желания появятся в следующем месяце.' : 'Rolling wishes appear as life unfolds.')}</p>`}
        <div class="divider-top">
          <div class="kpi-lbl">${esc(ru ? 'Личные цели' : 'Custom Goals')}</div>
          ${goals.map((g) => `<div class="kv-row"><span>${esc(g.title)} <span class="muted small-note">(${esc(g.metric_label)} ≥ ${g.target_value})</span></span><span class="pill ${g.completed ? 'pos' : ''}">${g.completed ? '★' : (g.deadline_left ? `${g.deadline_left}m` : 'Active')}</span></div>`).join('') || ''}
          <div class="form-row divider-top">
            <input id="custom-goal-title" class="text-input" type="text" maxlength="80" placeholder="${esc(ru ? 'Название цели…' : 'Goal title…')}">
            <select id="custom-goal-metric" class="compact-select">
              <option value="savings_usd">${esc(ru ? 'Сбережения ($)' : 'Savings ($)')}</option>
              <option value="education">${esc(ru ? 'Образование' : 'Education')}</option>
              <option value="health">${esc(ru ? 'Здоровье' : 'Health')}</option>
              <option value="countries_visited">${esc(ru ? 'Страны' : 'Countries')}</option>
            </select>
            <input id="custom-goal-target" class="text-input" style="max-width:88px" type="number" min="1" value="5000">
            <button id="btn-add-custom-goal" class="cmd-btn cmd-primary" type="button">+</button>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="section-title">${esc(ru ? 'Личные жизненные обеты' : 'Personal Life Vows')}</div>
        ${vows.map((v) => `
          <div class="kv-row">
            <div>
              <div class="bold">${esc(v.name)} ${v.active ? `<span class="pill pos">${v.sustained_months}m</span>` : ''}</div>
              <div class="muted small-note">${esc(v.desc)}</div>
            </div>
            <div>
              ${!v.active
                ? `<button class="cmd-btn" data-take-vow="${esc(v.id)}" type="button">${esc(ru ? 'Принять' : 'Adopt')}</button>`
                : v.pending_crossroads
                  ? `<button class="cmd-btn cmd-primary" data-resolve-vow="${esc(v.id)}" data-vow-res="make_amends" type="button">${esc(ru ? 'Искупить' : 'Amends')}</button> <button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button>`
                  : `<button class="cmd-btn" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button>`}
            </div>
          </div>`).join('') || `<p class="muted small-note">—</p>`}
      </div>
    </div>`;

  const ritualsCardHTML = `
    <div class="card" id="personal-rituals-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Личные ритуалы (1–2 BW)' : 'Signature Personal Rituals (1–2 BW)')}</strong>
        <span class="muted small-note">${esc(ru ? 'Формируют главу «Как они жили»' : 'Shapes "How They Lived" Memoir')}</span>
      </div>
      <div class="card-grid-2">
        ${rituals.map((r) => `
          <div class="sub-card ${r.active ? 'selected-card' : ''}">
            <div class="kv-row"><strong class="${r.active ? 'accent' : ''}">${esc(r.name)}</strong><span class="pill">${r.bandwidth} BW · ${esc(r.cost_text)}</span></div>
            <div class="muted small-note">${esc(r.desc)}</div>
            <button class="cmd-btn ${r.active ? 'cmd-primary' : ''}" data-toggle-ritual="${esc(r.id)}" type="button">${r.active ? (ru ? 'Активен' : 'Active') : (ru ? 'Начать' : 'Start')}</button>
          </div>`).join('') || ''}
      </div>
    </div>`;

  const passionColHTML = `
    <div class="card-grid-2" id="passion-collections-card">
      <div class="card">
        <div class="section-title">${esc(ru ? 'Проекты дела жизни (Magnum Opus)' : 'Magnum Opus Passion Projects')}</div>
        ${passions.map((p) => `
          <div class="sub-card">
            <div class="kv-row"><strong>${esc(p.title || p.name)}</strong><span class="pill ${p.completed ? 'pos' : 'pill-accent'}">${p.completed ? (ru ? 'Реликвия' : 'Heirloom') : `${p.progress_months}/${p.target_months}m`}</span></div>
            ${p.inscription ? `<div class="muted small-note">“${esc(p.inscription)}”</div>` : ''}
            ${!p.completed ? `<button class="cmd-btn cmd-primary" data-advance-passion="${esc(p.id)}" type="button">${esc(ru ? 'Продвинуть проект' : 'Workshop Sprint')}</button>` : ''}
          </div>`).join('')}
        <div class="action-row divider-top">
          ${passionOpts.slice(0, 5).map((opt) => `<button class="cmd-btn" data-start-passion="${esc(opt.kind)}" type="button">${esc(opt.name)} (${esc(opt.cost_text)})</button>`).join('')}
        </div>
      </div>

      <div class="card">
        <div class="section-title">${esc(ru ? 'Коллекции и личная галерея (5/5)' : 'Themed Collections & Gallery (5/5)')}</div>
        ${collections.slice(0, 7).map((col) => {
          const nextPiece = (col.pieces || []).find((pc) => !pc.owned);
          return `
            <div class="kv-row">
              <div>
                <div class="bold">${esc(col.name)} <span class="pill ${col.completed ? 'pos' : ''}">${col.owned_count}/${col.total_count}</span></div>
                <div class="muted small-note">${nextPiece ? `${esc(nextPiece.name)} (${esc(nextPiece.price_text)})` : (col.museum_loan ? (ru ? 'В музейной галерее' : 'On Museum Loan') : (ru ? 'Коллекция собрана!' : 'Set Complete!'))}</div>
              </div>
              <div>
                ${nextPiece ? `<button class="cmd-btn" data-acq-col="${esc(col.id)}" data-acq-piece="${esc(nextPiece.piece_id)}" type="button">${esc(ru ? 'Купить' : 'Acquire')}</button>` : ''}
                ${col.completed && !col.museum_loan ? `<button class="cmd-btn cmd-primary" data-loan-col="${esc(col.id)}" type="button">${esc(ru ? 'В музей' : 'Museum Loan')}</button>` : ''}
              </div>
            </div>`;
        }).join('') || ''}
      </div>
    </div>`;

  wrap.innerHTML = `
    ${rhythmCardHTML}
    ${agencyCardHTML}
    ${ritualsCardHTML}
    ${passionColHTML}
    <div class="card">
      <div class="section-title">Lifestyle Tier &amp; Monthly Living Standard</div>
      <div class="card-grid-3">
        ${opts.map((o) => `
          <div class="sub-card ${o.current ? 'selected-card' : ''}">
            <div class="kv-row"><strong class="${o.current ? 'accent' : ''}">${esc(o.label)}</strong><span class="num bold">${esc(o.monthly_cost)}</span></div>
            <div class="muted small-note">BW: ${o.bw_cost} · Stress: ${o.stress_delta >= 0 ? '+' : ''}${o.stress_delta}</div>
            <div class="small-note">${esc(o.health_cue || '')} ${esc(o.rep_cue || '')}</div>
            <button class="cmd-btn ${o.current ? 'cmd-primary' : ''}" data-set-lifestyle="${esc(o.tier)}" ${o.current || o.unaffordable ? 'disabled' : ''} type="button">${o.current ? 'Active' : 'Select'}</button>
          </div>`).join('') || '<p class="muted">No lifestyle tiers loaded.</p>'}
      </div>
    </div>
    <div class="card-grid-2">
      <div class="card">
        <div class="section-title">Habits &amp; Recovery</div>
        ${habits.map((h) => `
          <div class="kv-row">
            <span>${esc(h.label)} <span class="muted">(${esc(h.stage_text)})</span></span>
            <button class="cmd-btn" data-quit-habit="${esc(h.kind)}" type="button">Quit / Rehab</button>
          </div>`).join('') || '<p class="muted">No active substance habits.</p>'}
        <div class="action-row divider-top">
          <button class="cmd-btn" data-health-cmd="medical_screening" type="button">Medical Checkup</button>
          <button class="cmd-btn" data-health-cmd="attend_therapy" type="button">Therapy Session</button>
          <button class="cmd-btn" data-health-cmd="take_vacation" type="button">Take Vacation</button>
        </div>
      </div>
      <div class="card">
        <div class="section-title">Insurance &amp; Recurring Plans (${esc((subsData && subsData.meta && subsData.meta.healthcare_regime) || '')})</div>
        ${activePlans.map((p) => `
          <div class="kv-row">
            <span class="bold">${esc(p.name)} <span class="muted">${esc(p.upkeep)}</span></span>
            <button class="cmd-btn" data-cancel-sub="${esc(p.entity_id)}" type="button">Cancel</button>
          </div>`).join('') || '<p class="muted">No active recurring plans.</p>'}
        ${catPlans.filter((p) => !p.owned).slice(0, 6).map((p) => `
          <div class="kv-row">
            <span>${esc(p.name)} <span class="muted">${esc(formatMoney(p.upkeep))}/mo</span></span>
            <button class="cmd-btn cmd-primary" data-buy-sub="${esc(p.def_id)}" ${p.blocked ? 'disabled' : ''} type="button">Subscribe</button>
          </div>`).join('')}
      </div>
    </div>`;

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
  // v2.23.0 Life Rhythm, Wishes, Goals, Vows, Rituals, Passion Projects & Collections bindings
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
      const title = (wrap.querySelector('#custom-goal-title') || {}).value || '';
      const metric = (wrap.querySelector('#custom-goal-metric') || {}).value || 'savings_usd';
      const target = Number((wrap.querySelector('#custom-goal-target') || {}).value || 1000);
      if (onApply) onApply('add_custom_goal', { title, metric_kind: metric, target_value: Math.max(1, target) });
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

export function renderKinshipFamilyView(wrap, treeData, contacts, parentingData, elderData, familyPlanData, onApply) {
  if (!wrap) return;
  const ftm = (treeData && treeData.meta) || {};
  const children = (parentingData && parentingData.items) || [];
  const parents = (elderData && elderData.items) || [];
  const fpm = (familyPlanData && familyPlanData.meta) || {};

  wrap.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">Dynasty Gen</div><div class="kpi-val accent">Gen ${ftm.dynasty_gen || 1}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Living Kin</div><div class="kpi-val pos">${ftm.living_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Deceased</div><div class="kpi-val muted">${ftm.deceased_count || 0}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Heirlooms</div><div class="kpi-val">${ftm.heirloom_count || 0}</div></div>
    </div>
    <div class="card">
      <div class="section-title">5-Generation Family Tree</div>
      ${buildFamilyTreeHTML(treeData)}
    </div>
    <div class="card-grid-2">
      <div class="card">
        <div class="section-title">Parenting &amp; Minor Children</div>
        ${children.map((c) => `
          <div class="sub-card">
            <div class="kv-row"><span class="bold">${esc(c.name)} (${c.age_years}y)</span><span class="pill">${esc(c.focus_text || humanizeEnum(c.focus))}</span></div>
            <div class="muted small-note">Involvement ${c.involvement}% · Trust ${c.trust}% · ${esc(c.school_plan || '')}</div>
          </div>`).join('') || '<p class="muted">No minor children in household.</p>'}
        <div class="action-row divider-top">
          <button class="cmd-btn" data-fam-act="try_conceive" type="button">Try to Conceive</button>
          ${fpm.can_start_ivf ? `<button class="cmd-btn" data-fam-act="start_ivf" type="button">IVF (${esc(fpm.ivf_cost)})</button>` : ''}
          <button class="cmd-btn" data-fam-act="start_adoption" type="button">Adopt / Kafala</button>
          <button class="cmd-btn" data-fam-act="become_foster_parent" type="button">Become Foster Parent</button>
          <button class="cmd-btn" data-fam-act="accept_kinship_guardianship" type="button">Kinship Guardianship</button>
        </div>
      </div>
      <div class="card">
        <div class="section-title">Elder Care &amp; Aging Parents</div>
        ${parents.map((p) => `
          <div class="sub-card">
            <div class="kv-row"><span class="bold">${esc(p.name)} (${p.age_years}y)</span><span class="pill">${esc(p.care_mode_tx || humanizeEnum(p.care_mode))}</span></div>
            <div class="muted small-note">${esc(p.care_need || '')} · Quality ${p.care_quality}% · ${esc(p.monthly_cost || '')}</div>
            ${p.person_id ? `<div class="action-row"><button class="cmd-btn" data-estrange-id="${esc(String(p.person_id))}" type="button">Estrange / Cut Ties</button></div>` : ''}
          </div>`).join('') || '<p class="muted">No parents currently requiring elder care.</p>'}
      </div>
    </div>`;

  wrap.querySelectorAll('[data-fam-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const a = btn.dataset.famAct;
      if (a === 'try_conceive') onApply('family_plan', { mode: 'try_conceive' });
      else if (a === 'start_ivf') onApply('family_plan', { mode: 'start_ivf' });
      else if (a === 'start_adoption') onApply('family_plan', { mode: 'start_adoption' });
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

export function renderMobilityAndTravelView(wrap, mobData, travelData, onApply) {
  if (!wrap) return;
  const mm = (mobData && mobData.meta) || {};
  const pathways = (mobData && mobData.items) || [];
  const visas = Array.isArray(mm.visas) ? mm.visas : [];
  const dests = (travelData && travelData.items) || [];

  wrap.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">Passports</div><div class="kpi-val accent">${esc((mm.passports || []).join(', ') || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Tax Residency</div><div class="kpi-val">${esc(mm.tax_residency_iso3 || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">PR Progress</div><div class="kpi-val">${mm.stay_months || 0}/${mm.pr_req_months || 60}m</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Active Visas</div><div class="kpi-val">${visas.length}</div></div>
    </div>
    <div class="card">
      <div class="section-title">Visa &amp; Residency Pathways (${esc(mm.target_name || mm.target_iso3 || '')})</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>Pathway</th><th>Fee</th><th>Capital Req.</th><th>Odds</th><th>Status</th></tr></thead>
          <tbody>${pathways.map((p) => `
            <tr>
              <td class="bold">${esc(p.name)}</td>
              <td>${esc(p.fee_text || '—')}</td>
              <td>${esc(p.min_capital || '—')}</td>
              <td class="num">${esc(p.odds_text || '—')}</td>
              <td><span class="pill ${p.eligible ? 'pos' : ''}">${p.already_held ? 'Held' : p.eligible ? 'Eligible' : esc(p.blocked || 'Locked')}</span></td>
            </tr>`).join('') || '<tr><td colspan="5" class="muted">Select a country on the World Map to inspect visa pathways.</td></tr>'}</tbody>
        </table>
      </div>
    </div>
    <div class="card">
      <div class="section-title">Destination Travel &amp; Passport Stamps</div>
      <div class="card-grid-3">
        ${dests.slice(0, 12).map((d) => `
          <div class="sub-card">
            <div class="kv-row"><span class="bold">${esc(d.country)} (${esc(d.iso3)})</span><span class="pill ${d.visited ? 'pos' : ''}">${d.visited ? 'Visited' : esc(d.cost_text)}</span></div>
            <button class="cmd-btn" data-travel-iso="${esc(d.iso3)}" type="button">Travel</button>
          </div>`).join('') || '<p class="muted">No travel destinations loaded.</p>'}
      </div>
    </div>`;

  wrap.querySelectorAll('[data-travel-iso]').forEach((btn) => {
    btn.addEventListener('click', () => onApply && onApply('take_vacation', { destination_iso3: btn.dataset.travelIso }));
  });
}
