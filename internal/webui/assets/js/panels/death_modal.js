/* End-of-Life Reflection, Shareable Life Card & Dynasty Succession Modal */

import { state, $, showToast, isLightTheme } from '../state.js';
import { formatMoney, formatReserveDeltaMinor, formatAge, esc } from '../format.js';
import { localizeCountryISO } from '../i18n_ui.js';
import { buildShareableLifeCardSVG } from '../render_viz.js';
import { resolveCountryName } from './center_shared.js';

function isDesktopSaveConfirmed(res) {
  if (!res) return false;
  if (typeof res === 'string') return res.trim().length > 0;
  if (typeof res === 'object') {
    if (res.canceled === true || res.cancelled === true) return false;
    if (typeof res.saved === 'boolean') return res.saved;
    return Boolean(res.path);
  }
  return Boolean(res);
}

export function renderDeathModal(summary, reflection, onHeir, onNewLife, onEvolvedWorld) {
  if (typeof reflection === 'function') {
    onEvolvedWorld = onNewLife;
    onNewLife = onHeir;
    onHeir = reflection;
    reflection = null;
  }
  const body = $('death-summary-body');
  const foot = $('death-modal-foot');
  if (!body) return;
  const ru = state.lang === 'ru';
  const meta = (summary && summary.meta) || {};
  const ov = (state.bundle && state.bundle.overview) || {};
  const heirs = (summary && summary.items) || [];
  const eligibleHeirs = heirs.filter((h) => h.eligible);
  const cardSVG = buildShareableLifeCardSVG(summary, ov, state.lang);
  const heirBtns = eligibleHeirs.map((h, idx) =>
    `<button class="cmd-btn${idx === 0 ? ' cmd-primary' : ''}" data-heir-id="${esc(h.entity_id)}" type="button">${esc(ru ? 'Продолжить за' : 'Continue as')} ${esc(h.name)} · ${esc(h.relation)} · ${esc(formatAge(h.age_years, state.lang))}</button>`
  ).join('');
  const refMeta = (reflection && reflection.meta) || {};
  const refItems = (reflection && reflection.items) || [];
  const refAlbum = Array.isArray(refMeta.album) ? refMeta.album : [];
  const unachieved = Array.isArray(refMeta.unachieved_dreams) ? refMeta.unachieved_dreams : [];
  const estranged = Array.isArray(refMeta.estranged_kin) ? refMeta.estranged_kin : [];
  const farewells = Array.isArray(refMeta.farewells) ? refMeta.farewells : [];
  const trivia = Array.isArray(refMeta.quirky_trivia) ? refMeta.quirky_trivia : [];
  const helplines = Array.isArray(refMeta.crisis_helplines) ? refMeta.crisis_helplines : [];
  const cohortPeers = Array.isArray(refMeta.cohort_peers) ? refMeta.cohort_peers : [];
  const ngos = Array.isArray(refMeta.humanitarian_ngos) ? refMeta.humanitarian_ngos : [];
  let reflectionHTML = '';
  const isNumericCell = (val) => /^[+\-−]?\d[\d.,\s/%a-zA-Zа-яА-ЯёЁ]*$/.test(String(val || '').trim()) && /\d/.test(String(val || '')) && !/[а-яА-ЯёЁa-zA-Z]{4,}/.test(String(val || ''));
  if (refItems.length > 0 || farewells.length > 0) {
    const refRows = refItems.map((m) => `<tr>
      <td class="bold">${esc(m.label)}</td>
      <td class="${isNumericCell(m.actor_value) ? 'num' : ''}">${esc(m.actor_value)}</td>
      <td class="${isNumericCell(m.benchmark_text) ? 'num' : ''}">${esc(m.benchmark_text)}</td>
      <td class="${isNumericCell(m.delta_text) ? 'num ' : ''}accent">${esc(m.delta_text)}</td>
      <td class="muted">${esc(m.source_note)}</td>
    </tr>`).join('');
    const albumChips = refAlbum.slice(0, 8).map((a) => `<span class="pill${a.echoed ? ' pos' : ''}">${esc(a.title)} · ${esc(formatAge(a.age_years, state.lang))}${a.detail ? ' · ' + esc(a.detail) : ''}</span>`).join(' ');
    const peersHTML = cohortPeers.length
      ? `<div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Сверстники по миру' : 'Global Cohort Peers')}</div>
          ${cohortPeers.map((p) => {
            const pCountry = p.country_iso3 ? localizeCountryISO(p.country_iso3, '', state.lang) : '';
            return `<div class="small-note"><strong>${esc(p.name)}</strong>${pCountry ? ` · <span class="muted">${esc(pCountry)}</span>` : ''} — ${esc(p.summary_text || '')}</div>`;
          }).join('')}
        </div>`
      : '';
    const ngosHTML = ngos.length
      ? `<div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Мир этой жизни · офлайн-справочник' : 'The World This Life Met · Offline Directory')}</div>
          ${ngos.map((n) => `<div class="muted small-note"><strong>${esc(n.name)}</strong> · ${esc(n.domain_hint)} — ${esc(n.focus_text || '')}</div>`).join('')}
        </div>`
      : '';
    const epilogueHTML = `
      <div class="form-stack divider-top">
        ${refMeta.custom_epitaph ? `<div class="sub-card small-note"><em>“${esc(refMeta.custom_epitaph)}”</em></div>` : ''}
        ${farewells.length ? `<div class="sub-card form-stack">
          <div class="section-title">${esc(ru ? 'Прощальные слова' : 'Farewells')}</div>
          ${farewells.map((f) => `<div class="small-note">${esc(f)}</div>`).join('')}
        </div>` : ''}
        ${unachieved.length ? `<div class="form-stack">
          <div class="section-title">${esc(ru ? 'Несбывшиеся мечты' : 'Unachieved Dreams')}</div>
          <div class="action-row">${unachieved.map((u) => `<span class="pill pill-subtle">${esc(u)}</span>`).join('')}</div>
        </div>` : ''}
        ${estranged.length ? `<div class="sub-card small-note warn"><strong>${esc(ru ? 'Отчуждённые близкие' : 'Estranged Kin')}:</strong> ${estranged.map((k) => esc(k)).join(' · ')}</div>` : ''}
        ${trivia.length ? `<div class="kpi-strip">${trivia.map((q) => `<div class="kpi-box"><div class="kpi-lbl">${esc(q.label)}</div><div class="kpi-val">${esc(q.value)}</div></div>`).join('')}</div>` : ''}
        ${peersHTML}
        ${ngosHTML}
        <div class="action-row divider-top">
          <button id="btn-copy-ai-prompt" class="cmd-btn" type="button">${esc(ru ? 'Копировать промпт для внешнего ИИ' : 'Copy Prompt for External AI')}</button>
          <button id="btn-copy-plain-summary" class="cmd-btn" type="button">${esc(ru ? 'Копировать сводку текстом' : 'Copy Plain-Text Life Summary')}</button>
        </div>
        ${helplines.length ? `<div class="muted small-note divider-top">${esc(ru ? 'Кризисная поддержка · офлайн: ' : 'Crisis Support · Offline: ')}${helplines.map((h) => `${esc(h.name)} · ${esc(h.phone)} · ${esc(h.url)}`).join(' · ')}</div>` : ''}
      </div>`;
    reflectionHTML = `
      <div class="card form-stack" id="death-reflection-panel">
        <div class="section-title">${esc(ru ? 'Офлайн-рефлексия и эпилог' : 'Offline Birth-Cohort Reflection & Death Epilogue')}</div>
        <div class="muted small-note">${esc(refMeta.summary_note || '')}</div>
        ${refRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th>${esc(ru ? 'Итог' : 'Life')}</th><th>${esc(ru ? 'Ориентир' : 'Cohort')}</th><th>Δ</th><th>${esc(ru ? 'Источник' : 'Source')}</th></tr></thead><tbody>${refRows}</tbody></table></div>` : ''}
        ${albumChips ? `<div class="action-row">${albumChips}</div>` : ''}
        ${epilogueHTML}
        <div class="muted small-note">${esc(refMeta.offline_privacy_footnote || '')}</div>
      </div>`;
  }
  const deathFootHTML = `
    <label class="field-label-inline" for="death-pet-custody"><span>${esc(ru ? 'Питомцы' : 'Pet Custody')}</span>
      <select id="death-pet-custody" class="compact-select">
        <option value="transfer_to_heir">${esc(ru ? 'Наследнику' : 'Transfer to Heir')}</option>
        <option value="rehome_shelter">${esc(ru ? 'В приют' : 'Rehome / Shelter')}</option>
        <option value="keep_with_retiree">${esc(ru ? 'Оставить в семье' : 'Keep with Retiree')}</option>
      </select>
    </label>
    <div class="footer-btn-group">
      <button id="btn-death-newlife" class="cmd-btn" type="button">${esc(ru ? 'Начать новую жизнь' : 'Start New Life')}</button>
      <button id="btn-death-evolved-world" class="cmd-btn${eligibleHeirs.length ? '' : ' cmd-primary'}" type="button">${esc(ru ? 'Новая жизнь в развившемся мире' : 'Start New Life in Evolved World')}</button>
      ${heirBtns}
    </div>`;
  body.innerHTML = `
    <div class="form-stack">
      <div class="life-card-preview">${cardSVG}</div>
      <div class="action-row">
        <button id="btn-lifecard-svg" class="cmd-btn" type="button">${esc(ru ? 'Скачать векторную карточку' : 'Download Vector Card')}</button>
        <button id="btn-lifecard-png" class="cmd-btn" type="button">${esc(ru ? 'Скачать карточку PNG' : 'Download Life Card PNG')}</button>
        <button id="btn-death-pdf-album" class="cmd-btn" type="button">${esc(ru ? 'Печатный альбом PDF' : 'Printable Life Album PDF')}</button>
      </div>
      ${reflectionHTML}
      ${!eligibleHeirs.length ? `<div class="muted small-note">${esc(ru ? 'Подходящих наследников для продолжения нет.' : 'No eligible heirs for succession.')}</div>` : ''}
      ${foot ? '' : `<div class="card form-stack">${deathFootHTML}</div>`}
    </div>`;
  if (foot) foot.innerHTML = deathFootHTML;
  const footScope = foot || body;
  const svgBtn = body.querySelector('#btn-lifecard-svg') || $('btn-lifecard-svg');
  if (svgBtn) {
    svgBtn.addEventListener('click', async () => {
      const fn = `birthseed_lifecard_${state.timelineId}.svg`;
      if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
        const saveRes = await globalThis.birthseedDesktop.saveTextFile(fn, cardSVG);
        if (isDesktopSaveConfirmed(saveRes)) {
          showToast(ru ? 'Векторная карточка сохранена' : 'Vector life card saved');
        } else if (saveRes && typeof saveRes === 'object' && saveRes.error) {
          showToast(String(saveRes.error), true);
        }
      } else {
        const blob = new Blob([cardSVG], { type: 'image/svg+xml' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = fn;
        a.click();
        URL.revokeObjectURL(url);
      }
    });
  }
  const pngBtn = body.querySelector('#btn-lifecard-png') || $('btn-lifecard-png');
  if (pngBtn) {
    pngBtn.addEventListener('click', () => {
      const blob = new Blob([cardSVG], { type: 'image/svg+xml;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const img = new Image();
      img.onload = () => {
        const canvas = document.createElement('canvas');
        canvas.width = 800;
        canvas.height = 420;
        const ctx = canvas.getContext('2d');
        if (ctx) ctx.drawImage(img, 0, 0);
        URL.revokeObjectURL(url);
        const a = document.createElement('a');
        a.href = canvas.toDataURL('image/png');
        a.download = `birthseed_lifecard_${state.timelineId}.png`;
        a.click();
      };
      img.src = url;
    });
  }
  footScope.querySelectorAll('[data-heir-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const petSel = $('death-pet-custody') || footScope.querySelector('select');
      const petCustody = (petSel && petSel.value) || 'transfer_to_heir';
      if (onHeir) onHeir(Number(btn.dataset.heirId), petCustody);
    });
  });
  const evolvedBtn = footScope.querySelector('#btn-death-evolved-world') || $('btn-death-evolved-world');
  if (evolvedBtn && onEvolvedWorld) evolvedBtn.addEventListener('click', onEvolvedWorld);
  const newBtn = footScope.querySelector('#btn-death-newlife') || $('btn-death-newlife');
  if (newBtn && onNewLife) newBtn.addEventListener('click', onNewLife);
  const aiBtn = $('btn-copy-ai-prompt');
  if (aiBtn) {
    aiBtn.addEventListener('click', () => {
      if (navigator.clipboard && refMeta.biography_prompt) navigator.clipboard.writeText(refMeta.biography_prompt).catch(() => {});
    });
  }
  const plainBtn = $('btn-copy-plain-summary');
  if (plainBtn) {
    plainBtn.addEventListener('click', () => {
      if (navigator.clipboard && refMeta.plain_text_summary) navigator.clipboard.writeText(refMeta.plain_text_summary).catch(() => {});
    });
  }
}
