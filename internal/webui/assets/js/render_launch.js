/* Launch Screen & Custom Birth Studio (F4, v2.16.0) + Mod Pack Manager Modal */

import { $, state } from './state.js';
import { esc, formatMoney } from './format.js';
import { buildAgingPortraitSVG } from './render_viz.js';

export function renderStudioPreview(poolInfo) {
  const portraitEl = $('studio-portrait-preview');
  const enEl = $('studio-name-preview-en');
  const ruEl = $('studio-name-preview-ru');
  const badgeEl = $('studio-pool-badge');
  const dlGiven = $('dl-studio-given');
  const dlSur = $('dl-studio-surname');

  const fullNameEN = (poolInfo && poolInfo.preview_full_name_en)
    || (($('launch-given-en') && $('launch-given-en').value) || '')
    || 'Birthseed Citizen';
  const fullNameRU = (poolInfo && poolInfo.preview_full_name_ru) || '';

  if (enEl) enEl.textContent = fullNameEN;
  if (ruEl) ruEl.textContent = fullNameRU ? `RU: ${fullNameRU}` : '';
  if (badgeEl && poolInfo) {
    const parts = [poolInfo.pool_id || 'anglo', poolInfo.display_order || 'given_first'];
    if (poolInfo.declension_class && poolInfo.declension_class !== 'invariant') parts.push(poolInfo.declension_class);
    if (poolInfo.dual_surname) parts.push(`dual:${poolInfo.dual_surname}`);
    if (poolInfo.wife_retains) parts.push('retain_own');
    badgeEl.textContent = parts.join(' · ');
  }

  if (dlGiven && poolInfo && Array.isArray(poolInfo.given_names)) {
    dlGiven.innerHTML = poolInfo.given_names.map((g) => `<option value="${esc(g.en)}">${esc(g.ru ? `${g.en} / ${g.ru}` : g.en)}</option>`).join('');
  }
  if (dlSur && poolInfo && Array.isArray(poolInfo.surnames)) {
    dlSur.innerHTML = poolInfo.surnames.map((s) => `<option value="${esc(s.en)}">${esc(s.ru ? `${s.en} / ${s.ru}` : s.en)}</option>`).join('');
  }

  if (poolInfo && Array.isArray(poolInfo.ethnicities) && poolInfo.ethnicities.length) {
    const opts = [{ id: '', label: state.lang === 'ru' ? 'Случайный' : 'Random' }].concat(
      poolInfo.ethnicities.map((e) => ({ id: e.id || e.en, label: state.lang === 'ru' && e.ru ? e.ru : e.en })),
    );
    fillSelectOptions('launch-ethnicity', opts);
    fillSelectOptions('launch-secondary-ethnicity', [{ id: '', label: state.lang === 'ru' ? 'Как основной' : 'Same / None' }].concat(opts.slice(1)));
  }

  if (portraitEl) {
    const ageVal = Number(($('launch-age-input') && $('launch-age-input').value) || 0);
    const genderVal = ($('launch-gender') && $('launch-gender').value)
      || (($('launch-bio-sex') && $('launch-bio-sex').value) === 'female' ? 'woman' : 'man');
    portraitEl.innerHTML = buildAgingPortraitSVG({
      full_name: fullNameEN,
      age_years: ageVal,
      health: 95,
      stress: 10,
      alive: true,
      gender_identity: genderVal,
    }, state.lang);
  }
}

export function renderStudioAttributeSummary() {
  const mode = ($('launch-studio-mode') && $('launch-studio-mode').value) || '';
  const isCustom = mode === 'custom';
  const ids = ['int', 'phy', 'cha', 'wil', 'luk'];
  let sum = 0;
  ids.forEach((k) => {
    const inp = $(`launch-attr-${k}`);
    const out = $(`val-attr-${k}`);
    if (!inp) return;
    inp.min = isCustom ? '5' : '1';
    inp.max = isCustom ? '16' : '20';
    let v = Number(inp.value || 10);
    if (isCustom) {
      v = Math.max(5, Math.min(16, v));
      inp.value = String(v);
    }
    sum += v;
    if (out) out.textContent = String(v);
  });
  const pill = $('studio-pointbuy-pill');
  if (pill) {
    if (!mode) {
      pill.textContent = state.lang === 'ru' ? 'Авто-бросок' : 'Auto Sampled';
      pill.className = 'pill';
    } else if (isCustom) {
      pill.textContent = `${sum} / 55 pts`;
      pill.className = `pill ${sum <= 55 ? 'pos' : 'neg'}`;
    } else {
      pill.textContent = `Sandbox (${sum} / 100)`;
      pill.className = 'pill pill-accent';
    }
  }
}

