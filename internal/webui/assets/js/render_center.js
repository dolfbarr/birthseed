/* Center workspace renderers: Interrupts, Literary Life Book, Chronicle, Markets, World, Life, Planners, Legacy */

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
    : '<span class="muted">No sellable shares held.</span>';
  box.innerHTML = `
    <div class="kv-row">
      <strong class="accent">Trade Ticket: ${esc(m.ticker || m.sector_id)} · ${esc(m.name)} (${esc(formatMoney(m.price))})</strong>
      <button id="btn-close-ticket" class="link-btn" type="button">[Close]</button>
    </div>
    <div class="form-row">
      <label class="field-label" for="trade-buy-qty">Shares</label>
      <input id="trade-buy-qty" class="text-input" style="max-width:110px" type="number" min="1" step="1" value="1">
      <button id="btn-trade-buy" class="cmd-btn cmd-primary" type="button">Buy</button>
    </div>
    <div class="form-row">${sellBtns}</div>
  `;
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

export function renderFullMarkets(pf, markets, onSelectTrade, onApply) {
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
  renderTradeTicket(onApply);
  const rows = (markets || []).slice(0, 60).map((m, i) => {
    const ch = Number(m.change_1m_pct || 0);
    const cls = ch >= 0 ? 'pos' : 'neg';
    return `<tr>
      <td>${esc(m.ticker || m.sector_id)}</td>
      <td>${esc(m.name)}</td>
      <td>${esc(m.country_iso3)}</td>
      <td>${esc(formatMoney(m.price))}</td>
      <td class="${cls}">${ch >= 0 ? '+' : ''}${ch.toFixed(2)}%</td>
      <td>${m.held_shares || 0}</td>
      <td><button class="link-btn" data-trade-idx="${i}" type="button">[Trade]</button></td>
    </tr>`;
  }).join('');
  $('markets-full-table').innerHTML = `<table class="data-table"><thead><tr><th>Ticker</th><th>Instrument</th><th>Cty</th><th>Price</th><th>1M %</th><th>Held</th><th>Action</th></tr></thead><tbody>${rows}</tbody></table>`;
  if (onSelectTrade) {
    $('markets-full-table').querySelectorAll('[data-trade-idx]').forEach((btn) => {
      btn.addEventListener('click', () => onSelectTrade(markets[Number(btn.dataset.tradeIdx)]));
    });
  }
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

export function renderLifePanel(sub, data, onApply) {
  const el = $('life-content');
  if (!el) return;
  document.querySelectorAll('[data-life-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.lifeSub === sub);
  });
  if (!data) {
    el.innerHTML = '<div class="muted">Loading view…</div>';
    return;
  }
  if (sub === 'benchmarks') {
    const rows = (data.rows || []).map((r) => `
      <tr>
        <td class="bold">${esc(r.label)}</td>
        <td>${esc(r.value_text)}</td>
        <td>P${Math.round(r.cohort_pct || 0)}</td>
        <td>P${Math.round(r.country_pct || 0)}</td>
        <td>P${Math.round(r.global_pct || 0)}</td>
        <td class="accent">${esc(r.summary_label || '')}</td>
      </tr>
    `).join('');
    el.innerHTML = `<div class="muted">Benchmarks · ${esc(data.country_iso3 || '')} · Age ${data.age_years || 0}</div>
      <table class="data-table"><thead><tr><th>Metric</th><th>Value</th><th>Cohort</th><th>Country</th><th>Global</th><th>Standing</th></tr></thead><tbody>${rows}</tbody></table>`;
    return;
  }
  const items = data.items || [];
  if (sub === 'career') {
    const meta = data.meta || {};
    const rows = items.slice(0, 30).map((r) => `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(r.sector)}</td>
        <td>${esc(r.salary_text || '')}</td>
        <td>${r.eligible ? `<button class="link-btn" data-apply-job="${esc(r.def_id)}" type="button">[Apply]</button>` : `<span class="muted">${esc(r.block_reason || 'Blocked')}</span>`}</td>
      </tr>
    `).join('');
    el.innerHTML = `<div class="muted">Role: ${esc(meta.career_name || 'None')} · Edu: ${Math.round(meta.education || 0)} · Credit: ${Math.round(meta.credit_score || 0)}</div>
      <table class="data-table"><thead><tr><th>Role</th><th>Sector</th><th>Est Salary</th><th>Action</th></tr></thead><tbody>${rows}</tbody></table>`;
    if (onApply) {
      el.querySelectorAll('[data-apply-job]').forEach((btn) => {
        btn.addEventListener('click', () => onApply('apply_job', { career_def_id: btn.dataset.applyJob }));
      });
    }
    return;
  }
  if (sub === 'education') {
    const degrees = items.filter((i) => i.kind === 'degree');
    const rows = degrees.map((d) => `
      <tr>
        <td class="bold">${esc(d.label)}</td>
        <td>${d.months || 0}m</td>
        <td>${esc(d.tuition_text || formatMoney(d.tuition))}</td>
        <td>${d.eligible ? `<button class="link-btn" data-enroll-deg="${esc(d.tier)}" type="button">[Enroll]</button>` : `<span class="muted">${d.enrolled ? 'Enrolled' : 'Locked'}</span>`}</td>
      </tr>
    `).join('');
    el.innerHTML = `<table class="data-table"><thead><tr><th>Degree</th><th>Duration</th><th>Tuition</th><th>Action</th></tr></thead><tbody>${rows}</tbody></table>`;
    if (onApply) {
      el.querySelectorAll('[data-enroll-deg]').forEach((btn) => {
        btn.addEventListener('click', () => onApply('enroll_education', { kind: 'degree', degree_tier: btn.dataset.enrollDeg }));
      });
    }
    return;
  }
  if (sub === 'businesses') {
    if (!items.length) {
      el.innerHTML = '<div class="muted">No active businesses founded yet. Use Actions Hub (/ -> start_business) to launch one.</div>';
      return;
    }
    const rows = items.map((b) => `
      <tr>
        <td class="bold">${esc(b.name)}</td>
        <td>${esc(b.archetype_text || b.archetype)}</td>
        <td>${b.headcount || 0}</td>
        <td>${esc(formatMoney(b.revenue))}</td>
        <td>${esc(formatMoney(b.trailing_ebitda))}</td>
        <td>${esc(formatMoney(b.owner_equity))}</td>
        <td>${b.rd_alloc_bps ? `${(b.rd_alloc_bps / 100).toFixed(1)}%` : '0%'}</td>
      </tr>
    `).join('');
    el.innerHTML = `<table class="data-table"><thead><tr><th>Business</th><th>Type</th><th>Staff</th><th>Rev/mo</th><th>EBITDA</th><th>Equity</th><th>R&amp;D</th></tr></thead><tbody>${rows}</tbody></table>`;
    return;
  }
  // housing
  const meta = data.meta || {};
  const rows = items.map((i) => `
    <tr>
      <td>${esc(i.kind)}</td>
      <td class="bold">${esc(i.name || i.label)}</td>
      <td>${esc(i.city || i.rate_type || '')}</td>
      <td>${esc(i.value_text || formatMoney(i.remaining))}</td>
      <td>${esc(i.loan_text || formatMoney(i.monthly_payment))}</td>
    </tr>
  `).join('');
  el.innerHTML = `<div class="muted">Housing: ${esc(meta.housing_mode || '')} · ${esc(meta.tier || '')} · Rent: ${esc(meta.current_rent_text || '--')}</div>
    <table class="data-table"><thead><tr><th>Kind</th><th>Name</th><th>Detail</th><th>Value/Bal</th><th>Debt/Pmt</th></tr></thead><tbody>${rows || '<tr><td colspan="5" class="muted">No owned properties or loans.</td></tr>'}</tbody></table>`;
}

