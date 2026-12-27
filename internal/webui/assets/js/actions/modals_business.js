/* Main Menu, Save/Load, Packs, Vitals, Identity & Business Launch/Levers Modals */

import {
  state,
  $,
  showToast,
  markTabsDirty,
} from '../state.js';
import { formatRPCError, setButtonLoading, esc } from '../format.js';
import { rpc } from '../rpc.js';
import { t, humanizeEnum, localizeCountryISO } from '../i18n_ui.js';
import { renderVitalsModal } from '../render_hud.js';
import { renderMainMenu, renderSaveLoadModal } from '../render_panels.js';
import { renderPackManagerCard } from '../render_launch.js';
import { renderProfileIdentityView } from '../render_profile.js';
import { ensureModalDialog, submitModalCommand, setModalError, renderPreviewSummaryHTML, confirmDialog } from '../ui_kit.js';
import { stopAutoPlay } from './visibility_playback.js';
import { renderAll, openActionInHub } from './hub_render.js';
import { safeRPC, refreshBundle, hydrateMoneySub, saveAspirationProfile, exportPrintableLifeAlbum } from './hydration.js';
import { applyCommand, loadTimeline, forkActive, switchCenterTab, startChallenge } from './commands.js';
import { togglePackID, exportActiveReplay, launchModalHandlers } from './launch_packs.js';

// Editorial Main Menu Overlay (UP-05 / PT-01 / SA-50 zero-flicker reveal)
export async function openMainMenu() {
  stopAutoPlay(false);
  const el = $('main-menu-overlay');
  if (!el) return;
  state.mainMenuOpen = true;
  // SA-43: Never allow top-layer <dialog> interrupts or death modals to trap clicks over Main Menu
  const intrDlg = $('dlg-interrupt');
  if (intrDlg && intrDlg.open) intrDlg.close();
  const deathDlg = $('dlg-death');
  if (deathDlg && deathDlg.open) deathDlg.close();
  const menuOpts = (wk, hof) => ({
    weekly: wk,
    hof: Array.isArray(hof) ? hof : ((hof && (hof.items || hof.lives)) || []),
    onStartWeekly: async () => {
      closeMainMenu();
      await startChallenge('');
    },
    onLoadTimeline: async (id) => {
      closeMainMenu();
      await loadTimeline(id);
    },
  });
  try {
    const [res, wk, hof] = await Promise.all([
      safeRPC('timeline.list', {}),
      safeRPC('challenge.weekly', {}),
      safeRPC('query.hall_of_fame', { limit: 3 }),
    ]);
    if (wk) state.weeklySummary = wk;
    const tls = (res && Array.isArray(res.timelines)) ? res.timelines : ((state.bundle && state.bundle.timelines) || []);
    renderMainMenu(tls, state.bundle, menuOpts(wk, hof));
  } catch {
    renderMainMenu((state.bundle && state.bundle.timelines) || [], state.bundle, menuOpts(state.weeklySummary, []));
  }
  if (state.mainMenuOpen) {
    el.classList.remove('hidden');
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.removeAttribute('data-boot-menu');
    }
  }
}

export function closeMainMenu() {
  const el = $('main-menu-overlay');
  state.mainMenuOpen = false;
  state.mainMenuDismissed = true;
  if (el) el.classList.add('hidden');
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.removeAttribute('data-boot-menu');
  }
}

