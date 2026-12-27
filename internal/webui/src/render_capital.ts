/* Capital & State Panel: Family Office, Geopolitics & Sanctions, Remittances, SFC Audit Ledger (100% EN/RU + Progressive Disclosure) */

import { $, state } from './state.js';
import {
  displayMajorToNativeMinor,
  esc,
  formatMoney,
  renderSkeleton,
  resolveActiveDisplayCurrency,
} from './format.js';
import { icon, humanizeEnum, infoTip, localizeCountryISO } from './i18n_ui.js';
import { rpc } from './rpc.js';
import { confirmDialog, emptyState, openAmountPickerModal, resolveText, submitModalCommand, kpi, kpiStrip, dataTable } from './ui_kit.js';
import { TW, btnClass, pillClass, cx } from './tw_classes.js';
import type { ActionPreviewLike } from './types/app.js';
import type {
  ApplyCommandCallback,
  CapitalItem,
  CapitalMarketOption,
  CapitalMeta,
  CapitalPanelData,
  HUDOverviewInput,
} from './types/renderers.js';

function hasNativeDialogModalSupport(): boolean {
  return typeof document !== 'undefined'
    && typeof globalThis.HTMLDialogElement !== 'undefined'
    && typeof globalThis.HTMLDialogElement.prototype?.showModal === 'function';
}

function renderFOStrategySelectHtml(id: string, selected: string, ru: boolean): string {
  const cur = selected || 'multi_asset';
  const opts = [
    { val: 'multi_asset', en: 'Multi-Asset Balanced', ru: 'Мультиактивная' },
    { val: 'growth_equity', en: 'Growth Equity', ru: 'Акции роста' },
    { val: 'income_yield', en: 'Income & Yield', ru: 'Доход и дивиденды' },
    { val: 'capital_preservation', en: 'Capital Preservation', ru: 'Сохранение капитала' },
  ];
  return `
    <label class="${TW.fieldLabel}" for="${esc(id)}"><span>${esc(ru ? 'Инвестиционная стратегия' : 'Investment Strategy')}</span>
      <select id="${esc(id)}" class="${TW.selectInput}">
        ${opts.map((o) => `<option value="${esc(o.val)}" ${o.val === cur ? 'selected' : ''}>${esc(ru ? o.ru : o.en)}</option>`).join('')}
      </select>
    </label>`;
}

function formatPreviewConfirmMessage(res: ActionPreviewLike | null, fallbackMsg: string, ru: boolean): string {
  if (!res || typeof res !== 'object') return fallbackMsg;
  const parts: string[] = [];
  if (res.valid === false && res.error_text) {
    parts.push(`${ru ? 'Причина ограничения' : 'Blocked'}: ${res.error_text}`);
  }
  const oddsObj = res.odds || null;
  const oddsPct = oddsObj && (oddsObj.final_odds !== undefined || oddsObj.deterministic)
    ? (oddsObj.deterministic ? 100 : Math.round(Number(oddsObj.final_odds || 0) * 100))
    : (typeof res.success_prob === 'number' && Number.isFinite(res.success_prob) ? Math.round(res.success_prob * 100) : null);
  if (oddsPct !== null) {
    parts.push(`${ru ? 'Шанс одобрения' : 'Approval Odds'}: ${oddsPct}%`);
  }
  const deltas = Array.isArray(res.guaranteed_deltas)
    ? res.guaranteed_deltas
    : (Array.isArray(res.deltas) ? res.deltas : []);
  deltas.slice(0, 3).forEach((d) => {
    if (typeof d === 'string') {
      parts.push(d);
      return;
    }
    const rec = d as Record<string, unknown>;
    const lbl = resolveText(rec.label || rec.name || rec.metric, '');
    const val = resolveText(rec.delta_text || rec.delta || rec.after || rec.value_text, '');
    if (lbl && val) parts.push(`${lbl}: ${val}`);
  });
  return parts.length ? `${fallbackMsg} (${parts.join(' · ')})` : fallbackMsg;
}

