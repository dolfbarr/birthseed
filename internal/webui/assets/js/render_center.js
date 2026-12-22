/* Center Workspace Renderers: Story, Life, Money, World, People & Power, Death Succession (v2.7.0) */

import { state, UI_COPY, $ } from './state.js';
import { formatMoney, esc } from './format.js';
import { t, humanizeEnum } from './i18n_ui.js';
import {
  buildWorldMapSVG,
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
  renderKinshipFamilyView,
  renderMobilityAndTravelView,
} from './render_profile.js';
import { renderCapitalPanel } from './render_capital.js';
import { renderPowerPanel } from './render_power.js';

export function renderInterrupts(intrs, onResolve, onForkHere) {
  const banner = $('interrupt-banner');
  if (!banner) return;
  const ov = (state.bundle && state.bundle.overview) || {};
  if (!intrs || !intrs.length || (state.autopilotEnabled && state.hideDecisionCardsAuto)) {
    banner.classList.add('hidden');
    return;
  }
  const head = intrs[0];
  banner.classList.remove('hidden');
  $('intr-title').textContent = (head.title && head.title.text) || humanizeEnum(head.id);
  $('intr-body').textContent = (head.body && head.body.text) || '';
  const choices = head.choices && head.choices.length ? head.choices : [{ id: '', label: { text: 'Continue' } }];
  const forkBtn = !ov.ironman_mode
    ? `<button id="btn-intr-fork-here" class="cmd-btn" type="button">${esc(state.lang === 'ru' ? 'Что если? Развилка здесь' : 'What If? Fork Here')}</button>`
    : '';
  $('intr-choices').innerHTML = choices.map((ch) => {
    const costStr = ch.cost ? ` (${formatMoney(ch.cost)})` : '';
    return `<button class="cmd-btn cmd-primary" data-intr="${esc(head.id)}" data-choice="${esc(ch.id)}" type="button">${esc((ch.label && ch.label.text) || humanizeEnum(ch.id) || 'Continue')}${esc(costStr)}</button>`;
  }).join('') + forkBtn;
  $('intr-choices').querySelectorAll('button[data-intr]').forEach((btn) => {
    btn.addEventListener('click', () => onResolve(btn.dataset.intr, btn.dataset.choice));
  });
  const fb = $('btn-intr-fork-here');
  if (fb && onForkHere) {
    fb.addEventListener('click', () => onForkHere(`What-If: ${(head.title && head.title.text) || head.id}`));
  }
}

export function renderBook() {
  const art = $('book-article');
  if (!art) return;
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
  if ($('center-badge')) $('center-badge').textContent = `Ch. ${ch.number}`;
  if ($('book-footer-left')) $('book-footer-left').textContent = `${state.lang === 'ru' ? 'Глава' : 'Chapter'} ${state.chapterIdx + 1} / ${book.chapters.length} · ${book.total_events || 0}`;

  const paras = (ch.paragraphs || []).map((p) => `<p class="book-prose">${esc(p.text)}</p>`).join('');
  const highs = (ch.highlights || []).map((hl) => `<div class="book-milestone"><strong>${esc(hl.label)}:</strong> ${esc(hl.value)}</div>`).join('');
  art.innerHTML = `
    <div class="book-meta">${esc(book.title || '')} · ${ch.start_year}–${ch.end_year} · Age ${ch.start_age}–${ch.end_age}${ch.city ? ' · ' + esc(ch.city) : ''}</div>
    <h1 class="book-headline">${esc(ch.title || 'Chapter')}</h1>
    ${paras || `<p class="book-prose">${esc(copy.noChapters)}</p>`}
    ${highs}`;
}

export function renderChronicle(entries, onStarToggle) {
  const el = $('chronicle-list');
  if (!el) return;
  const cat = state.chronFilter || 'all';
  const query = String(state.chronSearch || '').trim().toLowerCase();
  const milestonesOnly = Boolean(state.chronMilestonesOnly);
  const ov = (state.bundle && state.bundle.overview) || {};
  const starredSet = new Set(Array.isArray(ov.starred_chronicle_seqs) ? ov.starred_chronicle_seqs : []);
  document.querySelectorAll('[data-chron-cat]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.chronCat === cat);
  });
  if ($('btn-chron-milestones')) $('btn-chron-milestones').classList.toggle('cmd-primary', milestonesOnly);

  const otdStrip = $('on-this-day-strip');
  const otdItems = (state.domainViews.on_this_day && state.domainViews.on_this_day.items) || [];
  if (otdStrip) {
    if (otdItems.length) {
      otdStrip.classList.remove('hidden');
      otdStrip.innerHTML = `<div class="section-title">${esc(state.lang === 'ru' ? 'В этот день — 10 / 20 / 30 лет назад' : 'On This Day — 10 / 20 / 30 Years Ago')}</div>` +
        otdItems.map((it) => `<div class="small-note"><strong>${it.years_ago}y (${esc(it.date)}):</strong> ${esc(it.text)}</div>`).join('');
    } else {
      otdStrip.classList.add('hidden');
    }
  }

  const list = (entries || []).filter((c) => {
    if (cat !== 'all' && String(c.category || '').toLowerCase() !== cat) return false;
    if (milestonesOnly && !starredSet.has(c.seq) && !['life', 'career', 'social'].includes(String(c.category || '').toLowerCase())) return false;
    if (query && !String(c.text || '').toLowerCase().includes(query) && !String(c.date || '').toLowerCase().includes(query)) return false;
    return true;
  });
  if (!list.length) {
    el.innerHTML = `<div class="muted small-note">${esc(t('story.no_chapters'))}</div>`;
    return;
  }
  if (entries && entries.length) state.chronicleBefore = entries[0].seq || 0;
  let lastYear = '';
  const rowsHTML = [];
  list.slice().reverse().forEach((c) => {
    const yrMatch = String(c.date || '').match(/\d{4}/);
    const yr = yrMatch ? yrMatch[0] : '';
    if (yr && yr !== lastYear) {
      lastYear = yr;
      rowsHTML.push(`<div class="chron-year-divider">${esc(yr)}</div>`);
    }
    const isStarred = starredSet.has(c.seq);
    rowsHTML.push(`
      <div class="chron-row">
        <button class="chron-star-btn ${isStarred ? 'starred' : ''}" data-star-seq="${esc(String(c.seq || 0))}" type="button" title="Star / Bookmark">${isStarred ? '★' : '☆'}</button>
        <span class="chron-date">${esc(c.date)}</span>
        <div>
          <span>${esc(c.text)}</span>
          ${c.cause ? `<span class="chron-cause">${esc(c.cause)}</span>` : ''}
        </div>
      </div>`);
  });
  el.innerHTML = rowsHTML.join('');
  if (onStarToggle) {
    el.querySelectorAll('[data-star-seq]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const seq = Number(btn.dataset.starSeq || 0);
        if (seq > 0) onStarToggle(seq);
      });
    });
  }
}

export function renderStoryGroup(timelines, worldNews) {
  const sub = state.storySub || 'book';
  document.querySelectorAll('[data-story-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.storySub === sub);
  });
  ['book', 'chronicle', 'news', 'dag'].forEach((k) => {
    const el = $(`story-sub-${k}`);
    if (el) el.classList.toggle('hidden', k !== sub);
  });
  if (sub === 'book') renderBook();
  else if (sub === 'chronicle') renderChronicle((state.bundle && state.bundle.chronicle) || []);
  else if (sub === 'news') {
    const nwEl = $('world-news-list');
    if (nwEl) {
      const items = (worldNews && worldNews.items) || [];
      nwEl.innerHTML = items.map((n) => `
        <div class="chron-row">
          <span class="chron-date">${esc(n.date)}</span>
          <div><span class="pill">${esc(humanizeEnum(n.category))}</span> ${esc(n.text)}</div>
        </div>`).join('') || '<div class="muted small-note">No global headlines recorded yet.</div>';
    }
  } else if (sub === 'dag') {
    const dagEl = $('story-dag-wrap');
    if (dagEl) dagEl.innerHTML = buildTimelineDAGHTML(timelines, state.timelineId);
  }
}

