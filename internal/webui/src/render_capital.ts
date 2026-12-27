/* Capital & State Panel: Family Office, Geopolitics & Sanctions, Remittances, SFC Audit Ledger (100% EN/RU + Progressive Disclosure) */

import { $, state } from './state.js';
import { esc, formatMoney, renderSkeleton } from './format.js';
import { icon, humanizeEnum, infoTip, localizeCountryISO } from './i18n_ui.js';
import { rpc } from './rpc.js';
import { confirmDialog, emptyState, openAmountPickerModal, submitModalCommand } from './ui_kit.js';
import { TW, btnClass, pillClass, cx } from './tw_classes.js';
import type { ActionPreviewLike } from './types/app.js';
import type {
  ApplyCommandCallback,
  CapitalItem,
  CapitalMeta,
  CapitalPanelData,
  HUDOverviewInput,
  RendererMoneyLike,
} from './types/renderers.js';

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
  const cashLocal = ov.cash_local as RendererMoneyLike | undefined;
  const localCcy = String((cashLocal && cashLocal.currency) || ov.currency || 'USD').toUpperCase();

  if (sub === 'fo') {
    const active = Boolean(m.active);
    const tierLabel = m.tier_label || (active ? (m.tier || (ru ? 'Семейный офис' : 'Single Family Office')) : (ru ? 'Не учреждён' : 'Not Established'));
    const stratLabel = m.strategy_label || m.strategy || '—';
    const canUpgrade = Boolean(m.can_upgrade_mfo);

    if (!active) {
      wrap.innerHTML = emptyState({
        iconId: 'i-landmark',
        title: ru ? 'Семейный офис · управление частным капиталом' : 'Family Office · Private Wealth Management',
        description: ru
          ? 'Учреждение семейного офиса открывается совершеннолетним инвесторам с крупным ликвидным капиталом. Мультисемейный офис позволяет привлекать внешний капитал по модели 2/20.'
          : 'Single Family Offices unlock for adult wealth-builders with major liquid capital. Multi-Family Offices unlock external LP mandates under a 2/20 fee structure.',
        actionHtml: age >= 18
          ? `<button class="${btnClass({ variant: 'primary' })}" data-cap-act="establish_fo" type="button">${esc(ru ? 'Учредить семейный офис' : 'Establish Family Office')}</button>`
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
        <div class="${TW.kpiStrip}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Активы под управлением' : 'Total AUM')}</div><div class="${cx(TW.kpiVal, TW.pos)}">${esc(formatMoney(m.aum))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Собственный капитал' : 'GP Capital')}</div><div class="${TW.kpiVal}">${esc(formatMoney(m.gp_capital))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Внешний капитал' : 'External LP')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${esc(formatMoney(m.lp_capital))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Макс. отметка' : 'High Water Mark')}</div><div class="${TW.kpiVal}">${esc(formatMoney(m.hwm))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Начисленная премия' : 'Accrued Carry')}</div><div class="${cx(TW.kpiVal, TW.pos)}">${esc(formatMoney(m.accrued_carry))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Расходы / мес.' : 'Monthly OpEx')}</div><div class="${cx(TW.kpiVal, TW.neg)}">${esc(formatMoney(m.monthly_opex))}</div></div>
        </div>
        <div class="${TW.modalBtnRow}">
          <button class="${btnClass()}" data-cap-act="fund_fo" type="button">${esc(ru ? 'Пополнить капитал…' : 'Contribute Capital…')}</button>
          ${canUpgrade ? `<button class="${btnClass({ variant: 'primary' })}" data-cap-act="raise_lp" type="button">${esc(ru ? 'Привлечь внешний капитал LP…' : 'Raise External LP Capital…')}</button>` : ''}
          <button class="${btnClass()}" data-cap-act="withdraw_fo" type="button">${esc(ru ? 'Вывести капитал…' : 'Withdraw Capital…')}</button>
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
      <div class="${TW.kpiStrip}">
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Активные коридоры' : 'Active Corridors')}</div><div class="${TW.kpiVal}">${esc(String(m.edges_count ?? edges.length))}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Личная уязвимость' : 'Personal Exposure')}</div><div class="${cx(TW.kpiValText, hasFrozen ? TW.neg : TW.pos)}">${esc(hasFrozen ? (ru ? 'Активы затронуты' : 'Assets Affected') : (ru ? 'Без ограничений' : 'Unaffected'))}</div></div>
        ${hasFrozen ? `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Офшорный блок' : 'Frozen Offshore')}</div><div class="${cx(TW.kpiVal, TW.warn)}">${esc(formatMoney(m.frozen_offshore))}</div></div>` : ''}
        ${hasFrozen ? `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Эскроу всего' : 'Escrow Total')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${esc(formatMoney(m.escrow_total))}</div></div>` : ''}
      </div>
      <div class="${TW.dataTableWrap}">
        <table class="${TW.dataTable}">
          <thead><tr><th>${esc(ru ? 'Коридор' : 'Corridor')}</th><th>${esc(ru ? 'Режим / Отношения' : 'Regime / Relation')}</th><th class="${TW.num}">${esc(ru ? 'Индекс' : 'Strength')}</th></tr></thead>
          <tbody>${edgeRows || `<tr><td colspan="3" class="${TW.muted}">${esc(ru ? 'Нет активных геополитических ограничений, влияющих на ваши активы.' : 'No active bilateral geopolitical alerts affecting your holdings.')}</td></tr>`}</tbody>
        </table>
      </div>
      ${escrows.length ? `
        <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Замороженные счета по валютам' : 'Frozen Escrow by Currency')}</div>
        <div class="${TW.dataTableWrap}">
          <table class="${TW.dataTable}">
            <thead><tr><th>${esc(ru ? 'Валюта' : 'Currency')}</th><th class="${TW.num}">${esc(ru ? 'Сумма' : 'Escrow Balance')}</th></tr></thead>
            <tbody>${escrowRows}</tbody>
          </table>
        </div>` : ''}`;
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
      const rows = items.map((r) => `
        <tr>
          <td class="${TW.bold}">${esc(r.name)}</td>
          <td>${esc(r.relation_label || humanizeEnum(r.relation))}</td>
          <td>${esc(localizeCountryISO(r.country_iso3, r.country_iso3, state.lang))}</td>
          <td class="${TW.num}">${esc(String(r.fee_bps ?? 0))} ${esc(ru ? 'б.п.' : 'bps')}</td>
          <td class="${TW.num}">${esc(formatMoney(r.active_monthly))}</td>
          <td><span class="${pillClass({ tone: r.blocked ? 'crit' : 'pos' })}">${esc(r.blocked ? (ru ? 'Заблокировано' : 'Blocked') : (r.sponsorship_label || r.sponsorship || (ru ? 'Открыт' : 'Open')))}</span></td>
          <td>
            ${!r.blocked && age >= 18 ? `<div class="${TW.actionRow}">
              <button class="${btnClass()}" data-remit-send="${esc(r.entity_id)}" data-remit-name="${esc(r.name || '')}" type="button">${esc(ru ? 'Перевод…' : 'Wire…')}</button>
              <button class="${btnClass()}" data-remit-monthly="${esc(r.entity_id)}" data-remit-name="${esc(r.name || '')}" type="button">${esc(ru ? 'Регулярный…' : 'Monthly…')}</button>
              <button class="${btnClass()}" data-remit-cancel="${esc(r.entity_id)}" type="button">${esc(ru ? 'Стоп перевод' : 'Cancel Monthly')}</button>
              <button class="${btnClass()}" data-remit-sponsor="${esc(r.entity_id)}" type="button">${esc(ru ? 'Спонсор визы' : 'Sponsor Visa')}</button>
            </div>` : '—'}
          </td>
        </tr>`).join('');
      wrap.innerHTML = `
        <div class="${TW.kpiStrip}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Близкие за рубежом' : 'Kin Abroad')}</div><div class="${TW.kpiVal}">${esc(String(m.abroad_count ?? m.recipients_count ?? items.length))}</div></div>
        </div>
        <div class="${TW.dataTableWrap}">
          <table class="${TW.dataTable}">
            <thead><tr><th>${esc(ru ? 'Получатель' : 'Recipient')}</th><th>${esc(ru ? 'Связь' : 'Relation')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="${TW.num}">${esc(ru ? 'Комиссия' : 'Fee')}</th><th class="${TW.num}">${esc(ru ? 'В месяц' : 'Monthly Wire')}</th><th>${esc(ru ? 'Статус / Виза' : 'Status / Visa')}</th><th>${esc(ru ? 'Действия' : 'Actions')}</th></tr></thead>
            <tbody>${rows}</tbody>
          </table>
        </div>`;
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
      <div class="${TW.kpiStrip}">
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Сходимость баланса' : 'Conservation')} ${infoTip('tip.sfc')}</div><div class="${cx(TW.kpiValText, conserved ? TW.pos : TW.neg)}">${esc(conserved ? (ru ? 'Сбалансировано · 0.00' : 'Balanced · 0.00') : (ru ? 'Расхождение' : 'Drift Alert'))}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Чистый капитал' : 'Net Worth')}</div><div class="${cx(TW.kpiVal, TW.pos)}">${esc(formatMoney(m.net_worth_reserve))}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Портфель акций' : 'Equity Portfolio')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${esc(formatMoney(m.equity_reserve))}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Общий долг' : 'Total Debt')}</div><div class="${cx(TW.kpiVal, TW.warn)}">${esc(formatMoney(m.total_debt_reserve))}</div></div>
      </div>
      <div class="${TW.dataTableWrap}">
        <table class="${TW.dataTable}">
          <thead><tr><th>${esc(ru ? 'Валюта / Актив' : 'Resource / Currency')}</th><th class="${TW.num}">${esc(ru ? 'Баланс персонажа' : 'Actor Balance')}</th><th class="${TW.num}">${esc(ru ? 'Курс к резервной' : 'FX per Reserve')}</th></tr></thead>
          <tbody>${rows || `<tr><td colspan="3" class="${TW.muted}">${esc(ru ? 'Активных валютных счетов пока нет.' : 'No active ledger balances.')}</td></tr>`}</tbody>
        </table>
      </div>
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
        currency: localCcy,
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
        onApply('modern:cmd:send_remittance_one_off', { recipient_id: recipientId, amount: 50000 });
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
        currency: localCcy,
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
        onApply('modern:cmd:set_remittance', { recipient_id: recipientId, monthly_amount: 30000 });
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
      const ok = await confirmDialog({
        title: ru ? 'Спонсировать семейную визу?' : 'Sponsor Relative Visa?',
        message: ru ? 'Вы примете финансовые обязательства по оформлению визы и переезду родственника.' : 'You will commit upfront legal fees and financial sponsorship obligations for this relative.',
        confirmLabel: ru ? 'Спонсировать визу' : 'Sponsor Visa',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: false,
      });
      if (ok) onApply('modern:cmd:sponsor_relative_visa', { relative_id: Number(btn.dataset.remitSponsor) });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-cap-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!state.bundle || !state.bundle.overview || !onApply) return;
      const act = btn.dataset.capAct;
      if (act === 'establish_fo') {
        onApply('modern:cmd:establish_family_office', {});
      } else if (act === 'fund_fo' || act === 'withdraw_fo') {
        const isWithdraw = act === 'withdraw_fo';
        const opened = openAmountPickerModal({
          id: 'dlg-fo-amount',
          title: isWithdraw
            ? (ru ? 'Вывод капитала из семейного офиса' : 'Withdraw Family Office Capital')
            : (ru ? 'Пополнение семейного офиса' : 'Contribute to Family Office'),
          currency: localCcy,
          defaultMajor: isWithdraw ? 500000 : 1000000,
          minMajor: 10000,
          stepMajor: 50000,
          presets: [100000, 500000, 1000000, 5000000],
          confirmLabel: isWithdraw ? (ru ? 'Вывести капитал' : 'Withdraw') : (ru ? 'Пополнить' : 'Contribute'),
          buildPayload: (_maj, minor) => (isWithdraw ? { amount: minor, withdraw: true } : { amount: minor }),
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
          onApply('modern:cmd:fund_family_office', isWithdraw ? { amount: 50000000, withdraw: true } : { amount: 100000000 });
        }
      } else if (act === 'raise_lp') {
        const opened = openAmountPickerModal({
          id: 'dlg-fo-amount',
          title: ru ? 'Привлечь внешний капитал LP' : 'Raise External LP Capital',
          currency: localCcy,
          defaultMajor: 5000000,
          minMajor: 250000,
          stepMajor: 250000,
          presets: [1000000, 5000000, 10000000, 25000000],
          confirmLabel: ru ? 'Запустить сбор LP' : 'Raise LP Capital',
          buildPayload: (_maj, minor) => ({ target_lp_amount: minor }),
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
          onApply('modern:cmd:raise_fo_lp_capital', { target_lp_amount: 500000000 });
        }
      }
    });
  });
}