export function renderCapitalPanel(
  subOrEl: string | HTMLElement | null | undefined,
  dataOrSub?: CapitalPanelData | string | null,
  onApplyOrData?: ApplyCommandCallback | CapitalPanelData | null,
  maybeOnApply?: ApplyCommandCallback | null,
): void {
  let wrap: HTMLElement | null = null;
  let sub: string;
  let data: CapitalPanelData | null | undefined;
  let onApply: ApplyCommandCallback | null | undefined;
  if (subOrEl && typeof subOrEl === 'object') {
    wrap = subOrEl;
    sub = typeof dataOrSub === 'string' ? dataOrSub : '';
    data = (onApplyOrData && typeof onApplyOrData === 'object') ? onApplyOrData : null;
    onApply = maybeOnApply;
  } else {
    wrap = $('capital-content');
    sub = typeof subOrEl === 'string' ? subOrEl : '';
    data = (dataOrSub && typeof dataOrSub === 'object') ? dataOrSub : null;
    onApply = typeof onApplyOrData === 'function' ? onApplyOrData : undefined;
  }
  if (!wrap) return;
  const ru = state.lang === 'ru';
  document.querySelectorAll<HTMLElement>('[data-capital-sub]').forEach((b) => {
    b.classList.toggle('active-toggle', b.dataset.capitalSub === sub);
  });
  if (!data) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m: CapitalMeta = data.meta || {};
  const items: CapitalItem[] = data.items || [];
  const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
  const age = Number(ov.age_years || 0);
  const ccy = resolveActiveDisplayCurrency(ov as Record<string, unknown>, state.displayCurrency);
  const ccyPickerOpts = {
    currency: ccy.code,
    settlementCurrency: ccy.localCode,
    fxDisplayPerSettlement: ccy.displayPerLocalFx,
  };
  const foId = Number(m.fo_id || 0);

  if (sub === 'fo') {
    const active = Boolean(m.active);
    const tierLabel = m.tier_label || (active ? (m.tier || (ru ? 'Семейный офис' : 'Single Family Office')) : (ru ? 'Не учреждён' : 'Not Established'));
    const stratLabel = m.strategy_label || m.strategy || '—';
    const canUpgrade = Boolean(m.can_upgrade_mfo);
    const grantBtnHtml = age >= 18
      ? `<button class="${btnClass()}" data-cap-act="foundation_grant" type="button">${esc(ru ? 'Грант фонда…' : 'Foundation Grant…')}</button>`
      : '';

    if (!active) {
      wrap.innerHTML = emptyState({
        iconId: 'i-landmark',
        title: ru ? 'Семейный офис · управление частным капиталом' : 'Family Office · Private Wealth Management',
        description: ru
          ? 'Учреждение семейного офиса открывается совершеннолетним инвесторам с крупным ликвидным капиталом. Мультисемейный офис позволяет привлекать внешний капитал по модели 2/20.'
          : 'Single Family Offices unlock for adult wealth-builders with major liquid capital. Multi-Family Offices unlock external LP mandates under a 2/20 fee structure.',
        actionHtml: age >= 18
          ? `<div class="${TW.actionRow}"><button class="${btnClass({ variant: 'primary' })}" data-cap-act="establish_fo" type="button">${esc(ru ? 'Учредить семейный офис' : 'Establish Family Office')}</button>${grantBtnHtml}</div>`
          : '',
        badgeHtml: age < 18
          ? `<span class="${pillClass()}">${icon('lock', TW.icoXs)} ${esc(ru ? 'Доступно с 18 лет' : 'Unlocks at 18+')}</span>`
          : '',
      });
    } else {
      wrap.innerHTML = `
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${esc(ru ? 'Семейный офис' : 'Family Office')} · ${esc(tierLabel)}</strong>
          <span class="${pillClass({ tone: 'accent' })}">${esc(stratLabel)}</span>
        </div>
        ${kpiStrip([
          kpi({ label: ru ? 'Активы под управлением' : 'Total AUM', value: formatMoney(m.aum), tone: 'pos' }),
          m.liquid_cash ? kpi({ label: ru ? 'Ликвидный кэш' : 'Liquid Cash', value: formatMoney(m.liquid_cash) }) : '',
          kpi({ label: ru ? 'Собственный капитал' : 'GP Capital', value: formatMoney(m.gp_capital) }),
          m.gp_equity ? kpi({ label: ru ? 'Доля GP в портфеле' : 'GP Equity', value: formatMoney(m.gp_equity), tone: TW.accent }) : '',
          kpi({ label: ru ? 'Внешний капитал' : 'External LP', value: formatMoney(m.lp_capital), tone: TW.accent }),
          kpi({ label: ru ? 'Макс. отметка' : 'High Water Mark', value: formatMoney(m.hwm) }),
          kpi({ label: ru ? 'Начисленная премия' : 'Accrued Carry', value: formatMoney(m.accrued_carry), tone: 'pos' }),
          kpi({ label: ru ? 'Расходы / мес.' : 'Monthly OpEx', value: formatMoney(m.monthly_opex), tone: 'neg' }),
        ])}
        <div class="${TW.modalBtnRow}">
          <button class="${btnClass()}" data-cap-act="fund_fo" type="button">${esc(ru ? 'Пополнить капитал…' : 'Contribute Capital…')}</button>
          <button class="${btnClass()}" data-cap-act="fo_allocate" type="button">${esc(ru ? 'Распределить капитал…' : 'Allocate Capital…')}</button>
          ${canUpgrade ? `<button class="${btnClass({ variant: 'primary' })}" data-cap-act="raise_lp" type="button">${esc(ru ? 'Привлечь внешний капитал LP…' : 'Raise External LP Capital…')}</button>` : ''}
          <button class="${btnClass()}" data-cap-act="withdraw_fo" type="button">${esc(ru ? 'Вывести капитал…' : 'Withdraw Capital…')}</button>
          ${grantBtnHtml}
        </div>`;
    }
  } else if (sub === 'geo') {
    const edges = items.filter((r) => r.kind !== 'frozen_escrow');
    const escrows = items.filter((r) => r.kind === 'frozen_escrow');
    const hasFrozen = Boolean(m.has_frozen_assets) || escrows.length > 0;
    const edgeRows = edges.map((r) => `
      <tr>
        <td class="${TW.bold}">${esc(localizeCountryISO(r.from_iso3, r.from_iso3, state.lang))} ↔ ${esc(localizeCountryISO(r.to_iso3, r.to_iso3, state.lang))}</td>
        <td>${esc(r.kind_label || humanizeEnum(r.kind))}</td>
        <td class="${TW.num}">${esc(String(r.strength ?? 0))}</td>
      </tr>`).join('');
    const escrowRows = escrows.map((r) => `
      <tr>
        <td class="${TW.bold}">${esc(r.currency)}</td>
        <td class="${cx(TW.num, TW.warn)}">${esc(formatMoney(r.amount))}</td>
      </tr>`).join('');
    wrap.innerHTML = `
      ${kpiStrip([
        kpi({ label: ru ? 'Активные коридоры' : 'Active Corridors', value: String(m.edges_count ?? edges.length) }),
        kpi({ label: ru ? 'Личная уязвимость' : 'Personal Exposure', value: hasFrozen ? (ru ? 'Активы затронуты' : 'Assets Affected') : (ru ? 'Без ограничений' : 'Unaffected'), tone: hasFrozen ? 'neg' : 'pos', isText: true }),
        hasFrozen ? kpi({ label: ru ? 'Офшорный блок' : 'Frozen Offshore', value: formatMoney(m.frozen_offshore), tone: 'warn' }) : '',
        hasFrozen ? kpi({ label: ru ? 'Эскроу всего' : 'Escrow Total', value: formatMoney(m.escrow_total), tone: TW.accent }) : '',
      ])}
      ${hasFrozen && age >= 18 ? `<div class="${TW.actionRow}">
        <button class="${btnClass({ variant: 'primary' })}" data-cap-act="apply_sanctions_license" type="button">${esc(ru ? 'Запросить лицензию на разморозку' : 'Apply Sanctions License')}</button>
      </div>` : ''}
      ${dataTable({
        columns: [
          { label: ru ? 'Коридор' : 'Corridor' },
          { label: ru ? 'Режим / Отношения' : 'Regime / Relation' },
          { label: ru ? 'Индекс' : 'Strength', num: true },
        ],
        rowsHtml: edgeRows || `<tr><td colspan="3" class="${TW.muted}">${esc(ru ? 'Нет активных геополитических ограничений, влияющих на ваши активы.' : 'No active bilateral geopolitical alerts affecting your holdings.')}</td></tr>`,
      })}
      ${escrows.length ? `
        <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Замороженные счета по валютам' : 'Frozen Escrow by Currency')}</div>
        ${dataTable({
          columns: [
            { label: ru ? 'Валюта' : 'Currency' },
            { label: ru ? 'Сумма' : 'Escrow Balance', num: true },
          ],
          rowsHtml: escrowRows,
        })}` : ''}`;
  } else if (sub === 'remit') {
    if (!items.length) {
      wrap.innerHTML = emptyState({
        iconId: 'i-globe',
        title: ru ? 'Трансграничные семейные переводы' : 'Cross-Border Family Remittances',
        description: ru
          ? 'Все ваши близкие сейчас проживают в одной стране с вами. При переезде за границу здесь появятся коридоры переводов и семейного спонсорства.'
          : 'All close kin currently live in your host country. Once you or a relative relocate abroad, remittance corridors and family sponsorship appear here.',
        badgeHtml: `<span class="${pillClass()}">${esc(ru ? 'Родственников за рубежом: 0' : 'Kin Abroad: 0')}</span>`,
      });
    } else {
      const rows = items.map((r) => {
        const showWire = !r.blocked && age >= 18;
        const showSponsor = age >= 18 && r.sponsorship !== 'queued';
        return `
        <tr>
          <td class="${TW.bold}">${esc(r.name)}</td>
          <td>${esc(r.relation_label || humanizeEnum(r.relation))}</td>
          <td>${esc(localizeCountryISO(r.country_iso3, r.country_iso3, state.lang))}</td>
          <td class="${TW.num}">${esc(String(r.fee_bps ?? 0))} ${esc(ru ? 'б.п.' : 'bps')}</td>
          <td class="${TW.num}">${esc(formatMoney(r.active_monthly))}</td>
          <td><span class="${pillClass({ tone: r.blocked ? 'crit' : 'pos' })}">${esc(r.blocked ? (ru ? 'Заблокировано' : 'Blocked') : (r.sponsorship_label || r.sponsorship || (ru ? 'Открыт' : 'Open')))}</span></td>
          <td>
            ${showWire || showSponsor ? `<div class="${TW.actionRow}">
              ${showWire ? `<button class="${btnClass()}" data-remit-send="${esc(r.entity_id)}" data-remit-name="${esc(r.name || '')}" type="button">${esc(ru ? 'Перевод…' : 'Wire…')}</button>
              <button class="${btnClass()}" data-remit-monthly="${esc(r.entity_id)}" data-remit-name="${esc(r.name || '')}" type="button">${esc(ru ? 'Регулярный…' : 'Monthly…')}</button>
              <button class="${btnClass()}" data-remit-cancel="${esc(r.entity_id)}" type="button">${esc(ru ? 'Стоп перевод' : 'Cancel Monthly')}</button>` : ''}
              ${showSponsor ? `<button class="${btnClass()}" data-remit-sponsor="${esc(r.entity_id)}" type="button">${esc(ru ? 'Привезти (виза)' : 'Sponsor Visa')}</button>` : ''}
            </div>` : '—'}
          </td>
        </tr>`;
      }).join('');
      wrap.innerHTML = `
        ${kpiStrip([
          kpi({ label: ru ? 'Близкие за рубежом' : 'Kin Abroad', value: String(m.abroad_count ?? m.recipients_count ?? items.length) }),
        ])}
        ${dataTable({
          columns: [
            { label: ru ? 'Получатель' : 'Recipient' },
            { label: ru ? 'Связь' : 'Relation' },
            { label: ru ? 'Страна' : 'Country' },
            { label: ru ? 'Комиссия' : 'Fee', num: true },
            { label: ru ? 'В месяц' : 'Monthly Wire', num: true },
            { label: ru ? 'Статус / Виза' : 'Status / Visa' },
            { label: ru ? 'Действия' : 'Actions' },
          ],
          rowsHtml: rows,
        })}`;
    }
  } else if (sub === 'ledger') {
    const conserved = Boolean(m.conserved);
    const rows = items.map((r) => `
      <tr>
        <td class="${TW.bold}">${esc(r.resource)}</td>
        <td class="${cx(TW.num, TW.bold)}">${esc(formatMoney(r.balance))}</td>
        <td class="${cx(TW.num, TW.muted)}">${r.fx_rate ? Number(r.fx_rate).toFixed(4) : '1.0000'}</td>
      </tr>`).join('');
    wrap.innerHTML = `
      ${kpiStrip([
        kpi({ label: ru ? 'Сходимость баланса' : 'Conservation', labelTipHtml: infoTip('tip.sfc'), value: conserved ? (ru ? 'Сбалансировано · 0.00' : 'Balanced · 0.00') : (ru ? 'Расхождение' : 'Drift Alert'), tone: conserved ? 'pos' : 'neg', isText: true }),
        kpi({ label: ru ? 'Чистый капитал' : 'Net Worth', value: formatMoney(m.net_worth_reserve), tone: 'pos' }),
        kpi({ label: ru ? 'Портфель акций' : 'Equity Portfolio', value: formatMoney(m.equity_reserve), tone: TW.accent }),
        kpi({ label: ru ? 'Общий долг' : 'Total Debt', value: formatMoney(m.total_debt_reserve), tone: 'warn' }),
      ])}
      ${dataTable({
        columns: [
          { label: ru ? 'Валюта / Актив' : 'Resource / Currency' },
          { label: ru ? 'Баланс персонажа' : 'Actor Balance', num: true },
          { label: ru ? 'Курс к резервной' : 'FX per Reserve', num: true },
        ],
        rowsHtml: rows || `<tr><td colspan="3" class="${TW.muted}">${esc(ru ? 'Активных валютных счетов пока нет.' : 'No active ledger balances.')}</td></tr>`,
      })}
      <div class="${TW.sfcAuditBar}">
        <span>${esc(ru ? 'Инвариант двойной записи' : 'SFC Double-Entry Invariant')} · ${esc(String(m.resource_count ?? 0))} ${esc(ru ? 'валют' : 'active currencies')}</span>
        <span class="${pillClass({ tone: conserved ? 'pos' : 'crit' })}">${esc(conserved ? (ru ? 'Проверено' : 'Verified OK') : (m.conservation_error || (ru ? 'Ошибка' : 'Error')))}</span>
      </div>`;
  }

  const previewCmd = (type: string, payload: Record<string, unknown>): Promise<ActionPreviewLike | null> =>
    rpc<ActionPreviewLike | null>('sim.preview', { lang: state.lang, type, payload });

  wrap.querySelectorAll<HTMLElement>('[data-remit-send]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const recipientId = Number(btn.dataset.remitSend);
      const rName = btn.dataset.remitName || '';
      const opened = openAmountPickerModal({
        id: 'dlg-remit-amount',
        title: ru ? `Разовый перевод${rName ? ` · ${rName}` : ''}` : `One-Off Wire${rName ? ` · ${rName}` : ''}`,
        ...ccyPickerOpts,
        defaultMajor: 500,
        minMajor: 50,
        stepMajor: 100,
        presets: [250, 500, 1500, 5000],
        confirmLabel: ru ? 'Отправить перевод' : 'Send Wire',
        buildPayload: (_maj, minor) => ({ recipient_id: recipientId, amount: minor }),
        onPreview: (payload) => previewCmd('modern:cmd:send_remittance_one_off', payload),
        onSubmit: async (payload, ctx) => {
          await submitModalCommand(ctx.dlg, onApply, 'modern:cmd:send_remittance_one_off', payload, {
            errorEl: ctx.errorEl,
            submitBtn: ctx.submitBtn,
          });
        },
        lang: state.lang,
      });
      if (!opened) {
        onApply('modern:cmd:send_remittance_one_off', { recipient_id: recipientId, amount: displayMajorToNativeMinor(500, ccy.displayPerLocalFx) });
      }
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-remit-monthly]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const recipientId = Number(btn.dataset.remitMonthly);
      const rName = btn.dataset.remitName || '';
      const opened = openAmountPickerModal({
        id: 'dlg-remit-amount',
        title: ru ? `Регулярный перевод / мес.${rName ? ` · ${rName}` : ''}` : `Monthly Remittance${rName ? ` · ${rName}` : ''}`,
        ...ccyPickerOpts,
        defaultMajor: 300,
        minMajor: 50,
        stepMajor: 50,
        presets: [150, 300, 750, 2000],
        confirmLabel: ru ? 'Установить перевод' : 'Set Monthly Wire',
        buildPayload: (_maj, minor) => ({ recipient_id: recipientId, monthly_amount: minor }),
        onPreview: (payload) => previewCmd('modern:cmd:set_remittance', payload),
        onSubmit: async (payload, ctx) => {
          await submitModalCommand(ctx.dlg, onApply, 'modern:cmd:set_remittance', payload, {
            errorEl: ctx.errorEl,
            submitBtn: ctx.submitBtn,
          });
        },
        lang: state.lang,
      });
      if (!opened) {
        onApply('modern:cmd:set_remittance', { recipient_id: recipientId, monthly_amount: displayMajorToNativeMinor(300, ccy.displayPerLocalFx) });
      }
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-remit-cancel]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const ok = await confirmDialog({
        title: ru ? 'Отменить регулярный перевод?' : 'Cancel Monthly Remittance?',
        message: ru ? 'Ежемесячные переводы этому получателю будут прекращены, что может ослабить семейную связь.' : 'Monthly transfers to this relative will stop, which may strain family ties.',
        confirmLabel: ru ? 'Остановить перевод' : 'Cancel Monthly Wire',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) onApply('modern:cmd:set_remittance', { recipient_id: Number(btn.dataset.remitCancel), monthly_amount: 0, cancel: true });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-remit-sponsor]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const relativeId = Number(btn.dataset.remitSponsor);
      const baseMsg = ru
        ? 'Вы примете финансовые обязательства по оформлению визы и переезду родственника.'
        : 'You will commit upfront legal fees and financial sponsorship obligations for this relative.';
      let previewRes: ActionPreviewLike | null = null;
      try {
        previewRes = await previewCmd('modern:cmd:sponsor_relative_visa', { relative_id: relativeId });
      } catch { /* ignore preview errors */ }
      const ok = await confirmDialog({
        title: ru ? 'Спонсировать семейную визу?' : 'Sponsor Relative Visa?',
        message: formatPreviewConfirmMessage(previewRes, baseMsg, ru),
        confirmLabel: ru ? 'Привезти (виза)' : 'Sponsor Visa',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: false,
      });
      if (ok) onApply('modern:cmd:sponsor_relative_visa', { relative_id: relativeId });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-cap-act]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!state.bundle || !state.bundle.overview || !onApply) return;
      const act = btn.dataset.capAct;
      if (act === 'establish_fo') {
        const opened = hasNativeDialogModalSupport() && openAmountPickerModal({
          id: 'dlg-fo-amount',
          title: ru ? 'Учредить семейный офис' : 'Establish Family Office',
          ...ccyPickerOpts,
          defaultMajor: 2000000,
          minMajor: 100000,
          stepMajor: 250000,
          presets: [2000000, 5000000, 10000000, 25000000],
          extraFieldsHtml: renderFOStrategySelectHtml('fo-est-strategy', 'multi_asset', ru),
          confirmLabel: ru ? 'Учредить офис' : 'Establish Office',
          buildPayload: (_maj, minor, bodyEl) => {
            const stratSel = bodyEl.querySelector<HTMLSelectElement>('#fo-est-strategy');
            return { gp_seed_amount: minor, strategy: (stratSel && stratSel.value) || 'multi_asset' };
          },
          onPreview: (payload) => previewCmd('modern:cmd:establish_family_office', payload),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'modern:cmd:establish_family_office', payload, {
              errorEl: ctx.errorEl,
              submitBtn: ctx.submitBtn,
            });
          },
          lang: state.lang,
        });
        if (!opened) {
          onApply('modern:cmd:establish_family_office', {
            gp_seed_amount: displayMajorToNativeMinor(2000000, ccy.displayPerLocalFx),
            strategy: 'multi_asset',
          });
        }
      } else if (act === 'fund_fo' || act === 'withdraw_fo') {
        const isWithdraw = act === 'withdraw_fo';
        const opened = openAmountPickerModal({
          id: 'dlg-fo-amount',
          title: isWithdraw
            ? (ru ? 'Вывод капитала из семейного офиса' : 'Withdraw Family Office Capital')
            : (ru ? 'Пополнение семейного офиса' : 'Contribute to Family Office'),
          ...ccyPickerOpts,
          defaultMajor: isWithdraw ? 500000 : 1000000,
          minMajor: 10000,
          stepMajor: 50000,
          presets: [100000, 500000, 1000000, 5000000],
          confirmLabel: isWithdraw ? (ru ? 'Вывести капитал' : 'Withdraw') : (ru ? 'Пополнить' : 'Contribute'),
          buildPayload: (_maj, minor) => {
            const p: Record<string, unknown> = isWithdraw ? { amount: minor, withdraw: true } : { amount: minor };
            if (foId > 0) p.fo_id = foId;
            return p;
          },
          onPreview: (payload) => previewCmd('modern:cmd:fund_family_office', payload),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'modern:cmd:fund_family_office', payload, {
              errorEl: ctx.errorEl,
              submitBtn: ctx.submitBtn,
            });
          },
          lang: state.lang,
        });
        if (!opened) {
          const fallbackAmt = displayMajorToNativeMinor(isWithdraw ? 500000 : 1000000, ccy.displayPerLocalFx);
          onApply('modern:cmd:fund_family_office', isWithdraw ? { amount: fallbackAmt, withdraw: true } : { amount: fallbackAmt });
        }
      } else if (act === 'raise_lp') {
        const opened = openAmountPickerModal({
          id: 'dlg-fo-amount',
          title: ru ? 'Привлечь внешний капитал LP' : 'Raise External LP Capital',
          ...ccyPickerOpts,
          defaultMajor: 5000000,
          minMajor: 250000,
          stepMajor: 250000,
          presets: [1000000, 5000000, 10000000, 25000000],
          extraFieldsHtml: renderFOStrategySelectHtml('fo-lp-strategy', String(m.strategy || 'multi_asset'), ru),
          confirmLabel: ru ? 'Запустить сбор LP' : 'Raise LP Capital',
          buildPayload: (_maj, minor, bodyEl) => {
            const stratSel = bodyEl.querySelector<HTMLSelectElement>('#fo-lp-strategy');
            const p: Record<string, unknown> = {
              target_lp_amount: minor,
              strategy: (stratSel && stratSel.value) || String(m.strategy || 'multi_asset'),
            };
            if (foId > 0) p.fo_id = foId;
            return p;
          },
          onPreview: (payload) => previewCmd('modern:cmd:raise_fo_lp_capital', payload),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'modern:cmd:raise_fo_lp_capital', payload, {
              errorEl: ctx.errorEl,
              submitBtn: ctx.submitBtn,
            });
          },
          lang: state.lang,
        });
        if (!opened) {
          onApply('modern:cmd:raise_fo_lp_capital', {
            ...(foId > 0 ? { fo_id: foId } : {}),
            target_lp_amount: displayMajorToNativeMinor(5000000, ccy.displayPerLocalFx),
            strategy: String(m.strategy || 'multi_asset'),
          });
        }
      } else if (act === 'fo_allocate') {
        const foMarkets: readonly CapitalMarketOption[] = Array.isArray(m.markets) && m.markets.length
          ? m.markets
          : ((Array.isArray(state.fullMarkets) && state.fullMarkets.length
            ? state.fullMarkets
            : ((state.bundle && state.bundle.markets) || [])) as unknown as readonly CapitalMarketOption[]);
        const mktOpts = foMarkets
          .filter((mk) => Number(mk.entity_id || 0) > 0)
          .map((mk) => `<option value="${esc(String(mk.entity_id))}">${esc(`${mk.ticker || ''} ${mk.name || `#${mk.entity_id}`}`.trim())}</option>`)
          .join('');
        const extraHtml = `
          <div class="${TW.cardGrid2}">
            <label class="${TW.fieldLabel}" for="fo-alloc-market"><span>${esc(ru ? 'Рынок / Инструмент' : 'Target Market')}</span>
              <select id="fo-alloc-market" class="${TW.selectInput}">${mktOpts || `<option value="1">${esc(ru ? 'Индекс #1' : 'Market #1')}</option>`}</select>
            </label>
            <label class="${TW.fieldLabel}" for="fo-alloc-dir"><span>${esc(ru ? 'Операция' : 'Direction')}</span>
              <select id="fo-alloc-dir" class="${TW.selectInput}">
                <option value="buy">${esc(ru ? 'Купить (сумма)' : 'Buy (Amount)')}</option>
                <option value="sell">${esc(ru ? 'Продать (акции)' : 'Sell (Shares)')}</option>
              </select>
            </label>
          </div>`;
        const opened = openAmountPickerModal({
          id: 'dlg-fo-amount',
          title: ru ? 'Распределить капитал офиса' : 'Allocate Family Office Capital',
          ...ccyPickerOpts,
          defaultMajor: 250000,
          minMajor: 1,
          stepMajor: 50000,
          presets: [100000, 250000, 1000000, 5000000],
          extraFieldsHtml: extraHtml,
          confirmLabel: ru ? 'Выполнить аллокацию' : 'Execute Allocation',
          buildPayload: (maj, minor, bodyEl) => {
            const mSel = bodyEl.querySelector<HTMLSelectElement>('#fo-alloc-market');
            const dSel = bodyEl.querySelector<HTMLSelectElement>('#fo-alloc-dir');
            const market_id = Number((mSel && mSel.value) || 0);
            const dir = (dSel && dSel.value) || 'buy';
            const p: Record<string, unknown> = { market_id };
            if (foId > 0) p.fo_id = foId;
            if (dir === 'sell') p.sell_millis = Math.max(100, Math.round(maj * 1000));
            else p.buy_amount = minor;
            return p;
          },
          onPreview: (payload) => previewCmd('modern:cmd:fo_allocate', payload),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'modern:cmd:fo_allocate', payload, {
              errorEl: ctx.errorEl,
              submitBtn: ctx.submitBtn,
            });
          },
          lang: state.lang,
        });
        if (!opened) {
          const firstId = Number((foMarkets[0] && foMarkets[0].entity_id) || 1);
          onApply('modern:cmd:fo_allocate', {
            ...(foId > 0 ? { fo_id: foId } : {}),
            market_id: firstId,
            buy_amount: displayMajorToNativeMinor(250000, ccy.displayPerLocalFx),
          });
        }
      } else if (act === 'foundation_grant') {
        const grantFields = `
          <label class="${TW.fieldLabel}" for="fg-kind"><span>${esc(ru ? 'Направление гранта' : 'Grant Program')}</span>
            <select id="fg-kind" class="${TW.selectInput}">
              <option value="scholarship">${esc(ru ? 'Стипендии и образование' : 'Scholarships & Education')}</option>
              <option value="clinic">${esc(ru ? 'Медицина и клиники' : 'Healthcare & Clinics')}</option>
              <option value="civic">${esc(ru ? 'Общественная инфраструктура' : 'Civic Infrastructure')}</option>
            </select>
          </label>`;
        const opened = openAmountPickerModal({
          id: 'dlg-fo-amount',
          title: ru ? 'Направить грант фонда' : 'Direct Foundation Grant',
          ...ccyPickerOpts,
          defaultMajor: 50000,
          minMajor: 1000,
          stepMajor: 5000,
          presets: [10000, 50000, 250000, 1000000],
          extraFieldsHtml: grantFields,
          confirmLabel: ru ? 'Выдать грант' : 'Issue Grant',
          buildPayload: (_maj, minor, bodyEl) => {
            const kSel = bodyEl.querySelector<HTMLSelectElement>('#fg-kind');
            return { kind: (kSel && kSel.value) || 'scholarship', amount_local: minor };
          },
          onPreview: (payload) => previewCmd('direct_foundation_grant', payload),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'direct_foundation_grant', payload, {
              errorEl: ctx.errorEl,
              submitBtn: ctx.submitBtn,
            });
          },
          lang: state.lang,
        });
        if (!opened) {
          onApply('direct_foundation_grant', {
            kind: 'scholarship',
            amount_local: displayMajorToNativeMinor(50000, ccy.displayPerLocalFx),
          });
        }
      } else if (act === 'apply_sanctions_license') {
        const baseMsg = ru
          ? 'Подать официальный юридический запрос на лицензию для разморозки санкционных активов.'
          : 'Submit a formal legal petition for a sanctions unblocking license on frozen assets.';
        let previewRes: ActionPreviewLike | null = null;
        try {
          previewRes = await previewCmd('modern:cmd:apply_sanctions_license', {});
        } catch { /* ignore preview errors */ }
        const ok = await confirmDialog({
          title: ru ? 'Запросить лицензию на разморозку?' : 'Apply for Sanctions License?',
          message: formatPreviewConfirmMessage(previewRes, baseMsg, ru),
          confirmLabel: ru ? 'Подать запрос' : 'Apply License',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: false,
        });
        if (ok) onApply('modern:cmd:apply_sanctions_license', {});
      }
    });
  });
}