export function renderTradeTicket(onApply) {
  const box = $('trade-ticket');
  if (!box) return;
  const m = state.tradeMarket;
  if (!m) {
    box.classList.add('hidden');
    return;
  }
  box.classList.remove('hidden');
  const liq = state.tradeLiq;
  const sellBtns = (liq && liq.items && liq.items.length)
    ? liq.items.map((p) => `<button class="cmd-btn" data-sell-millis="${esc(String(p.qty_millis))}" type="button">Sell ${esc(p.label)} (${esc(p.gross_text || '')})</button>`).join('')
    : '<span class="muted small-note">No sellable shares held.</span>';
  box.innerHTML = `
    <div class="kv-row">
      <strong class="accent">Trade Ticket: ${esc(m.ticker || m.sector_id)} · ${esc(m.name)} (${esc(formatMoney(m.price))})</strong>
      <button id="btn-close-ticket" class="link-btn" type="button">Close</button>
    </div>
    <div class="form-row">
      <label class="field-label" for="trade-buy-qty">Shares</label>
      <input id="trade-buy-qty" class="text-input" style="max-width:110px" type="number" min="1" step="1" value="1">
      <button id="btn-trade-buy" class="cmd-btn cmd-primary" type="button">Buy Shares</button>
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
  if (tbl) {
    const rows = (markets || []).slice(0, 60).map((m, i) => {
      const ch = Number(m.change_1m_pct || 0);
      const cls = ch >= 0 ? 'pos' : 'neg';
      return `<tr>
        <td class="bold">${esc(m.ticker || humanizeEnum(m.sector_id))}</td>
        <td>${esc(m.name)}</td>
        <td>${esc(m.country_iso3)}</td>
        <td class="num">${esc(formatMoney(m.price))}</td>
        <td class="num ${cls}">${ch >= 0 ? '+' : ''}${ch.toFixed(2)}%</td>
        <td class="num">${m.held_shares || 0}</td>
        <td><button class="cmd-btn" data-trade-idx="${i}" type="button">Trade</button></td>
      </tr>`;
    }).join('');
    tbl.innerHTML = `<table class="data-table"><thead><tr><th>Ticker</th><th>Instrument</th><th>Country</th><th class="num">Price</th><th class="num">1M %</th><th class="num">Held</th><th>Action</th></tr></thead><tbody>${rows}</tbody></table>`;
    if (onSelectTrade) {
      tbl.querySelectorAll('[data-trade-idx]').forEach((btn) => {
        btn.addEventListener('click', () => onSelectTrade(markets[Number(btn.dataset.tradeIdx)]));
      });
    }
  }
  const extWrap = $('markets-extended-wrap');
  if (extWrap) {
    extWrap.innerHTML = renderExtendedMarketsSection(extData, onApply);
    bindExtendedMarketsEvents(extWrap, onApply);
  }
}

export function renderLifeGroup(sub, views, onApply, onOpenActions, extraHandlers = {}) {
  const el = $('life-content');
  if (!el) return;
  document.querySelectorAll('[data-life-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.lifeSub === sub);
  });
  if (sub === 'profile') {
    const isLight = state.theme === 'parchment' || state.theme === 'nordic';
    renderProfileIdentityView(el, views.identity, onApply, onOpenActions, {
      typology: views.typology,
      aspiration_pairs: views.aspiration_pairs,
      lang: state.lang,
      darkMode: !isLight,
      onSaveAspiration: extraHandlers.onSaveAspiration,
      onExportAlbum: extraHandlers.onExportAlbum,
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
    el.innerHTML = '<div class="muted small-note">Loading…</div>';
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
    el.innerHTML = `<div class="muted small-note">Benchmarks · ${esc(data.country_iso3 || '')} · Age ${data.age_years || 0}</div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>Metric</th><th class="num">Value</th><th class="num">Cohort</th><th class="num">Country</th><th class="num">Global</th><th>Standing</th></tr></thead><tbody>${rows}</tbody></table></div>
      ${survSVG}`;
    return;
  }
  const items = data.items || [];
  if (sub === 'career') {
    const meta = data.meta || {};
    const rows = items.slice(0, 30).map((r) => `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(r.sector)}</td>
        <td class="num">${esc(r.salary_text || '')}</td>
        <td>${r.eligible ? `<button class="cmd-btn cmd-primary" data-apply-job="${esc(r.def_id)}" type="button">Apply</button>` : `<span class="muted small-note">${esc(r.block_reason || 'Blocked')}</span>`}</td>
      </tr>`).join('');
    const cs = views.creative_studio;
    const csMeta = (cs && cs.meta) || {};
    const csCatalog = (cs && cs.items) || [];
    const ru = state.lang === 'ru';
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
        ? `<div class="kv-row"><span>${esc(ru ? 'В производстве' : 'In Production')}: <strong>${esc(proj.medium_label)}</strong></span><span class="num accent">${proj.months_done}/${proj.months_total}m · Q ${Math.round(proj.quality_score || 0)}</span></div>`
        : `<div class="action-row">${projOpts.map((opt) => `<button class="cmd-btn${opt.can_start ? ' cmd-primary' : ''}" data-start-creative="${esc(opt.medium)}" data-creative-budget="${esc(String(opt.min_budget_usd || 0))}" ${opt.can_start ? '' : 'disabled'} type="button">${esc(opt.label)} (${esc(formatMoney(opt.min_budget))}, ${opt.months}m)</button>`).join('')}</div>`;
      const catRows = csCatalog.slice(0, 8).map((w) => `<tr><td class="bold">${esc(w.medium_label)}</td><td>${esc(w.award_label)}</td><td class="num">${Math.round(w.quality_score || 0)}</td><td class="num pos">${w.rights_sold ? esc(ru ? 'Продано' : 'Sold') : esc(formatMoney(w.monthly_royalty))}</td><td class="num">${esc(formatMoney(w.lifetime_revenue))}</td></tr>`).join('');
      const buyoutAmt = csMeta.buyout_value && Number(csMeta.buyout_value.minor || 0) > 0;
      const idol = csMeta.idol || {};
      const sym = csMeta.symphony || {};
      const idolHTML = `
        <div class="divider-top" id="idol-symphony-panel">
          <div class="kv-row">
            <strong>${esc(ru ? 'Сценическое искусство: Айдол и Симфония' : 'Performing Arts: Idol & Symphony')}</strong>
            <span class="pill">${idol.active ? `${esc(idol.stage_label || idol.stage)} · ${(idol.fanclub_size || 0).toLocaleString()} ${esc(ru ? 'фан.' : 'fans')}` : sym.active ? `${esc(sym.chair_label || sym.chair_rank)} (${esc(sym.tier_label || '')})` : esc(ru ? 'Доступно к отбору' : 'Auditions Open')}</span>
          </div>
          ${idol.active ? `<div class="small-note muted">${esc(ru ? 'Вокал/Танцы' : 'Vocal/Dance')}: ${Math.round(idol.vocal_skill || 0)}/${Math.round(idol.dance_skill || 0)} · ${esc(ru ? 'Контракт' : 'Contract')}: ${idol.contract_months_left || 0}m · ${esc(ru ? 'Долг стажёра' : 'Trainee Debt')}: ${esc(formatMoney(idol.trainee_debt))}</div>` : ''}
          ${sym.active ? `<div class="small-note muted">${esc(ru ? 'Симфония' : 'Symphony')}: ${esc(sym.chair_label || '')} · ${esc(formatMoney(sym.monthly_stipend))}/m · ${sym.concerts_played || 0} ${esc(ru ? 'конц.' : 'concerts')}</div>` : ''}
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
          <span class="pill">${csMeta.active_bandwidth || 0} BW · ${esc(formatMoney(csMeta.total_royalties))}</span>
        </div>
        <div class="form-row">
          <label class="field-label" for="creator-niche-select">${esc(ru ? 'Ниша канала' : 'Channel Niche')}</label>
          <select id="creator-niche-select" class="select-input">${nicheSel}</select>
          ${ch ? `<span class="muted small-note">${(ch.subscribers || 0).toLocaleString()} ${esc(ru ? 'подп.' : 'subs')} · ${esc(formatMoney(ch.ad_rev))}/m</span>` : ''}
        </div>
        <div class="action-row">${policyBtns}</div>
        ${projBlock}
        ${catRows ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Проект' : 'Work')}</th><th>${esc(ru ? 'Оценка' : 'Reception')}</th><th class="num">Q</th><th class="num">${esc(ru ? 'Роялти/м' : 'Royalty/m')}</th><th class="num">${esc(ru ? 'Всего' : 'Lifetime')}</th></tr></thead><tbody>${catRows}</tbody></table></div>` : ''}
        ${buyoutAmt ? `<div class="action-row"><button class="cmd-btn" data-sell-catalog="1" type="button">${esc(ru ? 'Продать права на каталог' : 'Sell Catalog IP Rights')} (${esc(formatMoney(csMeta.buyout_value))})</button></div>` : ''}
        ${idolHTML}
      </div>`;
    }
    const inv = views.inventor_lab;
    const invMeta = (inv && inv.meta) || {};
    const invItems = (inv && inv.items) || [];
    let inventorHTML = '';
    if (inv && invMeta.unlocked) {
      const invOpts = invMeta.options || [];
      const protoBtns = invOpts.map((opt) => `<button class="cmd-btn${opt.can_start ? ' cmd-primary' : ''}" data-start-proto="${esc(opt.domain)}" data-proto-budget="${esc(String(opt.min_budget_usd || 0))}" ${opt.can_start ? '' : 'disabled'} type="button">${esc(opt.label)} (${esc(formatMoney(opt.min_budget))}, ${opt.months}m)</button>`).join('');
      const protoRows = invItems.slice(0, 8).map((pr) => `<tr><td class="bold">${esc(pr.domain_label)}</td><td>${esc(pr.stage_label)}</td><td class="num">${pr.months_done}/${pr.months_total}m</td><td class="num">${Math.round(pr.quality_score || 0)}</td><td class="num pos">${esc(formatMoney(pr.monthly_royalty))}</td><td>${pr.can_commercialize ? `<button class="cmd-btn cmd-primary" data-comm-proto="${esc(pr.id)}" data-comm-mode="license" type="button">${esc(ru ? 'Лицензия' : 'License')}</button> <button class="cmd-btn" data-comm-proto="${esc(pr.id)}" data-comm-mode="product_launch" type="button">${esc(ru ? 'Запуск' : 'Launch')}</button>` : esc(formatMoney(pr.lifetime_revenue))}</td></tr>`).join('');
      inventorHTML = `
      <div class="card divider-top" id="inventor-lab-panel">
        <div class="kv-row">
          <div class="section-title">${esc(ru ? 'Лаборатория изобретателя' : "Inventor's Lab")}</div>
          <span class="pill">${invMeta.active_bandwidth || 0} BW · ${invMeta.total_count || 0}/${invMeta.max_prototypes || 16} · ${esc(formatMoney(invMeta.monthly_royalty))}/m</span>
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
      const discSel = spDiscs.map((d) => `<option value="${esc(d.id)}"${spMeta.discipline_id === d.id ? ' selected' : ''}>${esc(d.label)} (${esc(formatMoney(d.camp_fee))})</option>`).join('');
      const proLeagues = spMeta.pro_leagues || [];
      const leagueSel = proLeagues.map((pl) => `<option value="${esc(pl.id)}"${spMeta.pro_team_league_id === pl.id ? ' selected' : ''}>${esc(pl.label)}</option>`).join('');
      const bg = spMeta.board_games || null;
      const fc = spMeta.favorite_club || null;
      const medalsTotal = (spMeta.olympic_gold || 0) + (spMeta.olympic_silver || 0) + (spMeta.olympic_bronze || 0);
      sportsHTML = `
      <div class="card divider-top" id="sports-career-panel">
        <div class="kv-row">
          <div class="section-title">${esc(ru ? 'Профессиональный спорт, Олимпиада, Го/Шахматы и клуб' : 'Pro Sports, Olympics, Go/Chess & Fandom')}</div>
          <span class="pill">${spMeta.active ? `#${spMeta.division_rank || 65} · ${spMeta.wins || 0}-${spMeta.losses || 0} · ${spMeta.championship_titles || 0}★` : spMeta.retired ? esc(spMeta.post_career_role_label || 'Retired') : esc(ru ? 'Готов к дебюту' : 'Circuit Ready')}</span>
        </div>
        ${spMeta.active || spMeta.retired || medalsTotal > 0 ? `<div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Лига / Пояс' : 'League / Belt')}</div><div class="kpi-val">${esc(spMeta.pro_team_league_label || spMeta.belt_dan_label || spMeta.league_label || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пик / Износ' : 'Peak / Wear')}</div><div class="kpi-val">${Math.round((spMeta.athletic_peak_factor || 1) * 100)}% / ${Math.round(spMeta.peak_wear || 0)}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Медали / Пенсия' : 'Olympics / Pension')}</div><div class="kpi-val pos">${spMeta.olympic_gold || 0}G ${spMeta.olympic_silver || 0}S ${spMeta.olympic_bronze || 0}B · ${esc(formatMoney(spMeta.olympic_pension_monthly))}/m</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Гонорары' : 'Career Purse')}</div><div class="kpi-val pos">${esc(formatMoney(spMeta.lifetime_purse))}</div></div>
        </div>` : ''}
        ${!spMeta.retired ? `<div class="form-row">
          <label class="field-label" for="sports-discipline-select">${esc(ru ? 'Дисциплина' : 'Discipline')}</label>
          <select id="sports-discipline-select" class="select-input">${discSel}</select>
          ${spMeta.suspended ? `<span class="pill neg">${esc(ru ? 'Отстранён' : 'Suspended')} (${spMeta.suspension_months_left || 0}m)</span>` : spMeta.cooldown_months_left > 0 ? `<span class="muted small-note">${esc(ru ? 'Восстановление' : 'Recovery')}: ${spMeta.cooldown_months_left}m</span>` : ''}
        </div>
        <div class="action-row">
          <button class="cmd-btn cmd-primary" data-sports-bout="0" ${spMeta.can_compete ? '' : 'disabled'} type="button">${esc(ru ? 'Назначить бой / сезон' : 'Schedule Bout / Season')}</button>
          ${spMeta.can_title_bout ? `<button class="cmd-btn cmd-primary" data-sports-bout="1" type="button">${esc(ru ? 'Титульный бой' : 'Championship Bout')}</button>` : ''}
          ${spMeta.can_compete_olympics ? `<button class="cmd-btn cmd-primary" data-sports-olympics="1" type="button">${esc(ru ? 'Олимпиада / Паралимпиада' : 'Olympic / Paralympic Games')}</button>` : ''}
          ${spMeta.can_sign_endorsement ? `<button class="cmd-btn" data-sports-endorse="1" type="button">${esc(ru ? 'Подписать спонсорство' : 'Sign Endorsement')} (${esc(formatMoney(spMeta.next_endorsement_monthly))}/m)</button>` : ''}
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
            <span class="small-note muted">${esc(ru ? 'Шахматы Эло / Го (Дан)' : 'Chess Elo / Go (Dan)')}: ${bg ? `Elo ${bg.chess_elo || 0} ${esc(bg.chess_title || '')} · Go ${esc(bg.go_rank || '—')}` : '—'}</span>
            <span class="small-note muted">${esc(ru ? 'Любимый клуб' : 'Favorite Club')}: ${fc ? `${esc((fc.club_id || '').toUpperCase())} (${fc.matches_attended || 0}m)` : '—'}</span>
          </div>
          <div class="action-row">
            <button class="cmd-btn" data-board-tourney="chess" type="button">${esc(ru ? 'Турнир по шахматам' : 'Chess Elo Tournament')}</button>
            <button class="cmd-btn" data-board-tourney="go_baduk" type="button">${esc(ru ? 'Турнир по го (дан)' : 'Go Dan Tournament')}</button>
            <button class="cmd-btn" data-adopt-club="football" type="button">${esc(ru ? 'Выбрать родной клуб' : 'Adopt Local Club')}</button>
            ${fc ? `<button class="cmd-btn" data-attend-match="derby" type="button">${esc(ru ? 'Пойти на дерби' : 'Attend Derby Match')}</button>` : ''}
          </div>
        </div>
      </div>`;
    }
    el.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Current Role</div><div class="kpi-val">${esc(meta.career_name || 'None')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Salary</div><div class="kpi-val pos">${esc(meta.salary_text || '—')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Education</div><div class="kpi-val">${Math.round(meta.education || 0)}/100</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Credit Score</div><div class="kpi-val accent">${Math.round(meta.credit_score || 0)}</div></div>
      </div>
      <div class="action-row">
        <button class="cmd-btn" data-career-act="toggle_job_search" type="button">Toggle Active Job Search</button>
        ${meta.employed ? '<button class="cmd-btn" data-career-act="negotiate_cola_raise" type="button">Negotiate Raise</button><button class="cmd-btn" data-career-act="resign_job" type="button">Resign</button>' : ''}
      </div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>Role</th><th>Sector</th><th class="num">Est. Salary</th><th>Action</th></tr></thead><tbody>${rows}</tbody></table></div>
      ${studioHTML}
      ${inventorHTML}
      ${sportsHTML}`;
    if (onApply) {
      el.querySelectorAll('[data-apply-job]').forEach((btn) => btn.addEventListener('click', () => onApply('apply_job', { career_def_id: btn.dataset.applyJob })));
      el.querySelectorAll('[data-career-act]').forEach((btn) => btn.addEventListener('click', () => onApply(btn.dataset.careerAct, {})));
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
    const eduMeta = data.meta || {};
    const creds = (views.credentials && views.credentials.items) || [];
    const licRows = creds.filter((c) => c.group !== 'owned').slice(0, 12).map((l) => `
      <tr>
        <td class="bold">${esc(l.name)}</td>
        <td class="num">${esc(formatMoney(l.price))}</td>
        <td>${l.owned ? '<span class="pill pos">Held</span>' : `<button class="cmd-btn" data-buy-cred="${esc(l.def_id)}" ${l.blocked ? 'disabled' : ''} type="button">${l.blocked ? esc(l.reason || 'Locked') : 'Enroll Exam'}</button>`}</td>
      </tr>`).join('');
    const eduBadges = [];
    if (eduMeta.secondary_track_label) eduBadges.push(`<span class="pill">${esc(eduMeta.secondary_track_label)}</span>`);
    if (eduMeta.magnet_school_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.magnet_school_label)}</span>`);
    if (eduMeta.national_exam_score > 0) eduBadges.push(`<span class="pill pos">${esc(eduMeta.national_exam_label || 'Exam')}: ${Math.round(eduMeta.national_exam_score)}</span>`);
    if (eduMeta.semester_exchange_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.semester_exchange_label)}</span>`);
    if (eduMeta.h_index > 0) eduBadges.push(`<span class="pill">h-index: ${eduMeta.h_index}</span>`);
    if (eduMeta.military_service_months > 0) eduBadges.push(`<span class="pill ${eduMeta.military_pension_vested ? 'pos' : ''}">Military: ${eduMeta.military_service_months}m${eduMeta.military_officer_grade > 0 ? ` · O-${eduMeta.military_officer_grade}` : ''}${eduMeta.military_pension_vested ? ' · 20y DB' : ''}</span>`);
    if (eduMeta.military_academy_label) eduBadges.push(`<span class="pill pill-accent">${esc(eduMeta.military_academy_label)}</span>`);
    el.innerHTML = `
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">Degrees &amp; Higher Education</strong>
          <label class="small-note muted">Study Mode
            <select id="edu-study-mode-select" class="compact-select">
              <option value="full_time">Full-Time</option>
              <option value="part_time_evening">Part-Time / Evening</option>
              <option value="open_university">Open University</option>
            </select>
          </label>
        </div>
        ${eduBadges.length ? `<div class="chip-row">${eduBadges.join('')}</div>` : ''}
        <div class="action-row">
          <button class="cmd-btn" data-v217-cmd="enter_exam_retake_year" type="button">Exam Retake Year</button>
          <button class="cmd-btn" data-v217-cmd="apply_semester_exchange" type="button">Semester Exchange</button>
          <button class="cmd-btn" data-v217-cmd="start_gap_year" type="button">Gap Year (WHV)</button>
          <button class="cmd-btn" data-v217-cmd="take_civil_service_exam" type="button">Civil-Service Exam</button>
          <button class="cmd-btn" data-v217-cmd="apply_military_academy" type="button">Military Academy</button>
        </div>
        <div class="data-table-wrap"><table class="data-table"><thead><tr><th>Degree</th><th class="num">Duration</th><th class="num">Tuition</th><th>Action</th></tr></thead><tbody>${degrees.map((d) => `
          <tr>
            <td class="bold">${esc(d.label)}</td>
            <td class="num">${d.months || 0}m</td>
            <td class="num">${esc(d.tuition_text || formatMoney(d.tuition))}</td>
            <td>${d.eligible ? `<button class="cmd-btn cmd-primary" data-enroll-deg="${esc(d.tier)}" type="button">Enroll</button>` : `<span class="muted small-note">${d.enrolled ? 'Enrolled' : 'Locked'}</span>`}</td>
          </tr>`).join('')}</tbody></table></div>
      </div>
      <div class="card">
        <div class="section-title">Professional Licenses &amp; Certifications</div>
        <div class="data-table-wrap"><table class="data-table"><thead><tr><th>Credential</th><th class="num">Fee</th><th>Action</th></tr></thead><tbody>${licRows || '<tr><td colspan="3" class="muted">No credentials listed.</td></tr>'}</tbody></table></div>
      </div>`;
    if (onApply) {
      el.querySelectorAll('[data-enroll-deg]').forEach((btn) => btn.addEventListener('click', () => {
        const modeEl = $('edu-study-mode-select');
        onApply('enroll_education', { kind: 'degree', degree_tier: btn.dataset.enrollDeg, study_mode: (modeEl && modeEl.value) || 'full_time' });
      }));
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
  // housing (+ v2.23.0 O3 Sanctuary Home Rooms, DecorStyle, Homesteading & Alternative Dwellings)
  const meta = data.meta || {};
  const sanc = (views.sanctuary && views.sanctuary.meta) || {};
  const ru = state.lang === 'ru';
  const sancProps = Array.isArray(sanc.properties) ? sanc.properties : [];
  const roomOpts = Array.isArray(sanc.room_options) ? sanc.room_options : [];
  const decorOpts = Array.isArray(sanc.decor_options) ? sanc.decor_options : [];
  const hs = sanc.homestead || {};
  const hsOpts = Array.isArray(sanc.homestead_options) ? sanc.homestead_options : [];
  const altDwell = Array.isArray(sanc.alt_dwellings) ? sanc.alt_dwellings : [];
  const rows = items.map((i) => `
    <tr>
      <td>${esc(humanizeEnum(i.kind))}</td>
      <td class="bold">${esc(i.name || i.label)}</td>
      <td>${esc(i.city || i.rate_type || '—')}</td>
      <td class="num">${esc(i.value_text || formatMoney(i.remaining))}</td>
      <td class="num">${esc(i.loan_text || formatMoney(i.monthly_payment))}</td>
    </tr>`).join('');
  const sanctuaryHTML = `
    <div class="card divider-top" id="sanctuary-housing-card">
      <div class="section-title">${esc(ru ? 'Альтернативное и кочевое жильё' : 'Alternative & Nomadic Dwellings')}</div>
      <div class="card-grid-2">
        ${altDwell.map((ad) => `
          <div class="sub-card ${ad.current ? 'selected-card' : ''}">
            <div class="kv-row"><strong>${esc(ad.label)}</strong><span class="pill">${esc(ad.cost_text)}</span></div>
            <div class="muted small-note">${esc(ad.desc)}</div>
            <button class="cmd-btn ${ad.current ? 'cmd-primary' : ''}" data-alt-dwelling="${esc(ad.mode)}" ${ad.current ? 'disabled' : ''} type="button">${ad.current ? (ru ? 'Текущее' : 'Current') : (ru ? 'Переехать' : 'Switch')}</button>
          </div>`).join('')}
      </div>
    </div>
    ${sancProps.length ? `
    <div class="card divider-top" id="sanctuary-rooms-card">
      <div class="section-title">${esc(ru ? 'Комнаты-убежища и стиль интерьера' : 'Sanctuary Rooms & Interior Decor')}</div>
      ${sancProps.map((pr) => `
        <div class="sub-card">
          <div class="kv-row"><strong>${esc(pr.name)}</strong><span class="pill">${(pr.rooms || []).length}/${pr.max_rooms || 1} ${esc(ru ? 'комн.' : 'rooms')} · ${esc(pr.decor_label || '—')}</span></div>
          <div class="chip-row">${(pr.room_labels || []).map((rl) => `<span class="pill pos">${esc(rl)}</span>`).join('') || `<span class="muted small-note">${esc(ru ? 'Комнаты ещё не обустроены' : 'No custom rooms yet')}</span>`}</div>
          <div class="action-row divider-top">
            ${roomOpts.filter((ro) => !(pr.rooms || []).includes(ro.kind)).slice(0, 4).map((ro) => `<button class="cmd-btn" data-reno-prop="${esc(pr.property_id)}" data-reno-room="${esc(ro.kind)}" type="button">+ ${esc(ro.name)} (${esc(ro.cost_text)})</button>`).join('')}
          </div>
          <div class="action-row">
            ${decorOpts.map((dc) => `<button class="cmd-btn ${pr.decor_style === dc.style ? 'cmd-primary' : ''}" data-decor-prop="${esc(pr.property_id)}" data-decor-style="${esc(dc.style)}" type="button">${esc(dc.name)}</button>`).join('')}
          </div>
        </div>`).join('')}
    </div>` : ''}
    <div class="card divider-top" id="sanctuary-homestead-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Подворье, сад, виноградник и приют' : 'Homesteading, Smallholding & Sanctuary')}</strong>
        ${hs.active ? `<span class="pill pos">${esc(hs.name)} · -${hs.grocery_offset_pct || 0}% ${esc(ru ? 'прод.' : 'groceries')}</span>` : ''}
      </div>
      ${hs.active
        ? `<div class="kv-row"><span>${esc(ru ? 'Почва' : 'Soil')}: ${Math.round(hs.soil_health || 0)}% · ${esc(ru ? 'Урожаев' : 'Harvests')}: ${hs.total_harvests || 0} · ${esc(hs.lifetime_market_text || '')}</span><button class="cmd-btn cmd-primary" data-tend-homestead="1" type="button">${esc(ru ? 'Ухаживать в сезон' : 'Tend Homestead')}</button></div>`
        : sancProps.length
          ? `<div class="action-row">${hsOpts.map((ho) => `<button class="cmd-btn" data-est-hs-prop="${esc(sancProps[0].property_id)}" data-est-hs-kind="${esc(ho.kind)}" type="button">${esc(ho.name)} (${esc(ho.cost_text)})</button>`).join('')}</div>`
          : `<div class="muted small-note">${esc(ru ? 'Требуется собственный дом или участок.' : 'Requires an owned suburban/rural home or plot.')}</div>`}
    </div>`;
  el.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">Housing Mode</div><div class="kpi-val">${esc(meta.housing_mode || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Residence Tier</div><div class="kpi-val">${esc(meta.tier || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Monthly Rent</div><div class="kpi-val warn">${esc(meta.current_rent_text || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">Owned Properties</div><div class="kpi-val pos">${meta.owned_count || 0}</div></div>
    </div>
    <div class="action-row">
      <button class="cmd-btn cmd-primary" data-housing-open="take_mortgage" type="button">Buy Property / Mortgage</button>
    </div>
    <div class="data-table-wrap"><table class="data-table"><thead><tr><th>Kind</th><th>Name</th><th>Detail</th><th class="num">Value / Bal</th><th class="num">Debt / Pmt</th></tr></thead><tbody>${rows || '<tr><td colspan="5" class="muted">No owned properties or loans.</td></tr>'}</tbody></table></div>
    ${sanctuaryHTML}`;
  el.querySelectorAll('[data-housing-open]').forEach((btn) => btn.addEventListener('click', () => onOpenActions && onOpenActions(btn.dataset.housingOpen)));
  if (onApply) {
    el.querySelectorAll('[data-alt-dwelling]').forEach((btn) => btn.addEventListener('click', () => onApply('switch_alternative_dwelling', { mode: btn.dataset.altDwelling })));
    el.querySelectorAll('[data-reno-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('renovate_property_room', { property_id: Number(btn.dataset.renoProp), room_kind: btn.dataset.renoRoom })));
    el.querySelectorAll('[data-decor-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('set_property_decor', { property_id: Number(btn.dataset.decorProp), decor_style: btn.dataset.decorStyle })));
    el.querySelectorAll('[data-est-hs-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('establish_homestead', { property_id: Number(btn.dataset.estHsProp), kind: btn.dataset.estHsKind })));
    el.querySelectorAll('[data-tend-homestead]').forEach((btn) => btn.addEventListener('click', () => onApply('tend_homestead', {})));
  }
}

export function renderMoneyGroup(sub, pf, markets, views, onSelectTrade, onApply, onOpenActions) {
  document.querySelectorAll('[data-money-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.moneySub === sub);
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
    renderBalanceAndLoansView(el, views.balance, views.loans, onApply);
    return;
  }
  if (sub === 'businesses') {
    const items = (views.businesses && views.businesses.items) || [];
    const ru = state.lang === 'ru';
    const hospCards = items.filter((b) => b.is_hospitality || b.can_expand_venue).map((b) => {
      const originOpts = ['LOCAL', 'USA', 'JPN', 'KOR', 'ITA', 'MEX', 'FRA', 'IND', 'CHN', 'TUR', 'THA', 'GEO', 'DEU', 'BRA']
        .map((iso) => `<option value="${iso}"${(b.origin_cuisine_iso3 || 'LOCAL') === iso ? ' selected' : ''}>${iso}</option>`).join('');
      return `
      <div class="card divider-top" id="hospitality-ops-panel">
        <div class="kv-row">
          <div class="section-title">${esc(b.name)} · ${esc(b.archetype_text || humanizeEnum(b.archetype))}</div>
          <span class="pill">${b.venue_count || 1} ${esc(ru ? 'точ.' : 'venues')}${b.is_hospitality ? ` · ${esc(ru ? 'Гигиена' : 'Hygiene')} ${Math.round(b.hygiene_score || 0)} · ${b.star_rating || 0}★` : ''}</span>
        </div>
        ${b.is_hospitality ? `<div class="form-row">
          <label class="field-label" for="hosp-cuisine-${esc(b.entity_id)}">${esc(ru ? 'Кухня' : 'Origin Cuisine')}</label>
          <select id="hosp-cuisine-${esc(b.entity_id)}" class="select-input">${originOpts}</select>
          <span class="muted small-note">${esc(b.menu_tier_text || b.menu_tier || '')} · ${esc(ru ? 'Репутация' : 'Rep')} ${Math.round(b.reputation_score || 0)}</span>
        </div>
        <div class="action-row">
          ${['casual', 'bistro', 'fine_dining'].map((tier) => `<button class="cmd-btn${b.menu_tier === tier ? ' cmd-primary' : ''}" data-hosp-biz="${esc(b.entity_id)}" data-hosp-menu="${tier}" type="button">${esc(humanizeEnum(tier))}</button>`).join('')}
          ${['minimal', 'standard', 'strict'].map((hyg) => `<button class="cmd-btn${b.hygiene_budget_tier === hyg ? ' cmd-primary' : ''}" data-hosp-biz="${esc(b.entity_id)}" data-hosp-hyg="${hyg}" type="button">${esc(ru ? 'Гигиена' : 'Hygiene')}: ${esc(humanizeEnum(hyg))}</button>`).join('')}
        </div>` : ''}
        ${b.can_expand_venue ? `<div class="action-row"><button class="cmd-btn cmd-primary" data-expand-venue="${esc(b.entity_id)}" type="button">${esc(ru ? 'Открыть новую точку' : 'Expand Venue Location')} (${esc(formatMoney(b.expand_venue_cost))})</button></div>` : ''}
      </div>`;
    }).join('');
    el.innerHTML = `
      <div class="action-row">
        <button class="cmd-btn cmd-primary" data-biz-open="start_business" type="button">Found New Business</button>
      </div>
      ${items.length ? `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>Business</th><th>Type</th><th class="num">Staff</th><th class="num">Venues</th><th class="num">Rev/mo</th><th class="num">EBITDA</th><th class="num">Equity</th><th class="num">R&amp;D</th></tr></thead><tbody>${items.map((b) => `
        <tr>
          <td class="bold">${esc(b.name)}</td>
          <td>${esc(b.archetype_text || humanizeEnum(b.archetype))}${b.is_casino ? ` <span class="pill ${b.casino_suspended ? 'neg' : ''}">${Math.round(b.casino_compliance || 0)}/100</span>` : ''}</td>
          <td class="num">${b.headcount || 0}</td>
          <td class="num">${b.venue_count || 1}${b.is_hospitality && b.star_rating ? ` (${b.star_rating}★)` : ''}</td>
          <td class="num">${esc(formatMoney(b.revenue))}</td>
          <td class="num">${esc(formatMoney(b.trailing_ebitda))}</td>
          <td class="num pos">${esc(formatMoney(b.owner_equity))}</td>
          <td class="num">${b.rd_alloc_bps ? `${(b.rd_alloc_bps / 100).toFixed(1)}%` : '0%'}</td>
        </tr>`).join('')}</tbody></table></div>${hospCards}` : '<p class="muted">No active businesses founded yet.</p>'}`;
    el.querySelectorAll('[data-biz-open]').forEach((btn) => btn.addEventListener('click', () => onOpenActions && onOpenActions(btn.dataset.bizOpen)));
    if (onApply) {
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
    // Reuse Capital renderer into #money-content
    el.id = 'capital-content';
    renderCapitalPanel(sub, views[sub], onApply);
    el.id = 'money-content';
    return;
  }
  if (sub === 'planners') {
    const pSub = state.plannerSub || 'visa';
    document.querySelectorAll('[data-planner-sub]').forEach((b) => b.classList.toggle('cmd-primary', b.dataset.plannerSub === pSub));
    const data = views[`planner_${pSub}`];
    if (!data) { el.innerHTML = '<div class="muted small-note">Loading planner…</div>'; return; }
    const items = data.items || [];
    if (pSub === 'visa') {
      el.innerHTML = `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>ISO3</th><th>Country</th><th>Status</th><th>Legal Safety</th><th class="num">Work %</th><th class="num">PIT %</th><th class="num">Upfront</th></tr></thead><tbody>${items.slice(0, 40).map((r) => {
        const safety = [r.same_sex_union_tier, r.gender_lgr_tier].filter(Boolean).join(' · ') || 'Standard';
        return `<tr><td class="bold">${esc(r.iso3)}</td><td>${esc(r.country)}</td><td>${esc(r.visa_status)}</td><td><span class="pill">${esc(safety)}</span></td><td class="num">${r.work_odds || 0}%</td><td class="num">${Number(r.income_tax || 0).toFixed(1)}%</td><td class="num">${esc(r.upfront || '—')}</td></tr>`;
      }).join('')}</tbody></table></div>`;
    } else if (pSub === 'city') {
      el.innerHTML = `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>City</th><th class="num">Gross/mo</th><th class="num">COL/mo</th><th class="num">Surplus</th><th class="num">Eff. Tax</th><th>Visa</th></tr></thead><tbody>${items.map((c) => `
        <tr><td class="bold">${esc(c.city_name)} (${esc(c.country_iso3)})</td><td class="num">${esc(formatMoney(c.gross_income))}</td><td class="num">${esc(formatMoney(c.living_cost))}</td><td class="num pos">${esc(formatMoney(c.net_surplus))}</td><td class="num">${Number(c.eff_tax_pct || 0).toFixed(1)}%</td><td>${esc(c.visa_status || '—')}</td></tr>`).join('')}</tbody></table></div>`;
    } else {
      const meta = data.meta || {};
      el.innerHTML = `
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">FI Progress</div><div class="kpi-val pos">${meta.fi_progress_pct || 0}%</div></div>
          <div class="kpi-box"><div class="kpi-lbl">FI Target</div><div class="kpi-val accent">${esc(formatMoney(meta.fi_number))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">Years to FI</div><div class="kpi-val">${meta.years_to_fi ?? '--'}</div></div>
        </div>
        ${renderFIREPlannerEnhanced(meta, items)}`;
    }
  }
}

export function renderWorldGroup(sub, countries, views, onApply, onSelectMapISO) {
  const el = $('world-content');
  if (!el) return;
  document.querySelectorAll('[data-world-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.worldSub === sub);
  });
  if (sub === 'map') {
    const ov = state.mapOverlay || 'gdp';
    const sel = (countries || []).find((c) => c.iso3 === state.mapSelectedIso) || (countries && countries[0]) || null;
    el.innerHTML = `
      <div class="sub-nav-inline">
        <button class="cmd-btn ${ov === 'gdp' ? 'cmd-primary' : ''}" data-map-ov="gdp" type="button">GDP Growth</button>
        <button class="cmd-btn ${ov === 'inflation' ? 'cmd-primary' : ''}" data-map-ov="inflation" type="button">Inflation</button>
        <button class="cmd-btn ${ov === 'stability' ? 'cmd-primary' : ''}" data-map-ov="stability" type="button">Stability</button>
        <button class="cmd-btn ${ov === 'rate' ? 'cmd-primary' : ''}" data-map-ov="rate" type="button">Policy Rate</button>
      </div>
      ${buildWorldMapSVG(countries, ov, sel ? sel.iso3 : '', views.migration_arcs)}
      ${sel ? `
        <div class="card">
          <div class="section-header-row">
            <strong class="card-title">${esc(sel.name)} (${esc(sel.iso3)}) · ${esc(String(sel.currency || '').toUpperCase())}</strong>
            <button class="cmd-btn cmd-primary" data-inspect-mob="${esc(sel.iso3)}" type="button">Check Visas &amp; Relocation</button>
          </div>
          <div class="kpi-strip">
            <div class="kpi-box"><div class="kpi-lbl">GDP Growth</div><div class="kpi-val ${sel.gdp_growth >= 0 ? 'pos' : 'neg'}">${(sel.gdp_growth * 100).toFixed(1)}%</div></div>
            <div class="kpi-box"><div class="kpi-lbl">Inflation (CPI)</div><div class="kpi-val">${(sel.inflation * 100).toFixed(1)}%</div></div>
            <div class="kpi-box"><div class="kpi-lbl">Policy Rate</div><div class="kpi-val">${(sel.policy_rate * 100).toFixed(1)}%</div></div>
            <div class="kpi-box"><div class="kpi-lbl">Unemployment</div><div class="kpi-val">${(sel.unemployment * 100).toFixed(1)}%</div></div>
            <div class="kpi-box"><div class="kpi-lbl">Stability</div><div class="kpi-val accent">${Math.round(sel.stability || 0)}/100</div></div>
          </div>
        </div>` : ''}`;
    el.querySelectorAll('[data-map-ov]').forEach((btn) => {
      btn.addEventListener('click', () => { state.mapOverlay = btn.dataset.mapOv; renderWorldGroup(sub, countries, views, onApply, onSelectMapISO); });
    });
    el.querySelectorAll('[data-map-iso]').forEach((pin) => {
      const pick = () => { state.mapSelectedIso = pin.dataset.mapIso; renderWorldGroup(sub, countries, views, onApply, onSelectMapISO); };
      pin.addEventListener('click', pick);
      pin.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(); } });
    });
    el.querySelectorAll('[data-inspect-mob]').forEach((btn) => {
      btn.addEventListener('click', () => onSelectMapISO && onSelectMapISO(btn.dataset.inspectMob));
    });
    return;
  }
  if (sub === 'macro') {
    const rows = (countries || []).map((c) => `
      <tr>
        <td class="bold">${esc(c.iso3)}</td>
        <td>${esc(c.name)}</td>
        <td>${esc(String(c.currency || '').toUpperCase())}</td>
        <td class="num ${c.gdp_growth >= 0 ? 'pos' : 'neg'}">${(c.gdp_growth * 100).toFixed(1)}%</td>
        <td class="num">${(c.inflation * 100).toFixed(1)}%</td>
        <td class="num">${(c.policy_rate * 100).toFixed(1)}%</td>
        <td class="num">${(c.unemployment * 100).toFixed(1)}%</td>
        <td class="num">${Math.round(c.stability || 0)}</td>
      </tr>`).join('');
    el.innerHTML = `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>ISO3</th><th>Country</th><th>Ccy</th><th class="num">GDP</th><th class="num">CPI</th><th class="num">Rate</th><th class="num">Unemp</th><th class="num">Stability</th></tr></thead><tbody>${rows}</tbody></table></div>`;
    return;
  }
  if (sub === 'mobility') {
    renderMobilityAndTravelView(el, views.mobility, views.travel, onApply);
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
  document.querySelectorAll('[data-people-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.peopleSub === sub);
  });
  if (legSub) legSub.classList.toggle('hidden', sub !== 'legacy');

  if (sub === 'kinship') {
    renderKinshipFamilyView(el, views.family_tree, contacts, views.parenting, views.elder_care, views.family_plan, onApply);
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
    document.querySelectorAll('[data-legacy-sub]').forEach((b) => b.classList.toggle('cmd-primary', b.dataset.legacySub === lSub));
    if (lSub === 'estate') {
      const est = views.estate;
      const m = (est && est.meta) || {};
      const heirs = (est && est.items) || [];
      el.innerHTML = `
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">Heirship Regime</div><div class="kpi-val">${esc(m.heirship_label || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">Will Preset</div><div class="kpi-val accent">${esc(m.will_preset_label || humanizeEnum(m.will_preset))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">Probate Fee</div><div class="kpi-val warn">${m.probate_pct || 0}%</div></div>
          <div class="kpi-box"><div class="kpi-lbl">Est. Estate Tax</div><div class="kpi-val neg">${esc(formatMoney(m.est_estate_tax))}</div></div>
        </div>
        <div class="card">
          <div class="section-title">Primary Heir &amp; Term Life Coverage</div>
          <div class="kv-row"><span>Primary Heir</span><span class="bold">${esc(m.primary_heir_name || 'Auto / Statutory')}</span></div>
          <div class="kv-row"><span>Term Life Insurance</span><span class="${m.term_life_active ? 'pos bold' : 'muted'}">${m.term_life_active ? `${esc(formatMoney(m.term_life_face))} (${esc(formatMoney(m.term_life_monthly))}/mo)` : 'Not Active'}</span></div>
          <div class="action-row divider-top">
            <button class="cmd-btn" data-est-cmd="set_will" type="button">Formalize Will</button>
            ${m.can_enroll_term_life ? '<button class="cmd-btn cmd-primary" data-est-cmd="manage_term_life" type="button">Enroll Term Life (5x)</button>' : ''}
          </div>
          ${heirs.length ? `<div class="divider-top"><div class="kpi-lbl">Eligible Heirs</div>${heirs.map((h) => `<div class="kv-row"><span>${esc(h.name)} (${esc(h.relation)})</span><span class="muted">${h.age_years}y</span></div>`).join('')}</div>` : ''}
        </div>`;
      el.querySelectorAll('[data-est-cmd]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (!onApply) return;
          if (btn.dataset.estCmd === 'set_will') onApply('set_will', { preset: 'equal_split' });
          else if (btn.dataset.estCmd === 'manage_term_life') onApply('manage_term_life', { tier: '5x' });
        });
      });
      return;
    }
    const data = views[`legacy_${lSub}`];
    if (!data) { el.innerHTML = '<div class="muted small-note">Loading…</div>'; return; }
    if (lSub === 'hof') {
      const hofSum = views.hof_summary || {};
      const hofMeta = hofSum.meta || {};
      const hofRows = Array.isArray(hofSum.items) && hofSum.items.length ? hofSum.items : (Array.isArray(data) ? data : []);
      const tw = views.trophy_wall || {};
      const twMeta = tw.meta || {};
      const twItems = tw.items || [];
      const rows = hofRows.map((r) => `
        <tr><td class="bold">${esc(r.full_name || r.full_name_en)}</td><td>${esc(r.birth_country_iso3)}→${esc(r.final_country_iso3)}</td><td class="num">${r.age_years}y</td><td class="num pos">${esc(formatMoney(r.peak_net_worth))}</td><td class="num">${r.children_count || 0}</td><td class="num">${r.countries_lived || 0}</td></tr>`).join('');
      const trophyHTML = twItems.length ? `
        <div class="card divider-top">
          <div class="section-header-row"><strong class="card-title">Cross-Life Trophy Wall</strong><span class="pill pill-accent">${twMeta.unlocked_count || 0} / ${twMeta.total_count || twItems.length}</span></div>
          <div class="trophy-grid">${twItems.map((tr) => `<div class="trophy-card ${tr.unlocked ? 'unlocked' : ''}"><div class="bold">${tr.unlocked ? '★ ' : '☆ '}${esc(tr.title)}</div><div class="muted small-note">${esc(tr.description)}</div><div class="small-note accent">${esc(tr.progress)}</div></div>`).join('')}</div>
        </div>` : '';
      const opts = hofRows.map((r) => `<option value="${esc(r.id)}">${esc(r.full_name || r.full_name_en)} (${r.age_years}y)</option>`).join('');
      const cmp = views.hof_compare && views.hof_compare.meta && views.hof_compare.meta.found ? views.hof_compare.meta : null;
      const cmpHTML = hofRows.length >= 2 ? `
        <div class="card divider-top">
          <div class="section-title">Compare Two Lives</div>
          <div class="form-row">
            <select id="hof-cmp-a" class="text-input">${opts}</select>
            <select id="hof-cmp-b" class="text-input">${opts}</select>
            <button id="btn-hof-compare" class="cmd-btn cmd-primary" type="button">Compare</button>
          </div>
          ${cmp ? `<div class="kv-row"><span>Age Δ</span><span class="num bold">${cmp.age_delta >= 0 ? '+' : ''}${cmp.age_delta}y</span></div><div class="kv-row"><span>Peak NW Δ</span><span class="num bold">${esc(formatMoney(cmp.peak_nw_delta))}</span></div><div class="kv-row"><span>Children Δ</span><span class="num">${cmp.children_delta >= 0 ? '+' : ''}${cmp.children_delta}</span></div>` : ''}
        </div>` : '';
      const grain = views.my_grain || null;
      const ru = state.lang === 'ru';
      const darkMode = !(state.theme === 'parchment' || state.theme === 'nordic');
      const grainHTML = grain && grain.total_lives > 0 ? `
        <div class="card divider-top" id="my-grain-card">
          <div class="section-header-row">
            <strong class="card-title">${esc(ru ? 'Мой почерк — кросс-жизненный профиль' : 'My Grain — Cross-Life Behavioral Signature')}</strong>
            <span class="pill pill-accent">${esc(grain.consistency_band || '')} · RMS ${Number(grain.dispersion_rms || 0).toFixed(1)}</span>
          </div>
          <div class="typology-layout">
            <div class="emblem-box">
              ${buildTypologyEmblemSVG(grain.centroid_axes, null, darkMode)}
              <div class="small-note bold" style="text-align:center;">${esc(grain.centroid_archetype)} · ${esc(grain.centroid_name)}</div>
            </div>
            <div class="typology-axes-col">
              <div class="small-note">${esc(grain.centroid_desc || '')}</div>
              <div class="kv-row"><span>${esc(ru ? 'Доминирующий вектор' : 'Signature Pull')}</span><span class="pill pos">${esc(grain.signature_axis_name || '')}: ${esc(grain.signature_pole_label || '')} (${esc(grain.signature_pole_key || '')})</span></div>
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
            <button id="btn-village-prev" class="cmd-btn" type="button" ${villagePage <= 0 ? 'disabled' : ''}>${esc(ru ? '← Пред. квартал' : '← Prev District')}</button>
            <button id="btn-village-next" class="cmd-btn" type="button" ${(villagePage + 1) * 36 >= villageTotal ? 'disabled' : ''}>${esc(ru ? 'След. квартал →' : 'Next District →')}</button>
          </div>
          <div id="village-plot-inspector" class="sub-card divider-top hidden"></div>
        </div>`;
      el.innerHTML = `
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">Archived Lives</div><div class="kpi-val">${hofMeta.total_lives || hofRows.length}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">Avg Age</div><div class="kpi-val">${hofMeta.average_age || 0}y</div></div>
          <div class="kpi-box"><div class="kpi-lbl">Max Gen</div><div class="kpi-val accent">${hofMeta.max_dynasty_gen || 1}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">Birth Countries</div><div class="kpi-val">${hofMeta.unique_birth_countries || 0}</div></div>
        </div>
        ${grainHTML}
        ${villageHTML}
        <div class="data-table-wrap divider-top"><table class="data-table"><thead><tr><th>Character</th><th>Path</th><th class="num">Age</th><th class="num">Peak NW</th><th class="num">Kids</th><th class="num">Countries</th></tr></thead><tbody>${rows || '<tr><td colspan="6" class="muted">No archived lives in Hall of Fame yet.</td></tr>'}</tbody></table></div>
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
              <div class="emblem-box" style="max-width:96px;">${buildTypologyEmblemSVG(pAxes, null, darkMode)}</div>
              <div class="typology-axes-col">
                <div class="kv-row"><strong>${esc(p.full_name || p.full_name_en)}</strong><span class="pill pill-accent">${esc(p.archetype_code || p.archetype_id || '')} ${esc(p.archetype_name || '')}</span></div>
                <div class="muted small-note">${esc(p.birth_country_iso3)} → ${esc(p.final_country_iso3)} · ${p.birth_year || ''}–${p.end_year || ''} (${p.age_years || 0}y) · ${esc(p.peak_net_worth || formatMoney(p.peak_net_worth))}</div>
                ${hl.length ? `<div class="small-note divider-top">${hl.slice(0, 3).map((s) => `<div>• ${esc(s)}</div>`).join('')}</div>` : ''}
              </div>
            </div>`;
        };
        node.addEventListener('click', showPlot);
        node.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); showPlot(); } });
      });
    } else if (lSub === 'bucket') {
      const rows = (data.items || []).map((g) => `<tr><td class="bold">${esc(g.title)}</td><td>${esc(humanizeEnum(g.category))}</td><td>${g.completed ? '<span class="pill pos">Done</span>' : g.selected ? '<span class="pill pill-accent">Active</span>' : '<span class="muted">—</span>'}</td><td>${esc(g.progress || '')}</td></tr>`).join('');
      el.innerHTML = `<div class="data-table-wrap"><table class="data-table"><thead><tr><th>Goal</th><th>Category</th><th>Status</th><th>Progress</th></tr></thead><tbody>${rows}</tbody></table></div>`;
    } else {
      const meta = data.meta || {};
      const rows = (data.items || []).map((a) => `<tr><td class="bold">${esc(a.label)}</td><td>${esc(a.country)}</td><td class="num pos">${esc(formatMoney(a.balance))}</td><td class="num">${esc(a.ytd_text || '')}</td></tr>`).join('');
      const multiP = (views.multi_country_pensions && views.multi_country_pensions.items) || [];
      const multiRows = multiP.map((mp) => `<tr><td class="bold">${esc(mp.iso3)}</td><td class="num">${mp.months}m / ${mp.vest_months}m</td><td>${mp.totalized ? '<span class="pill pos">Totalized</span>' : '—'}</td><td>${mp.vested ? '<span class="pill pos">Vested</span>' : '<span class="muted">Accruing</span>'}</td><td class="num">${esc(mp.est_monthly_display || '—')}</td></tr>`).join('');
      el.innerHTML = `<div class="muted small-note">Retire Age: ${meta.stat_retire_age || 65} · Contrib: ${meta.contrib_months || 0}m · Est. State Pension: ${esc(formatMoney(meta.projected_pension))}</div>
        <div class="data-table-wrap"><table class="data-table"><thead><tr><th>Wrapper</th><th>Country</th><th class="num">Balance</th><th class="num">YTD</th></tr></thead><tbody>${rows || '<tr><td colspan="4" class="muted">No retirement wrappers active.</td></tr>'}</tbody></table></div>
        <div class="card divider-top">
          <div class="section-title">Multi-Country Pension Contributions &amp; Bilateral Totalization</div>
          <div class="data-table-wrap"><table class="data-table"><thead><tr><th>ISO3</th><th class="num">Months</th><th>Treaty</th><th>Status</th><th class="num">Est. / mo</th></tr></thead><tbody>${multiRows || '<tr><td colspan="5" class="muted">No sovereign pension credits accrued yet.</td></tr>'}</tbody></table></div>
        </div>`;
    }
  }
}

