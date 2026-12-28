/* World Atlas, Passports/Visas, Diplomatic Status & Global Macro View */

import { state, $ } from '../state.js';
import { esc, formatMoney, formatRuPlural, renderSkeleton } from '../format.js';
import { t, icon, humanizeEnum } from '../i18n_ui.js';
import {
  buildWorldMapSVG,
  bindWorldMapInteractions,
} from '../render_viz.js';
import { renderCapitalPanel } from '../render_capital.js';
import {
  dataTable,
  emptyState,
  kvRow,
  segmentedControl,
} from '../ui_kit.js';
import {
  resolveCountryName,
  stripTUIBrackets,
  normalizeSentiment,
  normalizeImportance,
} from './center_shared.js';
import {
  openLanguageCourseModal,
  openTripModal,
  openRelocateCountryModal,
  openCityCompareModal,
} from './world_modals.js';
import {
  isHukouPointsEligibleContext,
  renderHukouActionButtonHTML,
  renderInstitutionBadgesHTML,
} from './v500_modals.js';
import { TW, btnClass, pillClass, chronRowClass, cx, type PillTone } from '../tw_classes.js';
import type { MoneyLike, WebUIState } from '../types/app.js';
import type { DomainViewsMap, PanelApplyFn, PanelRecord, PanelViewData, WorldCountryRowDTO } from '../types/panels.js';

type WorldGroupState = WebUIState & {
  atlasVisaFilter?: string;
};

type CountryRowLike = WorldCountryRowDTO & PanelRecord;
type DomainViewValue = DomainViewsMap[string];

interface WorldGroupViews {
  migration_arcs?: DomainViewValue;
  mobility?: DomainViewValue;
  travel?: DomainViewValue;
  geo?: DomainViewValue;
  remit?: DomainViewValue;
  world_news?: DomainViewValue;
  planner_city?: DomainViewValue;
  onSearchGlobalCities?: (q: string) => void;
  onOpenLangCourseModal?: (target: CountryRowLike) => void;
  onOpenStudyAbroadModal?: (target: CountryRowLike) => void;
  onOpenTripModal?: (target: CountryRowLike, own: boolean) => void;
  onOpenRelocateModal?: (target: CountryRowLike | PanelRecord) => void;
  onOpenCityCompareModal?: (target: CountryRowLike) => void;
  [key: string]: unknown;
}

