import { $, THEMES, getThemeLabel, isLightTheme, showToast, state, updateNotificationBadge } from './state.js';
import { esc, formatMonths } from './format.js';
import { humanizeEnum, icon, localizeCountryISO, localizeTimelineLabel, t } from './i18n_ui.js';
import { emptyState, resolveText } from './ui_kit.js';
import { TW, barFillClass, btnClass, cx, notifItemClass, pillClass } from './tw_classes.js';
import { getShortcutsHelpRows } from './shortcuts_registry.js';
import { buildTypologyEmblemSVG } from './render_viz.js';
// internal/webui/src/render_panels.ts
var rState = state;
function localizeActionProse(txt, ru) {
	const s = resolveText(txt, '');
	if (!ru || !s) return s;
	return s.replace(/\bLikely\b/g, t('act.odds_likely')).replace(/\bStretch\b/g, t('act.odds_stretch')).replace(/\bDream\b/g, t('act.odds_dream'));
}
export function renderKinship(contacts, copy, onOpenPersonDossier) {
	const el = $('kinship-list');
	if (!el) return;
	const ru = state.lang === 'ru';
	if (!contacts || !contacts.length) {
		el.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(copy.noContacts)}</div>`;
		return;
	}
	const darkMode = !isLightTheme(state.theme);
	el.innerHTML = contacts.slice(0, 6).map((c) => {
		const nm = c.full_name || c.name || '—';
		const rel = c.relation_label || humanizeEnum(c.relation);
		const agePart = c.age_years !== void 0 && c.age_years !== null ? ` · ${c.age_years}` : '';
		const aff = Math.round(c.affinity ?? c.strength ?? 0);
		const emb = Number(c.typology_fog_tier || 0) >= 2 && Array.isArray(c.typology_axes) && c.typology_axes.length === 4 ? `<span class="${TW.emblem24}" title="${esc(c.typology_archetype_name || c.typology_archetype || '')}">${buildTypologyEmblemSVG(c.typology_axes, null, darkMode)}</span>` : '';
		const statusTxt = c.alive ? `${aff}%` : ru ? 'Память' : 'Passed';
		const scoreCls = !c.alive ? cx(TW.muted, TW.smallNote) : aff >= 75 ? cx(TW.pos, TW.bold) : cx(TW.muted, TW.bold);
		const pid = c.entity_id || c.person_id || '';
		return `
    <div class="${cx(TW.bondRow, Boolean(pid) && TW.uPointer)}" ${pid ? `data-open-dossier="${esc(String(pid))}" role="button" tabindex="0"` : ''}>
      <div class="${TW.bondLeft}">
        ${emb}
        <div class="${TW.bondCopy}">
          <div class="${TW.bondName}">${esc(nm)}</div>
          <div class="${TW.bondSub}">${esc(rel)}${esc(agePart)}</div>
        </div>
      </div>
      <span class="${cx(TW.num, TW.bondScore, scoreCls)}">${esc(statusTxt)}</span>
    </div>`;
	}).join('');
	if (onOpenPersonDossier) el.querySelectorAll('[data-open-dossier]').forEach((row) => {
		const openFn = () => onOpenPersonDossier(Number(row.dataset.openDossier || 0));
		row.addEventListener('click', openFn);
		row.addEventListener('keydown', (e) => {
			const ke = e;
			if (ke.key === 'Enter' || ke.key === ' ') {
				ke.preventDefault();
				openFn();
			}
		});
	});
}
function resolveTimelineRoot(tl, byId) {
	let cur = tl;
	const seen = /* @__PURE__ */ new Set();
	while (cur && cur.parent_id && byId.has(cur.parent_id) && !seen.has(cur.id)) {
		seen.add(cur.id);
		cur = byId.get(cur.parent_id);
	}
	return cur && cur.id || tl && tl.id || '';
}
export function renderTimelines(timelines, onLoad) {
	const full = $('timeline-modal-list');
	const selA = $('diff-branch-a');
	const selB = $('diff-branch-b');
	const ru = state.lang === 'ru';
	const list = Array.isArray(timelines) ? timelines : [];
	const byId = /* @__PURE__ */ new Map();
	list.forEach((tl) => byId.set(tl.id, tl));
	const activeTl = byId.get(state.timelineId) || list[0];
	const activeRoot = activeTl ? resolveTimelineRoot(activeTl, byId) : '';
	const currentBranches = list.filter((tl) => resolveTimelineRoot(tl, byId) === activeRoot);
	const otherLives = list.filter((tl) => resolveTimelineRoot(tl, byId) !== activeRoot);
	const renderRows = (rows) => rows.map((tl) => {
		const active = tl.id === state.timelineId;
		const parentObj = tl.parent_id ? byId.get(tl.parent_id) : null;
		const parentName = parentObj ? parentObj.name || parentObj.id : '';
		const ageSub = `${formatMonths(tl.head_tick || 0, state.lang)}${parentName ? ` · ${t('tl.from')} ${parentName}` : ''}`;
		return `
      <div class="${cx(TW.branchRow, active && 'active')}">
        <div>
          <div class="${TW.bold}">${esc(tl.name || tl.id)} ${tl.is_ironman ? `<span class="${pillClass({ tone: 'crit' })}">${esc(ru ? 'Железная воля' : 'Ironman')}</span>` : ''}</div>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(ageSub)}</div>
        </div>
        ${active ? `<span class="${pillClass({ tone: 'accent' })}">${esc(t('tl.active'))}</span>` : `<button class="${btnClass()}" data-load-tl="${esc(tl.id)}" type="button">${esc(t('tl.switch'))}</button>`}
      </div>`;
	}).join('');
	if (full) full.innerHTML = `
      <div class="${TW.sectionTitle}">${esc(t('tl.current_branches'))}</div>
      <div class="${TW.compactList}">${renderRows(currentBranches) || `<div class="${cx(TW.muted, TW.smallNote)}">—</div>`}</div>
      ${otherLives.length ? `
        <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(t('tl.other_lives'))}</div>
        <div class="${TW.compactList}">${renderRows(otherLives)}</div>` : ''}`;
	if (selA && selB) {
		const opts = list.map((tl) => `<option value="${esc(tl.id)}">${esc(tl.name || tl.id)}</option>`).join('');
		const prevA = selA.value;
		const prevB = selB.value;
		selA.innerHTML = opts;
		selB.innerHTML = opts;
		if (list.some((tl) => tl.id === prevA)) selA.value = prevA;
		if (list.some((tl) => tl.id === prevB)) selB.value = prevB;
		else if (list.length > 1) selB.value = list[1].id;
	}
	if (full) full.querySelectorAll('[data-load-tl]').forEach((btn) => {
		btn.addEventListener('click', () => onLoad && onLoad(btn.dataset.loadTl || ''));
	});
}
export function renderTimelineDiff(diff) {
	const el = $('timeline-diff-result');
	if (!el) return;
	const ru = state.lang === 'ru';
	if (!diff || !diff.metrics || !diff.metrics.length) {
		el.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(t('tl.compare_empty'))}</div>`;
		return;
	}
	const tls = state.bundle && state.bundle.timelines || [];
	const byId = new Map(tls.map((tl) => [tl.id, tl.name || tl.id]));
	const lcaName = diff.lca_branch && byId.get(diff.lca_branch) || diff.lca_branch || '—';
	const rows = diff.metrics.map((m) => {
		const delta = Number(m.delta_ba ?? m.delta ?? 0);
		const cls = delta > 0 ? TW.pos : delta < 0 ? TW.neg : TW.muted;
		return `<tr>
      <td>${esc(humanizeEnum(m.metric))}</td>
      <td class="${TW.num}">${Number(m.value_a || 0).toFixed(2)}</td>
      <td class="${TW.num}">${Number(m.value_b || 0).toFixed(2)}</td>
      <td class="${cx(TW.num, cls)}">${delta >= 0 ? '+' : ''}${delta.toFixed(2)}</td>
    </tr>`;
	}).join('');
	el.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Общий предок' : 'Common ancestor')}: ${esc(lcaName)} · ${esc(formatMonths(diff.lca_tick || 0, state.lang))}</div>
    <div class="${TW.dataTableWrap}"><table class="${TW.dataTable}"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th class="${TW.num}">${esc(ru ? 'Ветка A' : 'Branch A')}</th><th class="${TW.num}">${esc(ru ? 'Ветка B' : 'Branch B')}</th><th class="${TW.num}">Δ</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}
