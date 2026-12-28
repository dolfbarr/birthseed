/* Career Tool Modals: Side Hustle, Creator Channel, Pro Sports, School Track & Commute */

import { state, $ } from '../state.js';
import { formatMoney, formatMonths, esc, displayMajorToNativeMinor } from '../format.js';
import { humanizeEnum } from '../i18n_ui.js';
import {
  confirmDialog,
  ensureModalDialog,
  lockedAction,
  modalFooter,
  openAmountPickerModal,
  resolveText,
  submitModalCommand,
} from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import {
  CANONICAL_SIDE_HUSTLES,
  getActiveDisplayCurrency,
  openLabeledFieldsModal,
  resolveCountryName,
} from './center_shared.js';
import type { MoneyLike } from '../types/app.js';
import type { PanelApplyFn, PanelRecord } from '../types/panels.js';

// SYS-02 / PT-23 / PT-24 / PT-39: Display-First Modals for Side Hustle, Creator Channel, Pro Sports & Commute
export function openCareerToolsModal(
  kind: string,
  ctx: PanelRecord | null | undefined,
  onApply: PanelApplyFn,
): void {
  const dlg = $('dlg-career-modal') as HTMLDialogElement | null;
  const body = $('career-modal-body');
  const foot = $('career-modal-foot');
  const titleEl = $('dlg-career-modal-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const footScope: HTMLElement = foot || body;

  if (kind === 'hustle') {
    const activeHustle = String((ctx && ctx.activeHustle) || '');
    const age = Number((ctx && ctx.age) || 18);
    if (titleEl) titleEl.textContent = ru ? 'Подработка и фриланс' : 'Side Hustle & Freelancing';
    const backendHustles = (ctx && Array.isArray(ctx.sideHustles) && ctx.sideHustles.length)
      ? (ctx.sideHustles as PanelRecord[])
      : null;
    const opts = backendHustles
      ? backendHustles.map((h) => {
          const id = String(h.id || h.hustle_id || '');
          const fb = CANONICAL_SIDE_HUSTLES.find((c) => c.id === id);
          const lbl = resolveText(h.label || h.name || h.title, fb ? (ru ? fb.ru : fb.en) : humanizeEnum(id));
          const desc = resolveText(h.description || h.desc || h.summary, fb ? (ru ? fb.descRu : fb.descEn) : '');
          return {
            id,
            lbl,
            desc,
            eligible: h.eligible !== false,
            error_text: resolveText(h.error_text || h.block_reason, ''),
            bw_cost: Number(h.bw_cost ?? (fb ? fb.bw_cost : 0)),
          };
        }).filter((o) => o.id)
      : CANONICAL_SIDE_HUSTLES.map((c) => ({
          id: c.id,
          lbl: ru ? c.ru : c.en,
          desc: ru ? c.descRu : c.descEn,
          eligible: c.id === 'teen_part_time' ? (age >= 12 && age <= 17) : (age >= 16),
          error_text: c.id === 'teen_part_time' && age > 17
            ? (ru ? 'Только до 17 лет' : 'Ages 12–17 only')
            : '',
          bw_cost: c.bw_cost,
        }));
    const firstEligible = opts.find((o) => o.eligible) || opts[0];
    let chosenHustle = (activeHustle && opts.some((o) => o.id === activeHustle))
      ? activeHustle
      : ((firstEligible && firstEligible.id) || 'gig_delivery');
    const loadWord = ru ? 'Нагрузка' : 'Load';
    const hustleFootHTML = `
          <button class="${btnClass()}" data-close="dlg-career-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          ${activeHustle ? `<button id="btn-modal-stop-hustle" class="${btnClass({ variant: 'danger' })}" type="button">${esc(ru ? 'Остановить подработку' : 'Stop Hustle')}</button>` : ''}
          ${activeHustle && age >= 18 ? `<button id="btn-modal-incorp-hustle" class="${btnClass()}" type="button">${esc(ru ? 'Оформить в бизнес' : 'Incorporate Hustle')}</button>` : ''}
          <button id="btn-modal-save-hustle" class="${btnClass({ variant: 'primary' })}" type="button">${esc(activeHustle ? (ru ? 'Сменить подработку' : 'Switch Hustle') : (ru ? 'Начать подработку' : 'Start Side Hustle'))}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Выберите направление подработки:' : 'Select a side hustle direction:')}</div>
        <div class="${TW.cardGrid2}">
          ${opts.map((o) => `
            <button type="button" class="${cx(TW.launchRegionCard, chosenHustle === o.id && 'selected')}" data-pick-hustle="${esc(o.id)}" aria-pressed="${chosenHustle === o.id ? 'true' : 'false'}"${!o.eligible ? ' disabled' : ''}${o.error_text ? ` title="${esc(o.error_text)}"` : ''}>
              <div class="${TW.kvRow}">
                <strong>${esc(o.lbl)}</strong>
                ${o.bw_cost > 0 ? `<span class="${pillClass()}">${esc(loadWord)} +${Math.round(o.bw_cost)}</span>` : ''}
              </div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(o.desc)}</div>
              ${!o.eligible && o.error_text ? `<div class="${cx(TW.neg, TW.smallNote)}">${esc(o.error_text)}</div>` : ''}
            </button>`).join('')}
        </div>
        ${activeHustle && age >= 18 ? `<label class="${TW.schemaFieldInline}"><input id="modal-incorp-hustle-gm" type="checkbox"> <span>${esc(ru ? 'Нанять управляющего (GM) при оформлении в бизнес' : 'Hire General Manager when incorporating')}</span></label>` : ''}
        ${foot ? '' : modalFooter(hustleFootHTML, '')}
      </div>`;
    if (foot) foot.innerHTML = hustleFootHTML;
    const errEl = body.querySelector<HTMLElement>('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    body.querySelectorAll<HTMLButtonElement>('[data-pick-hustle]').forEach((card) => {
      card.addEventListener('click', () => {
        if (card.disabled) return;
        chosenHustle = card.dataset.pickHustle || 'gig_delivery';
        body.querySelectorAll<HTMLElement>('[data-pick-hustle]').forEach((c) => {
          const on = c.dataset.pickHustle === chosenHustle;
          c.classList.toggle('selected', on);
          c.setAttribute('aria-pressed', on ? 'true' : 'false');
        });
      });
    });
    const saveBtn = footScope.querySelector<HTMLButtonElement>('#btn-modal-save-hustle');
    if (saveBtn && onApply) {
      saveBtn.addEventListener('click', () => void submitModalCommand(dlg, onApply, 'toggle_side_hustle', { hustle_id: chosenHustle }, { errorEl: errEl, submitBtn: saveBtn }));
    }
    const stopBtn = footScope.querySelector<HTMLButtonElement>('#btn-modal-stop-hustle');
    if (stopBtn && onApply) {
      stopBtn.addEventListener('click', async () => {
        const ok = await confirmDialog({
          title: ru ? 'Остановить подработку?' : 'Stop Side Hustle?',
          message: ru ? 'Вы прекратите текущую подработку и потеряете её ежемесячный доход и наработанный прогресс.' : 'You will stop your active side hustle and forfeit its monthly income and momentum.',
          confirmLabel: ru ? 'Остановить' : 'Stop Hustle',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) void submitModalCommand(dlg, onApply, 'toggle_side_hustle', { hustle_id: '' }, { errorEl: errEl, submitBtn: stopBtn });
      });
    }
    const incBtn = footScope.querySelector<HTMLButtonElement>('#btn-modal-incorp-hustle');
    if (incBtn && onApply) {
      incBtn.addEventListener('click', () => {
        const gmChk = body.querySelector<HTMLInputElement>('#modal-incorp-hustle-gm');
        void submitModalCommand(dlg, onApply, 'incorporate_side_hustle', { hire_manager: Boolean(gmChk && gmChk.checked) }, { errorEl: errEl, submitBtn: incBtn });
      });
    }
  } else if (kind === 'school_track') {
    // SA-61: Full 5-track School Track selector with canonical Go enum values & real admission effects.
    const curTrack = String((ctx && ctx.currentTrack) || '').toLowerCase();
    if (titleEl) titleEl.textContent = ru ? 'Профиль старшей школы' : 'Secondary School Track';
    const tracks: readonly [string, string, string][] = [
      ['stem', ru ? 'STEM (Математика и науки)' : 'STEM (Math & Sciences)', ru ? '+8% к поступлению на IT, инженерию, естественные науки и медицину.' : '+8% university admission odds for CS, Engineering, Science & Medicine.'],
      ['economics', ru ? 'Экономика и бизнес' : 'Economics & Business', ru ? '+8% к поступлению на финансы, экономику и менеджмент.' : '+8% university admission odds for Finance, Business & Economics.'],
      ['humanities', ru ? 'Гуманитарный и право' : 'Humanities & Law', ru ? '+8% к поступлению на право, госслужбу, медиа и искусства.' : '+8% university admission odds for Law, Public Policy, Media & Arts.'],
      ['trades', ru ? 'Техникум и ремесло' : 'Vocational & Trades', ru ? '+10% к поступлению в прикладные колледжи и на стажировки.' : '+10% odds for vocational colleges, applied tech & trade apprenticeships.'],
      ['athletics', ru ? 'Спортивный профиль' : 'Athletics Track', ru ? 'Ускоряет рост спортивных навыков и доступ к юношеским лигам.' : 'Boosts athletic progression and competitive youth sports pathways.'],
    ];
    let chosenTrack = tracks.some(([id]) => id === curTrack) ? curTrack : 'stem';
    const trackFootHTML = `
          <button class="${btnClass()}" data-close="dlg-career-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-modal-save-track" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Выбрать профиль' : 'Confirm Track')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Профиль школы влияет на шансы поступления в профильные факультеты вузов и старт карьеры:' : 'Your secondary track boosts admission odds into matching university faculties and career paths:')}</div>
        <div class="${TW.cardGrid2}">
          ${tracks.map(([id, lbl, desc]) => `
            <button type="button" class="${cx(TW.launchRegionCard, chosenTrack === id && 'selected')}" data-pick-track="${esc(id)}" aria-pressed="${chosenTrack === id ? 'true' : 'false'}">
              <strong>${esc(lbl)}</strong>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(desc)}</div>
            </button>`).join('')}
        </div>
        ${foot ? '' : modalFooter(trackFootHTML, '')}
      </div>`;
    if (foot) foot.innerHTML = trackFootHTML;
    const errEl = body.querySelector<HTMLElement>('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    body.querySelectorAll<HTMLElement>('[data-pick-track]').forEach((card) => {
      card.addEventListener('click', () => {
        chosenTrack = card.dataset.pickTrack || 'stem';
        body.querySelectorAll<HTMLElement>('[data-pick-track]').forEach((c) => {
          const on = c.dataset.pickTrack === chosenTrack;
          c.classList.toggle('selected', on);
          c.setAttribute('aria-pressed', on ? 'true' : 'false');
        });
      });
    });
    const saveBtn = footScope.querySelector<HTMLButtonElement>('#btn-modal-save-track');
    if (saveBtn && onApply) {
      saveBtn.addEventListener('click', () => void submitModalCommand(dlg, onApply, 'enroll_education', { kind: 'secondary_track', track: chosenTrack }, { errorEl: errEl, submitBtn: saveBtn }));
    }
  } else if (kind === 'creator') {
    const ch = (ctx && ctx.channel) as PanelRecord | null;
    const niches = ((ctx && ctx.niches) || []) as PanelRecord[];
    const policies = ((ctx && ctx.policies) || []) as PanelRecord[];
    if (titleEl) titleEl.textContent = ru ? 'Настройки медиа-канала' : 'Creator Channel Settings';
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <label class="${TW.fieldLabel}" for="creator-niche-select"><span>${esc(ru ? 'Ниша канала' : 'Channel Niche')}</span>
          <select id="creator-niche-select" class="${TW.selectInput}">
            ${niches.map((n) => `<option value="${esc(n.niche)}"${ch && ch.niche === n.niche ? ' selected' : ''}>${esc(n.label)}</option>`).join('')}
          </select>
        </label>
        <div class="${TW.sectionTitle}">${esc(ru ? 'Политика публикаций и монетизации' : 'Publishing & Monetization Policy')}</div>
        <div class="${TW.actionRow}">
          ${policies.map((pol) => `<button class="${btnClass({ activeToggle: Boolean(pol.current) })}" data-creator-policy="${esc(pol.policy)}" type="button">${esc(pol.label)}</button>`).join('')}
        </div>
        ${foot ? '' : modalFooter(`<button class="${btnClass()}" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`, '')}
      </div>`;
    if (foot) foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
    const errEl = body.querySelector<HTMLElement>('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    body.querySelectorAll<HTMLButtonElement>('[data-creator-policy]').forEach((btn) => btn.addEventListener('click', () => {
      if (!onApply) return;
      const nicheEl = body.querySelector<HTMLSelectElement>('#creator-niche-select');
      void submitModalCommand(dlg, onApply, 'set_creator_channel_policy', { policy: btn.dataset.creatorPolicy, niche: (nicheEl && nicheEl.value) || '' }, { errorEl: errEl, submitBtn: btn });
    }));
  } else if (kind === 'sports') {
    const spMeta = ((ctx && ctx.spMeta) || {}) as PanelRecord;
    const spDiscs = ((ctx && ctx.spDiscs) || []) as PanelRecord[];
    const proLeagues = (spMeta.pro_leagues || []) as PanelRecord[];
    const bg = (spMeta.board_games || null) as PanelRecord | null;
    const fc = (spMeta.favorite_club || null) as PanelRecord | null;
    if (titleEl) titleEl.textContent = ru ? 'Спортивная карьера, Олимпиада и клубы' : 'Pro Sports, Olympics, Go/Chess & Fandom';
    const discSel = spDiscs.map((d) => `<option value="${esc(d.id)}"${spMeta.discipline_id === d.id ? ' selected' : ''}>${esc(resolveText(d.label, String(d.id || '')))} · ${esc(formatMoney(d.camp_fee as MoneyLike | null | undefined))}</option>`).join('');
    const leagueSel = proLeagues.map((pl) => `<option value="${esc(pl.id)}"${spMeta.pro_team_league_id === pl.id ? ' selected' : ''}>${esc(pl.label)}</option>`).join('');
    const cooldownLeft = Number(spMeta.cooldown_months_left || 0);

    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        ${!spMeta.retired ? `
        <div class="${cx(TW.subCard, TW.formStack)}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Индивидуальные дисциплины и Олимпиада' : 'Individual Disciplines & Olympics')}</div>
          <label class="${TW.fieldLabel}" for="sports-discipline-select"><span>${esc(ru ? 'Дисциплина' : 'Discipline')}</span>
            <select id="sports-discipline-select" class="${TW.selectInput}">${discSel}</select>
          </label>
          ${spMeta.suspended ? `<span class="${pillClass({ tone: 'neg' })}">${esc(ru ? 'Отстранён' : 'Suspended')} · ${esc(formatMonths(Number(spMeta.suspension_months_left || 0), state.lang))}</span>` : cooldownLeft > 0 ? `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Восстановление' : 'Recovery')}: ${esc(formatMonths(cooldownLeft, state.lang))}</span>` : ''}
          ${spMeta.can_compete_olympics ? `<label class="${TW.schemaFieldInline}"><input id="sports-paralympic-chk" type="checkbox"> <span>${esc(ru ? 'Паралимпийские игры' : 'Paralympic Games')}</span></label>` : ''}
          <div class="${TW.actionRow}">
            ${spMeta.can_compete
              ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-sports-bout="0" type="button">${esc(ru ? 'Назначить бой / сезон' : 'Schedule Bout / Season')}</button>`
              : lockedAction({
                  shortReason: spMeta.suspended ? (ru ? 'Отстранение' : 'Suspended') : (ru ? 'На восстановлении' : 'Recovering'),
                  reason: spMeta.suspended
                    ? (ru ? 'Дождитесь окончания дисквалификации.' : 'Wait until suspension ends.')
                    : (ru ? 'Дождитесь окончания восстановления перед новым стартом.' : 'Complete recovery before scheduling the next bout or season.'),
                })}
            ${spMeta.can_title_bout ? `<button class="${btnClass({ card: true })}" data-sports-bout="1" type="button">${esc(ru ? 'Титульный бой' : 'Championship Bout')}</button>` : ''}
            ${spMeta.can_compete_olympics ? `<button class="${btnClass({ card: true })}" data-sports-olympics="1" type="button">${esc(ru ? 'Олимпиада / Паралимпиада' : 'Olympic / Paralympic Games')}</button>` : ''}
            ${spMeta.can_sign_endorsement ? `<button class="${btnClass({ card: true })}" data-sports-endorse="1" type="button">${esc(ru ? 'Подписать спонсорство' : 'Sign Endorsement')} · ${esc(formatMoney(spMeta.next_endorsement_monthly as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'm')}</button>` : ''}
            ${spMeta.active ? `<button class="${btnClass({ card: true })}" data-sports-retire="coach" type="button">${esc(ru ? 'Завершить → Тренер' : 'Retire → Coach')}</button>
            <button class="${btnClass({ card: true })}" data-sports-retire="commentator" type="button">${esc(ru ? 'Завершить → Комментатор' : 'Retire → Commentator')}</button>` : ''}
          </div>
        </div>
        ${leagueSel ? `<div class="${cx(TW.subCard, TW.formStack)}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Командные профессиональные лиги' : 'Pro Team Leagues')}</div>
          <label class="${TW.fieldLabel}" for="pro-league-select"><span>${esc(ru ? 'Командная лига' : 'Pro Team League')}</span>
            <select id="pro-league-select" class="${TW.selectInput}">${leagueSel}</select>
          </label>
          ${spMeta.pro_team_league_id ? `<label class="${TW.fieldLabel}" for="pro-contract-mode-sel"><span>${esc(ru ? 'Тип переговоров' : 'Contract Action')}</span>
            <select id="pro-contract-mode-sel" class="${TW.selectInput}">
              <option value="renew">${esc(ru ? 'Продлить контракт' : 'Renew Contract')}</option>
              <option value="transfer">${esc(ru ? 'Трансфер в другой клуб' : 'Transfer Club')}</option>
              <option value="playoff_push">${esc(ru ? 'Бонус за плей-офф' : 'Playoff Push')}</option>
            </select>
          </label>` : ''}
          <div class="${TW.actionRow}">
            <button class="${btnClass({ card: true })}" data-pro-draft="1" type="button">${esc(ru ? 'Драфт лиги' : 'Enter Pro Draft')}</button>
            ${spMeta.pro_team_league_id ? `<button class="${btnClass({ card: true })}" data-pro-contract="renew" type="button">${esc(ru ? 'Контракт / Трансфер' : 'Negotiate Contract')}</button>` : ''}
          </div>
        </div>` : ''}` : ''}
        <div class="${cx(TW.subCard, TW.formStack)}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Шахматы, Го и поддержка клуба' : 'Chess, Go & Club Fandom')}</div>
          <div class="${TW.kvRow}">
            <span class="${cx(TW.smallNote, TW.muted)}">${esc(ru ? 'Шахматы / Го' : 'Chess / Go')}: ${bg ? `${ru ? 'Эло' : 'Elo'} ${Number(bg.chess_elo || 0)} ${esc(bg.chess_title || '')} · ${ru ? 'Го' : 'Go'} ${esc(bg.go_rank || '—')}` : '—'}</span>
            <span class="${cx(TW.smallNote, TW.muted)}">${esc(ru ? 'Любимый клуб' : 'Favorite Club')}: ${fc ? `${esc(humanizeEnum(fc.club_id || ''))} · ${Number(fc.matches_attended || 0)}` : '—'}</span>
          </div>
          <div class="${TW.cardGrid3}">
            <label class="${TW.fieldLabel}" for="board-tourney-tier-sel"><span>${esc(ru ? 'Уровень турнира' : 'Tournament Tier')}</span>
              <select id="board-tourney-tier-sel" class="${TW.selectInput}">
                <option value="local">${esc(ru ? 'Локальный' : 'Local')}</option>
                <option value="national">${esc(ru ? 'Национальный' : 'National')}</option>
                <option value="international">${esc(ru ? 'Международный' : 'International')}</option>
                <option value="title_match">${esc(ru ? 'Матч за титул' : 'Title Match')}</option>
              </select>
            </label>
            <label class="${TW.fieldLabel}" for="adopt-club-sport-sel"><span>${esc(ru ? 'Спорт клуба' : 'Club Sport')}</span>
              <select id="adopt-club-sport-sel" class="${TW.selectInput}">
                <option value="football">${esc(ru ? 'Футбол' : 'Football')}</option>
                <option value="basketball">${esc(ru ? 'Баскетбол' : 'Basketball')}</option>
                <option value="baseball">${esc(ru ? 'Бейсбол' : 'Baseball')}</option>
                <option value="ice_hockey">${esc(ru ? 'Хоккей' : 'Ice Hockey')}</option>
              </select>
            </label>
            <label class="${TW.fieldLabel}" for="attend-match-kind-sel"><span>${esc(ru ? 'Матч' : 'Match Type')}</span>
              <select id="attend-match-kind-sel" class="${TW.selectInput}">
                <option value="home">${esc(ru ? 'Домашний матч' : 'Home Match')}</option>
                <option value="derby" selected>${esc(ru ? 'Дерби' : 'Derby')}</option>
                <option value="championship">${esc(ru ? 'Финал / Чемпионат' : 'Championship')}</option>
              </select>
            </label>
          </div>
          <div class="${TW.actionRow}">
            <button class="${btnClass({ card: true })}" data-board-tourney="chess" type="button">${esc(ru ? 'Турнир по шахматам' : 'Chess Elo Tournament')}</button>
            <button class="${btnClass({ card: true })}" data-board-tourney="go_baduk" type="button">${esc(ru ? 'Турнир по го' : 'Go Dan Tournament')}</button>
            <button class="${btnClass({ card: true })}" data-adopt-club="football" type="button">${esc(ru ? 'Выбрать родной клуб' : 'Adopt Local Club')}</button>
            ${fc ? `<button class="${btnClass({ card: true })}" data-attend-match="derby" type="button">${esc(ru ? 'Пойти на матч' : 'Attend Club Match')}</button>` : ''}
          </div>
        </div>
        ${foot ? '' : modalFooter(`<button class="${btnClass()}" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`, '')}
      </div>`;
    if (foot) foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-career-modal" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;

    const errEl = body.querySelector<HTMLElement>('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    const fireAndClose = (cmd: string, payload: PanelRecord, btn: HTMLButtonElement): void => {
      if (onApply) void submitModalCommand(dlg, onApply, cmd, payload, { errorEl: errEl, submitBtn: btn });
    };
    body.querySelectorAll<HTMLButtonElement>('[data-sports-bout]').forEach((btn) => btn.addEventListener('click', () => {
      const discEl = body.querySelector<HTMLSelectElement>('#sports-discipline-select');
      fireAndClose('schedule_bout_or_season', { discipline_id: (discEl && discEl.value) || 'pro_combat_mma', title_bout: btn.dataset.sportsBout === '1' }, btn);
    }));
    body.querySelectorAll<HTMLButtonElement>('[data-sports-endorse]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('sign_sports_endorsement', {}, btn)));
    body.querySelectorAll<HTMLButtonElement>('[data-sports-retire]').forEach((btn) => btn.addEventListener('click', () => fireAndClose('retire_from_sport', { transition_role: btn.dataset.sportsRetire || 'coach' }, btn)));
    body.querySelectorAll<HTMLButtonElement>('[data-sports-olympics]').forEach((btn) => btn.addEventListener('click', () => {
      const discEl = body.querySelector<HTMLSelectElement>('#sports-discipline-select');
      const paraChk = body.querySelector<HTMLInputElement>('#sports-paralympic-chk');
      const olympicsPayload: PanelRecord = { discipline_id: (discEl && discEl.value) || 'swimming' };
      if (paraChk && paraChk.checked) olympicsPayload.paralympic = true;
      fireAndClose('compete_olympics', olympicsPayload, btn);
    }));
    body.querySelectorAll<HTMLButtonElement>('[data-pro-draft]').forEach((btn) => btn.addEventListener('click', () => {
      const lgEl = body.querySelector<HTMLSelectElement>('#pro-league-select');
      fireAndClose('enter_pro_draft', { league_id: (lgEl && lgEl.value) || 'soccer_pyramid' }, btn);
    }));
    body.querySelectorAll<HTMLButtonElement>('[data-pro-contract]').forEach((btn) => btn.addEventListener('click', () => {
      const modeSel = body.querySelector<HTMLSelectElement>('#pro-contract-mode-sel');
      fireAndClose('negotiate_sports_contract', { mode: (modeSel && modeSel.value) || btn.dataset.proContract || 'renew' }, btn);
    }));
    body.querySelectorAll<HTMLButtonElement>('[data-board-tourney]').forEach((btn) => btn.addEventListener('click', () => {
      const tierSel = body.querySelector<HTMLSelectElement>('#board-tourney-tier-sel');
      fireAndClose('compete_board_tournament', { game: btn.dataset.boardTourney || 'chess', tier: (tierSel && tierSel.value) || 'local' }, btn);
    }));
    body.querySelectorAll<HTMLButtonElement>('[data-adopt-club]').forEach((btn) => btn.addEventListener('click', () => {
      const sportSel = body.querySelector<HTMLSelectElement>('#adopt-club-sport-sel');
      fireAndClose('adopt_favorite_club', { sport: (sportSel && sportSel.value) || btn.dataset.adoptClub || 'football' }, btn);
    }));
    body.querySelectorAll<HTMLButtonElement>('[data-attend-match]').forEach((btn) => btn.addEventListener('click', () => {
      const kindSel = body.querySelector<HTMLSelectElement>('#attend-match-kind-sel');
      fireAndClose('attend_club_match', { with_friends: true, match_kind: (kindSel && kindSel.value) || btn.dataset.attendMatch || 'derby' }, btn);
    }));
  } else if (kind === 'commute') {
    const curMode = String((ctx && ctx.commuteMode) || 'transit');
    const curZone = String((ctx && ctx.commuteZone) || 'downtown');
    if (titleEl) titleEl.textContent = ru ? 'Способ дороги на работу' : 'Commute Mode';
    const commuteFootHTML = `
          <button class="${btnClass()}" data-close="dlg-career-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-set-commute" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Применить' : 'Apply Commute')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="career-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <label class="${TW.fieldLabel}" for="commute-mode-select"><span>${esc(ru ? 'Транспорт' : 'Commute Option')}</span>
          <select id="commute-mode-select" class="${TW.selectInput}">
            <option value="walk" ${curMode === 'walk' ? 'selected' : ''}>${esc(ru ? 'Пешком' : 'Walk')}</option>
            <option value="transit" ${curMode === 'transit' ? 'selected' : ''}>${esc(ru ? 'Общественный транспорт' : 'Public Transit')}</option>
            <option value="car" ${curMode === 'car' ? 'selected' : ''}>${esc(ru ? 'Автомобиль' : 'Personal Car')}</option>
            <option value="remote" ${curMode === 'remote' ? 'selected' : ''}>${esc(ru ? 'Удалённо' : 'Remote')}</option>
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="commute-zone-select"><span>${esc(ru ? 'Жилая зона' : 'Residential Zone')}</span>
          <select id="commute-zone-select" class="${TW.selectInput}">
            <option value="downtown" ${curZone === 'downtown' ? 'selected' : ''}>${esc(ru ? 'Центр города' : 'Downtown')}</option>
            <option value="suburb" ${curZone === 'suburb' ? 'selected' : ''}>${esc(ru ? 'Пригород' : 'Suburb')}</option>
          </select>
        </label>
        ${foot ? '' : modalFooter(commuteFootHTML, '')}
      </div>`;
    if (foot) foot.innerHTML = commuteFootHTML;
    const errEl = body.querySelector<HTMLElement>('#career-modal-error');
    const closeBtn = footScope.querySelector('[data-close="dlg-career-modal"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    const applyBtn = footScope.querySelector<HTMLButtonElement>('#btn-set-commute');
    if (applyBtn && onApply) {
      applyBtn.addEventListener('click', () => {
        const sel = body.querySelector<HTMLSelectElement>('#commute-mode-select');
        const zoneSel = body.querySelector<HTMLSelectElement>('#commute-zone-select');
        void submitModalCommand(dlg, onApply, 'set_commute_mode', {
          mode: (sel && sel.value) || 'transit',
          zone: (zoneSel && zoneSel.value) || 'downtown',
        }, { errorEl: errEl, submitBtn: applyBtn });
      });
    }
  }

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

export function openJobSearchPrefsModal(ru: boolean, onApply: PanelApplyFn): void {
  openLabeledFieldsModal({
    id: 'dlg-job-search-prefs',
    title: ru ? 'Предпочтения поиска работы' : 'Job Search Preferences',
    bodyHtml: `
      <label class="${TW.fieldLabel}" for="js-remote-pref"><span>${esc(ru ? 'Формат работы' : 'Remote Preference')}</span>
        <select id="js-remote-pref" class="${TW.selectInput}">
          <option value="">${esc(ru ? 'Любой' : 'Any')}</option>
          <option value="onsite">${esc(ru ? 'В офисе' : 'On-Site')}</option>
          <option value="domestic">${esc(ru ? 'Удалённо (внутри страны)' : 'Domestic Remote')}</option>
          <option value="regional">${esc(ru ? 'Удалённо (в регионе)' : 'Regional Remote')}</option>
          <option value="global">${esc(ru ? 'Удалённо (глобально)' : 'Global Remote')}</option>
        </select>
      </label>
      <label class="${TW.fieldLabel}" for="js-target-branch"><span>${esc(ru ? 'Ветка карьеры' : 'Career Branch')}</span>
        <select id="js-target-branch" class="${TW.selectInput}">
          <option value="">${esc(ru ? 'Любая' : 'Any')}</option>
          <option value="ic">${esc(ru ? 'Специалист (IC)' : 'Individual Contributor (IC)')}</option>
          <option value="management">${esc(ru ? 'Управление (Management)' : 'Management')}</option>
        </select>
      </label>`,
    confirmLabel: ru ? 'Сохранить' : 'Apply Preferences',
    cmd: 'toggle_job_search',
    buildPayload: (body) => {
      const rem = body.querySelector<HTMLSelectElement>('#js-remote-pref');
      const br = body.querySelector<HTMLSelectElement>('#js-target-branch');
      return {
        active: true,
        not_seeking_job: false,
        remote_pref: (rem && rem.value) || '',
        target_branch: (br && br.value) || '',
      };
    },
    onApply,
  });
}

export function openIncorporateChannelModal(ru: boolean, onApply: PanelApplyFn): void {
  const opened = openLabeledFieldsModal({
    id: 'dlg-incorp-channel',
    title: ru ? 'Оформить медиа-канал в бизнес' : 'Incorporate Creator Channel',
    bodyHtml: `<label class="${TW.schemaFieldInline}"><input id="incorp-ch-gm" type="checkbox"> <span>${esc(ru ? 'Нанять управляющего (GM)' : 'Hire General Manager')}</span></label>`,
    confirmLabel: ru ? 'Оформить' : 'Incorporate',
    cmd: 'incorporate_creator_channel',
    buildPayload: (body) => {
      const chk = body.querySelector<HTMLInputElement>('#incorp-ch-gm');
      return { hire_manager: Boolean(chk && chk.checked) };
    },
    onApply,
  });
  if (!opened && onApply) void onApply('incorporate_creator_channel', { hire_manager: false });
}

export function openCareerBudgetModal(
  kind: 'creative' | 'prototype',
  targetKey: string,
  budgetMinor: number,
  ru: boolean,
  onApply: PanelApplyFn,
): void {
  const fx = getActiveDisplayCurrency();
  const isProto = kind === 'prototype';
  const floorMajor = isProto ? 500 : 100;
  const minUsdMajor = Math.max(floorMajor, Math.round((budgetMinor || (isProto ? 50000 : 10000)) / 100));
  const defDisp = Math.max(floorMajor, Math.round(minUsdMajor * fx.displayPerReserveFx));
  const cmd = isProto ? 'start_prototype' : 'start_creative_project';
  openAmountPickerModal({
    id: isProto ? 'dlg-proto-budget' : 'dlg-creative-budget',
    title: isProto
      ? (ru ? 'Бюджет R&D прототипа' : 'Prototype R&D Budget')
      : (ru ? 'Бюджет творческого проекта' : 'Creative Project Budget'),
    currency: fx.code,
    defaultMajor: defDisp,
    minMajor: defDisp,
    stepMajor: Math.max(floorMajor, Math.round(defDisp / 5)),
    presets: isProto ? [defDisp, defDisp * 2, defDisp * 4] : [defDisp, defDisp * 2, defDisp * 5],
    confirmLabel: isProto ? (ru ? 'Разработать' : 'Start Prototype') : (ru ? 'Запустить проект' : 'Produce'),
    buildPayload: (major) => (isProto
      ? { domain: targetKey, budget_usd: displayMajorToNativeMinor(major, fx.displayPerReserveFx) }
      : { medium: targetKey, budget_usd: displayMajorToNativeMinor(major, fx.displayPerReserveFx) }),
    onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, cmd, payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
    lang: state.lang,
  });
}

export function openSellCatalogWorkModal(unsold: readonly PanelRecord[], ru: boolean, onApply: PanelApplyFn): void {
  if (!unsold.length) return;
  openLabeledFieldsModal({
    id: 'dlg-sell-catalog-work',
    title: ru ? 'Продать права на отдельную работу' : 'Sell Single Work IP Rights',
    bodyHtml: `<label class="${TW.fieldLabel}" for="sell-work-sel"><span>${esc(ru ? 'Произведение' : 'Work')}</span>
      <select id="sell-work-sel" class="${TW.selectInput}">
        ${unsold.map((w) => `<option value="${esc(w.id)}">${esc(w.medium_label || w.id)} · ${Math.round(Number(w.quality_score || 0))}</option>`).join('')}
      </select></label>`,
    confirmLabel: ru ? 'Продать права' : 'Sell Work Rights',
    danger: true,
    cmd: 'sell_catalog_rights',
    buildPayload: (body) => {
      const sel = body.querySelector<HTMLSelectElement>('#sell-work-sel');
      return { work_id: (sel && sel.value) || String(unsold[0].id || '') };
    },
    onApply,
  });
}

export function openIdolPostTrackModal(ru: boolean, onApply: PanelApplyFn): boolean {
  return openLabeledFieldsModal({
    id: 'dlg-idol-post-track',
    title: ru ? 'Пост-айдол карьера' : 'Post-Idol Career Transition',
    bodyHtml: `<label class="${TW.fieldLabel}" for="idol-post-track-sel"><span>${esc(ru ? 'Следующий путь' : 'Post-Idol Track')}</span>
      <select id="idol-post-track-sel" class="${TW.selectInput}">
        <option value="acting">${esc(ru ? 'Актёрская карьера' : 'Acting')}</option>
        <option value="producing">${esc(ru ? 'Продюсирование' : 'Producing')}</option>
        <option value="business">${esc(ru ? 'Собственный бизнес' : 'Business')}</option>
      </select></label>`,
    confirmLabel: ru ? 'Перейти' : 'Transition',
    cmd: 'idol_lifecycle_action',
    buildPayload: (body) => {
      const sel = body.querySelector<HTMLSelectElement>('#idol-post-track-sel');
      return { mode: 'disband_transition', post_idol_track: (sel && sel.value) || 'acting' };
    },
    onApply,
  });
}

export function openSymphonyAuditionModal(ru: boolean, onApply: PanelApplyFn): void {
  openLabeledFieldsModal({
    id: 'dlg-symphony-inst',
    title: ru ? 'Слепое прослушивание в оркестр' : 'Blind Symphony Audition',
    bodyHtml: `<label class="${TW.fieldLabel}" for="sym-inst-sel"><span>${esc(ru ? 'Инструмент / Специальность' : 'Instrument / Chair')}</span>
      <select id="sym-inst-sel" class="${TW.selectInput}">
        <option value="violin">${esc(ru ? 'Скрипка' : 'Violin')}</option>
        <option value="cello">${esc(ru ? 'Виолончель' : 'Cello')}</option>
        <option value="piano">${esc(ru ? 'Фортепиано' : 'Piano')}</option>
        <option value="flute">${esc(ru ? 'Флейта' : 'Flute')}</option>
        <option value="horn">${esc(ru ? 'Валторна' : 'French Horn')}</option>
        <option value="conducting">${esc(ru ? 'Дирижирование' : 'Conducting')}</option>
      </select></label>`,
    confirmLabel: ru ? 'Пройти прослушивание' : 'Audition',
    cmd: 'audition_symphony',
    buildPayload: (body) => {
      const sel = body.querySelector<HTMLSelectElement>('#sym-inst-sel');
      return { instrument: (sel && sel.value) || 'violin' };
    },
    onApply,
  });
}

export function openEducationOptionPickerModal(kind: string, ru: boolean, onApply: PanelApplyFn): void {
  const specs: Record<string, { title: string; label: string; cmd: string; field: string; opts: [string, string][] }> = {
    apprenticeship: {
      title: ru ? 'Стажировка · Выбор специальности' : 'Trade Apprenticeship · Choose Track',
      label: ru ? 'Специальность' : 'Trade Specialty',
      cmd: 'enroll_apprenticeship',
      field: 'trade_spec',
      opts: [
        ['elec_hvac', ru ? 'Электрика и HVAC' : 'Electrical & HVAC'],
        ['industrial_cnc', ru ? 'Промышленный ЧПУ' : 'Industrial CNC'],
        ['it_field_ops', ru ? 'IT-инфраструктура' : 'IT Field Operations'],
      ],
    },
    publish_paper: {
      title: ru ? 'Публикация научной статьи' : 'Publish Research Paper',
      label: ru ? 'Тематика' : 'Research Topic',
      cmd: 'publish_paper',
      field: 'topic',
      opts: [
        ['applied_research', ru ? 'Прикладные исследования' : 'Applied Research'],
        ['theoretical', ru ? 'Теоретическая наука' : 'Theoretical'],
        ['clinical_trial', ru ? 'Клинические исследования' : 'Clinical Trial'],
        ['policy_review', ru ? 'Анализ госполитики' : 'Policy Review'],
      ],
    },
    file_patent: {
      title: ru ? 'Заявка на патент' : 'File Patent Application',
      label: ru ? 'Отрасль' : 'Sector',
      cmd: 'file_patent',
      field: 'sector_id',
      opts: [
        ['tech', ru ? 'Технологии и IT' : 'Tech & Software'],
        ['energy', ru ? 'Энергетика' : 'Energy'],
        ['medicine', ru ? 'Биотех и медицина' : 'Biotech & Medicine'],
        ['industrial', ru ? 'Промышленность' : 'Industrial'],
        ['agritech', ru ? 'Агротех' : 'AgriTech'],
      ],
    },
    apply_military_academy: {
      title: ru ? 'Поступление в военную академию' : 'Apply to Military Academy',
      label: ru ? 'Направление подготовки' : 'Branch',
      cmd: 'apply_military_academy',
      field: 'branch',
      opts: [
        ['officer', ru ? 'Офицерский корпус' : 'Officer Corps'],
        ['aviator', ru ? 'Военная авиация' : 'Military Aviator'],
      ],
    },
  };
  const cfg = specs[kind];
  if (!cfg) return;
  openLabeledFieldsModal({
    id: 'dlg-edu-option-picker',
    title: cfg.title,
    bodyHtml: `<label class="${TW.fieldLabel}" for="edu-opt-sel"><span>${esc(cfg.label)}</span>
      <select id="edu-opt-sel" class="${TW.selectInput}">${cfg.opts.map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('')}</select></label>`,
    confirmLabel: ru ? 'Подтвердить' : 'Confirm',
    cmd: cfg.cmd,
    buildPayload: (body) => {
      const sel = body.querySelector<HTMLSelectElement>('#edu-opt-sel');
      return { [cfg.field]: (sel && sel.value) || cfg.opts[0][0] };
    },
    onApply,
  });
}

export function openEduDestinationPickerModal(
  cmd: string,
  eduMeta: PanelRecord,
  ov: PanelRecord,
  ru: boolean,
  onApply: PanelApplyFn,
): void {
  const curISO = String(ov.country_iso3 || eduMeta.country_iso3 || '').toUpperCase();
  const worldList = (Array.isArray(state.worldCountries) && state.worldCountries.length
    ? state.worldCountries
    : (state.bundle && Array.isArray(state.bundle.countries) ? state.bundle.countries : [])) as unknown as PanelRecord[];
  const fallbackISOs = ['GBR', 'DEU', 'FRA', 'JPN', 'CAN', 'AUS', 'USA', 'NLD', 'CHE', 'SGP', 'KOR', 'ESP', 'ITA', 'SWE'];
  const seen = new Set<string>();
  const dests: { iso: string; label: string }[] = [];
  const pushIso = (isoRaw: unknown, labelRaw: unknown = ''): void => {
    const iso = String(isoRaw || '').toUpperCase().trim();
    if (!iso || iso === curISO || seen.has(iso)) return;
    seen.add(iso);
    dests.push({ iso, label: String(labelRaw || '') || resolveCountryName(iso, iso) });
  };
  (Array.isArray(eduMeta.study_abroad) ? (eduMeta.study_abroad as PanelRecord[]) : []).forEach((d) => pushIso(d && (d.iso3 || d.country_iso3), d && (d.country_name || d.name)));
  worldList.forEach((c) => pushIso(c && c.iso3, c && (c.country_name || c.name)));
  fallbackISOs.forEach((iso) => pushIso(iso));
  const defaultIso = (dests[0] && dests[0].iso) || (curISO === 'GBR' ? 'DEU' : 'GBR');
  const isExch = cmd === 'apply_semester_exchange';
  if (typeof document !== 'undefined' && typeof globalThis.HTMLDialogElement !== 'undefined') {
    const dlg = ensureModalDialog(
      'dlg-edu-dest-picker',
      isExch ? (ru ? 'Семестр по обмену · Выбор страны' : 'Semester Exchange · Choose Destination') : (ru ? 'Академический год · Выбор страны' : 'Gap Year · Choose Destination'),
      { sizeClass: 'modal-narrow w-(--modal-w-narrow)' },
    );
    const body = document.getElementById('dlg-edu-dest-picker-body');
    const foot = document.getElementById('dlg-edu-dest-picker-foot');
    if (dlg && body) {
      body.innerHTML = `
        <div id="edu-dest-err" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <label class="${TW.fieldLabel}" for="edu-dest-iso-sel"><span>${esc(ru ? 'Страна назначения' : 'Destination Country')}</span>
          <select id="edu-dest-iso-sel" class="${TW.selectInput}">
            ${dests.slice(0, 60).map((d) => `<option value="${esc(d.iso)}">${esc(resolveText(d.label, d.iso))}</option>`).join('')}
          </select>
        </label>
        ${isExch ? `<label class="${TW.fieldLabel}" for="edu-dest-months-sel"><span>${esc(ru ? 'Длительность' : 'Duration')}</span>
          <select id="edu-dest-months-sel" class="${TW.selectInput}">
            <option value="6" selected>${esc(ru ? '1 семестр (6 мес.)' : '1 Semester (6m)')}</option>
            <option value="12">${esc(ru ? '2 семестра (12 мес.)' : '2 Semesters (12m)')}</option>
          </select>
        </label>` : ''}`;
      const destFootHTML = `
        <button class="${btnClass()}" data-close="dlg-edu-dest-picker" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-edu-dest-submit" class="${btnClass({ variant: 'primary' })}" type="button">${esc(isExch ? (ru ? 'Подать на обмен' : 'Apply for Exchange') : (ru ? 'Начать академ. год' : 'Start Gap Year'))}</button>`;
      if (foot) {
        foot.classList.remove('hidden');
        foot.innerHTML = destFootHTML;
      } else {
        body.innerHTML += modalFooter(destFootHTML, '');
      }
      const fScope: HTMLElement = foot || body;
      fScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
      const goBtn = fScope.querySelector<HTMLButtonElement>('#btn-edu-dest-submit');
      if (goBtn) {
        goBtn.addEventListener('click', () => {
          const isoSel = body.querySelector<HTMLSelectElement>('#edu-dest-iso-sel');
          const monSel = body.querySelector<HTMLSelectElement>('#edu-dest-months-sel');
          const target_iso3 = (isoSel && isoSel.value) || defaultIso;
          const payload = isExch ? { target_iso3, months: Number((monSel && monSel.value) || 6) } : { target_iso3 };
          void submitModalCommand(dlg, onApply, cmd, payload, { errorEl: body.querySelector<HTMLElement>('#edu-dest-err'), submitBtn: goBtn });
        });
      }
      if (!dlg.open) dlg.showModal();
      return;
    }
  }
  if (onApply) void onApply(cmd, isExch ? { target_iso3: defaultIso, months: 6 } : { target_iso3: defaultIso });
}