// 5C.1 Stitch 1:1 Interactive World Atlas + Passports/Visas Strip + 4 Clean Modals (PT-32 / PT-33 / PT-63 / PT-64)
export function renderWorldGroup(
  sub: string,
  countries: readonly WorldCountryRowDTO[] | null | undefined,
  views: WorldGroupViews,
  onApply: PanelApplyFn,
  onSelectMapISO?: ((iso: string) => void) | null,
  onOpenActions?: ((cmd?: string) => void) | null,
): void {
  const el = $('world-content');
  const plSub = $('world-planners-sub');
  if (!el) return;
  const wState = state as WorldGroupState;
  const ru = state.lang === 'ru';
  const ovData = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const age = Number(ovData.age_years || 0);
  const homeISO = String(ovData.country_iso3 || '').toUpperCase();

  // PT-63 / PT-64: Delete orphaned 'mobility' & standalone 'planners' views — redirect cleanly to World Atlas!
  const effectiveSub = (sub === 'planners' || sub === 'mobility' || sub === 'macro') ? 'map' : (sub || 'map');
  if (sub === 'macro') state.atlasView = 'table';

  document.querySelectorAll<HTMLElement>('[data-world-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.worldSub === effectiveSub);
  });
  if (plSub) plSub.classList.add('hidden');

  if (effectiveSub === 'map') {
    const ov = state.mapOverlay || 'gdp';
    const atlasView = state.atlasView || 'map';
    const visaFilter = wState.atlasVisaFilter || 'all';
    const q = (state.atlasSearch || '').trim().toLowerCase();
    const list = (countries || []) as CountryRowLike[];
    if (!list.length) {
      el.innerHTML = renderSkeleton('map');
      return;
    }
    const isVisaFreeStatus = (vs: unknown): boolean => /без\s*виз|союз|внутри|domestic|free[\s_-]*move|свобод|visa[-_]free|citizen|граждан|home|дом|schengen|шенген|\b(eu|ес)\b|оформ|held|active|активн/i.test(String(vs || ''));
    const filteredList = list.filter((c) => {
      const nameStr = String(c.country_name || c.name || '').toLowerCase();
      const matchQ = !q || nameStr.includes(q) || String(c.iso3 || '').toLowerCase().includes(q) || String(c.region || '').toLowerCase().includes(q);
      if (!matchQ) return false;
      if (visaFilter === 'visa_free') return isVisaFreeStatus(c.visa_status);
      if (visaFilter === 'visa_req') return !isVisaFreeStatus(c.visa_status);
      if (visaFilter === 'active') return Boolean(c.active);
      return true;
    });
    const migView = views.migration_arcs as PanelViewData | null | undefined;
    const migMeta = ((migView && migView.meta) || {}) as PanelRecord;
    const defaultISO = String(state.mapSelectedIso || migMeta.current_iso3 || migMeta.birth_iso3 || (list[0] && list[0].iso3) || '');
    const sel = list.find((c) => c.iso3 === defaultISO) || filteredList[0] || list[0] || null;
    const isOwnCountry = Boolean(sel && homeISO && String(sel.iso3 || '').toUpperCase() === homeISO);
    const impactTxt = ov === 'geo'
      ? (ru ? 'Конфликты, санкции и геополитический риск по регионам.' : 'Active conflicts, sanctions corridors, and geopolitical exposure.')
      : ov === 'visa'
        ? (ru ? 'Визовый доступ по вашему паспорту и действующим разрешениям.' : 'Visa-free access, e-Visas, and held permits based on your passport.')
        : ov === 'col'
          ? (ru ? 'Индекс стоимости жизни по странам мира.' : 'Relative cost-of-living index across 186 countries.')
          : t(`map.impact_${ov}`, '');

    // Stitch "Ваши паспорта, визы и резиденция" Strip (PT-64)
    const geoView = views.geo as PanelViewData | null | undefined;
    const geoMeta = ((geoView && geoView.meta) || {}) as PanelRecord;
    const mobView = views.mobility as PanelViewData | null | undefined;
    const mobMeta = ((mobView && mobView.meta) || {}) as PanelRecord;
    const escrowTotal = geoMeta.escrow_total as PanelRecord | undefined;
    const hasFrozen = Number((escrowTotal && (escrowTotal.minor_units || escrowTotal.minor)) || 0) > 0;
    const firstWithPassports = (list.find((c) => Array.isArray(c.passports) && c.passports.length) || sel || {}) as PanelRecord;
    const rawPassports: string[] = (Array.isArray(firstWithPassports.passports) && firstWithPassports.passports.length)
      ? (firstWithPassports.passports as string[])
      : (Array.isArray(mobMeta.passports) && mobMeta.passports.length)
        ? (mobMeta.passports as string[])
        : (Array.isArray(mobMeta.citizenships) && mobMeta.citizenships.length)
          ? (mobMeta.citizenships as string[])
          : (homeISO ? [homeISO] : []);
    const passportNames = rawPassports.map((p) => resolveCountryName(p, String(p))).join(', ') || '—';
    const visaFreeCount = Number(firstWithPassports.visa_free_count || (sel && sel.visa_free_count) || 0);
    const heldVisaCountries = list.filter((c) => Array.isArray(c.active_visas) && c.active_visas.length > 0);
    const taxResName = resolveCountryName(mobMeta.tax_residency_iso3 || homeISO);
    const activeAlertsCount = Number(geoMeta.active_corridors ?? geoMeta.active_crises ?? 0);
    const localizeWorldRegion = (raw: unknown): string => {
      const k = String(raw || '').trim().toLowerCase().replace(/[\s-]+/g, '_');
      if (!k) return '';
      if (!ru) {
        const enMap: Record<string, string> = {
          south_southeast_asia: 'South & Southeast Asia',
          middle_east_north_africa: 'Middle East & North Africa',
          mena: 'Middle East & North Africa',
          sub_saharan_africa: 'Sub-Saharan Africa',
          latin_america: 'Latin America & Caribbean',
          latin_america_caribbean: 'Latin America & Caribbean',
          latin_america_oceania: 'Latin America & Oceania',
          east_asia: 'East Asia',
          east_asia_pacific: 'East Asia & Pacific',
          north_america: 'North America',
          western_europe: 'Western Europe',
          eastern_europe: 'Eastern Europe',
          europe_central_asia: 'Europe & Central Asia',
          central_asia: 'Central Asia',
        };
        return enMap[k] || humanizeEnum(raw);
      }
      const ruMap: Record<string, string> = {
        europe: 'Европа',
        western_europe: 'Западная Европа',
        eastern_europe: 'Восточная Европа',
        northern_europe: 'Северная Европа',
        southern_europe: 'Южная Европа',
        europe_central_asia: 'Европа и Центральная Азия',
        north_america: 'Северная Америка',
        americas: 'Америка',
        latin_america: 'Латинская Америка',
        latin_america_caribbean: 'Латинская Америка и Карибы',
        latin_america_oceania: 'Латинская Америка и Океания',
        south_america: 'Южная Америка',
        asia: 'Азия',
        east_asia: 'Восточная Азия',
        east_asia_pacific: 'Восточная Азия и Тихоокеанский регион',
        south_asia: 'Южная Азия',
        southeast_asia: 'Юго-Восточная Азия',
        south_southeast_asia: 'Южная и Юго-Восточная Азия',
        central_asia: 'Центральная Азия',
        middle_east: 'Ближний Восток',
        mena: 'Ближний Восток и Северная Африка',
        middle_east_north_africa: 'Ближний Восток и Северная Африка',
        africa: 'Африка',
        sub_saharan_africa: 'Африка южнее Сахары',
        oceania: 'Океания',
      };
      return ruMap[k] || humanizeEnum(raw);
    };
    const selRegionTxt = localizeWorldRegion(sel && sel.region);
    const cityResults = (Array.isArray(state.globalCityResults) ? state.globalCityResults : []) as PanelRecord[];

    const passportStripHTML = `
      <div class="${TW.worldPassportStrip}" id="world-passport-strip">
        <span class="${TW.worldPassportStripTitle}">${icon('globe', TW.icoXs)} ${esc(ru ? 'Ваши паспорта, визы и резиденция:' : 'Your Passports, Visas & Residency:')}</span>
        <span class="${TW.worldPassportItem}">
          <span>${esc(ru ? 'Гражданство' : 'Citizenship')}:</span>
          <strong>${esc(passportNames)}${visaFreeCount > 0 ? ` · ${visaFreeCount} ${esc(ru ? 'без виз' : 'Visa-Free')}` : ''}</strong>
        </span>
        <span class="${TW.worldPassportItem}">
          <span>${esc(ru ? 'Налоговая резиденция' : 'Tax Residency')}:</span>
          <strong>${esc(taxResName || '—')}${mobMeta.tax_regime_text ? ` · ${esc(mobMeta.tax_regime_text)}` : ''}</strong>
        </span>
        ${heldVisaCountries.length ? `
          <span class="${TW.worldPassportItem}">
            <span>${esc(ru ? 'Активные визы' : 'Active Visas')}:</span>
            ${heldVisaCountries.slice(0, 3).map((hc) => `<button class="${btnClass()}" data-open-relocate-iso="${esc(hc.iso3)}" type="button">${esc(hc.country_name || hc.name)} · ${esc(ru ? 'Переехать' : 'Relocate')}</button>`).join('')}
          </span>` : ''}
        <span class="${TW.worldPassportItem}">
          <span>${esc(ru ? 'Санкции / риски' : 'Sanctions / Alerts')}:</span>
          <strong class="${hasFrozen ? TW.warn : TW.pos}">${hasFrozen ? esc(formatMoney(geoMeta.escrow_total as MoneyLike | null | undefined)) : esc(activeAlertsCount > 0 ? (ru ? `${activeAlertsCount} кор. · активы не затронуты` : `${activeAlertsCount} corridors · 0 assets affected`) : (ru ? '0 затрагивают ваши активы' : '0 affecting your assets'))}</strong>
        </span>
        ${age >= 18 && isHukouPointsEligibleContext(ovData) ? `<span class="${TW.worldPassportItem}">${renderHukouActionButtonHTML(ru)}</span>` : ''}
      </div>`;

    const fmtGDPPerCap = (c: CountryRowLike | null): string => {
      const v = Number((c && c.gdp_per_capita_usd) || 0);
      if (v > 0) return `$${Math.round(v).toLocaleString('en-US')}`;
      const g = Number((c && c.gdp_growth) || 0) * 100;
      return `${g >= 0 ? '+' : ''}${g.toFixed(1)}%`;
    };
    const visaToneClass = (vs: unknown): PillTone => {
      const s = String(vs || '').toLowerCase();
      if (/без\s*виз|союз|внутри|domestic|free[\s_-]*move|свобод|visa[-_]free|citizen|граждан|home|дом|schengen|шенген|\b(eu|ес)\b|оформ|held|active|активн/.test(s)) return 'pos';
      if (/closed|ban|restrict|закр|огран/.test(s)) return 'neg';
      return 'warn';
    };

    const mainAtlasLeft = atlasView === 'table'
      ? `<div class="${cx(TW.card, TW.worldAtlasMapCard)}">
          <div class="${TW.worldTableFilters}">
            <strong class="${TW.smallNote}">${esc(ru ? `Страны мира (${filteredList.length})` : `Global Countries (${filteredList.length})`)}</strong>
            ${segmentedControl([
              { key: 'all', label: ru ? 'Все' : 'All' },
              { key: 'visa_free', label: ru ? 'Без виз / ВНЖ' : 'Visa-Free / Held' },
              { key: 'visa_req', label: ru ? 'Нужна виза' : 'Visa Required' },
              { key: 'active', label: ru ? 'Активные' : 'Active' },
            ], visaFilter, 'data-atlas-visa-filter')}
          </div>
          ${dataTable({
            columns: [
              { label: ru ? 'Страна' : 'Country' },
              { label: ru ? 'Визовый режим' : 'Visa Access' },
              { label: ru ? 'ВВП / душу' : 'GDP / cap', num: true },
              { label: ru ? 'Индекс жизни' : 'CoL', num: true },
              { label: ru ? 'Налог' : 'Eff. Tax', num: true },
              { label: ru ? 'Безопасность' : 'Safety', num: true },
            ],
            rowsHtml: filteredList.slice(0, 100).map((c) => {
              const effTax = c.effective_tax_pct !== undefined && c.effective_tax_pct > 0 ? Number(c.effective_tax_pct) : (Number(c.income_tax || 0) * 100);
              const safetyVal = Number(c.safety_score || Math.round(c.stability || 0));
              return `
            <tr data-pick-country="${esc(c.iso3)}" class="${cx(TW.uPointer, sel && sel.iso3 === c.iso3 && 'selected-row bg-selected-bg text-selected-fg')}">
              <td class="${TW.bold}">${esc(c.country_name || c.name)}</td>
              <td><span class="${pillClass({ tone: visaToneClass(c.visa_status) })}">${esc(stripTUIBrackets(c.visa_status || (ru ? 'Требуется виза' : 'Visa Required')))}</span></td>
              <td class="${TW.num}">${esc(fmtGDPPerCap(c))}</td>
              <td class="${TW.num}">${c.col_index ? Math.round(c.col_index) : '—'}</td>
              <td class="${TW.num}">${effTax > 0 ? `${effTax.toFixed(1)}%` : '—'}</td>
              <td class="${TW.num}">${safetyVal}/100</td>
            </tr>`;
            }).join(''),
            emptyHtml: emptyState({
              iconId: 'i-globe',
              title: ru ? 'Страны не найдены' : 'No Matching Countries',
              description: ru ? 'Попробуйте изменить поисковый запрос или визовый фильтр.' : 'Try adjusting your search query or visa access filter.',
            }),
          })}
        </div>`
      : `<div class="${cx(TW.card, TW.worldAtlasMapCard)}">
          ${buildWorldMapSVG(list, ov === 'geo' ? 'stability' : ov, sel ? sel.iso3 : '', views.migration_arcs)}
        </div>`;

    const cityHitsHTML = q && cityResults.length ? `
      <div class="card">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Найденные города (1 116 городов)' : 'Matching Global Cities (1,116-City Directory)')}</div>
        <div class="${TW.cardGrid3}">${cityResults.slice(0, 6).map((ct) => `
          <div class="${TW.subCard}">
            <div class="${TW.kvRow}"><strong>${esc(ct.city_name || ct.name)}</strong><span class="${pillClass()}">${esc(resolveCountryName(ct.country_iso3))}</span></div>
            <div class="${TW.actionRow}">
              <button class="${btnClass()}" data-pick-country="${esc(ct.country_iso3)}" type="button">${esc(ru ? 'Инспектор' : 'Inspect')}</button>
              ${age >= 18 ? `<button class="${btnClass({ variant: 'primary' })}" data-atlas-relocate-city="${esc(ct.city_def_id || ct.id || '')}" data-atlas-iso="${esc(ct.country_iso3)}" type="button">${esc(ru ? 'Переехать' : 'Relocate')}</button>` : ''}
            </div>
          </div>`).join('')}</div>
      </div>` : '';

    const selEffTax = sel
      ? (sel.effective_tax_pct !== undefined && sel.effective_tax_pct > 0 ? Number(sel.effective_tax_pct) : (Number(sel.income_tax || 0) * 100))
      : 0;
    const selHealth = sel ? Number(sel.healthcare_score || 0) : 0;
    const selSafety = sel ? Number(sel.safety_score || Math.round(sel.stability || 0)) : 0;
    const selVisaTxt = sel
      ? (isOwnCountry ? (ru ? 'Гражданство · Дом' : 'Citizenship · Home') : stripTUIBrackets(sel.visa_status || (ru ? 'Требуется виза' : 'Visa Required')))
      : '';

    el.innerHTML = `
      <div class="${cx(TW.subNavInline, TW.uFlexBetween)}">
        <div class="${TW.formRow}">
          <input id="atlas-unified-search" class="${cx(TW.textInput, TW.uMw340)}" data-filter-control="true" type="search" value="${esc(state.atlasSearch || '')}" placeholder="${esc(ru ? 'Поиск по 186 странам и 1 116 городам…' : 'Search 186 countries & 1,116 cities…')}" />
          ${segmentedControl([
            { key: 'map', label: ru ? 'Карта' : 'Map View' },
            { key: 'table', label: ru ? 'Таблица 186 стран' : '186-Country Table' },
          ], atlasView, 'data-atlas-view')}
        </div>
        <div class="${TW.formRow}">
          <button class="${cx(TW.filterPill, ov === 'gdp' && 'active')}" data-map-ov="gdp" type="button">${esc(t('map.ov_gdp'))}</button>
          <button class="${cx(TW.filterPill, ov === 'col' && 'active')}" data-map-ov="col" type="button">${esc(ru ? 'Стоимость жизни' : 'Cost of Living')}</button>
          <button class="${cx(TW.filterPill, ov === 'visa' && 'active')}" data-map-ov="visa" type="button">${esc(ru ? 'Визовый доступ' : 'Visa Access')}</button>
          <button class="${cx(TW.filterPill, ov === 'inflation' && 'active')}" data-map-ov="inflation" type="button">${esc(t('map.ov_inflation'))}</button>
          <button class="${cx(TW.filterPill, ov === 'stability' && 'active')}" data-map-ov="stability" type="button">${esc(t('map.ov_stability'))}</button>
          <button class="${cx(TW.filterPill, ov === 'geo' && 'active')}" data-map-ov="geo" type="button">${esc(ru ? 'Конфликты и санкции' : 'Conflicts & Sanctions')}</button>
        </div>
      </div>
      ${impactTxt ? `<div class="${TW.mapImpactBanner}">${esc(impactTxt)}</div>` : ''}
      ${cityHitsHTML}
      <div class="${atlasView === 'table' ? TW.worldAtlasGridTable : TW.worldAtlasGrid}">
        <div class="${TW.formStack}">
          ${mainAtlasLeft}
          ${passportStripHTML}
        </div>
        ${sel ? `
          <div class="${cx(TW.card, TW.worldAtlasInspector)}" id="world-country-inspector">
            <div class="${TW.sectionHeaderRow}">
              <div>
                <strong class="${TW.cardTitle}">${esc(sel.country_name || sel.name)}</strong>
                <div class="${cx(TW.muted, TW.smallNote)}">${esc(selRegionTxt)}${sel.cities_count ? ` · ${esc(ru ? `${sel.cities_count} ${formatRuPlural(sel.cities_count, 'город', 'города', 'городов')}` : `${sel.cities_count} ${Number(sel.cities_count) === 1 ? 'city' : 'cities'}`)}` : ''}</div>
              </div>
              <span class="${pillClass({ tone: visaToneClass(selVisaTxt) })}">${esc(selVisaTxt)}</span>
            </div>
            <div class="${TW.inspectorMetrics}">
              ${kvRow({ label: ru ? 'ВВП / душу' : 'GDP / cap', value: fmtGDPPerCap(sel), labelMuted: true, num: true, bold: true })}
              ${kvRow({ label: ru ? 'Индекс стоимости жизни' : 'CoL Index', value: sel.col_index ? String(Math.round(sel.col_index)) : '—', labelMuted: true, num: true, bold: true })}
              ${kvRow({ label: ru ? 'Эффективный налог' : 'Effective Tax', value: selEffTax > 0 ? `${selEffTax.toFixed(1)}%` : '—', labelMuted: true, num: true, bold: true })}
              ${kvRow({ label: ru ? 'Медицина' : 'Healthcare', value: selHealth > 0 ? `${selHealth}/100` : '—', labelMuted: true, num: true, bold: true, tone: selHealth >= 75 ? 'pos' : '' })}
              ${kvRow({ label: ru ? 'Безопасность' : 'Safety', value: `${selSafety}/100`, labelMuted: true, num: true, bold: true, tone: selSafety >= 75 ? 'pos' : '' })}
            </div>
            ${isOwnCountry ? renderInstitutionBadgesHTML(ovData, ru) : ''}
            <div class="${cx(TW.formStack, TW.dividerTop)}">
              ${age >= 12 ? `<button class="${btnClass({ variant: 'primary' })}" data-atlas-lang="${esc(sel.iso3)}" type="button">${esc(ru ? 'Изучать язык' : 'Study Language')}</button>` : ''}
              ${age >= 16 && !isOwnCountry ? `<button class="${btnClass()}" data-atlas-study-abroad="${esc(sel.iso3)}" type="button">${icon('graduation', TW.icoXs)} ${esc(ru ? 'Поступить в вуз страны' : 'Study Abroad Here')}</button>` : ''}
              ${age >= 18 ? `<button class="${btnClass()}" data-atlas-trip="${esc(sel.iso3)}" type="button">${icon('plane', TW.icoXs)} ${esc(ru ? 'Поездка / Отпуск' : 'Book Trip / Vacation')}</button>` : ''}
              ${age >= 18 && !isOwnCountry ? `
                <button class="${btnClass()}" data-atlas-compare="${esc(sel.iso3)}" type="button">${icon('scale', TW.icoXs)} ${esc(ru ? 'Сравнить с текущим городом' : 'Compare With Current City')}</button>
                <button class="${btnClass()}" data-atlas-relocate-modal="${esc(sel.iso3)}" type="button">${icon('globe', TW.icoXs)} ${esc(ru ? 'Переезд и визы' : 'Relocation & Visas')}</button>`
                : age < 18
                  ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Самостоятельные поездки, визы и переезд доступны с 18 лет.' : 'Independent travel, visas, and relocation unlock at age 18.')}</div>`
                  : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Вы уже являетесь гражданином этой страны.' : 'You already hold citizenship in this country.')}</div>`}
            </div>
          </div>` : ''}
      </div>`;

    const searchInp = el.querySelector<HTMLInputElement>('#atlas-unified-search');
    if (searchInp) {
      searchInp.addEventListener('input', () => {
        state.atlasSearch = searchInp.value;
        if (searchInp.value.trim().length >= 2 && views.onSearchGlobalCities) {
          views.onSearchGlobalCities(searchInp.value.trim());
        }
        renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
        const again = el.querySelector<HTMLInputElement>('#atlas-unified-search');
        if (again) { again.focus(); again.setSelectionRange(again.value.length, again.value.length); }
      });
    }
    el.querySelectorAll<HTMLElement>('[data-atlas-view]').forEach((btn) => btn.addEventListener('click', () => {
      state.atlasView = btn.dataset.atlasView || 'map';
      renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
    }));
    el.querySelectorAll<HTMLElement>('[data-atlas-visa-filter]').forEach((btn) => btn.addEventListener('click', () => {
      wState.atlasVisaFilter = btn.dataset.atlasVisaFilter || 'all';
      renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
    }));
    el.querySelectorAll<HTMLElement>('[data-map-ov]').forEach((btn) => {
      btn.addEventListener('click', () => { state.mapOverlay = btn.dataset.mapOv || 'gdp'; renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions); });
    });
    bindWorldMapInteractions(el, list, ov === 'geo' ? 'stability' : ov, (iso) => {
      state.mapSelectedIso = iso;
      renderWorldGroup(effectiveSub, countries, views, onApply, onSelectMapISO, onOpenActions);
    });
    el.querySelectorAll<HTMLElement>('[data-pick-country]').forEach((row) => row.addEventListener('click', () => {
      state.mapSelectedIso = row.dataset.pickCountry || '';
      state.worldSub = 'map';
      renderWorldGroup('map', countries, views, onApply, onSelectMapISO, onOpenActions);
    }));
    el.querySelectorAll<HTMLElement>('[data-apply-hukou]').forEach((btn) => btn.addEventListener('click', () => {
      if (onApply) void onApply('apply_hukou_points', {});
    }));
    el.querySelectorAll<HTMLElement>('[data-atlas-lang]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasLang) || sel;
      if (!target) return;
      if (views.onOpenLangCourseModal) views.onOpenLangCourseModal(target);
      else openLanguageCourseModal(target, mobView, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-atlas-study-abroad]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasStudyAbroad) || sel;
      if (!target) return;
      if (views.onOpenStudyAbroadModal) views.onOpenStudyAbroadModal(target);
    }));
    el.querySelectorAll<HTMLElement>('[data-atlas-trip]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasTrip) || sel;
      if (!target) return;
      const own = Boolean(homeISO && String(target.iso3 || '').toUpperCase() === homeISO);
      if (views.onOpenTripModal) views.onOpenTripModal(target, own);
      else openTripModal(target, views.travel as PanelViewData | null | undefined, own, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-atlas-relocate-modal], [data-open-relocate-iso]').forEach((btn) => btn.addEventListener('click', () => {
      const iso = btn.dataset.atlasRelocateModal || btn.dataset.openRelocateIso;
      const target = list.find((c) => c.iso3 === iso) || sel;
      if (!target) return;
      if (views.onOpenRelocateModal) views.onOpenRelocateModal(target);
      else openRelocateCountryModal(target, mobView, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-atlas-compare]').forEach((btn) => btn.addEventListener('click', () => {
      const target = list.find((c) => c.iso3 === btn.dataset.atlasCompare) || sel;
      if (!target) return;
      if (views.onOpenCityCompareModal) views.onOpenCityCompareModal(target);
      else openCityCompareModal(target, views.planner_city as PanelViewData | null | undefined, () => openRelocateCountryModal(target, mobView, onApply));
    }));
    el.querySelectorAll<HTMLElement>('[data-atlas-relocate-city]').forEach((btn) => btn.addEventListener('click', () => {
      const iso = btn.dataset.atlasIso || '';
      const defId = btn.dataset.atlasRelocateCity || '';
      const foundCountry = list.find((c) => c.iso3 === iso) || null;
      const target: CountryRowLike | PanelRecord = foundCountry || { iso3: iso, country_name: resolveCountryName(iso), cities: defId ? [{ def_id: defId, name: defId }] : [] };
      if (views.onOpenRelocateModal) views.onOpenRelocateModal(target);
      else openRelocateCountryModal(target, mobView, onApply);
    }));
    return;
  }
  if (effectiveSub === 'news') {
    const wnView = views.world_news as PanelViewData | null | undefined;
    const items = ((wnView && wnView.items) || []) as PanelRecord[];
    const ruNewsDomains: Record<string, string> = {
      world: 'Мир', macro: 'Макро', economy: 'Экономика', geopolitics: 'Геополитика',
      policy: 'Политика', climate: 'Климат', tech: 'Технологии', market: 'Рынки',
      markets: 'Рынки', health: 'Здоровье', society: 'Общество', finance: 'Финансы',
      career: 'Карьера', family: 'Семья', education: 'Образование', civic: 'Общество',
    };
    const newsHTML = items.map((n) => {
      const cleanDate = String(n.date || '').replace(/\s*\([^)]*\)/g, '').trim();
      const sent = normalizeSentiment(n.sentiment);
      const imp = normalizeImportance(n.importance || 'notable');
      const domKey = String(n.domain || n.category || 'world');
      return `
      <article class="${chronRowClass(sent, imp, { extra: `chron-sent-${sent} chron-imp-${imp}` })}">
        <div class="${TW.chronCardBody}">
          <div class="${TW.chronMetaLine}">
            <span class="${TW.chronDate}">${esc(cleanDate)}</span>
            <span class="${TW.chronSep}">·</span>
            <span class="${TW.chronCatLbl}">${esc(t(`story.filter_${domKey}`, ru ? (ruNewsDomains[domKey.toLowerCase()] || humanizeEnum(domKey)) : humanizeEnum(domKey)))}</span>
            ${n.affects_actor ? `<span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Затрагивает вас' : 'Affects You')}</span>` : ''}
          </div>
          <div class="${imp === 'milestone' ? TW.chronHeadlineMilestone : TW.chronHeadline}">${esc(n.text)}</div>
        </div>
      </article>`;
    }).join('');

    el.innerHTML = `
      <div class="card">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('globe', TW.icoXs)} ${esc(ru ? 'Мировые новости и макрособытия' : 'World Macro News & Personal Exposure')}</strong>
          <span class="${pillClass()}">${items.length}</span>
        </div>
        ${newsHTML ? `<div class="${TW.chronicleList}">${newsHTML}</div>` : emptyState({
          iconId: 'i-globe',
          title: ru ? 'Мировых новостей пока нет' : 'No World Headlines Yet',
          description: ru ? 'Крупные макроэкономические и геополитические события появятся здесь по ходу симуляции.' : 'Major macroeconomic and geopolitical events will appear here as time advances.',
        })}
      </div>
      <div id="world-news-geo-wrap" class="panel-body-stack"></div>`;
    const geoWrap = el.querySelector<HTMLElement>('#world-news-geo-wrap');
    if (geoWrap && views.geo) {
      renderCapitalPanel(geoWrap, 'geo', views.geo, onApply);
    }
    return;
  }
  if (effectiveSub === 'geo' || effectiveSub === 'remit') {
    renderCapitalPanel(el, effectiveSub, views[effectiveSub], onApply);
  }
}
