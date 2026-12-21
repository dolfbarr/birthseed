/* BIRTHSEED Desktop Companion Thin Client (strictly over v2.0.0 wire JSON-RPC 2.0 / WebSocket) */
(() => {
  'use strict';

  const THEMES = ['obsidian', 'light', 'okabe-ito'];
  const UI_COPY = {
    en: {
      dossier: 'CHARACTER DOSSIER',
      cashflow: 'CASHFLOW & CAPITAL',
      trajectory: 'TRAJECTORY (SVG)',
      markets: 'MARKETS SNAPSHOT',
      vitals: 'VITAL DIAGNOSTICS',
      kinship: 'KINSHIP & LEGACY',
      branches: 'TIMELINE DAG',
      opps: 'OPPORTUNITIES',
      tabBook: 'Life Book',
      tabChron: 'Chronicle',
      tabMkts: 'Markets',
      tabWorld: 'World',
      cfCash: 'Cash',
      cfIn: 'Income/mo',
      cfOut: 'Expenses/mo',
      cfNet: 'Net/mo',
      cfEq: 'Portfolio',
      cfDebt: 'Debt',
      noContacts: 'No close contacts recorded yet.',
      noOpps: 'No active opportunities right now.',
      noChapters: 'Advance time to generate the first chapter of your Literary Life Book.',
      hotkeys: '[Space] +1m · [B] Book/Log · [/] Actions · [T] DAG · [F2] Settings',
    },
    ru: {
      dossier: 'ДОСЬЕ ПЕРСОНАЖА',
      cashflow: 'КЭШФЛОУ И КАПИТАЛ',
      trajectory: 'ТРАЕКТОРИЯ (SVG)',
      markets: 'СВОДКА РЫНКОВ',
      vitals: 'ДИАГНОСТИКА ВИТАЛОВ',
      kinship: 'СЕМЬЯ И НАСЛЕДИЕ',
      branches: 'ВЕТКИ ВРЕМЕНИ',
      opps: 'ВОЗМОЖНОСТИ',
      tabBook: 'Книга жизни',
      tabChron: 'Хроника',
      tabMkts: 'Рынки',
      tabWorld: 'Мир',
      cfCash: 'Наличные',
      cfIn: 'Доход/мес',
      cfOut: 'Расход/мес',
      cfNet: 'Чистый/мес',
      cfEq: 'Портфель',
      cfDebt: 'Долг',
      noContacts: 'Близких контактов пока нет.',
      noOpps: 'Активных предложений сейчас нет.',
      noChapters: 'Продвиньте время, чтобы сформировать первую главу Книги Жизни.',
      hotkeys: '[Space] +1м · [B] Книга/Лог · [/] Действия · [T] Ветки · [F2] Настройки',
    },
  };

  const state = {
    nextRpcId: 1,
    ws: null,
    wsReady: false,
    wsReconnectDelay: 1000,
    wsReconnectTimer: null,
    pending: new Map(),
    headSeq: 0,
    timelineId: 'main',
    lang: 'en',
    theme: 'obsidian',
    displayCurrency: 'local',
    units: 'metric',
    bundle: null,
    book: null,
    chapterIdx: 0,
    activeTab: 'book',
    commands: [],
    selectedCmd: '',
    chronicleBefore: 0,
    historyPts: [],
  };

  const $ = (id) => document.getElementById(id);

  function uuidKey() {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
      return crypto.randomUUID();
    }
    return `bs-${Date.now()}-${Math.random().toString(16).slice(2)}`;
  }

  function safeBigInt(money) {
    if (!money || typeof money.minor_units !== 'string' || !money.minor_units) {
      return 0n;
    }
    try {
      return BigInt(money.minor_units);
    } catch {
      return 0n;
    }
  }

  function formatBigIntMinor(minorBigInt, sampleMoney) {
    const neg = minorBigInt < 0n;
    const abs = neg ? -minorBigInt : minorBigInt;
    const whole = abs / 100n;
    const wholeStr = whole.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',');
    const sym = (sampleMoney && sampleMoney.display && sampleMoney.display.symbol) ||
      (sampleMoney && sampleMoney.symbol) || '$';
    return `${neg ? '-' : '+'}${sym}${wholeStr}`;
  }

  function formatMoney(money) {
    if (!money) return '--';
    if (money.display && money.display.formatted) {
      return money.display.formatted;
    }
    return money.formatted || '--';
  }

  function showToast(msg, isErr = false) {
    const bar = $('toast-bar');
    if (!bar) return;
    bar.textContent = msg;
    bar.style.color = isErr ? 'var(--negative)' : 'var(--accent)';
    bar.classList.add('visible');
    clearTimeout(bar._timer);
    bar._timer = setTimeout(() => bar.classList.remove('visible'), 4000);
  }

  function meter4(val) {
    const filled = Math.max(0, Math.min(4, Math.round((val || 0) / 25)));
    return '█'.repeat(filled) + '░'.repeat(4 - filled);
  }

  function setTheme(theme) {
    const norm = THEMES.includes(theme) ? theme : 'obsidian';
    state.theme = norm;
    document.documentElement.setAttribute('data-theme', norm);
    const label = norm === 'obsidian' ? 'Obsidian' : norm === 'light' ? 'Light' : 'Okabe-Ito';
    $('btn-theme').textContent = label;
    $('set-theme').value = norm;
  }

  function rejectPendingRPCs(reason) {
    for (const [id, entry] of state.pending.entries()) {
      clearTimeout(entry.timer);
      entry.reject(new Error(reason));
      state.pending.delete(id);
    }
  }

  async function rpc(method, params = {}) {
    if (state.ws && state.wsReady && state.ws.readyState === WebSocket.OPEN) {
      return new Promise((resolve, reject) => {
        const id = state.nextRpcId++;
        const timer = setTimeout(() => {
          state.pending.delete(id);
          reject(new Error(`RPC timeout: ${method}`));
        }, 15000);
        state.pending.set(id, { resolve, reject, timer });
        state.ws.send(JSON.stringify({ jsonrpc: '2.0', id, method, params }));
      });
    }
    const id = state.nextRpcId++;
    const res = await fetch('/rpc', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ jsonrpc: '2.0', id, method, params }),
    });
    const body = await res.json();
    if (body.error) {
      throw new Error(`${body.error.message} (${body.error.code})`);
    }
    return body.result;
  }

  function connectWS() {
    clearTimeout(state.wsReconnectTimer);
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const ws = new WebSocket(`${proto}//${location.host}/ws`, ['birthseed-v1']);
    state.ws = ws;
    ws.addEventListener('open', () => {
      state.wsReady = true;
      state.wsReconnectDelay = 1000;
      $('ws-status').textContent = 'WS: LIVE';
      $('ws-status').className = 'pill pos';
    });
    ws.addEventListener('close', () => {
      state.wsReady = false;
      rejectPendingRPCs('WebSocket disconnected');
      $('ws-status').textContent = 'HTTP FALLBACK';
      $('ws-status').className = 'pill warn';
      const delay = state.wsReconnectDelay;
      state.wsReconnectDelay = Math.min(state.wsReconnectDelay * 2, 30000);
      state.wsReconnectTimer = setTimeout(() => connectWS(), delay);
    });
    ws.addEventListener('error', () => {
      state.wsReady = false;
    });
    ws.addEventListener('message', (ev) => {
      let frame;
      try {
        frame = JSON.parse(ev.data);
      } catch {
        return;
      }
      if (frame.id !== undefined && state.pending.has(frame.id)) {
        const { resolve, reject, timer } = state.pending.get(frame.id);
        clearTimeout(timer);
        state.pending.delete(frame.id);
        if (frame.error) {
          reject(new Error(`${frame.error.message} (${frame.error.code})`));
        } else {
          resolve(frame.result);
        }
        return;
      }
      if (frame.method === 'sim.tick_delta' && frame.params) {
        handleTickDeltaPush(frame.params);
      }
    });
  }

  async function handleTickDeltaPush(delta) {
    if (delta.from_seq !== state.headSeq && delta.to_seq !== state.headSeq) {
      await resync();
      return;
    }
    state.headSeq = delta.to_seq;
    recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
    await refreshBundle();
  }

  function recordTrajectoryPoint(tick, date, nwMinorBigInt, health, stress) {
    const nwMajor = Number(nwMinorBigInt) / 100.0;
    const prev = state.historyPts[state.historyPts.length - 1];
    if (prev && prev.tick === tick) {
      prev.nw = nwMajor;
      prev.hp = health;
      prev.st = stress;
      return;
    }
    state.historyPts.push({ tick, date, nw: nwMajor, hp: health, st: stress });
    if (state.historyPts.length > 60) {
      state.historyPts.shift();
    }
  }

  async function bootstrap() {
    connectWS();
    const hello = await rpc('session.hello');
    state.headSeq = hello.head_seq || 0;
    state.timelineId = hello.active_timeline_id || 'main';
    state.lang = (hello.prefs && hello.prefs.lang) || 'en';
    state.displayCurrency = (hello.prefs && hello.prefs.display_currency) || 'local';
    state.units = (hello.prefs && hello.prefs.units) || 'metric';
    const qp = new URLSearchParams(location.search);
    const reqTheme = qp.get('theme');
    const reqLang = qp.get('lang');
    const reqTab = qp.get('tab');
    setTheme(reqTheme || (hello.prefs && hello.prefs.theme) || 'obsidian');
    if (reqLang && (reqLang === 'en' || reqLang === 'ru') && reqLang !== state.lang) {
      state.lang = reqLang;
      await rpc('session.set_prefs', { lang: reqLang, theme: state.theme });
    }
    if (reqTab && ['book', 'chronicle', 'markets', 'world'].includes(reqTab)) {
      switchCenterTab(reqTab);
    }
    $('footer-version').textContent = `BIRTHSEED Desktop v${hello.sim_version}`;
    $('footer-pack-info').textContent = `wire v${hello.wire_version} · ${(hello.pack_sim_hash || '').slice(0, 8)}`;

    const cat = await rpc('commands.catalog');
    state.commands = (cat && cat.commands) || [];
    renderCommandCatalog('');

    await resync();
  }

  async function resync() {
    const res = await rpc('sim.resync', { lang: state.lang });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || 'main';
    state.bundle = res.workstation;
    if (state.bundle && state.bundle.overview) {
      const ov = state.bundle.overview;
      recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
    }
    await refreshBook();
    renderAll();
  }

  async function refreshBundle() {
    state.bundle = await rpc('query.workstation_bundle', { lang: state.lang });
    if (state.bundle && state.bundle.overview) {
      const ov = state.bundle.overview;
      recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
    }
    await refreshBook();
    renderAll();
  }

  async function refreshBook() {
    try {
      const res = await rpc('export.biography', { lang: state.lang, format: 'json', scope: 'actor', voice: 'auto' });
      state.book = res.book || null;
      if (state.book && state.book.chapters && state.book.chapters.length > 0) {
        if (state.chapterIdx >= state.book.chapters.length) {
          state.chapterIdx = state.book.chapters.length - 1;
        }
      } else {
        state.chapterIdx = 0;
      }
    } catch {
      state.book = null;
    }
  }

  function renderAll() {
    if (!state.bundle) return;
    const b = state.bundle;
    const ov = b.overview || {};
    const copy = UI_COPY[state.lang] || UI_COPY.en;

    $('lbl-dossier').textContent = copy.dossier;
    $('lbl-cashflow').textContent = copy.cashflow;
    $('lbl-trajectory').textContent = copy.trajectory;
    $('lbl-markets').textContent = copy.markets;
    $('lbl-vitals').textContent = copy.vitals;
    $('lbl-kinship').textContent = copy.kinship;
    $('lbl-branches').textContent = copy.branches;
    $('lbl-opps').textContent = copy.opps;
    $('tab-book').textContent = copy.tabBook;
    $('tab-chronicle').textContent = copy.tabChron;
    $('tab-markets').textContent = copy.tabMkts;
    $('tab-world').textContent = copy.tabWorld;
    $('lbl-cf-cash').textContent = copy.cfCash;
    $('lbl-cf-in').textContent = copy.cfIn;
    $('lbl-cf-out').textContent = copy.cfOut;
    $('lbl-cf-net').textContent = copy.cfNet;
    $('lbl-cf-eq').textContent = copy.cfEq;
    $('lbl-cf-debt').textContent = copy.cfDebt;
    $('footer-hotkeys').textContent = copy.hotkeys;
    $('btn-lang').textContent = state.lang.toUpperCase();
    $('set-lang').value = state.lang;
    $('set-currency').value = state.displayCurrency;
    $('set-units').value = state.units;
    $('footer-seq').textContent = `seq ${state.headSeq}`;
    $('badge-timeline').textContent = state.timelineId;

    // Top HUD telemetry
    $('hud-identity').textContent = `${ov.date || '--'} · Age ${ov.age_years ?? 0} · ${ov.city_name || '--'}, ${ov.country_iso3 || '--'}`;
    const hp = Math.round(ov.health || 0);
    const st = Math.round(ov.stress || 0);
    $('hud-hp-meter').textContent = meter4(hp);
    $('hud-hp-meter').className = `meter ${hp >= 60 ? 'pos' : hp >= 35 ? 'warn' : 'neg'}`;
    $('hud-hp-val').textContent = String(hp);
    $('hud-st-meter').textContent = meter4(st);
    $('hud-st-meter').className = `meter ${st >= 78 ? 'neg' : st >= 55 ? 'warn' : 'pos'}`;
    $('hud-st-val').textContent = String(st);
    $('hud-bw-val').textContent = `${ov.bandwidth_used ?? 0}/${ov.bandwidth_total ?? 100}`;
    $('hud-nw-val').textContent = formatMoney(ov.net_worth_reserve);

    // Left Dossier
    $('dossier-name').textContent = ov.full_name || '--';
    $('dossier-sub').textContent = `${ov.career_title || 'Unemployed / Student'} · ${ov.city_name || '--'}`;
    $('dossier-meta').textContent = `Lifestyle: [${ov.lifestyle_tier || 'standard'}] · Housing: [${ov.housing_mode || 'default'}]`;
    document.querySelectorAll('.focus-pill').forEach((btn) => {
      btn.classList.toggle('active', btn.dataset.focus === ov.focus);
    });

    // Cashflow (BigInt net calculation without >2^53 Number truncation)
    $('cf-cash').textContent = formatMoney(ov.cash_local);
    $('cf-in').textContent = formatMoney(ov.monthly_income);
    $('cf-out').textContent = formatMoney(ov.monthly_expenses);
    const netMinor = safeBigInt(ov.monthly_income) - safeBigInt(ov.monthly_expenses);
    $('cf-net').textContent = formatBigIntMinor(netMinor, ov.cash_local || ov.monthly_income);
    $('cf-net').className = `bold ${netMinor >= 0n ? 'pos' : 'neg'}`;
    const pf = b.portfolio || {};
    $('cf-equity').textContent = formatMoney(pf.total_equity_value);
    $('cf-debt').textContent = formatMoney(pf.total_debt_reserve);
    if (Array.isArray(pf.wealth_trajectory) && pf.wealth_trajectory.length > state.historyPts.length) {
      state.historyPts = pf.wealth_trajectory.slice(-60).map((pt) => ({
        tick: pt.tick,
        date: pt.label || '',
        nw: Number(pt.value || 0),
        hp: Number(ov.health || 0),
        st: Number(ov.stress || 0),
      }));
    }

    renderTrajectorySVG();
    renderMiniMarkets(b.markets || []);
    renderInterrupts(b.interrupts || []);
    renderBook();
    renderChronicle(b.chronicle || []);
    renderFullMarkets(pf, b.markets || []);
    renderWorld(b.countries || []);
    renderVitals(b.vital_status || {});
    renderKinship(b.contacts || [], copy);
    renderTimelines(b.timelines || []);
    renderOpportunities(b.opportunities || [], copy);
    renderScenarioOptions(b.scenarios || []);
  }

  function renderTrajectorySVG() {
    const wrap = $('svg-chart-wrap');
    const pts = state.historyPts;
    if (!pts.length) {
      wrap.innerHTML = '<div class="muted">No telemetry yet</div>';
      return;
    }
    const w = 280;
    const h = 90;
    const pad = 6;
    const xs = (i) => pts.length === 1 ? w / 2 : pad + (i / (pts.length - 1)) * (w - pad * 2);
    const nwVals = pts.map((p) => p.nw);
    const minNW = Math.min(...nwVals);
    const maxNW = Math.max(...nwVals, minNW + 1);
    const yNW = (v) => h - pad - ((v - minNW) / (maxNW - minNW)) * (h - pad * 2);
    const yPct = (v) => h - pad - (Math.max(0, Math.min(100, v)) / 100) * (h - pad * 2);

    const poly = (fn) => pts.map((p, i) => `${xs(i).toFixed(1)},${fn(p).toFixed(1)}`).join(' ');
    const last = pts[pts.length - 1];
    const lastX = xs(pts.length - 1).toFixed(1);
    const singleLine = pts.length === 1
      ? `<line x1="${pad}" y1="${yNW(last.nw).toFixed(1)}" x2="${w - pad}" y2="${yNW(last.nw).toFixed(1)}" stroke="var(--positive)" stroke-width="2" />
         <line x1="${pad}" y1="${yPct(last.hp).toFixed(1)}" x2="${w - pad}" y2="${yPct(last.hp).toFixed(1)}" stroke="var(--accent)" stroke-width="1.5" />
         <line x1="${pad}" y1="${yPct(last.st).toFixed(1)}" x2="${w - pad}" y2="${yPct(last.st).toFixed(1)}" stroke="var(--warning)" stroke-width="1.5" />`
      : `<polyline fill="none" stroke="var(--positive)" stroke-width="2" points="${poly((p) => yNW(p.nw))}" />
         <polyline fill="none" stroke="var(--accent)" stroke-width="1.5" points="${poly((p) => yPct(p.hp))}" />
         <polyline fill="none" stroke="var(--warning)" stroke-width="1.5" points="${poly((p) => yPct(p.st))}" />`;
    wrap.innerHTML = `
      <svg viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" role="img" aria-label="Wealth, Health, Stress Trajectory">
        <line x1="0" y1="${h / 2}" x2="${w}" y2="${h / 2}" stroke="var(--border)" stroke-width="1" stroke-dasharray="3,3" />
        ${singleLine}
        <circle cx="${lastX}" cy="${yNW(last.nw).toFixed(1)}" r="3" fill="var(--positive)" />
        <circle cx="${lastX}" cy="${yPct(last.hp).toFixed(1)}" r="2.5" fill="var(--accent)" />
        <circle cx="${lastX}" cy="${yPct(last.st).toFixed(1)}" r="2.5" fill="var(--warning)" />
      </svg>`;
  }

  function renderMiniMarkets(markets) {
    const el = $('markets-mini');
    const top = markets.slice(0, 5);
    if (!top.length) {
      el.innerHTML = '<div class="muted">No markets active.</div>';
      return;
    }
    el.innerHTML = top.map((m) => {
      const ch = Number(m.change_1m_pct || 0);
      const cls = ch >= 0 ? 'pos' : 'neg';
      const sign = ch >= 0 ? '+' : '';
      return `<div class="kv-row"><span>${esc(m.ticker || m.sector_id)}</span><span>${esc(formatMoney(m.price))} <span class="${cls}">${sign}${ch.toFixed(1)}%</span></span></div>`;
    }).join('');
  }

  function renderInterrupts(intrs) {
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
      btn.addEventListener('click', () => resolveInterrupt(btn.dataset.intr, btn.dataset.choice));
    });
  }

  function renderBook() {
    const art = $('book-article');
    const copy = UI_COPY[state.lang] || UI_COPY.en;
    const book = state.book;
    if (!book || !book.chapters || !book.chapters.length) {
      $('center-badge').textContent = 'PROLOGUE';
      $('book-footer-left').textContent = 'Chapter 0 of 0 · Auto-Chronicle';
      art.innerHTML = `<h1 class="book-headline">${esc((state.bundle.overview && state.bundle.overview.full_name) || 'Birthseed')}</h1><p class="book-prose">${esc(copy.noChapters)}</p>`;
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

  function renderChronicle(entries) {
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

  function renderFullMarkets(pf, markets) {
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
    const rows = markets.slice(0, 40).map((m) => {
      const ch = Number(m.change_1m_pct || 0);
      const cls = ch >= 0 ? 'pos' : 'neg';
      return `<tr><td>${esc(m.ticker || m.sector_id)}</td><td>${esc(m.name)}</td><td>${esc(m.country_iso3)}</td><td>${esc(formatMoney(m.price))}</td><td class="${cls}">${ch >= 0 ? '+' : ''}${ch.toFixed(2)}%</td><td>${m.held_shares || 0}</td></tr>`;
    }).join('');
    $('markets-full-table').innerHTML = `<table class="data-table"><thead><tr><th>Ticker</th><th>Instrument</th><th>Cty</th><th>Price</th><th>1M %</th><th>Held</th></tr></thead><tbody>${rows}</tbody></table>`;
  }

  function renderWorld(countries) {
    const rows = countries.map((c) => `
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

  function renderVitals(vs) {
    const el = $('vitals-inspector');
    const bars = vs.bars || [];
    el.innerHTML = bars.map((bar) => {
      const pct = bar.max > 0 ? Math.max(0, Math.min(100, (bar.value / bar.max) * 100)) : 0;
      const drivers = (bar.contributors || []).slice(0, 3).map((d) => {
        const sign = d.delta > 0 ? '+' : '';
        const cls = d.direction === 'positive' ? 'pos' : d.direction === 'negative' ? 'neg' : 'muted';
        return `<div class="driver-line"><span>${esc((d.label && d.label.text) || '')}</span><span class="${cls}">${sign}${Number(d.delta || 0).toFixed(1)}</span></div>`;
      }).join('');
      return `
        <div class="vital-card ${esc(bar.status || 'healthy')}">
          <div class="kv-row"><span class="bold">${esc((bar.label && bar.label.text) || bar.id)}</span><span>${Math.round(bar.value || 0)}/${Math.round(bar.max || 100)}</span></div>
          <div class="bar-track"><div class="bar-fill ${esc(bar.status || 'healthy')}" style="width:${pct.toFixed(1)}%"></div></div>
          ${drivers}
        </div>
      `;
    }).join('');
  }

  function renderKinship(contacts, copy) {
    const el = $('kinship-list');
    if (!contacts.length) {
      el.innerHTML = `<div class="muted">${esc(copy.noContacts)}</div>`;
      return;
    }
    el.innerHTML = contacts.slice(0, 8).map((c) => {
      if (!c.alive) {
        return `<div class="neg">† ${esc(c.full_name)} (${esc(c.relation)}${c.death_cause ? ' · ' + esc(c.death_cause) : ''})</div>`;
      }
      const star = c.relation === 'partner' || c.relation === 'spouse' ? '★ ' : '';
      return `<div class="kv-row"><span>${star}${esc(c.full_name)} <span class="muted">(${esc(c.relation)})</span></span><span>${Math.round(c.affinity || 0)}%</span></div>`;
    }).join('');
  }

  function renderTimelines(timelines) {
    const renderInto = (el) => {
      el.innerHTML = timelines.map((t) => {
        const active = t.id === state.timelineId;
        return `<div class="branch-row ${active ? 'active' : ''}">
          <span>${active ? '● ' : '○ '}${esc(t.name || t.id)} <span class="muted">t${t.head_tick}</span></span>
          ${active ? '<span class="accent">ACTIVE</span>' : `<button class="link-btn" data-load-tl="${esc(t.id)}" type="button">[Load]</button>`}
        </div>`;
      }).join('');
      el.querySelectorAll('[data-load-tl]').forEach((btn) => {
        btn.addEventListener('click', () => loadTimeline(btn.dataset.loadTl));
      });
    };
    renderInto($('timeline-dag-list'));
    renderInto($('dlg-timeline-list'));
  }

  function renderOpportunities(opps, copy) {
    const el = $('opps-list');
    if (!opps.length) {
      el.innerHTML = `<div class="muted">${esc(copy.noOpps)}</div>`;
      return;
    }
    el.innerHTML = opps.slice(0, 5).map((o) =>
      `<div class="kv-row"><span>${esc((o.title && o.title.text) || o.kind)}</span><span class="muted">exp t${o.expires_tick}</span></div>`
    ).join('');
  }

  function renderScenarioOptions(scenarios) {
    const sel = $('new-scenario-select');
    if (sel.options.length > 1 || !scenarios.length) return;
    scenarios.forEach((sc) => {
      const opt = document.createElement('option');
      opt.value = sc.id;
      opt.textContent = `${sc.title} (${sc.difficulty})`;
      sel.appendChild(opt);
    });
  }

  function renderCommandCatalog(filter) {
    const q = filter.trim().toLowerCase();
    const list = state.commands.filter((c) => !q || c.type.toLowerCase().includes(q) || c.category.toLowerCase().includes(q));
    const el = $('cmd-list');
    el.innerHTML = list.map((c) =>
      `<button class="cmd-item ${c.type === state.selectedCmd ? 'active' : ''}" data-cmd="${esc(c.type)}" type="button"><span>${esc(c.type)}</span><span class="muted">${esc(c.category)}</span></button>`
    ).join('');
    el.querySelectorAll('.cmd-item').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.selectedCmd = btn.dataset.cmd;
        $('cmd-selected-name').textContent = state.selectedCmd;
        renderCommandCatalog($('cmd-search').value);
        previewSelectedCommand();
      });
    });
  }

  async function previewSelectedCommand() {
    if (!state.selectedCmd) return;
    let payload = {};
    try {
      payload = JSON.parse($('cmd-payload').value || '{}');
    } catch (e) {
      $('cmd-preview-out').textContent = `Invalid JSON payload: ${e.message}`;
      return;
    }
    try {
      const prev = await rpc('sim.preview', { lang: state.lang, type: state.selectedCmd, payload });
      $('cmd-preview-out').textContent = JSON.stringify(prev, null, 2);
    } catch (e) {
      $('cmd-preview-out').textContent = `Preview error: ${e.message}`;
    }
  }

  async function applyCommand(type, payload) {
    try {
      const rec = await rpc('sim.apply', {
        timeline_id: state.timelineId,
        idempotency_key: uuidKey(),
        expected_seq: state.headSeq,
        type,
        payload,
      });
      state.headSeq = rec.new_seq;
      if (rec.notice && rec.notice.text) {
        showToast(rec.notice.text);
      } else {
        showToast(`Executed ${type} (seq ${rec.new_seq})`);
      }
      await refreshBundle();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  async function advanceTicks(ticks) {
    try {
      const delta = await rpc('sim.advance', {
        timeline_id: state.timelineId,
        idempotency_key: uuidKey(),
        expected_seq: state.headSeq,
        ticks,
      });
      state.headSeq = delta.to_seq;
      recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
      if (delta.paused_by_interrupt) {
        showToast('Paused: decision interrupt requires input.');
      }
      await refreshBundle();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  async function resolveInterrupt(intrId, choiceId) {
    await applyCommand('resolve_interrupt', { interrupt_id: intrId, choice_id: choiceId });
  }

  async function forkActive(name) {
    try {
      const meta = await rpc('timeline.fork', { name: name || `Fork @t${state.bundle.overview.tick}` });
      state.timelineId = meta.id;
      showToast(`Forked branch: ${meta.name}`);
      await resync();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  async function loadTimeline(id) {
    try {
      state.historyPts = [];
      const res = await rpc('timeline.load', { timeline_id: id });
      state.headSeq = res.head_seq || 0;
      state.timelineId = res.timeline_id;
      state.bundle = res.workstation;
      showToast(`Loaded branch: ${id}`);
      await refreshBook();
      renderAll();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  async function createTimeline() {
    try {
      const seed = $('new-seed-input').value.trim();
      const scenario = $('new-scenario-select').value;
      state.historyPts = [];
      const res = await rpc('timeline.create', {
        name: scenario ? `Scenario: ${scenario}` : 'New Worldline',
        seed,
        launch: scenario ? { scenario_id: scenario } : {},
      });
      state.headSeq = res.head_seq || 0;
      state.timelineId = res.timeline_id;
      state.bundle = res.workstation;
      $('dlg-timelines').close();
      showToast(`Created timeline ${res.timeline_id}`);
      await refreshBook();
      renderAll();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  async function savePrefs(next) {
    try {
      const prefs = await rpc('session.set_prefs', next);
      state.lang = prefs.lang || state.lang;
      state.displayCurrency = prefs.display_currency || state.displayCurrency;
      state.units = prefs.units || state.units;
      setTheme(prefs.theme || state.theme);
      await resync();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  function switchCenterTab(tab) {
    state.activeTab = tab;
    document.querySelectorAll('.center-tab').forEach((b) => {
      const on = b.dataset.tab === tab;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
    });
    ['book', 'chronicle', 'markets', 'world'].forEach((t) => {
      $(`panel-${t}`).classList.toggle('hidden', t !== tab);
    });
  }

  function esc(str) {
    return String(str ?? '').replace(/[&<>"']/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]));
  }

  function wireEvents() {
    $('btn-step-1').addEventListener('click', () => advanceTicks(1));
    $('btn-step-3').addEventListener('click', () => advanceTicks(3));
    $('btn-step-12').addEventListener('click', () => advanceTicks(12));
    $('btn-resync').addEventListener('click', () => resync());

    $('btn-actions').addEventListener('click', () => $('dlg-actions').showModal());
    $('btn-open-hub-footer').addEventListener('click', () => $('dlg-actions').showModal());
    $('btn-timelines').addEventListener('click', () => $('dlg-timelines').showModal());
    $('btn-settings').addEventListener('click', () => $('dlg-settings').showModal());
    $('btn-fork-quick').addEventListener('click', () => forkActive(''));
    $('btn-fork-submit').addEventListener('click', () => {
      forkActive($('fork-name-input').value.trim());
      $('fork-name-input').value = '';
      $('dlg-timelines').close();
    });
    $('btn-new-timeline').addEventListener('click', () => createTimeline());

    $('btn-theme').addEventListener('click', () => {
      const next = THEMES[(THEMES.indexOf(state.theme) + 1) % THEMES.length];
      setTheme(next);
      savePrefs({ theme: next });
    });
    $('btn-lang').addEventListener('click', () => {
      const next = state.lang === 'en' ? 'ru' : 'en';
      savePrefs({ lang: next });
    });
    $('btn-save-settings').addEventListener('click', () => {
      savePrefs({
        theme: $('set-theme').value,
        lang: $('set-lang').value,
        display_currency: $('set-currency').value,
        units: $('set-units').value,
      });
      $('dlg-settings').close();
    });

    $('btn-view-markets').addEventListener('click', () => switchCenterTab('markets'));
    $('btn-toggle-log').addEventListener('click', () => {
      switchCenterTab(state.activeTab === 'book' ? 'chronicle' : 'book');
    });
    $('btn-prev-chap').addEventListener('click', () => {
      if (state.chapterIdx > 0) {
        state.chapterIdx--;
        renderBook();
      }
    });
    $('btn-next-chap').addEventListener('click', () => {
      if (state.book && state.book.chapters && state.chapterIdx < state.book.chapters.length - 1) {
        state.chapterIdx++;
        renderBook();
      }
    });
    $('btn-export-md').addEventListener('click', async () => {
      try {
        const res = await rpc('export.biography', { lang: state.lang, format: 'md' });
        const blob = new Blob([res.markdown || ''], { type: 'text/markdown' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `birthseed_biography_${state.timelineId}.md`;
        a.click();
        URL.revokeObjectURL(url);
        showToast('Exported biography Markdown.');
      } catch (e) {
        showToast(e.message, true);
      }
    });

    const focusVitals = () => {
      const card = $('lbl-vitals');
      if (card) card.scrollIntoView({ behavior: 'smooth', block: 'center' });
    };
    ['btn-hud-hp', 'btn-hud-st', 'btn-hud-bw'].forEach((id) => {
      const el = $(id);
      if (el) el.addEventListener('click', focusVitals);
    });

    $('btn-chron-more').addEventListener('click', async () => {
      try {
        const page = await rpc('query.chronicle', { lang: state.lang, before_seq: state.chronicleBefore, limit: 40 });
        if (page.entries && page.entries.length) {
          const merged = page.entries.concat(state.bundle.chronicle || []);
          const seen = new Set();
          state.bundle.chronicle = merged.filter((e) => {
            if (!e || seen.has(e.seq)) return false;
            seen.add(e.seq);
            return true;
          });
          renderChronicle(state.bundle.chronicle);
        } else {
          showToast('Reached start of chronicle.');
        }
      } catch (e) {
        showToast(e.message, true);
      }
    });

    document.querySelectorAll('.center-tab').forEach((btn) => {
      btn.addEventListener('click', () => switchCenterTab(btn.dataset.tab));
    });
    document.querySelectorAll('.focus-pill').forEach((btn) => {
      btn.addEventListener('click', () => applyCommand('set_focus', { focus: btn.dataset.focus }));
    });
    document.querySelectorAll('[data-close]').forEach((btn) => {
      btn.addEventListener('click', () => $(btn.dataset.close).close());
    });

    $('cmd-search').addEventListener('input', (e) => renderCommandCatalog(e.target.value));
    $('btn-cmd-preview').addEventListener('click', () => previewSelectedCommand());
    $('btn-cmd-apply').addEventListener('click', async () => {
      if (!state.selectedCmd) return;
      let payload = {};
      try {
        payload = JSON.parse($('cmd-payload').value || '{}');
      } catch (e) {
        showToast(`Invalid JSON: ${e.message}`, true);
        return;
      }
      await applyCommand(state.selectedCmd, payload);
      $('dlg-actions').close();
    });

    // Global keyboard shortcuts (disabled when typing inside inputs or when any <dialog> is open)
    document.addEventListener('keydown', (e) => {
      if (e.target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target.tagName)) return;
      if (document.querySelector('dialog[open]')) return;
      if (e.code === 'Space') { e.preventDefault(); advanceTicks(1); }
      else if (e.code === 'Slash' || e.key === '/') { e.preventDefault(); $('dlg-actions').showModal(); }
      else if (e.code === 'KeyB') { switchCenterTab(state.activeTab === 'book' ? 'chronicle' : 'book'); }
      else if (e.code === 'KeyT') { $('dlg-timelines').showModal(); }
      else if (e.code === 'KeyW') { focusVitals(); }
      else if (e.code === 'F2' || e.key === 'F2') { e.preventDefault(); $('dlg-settings').showModal(); }
    });
  }

  wireEvents();
  bootstrap().catch((e) => showToast(`Connection failed: ${e.message}`, true));
})();
