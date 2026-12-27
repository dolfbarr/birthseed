/* Focused Interrupt Modal, Book of Life, Graded Chronicle & Story Group */

import { state, UI_COPY, $, updateNotificationBadge } from '../state.js';
import { esc, formatMoney, formatAge, renderSkeleton } from '../format.js';
import { t, icon, humanizeEnum } from '../i18n_ui.js';
import { rpc } from '../rpc.js';
import { emptyState } from '../ui_kit.js';
import { TW, btnClass, pillClass, chronRowClass, cx } from '../tw_classes.js';
import {
  normalizeChronDomain,
  normalizeSentiment,
  normalizeImportance,
  openLabeledFieldsModal,
} from './center_shared.js';
import type {
  ChronicleEntryWireDTO,
  InterruptDTO,
  PanelApplyFn,
  PanelRecord,
  PanelViewData,
  TimelineMetaDTO,
} from '../types/panels.js';

// Focused Decision Interrupt Modal (#dlg-interrupt) with 1–9 keyboard shortcuts, Minimize/Park & Disabled Choices
export function renderInterrupts(
  intrs: readonly InterruptDTO[] | null | undefined,
  onResolve: ((intrId: string, choiceId: string) => void) | null | undefined,
  onForkHere?: ((label: string) => void) | null,
): void {
  const dlg = $('dlg-interrupt') as HTMLDialogElement | null;
  const banner = $('minimized-decision-banner');
  if (!dlg) return;
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const ru = state.lang === 'ru';
  if (!intrs || !intrs.length || (state.autopilotEnabled && state.hideDecisionCardsAuto && !state.autopilotPausedByInterrupt)) {
    state.minimizedInterruptId = '';
    if (banner) banner.classList.add('hidden');
    if (dlg.open) dlg.close();
    updateNotificationBadge();
    return;
  }
  const head = intrs[0];
  const titleTxt = (head.title && head.title.text) || humanizeEnum(head.id);
  const cleanDate = String(ov.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  const titleEl = $('dlg-interrupt-title');
  if (titleEl) titleEl.textContent = titleTxt;
  const dateEl = $('intr-date-badge');
  if (dateEl) dateEl.textContent = cleanDate;
  const bodyEl = $('intr-body');
  if (bodyEl) bodyEl.textContent = (head.body && head.body.text) || '';
  const hintEl = $('intr-hotkey-hint');
  if (hintEl) hintEl.textContent = t('intr.hotkey_hint');

  const isMinimized = Boolean(state.minimizedInterruptId && state.minimizedInterruptId === (head.id || '__active__'));
  if (banner) {
    if (isMinimized) {
      banner.classList.remove('hidden');
      const minTitle = $('min-dec-title');
      if (minTitle) minTitle.textContent = titleTxt;
    } else {
      banner.classList.add('hidden');
    }
  }
  updateNotificationBadge();

  const autoPill = $('intr-autoresume-pill');
  if (autoPill) {
    if (state.resumePlayAfterInterrupt) {
      autoPill.classList.add('is-visible');
      autoPill.removeAttribute('aria-hidden');
      autoPill.innerHTML = `${icon('play', TW.icoXs)} ${esc(t('intr.auto_resume'))}`;
    } else {
      autoPill.classList.remove('is-visible');
      autoPill.setAttribute('aria-hidden', 'true');
      autoPill.textContent = '';
    }
  }

  // SA-70: Explain why a decision card appeared while Autopilot is enabled (milestone guardrail / manual choice).
  const apReasonEl = $('intr-autopilot-reason');
  if (apReasonEl) {
    const apOn = Boolean(state.autopilotEnabled || ov.autopilot_enabled || head.autopilot_pause_reason);
    if (apOn) {
      const reasonTxt = (head.autopilot_pause_reason && head.autopilot_pause_reason.text)
        || (ru ? 'Событие требует личного решения (правила паузы на вехах в Автопилоте).' : 'Personal decision required (Autopilot milestone guardrail settings).');
      apReasonEl.classList.remove('hidden');
      apReasonEl.innerHTML = `<div class="${TW.kvRow}"><span>${icon('bot', TW.icoXs)} <strong>${esc(ru ? 'Автопилот на паузе' : 'Autopilot Paused')}</strong></span><span class="${pillClass({ tone: 'accent' })}">${esc(reasonTxt)}</span></div>`;
    } else {
      apReasonEl.classList.add('hidden');
      apReasonEl.innerHTML = '';
    }
  }

  const choices = head.choices && head.choices.length
    ? head.choices
    : [{ id: '', label: { key: '', text: ru ? 'Продолжить' : 'Continue' } }];
  const choicesEl = $('intr-choices');
  if (choicesEl) {
    choicesEl.innerHTML = choices.map((ch, idx) => {
      const disabled = Boolean(ch.disabled);
      const costStr = ch.cost ? `<span class="${pillClass({ tone: disabled ? 'warn' : '' })}">${esc(formatMoney(ch.cost))}</span>` : '';
      const lockBadge = disabled && ch.disabled_reason ? `<span class="${pillClass({ tone: 'crit' })}">${esc(ch.disabled_reason)}</span>` : '';
      const keyBadge = idx < 9 ? `<kbd class="${TW.keycap}">${idx + 1}</kbd>` : '';
      return `<button class="${cx(TW.intrChoiceBtn, disabled && 'is-disabled')}" data-intr="${esc(head.id)}" data-choice="${esc(ch.id)}" data-choice-idx="${idx + 1}" ${disabled ? 'disabled aria-disabled="true"' : ''} type="button">
        <span class="${TW.intrChoiceLeft}">${keyBadge}<span>${esc((ch.label && ch.label.text) || humanizeEnum(ch.id) || (ru ? 'Продолжить' : 'Continue'))}</span></span>
        <span class="${TW.footerBtnGroup}">${costStr}${lockBadge}</span>
      </button>`;
    }).join('');
    choicesEl.querySelectorAll<HTMLButtonElement>('button[data-intr]').forEach((btn) => {
      btn.addEventListener('click', () => {
        if (btn.disabled || !onResolve) return;
        onResolve(btn.dataset.intr || '', btn.dataset.choice || '');
      });
    });
  }

  const secEl = $('intr-secondary-actions');
  if (secEl) {
    secEl.innerHTML = !ov.ironman_mode
      ? `<button id="btn-intr-fork-here" class="${btnClass()}" type="button">${icon('git-branch', TW.icoXs)} ${esc(t('intr.fork_here'))}</button>`
      : '';
    const fb = $('btn-intr-fork-here');
    if (fb && onForkHere) {
      fb.addEventListener('click', () => onForkHere(`${ru ? 'Развилка' : 'What-If'}: ${titleTxt}`));
    }
  }

  const mmEl = $('main-menu-overlay');
  const mainMenuVisible = Boolean(state.mainMenuOpen || (mmEl && !mmEl.classList.contains('hidden')));
  const launchDlg = $('dlg-launch') as HTMLDialogElement | null;
  const launchOpen = Boolean(launchDlg && launchDlg.open);
  if (isMinimized || mainMenuVisible || launchOpen) {
    if (dlg.open) dlg.close();
  } else if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore if another modal is transitioning */ }
  }
}