export function renderStudioPresetsSelect(presets) {
  const sel = $('studio-preset-select');
  if (!sel) return;
  const prev = sel.value;
  const list = Array.isArray(presets) ? presets : [];
  sel.innerHTML = `<option value="">${esc(state.lang === 'ru' ? 'Пресеты персонажа…' : 'Saved Presets…')}</option>`
    + list.map((p) => `<option value="${esc(p.id)}">${esc(p.name)}</option>`).join('');
  if (list.some((p) => p.id === prev)) sel.value = prev;
}

function fillSelectOptions(id, opts) {
  const sel = $(id);
  if (!sel || !Array.isArray(opts) || opts.length === 0) return;
  const prev = sel.value;
  sel.innerHTML = opts.map((o) => `<option value="${esc(o.id)}">${esc(o.label)}</option>`).join('');
  if (opts.some((o) => o.id === prev)) sel.value = prev;
}

export function renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers) {
  const mode = state.launchMode || 'custom_birth';
  document.querySelectorAll('[data-launch-tab]').forEach((b) => {
    const active = b.dataset.launchTab === mode;
    b.classList.toggle('active', active);
    b.setAttribute('aria-selected', active ? 'true' : 'false');
  });

  ['random_birth', 'custom_birth', 'scenario'].forEach((m) => {
    const el = $(`launch-pane-${m}`);
    if (el) el.classList.toggle('hidden', m !== mode);
  });

  // 1. Random Birth Regions
  const regWrap = $('launch-regions-list');
  if (regWrap && catalog && Array.isArray(catalog.regions)) {
    regWrap.innerHTML = catalog.regions.map((r) => `
      <button type="button" class="launch-region-card ${state.launchRegion === r.key ? 'selected' : ''}" data-region-key="${esc(r.key)}">
        <div class="bold">${esc(r.label)}</div>
        <div class="muted">${esc(String(r.country_count))} countries · ${esc(String(r.city_count))} cities</div>
      </button>`).join('');
    regWrap.querySelectorAll('[data-region-key]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.launchRegion = btn.dataset.regionKey;
        renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
      });
    });
  }

  // 2. Custom Birth Studio 186-Country / 1,116-City Explorer
  const countEl = $('launch-city-count');
  if (countEl && catalog) {
    countEl.textContent = `${catalog.total_countries || 186} countries · ${catalog.total_cities || 1116} cities`;
  }
  const cityBody = $('launch-cities-body');
  if (cityBody && catalog && Array.isArray(catalog.cities)) {
    cityBody.innerHTML = catalog.cities.map((c) => {
      const sel = state.launchCityId === c.city_id;
      return `
        <tr class="${sel ? 'selected-row' : ''}">
          <td class="bold">${esc(c.city_name)} <span class="muted">(${esc(c.country_name)})</span></td>
          <td>${esc(c.country_iso3)}</td>
          <td class="num">${esc(formatMoney(c.median_formal_wage))}</td>
          <td class="num">${Number(c.col_mult || 1).toFixed(2)}x</td>
          <td><button type="button" class="cmd-btn ${sel ? 'cmd-primary' : ''}" data-pick-city="${esc(c.city_id)}" data-pick-iso="${esc(c.country_iso3)}">${sel ? '[SELECTED]' : '[Select]'}</button></td>
        </tr>`;
    }).join('') || '<tr><td colspan="5" class="muted">No matching cities found.</td></tr>';
    cityBody.querySelectorAll('[data-pick-city]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.launchCityId = btn.dataset.pickCity;
        state.launchCountryIso3 = btn.dataset.pickIso;
        renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
        if (handlers && handlers.onStudioContextChange) handlers.onStudioContextChange();
      });
    });
  }

  if (catalog) {
    fillSelectOptions('launch-family-class', catalog.family_classes);
    fillSelectOptions('launch-bio-sex', catalog.biological_sexes);
    fillSelectOptions('launch-gender', catalog.genders);
    fillSelectOptions('launch-orientation', catalog.romantic_orientations);
    fillSelectOptions('launch-quick-start', catalog.quick_starts);
    fillSelectOptions('launch-birth-era', catalog.birth_eras);
    fillSelectOptions('launch-birth-month', catalog.birth_months);
    fillSelectOptions('launch-family-structure', catalog.family_structures);
    fillSelectOptions('launch-multiple-birth', catalog.multiple_birth_modes);
    fillSelectOptions('launch-birth-reg', catalog.birth_registration_modes);
    fillSelectOptions('launch-religion', catalog.religions);
    fillSelectOptions('launch-religiosity', catalog.religiosities);
    fillSelectOptions('launch-social-stratum', catalog.social_strata);
    fillSelectOptions('launch-livelihood', catalog.traditional_livelihoods);
    if (catalog.disabilities && catalog.disabilities.length) {
      fillSelectOptions('launch-disability', catalog.disabilities);
    }
    if (catalog.ethnicities && catalog.ethnicities.length && !($('launch-ethnicity') && $('launch-ethnicity').options.length > 1)) {
      fillSelectOptions('launch-ethnicity', catalog.ethnicities);
      fillSelectOptions('launch-secondary-ethnicity', [{ id: '', label: state.lang === 'ru' ? 'Как основной' : 'Same / None' }].concat(catalog.ethnicities.slice(1)));
    }
  }
  renderStudioPreview(state.studioNamePool);
  renderStudioAttributeSummary();
  renderStudioPresetsSelect(state.studioPresets);

  // 3. Curated Scenarios (10 Scenarios)
  const scenWrap = $('launch-scenarios-list');
  if (scenWrap && catalog && Array.isArray(catalog.scenarios)) {
    scenWrap.innerHTML = catalog.scenarios.map((s) => {
      const sel = state.launchScenarioId === s.id;
      return `
        <button type="button" class="launch-scenario-card ${sel ? 'selected' : ''}" data-pick-scen="${esc(s.id)}">
          <div class="section-header-row">
            <strong>${esc(s.title)}</strong>
            <span class="pill ${sel ? 'pos' : ''}">${esc(s.difficulty || 'standard')}</span>
          </div>
          <div class="muted">${esc(s.summary || '')}</div>
        </button>`;
    }).join('');
    scenWrap.querySelectorAll('[data-pick-scen]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.launchScenarioId = btn.dataset.pickScen;
        renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
      });
    });
  }

  // 4. Right Column: Weekly Challenge Card
  const wkSum = $('launch-weekly-summary');
  if (wkSum && weekly) {
    wkSum.textContent = `${weekly.title || 'Weekly Challenge'} · ${weekly.code || ''} · Seed #${weekly.seed || ''}${weekly.ironman ? ' · IRONMAN' : ''}`;
  }

  // 5. Right Column: Continue Saved Life & Recent Branches
  const tlWrap = $('launch-saved-list');
  if (tlWrap) {
    const list = Array.isArray(timelines) ? timelines : [];
    tlWrap.innerHTML = list.slice(0, 6).map((t) => `
      <div class="kv-row">
        <div>
          <div class="bold">${esc(t.name || t.id)}</div>
          <div class="muted">tick ${esc(String(t.head_tick || 0))} · seed ${esc(String(t.seed || ''))}${t.is_ironman ? ' · IRONMAN' : ''}</div>
        </div>
        <button type="button" class="cmd-btn" data-resume-tl="${esc(t.id)}">[Resume]</button>
      </div>`).join('') || '<p class="muted">No saved timelines yet.</p>';
    tlWrap.querySelectorAll('[data-resume-tl]').forEach((btn) => {
      btn.addEventListener('click', () => handlers && handlers.onResume && handlers.onResume(btn.dataset.resumeTl));
    });
  }

  // 6. Right Column: Mod & Locale Pack Manager
  renderPackManagerCard(packsInfo, handlers);
}

