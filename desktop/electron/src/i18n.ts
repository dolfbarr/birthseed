import { chmodSync, mkdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs';
import { dirname } from 'node:path';

export type SupportedLang = 'en' | 'ru';

export interface ElectronStrings {
  saveExportTitle: string;
  saveExportFilterName: string;
  saveExportAllFiles: string;
  savePdfTitle: string;
  savePdfFilterName: string;
  pdfPayloadTooLargeTitle: string;
  pdfPayloadTooLargeDetail: string;
  startupErrorTitle: string;
  startupErrorDetail: string;
  sidecarCrashTitle: string;
  sidecarCrashDetail: string;
  rendererCrashTitle: string;
  rendererCrashDetail: string;
  rendererLoadErrorTitle: string;
  rendererLoadErrorDetail: string;
  errDomainAlreadyMarried: string;
  errDomainActorNotAlive: string;
  errDomainAge18: string;
  errDomainIncarcerated: string;
  errDomainInsufficientBandwidth: string;
  errDomainNotEmployed: string;
  errDomainResolveInterruptFirst: string;
  errDomainSanctionsAssetFrozen: string;
  errDomainSandboxOnly: string;
  errDomainInsufficientFunds: string;
  errDomainClassroomBlocked: string;
  errDomainInteractiveGamblingDisabled: string;
  errServerArchiveNotConfigured: string;
  errServerCannotDeleteActiveTimeline: string;
  errServerChallengeCodeInvalid: string;
  errServerChallengeCodeTooLong: string;
  errServerChallengePackHashMismatch: string;
  errServerChallengeUnknownScenario: string;
  errServerCodeRequired: string;
  errServerCommandEnvelopeRequired: string;
  errServerCommandTypeRequired: string;
  errServerDiffBranchesRequired: string;
  errServerEngineNotInitialized: string;
  errServerForkParentMismatch: string;
  errServerInternal: string;
  errServerInterruptPending: string;
  errServerInvalidParams: string;
  errServerInvalidRequest: string;
  errServerIronmanForkForbidden: string;
  errServerMethodNotFound: string;
  errServerNotAuthenticated: string;
  errServerPackHashMismatch: string;
  errServerParseError: string;
  errServerPersistenceFailed: string;
  errServerPlannedActionIdRequired: string;
  errServerPresetIdRequired: string;
  errServerPresetNameRequired: string;
  errServerReplayCommandCap: string;
  errServerReplayTickCap: string;
  errServerSeqMismatch: string;
  errServerClosed: string;
  errServerTimelineIdRequired: string;
  errServerTimelineMismatch: string;
  errServerTimelineNameRequired: string;
  errServerTimelineNotFound: string;
  errServerUnsupportedLanguage: string;
  errRpcSimBlocked: string;
  errRpcConflict: string;
  errRpcInvalidInput: string;
  contextMenuCut: string;
  contextMenuCopy: string;
  contextMenuPaste: string;
  contextMenuSelectAll: string;
  menuAppAbout: string;
  menuAppHide: string;
  menuAppHideOthers: string;
  menuAppUnhide: string;
  menuAppQuit: string;
  menuFile: string;
  menuFileOpenSaves: string;
  menuFileClose: string;
  menuEdit: string;
  menuEditUndo: string;
  menuEditRedo: string;
  menuEditCut: string;
  menuEditCopy: string;
  menuEditPaste: string;
  menuEditSelectAll: string;
  menuView: string;
  menuViewZoomIn: string;
  menuViewZoomOut: string;
  menuViewResetZoom: string;
  menuViewToggleFullscreen: string;
  menuWindow: string;
  menuWindowMinimize: string;
  menuWindowZoom: string;
  menuWindowFront: string;
  menuHelp: string;
  menuHelpRepo: string;
  menuHelpSite: string;
}

/** @testExport */
export const ELECTRON_STRINGS: Record<SupportedLang, ElectronStrings> = {
  en: {
    saveExportTitle: 'Save Birthseed Export',
    saveExportFilterName: 'Birthseed Exports',
    saveExportAllFiles: 'All Files',
    savePdfTitle: 'Save Printable PDF Life Album',
    savePdfFilterName: 'PDF Document',
    pdfPayloadTooLargeTitle: 'PDF Export Limit Exceeded',
    pdfPayloadTooLargeDetail:
      'The printable life album exceeds the maximum supported size ({sizeMb} MiB > {maxMb} MiB). Export as Markdown or JSON instead.',
    startupErrorTitle: 'Birthseed Startup Error',
    startupErrorDetail: 'Birthseed failed to start the local simulation engine:\n\n{detail}',
    sidecarCrashTitle: 'Simulation Engine Stopped',
    sidecarCrashDetail:
      'The local Birthseed simulation engine stopped unexpectedly and could not be restarted after {attempts} attempts.\n\nDetails: {detail}',
    rendererCrashTitle: 'Display Process Interrupted',
    rendererCrashDetail: 'The Birthseed interface encountered an unexpected error ({reason}). Reloading window…',
    rendererLoadErrorTitle: 'Interface Load Error',
    rendererLoadErrorDetail: 'Could not load the local Birthseed interface ({code}: {description}).',
    errDomainAlreadyMarried: 'This character is already married.',
    errDomainActorNotAlive: 'This action requires a living character.',
    errDomainAge18: 'This action requires the character to be at least 18 years old.',
    errDomainIncarcerated: 'This action is unavailable while incarcerated.',
    errDomainInsufficientBandwidth: 'Not enough monthly load capacity for this commitment.',
    errDomainNotEmployed: 'This action requires active employment.',
    errDomainResolveInterruptFirst: 'Resolve the pending decision before taking another action.',
    errDomainSanctionsAssetFrozen: 'These assets are frozen under active sanctions.',
    errDomainSandboxOnly: 'This action is available in Sandbox mode only.',
    errDomainInsufficientFunds: 'Insufficient liquid funds for this action.',
    errDomainClassroomBlocked: 'This action is disabled in Classroom / Safe Mode.',
    errDomainInteractiveGamblingDisabled: 'Interactive casino wagering is disabled for age-rating compliance.',
    errServerArchiveNotConfigured: 'Save storage is unavailable in this session.',
    errServerCannotDeleteActiveTimeline: 'Switch to another timeline before deleting the active one.',
    errServerChallengeCodeInvalid: 'Challenge code is malformed or invalid.',
    errServerChallengeCodeTooLong: 'Challenge code exceeds the maximum allowed length.',
    errServerChallengePackHashMismatch: 'Challenge code was created with a different pack set.',
    errServerChallengeUnknownScenario: 'Challenge code references an unknown scenario.',
    errServerCodeRequired: 'A challenge code is required.',
    errServerCommandEnvelopeRequired: 'Invalid or incomplete action request.',
    errServerCommandTypeRequired: 'Select an action first.',
    errServerDiffBranchesRequired: 'Select two timelines to compare.',
    errServerEngineNotInitialized: 'Simulation engine is not initialized yet.',
    errServerForkParentMismatch: 'You can only fork the currently active timeline.',
    errServerInternal: 'An unexpected internal error occurred.',
    errServerInterruptPending: 'Resolve the pending decision before continuing.',
    errServerInvalidParams: 'Invalid request parameters.',
    errServerInvalidRequest: 'Malformed RPC request.',
    errServerIronmanForkForbidden: 'Ironman timelines cannot be forked.',
    errServerMethodNotFound: 'Requested operation is not supported.',
    errServerNotAuthenticated: 'Session authentication is required for the local simulation server.',
    errServerPackHashMismatch: 'Save or challenge pack version does not match the active simulation packs.',
    errServerParseError: 'Invalid request format.',
    errServerPersistenceFailed: 'Could not save or load timeline data.',
    errServerPlannedActionIdRequired: 'Select a queued action first.',
    errServerPresetIdRequired: 'Select a character preset first.',
    errServerPresetNameRequired: 'Enter a name for the character preset.',
    errServerReplayCommandCap: 'Replay command count exceeds the maximum allowed limit.',
    errServerReplayTickCap: 'Replay ticks exceed the maximum allowed limit.',
    errServerSeqMismatch: 'Timeline state changed before this request ran. Resync and try again.',
    errServerClosed: 'Simulation server is closed.',
    errServerTimelineIdRequired: 'Select a saved timeline first.',
    errServerTimelineMismatch: 'Request does not match the active timeline. Resync and try again.',
    errServerTimelineNameRequired: 'Enter a name for the timeline.',
    errServerTimelineNotFound: 'The selected timeline could not be found.',
    errServerUnsupportedLanguage: 'The requested language is not supported.',
    errRpcSimBlocked: 'This action is currently unavailable for the character.',
    errRpcConflict: 'Request conflicts with current timeline state.',
    errRpcInvalidInput: 'Submitted input values are invalid.',
    contextMenuCut: 'Cut',
    contextMenuCopy: 'Copy',
    contextMenuPaste: 'Paste',
    contextMenuSelectAll: 'Select All',
    menuAppAbout: 'About Birthseed',
    menuAppHide: 'Hide Birthseed',
    menuAppHideOthers: 'Hide Others',
    menuAppUnhide: 'Show All',
    menuAppQuit: 'Quit Birthseed',
    menuFile: 'File',
    menuFileOpenSaves: 'Open Save Folder',
    menuFileClose: 'Close Window',
    menuEdit: 'Edit',
    menuEditUndo: 'Undo',
    menuEditRedo: 'Redo',
    menuEditCut: 'Cut',
    menuEditCopy: 'Copy',
    menuEditPaste: 'Paste',
    menuEditSelectAll: 'Select All',
    menuView: 'View',
    menuViewZoomIn: 'Zoom In',
    menuViewZoomOut: 'Zoom Out',
    menuViewResetZoom: 'Actual Size',
    menuViewToggleFullscreen: 'Toggle Full Screen',
    menuWindow: 'Window',
    menuWindowMinimize: 'Minimize',
    menuWindowZoom: 'Zoom',
    menuWindowFront: 'Bring All to Front',
    menuHelp: 'Help',
    menuHelpRepo: 'Birthseed on GitHub',
    menuHelpSite: 'Birthseed Website',
  },
  ru: {
    saveExportTitle: 'Сохранить экспорт Birthseed',
    saveExportFilterName: 'Файлы экспорта Birthseed',
    saveExportAllFiles: 'Все файлы',
    savePdfTitle: 'Сохранить PDF-альбом жизни',
    savePdfFilterName: 'Документ PDF',
    pdfPayloadTooLargeTitle: 'Превышен лимит размера PDF',
    pdfPayloadTooLargeDetail:
      'Печатный альбом жизни превышает максимально допустимый размер ({sizeMb} МиБ > {maxMb} МиБ). Воспользуйтесь экспортом в Markdown или JSON.',
    startupErrorTitle: 'Ошибка запуска Birthseed',
    startupErrorDetail: 'Не удалось запустить локальный движок симуляции Birthseed:\n\n{detail}',
    sidecarCrashTitle: 'Движок симуляции остановлен',
    sidecarCrashDetail:
      'Локальный движок симуляции Birthseed неожиданно завершился и не смог восстановиться после {attempts} попыток.\n\nПодробности: {detail}',
    rendererCrashTitle: 'Сбой процесса интерфейса',
    rendererCrashDetail: 'В интерфейсе Birthseed произошёл неожиданный сбой ({reason}). Перезагрузка окна…',
    rendererLoadErrorTitle: 'Ошибка загрузки интерфейса',
    rendererLoadErrorDetail: 'Не удалось загрузить локальный интерфейс Birthseed ({code}: {description}).',
    errDomainAlreadyMarried: 'Персонаж уже состоит в браке.',
    errDomainActorNotAlive: 'Действие доступно только живому персонажу.',
    errDomainAge18: 'Для этого действия персонажу должно быть не менее 18 лет.',
    errDomainIncarcerated: 'Действие недоступно во время лишения свободы.',
    errDomainInsufficientBandwidth: 'Недостаточно запаса месячной нагрузки для этого действия.',
    errDomainNotEmployed: 'Для этого действия требуется текущая работа.',
    errDomainResolveInterruptFirst: 'Сначала примите текущее решение, прежде чем выполнять действия.',
    errDomainSanctionsAssetFrozen: 'Эти активы заморожены из-за действующих санкций.',
    errDomainSandboxOnly: 'Действие доступно только в режиме песочницы.',
    errDomainInsufficientFunds: 'Недостаточно свободных средств для этого действия.',
    errDomainClassroomBlocked: 'Действие отключено в учебном и безопасном режиме.',
    errDomainInteractiveGamblingDisabled: 'Интерактивные ставки отключены по требованиям возрастного рейтинга.',
    errServerArchiveNotConfigured: 'Хранилище сохранений недоступно в этой сессии.',
    errServerCannotDeleteActiveTimeline: 'Переключитесь на другую ветку перед удалением текущей.',
    errServerChallengeCodeInvalid: 'Код испытания повреждён или некорректен.',
    errServerChallengeCodeTooLong: 'Код испытания превышает максимально допустимую длину.',
    errServerChallengePackHashMismatch: 'Код испытания создан с другим набором пакетов данных.',
    errServerChallengeUnknownScenario: 'Код испытания ссылается на неизвестный сценарий.',
    errServerCodeRequired: 'Необходимо указать код испытания.',
    errServerCommandEnvelopeRequired: 'Некорректный или неполный запрос действия.',
    errServerCommandTypeRequired: 'Сначала выберите действие.',
    errServerDiffBranchesRequired: 'Выберите две ветки времени для сравнения.',
    errServerEngineNotInitialized: 'Движок симуляции ещё не инициализирован.',
    errServerForkParentMismatch: 'Разветвлять можно только активную ветку времени.',
    errServerInternal: 'Произошла внутренняя ошибка сервера.',
    errServerInterruptPending: 'Сначала примите текущее решение, прежде чем продолжать.',
    errServerInvalidParams: 'Некорректные параметры запроса.',
    errServerInvalidRequest: 'Некорректный формат запроса к серверу.',
    errServerIronmanForkForbidden: 'Ветку в режиме «Железная воля» нельзя разветвить.',
    errServerMethodNotFound: 'Запрошенная операция не поддерживается.',
    errServerNotAuthenticated: 'Требуется аутентификация сессии для локального сервера симуляции.',
    errServerPackHashMismatch: 'Версия пакетов данных сохранения или испытания не совпадает с активной.',
    errServerParseError: 'Некорректный формат данных запроса.',
    errServerPersistenceFailed: 'Не удалось сохранить или загрузить данные ветки времени.',
    errServerPlannedActionIdRequired: 'Сначала выберите запланированное действие.',
    errServerPresetIdRequired: 'Сначала выберите пресет персонажа.',
    errServerPresetNameRequired: 'Введите название пресета персонажа.',
    errServerReplayCommandCap: 'Количество команд повтора превышает допустимый лимит.',
    errServerReplayTickCap: 'Количество шагов повтора превышает допустимый лимит.',
    errServerSeqMismatch: 'Состояние ветки изменилось до выполнения запроса. Синхронизируйте данные и повторите попытку.',
    errServerClosed: 'Сервер симуляции остановлен.',
    errServerTimelineIdRequired: 'Сначала выберите сохранённую ветку времени.',
    errServerTimelineMismatch: 'Запрос не соответствует активной ветке. Синхронизируйте данные и повторите попытку.',
    errServerTimelineNameRequired: 'Введите название ветки времени.',
    errServerTimelineNotFound: 'Выбранная ветка времени не найдена.',
    errServerUnsupportedLanguage: 'Запрошенный язык интерфейса не поддерживается.',
    errRpcSimBlocked: 'Это действие сейчас недоступно для персонажа.',
    errRpcConflict: 'Запрос конфликтует с текущим состоянием ветки времени.',
    errRpcInvalidInput: 'Переданы некорректные входные данные.',
    contextMenuCut: 'Вырезать',
    contextMenuCopy: 'Копировать',
    contextMenuPaste: 'Вставить',
    contextMenuSelectAll: 'Выделить всё',
    menuAppAbout: 'О программе Birthseed',
    menuAppHide: 'Скрыть Birthseed',
    menuAppHideOthers: 'Скрыть остальные',
    menuAppUnhide: 'Показать все',
    menuAppQuit: 'Завершить Birthseed',
    menuFile: 'Файл',
    menuFileOpenSaves: 'Открыть папку сохранений',
    menuFileClose: 'Закрыть окно',
    menuEdit: 'Правка',
    menuEditUndo: 'Отменить',
    menuEditRedo: 'Повторить',
    menuEditCut: 'Вырезать',
    menuEditCopy: 'Копировать',
    menuEditPaste: 'Вставить',
    menuEditSelectAll: 'Выделить всё',
    menuView: 'Вид',
    menuViewZoomIn: 'Увеличить масштаб',
    menuViewZoomOut: 'Уменьшить масштаб',
    menuViewResetZoom: 'Исходный размер',
    menuViewToggleFullscreen: 'Полноэкранный режим',
    menuWindow: 'Окно',
    menuWindowMinimize: 'Свернуть',
    menuWindowZoom: 'Изменить масштаб',
    menuWindowFront: 'Все окна на передний план',
    menuHelp: 'Справка',
    menuHelpRepo: 'Birthseed на GitHub',
    menuHelpSite: 'Сайт Birthseed',
  },
};

export function normalizeLang(raw?: string | null): SupportedLang {
  if (!raw || typeof raw !== 'string') return 'en';
  const cleaned = raw.trim().toLowerCase();
  if (cleaned === 'ru' || cleaned.startsWith('ru-') || cleaned.startsWith('ru_')) {
    return 'ru';
  }
  return 'en';
}

export function getStrings(lang: SupportedLang): ElectronStrings {
  return ELECTRON_STRINGS[lang === 'ru' ? 'ru' : 'en'];
}

export function formatString(
  template: string,
  vars: Record<string, string | number>,
): string {
  return template.replace(/\{([a-zA-Z0-9_]+)\}/g, (match, key: string) => {
    if (Object.prototype.hasOwnProperty.call(vars, key)) {
      return String(vars[key]);
    }
    return match;
  });
}

export function loadSavedLang(configPath: string, fallbackLocale?: string): SupportedLang {
  try {
    const raw = readFileSync(configPath, 'utf8');
    const parsed = JSON.parse(raw) as { lang?: unknown };
    if (typeof parsed?.lang === 'string') {
      return normalizeLang(parsed.lang);
    }
  } catch {
    // Missing or unreadable config falls back to OS locale.
  }
  return normalizeLang(fallbackLocale);
}

export function saveLangPref(configPath: string, lang: SupportedLang): boolean {
  try {
    mkdirSync(dirname(configPath), { recursive: true, mode: 0o750 });
    const tmpPath = `${configPath}.${process.pid}.tmp`;
    writeFileSync(tmpPath, `${JSON.stringify({ lang: normalizeLang(lang) }, null, 2)}\n`, {
      encoding: 'utf8',
      mode: 0o600,
    });
    try {
      chmodSync(tmpPath, 0o600);
    } catch {
      // Ignore platforms without POSIX chmod
    }
    renameSync(tmpPath, configPath);
    return true;
  } catch {
    return false;
  }
}
