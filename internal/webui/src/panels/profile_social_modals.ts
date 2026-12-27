/* Social Action Modals & Person Dossier Modal */

import { $, state } from '../state.js';
import { esc, formatAge, renderSkeleton, resolveActiveDisplayCurrency } from '../format.js';
import { humanizeEnum } from '../i18n_ui.js';
import { rpc } from '../rpc.js';
import {
  infoPopover,
  confirmDialog,
  lockedAction,
  modalFooter,
  resolveText,
  segmentedControl,
  submitModalCommand,
  renderPreviewSummaryHTML,
} from '../ui_kit.js';
import { TW, cx, btnClass, pillClass, barFillClass, type BarFillTone, type PillTone } from '../tw_classes.js';
import { openLabeledFieldsModal } from './center_shared.js';
import { openFamilyPlanningModal } from './profile_kinship.js';
import type { ActionPreviewLike } from '../types/app.js';
import type { PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions } from '../types/panels.js';

// D. Display-First Social Modals: Dating / Joint Budget / Wedding Planner / Dispute Resolution (PT-31 / UP-77)
export function openSocialActionModal(
  kind: string,
  m: PanelRecord | null | undefined,
  partner: PanelRecord | null | undefined,
  onApply: PanelApplyFn,
): void {
  const dlg = $('dlg-social-modal') as HTMLDialogElement | null;
  const body = $('social-modal-body');
  const foot = $('social-modal-foot');
  const titleEl = $('dlg-social-modal-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const dp = ((m && m.dating_profile) || {}) as PanelRecord;
  const footScope: HTMLElement = foot || body;

  if (kind === 'dating') {
    if (titleEl) titleEl.textContent = ru ? 'Онлайн-знакомства и свахи' : 'Dating & Matchmaking';
    const curPlatform = String(dp.platform || 'serious_site');
    const curIntent = String(dp.intent || 'long_term');
    const curMinAge = Number(dp.min_age || 18);
    const curMaxAge = Number(dp.max_age || 45);
    const curRadius = String(dp.search_radius || 'local');
    const curBio = String(dp.bio_presentation || 'authentic');
    const datingToggleBtnCls = btnClass({ variant: dp.active ? 'secondary' : 'primary', card: true });
    const datingFootHTML = `
          <button class="${btnClass()}" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          ${dp.active ? `<button id="btn-dating-boost" class="${btnClass()}" type="button">${esc(dp.boost_active ? (ru ? 'Стоп буст' : 'Stop Boost') : (ru ? 'Буст анкеты' : 'Boost'))}</button>` : ''}
          <button id="btn-dating-save" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сохранить настройки' : 'Save Profile')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div class="${TW.subCard}">
          <div class="${TW.kvRow}">
            <div>
              <div class="${TW.bold}">${esc(ru ? 'Статус анкеты' : 'Profile Status')}</div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(dp.active
                ? (ru ? 'Анкета активна и подбирает новые знакомства каждый месяц.' : 'Profile is live and matching new connections monthly.')
                : (ru ? 'Анкета на паузе — новые матчи не приходят.' : 'Profile is paused — no new matches will arrive.'))}</div>
            </div>
            <div class="${TW.actionRow}">
              <span class="${pillClass({ tone: dp.active ? 'pos' : '' })}">${esc(dp.active ? (ru ? 'Активна' : 'Active') : (ru ? 'На паузе' : 'Paused'))}</span>
              <button id="btn-dating-toggle" class="${datingToggleBtnCls}" type="button">${esc(dp.active ? (ru ? 'Поставить на паузу' : 'Pause') : (ru ? 'Включить анкету' : 'Activate'))}</button>
            </div>
          </div>
        </div>
        <label class="${TW.fieldLabel}" for="dating-platform-sel"><span>${esc(ru ? 'Платформа знакомств' : 'Platform')}</span>
          <select id="dating-platform-sel" class="${TW.selectInput}">
            <option value="casual_app" ${curPlatform === 'casual_app' ? 'selected' : ''}>${esc(ru ? 'Приложение для свиданий' : 'Casual Dating App')}</option>
            <option value="serious_site" ${curPlatform === 'serious_site' ? 'selected' : ''}>${esc(ru ? 'Серьёзный сайт знакомств' : 'Serious Relationship Site')}</option>
            <option value="matchmaking_agency" ${curPlatform === 'matchmaking_agency' ? 'selected' : ''}>${esc(ru ? 'Брачное агентство' : 'Matchmaking Agency')}</option>
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="dating-intent-sel"><span>${esc(ru ? 'Цель знакомств' : 'Intent')}</span>
          <select id="dating-intent-sel" class="${TW.selectInput}">
            <option value="casual" ${curIntent === 'casual' ? 'selected' : ''}>${esc(ru ? 'Лёгкие встречи' : 'Casual')}</option>
            <option value="long_term" ${curIntent === 'long_term' ? 'selected' : ''}>${esc(ru ? 'Серьёзные отношения' : 'Long-Term')}</option>
            <option value="marriage_minded" ${curIntent === 'marriage_minded' ? 'selected' : ''}>${esc(ru ? 'Создание семьи' : 'Marriage-Minded')}</option>
          </select>
        </label>
        <div class="${TW.cardGrid2}">
          <label class="${TW.fieldLabel}" for="dating-min-age"><span>${esc(ru ? 'Мин. возраст' : 'Min Age')}</span><input id="dating-min-age" class="${TW.textInput}" type="number" min="18" max="99" value="${curMinAge}"></label>
          <label class="${TW.fieldLabel}" for="dating-max-age"><span>${esc(ru ? 'Макс. возраст' : 'Max Age')}</span><input id="dating-max-age" class="${TW.textInput}" type="number" min="18" max="99" value="${curMaxAge}"></label>
        </div>
        <div class="${TW.cardGrid2}">
          <label class="${TW.fieldLabel}" for="dating-radius-sel"><span>${esc(ru ? 'Радиус поиска' : 'Search Radius')}</span>
            <select id="dating-radius-sel" class="${TW.selectInput}">
              <option value="local" ${curRadius === 'local' ? 'selected' : ''}>${esc(ru ? 'Город' : 'Local City')}</option>
              <option value="metro" ${curRadius === 'metro' ? 'selected' : ''}>${esc(ru ? 'Агломерация' : 'Metro Area')}</option>
              <option value="national" ${curRadius === 'national' ? 'selected' : ''}>${esc(ru ? 'Вся страна' : 'Nationwide')}</option>
              <option value="international" ${curRadius === 'international' ? 'selected' : ''}>${esc(ru ? 'Весь мир' : 'International')}</option>
            </select>
          </label>
          <label class="${TW.fieldLabel}" for="dating-bio-sel"><span>${esc(ru ? 'Стиль анкеты' : 'Bio Style')}</span>
            <select id="dating-bio-sel" class="${TW.selectInput}">
              <option value="authentic" ${curBio === 'authentic' ? 'selected' : ''}>${esc(ru ? 'Искренний' : 'Authentic')}</option>
              <option value="ambitious" ${curBio === 'ambitious' ? 'selected' : ''}>${esc(ru ? 'Амбициозный' : 'Ambitious')}</option>
              <option value="humorous" ${curBio === 'humorous' ? 'selected' : ''}>${esc(ru ? 'С юмором' : 'Humorous')}</option>
              <option value="reserved" ${curBio === 'reserved' ? 'selected' : ''}>${esc(ru ? 'Сдержанный' : 'Reserved')}</option>
            </select>
          </label>
        </div>
        <div class="${TW.actionRow}">
          <label class="${TW.schemaFieldInline}"><input id="dating-filter-hobby" type="checkbox" ${dp.filter_shared_hobby ? 'checked' : ''}> <span>${esc(ru ? 'Общее хобби' : 'Shared Hobby')}</span></label>
          <label class="${TW.schemaFieldInline}"><input id="dating-filter-edu" type="checkbox" ${dp.filter_education ? 'checked' : ''}> <span>${esc(ru ? 'Образование' : 'Education Match')}</span></label>
          <label class="${TW.schemaFieldInline}"><input id="dating-filter-family" type="checkbox" ${dp.filter_family_plans ? 'checked' : ''}> <span>${esc(ru ? 'Планы на семью' : 'Family Plans')}</span></label>
        </div>
        ${foot ? '' : modalFooter(datingFootHTML, '')}
      </div>`;
    if (foot) foot.innerHTML = datingFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const saveBtn = footScope.querySelector<HTMLButtonElement>('#btn-dating-save');
    if (saveBtn && onApply) {
      saveBtn.addEventListener('click', () => {
        const platSel = body.querySelector<HTMLSelectElement>('#dating-platform-sel');
        const intSel = body.querySelector<HTMLSelectElement>('#dating-intent-sel');
        const minInp = body.querySelector<HTMLInputElement>('#dating-min-age');
        const maxInp = body.querySelector<HTMLInputElement>('#dating-max-age');
        const radSel = body.querySelector<HTMLSelectElement>('#dating-radius-sel');
        const bioSel = body.querySelector<HTMLSelectElement>('#dating-bio-sel');
        const hobChk = body.querySelector<HTMLInputElement>('#dating-filter-hobby');
        const eduChk = body.querySelector<HTMLInputElement>('#dating-filter-edu');
        const famChk = body.querySelector<HTMLInputElement>('#dating-filter-family');
        void submitModalCommand(dlg, onApply, 'manage_dating_profile', {
          action: 'configure',
          platform_style: (platSel && platSel.value) || 'serious_site',
          intent: (intSel && intSel.value) || 'long_term',
          min_age: Number((minInp && minInp.value) || 18),
          max_age: Number((maxInp && maxInp.value) || 45),
          search_radius: (radSel && radSel.value) || 'local',
          bio_presentation: (bioSel && bioSel.value) || 'authentic',
          filter_shared_hobby: Boolean(hobChk && hobChk.checked),
          filter_education: Boolean(eduChk && eduChk.checked),
          filter_family_plans: Boolean(famChk && famChk.checked),
        }, { submitBtn: saveBtn });
      });
    }
    const togBtn = body.querySelector<HTMLButtonElement>('#btn-dating-toggle');
    if (togBtn && onApply) togBtn.addEventListener('click', () => void submitModalCommand(dlg, onApply, 'manage_dating_profile', { action: 'toggle' }, { submitBtn: togBtn }));
    const boostBtn = footScope.querySelector<HTMLButtonElement>('#btn-dating-boost');
    if (boostBtn && onApply) boostBtn.addEventListener('click', () => void submitModalCommand(dlg, onApply, 'manage_dating_profile', { action: 'toggle_boost' }, { submitBtn: boostBtn }));
  } else if (kind === 'budget') {
    if (titleEl) titleEl.textContent = ru ? 'Совместный бюджет пары' : 'Joint Household Budget';
    const curFinMode = String((m && m.household_finance_mode) || 'separate');
    const budgetFootHTML = `
          <button class="${btnClass()}" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-hh-finance-save" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Применить' : 'Save Budget')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="social-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <p class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Выберите, как распределяются доходы, аренда и общие расходы с партнёром.' : 'Choose how income, housing, and household expenses are shared with your partner.')}</p>
        <label class="${TW.fieldLabel}" for="hh-finance-mode-sel"><span>${esc(ru ? 'Модель бюджета' : 'Budget Mode')}</span>
          <select id="hh-finance-mode-sel" class="${TW.selectInput}">
            <option value="separate" ${curFinMode === 'separate' ? 'selected' : ''}>${esc(ru ? 'Раздельный бюджет' : 'Separate Finances')}</option>
            <option value="proportional_split" ${curFinMode === 'proportional_split' ? 'selected' : ''}>${esc(ru ? 'Пропорционально доходу' : 'Proportional Split')}</option>
            <option value="joint_pool" ${curFinMode === 'joint_pool' ? 'selected' : ''}>${esc(ru ? 'Общий семейный котёл' : 'Joint Pool')}</option>
            <option value="partner_supported" ${curFinMode === 'partner_supported' ? 'selected' : ''}>${esc(ru ? 'Поддержка партнёра' : 'Partner Supported')}</option>
          </select>
        </label>
        ${m && m.marital_prop_text ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(m.marital_prop_text, ''))}</div>` : ''}
        ${foot ? '' : modalFooter(budgetFootHTML, '')}
      </div>`;
    if (foot) foot.innerHTML = budgetFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const saveFin = footScope.querySelector<HTMLButtonElement>('#btn-hh-finance-save');
    if (saveFin && onApply) {
      saveFin.addEventListener('click', () => {
        const sel = body.querySelector<HTMLSelectElement>('#hh-finance-mode-sel');
        const mode = (sel && sel.value) || 'separate';
        void submitModalCommand(dlg, onApply, 'set_household_finance', { mode }, { errorEl: body.querySelector<HTMLElement>('#social-modal-error'), submitBtn: saveFin });
      });
    }
  } else if (kind === 'wedding' && partner) {
    const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
    const fx = resolveActiveDisplayCurrency(ov, state.displayCurrency);
    const activeCcy = fx.code;
    const targetId = Number(partner.person_id || partner.entity_id || 0);
    if (titleEl) titleEl.textContent = ru ? `Планировщик свадьбы · ${String(partner.name || '')}` : `Wedding Planner · ${String(partner.name || '')}`;
    const wedFootHTML = `
          <button class="${btnClass()}" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-wedding-submit" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Пожениться' : 'Confirm Marriage')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="social-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        <div class="${TW.kvRow}">
          <p class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Выберите формат церемонии, фамилию, медовый месяц и брачный договор.' : 'Choose ceremony scale, surname choice, honeymoon, and prenup before tying the knot.')}</p>
          <span class="${pillClass({ tone: 'subtle' })}" data-currency="1">${esc(activeCcy)}</span>
        </div>
        <div class="${TW.cardGrid2}">
          <label class="${TW.fieldLabel}" for="wedding-tier-sel"><span>${esc(ru ? 'Масштаб церемонии' : 'Ceremony Tier')}</span>
            <select id="wedding-tier-sel" class="${TW.selectInput}">
              <option value="courthouse">${esc(ru ? 'ЗАГС / Скромная регистрация' : 'Courthouse / Intimate')}</option>
              <option value="modest" selected>${esc(ru ? 'Семейное торжество' : 'Classic Celebration')}</option>
              <option value="lavish">${esc(ru ? 'Пышная свадьба' : 'Grand Gala Wedding')}</option>
            </select>
          </label>
          <label class="${TW.fieldLabel}" for="wedding-surname-sel"><span>${esc(ru ? 'Фамилия после брака' : 'Surname Choice')}</span>
            <select id="wedding-surname-sel" class="${TW.selectInput}">
              <option value="keep" selected>${esc(ru ? 'Оставить свою' : 'Keep Own Surname')}</option>
              <option value="take_partner">${esc(ru ? 'Взять фамилию партнёра' : 'Take Partner Surname')}</option>
              <option value="partner_takes_actor">${esc(ru ? 'Партнёр берёт вашу' : 'Partner Takes Yours')}</option>
              <option value="both_hyphenate">${esc(ru ? 'Двойная через дефис' : 'Both Hyphenate')}</option>
              <option value="matrilineal">${esc(ru ? 'Матрилинейная' : 'Matrilineal')}</option>
            </select>
          </label>
        </div>
        <div class="${TW.actionRow}">
          <label class="${TW.schemaFieldInline}"><input id="wedding-prenup-chk" type="checkbox"> <span>${esc(ru ? 'Подписать брачный договор' : 'Include Prenuptial Agreement')}</span></label>
          <label class="${TW.schemaFieldInline}"><input id="wedding-honeymoon-chk" type="checkbox"> <span>${esc(ru ? 'Медовый месяц' : 'Include Honeymoon')}</span></label>
        </div>
        <div id="wedding-modal-preview" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт стоимости церемонии…' : 'Calculating ceremony cost…')}</div>
        ${foot ? '' : modalFooter(wedFootHTML, '')}
      </div>`;
    if (foot) foot.innerHTML = wedFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const tierSel = body.querySelector<HTMLSelectElement>('#wedding-tier-sel');
    const surnameSel = body.querySelector<HTMLSelectElement>('#wedding-surname-sel');
    const prenupChk = body.querySelector<HTMLInputElement>('#wedding-prenup-chk');
    const honeymoonChk = body.querySelector<HTMLInputElement>('#wedding-honeymoon-chk');
    const wedPrev = body.querySelector<HTMLElement>('#wedding-modal-preview');
    const buildWedPayload = (): PanelRecord => ({
      target_id: targetId,
      wedding_tier: (tierSel && tierSel.value) || 'modest',
      prenup: Boolean(prenupChk && prenupChk.checked),
      honeymoon: Boolean(honeymoonChk && honeymoonChk.checked),
      surname_choice: (surnameSel && surnameSel.value) || 'keep',
    });
    const refreshWeddingPreview = async (): Promise<void> => {
      if (!wedPrev) return;
      try {
        const res = await rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: 'marry', payload: buildWedPayload() });
        wedPrev.innerHTML = renderPreviewSummaryHTML(res, state.lang);
      } catch {
        wedPrev.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
      }
    };
    [tierSel, surnameSel, prenupChk, honeymoonChk].forEach((el) => {
      if (el) el.addEventListener('change', () => void refreshWeddingPreview());
    });
    void refreshWeddingPreview();
    const wedBtn = footScope.querySelector<HTMLButtonElement>('#btn-wedding-submit');
    if (wedBtn && onApply) {
      wedBtn.addEventListener('click', () => {
        void submitModalCommand(dlg, onApply, 'marry', buildWedPayload(), { errorEl: body.querySelector<HTMLElement>('#social-modal-error'), submitBtn: wedBtn });
      });
    }
  } else if (kind === 'dispute' && partner) {
    if (titleEl) titleEl.textContent = ru ? `Разрешение конфликта · ${String(partner.name || '')}` : `Resolve Dispute · ${String(partner.name || '')}`;
    const opts: [string, string][] = [
      ['talk_it_out', ru ? 'Спокойно обсудить' : 'Talk It Out'],
      ['compromise', ru ? 'Найти компромисс' : 'Compromise'],
      ['apologize', ru ? 'Извиниться' : 'Apologize'],
      ['couples_counseling', ru ? 'Семейная терапия' : 'Couples Counseling'],
      ['trial_separation', ru ? 'Временная пауза' : 'Trial Separation'],
      ['ultimatum_or_escalate', ru ? 'Ультиматум' : 'Ultimatum'],
    ];
    const dispFootHTML = `<button class="${btnClass()}" data-close="dlg-social-modal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`;
    body.innerHTML = `
      <div class="form-stack">
        <div id="social-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
        ${partner.dispute_topic_text ? `<div class="${pillClass({ tone: 'warn' })}">${esc(resolveText(partner.dispute_topic_text, ''))}</div>` : ''}
        <div class="form-stack">
          ${opts.map(([ak, al]) => {
            const dispVariant = ak === 'talk_it_out' ? 'primary' : ak === 'ultimatum_or_escalate' ? 'danger' : 'secondary';
            return `<button class="${btnClass({ variant: dispVariant })}" data-dispute-act="${ak}" type="button">${esc(al)}</button>`;
          }).join('')}
        </div>
        ${foot ? '' : modalFooter(dispFootHTML, '')}
      </div>`;
    if (foot) foot.innerHTML = dispFootHTML;
    footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const errEl = body.querySelector<HTMLElement>('#social-modal-error');
    body.querySelectorAll<HTMLButtonElement>('[data-dispute-act]').forEach((b) => {
      b.addEventListener('click', async () => {
        const actionKind = b.dataset.disputeAct;
        if (actionKind === 'ultimatum_or_escalate') {
          const ok = await confirmDialog({
            title: ru ? 'Поставить ультиматум партнёру?' : 'Issue Ultimatum to Partner?',
            message: ru ? 'Жёсткая эскалация конфликта может немедленно привести к разрыву отношений или разводу.' : 'Escalating with an ultimatum risks immediate breakup or divorce.',
            confirmLabel: ru ? 'Поставить ультиматум' : 'Issue Ultimatum',
            cancelLabel: ru ? 'Отмена' : 'Cancel',
            danger: true,
          });
          if (!ok) return;
        }
        if (onApply) {
          void submitModalCommand(dlg, onApply, 'resolve_dispute', { partner_id: Number(partner.person_id || partner.entity_id || 0), action_kind: actionKind }, { errorEl: errEl, submitBtn: b });
        }
      });
    });
  }
  if (!dlg.open) dlg.showModal();
}

