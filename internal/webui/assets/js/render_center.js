/* Center Workspace Renderers: Focused Interrupt Modal, Story, Life, Money, World, People & Power, Death Succession */

import { state, UI_COPY, $, isLightTheme } from './state.js';
import { formatMoney, formatAge, formatMonths, esc, renderSkeleton } from './format.js';
import { t, icon, humanizeEnum, explainTypologyCode } from './i18n_ui.js';
import {
  buildWorldMapSVG,
  bindWorldMapInteractions,
  buildTimelineDAGHTML,
  buildShareableLifeCardSVG,
  buildGompertzSurvivalSVG,
  buildTypologyEmblemSVG,
  buildMyGrainSparklineSVG,
  buildVillageDioramaSVG,
} from './render_viz.js';
import {
  renderCashflowAndTaxView,
  renderBalanceAndLoansView,
  renderExtendedMarketsSection,
  bindExtendedMarketsEvents,
  renderFIREPlannerEnhanced,
} from './render_money.js';
import {
  renderProfileIdentityView,
  renderHealthLifestyleView,
  renderRelationshipsDatingView,
  renderKinshipFamilyView,
  renderMobilityAndTravelView,
} from './render_profile.js';
import { renderCapitalPanel } from './render_capital.js';
import { renderPowerPanel } from './render_power.js';
import { confirmDialog } from './ui_kit.js';

// Focused Decision Interrupt Modal (#dlg-interrupt) with 1–9 keyboard shortcuts, Minimize/Park & Disabled Choices
export function renderInterrupts(intrs, onResolve, onForkHere) {
  const dlg = $('dlg-interrupt');
  const banner = $('minimized-decision-banner');
  if (!dlg) return;
  const ov = (state.bundle && state.bundle.overview) || {};
  const ru = state.lang === 'ru';
  if (!intrs || !intrs.length || (state.autopilotEnabled && state.hideDecisionCardsAuto && !state.autopilotPausedByInterrupt)) {
    state.minimizedInterruptId = '';
    if (banner) banner.classList.add('hidden');
    if (dlg.open) dlg.close();
    return;
  }
  const head = intrs[0];
  const titleTxt = (head.title && head.title.text) || humanizeEnum(head.id);
  const cleanDate = String(ov.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  if ($('dlg-interrupt-title')) $('dlg-interrupt-title').textContent = titleTxt;
  if ($('intr-date-badge')) $('intr-date-badge').textContent = cleanDate;
  if ($('intr-body')) $('intr-body').textContent = (head.body && head.body.text) || '';
  if ($('intr-hotkey-hint')) $('intr-hotkey-hint').textContent = t('intr.hotkey_hint');

  const isMinimized = Boolean(state.minimizedInterruptId && state.minimizedInterruptId === (head.id || '__active__'));
  if (banner) {
    if (isMinimized) {
      banner.classList.remove('hidden');
      if ($('min-dec-title')) $('min-dec-title').textContent = titleTxt;
    } else {
      banner.classList.add('hidden');
    }
  }

  const autoPill = $('intr-autoresume-pill');
  if (autoPill) {
    if (state.resumePlayAfterInterrupt) {
      autoPill.classList.add('is-visible');
      autoPill.removeAttribute('aria-hidden');
      autoPill.innerHTML = `${icon('play', 'ico-xs')} ${esc(t('intr.auto_resume'))}`;
    } else {
      autoPill.classList.remove('is-visible');
      autoPill.setAttribute('aria-hidden', 'true');
      autoPill.textContent = '';
    }
  }

  const choices = head.choices && head.choices.length
    ? head.choices
    : [{ id: '', label: { text: ru ? 'Продолжить' : 'Continue' } }];
  const choicesEl = $('intr-choices');
  if (choicesEl) {
    choicesEl.innerHTML = choices.map((ch, idx) => {
      const disabled = Boolean(ch.disabled);
      const costStr = ch.cost ? `<span class="pill ${disabled ? 'warn' : ''}">${esc(formatMoney(ch.cost))}</span>` : '';
      const lockBadge = disabled && ch.disabled_reason ? `<span class="pill pill-crit">${esc(ch.disabled_reason)}</span>` : '';
      const keyBadge = idx < 9 ? `<kbd class="keycap">${idx + 1}</kbd>` : '';
      return `<button class="intr-choice-btn ${disabled ? 'is-disabled' : ''}" data-intr="${esc(head.id)}" data-choice="${esc(ch.id)}" data-choice-idx="${idx + 1}" ${disabled ? 'disabled aria-disabled="true"' : ''} type="button">
        <span class="intr-choice-left">${keyBadge}<span>${esc((ch.label && ch.label.text) || humanizeEnum(ch.id) || (ru ? 'Продолжить' : 'Continue'))}</span></span>
        <span class="footer-btn-group">${costStr}${lockBadge}</span>
      </button>`;
    }).join('');
    choicesEl.querySelectorAll('button[data-intr]').forEach((btn) => {
      btn.addEventListener('click', () => {
        if (btn.disabled) return;
        onResolve(btn.dataset.intr, btn.dataset.choice);
      });
    });
  }

  const secEl = $('intr-secondary-actions');
  if (secEl) {
    secEl.innerHTML = !ov.ironman_mode
      ? `<button id="btn-intr-fork-here" class="cmd-btn" type="button">${icon('git-branch', 'ico-xs')} ${esc(t('intr.fork_here'))}</button>`
      : '';
    const fb = $('btn-intr-fork-here');
    if (fb && onForkHere) {
      fb.addEventListener('click', () => onForkHere(`${ru ? 'Развилка' : 'What-If'}: ${titleTxt}`));
    }
  }

  if (isMinimized) {
    if (dlg.open) dlg.close();
  } else if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore if another modal is transitioning */ }
  }
}

export function renderBook() {
  const art = $('book-article');
  if (!art) return;
  const ru = state.lang === 'ru';
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const book = state.book;
  const ov = (state.bundle && state.bundle.overview) || {};
  if (!book || !book.chapters || !book.chapters.length) {
    if ($('center-badge')) $('center-badge').textContent = t('story.prologue');
    if ($('book-footer-left')) $('book-footer-left').textContent = `${t('story.prologue')} · ${ov.city_name || 'Birthseed'}`;
    art.innerHTML = `
      <div class="card">
        <div class="book-meta">${esc(ov.date || '')} · ${esc(ov.city_name || '')}${ov.country_name ? ', ' + esc(ov.country_name) : ''}</div>
        <h1 class="book-headline">${esc(ov.full_name || 'Birthseed')}</h1>
        <p class="book-prose">${esc(copy.noChapters)}</p>
      </div>`;
    return;
  }
  const ch = book.chapters[state.chapterIdx] || book.chapters[book.chapters.length - 1];
  if ($('center-badge')) $('center-badge').textContent = `${ru ? 'Гл.' : 'Ch.'} ${ch.number}`;
  if ($('book-footer-left')) $('book-footer-left').textContent = `${ru ? 'Глава' : 'Chapter'} ${state.chapterIdx + 1} / ${book.chapters.length} · ${book.total_events || 0}`;

  const paras = (ch.paragraphs || []).map((p) => `<p class="book-prose">${esc(p.text)}</p>`).join('');
  const highs = (ch.highlights || []).map((hl) => `<div class="book-milestone"><strong>${esc(hl.label)}:</strong> ${esc(hl.value)}</div>`).join('');
  art.innerHTML = `
    <div class="book-meta">${esc(book.title || '')} · ${ch.start_year}–${ch.end_year} · ${esc(ru ? 'Возраст' : 'Age')} ${ch.start_age}–${ch.end_age}${ch.city ? ' · ' + esc(ch.city) : ''}</div>
    <h1 class="book-headline">${esc(ch.title || (ru ? 'Глава' : 'Chapter'))}</h1>
    ${paras || `<p class="book-prose">${esc(copy.noChapters)}</p>`}
    ${highs}`;
}

export function renderChronicle(entries) {
  const el = $('chronicle-list');
  if (!el) return;
  const ru = state.lang === 'ru';
  const cat = state.chronFilter || 'all';
  const query = String(state.chronSearch || '').trim().toLowerCase();
  const milestonesOnly = Boolean(state.chronMilestonesOnly);
  const ov = (state.bundle && state.bundle.overview) || {};

  // Merge backend starred_chronicle_seqs with client bookmarkedSeqs
  const starredSet = new Set(state.bookmarkedSeqs || []);
  if (Array.isArray(ov.starred_chronicle_seqs)) {
    ov.starred_chronicle_seqs.forEach((s) => starredSet.add(Number(s)));
  }

  document.querySelectorAll('[data-chron-cat]').forEach((b) => {
    b.classList.toggle('active', b.dataset.chronCat === cat);
  });
  if ($('btn-chron-milestones')) $('btn-chron-milestones').classList.toggle('active-toggle', milestonesOnly);

  const otdStrip = $('on-this-day-strip');
  const otdItems = (state.domainViews.on_this_day && state.domainViews.on_this_day.items) || [];
  if (otdStrip) {
    if (otdItems.length) {
      otdStrip.classList.remove('hidden');
      otdStrip.innerHTML = `<div class="section-title">${esc(ru ? 'В этот день — 10 / 20 / 30 лет назад' : 'On This Day — 10 / 20 / 30 Years Ago')}</div>` +
        otdItems.map((it) => {
          const cleanOtdDate = String(it.date || '').replace(/\s*\([^)]*\)/g, '').trim();
          return `<div class="small-note"><strong>${esc(formatAge(it.years_ago, state.lang))} · ${esc(cleanOtdDate)}:</strong> ${esc(it.text)}</div>`;
        }).join('');
    } else {
      otdStrip.classList.add('hidden');
    }
  }

  const list = (entries || []).filter((c) => {
    if (cat !== 'all' && String(c.category || '').toLowerCase() !== cat) return false;
    if (milestonesOnly && !starredSet.has(Number(c.seq))) return false;
    if (query && !String(c.text || '').toLowerCase().includes(query) && !String(c.date || '').toLowerCase().includes(query)) return false;
    return true;
  });

  const playerNotes = (state.domainViews.player_notes || []).filter((n) => {
    if (!n || !n.text) return false;
    if (cat !== 'all' && cat !== 'event') return false;
    if (milestonesOnly) return false;
    if (query && !String(n.text).toLowerCase().includes(query)) return false;
    return true;
  });

  if (!list.length && !playerNotes.length) {
    el.innerHTML = `<div class="muted small-note">${esc(milestonesOnly ? (ru ? 'В закладках пока нет записей — нажмите на звёздочку рядом с событием.' : 'No bookmarked entries yet — click the star next to any entry.') : t('story.no_chapters'))}</div>`;
    return;
  }
  if (entries && entries.length) state.chronicleBefore = entries[0].seq || 0;

  let lastYear = '';
  const rowsHTML = [];
  if (playerNotes.length) {
    playerNotes.slice().reverse().forEach((n) => {
      rowsHTML.push(`
        <article class="chron-row chron-row-note">
          <div class="chron-card-body">
            <div class="chron-meta-line"><span class="chron-date">${esc(ru ? `Мес. ${n.tick ?? 0}` : `M${n.tick ?? 0}`)}</span><span class="chron-sep">·</span><span class="accent bold">${esc(ru ? 'Личная заметка' : 'Personal Note')}</span></div>
            <div class="chron-headline">${esc(n.text)}</div>
          </div>
        </article>`);
    });
  }
  list.slice().reverse().forEach((c) => {
    const cleanDate = String(c.date || '').replace(/\s*\([^)]*\)/g, '').trim();
    const yrMatch = cleanDate.match(/\d{4}/);
    const yr = yrMatch ? yrMatch[0] : '';
    if (yr && yr !== lastYear) {
      lastYear = yr;
      rowsHTML.push(`<div class="chron-year-divider"><span class="chron-year-pill">${esc(yr)}</span><span class="chron-year-line"></span></div>`);
    }
    const isStarred = starredSet.has(Number(c.seq));
    const catLbl = c.category ? humanizeEnum(c.category) : '';
    rowsHTML.push(`
      <article class="chron-row">
        <div class="chron-card-body">
          <div class="chron-meta-line">
            <span class="chron-date">${esc(cleanDate)}</span>
            ${catLbl ? `<span class="chron-sep">·</span><span class="chron-cat-lbl">${esc(catLbl)}</span>` : ''}
          </div>
          <div class="chron-headline">${esc(c.text)}</div>
          ${c.cause ? `<div class="chron-cause">${esc(c.cause)}</div>` : ''}
        </div>
        <button class="chron-star-btn ${isStarred ? 'starred' : ''}" data-star-seq="${esc(String(c.seq || 0))}" type="button" aria-pressed="${isStarred ? 'true' : 'false'}" title="${esc(ru ? 'В закладки' : 'Bookmark entry')}">${icon(isStarred ? 'star-filled' : 'star', 'ico-xs')}</button>
      </article>`);
  });
  el.innerHTML = rowsHTML.join('');

  const sentinel = $('chron-scroll-sentinel');
  if (sentinel) {
    if (state.chronLoadingMore) sentinel.innerHTML = renderSkeleton('cards');
    else sentinel.textContent = '';
  }
}

export function renderStoryGroup(timelines, worldNews) {
  const ru = state.lang === 'ru';
  const sub = state.storySub === 'dag' ? 'book' : (state.storySub || 'book');
  document.querySelectorAll('[data-story-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.storySub === sub);
  });
  ['book', 'chronicle', 'news'].forEach((k) => {
    const el = $(`story-sub-${k}`);
    if (el) el.classList.toggle('hidden', k !== sub);
  });
  if (sub === 'book') renderBook();
  else if (sub === 'chronicle') renderChronicle((state.bundle && state.bundle.chronicle) || []);
  else if (sub === 'news') {
    const nwEl = $('world-news-list');
    if (nwEl) {
      const items = (worldNews && worldNews.items) || [];
      nwEl.innerHTML = items.map((n) => {
        const cleanDate = String(n.date || '').replace(/\s*\([^)]*\)/g, '').trim();
        return `
        <article class="chron-row">
          <div class="chron-card-body">
            <div class="chron-meta-line"><span class="chron-date">${esc(cleanDate)}</span><span class="chron-sep">·</span><span class="chron-cat-lbl">${esc(humanizeEnum(n.category))}</span></div>
            <div class="chron-headline">${esc(n.text)}</div>
          </div>
        </article>`;
      }).join('') || `<div class="muted small-note">${esc(ru ? 'Мировых заголовков пока нет.' : 'No global headlines recorded yet.')}</div>`;
    }
  }
}

export function renderTradeTicket(onApply) {
  const box = $('trade-ticket');
  if (!box) return;
  const ru = state.lang === 'ru';
  const m = state.tradeMarket;
  if (!m) {
    box.classList.add('hidden');
    return;
  }
  box.classList.remove('hidden');
  const liq = state.tradeLiq;
  const sellBtns = (liq && liq.items && liq.items.length)
    ? liq.items.map((p) => `<button class="cmd-btn" data-sell-millis="${esc(String(p.qty_millis))}" type="button">${esc(ru ? 'Продать' : 'Sell')} ${esc(p.label)} · ${esc(p.gross_text || '')}</button>`).join('')
    : `<span class="muted small-note">${esc(ru ? 'Нет акций для продажи.' : 'No sellable shares held.')}</span>`;
  box.innerHTML = `
    <div class="kv-row">
      <strong class="accent">${esc(ru ? 'Заявка' : 'Trade Ticket')}: ${esc(m.ticker || m.sector_id)} · ${esc(m.name)} · ${esc(formatMoney(m.price))}</strong>
      <button id="btn-close-ticket" class="link-btn" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
    </div>
    <div class="form-row">
      <label class="field-label" for="trade-buy-qty">${esc(ru ? 'Акций' : 'Shares')}</label>
      <input id="trade-buy-qty" class="text-input u-mw-110" type="number" min="1" step="1" value="1">
      <button id="btn-trade-buy" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Купить акции' : 'Buy Shares')}</button>
    </div>
    <div class="form-row">${sellBtns}</div>`;
  const closeBtn = $('btn-close-ticket');
  if (closeBtn) closeBtn.addEventListener('click', () => { state.tradeMarket = null; state.tradeLiq = null; box.classList.add('hidden'); });
  const buyBtn = $('btn-trade-buy');
  if (buyBtn && onApply) {
    buyBtn.addEventListener('click', () => {
      const shares = Math.max(1, parseInt($('trade-buy-qty').value || '1', 10));
      onApply('buy_asset', { market_id: Number(m.entity_id), millis: shares * 1000 });
    });
  }
  box.querySelectorAll('[data-sell-millis]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) onApply('sell_asset', { market_id: Number(m.entity_id), millis: Number(btn.dataset.sellMillis) });
    });
  });
}

