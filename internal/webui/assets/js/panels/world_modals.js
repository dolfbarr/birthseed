import { $, state } from '../state.js';
import { esc, formatMoney } from '../format.js';
import { rpc } from '../rpc.js';
import { humanizeEnum, icon } from '../i18n_ui.js';
import { emptyState, lockedAction, renderPreviewSummaryHTML, setModalError, submitModalCommand } from '../ui_kit.js';
import { canonicalLanguagesForCountry, resolveCountryName, stripTUIBrackets as stripTUIBrackets$1 } from './center_shared.js';
import { TW, btnClass, cx, pillClass } from '../tw_classes.js';
// internal/webui/src/panels/world_modals.ts
export function openHospitalityModal(biz, onApply) {
	const dlg = $('dlg-hospitality-modal');
	const body = $('hospitality-modal-body');
	const titleEl = $('dlg-hospitality-modal-title');
	if (!dlg || !body || !biz) return;
	const ru = state.lang === 'ru';
	if (titleEl) titleEl.textContent = `${String(biz.name || '')} · ${ru ? 'Кухня и сервис' : 'Hospitality Operations'}`;
	const originOpts = [
		'LOCAL',
		'USA',
		'JPN',
		'KOR',
		'ITA',
		'MEX',
		'FRA',
		'IND',
		'CHN',
		'TUR',
		'THA',
		'GEO',
		'DEU',
		'BRA'
	].map((iso) => `<option value="${iso}"${(biz.origin_cuisine_iso3 || 'LOCAL') === iso ? ' selected' : ''}>${esc(iso === 'LOCAL' ? ru ? 'Местная кухня' : 'Local Cuisine' : resolveCountryName(iso))}</option>`).join('');
	body.innerHTML = `
    <div class="${TW.formStack}">
      <div id="hosp-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      <label class="${TW.fieldLabel}" for="hosp-cuisine-modal"><span>${esc(ru ? 'Направление кухни' : 'Origin Cuisine')}</span>
        <select id="hosp-cuisine-modal" class="${TW.selectInput}">${originOpts}</select>
      </label>
      <div class="${TW.sectionTitle}">${esc(ru ? 'Уровень меню' : 'Menu Tier')}</div>
      <div class="${TW.actionRow}">
        ${[
		['casual', ru ? 'Демократичное' : 'Casual'],
		['bistro', ru ? 'Бистро' : 'Bistro'],
		['fine_dining', ru ? 'Высокая кухня' : 'Fine Dining']
	].map(([tier, lbl]) => `<button class="${btnClass({ activeToggle: biz.menu_tier === tier })}" data-hosp-menu="${tier}" type="button">${esc(lbl)}</button>`).join('')}
      </div>
      <div class="${TW.sectionTitle}">${esc(ru ? 'Бюджет на гигиену и кухню' : 'Hygiene Standards')}</div>
      <div class="${TW.actionRow}">
        ${[
		['minimal', ru ? 'Минимум' : 'Minimal'],
		['standard', ru ? 'Стандарт' : 'Standard'],
		['strict', ru ? 'Строгий' : 'Strict']
	].map(([hyg, lbl]) => `<button class="${btnClass({ activeToggle: biz.hygiene_budget_tier === hyg })}" data-hosp-hyg="${hyg}" type="button">${esc(lbl)}</button>`).join('')}
      </div>
      <div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">
        <button class="${btnClass()}" data-close="dlg-hospitality-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
        <span></span>
      </div>
    </div>`;
	const errEl = body.querySelector('#hosp-modal-error');
	const closeBtn = body.querySelector('[data-close="dlg-hospitality-modal"]');
	if (closeBtn) closeBtn.addEventListener('click', () => {
		if (dlg.open) dlg.close();
	});
	const applyHosp = (patch, btn) => {
		if (!onApply) return;
		const cuiEl = body.querySelector('#hosp-cuisine-modal');
		const payload = {
			business_id: Number(biz.entity_id),
			...patch
		};
		if (cuiEl && cuiEl.value) payload.origin_cuisine_iso3 = cuiEl.value;
		submitModalCommand(dlg, onApply, 'set_restaurant_ops', payload, {
			errorEl: errEl,
			submitBtn: btn
		});
	};
	body.querySelectorAll('[data-hosp-menu]').forEach((btn) => btn.addEventListener('click', () => applyHosp({ menu_tier: btn.dataset.hospMenu }, btn)));
	body.querySelectorAll('[data-hosp-hyg]').forEach((btn) => btn.addEventListener('click', () => applyHosp({ hygiene_budget_tier: btn.dataset.hospHyg }, btn)));
	if (!dlg.open) try {
		dlg.showModal();
	} catch {}
}
export function openRelocateCountryModal(country, mobData, onApply) {
	const dlg = $('dlg-relocate-country');
	const body = $('relocate-country-modal-body');
	const foot = $('relocate-country-modal-foot');
	const titleEl = $('dlg-relocate-country-title');
	if (!dlg || !body || !country) return;
	const c = country;
	const ru = state.lang === 'ru';
	const cName = String(c.country_name || c.name || resolveCountryName(c.iso3));
	if (titleEl) titleEl.textContent = `${ru ? 'Переезд и визы' : 'Relocation & Visas'} · ${cName}`;
	const mobMeta = mobData && mobData.meta || {};
	const activeCountryCities = (Array.isArray(mobMeta.relocate_cities) ? mobMeta.relocate_cities : []).filter((rc) => String(rc.country_iso3 || '').toUpperCase() === String(c.iso3 || '').toUpperCase() && !rc.is_current);
	const catalogCities = Array.isArray(c.cities) ? c.cities : [];
	const pathways = mobData && Array.isArray(mobData.items) ? mobData.items : [];
	const visaStatusStr = String(c.visa_status || '');
	const activeVisas = Array.isArray(c.active_visas) ? c.active_visas : [];
	const hasVisaAccess = /citizen|граждан|свобода|свободн.*перемещ|free\s*move|freedom|eu\s*\/?\s*eea|ес\s*\/?\s*еэз|еаэс|меркосур|domestic|родная|внутренн|оформ|active|held|permit|внж|пмж/i.test(visaStatusStr) || activeVisas.length > 0 || Boolean(mobMeta.is_citizen) || pathways.some((p) => p && Boolean(p.already_held));
	const mergedCities = [];
	const seenCityDef = /* @__PURE__ */ new Set();
	for (const rc of activeCountryCities) {
		const matchCat = catalogCities.find((cc) => cc && (cc.def_id && cc.def_id === rc.def_id || cc.name && cc.name === rc.name)) || {};
		if (rc.def_id) seenCityDef.add(String(rc.def_id));
		mergedCities.push({
			name: String(rc.name || matchCat.name || cName),
			city_id: rc.city_id,
			def_id: String(rc.def_id || matchCat.def_id || ''),
			col_index: Number(matchCat.col_index || c.col_index || 0),
			median_wage_text: String(matchCat.median_wage_text || ''),
			move_cost_text: String(rc.move_cost_text || ''),
			move_months: Number(matchCat.move_months || 2),
			eligible_now: rc.eligible_now !== false || hasVisaAccess,
			block_reason: stripTUIBrackets$1(rc.block_reason || '')
		});
	}
	for (const cc of catalogCities) {
		if (!cc || cc.def_id && seenCityDef.has(String(cc.def_id))) continue;
		mergedCities.push({
			name: String(cc.name || cName),
			city_id: cc.entity_id || '',
			def_id: String(cc.def_id || ''),
			col_index: Number(cc.col_index || c.col_index || 0),
			median_wage_text: String(cc.median_wage_text || ''),
			move_cost_text: '',
			move_months: Number(cc.move_months || 2),
			eligible_now: hasVisaAccess,
			block_reason: hasVisaAccess ? '' : ru ? 'Требуется виза или ВНЖ' : 'Visa or permit required'
		});
	}
	const eligiblePathways = pathways.filter((p) => p && (Boolean(p.already_held) || Boolean(p.eligible) && !p.is_closed));
	const lockedPathways = pathways.filter((p) => p && !p.already_held && (!p.eligible || Boolean(p.is_closed)));
	const renderPathwayRow = (p) => {
		const cleanOdds = stripTUIBrackets$1(p.odds_text || '');
		const cleanBlocked = stripTUIBrackets$1(p.blocked || '');
		const statusOrBtn = p.already_held ? `<span class="${pillClass({ tone: 'pos' })}">${icon('check', TW.icoXs)} ${esc(ru ? 'Оформлена' : 'Held')}</span>` : p.eligible && !p.is_closed ? `<button class="${btnClass({ variant: 'primary' })}" data-rel-visa-cmd="${esc(p.command_type || 'apply_visa')}" data-rel-visa-kind="${esc(p.kind || '')}" type="button">${esc(ru ? 'Подать на визу' : 'Apply')}</button>` : lockedAction({
			shortReason: ru ? 'Недоступно' : 'Locked',
			reason: cleanBlocked || (ru ? 'Не выполнены требования программы' : 'Requirements not met')
		});
		return `
      <tr>
        <td class="${TW.bold}">${esc(p.name || humanizeEnum(p.kind))}</td>
        <td class="${TW.num}">${esc(p.fee_text || '—')}</td>
        <td class="${TW.num}">${esc(cleanOdds || '—')}</td>
        <td>${statusOrBtn}</td>
      </tr>`;
	};
	body.innerHTML = `
    <div class="${TW.sectionHeaderRow}">
      <div>
        <strong>${esc(cName)}</strong>
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Режим въезда' : 'Entry Status')}: ${esc(stripTUIBrackets$1(visaStatusStr) || (ru ? 'Требуется виза' : 'Visa Required'))}</div>
      </div>
      ${activeVisas.length ? `<span class="${pillClass({ tone: 'pos' })}">${esc(activeVisas.join(', '))}</span>` : ''}
    </div>
    <div id="relocate-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>

    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Города назначения' : 'Destination Cities')}</div>
      ${mergedCities.length ? `<div class="${TW.relocateCityGrid}">
        ${mergedCities.slice(0, 8).map((ct) => `
          <div class="${cx(TW.subCard, TW.relocateCityCard)}">
            <div class="${TW.kvRow}">
              <strong>${esc(ct.name)}</strong>
              <span class="${pillClass()}">${esc(ru ? `Переезд ~${ct.move_months} мес.` : `Move ~${ct.move_months}m`)}</span>
            </div>
            <div class="${cx(TW.muted, TW.smallNote)}">
              ${ct.col_index ? `${esc(ru ? 'Индекс жизни' : 'CoL')}: ${Math.round(ct.col_index)}` : ''}
              ${ct.median_wage_text ? ` · ${esc(ru ? 'Медиан. зарплата' : 'Median Wage')}: ${esc(ct.median_wage_text)}` : ''}
              ${ct.move_cost_text ? ` · ${esc(ru ? 'Переезд' : 'Cost')}: ${esc(ct.move_cost_text)}` : ''}
            </div>
            <div class="${TW.actionRow}">
              ${ct.eligible_now ? `<button class="${btnClass({ variant: 'primary' })}" data-rel-city-id="${esc(String(ct.city_id || ''))}" data-rel-city-def="${esc(ct.def_id || '')}" type="button">${esc(ru ? 'Запланировать переезд' : 'Plan Relocation')}</button>` : lockedAction({
		shortReason: ru ? 'Нужна виза' : 'Visa needed',
		reason: ct.block_reason || (ru ? 'Сначала оформите визу ниже' : 'Apply for an eligible visa below first')
	})}
            </div>
          </div>`).join('')}
      </div>` : emptyState({
		iconId: 'i-map',
		title: ru ? 'Нет доступных городов' : 'No Destination Cities Listed',
		description: ru ? 'Выберите другую страну на Атласе мира.' : 'Select another country on the World Atlas.'
	})}
    </div>

    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Доступные и действующие визовые программы' : 'Eligible & Held Visa Pathways')}</div>
      ${eligiblePathways.length ? `<div class="${TW.dataTableWrap}">
        <table class="${TW.dataTable}">
          <thead><tr><th>${esc(ru ? 'Программа' : 'Program')}</th><th class="${TW.num}">${esc(ru ? 'Сбор' : 'Fee')}</th><th class="${TW.num}">${esc(ru ? 'Шанс' : 'Odds')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${eligiblePathways.map(renderPathwayRow).join('')}</tbody>
        </table>
      </div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(hasVisaAccess ? ru ? 'Дополнительная виза не требуется — можно планировать переезд напрямую.' : 'No additional visa needed — you can plan relocation directly.' : ru ? 'Сейчас нет сразу доступных визовых программ. Раскройте список ниже, чтобы увидеть требования.' : 'No visa programs currently eligible. Expand the list below to inspect requirements.')}</div>`}
      ${lockedPathways.length ? `
      <details class="${TW.studioAdvDetails}">
        <summary class="${TW.studioAdvSummary}">${esc(ru ? `Недоступные программы (${lockedPathways.length})` : `Ineligible Programs (${lockedPathways.length})`)}</summary>
        <div class="${TW.formStack}">
          ${lockedPathways.map((p) => `<div class="${TW.kvRow}"><span class="${TW.muted}">${esc(p.name || humanizeEnum(p.kind))}</span><span class="${cx(TW.smallNote, TW.warn)}">${esc(stripTUIBrackets$1(p.blocked || '') || (ru ? 'Требования не выполнены' : 'Requirements not met'))}</span></div>`).join('')}
        </div>
      </details>` : ''}
    </div>
    ${foot ? '' : `<div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}"><button class="${btnClass()}" data-close="dlg-relocate-country" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button></div>`}`;
	if (foot) foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-relocate-country" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
	const relCloseBtn = (foot || body).querySelector('[data-close="dlg-relocate-country"]');
	if (relCloseBtn) relCloseBtn.addEventListener('click', () => {
		if (dlg.open) dlg.close();
	});
	const relErrBox = body.querySelector('#relocate-modal-error');
	body.querySelectorAll('[data-rel-city-id]').forEach((btn) => btn.addEventListener('click', async () => {
		if (!onApply) return;
		setModalError(relErrBox, '');
		const cid = Number(btn.dataset.relCityId || 0);
		const defId = btn.dataset.relCityDef || '';
		const cmdType = cid > 0 ? 'relocate' : defId ? 'promote_and_relocate' : '';
		const cmdPayload = cid > 0 ? { target_city_id: cid } : defId ? { global_city_id: defId } : null;
		if (!cmdType || !cmdPayload) {
			setModalError(relErrBox, ru ? 'Город назначения недоступен для переезда.' : 'Destination city is unavailable for relocation.');
			return;
		}
		await submitModalCommand(dlg, onApply, cmdType, cmdPayload, {
			errorEl: relErrBox,
			submitBtn: btn,
			fallbackError: ru ? 'Переезд не выполнен: проверьте требования визы и доступные средства.' : 'Relocation failed: verify visa requirements and available funds.'
		});
	}));
	body.querySelectorAll('[data-rel-visa-cmd]').forEach((btn) => btn.addEventListener('click', async () => {
		if (!onApply) return;
		const cmd = btn.dataset.relVisaCmd || 'apply_visa';
		const kind = btn.dataset.relVisaKind || '';
		if (cmd === 'apply_naturalization') await submitModalCommand(dlg, onApply, 'apply_naturalization', { target_iso3: c.iso3 }, {
			errorEl: relErrBox,
			submitBtn: btn
		});
		else await submitModalCommand(dlg, onApply, 'apply_visa', {
			target_iso3: c.iso3,
			kind
		}, {
			errorEl: relErrBox,
			submitBtn: btn
		});
	}));
	if (!dlg.open) try {
		dlg.showModal();
	} catch {}
}
export function openCityCompareModal(country, compareData, onOpenRelocate) {
	const dlg = $('dlg-city-compare');
	const body = $('city-compare-modal-body');
	const foot = $('city-compare-modal-foot');
	const titleEl = $('dlg-city-compare-title');
	if (!dlg || !body || !country) return;
	const c = country;
	const ru = state.lang === 'ru';
	const ov = state.bundle && state.bundle.overview || {};
	const curISO = String(ov.country_iso3 || '').toUpperCase();
	const curCityName = String(ov.city_name || (ru ? 'Текущий город' : 'Current City'));
	const targetName = String(c.country_name || c.name || resolveCountryName(c.iso3));
	if (titleEl) titleEl.textContent = `${ru ? 'Сравнение городов' : 'City Comparison'} · ${curCityName} vs ${targetName}`;
	const cmpItems = compareData && Array.isArray(compareData.items) ? compareData.items : [];
	const curRow = cmpItems.find((row) => String(row.country_iso3 || '').toUpperCase() === curISO) || null;
	const tgtRow = cmpItems.find((row) => String(row.country_iso3 || '').toUpperCase() === String(c.iso3 || '').toUpperCase()) || null;
	const tgtCity = (Array.isArray(c.cities) ? c.cities : [])[0] || null;
	const curCountry = (Array.isArray(state.worldCountries) ? state.worldCountries : state.bundle && Array.isArray(state.bundle.countries) ? state.bundle.countries : []).find((row) => row && String(row.iso3 || '').toUpperCase() === curISO) || null;
	const rawCurTax = curRow ? Number(curRow.eff_tax_pct || 0) : 0;
	const fallbackCurTax = curCountry ? Number(curCountry.effective_tax_pct || Number(curCountry.income_tax || 0) * 100 || 0) : 0;
	const curTax = rawCurTax > 0 ? rawCurTax : fallbackCurTax;
	const targetCol = Math.round(Number(tgtCity && tgtCity.col_index || c.col_index || 0));
	const rawTgtTax = tgtRow ? Number(tgtRow.eff_tax_pct || 0) : 0;
	const fallbackCountryTax = Number(c.effective_tax_pct || Number(c.income_tax || 0) * 100 || 0);
	const targetTax = rawTgtTax > 0 ? rawTgtTax : fallbackCountryTax;
	body.innerHTML = `
    <div class="${TW.cityCompareGrid}">
      <div class="${cx(TW.subCard, TW.formStack)}">
        <div class="${TW.kvRow}"><strong>${esc(curCityName)}</strong><span class="${pillClass()}">${esc(ru ? 'Текущий город' : 'Current')}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Доход / мес.' : 'Est. Income / mo')}</span><span class="${cx(TW.num, TW.bold)}">${esc(curRow ? formatMoney(curRow.gross_income) : '—')}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Расходы / мес.' : 'Cost of Living / mo')}</span><span class="${TW.num}">${esc(curRow ? formatMoney(curRow.living_cost) : '—')}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Остаток / мес.' : 'Monthly Surplus')}</span><span class="${cx(TW.num, TW.pos, TW.bold)}">${esc(curRow ? formatMoney(curRow.net_surplus) : '—')}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Эффективный налог' : 'Effective Tax')}</span><span class="${TW.num}">${curTax > 0 ? `${curTax.toFixed(1)}%` : '—'}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Визовый статус' : 'Visa Status')}</span><span>${esc(ru ? 'Текущая резиденция' : 'Current Residence')}</span></div>
      </div>
      <div class="${cx(TW.subCard, TW.formStack, TW.selectedCard)}">
        <div class="${TW.kvRow}"><strong>${esc(tgtRow && tgtRow.city_name || tgtCity && tgtCity.name || targetName)}</strong><span class="${pillClass({ tone: 'accent' })}">${esc(targetName)}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Доход / мес.' : 'Est. Income / mo')}</span><span class="${cx(TW.num, TW.bold)}">${esc(tgtRow ? formatMoney(tgtRow.gross_income) : tgtCity && tgtCity.median_wage_text || '—')}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Расходы / мес. · Индекс' : 'CoL / mo · Index')}</span><span class="${TW.num}">${esc(tgtRow ? formatMoney(tgtRow.living_cost) : targetCol ? `${targetCol}` : '—')}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Остаток / мес.' : 'Monthly Surplus')}</span><span class="${cx(TW.num, TW.pos, TW.bold)}">${esc(tgtRow ? formatMoney(tgtRow.net_surplus) : '—')}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Эффективный налог' : 'Effective Tax')}</span><span class="${TW.num}">${targetTax.toFixed(1)}%</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Визовый статус' : 'Visa Status')}</span><span>${esc(stripTUIBrackets$1(tgtRow && tgtRow.visa_status || c.visa_status || (ru ? 'Требуется виза' : 'Visa Required')))}</span></div>
        <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Срок переезда' : 'Move Lead-Time')}</span><span class="${TW.num}">${esc(ru ? `~${Number(tgtCity && tgtCity.move_months || 2)} мес.` : `~${Number(tgtCity && tgtCity.move_months || 2)}m`)}</span></div>
      </div>
    </div>
    ${(() => {
		const cmpFootHTML = `
      <button class="${btnClass()}" data-close="dlg-city-compare" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
      ${onOpenRelocate ? `<button id="btn-cmp-open-relocate" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Перейти к переезду и визам' : 'Open Relocation & Visas')}</button>` : ''}`;
		if (foot) {
			foot.innerHTML = cmpFootHTML;
			return '';
		}
		return `<div class="${cx(TW.modalBtnRow, TW.modalBtnEnd, TW.dividerTop)}">${cmpFootHTML}</div>`;
	})()}`;
	const footScope = foot || body;
	const closeBtn = footScope.querySelector('[data-close="dlg-city-compare"]');
	if (closeBtn) closeBtn.addEventListener('click', () => {
		if (dlg.open) dlg.close();
	});
	const relBtn = footScope.querySelector('#btn-cmp-open-relocate');
	if (relBtn && onOpenRelocate) relBtn.addEventListener('click', () => {
		if (dlg.open) dlg.close();
		onOpenRelocate();
	});
	if (!dlg.open) try {
		dlg.showModal();
	} catch {}
}
export function openTripModal(country, travelData, isOwnCountry, onApply) {
	const dlg = $('dlg-trip');
	const body = $('trip-modal-body');
	const foot = $('trip-modal-foot');
	const titleEl = $('dlg-trip-title');
	if (!dlg || !body || !country) return;
	const c = country;
	const ru = state.lang === 'ru';
	const cName = String(c.country_name || c.name || resolveCountryName(c.iso3));
	if (titleEl) titleEl.textContent = `${ru ? 'Поездка и отпуск' : 'Trip & Vacation Planner'} · ${cName}`;
	const travelHit = (travelData && Array.isArray(travelData.items) ? travelData.items : []).find((d) => String(d.iso3 || '').toUpperCase() === String(c.iso3 || '').toUpperCase()) || null;
	const isActiveTarget = Boolean(c.active || travelHit);
	body.innerHTML = `
    <div class="${TW.formStack}">
      <div id="trip-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      <div class="${TW.subCard}">
        <div class="${TW.kvRow}">
          <strong>${esc(cName)}</strong>
          <span class="${pillClass({ tone: travelHit && travelHit.visa_required ? 'warn' : 'pos' })}">${esc(isOwnCountry ? ru ? 'Внутренняя поездка' : 'Domestic Trip' : travelHit && travelHit.visa_required ? ru ? 'Нужна турвиза' : 'Tourist Visa Fee' : ru ? 'Туристическая поездка' : 'Abroad Trip')}</span>
        </div>
        ${travelHit && travelHit.cost_text ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Базовая оценка' : 'Base Estimate')}: ${esc(travelHit.cost_text)}</div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Снижает стресс, восстанавливает здоровье и оставляет штамп в загранпаспорте.' : 'Relieves stress, restores wellbeing, and adds a passport travel memory.')}</div>`}
      </div>
      <label class="${TW.fieldLabel}" for="trip-style-select"><span>${esc(ru ? 'Формат поездки' : 'Trip Style')}</span>
        <select id="trip-style-select" class="${TW.selectInput}">
          <option value="budget">${esc(ru ? 'Бюджетный отдых' : 'Budget Getaway')}</option>
          <option value="standard" selected>${esc(ru ? 'Стандартный отпуск' : 'Standard Vacation')}</option>
          <option value="luxury">${esc(ru ? 'Премиум / Люкс' : 'Luxury Retreat')}</option>
        </select>
      </label>
      <label class="${TW.fieldLabel}" for="trip-companions-select"><span>${esc(ru ? 'С кем поехать' : 'Companions')}</span>
        <select id="trip-companions-select" class="${TW.selectInput}">
          <option value="solo" selected>${esc(ru ? 'В одиночку' : 'Solo')}</option>
          <option value="partner">${esc(ru ? 'С партнёром' : 'With Partner')}</option>
          <option value="family">${esc(ru ? 'С семьёй' : 'With Family')}</option>
        </select>
      </label>
      <div id="trip-preview-box" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт стоимости и эффекта поездки…' : 'Calculating trip cost & effects…')}</div>
      ${foot ? '' : `<div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">
        <button class="${btnClass()}" data-close="dlg-trip" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-submit-trip" class="${btnClass({ variant: 'primary' })}" type="button">${icon('plane', TW.icoXs)} ${esc(ru ? 'Отправиться в поездку' : 'Book Trip')}</button>
      </div>`}
    </div>`;
	if (foot) foot.innerHTML = `
      <button class="${btnClass()}" data-close="dlg-trip" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-submit-trip" class="${btnClass({ variant: 'primary' })}" type="button">${icon('plane', TW.icoXs)} ${esc(ru ? 'Отправиться в поездку' : 'Book Trip')}</button>`;
	const footScope = foot || body;
	const styleSel = body.querySelector('#trip-style-select');
	const compSel = body.querySelector('#trip-companions-select');
	const buildTripPayload = () => {
		const style = styleSel && styleSel.value || 'standard';
		const companions = compSel && compSel.value || 'solo';
		const payload = {
			mode: isOwnCountry ? 'domestic' : 'abroad',
			trip_style: style,
			companions
		};
		if (isActiveTarget && c.iso3) payload.target_iso3 = String(c.iso3).toUpperCase();
		return payload;
	};
	const tripPrevEl = body.querySelector('#trip-preview-box');
	const refreshTripPreview = async () => {
		if (!tripPrevEl) return;
		try {
			const res = await rpc('sim.preview', {
				lang: state.lang,
				type: 'take_vacation',
				payload: buildTripPayload()
			});
			tripPrevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
		} catch {
			tripPrevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
		}
	};
	if (styleSel) styleSel.addEventListener('change', () => void refreshTripPreview());
	if (compSel) compSel.addEventListener('change', () => void refreshTripPreview());
	refreshTripPreview();
	const errEl = body.querySelector('#trip-modal-error');
	const closeBtn = footScope.querySelector('[data-close="dlg-trip"]');
	if (closeBtn) closeBtn.addEventListener('click', () => {
		if (dlg.open) dlg.close();
	});
	const submitBtn = footScope.querySelector('#btn-submit-trip');
	if (submitBtn && onApply) submitBtn.addEventListener('click', async () => {
		const tripPayload = buildTripPayload();
		await submitModalCommand(dlg, onApply, 'take_vacation', tripPayload, {
			errorEl: errEl,
			submitBtn
		});
	});
	if (!dlg.open) try {
		dlg.showModal();
	} catch {}
}
export function openLanguageCourseModal(country, mobData, onApply) {
	const dlg = $('dlg-lang-course');
	const body = $('lang-course-modal-body');
	const foot = $('lang-course-modal-foot');
	const titleEl = $('dlg-lang-course-title');
	if (!dlg || !body || !country) return;
	const c = country;
	const ru = state.lang === 'ru';
	const cName = String(c.country_name || c.name || resolveCountryName(c.iso3));
	if (titleEl) titleEl.textContent = `${ru ? 'Изучение языка' : 'Language Courses'} · ${cName}`;
	const mobMeta = mobData && mobData.meta || {};
	const knownLangs = Array.isArray(mobMeta.languages) ? mobMeta.languages : [];
	const candidates = canonicalLanguagesForCountry(c.iso3, cName, ru);
	const fluencyFor = (langId) => {
		const hit = knownLangs.find((l) => l && (l.id === langId || l.language_id === langId));
		return hit ? Number(hit.fluency ?? hit.score ?? 0) : 0;
	};
	const firstActionableLangIdx = candidates.findIndex((lang) => fluencyFor(lang.id) < 85);
	body.innerHTML = `
    <div class="${TW.formStack}">
      <div id="lang-course-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Уровень B2 и выше открывает учёбу за рубежом, рабочие визы и карьерные надбавки. Выберите язык этой страны:' : 'Reaching B2+ unlocks study abroad, skilled work visas, and local salary premiums. Select a language spoken in this country:')}</div>
      <div class="${TW.formStack}">
        ${candidates.map((lang, idx) => {
		const flu = fluencyFor(lang.id);
		const isFluent = flu >= 85;
		const cefr = flu >= 85 ? 'C2' : flu >= 70 ? 'C1' : flu >= 55 ? 'B2' : flu >= 35 ? 'B1' : flu >= 15 ? 'A2' : flu > 0 ? 'A1' : 'A0';
		return `
            <div class="${TW.subCard}">
              <div class="${TW.kvRow}">
                <strong>${esc(lang.label)}</strong>
                <span class="${pillClass({ tone: isFluent ? 'pos' : '' })}">${esc(cefr)} · ${Math.round(flu)}%</span>
              </div>
              <div class="${TW.actionRow}">
                ${isFluent ? lockedAction({
			shortReason: ru ? 'Свободное владение (C2)' : 'Fluent / Native (C2)',
			reason: ru ? 'Вы уже свободно владеете этим языком' : 'You are already fluent in this language',
			iconId: 'i-check'
		}) : `<button class="${btnClass({ variant: idx === firstActionableLangIdx ? 'primary' : 'secondary' })}" data-pick-lang-id="${esc(lang.id)}" type="button">${esc(ru ? 'Записаться на курс' : 'Start Language Course')}</button>`}
              </div>
            </div>`;
	}).join('')}
      </div>
      ${foot ? '' : `<div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}"><button class="${btnClass()}" data-close="dlg-lang-course" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button></div>`}
    </div>`;
	if (foot) foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-lang-course" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
	const footScope = foot || body;
	const errEl = body.querySelector('#lang-course-error');
	const closeBtn = footScope.querySelector('[data-close="dlg-lang-course"]');
	if (closeBtn) closeBtn.addEventListener('click', () => {
		if (dlg.open) dlg.close();
	});
	body.querySelectorAll('[data-pick-lang-id]').forEach((btn) => btn.addEventListener('click', () => {
		if (onApply) submitModalCommand(dlg, onApply, 'take_language_course', { language_id: btn.dataset.pickLangId }, {
			errorEl: errEl,
			submitBtn: btn
		});
	}));
	if (!dlg.open) try {
		dlg.showModal();
	} catch {}
}
export function openWillModal(estData, onApply) {
	const dlg = $('dlg-will-modal');
	const body = $('will-modal-body');
	const titleEl = $('dlg-will-modal-title');
	if (!dlg || !body) return;
	const ru = state.lang === 'ru';
	const m = estData && estData.meta || {};
	const heirs = estData && estData.items || [];
	const curWill = String(m.will_preset || 'equal_family');
	if (titleEl) titleEl.textContent = ru ? 'Настройка завещания' : 'Configure Will & Estate';
	body.innerHTML = `
    <div class="${TW.formStack}">
      <div id="will-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      <label class="${TW.fieldLabel}" for="est-will-preset"><span>${esc(ru ? 'Схема распределения наследства' : 'Estate Distribution Preset')}</span>
        <select id="est-will-preset" class="${TW.selectInput}">
          <option value="equal_family" ${curWill === 'equal_family' ? 'selected' : ''}>${esc(ru ? 'Поровну семье' : 'Equal Family Split')}</option>
          <option value="primary_heir" ${curWill === 'primary_heir' ? 'selected' : ''}>${esc(ru ? 'Главному наследнику' : 'Primary Heir')}</option>
          <option value="charity_legacy" ${curWill === 'charity_legacy' ? 'selected' : ''}>${esc(ru ? 'Благотворительное наследие' : 'Charity Legacy')}</option>
          <option value="intestate" ${curWill === 'intestate' ? 'selected' : ''}>${esc(ru ? 'По закону (без завещания)' : 'Statutory / Intestate')}</option>
        </select>
      </label>
      ${heirs.length ? `<label class="${TW.fieldLabel}" for="est-primary-heir"><span>${esc(ru ? 'Главный наследник (опционально)' : 'Primary Heir (optional)')}</span>
        <select id="est-primary-heir" class="${TW.selectInput}">
          <option value="0">${esc(ru ? 'Автоматически' : 'Automatic')}</option>
          ${heirs.map((h) => `<option value="${esc(String(h.entity_id || h.person_id || 0))}">${esc(h.name)} · ${esc(h.relation)}</option>`).join('')}
        </select>
      </label>` : ''}
      <div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">
        <button class="${btnClass()}" data-close="dlg-will-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-save-will-modal" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сохранить завещание' : 'Save Will')}</button>
      </div>
    </div>`;
	const errEl = body.querySelector('#will-modal-error');
	const closeBtn = body.querySelector('[data-close="dlg-will-modal"]');
	if (closeBtn) closeBtn.addEventListener('click', () => {
		if (dlg.open) dlg.close();
	});
	const saveBtn = body.querySelector('#btn-save-will-modal');
	if (saveBtn && onApply) saveBtn.addEventListener('click', () => {
		const presetSel = body.querySelector('#est-will-preset');
		const preset = presetSel && presetSel.value || 'equal_family';
		const heirSel = body.querySelector('#est-primary-heir');
		const heirId = heirSel ? Number(heirSel.value || 0) : 0;
		const payload = { preset };
		if (heirId > 0) payload.primary_heir_id = heirId;
		submitModalCommand(dlg, onApply, 'set_will', payload, {
			errorEl: errEl,
			submitBtn: saveBtn
		});
	});
	if (!dlg.open) try {
		dlg.showModal();
	} catch {}
}
