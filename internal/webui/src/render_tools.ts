/* Replays, Cryptographic Verification & Offline Tools Modal (EN/RU Localized, Zero Dingbats) */

import { $, state } from './state.js';
import { esc, formatAge, formatMoney, formatReserveDeltaMinor } from './format.js';
import { icon } from './i18n_ui.js';
import { kvRow } from './ui_kit.js';
import { TW, cx } from './tw_classes.js';
import type { LicensesResponse, ReplayVerifyReport } from './types/renderers.js';

export function renderReplayVerifyReport(rep: ReplayVerifyReport | null | undefined): void {
  const out = $('replay-verify-out');
  if (!out) return;
  const ru = state.lang === 'ru';
  if (!rep) {
    out.innerHTML = `<p class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Выберите или вставьте файл повтора (JSON) для побитовой проверки контрольной суммы.' : 'Select or paste a deterministic replay.json bundle to verify bit-exact StateSHA256 parity.')}</p>`;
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
    <div class="${cx(TW.replayReport, ok ? 'is-ok' : 'is-err')}">
      <div class="${TW.sectionHeaderRow}">
        <strong class="${ok ? TW.pos : TW.neg}">${icon(ok ? 'check' : 'alert', TW.icoXs)} ${esc(ok ? (ru ? 'ПРОВЕРКА ПРОЙДЕНА' : 'VERIFIED OK') : (ru ? 'РАСХОЖДЕНИЕ' : 'VERIFICATION MISMATCH'))}</strong>
        <span class="${cx(TW.muted, TW.smallNote)}">v${esc(rep.sim_version || '4.8.0')}</span>
      </div>
      ${rep.error ? `<div class="${cx(TW.neg, TW.smallNote)}">${esc(rep.error)}</div>` : ''}
      ${kvRow({ label: ru ? 'Выполнено команд' : 'Commands Played', valueHtml: `<span class="${cx(TW.bold, TW.num)}">${esc(String(rep.commands_played ?? 0))}</span>` })}
      ${kvRow({ label: ru ? 'Финальный месяц и возраст' : 'Final Month & Age', valueHtml: `<span class="${cx(TW.bold, TW.num)}">${esc(String(act.final_tick ?? exp.final_tick ?? 0))} · ${esc(formatAge(act.final_age ?? exp.final_age ?? 0, state.lang))}</span>` })}
      ${kvRow({ label: ru ? 'Баланс двойной записи' : 'Ledger Conservation', valueHtml: `<span class="${cx(ok ? TW.pos : TW.neg, TW.bold)}">${esc(ok ? (ru ? 'СБАЛАНСИРОВАН' : 'BALANCED') : (ru ? 'ОШИБКА' : 'CHECK FAILED'))}</span>` })}
      ${kvRow({ label: ru ? 'Контрольная сумма' : 'StateSHA256', valueHtml: `<span class="${cx(shaMatch ? TW.pos : TW.neg, TW.bold, TW.num)}">${esc(shaMatch ? (ru ? 'СОВПАДАЕТ' : 'MATCH') : (ru ? 'РАСХОЖДЕНИЕ' : 'DIFF'))}${shaShort ? ` · ${esc(shaShort)}…` : ''}</span>` })}
      ${kvRow({ label: ru ? 'Итоговый капитал' : 'Final Net Worth', valueHtml: `<span class="${cx(TW.bold, TW.num)}">${esc(finalNwTxt)}</span>` })}
    </div>`;
}

export function renderLicensesModalText(res: LicensesResponse | null | undefined): void {
  const box = $('tools-licenses-out');
  if (!box) return;
  const ru = state.lang === 'ru';
  box.textContent = (res && res.text) ? res.text : (ru ? 'Список лицензий недоступен.' : 'License manifest unavailable.');
  box.classList.remove('hidden');
}
