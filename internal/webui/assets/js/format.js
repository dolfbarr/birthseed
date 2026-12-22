/* Pure DOM-free formatting, currency glyph fallback, RPC error formatting, dedup & input-guard utilities */

// Replace the 5 script-locked currency symbols that lack glyphs in standard Linux/Electron fonts
// so users never see `.notdef` tofu boxes (▯0.00) without modifying world_earth.yaml.
const SCRIPT_LOCKED_CURRENCY_MAP = [
  ['\u060b', 'AFN '], // ؋ Afghan Afghani
  ['\u09f3', 'BDT '], // ৳ Bangladeshi Taka
  ['\ufdfc', 'IRR '], // ﷼ Iranian/Yemeni Rial
  ['\u17db', 'KHR '], // ៛ Cambodian Riel
  ['\u058f', 'AMD '], // ֏ Armenian Dram
];

export function sanitizeCurrencyDisplay(str) {
  let out = String(str ?? '');
  for (const [glyph, code] of SCRIPT_LOCKED_CURRENCY_MAP) {
    if (out.includes(glyph)) {
      out = out.split(glyph).join(code);
    }
  }
  return out;
}

export function uuidKey() {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `bs-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

export function safeBigInt(money) {
  if (!money || typeof money.minor_units !== 'string' || !money.minor_units) {
    return 0n;
  }
  try {
    return BigInt(money.minor_units);
  } catch {
    return 0n;
  }
}

export function formatBigIntMinor(minorBigInt, sampleMoney) {
  const neg = minorBigInt < 0n;
  const abs = neg ? -minorBigInt : minorBigInt;
  const whole = abs / 100n;
  const wholeStr = whole.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',');
  const rawSym = (sampleMoney && sampleMoney.display && sampleMoney.display.symbol) ||
    (sampleMoney && sampleMoney.symbol) || '$';
  const sym = sanitizeCurrencyDisplay(rawSym);
  return `${neg ? '-' : '+'}${sym}${wholeStr}`;
}

export function formatMoney(money) {
  if (!money) return '--';
  if (money.display && money.display.formatted) {
    return sanitizeCurrencyDisplay(money.display.formatted);
  }
  return sanitizeCurrencyDisplay(money.formatted || '--');
}

export function formatNominalMoney(money) {
  if (!money) return '--';
  return sanitizeCurrencyDisplay(money.formatted || '--');
}

export function deflateAmountToReal2026(minor, deflator) {
  const n = Number(minor || 0);
  const d = Number(deflator || 1);
  if (!Number.isFinite(n) || !Number.isFinite(d) || d <= 0) return n;
  return Math.round(n / d);
}

export function playSpeedDelayMs(speed) {
  switch (Number(speed)) {
    case 2: return 325;
    case 4: return 160;
    case 8: return 80;
    case 16: return 40;
    default: return 650;
  }
}

export function meter4(val) {
  const filled = Math.max(0, Math.min(4, Math.round((val || 0) / 25)));
  return '█'.repeat(filled) + '░'.repeat(4 - filled);
}

export function esc(str) {
  return String(str ?? '').replace(/[&<>"']/g, (ch) => (
    { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]
  ));
}

export function formatAge(years, lang = 'en') {
  const n = Math.max(0, Math.floor(Number(years || 0)));
  if (lang === 'ru') {
    const mod100 = n % 100;
    const mod10 = n % 10;
    if (mod100 >= 11 && mod100 <= 14) return `${n} лет`;
    if (mod10 === 1) return `${n} год`;
    if (mod10 >= 2 && mod10 <= 4) return `${n} года`;
    return `${n} лет`;
  }
  return `${n}y`;
}

export function formatMonths(months, lang = 'en') {
  const n = Math.max(0, Math.floor(Number(months || 0)));
  return lang === 'ru' ? `${n} мес.` : `${n}m`;
}

// Human-readable RPC error formatter — NEVER exposes raw expected_seq, (-32001)/(-32002), or [missing:] to users.
export function formatRPCError(err, lang = 'en') {
  const ru = lang === 'ru';
  if (!err) return ru ? 'Не удалось выполнить действие.' : 'Action could not be completed.';
  const code = typeof err === 'object' ? Number(err.code || 0) : 0;
  let raw = typeof err === 'string' ? err : String(err.rawMessage || err.message || '');
  raw = raw.replace(/\s*\(-32\d{3}\)\s*$/g, '').trim();

  if (code === -32002 || code === -32004 || /expected_seq\s+\d+\s*!=\s*head_seq/i.test(raw)) {
    return ru
      ? 'Состояние синхронизировано с сервером. Повторите действие.'
      : 'Session state synchronized. Please try again.';
  }
  if (code === -32003 || /interrupt pending/i.test(raw)) {
    return ru
      ? 'Сначала примите текущее решение.'
      : 'Resolve the pending decision first.';
  }
  if (code === -32005 || /ironman/i.test(raw)) {
    return ru
      ? 'Недоступно в режиме «Железная воля».'
      : 'Not available in Ironman mode.';
  }
  if (!raw || raw.includes('[missing:')) {
    return ru
      ? 'Это действие сейчас недоступно для персонажа.'
      : 'This action is currently unavailable.';
  }
  return sanitizeCurrencyDisplay(raw);
}

export function mergeChronicleUnique(olderEntries, existingEntries) {
  const merged = (olderEntries || []).concat(existingEntries || []);
  const seen = new Set();
  return merged.filter((e) => {
    if (!e || seen.has(e.seq)) return false;
    seen.add(e.seq);
    return true;
  });
}

// Returns 'skip' when delta was already applied via direct RPC, 'resync' on sequence gap, or 'apply' for foreign/live push.
export function classifyTickDeltaPush(delta, headSeq, advanceInFlight) {
  if (!delta) return 'skip';
  if (advanceInFlight) return 'skip';
  if (delta.to_seq <= headSeq) return 'skip';
  if (delta.from_seq !== headSeq) return 'resync';
  return 'apply';
}

export function nextReconnectDelay(currentDelay, maxDelay = 30000) {
  const cur = Math.max(250, Number(currentDelay || 1000));
  return Math.min(cur * 2, maxDelay);
}

export function shouldIgnoreGlobalShortcut(targetTagName, hasOpenDialog) {
  if (hasOpenDialog) return true;
  const tag = String(targetTagName || '').toUpperCase();
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
}

// Content-shaped animated Skeleton Loaders (reduced-motion safe via CSS)
export function renderSkeleton(variant = 'kpi-table') {
  if (variant === 'profile') {
    return `
      <div class="skeleton-stack" aria-busy="true" aria-label="Loading">
        <div class="card-grid-2">
          <div class="skeleton-card"><div class="skeleton-line sk-w-45 sk-h-lg"></div><div class="skeleton-line sk-w-80"></div><div class="skeleton-line sk-w-65"></div><div class="skeleton-line sk-w-90"></div></div>
          <div class="skeleton-card"><div class="skeleton-line sk-w-45 sk-h-lg"></div><div class="skeleton-line sk-w-90"></div><div class="skeleton-line sk-w-75"></div><div class="skeleton-line sk-w-85"></div></div>
        </div>
      </div>`;
  }
  if (variant === 'map') {
    return `
      <div class="skeleton-stack" aria-busy="true" aria-label="Loading">
        <div class="skeleton-card skeleton-map-box"></div>
        <div class="skeleton-kpi-grid"><div class="skeleton-kpi"></div><div class="skeleton-kpi"></div><div class="skeleton-kpi"></div><div class="skeleton-kpi"></div></div>
      </div>`;
  }
  if (variant === 'cards') {
    return `
      <div class="skeleton-stack" aria-busy="true" aria-label="Loading">
        <div class="card-grid-2">
          <div class="skeleton-card"><div class="skeleton-line sk-w-60 sk-h-lg"></div><div class="skeleton-line sk-w-90"></div><div class="skeleton-line sk-w-70"></div></div>
          <div class="skeleton-card"><div class="skeleton-line sk-w-50 sk-h-lg"></div><div class="skeleton-line sk-w-85"></div><div class="skeleton-line sk-w-65"></div></div>
        </div>
      </div>`;
  }
  return `
    <div class="skeleton-stack" aria-busy="true" aria-label="Loading">
      <div class="skeleton-kpi-grid"><div class="skeleton-kpi"></div><div class="skeleton-kpi"></div><div class="skeleton-kpi"></div><div class="skeleton-kpi"></div></div>
      <div class="skeleton-card">
        <div class="skeleton-line sk-w-35 sk-h-lg"></div>
        <div class="skeleton-line sk-w-100"></div>
        <div class="skeleton-line sk-w-95"></div>
        <div class="skeleton-line sk-w-85"></div>
      </div>
    </div>`;
}

// Inline zero-layout-shift button loading spinner helper
export function setButtonLoading(btn, loading) {
  if (!btn || typeof btn !== 'object') return;
  if (loading) {
    if (btn.dataset && btn.dataset.bsLoading === '1') return;
    if (btn.dataset) btn.dataset.bsLoading = '1';
    btn.disabled = true;
    btn.setAttribute('aria-busy', 'true');
    btn.classList.add('is-loading');
  } else {
    if (btn.dataset) delete btn.dataset.bsLoading;
    btn.disabled = false;
    btn.removeAttribute('aria-busy');
    btn.classList.remove('is-loading');
  }
}