// 5A.1 Book of Life (UP-54): Header stat_delta strip deduplicating Age/City, .book-milestone for starred moments only, tone & bridge prose
export function renderBook(): void {
  const art = $('book-article');
  if (!art) return;
  const ru = state.lang === 'ru';
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const book = state.book;
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const centerBadge = $('center-badge');
  const bookFooterLeft = $('book-footer-left');
  if (!book || !book.chapters || !book.chapters.length) {
    if (centerBadge) centerBadge.textContent = t('story.prologue');
    if (bookFooterLeft) bookFooterLeft.textContent = `${t('story.prologue')} · ${String(ov.city_name || 'Birthseed')}`;
    art.innerHTML = `
      <div class="card">
        <div class="${TW.bookMeta}">${esc(ov.date || '')} · ${esc(ov.city_name || '')}${ov.country_name ? ', ' + esc(ov.country_name) : ''}</div>
        <h1 class="${TW.bookHeadline}">${esc(ov.full_name || 'Birthseed')}</h1>
        <p class="${TW.bookProse}">${esc(copy.noChapters)}</p>
      </div>`;
    return;
  }
  const ch = book.chapters[state.chapterIdx] || book.chapters[book.chapters.length - 1];
  if (centerBadge) centerBadge.textContent = `${ru ? 'Глава' : 'Ch.'} ${ch.number}`;
  if (bookFooterLeft) {
    const evCount = Number(book.total_events || 0);
    const chLabel = ru
      ? `Глава ${state.chapterIdx + 1} из ${book.chapters.length}`
      : `Chapter ${state.chapterIdx + 1} of ${book.chapters.length}`;
    if (evCount > 0) {
      const mod10 = evCount % 10;
      const mod100 = evCount % 100;
      const ruUnit = (mod10 === 1 && mod100 !== 11) ? 'веха' : (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14) ? 'вехи' : 'вех');
      const unit = ru ? ruUnit : (evCount === 1 ? 'milestone' : 'milestones');
      bookFooterLeft.textContent = `${chLabel} · ${evCount} ${unit}`;
    } else {
      bookFooterLeft.textContent = chLabel;
    }
  }

  const rawHighlights = (Array.isArray(ch.highlights) ? ch.highlights : []) as (PanelRecord & { label?: string; value?: string; kind?: string })[];
  const dupMetaRe = /^(age|city|location|возраст|город|место)$/i;
  const statDeltas: typeof rawHighlights = [];
  const milestones: typeof rawHighlights = [];
  rawHighlights.forEach((hl) => {
    const lbl = String(hl.label || '').trim();
    const kind = String(hl.kind || '').toLowerCase();
    if (dupMetaRe.test(lbl)) return; // Deduplicate Age/City already rendered in .book-meta
    if (kind === 'milestone' || hl.starred || hl.pinned) {
      milestones.push(hl);
    } else if (kind === 'stat_delta' || kind === 'metric' || !kind) {
      statDeltas.push(hl);
    } else {
      milestones.push(hl);
    }
  });

  const statsStripHTML = statDeltas.length ? `
    <div class="${TW.bookStatsStrip}">
      ${statDeltas.map((st) => `
        <div class="${TW.bookStatChip}">
          <span class="${TW.bookStatLbl}">${esc(st.label)}</span>
          <span class="${cx(TW.bookStatVal, TW.num)}">${esc(st.value)}</span>
        </div>`).join('')}
    </div>` : '';

  const paras = (ch.paragraphs || []).map((p) => {
    const cls = cx(
      TW.bookProse,
      (p.tone === 'good' || p.tone === 'positive') && TW.bookProseGood,
      (p.tone === 'bad' || p.tone === 'negative') && TW.bookProseBad,
      p.tone === 'note' && TW.bookProseNote,
      p.is_bridge && TW.bookProseBridge,
    );
    return `<p class="${cls}">${esc(p.text)}</p>`;
  }).join('');

  const milestoneHTML = milestones.length ? `
    <div class="${TW.bookMilestonesWrap}">
      ${milestones.map((hl) => `<div class="${TW.bookMilestone}">${icon('star-filled', TW.icoXs)} <span><strong>${esc(String(hl.label || '').replace(/^[\u2605\u2606\u270e\u2022\u00b7\s]+/, ''))}:</strong> ${esc(hl.value)}</span></div>`).join('')}
    </div>` : '';

  art.innerHTML = `
    <div class="${TW.bookMeta}">${esc(book.title || '')} · ${ch.start_year}–${ch.end_year} · ${esc(ru ? 'Возраст' : 'Age')} ${ch.start_age}–${ch.end_age}${ch.city ? ' · ' + esc(ch.city) : ''}</div>
    <h1 class="${TW.bookHeadline}">${esc(ch.title || (ru ? 'Глава' : 'Chapter'))}</h1>
    ${statsStripHTML}
    ${paras || `<p class="${TW.bookProse}">${esc(copy.noChapters)}</p>`}
    ${milestoneHTML}`;
}

