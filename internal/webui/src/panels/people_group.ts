/* People, Social, Kinship, Power, Legacy, Achievements & Hall of Fame */

import { state, $, isLightTheme } from '../state.js';
import {
  formatMoney,
  formatReserveDeltaMinor,
  formatAge,
  formatMonths,
  esc,
  renderSkeleton,
  displayMajorToNativeMinor,
} from '../format.js';
import { rpc } from '../rpc.js';
import { icon, humanizeEnum, explainTypologyCode } from '../i18n_ui.js';
import {
  buildTypologyEmblemSVG,
  buildMyGrainSparklineSVG,
  buildVillageDioramaSVG,
} from '../render_viz.js';
import {
  renderRelationshipsDatingView,
  renderKinshipFamilyView,
} from '../render_profile.js';
import { renderPowerPanel } from '../render_power.js';
import { openFIRECalculatorModal } from '../render_money.js';
import {
  card,
  dataTable,
  emptyState,
  kpi,
  kpiStrip,
  kvRow,
  segmentedControl,
  gatedActionButton,
  infoPopover,
  openAmountPickerModal,
  submitModalCommand,
} from '../ui_kit.js';
import {
  buildAvailabilityMap,
  confirmRetireAction,
  resolveCountryName,
  buildProgressRingSVG,
  getActiveDisplayCurrency,
  openLabeledFieldsModal,
} from './center_shared.js';
import { openWillModal } from './world_modals.js';
import { TW, btnClass, pillClass, cx } from '../tw_classes.js';
import type { ActionPreviewLike, MoneyLike } from '../types/app.js';
import type {
  DomainViewsMap,
  PanelApplyFn,
  PanelRecord,
  PanelViewData,
  ProfileExtraOptions,
  SocialContactDTO,
} from '../types/panels.js';
import type { MyGrainSparklinePoint, VillagePlot } from '../types/renderers.js';