export function renderPlannersPanel(sub, data) {
  const el = $('planners-content');
  if (!el) return;
  document.querySelectorAll('[data-planner-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.plannerSub === sub);
  });
  if (!data) {
    el.innerHTML = '<div class="muted">Loading planner…</div>';
    return;
  }
  const items = data.items || [];
  if (sub === 'visa') {
    const rows = items.slice(0, 40).map((r) => `
      <tr>
        <td class="bold">${esc(r.iso3)}</td>
        <td>${esc(r.country)}</td>
        <td>${esc(r.visa_status)}</td>
        <td>${r.work_odds || 0}%</td>
        <td>${Number(r.income_tax || 0).toFixed(1)}%</td>
        <td>${esc(r.upfront || '')}</td>
      </tr>
    `).join('');
    el.innerHTML = `<table class="data-table"><thead><tr><th>ISO3</th><th>Country</th><th>Status</th><th>Work %</th><th>PIT %</th><th>Upfront</th></tr></thead><tbody>${rows}</tbody></table>`;
    return;
  }
  if (sub === 'city') {
    const rows = items.map((c) => `
      <tr>
        <td class="bold">${esc(c.city_name)} (${esc(c.country_iso3)})</td>
        <td>${esc(formatMoney(c.gross_income))}</td>
        <td>${esc(formatMoney(c.living_cost))}</td>
        <td class="pos">${esc(formatMoney(c.net_surplus))}</td>
        <td>${Number(c.eff_tax_pct || 0).toFixed(1)}%</td>
        <td>${esc(c.visa_status || '')}</td>
      </tr>
    `).join('');
    el.innerHTML = `<table class="data-table"><thead><tr><th>City</th><th>Gross/mo</th><th>COL/mo</th><th>Surplus</th><th>Eff Tax</th><th>Visa</th></tr></thead><tbody>${rows}</tbody></table>`;
    return;
  }
  const meta = data.meta || {};
  const rows = items.map((pt) => `
    <tr>
      <td>${pt.year}</td>
      <td>${pt.age}</td>
      <td>$${Math.round(pt.net_worth_usd || 0).toLocaleString()}</td>
      <td>$${Math.round(pt.safe_draw_usd || 0).toLocaleString()}/yr</td>
      <td>${pt.fire_done ? '<span class="pos">FI</span>' : '<span class="muted">Accum.</span>'}</td>
    </tr>
  `).join('');
  el.innerHTML = `<div class="muted">FI Progress: ${meta.fi_progress_pct || 0}% · FI Number: ${esc(formatMoney(meta.fi_number))} · Years to FI: ${meta.years_to_fi ?? '--'}</div>
    <table class="data-table"><thead><tr><th>Year</th><th>Age</th><th>Portfolio</th><th>Safe Draw</th><th>Status</th></tr></thead><tbody>${rows}</tbody></table>`;
}