// Dedicated Mod & Locale Pack Manager Modal (relocated out of #dlg-launch per PT-02)
export async function openPacksModal() {
  stopAutoPlay(false);
  const dlg = $('dlg-packs');
  if (dlg && !dlg.open) dlg.showModal();
  try {
    const packs = await rpc('packs.list', {});
    state.packsInfo = packs;
    renderPackManagerCard(packs, launchModalHandlers());
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

let cachedSaveLoadTimelines = [];
let cachedSaveLoadActiveId = '';

export function rerenderSaveLoadModal() {
  const dlg = $('dlg-save-load');
  const ru = state.lang === 'ru';
  renderSaveLoadModal(cachedSaveLoadTimelines, cachedSaveLoadActiveId || state.timelineId, {
    onLoad: async (id) => {
      if (dlg && dlg.open) dlg.close();
      await loadTimeline(id);
    },
    onFork: async () => {
      if (dlg && dlg.open) dlg.close();
      await forkActive('');
    },
    onRename: async (id) => {
      const target = cachedSaveLoadTimelines.find((x) => x && x.id === id) || {};
      const curName = String(target.name || target.actor_name || '').trim();
      const rDlg = ensureModalDialog('dlg-rename-timeline', ru ? 'Переименовать сохранение' : 'Rename Timeline', { sizeClass: 'modal-narrow' });
      const rBody = $('dlg-rename-timeline-body');
      const rFoot = $('dlg-rename-timeline-foot');
      if (!rDlg || !rBody) return;
      rBody.innerHTML = `
        <div id="rename-tl-error" class="modal-inline-error hidden" role="alert"></div>
        <label class="field-label" for="rename-tl-input"><span>${esc(ru ? 'Новое название' : 'New Timeline Name')}</span>
          <input id="rename-tl-input" class="text-input" type="text" maxlength="64" value="${esc(curName)}" placeholder="${esc(ru ? 'Введите название…' : 'Enter timeline name…')}">
        </label>`;
      const footHTML = `
        <button class="cmd-btn" data-close="dlg-rename-timeline" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-rename-tl-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить' : 'Rename')}</button>`;
      if (rFoot) {
        rFoot.classList.remove('hidden');
        rFoot.innerHTML = footHTML;
      } else {
        rBody.innerHTML += `<div class="modal-btn-row modal-footer-inline divider-top">${footHTML}</div>`;
      }
      const fScope = rFoot || rBody;
      fScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => { if (rDlg.open) rDlg.close(); }));
      const saveBtn = fScope.querySelector('#btn-rename-tl-save');
      const errEl = rBody.querySelector('#rename-tl-error');
      if (saveBtn) {
        saveBtn.addEventListener('click', async () => {
          const nextName = ((rBody.querySelector('#rename-tl-input') || {}).value || '').trim();
          if (!nextName) {
            setModalError(errEl, ru ? 'Введите непустое название.' : 'Please enter a non-empty name.');
            return;
          }
          setButtonLoading(saveBtn, true);
          try {
            await rpc('timeline.rename', { timeline_id: id, name: nextName });
            if (rDlg.open) rDlg.close();
            const listRes = await safeRPC('timeline.list', {});
            if (listRes && Array.isArray(listRes.timelines)) {
              cachedSaveLoadTimelines = listRes.timelines;
              cachedSaveLoadActiveId = listRes.active_timeline_id || state.timelineId;
            }
            rerenderSaveLoadModal();
            if (id === state.timelineId) await refreshBundle();
          } catch (e) {
            setModalError(errEl, formatRPCError(e, state.lang));
          } finally {
            setButtonLoading(saveBtn, false);
          }
        });
      }
      if (!rDlg.open && typeof rDlg.showModal === 'function') rDlg.showModal();
    },
    onDelete: async (id) => {
      const target = cachedSaveLoadTimelines.find((x) => x && x.id === id) || {};
      const label = String(target.actor_name || target.name || id).trim();
      const ok = await confirmDialog({
        title: ru ? 'Удалить сохранение?' : 'Delete Saved Timeline?',
        message: ru
          ? `Сохранение «${label}» будет безвозвратно удалено из локальной базы.`
          : `Saved timeline "${label}" will be permanently deleted from local storage.`,
        confirmLabel: ru ? 'Удалить' : 'Delete Save',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (!ok) return;
      try {
        await rpc('timeline.delete', { timeline_id: id });
        const listRes = await safeRPC('timeline.list', {});
        if (listRes && Array.isArray(listRes.timelines)) {
          cachedSaveLoadTimelines = listRes.timelines;
          cachedSaveLoadActiveId = listRes.active_timeline_id || state.timelineId;
        } else {
          cachedSaveLoadTimelines = cachedSaveLoadTimelines.filter((x) => x && x.id !== id);
        }
        rerenderSaveLoadModal();
      } catch (e) {
        showToast(formatRPCError(e, state.lang), true);
      }
    },
  });
}

// Save / Load Manager Modal [F9] (UP-59 / UP-60 / PT-37)
export async function openSaveLoadModal() {
  stopAutoPlay(false);
  const dlg = $('dlg-save-load');
  if (dlg && !dlg.open) dlg.showModal();
  const res = await safeRPC('timeline.list', {});
  cachedSaveLoadTimelines = (res && Array.isArray(res.timelines)) ? res.timelines : ((state.bundle && state.bundle.timelines) || []);
  cachedSaveLoadActiveId = (res && res.active_timeline_id) || state.timelineId;
  rerenderSaveLoadModal();
}

// 5-Tab Vitals & Wellbeing Inspector Modal [W] (UP-06 / UP-31)
export function openVitalsModal(tabKey = 'overview') {
  state.vitalsTab = tabKey || 'overview';
  const b = state.bundle || {};
  renderVitalsModal(b.vital_status || {}, b.overview || {}, applyCommand);
  const dlg = $('dlg-vitals');
  if (dlg && !dlg.open) dlg.showModal();
}

// Dedicated Identity & Transition Modal (UP-71)
export function openIdentityModal() {
  stopAutoPlay(false);
  const ov = (state.bundle && state.bundle.overview) || {};
  const nickInp = $('id-nickname-input');
  if (nickInp) nickInp.value = ov.custom_nickname || '';
  const dlg = $('dlg-identity');
  if (dlg && !dlg.open) dlg.showModal();
}

// Business Launch Modal (P0-1 / SA-34 / V32-UI-06)
export async function refreshBusinessLaunchPreview() {
  const prevEl = $('biz-launch-preview');
  if (!prevEl) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const cityId = Number(ov.city_id || 0);
  const sector = ($('biz-launch-sector') && $('biz-launch-sector').value) || 'tech';
  const capLocal = Math.max(100, Number(($('biz-launch-capital') && $('biz-launch-capital').value) || 25000));
  const hireGM = Boolean($('biz-launch-gm') && $('biz-launch-gm').checked);
  prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Расчёт эффекта и шансов…' : 'Calculating preview & odds…')}</span>`;
  try {
    const res = await rpc('sim.preview', {
      lang: state.lang,
      type: 'start_business',
      payload: {
        city_id: cityId,
        sector_id: sector,
        seed_capital: Math.round(capLocal * 100),
        hire_manager: hireGM,
      },
    });
    prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
  } catch {
    prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
  }
}

export function openBusinessLaunchModal() {
  stopAutoPlay(false);
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const localCcy = String((ov.cash_local && ov.cash_local.currency) || ov.currency || 'USD').toUpperCase();
  if ($('lbl-biz-launch-capital')) {
    $('lbl-biz-launch-capital').textContent = ru ? `Стартовый капитал (${localCcy})` : `Seed Capital (${localCcy})`;
  }
  setModalError($('biz-launch-error'), '');
  const dlg = $('dlg-business-launch');
  if (dlg && !dlg.open) dlg.showModal();
  refreshBusinessLaunchPreview();
}

export async function submitBusinessLaunchForm() {
  const ov = (state.bundle && state.bundle.overview) || {};
  const cityId = Number(ov.city_id || 0);
  const sector = ($('biz-launch-sector') && $('biz-launch-sector').value) || 'tech';
  const capLocal = Math.max(100, Number(($('biz-launch-capital') && $('biz-launch-capital').value) || 25000));
  const hireGM = Boolean($('biz-launch-gm') && $('biz-launch-gm').checked);
  await submitModalCommand(
    $('dlg-business-launch'),
    () => applyCommand('start_business', {
      city_id: cityId,
      sector_id: sector,
      seed_capital: Math.round(capLocal * 100),
      hire_manager: hireGM,
    }),
    'start_business',
    {},
    {
      errorEl: $('biz-launch-error'),
      submitBtn: $('btn-biz-launch-submit'),
      closeOnSuccess: true,
    },
  );
}

// Unified Tabbed Business Management Modal (P0-2 / V32-UI-20)
let activeLeversBusiness = null;
let activeLeversTab = 'ops';

export function switchBusinessLeversTab(tabKey = 'ops') {
  activeLeversTab = ['ops', 'capital', 'growth', 'exit'].includes(tabKey) ? tabKey : 'ops';
  document.querySelectorAll('[data-biz-tab]').forEach((b) => {
    const on = b.dataset.bizTab === activeLeversTab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });
  ['ops', 'capital', 'growth', 'exit'].forEach((k) => {
    const pane = $(`biz-pane-${k}`);
    if (pane) pane.classList.toggle('hidden', k !== activeLeversTab);
  });
  const applyBtn = $('btn-biz-levers-apply');
  if (applyBtn) applyBtn.classList.toggle('hidden', activeLeversTab !== 'ops');
  if (activeLeversTab === 'ops') refreshBusinessOpsPreview();
  if (activeLeversTab === 'capital') refreshBusinessCapitalPreview();
}

export async function refreshBusinessOpsPreview() {
  const prevEl = $('biz-ops-preview');
  if (!prevEl || !activeLeversBusiness) return;
  const ru = state.lang === 'ru';
  const payload = {
    business_id: Number(activeLeversBusiness.entity_id),
    headcount: Math.max(0, Number(($('biz-lev-hc') && $('biz-lev-hc').value) || activeLeversBusiness.headcount || 0)),
    pricing_lever: Number(($('biz-lev-pricing') && $('biz-lev-pricing').value) ?? activeLeversBusiness.pricing_lever ?? 0),
    marketing_lever: Number(($('biz-lev-marketing') && $('biz-lev-marketing').value) ?? activeLeversBusiness.marketing_lever ?? 0.1),
    reinvest_lever: Number(($('biz-lev-reinvest') && $('biz-lev-reinvest').value) ?? activeLeversBusiness.reinvest_lever ?? 0.2),
    has_gm: Boolean($('biz-lev-gm') && $('biz-lev-gm').checked),
  };
  prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</span>`;
  try {
    const res = await rpc('sim.preview', { lang: state.lang, type: 'set_business_levers', payload });
    prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
  } catch {
    prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
  }
}

export async function refreshBusinessCapitalPreview() {
  const prevEl = $('biz-capital-preview');
  if (!prevEl || !activeLeversBusiness) return;
  const ru = state.lang === 'ru';
  const amtMajor = Math.max(100, Number(($('biz-inject-amount') && $('biz-inject-amount').value) || 10000));
  prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</span>`;
  try {
    const res = await rpc('sim.preview', {
      lang: state.lang,
      type: 'inject_business_capital',
      payload: { business_id: Number(activeLeversBusiness.entity_id), amount: Math.round(amtMajor * 100) },
    });
    prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
  } catch {
    prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
  }
}

function renderBusinessLeversSubTabs(biz, bizCcy) {
  const ru = state.lang === 'ru';
  const bid = Number(biz.entity_id);
  const dlg = $('dlg-business-levers');
  const errEl = $('biz-levers-error');

  // Inject presets
  const presetsWrap = $('biz-inject-presets');
  if (presetsWrap) {
    presetsWrap.innerHTML = [5000, 25000, 100000, 500000].map((v) => (
      `<button class="cmd-btn" type="button" data-biz-inj-preset="${v}">${esc(v.toLocaleString('en-US'))} ${esc(bizCcy)}</button>`
    )).join('');
    presetsWrap.querySelectorAll('[data-biz-inj-preset]').forEach((b) => {
      b.addEventListener('click', () => {
        if ($('biz-inject-amount')) $('biz-inject-amount').value = String(b.dataset.bizInjPreset);
        refreshBusinessCapitalPreview();
      });
    });
  }

  // Tab 2: Debt & Equity Financing
  const debtSec = $('biz-debt-section');
  if (debtSec) {
    debtSec.innerHTML = `
      <div class="section-title">${esc(ru ? 'Корпоративный долг и раунд финансирования' : 'Corporate Debt & Equity Round')}</div>
      <label class="field-label" for="biz-debt-amount">
        <span>${esc(ru ? `Сумма кредита (${bizCcy})` : `Debt Facility Amount (${bizCcy})`)}</span>
        <input id="biz-debt-amount" class="text-input num" type="number" min="1000" step="5000" value="50000">
      </label>
      <div id="biz-debt-preview" class="preview-box muted small-note">${esc(ru ? 'Укажите сумму для расчёта условий.' : 'Enter an amount to preview terms.')}</div>
      <div class="action-row">
        <button id="btn-biz-take-debt" class="cmd-btn" type="button">${esc(ru ? `Взять кредит (${bizCcy})` : `Take Debt (${bizCcy})`)}</button>
        <button id="btn-biz-raise-round" class="cmd-btn" type="button">${esc(ru ? 'Привлечь раунд инвестиций' : 'Raise Equity Round')}</button>
      </div>`;
    const debtInp = debtSec.querySelector('#biz-debt-amount');
    const debtPrev = debtSec.querySelector('#biz-debt-preview');
    const refreshDebtPrev = async () => {
      if (!debtPrev) return;
      const amt = Math.max(1000, Number((debtInp && debtInp.value) || 50000));
      try {
        const res = await rpc('sim.preview', { lang: state.lang, type: 'take_business_debt', payload: { business_id: bid, amount: Math.round(amt * 100) } });
        debtPrev.innerHTML = renderPreviewSummaryHTML(res, state.lang);
      } catch {
        debtPrev.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
      }
    };
    if (debtInp) debtInp.addEventListener('input', refreshDebtPrev);
    const takeBtn = debtSec.querySelector('#btn-biz-take-debt');
    if (takeBtn) {
      takeBtn.addEventListener('click', () => {
        const amt = Math.max(1000, Number((debtInp && debtInp.value) || 50000));
        submitModalCommand(dlg, () => applyCommand('take_business_debt', { business_id: bid, amount: Math.round(amt * 100) }), 'take_business_debt', {}, { errorEl: errEl, submitBtn: takeBtn });
      });
    }
    const roundBtn = debtSec.querySelector('#btn-biz-raise-round');
    if (roundBtn) {
      roundBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('raise_funding_round', { business_id: bid, secondary_pct: 0 }), 'raise_funding_round', {}, { errorEl: errEl, submitBtn: roundBtn });
      });
    }
  }

  // Tab 3: Growth, M&A & Co-Founders (with explicit target pickers — V32-UI-13 / V32-UI-20)
  const growthSec = $('biz-growth-section');
  if (growthSec) {
    const countries = (state.worldCountries || (state.bundle && state.bundle.countries) || []);
    const subTargets = countries.length
      ? countries.slice(0, 60).map((c) => ({ iso3: c.iso3, name: c.country_name || localizeCountryISO(c.iso3, c.iso3, state.lang) }))
      : ['SGP', 'GBR', 'DEU', 'CHE', 'USA', 'ARE', 'NLD', 'IRL', 'JPN'].map((iso) => ({ iso3: iso, name: localizeCountryISO(iso, iso, state.lang) }));
    const adultContacts = ((state.bundle && state.bundle.contacts) || []).filter((c) => c && c.alive !== false && Number(c.age_years ?? 18) >= 18);
    const mkts = ((state.domainViews && state.domainViews.markets && state.domainViews.markets.items) || (state.bundle && state.bundle.markets) || []);
    growthSec.innerHTML = `
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Международная экспансия и франшиза' : 'Foreign Subsidiary & Franchising')}</div>
        <div class="form-row">
          <select id="biz-sub-country" class="text-input">${subTargets.map((c) => `<option value="${esc(c.iso3)}">${esc(c.name)}</option>`).join('')}</select>
          <button id="btn-biz-foreign-sub" class="cmd-btn" type="button">${esc(ru ? 'Открыть филиал' : 'Open Foreign Sub')}</button>
          <button id="btn-biz-franchise" class="cmd-btn" type="button">${esc(ru ? 'Франшиза' : 'Franchise')}</button>
        </div>
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Пригласить сооснователя' : 'Recruit Co-Founder')}</div>
        ${adultContacts.length ? `
          <div class="form-row">
            <select id="biz-cofounder-select" class="text-input">${adultContacts.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.name || `#${c.entity_id}`)}</option>`).join('')}</select>
            <input id="biz-cofounder-bps" class="text-input u-mw-96 num" type="number" min="100" max="4900" step="100" value="1500" title="${esc(ru ? 'Доля в базисных пунктах (1500 = 15%)' : 'Equity in bps (1500 = 15%)')}">
            <button id="btn-biz-cofounder" class="cmd-btn" type="button">${esc(ru ? 'Пригласить' : 'Recruit')}</button>
          </div>` : `<div class="muted small-note">${esc(ru ? 'Нет подходящих совершеннолетних контактов для приглашения.' : 'No eligible adult contacts available to recruit.')}</div>`}
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Поглощение компании (M&A)' : 'Acquire Firm (M&A)')}</div>
        ${mkts.length ? `
          <div class="form-row">
            <select id="biz-acquire-select" class="text-input">${mkts.map((m) => `<option value="${esc(m.entity_id)}">${esc(m.name || m.ticker || `#${m.entity_id}`)}</option>`).join('')}</select>
            <button id="btn-biz-acquire" class="cmd-btn" type="button">${esc(ru ? 'Поглотить' : 'Acquire Firm')}</button>
          </div>` : `<div class="muted small-note">${esc(ru ? 'Откройте раздел «Рынки», чтобы выбрать целевую компанию.' : 'Open Markets first to load acquisition targets.')}</div>`}
      </div>`;
    const subBtn = growthSec.querySelector('#btn-biz-foreign-sub');
    if (subBtn) {
      subBtn.addEventListener('click', () => {
        const iso = (growthSec.querySelector('#biz-sub-country') && growthSec.querySelector('#biz-sub-country').value) || 'SGP';
        submitModalCommand(dlg, () => applyCommand('open_foreign_subsidiary', { business_id: bid, target_iso3: iso }), 'open_foreign_subsidiary', {}, { errorEl: errEl, submitBtn: subBtn });
      });
    }
    const franBtn = growthSec.querySelector('#btn-biz-franchise');
    if (franBtn) {
      franBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('launch_franchise_network', { business_id: bid }), 'launch_franchise_network', {}, { errorEl: errEl, submitBtn: franBtn });
      });
    }
    const cfBtn = growthSec.querySelector('#btn-biz-cofounder');
    if (cfBtn) {
      cfBtn.addEventListener('click', () => {
        const cid = Number((growthSec.querySelector('#biz-cofounder-select') && growthSec.querySelector('#biz-cofounder-select').value) || 0);
        const bps = Math.max(100, Math.min(4900, Number((growthSec.querySelector('#biz-cofounder-bps') && growthSec.querySelector('#biz-cofounder-bps').value) || 1500)));
        if (cid > 0) {
          submitModalCommand(dlg, () => applyCommand('recruit_cofounder', { business_id: bid, person_id: cid, equity_bps: bps }), 'recruit_cofounder', {}, { errorEl: errEl, submitBtn: cfBtn });
        }
      });
    }
    const acqBtn = growthSec.querySelector('#btn-biz-acquire');
    if (acqBtn) {
      acqBtn.addEventListener('click', () => {
        const tid = Number((growthSec.querySelector('#biz-acquire-select') && growthSec.querySelector('#biz-acquire-select').value) || 0);
        if (tid > 0) {
          submitModalCommand(dlg, () => applyCommand('acquire_firm', { buyer_business_id: bid, target_firm_id: tid, funding_mix: 'cash' }), 'acquire_firm', {}, { errorEl: errEl, submitBtn: acqBtn });
        }
      });
    }
  }

  // Tab 4: Succession, IPO & Exit
  const exitSec = $('biz-exit-section');
  if (exitSec) {
    exitSec.innerHTML = `
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Выход на биржу и передача наследнику' : 'IPO & Family Succession')}</div>
        <div class="action-row">
          <button id="btn-biz-ipo" class="cmd-btn" type="button">${esc(ru ? 'Провести IPO' : 'Launch IPO')}</button>
          <button id="btn-biz-handover" class="cmd-btn" type="button">${esc(ru ? 'Передать наследнику' : 'Handover to Heir')}</button>
        </div>
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Продажа или закрытие компании' : 'Sell or Exit Business')}</div>
        <div class="muted small-note">${esc(ru ? 'Полный выход ликвидирует вашу долю и переводит выручку на личный счёт.' : 'Exiting sells your ownership stake and credits proceeds to your personal account.')}</div>
        <div class="action-row">
          <button id="btn-biz-exit-now" class="cmd-btn cmd-danger" type="button">${esc(ru ? 'Выйти из бизнеса' : 'Exit Business')}</button>
        </div>
      </div>`;
    const ipoBtn = exitSec.querySelector('#btn-biz-ipo');
    if (ipoBtn) {
      ipoBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('take_company_public', { business_id: bid, secondary_sell_pct: 10 }), 'take_company_public', {}, { errorEl: errEl, submitBtn: ipoBtn });
      });
    }
    const handBtn = exitSec.querySelector('#btn-biz-handover');
    if (handBtn) {
      handBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('handover_business', { business_id: bid }), 'handover_business', {}, { errorEl: errEl, submitBtn: handBtn });
      });
    }
    const exitBtn = exitSec.querySelector('#btn-biz-exit-now');
    if (exitBtn) {
      exitBtn.addEventListener('click', async () => {
        const confirmed = await confirmDialog({
          title: ru ? 'Подтвердить выход из бизнеса' : 'Confirm Business Exit',
          message: ru ? `Вы уверены, что хотите продать или закрыть «${biz.name}»?` : `Are you sure you want to sell or exit "${biz.name}"?`,
          confirmLabel: ru ? 'Выйти из бизнеса' : 'Exit Business',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (!confirmed) return;
        submitModalCommand(dlg, () => applyCommand('exit_business', { business_id: bid }), 'exit_business', {}, { errorEl: errEl, submitBtn: exitBtn });
      });
    }
  }
}

export function openBusinessLeversModal(biz, initialTabOrFocusCapital = false) {
  if (!biz) return;
  stopAutoPlay(false);
  activeLeversBusiness = biz;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const bizCcy = String(biz.currency || (ov.cash_local && ov.cash_local.currency) || ov.currency || 'USD').toUpperCase();
  if ($('lbl-biz-inject-amount')) {
    $('lbl-biz-inject-amount').textContent = ru ? `Сумма вложения (${bizCcy})` : `Injection Amount (${bizCcy})`;
  }
  if ($('btn-biz-inject-submit')) {
    $('btn-biz-inject-submit').textContent = ru ? `Внести капитал (${bizCcy})` : `Inject Capital (${bizCcy})`;
  }
  if ($('biz-levers-summary')) {
    $('biz-levers-summary').textContent = `${biz.name} · ${ru ? 'Штат' : 'Staff'}: ${biz.headcount || 0}${biz.max_headcount ? `/${biz.max_headcount}` : ''}`;
  }
  if ($('biz-lev-hc')) $('biz-lev-hc').value = String(Number(biz.headcount || 1));
  if ($('biz-lev-pricing')) $('biz-lev-pricing').value = String(Number(biz.pricing_lever ?? 0));
  if ($('biz-lev-marketing')) $('biz-lev-marketing').value = String(Number(biz.marketing_lever ?? 0.1));
  if ($('biz-lev-reinvest')) $('biz-lev-reinvest').value = String(Number(biz.reinvest_lever ?? 0.2));
  if ($('biz-lev-gm')) $('biz-lev-gm').checked = Boolean(biz.has_gm);
  setModalError($('biz-levers-error'), '');
  renderBusinessLeversSubTabs(biz, bizCcy);
  const startTab = typeof initialTabOrFocusCapital === 'string'
    ? initialTabOrFocusCapital
    : (initialTabOrFocusCapital ? 'capital' : 'ops');
  switchBusinessLeversTab(startTab);
  const dlg = $('dlg-business-levers');
  if (dlg && !dlg.open) dlg.showModal();
  if (startTab === 'capital' && $('biz-inject-amount')) $('biz-inject-amount').focus();
}

export async function submitBusinessLeversForm() {
  if (!activeLeversBusiness) return;
  const payload = {
    business_id: Number(activeLeversBusiness.entity_id),
    headcount: Math.max(0, Number(($('biz-lev-hc') && $('biz-lev-hc').value) || activeLeversBusiness.headcount || 0)),
    pricing_lever: Number(($('biz-lev-pricing') && $('biz-lev-pricing').value) ?? activeLeversBusiness.pricing_lever ?? 0),
    marketing_lever: Number(($('biz-lev-marketing') && $('biz-lev-marketing').value) ?? activeLeversBusiness.marketing_lever ?? 0.1),
    reinvest_lever: Number(($('biz-lev-reinvest') && $('biz-lev-reinvest').value) ?? activeLeversBusiness.reinvest_lever ?? 0.2),
    has_gm: Boolean($('biz-lev-gm') && $('biz-lev-gm').checked),
  };
  await submitModalCommand(
    $('dlg-business-levers'),
    () => applyCommand('set_business_levers', payload),
    'set_business_levers',
    payload,
    {
      errorEl: $('biz-levers-error'),
      submitBtn: $('btn-biz-levers-apply'),
      closeOnSuccess: true,
    },
  );
}

export async function submitBusinessCapitalForm() {
  if (!activeLeversBusiness) return;
  const major = Math.max(1000, Number(($('biz-inject-amount') && $('biz-inject-amount').value) || 10000));
  await submitModalCommand(
    $('dlg-business-levers'),
    () => applyCommand('inject_business_capital', {
      business_id: Number(activeLeversBusiness.entity_id),
      amount: Math.round(major * 100),
    }),
    'inject_business_capital',
    {},
    {
      errorEl: $('biz-levers-error'),
      submitBtn: $('btn-biz-inject-submit'),
      closeOnSuccess: true,
    },
  );
}