export function renderPeopleGroup(
  sub: string,
  contacts: readonly SocialContactDTO[] | null | undefined,
  views: DomainViewsMap,
  onApply: PanelApplyFn,
  extraHandlers: ProfileExtraOptions = {},
): void {
  const el = $('people-content');
  const legSub = $('people-legacy-sub');
  if (!el) return;
  const ru = state.lang === 'ru';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const darkMode = !isLightTheme(state.theme);

  document.querySelectorAll<HTMLElement>('[data-people-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.peopleSub === sub);
  });
  if (legSub) legSub.classList.toggle('hidden', sub !== 'legacy');

  if (sub === 'social') {
    renderRelationshipsDatingView(el, views.social_hub as PanelViewData | null | undefined, contacts, onApply, {
      lang: state.lang,
      ageYears: age,
      onOpenPersonDossier: extraHandlers.onOpenPersonDossier,
      onOpenFamilyPlanning: extraHandlers.onOpenFamilyPlanning,
    });
    return;
  }
  if (sub === 'kinship') {
    renderKinshipFamilyView(
      el,
      views.family_tree as PanelViewData | null | undefined,
      contacts,
      views.parenting as PanelViewData | null | undefined,
      views.elder_care as PanelViewData | null | undefined,
      views.family_plan as PanelViewData | null | undefined,
      onApply,
      {
        lang: state.lang,
        ageYears: age,
        onOpenPersonDossier: extraHandlers.onOpenPersonDossier,
        onOpenFamilyPlanning: extraHandlers.onOpenFamilyPlanning,
      },
    );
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
    document.querySelectorAll<HTMLElement>('[data-legacy-sub]').forEach((b) => b.classList.toggle('active', b.dataset.legacySub === lSub));

    // 5C.3 Legacy & Will (UP-49): Editorial Heir & Inheritance Split stacked bar + Estate Tax Preview
    if (lSub === 'estate') {
      const est = views.estate as PanelViewData | null | undefined;
      if (!est) { el.innerHTML = renderSkeleton('kpi-table'); return; }
      const m = ((est && est.meta) || {}) as PanelRecord;
      const heirs = ((est && est.items) || []) as PanelRecord[];
      const curWill = String(m.will_preset || 'equal_family');
      const splitParts = curWill === 'charity_legacy'
        ? [{ lbl: ru ? 'Благотворительность' : 'Charity', pct: 80, cls: 'seg-chart-1 bg-chart-1' }, { lbl: ru ? 'Наследники' : 'Family', pct: 20, cls: 'seg-chart-2 bg-chart-2' }]
        : curWill === 'primary_heir'
          ? [{ lbl: String(m.primary_heir_name || (ru ? 'Главный наследник' : 'Primary Heir')), pct: 85, cls: 'seg-chart-1 bg-chart-1' }, { lbl: ru ? 'Прочие' : 'Statutory', pct: 15, cls: 'seg-chart-3 bg-chart-3' }]
          : [{ lbl: ru ? 'Семья поровну' : 'Equal Family Split', pct: 100, cls: 'seg-chart-1 bg-chart-1' }];

      const availMap = buildAvailabilityMap();
      const childHeirs = heirs.filter((h) => h && (h.is_child === true || String(h.relation_kind || '').toLowerCase() === 'child'));
      const pf = ((state.bundle && state.bundle.portfolio) || {}) as unknown as PanelRecord;
      const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
      const fx = getActiveDisplayCurrency();
      const activeCcy = fx.code;
      const estateBusinesses = (Array.isArray(m.businesses) ? m.businesses : []) as PanelRecord[];
      // V32-UI-13: Strictly read USD reserve minor units; never mix local currency minor units via Math.max
      const cashReserveMinor = Number((pf.total_cash_reserve && ((pf.total_cash_reserve as PanelRecord).minor_units ?? (pf.total_cash_reserve as PanelRecord).minor)) || 0);
      const foundMinLocal = m.foundation_min_local as PanelRecord | undefined;
      const foundationMinMinor = Number((foundMinLocal && (foundMinLocal.minor_units ?? foundMinLocal.minor)) || 25000000);
      const hasHubAvail = Boolean(state && (state.actionsHubData || state.actionsHub));
      const donateHasHub = hasHubAvail && availMap.has('donate_charity');
      const foundationHasHub = hasHubAvail && availMap.has('create_foundation');
      const fmtCashThreshold = (usdMinor: number, localMoney: unknown): string => {
        const lm = localMoney as MoneyLike | null | undefined;
        if (lm && ((lm.display && lm.display.formatted) || lm.formatted)) {
          return formatMoney(lm);
        }
        return formatReserveDeltaMinor(usdMinor, (pf.total_cash_reserve || ov.net_worth_reserve) as MoneyLike | null | undefined).replace(/^\+/, '');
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
        ${kpiStrip([
          `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Режим наследования' : 'Heirship Regime')}</div><div class="kpi-val-text">${esc(m.heirship_label || '—')}</div></div>`,
          kpi({ label: ru ? 'Завещание' : 'Will Preset', value: String(m.will_preset_label || humanizeEnum(m.will_preset)), tone: TW.accent, isText: true }),
          kpi({ label: ru ? 'Пошлина наследства' : 'Est. Probate Fee', value: m.est_probate_fee ? formatMoney(m.est_probate_fee as MoneyLike | null | undefined) : `${Number(m.probate_pct || 0)}%`, sub: `${Number(m.probate_pct || 0)}%`, tone: 'warn' }),
          kpi({ label: ru ? 'Налог на наследство' : 'Est. Estate Tax', value: formatMoney(m.est_estate_tax as MoneyLike | null | undefined), sub: m.inheritance_tax_pct !== undefined ? `${Number(m.inheritance_tax_pct || 0).toFixed(1)}%` : '', tone: 'neg' }),
        ], { cols: 4 })}
        ${card({
          title: esc(ru ? 'Распределение наследства и завещание' : 'Heir Split, Will & Term Life Coverage'),
          badgeHtml: `<span class="${pillClass()}">${esc(m.primary_heir_name || (ru ? 'По закону' : 'Auto / Statutory'))}</span>`,
          bodyHtml: `
          <div class="${TW.heirSplitBar}" role="img" aria-label="${esc(ru ? 'Доли наследства' : 'Inheritance distribution')}">
            ${splitParts.map((sp) => `<div class="${cx(TW.heirSplitSeg, sp.cls)}" style="width:${sp.pct}%"><span>${esc(sp.lbl)} ${sp.pct}%</span></div>`).join('')}
          </div>
          ${m.guardian_name ? kvRow({ label: ru ? 'Опекун несовершеннолетних' : 'Designated Guardian', value: String(m.guardian_name), bold: true }) : ''}
          ${kvRow({
            label: ru ? 'Срочное страхование жизни' : 'Term Life Insurance',
            valueHtml: `<span class="${m.term_life_active ? cx(TW.pos, TW.bold) : TW.muted}">${m.term_life_active ? `${esc(formatMoney(m.term_life_face as MoneyLike | null | undefined))} · ${esc(formatMoney(m.term_life_monthly as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'mo')}` : esc(ru ? 'Не оформлено' : 'Not Active')}</span>`,
          })}
          ${age >= 18 ? `<div class="${cx(TW.actionRow, TW.dividerTop)}">
            <button id="btn-open-will-modal" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Изменить завещание' : 'Edit Will & Distribution')}</button>
            <button id="btn-write-heir-letter" class="${btnClass()}" data-est-cmd="write_heir_letter" type="button">${esc(ru ? 'Письмо наследнику' : 'Write Heir Letter')}</button>
            ${m.can_enroll_term_life ? `<div class="${TW.btnSeg}" role="group" aria-label="${esc(ru ? 'Уровень страхования жизни' : 'Term Life Tier')}">
              ${(['2x', '5x', '10x'] as const).map((tier) => `<button class="${TW.segBtn}" ${tier === '5x' ? 'data-est-cmd="manage_term_life"' : `data-est-tier="${tier}"`} data-tl-tier="${tier}" type="button">${esc(ru ? `Полис ${tier}` : `Term ${tier}`)}</button>`).join('')}
            </div>` : ''}
            ${m.term_life_active ? `<button class="${btnClass()}" data-est-cmd="cancel_term_life" type="button">${esc(ru ? 'Отменить полис' : 'Cancel Policy')}</button>` : ''}
          </div>
          <div class="${cx(TW.actionRow, TW.dividerTop)}" id="estate-philanthropy-trusts">
            ${childTrustBtn}
            ${donateBtn}
            ${foundationBtn}
          </div>` : `<div class="${cx(TW.muted, TW.smallNote, TW.dividerTop)}">${esc(ru ? 'Завещание и страхование жизни доступны с 18 лет.' : 'Wills and term life insurance unlock at age 18.')}</div>`}
          ${estateBusinesses.length && heirs.length ? `<div class="${TW.dividerTop}" id="estate-business-heirs">
            <div class="${TW.kpiLbl}">${esc(ru ? 'Преемники бизнеса' : 'Business Succession Heirs')}</div>
            ${estateBusinesses.map((b) => `
              <div class="${TW.kvRow}">
                <span><strong>${esc(b.name)}</strong>${b.heir_name ? `<span class="${TW.metaInline}">${esc(ru ? 'Преемник' : 'Heir')}: ${esc(b.heir_name)}</span>` : ''}</span>
                <button class="${btnClass({ card: true })}" data-assign-biz-heir="${esc(b.entity_id)}" data-assign-biz-name="${esc(b.name)}" type="button">${esc(ru ? 'Назначить преемника' : 'Assign Business Heir')}</button>
              </div>`).join('')}
          </div>` : ''}
          ${heirs.length ? `<div class="${TW.dividerTop}"><div class="${TW.kpiLbl}">${esc(ru ? 'Возможные наследники' : 'Eligible Heirs')}</div>${heirs.map((h) => `<div class="${TW.kvRow}"><span>${esc(h.name)}<span class="${TW.metaInline}">${esc(h.relation)}</span></span><span class="${TW.muted}">${esc(formatAge(h.age_years as number | string | null | undefined, state.lang))}</span></div>`).join('')}</div>` : ''}`,
        })}`;
      const openWillBtn = el.querySelector('#btn-open-will-modal');
      if (openWillBtn) {
        openWillBtn.addEventListener('click', () => openWillModal(est, onApply));
      }
      el.querySelectorAll<HTMLElement>('[data-assign-biz-heir]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (!onApply || !heirs.length) return;
          const bizId = Number(btn.dataset.assignBizHeir);
          const firstHeirId = Number(heirs[0].entity_id || heirs[0].person_id || 0);
          const opened = openLabeledFieldsModal({
            id: 'dlg-assign-biz-heir',
            title: ru ? `Преемник бизнеса · ${btn.dataset.assignBizName || ''}` : `Assign Business Heir · ${btn.dataset.assignBizName || ''}`,
            bodyHtml: `<label class="${TW.fieldLabel}" for="biz-heir-sel"><span>${esc(ru ? 'Наследник' : 'Successor')}</span>
              <select id="biz-heir-sel" class="${TW.selectInput}">
                ${heirs.map((h) => `<option value="${esc(String(h.entity_id || h.person_id || 0))}">${esc(h.name)} · ${esc(h.relation || '')}</option>`).join('')}
              </select></label>`,
            confirmLabel: ru ? 'Назначить' : 'Assign Heir',
            cmd: 'assign_business_heir',
            buildPayload: (body) => {
              const sel = body.querySelector<HTMLSelectElement>('#biz-heir-sel');
              return { business_id: bizId, heir_id: Number((sel && sel.value) || firstHeirId) };
            },
            onApply,
          });
          if (!opened && firstHeirId > 0) void onApply('assign_business_heir', { business_id: bizId, heir_id: firstHeirId });
        });
      });
      el.querySelectorAll<HTMLElement>('[data-est-tier]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (!onApply) return;
          void onApply('manage_term_life', { action: m.term_life_active ? 'change_tier' : 'enroll', tier: btn.dataset.estTier || '5x' });
        });
      });
      el.querySelectorAll<HTMLElement>('[data-est-cmd]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (!onApply) return;
          const cmd = btn.dataset.estCmd;
          if (cmd === 'manage_term_life') {
            void onApply('manage_term_life', { action: 'enroll', tier: btn.dataset.tlTier || '5x' });
          } else if (cmd === 'cancel_term_life') {
            void onApply('manage_term_life', { action: 'cancel' });
          } else if (cmd === 'write_heir_letter') {
            const opened = openLabeledFieldsModal({
              id: 'dlg-heir-letter',
              title: ru ? 'Письмо наследнику и пожелания' : 'Letter to Heir & Funeral Wishes',
              bodyHtml: `
                <label class="${TW.fieldLabel}" for="heir-letter-txt"><span>${esc(ru ? 'Послание наследнику' : 'Letter to Heir')}</span>
                  <textarea id="heir-letter-txt" class="${cx(TW.textInput, TW.noteTextarea)}" maxlength="500" placeholder="${esc(ru ? 'Напишите напутствие следующему поколению…' : 'Write guidance and memories for your heir…')}"></textarea>
                </label>
                <label class="${TW.fieldLabel}" for="heir-funeral-txt"><span>${esc(ru ? 'Пожелания о прощании (необязательно)' : 'Funeral / Memorial Wishes (optional)')}</span>
                  <input id="heir-funeral-txt" class="${TW.textInput}" type="text" maxlength="160" placeholder="${esc(ru ? 'Напр. Тихая семейная церемония…' : 'e.g. Quiet family memorial…')}">
                </label>`,
              confirmLabel: ru ? 'Сохранить письмо' : 'Seal Letter',
              cmd: 'write_heir_letter',
              buildPayload: (body) => {
                const lInp = body.querySelector<HTMLTextAreaElement>('#heir-letter-txt');
                const fInp = body.querySelector<HTMLInputElement>('#heir-funeral-txt');
                const heir_letter = ((lInp && lInp.value) || '').trim() || (ru ? 'Берегите семью и наследие.' : 'Carry our legacy forward.');
                const funeral_wishes = ((fInp && fInp.value) || '').trim();
                const payload: PanelRecord = { heir_letter };
                if (funeral_wishes) payload.funeral_wishes = funeral_wishes;
                return payload;
              },
              onApply,
            });
            if (!opened) void onApply('write_heir_letter', { heir_letter: ru ? 'Берегите семью и наследие.' : 'Carry our legacy forward.' });
          } else if (cmd === 'create_child_trust' || cmd === 'donate_charity' || cmd === 'create_foundation') {
            const openLegacyAmt = (opts: { id: string; title: string; subtitle: string; defaultMajor: number; minMajor: number; stepMajor: number; presets: number[]; extraFieldsHtml: string; confirmLabel: string; buildPayload: (major: number, _minor: number, bodyEl: HTMLElement) => PanelRecord; fallback: PanelRecord | null }): void => {
              const dlg = openAmountPickerModal({
                ...opts,
                currency: activeCcy,
                onPreview: (payload) => rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: cmd, payload }),
                onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, cmd, payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
                lang: state.lang,
              });
              if (!dlg && opts.fallback) void onApply(cmd, opts.fallback);
            };
            if (cmd === 'create_child_trust') {
              const childOpts = childHeirs.map((c) => `<option value="${esc(String(c.entity_id || c.person_id || 0))}">${esc(c.name)} · ${esc(formatAge((c.age_years as number | string | null | undefined) || 0, state.lang))}</option>`).join('');
              openLegacyAmt({
                id: 'dlg-child-trust',
                title: ru ? 'Создать детский траст' : 'Create Child Trust',
                subtitle: ru ? 'Выберите ребёнка, возраст разблокировки, условие и сумму взноса.' : 'Select beneficiary child, unlock age, stipulation, and trust funding amount.',
                defaultMajor: 10000,
                minMajor: 1000,
                stepMajor: 1000,
                presets: [10000, 25000, 50000, 100000],
                extraFieldsHtml: `<div class="${TW.cardGrid2}">
                  <label class="${TW.fieldLabel}" for="trust-child-sel"><span>${esc(ru ? 'Ребёнок' : 'Beneficiary')}</span><select id="trust-child-sel" class="${TW.selectInput}">${childOpts}</select></label>
                  <label class="${TW.fieldLabel}" for="trust-unlock-age"><span>${esc(ru ? 'Возраст разблокировки' : 'Unlock Age')}</span><select id="trust-unlock-age" class="${TW.selectInput}"><option value="18">18</option><option value="21" selected>21</option><option value="25">25</option></select></label>
                </div><label class="${TW.fieldLabel}" for="trust-stip-sel"><span>${esc(ru ? 'Условие выплаты' : 'Stipulation')}</span><select id="trust-stip-sel" class="${TW.selectInput}"><option value="none">${esc(ru ? 'Без дополнительных условий' : 'None')}</option><option value="clean_record">${esc(ru ? 'Чистая биография (без судимостей)' : 'Clean Criminal Record')}</option><option value="bachelors_degree">${esc(ru ? 'Получение диплома бакалавра' : "Bachelor's Degree")}</option></select></label>`,
                confirmLabel: ru ? 'Создать траст' : 'Create Trust',
                buildPayload: (major, _minor, bodyEl) => ({
                  child_id: Number(bodyEl.querySelector<HTMLSelectElement>('#trust-child-sel')?.value || 0),
                  amount: displayMajorToNativeMinor(major, fx.displayPerLocalFx),
                  unlock_age: Number(bodyEl.querySelector<HTMLSelectElement>('#trust-unlock-age')?.value || 21),
                  stipulation: bodyEl.querySelector<HTMLSelectElement>('#trust-stip-sel')?.value || 'none',
                }),
                fallback: childHeirs.length ? { child_id: Number(childHeirs[0].entity_id || childHeirs[0].person_id || 0), amount: 1000000, unlock_age: 21, stipulation: 'none' } : null,
              });
            } else if (cmd === 'donate_charity') {
              openLegacyAmt({
                id: 'dlg-donate-charity',
                title: ru ? 'Пожертвование на благотворительность' : 'Charitable Donation',
                subtitle: ru ? 'Выберите направление и сумму пожертвования.' : 'Select a cause and donation amount.',
                defaultMajor: 5000,
                minMajor: 100,
                stepMajor: 500,
                presets: [1000, 5000, 25000, 100000],
                extraFieldsHtml: `<label class="${TW.fieldLabel}" for="charity-cause-sel"><span>${esc(ru ? 'Направление' : 'Cause')}</span><select id="charity-cause-sel" class="${TW.selectInput}"><option value="education">${esc(ru ? 'Образование' : 'Education')}</option><option value="healthcare">${esc(ru ? 'Здравоохранение' : 'Healthcare')}</option><option value="climate">${esc(ru ? 'Климат и экология' : 'Climate & Environment')}</option><option value="poverty">${esc(ru ? 'Борьба с бедностью' : 'Poverty Relief')}</option></select></label>`,
                confirmLabel: ru ? 'Пожертвовать' : 'Donate',
                buildPayload: (major, _minor, bodyEl) => ({
                  amount: displayMajorToNativeMinor(major, fx.displayPerLocalFx),
                  cause: bodyEl.querySelector<HTMLSelectElement>('#charity-cause-sel')?.value || 'education',
                }),
                fallback: { amount: 500000, cause: 'education' },
              });
            } else {
              const minMajor = Math.max(10000, Math.round((Number(btn.dataset.foundationMin || 25000000) / 100) * fx.displayPerLocalFx));
              openLegacyAmt({
                id: 'dlg-create-foundation',
                title: ru ? 'Учредить частный благотворительный фонд' : 'Create Private Foundation',
                subtitle: ru ? 'Выберите миссию фонда и размер первоначального эндаумента.' : 'Choose foundation focus and initial endowment.',
                defaultMajor: minMajor,
                minMajor,
                stepMajor: 25000,
                presets: [minMajor, minMajor * 2, minMajor * 4],
                extraFieldsHtml: `<label class="${TW.fieldLabel}" for="foundation-focus-sel"><span>${esc(ru ? 'Миссия фонда' : 'Foundation Focus')}</span><select id="foundation-focus-sel" class="${TW.selectInput}"><option value="education">${esc(ru ? 'Образование и наука' : 'Education & Science')}</option><option value="healthcare">${esc(ru ? 'Медицина' : 'Healthcare')}</option><option value="arts">${esc(ru ? 'Культура и искусство' : 'Arts & Culture')}</option><option value="climate">${esc(ru ? 'Экология' : 'Climate')}</option></select></label>`,
                confirmLabel: ru ? 'Учредить фонд' : 'Create Foundation',
                buildPayload: (major, _minor, bodyEl) => ({
                  amount: displayMajorToNativeMinor(major, fx.displayPerLocalFx),
                  focus: bodyEl.querySelector<HTMLSelectElement>('#foundation-focus-sel')?.value || 'education',
                }),
                fallback: { amount: Number(btn.dataset.foundationMin || 25000000), focus: 'education' },
              });
            }
          }
        });
      });
      return;
    }
    const data = views[`legacy_${lSub}`] as PanelViewData | PanelRecord[] | null | undefined;
    if (!data) { el.innerHTML = renderSkeleton('kpi-table'); return; }
    if (lSub === 'hof') {
      const hofSum = (views.hof_summary || {}) as PanelViewData;
      const hofMeta = (hofSum.meta || {}) as PanelRecord;
      const hofRows = (Array.isArray(hofSum.items) && hofSum.items.length ? hofSum.items : (Array.isArray(data) ? data : [])) as PanelRecord[];
      const tw = (views.trophy_wall || {}) as PanelViewData;
      const twMeta = (tw.meta || {}) as PanelRecord;
      const twItems = (tw.items || []) as PanelRecord[];
      const achFilter = state.achFilter || 'all';
      const filteredTrophies = twItems.filter((tr) => {
        if (achFilter === 'unlocked') return Boolean(tr.unlocked);
        if (achFilter === 'in_progress') return !tr.unlocked;
        return true;
      });
      const rows = hofRows.map((r) => `
        <tr><td class="${TW.bold}">${esc(r.full_name || r.full_name_en)}</td><td>${esc(resolveCountryName(r.birth_country_iso3))}→${esc(resolveCountryName(r.final_country_iso3))}</td><td class="${TW.num}">${esc(formatAge(r.age_years as number | string | null | undefined, state.lang))}</td><td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(r.peak_net_worth as MoneyLike | null | undefined))}</td><td class="${TW.num}">${Number(r.children_count || 0)}</td><td class="${TW.num}">${Number(r.countries_lived || 0)}</td></tr>`).join('');
      const trophyHTML = twItems.length ? card({
        title: `${icon('trophy', TW.icoXs)} ${esc(ru ? 'Зал достижений всех жизней' : 'Hall of Achievements & Trophy Wall')}`,
        actionsHtml: segmentedControl([
          { key: 'all', label: `${ru ? 'Все' : 'All'} (${twItems.length})` },
          { key: 'unlocked', label: `${ru ? 'Открыты' : 'Unlocked'} (${Number(twMeta.unlocked_count || 0)})` },
          { key: 'in_progress', label: ru ? 'В процессе' : 'In Progress' },
        ], achFilter, 'data-ach-filter'),
        bodyHtml: `<div class="${TW.trophyGrid}">${filteredTrophies.map((tr) => {
          const curN = Number(tr.current || 0);
          const tgtN = Number(tr.target || 0);
          const computedPct = tgtN > 0 ? Math.min(100, Math.round((curN * 100) / tgtN)) : 0;
          const pct = tr.unlocked ? 100 : (Number(tr.progress_pct) > 0 ? Number(tr.progress_pct) : computedPct);
          return `<div class="${cx(TW.trophyCard, TW.achRingCard, Boolean(tr.unlocked) && 'unlocked')}">
              ${buildProgressRingSVG(pct, tr.unlocked)}
              <div class="${TW.achRingCopy}">
                <div class="${TW.bold}">${esc(tr.title)}</div>
                <div class="${cx(TW.muted, TW.smallNote)}">${esc(tr.description)}</div>
                <div class="${TW.achRingFoot}"><span class="${cx(TW.smallNote, TW.accent)}">${esc(tr.progress || '')}</span></div>
              </div>
            </div>`;
        }).join('')}</div>`,
      }) : '';
      const opts = hofRows.map((r) => `<option value="${esc(r.id)}">${esc(r.full_name || r.full_name_en)} · ${esc(formatAge(r.age_years as number | string | null | undefined, state.lang))}</option>`).join('');
      const cmpView = views.hof_compare as PanelViewData | null | undefined;
      const cmp = (cmpView && cmpView.meta && cmpView.meta.found ? cmpView.meta : null) as PanelRecord | null;
      const cmpHTML = hofRows.length >= 2 ? card({
        bodyHtml: `
          <div class="${TW.sectionTitle}">${esc(ru ? 'Сравнить две жизни' : 'Compare Two Lives')}</div>
          <div class="${TW.formRow}">
            <select id="hof-cmp-a" class="${TW.textInput}" data-filter-control="true">${opts}</select>
            <select id="hof-cmp-b" class="${TW.textInput}" data-filter-control="true">${opts}</select>
            <button id="btn-hof-compare" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сравнить' : 'Compare')}</button>
          </div>
          ${cmp ? `${kvRow({ label: ru ? 'Разница возраста' : 'Age Δ', valueHtml: `<span class="${cx(TW.num, TW.bold)}">${Number(cmp.age_delta || 0) >= 0 ? '+' : ''}${Number(cmp.age_delta || 0)}${ru ? ' лет' : 'y'}</span>` })}${kvRow({ label: ru ? 'Пик капитала Δ' : 'Peak NW Δ', valueHtml: `<span class="${cx(TW.num, TW.bold)}">${esc(formatMoney(cmp.peak_nw_delta as MoneyLike | null | undefined))}</span>` })}${kvRow({ label: ru ? 'Дети Δ' : 'Children Δ', value: `${Number(cmp.children_delta || 0) >= 0 ? '+' : ''}${Number(cmp.children_delta || 0)}`, num: true })}` : ''}`,
      }) : '';
      const grain = (views.my_grain || null) as PanelRecord | null;
      const grainHTML = grain && Number(grain.total_lives || 0) > 0 ? card({
        id: 'my-grain-card',
        title: esc(ru ? 'Мой почерк — кросс-жизненный профиль' : 'My Grain — Cross-Life Behavioral Signature'),
        badgeHtml: `<span class="${pillClass({ tone: 'accent' })}">${esc(grain.consistency_band || '')} · ${esc(ru ? 'Разброс' : 'Spread')} ${Number(grain.dispersion_rms || 0).toFixed(1)}</span>`,
        bodyHtml: `
          <div class="${TW.typologyLayout}">
            <div class="${TW.emblemBox}">
              ${buildTypologyEmblemSVG(grain.centroid_axes as readonly number[] | null | undefined, null, darkMode)}
              <div class="${cx(TW.smallNote, TW.bold, TW.typoCodeBadge, TW.uCenter)}" title="${esc(explainTypologyCode(String(grain.centroid_archetype || ''), state.lang))}">${esc(grain.centroid_archetype)} · ${esc(grain.centroid_name)}</div>
            </div>
            <div class="${TW.typologyAxesCol}">
              <div class="${TW.smallNote}">${esc(grain.centroid_desc || '')}</div>
              ${kvRow({ label: ru ? 'Доминирующий вектор' : 'Signature Pull', valueHtml: `<span class="${pillClass({ tone: 'pos' })}">${esc(grain.signature_axis_name || '')}: ${esc(grain.signature_pole_label || '')} · ${esc(grain.signature_pole_key || '')}</span>` })}
              ${buildMyGrainSparklineSVG(grain.sparkline as readonly MyGrainSparklinePoint[] | null | undefined, state.lang)}
            </div>
          </div>`,
      }) : '';
      const villagePlots = ((grain && Array.isArray(grain.village_plots) && grain.village_plots.length) ? grain.village_plots : hofRows) as VillagePlot[];
      const villagePage = Number(state.villagePage || 0);
      const villageTotal = Number((grain && grain.total_lives) || villagePlots.length);
      const villageHTML = villageTotal > 0 && villagePlots.length > 0 ? card({
        id: 'village-diorama-card',
        bodyHtml: `
          ${buildVillageDioramaSVG(villagePlots, { page: villagePage, pageSize: 36, totalCount: villageTotal, darkMode, lang: state.lang })}
          <div class="${cx(TW.actionRow, TW.dividerTop)}">
            <button id="btn-village-prev" class="${btnClass()}" type="button" ${villagePage <= 0 ? 'disabled' : ''}>${icon('chevron-left', TW.icoXs)} ${esc(ru ? 'Пред. квартал' : 'Prev District')}</button>
            <button id="btn-village-next" class="${btnClass()}" type="button" ${(villagePage + 1) * 36 >= villageTotal ? 'disabled' : ''}>${esc(ru ? 'След. квартал' : 'Next District')} ${icon('chevron-right', TW.icoXs)}</button>
          </div>
          <div id="village-plot-inspector" class="${cx(TW.subCard, TW.dividerTop, 'hidden')}"></div>`,
      }) : '';
      el.innerHTML = `
        ${kpiStrip([
          kpi({ label: ru ? 'Архивных жизней' : 'Archived Lives', value: String(Number(hofMeta.total_lives || hofRows.length)) }),
          kpi({ label: ru ? 'Средний возраст' : 'Avg Age', value: formatAge((hofMeta.average_age as number | string | null | undefined) || 0, state.lang) }),
          kpi({ label: ru ? 'Макс. поколение' : 'Max Gen', value: String(Number(hofMeta.max_dynasty_gen || 1)), tone: TW.accent }),
          kpi({ label: ru ? 'Стран рождения' : 'Birth Countries', value: String(Number(hofMeta.unique_birth_countries || 0)) }),
        ])}
        ${trophyHTML}
        ${grainHTML}
        ${villageHTML}
        ${dataTable({
          wrapClass: TW.dividerTop,
          columns: [
            { label: ru ? 'Персонаж' : 'Character' },
            { label: ru ? 'Путь' : 'Path' },
            { label: ru ? 'Возраст' : 'Age', num: true },
            { label: ru ? 'Пик капитала' : 'Peak NW', num: true },
            { label: ru ? 'Дети' : 'Kids', num: true },
            { label: ru ? 'Страны' : 'Countries', num: true },
          ],
          rowsHtml: rows,
          emptyHtml: emptyState({
            iconId: 'i-trophy',
            title: ru ? 'Зал славы пока пуст' : 'Hall of Fame Empty',
            description: ru ? 'Завершённые жизни вашей династии появятся здесь.' : 'Completed lives in your dynasty will be archived here.',
          }),
        })}
        ${cmpHTML}`;
      el.querySelectorAll<HTMLElement>('[data-ach-filter]').forEach((btn) => btn.addEventListener('click', () => {
        state.achFilter = btn.dataset.achFilter || 'all';
        renderPeopleGroup(sub, contacts, views, onApply, extraHandlers);
      }));
      const vInsp = el.querySelector<HTMLElement>('#village-plot-inspector');
      el.querySelectorAll<HTMLElement>('[data-village-id]').forEach((node) => {
        const showPlot = (): void => {
          const p = villagePlots.find((x) => x.id === node.dataset.villageId);
          if (!p || !vInsp) return;
          vInsp.classList.remove('hidden');
          const pAxes = Array.isArray(p.axes) ? p.axes : [Number(p.axis_horizon || 0), Number(p.axis_venture || 0), Number(p.axis_devotion || 0), Number(p.axis_purpose || 0)];
          const hl = (Array.isArray(p.highlights) ? p.highlights : []) as unknown[];
          vInsp.innerHTML = `
            <div class="${TW.typologyLayout}">
              <div class="${cx(TW.emblemBox, TW.uMw96)}">${buildTypologyEmblemSVG(pAxes, null, darkMode)}</div>
              <div class="${TW.typologyAxesCol}">
                <div class="${TW.kvRow}"><strong>${esc(p.full_name || p.full_name_en)}</strong><span class="${pillClass({ tone: 'accent', extra: TW.typoCodeBadge })}" title="${esc(explainTypologyCode(String(p.archetype_code || p.archetype_id || ''), state.lang))}">${esc(p.archetype_code || p.archetype_id || '')} ${esc(p.archetype_name || '')}</span></div>
                <div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveCountryName(p.birth_country_iso3))} → ${esc(resolveCountryName(p.final_country_iso3))} · ${esc(p.birth_year || '')}–${esc(p.end_year || '')} · ${esc(formatAge((p.age_years as number | string | null | undefined) || 0, state.lang))} · ${esc(typeof p.peak_net_worth === 'string' ? p.peak_net_worth : formatMoney(p.peak_net_worth as MoneyLike | null | undefined))}</div>
                ${hl.length ? `<div class="${cx(TW.smallNote, TW.dividerTop)}">${hl.slice(0, 3).map((s) => `<div>• ${esc(s)}</div>`).join('')}</div>` : ''}
              </div>
            </div>`;
        };
        node.addEventListener('click', showPlot);
        node.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); showPlot(); } });
      });
    } else if (lSub === 'bucket') {
      // 5C.3 Bucket List & Goals as Uniform Flex-Column Progress-Ring Cards with Real Wave 1 Math (PT-44 / UP-50)
      const gItems = (((data as PanelViewData).items) || []) as PanelRecord[];
      const catRu: Record<string, string> = {
        wealth: 'Богатство', finance: 'Финансы', career: 'Карьера', education: 'Образование',
        family: 'Семья', social: 'Общество', health: 'Здоровье', travel: 'Путешествия',
        legacy: 'Наследие', culture: 'Культура', civic: 'Общество', business: 'Бизнес',
        personal: 'Личное', mastery: 'Мастерство', lifestyle: 'Образ жизни',
      };
      el.innerHTML = card({
        title: `${icon('target', TW.icoXs)} ${esc(ru ? 'Список жизненных целей' : 'Bucket List & Life Goals')}`,
        badgeHtml: `<span class="${pillClass({ tone: 'pos' })}">${gItems.filter((g) => Boolean(g.completed)).length} / ${gItems.length}</span>`,
        bodyHtml: `<div class="${TW.trophyGrid}">${gItems.map((g) => {
          const curN = Number(g.current || 0);
          const tgtN = Number(g.target || 0);
          const derivedPct = tgtN > 0 ? Math.min(100, Math.round((curN * 100) / tgtN)) : 0;
          const pct = g.completed ? 100 : (typeof g.progress_pct === 'number' ? Math.max(0, Math.min(100, g.progress_pct)) : derivedPct);
          const catLbl = String(g.category_label || (ru ? (catRu[String(g.category || '').toLowerCase()] || humanizeEnum(g.category)) : humanizeEnum(g.category)));
          return `<div class="${cx(TW.trophyCard, TW.achRingCard, Boolean(g.completed) && 'unlocked')}">
              ${buildProgressRingSVG(pct, g.completed)}
              <div class="${TW.achRingCopy}">
                <div class="${TW.bold}">${esc(g.title)}</div>
                <div class="${cx(TW.muted, TW.smallNote)}">${esc(catLbl)}${g.progress ? ` · ${esc(g.progress)}` : ''}</div>
                <div class="${TW.achRingFoot}">
                  ${!g.completed
                    ? `<button class="${btnClass({ activeToggle: Boolean(g.selected) })}" data-toggle-bucket="${esc(g.id)}" type="button">${g.selected ? esc(ru ? 'Отслеживается' : 'Tracking') : esc(ru ? 'Взять цель' : 'Track Goal')}</button>`
                    : `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Выполнено' : 'Done')}</span>`}
                </div>
              </div>
            </div>`;
        }).join('')}</div>`,
      });
      if (onApply) {
        el.querySelectorAll<HTMLElement>('[data-toggle-bucket]').forEach((btn) => btn.addEventListener('click', () => void onApply('toggle_bucket_goal', { goal_id: btn.dataset.toggleBucket })));
      }
    } else {
      // 5C.3 Stage-Aware Pension & Retirement + FIRE Calculator CTA (PT-64 / UP-51)
      const retData = data as PanelViewData;
      const meta = (retData.meta || {}) as PanelRecord;
      const isRetired = Boolean(meta.retired);
      const canRetireLegacy = !isRetired && (Boolean(meta.can_retire) || age >= 55 || Boolean(meta.can_early_fire));
      const retireTip = String(meta.retire_error_text || (ru
        ? 'Доступно с 55 лет или при достижении FIRE (25× годовых расходов, от $250k)'
        : 'Available at age 55+ or via Early FIRE (25× annual expenses, min $250k)'));
      const retireActionHTML = isRetired
        ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'На пенсии' : 'Retired')}</span>`
        : (canRetireLegacy
          ? `<button id="btn-retire-legacy" data-retire-legacy="1" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Выйти на пенсию' : 'Retire')}</button>`
          : `<button id="btn-retire-legacy" data-retire-legacy="1" class="${btnClass()}" type="button" disabled title="${esc(retireTip)}">${esc(ru ? 'Выйти на пенсию' : 'Retire')}</button>`);
      const isPayoutPhase = age >= 55 || isRetired;
      const rows = ((retData.items || []) as PanelRecord[]).map((a) => `<tr><td class="${TW.bold}">${esc(a.label)}</td><td>${esc(resolveCountryName(a.country))}</td><td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(a.balance as MoneyLike | null | undefined))}</td><td class="${TW.num}">${esc(a.ytd_text || '')}</td><td>${Number(a.withdraw_25_amount || 0) > 0 && age >= 18 ? `<div class="${TW.actionRow}"><button class="${btnClass()}" data-ret-wd-iso="${esc(a.country)}" data-ret-wd-amt="${esc(String(a.withdraw_25_amount))}" type="button">${esc(ru ? 'Снять 25%' : 'Withdraw 25%')} · ${esc(a.withdraw_25_text || '')}</button><button class="${btnClass({ compact: true })}" data-ret-wd-custom="${esc(a.country)}" type="button">${esc(ru ? 'Сумма…' : 'Custom…')}</button></div>` : '—'}</td></tr>`).join('');
      const multiView = views.multi_country_pensions as PanelViewData | null | undefined;
      const multiP = ((multiView && multiView.items) || []) as PanelRecord[];
      const multiRows = multiP.map((mp) => `<tr><td class="${TW.bold}">${esc(resolveCountryName(mp.iso3))}</td><td class="${TW.num}">${esc(mp.months)}/${esc(mp.vest_months)} ${esc(ru ? 'мес.' : 'm')}</td><td>${mp.totalized ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Суммировано' : 'Totalized')}</span>` : '—'}</td><td>${mp.vested ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Заслужена' : 'Vested')}</span>` : `<span class="${TW.muted}">${esc(ru ? 'Накопление' : 'Accruing')}</span>`}</td><td class="${TW.num}">${esc(mp.est_monthly_display || '—')}</td></tr>`).join('');
      el.innerHTML = `<div class="card">
        <div class="${TW.sectionHeaderRow}">
          <div class="${TW.kvLblWithTip}">
            <strong class="${TW.cardTitle}">${esc(isPayoutPhase ? (ru ? 'Выход на пенсию и выплаты' : 'Retirement Transition & Payout Phase') : (ru ? 'Накопление пенсионного капитала' : 'Pension Accumulation Phase'))}</strong>
            ${infoPopover({
              label: ru ? 'Пенсионная система' : 'State & Private Pensions',
              what: ru ? 'Объединяет государственный стаж по странам (с учётом договоров) и личные налоговые пенсионные счета.' : 'Combines sovereign pension credits (including bilateral totalization treaties) with private tax-advantaged wrappers.',
              formula: ru ? 'Зависит от накопленных месяцев стажа, среднего дохода и баланса пенсионных счетов.' : 'Calculated from credited tenure months, career earnings, and tax-advantaged wrapper balances.',
              improve: ru ? 'Регулярные взносы в фазе накопления повышают коэффициент замещения дохода на пенсии.' : 'Consistent contributions during accumulation raise your projected retirement income replacement rate.',
            })}
          </div>
          <div class="${TW.actionRow}">
            ${retireActionHTML}
            <button id="btn-open-fire-calc" class="${btnClass()}" type="button">${icon('trending-up', TW.icoXs)} ${esc(ru ? 'Калькулятор FIRE' : 'FIRE Calculator')}</button>
            <span class="${pillClass({ tone: isPayoutPhase ? 'pos' : 'accent' })}">${esc(isPayoutPhase ? (ru ? 'Фаза выплат · 55+' : 'Payout Phase · 55+') : (ru ? 'Фаза накопления' : 'Accumulation Phase'))}</span>
          </div>
        </div>
        ${kpiStrip([
          kpi({ label: ru ? 'Пенсионный возраст' : 'Statutory Retire Age', value: String(Number(meta.stat_retire_age || 65)) }),
          kpi({ label: ru ? 'Накопленный стаж' : 'Credited Tenure', value: formatMonths(Number(meta.contrib_months || 0), state.lang) }),
          kpi({ label: ru ? 'Прогноз госпенсии' : 'Projected State Pension', value: formatMoney(meta.projected_pension as MoneyLike | null | undefined), tone: 'pos' }),
        ])}
        ${meta.has_wrapper && age >= 18 ? `<div class="${TW.actionRow}">
          ${Number(meta.quick_10_amount || 0) > 0 ? `<button class="${btnClass({ variant: 'primary' })}" data-ret-contrib="${esc(String(meta.quick_10_amount))}" type="button">${esc(ru ? 'Внести' : 'Contribute')} ${esc(meta.quick_10_text || '')}</button>` : ''}
          ${Number(meta.quick_max_amount || 0) > 0 ? `<button class="${btnClass()}" data-ret-contrib="${esc(String(meta.quick_max_amount))}" type="button">${esc(ru ? 'Макс. взнос' : 'Contribute Max')} ${esc(meta.quick_max_text || '')}</button>` : ''}
          <button id="btn-ret-contrib-custom" class="${btnClass()}" type="button">${esc(ru ? 'Другая сумма…' : 'Custom Amount…')}</button>
          <span class="${cx(TW.muted, TW.smallNote)}">${esc(meta.wrapper_name || '')}${meta.remaining_cap_text ? ` · ${esc(ru ? 'Лимит' : 'Cap left')}: ${esc(meta.remaining_cap_text)}` : ''}</span>
        </div>` : ''}
        ${dataTable({
          columns: [
            { label: ru ? 'Пенсионный счёт' : 'Wrapper' },
            { label: ru ? 'Страна' : 'Country' },
            { label: ru ? 'Баланс' : 'Balance', num: true },
            { label: ru ? 'С начала года' : 'YTD', num: true },
            { label: ru ? 'Действие' : 'Action' },
          ],
          rowsHtml: rows,
          emptyHtml: emptyState({
            iconId: 'i-wallet',
            title: ru ? 'Пенсионных счетов пока нет' : 'No Active Retirement Wrappers',
            description: ru ? 'Личные налоговые пенсионные счета открываются после начала официальной карьеры.' : 'Tax-advantaged retirement accounts become available once you earn formal income.',
          }),
        })}
      </div>
      ${card({
        bodyHtml: `
        <div class="${TW.sectionTitle}">${esc(ru ? 'Международный пенсионный стаж и суммирование' : 'Multi-Country Pension Contributions & Bilateral Totalization')}</div>
        ${dataTable({
          columns: [
            { label: ru ? 'Страна' : 'Country' },
            { label: ru ? 'Месяцы' : 'Months', num: true },
            { label: ru ? 'Договор' : 'Treaty' },
            { label: ru ? 'Статус' : 'Status' },
            { label: ru ? 'Оценка / мес.' : 'Est. / mo', num: true },
          ],
          rowsHtml: multiRows,
          emptyHtml: emptyState({
            iconId: 'i-globe',
            title: ru ? 'Пенсионный стаж ещё не накоплен' : 'No Sovereign Pension Credits Yet',
            description: ru ? 'Стаж начисляется автоматически за месяцы официальной занятости.' : 'Sovereign pension credits accrue automatically during formal employment.',
          }),
        })}`,
      })}`;
      const fireBtn = el.querySelector('#btn-open-fire-calc');
      if (fireBtn) {
        fireBtn.addEventListener('click', () => {
          if (extraHandlers && typeof extraHandlers.onOpenFireModal === 'function') (extraHandlers.onOpenFireModal as () => void)();
          else void openFIRECalculatorModal((views.planner_fire || null) as PanelRecord | null);
        });
      }
      if (onApply) {
        const retBtn = el.querySelector<HTMLButtonElement>('#btn-retire-legacy');
        if (retBtn && !retBtn.disabled) {
          retBtn.addEventListener('click', () => void confirmRetireAction(ru, onApply));
        }
        const fxRet = getActiveDisplayCurrency();
        const openRetAmt = (id: string, title: string, confirmLabel: string, cmd: string, presets: number[], buildPayload: (major: number) => PanelRecord): void => {
          openAmountPickerModal({
            id,
            title,
            currency: fxRet.code,
            defaultMajor: 5000,
            minMajor: 100,
            stepMajor: 500,
            presets,
            confirmLabel,
            buildPayload,
            onPreview: (payload) => rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: cmd, payload }),
            onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, cmd, payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
            lang: state.lang,
          });
        };
        el.querySelectorAll<HTMLElement>('[data-ret-contrib]').forEach((btn) => btn.addEventListener('click', () => void onApply('contribute_retirement', { amount: Number(btn.dataset.retContrib) })));
        const customContribBtn = el.querySelector('#btn-ret-contrib-custom');
        if (customContribBtn) {
          customContribBtn.addEventListener('click', () => openRetAmt(
            'dlg-ret-contrib',
            ru ? 'Взнос на пенсионный счёт' : 'Retirement Contribution',
            ru ? 'Внести' : 'Contribute',
            'contribute_retirement',
            [1000, 5000, 10000, 25000],
            (major) => ({ amount: displayMajorToNativeMinor(major, fxRet.displayPerLocalFx) }),
          ));
        }
        el.querySelectorAll<HTMLElement>('[data-ret-wd-iso]').forEach((btn) => btn.addEventListener('click', () => void onApply('withdraw_retirement', { country_iso3: btn.dataset.retWdIso, amount: Number(btn.dataset.retWdAmt) })));
        el.querySelectorAll<HTMLElement>('[data-ret-wd-custom]').forEach((btn) => btn.addEventListener('click', () => {
          const iso = btn.dataset.retWdCustom || '';
          openRetAmt(
            'dlg-ret-withdraw',
            ru ? 'Снятие с пенсионного счёта' : 'Withdraw Retirement Funds',
            ru ? 'Снять' : 'Withdraw',
            'withdraw_retirement',
            [1000, 5000, 15000, 50000],
            (major) => ({ country_iso3: iso, amount: displayMajorToNativeMinor(major, fxRet.displayPerLocalFx) }),
          );
        }));
      }
    }
  }
}
