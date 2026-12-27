/* Localized Chrome DOM Labels & Planned Action Queue Strip */

import { state, UI_COPY, $ } from '../state.js';
import { esc, resolveActiveDisplayCurrency } from '../format.js';
import { TW, btnClass, cx } from '../tw_classes.js';
import { t, humanizeEnum } from '../i18n_ui.js';
import { updateDesktopChromeLang } from '../desktop_chrome.js';
import { updatePlayButtonUI, updateBoundaryButtonUI } from './visibility_playback.js';
import type {
  OverviewExt,
  PlannedActionDTO,
  PlannedQueueHandlers,
} from '../types/actions.js';

export function applyLocalizedChromeLabels(): void {
  const ru = state.lang === 'ru';
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const setText = (id: string, txt: string): void => {
    const el = $(id);
    if (el) el.textContent = txt;
  };
  const setPlaceholder = (id: string, txt: string): void => {
    const el = $(id) as HTMLInputElement | HTMLTextAreaElement | null;
    if (el) el.placeholder = txt;
  };
  const setTipAttr = (id: string, txt: string, alsoAria = false): void => {
    const el = $(id);
    if (!el) return;
    el.title = txt;
    if (alsoAria) el.setAttribute('aria-label', txt);
  };
  const setAriaSel = (sel: string, txt: string): void => {
    document.querySelectorAll(sel).forEach((el) => { el.setAttribute('aria-label', txt); });
  };
  const setOpts = (id: string, entries: readonly (readonly [number, string])[]): void => {
    const sel = $(id) as HTMLSelectElement | null;
    if (!sel || !sel.options) return;
    entries.forEach(([idx, txt]) => {
      if (sel.options[idx]) sel.options[idx].text = txt;
    });
  };

  if (typeof document !== 'undefined') {
    if (document.documentElement) document.documentElement.lang = state.lang || 'en';
    document.title = ru ? 'Birthseed — Рабочая станция симуляции жизни' : 'Birthseed — Life Simulation Workstation';
  }

  updatePlayButtonUI();
  updateBoundaryButtonUI();
  setText('btn-step-1', ru ? '+1м' : '+1m');
  setText('btn-step-3', ru ? '+3м' : '+3m');
  setTipAttr('btn-main-menu', ru ? 'Главное меню' : 'Main Menu', true);
  setTipAttr('btn-play', ru ? 'Старт / Пауза (Пробел)' : 'Play / Pause (Space)');
  setTipAttr('btn-speed', ru ? 'Скорость симуляции (1–5)' : 'Cycle Playback Speed (1–5)');
  setTipAttr('btn-step-1', ru ? 'Шаг на 1 месяц (.)' : 'Advance 1 month (.)');
  setTipAttr('btn-step-3', ru ? 'Промотать 3 месяца подряд' : 'Simulate 3 months live');
  setTipAttr('btn-step-boundary', ru ? 'Симулировать на макс. скорости до события или вехи' : 'Simulate live at max speed until next event or milestone');
  setTipAttr('btn-autopilot', ru ? 'Переключить автопилот' : 'Toggle Autopilot');
  setTipAttr('btn-actions', ru ? 'Центр действий (Ctrl+K или /)' : 'Action Command Palette (Ctrl+K or /)');
  setTipAttr('btn-save', ru ? 'Быстрое сохранение (F5 / Ctrl+S)' : 'Quick Save Snapshot (F5 / Ctrl+S)');
  setTipAttr('btn-settings', ru ? 'Настройки (F2)' : 'Settings (F2)', true);
  setTipAttr('btn-open-vitals', ru ? 'Открыть инспектор состояния (W)' : 'Open Vitals Inspector (W)');
  setTipAttr('btn-notifications', ru ? 'История уведомлений' : 'Notification History');
  setTipAttr('btn-intr-minimize', ru ? 'Свернуть, чтобы осмотреть вкладки' : 'Minimize to inspect tabs');
  setTipAttr('btn-launch-copy-weekly', ru ? 'Скопировать код испытания' : 'Copy Weekly Code');
  setTipAttr('btn-roll-given', ru ? 'Случайное имя' : 'Roll Given Name');
  setTipAttr('btn-roll-surname', ru ? 'Случайная фамилия' : 'Roll Surname');
  setAriaSel('[data-close], #btn-close-in-progress, #btn-close-notif, #btn-confirm-cancel-x', ru ? 'Закрыть' : 'Close');
  setAriaSel('#btn-coaching-dismiss', ru ? 'Скрыть подсказку' : 'Dismiss tip');
  setAriaSel('#btn-menu-close', ru ? 'Вернуться в рабочую станцию' : 'Return to Workstation');
  setAriaSel('.topbar-transport', ru ? 'Управление временем симуляции' : 'Simulation Time Controls');
  setAriaSel('#topbar-win-controls', ru ? 'Управление окном' : 'Window Controls');
  setAriaSel('aside.pane-left', ru ? 'Сводка персонажа' : 'Character Summary');
  setAriaSel('.focus-grid', ru ? 'Фокус месяца' : 'Monthly Focus');
  setAriaSel('section.pane-center', ru ? 'Основная рабочая область' : 'Primary Workspace');
  setAriaSel('#primary-tablist', ru ? 'Разделы рабочей области' : 'Workspace Sections');
  setAriaSel('#minimized-decision-banner', ru ? 'Ожидающее решение' : 'Pending Decision');
  setAriaSel('aside.pane-right', ru ? 'Состояние и связи' : 'Diagnostics and Bonds');
  setAriaSel('#footer-hotkeys', ru ? 'Горячие клавиши' : 'Keyboard Shortcuts');
  setAriaSel('#in-progress-popover', ru ? 'Активные процессы' : 'In Progress');
  setAriaSel('#notif-drawer', ru ? 'Уведомления' : 'Notifications');
  setAriaSel('.launch-mode-tabs', ru ? 'Режим запуска' : 'Launch Mode');
  setAriaSel('#studio-preset-select', ru ? 'Сохранённые пресеты персонажа' : 'Saved Character Presets');
  setAriaSel('#launch-studio-mode', ru ? 'Режим распределения качеств' : 'Attribute Allocation Mode');
  setAriaSel('.settings-tabs', ru ? 'Разделы настроек' : 'Settings Categories');
  setAriaSel('[role="radiogroup"]', ru ? 'Ценовой базис' : 'Price Basis');
  setAriaSel('#panel-story .sub-nav', ru ? 'Разделы истории' : 'Story Views');
  setAriaSel('#panel-life .sub-nav', ru ? 'Разделы жизни' : 'Life Views');
  setAriaSel('#panel-money .sub-nav', ru ? 'Разделы финансов' : 'Money Views');
  setAriaSel('#panel-world .sub-nav', ru ? 'Разделы мира' : 'World Views');
  setAriaSel('#panel-people .sub-nav', ru ? 'Разделы людей и власти' : 'People and Power Views');

  setText('lbl-next-event', state.boundaryRunning ? t('top.stop_event') : t('top.next_event'));
  setText('lbl-autopilot', t('top.auto_off'));
  setText('lbl-actions', t('top.actions'));
  const saveBtn = $('btn-save');
  if (!saveBtn || !saveBtn.classList.contains('is-saved')) {
    setText('lbl-save', t('top.save'));
  }
  setText('lbl-vitals-inspect', t('vitals.inspect'));
  setText('dlg-vitals-title', t('vitals.title'));
  setText('lbl-vit-tab-overview', t('vitals.tab.overview'));
  setText('lbl-vit-tab-health', t('vitals.tab.health'));
  setText('lbl-vit-tab-stress', t('vitals.tab.stress'));
  setText('lbl-vit-tab-load', t('vitals.tab.load'));
  setText('lbl-vit-tab-resilience', t('vitals.tab.resilience'));
  setText('lbl-vit-switch-hint', ru ? 'Вкладка' : 'Switch Tab');
  setText('lbl-vit-esc-hint', ru ? 'Закрыть' : 'Close');
  setText('btn-vitals-done', ru ? 'Готово' : 'Done');
  setText('dlg-identity-title', t('identity.title'));
  setText('dlg-biz-launch-title', t('biz.launch_title'));
  setText('dlg-biz-levers-title', t('biz.levers_title'));
  setText('main-menu-subtitle', t('menu.subtitle'));
  setText('lbl-menu-continue', t('menu.continue'));
  setText('lbl-menu-new-life', t('menu.new_life'));
  setText('lbl-menu-new-life-sub', ru ? 'Случайное рождение · Конструктор · Сценарии' : 'Random Birth · Custom Sandbox · Scenarios');
  setText('lbl-menu-load', t('menu.load_life'));
  setText('lbl-menu-hof', t('menu.hall_of_fame'));
  setText('lbl-menu-settings', t('menu.settings'));
  setText('lbl-menu-mods', t('menu.mods'));
  setText('lbl-menu-tutorial', t('menu.tutorial'));
  setText('lbl-menu-exit', t('menu.close'));
  setText('main-menu-meta-stamp', ru ? '186 стран · Макро v4' : '186 Countries · Macro v4');
  setText('lbl-menu-recent-saves', t('menu.recent_saves'));
  setText('btn-menu-manage-saves', t('pane.all'));
  setText('dlg-save-load-title', t('save_load.title'));
  setText('btn-sl-quick-save', t('save_load.quick_save'));
  setText('btn-sl-new-life', t('save_load.new_life'));
  setText('lbl-sl-open-folder', t('save_load.open_folder'));
  setPlaceholder('sl-search', t('save_load.search'));
  document.querySelectorAll<HTMLElement>('[data-sl-filter]').forEach((b) => {
    const f = b.dataset.slFilter;
    if (f === 'all') b.textContent = t('save_load.filter_all');
    else if (f === 'manual') b.textContent = t('save_load.filter_manual');
    else if (f === 'auto') b.textContent = t('save_load.filter_auto');
    else if (f === 'branch') b.textContent = t('save_load.filter_branch');
    else if (f === 'ironman') b.textContent = t('save_load.filter_ironman');
  });
  setText('lbl-foot-queue', t('foot.planned'));
  setText('lbl-planned-queue-head', t('foot.planned'));
  setText('lbl-in-progress', t('foot.in_progress'));
  setText('lbl-in-progress-head', t('foot.in_progress'));
  setText('lbl-notif-head', t('foot.notifications'));
  setText('lbl-opps-tag', t('opp.actionable'));
  setText('lbl-cmd-enter-hint', t('act.enter_hint'));
  setText('lbl-cmd-esc-hint', ru ? 'Закрыть' : 'Close');
  setText('dlg-packs-title', ru ? 'Моды и языковые пакеты' : 'Mod & Locale Packs');
  setText('lbl-copy-weekly', ru ? 'Копировать код' : 'Copy Code');

  setText('lbl-tab-story', t('nav.story'));
  setText('lbl-tab-life', t('nav.life'));
  setText('lbl-tab-money', t('nav.money'));
  setText('lbl-tab-world', t('nav.world'));
  setText('lbl-tab-people', t('nav.people'));

  setText('lbl-dossier', copy.dossier);
  setText('lbl-focus', t('pane.focus'));
  setText('lbl-cashflow', copy.cashflow);
  setText('lbl-trajectory', copy.trajectory);
  setText('lbl-markets', copy.markets);
  setText('lbl-vitals', copy.vitals);
  setText('lbl-kinship', t('pane.kinship'));
  setText('lbl-opps', copy.opps);

  setText('lbl-cf-nw', t('top.networth'));
  setText('lbl-cf-cash', copy.cfCash);
  setText('lbl-cf-in', copy.cfIn);
  setText('lbl-cf-out', copy.cfOut);
  setText('lbl-cf-net', copy.cfNet);
  setText('lbl-cf-eq', copy.cfEq);
  setText('lbl-cf-debt', copy.cfDebt);

  setText('btn-view-cashflow', t('pane.details'));
  setText('btn-view-trajectory', t('pane.full_chart'));
  setText('btn-view-markets', t('pane.all'));
  setText('btn-view-kinship', t('pane.family_tree'));

  // Story controls
  setText('lbl-memoir-voice', t('story.voice'));
  setText('lbl-memoir-scope', t('story.scope'));
  setText('lbl-export-menu', t('pane.export'));
  setText('lbl-exp-pdf', t('pane.export_pdf'));
  setText('lbl-exp-md', t('pane.export_md'));
  setText('lbl-exp-json', t('pane.export_json'));
  setText('lbl-chron-milestones', t('story.milestones'));
  setText('lbl-add-note', t('story.add_note'));
  setPlaceholder('chron-search', t('story.search'));
  setText('lbl-prev-chap', t('story.prev'));
  setText('lbl-next-chap', t('story.next'));
  setText('btn-toggle-log', t('story.toggle_log'));

  const mvSel = $('memoir-voice') as HTMLSelectElement | null;
  if (mvSel) {
    const opts = mvSel.options;
    if (opts[0]) opts[0].text = t('story.voice_auto');
    if (opts[1]) opts[1].text = t('story.voice_literary');
    if (opts[2]) opts[2].text = t('story.voice_chronicle');
  }
  const msSel = $('memoir-scope') as HTMLSelectElement | null;
  if (msSel) {
    const opts = msSel.options;
    if (opts[0]) opts[0].text = t('story.scope_actor');
    if (opts[1]) opts[1].text = t('story.scope_dynasty');
  }

  // Footer shortcuts (UP-08 PC Strategy Keymap)
  setText('lbl-foot-play', t('foot.play'));
  setText('lbl-foot-step', t('foot.step1'));
  setText('lbl-foot-actions', t('foot.actions'));
  setText('lbl-foot-save', t('foot.save'));
  setText('lbl-foot-load', t('foot.load'));
  setText('lbl-foot-help', t('foot.help'));
  setText('dlg-shortcuts-title', t('help.title'));
  setText('footer-seq', ru ? `Месяц ${(state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0}` : `Month ${(state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0}`);

  // Modals
  setText('lbl-intr-badge', t('intr.required'));
  setText('lbl-intr-minimize', t('intr.minimize'));
  setText('min-dec-badge', t('intr.required'));
  setText('btn-reopen-interrupt', t('intr.reopen'));
  setText('dlg-note-title', t('story.note_title'));
  setPlaceholder('note-modal-input', t('story.note_placeholder'));
  setText('btn-note-modal-save', t('story.note_save'));
  setText('btn-note-modal-cancel', t('story.note_cancel'));
  setText('dlg-actions-title', t('act.title'));
  setPlaceholder('cmd-search', t('act.search'));
  setText('btn-cmd-preview', t('act.preview'));
  setText('btn-cmd-apply', t('act.execute'));
  setText('lbl-adv-payload', t('act.adv_payload'));

  // 5-Tab Settings Modal labels
  setText('dlg-settings-title', t('set.title'));
  setText('lbl-set-tab-appearance', t('set.tab.appearance'));
  setText('lbl-set-tab-money', t('set.tab.money'));
  setText('lbl-set-tab-gameplay', t('set.tab.gameplay'));
  setText('lbl-set-tab-audio', t('set.tab.audio'));
  setText('lbl-set-tab-tools', t('set.tab.tools'));
  setText('lbl-set-theme', t('set.theme'));
  setText('lbl-set-lang', t('set.lang'));
  setText('lbl-set-font-scale', t('set.font_scale'));
  setText('lbl-set-currency', t('set.currency'));
  setText('lbl-set-units', t('set.units'));
  setText('lbl-set-price-basis', t('set.price_basis'));
  setText('lbl-pb-nominal', t('set.price_nominal'));
  setText('lbl-pb-nominal-desc', t('set.price_nominal_desc'));
  setText('lbl-pb-real', t('set.price_real'));
  setText('lbl-pb-real-desc', t('set.price_real_desc'));
  setText('lbl-pb-ppp', t('set.price_ppp'));
  setText('lbl-pb-ppp-desc', t('set.price_ppp_desc'));
  setText('lbl-set-play-speed', t('set.play_speed'));
  setText('lbl-set-content-filter', t('set.content_filter'));
  setText('lbl-set-cadence', ru ? 'Шаг хода по умолчанию' : 'Default Cadence');
  setText('lbl-set-storyteller', ru ? 'Темп рассказчика' : 'Storyteller Preset');
  setText('lbl-set-pronoun', ru ? 'Политика местоимений' : 'Pronoun Policy');
  setText('lbl-set-autopilot-preset', ru ? 'Характер автопилота' : 'Autopilot Preset');
  setText('lbl-set-ap-milestones', ru ? 'Паузы автопилота на ключевых вехах' : 'Autopilot Milestone Guardrails');
  setText('lbl-ap-ms-marriage', ru ? 'Брак или предложение' : 'Marriage or proposal');
  setText('lbl-ap-ms-child', ru ? 'Рождение ребёнка или усыновление' : 'Childbirth or adoption');
  setText('lbl-ap-ms-grad', ru ? 'Окончание университета' : 'University graduation');
  setText('lbl-ap-ms-layoff', ru ? 'Увольнение или сокращение' : 'Layoff or termination');
  setText('lbl-ap-ms-arrest', ru ? 'Арест, обвинение или проверка' : 'Arrest, indictment or audit');
  setText('lbl-ap-ms-reloc', ru ? 'Международный переезд' : 'International relocation');
  setText('lbl-ap-ms-illness', ru ? 'Хроническая болезнь или кризис' : 'Chronic illness or crisis');
  setText('lbl-ap-ms-death', ru ? 'Смерть или выбор наследника' : 'Death or heir selection');
  setText('lbl-set-ap-domains', ru ? 'Домены автопилота' : 'Autopilot Domains');
  setText('lbl-ap-dom-career', ru ? 'Карьера и бизнес' : 'Career & Business');
  setText('lbl-ap-dom-finance', ru ? 'Финансы и жильё' : 'Finance & Housing');
  setText('lbl-ap-dom-romance', ru ? 'Отношения и семья' : 'Romance & Family');
  setText('lbl-ap-dom-social', ru ? 'Общение и связи' : 'Social & Networking');
  setText('lbl-ap-dom-health', ru ? 'Здоровье и восстановление' : 'Health & Recovery');
  setText('lbl-set-break', t('set.break_reminder'));
  setText('lbl-set-frightening', t('set.frightening'));
  setText('lbl-set-pause-reflect', t('set.pause_reflect'));
  setText('lbl-set-hide-cards', t('set.hide_cards_auto'));
  setText('lbl-set-hints', t('set.tutorial_hints'));
  setText('lbl-set-audio-enabled', t('set.audio_enabled'));
  setText('lbl-set-audio-master', t('set.audio_master'));
  setText('lbl-set-audio-music', t('set.audio_music'));
  setText('lbl-set-audio-sfx', t('set.audio_sfx'));
  setText('lbl-set-open-timelines', t('set.open_timelines'));
  setText('lbl-set-open-tools', t('set.open_tools'));
  setText('lbl-set-open-packs', t('set.open_packs'));
  setText('lbl-set-open-ledger', t('set.open_ledger'));
  setText('lbl-set-replay-tut', t('set.replay_tutorial'));
  setText('btn-save-settings', t('set.apply'));
  setText('btn-settings-cancel', t('set.cancel'));

  // Notifications drawer & Interrupt modal footer
  setText('btn-notif-clear', ru ? 'Очистить' : 'Clear');
  document.querySelectorAll<HTMLElement>('[data-notif-filter]').forEach((b) => {
    const f = b.dataset.notifFilter;
    if (f === 'all') b.textContent = ru ? 'Все' : 'All';
    else if (f === 'opportunity') b.textContent = t('notif.filter_opp');
    else if (f === 'milestone') b.textContent = ru ? 'Вехи' : 'Milestones';
    else if (f === 'error') b.textContent = ru ? 'Важное' : 'Alerts';
  });
  setText('intr-hotkey-hint', ru ? 'Нажмите 1–9 для выбора · Esc чтобы свернуть' : 'Press 1–9 to choose · Esc to minimize');

  // Timelines Modal labels
  setText('dlg-timelines-title', t('tl.title'));
  setPlaceholder('fork-name-input', t('tl.fork_placeholder'));
  setText('btn-fork-submit', t('tl.fork_btn'));
  setPlaceholder('new-name-input', t('tl.new_placeholder'));
  setText('btn-new-timeline', t('tl.new_btn'));
  setText('lbl-tl-weekly', t('tl.weekly_title'));
  setText('btn-start-weekly', t('tl.start_weekly'));
  setText('btn-start-challenge-code', t('tl.launch_code'));
  setText('lbl-tl-compare', t('tl.compare_title'));
  setText('btn-diff-run', t('tl.compare_btn'));

  // Launch Studio, Tools & Death modal labels
  setText('dlg-launch-title', ru ? 'Новая жизнь · Конструктор 186 стран' : 'New Life · 186-Country Sandbox');
  setText('dlg-tools-title', ru ? 'Повторы, проверка и офлайн-инструменты' : 'Replays, Verification & Offline Tools');
  setText('dlg-death-title', ru ? 'Завершение главы — Наследование' : 'End of Chapter — Succession');
  setText('btn-launch-begin', ru ? 'Начать жизнь' : 'Begin Life');
  setText('btn-launch-reroll', ru ? 'Новый сид' : 'Reroll');
  setText('lbl-launch-ironman', ru ? 'Железная воля' : 'Ironman Lock');
  setText('lbl-launch-weekly', ru ? 'Еженедельное испытание' : 'Weekly Shared-Seed Challenge');
  setText('btn-launch-weekly', ru ? 'Начать испытание' : 'Launch Weekly');
  setText('btn-launch-code', ru ? 'Запуск' : 'Launch');
  setText('lbl-launch-saved', ru ? 'Продолжить сохранённую жизнь' : 'Continue Saved Life');
  setText('lbl-launch-packs', ru ? 'Моды и языковые пакеты' : 'Mod & Locale Packs');
  setText('btn-packs-validate', ru ? 'Проверить пакеты' : 'Validate Packs');
  setPlaceholder('launch-seed-input', ru ? 'Сид · необязательно' : 'Seed · optional');

  // Launch Custom Sandbox Studio controls
  setText('btn-studio-wildcard', ru ? 'Случайная судьба' : 'Wildcard Roll');
  setText('btn-roll-fullname', ru ? 'Случайное имя' : 'Roll Full Name');
  setPlaceholder('studio-preset-name', ru ? 'Название пресета…' : 'Preset name…');
  setText('btn-studio-preset-save', ru ? 'Сохранить' : 'Save');
  setText('btn-studio-preset-delete', ru ? 'Удалить' : 'Delete');
  setPlaceholder('launch-city-search', ru ? 'Поиск по 186 странам и 1 116 городам…' : 'Filter 186 countries / 1,116 cities…');
  setText('th-launch-city', ru ? 'Город / Страна' : 'City / Country');
  setText('th-launch-wage', ru ? 'Медиан. зарплата' : 'Median Wage');
  setText('th-launch-col', ru ? 'Инд. цен' : 'COL');
  setText('th-launch-sel', ru ? 'Выбор' : 'Select');
  setText('lbl-studio-given', ru ? 'Имя' : 'Given Name');
  setText('lbl-studio-patronym', ru ? 'Отчество' : 'Patronymic');
  setText('lbl-studio-surname1', ru ? 'Фамилия' : 'Primary Surname');
  setText('lbl-studio-surname2', ru ? 'Вторая фамилия' : 'Second Surname');
  setPlaceholder('launch-given-en', ru ? 'Авто' : 'Auto');
  setPlaceholder('launch-patronym-en', ru ? 'Авто' : 'Auto');
  setPlaceholder('launch-surname1-en', ru ? 'Авто' : 'Auto');
  setPlaceholder('launch-surname2-en', ru ? 'Авто' : 'Auto');
  setText('btn-roll-given', ru ? 'Бросок' : 'Roll');
  setText('btn-roll-surname', ru ? 'Бросок' : 'Roll');
  setText('lbl-studio-adv-identity', ru ? 'Личность, происхождение и стартовые условия' : 'Identity, Background & Starting Conditions');
  setText('lbl-launch-family-class', ru ? 'Достаток семьи' : 'Family Class');
  setText('lbl-launch-bio-sex', ru ? 'Биологический пол' : 'Biological Sex');
  setText('lbl-launch-gender', ru ? 'Гендерная идентичность' : 'Gender Identity');
  setText('lbl-launch-orientation', ru ? 'Ориентация' : 'Orientation');
  setText('lbl-launch-quick-start', ru ? 'Быстрый старт' : 'Quick-Start');
  setText('lbl-launch-birth-era', ru ? 'Эпоха рождения' : 'Birth Era');
  setText('lbl-launch-birth-month', ru ? 'Месяц рождения' : 'Birth Month');
  setText('lbl-launch-ethnicity', ru ? 'Основная этничность' : 'Primary Ethnicity');
  setText('lbl-launch-sec-ethnicity', ru ? 'Этничность второго родителя' : 'Secondary Parent Ethnicity');
  setText('lbl-launch-religion', ru ? 'Религия' : 'Religion');
  setText('lbl-launch-religiosity', ru ? 'Религиозность' : 'Religiosity');
  setText('lbl-launch-family-struct', ru ? 'Состав семьи' : 'Family Structure');
  setText('lbl-launch-mult-birth', ru ? 'Многоплодие' : 'Multiple Birth');
  setText('lbl-launch-stratum', ru ? 'Социальный слой' : 'Social Stratum');
  setText('lbl-launch-livelihood', ru ? 'Традиционный уклад' : 'Traditional Livelihood');
  setText('lbl-launch-birth-reg', ru ? 'Регистрация рождения' : 'Birth Registration');
  setText('lbl-launch-banking-tier', ru ? 'Доступ к банкам' : 'Banking Tier');
  setText('lbl-launch-disability', ru ? 'Особенности здоровья' : 'Neuro / Disability');
  setText('lbl-launch-age', ru ? 'Стартовый возраст' : 'Start Age');
  setText('lbl-launch-cash', ru ? 'Стартовые средства · USD' : 'Start Cash · USD');
  setPlaceholder('launch-cash-input', ru ? 'По умолч.' : 'Default');
  setOpts('launch-birth-era', [
    [0, ru ? '2026 · Современность' : '2026 · Modern Era'],
    [1, ru ? '2000 · Рубеж тысячелетий' : '2000 · Turn of the Millennium'],
    [2, ru ? '1980 · Эпоха компьютеризации' : '1980 · Disinflation & Computing Boom'],
    [3, ru ? '1960 · Послевоенный подъём' : '1960 · Post-War Expansion'],
  ]);
  setOpts('launch-banking-tier', [
    [0, ru ? 'Авто · по статистике страны' : 'Auto · Global Findex'],
    [1, ru ? 'Банковский счёт' : 'Formal Bank'],
    [2, ru ? 'Мобильный кошелёк' : 'Mobile Money Wallet'],
    [3, ru ? 'Без банковского доступа' : 'Unbanked'],
  ]);
  setText('lbl-studio-adv-attrs', ru ? 'Природные качества (выбор баллов)' : 'Innate Attributes (Optional Point-Buy)');
  setText('lbl-studio-attrs-hdr', ru ? 'Природные качества' : 'Innate Attributes');
  setOpts('launch-studio-mode', [
    [0, ru ? 'Случайное распределение' : 'Sampled Automatically'],
    [1, ru ? 'Свой баланс · 55 очков' : 'Custom · Balanced Point-Buy 55'],
    [2, ru ? 'Песочница · свободные ползунки 1–20' : 'Sandbox · Free Sliders 1–20'],
  ]);
  setText('btn-studio-attrs-reset', ru ? 'Сброс' : 'Reset');
  setText('lbl-studio-attr-int', t('prof.intellect'));
  setText('lbl-studio-attr-phy', t('prof.physique'));
  setText('lbl-studio-attr-cha', t('prof.charisma'));
  setText('lbl-studio-attr-wil', t('prof.willpower'));
  setText('lbl-studio-attr-luk', t('prof.luck'));

  // Tools modal controls
  setText('btn-replay-export', ru ? 'Экспорт повтора JSON' : 'Export Replay JSON');
  setText('btn-tools-export-md', ru ? 'Экспорт мемуаров Markdown' : 'Export Memoir Markdown');
  setText('btn-tools-export-json', ru ? 'Экспорт мемуаров JSON' : 'Export Memoir JSON');
  setText('btn-tools-licenses', ru ? 'Лицензии открытых данных' : 'Open-Data Licenses');
  setText('btn-tools-tutorial', ru ? 'Повторить обучение' : 'Replay Tutorial Tour');
  setText('tools-helpline-footer', ru
    ? 'Офлайн-справочник линий поддержки: +7 495 989-50-50 (РФ) · 116 123 (ЕС/Великобритания) · 988 (США/Канада) · findahelpline.com'
    : 'Offline Crisis Support: 988 US/CA · 116 123 UK/EU · +7 495 989-50-50 RU · findahelpline.com');
  setText('lbl-tools-verify-hdr', ru ? 'Проверка детерминированного повтора' : 'Verify Deterministic Replay Bundle');
  setText('btn-replay-verify', ru ? 'Проверить повтор' : 'Verify Replay');
  setPlaceholder('replay-json-input', ru ? 'Вставьте JSON повтора или выберите файл .json…' : 'Paste exported replay JSON or select a .json file…');
  setText('lbl-tools-licenses-hdr', ru ? 'Лицензии и источники данных' : 'Bundled Licenses & Attributions');

  // Phase 4 & Phase 5 modal static chrome
  setText('lbl-id-step-title', ru ? 'Гендерная идентичность и шаги перехода' : 'Gender & Transition Steps');
  setText('lbl-id-step', ru ? 'Этап' : 'Step');
  setOpts('id-transition-step', [
    [0, ru ? 'Социальный переход' : 'Social Transition'],
    [1, ru ? 'Клиническая поддержка' : 'Clinical / Gender-Affirming Care'],
    [2, ru ? 'Смена юридического маркера' : 'Legal Gender Marker Update'],
  ]);
  setText('lbl-id-target-gender', ru ? 'Целевая гендерная идентичность' : 'Target Gender Identity');
  setOpts('id-target-gender', [
    [0, ru ? 'Женщина' : 'Woman'],
    [1, ru ? 'Мужчина' : 'Man'],
    [2, ru ? 'Небинарная персона' : 'Non-Binary'],
  ]);
  setText('btn-id-transition-apply', ru ? 'Применить этап' : 'Apply Transition Step');
  setText('btn-id-close', ru ? 'Отмена' : 'Cancel');
  setText('lbl-id-name-title', ru ? 'Смена юридического имени' : 'Legal Name Change');
  setText('lbl-id-fullname-en', ru ? 'Полное имя (латиница)' : 'Legal Name (EN)');
  setText('lbl-id-fullname-ru', ru ? 'Полное имя (кириллица)' : 'Legal Name (RU)');
  setPlaceholder('id-fullname-en', ru ? 'Имя и фамилия латиницей…' : 'Full legal name…');
  setPlaceholder('id-fullname-ru', ru ? 'Полное имя по-русски…' : 'Full name in Cyrillic…');
  setText('btn-id-name-save', ru ? 'Сменить имя' : 'Change Legal Name');
  setText('lbl-id-nick-title', ru ? 'Личное прозвище' : 'Custom Nickname');
  setPlaceholder('id-nickname-input', ru ? 'Прозвище (необязательно)…' : 'Optional nickname…');
  setText('btn-id-nickname-save', ru ? 'Сохранить прозвище' : 'Save Nickname');
  setText('lbl-id-epitaph-title', ru ? 'Эпитафия мемуаров' : 'Custom Epitaph');
  setPlaceholder('id-epitaph-input', ru ? 'Необязательная эпитафия…' : 'Optional memoir epitaph…');
  setText('btn-id-epitaph-save', ru ? 'Сохранить эпитафию' : 'Save Epitaph');

  setText('lbl-biz-launch-subtitle', ru ? 'Выберите модель бизнеса, отрасль и стартовый капитал' : 'Choose a venture model, industry sector, and starting capital');
  setText('lbl-biz-launch-archetype', ru ? 'Модель бизнеса' : 'Venture Archetype');
  setText('lbl-biz-launch-sector', ru ? 'Отрасль' : 'Industry Sector');
  setOpts('biz-launch-sector', [
    [0, ru ? 'Технологии' : 'Technology'],
    [1, ru ? 'Потребительский сектор' : 'Consumer & Retail'],
    [2, ru ? 'Финансы' : 'Finance'],
    [3, ru ? 'Здравоохранение' : 'Healthcare'],
    [4, ru ? 'Недвижимость' : 'Real Estate'],
    [5, ru ? 'Энергетика' : 'Energy'],
    [6, ru ? 'Право и консалтинг' : 'Legal & Advisory'],
    [7, ru ? 'Оборона и аэрокосмос' : 'Defense & Aerospace'],
  ]);
  const ov = (state.bundle && state.bundle.overview) as OverviewExt | undefined;
  const activeDispCcy = resolveActiveDisplayCurrency(ov as Record<string, unknown> | undefined, state.displayCurrency).code;
  setText('lbl-biz-launch-capital', ru ? `Стартовый капитал (${activeDispCcy})` : `Seed Capital (${activeDispCcy})`);
  setText('lbl-biz-launch-gm', ru ? 'Нанять директора при запуске (снижает нагрузку владельца)' : 'Hire General Manager at Launch (reduces founder Load)');
  setText('btn-biz-launch-cancel', ru ? 'Отмена' : 'Cancel');
  setText('btn-biz-launch-submit', ru ? 'Открыть бизнес' : 'Launch Business');

  setText('dlg-biz-levers-title', ru ? 'Управление бизнесом' : 'Manage Business');
  setText('lbl-biz-tab-ops', ru ? 'Операции' : 'Operations');
  setText('lbl-biz-tab-capital', ru ? 'Капитал и долг' : 'Capital & Debt');
  setText('lbl-biz-tab-growth', ru ? 'Рост и M&A' : 'Growth & M&A');
  setText('lbl-biz-tab-exit', ru ? 'Преемственность и выход' : 'Succession & Exit');
  setText('lbl-biz-lev-hdr', ru ? 'Штат и операционные рычаги' : 'Staffing & Operating Levers');
  setText('lbl-biz-lev-hc', ru ? 'Штат сотрудников' : 'Headcount');
  setText('lbl-biz-lev-pricing', ru ? 'Ценовой рычаг (от -0.25 до +0.25)' : 'Pricing Lever (-0.25 to +0.25)');
  setText('lbl-biz-lev-marketing', ru ? 'Доля маркетинга (от 0 до 0.50)' : 'Marketing Spend Ratio (0 to 0.50)');
  setText('lbl-biz-lev-reinvest', ru ? 'Доля реинвестирования (от 0 до 1.00)' : 'Reinvestment Ratio (0 to 1.00)');
  setText('lbl-biz-lev-gm', ru ? 'Нанят генеральный директор' : 'General Manager Active');
  setText('btn-biz-levers-apply', ru ? 'Применить параметры' : 'Apply Levers');
  setText('btn-biz-levers-close', ru ? 'Закрыть' : 'Close');
  setText('lbl-biz-inject-hdr', ru ? 'Внести личный капитал' : 'Inject Owner Capital');
  setText('lbl-biz-inject-amount', ru ? `Сумма вложения (${activeDispCcy})` : `Injection Amount (${activeDispCcy})`);
  setText('btn-biz-inject-submit', ru ? `Внести капитал (${activeDispCcy})` : `Inject Capital (${activeDispCcy})`);

  setText('btn-timelines-close', ru ? 'Закрыть' : 'Close');
  setText('btn-tools-close', ru ? 'Закрыть' : 'Close');
  setText('btn-shortcuts-close', ru ? 'Закрыть' : 'Close');
  setText('btn-sl-close', ru ? 'Закрыть' : 'Close');
  setText('dlg-trade-ticket-title', ru ? 'Заявка на сделку' : 'Trade Ticket');
  setText('dlg-confirm-title', ru ? 'Подтверждение действия' : 'Confirm Action');
  setText('btn-confirm-cancel', ru ? 'Отмена' : 'Cancel');
  setText('btn-confirm-ok', ru ? 'Подтвердить' : 'Confirm');
  setText('dlg-edu-enroll-title', ru ? 'Поступление в университет' : 'University Enrollment');
  setText('dlg-custom-goal-title', ru ? 'Новая личная цель' : 'Add Custom Goal');
  setText('dlg-property-buy-title', ru ? 'Покупка недвижимости и ипотека' : 'Buy Property & Mortgage Calculator');
  setText('dlg-credit-action-title', ru ? 'Кредиты и кредитные линии' : 'Credit & Borrowing');
  setText('dlg-person-detail-title', ru ? 'Досье человека' : 'Person Dossier');
  setText('dlg-social-modal-title', ru ? 'Отношения' : 'Relationships');
  setText('dlg-audit-ledger-title', ru ? 'Аудит баланса двойной записи' : 'Double-Entry Audit Ledger');

  const subLabels: Record<string, string> = {
    '[data-story-sub="book"]': 'sub.book',
    '[data-story-sub="chronicle"]': 'sub.chronicle',
    '[data-story-sub="dag"]': 'sub.dag',
    '[data-chron-cat="all"]': 'story.filter_all',
    '[data-chron-cat="life"]': 'story.filter_life',
    '[data-chron-cat="career"]': 'story.filter_career',
    '[data-chron-cat="finance"]': 'story.filter_finance',
    '[data-chron-cat="health"]': 'story.filter_health',
    '[data-chron-cat="social"]': 'story.filter_social',
    '[data-chron-cat="civic"]': 'story.filter_civic',
    '[data-chron-cat="world"]': 'story.filter_world',
    '[data-chron-cat="legal"]': 'story.filter_legal',
    '[data-chron-cat="education"]': 'story.filter_education',
    '[data-life-sub="profile"]': 'sub.profile',
    '[data-life-sub="career"]': 'sub.career',
    '[data-life-sub="education"]': 'sub.education',
    '[data-life-sub="health"]': 'sub.health',
    '[data-life-sub="lifestyle"]': 'sub.lifestyle',
    '[data-life-sub="housing"]': 'sub.housing',
    '[data-life-sub="benchmarks"]': 'sub.benchmarks',
    '[data-money-sub="cashflow"]': 'sub.cashflow',
    '[data-money-sub="balance"]': 'sub.balance',
    '[data-money-sub="markets"]': 'sub.markets',
    '[data-money-sub="businesses"]': 'sub.businesses',
    '[data-money-sub="items"]': 'sub.items',
    '[data-money-sub="fo"]': 'sub.fo',
    '[data-world-sub="map"]': 'sub.map',
    '[data-world-sub="news"]': 'sub.world_news',
    '[data-world-sub="remit"]': 'sub.remit',
    '[data-people-sub="social"]': 'sub.social',
    '[data-people-sub="kinship"]': 'sub.kinship',
    '[data-people-sub="secrets"]': 'sub.secrets',
    '[data-people-sub="crime"]': 'sub.crime',
    '[data-people-sub="civic"]': 'sub.civic',
    '[data-people-sub="legacy"]': 'sub.legacy',
    '[data-legacy-sub="estate"]': 'sub.legacy_estate',
    '[data-legacy-sub="hof"]': 'sub.legacy_hof',
    '[data-legacy-sub="bucket"]': 'sub.legacy_bucket',
    '[data-legacy-sub="retirement"]': 'sub.legacy_retirement',
  };
  Object.entries(subLabels).forEach(([sel, key]) => {
    const el = document.querySelector(sel);
    if (el) el.textContent = t(key);
  });
  document.querySelectorAll('.sub-nav-scroll-left').forEach((btn) => {
    btn.setAttribute('aria-label', t('ui.scroll_left'));
  });
  document.querySelectorAll('.sub-nav-scroll-right').forEach((btn) => {
    btn.setAttribute('aria-label', t('ui.scroll_right'));
  });

  updateDesktopChromeLang(state.lang);
}

