/* Pure DOM-free formatting, RPC dedup, and input-guard utilities (unit-tested via node --test) */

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
  const sym = (sampleMoney && sampleMoney.display && sampleMoney.display.symbol) ||
    (sampleMoney && sampleMoney.symbol) || '$';
  return `${neg ? '-' : '+'}${sym}${wholeStr}`;
}

export function formatMoney(money) {
  if (!money) return '--';
  if (money.display && money.display.formatted) {
    return money.display.formatted;
  }
  return money.formatted || '--';
}

export function formatNominalMoney(money) {
  if (!money) return '--';
  return money.formatted || '--';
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