export function renderFullMarkets(pf, markets, extData, onSelectTrade, onApply) {
  const ru = state.lang === 'ru';
  const sum = $('portfolio-summary');
  if (sum) {
    sum.innerHTML = `
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.networth'))}</div><div class="kpi-val pos">${esc(formatMoney(pf.net_worth_reserve))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.cash'))}</div><div class="kpi-val">${esc(formatMoney(pf.total_cash_reserve))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.portfolio'))}</div><div class="kpi-val accent">${esc(formatMoney(pf.total_equity_value))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.debt'))}</div><div class="kpi-val warn">${esc(formatMoney(pf.total_debt_reserve))}</div></div>`;
  }
  renderTradeTicket(onApply);
  const tbl = $('markets-full-table');
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  if (tbl) {
    const allMkts = Array.isArray(markets) ? markets : [];
    const sectors = Array.from(new Set(allMkts.map((m) => m.sector_id).filter(Boolean))).sort();
    const curSector = state.marketsSectorFilter || 'all';
    const curSort = state.marketsSortBy || 'ticker';
    let viewMkts = curSector === 'all' ? allMkts.slice() : allMkts.filter((m) => m.sector_id === curSector);
    viewMkts.sort((a, b) => {
      if (curSort === 'change_desc') return Number(b.change_1m_pct || 0) - Number(a.change_1m_pct || 0);
      if (curSort === 'held_desc') return Number(b.held_shares || 0) - Number(a.held_shares || 0);
      return String(a.ticker || a.sector_id || '').localeCompare(String(b.ticker || b.sector_id || ''));
    });
    const rows = viewMkts.slice(0, 60).map((m) => {
      const origIdx = allMkts.indexOf(m);
      const ch = Number(m.change_1m_pct || 0);
      const cls = ch >= 0 ? 'pos' : 'neg';
      return `<tr>
        <td class="bold">${esc(m.ticker || humanizeEnum(m.sector_id))}</td>
        <td>${esc(m.name)}</td>
        <td>${esc(m.country_iso3)}</td>
        <td class="num">${esc(formatMoney(m.price))}</td>
        <td class="num ${cls}">${ch >= 0 ? '+' : ''}${ch.toFixed(2)}%</td>
        <td class="num">${m.held_shares || 0}</td>
        <td>${age >= 18 ? `<button class="cmd-btn" data-trade-idx="${origIdx}" type="button">${esc(ru ? 'Торговать' : 'Trade')}</button>` : `<span class="muted small-note">18+</span>`}</td>
      </tr>`;
    }).join('');
    tbl.innerHTML = `
      <div class="form-row u-mb-sm">
        <select id="markets-sector-filter" class="compact-select" aria-label="${esc(ru ? 'Фильтр по сектору' : 'Sector Filter')}">
          <option value="all" ${curSector === 'all' ? 'selected' : ''}>${esc(ru ? 'Все секторы' : 'All Sectors')}</option>
          ${sectors.map((s) => `<option value="${esc(s)}" ${curSector === s ? 'selected' : ''}>${esc(humanizeEnum(s))}</option>`).join('')}
        </select>
        <select id="markets-sort-sel" class="compact-select" aria-label="${esc(ru ? 'Сортировка рынков' : 'Sort Markets')}">
          <option value="ticker" ${curSort === 'ticker' ? 'selected' : ''}>${esc(ru ? 'По тикеру' : 'Sort: Ticker')}</option>
          <option value="change_desc" ${curSort === 'change_desc' ? 'selected' : ''}>${esc(ru ? 'По росту 1M %' : 'Sort: 1M %')}</option>
          <option value="held_desc" ${curSort === 'held_desc' ? 'selected' : ''}>${esc(ru ? 'По доле в портфеле' : 'Sort: Held')}</option>
        </select>
        ${age >= 18 ? `<button id="btn-sell-all-assets" class="cmd-btn cmd-danger" type="button">${esc(ru ? 'Продать все акции' : 'Sell All Assets')}</button>` : ''}
      </div>
      <table class="data-table"><thead><tr><th>${esc(ru ? 'Тикер' : 'Ticker')}</th><th>${esc(ru ? 'Инструмент' : 'Instrument')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Цена' : 'Price')}</th><th class="num">1M %</th><th class="num">${esc(ru ? 'В портфеле' : 'Held')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${rows}</tbody></table>`;
    const secSel = tbl.querySelector('#markets-sector-filter');
    if (secSel) {
      secSel.addEventListener('change', () => {
        state.marketsSectorFilter = secSel.value || 'all';
        renderFullMarkets(pf, markets, extData, onSelectTrade, onApply);
      });
    }
    const sortSel = tbl.querySelector('#markets-sort-sel');
    if (sortSel) {
      sortSel.addEventListener('change', () => {
        state.marketsSortBy = sortSel.value || 'ticker';
        renderFullMarkets(pf, markets, extData, onSelectTrade, onApply);
      });
    }
    const sellAllBtn = tbl.querySelector('#btn-sell-all-assets');
    if (sellAllBtn && onApply) {
      sellAllBtn.addEventListener('click', async () => {
        const ok = await confirmDialog({
          title: ru ? 'Продать все акции?' : 'Sell All Market Assets?',
          body: ru ? 'Все открытые позиции на фондовом рынке будут ликвидированы по текущей цене.' : 'All held market positions will be liquidated at current market prices.',
          confirmLabel: ru ? 'Продать всё' : 'Sell All',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (!ok) return;
        const sector_id = state.marketsSectorFilter && state.marketsSectorFilter !== 'all' ? state.marketsSectorFilter : '';
        onApply('modern:sell_all_assets', sector_id ? { sector_id } : {});
      });
    }
    if (onSelectTrade) {
      tbl.querySelectorAll('[data-trade-idx]').forEach((btn) => {
        btn.addEventListener('click', () => onSelectTrade(allMkts[Number(btn.dataset.tradeIdx)]));
      });
    }
  }
  const extWrap = $('markets-extended-wrap');
  if (extWrap) {
    const aiMode = state.autoInvestMode || 'off';
    const aiBasis = state.autoInvestBasis || 'net_income';
    const aiPct = Number(state.autoInvestPct || 15);
    const aiRes = Number(state.autoInvestReserveMonths || 6);
    const autoInvestHTML = age >= 18 ? `
      <div class="card" id="auto-invest-card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Автоинвестирование (DCA)' : 'Monthly Auto-Invest (DCA)')}</strong>
          <span class="pill ${aiMode !== 'off' ? 'pos' : ''}">${esc(aiMode !== 'off' ? (ru ? `Активно · ${aiPct}%` : `Active · ${aiPct}%`) : (ru ? 'Выкл.' : 'Off'))}</span>
        </div>
        <div class="form-row">
          <select id="ai-mode-sel" class="select-input" aria-label="${esc(ru ? 'Стратегия автоинвеста' : 'Auto-Invest Strategy')}">
            <option value="off" ${aiMode === 'off' ? 'selected' : ''}>${esc(ru ? 'Выключено' : 'Off')}</option>
            <option value="bonds" ${aiMode === 'bonds' ? 'selected' : ''}>${esc(ru ? 'Надёжные облигации' : 'Safe Sovereign Bonds')}</option>
            <option value="index" ${aiMode === 'index' ? 'selected' : ''}>${esc(ru ? 'Индексный фонд' : 'Broad Index Fund')}</option>
            <option value="tech" ${aiMode === 'tech' ? 'selected' : ''}>${esc(ru ? 'Технологии и рост' : 'Tech / Growth')}</option>
            <option value="balanced_50_50" ${aiMode === 'balanced_50_50' ? 'selected' : ''}>${esc(ru ? 'Сбалансированный 50/50' : 'Balanced 50/50')}</option>
          </select>
          <select id="ai-basis-sel" class="select-input" aria-label="${esc(ru ? 'База расчёта' : 'Calculation Basis')}">
            <option value="net_income" ${aiBasis === 'net_income' ? 'selected' : ''}>${esc(ru ? '% от чистого дохода' : '% of Net Income')}</option>
            <option value="cash_surplus" ${aiBasis === 'cash_surplus' ? 'selected' : ''}>${esc(ru ? '% от свободного кэша' : '% of Cash Above Reserve')}</option>
          </select>
          <select id="ai-pct-sel" class="select-input" aria-label="${esc(ru ? 'Доля' : 'Allocation %')}">
            ${[5, 10, 15, 25, 50, 75].map((p) => `<option value="${p}" ${aiPct === p ? 'selected' : ''}>${p}%</option>`).join('')}
          </select>
          <select id="ai-res-sel" class="select-input" aria-label="${esc(ru ? 'Подушка безопасности' : 'Emergency Reserve')}">
            ${[3, 6, 12, 24].map((r) => `<option value="${r}" ${aiRes === r ? 'selected' : ''}>${esc(ru ? `Подушка ${r} мес.` : `${r}m Reserve`)}</option>`).join('')}
          </select>
          <button id="btn-ai-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить автоинвест' : 'Save Auto-Invest')}</button>
        </div>
      </div>` : '';
    extWrap.innerHTML = autoInvestHTML + renderExtendedMarketsSection(extData, onApply);
    bindExtendedMarketsEvents(extWrap, onApply);
    const saveAIBtn = extWrap.querySelector('#btn-ai-save');
    if (saveAIBtn && onApply) {
      saveAIBtn.addEventListener('click', () => {
        const mode = (extWrap.querySelector('#ai-mode-sel') && extWrap.querySelector('#ai-mode-sel').value) || 'off';
        const basis = (extWrap.querySelector('#ai-basis-sel') && extWrap.querySelector('#ai-basis-sel').value) || 'net_income';
        const pct = Number((extWrap.querySelector('#ai-pct-sel') && extWrap.querySelector('#ai-pct-sel').value) || 15);
        const reserve = Number((extWrap.querySelector('#ai-res-sel') && extWrap.querySelector('#ai-res-sel').value) || 6);
        state.autoInvestMode = mode;
        state.autoInvestBasis = basis;
        state.autoInvestPct = pct;
        state.autoInvestReserveMonths = reserve;
        onApply('__save_prefs__', {
          auto_invest_mode: mode,
          auto_invest_basis: basis,
          auto_invest_pct: pct,
          auto_invest_reserve_months: reserve,
        });
      });
    }
  }
}

export function renderLifeGroup(sub, views, onApply, onOpenActions, extraHandlers = {}) {
  const el = $('life-content');
  if (!el) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const age = Number(ov.age_years || 0);
  const darkMode = !isLightTheme(state.theme);

  document.querySelectorAll('[data-life-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.lifeSub === sub);
  });
  if (sub === 'profile') {
    renderProfileIdentityView(el, views.identity, onApply, onOpenActions, {
      typology: views.typology,
      aspiration_pairs: views.aspiration_pairs,
      lang: state.lang,
      darkMode,
      onSaveAspiration: extraHandlers.onSaveAspiration,
      onExportAlbum: extraHandlers.onExportAlbum,
      onOpenIdentity: extraHandlers.onOpenIdentity,
    });
    return;
  }
  if (sub === 'health') {
    renderHealthLifestyleView(el, views.identity, views.lifestyle, views.subscriptions, onApply, {
      agency_rhythm: views.agency_rhythm,
      sanctuary: views.sanctuary,
      lang: state.lang,
    });
    return;
  }
  const data = views[sub];
  if (!data) {
    el.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  if (sub === 'benchmarks') {
    const rows = (data.rows || []).map((r) => `
      <tr>
        <td class="bold">${esc(r.label)}</td>
        <td class="num">${esc(r.value_text)}</td>
        <td class="num">P${Math.round(r.cohort_pct || 0)}</td>
        <td class="num">P${Math.round(r.country_pct || 0)}</td>
        <td class="num">P${Math.round(r.global_pct || 0)}</td>
        <td class="accent">${esc(r.summary_label || '')}</td>
      </tr>`).join('');
    const survSVG = buildGompertzSurvivalSVG(views.survival_curve, state.lang);
    el.innerHTML = `<div class="muted small-note">${esc(ru ? 'Сравнение со сверстниками' : 'Benchmarks')} · ${esc(data.country_iso3 || '')} · ${esc(formatAge(data.age_years || 0, state.lang))}</div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th class="num">${esc(ru ? 'Значение' : 'Value')}</th><th class="num">${esc(ru ? 'Сверстники' : 'Cohort')}</th><th class="num">${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Мир' : 'Global')}</th><th>${esc(ru ? 'Уровень' : 'Standing')}</th></tr></thead><tbody>${rows}</tbody></table></div>
      ${survSVG}`;
    return;
  }
  const items = data.items || [];
  const loadWord = ru ? 'Нагрузка' : 'Load';
  if (sub === 'career') {
    const meta = data.meta || {};
    const rows = items.slice(0, 30).map((r) => `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(r.sector)}</td>
        <td class="num">${esc(r.salary_text || '')}</td>
        <td>${r.eligible ? `<button class="cmd-btn cmd-primary" data-apply-job="${esc(r.def_id)}" type="button">${esc(ru ? 'Откликнуться' : 'Apply')}</button>` : `<span class="muted small-note">${esc(r.block_reason || (ru ? 'Недоступно' : 'Locked'))}</span>`}</td>
      </tr>`).join('');
    const cs = views.creative_studio;
    const csMeta = (cs && cs.meta) || {};
    const csCatalog = (cs && cs.items) || [];
    let studioHTML = '';
    if (cs && csMeta.unlocked) {
      const ch = csMeta.channel || null;
      const proj = csMeta.active_project || null;
      const policies = csMeta.channel_policies || [];
      const niches = csMeta.channel_niches || [];
      const projOpts = csMeta.project_options || [];
      const nicheSel = niches.map((n) => `<option value="${esc(n.niche)}"${ch && ch.niche === n.niche ? ' selected' : ''}>${esc(n.label)}</option>`).join('');
      const policyBtns = policies.map((pol) => `<button class="cmd-btn${pol.current ? ' cmd-primary' : ''}" data-creator-policy="${esc(pol.policy)}" type="button">${esc(pol.label)}</button>`).join('');
      const projBlock = proj
        ? `<div class="kv-row"><span>${esc(ru ? 'В производстве' : 'In Production')}: <strong>${esc(proj.medium_label)}</strong></span><span class="num accent">${proj.months_done}/${proj.months_total} ${esc(ru ? 'мес.' : 'm')} · Q ${Math.round(proj.quality_score || 0)}</span></div>`
        : `<div class="action-row">${projOpts.map((opt) => `<button class="cmd-btn${opt.can_start ? ' cmd-primary' : ''}" data-start-creative="${esc(opt.medium)}" data-creative-budget="${esc(String(opt.min_budget_usd || 0))}" ${opt.can_start ? '' : 'disabled'} type="button">${esc(opt.label)} · ${esc(formatMoney(opt.min_budget))} · ${esc(formatMonths(opt.months, state.lang))}</button>`).join('')}</div>`;
      const catRows = csCatalog.slice(0, 8).map((w) => `<tr><td class="bold">${esc(w.medium_label)}</td><td>${esc(w.award_label)}</td><td class="num">${Math.round(w.quality_score || 0)}</td><td class="num pos">${w.rights_sold ? esc(ru ? 'Продано' : 'Sold') : esc(formatMoney(w.monthly_royalty))}</td><td class="num">${esc(formatMoney(w.lifetime_revenue))}</td></tr>`).join('');
      const buyoutAmt = csMeta.buyout_value && Number(csMeta.buyout_value.minor_units || csMeta.buyout_value.minor || 0) > 0;
      const idol = csMeta.idol || {};
      const sym = csMeta.symphony || {};
      const idolHTML = `
        <div class="divider-top" id="idol-symphony-panel">
          <div class="kv-row">
            <strong>${esc(ru ? 'Сценическое искусство: Айдол и Симфония' : 'Performing Arts: Idol & Symphony')}</strong>
            <span class="pill">${idol.active ? `${esc(idol.stage_label || idol.stage)} · ${(idol.fanclub_size || 0).toLocaleString()} ${esc(ru ? 'фан.' : 'fans')}` : sym.active ? `${esc(sym.chair_label || sym.chair_rank)}${sym.tier_label ? ` · ${esc(sym.tier_label)}` : ''}` : esc(ru ? 'Доступно к отбору' : 'Auditions Open')}</span>
          </div>
          ${idol.active ? `<div class="small-note muted">${esc(ru ? 'Вокал/Танцы' : 'Vocal/Dance')}: ${Math.round(idol.vocal_skill || 0)}/${Math.round(idol.dance_skill || 0)} · ${esc(ru ? 'Контракт' : 'Contract')}: ${esc(formatMonths(idol.contract_months_left || 0, state.lang))} · ${esc(ru ? 'Долг стажёра' : 'Trainee Debt')}: ${esc(formatMoney(idol.trainee_debt))}</div>` : ''}
          ${sym.active ? `<div class="small-note muted">${esc(ru ? 'Симфония' : 'Symphony')}: ${esc(sym.chair_label || '')} · ${esc(formatMoney(sym.monthly_stipend))}/${esc(ru ? 'мес.' : 'm')} · ${sym.concerts_played || 0} ${esc(ru ? 'конц.' : 'concerts')}</div>` : ''}
          <div class="action-row">
            ${idol.can_audition ? `<button class="cmd-btn" data-idol-audition="mid_tier" type="button">${esc(ru ? 'Прослушивание айдола' : 'Audition Idol Agency')}</button>` : ''}
            ${idol.can_debut ? `<button class="cmd-btn cmd-primary" data-idol-act="debut_eval" type="button">${esc(ru ? 'Оценка дебюта' : 'Debut Evaluation')}</button>` : ''}
            ${idol.can_comeback ? `<button class="cmd-btn cmd-primary" data-idol-act="comeback_tour" type="button">${esc(ru ? 'Камбэк и тур' : 'Comeback & Tour')}</button>` : ''}
            ${idol.active && idol.stage === 'group_active' ? `<button class="cmd-btn" data-idol-act="solo_pivot" type="button">${esc(ru ? 'Соло-дебют' : 'Solo Pivot')}</button>` : ''}
            ${idol.active ? `<button class="cmd-btn" data-idol-act="disband_transition" type="button">${esc(ru ? 'Пост-айдол переход' : 'Post-Idol Transition')}</button>` : ''}
            ${sym.can_audition ? `<button class="cmd-btn" data-symphony-audition="violin" type="button">${esc(ru ? 'Слепое прослушивание в оркестр' : 'Blind Symphony Audition')}</button>` : ''}
          </div>
        </div>`;
      studioHTML = `
      <div class="card divider-top" id="creative-studio-panel">
        <div class="kv-row">
          <div class="section-title">${esc(ru ? 'Творческая и медиа-студия' : 'Creative & Media Studio')}</div>
          <span class="pill">${esc(loadWord)} ${csMeta.active_bandwidth || 0} · ${esc(formatMoney(csMeta.total_royalties))}</span>
        </div>
        <div class="form-row">
          <label class="field-label" for="creator-niche-select">${esc(ru ? 'Ниша канала' : 'Channel Niche')}</label>
          <select id="creator-niche-select" class="select-input">${nicheSel}</select>
          ${ch ? `<span class="muted small-note">${(ch.subscribers || 0).toLocaleString()} ${esc(ru ? 'подп.' : 'subs')} · ${esc(formatMoney(ch.ad_rev))}/${esc(ru ? 'мес.' : 'm')}</span>` : ''}
        </div>
        <div class="action-row">${policyBtns}</div>
        ${projBlock}
        ${catRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Проект' : 'Work')}</th><th>${esc(ru ? 'Оценка' : 'Reception')}</th><th class="num">Q</th><th class="num">${esc(ru ? 'Роялти/м' : 'Royalty/m')}</th><th class="num">${esc(ru ? 'Всего' : 'Lifetime')}</th></tr></thead><tbody>${catRows}</tbody></table></div>` : ''}
        ${buyoutAmt ? `<div class="action-row"><button class="cmd-btn" data-sell-catalog="1" type="button">${esc(ru ? 'Продать права на каталог' : 'Sell Catalog IP Rights')} · ${esc(formatMoney(csMeta.buyout_value))}</button></div>` : ''}
        ${idolHTML}
      </div>`;
    }
    const inv = views.inventor_lab;
    const invMeta = (inv && inv.meta) || {};
    const invItems = (inv && inv.items) || [];
    let inventorHTML = '';
    if (inv && invMeta.unlocked) {
      const invOpts = invMeta.options || [];
      const protoBtns = invOpts.map((opt) => `<button class="cmd-btn${opt.can_start ? ' cmd-primary' : ''}" data-start-proto="${esc(opt.domain)}" data-proto-budget="${esc(String(opt.min_budget_usd || 0))}" ${opt.can_start ? '' : 'disabled'} type="button">${esc(opt.label)} · ${esc(formatMoney(opt.min_budget))} · ${esc(formatMonths(opt.months, state.lang))}</button>`).join('');
      const protoRows = invItems.slice(0, 8).map((pr) => `<tr><td class="bold">${esc(pr.domain_label)}</td><td>${esc(pr.stage_label)}</td><td class="num">${pr.months_done}/${pr.months_total} ${esc(ru ? 'мес.' : 'm')}</td><td class="num">${Math.round(pr.quality_score || 0)}</td><td class="num pos">${esc(formatMoney(pr.monthly_royalty))}</td><td>${pr.can_commercialize ? `<button class="cmd-btn cmd-primary" data-comm-proto="${esc(pr.id)}" data-comm-mode="license" type="button">${esc(ru ? 'Лицензия' : 'License')}</button> <button class="cmd-btn" data-comm-proto="${esc(pr.id)}" data-comm-mode="product_launch" type="button">${esc(ru ? 'Запуск' : 'Launch')}</button>` : esc(formatMoney(pr.lifetime_revenue))}</td></tr>`).join('');
      inventorHTML = `
      <div class="card divider-top" id="inventor-lab-panel">
        <div class="kv-row">
          <div class="section-title">${esc(ru ? 'Лаборатория изобретателя' : "Inventor's Lab")}</div>
          <span class="pill">${esc(loadWord)} ${invMeta.active_bandwidth || 0} · ${invMeta.total_count || 0}/${invMeta.max_prototypes || 16} · ${esc(formatMoney(invMeta.monthly_royalty))}/${esc(ru ? 'мес.' : 'm')}</span>
        </div>
        <div class="action-row">${protoBtns}</div>
        ${protoRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Прототип' : 'Prototype')}</th><th>${esc(ru ? 'Этап' : 'Stage')}</th><th class="num">${esc(ru ? 'Срок' : 'Term')}</th><th class="num">Q</th><th class="num">${esc(ru ? 'Роялти/м' : 'Royalty/m')}</th><th>${esc(ru ? 'Итог / Действие' : 'Action / Total')}</th></tr></thead><tbody>${protoRows}</tbody></table></div>` : ''}
      </div>`;
    }
    const sp = views.sports_career;
    const spMeta = (sp && sp.meta) || {};
    const spDiscs = (sp && sp.items) || [];
    let sportsHTML = '';
    if (sp && (spMeta.unlocked || spMeta.active || spMeta.retired || spMeta.board_games || spMeta.favorite_club)) {
      const discSel = spDiscs.map((d) => `<option value="${esc(d.id)}"${spMeta.discipline_id === d.id ? ' selected' : ''}>${esc(d.label)} · ${esc(formatMoney(d.camp_fee))}</option>`).join('');
      const proLeagues = spMeta.pro_leagues || [];
      const leagueSel = proLeagues.map((pl) => `<option value="${esc(pl.id)}"${spMeta.pro_team_league_id === pl.id ? ' selected' : ''}>${esc(pl.label)}</option>`).join('');
      const bg = spMeta.board_games || null;
      const fc = spMeta.favorite_club || null;
      const medalsTotal = (spMeta.olympic_gold || 0) + (spMeta.olympic_silver || 0) + (spMeta.olympic_bronze || 0);
      const sportsEngaged = Boolean(spMeta.active || spMeta.retired || medalsTotal > 0 || fc);
      sportsHTML = `
      <details class="card divider-top" id="sports-career-panel" ${sportsEngaged ? 'open' : ''}>
        <summary class="kv-row u-pointer">
          <div class="section-title">${esc(ru ? 'Профессиональный спорт, Олимпиада, Го/Шахматы и клуб' : 'Pro Sports, Olympics, Go/Chess & Fandom')}</div>
          <span class="pill">${spMeta.active ? `#${spMeta.division_rank || 65} · ${spMeta.wins || 0}-${spMeta.losses || 0} · ${spMeta.championship_titles || 0}` : spMeta.retired ? esc(spMeta.post_career_role_label || (ru ? 'В отставке' : 'Retired')) : esc(ru ? 'Открыть спортивную карьеру' : 'Explore Athletics & Clubs')}</span>
        </summary>
        ${spMeta.active || spMeta.retired || medalsTotal > 0 ? `<div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Лига / Пояс' : 'League / Belt')}</div><div class="kpi-val">${esc(spMeta.pro_team_league_label || spMeta.belt_dan_label || spMeta.league_label || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пик / Износ' : 'Peak / Wear')}</div><div class="kpi-val">${Math.round((spMeta.athletic_peak_factor || 1) * 100)}% / ${Math.round(spMeta.peak_wear || 0)}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Медали / Пенсия' : 'Olympics / Pension')}</div><div class="kpi-val pos">${spMeta.olympic_gold || 0}G ${spMeta.olympic_silver || 0}S ${spMeta.olympic_bronze || 0}B · ${esc(formatMoney(spMeta.olympic_pension_monthly))}/${esc(ru ? 'мес.' : 'm')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Гонорары' : 'Career Purse')}</div><div class="kpi-val pos">${esc(formatMoney(spMeta.lifetime_purse))}</div></div>
        </div>` : ''}
        ${!spMeta.retired ? `<div class="form-row">
          <label class="field-label" for="sports-discipline-select">${esc(ru ? 'Дисциплина' : 'Discipline')}</label>
          <select id="sports-discipline-select" class="select-input">${discSel}</select>
          ${spMeta.suspended ? `<span class="pill neg">${esc(ru ? 'Отстранён' : 'Suspended')} · ${esc(formatMonths(spMeta.suspension_months_left || 0, state.lang))}</span>` : spMeta.cooldown_months_left > 0 ? `<span class="muted small-note">${esc(ru ? 'Восстановление' : 'Recovery')}: ${esc(formatMonths(spMeta.cooldown_months_left, state.lang))}</span>` : ''}
        </div>
        <div class="action-row">
          <button class="cmd-btn cmd-primary" data-sports-bout="0" ${spMeta.can_compete ? '' : 'disabled'} type="button">${esc(ru ? 'Назначить бой / сезон' : 'Schedule Bout / Season')}</button>
          ${spMeta.can_title_bout ? `<button class="cmd-btn cmd-primary" data-sports-bout="1" type="button">${esc(ru ? 'Титульный бой' : 'Championship Bout')}</button>` : ''}
          ${spMeta.can_compete_olympics ? `<button class="cmd-btn cmd-primary" data-sports-olympics="1" type="button">${esc(ru ? 'Олимпиада / Паралимпиада' : 'Olympic / Paralympic Games')}</button>` : ''}
          ${spMeta.can_sign_endorsement ? `<button class="cmd-btn" data-sports-endorse="1" type="button">${esc(ru ? 'Подписать спонсорство' : 'Sign Endorsement')} · ${esc(formatMoney(spMeta.next_endorsement_monthly))}/${esc(ru ? 'мес.' : 'm')}</button>` : ''}
          ${spMeta.active ? `<button class="cmd-btn" data-sports-retire="coach" type="button">${esc(ru ? 'Завершить → Тренер' : 'Retire → Coach')}</button>
          <button class="cmd-btn" data-sports-retire="commentator" type="button">${esc(ru ? 'Завершить → Комментатор' : 'Retire → Commentator')}</button>` : ''}
        </div>
        ${leagueSel ? `<div class="form-row divider-top">
          <label class="field-label" for="pro-league-select">${esc(ru ? 'Командная лига' : 'Pro Team League')}</label>
          <select id="pro-league-select" class="select-input">${leagueSel}</select>
          <button class="cmd-btn" data-pro-draft="1" type="button">${esc(ru ? 'Драфт лиги' : 'Enter Pro Draft')}</button>
          ${spMeta.pro_team_league_id ? `<button class="cmd-btn" data-pro-contract="renew" type="button">${esc(ru ? 'Контракт / Трансфер' : 'Negotiate Contract')}</button>` : ''}
        </div>` : ''}` : ''}
        <div class="divider-top">
          <div class="kv-row">
            <span class="small-note muted">${esc(ru ? 'Шахматы Эло / Го' : 'Chess Elo / Go')}: ${bg ? `Elo ${bg.chess_elo || 0} ${esc(bg.chess_title || '')} · Go ${esc(bg.go_rank || '—')}` : '—'}</span>
            <span class="small-note muted">${esc(ru ? 'Любимый клуб' : 'Favorite Club')}: ${fc ? `${esc((fc.club_id || '').toUpperCase())} · ${fc.matches_attended || 0} ${esc(ru ? 'матчей' : 'matches')}` : '—'}</span>
          </div>
          <div class="action-row">
            <button class="cmd-btn" data-board-tourney="chess" type="button">${esc(ru ? 'Турнир по шахматам' : 'Chess Elo Tournament')}</button>
            <button class="cmd-btn" data-board-tourney="go_baduk" type="button">${esc(ru ? 'Турнир по го' : 'Go Dan Tournament')}</button>
            <button class="cmd-btn" data-adopt-club="football" type="button">${esc(ru ? 'Выбрать родной клуб' : 'Adopt Local Club')}</button>
            ${fc ? `<button class="cmd-btn" data-attend-match="derby" type="button">${esc(ru ? 'Пойти на дерби' : 'Attend Derby Match')}</button>` : ''}
          </div>
        </div>
      </details>`;
    }
    const jsActive = Boolean(meta.job_search_active);
    el.innerHTML = `
      <div class="kpi-strip kpi-strip-4">
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Текущая роль' : 'Current Role')}</div><div class="kpi-val">${esc(meta.career_name || (ru ? 'Нет' : 'None'))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Зарплата' : 'Salary')}</div><div class="kpi-val pos">${esc(meta.salary_text || '—')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Образование' : 'Education')}</div><div class="kpi-val">${Math.round(meta.education || 0)}/100</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Кредитный рейтинг' : 'Credit Score')}</div><div class="kpi-val accent">${Math.round(meta.credit_score || 0)}</div></div>
      </div>
      ${age >= 16 ? `<div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Управление карьерой и поиском работы' : 'Career & Job Search Controls')}</strong>
          <span class="pill ${jsActive ? 'pos' : ''}">${jsActive ? esc(ru ? 'Поиск работы активен' : 'Job Search Active') : esc(ru ? 'Поиск выключен' : 'Not Searching')}</span>
        </div>
        <div class="action-row">
          <button class="cmd-btn ${jsActive ? '' : 'cmd-primary'}" id="btn-toggle-job-search" data-next-active="${jsActive ? '0' : '1'}" type="button">${jsActive ? esc(ru ? 'Остановить поиск работы' : 'Pause Job Search') : esc(ru ? 'Включить поиск работы' : 'Start Active Job Search')}</button>
          ${meta.employed ? `<button class="cmd-btn" data-career-act="negotiate_cola_raise" type="button">${esc(ru ? 'Попросить повышение' : 'Negotiate Raise')}</button><button class="cmd-btn" data-career-act="manage_union" data-union-member="${meta.in_union || meta.union_member ? '1' : '0'}" type="button">${esc(meta.in_union || meta.union_member ? (ru ? 'Выйти из профсоюза' : 'Leave Union') : (ru ? 'Вступить в профсоюз' : 'Join Union'))}</button><button class="cmd-btn cmd-danger" data-career-act="resign_job" type="button">${esc(ru ? 'Уволиться' : 'Resign')}</button>` : ''}
          ${age >= 55 ? `<button class="cmd-btn" data-career-act="retire" type="button">${esc(ru ? 'Выйти на пенсию' : 'Retire')}</button>` : ''}
        </div>
      </div>` : `<div class="discover-card"><div class="discover-card-copy"><strong>${icon('briefcase', 'ico')} ${esc(ru ? 'Карьера и рынок труда' : 'Career & Labor Market')}</strong><div class="muted small-note">${esc(ru ? 'Официальное трудоустройство и карьера открываются в старшем подростковом возрасте. Пока сосредоточьтесь на учёбе и развитии талантов.' : 'Formal employment unlocks in late adolescence. Focus on schooling and developing innate talents first.')}</div></div><span class="pill">16+</span></div>`}
      ${age >= 14 ? `<div class="card"><div class="section-title">${esc(ru ? 'Доступные вакансии и профессии' : 'Career Openings & Tracks')}</div><div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Профессия' : 'Role')}</th><th>${esc(ru ? 'Сектор' : 'Sector')}</th><th class="num">${esc(ru ? 'Оценка дохода' : 'Est. Salary')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${rows}</tbody></table></div></div>` : ''}
      ${studioHTML}
      ${inventorHTML}
      ${sportsHTML}`;
    if (onApply) {
      const jsBtn = el.querySelector('#btn-toggle-job-search');
      if (jsBtn) {
        jsBtn.addEventListener('click', () => onApply('toggle_job_search', { active: jsBtn.dataset.nextActive === '1' }));
      }
      el.querySelectorAll('[data-apply-job]').forEach((btn) => btn.addEventListener('click', () => onApply('apply_job', { career_def_id: btn.dataset.applyJob })));
      el.querySelectorAll('[data-career-act]').forEach((btn) => btn.addEventListener('click', async () => {
        const act = btn.dataset.careerAct;
        if (act === 'manage_union') {
          const isMember = btn.dataset.unionMember === '1';
          onApply('manage_union', { join: !isMember });
        } else if (act === 'resign_job') {
          const ok = await confirmDialog({
            title: ru ? 'Уволиться с текущей работы?' : 'Resign from Current Job?',
            body: ru ? 'Вы потеряете ежемесячную зарплату и рабочий стаж на текущей позиции.' : 'You will leave your current role and forfeit its monthly salary.',
            confirmLabel: ru ? 'Уволиться' : 'Resign',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (ok) onApply('resign_job', {});
        } else {
          onApply(act, {});
        }
      }));
      el.querySelectorAll('[data-creator-policy]').forEach((btn) => btn.addEventListener('click', () => {
        const nicheEl = $('creator-niche-select');
        onApply('set_creator_channel_policy', { policy: btn.dataset.creatorPolicy, niche: (nicheEl && nicheEl.value) || '' });
      }));
      el.querySelectorAll('[data-start-creative]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('start_creative_project', { medium: btn.dataset.startCreative, budget_usd: Number(btn.dataset.creativeBudget || 0) });
      }));
      el.querySelectorAll('[data-sell-catalog]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('sell_catalog_rights', {});
      }));
      el.querySelectorAll('[data-start-proto]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('start_prototype', { domain: btn.dataset.startProto, budget_usd: Number(btn.dataset.protoBudget || 0) });
      }));
      el.querySelectorAll('[data-comm-proto]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('commercialize_prototype', { prototype_id: btn.dataset.commProto, mode: btn.dataset.commMode || 'license' });
      }));
      el.querySelectorAll('[data-sports-bout]').forEach((btn) => btn.addEventListener('click', () => {
        const discEl = $('sports-discipline-select');
        onApply('schedule_bout_or_season', { discipline_id: (discEl && discEl.value) || 'pro_combat_mma', title_bout: btn.dataset.sportsBout === '1' });
      }));
      el.querySelectorAll('[data-sports-endorse]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('sign_sports_endorsement', {});
      }));
      el.querySelectorAll('[data-sports-retire]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('retire_from_sport', { transition_role: btn.dataset.sportsRetire || 'coach' });
      }));
      el.querySelectorAll('[data-idol-audition]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('audition_idol', { agency_tier: btn.dataset.idolAudition || 'mid_tier' });
      }));
      el.querySelectorAll('[data-idol-act]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('idol_lifecycle_action', { mode: btn.dataset.idolAct || 'comeback_tour' });
      }));
      el.querySelectorAll('[data-symphony-audition]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('audition_symphony', { instrument: btn.dataset.symphonyAudition || 'violin' });
      }));
      el.querySelectorAll('[data-sports-olympics]').forEach((btn) => btn.addEventListener('click', () => {
        const discEl = $('sports-discipline-select');
        onApply('compete_olympics', { discipline_id: (discEl && discEl.value) || 'swimming' });
      }));
      el.querySelectorAll('[data-pro-draft]').forEach((btn) => btn.addEventListener('click', () => {
        const lgEl = $('pro-league-select');
        onApply('enter_pro_draft', { league_id: (lgEl && lgEl.value) || 'soccer_pyramid' });
      }));
      el.querySelectorAll('[data-pro-contract]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('negotiate_sports_contract', { mode: btn.dataset.proContract || 'renew' });
      }));
      el.querySelectorAll('[data-board-tourney]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('compete_board_tournament', { game: btn.dataset.boardTourney || 'chess', tier: 'local' });
      }));
      el.querySelectorAll('[data-adopt-club]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('adopt_favorite_club', { sport: btn.dataset.adoptClub || 'football' });
      }));
      el.querySelectorAll('[data-attend-match]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('attend_club_match', { with_friends: true, match_kind: btn.dataset.attendMatch || 'derby' });
      }));
    }
    return;
  }
  if (sub === 'education') {
    const degrees = items.filter((i) => i.kind === 'degree');
    const faculties = items.filter((i) => i.kind === 'faculty');
    const eduMeta = data.meta || {};
    const uniOpts = Array.isArray(eduMeta.uni_options) ? eduMeta.uni_options : [];
    const abroadDests = Array.isArray(eduMeta.study_abroad_destinations) ? eduMeta.study_abroad_destinations : [];
    const parentSup = eduMeta.parent_support || {};
    const draft = state.eduDraft || {};
    const selDeg = draft.degreeTier || eduMeta.selected_degree || (degrees[0] && degrees[0].tier) || 'bachelors';
    const selDegObj = degrees.find((d) => d.tier === selDeg) || degrees[0] || null;
    const selMajor = draft.majorId || eduMeta.selected_major || (faculties[0] && faculties[0].id) || '';
    const selFacObj = faculties.find((f) => f.id === selMajor) || faculties[0] || null;
    const specs = (selFacObj && Array.isArray(selFacObj.specializations)) ? selFacObj.specializations : [];
    const selSpec = draft.specId && specs.some((s) => s.id === draft.specId) ? draft.specId : ((specs[0] && specs[0].id) || '');
    const selUniIdx = Math.max(0, Math.min(Math.max(0, uniOpts.length - 1), Number(draft.uniIdx || 0)));
    const selUni = uniOpts[selUniIdx] || null;
    const selStudyMode = draft.studyMode || 'full_time';
    const selCountry = draft.targetISO3 || eduMeta.country_iso3 || '';
    const canLoan = Boolean(eduMeta.can_student_loan || (selDegObj && selDegObj.can_use_loan));
    const canICL = Boolean(eduMeta.can_icl_loan || (selUni && selUni.icl_eligible));
    const canParentsFull = Boolean(parentSup.full_eligible);
    const canParentsCopay = Boolean(parentSup.copay_eligible);
    const selPayment = draft.paymentMode || (canLoan ? 'loan' : 'cash');

    const creds = (views.credentials && views.credentials.items) || [];
    const licRows = creds.filter((c) => c.group !== 'owned').slice(0, 12).map((l) => `
      <tr>
        <td class="bold">${esc(l.name)}</td>
        <td class="num">${esc(formatMoney(l.price))}</td>
        <td>${l.owned ? `<span class="pill pos">${esc(ru ? 'Есть' : 'Held')}</span>` : `<button class="cmd-btn" data-buy-cred="${esc(l.def_id)}" ${l.blocked ? 'disabled' : ''} type="button">${l.blocked ? esc(l.reason || (ru ? 'Закрыто' : 'Locked')) : esc(ru ? 'Сдать экзамен' : 'Enroll Exam')}</button>`}</td>
      </tr>`).join('');
    const eduBadges = [];
    if (eduMeta.secondary_track_label) eduBadges.push(`<span class="pill">${esc(eduMeta.secondary_track_label)}</span>`);
    if (eduMeta.magnet_school_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.magnet_school_label)}</span>`);
    if (eduMeta.national_exam_score > 0) eduBadges.push(`<span class="pill pos">${esc(eduMeta.national_exam_label || (ru ? 'Экзамен' : 'Exam'))}: ${Math.round(eduMeta.national_exam_score)}</span>`);
    if (eduMeta.semester_exchange_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.semester_exchange_label)}</span>`);
    if (eduMeta.h_index > 0) eduBadges.push(`<span class="pill">h-index: ${eduMeta.h_index}</span>`);
    if (eduMeta.military_service_months > 0) eduBadges.push(`<span class="pill ${eduMeta.military_pension_vested ? 'pos' : ''}">${esc(ru ? 'Служба' : 'Military')}: ${esc(formatMonths(eduMeta.military_service_months, state.lang))}${eduMeta.military_officer_grade > 0 ? ` · O-${eduMeta.military_officer_grade}` : ''}${eduMeta.military_pension_vested ? ' · 20y DB' : ''}</span>`);
    if (eduMeta.military_academy_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.military_academy_label)}</span>`);

    const payOptions = [
      { id: 'cash', label: ru ? 'Оплата наличными' : 'Pay Cash Upfront', ok: true, sub: selUni ? selUni.cost_text : (selDegObj ? selDegObj.tuition_text : '') },
      { id: 'loan', label: ru ? 'Студенческий кредит (отсрочка)' : 'Deferred Student Loan', ok: canLoan, sub: (selUni && selUni.loan_monthly_text) || (selDegObj && selDegObj.loan_monthly_text) || (ru ? 'Выплата после выпуска' : 'Repay after graduation') },
      { id: 'icl_loan', label: ru ? 'Кредит от дохода (ICL)' : 'Income-Contingent Loan (ICL)', ok: canICL, sub: ru ? 'Процент от будущей зарплаты' : 'Income-linked repayment' },
      { id: 'parents_full', label: ru ? 'Оплата родителями (100%)' : 'Parents Pay Tuition (100%)', ok: canParentsFull, sub: parentSup.parent_names || parentSup.reason_text || '' },
      { id: 'parents_copay', label: ru ? 'Софинансирование с родителями' : 'Parents Co-Pay Tuition', ok: canParentsCopay, sub: parentSup.status_line || parentSup.reason_text || '' },
    ];

    const enrolledDegs = Array.isArray(eduMeta.enrolled_degrees) ? eduMeta.enrolled_degrees : [];
    const earnedDegs = Array.isArray(eduMeta.earned_degrees) ? eduMeta.earned_degrees : [];
    const academicStatusHTML = `
      <div class="card" id="education-academic-status">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Статус обучения и полученные дипломы' : 'Academic Status & Earned Degrees')}</strong>
          <span class="pill ${enrolledDegs.length ? 'pill-accent' : ''}">${esc(enrolledDegs.length ? (ru ? `Обучается (${enrolledDegs.length})` : `Enrolled (${enrolledDegs.length})`) : (ru ? 'Сейчас не учится' : 'Not Enrolled'))}</span>
        </div>
        ${enrolledDegs.length ? `<div class="form-stack">${enrolledDegs.map((d) => `
          <div class="kv-row">
            <span><strong>${esc(d.tier_label || humanizeEnum(d.tier))}</strong>${d.major_label ? ` · ${esc(d.major_label)}` : ''}${d.country_iso3 ? ` <span class="meta-inline">${esc(d.country_iso3)}</span>` : ''}</span>
            <span class="pill pill-accent">${esc(ru ? 'Осталось' : 'Remaining')}: ${esc(formatMonths(d.months_left || 0, state.lang))}</span>
          </div>`).join('')}</div>` : `<div class="muted small-note">${esc(ru ? 'В данный момент персонаж не обучается в вузе.' : 'Not currently enrolled in any degree program.')}</div>`}
        <div class="divider-top">
          <div class="kpi-lbl">${esc(ru ? 'Полученные дипломы' : 'Earned Degrees')}</div>
          ${earnedDegs.length ? `<div class="chip-row">${earnedDegs.map((d) => `<span class="pill pos">${esc(d.tier_label || humanizeEnum(d.tier))}${d.major_label ? ` · ${esc(d.major_label)}` : ''}${d.country_iso3 ? ` (${esc(d.country_iso3)})` : ''}</span>`).join('')}</div>` : `<div class="muted small-note">${esc(ru ? 'Полученных дипломов пока нет.' : 'No degrees earned yet.')}</div>`}
        </div>
      </div>`;

    el.innerHTML = `
      ${academicStatusHTML}
      <div class="card" id="education-enrollment-studio">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Поступление в вуз · Финансирование и факультеты' : 'University Enrollment Studio · Financing & Faculties')}</strong>
          <span class="pill pill-accent">${esc(eduMeta.country_iso3 || '')} · ${esc(ru ? 'Кредитный рейтинг' : 'Credit')} ${Math.round(eduMeta.credit_score || 0)}</span>
        </div>
        ${eduBadges.length ? `<div class="chip-row">${eduBadges.join('')}</div>` : ''}
        ${eduMeta.country_note ? `<div class="muted small-note">${esc(eduMeta.country_note)}</div>` : ''}
        ${degrees.length ? `
        <div class="edu-studio-grid">
          <label class="field-label" for="edu-deg-select"><span>${esc(ru ? 'Степень / Программа' : 'Degree Tier')}</span>
            <select id="edu-deg-select" class="select-input">
              ${degrees.map((d) => `<option value="${esc(d.tier)}" ${d.tier === selDeg ? 'selected' : ''}>${esc(d.label)} · ${esc(formatMonths(d.months || 0, state.lang))}${d.enrolled ? ` (${esc(ru ? 'Обучается' : 'Enrolled')})` : ''}</option>`).join('')}
            </select>
          </label>
          <label class="field-label" for="edu-major-select"><span>${esc(ru ? 'Факультет (19 направлений)' : 'Faculty / Major (19 Fields)')}</span>
            <select id="edu-major-select" class="select-input">
              ${faculties.map((f) => `<option value="${esc(f.id)}" ${f.id === selMajor ? 'selected' : ''}>${esc(f.label)}</option>`).join('')}
            </select>
          </label>
          <label class="field-label" for="edu-spec-select"><span>${esc(ru ? 'Специализация' : 'Specialization')}</span>
            <select id="edu-spec-select" class="select-input">
              ${specs.length ? specs.map((sp) => `<option value="${esc(sp.id)}" ${sp.id === selSpec ? 'selected' : ''}>${esc(sp.label)}</option>`).join('') : `<option value="">${esc(ru ? 'Общий поток' : 'General Track')}</option>`}
            </select>
          </label>
          <label class="field-label" for="edu-country-select"><span>${esc(ru ? 'Страна обучения' : 'Study Country')}</span>
            <select id="edu-country-select" class="select-input">
              ${abroadDests.length ? abroadDests.map((ad) => `<option value="${esc(ad.iso3)}" ${ad.iso3 === selCountry ? 'selected' : ''}>${esc(ad.name)} · ${esc(ad.iso3)}${ad.is_home ? (ru ? ' · Дома' : ' · Home') : ''}</option>`).join('') : `<option value="${esc(eduMeta.country_iso3 || '')}">${esc(eduMeta.country_iso3 || 'Home')}</option>`}
            </select>
          </label>
          ${uniOpts.length ? `
          <label class="field-label" for="edu-uni-select"><span>${esc(ru ? 'Престиж вуза и квота' : 'University Tier & Seat Track')}</span>
            <select id="edu-uni-select" class="select-input">
              ${uniOpts.map((u, idx) => `<option value="${idx}" ${idx === selUniIdx ? 'selected' : ''}>${esc(String(u.title || '').replace(/^\[|\]$/g, ''))} · ${esc(u.cost_text || '')} · ${Math.round(u.odds_pct || 0)}%</option>`).join('')}
            </select>
          </label>` : ''}
          <label class="field-label" for="edu-study-mode-select"><span>${esc(ru ? 'Формат обучения' : 'Study Mode')}</span>
            <select id="edu-study-mode-select" class="select-input">
              <option value="full_time" ${selStudyMode === 'full_time' ? 'selected' : ''}>${esc(ru ? 'Очное' : 'Full-Time')}</option>
              <option value="part_time_evening" ${selStudyMode === 'part_time_evening' ? 'selected' : ''}>${esc(ru ? 'Вечернее / заочное' : 'Part-Time / Evening')}</option>
              <option value="open_university" ${selStudyMode === 'open_university' ? 'selected' : ''}>${esc(ru ? 'Открытый университет' : 'Open University')}</option>
            </select>
          </label>
          <label class="field-label" for="edu-payment-select"><span>${esc(ru ? 'Способ оплаты обучения' : 'Tuition Financing')}</span>
            <select id="edu-payment-select" class="select-input">
              ${payOptions.map((po) => `<option value="${esc(po.id)}" ${po.id === selPayment ? 'selected' : ''} ${po.ok ? '' : 'disabled'}>${esc(po.label)}${po.ok ? '' : (ru ? ' — недоступно' : ' — unavailable')}</option>`).join('')}
            </select>
          </label>
        </div>
        <div class="edu-summary-bar">
          <div class="small-note">
            <strong>${esc(selDegObj ? selDegObj.label : selDeg)}</strong>
            ${selUni ? ` · ${esc(selUni.cost_text || '')} · ${esc(selUni.payoff_line || '')}` : (selDegObj ? ` · ${esc(selDegObj.tuition_text || '')}` : '')}
            ${selDegObj && !selDegObj.eligible && selDegObj.prereq_text ? ` · <span class="warn">${esc(selDegObj.prereq_text)}</span>` : ''}
          </div>
          <button id="btn-edu-enroll-submit" class="cmd-btn cmd-primary" ${selDegObj && selDegObj.eligible ? '' : 'disabled'} type="button">${esc(ru ? 'Подать заявление и поступить' : 'Submit Enrollment')}</button>
        </div>` : ''}
        ${age >= 16 ? `<div class="action-row divider-top">
          <button class="cmd-btn" data-v217-cmd="enter_exam_retake_year" type="button">${esc(ru ? 'Год пересдачи экзаменов' : 'Exam Retake Year')}</button>
          <button class="cmd-btn" data-v217-cmd="apply_semester_exchange" type="button">${esc(ru ? 'Семестр по обмену' : 'Semester Exchange')}</button>
          <button class="cmd-btn" data-v217-cmd="start_gap_year" type="button">${esc(ru ? 'Академический год · WHV' : 'Gap Year · WHV')}</button>
          <button class="cmd-btn" data-v217-cmd="take_civil_service_exam" type="button">${esc(ru ? 'Экзамен госслужбы' : 'Civil-Service Exam')}</button>
          <button class="cmd-btn" data-v217-cmd="apply_military_academy" type="button">${esc(ru ? 'Военная академия' : 'Military Academy')}</button>
        </div>` : ''}
      </div>
      <div class="card">
        <div class="section-title">${esc(ru ? 'Профессиональные лицензии и сертификаты' : 'Professional Licenses & Certifications')}</div>
        <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Лицензия' : 'Credential')}</th><th class="num">${esc(ru ? 'Сбор' : 'Fee')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${licRows || `<tr><td colspan="3" class="muted">${esc(ru ? 'Список лицензий пуст.' : 'No credentials listed.')}</td></tr>`}</tbody></table></div>
      </div>`;

    const refreshEdu = extraHandlers.onRefreshEducation;
    const degSel = el.querySelector('#edu-deg-select');
    const majSel = el.querySelector('#edu-major-select');
    const specSel = el.querySelector('#edu-spec-select');
    const ctrySel = el.querySelector('#edu-country-select');
    const uniSel = el.querySelector('#edu-uni-select');
    const modeSel = el.querySelector('#edu-study-mode-select');
    const paySel = el.querySelector('#edu-payment-select');

    if (degSel && refreshEdu) degSel.addEventListener('change', () => refreshEdu({ degreeTier: degSel.value, uniIdx: 0 }));
    if (majSel && refreshEdu) majSel.addEventListener('change', () => refreshEdu({ majorId: majSel.value, specId: '' }));
    if (ctrySel && refreshEdu) ctrySel.addEventListener('change', () => refreshEdu({ targetISO3: ctrySel.value, uniIdx: 0 }));
    if (specSel) specSel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), specId: specSel.value }; });
    if (uniSel) uniSel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), uniIdx: Number(uniSel.value || 0) }; });
    if (modeSel) modeSel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), studyMode: modeSel.value }; });
    if (paySel) paySel.addEventListener('change', () => { state.eduDraft = { ...(state.eduDraft || {}), paymentMode: paySel.value }; });

    const submitBtn = el.querySelector('#btn-edu-enroll-submit');
    if (submitBtn && onApply) {
      submitBtn.addEventListener('click', () => {
        const payMode = (paySel && paySel.value) || 'cash';
        const chosenUni = uniOpts[Number((uniSel && uniSel.value) || 0)] || null;
        const payload = {
          kind: 'degree',
          degree_tier: (degSel && degSel.value) || selDeg,
          major_id: (majSel && majSel.value) || selMajor,
          specialization_id: (specSel && specSel.value) || selSpec,
          study_mode: (modeSel && modeSel.value) || 'full_time',
          payment_mode: payMode,
          use_loan: payMode === 'loan' || payMode === 'icl_loan',
        };
        if (chosenUni) {
          if (chosenUni.tier) payload.institution_tier = chosenUni.tier;
          if (chosenUni.seat) payload.seat_track = chosenUni.seat;
        }
        if (ctrySel && ctrySel.value && ctrySel.value !== eduMeta.country_iso3) {
          payload.target_country_iso3 = ctrySel.value;
        }
        onApply('enroll_education', payload);
      });
    }
    if (onApply) {
      el.querySelectorAll('[data-buy-cred]').forEach((btn) => btn.addEventListener('click', () => onApply('buy_item', { item_def_id: btn.dataset.buyCred })));
      el.querySelectorAll('[data-v217-cmd]').forEach((btn) => btn.addEventListener('click', () => {
        const cmd = btn.dataset.v217Cmd;
        if (cmd === 'apply_semester_exchange') onApply(cmd, { target_iso3: 'FRA', months: 6 });
        else if (cmd === 'start_gap_year') onApply(cmd, { target_iso3: 'AUS' });
        else if (cmd === 'apply_military_academy') onApply(cmd, { branch: 'officer' });
        else onApply(cmd, {});
      }));
    }
    return;
  }
  // housing (+ Residential Lease Switcher, Human Property/Mortgage Configurator, Owned Property Ops & Sanctuary)
  const meta = data.meta || {};
  const rentOpts = Array.isArray(meta.rental_options) ? meta.rental_options : [];
  const reCities = Array.isArray(meta.re_cities) ? meta.re_cities : [];
  const pqData = views.property_quote || null;
  const pqMeta = (pqData && pqData.meta) || {};
  const pqPresets = (pqData && pqData.items) || [];
  const pqDraft = state.propQuoteDraft || {};
  const sanc = (views.sanctuary && views.sanctuary.meta) || {};
  const sancProps = Array.isArray(sanc.properties) ? sanc.properties : [];
  const roomOpts = Array.isArray(sanc.room_options) ? sanc.room_options : [];
  const decorOpts = Array.isArray(sanc.decor_options) ? sanc.decor_options : [];
  const hs = sanc.homestead || {};
  const hsOpts = Array.isArray(sanc.homestead_options) ? sanc.homestead_options : [];
  const altDwell = Array.isArray(sanc.alt_dwellings) ? sanc.alt_dwellings : [];
  const propRows = items.filter((i) => i.kind === 'property');
  const loanRowsH = items.filter((i) => i.kind === 'loan');
  const rows = [
    ...propRows.map((i) => `
      <tr>
        <td>${esc(humanizeEnum(i.property_class || 'property'))}</td>
        <td class="bold">${esc(i.name || i.label)}</td>
        <td>${esc(i.city || '—')} · ${esc(i.use_mode || '—')} · ${Math.round(i.condition || 100)}%</td>
        <td class="num">${esc(i.value_text || '—')}</td>
        <td class="num">${esc(i.loan_text || '—')}</td>
        <td>
          <div class="action-row">
            <button class="cmd-btn" data-prop-act="toggle_property_rental" data-prop-id="${esc(i.entity_id)}" data-prop-primary="${i.is_primary ? '1' : '0'}" data-prop-agency="${i.managed_by_agency ? '1' : '0'}" type="button">${esc(i.is_primary ? (ru ? 'Сдать в аренду' : 'List as Rental') : (ru ? 'Сделать основным' : 'Set Primary'))}</button>
            <button class="cmd-btn" data-prop-act="repair_property" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Ремонт' : 'Repair')}</button>
            <button class="cmd-btn" data-prop-act="renovate_property" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Реновация' : 'Renovate')}</button>
            <button class="cmd-btn cmd-danger" data-prop-act="sell_property" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button>
          </div>
        </td>
      </tr>`),
    ...loanRowsH.map((i) => `
      <tr>
        <td>${esc(humanizeEnum(i.kind))}</td>
        <td class="bold">${esc(i.label || i.name)}</td>
        <td>${esc(i.rate_type || '—')}</td>
        <td class="num">${esc(formatMoney(i.remaining))}</td>
        <td class="num">${esc(formatMoney(i.monthly_payment))}</td>
        <td>—</td>
      </tr>`),
  ].join('');

  const leaseSwitcherHTML = age >= 18 ? `
    <div class="card" id="housing-lease-switcher">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Смена аренды и режима проживания' : 'Switch Lease & Living Arrangement')}</strong>
        ${meta.lease_lock_months > 0 ? `<span class="pill warn">${esc(ru ? `Договор ещё ${meta.lease_lock_months} мес.` : `Lease lock ${meta.lease_lock_months}m`)}${meta.early_break_fee_text ? ` · ${esc(meta.early_break_fee_text)}` : ''}</span>` : ''}
      </div>
      <div class="action-row">
        ${meta.has_living_local_parent ? `<button class="cmd-btn ${meta.mode_id === 'parents' ? 'cmd-primary' : ''}" data-lease-mode="parents" data-lease-tier="" ${meta.mode_id === 'parents' ? 'disabled' : ''} type="button">${esc(ru ? 'Жить с родителями' : 'Live with Parents')}</button>` : ''}
        <button class="cmd-btn ${meta.mode_id === 'roommates' ? 'cmd-primary' : ''}" data-lease-mode="roommates" data-lease-tier="studio" ${meta.mode_id === 'roommates' ? 'disabled' : ''} type="button">${esc(ru ? 'Снять комнату / соседи' : 'Roommates')}</button>
        ${meta.can_family_shelter ? `<button class="cmd-btn" data-housing-cmd="request_family_shelter" type="button">${esc(ru ? 'Приют у родных' : 'Request Family Shelter')}</button>` : ''}
        ${meta.can_apply_basic_aid ? `<button class="cmd-btn" data-housing-cmd="apply_welfare" type="button">${esc(ru ? 'Социальная помощь' : 'Apply Basic Aid')}</button>` : ''}
      </div>
      ${rentOpts.length ? `
      <div class="card-grid-3 divider-top">
        ${rentOpts.map((ro) => {
          const isCur = meta.mode_id === 'rent' && meta.tier_id === ro.tier;
          return `
            <div class="sub-card ${isCur ? 'selected-card' : ''}">
              <div class="kv-row"><strong>${esc(ro.label)}</strong><span class="num bold">${esc(ro.monthly_rent_text)}</span></div>
              <div class="muted small-note">${ro.area_sqm || 0} m² · ${esc(ru ? 'Залог' : 'Deposit')} ${esc(ro.deposit_text || '—')}</div>
              <button class="cmd-btn ${isCur ? 'cmd-primary' : ''}" data-lease-mode="rent" data-lease-tier="${esc(ro.tier)}" ${isCur ? 'disabled' : ''} type="button">${isCur ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Арендовать' : 'Sign Lease')}</button>
            </div>`;
        }).join('')}
      </div>` : ''}
    </div>` : '';

  const mortgageStudioHTML = age >= 18 ? `
    <div class="card" id="property-mortgage-studio">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Покупка недвижимости и ипотечный калькулятор' : 'Property Purchase & Mortgage Studio')}</strong>
        ${pqMeta.purchase_price_text ? `<span class="pill pill-accent">${esc(pqMeta.purchase_price_text)} · ${Number(pqMeta.annual_rate_pct || 0).toFixed(2)}% APR</span>` : ''}
      </div>
      <div class="edu-studio-grid">
        <label class="field-label" for="pq-city-select"><span>${esc(ru ? 'Город' : 'City')}</span>
          <select id="pq-city-select" class="select-input">
            ${reCities.map((c) => {
              const val = c.city_id && c.city_id !== '0' ? `id:${c.city_id}` : `def:${c.city_def_id}`;
              const sel = (pqDraft.cityId && c.city_id === pqDraft.cityId) || (pqDraft.cityDefId && c.city_def_id === pqDraft.cityDefId) || (!pqDraft.cityId && !pqDraft.cityDefId && c.is_local);
              return `<option value="${esc(val)}" ${sel ? 'selected' : ''}>${esc(c.city_name)} · ${esc(c.country_iso3)}${c.is_local ? (ru ? ' · Текущий' : ' · Local') : ''}</option>`;
            }).join('')}
          </select>
        </label>
        <label class="field-label" for="pq-tier-select"><span>${esc(ru ? 'Тип жилья' : 'Property Tier')}</span>
          <select id="pq-tier-select" class="select-input">
            ${[
              ['studio', ru ? 'Студия' : 'Studio'],
              ['apartment_1br', ru ? 'Квартира 1-комн.' : '1BR Apartment'],
              ['family_home', ru ? 'Семейный дом' : 'Family Home'],
              ['suburban_house', ru ? 'Загородный дом' : 'Suburban House'],
              ['luxury_penthouse', ru ? 'Пентхаус / Люкс' : 'Luxury Penthouse'],
            ].map(([tid, lbl]) => `<option value="${tid}" ${(pqDraft.propTier || 'apartment_1br') === tid ? 'selected' : ''}>${esc(lbl)}</option>`).join('')}
          </select>
        </label>
        <label class="field-label" for="pq-rate-select"><span>${esc(ru ? 'Ставка' : 'Rate Type')}</span>
          <select id="pq-rate-select" class="select-input">
            <option value="fixed" ${(pqDraft.rateType || 'fixed') === 'fixed' ? 'selected' : ''}>${esc(ru ? 'Фиксированная' : 'Fixed Rate')}</option>
            <option value="variable" ${pqDraft.rateType === 'variable' ? 'selected' : ''}>${esc(ru ? 'Плавающая (ARM)' : 'Variable (ARM)')}</option>
          </select>
        </label>
        <label class="field-label" for="pq-term-select"><span>${esc(ru ? 'Срок ипотеки' : 'Mortgage Term')}</span>
          <select id="pq-term-select" class="select-input">
            <option value="180" ${Number(pqDraft.termMonths || 360) === 180 ? 'selected' : ''}>15 ${esc(ru ? 'лет' : 'Years')}</option>
            <option value="240" ${Number(pqDraft.termMonths || 360) === 240 ? 'selected' : ''}>20 ${esc(ru ? 'лет' : 'Years')}</option>
            <option value="360" ${Number(pqDraft.termMonths || 360) === 360 ? 'selected' : ''}>30 ${esc(ru ? 'лет' : 'Years')}</option>
          </select>
        </label>
      </div>
      ${pqPresets.length ? `
      <div class="card-grid-3 divider-top">
        ${pqPresets.map((pr) => `
          <div class="sub-card">
            <div class="kv-row"><strong>${pr.down_pct}% ${esc(ru ? 'взнос' : 'Down')}</strong><span class="num bold">${esc(pr.down_payment_text)}</span></div>
            <div class="muted small-note">${esc(ru ? 'Платёж' : 'Monthly')}: ${esc(pr.monthly_payment_text)}</div>
            <button class="cmd-btn ${pr.valid ? 'cmd-primary' : ''}" data-mort-down="${esc(String(pr.down_payment_minor || 0))}" ${pr.valid ? '' : 'disabled'} title="${esc(pr.error_text || '')}" type="button">${pr.valid ? esc(ru ? 'Оформить ипотеку' : 'Take Mortgage') : esc(pr.error_text || (ru ? 'Недоступно' : 'Locked'))}</button>
          </div>`).join('')}
      </div>` : ''}
      ${pqMeta.cash_purchase_text ? `<div class="action-row divider-top">
        <button class="cmd-btn" data-mort-cash="1" type="button">${esc(ru ? 'Купить за наличные' : 'Buy All-Cash')} · ${esc(pqMeta.cash_purchase_text)}</button>
        ${pqMeta.est_monthly_rent_text ? `<span class="muted small-note">${esc(ru ? 'Оценка аренды' : 'Est. Rent')}: ${esc(pqMeta.est_monthly_rent_text)} · ${esc(pqMeta.floor_area_text || '')}</span>` : ''}
      </div>` : ''}
    </div>` : '';

  const sanctuaryHTML = `
    <div class="card" id="sanctuary-housing-card">
      <div class="section-title">${esc(ru ? 'Альтернативное и кочевое жильё' : 'Alternative & Nomadic Dwellings')}</div>
      <div class="card-grid-2">
        ${altDwell.map((ad) => `
          <div class="sub-card ${ad.current ? 'selected-card' : ''}">
            <div class="kv-row"><strong>${esc(ad.label)}</strong><span class="pill">${esc(ad.cost_text)}</span></div>
            <div class="muted small-note">${esc(ad.desc)}</div>
            <button class="cmd-btn ${ad.current ? 'cmd-primary' : ''}" data-alt-dwelling="${esc(ad.mode)}" ${ad.current || age < 18 ? 'disabled' : ''} type="button">${ad.current ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Переехать' : 'Switch')}</button>
          </div>`).join('')}
      </div>
    </div>
    ${sancProps.length ? `
    <div class="card" id="sanctuary-rooms-card">
      <div class="section-title">${esc(ru ? 'Комнаты-убежища и стиль интерьера' : 'Sanctuary Rooms & Interior Decor')}</div>
      ${sancProps.map((pr) => `
        <div class="sub-card">
          <div class="kv-row"><strong>${esc(pr.name)}</strong><span class="pill">${(pr.rooms || []).length}/${pr.max_rooms || 1} ${esc(ru ? 'комн.' : 'rooms')} · ${esc(pr.decor_label || '—')}</span></div>
          <div class="chip-row">${(pr.room_labels || []).map((rl) => `<span class="pill pos">${esc(rl)}</span>`).join('') || `<span class="muted small-note">${esc(ru ? 'Комнаты ещё не обустроены' : 'No custom rooms yet')}</span>`}</div>
          <div class="action-row divider-top">
            ${roomOpts.filter((ro) => !(pr.rooms || []).includes(ro.kind)).slice(0, 4).map((ro) => `<button class="cmd-btn" data-reno-prop="${esc(pr.property_id)}" data-reno-room="${esc(ro.kind)}" type="button">+ ${esc(ro.name)} · ${esc(ro.cost_text)}</button>`).join('')}
          </div>
          <div class="action-row">
            ${decorOpts.map((dc) => `<button class="cmd-btn ${pr.decor_style === dc.style ? 'cmd-primary' : ''}" data-decor-prop="${esc(pr.property_id)}" data-decor-style="${esc(dc.style)}" type="button">${esc(dc.name)}</button>`).join('')}
          </div>
        </div>`).join('')}
    </div>` : ''}
    <div class="card" id="sanctuary-homestead-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Подворье, сад, виноградник и приют' : 'Homesteading, Smallholding & Sanctuary')}</strong>
        ${hs.active ? `<span class="pill pos">${esc(hs.name)} · -${hs.grocery_offset_pct || 0}% ${esc(ru ? 'прод.' : 'groceries')}</span>` : ''}
      </div>
      ${hs.active
        ? `<div class="kv-row"><span>${esc(ru ? 'Почва' : 'Soil')}: ${Math.round(hs.soil_health || 0)}% · ${esc(ru ? 'Урожаев' : 'Harvests')}: ${hs.total_harvests || 0}${hs.lifetime_market_text ? ` · ${esc(hs.lifetime_market_text)}` : ''}</span><button class="cmd-btn cmd-primary" data-tend-homestead="1" type="button">${esc(ru ? 'Ухаживать в сезон' : 'Tend Homestead')}</button></div>`
        : sancProps.length
          ? `<div class="action-row">${hsOpts.map((ho) => `<button class="cmd-btn" data-est-hs-prop="${esc(sancProps[0].property_id)}" data-est-hs-kind="${esc(ho.kind)}" type="button">${esc(ho.name)} · ${esc(ho.cost_text)}</button>`).join('')}</div>`
          : `<div class="muted small-note">${esc(ru ? 'Требуется собственный дом или участок.' : 'Requires an owned suburban or rural home or plot.')}</div>`}
    </div>`;
  el.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Тип жилья' : 'Housing Mode')}</div><div class="kpi-val">${esc(meta.housing_mode || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Уровень' : 'Residence Tier')}</div><div class="kpi-val">${esc(meta.tier || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Аренда / мес.' : 'Monthly Rent')}</div><div class="kpi-val warn">${esc(meta.current_rent_text || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Недвижимость' : 'Owned Properties')}</div><div class="kpi-val pos">${meta.owned_count || 0}</div></div>
    </div>
    ${leaseSwitcherHTML}
    ${mortgageStudioHTML}
    <div class="card">
      <div class="section-title">${esc(ru ? 'Недвижимость и ипотечные кредиты' : 'Owned Properties & Mortgages')}</div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Тип' : 'Kind')}</th><th>${esc(ru ? 'Название' : 'Name')}</th><th>${esc(ru ? 'Детали' : 'Detail')}</th><th class="num">${esc(ru ? 'Стоимость / Остаток' : 'Value / Bal')}</th><th class="num">${esc(ru ? 'Долг / Платёж' : 'Debt / Pmt')}</th><th>${esc(ru ? 'Действия' : 'Actions')}</th></tr></thead><tbody>${rows || `<tr><td colspan="6" class="muted">${esc(ru ? 'Собственной недвижимости и ипотек пока нет.' : 'No owned properties or loans.')}</td></tr>`}</tbody></table></div>
    </div>
    ${sanctuaryHTML}`;

  const refreshPQ = extraHandlers.onRefreshPropertyQuote;
  const pqCitySel = el.querySelector('#pq-city-select');
  const pqTierSel = el.querySelector('#pq-tier-select');
  const pqRateSel = el.querySelector('#pq-rate-select');
  const pqTermSel = el.querySelector('#pq-term-select');
  const triggerPQ = () => {
    if (!refreshPQ) return;
    const rawC = (pqCitySel && pqCitySel.value) || '';
    const cityId = rawC.startsWith('id:') ? rawC.slice(3) : '';
    const cityDefId = rawC.startsWith('def:') ? rawC.slice(4) : '';
    refreshPQ({
      cityId,
      cityDefId,
      propTier: (pqTierSel && pqTierSel.value) || 'apartment_1br',
      rateType: (pqRateSel && pqRateSel.value) || 'fixed',
      termMonths: Number((pqTermSel && pqTermSel.value) || 360),
    });
  };
  [pqCitySel, pqTierSel, pqRateSel, pqTermSel].forEach((sel) => { if (sel) sel.addEventListener('change', triggerPQ); });

  if (onApply) {
    el.querySelectorAll('[data-lease-mode]').forEach((btn) => btn.addEventListener('click', () => {
      const payload = { mode: btn.dataset.leaseMode };
      if (btn.dataset.leaseTier) payload.tier = btn.dataset.leaseTier;
      onApply('change_housing', payload);
    }));
    el.querySelectorAll('[data-housing-cmd]').forEach((btn) => btn.addEventListener('click', () => {
      if (btn.dataset.housingCmd === 'apply_welfare') onApply('apply_welfare', { program: 'basic_aid' });
      else onApply(btn.dataset.housingCmd, {});
    }));
    el.querySelectorAll('[data-mort-down]').forEach((btn) => btn.addEventListener('click', () => {
      const payload = {
        city_id: Number(pqMeta.city_id || 0),
        target_city_def_id: pqMeta.city_def_id || '',
        property_class: pqMeta.property_class || 'residential',
        property_tier: pqMeta.property_tier || 'apartment_1br',
        purchase_price: Number(pqMeta.purchase_price_minor || 0),
        down_payment: Number(btn.dataset.mortDown || 0),
        rate_type: (pqRateSel && pqRateSel.value) || 'fixed',
        term_months: Number((pqTermSel && pqTermSel.value) || 360),
        use_mode: pqMeta.use_mode || 'primary',
      };
      onApply('take_mortgage', payload);
    }));
    el.querySelectorAll('[data-mort-cash]').forEach((btn) => btn.addEventListener('click', () => {
      onApply('take_mortgage', {
        city_id: Number(pqMeta.city_id || 0),
        target_city_def_id: pqMeta.city_def_id || '',
        property_class: pqMeta.property_class || 'residential',
        property_tier: pqMeta.property_tier || 'apartment_1br',
        purchase_price: Number(pqMeta.purchase_price_minor || 0),
        down_payment: Number(pqMeta.purchase_price_minor || 0),
        cash_purchase: true,
        use_mode: pqMeta.use_mode || 'primary',
      });
    }));
    el.querySelectorAll('[data-prop-act]').forEach((btn) => btn.addEventListener('click', async () => {
      const act = btn.dataset.propAct;
      const pid = Number(btn.dataset.propId);
      if (act === 'renovate_property') onApply(act, { property_id: pid, target_level: 1 });
      else if (act === 'toggle_property_rental') {
        const isPrimary = btn.dataset.propPrimary === '1';
        const managed = btn.dataset.propAgency === '1';
        onApply(act, {
          property_id: pid,
          is_primary: !isPrimary,
          use_mode: isPrimary ? 'rental' : 'primary',
          managed_by_agency: managed,
        });
      } else if (act === 'sell_property') {
        const ok = await confirmDialog({
          title: ru ? 'Продать недвижимость?' : 'Sell Property?',
          body: ru ? 'Объект будет продан по рыночной цене за вычетом остатка ипотеки и комиссии.' : 'This property will be sold at market value, settling any attached mortgage balance.',
          confirmLabel: ru ? 'Продать' : 'Sell Property',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply(act, { property_id: pid });
      } else {
        onApply(act, { property_id: pid });
      }
    }));
    el.querySelectorAll('[data-alt-dwelling]').forEach((btn) => btn.addEventListener('click', () => onApply('switch_alternative_dwelling', { mode: btn.dataset.altDwelling })));
    el.querySelectorAll('[data-reno-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('renovate_property_room', { property_id: Number(btn.dataset.renoProp), room_kind: btn.dataset.renoRoom })));
    el.querySelectorAll('[data-decor-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('set_property_decor', { property_id: Number(btn.dataset.decorProp), decor_style: btn.dataset.decorStyle })));
    el.querySelectorAll('[data-est-hs-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('establish_homestead', { property_id: Number(btn.dataset.estHsProp), kind: btn.dataset.estHsKind })));
    el.querySelectorAll('[data-tend-homestead]').forEach((btn) => btn.addEventListener('click', () => onApply('tend_homestead', {})));
  }
}

export function renderMoneyGroup(sub, pf, markets, views, onSelectTrade, onApply, onOpenActions, extraHandlers = {}) {
  const ru = state.lang === 'ru';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  document.querySelectorAll('[data-money-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.moneySub === sub);
  });
  const mkWrap = $('money-markets-wrap');
  const plSub = $('money-planners-sub');
  const el = $('money-content');
  if (mkWrap) mkWrap.classList.toggle('hidden', sub !== 'markets');
  if (plSub) plSub.classList.toggle('hidden', sub !== 'planners');
  if (el) el.classList.toggle('hidden', sub === 'markets');

  if (sub === 'markets') {
    renderFullMarkets(pf, markets, views.markets_ext, onSelectTrade, onApply);
    return;
  }
  if (!el) return;
  if (sub === 'cashflow') {
    renderCashflowAndTaxView(el, views.cashflow, views.tax, onApply);
    return;
  }
  if (sub === 'balance') {
    renderBalanceAndLoansView(el, views.balance, views.loans, onApply, onOpenActions);
    return;
  }
  if (sub === 'businesses') {
    const items = (views.businesses && views.businesses.items) || [];
    if (!items.length) {
      el.innerHTML = `
        <div class="discover-card">
          <div class="discover-card-copy">
            <strong class="card-title">${icon('briefcase', 'ico')} ${esc(ru ? 'Собственный бизнес и заведения' : 'Businesses & Ventures')}</strong>
            <div class="muted small-note">${esc(ru
              ? 'Основывайте компании, рестораны, магазины или технологические стартапы, нанимайте сотрудников и расширяйте сеть точек.'
              : 'Found companies, hospitality venues, retail stores, or tech startups, hire staff, and expand across locations.')}</div>
          </div>
          ${age >= 18
            ? `<button class="cmd-btn cmd-primary" data-biz-start="1" type="button">${esc(ru ? 'Основать бизнес' : 'Found New Business')}</button>`
            : `<span class="pill">${icon('lock', 'ico-xs')} 18+</span>`}
        </div>`;
      el.querySelectorAll('[data-biz-start]').forEach((btn) => btn.addEventListener('click', () => {
        if (extraHandlers && typeof extraHandlers.onOpenBusinessLaunch === 'function') {
          extraHandlers.onOpenBusinessLaunch();
          return;
        }
        const cityId = Number((state.bundle && state.bundle.overview && state.bundle.overview.city_id) || 1);
        if (onApply) onApply('start_business', { name: ru ? 'Новое предприятие' : 'New Venture', city_id: cityId, sector_id: 'tech', seed_capital: 2500000 });
      }));
      return;
    }
    const hospCards = items.filter((b) => b.is_hospitality || b.can_expand_venue).map((b) => {
      const originOpts = ['LOCAL', 'USA', 'JPN', 'KOR', 'ITA', 'MEX', 'FRA', 'IND', 'CHN', 'TUR', 'THA', 'GEO', 'DEU', 'BRA']
        .map((iso) => `<option value="${iso}"${(b.origin_cuisine_iso3 || 'LOCAL') === iso ? ' selected' : ''}>${iso}</option>`).join('');
      return `
      <div class="card divider-top" id="hospitality-ops-panel">
        <div class="kv-row">
          <div class="section-title">${esc(b.name)} · ${esc(b.archetype_text || humanizeEnum(b.archetype))}</div>
          <span class="pill">${b.venue_count || 1} ${esc(ru ? 'точ.' : 'venues')}${b.is_hospitality ? ` · ${esc(ru ? 'Гигиена' : 'Hygiene')} ${Math.round(b.hygiene_score || 0)} · ${b.star_rating || 0} ${icon('star-filled', 'ico-xs')}` : ''}</span>
        </div>
        ${b.is_hospitality ? `<div class="form-row">
          <label class="field-label" for="hosp-cuisine-${esc(b.entity_id)}">${esc(ru ? 'Кухня' : 'Origin Cuisine')}</label>
          <select id="hosp-cuisine-${esc(b.entity_id)}" class="select-input">${originOpts}</select>
          <span class="muted small-note">${esc(b.menu_tier_text || humanizeEnum(b.menu_tier || ''))} · ${esc(ru ? 'Репутация' : 'Rep')} ${Math.round(b.reputation_score || 0)}</span>
        </div>
        <div class="action-row">
          ${['casual', 'bistro', 'fine_dining'].map((tier) => `<button class="cmd-btn${b.menu_tier === tier ? ' cmd-primary' : ''}" data-hosp-biz="${esc(b.entity_id)}" data-hosp-menu="${tier}" type="button">${esc(humanizeEnum(tier))}</button>`).join('')}
          ${['minimal', 'standard', 'strict'].map((hyg) => `<button class="cmd-btn${b.hygiene_budget_tier === hyg ? ' cmd-primary' : ''}" data-hosp-biz="${esc(b.entity_id)}" data-hosp-hyg="${hyg}" type="button">${esc(ru ? 'Гигиена' : 'Hygiene')}: ${esc(humanizeEnum(hyg))}</button>`).join('')}
        </div>` : ''}
        ${b.can_expand_venue ? `<div class="action-row"><button class="cmd-btn cmd-primary" data-expand-venue="${esc(b.entity_id)}" type="button">${esc(ru ? 'Открыть новую точку' : 'Expand Venue Location')} · ${esc(formatMoney(b.expand_venue_cost))}</button></div>` : ''}
      </div>`;
    }).join('');
    el.innerHTML = `
      <div class="action-row">
        <button class="cmd-btn cmd-primary" data-biz-start="1" type="button">${esc(ru ? 'Основать бизнес' : 'Found New Business')}</button>
      </div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Компания' : 'Business')}</th><th>${esc(ru ? 'Тип' : 'Type')}</th><th class="num">${esc(ru ? 'Штат' : 'Staff')}</th><th class="num">${esc(ru ? 'Точки' : 'Venues')}</th><th class="num">${esc(ru ? 'Выручка/м' : 'Rev/mo')}</th><th class="num">EBITDA</th><th class="num">${esc(ru ? 'Доля' : 'Equity')}</th><th>${esc(ru ? 'Управление' : 'Lifecycle')}</th></tr></thead><tbody>${items.map((b) => `
        <tr>
          <td class="bold">${esc(b.name)}</td>
          <td>${esc(b.archetype_text || humanizeEnum(b.archetype))}${b.is_casino ? ` <span class="pill ${b.casino_suspended ? 'neg' : ''}">${Math.round(b.casino_compliance || 0)}/100</span>` : ''}</td>
          <td class="num">${b.headcount || 0}</td>
          <td class="num">${b.venue_count || 1}${b.is_hospitality && b.star_rating ? ` · ${b.star_rating} ${icon('star-filled', 'ico-xs')}` : ''}</td>
          <td class="num">${esc(formatMoney(b.revenue))}</td>
          <td class="num">${esc(formatMoney(b.trailing_ebitda))}</td>
          <td class="num pos">${esc(formatMoney(b.owner_equity))}</td>
          <td>
            <div class="action-row">
              <button class="cmd-btn" data-biz-cmd="set_business_levers" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Рычаги и штат' : 'Levers & Staff')}</button>
              <button class="cmd-btn" data-biz-cmd="inject_business_capital" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Капитал' : 'Inject Capital')}</button>
              <button class="cmd-btn" data-biz-cmd="take_business_debt" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Кредит' : 'Debt')}</button>
              <button class="cmd-btn" data-biz-cmd="raise_funding_round" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Раунд' : 'Raise Round')}</button>
              <button class="cmd-btn" data-biz-cmd="take_company_public" data-biz-id="${esc(b.entity_id)}" type="button">IPO</button>
              <button class="cmd-btn cmd-danger" data-biz-cmd="exit_business" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Exit')}</button>
            </div>
          </td>
        </tr>`).join('')}</tbody></table></div>${hospCards}`;
    el.querySelectorAll('[data-biz-start]').forEach((btn) => btn.addEventListener('click', () => {
      if (extraHandlers && typeof extraHandlers.onOpenBusinessLaunch === 'function') {
        extraHandlers.onOpenBusinessLaunch();
        return;
      }
      const cityId = Number((state.bundle && state.bundle.overview && state.bundle.overview.city_id) || 1);
      if (onApply) onApply('start_business', { name: ru ? 'Новое предприятие' : 'New Venture', city_id: cityId, sector_id: 'tech', seed_capital: 2500000 });
    }));
    if (onApply) {
      el.querySelectorAll('[data-biz-cmd]').forEach((btn) => btn.addEventListener('click', async () => {
        const cmd = btn.dataset.bizCmd;
        const bid = Number(btn.dataset.bizId);
        const biz = items.find((x) => Number(x.entity_id) === bid) || null;
        if (cmd === 'set_business_levers' || cmd === 'inject_business_capital') {
          if (extraHandlers && typeof extraHandlers.onOpenBusinessLevers === 'function' && biz) {
            extraHandlers.onOpenBusinessLevers(biz, cmd === 'inject_business_capital');
            return;
          }
          if (cmd === 'inject_business_capital') {
            onApply('inject_business_capital', { business_id: bid, amount: 1000000 });
            return;
          }
          onApply('set_business_levers', {
            business_id: bid,
            headcount: Number((biz && biz.headcount) || 1) + 1,
            pricing_lever: Number((biz && biz.pricing_lever) ?? 0),
            marketing_lever: Number((biz && biz.marketing_lever) ?? 0.1),
            reinvest_lever: Number((biz && biz.reinvest_lever) ?? 0.2),
            has_gm: Boolean(biz && biz.has_gm),
          });
        } else if (cmd === 'take_business_debt') {
          onApply(cmd, { business_id: bid, amount: 5000000 });
        } else if (cmd === 'raise_funding_round') {
          onApply(cmd, { business_id: bid, secondary_pct: 0 });
        } else if (cmd === 'take_company_public') {
          onApply(cmd, { business_id: bid, secondary_sell_pct: 10 });
        } else if (cmd === 'exit_business') {
          const ok = await confirmDialog({
            title: ru ? 'Продать или закрыть бизнес?' : 'Exit Business?',
            body: ru ? 'Компания будет продана или ликвидирована, а ваша доля переведена в ликвидные средства.' : 'This venture will be exited and your owner equity settled to cash.',
            confirmLabel: ru ? 'Продать бизнес' : 'Exit Business',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (ok) onApply(cmd, { business_id: bid });
        }
      }));
      el.querySelectorAll('[data-hosp-biz]').forEach((btn) => btn.addEventListener('click', () => {
        const bid = btn.dataset.hospBiz;
        const cuiEl = document.getElementById(`hosp-cuisine-${bid}`);
        const payload = { business_id: Number(bid) };
        if (btn.dataset.hospMenu) payload.menu_tier = btn.dataset.hospMenu;
        if (btn.dataset.hospHyg) payload.hygiene_budget_tier = btn.dataset.hospHyg;
        if (cuiEl && cuiEl.value) payload.origin_cuisine_iso3 = cuiEl.value;
        onApply('set_restaurant_ops', payload);
      }));
      el.querySelectorAll('[data-expand-venue]').forEach((btn) => btn.addEventListener('click', () => {
        onApply('expand_venue_location', { business_id: Number(btn.dataset.expandVenue) });
      }));
    }
    return;
  }
  if (sub === 'fo' || sub === 'ledger') {
    el.id = 'capital-content';
    renderCapitalPanel(sub, views[sub], onApply);
    el.id = 'money-content';
    return;
  }
  if (sub === 'planners') {
    const pSub = state.plannerSub || 'visa';
    document.querySelectorAll('[data-planner-sub]').forEach((b) => b.classList.toggle('active', b.dataset.plannerSub === pSub));
    const data = views[`planner_${pSub}`];
    if (!data) { el.innerHTML = renderSkeleton('kpi-table'); return; }
    const items = data.items || [];
    if (pSub === 'visa') {
      el.innerHTML = `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>ISO3</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Правовая среда' : 'Legal Safety')}</th><th class="num">${esc(ru ? 'Раб. виза' : 'Work %')}</th><th class="num">${esc(ru ? 'НДФЛ' : 'PIT %')}</th><th class="num">${esc(ru ? 'Сбор' : 'Upfront')}</th></tr></thead><tbody>${items.slice(0, 40).map((r) => {
        const safety = [r.same_sex_union_label || r.same_sex_union_tier, r.gender_lgr_label || r.gender_lgr_tier].filter(Boolean).join(' · ') || (ru ? 'Стандарт' : 'Standard');
        return `<tr><td class="bold">${esc(r.iso3)}</td><td>${esc(r.country)}</td><td>${esc(r.visa_status)}</td><td><span class="pill">${esc(safety)}</span></td><td class="num">${r.work_odds || 0}%</td><td class="num">${Number(r.income_tax || 0).toFixed(1)}%</td><td class="num">${esc(r.upfront || '—')}</td></tr>`;
      }).join('')}</tbody></table></div>`;
    } else if (pSub === 'city') {
      el.innerHTML = `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Город' : 'City')}</th><th class="num">${esc(ru ? 'Доход/мес.' : 'Gross/mo')}</th><th class="num">${esc(ru ? 'Жизнь/мес.' : 'COL/mo')}</th><th class="num">${esc(ru ? 'Остаток' : 'Surplus')}</th><th class="num">${esc(ru ? 'Налог' : 'Eff. Tax')}</th><th>${esc(ru ? 'Виза' : 'Visa')}</th></tr></thead><tbody>${items.map((c) => `
        <tr><td><span class="bold">${esc(c.city_name)}</span><span class="meta-inline">${esc(c.country_iso3)}</span></td><td class="num">${esc(formatMoney(c.gross_income))}</td><td class="num">${esc(formatMoney(c.living_cost))}</td><td class="num pos">${esc(formatMoney(c.net_surplus))}</td><td class="num">${Number(c.eff_tax_pct || 0).toFixed(1)}%</td><td>${esc(c.visa_status || '—')}</td></tr>`).join('')}</tbody></table></div>`;
    } else {
      const meta = data.meta || {};
      el.innerHTML = `
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Прогресс к FI' : 'FI Progress')}</div><div class="kpi-val pos">${meta.fi_progress_pct || 0}%</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Цель FI' : 'FI Target')}</div><div class="kpi-val accent">${esc(formatMoney(meta.fi_number))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Лет до FI' : 'Years to FI')}</div><div class="kpi-val">${meta.years_to_fi ?? '--'}</div></div>
        </div>
        ${renderFIREPlannerEnhanced(meta, items)}`;
    }
  }
}

