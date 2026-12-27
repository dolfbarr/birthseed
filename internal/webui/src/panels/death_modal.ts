/* End-of-Life Reflection, Shareable Life Card & Dynasty Succession Modal */

import { state, $, showToast } from '../state.js';
import { formatAge, esc } from '../format.js';
import { localizeCountryISO } from '../i18n_ui.js';
import { buildShareableLifeCardSVG } from '../render_viz.js';
import { TW, btnClass, pillClass, cx } from '../tw_classes.js';
import type { DesktopSaveResultLike, PanelRecord, PanelViewData } from '../types/panels.js';

function isDesktopSaveConfirmed(res: unknown): boolean {
  if (!res) return false;
  if (typeof res === 'string') return res.trim().length > 0;
  if (typeof res === 'object') {
    const obj = res as DesktopSaveResultLike;
    if (obj.canceled === true || obj.cancelled === true) return false;
    if (typeof obj.saved === 'boolean') return obj.saved;
    return Boolean(obj.path);
  }
  return Boolean(res);
}

type HeirHandler = (heirId: number, petCustody: string) => void;
type VoidHandler = () => void;

export function renderDeathModal(
  summary: PanelViewData | null | undefined,
  reflection: PanelViewData | HeirHandler | null | undefined,
  onHeir?: HeirHandler | VoidHandler | null,
  onNewLife?: VoidHandler | null,
  onEvolvedWorld?: VoidHandler | null,
): void {
  let refl: PanelViewData | null | undefined;
  let heirCb: HeirHandler | null | undefined;
  let newLifeCb: VoidHandler | null | undefined;
  let evolvedCb: VoidHandler | null | undefined;

  if (typeof reflection === 'function') {
    evolvedCb = onNewLife;
    newLifeCb = onHeir as VoidHandler | null | undefined;
    heirCb = reflection;
    refl = null;
  } else {
    refl = reflection;
    heirCb = onHeir as HeirHandler | null | undefined;
    newLifeCb = onNewLife;
    evolvedCb = onEvolvedWorld;
  }

  const body = $('death-summary-body');
  const foot = $('death-modal-foot');
  if (!body) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const heirs = (summary && Array.isArray(summary.items) ? summary.items : []) as PanelRecord[];
  const eligibleHeirs = heirs.filter((h) => Boolean(h.eligible));
  const cardSVG = buildShareableLifeCardSVG(summary, ov, state.lang);
  const heirBtns = eligibleHeirs.map((h, idx) =>
    `<button class="${btnClass({ variant: idx === 0 ? 'primary' : 'secondary' })}" data-heir-id="${esc(h.entity_id)}" type="button">${esc(ru ? 'Продолжить за' : 'Continue as')} ${esc(h.name)} · ${esc(h.relation)} · ${esc(formatAge(h.age_years as number | string | null | undefined, state.lang))}</button>`,
  ).join('');
  const refMeta = ((refl && refl.meta) || {}) as PanelRecord;
  const refItems = (refl && Array.isArray(refl.items) ? refl.items : []) as PanelRecord[];
  const refAlbum = (Array.isArray(refMeta.album) ? refMeta.album : []) as PanelRecord[];
  const unachieved = (Array.isArray(refMeta.unachieved_dreams) ? refMeta.unachieved_dreams : []) as unknown[];
  const estranged = (Array.isArray(refMeta.estranged_kin) ? refMeta.estranged_kin : []) as unknown[];
  const farewells = (Array.isArray(refMeta.farewells) ? refMeta.farewells : []) as unknown[];
  const trivia = (Array.isArray(refMeta.quirky_trivia) ? refMeta.quirky_trivia : []) as PanelRecord[];
  const helplines = (Array.isArray(refMeta.crisis_helplines) ? refMeta.crisis_helplines : []) as PanelRecord[];
  const cohortPeers = (Array.isArray(refMeta.cohort_peers) ? refMeta.cohort_peers : []) as PanelRecord[];
  const ngos = (Array.isArray(refMeta.humanitarian_ngos) ? refMeta.humanitarian_ngos : []) as PanelRecord[];
  let reflectionHTML = '';
  const isNumericCell = (val: unknown): boolean =>
    /^[+\-−]?\d[\d.,\s/%a-zA-Zа-яА-ЯёЁ]*$/.test(String(val || '').trim())
    && /\d/.test(String(val || ''))
    && !/[а-яА-ЯёЁa-zA-Z]{4,}/.test(String(val || ''));
  if (refItems.length > 0 || farewells.length > 0) {
    const refRows = refItems.map((m) => `<tr>
      <td class="${TW.bold}">${esc(m.label)}</td>
      <td class="${isNumericCell(m.actor_value) ? TW.num : ''}">${esc(m.actor_value)}</td>
      <td class="${isNumericCell(m.benchmark_text) ? TW.num : ''}">${esc(m.benchmark_text)}</td>
      <td class="${cx(isNumericCell(m.delta_text) && TW.num, TW.accent)}">${esc(m.delta_text)}</td>
      <td class="${TW.muted}">${esc(m.source_note)}</td>
    </tr>`).join('');
    const albumChips = refAlbum.slice(0, 8).map((a) => `<span class="${pillClass({ tone: a.echoed ? 'pos' : '' })}">${esc(a.title)} · ${esc(formatAge(a.age_years as number | string | null | undefined, state.lang))}${a.detail ? ' · ' + esc(a.detail) : ''}</span>`).join(' ');
    const peersHTML = cohortPeers.length
      ? `<div class="${cx(TW.subCard, TW.formStack)}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Сверстники по миру' : 'Global Cohort Peers')}</div>
          ${cohortPeers.map((p) => {
            const pCountry = p.country_iso3 ? localizeCountryISO(String(p.country_iso3), '', state.lang) : '';
            return `<div class="${TW.smallNote}"><strong>${esc(p.name)}</strong>${pCountry ? ` · <span class="${TW.muted}">${esc(pCountry)}</span>` : ''} — ${esc(p.summary_text || '')}</div>`;
          }).join('')}
        </div>`
      : '';
    const ngosHTML = ngos.length
      ? `<div class="${cx(TW.subCard, TW.formStack)}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Мир этой жизни · офлайн-справочник' : 'The World This Life Met · Offline Directory')}</div>
          ${ngos.map((n) => `<div class="${cx(TW.muted, TW.smallNote)}"><strong>${esc(n.name)}</strong> · ${esc(n.domain_hint)} — ${esc(n.focus_text || '')}</div>`).join('')}
        </div>`
      : '';
    const epilogueHTML = `
      <div class="${cx(TW.formStack, TW.dividerTop)}">
        ${refMeta.custom_epitaph ? `<div class="${cx(TW.subCard, TW.smallNote)}"><em>“${esc(refMeta.custom_epitaph)}”</em></div>` : ''}
        ${farewells.length ? `<div class="${cx(TW.subCard, TW.formStack)}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Прощальные слова' : 'Farewells')}</div>
          ${farewells.map((f) => `<div class="${TW.smallNote}">${esc(f)}</div>`).join('')}
        </div>` : ''}
        ${unachieved.length ? `<div class="${TW.formStack}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Несбывшиеся мечты' : 'Unachieved Dreams')}</div>
          <div class="${TW.actionRow}">${unachieved.map((u) => `<span class="${pillClass({ tone: 'subtle' })}">${esc(u)}</span>`).join('')}</div>
        </div>` : ''}
        ${estranged.length ? `<div class="${cx(TW.subCard, TW.smallNote, TW.warn)}"><strong>${esc(ru ? 'Отчуждённые близкие' : 'Estranged Kin')}:</strong> ${estranged.map((k) => esc(k)).join(' · ')}</div>` : ''}
        ${trivia.length ? `<div class="${TW.kpiStrip}">${trivia.map((q) => `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(q.label)}</div><div class="${TW.kpiVal}">${esc(q.value)}</div></div>`).join('')}</div>` : ''}
        ${peersHTML}
        ${ngosHTML}
        <div class="${cx(TW.actionRow, TW.dividerTop)}">
          <button id="btn-copy-ai-prompt" class="${btnClass()}" type="button">${esc(ru ? 'Копировать промпт для внешнего ИИ' : 'Copy Prompt for External AI')}</button>
          <button id="btn-copy-plain-summary" class="${btnClass()}" type="button">${esc(ru ? 'Копировать сводку текстом' : 'Copy Plain-Text Life Summary')}</button>
        </div>
        ${helplines.length ? `<div class="${cx(TW.muted, TW.smallNote, TW.dividerTop)}">${esc(ru ? 'Кризисная поддержка · офлайн: ' : 'Crisis Support · Offline: ')}${helplines.map((h) => `${esc(h.name)} · ${esc(h.phone)} · ${esc(h.url)}`).join(' · ')}</div>` : ''}
      </div>`;
    reflectionHTML = `
      <div class="${cx(TW.card, TW.formStack)}" id="death-reflection-panel">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Офлайн-рефлексия и эпилог' : 'Offline Birth-Cohort Reflection & Death Epilogue')}</div>
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(refMeta.summary_note || '')}</div>
        ${refRows ? `<div class="${TW.dataTableWrap}"><table class="${TW.dataTable}"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th>${esc(ru ? 'Итог' : 'Life')}</th><th>${esc(ru ? 'Ориентир' : 'Cohort')}</th><th>Δ</th><th>${esc(ru ? 'Источник' : 'Source')}</th></tr></thead><tbody>${refRows}</tbody></table></div>` : ''}
        ${albumChips ? `<div class="${TW.actionRow}">${albumChips}</div>` : ''}
        ${epilogueHTML}
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(refMeta.offline_privacy_footnote || '')}</div>
      </div>`;
  }
  const deathFootHTML = `
    <label class="${TW.fieldLabelInline}" for="death-pet-custody"><span>${esc(ru ? 'Питомцы' : 'Pet Custody')}</span>
      <select id="death-pet-custody" class="${TW.compactSelect}">
        <option value="transfer_to_heir">${esc(ru ? 'Наследнику' : 'Transfer to Heir')}</option>
        <option value="rehome_shelter">${esc(ru ? 'В приют' : 'Rehome / Shelter')}</option>
        <option value="keep_with_retiree">${esc(ru ? 'Оставить в семье' : 'Keep with Retiree')}</option>
      </select>
    </label>
    <div class="${TW.footerBtnGroup}">
      <button id="btn-death-newlife" class="${btnClass()}" type="button">${esc(ru ? 'Начать новую жизнь' : 'Start New Life')}</button>
      <button id="btn-death-evolved-world" class="${btnClass({ variant: eligibleHeirs.length ? 'secondary' : 'primary' })}" type="button">${esc(ru ? 'Новая жизнь в развившемся мире' : 'Start New Life in Evolved World')}</button>
      ${heirBtns}
    </div>`;
  body.innerHTML = `
    <div class="${TW.formStack}">
      <div class="${TW.lifeCardPreview}">${cardSVG}</div>
      <div class="${TW.actionRow}">
        <button id="btn-lifecard-svg" class="${btnClass()}" type="button">${esc(ru ? 'Скачать векторную карточку' : 'Download Vector Card')}</button>
        <button id="btn-lifecard-png" class="${btnClass()}" type="button">${esc(ru ? 'Скачать карточку PNG' : 'Download Life Card PNG')}</button>
        <button id="btn-death-pdf-album" class="${btnClass()}" type="button">${esc(ru ? 'Печатный альбом PDF' : 'Printable Life Album PDF')}</button>
      </div>
      ${reflectionHTML}
      ${!eligibleHeirs.length ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Подходящих наследников для продолжения нет.' : 'No eligible heirs for succession.')}</div>` : ''}
      ${foot ? '' : `<div class="${cx(TW.card, TW.formStack)}">${deathFootHTML}</div>`}
    </div>`;
  if (foot) foot.innerHTML = deathFootHTML;
  const footScope: HTMLElement = foot || body;
  const svgBtn = body.querySelector<HTMLElement>('#btn-lifecard-svg') || $('btn-lifecard-svg');
  if (svgBtn) {
    svgBtn.addEventListener('click', async () => {
      const fn = `birthseed_lifecard_${state.timelineId}.svg`;
      if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
        const saveRes = await globalThis.birthseedDesktop.saveTextFile(fn, cardSVG);
        if (isDesktopSaveConfirmed(saveRes)) {
          showToast(ru ? 'Векторная карточка сохранена' : 'Vector life card saved');
        } else if (saveRes && typeof saveRes === 'object' && 'error' in saveRes && saveRes.error) {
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
  const pngBtn = body.querySelector<HTMLElement>('#btn-lifecard-png') || $('btn-lifecard-png');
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
  footScope.querySelectorAll<HTMLElement>('[data-heir-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const petSel = ($('death-pet-custody') || footScope.querySelector('select')) as HTMLSelectElement | null;
      const petCustody = (petSel && petSel.value) || 'transfer_to_heir';
      if (heirCb) heirCb(Number(btn.dataset.heirId), petCustody);
    });
  });
  const evolvedBtn = footScope.querySelector<HTMLElement>('#btn-death-evolved-world') || $('btn-death-evolved-world');
  if (evolvedBtn && evolvedCb) evolvedBtn.addEventListener('click', evolvedCb);
  const newBtn = footScope.querySelector<HTMLElement>('#btn-death-newlife') || $('btn-death-newlife');
  if (newBtn && newLifeCb) newBtn.addEventListener('click', newLifeCb);
  const aiBtn = $('btn-copy-ai-prompt');
  if (aiBtn) {
    aiBtn.addEventListener('click', () => {
      if (navigator.clipboard && typeof refMeta.biography_prompt === 'string' && refMeta.biography_prompt) {
        navigator.clipboard.writeText(refMeta.biography_prompt).catch(() => {});
      }
    });
  }
  const plainBtn = $('btn-copy-plain-summary');
  if (plainBtn) {
    plainBtn.addEventListener('click', () => {
      if (navigator.clipboard && typeof refMeta.plain_text_summary === 'string' && refMeta.plain_text_summary) {
        navigator.clipboard.writeText(refMeta.plain_text_summary).catch(() => {});
      }
    });
  }
}