export function renderDeathModal(summary, reflection, onHeir, onNewLife) {
  if (typeof reflection === 'function') {
    onNewLife = onHeir;
    onHeir = reflection;
    reflection = null;
  }
  const body = $('death-summary-body');
  if (!body) return;
  const meta = (summary && summary.meta) || {};
  const ov = (state.bundle && state.bundle.overview) || {};
  const heirs = (summary && summary.items) || [];
  const cardSVG = buildShareableLifeCardSVG(summary, ov, state.lang);
  const heirBtns = heirs.filter((h) => h.eligible).map((h) =>
    `<button class="cmd-btn cmd-primary" data-heir-id="${esc(h.entity_id)}" type="button">Continue as ${esc(h.name)} (${esc(h.relation)}, ${h.age_years}y)</button>`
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
  const ru = state.lang === 'ru';
  let reflectionHTML = '';
  if (refItems.length > 0 || farewells.length > 0) {
    const refRows = refItems.map((m) => `<tr><td class="bold">${esc(m.label)}</td><td class="num">${esc(m.actor_value)}</td><td class="num">${esc(m.benchmark_text)}</td><td class="num accent">${esc(m.delta_text)}</td><td class="muted">${esc(m.source_note)}</td></tr>`).join('');
    const albumChips = refAlbum.slice(0, 8).map((a) => `<span class="pill${a.echoed ? ' pos' : ''}">${esc(a.title)} (${a.age_years}y${a.detail ? ' · ' + esc(a.detail) : ''})</span>`).join(' ');
    const peersHTML = cohortPeers.length
      ? `<div class="small-note divider-top"><strong>${esc(ru ? 'Сверстники по миру' : 'Global Cohort Peers')}:</strong> ${cohortPeers.map((p) => `${esc(p.name)} (${esc(p.country_iso3)}) — ${esc(p.summary_text || '')}`).join(' · ')}</div>`
      : '';
    const ngosHTML = ngos.length
      ? `<div class="muted small-note divider-top"><strong>${esc(ru ? 'Мир этой жизни (офлайн-справочник)' : 'The World This Life Met (Offline Directory)')}:</strong> ${ngos.map((n) => `${esc(n.name)} (${esc(n.domain_hint)}) — ${esc(n.focus_text || '')}`).join(' · ')}</div>`
      : '';
    const epilogueHTML = `
      <div class="divider-top">
        ${refMeta.custom_epitaph ? `<div class="small-note"><em>"${esc(refMeta.custom_epitaph)}"</em></div>` : ''}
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
        ${helplines.length ? `<div class="muted small-note divider-top">${esc(ru ? 'Кризисная поддержка (офлайн): ' : 'Crisis Support (Offline): ')}${helplines.map((h) => `${esc(h.name)} (${esc(h.phone)} · ${esc(h.url)})`).join(' · ')}</div>` : ''}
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
      <button id="btn-lifecard-svg" class="cmd-btn" type="button">${esc(state.lang === 'ru' ? 'Скачать карточку (.svg)' : 'Download Life Card (.svg)')}</button>
      <button id="btn-lifecard-png" class="cmd-btn" type="button">${esc(state.lang === 'ru' ? 'Скачать карточку (.png)' : 'Download Life Card (.png)')}</button>
      <button id="btn-death-pdf-album" class="cmd-btn cmd-primary" type="button">${esc(state.lang === 'ru' ? 'Печатный альбом (.pdf)' : 'Printable Life Album (.pdf)')}</button>
    </div>
    <div class="bold">${esc(meta.full_name || 'Character')} · Age ${meta.age_years || 0}</div>
    <div class="neg">${esc(meta.death_cause || 'Deceased')}</div>
    <div class="kv-row"><span>Final Net Worth</span><span class="num bold">${esc(formatMoney(meta.final_nw))}</span></div>
    <div class="kv-row"><span>Peak Net Worth</span><span class="num pos bold">${esc(formatMoney(meta.peak_nw))}</span></div>
    ${reflectionHTML}
    <div class="form-stack divider-top">
      ${heirBtns || '<div class="muted small-note">No eligible heirs for succession.</div>'}
      <button id="btn-death-newlife" class="cmd-btn" type="button">Start New Life</button>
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
    btn.addEventListener('click', () => { if (onHeir) onHeir(Number(btn.dataset.heirId)); });
  });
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