// E. Detailed Person / NPC Dossier Modal (#dlg-person-detail · PT-22 / PT-43)
export function renderPersonDossierModal(
  detailData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  extra: ProfileExtraOptions = {},
): void {
  const dlg = $('dlg-person-detail') as HTMLDialogElement | null;
  const body = $('person-detail-modal-body');
  const foot = $('person-detail-modal-foot');
  const titleEl = $('dlg-person-detail-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if (!detailData || !detailData.meta) {
    body.innerHTML = renderSkeleton('profile');
    if (!dlg.open) dlg.showModal();
    return;
  }
  const m = detailData.meta as PanelRecord;
  const name = resolveText(m.full_name, '—');
  const relTxt = resolveText(m.relation_text || humanizeEnum(m.relation), '');
  const loc = [m.city, m.country].filter(Boolean).join(', ');
  const headerSub = [relTxt, formatAge((m.age_years as number | string | null | undefined) || 0, state.lang), loc, m.occupation].filter(Boolean).join(' · ');
  if (titleEl) titleEl.textContent = `${name}${relTxt ? ` · ${relTxt}` : ''}`;

  const compat = Math.round(Number(m.compatibility || 0));
  const compatTone: PillTone = compat >= 75 ? 'pos' : compat >= 50 ? 'accent' : 'warn';
  const factors = (Array.isArray(m.compat_factors) ? m.compat_factors : []) as PanelRecord[];
  const bloodRelSet = new Set(['parent', 'mother', 'father', 'sibling', 'child', 'grandparent', 'grandchild', 'aunt_uncle', 'cousin']);
  const isBloodRelative = bloodRelSet.has(String(m.relation || '').toLowerCase());
  const isCommittedPartner = ['spouse', 'civil_partner', 'partner'].includes(String(m.relation || '').toLowerCase());
  const hasExplicitEmptyCompat = m.compatibility_label !== undefined && String(m.compatibility_label || '').trim() === '';
  const showCompat = m.alive !== false && !isBloodRelative && !hasExplicitEmptyCompat && (compat > 0 || factors.length > 0);
  const traits = Array.isArray(m.traits_text) && m.traits_text.length ? m.traits_text : (Array.isArray(m.traits) ? m.traits.map(humanizeEnum) : []);
  const shared = (Array.isArray(m.shared_history) ? m.shared_history : []) as PanelRecord[];
  const ties = (Array.isArray(m.ties) ? m.ties : []) as PanelRecord[];
  const acts = (Array.isArray(m.available_actions) ? m.available_actions : []) as PanelRecord[];
  const degrees = (Array.isArray(m.earned_degrees) ? m.earned_degrees : []) as PanelRecord[];
  const pid = Number(m.person_id || m.entity_id || 0);

  const axisRow = (lbl: string, val: unknown, fillTone: BarFillTone = 'accent'): string => {
    const clamped = Math.max(0, Math.min(100, Math.round(Number(val || 0))));
    return `
      <div class="${TW.statBarRow}">
        <div class="${TW.kvRow}"><span>${esc(lbl)}</span><span class="${cx(TW.num, TW.bold)}">${clamped}/100</span></div>
        <div class="${TW.barTrack}"><div class="${barFillClass(fillTone)}" style="width:${clamped}%"></div></div>
      </div>`;
  };

  body.innerHTML = `
    <div class="${TW.subCard}">
      <div class="${TW.kvRow}">
        <div>
          <div class="${TW.bold}">${esc(headerSub || name)}</div>
          <div class="${cx(TW.muted, TW.smallNote)}">
            ${esc(resolveText(m.gender_text || humanizeEnum(m.gender), ''))}
            ${m.nationality ? ` · ${esc(resolveText(m.nationality, ''))}` : ''}
            ${m.employer ? ` · ${esc(resolveText(m.employer, ''))}` : ''}
            ${degrees.length ? ` · ${esc(degrees.map((d) => humanizeEnum(d.tier)).join(', '))}` : ''}
          </div>
        </div>
        <div class="${TW.footerBtnGroup}">
          ${m.alive !== false && pid > 0 ? segmentedControl([
            { key: 'pin_high', label: ru ? 'Важный' : 'Pin High' },
            { key: 'pin_normal', label: ru ? 'Обычный' : 'Normal' },
            { key: 'pin_low', label: ru ? 'Редко' : 'Pin Low' },
          ], String(m.pin_level || m.contact_pin || 'pin_normal'), 'data-dossier-pin') : ''}
          <span class="${pillClass({ tone: m.alive === false ? '' : 'pos' })}">${esc(m.alive === false ? `${String(m.birth_year || '?')}–${String(m.death_year || '?')}` : `${ru ? 'Здоровье' : 'Health'} ${Math.round(Number(m.health || 0))}`)}</span>
        </div>
      </div>
    </div>

    <div class="${showCompat ? TW.cardGrid2 : 'form-stack'}">
      <div class="${cx(TW.subCard, TW.formStack)}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Оси отношений' : 'Relationship Axes')}</div>
        ${axisRow(ru ? 'Близость и доверие' : 'Closeness & Trust', m.strength ?? m.trust ?? 0, 'healthy')}
        ${Number(m.romance || 0) > 0 ? axisRow(ru ? 'Романтика' : 'Romance', m.romance, 'accent') : ''}
        ${axisRow(ru ? 'Влияние / Уважение' : 'Influence & Respect', m.influence ?? 50, 'accent')}
        ${Number(m.strain || 0) > 0 ? axisRow(ru ? 'Напряжение' : 'Strain', m.strain, 'caution') : ''}
      </div>

      ${showCompat ? `
      <div class="${cx(TW.subCard, TW.formStack)}">
        <div class="${TW.sectionHeaderRow}">
          <span class="${TW.kvLblWithTip}">
            <strong class="${TW.sectionTitle}">${esc(ru ? 'Совместимость' : 'Compatibility')}</strong>
            ${infoPopover({
              label: ru ? 'Совместимость' : 'Compatibility',
              what: ru ? 'Интегральная оценка совпадения ценностей, уклада, интересов и химии.' : 'Composite alignment across core values, lifestyle cadence, shared interests, and chemistry.',
            })}
          </span>
          <span class="${pillClass({ tone: compatTone })}">${compat}% ${esc(resolveText(m.compat_tier_text, ''))}</span>
        </div>
        ${factors.length
          ? factors.map((f) => `<div class="${cx(TW.kvRow, TW.smallNote)}"><span>${esc(resolveText(f.label || humanizeEnum(f.key), ''))}</span><span class="${cx(TW.num, TW.bold, Number(f.delta || 0) >= 0 ? TW.pos : TW.neg)}">${esc(resolveText(f.delta_text, `${Number(f.delta || 0) >= 0 ? '+' : ''}${Math.round(Number(f.delta || 0))}`))}</span></div>`).join('')
          : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Подробные факторы раскрываются по мере сближения.' : 'Detailed compatibility factors reveal as you spend more time together.')}</div>`}
      </div>` : ''}
    </div>

    ${traits.length ? `
    <div class="${TW.subCard}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Черты характера' : 'Personality Traits')}</div>
      <div class="${TW.chipRow}">${traits.map((tr) => `<span class="${pillClass()}">${esc(resolveText(tr, ''))}</span>`).join('')}</div>
    </div>` : ''}

    <div class="${TW.cardGrid2}">
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Общая история' : 'Shared History & Milestones')}</div>
        ${shared.length
          ? shared.slice(0, 6).map((h) => `<div class="${TW.smallNote}"><span class="${cx(TW.num, TW.muted)}">${esc(resolveText(h.date || h.year, ''))}</span> · ${esc(resolveText(h.text, ''))}</div>`).join('')
          : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Общих записей в хронике пока нет.' : 'No shared chronicle memories yet.')}</div>`}
      </div>
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Семья и связи' : 'Family & Financial Ties')}</div>
        ${m.finances_text ? `<div class="${cx(TW.kvRow, TW.smallNote)}"><span class="${TW.muted}">${esc(ru ? 'Личные финансы' : 'Personal Finances')}</span><span class="${cx(TW.num, TW.bold)}">${esc(resolveText(m.finances_text, ''))}</span></div>` : ''}
        ${ties.length
          ? ties.slice(0, 6).map((ti) => `<div class="${cx(TW.kvRow, TW.smallNote)}"><span>${esc(resolveText(ti.name, ''))}${ti.is_player ? ` (${esc(ru ? 'Вы' : 'You')})` : ''}</span><span class="${TW.muted}">${esc(resolveText(ti.relation_text || humanizeEnum(ti.relation), ''))}</span></div>`).join('')
          : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Дополнительных связей не записано.' : 'No other close ties listed.')}</div>`}
      </div>
    </div>

    <div id="person-detail-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>`;

  const dossierFootHTML = (m.alive !== false && pid > 0) ? (() => {
    const secondaryBtns = [
      `<button class="${btnClass()}" data-close="dlg-person-detail" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`,
    ];
    if (isCommittedPartner) {
      secondaryBtns.push(`<button class="${btnClass()}" id="btn-dossier-family-plan" type="button">${esc(ru ? 'Обсудить семью и детей' : 'Family Planning')}</button>`);
    }
    const primaryBtns: string[] = [];
    const reunionKinds = new Set(['sponsor_relative_visa', 'move_in']);
    for (const a of acts) {
      const lbl = resolveText(a.title || a.label || humanizeEnum(a.kind), '');
      if (a.enabled === false) {
        secondaryBtns.push(lockedAction({
          label: lbl,
          shortReason: ru ? 'Недоступно' : 'Locked',
          reason: resolveText(a.reason || a.lock_reason || a.blocked_reason, ru ? 'Действие пока недоступно' : 'Action currently unavailable'),
        }));
        continue;
      }
      const kindStr = String(a.kind || '');
      const cmdStr = String(a.command_type || a.cmd || '');
      const isReunion = reunionKinds.has(kindStr) || cmdStr === 'modern:cmd:sponsor_relative_visa';
      const wantPrimary = isReunion || (!primaryBtns.length && (kindStr === 'marry' || kindStr === 'propose' || kindStr === 'date_night'));
      const actBtnCls = btnClass({ variant: wantPrimary ? 'primary' : 'secondary' });
      const btnHtml = `<button class="${actBtnCls}" data-dossier-cmd="${esc(cmdStr)}" data-dossier-kind="${esc(kindStr)}" data-dossier-payload="${esc(JSON.stringify(a.payload || {}))}" type="button">${esc(lbl)}</button>`;
      if (wantPrimary) primaryBtns.push(btnHtml);
      else secondaryBtns.push(btnHtml);
    }
    const spendTimeBtnCls = btnClass({ variant: !primaryBtns.length ? 'primary' : 'secondary' });
    const spendTimeBtn = `<button class="${spendTimeBtnCls}" data-dossier-cmd="social_action" data-dossier-payload="${esc(JSON.stringify({ target_id: pid, kind: 'deepen_bond' }))}" type="button">${esc(ru ? 'Провести время' : 'Spend Quality Time')}</button>`;
    if (!primaryBtns.length) {
      primaryBtns.push(spendTimeBtn);
    } else {
      secondaryBtns.push(spendTimeBtn);
    }
    return `${secondaryBtns.join('')}${primaryBtns.join('')}`;
  })() : `<button class="${btnClass()}" data-close="dlg-person-detail" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;

  if (foot) {
    foot.innerHTML = dossierFootHTML;
  } else {
    body.innerHTML += modalFooter(dossierFootHTML, '');
  }
  const footScope: HTMLElement = foot || body;

  footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  body.querySelectorAll<HTMLElement>('[data-dossier-pin]').forEach((b) => {
    b.addEventListener('click', () => {
      if (onApply && pid > 0) void onApply('set_contact_pin', { target_id: pid, pin: b.dataset.dossierPin || 'pin_normal' });
    });
  });
  const fpBtn = footScope.querySelector('#btn-dossier-family-plan');
  if (fpBtn) {
    fpBtn.addEventListener('click', () => {
      dlg.close();
      if (typeof extra.onOpenFamilyPlanning === 'function') {
        (extra.onOpenFamilyPlanning as (partner: PanelRecord) => void)(m);
        return;
      }
      const fpView = state.domainViews && state.domainViews.family_plan as PanelRecord | undefined;
      const fpm = ((fpView && fpView.meta) || {}) as PanelRecord;
      openFamilyPlanningModal(fpm, true, onApply, state.lang);
    });
  }
  const errEl = body.querySelector<HTMLElement>('#person-detail-error');
  footScope.querySelectorAll<HTMLButtonElement>('[data-dossier-cmd]').forEach((b) => {
    b.addEventListener('click', () => {
      if (!onApply) return;
      let payload: PanelRecord = {};
      try { payload = JSON.parse(b.dataset.dossierPayload || '{}') as PanelRecord; } catch { payload = {}; }
      const cmd = b.dataset.dossierCmd || '';
      if (cmd === 'divorce') {
        const opened = openLabeledFieldsModal({
          id: 'dlg-dossier-divorce',
          title: ru ? 'Оформление развода' : 'Divorce Proceedings',
          bodyHtml: `
            <label class="${TW.fieldLabel}" for="divorce-mode-sel"><span>${esc(ru ? 'Формат развода' : 'Divorce Mode')}</span>
              <select id="divorce-mode-sel" class="${TW.selectInput}">
                <option value="amicable">${esc(ru ? 'По взаимному согласию' : 'Amicable')}</option>
                <option value="contested">${esc(ru ? 'Спорный (судебный)' : 'Contested')}</option>
                <option value="annulment">${esc(ru ? 'Аннулирование брака' : 'Annulment')}</option>
                <option value="khula">${esc(ru ? 'Хула (Khula)' : 'Khula')}</option>
              </select>
            </label>
            <label class="${TW.fieldLabel}" for="divorce-custody-sel"><span>${esc(ru ? 'Опека над детьми' : 'Custody Preference')}</span>
              <select id="divorce-custody-sel" class="${TW.selectInput}">
                <option value="shared">${esc(ru ? 'Совместная опека' : 'Shared Custody')}</option>
                <option value="primary_actor">${esc(ru ? 'Основная опека у вас' : 'Primary with You')}</option>
                <option value="primary_other">${esc(ru ? 'Основная опека у супруга(и)' : 'Primary with Spouse')}</option>
              </select>
            </label>
            <label class="${TW.fieldLabel}" for="divorce-surname-sel"><span>${esc(ru ? 'Фамилия' : 'Surname')}</span>
              <select id="divorce-surname-sel" class="${TW.selectInput}">
                <option value="keep">${esc(ru ? 'Оставить текущую' : 'Keep Current')}</option>
                <option value="revert_birth">${esc(ru ? 'Вернуть фамилию при рождении' : 'Revert to Birth Surname')}</option>
              </select>
            </label>`,
          confirmLabel: ru ? 'Подать на развод' : 'File Divorce',
          danger: true,
          cmd: 'divorce',
          buildPayload: (mBody) => {
            const mSel = mBody.querySelector<HTMLSelectElement>('#divorce-mode-sel');
            const cSel = mBody.querySelector<HTMLSelectElement>('#divorce-custody-sel');
            const sSel = mBody.querySelector<HTMLSelectElement>('#divorce-surname-sel');
            return {
              ...payload,
              spouse_id: Number(payload.spouse_id || pid),
              mode: (mSel && mSel.value) || 'amicable',
              custody_pref: (cSel && cSel.value) || 'shared',
              surname_choice: (sSel && sSel.value) || 'keep',
            };
          },
          onApply,
        });
        if (opened) return;
      } else if (cmd === 'request_intro') {
        const opened = openLabeledFieldsModal({
          id: 'dlg-dossier-intro',
          title: ru ? 'Попросить знакомство' : 'Request Introduction',
          bodyHtml: `<label class="${TW.fieldLabel}" for="intro-target-kind"><span>${esc(ru ? 'Кого вы ищете' : 'Target Connection')}</span>
            <select id="intro-target-kind" class="${TW.selectInput}">
              <option value="mentor">${esc(ru ? 'Наставник' : 'Mentor')}</option>
              <option value="investor">${esc(ru ? 'Инвестор' : 'Investor')}</option>
              <option value="client">${esc(ru ? 'Клиент' : 'Client')}</option>
              <option value="boss">${esc(ru ? 'Руководитель / Найм' : 'Hiring Manager / Boss')}</option>
            </select></label>`,
          confirmLabel: ru ? 'Запросить' : 'Request Intro',
          cmd: 'request_intro',
          buildPayload: (mBody) => {
            const sel = mBody.querySelector<HTMLSelectElement>('#intro-target-kind');
            return { ...payload, broker_id: Number(payload.broker_id || pid), target_kind: (sel && sel.value) || 'mentor' };
          },
          onApply,
        });
        if (opened) return;
      } else if (cmd === 'network_give') {
        const opened = openLabeledFieldsModal({
          id: 'dlg-dossier-netgive',
          title: ru ? 'Помочь контакту в сети' : 'Give Value to Contact',
          bodyHtml: `<label class="${TW.fieldLabel}" for="netgive-kind-sel"><span>${esc(ru ? 'Вид помощи' : 'Support Kind')}</span>
            <select id="netgive-kind-sel" class="${TW.selectInput}">
              <option value="help_project">${esc(ru ? 'Помочь с проектом' : 'Help with Project')}</option>
              <option value="write_reference">${esc(ru ? 'Написать рекомендацию' : 'Write Reference')}</option>
              <option value="offer_intro">${esc(ru ? 'Познакомить с нужным человеком' : 'Offer Introduction')}</option>
              <option value="mentor_guidance">${esc(ru ? 'Дать наставнический совет' : 'Mentor Guidance')}</option>
              <option value="gift_support">${esc(ru ? 'Подарок / поддержка' : 'Gift Support')}</option>
            </select></label>`,
          confirmLabel: ru ? 'Помочь' : 'Confirm',
          cmd: 'network_give',
          buildPayload: (mBody) => {
            const sel = mBody.querySelector<HTMLSelectElement>('#netgive-kind-sel');
            return { ...payload, target_id: Number(payload.target_id || pid), kind: (sel && sel.value) || 'help_project' };
          },
          onApply,
        });
        if (opened) return;
      }
      if (cmd) {
        void submitModalCommand(dlg, onApply, cmd, payload, { errorEl: errEl, submitBtn: b });
      }
    });
  });
  if (!dlg.open) dlg.showModal();
}
