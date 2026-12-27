/* Replays, Cryptographic Verification & Offline Tools Modal (EN/RU Localized, Zero Dingbats) */

import { $, state } from './state.js';
import { esc, formatAge, formatMoney, formatReserveDeltaMinor } from './format.js';
import { icon } from './i18n_ui.js';
import type { LicensesResponse, ReplayVerifyReport } from './types/renderers.js';

export function renderReplayVerifyReport(rep: ReplayVerifyReport | null | undefined): void {
  const out = $('replay-verify-out');
  if (!out) return;
  const ru = state.lang === 'ru';
  if (!rep) {
    out.innerHTML = `<p class="muted small-note">${esc(ru ? 'Выберите или вставьте файл повтора (JSON) для побитовой проверки контрольной суммы.' : 'Select or paste a deterministic replay.json bundle to verify bit-exact StateSHA256 parity.')}</p>`;
    return;
  }
  const ok = Boolean(rep.verified);
  const exp = rep.expected || {};
  const act = rep.actual || {};
  const shaMatch = Boolean(ok && exp.state_sha256 && exp.state_sha256 === act.state_sha256);
  const shaShort = (act.state_sha256 || exp.state_sha256 || '').slice(0, 16);
  const nwObj = act.net_worth || exp.net_worth || null;
  const sampleReserve = state.bundle && state.bundle.overview && state.bundle.overview.net_worth_reserve;
  const finalNwTxt = nwObj
    ? formatMoney(nwObj)
    : formatReserveDeltaMinor(Number(act.net_worth_usd ?? exp.net_worth_usd ?? 0), sampleReserve).replace(/^\+/, '');
  out.innerHTML = `
    <div class="replay-report ${ok ? 'is-ok' : 'is-err'}">
      <div class="section-header-row">
        <strong class="${ok ? 'pos' : 'neg'}">${icon(ok ? 'check' : 'alert', 'ico-xs')} ${esc(ok ? (ru ? 'ПРОВЕРКА ПРОЙДЕНА' : 'VERIFIED OK') : (ru ? 'РАСХОЖДЕНИЕ' : 'VERIFICATION MISMATCH'))}</strong>
        <span class="muted small-note">v${esc(rep.sim_version || '4.3.0')}</span>
      </div>
      ${rep.error ? `<div class="neg small-note">${esc(rep.error)}</div>` : ''}
      <div class="kv-row"><span>${esc(ru ? 'Выполнено команд' : 'Commands Played')}</span><span class="bold num">${esc(String(rep.commands_played ?? 0))}</span></div>
      <div class="kv-row"><span>${esc(ru ? 'Финальный месяц и возраст' : 'Final Month & Age')}</span><span class="bold num">${esc(String(act.final_tick ?? exp.final_tick ?? 0))} · ${esc(formatAge(act.final_age ?? exp.final_age ?? 0, state.lang))}</span></div>
      <div class="kv-row"><span>${esc(ru ? 'Баланс двойной записи' : 'Ledger Conservation')}</span><span class="${ok ? 'pos' : 'neg'} bold">${esc(ok ? (ru ? 'СБАЛАНСИРОВАН' : 'BALANCED') : (ru ? 'ОШИБКА' : 'CHECK FAILED'))}</span></div>
      <div class="kv-row"><span>${esc(ru ? 'Контрольная сумма' : 'StateSHA256')}</span><span class="${shaMatch ? 'pos' : 'neg'} bold num">${esc(shaMatch ? (ru ? 'СОВПАДАЕТ' : 'MATCH') : (ru ? 'РАСХОЖДЕНИЕ' : 'DIFF'))}${shaShort ? ` · ${esc(shaShort)}…` : ''}</span></div>
      <div class="kv-row"><span>${esc(ru ? 'Итоговый капитал' : 'Final Net Worth')}</span><span class="bold num">${esc(finalNwTxt)}</span></div>
    </div>`;
}

export function renderLicensesModalText(res: LicensesResponse | null | undefined): void {
  const box = $('tools-licenses-out');
  if (!box) return;
  const ru = state.lang === 'ru';
  box.textContent = (res && res.text) ? res.text : (ru ? 'Список лицензий недоступен.' : 'License manifest unavailable.');
  box.classList.remove('hidden');
}