// 5A.1 Graded Chronicle (UP-55 / UP-56 / UP-58): Exact 12-cell Sentiment × Importance CSS Matrix, 9 canonical Domains, yearly milestone pins, no bottom sentinel copy
export function renderChronicle(
  entries: readonly ChronicleEntryWireDTO[] | null | undefined,
  onApply?: PanelApplyFn,
): void {
  const el = $('chronicle-list');
  if (!el) return;
  const ru = state.lang === 'ru';
  const cat = state.chronFilter || 'all';
  const query = String(state.chronSearch || '').trim().toLowerCase();
  const milestonesOnly = Boolean(state.chronMilestonesOnly);
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;

  const starredSet = new Set<number>(state.bookmarkedSeqs || []);
  if (Array.isArray(ov.starred_chronicle_seqs)) {
    ov.starred_chronicle_seqs.forEach((s) => starredSet.add(Number(s)));
  }

  document.querySelectorAll<HTMLElement>('[data-chron-cat]').forEach((b) => {
    b.classList.toggle('active', b.dataset.chronCat === cat);
  });
  const msBtn = $('btn-chron-milestones');
  if (msBtn) msBtn.classList.toggle('active-toggle', milestonesOnly);

  const otdStrip = $('on-this-day-strip');
  const otdView = state.domainViews.on_this_day as PanelViewData | undefined;
  const otdItems = ((otdView && otdView.items) || []) as PanelRecord[];
  if (otdStrip) {
    if (otdItems.length) {
      otdStrip.classList.remove('hidden');
      otdStrip.innerHTML = `<div class="${TW.sectionTitle}">${esc(ru ? 'В этот день — 10 / 20 / 30 лет назад' : 'On This Day — 10 / 20 / 30 Years Ago')}</div>` +
        otdItems.map((it) => {
          const cleanOtdDate = String(it.date || '').replace(/\s*\([^)]*\)/g, '').trim();
          return `<div class="${TW.smallNote}"><strong>${esc(formatAge(it.years_ago as number | string | null | undefined, state.lang))} · ${esc(cleanOtdDate)}:</strong> ${esc(it.text)}</div>`;
        }).join('');
    } else {
      otdStrip.classList.add('hidden');
    }
  }

  const list = (entries || []).filter((c) => {
    const dom = normalizeChronDomain(c);
    if (cat !== 'all' && dom !== cat) return false;
    const imp = normalizeImportance(c.importance);
    if (milestonesOnly && !starredSet.has(Number(c.seq)) && imp !== 'milestone') return false;
    if (query && !String(c.text || '').toLowerCase().includes(query) && !String(c.date || '').toLowerCase().includes(query)) return false;
    return true;
  });

  const rawNotes = state.domainViews.player_notes as unknown;
  const playerNotes = (Array.isArray(rawNotes) ? (rawNotes as PanelRecord[]) : []).filter((n) => {
    if (!n || !n.text) return false;
    if (cat !== 'all' && cat !== 'life') return false;
    if (milestonesOnly) return false;
    if (query && !String(n.text).toLowerCase().includes(query)) return false;
    return true;
  });

  if (!list.length && !playerNotes.length) {
    el.innerHTML = emptyState({
      iconId: 'i-book',
      title: milestonesOnly
        ? (ru ? 'Закладок и вех пока нет' : 'No Milestones or Bookmarks Yet')
        : (ru ? 'Хроника пока пуста' : 'Chronicle Empty'),
      description: milestonesOnly
        ? (ru ? 'Отмечайте важные события звёздочкой, чтобы быстро возвращаться к ним.' : 'Star important events to build your milestone timeline.')
        : t('story.no_chapters'),
    });
    return;
  }
  if (entries && entries.length) state.chronicleBefore = entries[0].seq || 0;

  // Count milestone beats per year so yearly dividers highlight milestone beats cleanly (UP-58)
  const ordered = list.slice().reverse();
  const yearMilestones = new Map<string, number>();
  ordered.forEach((c) => {
    const cleanDate = String(c.date || '').replace(/\s*\([^)]*\)/g, '').trim();
    const yrMatch = cleanDate.match(/\d{4}/);
    const yr = yrMatch ? yrMatch[0] : '';
    if (yr && (normalizeImportance(c.importance) === 'milestone' || starredSet.has(Number(c.seq)))) {
      yearMilestones.set(yr, (yearMilestones.get(yr) || 0) + 1);
    }
  });

  let lastYear = '';
  const rowsHTML: string[] = [];
  if (playerNotes.length) {
    playerNotes.slice().reverse().forEach((n) => {
      rowsHTML.push(`
        <article class="${chronRowClass('neutral', 'notable', { isNote: true, extra: 'chron-sent-neutral chron-imp-notable' })}">
          <div class="${TW.chronCardBody}">
            <div class="${TW.chronMetaLine}"><span class="${TW.chronDate}">${esc(ru ? `Мес. ${Number(n.tick ?? 0)}` : `M${Number(n.tick ?? 0)}`)}</span><span class="${TW.chronSep}">·</span><span class="${cx(TW.accent, TW.bold)}">${esc(ru ? 'Личная заметка' : 'Personal Note')}</span></div>
            <div class="${TW.chronHeadline}">${esc(n.text)}</div>
          </div>
        </article>`);
    });
  }
  ordered.forEach((c) => {
    const cleanDate = String(c.date || '').replace(/\s*\([^)]*\)/g, '').trim();
    const yrMatch = cleanDate.match(/\d{4}/);
    const yr = yrMatch ? yrMatch[0] : '';
    if (yr && yr !== lastYear) {
      lastYear = yr;
      const msCnt = yearMilestones.get(yr) || 0;
      const msBadge = msCnt > 0
        ? `<span class="${pillClass({ tone: 'accent', extra: TW.chronYearMsBadge })}">${icon('star-filled', TW.icoXs)} ${msCnt} ${esc(ru ? 'вех.' : (msCnt === 1 ? 'milestone' : 'milestones'))}</span>`
        : '';
      rowsHTML.push(`<div class="${TW.chronYearDivider}"><span class="${TW.chronYearPill}">${esc(yr)}</span>${msBadge}<span class="${TW.chronYearLine}"></span></div>`);
    }
    const isStarred = starredSet.has(Number(c.seq));
    const dom = normalizeChronDomain(c);
    const sent = normalizeSentiment(c.sentiment);
    const imp = normalizeImportance(c.importance);
    const domLbl = t(`story.filter_${dom}`, humanizeEnum(dom));
    const sentIcon = imp === 'milestone'
      ? (sent === 'negative' ? 'alert' : 'star-filled')
      : (sent === 'warning' || sent === 'negative' ? 'alert' : '');
    rowsHTML.push(`
      <article class="${chronRowClass(sent, imp, { extra: `chron-sent-${sent} chron-imp-${imp}` })}" data-domain="${esc(dom)}">
        <div class="${TW.chronCardBody}">
          <div class="${TW.chronMetaLine}">
            <span class="${TW.chronDate}">${esc(cleanDate)}</span>
            <span class="${TW.chronSep}">·</span>
            <span class="${TW.chronCatLbl}">${esc(domLbl)}</span>
            ${imp === 'milestone' ? `<span class="${pillClass({ tone: 'accent' })}">${icon(sentIcon || 'star-filled', TW.icoXs)} ${esc(ru ? 'Веха' : 'Milestone')}</span>` : ''}
            ${c.world_news ? `<span class="${pillClass()}">${esc(ru ? 'Мир' : 'World')}</span>` : ''}
          </div>
          <div class="${imp === 'milestone' ? TW.chronHeadlineMilestone : TW.chronHeadline}">${esc(c.text)}</div>
          ${c.cause ? `<div class="${TW.chronCause}">${esc(c.cause)}</div>` : ''}
        </div>
        <div class="${TW.footerBtnGroup}">
          <button class="${cx(TW.chronStarBtn, isStarred && 'starred')}" data-star-seq="${esc(String(c.seq || 0))}" type="button" aria-pressed="${isStarred ? 'true' : 'false'}" title="${esc(ru ? 'В закладки' : 'Bookmark entry')}">${icon(isStarred ? 'star-filled' : 'star', TW.icoXs)}</button>
          <button class="${TW.chronStarBtn.replace(/\bchron-star-btn\b/, 'chron-anchor-btn')}" data-pin-seq="${esc(String(c.seq || 0))}" type="button" title="${esc(ru ? 'Закрепить якорь памяти' : 'Pin Memory Anchor')}" aria-label="${esc(ru ? 'Закрепить якорь памяти' : 'Pin Memory Anchor')}">${icon('pin', TW.icoXs)}</button>
        </div>
      </article>`);
  });
  el.innerHTML = rowsHTML.join('');

  const dispatchPin: PanelApplyFn = onApply || (async (cmd, payload) => {
    try {
      await rpc('sim.apply', { type: cmd, payload, lang: state.lang });
      return true;
    } catch {
      return false;
    }
  });
  el.querySelectorAll<HTMLElement>('[data-pin-seq]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const seq = Number(btn.dataset.pinSeq || 0);
      if (seq <= 0) return;
      const opened = openLabeledFieldsModal({
        id: 'dlg-pin-memory-anchor',
        title: ru ? 'Закрепить якорь памяти' : 'Pin Memory Anchor',
        bodyHtml: `<label class="${TW.fieldLabel}" for="pin-anchor-caption"><span>${esc(ru ? 'Подпись к воспоминанию (необязательно)' : 'Memory Caption (optional)')}</span>
          <input id="pin-anchor-caption" class="${TW.textInput}" type="text" maxlength="100" placeholder="${esc(ru ? 'Почему этот момент важен…' : 'Why this moment mattered…')}"></label>`,
        confirmLabel: ru ? 'Закрепить' : 'Pin Anchor',
        cmd: 'pin_memory_anchor',
        buildPayload: (body) => {
          const inp = body.querySelector<HTMLInputElement>('#pin-anchor-caption');
          const caption = (inp && inp.value.trim()) || '';
          const payload: PanelRecord = { chronicle_seq: seq };
          if (caption) payload.caption = caption;
          return payload;
        },
        onApply: dispatchPin,
      });
      if (!opened) void dispatchPin('pin_memory_anchor', { chronicle_seq: seq });
    });
  });

  const sentinel = $('chron-scroll-sentinel');
  if (sentinel) {
    if (state.chronLoadingMore) sentinel.innerHTML = renderSkeleton('cards');
    else sentinel.textContent = '';
  }
}

