/* Profile & Identity View + Belief & Aspiration Modals */

import { state } from '../state.js';
import { esc, renderSkeleton } from '../format.js';
import { t, icon, humanizeEnum, explainTypologyCode, localizeCountryISO } from '../i18n_ui.js';
import { infoPopover, confirmDialog, gatedActionButton, resolveText, submitModalCommand } from '../ui_kit.js';
import { buildTypologyEmblemSVG } from '../render_viz.js';
import {
  CANONICAL_RELIGIONS,
  getAvailabilityMap,
  ensureDialogHost,
  traitTipHtml,
  hobbyTipHtml,
} from './profile_shared.js';
import type { LocalizedValue } from '../types/app.js';
import type { HobbyItemLike, PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions } from '../types/panels.js';

interface TypologyAxisRow extends PanelRecord {
  name?: LocalizedValue;
  neg_label?: LocalizedValue;
  pos_label?: LocalizedValue;
  pole_code?: LocalizedValue;
  value?: number | string;
}

interface TypologyAspiration extends PanelRecord {
  choices?: number[];
  axes?: number[];
  archetype_code?: LocalizedValue;
  archetype_name?: LocalizedValue;
  delta_narrative?: LocalizedValue;
}

interface TypologyData extends PanelRecord {
  archetype_code?: string;
  archetype_name?: LocalizedValue;
  archetype_desc?: LocalizedValue;
  axes?: number[];
  axis_rows?: TypologyAxisRow[];
  aspiration?: TypologyAspiration | null;
}

interface AspirationPair extends PanelRecord {
  prompt?: LocalizedValue;
  left_label?: LocalizedValue;
  right_label?: LocalizedValue;
}

// Display-First Religion & Belief Modal (PT-36 · change_belief)
export function openBeliefModal(
  idMeta: PanelRecord | null | undefined,
  onApply: PanelApplyFn,
  lang: string = state.lang,
): void {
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
  body.querySelectorAll<HTMLButtonElement>('[data-belief-mode]').forEach((b) => {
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
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'change_belief', { mode }, { submitBtn: b });
      }
    });
  });
  const convBtn = body.querySelector<HTMLButtonElement>('#btn-belief-convert');
  if (convBtn) {
    convBtn.addEventListener('click', () => {
      const sel = body.querySelector<HTMLSelectElement>('#belief-target-sel');
      const target_religion = (sel && sel.value) || 'catholic';
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'change_belief', { mode: 'convert', target_religion }, { submitBtn: convBtn });
      }
    });
  }
  if (!dlg.open) dlg.showModal();
}

// Display-First Aspiration Reflection Modal (SYS-02 · 10 pairwise choices inside <dialog>)
export function openAspirationReflectionModal(
  typ: TypologyData | null | undefined,
  aspPairs: readonly AspirationPair[] | null | undefined,
  onSaveAspiration: ((choices: number[]) => Promise<unknown> | unknown) | null | undefined,
  lang: string = state.lang,
): void {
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
  const btBtn = body.querySelector<HTMLButtonElement>('#btn-bt-submit');
  if (btBtn) {
    btBtn.addEventListener('click', () => {
      const choices: number[] = [];
      for (let i = 0; i < Math.max(10, pairs.length); i++) {
        const sel = body.querySelector<HTMLInputElement>(`input[name="bt_pair_${i}"]:checked`);
        choices.push(sel ? Number(sel.value) : 0);
      }
      if (typeof onSaveAspiration === 'function') {
        const res = onSaveAspiration(choices.slice(0, 10));
        if (res && typeof (res as Promise<unknown>).then === 'function') {
          void (res as Promise<unknown>).then((val) => { if (val !== false) dlg.close(); });
          return;
        }
        if (res === false) return;
      }
      dlg.close();
    });
  }
  if (!dlg.open) dlg.showModal();
}

