/* People, Social, Kinship, Power, Legacy, Achievements & Hall of Fame */

import { state, $, isLightTheme } from '../state.js';
import { formatMoney, formatReserveDeltaMinor, formatAge, formatMonths, esc, renderSkeleton } from '../format.js';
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
  emptyState,
  segmentedControl,
  gatedActionButton,
  infoPopover,
  openAmountPickerModal,
  submitModalCommand,
} from '../ui_kit.js';
import {
  buildAvailabilityMap,
  resolveCountryName,
  buildProgressRingSVG,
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
      const ovCashLocal = ov.cash_local as PanelRecord | undefined;
      const pfCashRes = pf.total_cash_reserve as PanelRecord | undefined;
      const activeCcy = String((ovCashLocal && ovCashLocal.currency) || ov.currency || (pfCashRes && pfCashRes.currency) || 'USD').toUpperCase();
      // V32-UI-13: Strictly read USD reserve minor units; never mix local currency minor units via Math.max
      const cashReserveMinor = Number((pfCashRes && (pfCashRes.minor_units ?? pfCashRes.minor)) || 0);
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
        <div class="${TW.kpiStrip4}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Режим наследования' : 'Heirship Regime')}</div><div class="kpi-val-text">${esc(m.heirship_label || '—')}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Завещание' : 'Will Preset')}</div><div class="${cx(TW.kpiValText, TW.accent)}">${esc(m.will_preset_label || humanizeEnum(m.will_preset))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Пошлина' : 'Probate Fee')}</div><div class="${cx(TW.kpiVal, TW.warn)}">${Number(m.probate_pct || 0)}%</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Налог на наследство' : 'Est. Estate Tax')}</div><div class="${cx(TW.kpiVal, TW.neg)}">${esc(formatMoney(m.est_estate_tax as MoneyLike | null | undefined))}</div></div>
        </div>
        <div class="card">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${esc(ru ? 'Распределение наследства и завещание' : 'Heir Split, Will & Term Life Coverage')}</strong>
            <span class="${pillClass()}">${esc(m.primary_heir_name || (ru ? 'По закону' : 'Auto / Statutory'))}</span>
          </div>
          <div class="${TW.heirSplitBar}" role="img" aria-label="${esc(ru ? 'Доли наследства' : 'Inheritance distribution')}">
            ${splitParts.map((sp) => `<div class="${cx(TW.heirSplitSeg, sp.cls)}" style="width:${sp.pct}%"><span>${esc(sp.lbl)} ${sp.pct}%</span></div>`).join('')}
          </div>
          <div class="${TW.kvRow}"><span>${esc(ru ? 'Срочное страхование жизни' : 'Term Life Insurance')}</span><span class="${m.term_life_active ? cx(TW.pos, TW.bold) : TW.muted}">${m.term_life_active ? `${esc(formatMoney(m.term_life_face as MoneyLike | null | undefined))} · ${esc(formatMoney(m.term_life_monthly as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'mo')}` : esc(ru ? 'Не оформлено' : 'Not Active')}</span></div>
          ${age >= 18 ? `<div class="${cx(TW.actionRow, TW.dividerTop)}">
            <button id="btn-open-will-modal" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Изменить завещание' : 'Edit Will & Distribution')}</button>
            ${m.can_enroll_term_life ? `<button class="${btnClass()}" data-est-cmd="manage_term_life" data-tl-tier="5x" type="button">${esc(ru ? 'Страхование жизни · 5x' : 'Enroll Term Life · 5x')}</button>` : ''}
            ${m.term_life_active ? `<button class="${btnClass()}" data-est-cmd="cancel_term_life" type="button">${esc(ru ? 'Отменить полис' : 'Cancel Policy')}</button>` : ''}
          </div>
          <div class="${cx(TW.actionRow, TW.dividerTop)}" id="estate-philanthropy-trusts">
            ${childTrustBtn}
            ${donateBtn}
            ${foundationBtn}
          </div>` : `<div class="${cx(TW.muted, TW.smallNote, TW.dividerTop)}">${esc(ru ? 'Завещание и страхование жизни доступны с 18 лет.' : 'Wills and term life insurance unlock at age 18.')}</div>`}
          ${heirs.length ? `<div class="${TW.dividerTop}"><div class="${TW.kpiLbl}">${esc(ru ? 'Возможные наследники' : 'Eligible Heirs')}</div>${heirs.map((h) => `<div class="${TW.kvRow}"><span>${esc(h.name)}<span class="${TW.metaInline}">${esc(h.relation)}</span></span><span class="${TW.muted}">${esc(formatAge(h.age_years as number | string | null | undefined, state.lang))}</span></div>`).join('')}</div>` : ''}
        </div>`;
      const openWillBtn = el.querySelector('#btn-open-will-modal');
      if (openWillBtn) {
        openWillBtn.addEventListener('click', () => openWillModal(est, onApply));
      }
      el.querySelectorAll<HTMLElement>('[data-est-cmd]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (!onApply) return;
          const cmd = btn.dataset.estCmd;
          if (cmd === 'manage_term_life') {
            void onApply('manage_term_life', { action: 'enroll', tier: btn.dataset.tlTier || '5x' });
          } else if (cmd === 'cancel_term_life') {
            void onApply('manage_term_life', { action: 'cancel' });
          } else if (cmd === 'create_child_trust') {
            const childOpts = childHeirs.map((c) => `<option value="${esc(String(c.entity_id || c.person_id || 0))}">${esc(c.name)} · ${esc(formatAge((c.age_years as number | string | null | undefined) || 0, state.lang))}</option>`).join('');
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
                <div class="${TW.cardGrid2}">
                  <label class="${TW.fieldLabel}" for="trust-child-sel"><span>${esc(ru ? 'Ребёнок' : 'Beneficiary')}</span>
                    <select id="trust-child-sel" class="${TW.selectInput}">${childOpts}</select>
                  </label>
                  <label class="${TW.fieldLabel}" for="trust-unlock-age"><span>${esc(ru ? 'Возраст разблокировки' : 'Unlock Age')}</span>
                    <select id="trust-unlock-age" class="${TW.selectInput}">
                      <option value="18">18</option>
                      <option value="21" selected>21</option>
                      <option value="25">25</option>
                    </select>
                  </label>
                </div>`,
              confirmLabel: ru ? 'Создать траст' : 'Create Trust',
              buildPayload: (_major, minor, bodyEl) => {
                const cSel = bodyEl.querySelector<HTMLSelectElement>('#trust-child-sel');
                const aSel = bodyEl.querySelector<HTMLSelectElement>('#trust-unlock-age');
                return {
                  child_id: Number((cSel && cSel.value) || 0),
                  amount: minor,
                  unlock_age: Number((aSel && aSel.value) || 21),
                };
              },
              onPreview: (payload) => rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: 'create_child_trust', payload }),
              onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'create_child_trust', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
              lang: state.lang,
            });
            if (!dlg && childHeirs.length) {
              void onApply('create_child_trust', { child_id: Number(childHeirs[0].entity_id || childHeirs[0].person_id || 0), amount: 1000000, unlock_age: 21 });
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
                <label class="${TW.fieldLabel}" for="charity-cause-sel"><span>${esc(ru ? 'Направление' : 'Cause')}</span>
                  <select id="charity-cause-sel" class="${TW.selectInput}">
                    <option value="education">${esc(ru ? 'Образование' : 'Education')}</option>
                    <option value="healthcare">${esc(ru ? 'Здравоохранение' : 'Healthcare')}</option>
                    <option value="climate">${esc(ru ? 'Климат и экология' : 'Climate & Environment')}</option>
                    <option value="poverty">${esc(ru ? 'Борьба с бедностью' : 'Poverty Relief')}</option>
                  </select>
                </label>`,
              confirmLabel: ru ? 'Пожертвовать' : 'Donate',
              buildPayload: (_major, minor, bodyEl) => {
                const causeSel = bodyEl.querySelector<HTMLSelectElement>('#charity-cause-sel');
                return {
                  amount: minor,
                  cause: (causeSel && causeSel.value) || 'education',
                };
              },
              onPreview: (payload) => rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: 'donate_charity', payload }),
              onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'donate_charity', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
              lang: state.lang,
            });
            if (!dlg) void onApply('donate_charity', { amount: 500000, cause: 'education' });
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
                <label class="${TW.fieldLabel}" for="foundation-focus-sel"><span>${esc(ru ? 'Миссия фонда' : 'Foundation Focus')}</span>
                  <select id="foundation-focus-sel" class="${TW.selectInput}">
                    <option value="education">${esc(ru ? 'Образование и наука' : 'Education & Science')}</option>
                    <option value="healthcare">${esc(ru ? 'Медицина' : 'Healthcare')}</option>
                    <option value="arts">${esc(ru ? 'Культура и искусство' : 'Arts & Culture')}</option>
                    <option value="climate">${esc(ru ? 'Экология' : 'Climate')}</option>
                  </select>
                </label>`,
              confirmLabel: ru ? 'Учредить фонд' : 'Create Foundation',
              buildPayload: (_major, minor, bodyEl) => {
                const fSel = bodyEl.querySelector<HTMLSelectElement>('#foundation-focus-sel');
                return {
                  amount: minor,
                  focus: (fSel && fSel.value) || 'education',
                };
              },
              onPreview: (payload) => rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: 'create_foundation', payload }),
              onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'create_foundation', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
              lang: state.lang,
            });
            if (!dlg) void onApply('create_foundation', { amount: Number(btn.dataset.foundationMin || 25000000), focus: 'education' });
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
      const trophyHTML = twItems.length ? `
        <div class="card">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${icon('trophy', TW.icoXs)} ${esc(ru ? 'Зал достижений всех жизней' : 'Hall of Achievements & Trophy Wall')}</strong>
            ${segmentedControl([
              { key: 'all', label: `${ru ? 'Все' : 'All'} (${twItems.length})` },
              { key: 'unlocked', label: `${ru ? 'Открыты' : 'Unlocked'} (${Number(twMeta.unlocked_count || 0)})` },
              { key: 'in_progress', label: ru ? 'В процессе' : 'In Progress' },
            ], achFilter, 'data-ach-filter')}
          </div>
          <div class="${TW.trophyGrid}">${filteredTrophies.map((tr) => {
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
          }).join('')}</div>
        </div>` : '';
      const opts = hofRows.map((r) => `<option value="${esc(r.id)}">${esc(r.full_name || r.full_name_en)} · ${esc(formatAge(r.age_years as number | string | null | undefined, state.lang))}</option>`).join('');
      const cmpView = views.hof_compare as PanelViewData | null | undefined;
      const cmp = (cmpView && cmpView.meta && cmpView.meta.found ? cmpView.meta : null) as PanelRecord | null;
      const cmpHTML = hofRows.length >= 2 ? `
        <div class="card">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Сравнить две жизни' : 'Compare Two Lives')}</div>
          <div class="${TW.formRow}">
            <select id="hof-cmp-a" class="${TW.textInput}" data-filter-control="true">${opts}</select>
            <select id="hof-cmp-b" class="${TW.textInput}" data-filter-control="true">${opts}</select>
            <button id="btn-hof-compare" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сравнить' : 'Compare')}</button>
          </div>
          ${cmp ? `<div class="${TW.kvRow}"><span>${esc(ru ? 'Разница возраста' : 'Age Δ')}</span><span class="${cx(TW.num, TW.bold)}">${Number(cmp.age_delta || 0) >= 0 ? '+' : ''}${Number(cmp.age_delta || 0)}${ru ? ' лет' : 'y'}</span></div><div class="${TW.kvRow}"><span>${esc(ru ? 'Пик капитала Δ' : 'Peak NW Δ')}</span><span class="${cx(TW.num, TW.bold)}">${esc(formatMoney(cmp.peak_nw_delta as MoneyLike | null | undefined))}</span></div><div class="${TW.kvRow}"><span>${esc(ru ? 'Дети Δ' : 'Children Δ')}</span><span class="${TW.num}">${Number(cmp.children_delta || 0) >= 0 ? '+' : ''}${Number(cmp.children_delta || 0)}</span></div>` : ''}
        </div>` : '';
      const grain = (views.my_grain || null) as PanelRecord | null;
      const grainHTML = grain && Number(grain.total_lives || 0) > 0 ? `
        <div class="card" id="my-grain-card">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${esc(ru ? 'Мой почерк — кросс-жизненный профиль' : 'My Grain — Cross-Life Behavioral Signature')}</strong>
            <span class="${pillClass({ tone: 'accent' })}">${esc(grain.consistency_band || '')} · ${esc(ru ? 'Разброс' : 'Spread')} ${Number(grain.dispersion_rms || 0).toFixed(1)}</span>
          </div>
          <div class="${TW.typologyLayout}">
            <div class="${TW.emblemBox}">
              ${buildTypologyEmblemSVG(grain.centroid_axes as readonly number[] | null | undefined, null, darkMode)}
              <div class="${cx(TW.smallNote, TW.bold, TW.typoCodeBadge, TW.uCenter)}" title="${esc(explainTypologyCode(String(grain.centroid_archetype || ''), state.lang))}">${esc(grain.centroid_archetype)} · ${esc(grain.centroid_name)}</div>
            </div>
            <div class="${TW.typologyAxesCol}">
              <div class="${TW.smallNote}">${esc(grain.centroid_desc || '')}</div>
              <div class="${TW.kvRow}"><span>${esc(ru ? 'Доминирующий вектор' : 'Signature Pull')}</span><span class="${pillClass({ tone: 'pos' })}">${esc(grain.signature_axis_name || '')}: ${esc(grain.signature_pole_label || '')} · ${esc(grain.signature_pole_key || '')}</span></div>
              ${buildMyGrainSparklineSVG(grain.sparkline as readonly MyGrainSparklinePoint[] | null | undefined, state.lang)}
            </div>
          </div>
        </div>` : '';
      const villagePlots = ((grain && Array.isArray(grain.village_plots) && grain.village_plots.length) ? grain.village_plots : hofRows) as VillagePlot[];
      const villagePage = Number(state.villagePage || 0);
      const villageTotal = Number((grain && grain.total_lives) || villagePlots.length);
      const villageHTML = villageTotal > 0 && villagePlots.length > 0 ? `
        <div class="card" id="village-diorama-card">
          ${buildVillageDioramaSVG(villagePlots, { page: villagePage, pageSize: 36, totalCount: villageTotal, darkMode, lang: state.lang })}
          <div class="${cx(TW.actionRow, TW.dividerTop)}">
            <button id="btn-village-prev" class="${btnClass()}" type="button" ${villagePage <= 0 ? 'disabled' : ''}>${icon('chevron-left', TW.icoXs)} ${esc(ru ? 'Пред. квартал' : 'Prev District')}</button>
            <button id="btn-village-next" class="${btnClass()}" type="button" ${(villagePage + 1) * 36 >= villageTotal ? 'disabled' : ''}>${esc(ru ? 'След. квартал' : 'Next District')} ${icon('chevron-right', TW.icoXs)}</button>
          </div>
          <div id="village-plot-inspector" class="${cx(TW.subCard, TW.dividerTop, 'hidden')}"></div>
        </div>` : '';
      el.innerHTML = `
        <div class="${TW.kpiStrip}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Архивных жизней' : 'Archived Lives')}</div><div class="${TW.kpiVal}">${Number(hofMeta.total_lives || hofRows.length)}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Средний возраст' : 'Avg Age')}</div><div class="${TW.kpiVal}">${esc(formatAge((hofMeta.average_age as number | string | null | undefined) || 0, state.lang))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Макс. поколение' : 'Max Gen')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${Number(hofMeta.max_dynasty_gen || 1)}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Стран рождения' : 'Birth Countries')}</div><div class="${TW.kpiVal}">${Number(hofMeta.unique_birth_countries || 0)}</div></div>
        </div>
        ${trophyHTML}
        ${grainHTML}
        ${villageHTML}
        ${rows ? `<div class="${cx(TW.dataTableWrap, TW.dividerTop)}"><table class="${TW.dataTable}"><thead><tr><th>${esc(ru ? 'Персонаж' : 'Character')}</th><th>${esc(ru ? 'Путь' : 'Path')}</th><th class="${TW.num}">${esc(ru ? 'Возраст' : 'Age')}</th><th class="${TW.num}">${esc(ru ? 'Пик капитала' : 'Peak NW')}</th><th class="${TW.num}">${esc(ru ? 'Дети' : 'Kids')}</th><th class="${TW.num}">${esc(ru ? 'Страны' : 'Countries')}</th></tr></thead><tbody>${rows}</tbody></table></div>` : emptyState({
          iconId: 'i-trophy',
          title: ru ? 'Зал славы пока пуст' : 'Hall of Fame Empty',
          description: ru ? 'Завершённые жизни вашей династии появятся здесь.' : 'Completed lives in your dynasty will be archived here.',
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
      el.innerHTML = `
        <div class="card">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${icon('target', TW.icoXs)} ${esc(ru ? 'Список жизненных целей' : 'Bucket List & Life Goals')}</strong>
            <span class="${pillClass({ tone: 'pos' })}">${gItems.filter((g) => Boolean(g.completed)).length} / ${gItems.length}</span>
          </div>
          <div class="${TW.trophyGrid}">${gItems.map((g) => {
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
          }).join('')}</div>
        </div>`;
      if (onApply) {
        el.querySelectorAll<HTMLElement>('[data-toggle-bucket]').forEach((btn) => btn.addEventListener('click', () => void onApply('toggle_bucket_goal', { goal_id: btn.dataset.toggleBucket })));
      }
    } else {
      // 5C.3 Stage-Aware Pension & Retirement + FIRE Calculator CTA (PT-64 / UP-51)
      const retData = data as PanelViewData;
      const meta = (retData.meta || {}) as PanelRecord;
      const isPayoutPhase = age >= 55 || Boolean(meta.retired);
      const rows = ((retData.items || []) as PanelRecord[]).map((a) => `<tr><td class="${TW.bold}">${esc(a.label)}</td><td>${esc(resolveCountryName(a.country))}</td><td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(a.balance as MoneyLike | null | undefined))}</td><td class="${TW.num}">${esc(a.ytd_text || '')}</td><td>${Number(a.withdraw_25_amount || 0) > 0 && age >= 18 ? `<button class="${btnClass()}" data-ret-wd-iso="${esc(a.country)}" data-ret-wd-amt="${esc(String(a.withdraw_25_amount))}" type="button">${esc(ru ? 'Снять 25%' : 'Withdraw 25%')} · ${esc(a.withdraw_25_text || '')}</button>` : '—'}</td></tr>`).join('');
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
            <button id="btn-open-fire-calc" class="${btnClass()}" type="button">${icon('trending-up', TW.icoXs)} ${esc(ru ? 'Калькулятор FIRE' : 'FIRE Calculator')}</button>
            <span class="${pillClass({ tone: isPayoutPhase ? 'pos' : 'accent' })}">${esc(isPayoutPhase ? (ru ? 'Фаза выплат · 55+' : 'Payout Phase · 55+') : (ru ? 'Фаза накопления' : 'Accumulation Phase'))}</span>
          </div>
        </div>
        <div class="${TW.kpiStrip}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Пенсионный возраст' : 'Statutory Retire Age')}</div><div class="${TW.kpiVal}">${Number(meta.stat_retire_age || 65)}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Накопленный стаж' : 'Credited Tenure')}</div><div class="${TW.kpiVal}">${esc(formatMonths(Number(meta.contrib_months || 0), state.lang))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Прогноз госпенсии' : 'Projected State Pension')}</div><div class="${cx(TW.kpiVal, TW.pos)}">${esc(formatMoney(meta.projected_pension as MoneyLike | null | undefined))}</div></div>
        </div>
        ${meta.has_wrapper && age >= 18 ? `<div class="${TW.actionRow}">
          ${Number(meta.quick_10_amount || 0) > 0 ? `<button class="${btnClass({ variant: 'primary' })}" data-ret-contrib="${esc(String(meta.quick_10_amount))}" type="button">${esc(ru ? 'Внести' : 'Contribute')} ${esc(meta.quick_10_text || '')}</button>` : ''}
          ${Number(meta.quick_max_amount || 0) > 0 ? `<button class="${btnClass()}" data-ret-contrib="${esc(String(meta.quick_max_amount))}" type="button">${esc(ru ? 'Макс. взнос' : 'Contribute Max')} ${esc(meta.quick_max_text || '')}</button>` : ''}
          <span class="${cx(TW.muted, TW.smallNote)}">${esc(meta.wrapper_name || '')}${meta.remaining_cap_text ? ` · ${esc(ru ? 'Лимит' : 'Cap left')}: ${esc(meta.remaining_cap_text)}` : ''}</span>
        </div>` : ''}
        ${rows ? `<div class="${TW.dataTableWrap}"><table class="${TW.dataTable}"><thead><tr><th>${esc(ru ? 'Пенсионный счёт' : 'Wrapper')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="${TW.num}">${esc(ru ? 'Баланс' : 'Balance')}</th><th class="${TW.num}">${esc(ru ? 'С начала года' : 'YTD')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${rows}</tbody></table></div>` : emptyState({
          iconId: 'i-wallet',
          title: ru ? 'Пенсионных счетов пока нет' : 'No Active Retirement Wrappers',
          description: ru ? 'Личные налоговые пенсионные счета открываются после начала официальной карьеры.' : 'Tax-advantaged retirement accounts become available once you earn formal income.',
        })}
      </div>
      <div class="card">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Международный пенсионный стаж и суммирование' : 'Multi-Country Pension Contributions & Bilateral Totalization')}</div>
        ${multiRows ? `<div class="${TW.dataTableWrap}"><table class="${TW.dataTable}"><thead><tr><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="${TW.num}">${esc(ru ? 'Месяцы' : 'Months')}</th><th>${esc(ru ? 'Договор' : 'Treaty')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th class="${TW.num}">${esc(ru ? 'Оценка / мес.' : 'Est. / mo')}</th></tr></thead><tbody>${multiRows}</tbody></table></div>` : emptyState({
          iconId: 'i-globe',
          title: ru ? 'Пенсионный стаж ещё не накоплен' : 'No Sovereign Pension Credits Yet',
          description: ru ? 'Стаж начисляется автоматически за месяцы официальной занятости.' : 'Sovereign pension credits accrue automatically during formal employment.',
        })}
      </div>`;
      const fireBtn = el.querySelector('#btn-open-fire-calc');
      if (fireBtn) {
        fireBtn.addEventListener('click', () => {
          if (extraHandlers && typeof extraHandlers.onOpenFireModal === 'function') (extraHandlers.onOpenFireModal as () => void)();
          else void openFIRECalculatorModal((views.planner_fire || null) as PanelRecord | null);
        });
      }
      if (onApply) {
        el.querySelectorAll<HTMLElement>('[data-ret-contrib]').forEach((btn) => btn.addEventListener('click', () => void onApply('contribute_retirement', { amount: Number(btn.dataset.retContrib) })));
        el.querySelectorAll<HTMLElement>('[data-ret-wd-iso]').forEach((btn) => btn.addEventListener('click', () => void onApply('withdraw_retirement', { country_iso3: btn.dataset.retWdIso, amount: Number(btn.dataset.retWdAmt) })));
      }
    }
  }
}