export function renderStoryGroup(
  _timelines: readonly TimelineMetaDTO[] | null | undefined,
  worldNews: PanelViewData | null | undefined,
): void {
  const ru = state.lang === 'ru';
  const sub = state.storySub === 'dag' ? 'book' : (state.storySub || 'book');
  document.querySelectorAll<HTMLElement>('[data-story-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.storySub === sub);
  });
  ['book', 'chronicle', 'news'].forEach((k) => {
    const el = $(`story-sub-${k}`);
    if (el) el.classList.toggle('hidden', k !== sub);
  });
  if (sub === 'book') renderBook();
  else if (sub === 'chronicle') {
    const entries = ((state.bundle && state.bundle.chronicle) || []) as (ChronicleEntryWireDTO & PanelRecord)[];
    renderChronicle(entries);
  } else if (sub === 'news') {
    const nwEl = $('world-news-list');
    if (nwEl) {
      const items = ((worldNews && worldNews.items) || []) as PanelRecord[];
      const ruDomainLabels: Record<string, string> = {
        world: 'Мир', macro: 'Макро', economy: 'Экономика', geopolitics: 'Геополитика',
        policy: 'Политика', climate: 'Климат', tech: 'Технологии', market: 'Рынки',
        markets: 'Рынки', health: 'Здоровье', society: 'Общество', finance: 'Финансы',
        career: 'Карьера', family: 'Семья', education: 'Образование', civic: 'Общество',
      };
      nwEl.innerHTML = items.map((n) => {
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
              <span class="${TW.chronCatLbl}">${esc(t(`story.filter_${domKey}`, ru ? (ruDomainLabels[domKey.toLowerCase()] || humanizeEnum(domKey)) : humanizeEnum(domKey)))}</span>
              ${n.affects_actor ? `<span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Затрагивает вас' : 'Affects You')}</span>` : ''}
            </div>
            <div class="${imp === 'milestone' ? TW.chronHeadlineMilestone : TW.chronHeadline}">${esc(n.text)}</div>
          </div>
        </article>`;
      }).join('') || emptyState({
        iconId: 'i-globe',
        title: ru ? 'Мировых заголовков пока нет' : 'No Global Headlines Yet',
        description: ru ? 'Крупные события мира появятся здесь по мере развития истории.' : 'Major world events will appear here as history unfolds.',
      });
    }
  }
}
