/* Replays, Cryptographic Verification & Offline Tools Modal (v2.6.0) */

import { $ } from './state.js';
import { esc } from './format.js';

export function renderReplayVerifyReport(rep) {
  const out = $('replay-verify-out');
  if (!out) return;
  if (!rep) {
    out.innerHTML = '<p class="muted">Select or paste a deterministic replay.json bundle to verify bit-exact StateSHA256 parity.</p>';
    return;
  }
  const ok = Boolean(rep.verified);
  const exp = rep.expected || {};
  const act = rep.actual || {};
  const shaMatch = ok && exp.state_sha256 && exp.state_sha256 === act.state_sha256;
  out.innerHTML = `
    <div class="replay-report ${ok ? 'is-ok' : 'is-err'}">
      <div class="section-header-row">
        <strong class="${ok ? 'pos' : 'neg'}">${ok ? '■ VERIFIED OK' : '■ VERIFICATION MISMATCH'}</strong>
        <span class="muted">SimVersion ${esc(rep.sim_version || '2.6.0')}</span>
      </div>
      ${rep.error ? `<div class="neg">${esc(rep.error)}</div>` : ''}
      <div class="kv-row"><span>Commands Played</span><span class="bold">${esc(String(rep.commands_played ?? 0))}</span></div>
      <div class="kv-row"><span>Final Tick / Age</span><span class="bold">t${esc(String(act.final_tick ?? exp.final_tick ?? 0))} · Age ${esc(String(act.final_age ?? exp.final_age ?? 0))}</span></div>
      <div class="kv-row"><span>Ledger Conservation</span><span class="pos bold">${ok ? 'BALANCED' : 'CHECK FAILED'}</span></div>
      <div class="kv-row"><span>StateSHA256</span><span class="${shaMatch ? 'pos' : 'neg'} bold">${shaMatch ? 'MATCH' : 'DIFF'} (${esc((act.state_sha256 || exp.state_sha256 || '').slice(0, 16))}…)</span></div>
      <div class="kv-row"><span>Final Net Worth (USD)</span><span class="bold">$${Number((act.net_worth_usd ?? exp.net_worth_usd ?? 0) / 100).toLocaleString()}</span></div>
    </div>`;
}

export function renderLicensesModalText(res) {
  const box = $('tools-licenses-out');
  if (!box) return;
  box.textContent = (res && res.text) ? res.text : 'License manifest unavailable.';
  box.classList.remove('hidden');
}