export function renderLegacyPanel(sub, data) {
  const el = $('legacy-content');
  if (!el) return;
  document.querySelectorAll('[data-legacy-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.legacySub === sub);
  });
  if (!data) {
    el.innerHTML = '<div class="muted">Loading legacy…</div>';
    return;
  }
  if (sub === 'hof') {
    const rows = (Array.isArray(data) ? data : []).map((r) => `
      <tr>
        <td class="bold">${esc(r.full_name)}</td>
        <td>${esc(r.birth_country_iso3)}→${esc(r.final_country_iso3)}</td>
        <td>${r.age_years}y</td>
        <td>${esc(formatMoney(r.peak_net_worth))}</td>
        <td>${r.children_count || 0}</td>
        <td>${r.countries_lived || 0}</td>
        <td>${r.businesses_founded || 0}</td>
      </tr>
    `).join('');
    el.innerHTML = `<table class="data-table"><thead><tr><th>Character</th><th>Path</th><th>Age</th><th>Peak NW</th><th>Kids</th><th>Ctry</th><th>Biz</th></tr></thead><tbody>${rows || '<tr><td colspan="7" class="muted">No archived lives in Hall of Fame yet.</td></tr>'}</tbody></table>`;
    return;
  }
  const items = data.items || [];
  if (sub === 'bucket') {
    const rows = items.map((g) => `
      <tr>
        <td class="bold">${esc(g.title)}</td>
        <td>${esc(g.category)}</td>
        <td>${g.completed ? '<span class="pos">Done</span>' : g.selected ? '<span class="accent">Active</span>' : '<span class="muted">-</span>'}</td>
        <td>${esc(g.progress || '')}</td>
      </tr>
    `).join('');
    el.innerHTML = `<table class="data-table"><thead><tr><th>Goal</th><th>Category</th><th>State</th><th>Progress</th></tr></thead><tbody>${rows}</tbody></table>`;
    return;
  }
  const meta = data.meta || {};
  const rows = items.map((a) => `
    <tr>
      <td class="bold">${esc(a.label)}</td>
      <td>${esc(a.country)}</td>
      <td>${esc(formatMoney(a.balance))}</td>
      <td>${esc(a.ytd_text || '')}</td>
    </tr>
  `).join('');
  el.innerHTML = `<div class="muted">Retire Age: ${meta.stat_retire_age || 65} · Contrib: ${meta.contrib_months || 0}m · Est Pension: ${esc(formatMoney(meta.projected_pension))}</div>
    <table class="data-table"><thead><tr><th>Wrapper</th><th>Cty</th><th>Balance</th><th>YTD</th></tr></thead><tbody>${rows || '<tr><td colspan="4" class="muted">No retirement wrappers active.</td></tr>'}</tbody></table>`;
}

export function renderDeathModal(summary, onHeir, onNewLife) {
  const body = $('death-summary-body');
  if (!body) return;
  const meta = (summary && summary.meta) || {};
  const heirs = (summary && summary.items) || [];
  const heirBtns = heirs.filter((h) => h.eligible).map((h) =>
    `<button class="cmd-btn cmd-primary" data-heir-id="${esc(h.entity_id)}" type="button">Continue as ${esc(h.name)} (${esc(h.relation)}, ${h.age_years}y)</button>`
  ).join('');
  body.innerHTML = `
    <div class="bold">${esc(meta.full_name || 'Character')} · Age ${meta.age_years || 0}</div>
    <div class="neg">${esc(meta.death_cause || 'Deceased')}</div>
    <div class="kv-row"><span>Final Net Worth</span><span class="bold">${esc(formatMoney(meta.final_nw))}</span></div>
    <div class="kv-row"><span>Peak Net Worth</span><span class="pos bold">${esc(formatMoney(meta.peak_nw))}</span></div>
    <div class="form-stack divider-top">
      ${heirBtns || '<div class="muted">No eligible heirs for succession.</div>'}
      <button id="btn-death-newlife" class="cmd-btn" type="button">Start New Worldline</button>
    </div>
  `;
  body.querySelectorAll('[data-heir-id]').forEach((btn) => {
    btn.addEventListener('click', () => { if (onHeir) onHeir(Number(btn.dataset.heirId)); });
  });
  const newBtn = $('btn-death-newlife');
  if (newBtn && onNewLife) newBtn.addEventListener('click', onNewLife);
}
