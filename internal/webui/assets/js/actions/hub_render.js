import { $, UI_COPY, persistLocalBookmarks, resetTimelineCaches, showToast, state, updateNotificationBadge } from '../state.js';
import { formatRPCError, mergeChronicleUnique } from '../format.js';
import { rpc } from '../rpc.js';
import { audioEngine } from '../audio_engine.js';
import { evaluateCoachingTip } from '../tutorial.js';
import { submitModalCommand } from '../ui_kit.js';
import { registerActions } from './bus.js';
import { renderHUDAndDossier, renderMiniMarkets, renderRegimeBanner, renderTrajectorySVG, renderVitals, renderVitalsModal } from '../render_hud.js';
import { renderChronicle, renderDeathModal, renderInterrupts, renderLifeGroup, renderMoneyGroup, renderPeopleGroup, renderStoryGroup, renderWorldGroup } from '../render_center.js';
import { renderActiveProcesses, renderCommandCatalog, renderDynamicSettingsOptions, renderKinship, renderNotificationsDrawer, renderOpportunities, renderScenarioOptions, renderTimelines, setNotificationHandlers } from '../render_panels.js';
import { applyUIVisibility, stopAutoPlay, trackCompletedActiveProcesses } from './visibility_playback.js';
import { applyLocalizedChromeLabels, renderPlannedQueue } from './chrome_l10n.js';
import { exportPrintableLifeAlbum, hydratePeopleSub, resync, safeRPC, saveAspirationProfile } from './hydration.js';
import { applyCommand, cancelQueuedAction, forkActive, loadTimeline, previewSelectedCommand, refreshEducationOptions, refreshPropertyQuote, reopenInterrupt, resolveInterrupt, switchCenterTab } from './commands.js';
import { openLaunchModal } from './launch_packs.js';
import { openBusinessLaunchModal, openBusinessLeversModal, openIdentityModal, openVitalsModal } from './modals_business.js';
import { navigateRouteTab, openFamilyPlanningFlow, openFireModal, openPersonDossier, openWorldCityCompareModal, openWorldLangCourseModal, openWorldRelocateModal, openWorldStudyAbroadModal, openWorldTripModal } from './intents_routing.js';
// internal/webui/src/actions/hub_render.ts
var domainViews = () => state.domainViews;
function normalizeCountryList(raw, fallback) {
	if (Array.isArray(raw)) return raw;
	if (raw && Array.isArray(raw.items)) return raw.items;
	return Array.isArray(fallback) ? fallback : [];
}
export async function refreshLocaleCatalog() {
	try {
		const cat = await rpc('locale.catalog', { lang: state.lang });
		state.localeCatalog = cat && (cat.strings || cat.messages) || {};
	} catch {
		state.localeCatalog = {};
	}
}
export async function refreshActionsHub() {
	try {
		const [hub, cat] = await Promise.all([safeRPC('query.actions_hub', { lang: state.lang }), safeRPC('commands.catalog', { lang: state.lang })]);
		if (hub) {
			state.actionsHubData = hub;
			state.actionsHubSeq = state.headSeq;
			state.actionsHubLang = state.lang;
		}
		if (cat && Array.isArray(cat.commands)) state.commands = cat.commands;
	} catch {}
}
var actionsHubInFlight = null;
export async function refreshActionsHubIfStale(force = false) {
	if (!force && state.actionsHubData && state.actionsHubSeq === state.headSeq && state.actionsHubLang === state.lang) return;
	if (actionsHubInFlight) return actionsHubInFlight;
	actionsHubInFlight = (async () => {
		try {
			const hub = await safeRPC('query.actions_hub', { lang: state.lang });
			if (hub) {
				state.actionsHubData = hub;
				state.actionsHubSeq = state.headSeq;
				state.actionsHubLang = state.lang;
			}
		} catch {}
	})();
	try {
		await actionsHubInFlight;
	} finally {
		actionsHubInFlight = null;
	}
}
export async function openActionInHub(cmdType = '') {
	stopAutoPlay(false);
	const dlg = $('dlg-actions');
	if (dlg && !dlg.open) dlg.showModal();
	await refreshActionsHub();
	const search = $('cmd-search');
	if (cmdType) {
		state.selectedCmd = cmdType;
		state.actionsHubCategory = 'all';
		if (search) search.value = '';
		const hub = state.actionsHubData;
		const hubItem = hub && Array.isArray(hub.items) ? hub.items.find((i) => i.cmd_type === cmdType) : null;
		if (hubItem && !hubItem.available) state.actionsHubShowLocked = true;
	}
	renderCommandCatalog(search && search.value || '', previewSelectedCommand);
	if (cmdType) {
		const hit = document.querySelector(`.cmd-item[data-cmd="${cmdType}"]`);
		if (hit) hit.click();
		else {
			const cmdObj = (state.commands || []).find((c) => c.type === cmdType);
			if (cmdObj) {
				const titleEl = $('cmd-selected-title');
				if (titleEl) titleEl.textContent = cmdObj.title || cmdType;
				previewSelectedCommand();
			}
		}
	} else if (search) search.focus();
}
export async function toggleChronicleBookmark(seq) {
	const numSeq = Number(seq || 0);
	if (!numSeq) return;
	if (state.bookmarkedSeqs.has(numSeq)) state.bookmarkedSeqs.delete(numSeq);
	else state.bookmarkedSeqs.add(numSeq);
	persistLocalBookmarks(state.bookmarkedSeqs);
	if (state.bundle && state.bundle.overview) {
		const cur = new Set(Array.isArray(state.bundle.overview.starred_chronicle_seqs) ? state.bundle.overview.starred_chronicle_seqs : []);
		if (state.bookmarkedSeqs.has(numSeq)) cur.add(numSeq);
		else cur.delete(numSeq);
		state.bundle.overview.starred_chronicle_seqs = Array.from(cur);
	}
	renderChronicle(state.bundle && state.bundle.chronicle || []);
	await applyCommand('toggle_star_chronicle', { seq: numSeq }, {
		silentToast: true,
		skipRefresh: true
	});
}
export async function loadMoreChronicle() {
	if (state.chronLoadingMore || state.chronExhausted || !state.bundle) return;
	if (!state.chronicleBefore || state.chronicleBefore <= 1) {
		state.chronExhausted = true;
		renderChronicle(state.bundle.chronicle || []);
		return;
	}
	state.chronLoadingMore = true;
	renderChronicle(state.bundle.chronicle || []);
	try {
		const page = await rpc('query.chronicle', {
			lang: state.lang,
			before_seq: state.chronicleBefore,
			limit: 40
		});
		if (page && Array.isArray(page.entries) && page.entries.length > 0) {
			const prevLen = (state.bundle.chronicle || []).length;
			state.bundle.chronicle = mergeChronicleUnique(page.entries, state.bundle.chronicle || []);
			if (state.bundle.chronicle.length === prevLen) state.chronExhausted = true;
		} else state.chronExhausted = true;
	} catch {
		state.chronExhausted = true;
	} finally {
		state.chronLoadingMore = false;
		renderChronicle(state.bundle && state.bundle.chronicle || []);
	}
}
var lastCenterRenderAt = 0;
export function renderAll(opts = {}) {
	if (!state.bundle) return;
	const b = state.bundle;
	const ov = b.overview;
	const pf = b.portfolio;
	const copy = UI_COPY[state.lang] || UI_COPY.en;
	const views = domainViews();
	if (ov && Array.isArray(ov.starred_chronicle_seqs)) ov.starred_chronicle_seqs.forEach((s) => state.bookmarkedSeqs.add(Number(s)));
	applyLocalizedChromeLabels();
	applyUIVisibility(b.ui_visibility);
	trackCompletedActiveProcesses(b);
	updateNotificationBadge();
	const settingsDlg = $('dlg-settings');
	if (!settingsDlg || !settingsDlg.open) renderDynamicSettingsOptions();
	renderHUDAndDossier(ov || {}, pf || {});
	renderRegimeBanner(b, navigateRouteTab);
	renderActiveProcesses(b.active_processes || [], {
		onJump: (route) => {
			const pop = $('in-progress-popover');
			if (pop) pop.classList.add('hidden');
			navigateRouteTab(route);
		},
		onCancel: async (proc) => {
			if (proc && proc.cancel_cmd) await applyCommand(proc.cancel_cmd, proc.cancel_payload || {}, { immediate: true });
		}
	});
	renderPlannedQueue(b.planned_actions || [], { onCancel: (id) => cancelQueuedAction(id) });
	setNotificationHandlers({
		onOppAction: handleOpportunityAction,
		onReopenDecision: reopenInterrupt
	});
	const notifDrawer = $('notif-drawer');
	if (notifDrawer && !notifDrawer.classList.contains('hidden')) renderNotificationsDrawer(state.notifications, state.notifFilter, {
		onOppAction: handleOpportunityAction,
		onReopenDecision: reopenInterrupt
	});
	audioEngine.updateSimState({
		ageYears: ov && ov.age_years,
		alive: ov && ov.alive,
		stress: ov && ov.stress,
		iso3: ov && ov.country_iso3
	});
	const speedBtn = $('btn-speed');
	if (speedBtn) speedBtn.textContent = `${state.playSpeed || 1}x`;
	renderTrajectorySVG();
	renderMiniMarkets(b.markets || []);
	renderInterrupts(b.interrupts || [], resolveInterrupt, (name) => forkActive(name));
	renderVitals(b.vital_status || {}, applyCommand, (tab) => openVitalsModal(tab));
	const vitalsDlg = $('dlg-vitals');
	if (vitalsDlg && vitalsDlg.open) renderVitalsModal(b.vital_status || {}, ov || {}, applyCommand);
	renderKinship(b.contacts || [], copy, openPersonDossier);
	renderTimelines(b.timelines || [], loadTimeline);
	renderOpportunities(b.opportunities || [], copy, handleOpportunityAction);
	renderScenarioOptions(b.scenarios || []);
	const tipBar = $('coaching-tip-bar');
	const win = typeof window !== 'undefined' ? window : null;
	if (tipBar && state.tutorialHintsEnabled && !(win && win.__birthseedCoachDismissedAll)) {
		const dismissed = win ? win.__birthseedDismissedTips || (win.__birthseedDismissedTips = /* @__PURE__ */ new Set()) : /* @__PURE__ */ new Set();
		const tip = evaluateCoachingTip(b, dismissed, state.lang);
		if (tip) {
			tipBar.dataset.tipId = tip.id;
			const tipText = $('coaching-tip-text');
			if (tipText) tipText.textContent = tip.text;
			tipBar.classList.remove('hidden');
		} else tipBar.classList.add('hidden');
	} else if (tipBar) tipBar.classList.add('hidden');
	const now = Date.now();
	const isFastAutoplay = Boolean(state.playing && Number(state.playSpeed || 1) >= 8 && !opts.forceCenter);
	const centerEl = document.querySelector('.center-scroll');
	const activeInputInCenter = Boolean(centerEl && document.activeElement && centerEl.contains(document.activeElement) && [
		'INPUT',
		'SELECT',
		'TEXTAREA'
	].includes(document.activeElement.tagName));
	if (isFastAutoplay && (activeInputInCenter || now - lastCenterRenderAt < 140)) {
		if (ov && ov.alive === false && state.deathShownTick !== ov.tick) {
			state.deathShownTick = ov.tick;
			stopAutoPlay(false);
			openDeathDialog();
		}
		return;
	}
	lastCenterRenderAt = now;
	const savedScrollTop = centerEl ? centerEl.scrollTop : 0;
	if (state.activeTab === 'story') renderStoryGroup(b.timelines || [], views.world_news);
	else if (state.activeTab === 'life') renderLifeGroup(state.lifeSub, {
		identity: views.identity,
		typology: views.typology,
		aspiration_pairs: views.aspiration_pairs,
		career: views.career,
		creative_studio: views.creative_studio,
		inventor_lab: views.inventor_lab,
		sports_career: views.sports_career,
		education: views.education,
		credentials: views.credentials,
		lifestyle: views.lifestyle,
		subscriptions: views.subscriptions,
		agency_rhythm: views.agency_rhythm,
		sanctuary: views.sanctuary,
		housing: views.housing,
		property_quote: state.propQuoteData,
		benchmarks: views.benchmarks,
		survival_curve: views.survival_curve
	}, applyCommand, openActionInHub, {
		onSaveAspiration: saveAspirationProfile,
		onExportAlbum: exportPrintableLifeAlbum,
		onRefreshEducation: refreshEducationOptions,
		onRefreshPropertyQuote: refreshPropertyQuote,
		onOpenIdentity: openIdentityModal,
		onOpenLifestyle: () => switchCenterTab('life', 'lifestyle')
	});
	else if (state.activeTab === 'money') renderMoneyGroup(state.moneySub, pf || {}, state.fullMarkets || b.markets || [], {
		cashflow: views.cashflow,
		tax: views.tax,
		balance: views.balance,
		loans: views.loans,
		markets_ext: views.markets_ext,
		businesses: views.businesses,
		items: views.items,
		garage: views.garage,
		fo: views.fo,
		ledger: views.ledger,
		planner_visa: views.planner_visa,
		planner_city: views.planner_city,
		planner_fire: views.planner_fire
	}, selectTradeMarket, applyCommand, openActionInHub, {
		onOpenBusinessLaunch: openBusinessLaunchModal,
		onOpenBusinessLevers: openBusinessLeversModal,
		onOpenFireModal: openFireModal
	});
	else if (state.activeTab === 'world') {
		const worldList = normalizeCountryList(state.worldCountries, b.countries);
		renderWorldGroup(state.worldSub, worldList, {
			migration_arcs: views.migration_arcs,
			mobility: views.mobility,
			travel: views.travel,
			geo: views.geo,
			remit: views.remit,
			world_news: views.world_news,
			planner_city: views.planner_city,
			onSearchGlobalCities: searchGlobalCities,
			onOpenRelocateModal: openWorldRelocateModal,
			onOpenCityCompareModal: openWorldCityCompareModal,
			onOpenTripModal: openWorldTripModal,
			onOpenLangCourseModal: openWorldLangCourseModal,
			onOpenStudyAbroadModal: openWorldStudyAbroadModal
		}, applyCommand, async (iso) => {
			state.mapSelectedIso = iso;
			const target = normalizeCountryList(state.worldCountries, b.countries).find((c) => c.iso3 === iso);
			if (target) await openWorldRelocateModal(target);
		}, openActionInHub);
	} else if (state.activeTab === 'people') {
		renderPeopleGroup(state.peopleSub, b.contacts || [], {
			social_hub: views.social_hub,
			family_tree: views.family_tree,
			parenting: views.parenting,
			elder_care: views.elder_care,
			family_plan: views.family_plan,
			secrets: views.secrets,
			crime: views.crime,
			civic: views.civic,
			civil_legal: views.civil_legal,
			items: views.items,
			garage: views.garage,
			gambling: views.gambling,
			estate: views.estate,
			legacy_hof: views.legacy_hof,
			hof_summary: views.hof_summary,
			hof_compare: views.hof_compare,
			my_grain: views.my_grain,
			trophy_wall: views.trophy_wall,
			legacy_bucket: views.legacy_bucket,
			legacy_retirement: views.legacy_retirement,
			multi_country_pensions: views.multi_country_pensions,
			planner_fire: views.planner_fire
		}, applyCommand, {
			onOpenPersonDossier: openPersonDossier,
			onOpenFireModal: openFireModal,
			onOpenFamilyPlanning: openFamilyPlanningFlow
		});
		const vPrev = $('btn-village-prev');
		if (vPrev) vPrev.addEventListener('click', async () => {
			state.villagePage = Math.max(0, Number(state.villagePage || 0) - 1);
			await hydratePeopleSub('legacy');
			renderAll({ forceCenter: true });
		});
		const vNext = $('btn-village-next');
		if (vNext) vNext.addEventListener('click', async () => {
			state.villagePage = Number(state.villagePage || 0) + 1;
			await hydratePeopleSub('legacy');
			renderAll({ forceCenter: true });
		});
		const cmpBtn = $('btn-hof-compare');
		if (cmpBtn) cmpBtn.addEventListener('click', async () => {
			const aEl = $('hof-cmp-a');
			const bEl = $('hof-cmp-b');
			const a = aEl && aEl.value;
			const bId = bEl && bEl.value;
			if (!a || !bId) return;
			views.hof_compare = await safeRPC('query.compare_lives', {
				id_a: a,
				id_b: bId
			});
			renderAll({ forceCenter: true });
		});
	}
	if (centerEl && savedScrollTop > 0 && state.playing) centerEl.scrollTop = savedScrollTop;
	if (ov && ov.alive === false && state.deathShownTick !== ov.tick) {
		state.deathShownTick = ov.tick;
		stopAutoPlay(false);
		openDeathDialog();
	}
}
export async function searchGlobalCities(query) {
	state.globalCityQuery = String(query || '').trim();
	try {
		const res = await rpc('query.global_cities', {
			query: state.globalCityQuery,
			limit: 20,
			lang: state.lang
		});
		state.globalCityResults = Array.isArray(res) ? res : res && (res.cities || res.items) || [];
	} catch (e) {
		state.globalCityResults = [];
		showToast(formatRPCError(e, state.lang), true);
	}
	renderAll();
}
export async function startEvolvedWorld() {
	try {
		const res = await rpc('timeline.evolved_world', {});
		resetTimelineCaches();
		const nextId = res && (res.timeline_id || res.id) || '';
		if (nextId) state.timelineId = nextId;
		state.book = null;
		const dlg = $('dlg-death');
		if (dlg && dlg.open) dlg.close();
		await resync();
		return true;
	} catch (e) {
		const msg = formatRPCError(e, state.lang);
		state.lastCommandError = msg;
		showToast(msg, true);
		return false;
	}
}
export async function openDeathDialog() {
	try {
		const [summary, reflection] = await Promise.all([rpc('query.life_summary', { lang: state.lang }), safeRPC('query.life_reflection', { lang: state.lang })]);
		renderDeathModal(summary, reflection, async (heirId, petCustody) => {
			stopAutoPlay(false);
			state.minimizedInterruptId = '';
			const payload = { heir_id: heirId };
			if (petCustody) payload.pet_custody_override = petCustody;
			return await submitModalCommand($('dlg-death'), (_c, p) => applyCommand('pass_to_heir', p, { immediate: true }), 'pass_to_heir', payload, { closeOnSuccess: true });
		}, () => {
			const dlg = $('dlg-death');
			if (dlg) dlg.close();
			openLaunchModal();
		}, () => startEvolvedWorld());
		const dlg = $('dlg-death');
		const mmEl = $('main-menu-overlay');
		const mainMenuVisible = Boolean(state.mainMenuOpen || mmEl && !mmEl.classList.contains('hidden'));
		const pdfBtn = $('btn-death-pdf-album');
		if (pdfBtn) pdfBtn.addEventListener('click', () => exportPrintableLifeAlbum());
		if (dlg && !dlg.open && !mainMenuVisible) dlg.showModal();
	} catch (e) {
		showToast(formatRPCError(e, state.lang), true);
	}
}
export async function selectTradeMarket(m) {
	state.tradeMarket = m;
	state.tradeLiq = null;
	try {
		state.tradeLiq = await rpc('query.asset_liquidation', {
			lang: state.lang,
			market_id: String(m.entity_id || '')
		});
	} catch {
		state.tradeLiq = null;
	}
	renderAll();
}
export async function handleOpportunityAction(act, oppId) {
	if (act === 'accept') await applyCommand('accept_opportunity', {
		opportunity_id: oppId,
		choice_id: 'full'
	});
	else if (act === 'pin') await applyCommand('pin_opportunity', { opportunity_id: oppId }, { immediate: true });
	else if (act === 'dismiss') await applyCommand('accept_opportunity', {
		opportunity_id: oppId,
		choice_id: 'pass'
	}, { immediate: true });
}
registerActions({
	renderAll: (opts) => renderAll(opts),
	refreshActionsHub: () => refreshActionsHub(),
	refreshActionsHubIfStale: (force) => refreshActionsHubIfStale(Boolean(force)),
	refreshLocaleCatalog: () => refreshLocaleCatalog(),
	handleOpportunityAction: (act, oppId) => handleOpportunityAction(act, oppId)
});
