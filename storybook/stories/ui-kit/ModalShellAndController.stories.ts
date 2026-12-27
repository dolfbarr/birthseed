import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  modalShell,
  modalFooter,
  ensureModalDialog,
  setModalError,
  ensureModalErrorBanner,
  submitModalCommand,
  button,
  TW,
  cx,
  btnClass,
} from '../../../internal/webui/src/ui_kit.js';
import { state } from '../../../internal/webui/src/state.js';

const meta: Meta = {
  title: 'UI Kit/Modal Shell & Controller',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Fixed-geometry modal primitives: `modalShell()`, `ensureModalDialog()`, `ensureModalErrorBanner()`, `setModalError()`, and `submitModalCommand()` (V32-UI-04 / V32-UI-05). Keeps modal open on failure with `.modal-inline-error`, prevents `<select>` backdrop close, and closes only on success.',
      },
    },
  },
};

export default meta;

export const StaticModalShellPreview: StoryObj = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-dialog-preview-host">
        ${modalShell({
          id: 'sb-static-modal-preview',
          title: ru ? 'Настройка автоинвестирования (DCA)' : 'Configure Auto-Investing (DCA)',
          sizeClass: 'modal-narrow w-(--modal-w-narrow)',
          bodyHtml: `
            <div class="form-stack">
              <div class="${TW.modalInlineError}" role="alert">
                ${ru ? 'Пример встроенной ошибки: резерв должен быть не меньше 1 мес.' : 'Inline error example: emergency reserve must be at least 1 month.'}
              </div>
              <label class="${TW.fieldLabel}">
                <span>${ru ? 'Стратегия распределения' : 'Allocation Strategy'}</span>
                <select class="${TW.textInput}"><option>Balanced 50/50</option><option>Growth 80/20</option></select>
              </label>
              <label class="${TW.fieldLabel}">
                <span>${ru ? 'Доля свободного остатка (%)' : 'Share of Free Cashflow (%)'}</span>
                <input class="${cx(TW.textInput, TW.num)}" type="number" value="15" min="0" max="80">
              </label>
              ${modalFooter(
                button({ label: ru ? 'Сбросить' : 'Reset', variant: 'ghost' }),
                button({ label: ru ? 'Предпросмотр' : 'Preview', variant: 'secondary' }),
                { split: true },
              )}
            </div>`,
          footerHtml: `
            ${button({ label: ru ? 'Отмена' : 'Cancel', variant: 'secondary' })}
            ${button({ label: ru ? 'Сохранить' : 'Apply & Save', variant: 'primary' })}`,
        })}
      </div>`;
  },
};

export const InteractiveSubmitController: StoryObj = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    const root = document.createElement('div');
    root.className = 'sb-stack';
    root.innerHTML = `
      <div class="sb-row">
        <button id="sb-open-ok-modal" class="${btnClass({ variant: 'primary' })}" type="button">
          ${ru ? 'Открыть модал (успех)' : 'Open Modal (Success Flow)'}
        </button>
        <button id="sb-open-err-modal" class="${btnClass()}" type="button">
          ${ru ? 'Открыть модал (ошибка валидации)' : 'Open Modal (Inline Error Flow)'}
        </button>
      </div>
      <div id="sb-modal-log" class="${cx(TW.muted, TW.smallNote)}">
        ${ru ? 'Нажмите кнопку, чтобы проверить жизненный цикл ensureModalDialog + submitModalCommand.' : 'Click a button to test ensureModalDialog + submitModalCommand lifecycle.'}
      </div>`;

    const launch = (shouldSucceed: boolean): void => {
      const dlg = ensureModalDialog('sb-demo-dynamic-modal', ru ? 'Демонстрационный модал' : 'Dynamic Controller Demo', {
        sizeClass: 'modal-narrow w-(--modal-w-narrow)',
      });
      if (!dlg) return;
      const body = document.getElementById('sb-demo-dynamic-modal-body');
      const foot = document.getElementById('sb-demo-dynamic-modal-foot');
      if (!body || !foot) return;
      body.innerHTML = `<div class="${TW.smallNote}">${
        shouldSucceed
          ? (ru ? 'Отправка завершится успехом и закроет модал через 350 мс.' : 'Submitting succeeds after 350ms and closes the modal.')
          : (ru ? 'Отправка вернёт ошибку, оставит модал открытым и покажет .modal-inline-error.' : 'Submitting fails after 350ms, keeps modal open, and displays .modal-inline-error.')
      }</div>`;
      const banner = ensureModalErrorBanner(dlg);
      setModalError(banner, '');
      foot.classList.remove('hidden');
      foot.innerHTML = `
        <button id="sb-dyn-cancel" class="${btnClass()}" type="button">${ru ? 'Отмена' : 'Cancel'}</button>
        <button id="sb-dyn-submit" class="${btnClass({ variant: 'primary' })}" type="button">${ru ? 'Выполнить' : 'Submit'}</button>`;

      foot.querySelector('#sb-dyn-cancel')?.addEventListener('click', () => dlg.close());
      const submitBtn = foot.querySelector<HTMLButtonElement>('#sb-dyn-submit');
      submitBtn?.addEventListener('click', () => {
        submitModalCommand(
          dlg,
          async () => {
            await new Promise<void>((r) => setTimeout(r, 350));
            if (!shouldSucceed) {
              state.lastCommandError = ru
                ? 'Недостаточно свободных наличных для подтверждения.'
                : 'Insufficient liquid cash to confirm this action.';
              return false;
            }
            return true;
          },
          'demo_cmd',
          {},
          {
            errorEl: banner,
            submitBtn,
            onSuccess: () => {
              const log = root.querySelector('#sb-modal-log');
              if (log) log.textContent = ru ? 'Команда выполнена успешно, модал закрыт.' : 'Command succeeded and modal closed cleanly.';
            },
          },
        );
      });
      if (!dlg.open) dlg.showModal();
    };

    root.querySelector('#sb-open-ok-modal')?.addEventListener('click', () => launch(true));
    root.querySelector('#sb-open-err-modal')?.addEventListener('click', () => launch(false));
    return root;
  },
};