export function renderWorldGroup(sub, countries, views, onApply, onSelectMapISO, onOpenActions) {
  const el = $('world-content');
  if (!el) return;
  const ru = state.lang === 'ru';
  document.querySelectorAll('[data-world-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.worldSub === sub);
  });
  if (sub === 'map') {
    const ov = state.mapOverlay || 'gdp';
    const list = countries || [];
    if (!list.length) {
      el.innerHTML = renderSkeleton('map');
      return;
    }
    const migMeta = (views.migration_arcs && views.migration_arcs.meta) || {};
    const defaultISO = state.mapSelectedIso || migMeta.current_iso3 || migMeta.birth_iso3 || (list[0] && list[0].iso3) || '';
    const sel = list.find((c) => c.iso3 === defaultISO) || list[0] || null;
    const impactTxt = t(`map.impact_${ov}`, '');
    el.innerHTML = `
      <div class="sub-nav-inline">
        <button class="filter-pill ${ov === 'gdp' ? 'active' : ''}" data-map-ov="gdp" type="button">${esc(t('map.ov_gdp'))}</button>
        <button class="filter-pill ${ov === 'inflation' ? 'active' : ''}" data-map-ov="inflation" type="button">${esc(t('map.ov_inflation'))}</button>
        <button class="filter-pill ${ov === 'stability' ? 'active' : ''}" data-map-ov="stability" type="button">${esc(t('map.ov_stability'))}</button>
        <button class="filter-pill ${ov === 'rate' ? 'active' : ''}" data-map-ov="rate" type="button">${esc(t('map.ov_rate'))}</button>
      </div>
      ${impactTxt ? `<div class="map-impact-banner">${esc(impactTxt)}</div>` : ''}
      <div class="world-atlas-grid">
        <div class="card world-atlas-map-card">
          ${buildWorldMapSVG(list, ov, sel ? sel.iso3 : '', views.migration_arcs)}
        </div>
        ${sel ? `
          <div class="card world-atlas-inspector">
            <div class="section-header-row">
              <strong class="card-title">${esc(sel.name)}</strong>
              <span class="badge ${sel.active ? 'pos' : ''}">${esc(sel.active ? (ru ? 'Живая симуляция' : 'Live Sim') : (ru ? 'Каталог 186' : 'World Catalog'))}</span>
            </div>
            <div class="muted small-note">${esc(sel.iso3)} · ${esc(String(sel.currency || '').toUpperCase())}${sel.cities_count ? ` · ${sel.cities_count} ${esc(ru ? 'гор.' : 'cities')}` : ''}</div>
            <div class="inspector-metrics">
              <div class="kv-row"><span class="muted">${esc(t('map.ov_gdp'))}</span><span class="num bold ${sel.gdp_growth >= 0 ? 'pos' : 'neg'}">${(sel.gdp_growth * 100).toFixed(1)}%</span></div>
              <div class="kv-row"><span class="muted">${esc(t('map.ov_inflation'))}</span><span class="num bold">${(sel.inflation * 100).toFixed(1)}%</span></div>
              <div class="kv-row"><span class="muted">${esc(t('map.ov_rate'))}</span><span class="num bold">${(sel.policy_rate * 100).toFixed(1)}%</span></div>
              <div class="kv-row"><span class="muted">${esc(ru ? 'Безработица' : 'Unemployment')}</span><span class="num bold">${(sel.unemployment * 100).toFixed(1)}%</span></div>
              <div class="kv-row"><span class="muted">${esc(t('map.ov_stability'))}</span><span class="num bold accent">${Math.round(sel.stability || 0)}/100</span></div>
            </div>
            <div class="form-stack divider-top">
              <button class="cmd-btn" data-inspect-mob="${esc(sel.iso3)}" type="button">${esc(t('map.check_visa'))}</button>
              <button class="cmd-btn cmd-primary" data-relocate-iso="${esc(sel.iso3)}" type="button">${esc(t('map.relocate'))}</button>
            </div>
          </div>` : ''}
      </div>`;
    el.querySelectorAll('[data-map-ov]').forEach((btn) => {
      btn.addEventListener('click', () => { state.mapOverlay = btn.dataset.mapOv; renderWorldGroup(sub, countries, views, onApply, onSelectMapISO, onOpenActions); });
    });
    bindWorldMapInteractions(el, list, ov, (iso) => {
      state.mapSelectedIso = iso;
      renderWorldGroup(sub, countries, views, onApply, onSelectMapISO, onOpenActions);
    });
    el.querySelectorAll('[data-inspect-mob]').forEach((btn) => {
      btn.addEventListener('click', () => onSelectMapISO && onSelectMapISO(btn.dataset.inspectMob));
    });
    el.querySelectorAll('[data-relocate-iso]').forEach((btn) => {
      btn.addEventListener('click', () => {
        // Open Visas & Travel / Relocate Cities panel for the selected country (replaces broken 'relocate_city'!)
        if (onSelectMapISO) onSelectMapISO(btn.dataset.relocateIso);
        else if (onOpenActions) onOpenActions('relocate');
      });
    });
    return;
  }
  if (sub === 'macro') {
    const q = (state.macroSearch || '').trim().toLowerCase();
    const list = (countries || []).filter((c) => !q || String(c.name || '').toLowerCase().includes(q) || String(c.iso3 || '').toLowerCase().includes(q) || String(c.region || '').toLowerCase().includes(q));
    const rows = list.map((c) => `
      <tr data-pick-country="${esc(c.iso3)}" class="u-pointer">
        <td class="bold">${esc(c.iso3)}</td>
        <td>${esc(c.name)} ${c.active ? `<span class="badge pos">${esc(ru ? 'Живая' : 'Live')}</span>` : ''}</td>
        <td>${esc(String(c.currency || '').toUpperCase())}</td>
        <td class="num ${c.gdp_growth >= 0 ? 'pos' : 'neg'}">${(c.gdp_growth * 100).toFixed(1)}%</td>
        <td class="num">${(c.inflation * 100).toFixed(1)}%</td>
        <td class="num">${(c.policy_rate * 100).toFixed(1)}%</td>
        <td class="num">${(c.unemployment * 100).toFixed(1)}%</td>
        <td class="num">${Math.round(c.stability || 0)}</td>
      </tr>`).join('');
    el.innerHTML = `
      <div class="sub-nav-inline u-flex-between">
        <input id="macro-country-search" class="text-input u-mw-340" type="search" value="${esc(state.macroSearch || '')}" placeholder="${esc(ru ? 'Поиск среди 186 стран по названию, ISO3 или региону…' : 'Search 186 countries by name, ISO3, or region…')}" />
        <span class="muted small-note">${list.length} / ${(countries || []).length} ${esc(ru ? 'стран' : 'countries')}</span>
      </div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>ISO3</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Вал.' : 'Ccy')}</th><th class="num">${esc(ru ? 'ВВП' : 'GDP')}</th><th class="num">${esc(ru ? 'ИПЦ' : 'CPI')}</th><th class="num">${esc(ru ? 'Ставка' : 'Rate')}</th><th class="num">${esc(ru ? 'Безраб.' : 'Unemp')}</th><th class="num">${esc(ru ? 'Стаб.' : 'Stability')}</th></tr></thead><tbody>${rows}</tbody></table></div>`;
    const inp = el.querySelector('#macro-country-search');
    if (inp) {
      inp.addEventListener('input', () => {
        state.macroSearch = inp.value;
        renderWorldGroup(sub, countries, views, onApply, onSelectMapISO, onOpenActions);
        const again = el.querySelector('#macro-country-search');
        if (again) { again.focus(); again.setSelectionRange(again.value.length, again.value.length); }
      });
    }
    el.querySelectorAll('[data-pick-country]').forEach((tr) => {
      tr.addEventListener('click', () => {
        state.mapSelectedIso = tr.dataset.pickCountry;
        state.worldSub = 'map';
        renderWorldGroup('map', countries, views, onApply, onSelectMapISO, onOpenActions);
      });
    });
    return;
  }
  if (sub === 'mobility') {
    renderMobilityAndTravelView(el, views.mobility, views.travel, onApply, {
      lang: state.lang,
      globalCityQuery: state.globalCityQuery || '',
      globalCityResults: state.globalCityResults || [],
      onSearchGlobalCities: views.onSearchGlobalCities,
    });
    return;
  }
  if (sub === 'geo' || sub === 'remit') {
    el.id = 'capital-content';
    renderCapitalPanel(sub, views[sub], onApply);
    el.id = 'world-content';
  }
}

