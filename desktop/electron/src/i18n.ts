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
  sidecarRestartingNotice: string;
  sidecarRecoveredNotice: string;
  rendererCrashTitle: string;
  rendererCrashDetail: string;
  rendererLoadErrorTitle: string;
  rendererLoadErrorDetail: string;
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
    sidecarRestartingNotice: 'Local simulation engine stopped unexpectedly. Restarting ({attempt}/{maxRestarts})…',
    sidecarRecoveredNotice: 'Local simulation engine recovered cleanly.',
    rendererCrashTitle: 'Display Process Interrupted',
    rendererCrashDetail: 'The Birthseed interface encountered an unexpected error ({reason}). Reloading window…',
    rendererLoadErrorTitle: 'Interface Load Error',
    rendererLoadErrorDetail: 'Could not load the local Birthseed interface ({code}: {description}).',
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
    sidecarRestartingNotice: 'Локальный движок симуляции неожиданно остановлен. Перезапуск ({attempt}/{maxRestarts})…',
    sidecarRecoveredNotice: 'Локальный движок симуляции успешно восстановлен.',
    rendererCrashTitle: 'Сбой процесса интерфейса',
    rendererCrashDetail: 'В интерфейсе Birthseed произошёл неожиданный сбой ({reason}). Перезагрузка окна…',
    rendererLoadErrorTitle: 'Ошибка загрузки интерфейса',
    rendererLoadErrorDetail: 'Не удалось загрузить локальный интерфейс Birthseed ({code}: {description}).',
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
