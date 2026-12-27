/* Money & Wealth Workspace Group Renderer */

import { state, $ } from '../state.js';
import { formatMoney, esc } from '../format.js';
import { rpc } from '../rpc.js';
import { icon, humanizeEnum } from '../i18n_ui.js';
import {
  renderCashflowAndTaxView,
  renderBalanceAndLoansView,
} from '../render_money.js';
import { renderCapitalPanel } from '../render_capital.js';
import { renderPowerPanel } from '../render_power.js';
import {
  gatedActionButton,
  confirmDialog,
  openAmountPickerModal,
  submitModalCommand,
} from '../ui_kit.js';
import { buildAvailabilityMap, resolveCountryName } from './center_shared.js';
import { TW, btnClass, pillClass, cx } from '../tw_classes.js';
import { renderFullMarkets } from './markets_modals.js';
import { openHospitalityModal } from './world_modals.js';
import type { ActionPreviewLike, MoneyLike } from '../types/app.js';
import type {
  DomainViewsMap,
  MarketRowDTO,
  PanelApplyFn,
  PanelRecord,
  PanelViewData,
  PortfolioDTO,
  ProfileExtraOptions,
} from '../types/panels.js';

export function renderMoneyGroup(
  sub: string,
  pf: PortfolioDTO | PanelRecord | null | undefined,
  markets: readonly MarketRowDTO[] | null | undefined,
  views: DomainViewsMap,
  onSelectTrade: ((market: MarketRowDTO) => void) | null | undefined,
  onApply: PanelApplyFn,
  onOpenActions?: (() => void) | null,
  extraHandlers: ProfileExtraOptions = {},
): void {
  const ru = state.lang === 'ru';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  document.querySelectorAll<HTMLElement>('[data-money-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.moneySub === sub);
  });
  const mkWrap = $('money-markets-wrap');
  const plSub = $('money-planners-sub');
  const el = $('money-content');
  if (mkWrap) mkWrap.classList.toggle('hidden', sub !== 'markets');
  if (plSub) plSub.classList.toggle('hidden', sub !== 'planners');
  if (el) el.classList.toggle('hidden', sub === 'markets');

  if (sub === 'markets') {
    renderFullMarkets(pf, markets, views.markets_ext as PanelViewData | null | undefined, onSelectTrade, onApply);
    return;
  }
  if (!el) return;
  if (sub === 'cashflow') {
    renderCashflowAndTaxView(el, views.cashflow, views.tax, onApply);
    return;
  }
  if (sub === 'balance') {
    renderBalanceAndLoansView(el, views.balance, views.loans, onApply, onOpenActions);
    return;
  }
  if (sub === 'businesses') {
    const bizView = views.businesses as PanelViewData | null | undefined;
    const items = ((bizView && bizView.items) || []) as PanelRecord[];
    const bizMeta = ((bizView && bizView.meta) || {}) as PanelRecord;
    const availMap = buildAvailabilityMap();
    const spinEntry = availMap.get('spinout_deep_tech');
    const spinExplicitAvail = Boolean(spinEntry && (spinEntry.available === true || spinEntry.status === 'available' || spinEntry.status === 'ready'));
    const hasPatents = Number(bizMeta.granted_patents_count || bizMeta.patents_count || 0) > 0 || spinExplicitAvail;
    const spinoutBtnHTML = gatedActionButton({
      cmd: 'spinout_deep_tech',
      label: ru ? 'Техно-спин-офф' : 'Spinout Deep-Tech',
      availabilityMap: availMap,
      status: hasPatents ? '' : 'blocked',
      attrs: 'data-biz-global="spinout_deep_tech"',
    });
    if (!items.length) {
      el.innerHTML = `
        <div class="${TW.discoverCard}">
          <div class="${TW.discoverCardCopy}">
            <strong class="${TW.cardTitle}">${icon('briefcase', TW.ico)} ${esc(ru ? 'Собственный бизнес и заведения' : 'Businesses & Ventures')}</strong>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
              ? 'Основывайте компании, рестораны, магазины или технологические стартапы, нанимайте сотрудников и расширяйте сеть точек.'
              : 'Found companies, hospitality venues, retail stores, or tech startups, hire staff, and expand across locations.')}</div>
          </div>
          ${age >= 18
            ? `<div class="${TW.actionRow}">
                <button class="${btnClass({ variant: 'primary' })}" data-biz-start="1" type="button">${esc(ru ? 'Основать бизнес' : 'Found New Business')}</button>
                ${spinoutBtnHTML}
              </div>`
            : `<span class="${pillClass()}">${icon('lock', TW.icoXs)} 18+</span>`}
        </div>`;
      el.querySelectorAll('[data-biz-start]').forEach((btn) => btn.addEventListener('click', () => {
        if (extraHandlers && typeof extraHandlers.onOpenBusinessLaunch === 'function') {
          (extraHandlers.onOpenBusinessLaunch as () => void)();
          return;
        }
        const cityId = Number((((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord).city_id || 0);
        if (onApply) void onApply('start_business', { city_id: cityId, sector_id: 'tech', seed_capital: 2500000 });
      }));
      el.querySelectorAll<HTMLElement>('[data-biz-global]').forEach((btn) => btn.addEventListener('click', () => {
        if (onApply && btn.dataset.bizGlobal === 'spinout_deep_tech') void onApply('spinout_deep_tech', { seed_capital: 5000000 });
      }));
      return;
    }
    const taxRetainerActive = Boolean(bizMeta.tax_retainer_active);
    const hospCards = items.filter((b) => Boolean(b.is_hospitality) || Boolean(b.can_expand_venue)).map((b) => `
      <div class="card" id="hospitality-ops-panel">
        <div class="${TW.sectionHeaderRow}">
          <div>
            <strong class="${TW.cardTitle}">${esc(b.name)} · ${esc(b.archetype_text || humanizeEnum(b.archetype))}</strong>
            <div class="${cx(TW.muted, TW.smallNote)}">${b.is_hospitality ? `${esc(ru ? 'Кухня' : 'Cuisine')}: ${esc(b.origin_cuisine_iso3 && b.origin_cuisine_iso3 !== 'LOCAL' ? resolveCountryName(b.origin_cuisine_iso3) : (ru ? 'Местная' : 'Local'))} · ${esc(b.menu_tier_text || humanizeEnum(b.menu_tier || ''))} · ${esc(ru ? 'Репутация' : 'Rep')} ${Math.round(Number(b.reputation_score || 0))}` : ''}</div>
          </div>
          <div class="${TW.actionRow}">
            <span class="${pillClass()}">${Number(b.venue_count || 1)} ${esc(ru ? 'точек' : 'venues')}${b.is_hospitality ? ` · ${esc(ru ? 'Гигиена' : 'Hygiene')} ${Math.round(Number(b.hygiene_score || 0))}` : ''}</span>
            ${b.is_hospitality ? `<button class="${btnClass()}" data-open-hosp-modal="${esc(b.entity_id)}" type="button">${esc(ru ? 'Настроить кухню и сервис' : 'Configure Hospitality')}</button>` : ''}
            ${b.can_expand_venue ? `<button class="${btnClass({ variant: 'primary' })}" data-expand-venue="${esc(b.entity_id)}" type="button">${esc(ru ? 'Открыть новую точку' : 'Expand New Location')}</button>` : ''}
          </div>
        </div>
      </div>`).join('');
    el.innerHTML = `
      <div class="${TW.actionRow}">
        <button class="${btnClass({ variant: 'primary' })}" data-biz-start="1" type="button">${esc(ru ? 'Основать бизнес' : 'Found New Business')}</button>
        ${spinoutBtnHTML}
        <button class="${btnClass({ activeToggle: taxRetainerActive })}" data-biz-global="set_tax_retainer" type="button">${esc(taxRetainerActive ? (ru ? 'Налоговый консультант: вкл.' : 'Tax Retainer: On') : (ru ? 'Налоговый консультант' : 'Tax Retainer'))}</button>
        <button class="${btnClass()}" data-biz-global="offshore_transfer" type="button">${esc(ru ? 'Офшорный перевод' : 'Offshore Transfer')}</button>
      </div>
      <div class="${TW.dataTableWrap}"><table class="${TW.dataTable}"><thead><tr><th>${esc(ru ? 'Компания' : 'Business')}</th><th>${esc(ru ? 'Тип' : 'Type')}</th><th class="${TW.num}">${esc(ru ? 'Штат' : 'Staff')}</th><th class="${TW.num}">${esc(ru ? 'Точки' : 'Venues')}</th><th class="${TW.num}">${esc(ru ? 'Выручка / мес.' : 'Rev / mo')}</th><th class="${TW.num}">EBITDA</th><th class="${TW.num}">${esc(ru ? 'Доля' : 'Equity')}</th><th>${esc(ru ? 'Управление' : 'Actions')}</th></tr></thead><tbody>${items.map((b) => `
        <tr>
          <td class="${TW.bold}">${esc(b.name)}</td>
          <td>${esc(b.archetype_text || humanizeEnum(b.archetype))}${b.is_casino ? ` <span class="${pillClass({ tone: b.casino_suspended ? 'neg' : '' })}">${Math.round(Number(b.casino_compliance || 0))}/100</span>` : ''}</td>
          <td class="${TW.num}">${Number(b.headcount || 0)}</td>
          <td class="${TW.num}">${Number(b.venue_count || 1)}${b.is_hospitality && b.star_rating ? ` · ${esc(b.star_rating)} ${icon('star-filled', TW.icoXs)}` : ''}</td>
          <td class="${TW.num}">${esc(formatMoney(b.revenue as MoneyLike | null | undefined))}</td>
          <td class="${TW.num}">${esc(formatMoney(b.trailing_ebitda as MoneyLike | null | undefined))}</td>
          <td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(b.owner_equity as MoneyLike | null | undefined))}</td>
          <td>
            <div class="${TW.actionRow}">
              <button class="${btnClass()}" data-biz-cmd="manage" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Управлять' : 'Manage')}</button>
              <button class="${btnClass({ variant: 'danger' })}" data-biz-cmd="exit_business" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Exit')}</button>
            </div>
          </td>
        </tr>`).join('')}</tbody></table></div>${hospCards}`;
    el.querySelectorAll('[data-biz-start]').forEach((btn) => btn.addEventListener('click', () => {
      if (extraHandlers && typeof extraHandlers.onOpenBusinessLaunch === 'function') {
        (extraHandlers.onOpenBusinessLaunch as () => void)();
        return;
      }
      const cityId = Number((((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord).city_id || 0);
      if (onApply) void onApply('start_business', { city_id: cityId, sector_id: 'tech', seed_capital: 2500000 });
    }));
    if (onApply) {
      el.querySelectorAll<HTMLElement>('[data-biz-global]').forEach((btn) => btn.addEventListener('click', () => {
        const g = btn.dataset.bizGlobal;
        if (g === 'spinout_deep_tech') void onApply('spinout_deep_tech', { seed_capital: 5000000 });
        else if (g === 'set_tax_retainer') void onApply('set_tax_retainer', { enable: !taxRetainerActive });
        else if (g === 'offshore_transfer') {
          const dlg = openAmountPickerModal({
            id: 'dlg-offshore-transfer',
            title: ru ? 'Офшорный перевод' : 'Offshore Transfer',
            subtitle: ru ? 'Выберите направление, юрисдикцию и сумму перевода.' : 'Choose transfer direction, jurisdiction, and amount.',
            currency: 'USD',
            defaultMajor: 25000,
            minMajor: 1000,
            stepMajor: 1000,
            presets: [10000, 25000, 100000, 500000],
            extraFieldsHtml: `
              <div class="${TW.cardGrid2}">
                <label class="${TW.fieldLabel}" for="offshore-dir-sel"><span>${esc(ru ? 'Направление' : 'Direction')}</span>
                  <select id="offshore-dir-sel" class="${TW.selectInput}">
                    <option value="deposit">${esc(ru ? 'Внести в офшор' : 'Deposit Offshore')}</option>
                    <option value="withdraw">${esc(ru ? 'Вывести обратно' : 'Withdraw Back')}</option>
                  </select>
                </label>
                <label class="${TW.fieldLabel}" for="offshore-jur-sel"><span>${esc(ru ? 'Юрисдикция' : 'Jurisdiction')}</span>
                  <select id="offshore-jur-sel" class="${TW.selectInput}">
                    <option value="CHE">${esc(resolveCountryName('CHE'))}</option>
                    <option value="SGP">${esc(resolveCountryName('SGP'))}</option>
                    <option value="LUX">${esc(resolveCountryName('LUX'))}</option>
                    <option value="CYM">${esc(resolveCountryName('CYM'))}</option>
                    <option value="ARE">${esc(resolveCountryName('ARE'))}</option>
                  </select>
                </label>
              </div>`,
            confirmLabel: ru ? 'Выполнить перевод' : 'Execute Transfer',
            buildPayload: (_major, minor, bodyEl) => {
              const dirSel = bodyEl.querySelector<HTMLSelectElement>('#offshore-dir-sel');
              const jurSel = bodyEl.querySelector<HTMLSelectElement>('#offshore-jur-sel');
              return {
                direction: (dirSel && dirSel.value) || 'deposit',
                amount_usd: minor,
                jurisdiction: (jurSel && jurSel.value) || 'CHE',
              };
            },
            onPreview: (payload) => rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: 'offshore_transfer', payload }),
            onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'offshore_transfer', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
            lang: state.lang,
          });
          if (!dlg) void onApply('offshore_transfer', { direction: 'deposit', amount_usd: 2500000, jurisdiction: 'CHE' });
        }
      }));
      el.querySelectorAll<HTMLElement>('[data-biz-cmd]').forEach((btn) => btn.addEventListener('click', async () => {
        const cmd = btn.dataset.bizCmd;
        const bid = Number(btn.dataset.bizId);
        const biz = items.find((x) => Number(x.entity_id) === bid) || null;
        if (cmd === 'manage' || cmd === 'set_business_levers' || cmd === 'inject_business_capital') {
          if (extraHandlers && typeof extraHandlers.onOpenBusinessLevers === 'function' && biz) {
            (extraHandlers.onOpenBusinessLevers as (b: PanelRecord, tab: string) => void)(biz, cmd === 'inject_business_capital' ? 'capital' : 'ops');
            return;
          }
          void onApply('set_business_levers', {
            business_id: bid,
            headcount: Number((biz && biz.headcount) || 1) + 1,
            pricing_lever: Number((biz && biz.pricing_lever) ?? 0),
            marketing_lever: Number((biz && biz.marketing_lever) ?? 0.1),
            reinvest_lever: Number((biz && biz.reinvest_lever) ?? 0.2),
            has_gm: Boolean(biz && biz.has_gm),
          });
        } else if (cmd === 'exit_business') {
          const ok = await confirmDialog({
            title: ru ? 'Продать или закрыть бизнес?' : 'Exit Business?',
            message: ru ? 'Компания будет продана или ликвидирована, а ваша доля переведена в ликвидные средства.' : 'This venture will be exited and your owner equity settled to cash.',
            confirmLabel: ru ? 'Продать бизнес' : 'Exit Business',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (ok) void onApply(cmd, { business_id: bid });
        }
      }));
      el.querySelectorAll<HTMLElement>('[data-open-hosp-modal]').forEach((btn) => btn.addEventListener('click', () => {
        const bid = Number(btn.dataset.openHospModal);
        const biz = items.find((x) => Number(x.entity_id) === bid);
        if (biz) openHospitalityModal(biz, onApply);
      }));
      el.querySelectorAll<HTMLElement>('[data-expand-venue]').forEach((btn) => btn.addEventListener('click', () => {
        void onApply('expand_venue_location', { business_id: Number(btn.dataset.expandVenue) });
      }));
    }
    return;
  }
  if (sub === 'items') {
    renderPowerPanel(el, 'items', views.items, onApply, { garage: views.garage });
    return;
  }
  if (sub === 'fo' || sub === 'ledger') {
    renderCapitalPanel(el, sub, views[sub], onApply);
    return;
  }
  if (sub === 'planners') {
    // Retired standalone planners subtab — show Cashflow / FIRE calculator view cleanly
    renderCashflowAndTaxView(el, views.cashflow, views.tax, onApply);
  }
}
