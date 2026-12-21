/* Center workspace renderers: Interrupts, Literary Life Book, Chronicle, Markets, World */

import { state, UI_COPY, $ } from './state.js';
import { safeBigInt, formatMoney, esc } from './format.js';

export function renderInterrupts(intrs, onResolve) {
  const banner = $('interrupt-banner');
  if (!intrs.length) {
    banner.classList.add('hidden');
    return;
  }
  const head = intrs[0];
  banner.classList.remove('hidden');
  $('intr-title').textContent = (head.title && head.title.text) || head.id;
  $('intr-body').textContent = (head.body && head.body.text) || '';
  const choices = head.choices && head.choices.length ? head.choices : [{ id: '', label: { text: 'Acknowledge' } }];
  $('intr-choices').innerHTML = choices.map((ch) => {
    const costStr = ch.cost ? ` (${formatMoney(ch.cost)})` : '';
    return `<button class="cmd-btn cmd-primary" data-intr="${esc(head.id)}" data-choice="${esc(ch.id)}" type="button">${esc((ch.label && ch.label.text) || ch.id || 'Continue')}${esc(costStr)}</button>`;
  }).join('');
  $('intr-choices').querySelectorAll('button').forEach((btn) => {
    btn.addEventListener('click', () => onResolve(btn.dataset.intr, btn.dataset.choice));
  });
}

export function renderBook() {
  const art = $('book-article');
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const book = state.book;
  if (!book || !book.chapters || !book.chapters.length) {
    $('center-badge').textContent = 'PROLOGUE';
    $('book-footer-left').textContent = 'Chapter 0 of 0 · Auto-Chronicle';
    art.innerHTML = `<h1 class="book-headline">${esc((state.bundle && state.bundle.overview && state.bundle.overview.full_name) || 'Birthseed')}</h1><p class="book-prose">${esc(copy.noChapters)}</p>`;
    return;
  }
  const ch = book.chapters[state.chapterIdx] || book.chapters[book.chapters.length - 1];
  $('center-badge').textContent = `CHAPTER ${ch.number}`;
  $('book-footer-left').textContent = `Chapter ${state.chapterIdx + 1} of ${book.chapters.length} · ${book.total_events || 0} events`;

  const paras = (ch.paragraphs || []).map((p) => `<p class="book-prose">${esc(p.text)}</p>`).join('');
  const highs = (ch.highlights || []).map((hl) => `<div class="book-milestone">${esc(hl.label)}: ${esc(hl.value)}</div>`).join('');
  art.innerHTML = `
    <div class="book-meta">${esc(book.title || '')} · ${ch.start_year}–${ch.end_year} · Age ${ch.start_age}–${ch.end_age}${ch.city ? ' · ' + esc(ch.city) : ''}</div>
    <h1 class="book-headline">${esc(ch.title || 'Chapter')}</h1>
    ${paras || `<p class="book-prose">${esc(copy.noChapters)}</p>`}
    ${highs}
  `;
}

export function renderChronicle(entries) {
  const el = $('chronicle-list');
  if (!entries.length) {
    el.innerHTML = '<div class="muted">No chronicle entries yet.</div>';
    return;
  }
  state.chronicleBefore = entries[0].seq || 0;
  el.innerHTML = entries.slice().reverse().map((c) =>
    `<div class="chron-row"><span class="chron-date">${esc(c.date)}</span><span>${esc(c.text)}</span></div>`
  ).join('');
}

export function renderFullMarkets(pf, markets) {
  $('portfolio-summary').innerHTML = `
    <div class="kpi-box"><span class="muted">Net Worth</span><span class="pos bold">${esc(formatMoney(pf.net_worth_reserve))}</span></div>
    <div class="kpi-box"><span class="muted">Cash</span><span class="bold">${esc(formatMoney(pf.total_cash_reserve))}</span></div>
    <div class="kpi-box"><span class="muted">Equities</span><span class="accent bold">${esc(formatMoney(pf.total_equity_value))}</span></div>
    <div class="kpi-box"><span class="muted">Debt</span><span class="warn bold">${esc(formatMoney(pf.total_debt_reserve))}</span></div>
  `;
  const cashN = Math.max(0, Number(safeBigInt(pf.total_cash_reserve)));
  const eqN = Math.max(0, Number(safeBigInt(pf.total_equity_value)));
  const tot = Math.max(1, cashN + eqN);
  const cashPct = (cashN / tot) * 100;
  const eqPct = (eqN / tot) * 100;
  $('allocation-svg-wrap').innerHTML = `
    <svg viewBox="0 0 600 18" style="width:100%;height:18px;display:block;border:1px solid var(--border)">
      <rect x="0" y="0" width="${(cashPct * 6).toFixed(1)}" height="18" fill="var(--positive)" />
      <rect x="${(cashPct * 6).toFixed(1)}" y="0" width="${(eqPct * 6).toFixed(1)}" height="18" fill="var(--accent)" />
    </svg>
  `;
  const rows = (markets || []).slice(0, 60).map((m) => {
    const ch = Number(m.change_1m_pct || 0);
    const cls = ch >= 0 ? 'pos' : 'neg';
    return `<tr><td>${esc(m.ticker || m.sector_id)}</td><td>${esc(m.name)}</td><td>${esc(m.country_iso3)}</td><td>${esc(formatMoney(m.price))}</td><td class="${cls}">${ch >= 0 ? '+' : ''}${ch.toFixed(2)}%</td><td>${m.held_shares || 0}</td></tr>`;
  }).join('');
  $('markets-full-table').innerHTML = `<table class="data-table"><thead><tr><th>Ticker</th><th>Instrument</th><th>Cty</th><th>Price</th><th>1M %</th><th>Held</th></tr></thead><tbody>${rows}</tbody></table>`;
}

export function renderWorld(countries) {
  const rows = (countries || []).map((c) => `
    <tr>
      <td class="bold">${esc(c.iso3)}</td>
      <td>${esc(c.name)}</td>
      <td>${esc(c.currency)}</td>
      <td class="${c.gdp_growth >= 0 ? 'pos' : 'neg'}">${(c.gdp_growth * 100).toFixed(1)}%</td>
      <td>${(c.inflation * 100).toFixed(1)}%</td>
      <td>${(c.policy_rate * 100).toFixed(1)}%</td>
      <td>${(c.unemployment * 100).toFixed(1)}%</td>
      <td>${Math.round(c.stability || 0)}</td>
    </tr>
  `).join('');
  $('world-table').innerHTML = `<table class="data-table"><thead><tr><th>ISO3</th><th>Country</th><th>Ccy</th><th>GDP</th><th>CPI</th><th>Rate</th><th>Unemp</th><th>Stab</th></tr></thead><tbody>${rows}</tbody></table>`;
}