export function renderPeopleGroup(sub, contacts, views, onApply) {
  const el = $('people-content');
  const legSub = $('people-legacy-sub');
  if (!el) return;
  const ru = state.lang === 'ru';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const darkMode = !isLightTheme(state.theme);

  document.querySelectorAll('[data-people-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.peopleSub === sub);
  });
  if (legSub) legSub.classList.toggle('hidden', sub !== 'legacy');

  if (sub === 'social') {
    renderRelationshipsDatingView(el, views.social_hub, contacts, onApply, {
      lang: state.lang,
      ageYears: age,
    });
    return;
  }
  if (sub === 'kinship') {
    renderKinshipFamilyView(el, views.family_tree, contacts, views.parenting, views.elder_care, views.family_plan, onApply, {
      lang: state.lang,
      ageYears: age,
    });
    return;
  }
  if (sub === 'secrets' || sub === 'crime' || sub === 'civic' || sub === 'items') {
    el.id = 'power-content';
    renderPowerPanel(sub, views[sub], onApply, { garage: views.garage, gambling: views.gambling });
    el.id = 'people-content';
    return;
  }
  if (sub === 'legacy') {
    const lSub = state.legacySub || 'estate';
    document.querySelectorAll('[data-legacy-sub]').forEach((b) => b.classList.toggle('active', b.dataset.legacySub === lSub));
    if (lSub === 'estate') {
      const est = views.estate;
      if (!est) { el.innerHTML = renderSkeleton('kpi-table'); return; }
      const m = (est && est.meta) || {};
      const heirs = (est && est.items) || [];
      const curWill = m.will_preset || 'equal_family';
      el.innerHTML = `
        <div class="kpi-strip kpi-strip-4">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Режим наследования' : 'Heirship Regime')}</div><div class="kpi-val">${esc(m.heirship_label || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Завещание' : 'Will Preset')}</div><div class="kpi-val accent">${esc(m.will_preset_label || humanizeEnum(m.will_preset))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пошлина' : 'Probate Fee')}</div><div class="kpi-val warn">${m.probate_pct || 0}%</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Налог на наследство' : 'Est. Estate Tax')}</div><div class="kpi-val neg">${esc(formatMoney(m.est_estate_tax))}</div></div>
        </div>
        <div class="card">
          <div class="section-title">${esc(ru ? 'Главный наследник, завещание и страхование жизни' : 'Primary Heir, Will & Term Life Coverage')}</div>
          <div class="kv-row"><span>${esc(ru ? 'Главный наследник' : 'Primary Heir')}</span><span class="bold">${esc(m.primary_heir_name || (ru ? 'По закону' : 'Auto / Statutory'))}</span></div>
          <div class="kv-row"><span>${esc(ru ? 'Срочное страхование жизни' : 'Term Life Insurance')}</span><span class="${m.term_life_active ? 'pos bold' : 'muted'}">${m.term_life_active ? `${esc(formatMoney(m.term_life_face))} · ${esc(formatMoney(m.term_life_monthly))}/${esc(ru ? 'мес.' : 'mo')}` : esc(ru ? 'Не оформлено' : 'Not Active')}</span></div>
          ${age >= 18 ? `<div class="form-row divider-top">
            <select id="est-will-preset" class="select-input" aria-label="${esc(ru ? 'Завещание' : 'Will Preset')}">
              <option value="equal_family" ${curWill === 'equal_family' ? 'selected' : ''}>${esc(ru ? 'Поровну семье' : 'Equal Family Split')}</option>
              <option value="primary_heir" ${curWill === 'primary_heir' ? 'selected' : ''}>${esc(ru ? 'Главному наследнику' : 'Primary Heir')}</option>
              <option value="charity_legacy" ${curWill === 'charity_legacy' ? 'selected' : ''}>${esc(ru ? 'Благотворительное наследие' : 'Charity Legacy')}</option>
              <option value="intestate" ${curWill === 'intestate' ? 'selected' : ''}>${esc(ru ? 'По закону (без завещания)' : 'Statutory / Intestate')}</option>
            </select>
            <button class="cmd-btn" data-est-cmd="set_will" type="button">${esc(ru ? 'Сохранить завещание' : 'Save Will')}</button>
            ${m.can_enroll_term_life ? `<button class="cmd-btn cmd-primary" data-est-cmd="manage_term_life" data-tl-tier="5x" type="button">${esc(ru ? 'Страхование жизни · 5x' : 'Enroll Term Life · 5x')}</button>` : ''}
            ${m.term_life_active ? `<button class="cmd-btn" data-est-cmd="cancel_term_life" type="button">${esc(ru ? 'Отменить полис' : 'Cancel Policy')}</button>` : ''}
          </div>
          <div class="action-row divider-top" id="estate-philanthropy-trusts">
            ${heirs.length ? `<button class="cmd-btn" data-est-cmd="create_child_trust" data-trust-child="${esc(String(heirs[0].entity_id || heirs[0].person_id || 0))}" type="button">${esc(ru ? 'Траст ребёнку $10K' : 'Create Child Trust $10K')}</button>` : ''}
            <button class="cmd-btn" data-est-cmd="donate_charity" type="button">${esc(ru ? 'Пожертвовать $5K' : 'Donate Charity $5K')}</button>
            <button class="cmd-btn" data-est-cmd="create_foundation" type="button">${esc(ru ? 'Частный фонд $250K' : 'Create Foundation $250K')}</button>
          </div>` : `<div class="muted small-note divider-top">${esc(ru ? 'Завещание и страхование жизни доступны с 18 лет.' : 'Wills and term life insurance unlock at age 18.')}</div>`}
          ${heirs.length ? `<div class="divider-top"><div class="kpi-lbl">${esc(ru ? 'Возможные наследники' : 'Eligible Heirs')}</div>${heirs.map((h) => `<div class="kv-row"><span>${esc(h.name)}<span class="meta-inline">${esc(h.relation)}</span></span><span class="muted">${esc(formatAge(h.age_years, state.lang))}</span></div>`).join('')}</div>` : ''}
        </div>`;
      el.querySelectorAll('[data-est-cmd]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (!onApply) return;
          const cmd = btn.dataset.estCmd;
          if (cmd === 'set_will') {
            const preset = (el.querySelector('#est-will-preset') && el.querySelector('#est-will-preset').value) || 'equal_family';
            onApply('set_will', { preset });
          } else if (cmd === 'manage_term_life') {
            onApply('manage_term_life', { action: 'enroll', tier: btn.dataset.tlTier || '5x' });
          } else if (cmd === 'cancel_term_life') {
            onApply('manage_term_life', { action: 'cancel' });
          } else if (cmd === 'create_child_trust') {
            onApply('create_child_trust', { child_id: Number(btn.dataset.trustChild || 0), amount: 1000000, unlock_age: 21 });
          } else if (cmd === 'donate_charity') {
            onApply('donate_charity', { amount: 500000, cause: 'education' });
          } else if (cmd === 'create_foundation') {
            onApply('create_foundation', { amount: 25000000, focus: 'education' });
          }
        });
      });
      return;
    }
    const data = views[`legacy_${lSub}`];
    if (!data) { el.innerHTML = renderSkeleton('kpi-table'); return; }
    if (lSub === 'hof') {
      const hofSum = views.hof_summary || {};
      const hofMeta = hofSum.meta || {};
      const hofRows = Array.isArray(hofSum.items) && hofSum.items.length ? hofSum.items : (Array.isArray(data) ? data : []);
      const tw = views.trophy_wall || {};
      const twMeta = tw.meta || {};
      const twItems = tw.items || [];
      const rows = hofRows.map((r) => `
        <tr><td class="bold">${esc(r.full_name || r.full_name_en)}</td><td>${esc(r.birth_country_iso3)}→${esc(r.final_country_iso3)}</td><td class="num">${esc(formatAge(r.age_years, state.lang))}</td><td class="num pos">${esc(formatMoney(r.peak_net_worth))}</td><td class="num">${r.children_count || 0}</td><td class="num">${r.countries_lived || 0}</td></tr>`).join('');
      const trophyHTML = twItems.length ? `
        <div class="card divider-top">
          <div class="section-header-row"><strong class="card-title">${esc(ru ? 'Зал достижений всех жизней' : 'Cross-Life Trophy Wall')}</strong><span class="pill pill-accent">${twMeta.unlocked_count || 0} / ${twMeta.total_count || twItems.length}</span></div>
          <div class="trophy-grid">${twItems.map((tr) => `<div class="trophy-card ${tr.unlocked ? 'unlocked' : ''}"><div class="bold">${icon(tr.unlocked ? 'star-filled' : 'star', 'ico-xs')} ${esc(tr.title)}</div><div class="muted small-note">${esc(tr.description)}</div><div class="small-note accent">${esc(tr.progress)}</div></div>`).join('')}</div>
        </div>` : '';
      const opts = hofRows.map((r) => `<option value="${esc(r.id)}">${esc(r.full_name || r.full_name_en)} · ${esc(formatAge(r.age_years, state.lang))}</option>`).join('');
      const cmp = views.hof_compare && views.hof_compare.meta && views.hof_compare.meta.found ? views.hof_compare.meta : null;
      const cmpHTML = hofRows.length >= 2 ? `
        <div class="card divider-top">
          <div class="section-title">${esc(ru ? 'Сравнить две жизни' : 'Compare Two Lives')}</div>
          <div class="form-row">
            <select id="hof-cmp-a" class="text-input">${opts}</select>
            <select id="hof-cmp-b" class="text-input">${opts}</select>
            <button id="btn-hof-compare" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сравнить' : 'Compare')}</button>
          </div>
          ${cmp ? `<div class="kv-row"><span>${esc(ru ? 'Разница возраста' : 'Age Δ')}</span><span class="num bold">${cmp.age_delta >= 0 ? '+' : ''}${cmp.age_delta}${ru ? ' г.' : 'y'}</span></div><div class="kv-row"><span>${esc(ru ? 'Пик капитала Δ' : 'Peak NW Δ')}</span><span class="num bold">${esc(formatMoney(cmp.peak_nw_delta))}</span></div><div class="kv-row"><span>${esc(ru ? 'Дети Δ' : 'Children Δ')}</span><span class="num">${cmp.children_delta >= 0 ? '+' : ''}${cmp.children_delta}</span></div>` : ''}
        </div>` : '';
      const grain = views.my_grain || null;
      const grainHTML = grain && grain.total_lives > 0 ? `
        <div class="card divider-top" id="my-grain-card">
          <div class="section-header-row">
            <strong class="card-title">${esc(ru ? 'Мой почерк — кросс-жизненный профиль' : 'My Grain — Cross-Life Behavioral Signature')}</strong>
            <span class="pill pill-accent">${esc(grain.consistency_band || '')} · RMS ${Number(grain.dispersion_rms || 0).toFixed(1)}</span>
          </div>
          <div class="typology-layout">
            <div class="emblem-box">
              ${buildTypologyEmblemSVG(grain.centroid_axes, null, darkMode)}
              <div class="small-note bold typo-code-badge u-center" title="${esc(explainTypologyCode(grain.centroid_archetype, state.lang))}">${esc(grain.centroid_archetype)} · ${esc(grain.centroid_name)}</div>
            </div>
            <div class="typology-axes-col">
              <div class="small-note">${esc(grain.centroid_desc || '')}</div>
              <div class="kv-row"><span>${esc(ru ? 'Доминирующий вектор' : 'Signature Pull')}</span><span class="pill pos">${esc(grain.signature_axis_name || '')}: ${esc(grain.signature_pole_label || '')} · ${esc(grain.signature_pole_key || '')}</span></div>
              ${buildMyGrainSparklineSVG(grain.sparkline, state.lang)}
            </div>
          </div>
        </div>` : '';
      const villagePlots = (grain && Array.isArray(grain.village_plots) && grain.village_plots.length) ? grain.village_plots : hofRows;
      const villagePage = Number(state.villagePage || 0);
      const villageTotal = Number((grain && grain.total_lives) || villagePlots.length);
      const villageHTML = `
        <div class="card divider-top" id="village-diorama-card">
          ${buildVillageDioramaSVG(villagePlots, { page: villagePage, pageSize: 36, totalCount: villageTotal, darkMode, lang: state.lang })}
          <div class="action-row divider-top">
            <button id="btn-village-prev" class="cmd-btn" type="button" ${villagePage <= 0 ? 'disabled' : ''}>${icon('chevron-left', 'ico-xs')} ${esc(ru ? 'Пред. квартал' : 'Prev District')}</button>
            <button id="btn-village-next" class="cmd-btn" type="button" ${(villagePage + 1) * 36 >= villageTotal ? 'disabled' : ''}>${esc(ru ? 'След. квартал' : 'Next District')} ${icon('chevron-right', 'ico-xs')}</button>
          </div>
          <div id="village-plot-inspector" class="sub-card divider-top hidden"></div>
        </div>`;
      el.innerHTML = `
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Архивных жизней' : 'Archived Lives')}</div><div class="kpi-val">${hofMeta.total_lives || hofRows.length}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Средний возраст' : 'Avg Age')}</div><div class="kpi-val">${esc(formatAge(hofMeta.average_age || 0, state.lang))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Макс. поколение' : 'Max Gen')}</div><div class="kpi-val accent">${hofMeta.max_dynasty_gen || 1}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Стран рождения' : 'Birth Countries')}</div><div class="kpi-val">${hofMeta.unique_birth_countries || 0}</div></div>
        </div>
        ${grainHTML}
        ${villageHTML}
        <div class="data-table-wrap divider-top"><table class="data-table"><thead><tr><th>${esc(ru ? 'Персонаж' : 'Character')}</th><th>${esc(ru ? 'Путь' : 'Path')}</th><th class="num">${esc(ru ? 'Возраст' : 'Age')}</th><th class="num">${esc(ru ? 'Пик капитала' : 'Peak NW')}</th><th class="num">${esc(ru ? 'Дети' : 'Kids')}</th><th class="num">${esc(ru ? 'Страны' : 'Countries')}</th></tr></thead><tbody>${rows || `<tr><td colspan="6" class="muted">${esc(ru ? 'В Зале славы пока нет завершённых жизней.' : 'No archived lives in Hall of Fame yet.')}</td></tr>`}</tbody></table></div>
        ${cmpHTML}
        ${trophyHTML}`;
      const vInsp = el.querySelector('#village-plot-inspector');
      el.querySelectorAll('[data-village-id]').forEach((node) => {
        const showPlot = () => {
          const p = villagePlots.find((x) => x.id === node.dataset.villageId);
          if (!p || !vInsp) return;
          vInsp.classList.remove('hidden');
          const pAxes = Array.isArray(p.axes) ? p.axes : [p.axis_horizon || 0, p.axis_venture || 0, p.axis_devotion || 0, p.axis_purpose || 0];
          const hl = Array.isArray(p.highlights) ? p.highlights : [];
          vInsp.innerHTML = `
            <div class="typology-layout">
              <div class="emblem-box u-mw-96">${buildTypologyEmblemSVG(pAxes, null, darkMode)}</div>
              <div class="typology-axes-col">
                <div class="kv-row"><strong>${esc(p.full_name || p.full_name_en)}</strong><span class="pill pill-accent typo-code-badge" title="${esc(explainTypologyCode(p.archetype_code || p.archetype_id, state.lang))}">${esc(p.archetype_code || p.archetype_id || '')} ${esc(p.archetype_name || '')}</span></div>
                <div class="muted small-note">${esc(p.birth_country_iso3)} → ${esc(p.final_country_iso3)} · ${p.birth_year || ''}–${p.end_year || ''} · ${esc(formatAge(p.age_years || 0, state.lang))} · ${esc(typeof p.peak_net_worth === 'string' ? p.peak_net_worth : formatMoney(p.peak_net_worth))}</div>
                ${hl.length ? `<div class="small-note divider-top">${hl.slice(0, 3).map((s) => `<div>• ${esc(s)}</div>`).join('')}</div>` : ''}
              </div>
            </div>`;
        };
        node.addEventListener('click', showPlot);
        node.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); showPlot(); } });
      });
    } else if (lSub === 'bucket') {
      const rows = (data.items || []).map((g) => `<tr><td class="bold">${esc(g.title)}</td><td>${esc(humanizeEnum(g.category))}</td><td>${g.completed ? `<span class="pill pos">${esc(ru ? 'Выполнено' : 'Done')}</span>` : g.selected ? `<span class="pill pill-accent">${esc(ru ? 'В работе' : 'Active')}</span>` : '<span class="muted">—</span>'}</td><td>${esc(g.progress || '')}</td><td>${!g.completed ? `<button class="cmd-btn" data-toggle-bucket="${esc(g.id)}" type="button">${g.selected ? esc(ru ? 'Снять' : 'Untrack') : esc(ru ? 'Взять цель' : 'Track')}</button>` : '—'}</td></tr>`).join('');
      el.innerHTML = `<div class="card"><div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Цель' : 'Goal')}</th><th>${esc(ru ? 'Категория' : 'Category')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Прогресс' : 'Progress')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${rows}</tbody></table></div></div>`;
      if (onApply) {
        el.querySelectorAll('[data-toggle-bucket]').forEach((btn) => btn.addEventListener('click', () => onApply('toggle_bucket_goal', { goal_id: btn.dataset.toggleBucket })));
      }
    } else {
      const meta = data.meta || {};
      const rows = (data.items || []).map((a) => `<tr><td class="bold">${esc(a.label)}</td><td>${esc(a.country)}</td><td class="num pos">${esc(formatMoney(a.balance))}</td><td class="num">${esc(a.ytd_text || '')}</td><td>${Number(a.withdraw_25_amount || 0) > 0 && age >= 18 ? `<button class="cmd-btn" data-ret-wd-iso="${esc(a.country)}" data-ret-wd-amt="${esc(String(a.withdraw_25_amount))}" type="button">${esc(ru ? 'Снять 25%' : 'Withdraw 25%')} · ${esc(a.withdraw_25_text || '')}</button>` : '—'}</td></tr>`).join('');
      const multiP = (views.multi_country_pensions && views.multi_country_pensions.items) || [];
      const multiRows = multiP.map((mp) => `<tr><td class="bold">${esc(mp.iso3)}</td><td class="num">${mp.months}/${mp.vest_months} ${esc(ru ? 'мес.' : 'm')}</td><td>${mp.totalized ? `<span class="pill pos">${esc(ru ? 'Суммировано' : 'Totalized')}</span>` : '—'}</td><td>${mp.vested ? `<span class="pill pos">${esc(ru ? 'Заслужена' : 'Vested')}</span>` : `<span class="muted">${esc(ru ? 'Накопление' : 'Accruing')}</span>`}</td><td class="num">${esc(mp.est_monthly_display || '—')}</td></tr>`).join('');
      el.innerHTML = `<div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Пенсионные счета и взносы' : 'Retirement Wrappers & Contributions')}</strong>
          <span class="muted small-note">${esc(ru ? 'Пенс. возраст' : 'Retire Age')}: ${meta.stat_retire_age || 65} · ${esc(ru ? 'Стаж' : 'Contrib')}: ${esc(formatMonths(meta.contrib_months || 0, state.lang))} · ${esc(ru ? 'Госпенсия' : 'State Pension')}: ${esc(formatMoney(meta.projected_pension))}</span>
        </div>
        ${meta.has_wrapper && age >= 18 ? `<div class="action-row">
          ${Number(meta.quick_10_amount || 0) > 0 ? `<button class="cmd-btn cmd-primary" data-ret-contrib="${esc(String(meta.quick_10_amount))}" type="button">${esc(ru ? 'Внести' : 'Contribute')} ${esc(meta.quick_10_text || '')}</button>` : ''}
          ${Number(meta.quick_max_amount || 0) > 0 ? `<button class="cmd-btn" data-ret-contrib="${esc(String(meta.quick_max_amount))}" type="button">${esc(ru ? 'Макс. взнос' : 'Contribute Max')} ${esc(meta.quick_max_text || '')}</button>` : ''}
          <span class="muted small-note">${esc(meta.wrapper_name || '')}${meta.remaining_cap_text ? ` · ${esc(ru ? 'Лимит' : 'Cap left')}: ${esc(meta.remaining_cap_text)}` : ''}</span>
        </div>` : ''}
        <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Пенсионный счёт' : 'Wrapper')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Баланс' : 'Balance')}</th><th class="num">YTD</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead><tbody>${rows || `<tr><td colspan="5" class="muted">${esc(ru ? 'Пенсионных счетов пока нет.' : 'No retirement wrappers active.')}</td></tr>`}</tbody></table></div>
      </div>
      <div class="card">
        <div class="section-title">${esc(ru ? 'Международный пенсионный стаж и суммирование' : 'Multi-Country Pension Contributions & Bilateral Totalization')}</div>
        <div class="data-table-wrap"><table class="data-table"><thead><tr><th>ISO3</th><th class="num">${esc(ru ? 'Месяцы' : 'Months')}</th><th>${esc(ru ? 'Договор' : 'Treaty')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th class="num">${esc(ru ? 'Оценка / мес.' : 'Est. / mo')}</th></tr></thead><tbody>${multiRows || `<tr><td colspan="5" class="muted">${esc(ru ? 'Пенсионный стаж ещё не накоплен.' : 'No sovereign pension credits accrued yet.')}</td></tr>`}</tbody></table></div>
      </div>`;
      if (onApply) {
        el.querySelectorAll('[data-ret-contrib]').forEach((btn) => btn.addEventListener('click', () => onApply('contribute_retirement', { amount: Number(btn.dataset.retContrib) })));
        el.querySelectorAll('[data-ret-wd-iso]').forEach((btn) => btn.addEventListener('click', () => onApply('withdraw_retirement', { country_iso3: btn.dataset.retWdIso, amount: Number(btn.dataset.retWdAmt) })));
      }
    }
  }
}