export function renderPackManagerCard(packsInfo, handlers) {
  const wrap = $('launch-packs-list');
  const metaEl = $('launch-packs-meta');
  if (!wrap) return;
  if (!packsInfo) {
    wrap.innerHTML = '<p class="muted">Loading packs…</p>';
    return;
  }
  const activeSet = new Set(packsInfo.active_order || []);
  const packs = Array.isArray(packsInfo.packs) ? packsInfo.packs : [];
  if (metaEl) {
    metaEl.textContent = `${activeSet.size} active · hash ${(packsInfo.sim_pack_hash || '').slice(0, 8)}`;
  }
  wrap.innerHTML = packs.map((p) => {
    const isActive = activeSet.has(p.id);
    const isCore = Boolean(p.builtin);
    return `
      <div class="kv-row pack-row">
        <div>
          <span class="bold">${esc(p.id)}</span>
          <span class="muted"> (${esc(p.kind || 'pack')} v${esc(p.version || '1.0')})</span>
        </div>
        <div class="footer-btn-group">
          <span class="pill ${isActive ? 'pos' : ''}">${isCore ? 'CORE OK' : (isActive ? 'ENABLED' : 'DISABLED')}</span>
          ${!isCore && !packsInfo.stateless ? `<button type="button" class="cmd-btn" data-toggle-pack="${esc(p.id)}">${isActive ? '[Disable]' : '[Enable]'}</button>` : ''}
        </div>
      </div>`;
  }).join('') || '<p class="muted">Embedded core packs active.</p>';

  wrap.querySelectorAll('[data-toggle-pack]').forEach((btn) => {
    btn.addEventListener('click', () => handlers && handlers.onTogglePack && handlers.onTogglePack(btn.dataset.togglePack));
  });
}