export function renderProfileIdentityView(
  wrap: HTMLElement | null,
  idData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  onOpenActions?: ((cmd?: string) => void) | null,
  extra: ProfileExtraOptions = {},
): void {
  if (!wrap) return;
  if (!idData || !idData.meta) {
    wrap.innerHTML = renderSkeleton('profile');
    return;
  }
  const m = (idData.meta || {}) as PanelRecord;
  const typ = (extra.typology || null) as TypologyData | null;
  const aspPairsWrap = extra.aspiration_pairs as { pairs?: AspirationPair[] } | null | undefined;
  const aspPairs = (aspPairsWrap && aspPairsWrap.pairs) || [];
  const langStr = String(extra.lang || state.lang || 'en');
  const ru = langStr === 'ru';
  const darkMode = extra.darkMode !== false;
  const availMap = getAvailabilityMap(extra);
  const law = (m.host_law || {}) as PanelRecord;
  const innate = (m.innate || {}) as PanelRecord;
  const langs = ((idData.items || []) as PanelRecord[]).filter((i) => i.kind === 'language');
  const traits = Array.isArray(m.traits) ? m.traits : [];
  const earned = Array.isArray(m.earned_traits) ? m.earned_traits : [];
  const congenital = Array.isArray(m.congenital_traits) ? m.congenital_traits : [];
  const hobbies = (Array.isArray(m.hobbies) ? m.hobbies : []) as (HobbyItemLike | LocalizedValue)[];
  const passports = Array.isArray(m.passports) ? m.passports : [];

  const age = Number(m.age_years ?? extra.ageYears ?? 0);
  const showAdultIdentity = m.show_adult_identity !== undefined ? Boolean(m.show_adult_identity) : age >= 13;
  const canEditIdentity = m.can_edit_identity !== undefined ? Boolean(m.can_edit_identity) : age >= 13;
  const canChangeBelief = age >= 16;
  const birthRegistered = m.birth_registered !== false;
  const canRegisterBirth = !birthRegistered && (age >= 14 || Boolean(m.can_register_birth));

  const statBar = (lbl: string, val: unknown, cap: unknown, tipDesc: string): string => {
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
  const typExplain = typ ? explainTypologyCode(typ.archetype_code, langStr) : '';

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
        <div class="kv-row"><span class="muted">${esc(t('prof.passports_lbl'))}</span><span class="bold">${esc(passports.map((p) => localizeCountryISO(String(p), String(p), state.lang)).join(', ') || resolveText(m.nationality, '—'))}</span></div>
        <div class="kv-row"><span class="muted">${esc(t('prof.tax_residency'))}</span><span>${esc(m.tax_residency_iso3 ? localizeCountryISO(String(m.tax_residency_iso3), String(m.tax_residency_iso3), state.lang) : resolveText(m.residence_country, '—'))}${m.tax_regime_text ? ` · ${esc(resolveText(m.tax_regime_text, ''))}` : ''}</span></div>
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
            const hbObj = hb && typeof hb === 'object' ? (hb as HobbyItemLike) : null;
            const hbLbl = resolveText(hbObj ? (hbObj.label || hbObj.name || humanizeEnum(hbObj.id)) : hb, '');
            const hbTier = hbObj && hbObj.tier ? resolveText(hbObj.tier, '') : '';
            const hbSkill = hbObj && hbObj.skill !== undefined ? Math.round(Number(hbObj.skill || 0)) : null;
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
              <div class="kv-row"><strong>${esc(ru ? 'Жизнь, которой я хочу' : 'The Life I Wish For')}</strong><span class="pill pos typo-code-badge" title="${esc(explainTypologyCode(String(typ.aspiration.archetype_code || ''), langStr))}">${esc(resolveText(typ.aspiration.archetype_code, ''))} · ${esc(resolveText(typ.aspiration.archetype_name, ''))}</span></div>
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

  wrap.querySelectorAll<HTMLElement>('[data-prof-open]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.profOpen === 'transition_step' && typeof extra.onOpenIdentity === 'function') {
        (extra.onOpenIdentity as () => void)();
        return;
      }
      if (onOpenActions) onOpenActions(btn.dataset.profOpen);
    });
  });
  const beliefBtn = wrap.querySelector('[data-open-belief]');
  if (beliefBtn) {
    beliefBtn.addEventListener('click', () => openBeliefModal(m, onApply, langStr));
  }
  const openBtBtn = wrap.querySelector('#btn-open-bt-reflection');
  if (openBtBtn) {
    openBtBtn.addEventListener('click', () => openAspirationReflectionModal(typ, aspPairs, extra.onSaveAspiration, langStr));
  }
  wrap.querySelectorAll('[data-jump-lifestyle]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (typeof extra.onOpenLifestyle === 'function') (extra.onOpenLifestyle as () => void)();
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-prof-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.profAct === 'opt_out_church_tax' && onApply) {
        void onApply('church_tax_opt_out', {});
      }
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-child-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('modern:cmd:set_childhood_activity', { activity: btn.dataset.childAct });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-ret-pursuit]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('modern:cmd:set_retirement_pursuit', { pursuit: btn.dataset.retPursuit });
    });
  });
}