export function renderDeathModal(summary, reflection, onHeir, onNewLife, onEvolvedWorld) {
  if (typeof reflection === 'function') {
    onEvolvedWorld = onNewLife;
    onNewLife = onHeir;
    onHeir = reflection;
    reflection = null;
  }
  const body = $('death-summary-body');
  if (!body) return;
  const ru = state.lang === 'ru';
  const meta = (summary && summary.meta) || {};
  const ov = (state.bundle && state.bundle.overview) || {};
  const heirs = (summary && summary.items) || [];
  const cardSVG = buildShareableLifeCardSVG(summary, ov, state.lang);
  const heirBtns = heirs.filter((h) => h.eligible).map((h) =>
    `<button class="cmd-btn cmd-primary" data-heir-id="${esc(h.entity_id)}" type="button">${esc(ru ? 'Продолжить за' : 'Continue as')} ${esc(h.name)} · ${esc(h.relation)} · ${esc(formatAge(h.age_years, state.lang))}</button>`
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
  if (refItems.length > 0 || farewells.length > 0) {
    const refRows = refItems.map((m) => `<tr><td class="bold">${esc(m.label)}</td><td class="num">${esc(m.actor_value)}</td><td class="num">${esc(m.benchmark_text)}</td><td class="num accent">${esc(m.delta_text)}</td><td class="muted">${esc(m.source_note)}</td></tr>`).join('');
    const albumChips = refAlbum.slice(0, 8).map((a) => `<span class="pill${a.echoed ? ' pos' : ''}">${esc(a.title)} · ${esc(formatAge(a.age_years, state.lang))}${a.detail ? ' · ' + esc(a.detail) : ''}</span>`).join(' ');
    const peersHTML = cohortPeers.length
      ? `<div class="small-note divider-top"><strong>${esc(ru ? 'Сверстники по миру' : 'Global Cohort Peers')}:</strong> ${cohortPeers.map((p) => `${esc(p.name)} · ${esc(p.country_iso3)} — ${esc(p.summary_text || '')}`).join(' · ')}</div>`
      : '';
    const ngosHTML = ngos.length
      ? `<div class="muted small-note divider-top"><strong>${esc(ru ? 'Мир этой жизни · офлайн-справочник' : 'The World This Life Met · Offline Directory')}:</strong> ${ngos.map((n) => `${esc(n.name)} · ${esc(n.domain_hint)} — ${esc(n.focus_text || '')}`).join(' · ')}</div>`
      : '';
    const epilogueHTML = `
      <div class="divider-top">
        ${refMeta.custom_epitaph ? `<div class="small-note"><em>“${esc(refMeta.custom_epitaph)}”</em></div>` : ''}
        ${farewells.length ? `<div class="small-note"><strong>${esc(ru ? 'Прощальные слова' : 'Farewells')}:</strong> ${farewells.map((f) => esc(f)).join(' · ')}</div>` : ''}
        ${unachieved.length ? `<div class="small-note muted"><strong>${esc(ru ? 'Несбывшиеся мечты' : 'Unachieved Dreams')}:</strong> ${unachieved.map((u) => esc(u)).join(' · ')}</div>` : ''}
        ${estranged.length ? `<div class="small-note warn"><strong>${esc(ru ? 'Отчуждённые близкие' : 'Estranged Kin')}:</strong> ${estranged.map((k) => esc(k)).join(' · ')}</div>` : ''}
        ${trivia.length ? `<div class="kpi-strip divider-top">${trivia.map((q) => `<div class="kpi-box"><div class="kpi-lbl">${esc(q.label)}</div><div class="kpi-val">${esc(q.value)}</div></div>`).join('')}</div>` : ''}
        ${peersHTML}
        ${ngosHTML}
        <div class="action-row divider-top">
          <button id="btn-copy-ai-prompt" class="cmd-btn" type="button">${esc(ru ? 'Копировать промпт для внешнего ИИ' : 'Copy Prompt for External AI')}</button>
          <button id="btn-copy-plain-summary" class="cmd-btn" type="button">${esc(ru ? 'Копировать сводку текстом' : 'Copy Plain-Text Life Summary')}</button>
        </div>
        ${helplines.length ? `<div class="muted small-note divider-top">${esc(ru ? 'Кризисная поддержка · офлайн: ' : 'Crisis Support · Offline: ')}${helplines.map((h) => `${esc(h.name)} · ${esc(h.phone)} · ${esc(h.url)}`).join(' · ')}</div>` : ''}
      </div>`;
    reflectionHTML = `
      <div class="card divider-top" id="death-reflection-panel">
        <div class="section-title">${esc(ru ? 'Офлайн-рефлексия и эпилог' : 'Offline Birth-Cohort Reflection & Death Epilogue')}</div>
        <div class="muted small-note">${esc(refMeta.summary_note || '')}</div>
        ${refRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th class="num">${esc(ru ? 'Итог' : 'Life')}</th><th class="num">${esc(ru ? 'Ориентир' : 'Cohort')}</th><th class="num">Δ</th><th>${esc(ru ? 'Источник' : 'Source')}</th></tr></thead><tbody>${refRows}</tbody></table></div>` : ''}
        ${albumChips ? `<div class="action-row">${albumChips}</div>` : ''}
        ${epilogueHTML}
        <div class="muted small-note">${esc(refMeta.offline_privacy_footnote || '')}</div>
      </div>`;
  }
  body.innerHTML = `
    <div class="life-card-preview">${cardSVG}</div>
    <div class="action-row">
      <button id="btn-lifecard-svg" class="cmd-btn" type="button">${esc(ru ? 'Скачать карточку SVG' : 'Download Life Card SVG')}</button>
      <button id="btn-lifecard-png" class="cmd-btn" type="button">${esc(ru ? 'Скачать карточку PNG' : 'Download Life Card PNG')}</button>
      <button id="btn-death-pdf-album" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Печатный альбом PDF' : 'Printable Life Album PDF')}</button>
    </div>
    <div class="bold">${esc(meta.full_name || (ru ? 'Персонаж' : 'Character'))} · ${esc(formatAge(meta.age_years || 0, state.lang))}</div>
    <div class="neg">${esc(meta.death_cause || (ru ? 'Жизнь завершена' : 'Deceased'))}</div>
    <div class="kv-row"><span>${esc(ru ? 'Итоговый капитал' : 'Final Net Worth')}</span><span class="num bold">${esc(formatMoney(meta.final_nw))}</span></div>
    <div class="kv-row"><span>${esc(ru ? 'Пиковый капитал' : 'Peak Net Worth')}</span><span class="num pos bold">${esc(formatMoney(meta.peak_nw))}</span></div>
    ${reflectionHTML}
    <div class="form-stack divider-top">
      <label class="field-label-inline" for="death-pet-custody"><span>${esc(ru ? 'Опека над питомцами' : 'Pet Custody Override')}</span>
        <select id="death-pet-custody" class="select-input">
          <option value="transfer_to_heir">${esc(ru ? 'Передать наследнику' : 'Transfer to Heir')}</option>
          <option value="rehome_shelter">${esc(ru ? 'Приют / новые хозяева' : 'Rehome / Shelter')}</option>
          <option value="keep_with_retiree">${esc(ru ? 'Оставить в хозяйстве' : 'Keep with Retiree')}</option>
        </select>
      </label>
      ${heirBtns || `<div class="muted small-note">${esc(ru ? 'Подходящих наследников для продолжения нет.' : 'No eligible heirs for succession.')}</div>`}
      <div class="action-row">
        <button id="btn-death-evolved-world" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Новая жизнь в развившемся мире' : 'Start New Life in Evolved World')}</button>
        <button id="btn-death-newlife" class="cmd-btn" type="button">${esc(ru ? 'Начать новую жизнь' : 'Start New Life')}</button>
      </div>
    </div>`;
  const svgBtn = $('btn-lifecard-svg');
  if (svgBtn) {
    svgBtn.addEventListener('click', async () => {
      const fn = `birthseed_lifecard_${state.timelineId}.svg`;
      if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
        await globalThis.birthseedDesktop.saveTextFile(fn, cardSVG);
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
  const pngBtn = $('btn-lifecard-png');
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
  body.querySelectorAll('[data-heir-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const petSel = $('death-pet-custody');
      const petCustody = (petSel && petSel.value) || 'transfer_to_heir';
      if (onHeir) onHeir(Number(btn.dataset.heirId), petCustody);
    });
  });
  const evolvedBtn = $('btn-death-evolved-world');
  if (evolvedBtn && onEvolvedWorld) evolvedBtn.addEventListener('click', onEvolvedWorld);
  const newBtn = $('btn-death-newlife');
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