export function renderPlannedQueue(
  plannedActions: readonly PlannedActionDTO[] | null | undefined,
  handlers: PlannedQueueHandlers = {},
): void {
  const btn = $('foot-btn-queue');
  const cnt = $('foot-queue-count');
  const pop = $('planned-queue-popover');
  const listEl = $('planned-queue-list');
  const list = Array.isArray(plannedActions) ? plannedActions : [];
  const ru = state.lang === 'ru';

  if (btn) {
    btn.classList.toggle('hidden', list.length === 0);
  }
  if (cnt) {
    cnt.textContent = String(list.length);
  }
  if (pop && list.length === 0) {
    pop.classList.add('hidden');
    if (btn) btn.setAttribute('aria-expanded', 'false');
  }
  if (!listEl) return;
  if (!list.length) {
    listEl.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Очередь запланированных действий пуста.' : 'No planned actions queued.')}</div>`;
    return;
  }
  listEl.innerHTML = list.map((pa) => {
    const etaTxt = pa.eta_date
      ? `${ru ? 'Исполнение' : 'Executes'}: ${pa.eta_date}`
      : (ru ? 'Выполнится в след. месяце' : 'Executes next month');
    return `
      <div class="${TW.plannedQueueItem}">
        <div class="${TW.plannedQueueCopy}">
          <strong class="${TW.smallNote}">${esc(pa.title || humanizeEnum(pa.command_type))}</strong>
          ${pa.subtitle ? `<span class="${cx(TW.muted, TW.smallNote)}">${esc(pa.subtitle)}</span>` : ''}
          <span class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(etaTxt)}</span>
        </div>
        ${pa.cancellable !== false ? `<button class="${btnClass()}" data-cancel-queued="${esc(pa.id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>` : ''}
      </div>`;
  }).join('');

  listEl.querySelectorAll<HTMLElement>('[data-cancel-queued]').forEach((cBtn) => {
    cBtn.addEventListener('click', () => {
      if (handlers.onCancel && cBtn.dataset.cancelQueued) handlers.onCancel(cBtn.dataset.cancelQueued);
    });
  });
}