var _oppActionHandler = null;
var _reopenDecisionHandler = null;
export function setNotificationHandlers({ onOppAction = null, onReopenDecision = null } = {}) {
	if (typeof onOppAction === 'function') _oppActionHandler = onOppAction;
	if (typeof onReopenDecision === 'function') _reopenDecisionHandler = onReopenDecision;
}
export function renderOpportunities(opps, copy, onOppAction) {
	if (typeof onOppAction === 'function') _oppActionHandler = onOppAction;
	const list = Array.isArray(opps) ? [...opps] : [];
	const ru = state.lang === 'ru';
	if (!(state.seenOppIds instanceof Set)) state.seenOppIds = /* @__PURE__ */ new Set();
	for (const o of list) {
		if (!o || !o.id) continue;
		if (!state.seenOppIds.has(o.id)) {
			state.seenOppIds.add(o.id);
			const titleTxt = resolveText(o.title, humanizeEnum(o.kind));
			showToast(`${ru ? 'Возможность' : 'Opportunity'}: ${titleTxt}`, false, 'milestone');
		}
	}
	updateNotificationBadge();
	const drawer = $('notif-drawer');
	if ($('notif-list') && (!drawer || !drawer.classList.contains('hidden'))) renderNotificationsDrawer(state.notifications, state.notifFilter, {
		opps: list,
		onOppAction: onOppAction || _oppActionHandler,
		onReopenDecision: _reopenDecisionHandler
	});
}
export function renderScenarioOptions(scenarios) {
	const sel = $('new-scenario-select');
	if (!sel || !Array.isArray(scenarios) || !scenarios.length) return;
	const ru = state.lang === 'ru';
	const prev = sel.value;
	const diffRu = {
		easy: 'Лёгкий',
		normal: 'Обычный',
		medium: 'Средний',
		hard: 'Сложный',
		extreme: 'Экстрим'
	};
	sel.innerHTML = `<option value="">${esc(ru ? 'Свободная песочница' : 'Free Sandbox Birth')}</option>` + scenarios.map((sc) => {
		const diffLbl = ru ? diffRu[String(sc.difficulty || '').toLowerCase()] || humanizeEnum(sc.difficulty) : humanizeEnum(sc.difficulty);
		return `<option value="${esc(sc.id)}">${esc(sc.title)} · ${esc(diffLbl)}</option>`;
	}).join('');
	if (scenarios.some((s) => s.id === prev)) sel.value = prev;
}
export function renderDynamicSettingsOptions() {
	const ru = state.lang === 'ru';
	const themeSel = $('set-theme');
	if (themeSel) {
		themeSel.innerHTML = THEMES.map((id) => `<option value="${esc(id)}">${esc(getThemeLabel(id, state.lang))}</option>`).join('');
		themeSel.value = state.theme;
	}
	const langSel = $('set-lang');
	if (langSel && Array.isArray(state.languages) && state.languages.length) {
		langSel.innerHTML = state.languages.map((code) => {
			const lbl = code === 'en' ? 'English · EN' : code === 'ru' ? 'Русский · RU' : code.toUpperCase();
			return `<option value="${esc(code)}">${esc(lbl)}</option>`;
		}).join('');
		langSel.value = state.lang;
	}
	const ccySel = $('set-currency');
	if (ccySel && Array.isArray(state.displayCurrencies) && state.displayCurrencies.length) {
		ccySel.innerHTML = state.displayCurrencies.map((code) => {
			const lbl = code === 'local' ? ru ? 'Местная валюта' : 'Local Currency' : code.toUpperCase();
			return `<option value="${esc(code)}">${esc(lbl)}</option>`;
		}).join('');
		ccySel.value = state.displayCurrency;
	}
	const unitsSel = $('set-units');
	if (unitsSel) {
		unitsSel.innerHTML = `<option value="metric">${esc(t('set.units_metric'))}</option><option value="imperial">${esc(t('set.units_imperial'))}</option>`;
		unitsSel.value = state.units || 'metric';
	}
	const cfSel = $('set-content-filter');
	if (cfSel) {
		cfSel.innerHTML = `<option value="standard">${esc(t('set.filter_standard'))}</option><option value="classroom">${esc(t('set.filter_classroom'))}</option>`;
		cfSel.value = state.contentFilter || 'standard';
	}
	const brSel = $('set-break-reminder');
	if (brSel) {
		brSel.innerHTML = [
			[0, ru ? 'Выкл.' : 'Off'],
			[45, ru ? 'Каждые 45 мин' : 'Every 45 min'],
			[60, ru ? 'Каждые 60 мин' : 'Every 60 min'],
			[90, ru ? 'Каждые 90 мин' : 'Every 90 min'],
			[120, ru ? 'Каждые 120 мин' : 'Every 120 min']
		].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
		brSel.value = String(state.breakReminderMinutes || 0);
	}
	const fsSel = $('set-font-scale');
	if (fsSel) fsSel.value = String(state.fontScale || 100);
	const psSel = $('set-play-speed');
	if (psSel) psSel.value = String(state.playSpeed || 1);
	const pbVal = state.displayPriceBasis || 'nominal';
	document.querySelectorAll('input[name="set_price_basis"]').forEach((r) => {
		r.checked = r.value === pbVal;
	});
	const setCheck = (id, val) => {
		const el = $(id);
		if (el) el.checked = val;
	};
	const setVal = (id, val) => {
		const el = $(id);
		if (el) el.value = val;
	};
	setCheck('set-frightening', Boolean(state.leaveOutFrightening));
	setCheck('set-pause-reflect', Boolean(state.pauseAndReflect));
	setCheck('set-hide-cards-auto', Boolean(state.hideDecisionCardsAuto));
	setCheck('set-tutorial-hints', Boolean(state.tutorialHintsEnabled));
	const cadEl = $('set-default-cadence');
	if (cadEl) {
		cadEl.innerHTML = [
			['1m', ru ? '1 месяц' : '1 Month'],
			['3m', ru ? '3 месяца' : '3 Months'],
			['12m', ru ? '12 месяцев' : '12 Months']
		].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
		cadEl.value = state.defaultCadence || '1m';
	}
	const stEl = $('set-storyteller-preset');
	if (stEl) {
		stEl.innerHTML = [
			['calm', ru ? 'Спокойный' : 'Calm'],
			['balanced', ru ? 'Сбалансированный' : 'Balanced'],
			['intense', ru ? 'Насыщенный' : 'Intense']
		].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
		stEl.value = state.storytellerPreset || 'balanced';
	}
	const pronEl = $('set-pronoun-policy');
	if (pronEl) {
		pronEl.innerHTML = [['current', ru ? 'Текущие местоимения' : 'Current Pronouns'], ['historical', ru ? 'Исторические местоимения' : 'Historical Pronouns']].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
		pronEl.value = state.pronounPolicy || 'current';
	}
	const apEl = $('set-autopilot-preset');
	if (apEl) {
		apEl.innerHTML = [
			['personality_driven', ru ? 'По характеру' : 'Personality-Driven'],
			['balanced', ru ? 'Сбалансированный' : 'Balanced'],
			['ambitious', ru ? 'Амбициозный' : 'Ambitious'],
			['cautious', ru ? 'Осторожный' : 'Cautious'],
			['underworld', ru ? 'Теневой' : 'Underworld']
		].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
		apEl.value = state.autopilotPreset || 'balanced';
	}
	const ms = state.autopilotMilestones || {};
	setCheck('set-ap-ms-marriage', ms.marriage_or_proposal !== false);
	setCheck('set-ap-ms-child', ms.child_birth_or_adoption !== false);
	setCheck('set-ap-ms-grad', ms.university_graduation !== false);
	setCheck('set-ap-ms-layoff', ms.layoff_or_termination !== false);
	setCheck('set-ap-ms-arrest', ms.arrest_indictment_audit !== false);
	setCheck('set-ap-ms-reloc', ms.international_relocation !== false);
	setCheck('set-ap-ms-illness', ms.chronic_illness_or_crisis !== false);
	setCheck('set-ap-ms-death', ms.death_or_heir_selection !== false);
	setCheck('set-audio-enabled', Boolean(state.audioEnabled));
	setVal('set-audio-master', String(state.masterVolume ?? 80));
	setVal('set-audio-music', String(state.musicVolume ?? 55));
	setVal('set-audio-sfx', String(state.sfxVolume ?? 65));
}
export function renderShortcutsHelpModal() {
	const body = $('shortcuts-body');
	if (!body) return;
	body.innerHTML = getShortcutsHelpRows(state.lang).map(([k, desc]) => `<div class="${TW.kvRow}"><kbd class="${TW.keycap}">${esc(k)}</kbd><span class="${TW.smallNote}">${esc(desc)}</span></div>`).join('');
}
var INTERNAL_WIRE_FIELD_RE = /^(?:seq|tick|idempotency_key)$/i;
function normalizeSchemaFieldType(f) {
	const raw = String(f && f.type || 'string').toLowerCase();
	if (raw === 'bool' || raw === 'boolean') return 'boolean';
	if (raw === 'money_minor') return 'money_minor';
	if (raw === 'entity_id') return 'entity_id';
	if (raw === 'int' || raw === 'integer') return 'int';
	if (raw === 'float' || raw === 'number') return 'float';
	return 'string';
}
function asObjArray(val) {
	return Array.isArray(val) ? val : null;
}
function resolveEntityOptionsForField(f) {
	const out = [];
	const seen = /* @__PURE__ */ new Set();
	const pushOpt = (val, label) => {
		const k = String(val ?? '').trim();
		if (!k || seen.has(k)) return;
		seen.add(k);
		out.push({
			value: k,
			label: String(label || k)
		});
	};
	if (f && Array.isArray(f.options) && f.options.length) {
		for (const o of f.options) if (o && typeof o === 'object') pushOpt(o.value ?? o.id, o.label ?? o.name ?? o.title ?? o.value ?? o.id);
		else pushOpt(o, o);
		return out;
	}
	const name = String(f && f.name || '').toLowerCase();
	const views = state && state.domainViews || {};
	const bundle = state && state.bundle || {};
	if (/(?:^|_)(?:target|person|heir|child|partner|spouse|contact|mentor|friend)_id$/.test(name)) {
		const lists = [
			asObjArray(views.social_hub && views.social_hub.contacts),
			asObjArray(bundle.kinship),
			asObjArray(views.family_tree && views.family_tree.members)
		];
		for (const lst of lists) {
			if (!lst) continue;
			for (const c of lst) {
				const id = c && (c.id ?? c.person_id ?? c.entity_id);
				if (id != null && id !== '') pushOpt(id, c.name || c.full_name || `#${id}`);
			}
		}
	} else if (/(?:^|_)(?:business|buyer_business|firm)_id$/.test(name)) {
		const lists = [asObjArray(views.businesses && views.businesses.items), asObjArray(bundle.businesses)];
		for (const lst of lists) {
			if (!lst) continue;
			for (const b of lst) {
				const id = b && (b.id ?? b.business_id);
				if (id != null && id !== '') pushOpt(id, b.name || b.title || `#${id}`);
			}
		}
	} else if (/(?:^|_)property_id$/.test(name)) {
		const housingItems = views.housing && Array.isArray(views.housing.items) ? views.housing.items.filter((i) => i && i.kind === 'property') : [];
		const sanctMeta = views.sanctuary && views.sanctuary.meta;
		const lists = [housingItems, asObjArray(sanctMeta && sanctMeta.properties)];
		for (const lst of lists) {
			if (!lst) continue;
			for (const p of lst) {
				const id = p && (p.id ?? p.property_id);
				if (id != null && id !== '') pushOpt(id, p.name || p.label || `#${id}`);
			}
		}
	} else if (/(?:^|_)loan_id$/.test(name)) {
		const housingLoans = views.housing && Array.isArray(views.housing.items) ? views.housing.items.filter((i) => i && i.kind === 'loan') : [];
		const lists = [asObjArray(views.loans && views.loans.items), housingLoans];
		for (const lst of lists) {
			if (!lst) continue;
			for (const l of lst) {
				const id = l && (l.id ?? l.loan_id);
				if (id != null && id !== '') pushOpt(id, l.label || l.name || l.kind || `#${id}`);
			}
		}
	} else if (/(?:^|_)market_id$/.test(name)) {
		const lists = [asObjArray(state && state.fullMarkets), asObjArray(bundle.markets)];
		for (const lst of lists) {
			if (!lst) continue;
			for (const m of lst) {
				const id = m && (m.id ?? m.market_id);
				if (id != null && id !== '') pushOpt(id, m.name || m.symbol || `#${id}`);
			}
		}
	} else if (/(?:^|_)pet_id$/.test(name)) {
		const idView = views.identity;
		const idMeta = idView && idView.meta;
		const pets = asObjArray(idMeta && idMeta.pets || idView && idView.pets) || [];
		for (const p of pets) {
			const id = p && (p.id ?? p.pet_id);
			if (id != null && id !== '') pushOpt(id, p.name || p.species || `#${id}`);
		}
	} else if (/(?:^|_)city_id$/.test(name)) {
		const lists = [asObjArray(views.mobility && views.mobility.cities), asObjArray(state && state.globalCityResults)];
		for (const lst of lists) {
			if (!lst) continue;
			for (const c of lst) {
				const id = c && (c.city_id ?? c.id);
				if (id != null && id !== '') pushOpt(id, c.name || c.city_name || `#${id}`);
			}
		}
		const ov = bundle.overview;
		if (ov && ov.city_id) pushOpt(ov.city_id, ov.city_name || ov.city || `#${ov.city_id}`);
	}
	return out;
}
function parseSchemaFieldValue(raw, typ) {
	if (typ === 'boolean') return {
		present: true,
		valid: true,
		value: Boolean(raw)
	};
	const s = String(raw ?? '').trim();
	if (s === '') return {
		present: false,
		valid: true,
		value: void 0
	};
	if (typ === 'int' || typ === 'entity_id') {
		const n = Number(s);
		if (!Number.isFinite(n) || !Number.isInteger(n)) return {
			present: true,
			valid: false,
			value: void 0
		};
		return {
			present: true,
			valid: true,
			value: Math.trunc(n)
		};
	}
	if (typ === 'float') {
		const n = Number(s);
		if (!Number.isFinite(n)) return {
			present: true,
			valid: false,
			value: void 0
		};
		return {
			present: true,
			valid: true,
			value: n
		};
	}
	if (typ === 'money_minor') {
		const n = Number(s);
		if (!Number.isFinite(n)) return {
			present: true,
			valid: false,
			value: void 0
		};
		return {
			present: true,
			valid: true,
			value: Math.round(n * 100)
		};
	}
	return {
		present: true,
		valid: true,
		value: s
	};
}
export function renderCommandSchemaForm(cmdObj, onPayloadChange, presetPayload = null, hubItem = null) {
	const wrap = $('cmd-schema-form');
	if (!wrap) return;
	const ru = state.lang === 'ru';
	const hasPreset = Boolean(presetPayload && typeof presetPayload === 'object' && Object.keys(presetPayload).length > 0);
	rState.selectedCmdPayload = hasPreset && presetPayload ? { ...presetPayload } : {};
	rState.selectedCmdValid = true;
	if (hubItem && !hubItem.cmdType && hubItem.intentId) {
		wrap.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Откроет соответствующий раздел управления.' : 'Opens the matching workspace panel or dialog.')}</div>`;
		return;
	}
	if (hasPreset) {
		wrap.innerHTML = hubItem && hubItem.costText ? `<div class="${TW.chipRow}"><span class="${pillClass({ extra: TW.num })}">${esc(hubItem.costText)}</span></div>` : '';
		return;
	}
	const fields = (cmdObj && cmdObj.fields || []).filter((f) => {
		if (!f || !f.name) return false;
		if (INTERNAL_WIRE_FIELD_RE.test(String(f.name)) && !f.required) return false;
		return true;
	});
	if (!fields.length) {
		wrap.innerHTML = '';
		return;
	}
	wrap.innerHTML = `${fields.map((f, idx) => {
		const fid = `schema-f-${idx}`;
		const typ = normalizeSchemaFieldType(f);
		const label = f.title || humanizeEnum(f.name);
		const req = f.required ? ' *' : '';
		const reqAttr = f.required ? ' data-sf-required="1" required' : ' data-sf-required="0"';
		const minAttr = f.min !== void 0 && f.min !== null && f.min !== '' ? ` data-sf-min="${esc(String(f.min))}"` : '';
		const maxAttr = f.max !== void 0 && f.max !== null && f.max !== '' ? ` data-sf-max="${esc(String(f.max))}"` : '';
		if (typ === 'boolean') {
			const defBool = f.default === true || f.default === 'true';
			return `<label class="${TW.schemaFieldInline}" for="${fid}">
        <input id="${fid}" type="checkbox" data-sf-name="${esc(f.name)}" data-sf-type="boolean" data-sf-label="${esc(label)}" ${defBool ? 'checked' : ''}>
        <span>${esc(label)}${req}</span>
      </label>`;
		}
		if (Array.isArray(f.enum) && f.enum.length) {
			const defVal = f.default !== void 0 && f.default !== null && f.default !== '' ? String(f.default) : String(f.enum[0]);
			const opts = f.enum.map((v) => {
				const sv = String(v);
				return `<option value="${esc(sv)}" ${sv === defVal ? 'selected' : ''}>${esc(localizeActionProse(humanizeEnum(sv), ru))}</option>`;
			}).join('');
			return `<div class="${TW.schemaField}">
        <label class="${TW.fieldLabel}" for="${fid}">${esc(label)}${req}</label>
        <select id="${fid}" class="${TW.textInput}" data-sf-name="${esc(f.name)}" data-sf-type="${esc(typ)}" data-sf-label="${esc(label)}"${reqAttr}>${opts}</select>
      </div>`;
		}
		if (typ === 'entity_id' || /_id$/i.test(String(f.name || ''))) {
			const entityOpts = resolveEntityOptionsForField(f);
			if (entityOpts.length) {
				const defVal = f.default !== void 0 && f.default !== null && f.default !== '' ? String(f.default) : f.required ? entityOpts[0].value : '';
				const opts = (f.required ? '' : `<option value="">${esc(ru ? '— Не выбрано —' : '— Select —')}</option>`) + entityOpts.map((o) => `<option value="${esc(o.value)}" ${o.value === defVal ? 'selected' : ''}>${esc(o.label)}</option>`).join('');
				return `<div class="${TW.schemaField}">
          <label class="${TW.fieldLabel}" for="${fid}">${esc(label)}${req}</label>
          <select id="${fid}" class="${TW.textInput}" data-sf-name="${esc(f.name)}" data-sf-type="${esc(typ)}" data-sf-label="${esc(label)}"${reqAttr}>${opts}</select>
        </div>`;
			}
			if (typ === 'entity_id') {
				const defVal = f.default !== void 0 && f.default !== null ? String(f.default) : '';
				return `<div class="${TW.schemaField}">
          <label class="${TW.fieldLabel}" for="${fid}">${esc(label)}${req}</label>
          <input id="${fid}" class="${TW.textInput}" type="number" step="1" min="1" data-sf-name="${esc(f.name)}" data-sf-type="entity_id" data-sf-label="${esc(label)}"${reqAttr}${minAttr || ' data-sf-min="1"'}${maxAttr} value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || (ru ? 'ID объекта' : 'Entity ID'))}">
        </div>`;
			}
		}
		if (typ === 'money_minor') {
			const defMinor = f.default !== void 0 && f.default !== null && f.default !== '' ? Number(f.default) : NaN;
			const defMajor = Number.isFinite(defMinor) ? String(defMinor / 100) : '';
			const minMajor = f.min !== void 0 && f.min !== null && f.min !== '' ? Number(f.min) / 100 : 0;
			const maxMajorAttr = f.max !== void 0 && f.max !== null && f.max !== '' ? ` max="${esc(String(Number(f.max) / 100))}"` : '';
			return `<div class="${TW.schemaField}">
        <label class="${TW.fieldLabel}" for="${fid}">${esc(label)}${req}</label>
        <input id="${fid}" class="${TW.textInput}" type="number" step="0.01" min="${esc(String(minMajor))}"${maxMajorAttr} data-sf-name="${esc(f.name)}" data-sf-type="money_minor" data-sf-label="${esc(label)}"${reqAttr}${minAttr || ' data-sf-min="0"'}${maxAttr} value="${esc(defMajor)}" placeholder="${esc(f.placeholder || f.description || '0.00')}">
      </div>`;
		}
		if (typ === 'int' || typ === 'float') {
			const step = typ === 'int' ? '1' : 'any';
			const defVal = f.default !== void 0 && f.default !== null ? String(f.default) : '';
			const htmlMin = f.min !== void 0 && f.min !== null && f.min !== '' ? ` min="${esc(String(f.min))}"` : '';
			const htmlMax = f.max !== void 0 && f.max !== null && f.max !== '' ? ` max="${esc(String(f.max))}"` : '';
			return `<div class="${TW.schemaField}">
        <label class="${TW.fieldLabel}" for="${fid}">${esc(label)}${req}</label>
        <input id="${fid}" class="${TW.textInput}" type="number" step="${step}"${htmlMin}${htmlMax} data-sf-name="${esc(f.name)}" data-sf-type="${esc(typ)}" data-sf-label="${esc(label)}"${reqAttr}${minAttr}${maxAttr} value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || '')}">
      </div>`;
		}
		const defVal = f.default !== void 0 && f.default !== null ? String(f.default) : '';
		return `<div class="${TW.schemaField}">
      <label class="${TW.fieldLabel}" for="${fid}">${esc(label)}${req}</label>
      <input id="${fid}" class="${TW.textInput}" type="text" data-sf-name="${esc(f.name)}" data-sf-type="string" data-sf-label="${esc(label)}"${reqAttr} value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || '')}">
    </div>`;
	}).join('')}<div id="cmd-schema-validation" class="${cx(TW.neg, TW.smallNote, 'hidden')}"></div>`;
	const syncFromForm = (notify = true) => {
		const obj = {};
		const errors = [];
		wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
			const name = inp.dataset.sfName || '';
			const typ = inp.dataset.sfType || 'string';
			const lbl = inp.dataset.sfLabel || name;
			const isReq = inp.dataset.sfRequired === '1';
			const parsed = parseSchemaFieldValue(typ === 'boolean' ? Boolean(inp.checked) : inp.value, typ);
			if (!parsed.present) {
				if (isReq) errors.push(ru ? `Заполните поле «${lbl}»` : `${lbl} is required`);
				return;
			}
			if (!parsed.valid) {
				errors.push(ru ? `Некорректное значение в поле «${lbl}»` : `Invalid value for ${lbl}`);
				return;
			}
			if (typ === 'int' || typ === 'float' || typ === 'money_minor' || typ === 'entity_id') {
				const numVal = Number(parsed.value);
				if (inp.dataset.sfMin !== void 0 && inp.dataset.sfMin !== '') {
					const minV = Number(inp.dataset.sfMin);
					if (Number.isFinite(minV) && numVal < minV) {
						const dispMin = typ === 'money_minor' ? (minV / 100).toFixed(2) : String(minV);
						errors.push(ru ? `Поле «${lbl}» должно быть не меньше ${dispMin}` : `${lbl} must be at least ${dispMin}`);
						return;
					}
				}
				if (inp.dataset.sfMax !== void 0 && inp.dataset.sfMax !== '') {
					const maxV = Number(inp.dataset.sfMax);
					if (Number.isFinite(maxV) && numVal > maxV) {
						const dispMax = typ === 'money_minor' ? (maxV / 100).toFixed(2) : String(maxV);
						errors.push(ru ? `Поле «${lbl}» должно быть не больше ${dispMax}` : `${lbl} must be at most ${dispMax}`);
						return;
					}
				}
			}
			if (name) obj[name] = parsed.value;
		});
		rState.selectedCmdPayload = obj;
		rState.selectedCmdValid = errors.length === 0;
		const valBox = wrap.querySelector('#cmd-schema-validation') || $('cmd-schema-validation');
		if (valBox) {
			valBox.textContent = errors[0] || '';
			valBox.classList.toggle('hidden', errors.length === 0);
		}
		const applyBtn = $('btn-cmd-apply');
		if (applyBtn && errors.length > 0) applyBtn.disabled = true;
		if (notify && onPayloadChange) onPayloadChange();
	};
	syncFromForm(false);
	wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
		inp.addEventListener('input', () => syncFromForm(true));
		inp.addEventListener('change', () => syncFromForm(true));
	});
}
export function renderStructuredPreview(prev) {
	const box = $('cmd-preview-box');
	const applyBtn = $('btn-cmd-apply');
	if (!box) return;
	const ru = state.lang === 'ru';
	if (!prev) {
		if (applyBtn) applyBtn.disabled = true;
		box.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(t('act.select_prompt'))}</div>`;
		return;
	}
	const ok = prev.valid === true && rState.selectedCmdValid !== false;
	if (applyBtn) applyBtn.disabled = !ok;
	const deltas = Array.isArray(prev.guaranteed_deltas) ? prev.guaranteed_deltas : [];
	const odds = prev.odds;
	const rawOdds = odds && odds.final_odds !== void 0 ? Math.round(Number(odds.final_odds) * 100) : null;
	const showOdds = rawOdds !== null && rawOdds < 100;
	const oddsTier = rawOdds === null ? '' : rawOdds >= 70 ? t('act.odds_likely') : rawOdds >= 35 ? t('act.odds_stretch') : t('act.odds_dream');
	const errMsg = localizeActionProse(prev.error_text || prev.error || '', ru);
	const summaryTxt = localizeActionProse(prev.summary || '', ru);
	if (ok && prev.intentOnly && !deltas.length && !showOdds && !errMsg) {
		box.innerHTML = '';
		return;
	}
	const effectChips = deltas.slice(0, 6).map((d) => {
		const rec = typeof d === 'object' && d !== null ? d : {};
		const lblObj = rec.label;
		const lblKey = lblObj && typeof lblObj === 'object' && 'key' in lblObj && typeof lblObj.key === 'string' ? lblObj.key : void 0;
		const lbl = localizeActionProse(resolveText(rec.label, humanizeEnum(lblKey)), ru);
		const rawDelta = String(rec.delta || rec.after || '').trim();
		const isNeg = rawDelta.startsWith('-');
		return `<span class="${pillClass({ tone: isNeg ? 'warn' : 'pos' })}">${esc(lbl)}: <strong>${esc(rawDelta || '—')}</strong></span>`;
	}).join('');
	box.innerHTML = `
    <div class="${cx(TW.previewCard, ok ? TW.previewOk : TW.previewBlocked)}">
      ${!ok || showOdds ? `
      <div class="${TW.sectionHeaderRow}">
        ${!ok ? `<span class="${pillClass({ tone: 'crit' })}">${esc(t('act.blocked'))}</span>` : '<span></span>'}
        ${showOdds ? `<span class="${pillClass({
		tone: 'accent',
		extra: TW.num
	})}">${esc(t('act.odds'))}: ${rawOdds}% · ${esc(oddsTier)}</span>` : ''}
      </div>` : ''}
      ${errMsg ? `<div class="${cx(TW.neg, TW.smallNote)}">${esc(errMsg)}</div>` : ''}
      ${summaryTxt ? `<div class="${TW.smallNote}">${esc(summaryTxt)}</div>` : ''}
      ${effectChips ? `<div class="${TW.chipRow}">${effectChips}</div>` : !errMsg && !summaryTxt ? `<div class="${cx(TW.muted, TW.smallNote)}">${ok ? esc(ru ? 'Готово к выполнению.' : 'Ready to execute.') : ''}</div>` : ''}
    </div>`;
}
export function renderCommandCatalog(filter, onSelect, onQuickRun = null) {
	const q = (filter || '').trim().toLowerCase();
	const ru = state.lang === 'ru';
	const hub = state.actionsHubData;
	const catTabsEl = $('cmd-cat-tabs');
	const toggleBtn = $('btn-cmd-toggle-locked');
	const el = $('cmd-list');
	if (!el) return;
	const cmdMap = new Map((state.commands || []).map((c) => [c.type, c]));
	let allItems = [];
	let cats = [];
	if (hub && Array.isArray(hub.items) && hub.items.length) {
		allItems = hub.items.filter((it) => it.visibility !== 'hidden').map((it) => ({
			key: it.id || it.cmd_type || '',
			cmdType: it.cmd_type || '',
			intentId: it.intent_id || '',
			title: localizeActionProse(it.title || humanizeEnum(it.cmd_type || it.id), ru),
			subtitle: localizeActionProse(it.subtitle || it.description || '', ru),
			category: it.category || 'general',
			catTitle: it.cat_title || humanizeEnum(it.category),
			available: Boolean(it.available),
			visibility: it.visibility || (it.available ? 'show' : 'locked'),
			lockReason: localizeActionProse(it.lock_reason || it.status_note || '', ru),
			costText: it.cost_text || '',
			payload: it.payload || null
		}));
		const hubMeta = hub.meta;
		cats = hubMeta && Array.isArray(hubMeta.categories) ? hubMeta.categories : [];
	} else allItems = (state.commands || []).map((c) => ({
		key: c.type,
		cmdType: c.type,
		title: localizeActionProse(c.title || humanizeEnum(c.type), ru),
		subtitle: localizeActionProse(c.description || '', ru),
		category: c.category || 'general',
		catTitle: c.category_label || humanizeEnum(c.category),
		available: c.available !== false,
		visibility: c.available === false ? 'locked' : 'show',
		lockReason: localizeActionProse(c.lock_reason || '', ru),
		costText: '',
		payload: null
	}));
	const availCount = allItems.filter((i) => i.available).length;
	const lockedCount = allItems.filter((i) => !i.available).length;
	if (toggleBtn) {
		toggleBtn.classList.toggle('active-toggle', Boolean(state.actionsHubShowLocked));
		toggleBtn.innerHTML = `${icon('lock', TW.icoXs)} ${esc(t('act.show_locked'))} (${lockedCount})`;
	}
	if (catTabsEl) {
		const activeCat = state.actionsHubCategory || 'all';
		catTabsEl.innerHTML = [`<button class="${cx(TW.filterPill, activeCat === 'all' && 'active')}" data-hub-cat="all" type="button">${esc(t('act.available_now'))} (${availCount})</button>`, ...cats.map((c) => {
			const cnt = state.actionsHubShowLocked ? c.ready_count + c.locked_count : c.ready_count;
			if (cnt <= 0 && !state.actionsHubShowLocked) return '';
			return `<button class="${cx(TW.filterPill, activeCat === c.id && 'active')}" data-hub-cat="${esc(c.id)}" type="button">${esc(c.title)} (${cnt})</button>`;
		})].join('');
		catTabsEl.querySelectorAll('[data-hub-cat]').forEach((btn) => {
			btn.addEventListener('click', () => {
				state.actionsHubCategory = btn.dataset.hubCat || 'all';
				renderCommandCatalog(filter, onSelect, onQuickRun);
			});
		});
	}
	const activeCat = state.actionsHubCategory || 'all';
	const filtered = allItems.filter((it) => {
		if (!state.actionsHubShowLocked && !it.available) return false;
		if (activeCat !== 'all' && it.category !== activeCat) return false;
		if (!q) return true;
		return it.title.toLowerCase().includes(q) || it.subtitle.toLowerCase().includes(q) || it.cmdType.toLowerCase().includes(q) || it.catTitle.toLowerCase().includes(q);
	});
	if (q && filtered.length < 5) {
		const seenCmds = new Set(filtered.map((f) => f.cmdType));
		(state.commands || []).forEach((c) => {
			if (seenCmds.has(c.type)) return;
			if (!state.actionsHubShowLocked && c.available === false) return;
			if (c.type.toLowerCase().includes(q) || c.title && c.title.toLowerCase().includes(q) || c.category_label && c.category_label.toLowerCase().includes(q)) filtered.push({
				key: c.type,
				cmdType: c.type,
				title: localizeActionProse(c.title || humanizeEnum(c.type), ru),
				subtitle: localizeActionProse(c.description || '', ru),
				category: c.category || 'general',
				catTitle: c.category_label || humanizeEnum(c.category),
				available: c.available !== false,
				visibility: c.available === false ? 'locked' : 'show',
				lockReason: localizeActionProse(c.lock_reason || '', ru),
				costText: '',
				payload: null
			});
		});
	}
	const footerMeta = $('cmd-footer-meta');
	if (footerMeta) footerMeta.textContent = ru ? `${filtered.length} из ${allItems.length}` : `${filtered.length} of ${allItems.length}`;
	const selHub = state.selectedHubItem;
	el.innerHTML = filtered.map((c) => {
		const selected = selHub ? selHub.key === c.key : Boolean(c.cmdType && c.cmdType === state.selectedCmd);
		return `
      <div class="${cx(TW.cmdItem, selected && 'selected', !c.available && 'is-locked')}" data-cmd-key="${esc(c.key)}" data-cmd="${esc(c.cmdType)}" role="button" tabindex="0">
        <div class="${TW.cmdItemRow}">
          <div class="${TW.cmdItemCopy}">
            <span class="${cx(TW.cmdItemTitle, TW.bold)}" title="${esc(c.title)}">${esc(c.title)}</span>
            <div class="${cx(TW.muted, TW.smallNote, TW.cmdItemMeta)}">${esc(c.catTitle)}${c.costText ? ` · ${esc(c.costText)}` : ''}${c.lockReason && !c.available ? ` · ${esc(c.lockReason)}` : ''}</div>
          </div>
          ${c.available ? '' : `<span class="${pillClass()}">${icon('lock', TW.icoXs)}</span>`}
        </div>
      </div>`;
	}).join('') || emptyState({
		iconId: 'i-search',
		title: t('act.no_matches')
	});
	if (selHub && !filtered.some((x) => x.key === selHub.key)) {
		state.selectedHubItem = null;
		state.selectedCmd = '';
		rState.selectedCmdPayload = {};
		const selTitle = $('cmd-selected-title');
		if (selTitle) selTitle.textContent = t('act.select_prompt');
		const selDesc = $('cmd-selected-desc');
		if (selDesc) selDesc.textContent = '';
		const selBadge = $('cmd-selected-badge');
		if (selBadge) selBadge.classList.add('hidden');
		const schemaForm = $('cmd-schema-form');
		if (schemaForm) schemaForm.innerHTML = '';
		const applyBtn = $('btn-cmd-apply');
		if (applyBtn) {
			applyBtn.disabled = true;
			applyBtn.textContent = t('act.execute');
		}
		renderStructuredPreview(null);
	}
	el.querySelectorAll('.cmd-item').forEach((item) => {
		const pick = () => {
			const picked = filtered.find((x) => x.key === item.dataset.cmdKey) || filtered.find((x) => x.cmdType === item.dataset.cmd);
			if (!picked) return;
			state.selectedCmd = picked.cmdType;
			state.selectedHubItem = picked;
			const isIntentOnly = !picked.cmdType && Boolean(picked.intentId);
			const cmdObj = cmdMap.get(picked.cmdType) || {
				type: picked.cmdType,
				title: picked.title,
				fields: []
			};
			const selTitle = $('cmd-selected-title');
			if (selTitle) selTitle.textContent = picked.title;
			const selDesc = $('cmd-selected-desc');
			if (selDesc) selDesc.textContent = picked.subtitle || picked.lockReason || '';
			const badge = $('cmd-selected-badge');
			if (badge) {
				if (!picked.available) {
					badge.classList.remove('hidden');
					badge.className = pillClass({ tone: 'crit' });
					badge.textContent = picked.lockReason || t('act.blocked');
				} else {
					badge.classList.add('hidden');
					badge.textContent = '';
				}
			}
			const applyBtn = $('btn-cmd-apply');
			if (applyBtn) {
				applyBtn.textContent = isIntentOnly ? ru ? 'Открыть раздел' : 'Open Panel' : t('act.execute');
				applyBtn.disabled = !picked.available || !picked.cmdType && !picked.intentId;
			}
			renderCommandSchemaForm(cmdObj, onSelect, picked.payload, picked);
			renderCommandCatalog(filter, onSelect, onQuickRun);
			if (picked.cmdType && picked.available && onSelect) onSelect();
			else if (isIntentOnly && picked.available) renderStructuredPreview({
				valid: true,
				intentOnly: true
			});
			else renderStructuredPreview({
				valid: false,
				error_text: picked.available ? '' : picked.lockReason || t('act.blocked')
			});
		};
		item.addEventListener('click', () => pick());
		item.addEventListener('dblclick', () => {
			pick();
			const picked = filtered.find((x) => x.key === item.dataset.cmdKey) || filtered.find((x) => x.cmdType === item.dataset.cmd);
			if (picked && picked.available && onQuickRun) onQuickRun(picked);
		});
		item.addEventListener('keydown', (e) => {
			const ke = e;
			if (ke.key === 'Enter' || ke.key === ' ') {
				ke.preventDefault();
				pick();
			}
		});
	});
	if (!state.selectedHubItem && !state.selectedCmd && filtered.length > 0) {
		const firstEl = el.querySelector('.cmd-item:not(.is-locked)') || el.querySelector('.cmd-item');
		if (firstEl) firstEl.click();
	}
}
function localizeTimelineName(s, ru) {
	const raw = String(s || '').replace(/^Random\s*·\s*Whole World$/i, ru ? 'Случайная · Весь мир' : 'Random · Whole World').replace(/^Random\s*·\s*/i, ru ? 'Случайная · ' : 'Random · ');
	return localizeTimelineLabel(raw, ru ? 'ru' : 'en');
}
export function renderMainMenu(timelines, bundle, opts = {}) {
	const prev = $('main-menu-resume-preview');
	const ru = state.lang === 'ru';
	const ov = bundle && bundle.overview || {};
	const list = Array.isArray(timelines) ? timelines : [];
	const latest = list.find((tl) => tl.id === state.timelineId) || list[0] || null;
	const name = latest && latest.character_name || ov.full_name || latest && localizeTimelineName(latest.name, ru) || (ru ? 'Текущая жизнь' : 'Current Life');
	const loc = [latest && latest.city || ov.city_name, latest && latest.country || ov.country_name || (ov.country_iso3 ? localizeCountryISO(ov.country_iso3, '', state.lang) : '')].filter(Boolean).join(', ');
	const dateStr = latest && latest.year ? `${latest.year}-${String(latest.month || 1).padStart(2, '0')}` : String(ov.date || '').replace(/\s*\([^)]*\)/g, '').trim();
	const nwStr = latest && latest.net_worth_display || ov.net_worth_reserve && ov.net_worth_reserve.formatted || '';
	const genNum = Number(latest && latest.generation || ov.generation || 1);
	const agePart = ov.age_years !== void 0 ? `${ru ? 'Возраст' : 'Age'} ${Math.floor(Number(ov.age_years))}` : '';
	if (prev) prev.innerHTML = `
      <div class="${TW.mainMenuResumeMeta}">
        <div class="${TW.kvRow}">
          <span class="${TW.sectionTitle}">${esc(t('menu.continue'))}</span>
          <span class="${pillClass({
		tone: 'pos',
		extra: TW.num
	})}">${esc(ru ? `Пок. ${genNum}` : `Gen ${genNum}`)}</span>
        </div>
        <div class="${TW.mainMenuResumeName}">${esc(name)}</div>
        <div class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc([
		agePart,
		dateStr,
		loc,
		nwStr
	].filter(Boolean).join(' · ') || (ru ? 'Активная сессия' : 'Active Session'))}</div>
      </div>`;
	const wkEl = $('main-menu-weekly-card');
	if (wkEl) {
		const wk = opts.weekly || state.weeklySummary || null;
		const wkId = wk && wk.week_id || '2026-W52';
		const wkTitle = wk && wk.title || (ru ? 'Испытание недели' : 'Weekly Shared-Seed Challenge');
		const wkCode = wk && wk.code || '';
		wkEl.innerHTML = `
      <div class="${TW.sectionHeaderRow}">
        <span class="${TW.sectionTitle}">${esc(t('menu.weekly'))}</span>
        <span class="${pillClass({
			tone: 'warn',
			extra: TW.num
		})}">${esc(wkId)}</span>
      </div>
      <div class="${TW.mainMenuSerifTitle}">${esc(wkTitle)}</div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Единый детерминированный сид для сравнения стратегий.' : 'Shared deterministic seed for comparing strategies.')}</div>
      <div class="${cx(TW.kvRow, TW.dividerTop)}">
        <span class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(wkCode ? wkCode.slice(0, 18) : ru ? 'Общий сид' : 'Shared Seed')}</span>
        <button class="${btnClass({ compact: true })}" data-menu-start-weekly type="button">${esc(ru ? 'Начать' : 'Start')}</button>
      </div>`;
		const wkBtn = wkEl.querySelector('[data-menu-start-weekly]');
		if (wkBtn && opts.onStartWeekly) wkBtn.addEventListener('click', () => opts.onStartWeekly && opts.onStartWeekly());
	}
	const legEl = $('main-menu-legacy-card');
	if (legEl) {
		const hofItems = Array.isArray(opts.hof) ? opts.hof.slice(0, 3) : [];
		const rowsHtml = hofItems.length ? hofItems.map((h) => `
          <div class="${cx(TW.kvRow, TW.mainMenuLegacyRow)}">
            <div>
              <div class="${cx(TW.bold, TW.smallNote)}">${esc(h.full_name || h.name || '—')}</div>
              <div class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(h.lifespan || (h.age_years ? `${h.age_years}${ru ? 'л' : 'y'}` : ''))}</div>
            </div>
            <span class="${cx(TW.num, TW.pos, TW.smallNote, TW.bold)}">${esc(h.net_worth_display || h.final_nw || '')}</span>
          </div>`).join('') : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Завершённые жизни и династии появятся в Зале славы.' : 'Completed lives and dynasties are recorded in the Hall of Fame.')}</div>`;
		legEl.innerHTML = `
      <div class="${TW.sectionHeaderRow}">
        <span class="${TW.sectionTitle}">${esc(t('menu.legacy'))}</span>
        <span class="${cx(TW.muted, TW.smallNote, TW.num)}">${hofItems.length ? `${hofItems.length} ${esc(ru ? 'недавн.' : 'recent')}` : esc(ru ? 'Летопись' : 'Ledger')}</span>
      </div>
      <div class="${TW.formStack}">${rowsHtml}</div>`;
	}
	const savesEl = $('main-menu-saves-list');
	if (savesEl) {
		if (!list.length) savesEl.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(t('save_load.empty'))}</div>`;
		else {
			savesEl.innerHTML = list.slice(0, 4).map((tl) => {
				const isActive = tl.id === state.timelineId;
				const rawName = String(tl.name || '').trim();
				const isGenericTlName = !rawName || /^(main|root|primary|new life|random life|custom birth|timeline|life|fork|br\d+\b)/i.test(rawName) || rawName === tl.id;
				const tlNameLoc = localizeTimelineName(rawName, ru);
				const charName = tl.character_name || tlNameLoc || tl.id;
				const cardTitle = !isGenericTlName && tlNameLoc ? tlNameLoc : charName;
				const tlLoc = [tl.city, tl.country].filter(Boolean).join(', ');
				const dateBit = tl.year ? `${tl.year}-${String(tl.month || 1).padStart(2, '0')}` : formatMonths(tl.head_tick || 0, state.lang);
				return `
          <div class="${cx(TW.saveCard, isActive && 'is-active')}">
            <div class="${TW.kvRow}">
              <div class="${TW.mainMenuSaveCopy}">
                <strong class="pill-trunc max-w-full min-w-0 overflow-hidden text-ellipsis whitespace-nowrap" title="${esc(cardTitle)}"><span class="${TW.pillTruncText}">${esc(cardTitle)}</span></strong>
                <div class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc([
					tlLoc,
					dateBit,
					tl.net_worth_display
				].filter(Boolean).join(' · '))}</div>
              </div>
              ${isActive ? `<span class="${pillClass({ tone: 'accent' })}">${esc(t('tl.active'))}</span>` : `<button class="${btnClass({
					variant: 'primary',
					compact: true
				})}" data-menu-load-tl="${esc(tl.id)}" type="button">${esc(ru ? 'Загрузить' : 'Load')}</button>`}
            </div>
          </div>`;
			}).join('');
			if (opts.onLoadTimeline) savesEl.querySelectorAll('[data-menu-load-tl]').forEach((btn) => {
				btn.addEventListener('click', () => opts.onLoadTimeline && opts.onLoadTimeline(btn.dataset.menuLoadTl || ''));
			});
		}
	}
}
export function renderSaveLoadModal(timelines, activeId, handlers = {}) {
	const body = $('save-load-body');
	if (!body) return;
	const ru = state.lang === 'ru';
	const list = Array.isArray(timelines) ? timelines : [];
	const folderBtn = $('btn-sl-open-folder');
	if (folderBtn) {
		const canOpenFolder = typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.openSaveFolder === 'function';
		folderBtn.classList.toggle('hidden', !canOpenFolder);
	}
	const filter = state.saveLoadFilter || 'all';
	const query = String(state.saveLoadSearch || '').trim().toLowerCase();
	document.querySelectorAll('[data-sl-filter]').forEach((btn) => {
		btn.classList.toggle('active', btn.dataset.slFilter === filter);
	});
	if (!list.length) {
		body.innerHTML = emptyState({
			iconId: 'i-folder-open',
			title: t('save_load.empty')
		});
		return;
	}
	const filtered = list.filter((tl) => {
		const kind = String(tl.save_kind || '').toLowerCase();
		const isBranch = Boolean(tl.parent_id);
		if (filter === 'manual' && kind !== 'manual' && kind !== 'quick_save') return false;
		if (filter === 'auto' && kind !== 'auto' && kind !== 'autosave') return false;
		if (filter === 'branch' && !isBranch && kind !== 'branch') return false;
		if (filter === 'ironman' && !tl.is_ironman) return false;
		if (!query) return true;
		return `${tl.character_name || ''} ${tl.name || ''} ${tl.city || ''} ${tl.country || ''} ${tl.id || ''}`.toLowerCase().includes(query);
	});
	if (!filtered.length) {
		body.innerHTML = emptyState({
			iconId: 'i-search',
			title: ru ? 'По заданному фильтру сохранений не найдено.' : 'No saved lives match this filter.'
		});
		return;
	}
	body.innerHTML = `<div class="${TW.saveCardGrid}">${filtered.map((tl) => {
		const isActive = tl.id === activeId;
		const rawName = String(tl.name || '').trim();
		const isGenericTlName = !rawName || /^(main|root|primary|new life|random life|custom birth|timeline|life|fork|br\d+\b)/i.test(rawName) || rawName === tl.id;
		const tlNameLoc = localizeTimelineName(rawName, ru);
		const charName = tl.character_name || tlNameLoc || tl.id;
		const cardTitle = !isGenericTlName && tlNameLoc ? tlNameLoc : charName;
		const loc = [tl.city, tl.country].filter(Boolean).join(', ');
		const subParts = [];
		if (cardTitle !== charName && tl.character_name) subParts.push(tl.character_name);
		if (loc) subParts.push(loc);
		else if (tlNameLoc && tlNameLoc !== cardTitle) subParts.push(tlNameLoc);
		const subLine = subParts.join(' · ') || '—';
		const dateBit = tl.year ? `${tl.year}-${String(tl.month || 1).padStart(2, '0')}` : formatMonths(tl.head_tick || 0, state.lang);
		const kindLbl = tl.save_kind ? ru ? {
			manual: 'Вручную',
			quick_save: 'Быстрое',
			auto: 'Авто',
			autosave: 'Авто',
			branch: 'Ветка',
			checkpoint: 'Точка',
			scenario: 'Сценарий',
			sandbox: 'Песочница',
			random: 'Случайная',
			custom: 'Своя',
			ironman: 'Железная воля'
		}[String(tl.save_kind).toLowerCase()] || humanizeEnum(tl.save_kind) : humanizeEnum(tl.save_kind) : ru ? 'Сохранение' : 'Save';
		return `
      <div class="${cx(TW.saveCard, isActive && 'is-active')}">
        <div class="${TW.sectionHeaderRow}">
          <div class="${TW.footerBtnGroup}">
            <strong class="pill-trunc max-w-full min-w-0 overflow-hidden text-ellipsis whitespace-nowrap" title="${esc(cardTitle)}"><span class="${TW.pillTruncText}">${esc(cardTitle)}</span></strong>
            ${isActive ? `<span class="${pillClass({ tone: 'accent' })}">${esc(t('tl.active'))}</span>` : `<span class="${pillClass()}">${esc(kindLbl)}</span>`}
            ${tl.is_ironman ? `<span class="${pillClass({ tone: 'crit' })}">${esc(ru ? 'Железная воля' : 'Ironman')}</span>` : ''}
          </div>
          <span class="${cx(TW.num, TW.pos, TW.bold)}">${esc(tl.net_worth_display || '')}</span>
        </div>
        <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}">
          <span>${esc(subLine)}</span>
          <span class="${TW.num}">${esc(dateBit)}</span>
        </div>
        <div class="${cx(TW.actionRow, TW.dividerTop)}">
          ${isActive ? `<button class="${btnClass({ compact: true })}" data-sl-fork="${esc(tl.id)}" type="button">${esc(ru ? 'Создать ветку' : 'Fork Branch')}</button>` : `<button class="${btnClass({
			variant: 'primary',
			compact: true
		})}" data-sl-load="${esc(tl.id)}" type="button">${esc(ru ? 'Загрузить' : 'Load Life')}</button>`}
          ${handlers.onRename ? `<button class="${btnClass({ compact: true })}" data-sl-rename="${esc(tl.id)}" type="button">${icon('pencil', TW.icoXs)} ${esc(ru ? 'Переименовать' : 'Rename')}</button>` : ''}
          ${!isActive && handlers.onDelete ? `<button class="${btnClass({
			variant: 'icon',
			extra: 'cmd-danger cmd-compact min-h-(--size-btn-compact-h) text-sm-tight font-semibold'
		})}" data-sl-delete="${esc(tl.id)}" type="button" title="${esc(ru ? 'Удалить сохранение' : 'Delete Save')}" aria-label="${esc(ru ? 'Удалить сохранение' : 'Delete Save')}">${icon('trash', TW.icoXs)}</button>` : ''}
        </div>
      </div>`;
	}).join('')}</div>`;
	body.querySelectorAll('[data-sl-load]').forEach((btn) => {
		btn.addEventListener('click', () => handlers.onLoad && handlers.onLoad(btn.dataset.slLoad || ''));
	});
	body.querySelectorAll('[data-sl-fork]').forEach((btn) => {
		btn.addEventListener('click', () => handlers.onFork && handlers.onFork());
	});
	body.querySelectorAll('[data-sl-rename]').forEach((btn) => {
		btn.addEventListener('click', () => handlers.onRename && handlers.onRename(btn.dataset.slRename || ''));
	});
	body.querySelectorAll('[data-sl-delete]').forEach((btn) => {
		btn.addEventListener('click', () => handlers.onDelete && handlers.onDelete(btn.dataset.slDelete || ''));
	});
}
export function renderActiveProcesses(processes, handlers = {}) {
	const pillBtn = $('btn-in-progress');
	const cntEl = $('in-progress-count');
	const listEl = $('in-progress-list');
	const ru = state.lang === 'ru';
	const items = Array.isArray(processes) ? processes : [];
	if (cntEl) cntEl.textContent = String(items.length);
	if (pillBtn) pillBtn.classList.toggle('hidden', items.length === 0);
	const pop = $('in-progress-popover');
	if (!items.length && pop) pop.classList.add('hidden');
	if (!listEl) return;
	if (!items.length) {
		listEl.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет активных длительных процессов.' : 'No active multi-month processes.')}</div>`;
		return;
	}
	listEl.innerHTML = items.map((p, idx) => {
		const tot = Math.max(1, Number(p.months_total || 1));
		const elap = Math.max(0, Math.min(tot, Number(p.months_elapsed || 0)));
		const pct = Math.round(elap / tot * 100);
		const remTxt = p.months_remaining > 0 ? formatMonths(p.months_remaining, state.lang) : ru ? 'Скоро' : 'Soon';
		return `
      <div class="${TW.procRow}">
        <div class="${TW.kvRow}">
          <strong class="${TW.smallNote}">${esc(resolveText(p.title, humanizeEnum(p.kind)))}</strong>
          <span class="${cx(TW.num, TW.muted, TW.smallNote)}">${esc(remTxt)}${p.eta_date ? ` · ${esc(p.eta_date)}` : ''}</span>
        </div>
        ${p.subtitle ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(p.subtitle, ''))}</div>` : ''}
        <div class="${TW.barTrack}"><div class="${barFillClass('accent')}" style="width:${pct}%"></div></div>
        <div class="${TW.actionRow}">
          ${p.route_tab ? `<button class="${TW.linkBtn}" data-proc-jump="${esc(p.route_tab)}" type="button">${esc(ru ? 'Перейти' : 'Open')}</button>` : ''}
          ${p.cancellable && p.cancel_cmd ? `<button class="${cx('link-btn inline-flex items-center gap-1 min-h-(--size-btn-link-h) py-px px-1-5 bg-transparent border border-transparent rounded-2sm text-sm font-medium cursor-pointer whitespace-nowrap hover:bg-selected-bg', TW.neg)}" data-proc-cancel="${idx}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>` : ''}
        </div>
      </div>`;
	}).join('');
	listEl.querySelectorAll('[data-proc-jump]').forEach((btn) => {
		btn.addEventListener('click', () => handlers.onJump && handlers.onJump(btn.dataset.procJump || ''));
	});
	listEl.querySelectorAll('[data-proc-cancel]').forEach((btn) => {
		btn.addEventListener('click', () => {
			const proc = items[Number(btn.dataset.procCancel)];
			if (proc && handlers.onCancel) handlers.onCancel(proc);
		});
	});
}
export function renderNotificationsDrawer(notifications, filter = 'all', opts = {}) {
	const listEl = $('notif-list');
	const clearBtn = $('btn-notif-clear');
	const filterRow = $('notif-filter-row');
	if (!listEl) return;
	const ru = state.lang === 'ru';
	const allNotifs = Array.isArray(notifications) ? notifications : [];
	const opps = Array.isArray(opts.opps) ? opts.opps : state.bundle && Array.isArray(state.bundle.opportunities) ? state.bundle.opportunities : [];
	const intrs = state.bundle && Array.isArray(state.bundle.interrupts) ? state.bundle.interrupts : [];
	const minIntr = state.minimizedInterruptId && intrs.length > 0 ? intrs[0] : null;
	const onOppAction = opts && typeof opts.onOppAction === 'function' ? opts.onOppAction : _oppActionHandler;
	const onReopenDecision = opts && typeof opts.onReopenDecision === 'function' ? opts.onReopenDecision : _reopenDecisionHandler;
	const hasAny = allNotifs.length > 0 || opps.length > 0 || Boolean(minIntr);
	if (clearBtn) clearBtn.classList.toggle('hidden', allNotifs.length === 0);
	if (filterRow) filterRow.classList.toggle('hidden', !hasAny);
	document.querySelectorAll('[data-notif-filter]').forEach((b) => {
		b.classList.toggle('active', b.dataset.notifFilter === filter);
	});
	const blocks = [];
	if (minIntr && (filter === 'all' || filter === 'error')) {
		const decTitle = resolveText(minIntr.title, humanizeEnum(minIntr.id));
		blocks.push(`
      <div class="${notifItemClass({
			severity: 'warning',
			unread: true
		})}" data-notif-kind="decision">
        <div class="${TW.kvRow}">
          <span class="${pillClass({ tone: 'accent' })}">${esc(t('notif.decision_badge'))}</span>
        </div>
        <div class="${cx(TW.smallNote, TW.bold)}">${esc(decTitle)}</div>
        <div class="${TW.notifOppActions}">
          <button class="${btnClass({
			variant: 'primary',
			compact: true
		})}" data-notif-reopen-decision="1" type="button">${esc(t('intr.reopen'))}</button>
        </div>
      </div>`);
	}
	if (opps.length && (filter === 'all' || filter === 'opportunity')) {
		const curTick = state.bundle && state.bundle.overview && state.bundle.overview.tick || 0;
		opps.slice(0, 8).forEach((o) => {
			const rem = o.expires_in !== void 0 && o.expires_in !== null ? Math.max(0, Number(o.expires_in)) : Math.max(0, Number(o.expires_tick || 0) - curTick);
			const titleTxt = resolveText(o.title, humanizeEnum(o.kind));
			const sumTxt = resolveText(o.summary || o.subtitle, '');
			const pinLbl = o.pinned ? t('opp.unpin') : t('opp.pin');
			const disLbl = t('opp.dismiss');
			blocks.push(`
        <div class="${notifItemClass({
				severity: 'opportunity',
				unread: true
			})}" data-notif-kind="opportunity" data-opp-row="${esc(o.id)}">
          <div class="${TW.kvRow}">
            <span class="${pillClass({ tone: 'accent' })}">${esc(t('notif.opp_badge'))}</span>
            ${rem > 0 ? `<span class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(formatMonths(rem, state.lang))}</span>` : ''}
          </div>
          <div class="${cx(TW.smallNote, TW.bold)}">${esc(titleTxt)}</div>
          ${sumTxt ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(sumTxt)}</div>` : ''}
          <div class="${TW.notifOppActions}">
            <button class="${btnClass({
				variant: 'primary',
				compact: true
			})}" data-opp-act="accept" data-opp-id="${esc(o.id)}" type="button">${esc(t('opp.accept'))}</button>
            <button class="${btnClass({
				compact: true,
				activeToggle: Boolean(o.pinned)
			})}" data-opp-act="pin" data-opp-id="${esc(o.id)}" type="button" aria-pressed="${o.pinned ? 'true' : 'false'}">${esc(pinLbl)}</button>
            <button class="${btnClass({ compact: true })}" data-opp-act="dismiss" data-opp-id="${esc(o.id)}" type="button">${esc(disLbl)}</button>
          </div>
        </div>`);
		});
	}
	(filter === 'opportunity' ? [] : allNotifs.filter((n) => filter === 'all' ? true : n.severity === filter)).forEach((n) => {
		const sev = n.severity === 'error' ? 'error' : n.severity === 'warning' ? 'warning' : n.severity === 'milestone' ? 'milestone' : 'info';
		const pillTone = sev === 'error' ? 'crit' : sev === 'milestone' ? 'pos' : sev === 'warning' ? 'warn' : '';
		const sevLbl = sev === 'error' ? ru ? 'Важно' : 'Alert' : sev === 'milestone' ? ru ? 'Веха' : 'Milestone' : ru ? 'Инфо' : 'Info';
		const bodyTxt = resolveText(n.message || n.text || n.title, '');
		const dateTxt = n.date || n.simDate || '';
		blocks.push(`
      <div class="${notifItemClass({
			severity: sev,
			unread: !n.read
		})}">
        <div class="${TW.kvRow}">
          <span class="${pillClass({ tone: pillTone })}">${esc(sevLbl)}</span>
          <span class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(dateTxt)}</span>
        </div>
        <div class="${TW.smallNote}">${esc(bodyTxt)}</div>
      </div>`);
	});
	if (!blocks.length) {
		const emptyMsg = filter === 'opportunity' ? t('opp.none') : ru ? 'История уведомлений пока пуста.' : 'No notifications recorded yet.';
		listEl.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(emptyMsg)}</div>`;
		return;
	}
	listEl.innerHTML = blocks.join('');
	if (onOppAction) listEl.querySelectorAll('[data-opp-act]').forEach((btn) => {
		btn.addEventListener('click', () => onOppAction(btn.dataset.oppAct || '', btn.dataset.oppId || ''));
	});
	if (onReopenDecision) listEl.querySelectorAll('[data-notif-reopen-decision]').forEach((btn) => {
		btn.addEventListener('click', () => {
			const drawer = $('notif-drawer');
			if (drawer) drawer.classList.add('hidden');
			const notifBtn = $('btn-notifications');
			if (notifBtn) notifBtn.setAttribute('aria-expanded', 'false');
			onReopenDecision();
		});
	});
}
