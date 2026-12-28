/* Profile & Identity View + Belief & Aspiration Modals */

import { state } from '../state.js';
import { esc, renderSkeleton } from '../format.js';
import { t, icon, humanizeEnum, explainTypologyCode, localizeCountryISO } from '../i18n_ui.js';
import { card, infoPopover, confirmDialog, gatedActionButton, kvRow, modalFooter, resolveText, submitModalCommand } from '../ui_kit.js';
import { TW, cx, btnClass, pillClass, barFillClass, type PillTone } from '../tw_classes.js';
import { buildTypologyEmblemSVG } from '../render_viz.js';
import { openLabeledFieldsModal } from './center_shared.js';
import {
  isHukouPointsEligibleContext,
  renderHukouActionButtonHTML,
  renderInstitutionBadgesHTML,
} from './v500_modals.js';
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
    <div class="${TW.subCard}">
      <div class="${TW.kvRow}">
        <span class="${TW.muted}">${esc(t('prof.belief'))}</span>
        <span class="${TW.bold}">${esc(curSummary)}</span>
      </div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
        ? 'Вы можете усилить практику, ослабить соблюдение, принять другую религию или полностью отказаться от религии и стать светским.'
        : 'Deepen your observance, step back, convert to another tradition, or leave religion to become secular.')}</div>
    </div>

    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Изменить глубину практики' : 'Adjust Observance')}</div>
      <div class="${TW.actionRow}">
        <button class="${btnClass({ card: true })}" data-belief-mode="deepen_practice" type="button">${esc(ru ? 'Углубить практику' : 'Deepen Practice')}</button>
        <button class="${btnClass({ card: true })}" data-belief-mode="step_back" type="button">${esc(ru ? 'Стать менее религиозным' : 'Step Back Practice')}</button>
        <button class="${btnClass({ variant: 'danger', card: true })}" data-belief-mode="disaffiliate" type="button">${esc(ru ? 'Отказаться от религии (светский)' : 'Leave Religion (Secular)')}</button>
      </div>
    </div>

    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Перейти в другую религию' : 'Convert to Another Religion')}</div>
      <label class="${TW.fieldLabel}" for="belief-target-sel"><span>${esc(ru ? 'Новая традиция' : 'Target Religion')}</span>
        <select id="belief-target-sel" class="${TW.selectInput}">
          ${convertOptions.map((r) => `<option value="${esc(r.id)}">${esc(ru ? r.ru : r.en)}</option>`).join('')}
        </select>
      </label>
      ${modalFooter(
        `<button class="${btnClass({ card: true })}" data-close="dlg-belief" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
        `<button id="btn-belief-convert" class="${btnClass({ variant: 'primary', card: true })}" type="button">${esc(ru ? 'Принять веру' : 'Convert')}</button>`,
        { divider: false },
      )}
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
    <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
      ? 'Выберите более близкий полюс в каждой из 10 пар — ваш цветок желаний наложится поверх прожитой типологии.'
      : 'Choose the closer pole across 10 pairs to overlay your aspired flower on your lived typology.')}</div>
    <div class="${TW.btPairsList}" id="bt-pairs-form">
      ${pairs.map((p, idx) => {
        const prev = (typ && typ.aspiration && Array.isArray(typ.aspiration.choices) && typ.aspiration.choices[idx]) || 0;
        return `
          <div class="${TW.btPairRow}">
            <div class="${cx(TW.smallNote, TW.bold)}">${idx + 1}. ${esc(resolveText(p.prompt, ''))}</div>
            <div class="${TW.btPairBtns}">
              <label class="${TW.btOpt}"><input type="radio" name="bt_pair_${idx}" value="-1" ${prev === -1 ? 'checked' : ''}><span>${esc(resolveText(p.left_label, ''))}</span></label>
              <label class="${TW.btOpt}"><input type="radio" name="bt_pair_${idx}" value="1" ${prev === 1 ? 'checked' : ''}><span>${esc(resolveText(p.right_label, ''))}</span></label>
            </div>
          </div>`;
      }).join('')}
    </div>
    ${modalFooter(
      `<button class="${btnClass()}" data-close="dlg-aspiration-reflection" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
      `<button id="btn-bt-submit" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сохранить и наложить цветок желаний' : 'Fit & Overlay Aspired Flower')}</button>`,
    )}`;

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
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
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
      <div class="${TW.statBarRow}">
        <div class="${TW.kvRow}">
          <span class="${TW.kvLblWithTip}"><span>${esc(lbl)}</span>${infoPopover({ label: lbl, what: tipDesc })}</span>
          <span class="${cx(TW.num, TW.bold)}">${v}/${scaleMax}${capNum ? `<span class="${TW.metaInline}">${esc(t('prof.cap'))} ${capNum}</span>` : ''}</span>
        </div>
        <div class="${TW.barTrackCap}"><div class="${barFillClass('accent')}" style="width:${pct.toFixed(1)}%"></div></div>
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
    ? `<button class="${btnClass({ card: true })}" data-prof-open="register_birth" type="button">${esc(t('prof.register_birth'))}</button>`
    : '';

  wrap.innerHTML = `
    <div class="${TW.cardGrid2}">
      ${card({
        title: esc(t('prof.identity')),
        actionsHtml: canEditIdentity ? `<button class="${btnClass({ card: true })}" data-prof-open="transition_step" type="button">${esc(t('prof.edit_identity'))}</button>` : '',
        bodyHtml: `
        <div class="${TW.kvGrid2}">
          <div class="${TW.kvBlock}"><span class="${TW.kpiLbl}">${esc(t('prof.bio_sex'))}</span><span class="${TW.bold}">${esc(resolveText(m.bio_sex_label || humanizeEnum(m.bio_sex_id), '—'))}</span></div>
          <div class="${TW.kvBlock}"><span class="${TW.kpiLbl}">${esc(t('prof.gender'))}</span><span class="${TW.bold}">${esc(resolveText(m.gender_label || humanizeEnum(m.gender_id), '—'))}</span></div>
          ${showAdultIdentity ? `<div class="${TW.kvBlock}"><span class="${TW.kpiLbl}">${esc(t('prof.orientation'))}</span><span class="${pillClass({ tone: 'accent' })}">${esc(resolveText(m.orientation_label || humanizeEnum(m.orientation_id), '—'))}</span></div>` : ''}
          <div class="${TW.kvBlock}"><span class="${TW.kpiLbl}">${esc(t('prof.pronouns'))}</span><span>${esc(resolveText(m.pronoun_policy_label || humanizeEnum(m.pronoun_policy), '—'))}</span></div>
        </div>
        ${(() => {
          if (!showAdultIdentity || !law.summary_chip) return '';
          const legalCrit = Boolean(law.discreet_recommended || (law.public_expr_restricted && law.can_discreet_toggle));
          const legalTone: PillTone = legalCrit ? 'crit' : (law.public_expr_restricted ? '' : 'pos');
          const legalLead = legalCrit
            ? 'pill pill-wrap pill-crit legal-pill'
            : (law.public_expr_restricted ? 'pill pill-wrap legal-pill' : 'pill pill-wrap pos legal-pill');
          const legalUtils = pillClass({ tone: legalTone, wrap: true, extra: TW.legalPill })
            .split(/\s+/)
            .filter((tok) => tok && tok !== 'pill' && tok !== 'pill-wrap' && tok !== 'pill-crit' && tok !== 'pos' && tok !== 'legal-pill')
            .join(' ');
          return `<div class="${cx(legalLead, legalUtils)}">${esc(t('prof.legal'))}: ${esc(resolveText(law.summary_chip, ''))}</div>`;
        })()}
        ${renderInstitutionBadgesHTML(ov, ru)}
        ${kvRow({ label: t('prof.heritage'), value: resolveText(m.heritage_inline || m.nationality, '—'), labelMuted: true, className: TW.dividerTop })}
        <div class="${TW.kvRow}" id="profile-belief-row">
          <span class="${TW.muted}">${esc(t('prof.belief'))}</span>
          <span class="${TW.bold}">${esc(resolveText(m.belief_summary || m.religion_label, '—'))}</span>
        </div>
        ${beliefBtnHTML ? `<div class="${TW.actionRow}">${beliefBtnHTML}</div>` : ''}
        ${m.church_tax_notice ? `
          <div class="${TW.kvRow}"><span class="${cx(TW.warn, TW.smallNote)}">${esc(resolveText(m.church_tax_notice, ''))}</span>
          ${m.can_church_tax_opt_out && age >= 16 ? `<button class="${btnClass({ card: true })}" data-prof-act="opt_out_church_tax" type="button">${esc(t('prof.opt_out_church'))}</button>` : ''}</div>` : ''}`,
      })}

      ${card({
        bodyHtml: `
        <div class="${TW.sectionTitle}">${esc(t('prof.innate'))}</div>
        ${statBar(t('prof.intellect'), innate.intellect, innate.edu_soft_cap, ru ? 'Ускоряет обучение, поступление в вуз и сложные профессии.' : 'Governs study speed, university admissions, and analytical career ceiling.')}
        ${statBar(t('prof.physique'), innate.physique, 0, ru ? 'Поддерживает здоровье, выносливость и спортивные успехи.' : 'Supports vitality, physical endurance, and athletic performance.')}
        ${statBar(t('prof.charisma'), innate.charisma, innate.social_soft_cap, ru ? 'Улучшает переговоры, социальные связи и политический успех.' : 'Boosts interviews, salary negotiations, relationships, and leadership.')}
        ${statBar(t('prof.willpower'), innate.willpower, 0, ru ? 'Повышает устойчивость к стрессу, привычкам и выгоранию.' : 'Strengthens stress buffer, habit recovery, and vow discipline.')}
        ${statBar(t('prof.luck'), innate.luck, 0, ru ? 'Влияет на редкие удачные события и неожиданные шансы.' : 'Subtly improves serendipitous opportunities and rare windfalls.')}
        ${congenital.length ? `<div class="${cx(TW.chipRow, TW.dividerTop)}">${congenital.map((c) => `<span class="${pillClass()}">${esc(resolveText(c, ''))}</span>`).join('')}</div>` : ''}`,
      })}

      ${card({
        title: esc(t('prof.passports')),
        actionsHtml: `
          <div class="${TW.actionRow}">
            ${regBirthBtnHTML}
            ${age >= 18 && isHukouPointsEligibleContext(ov) ? renderHukouActionButtonHTML(ru) : ''}
            ${age >= 6 ? `<button class="${btnClass({ card: true })}" data-prof-open="take_language_course" type="button">${esc(t('prof.study_lang'))}</button>` : ''}
          </div>`,
        bodyHtml: `
        ${kvRow({ label: t('prof.passports_lbl'), value: passports.map((p) => localizeCountryISO(String(p), String(p), state.lang)).join(', ') || resolveText(m.nationality, '—'), labelMuted: true, bold: true })}
        ${kvRow({ label: t('prof.tax_residency'), value: `${m.tax_residency_iso3 ? localizeCountryISO(String(m.tax_residency_iso3), String(m.tax_residency_iso3), state.lang) : resolveText(m.residence_country, '—')}${m.tax_regime_text ? ` · ${resolveText(m.tax_regime_text, '')}` : ''}`, labelMuted: true })}
        <div class="${cx(TW.chipRow, TW.dividerTop)}">
          ${langs.map((lg) => `<span class="${pillClass({ tone: lg.is_native ? 'pos' : lg.is_active ? 'accent' : '' })}">${esc(resolveText(lg.name, ''))}${lg.cefr ? `&nbsp;<strong>${esc(lg.cefr)}</strong>` : ''}</span>`).join('') || `<span class="${TW.muted}">—</span>`}
        </div>`,
      })}

      ${card({
        title: esc(t('prof.traits')),
        actionsHtml: age >= 18 ? `<button class="${btnClass({ variant: 'ghost', card: true })}" data-jump-lifestyle="1" type="button">${esc(ru ? 'Изменить уклад' : 'Edit Lifestyle')}</button>` : '',
        bodyHtml: `
        ${kvRow({
          label: t('prof.lifestyle_lbl'),
          labelMuted: true,
          valueHtml: `<span class="${TW.footerBtnGroup}">
            <span class="${TW.bold}">${esc(resolveText(m.lifestyle_label || humanizeEnum(m.lifestyle_tier), '—'))}</span>
            ${age >= 18 ? `<button class="${TW.linkBtn}" data-jump-lifestyle="1" type="button">${esc(ru ? 'Сменить' : 'Change')}</button>` : ''}
          </span>`,
        })}
        <div class="${TW.chipRow}">
          ${[...traits, ...earned].map((tr) => {
            const trTxt = resolveText(tr, '');
            return trTxt ? `<span class="${TW.traitTipChip}"><span class="${pillClass()}">${esc(trTxt)}</span>${traitTipHtml(trTxt, ru)}</span>` : '';
          }).join('') || `<span class="${cx(TW.muted, TW.smallNote)}">${esc(t('prof.no_traits'))}</span>`}
        </div>
        <div class="${TW.dividerTop}">
          <div class="${TW.kpiLbl}">${esc(t('prof.hobbies_lbl'))}</div>
          ${hobbies.map((hb) => {
            const hbObj = hb && typeof hb === 'object' ? (hb as HobbyItemLike) : null;
            const hbLbl = resolveText(hbObj ? (hbObj.label || hbObj.name || humanizeEnum(hbObj.id)) : hb, '');
            const hbTier = hbObj && hbObj.tier ? resolveText(hbObj.tier, '') : '';
            const hbSkill = hbObj && hbObj.skill !== undefined ? Math.round(Number(hbObj.skill || 0)) : null;
            const metaTxt = [hbTier, hbSkill !== null ? `${hbSkill}` : ''].filter(Boolean).join(' · ');
            return kvRow({
              labelHtml: `<span class="${TW.kvLblWithTip}"><span>${esc(hbLbl)}</span>${hobbyTipHtml(hb, ru)}</span>`,
              value: metaTxt || (ru ? 'Активно' : 'Active'),
              tone: 'muted',
            });
          }).join('') || `<div class="${cx(TW.muted, TW.smallNote)}">${esc(t('prof.no_hobbies'))}</div>`}
        </div>`,
      })}
    </div>

    ${typ ? card({
      id: 'typology-compass-card',
      title: esc(ru ? 'Поведенческая типология и эмблема' : 'Behavioral Typology & Botanical Emblem'),
      badgeHtml: `
          <span class="${TW.footerBtnGroup}">
            <span class="${pillClass({ tone: 'accent', extra: TW.typoCodeBadge })}" title="${esc(typExplain)}">${esc(resolveText(typ.archetype_code, ''))} · ${esc(resolveText(typ.archetype_name, ''))}</span>
            ${infoPopover({ label: resolveText(typ.archetype_name || typ.archetype_code, ''), what: typExplain || resolveText(typ.archetype_desc, '') })}
          </span>`,
      bodyHtml: `
        ${typExplain ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(typExplain)}</div>` : ''}
        <div class="${TW.typologyLayout}">
          <div class="${TW.emblemBox}">
            ${buildTypologyEmblemSVG(typ.axes, typ.aspiration ? typ.aspiration.axes : null, darkMode)}
            <div class="${cx(TW.muted, TW.smallNote, TW.uCenter)}">${esc(typ.aspiration ? (ru ? 'Сплошной: прожитое · Пунктир: желаемое' : 'Solid: Lived · Dashed: Aspired') : resolveText(typ.archetype_code, ''))}</div>
          </div>
          <div class="${TW.typologyAxesCol}">
            <div class="${TW.smallNote}">${esc(resolveText(typ.archetype_desc, ''))}</div>
            ${(typ.axis_rows || []).map((ax) => {
              const v = Number(ax.value || 0);
              const pct = Math.max(0, Math.min(100, Math.round((v + 100) / 2)));
              return `
                <div class="${TW.axisBarBlock}">
                  <div class="${TW.kvRow}">
                    <span><strong>${esc(resolveText(ax.name, ''))}</strong><span class="${TW.metaInline}">${esc(resolveText(ax.neg_label, ''))} ↔ ${esc(resolveText(ax.pos_label, ''))}</span></span>
                    <span class="${cx(TW.num, TW.bold)}">${v >= 0 ? '+' : ''}${v} <span class="${pillClass()}">${esc(resolveText(ax.pole_code, ''))}</span></span>
                  </div>
                  <div class="${TW.axisTrack}"><div class="${TW.axisCenter}"></div><div class="${TW.axisDot}" style="left:${pct}%"></div></div>
                </div>`;
            }).join('')}
            ${typ.aspiration ? `<div class="${cx(TW.subCard, TW.dividerTop)}">
              <div class="${TW.kvRow}"><strong>${esc(ru ? 'Жизнь, которой я хочу' : 'The Life I Wish For')}</strong><span class="${pillClass({ tone: 'pos', extra: TW.typoCodeBadge })}" title="${esc(explainTypologyCode(String(typ.aspiration.archetype_code || ''), langStr))}">${esc(resolveText(typ.aspiration.archetype_code, ''))} · ${esc(resolveText(typ.aspiration.archetype_name, ''))}</span></div>
              <div class="${TW.smallNote}">${esc(resolveText(typ.aspiration.delta_narrative, ''))}</div>
            </div>` : ''}
          </div>
        </div>
        ${aspPairs.length ? (age >= 13 ? `
          <div class="${cx(TW.kvRow, TW.dividerTop)}" id="bt-reflection-details">
            <span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Парная рефлексия «Жизнь, которой я хочу» · 10 пар' : '"The Life I Wish For" Pairwise Reflection · 10 Pairs')}</span>
            <button id="btn-open-bt-reflection" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Пройти / обновить рефлексию' : 'Take / Update Reflection')}</button>
          </div>` : `<div class="${cx(TW.muted, TW.smallNote, TW.dividerTop)}" id="bt-reflection-locked">${icon('lock', TW.icoXs)} ${esc(ru ? 'Парная рефлексия «Жизнь, которой я хочу» открывается с 13 лет.' : '"The Life I Wish For" aspiration reflection unlocks at age 13.')}</div>`) : ''}`,
    }) : ''}

    ${age >= 6 && age < 18 ? card({
      title: esc(t('prof.child_act')),
      badgeHtml: `<span class="${pillClass({ tone: 'accent' })}">${esc(resolveText(m.childhood_activity_label, ru ? 'Не выбрано' : 'None'))}</span>`,
      bodyHtml: `
        <div class="${TW.actionRow}">
          ${childActs.map((a) => `<button class="${btnClass({ activeToggle: m.childhood_activity_id === a })}" data-child-act="${a}" type="button">${esc(humanizeEnum(a))}</button>`).join('')}
        </div>`,
    }) : ''}

    ${(m.retired || age >= 65) ? card({
      title: esc(t('prof.ret_pursuit')),
      badgeHtml: `<span class="${pillClass({ tone: 'accent' })}">${esc(resolveText(m.retirement_pursuit_label, ru ? 'Не выбрано' : 'None'))}</span>`,
      bodyHtml: `
        <div class="${TW.actionRow}">
          ${retPursuits.map((p) => `<button class="${btnClass({ activeToggle: m.retirement_pursuit_id === p })}" data-ret-pursuit="${p}" type="button">${esc(humanizeEnum(p))}</button>`).join('')}
        </div>`,
    }) : ''}`;

  wrap.querySelectorAll<HTMLElement>('[data-prof-open]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.profOpen === 'transition_step' && typeof extra.onOpenIdentity === 'function') {
        (extra.onOpenIdentity as () => void)();
        return;
      }
      if (btn.dataset.profOpen === 'register_birth' && onApply) {
        const opened = openLabeledFieldsModal({
          id: 'dlg-register-birth',
          title: ru ? 'Регистрация свидетельства о рождении' : 'Register Birth Certificate',
          bodyHtml: `
            <p class="${cx(TW.muted, TW.smallNote)}">${esc(ru
              ? 'Официальная регистрация рождения открывает доступ к паспортам, школам, банкам и официальному трудоустройству.'
              : 'Late birth registration establishes legal identity for passports, formal education, banking, and employment.')}</p>
            <label class="${TW.schemaFieldInline}"><input id="reg-birth-legal-aid" type="checkbox"> <span>${esc(ru ? 'Воспользоваться бесплатной юридической помощью' : 'Use Legal Aid Assistance')}</span></label>`,
          confirmLabel: ru ? 'Подать заявление' : 'Register Birth',
          cmd: 'register_birth',
          buildPayload: (body) => {
            const chk = body.querySelector<HTMLInputElement>('#reg-birth-legal-aid');
            return { use_legal_aid: Boolean(chk && chk.checked) };
          },
          onApply,
        });
        if (!opened) void onApply('register_birth', { use_legal_aid: false });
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
  wrap.querySelectorAll<HTMLElement>('[data-apply-hukou]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('apply_hukou_points', {});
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
