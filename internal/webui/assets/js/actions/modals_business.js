import { $, showToast, state } from '../state.js';
import { esc, formatRPCError, setButtonLoading } from '../format.js';
import { rpc } from '../rpc.js';
import { localizeCountryISO } from '../i18n_ui.js';
import { renderVitalsModal } from '../render_hud.js';
import { renderMainMenu, renderSaveLoadModal } from '../render_panels.js';
import { renderPackManagerCard } from '../render_launch.js';
import { confirmDialog, ensureModalDialog, renderPreviewSummaryHTML, setModalError, submitModalCommand } from '../ui_kit.js';
import { TW, btnClass, cx } from '../tw_classes.js';
import { closeMainMenu } from './bus.js';
import { stopAutoPlay } from './visibility_playback.js';
import { refreshBundle, safeRPC } from './hydration.js';
import { applyCommand, forkActive, loadTimeline, startChallenge } from './commands.js';
import { launchModalHandlers } from './launch_packs.js';
// internal/webui/src/actions/modals_business.ts
function normalizeCountryList(raw, fallback) {
	if (Array.isArray(raw)) return raw;
	if (raw && Array.isArray(raw.items)) return raw.items;
	return Array.isArray(fallback) ? fallback : [];
}
function inputValue(id) {
	const el = $(id);
	return el && el.value || '';
}
function checkboxValue(id) {
	const el = $(id);
	return Boolean(el && el.checked);
}
export async function openMainMenu() {
	stopAutoPlay(false);
	const el = $('main-menu-overlay');
	if (!el) return;
	state.mainMenuOpen = true;
	const intrDlg = $('dlg-interrupt');
	if (intrDlg && intrDlg.open) intrDlg.close();
	const deathDlg = $('dlg-death');
	if (deathDlg && deathDlg.open) deathDlg.close();
	const menuOpts = (wk, hof) => {
		const hofObj = hof && typeof hof === 'object' ? hof : null;
		return {
			weekly: wk,
			hof: Array.isArray(hof) ? hof : hofObj && (hofObj.items || hofObj.lives) || [],
			onStartWeekly: async () => {
				closeMainMenu();
				await startChallenge('');
			},
			onLoadTimeline: async (id) => {
				closeMainMenu();
				await loadTimeline(id);
			}
		};
	};
	try {
		const [res, wk, hof] = await Promise.all([
			safeRPC('timeline.list', {}),
			safeRPC('challenge.weekly', {}),
			safeRPC('query.hall_of_fame', { limit: 3 })
		]);
		if (wk) state.weeklySummary = wk;
		const tls = res && Array.isArray(res.timelines) ? res.timelines : state.bundle && state.bundle.timelines || [];
		renderMainMenu(tls, state.bundle, menuOpts(wk, hof));
	} catch {
		renderMainMenu(state.bundle && state.bundle.timelines || [], state.bundle, menuOpts(state.weeklySummary, []));
	}
	if (state.mainMenuOpen) {
		el.classList.remove('hidden');
		if (typeof document !== 'undefined' && document.documentElement) document.documentElement.removeAttribute('data-boot-menu');
	}
}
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
var cachedSaveLoadTimelines = [];
var cachedSaveLoadActiveId = '';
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
        <div id="rename-tl-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <label class="${TW.fieldLabel}" for="rename-tl-input"><span>${esc(ru ? 'Новое название' : 'New Timeline Name')}</span>
          <input id="rename-tl-input" class="${TW.textInput}" type="text" maxlength="64" value="${esc(curName)}" placeholder="${esc(ru ? 'Введите название…' : 'Enter timeline name…')}">
        </label>`;
			const footHTML = `
        <button class="${btnClass()}" data-close="dlg-rename-timeline" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-rename-tl-save" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сохранить' : 'Rename')}</button>`;
			if (rFoot) {
				rFoot.classList.remove('hidden');
				rFoot.innerHTML = footHTML;
			} else rBody.innerHTML += `<div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">${footHTML}</div>`;
			const fScope = rFoot || rBody;
			fScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => {
				if (rDlg.open) rDlg.close();
			}));
			const saveBtn = fScope.querySelector('#btn-rename-tl-save');
			const errEl = rBody.querySelector('#rename-tl-error');
			if (saveBtn) saveBtn.addEventListener('click', async () => {
				const inp = rBody.querySelector('#rename-tl-input');
				const nextName = (inp && inp.value || '').trim();
				if (!nextName) {
					setModalError(errEl, ru ? 'Введите непустое название.' : 'Please enter a non-empty name.');
					return;
				}
				setButtonLoading(saveBtn, true);
				try {
					await rpc('timeline.rename', {
						timeline_id: id,
						name: nextName
					});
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
			if (!rDlg.open && typeof rDlg.showModal === 'function') rDlg.showModal();
		},
		onDelete: async (id) => {
			const target = cachedSaveLoadTimelines.find((x) => x && x.id === id) || {};
			const label = String(target.actor_name || target.name || id).trim();
			if (!await confirmDialog({
				title: ru ? 'Удалить сохранение?' : 'Delete Saved Timeline?',
				message: ru ? `Сохранение «${label}» будет безвозвратно удалено из локальной базы.` : `Saved timeline "${label}" will be permanently deleted from local storage.`,
				confirmLabel: ru ? 'Удалить' : 'Delete Save',
				cancelLabel: ru ? 'Отмена' : 'Cancel',
				danger: true
			})) return;
			try {
				await rpc('timeline.delete', { timeline_id: id });
				const listRes = await safeRPC('timeline.list', {});
				if (listRes && Array.isArray(listRes.timelines)) {
					cachedSaveLoadTimelines = listRes.timelines;
					cachedSaveLoadActiveId = listRes.active_timeline_id || state.timelineId;
				} else cachedSaveLoadTimelines = cachedSaveLoadTimelines.filter((x) => x && x.id !== id);
				rerenderSaveLoadModal();
			} catch (e) {
				showToast(formatRPCError(e, state.lang), true);
			}
		}
	});
}
export async function openSaveLoadModal() {
	stopAutoPlay(false);
	const dlg = $('dlg-save-load');
	if (dlg && !dlg.open) dlg.showModal();
	const res = await safeRPC('timeline.list', {});
	cachedSaveLoadTimelines = res && Array.isArray(res.timelines) ? res.timelines : state.bundle && state.bundle.timelines || [];
	cachedSaveLoadActiveId = res && res.active_timeline_id || state.timelineId;
	rerenderSaveLoadModal();
}
export function openVitalsModal(tabKey = 'overview') {
	state.vitalsTab = tabKey || 'overview';
	const b = state.bundle;
	renderVitalsModal(b && b.vital_status || {}, b && b.overview || {}, applyCommand);
	const dlg = $('dlg-vitals');
	if (dlg && !dlg.open) dlg.showModal();
}
export function openIdentityModal() {
	stopAutoPlay(false);
	const ov = state.bundle && state.bundle.overview || null;
	const nickInp = $('id-nickname-input');
	if (nickInp) nickInp.value = ov && ov.custom_nickname || '';
	const dlg = $('dlg-identity');
	if (dlg && !dlg.open) dlg.showModal();
}
export async function refreshBusinessLaunchPreview() {
	const prevEl = $('biz-launch-preview');
	if (!prevEl) return;
	const ru = state.lang === 'ru';
	const ov = state.bundle && state.bundle.overview || {};
	const cityId = Number(ov.city_id || 0);
	const sector = inputValue('biz-launch-sector') || 'tech';
	const capLocal = Math.max(100, Number(inputValue('biz-launch-capital') || 25e3));
	const hireGM = checkboxValue('biz-launch-gm');
	prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Расчёт эффекта и шансов…' : 'Calculating preview & odds…')}</span>`;
	try {
		const res = await rpc('sim.preview', {
			lang: state.lang,
			type: 'start_business',
			payload: {
				city_id: cityId,
				sector_id: sector,
				seed_capital: Math.round(capLocal * 100),
				hire_manager: hireGM
			}
		});
		prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
	} catch {
		prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
	}
}
export function openBusinessLaunchModal() {
	stopAutoPlay(false);
	const ru = state.lang === 'ru';
	const ov = state.bundle && state.bundle.overview || {};
	const localCcy = String(ov.cash_local && ov.cash_local.currency || ov.currency || 'USD').toUpperCase();
	const capLbl = $('lbl-biz-launch-capital');
	if (capLbl) capLbl.textContent = ru ? `Стартовый капитал (${localCcy})` : `Seed Capital (${localCcy})`;
	setModalError($('biz-launch-error'), '');
	const dlg = $('dlg-business-launch');
	if (dlg && !dlg.open) dlg.showModal();
	refreshBusinessLaunchPreview();
}
export async function submitBusinessLaunchForm() {
	const ov = state.bundle && state.bundle.overview || {};
	const cityId = Number(ov.city_id || 0);
	const sector = inputValue('biz-launch-sector') || 'tech';
	const capLocal = Math.max(100, Number(inputValue('biz-launch-capital') || 25e3));
	const hireGM = checkboxValue('biz-launch-gm');
	await submitModalCommand($('dlg-business-launch'), () => applyCommand('start_business', {
		city_id: cityId,
		sector_id: sector,
		seed_capital: Math.round(capLocal * 100),
		hire_manager: hireGM
	}), 'start_business', {}, {
		errorEl: $('biz-launch-error'),
		submitBtn: $('btn-biz-launch-submit'),
		closeOnSuccess: true
	});
}
var activeLeversBusiness = null;
var activeLeversTab = 'ops';
export function switchBusinessLeversTab(tabKey = 'ops') {
	activeLeversTab = [
		'ops',
		'capital',
		'growth',
		'exit'
	].includes(tabKey) ? tabKey : 'ops';
	document.querySelectorAll('[data-biz-tab]').forEach((b) => {
		const on = b.dataset.bizTab === activeLeversTab;
		b.classList.toggle('active', on);
		b.setAttribute('aria-selected', on ? 'true' : 'false');
	});
	[
		'ops',
		'capital',
		'growth',
		'exit'
	].forEach((k) => {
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
	const hcEl = $('biz-lev-hc');
	const prEl = $('biz-lev-pricing');
	const mkEl = $('biz-lev-marketing');
	const riEl = $('biz-lev-reinvest');
	const payload = {
		business_id: Number(activeLeversBusiness.entity_id),
		headcount: Math.max(0, Number(hcEl && hcEl.value || activeLeversBusiness.headcount || 0)),
		pricing_lever: Number((prEl && prEl.value) ?? activeLeversBusiness.pricing_lever ?? 0),
		marketing_lever: Number((mkEl && mkEl.value) ?? activeLeversBusiness.marketing_lever ?? .1),
		reinvest_lever: Number((riEl && riEl.value) ?? activeLeversBusiness.reinvest_lever ?? .2),
		has_gm: checkboxValue('biz-lev-gm')
	};
	prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</span>`;
	try {
		const res = await rpc('sim.preview', {
			lang: state.lang,
			type: 'set_business_levers',
			payload
		});
		prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
	} catch {
		prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
	}
}
export async function refreshBusinessCapitalPreview() {
	const prevEl = $('biz-capital-preview');
	if (!prevEl || !activeLeversBusiness) return;
	const ru = state.lang === 'ru';
	const amtMajor = Math.max(100, Number(inputValue('biz-inject-amount') || 1e4));
	prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</span>`;
	try {
		const res = await rpc('sim.preview', {
			lang: state.lang,
			type: 'inject_business_capital',
			payload: {
				business_id: Number(activeLeversBusiness.entity_id),
				amount: Math.round(amtMajor * 100)
			}
		});
		prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
	} catch {
		prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
	}
}
function renderBusinessLeversSubTabs(biz, bizCcy) {
	const ru = state.lang === 'ru';
	const bid = Number(biz.entity_id);
	const dlg = $('dlg-business-levers');
	const errEl = $('biz-levers-error');
	const subCardStack = 'sub-card form-stack bg-surface-2 border border-border rounded-md-plus py-2-5 px-3 flex flex-col gap-2-5 min-w-0';
	const presetsWrap = $('biz-inject-presets');
	if (presetsWrap) {
		presetsWrap.innerHTML = [
			5e3,
			25e3,
			1e5,
			5e5
		].map((v) => `<button class="${btnClass({ card: true })}" type="button" data-biz-inj-preset="${v}">${esc(v.toLocaleString('en-US'))} ${esc(bizCcy)}</button>`).join('');
		presetsWrap.querySelectorAll('[data-biz-inj-preset]').forEach((b) => {
			b.addEventListener('click', () => {
				const injEl = $('biz-inject-amount');
				if (injEl) injEl.value = String(b.dataset.bizInjPreset || '');
				refreshBusinessCapitalPreview();
			});
		});
	}
	const debtSec = $('biz-debt-section');
	if (debtSec) {
		debtSec.innerHTML = `
      <div class="${TW.sectionTitle}">${esc(ru ? 'Корпоративный долг и раунд финансирования' : 'Corporate Debt & Equity Round')}</div>
      <label class="${TW.fieldLabel}" for="biz-debt-amount">
        <span>${esc(ru ? `Сумма кредита (${bizCcy})` : `Debt Facility Amount (${bizCcy})`)}</span>
        <input id="biz-debt-amount" class="${cx(TW.textInput, TW.num)}" type="number" min="1000" step="5000" value="50000">
      </label>
      <div id="biz-debt-preview" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Укажите сумму для расчёта условий.' : 'Enter an amount to preview terms.')}</div>
      <div class="${TW.actionRow}">
        <button id="btn-biz-take-debt" class="${btnClass({ card: true })}" type="button">${esc(ru ? `Взять кредит (${bizCcy})` : `Take Debt (${bizCcy})`)}</button>
        <button id="btn-biz-raise-round" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Привлечь раунд инвестиций' : 'Raise Equity Round')}</button>
      </div>`;
		const debtInp = debtSec.querySelector('#biz-debt-amount');
		const debtPrev = debtSec.querySelector('#biz-debt-preview');
		const refreshDebtPrev = async () => {
			if (!debtPrev) return;
			const amt = Math.max(1e3, Number(debtInp && debtInp.value || 5e4));
			try {
				const res = await rpc('sim.preview', {
					lang: state.lang,
					type: 'take_business_debt',
					payload: {
						business_id: bid,
						amount: Math.round(amt * 100)
					}
				});
				debtPrev.innerHTML = renderPreviewSummaryHTML(res, state.lang);
			} catch {
				debtPrev.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
			}
		};
		if (debtInp) debtInp.addEventListener('input', refreshDebtPrev);
		const takeBtn = debtSec.querySelector('#btn-biz-take-debt');
		if (takeBtn) takeBtn.addEventListener('click', () => {
			const amt = Math.max(1e3, Number(debtInp && debtInp.value || 5e4));
			submitModalCommand(dlg, () => applyCommand('take_business_debt', {
				business_id: bid,
				amount: Math.round(amt * 100)
			}), 'take_business_debt', {}, {
				errorEl: errEl,
				submitBtn: takeBtn
			});
		});
		const roundBtn = debtSec.querySelector('#btn-biz-raise-round');
		if (roundBtn) roundBtn.addEventListener('click', () => {
			submitModalCommand(dlg, () => applyCommand('raise_funding_round', {
				business_id: bid,
				secondary_pct: 0
			}), 'raise_funding_round', {}, {
				errorEl: errEl,
				submitBtn: roundBtn
			});
		});
	}
	const growthSec = $('biz-growth-section');
	if (growthSec) {
		const countries = normalizeCountryList(state.worldCountries, state.bundle && state.bundle.countries);
		const subTargets = countries.length ? countries.slice(0, 60).map((c) => ({
			iso3: c.iso3,
			name: c.country_name || localizeCountryISO(c.iso3, c.iso3, state.lang)
		})) : [
			'SGP',
			'GBR',
			'DEU',
			'CHE',
			'USA',
			'ARE',
			'NLD',
			'IRL',
			'JPN'
		].map((iso) => ({
			iso3: iso,
			name: localizeCountryISO(iso, iso, state.lang)
		}));
		const adultContacts = (state.bundle && state.bundle.contacts || []).filter((c) => c && c.alive !== false && Number(c.age_years ?? 18) >= 18);
		const mktView = state.domainViews.markets;
		const mkts = (mktView && Array.isArray(mktView.items) ? mktView.items : null) || state.bundle && state.bundle.markets || [];
		growthSec.innerHTML = `
      <div class="${subCardStack}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Международная экспансия и франшиза' : 'Foreign Subsidiary & Franchising')}</div>
        <div class="${TW.formRow}">
          <select id="biz-sub-country" class="${TW.textInput}">${subTargets.map((c) => `<option value="${esc(c.iso3)}">${esc(c.name)}</option>`).join('')}</select>
          <button id="btn-biz-foreign-sub" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Открыть филиал' : 'Open Foreign Sub')}</button>
          <button id="btn-biz-franchise" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Франшиза' : 'Franchise')}</button>
        </div>
      </div>
      <div class="${subCardStack}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Пригласить сооснователя' : 'Recruit Co-Founder')}</div>
        ${adultContacts.length ? `
          <div class="${TW.formRow}">
            <select id="biz-cofounder-select" class="${TW.textInput}">${adultContacts.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.name || c.full_name || `#${c.entity_id}`)}</option>`).join('')}</select>
            <input id="biz-cofounder-bps" class="${cx(TW.textInput, TW.uMw96, TW.num)}" type="number" min="100" max="4900" step="100" value="1500" title="${esc(ru ? 'Доля в базисных пунктах (1500 = 15%)' : 'Equity in bps (1500 = 15%)')}">
            <button id="btn-biz-cofounder" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Пригласить' : 'Recruit')}</button>
          </div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет подходящих совершеннолетних контактов для приглашения.' : 'No eligible adult contacts available to recruit.')}</div>`}
      </div>
      <div class="${subCardStack}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Поглощение компании (M&A)' : 'Acquire Firm (M&A)')}</div>
        ${mkts.length ? `
          <div class="${TW.formRow}">
            <select id="biz-acquire-select" class="${TW.textInput}">${mkts.map((m) => `<option value="${esc(m.entity_id)}">${esc(m.name || m.ticker || `#${m.entity_id}`)}</option>`).join('')}</select>
            <button id="btn-biz-acquire" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Поглотить' : 'Acquire Firm')}</button>
          </div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Откройте раздел «Рынки», чтобы выбрать целевую компанию.' : 'Open Markets first to load acquisition targets.')}</div>`}
      </div>`;
		const subBtn = growthSec.querySelector('#btn-biz-foreign-sub');
		if (subBtn) subBtn.addEventListener('click', () => {
			const isoSel = growthSec.querySelector('#biz-sub-country');
			const iso = isoSel && isoSel.value || 'SGP';
			submitModalCommand(dlg, () => applyCommand('open_foreign_subsidiary', {
				business_id: bid,
				target_iso3: iso
			}), 'open_foreign_subsidiary', {}, {
				errorEl: errEl,
				submitBtn: subBtn
			});
		});
		const franBtn = growthSec.querySelector('#btn-biz-franchise');
		if (franBtn) franBtn.addEventListener('click', () => {
			submitModalCommand(dlg, () => applyCommand('launch_franchise_network', { business_id: bid }), 'launch_franchise_network', {}, {
				errorEl: errEl,
				submitBtn: franBtn
			});
		});
		const cfBtn = growthSec.querySelector('#btn-biz-cofounder');
		if (cfBtn) cfBtn.addEventListener('click', () => {
			const cfSel = growthSec.querySelector('#biz-cofounder-select');
			const cfBps = growthSec.querySelector('#biz-cofounder-bps');
			const cid = Number(cfSel && cfSel.value || 0);
			const bps = Math.max(100, Math.min(4900, Number(cfBps && cfBps.value || 1500)));
			if (cid > 0) submitModalCommand(dlg, () => applyCommand('recruit_cofounder', {
				business_id: bid,
				person_id: cid,
				equity_bps: bps
			}), 'recruit_cofounder', {}, {
				errorEl: errEl,
				submitBtn: cfBtn
			});
		});
		const acqBtn = growthSec.querySelector('#btn-biz-acquire');
		if (acqBtn) acqBtn.addEventListener('click', () => {
			const acqSel = growthSec.querySelector('#biz-acquire-select');
			const tid = Number(acqSel && acqSel.value || 0);
			if (tid > 0) submitModalCommand(dlg, () => applyCommand('acquire_firm', {
				buyer_business_id: bid,
				target_firm_id: tid,
				funding_mix: 'cash'
			}), 'acquire_firm', {}, {
				errorEl: errEl,
				submitBtn: acqBtn
			});
		});
	}
	const exitSec = $('biz-exit-section');
	if (exitSec) {
		exitSec.innerHTML = `
      <div class="${subCardStack}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Выход на биржу и передача наследнику' : 'IPO & Family Succession')}</div>
        <div class="${TW.actionRow}">
          <button id="btn-biz-ipo" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Провести IPO' : 'Launch IPO')}</button>
          <button id="btn-biz-handover" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Передать наследнику' : 'Handover to Heir')}</button>
        </div>
      </div>
      <div class="${subCardStack}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Продажа или закрытие компании' : 'Sell or Exit Business')}</div>
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Полный выход ликвидирует вашу долю и переводит выручку на личный счёт.' : 'Exiting sells your ownership stake and credits proceeds to your personal account.')}</div>
        <div class="${TW.actionRow}">
          <button id="btn-biz-exit-now" class="${btnClass({
			variant: 'danger',
			card: true
		})}" type="button">${esc(ru ? 'Выйти из бизнеса' : 'Exit Business')}</button>
        </div>
      </div>`;
		const ipoBtn = exitSec.querySelector('#btn-biz-ipo');
		if (ipoBtn) ipoBtn.addEventListener('click', () => {
			submitModalCommand(dlg, () => applyCommand('take_company_public', {
				business_id: bid,
				secondary_sell_pct: 10
			}), 'take_company_public', {}, {
				errorEl: errEl,
				submitBtn: ipoBtn
			});
		});
		const handBtn = exitSec.querySelector('#btn-biz-handover');
		if (handBtn) handBtn.addEventListener('click', () => {
			submitModalCommand(dlg, () => applyCommand('handover_business', { business_id: bid }), 'handover_business', {}, {
				errorEl: errEl,
				submitBtn: handBtn
			});
		});
		const exitBtn = exitSec.querySelector('#btn-biz-exit-now');
		if (exitBtn) exitBtn.addEventListener('click', async () => {
			if (!await confirmDialog({
				title: ru ? 'Подтвердить выход из бизнеса' : 'Confirm Business Exit',
				message: ru ? `Вы уверены, что хотите продать или закрыть «${biz.name}»?` : `Are you sure you want to sell or exit "${biz.name}"?`,
				confirmLabel: ru ? 'Выйти из бизнеса' : 'Exit Business',
				cancelLabel: ru ? 'Отмена' : 'Cancel',
				danger: true
			})) return;
			submitModalCommand(dlg, () => applyCommand('exit_business', { business_id: bid }), 'exit_business', {}, {
				errorEl: errEl,
				submitBtn: exitBtn
			});
		});
	}
}
export function openBusinessLeversModal(biz, initialTabOrFocusCapital = false) {
	if (!biz) return;
	stopAutoPlay(false);
	activeLeversBusiness = biz;
	const ru = state.lang === 'ru';
	const ov = state.bundle && state.bundle.overview || {};
	const bizCcy = String(biz.currency || ov.cash_local && ov.cash_local.currency || ov.currency || 'USD').toUpperCase();
	const injLbl = $('lbl-biz-inject-amount');
	if (injLbl) injLbl.textContent = ru ? `Сумма вложения (${bizCcy})` : `Injection Amount (${bizCcy})`;
	const injBtn = $('btn-biz-inject-submit');
	if (injBtn) injBtn.textContent = ru ? `Внести капитал (${bizCcy})` : `Inject Capital (${bizCcy})`;
	const sumEl = $('biz-levers-summary');
	if (sumEl) sumEl.textContent = `${biz.name} · ${ru ? 'Штат' : 'Staff'}: ${biz.headcount || 0}${biz.max_headcount ? `/${biz.max_headcount}` : ''}`;
	const hcEl = $('biz-lev-hc');
	const prEl = $('biz-lev-pricing');
	const mkEl = $('biz-lev-marketing');
	const riEl = $('biz-lev-reinvest');
	const gmEl = $('biz-lev-gm');
	if (hcEl) hcEl.value = String(Number(biz.headcount || 1));
	if (prEl) prEl.value = String(Number(biz.pricing_lever ?? 0));
	if (mkEl) mkEl.value = String(Number(biz.marketing_lever ?? .1));
	if (riEl) riEl.value = String(Number(biz.reinvest_lever ?? .2));
	if (gmEl) gmEl.checked = Boolean(biz.has_gm);
	setModalError($('biz-levers-error'), '');
	renderBusinessLeversSubTabs(biz, bizCcy);
	const startTab = typeof initialTabOrFocusCapital === 'string' ? initialTabOrFocusCapital : initialTabOrFocusCapital ? 'capital' : 'ops';
	switchBusinessLeversTab(startTab);
	const dlg = $('dlg-business-levers');
	if (dlg && !dlg.open) dlg.showModal();
	const injInp = $('biz-inject-amount');
	if (startTab === 'capital' && injInp) injInp.focus();
}
export async function submitBusinessLeversForm() {
	if (!activeLeversBusiness) return;
	const hcEl = $('biz-lev-hc');
	const prEl = $('biz-lev-pricing');
	const mkEl = $('biz-lev-marketing');
	const riEl = $('biz-lev-reinvest');
	const payload = {
		business_id: Number(activeLeversBusiness.entity_id),
		headcount: Math.max(0, Number(hcEl && hcEl.value || activeLeversBusiness.headcount || 0)),
		pricing_lever: Number((prEl && prEl.value) ?? activeLeversBusiness.pricing_lever ?? 0),
		marketing_lever: Number((mkEl && mkEl.value) ?? activeLeversBusiness.marketing_lever ?? .1),
		reinvest_lever: Number((riEl && riEl.value) ?? activeLeversBusiness.reinvest_lever ?? .2),
		has_gm: checkboxValue('biz-lev-gm')
	};
	await submitModalCommand($('dlg-business-levers'), () => applyCommand('set_business_levers', payload), 'set_business_levers', payload, {
		errorEl: $('biz-levers-error'),
		submitBtn: $('btn-biz-levers-apply'),
		closeOnSuccess: true
	});
}
export async function submitBusinessCapitalForm() {
	const biz = activeLeversBusiness;
	if (!biz) return;
	const major = Math.max(1e3, Number(inputValue('biz-inject-amount') || 1e4));
	await submitModalCommand($('dlg-business-levers'), () => applyCommand('inject_business_capital', {
		business_id: Number(biz.entity_id),
		amount: Math.round(major * 100)
	}), 'inject_business_capital', {}, {
		errorEl: $('biz-levers-error'),
		submitBtn: $('btn-biz-inject-submit'),
		closeOnSuccess: true
	});
}
export { closeMainMenu };
