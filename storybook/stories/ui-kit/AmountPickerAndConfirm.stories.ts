import type { Meta, StoryObj } from '@storybook/html-vite';
import { openAmountPickerModal, confirmDialog, TW, cx, btnClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'UI Kit/Amount Picker & Confirm Dialog',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Interactive transaction modals: `openAmountPickerModal()` (currency-aware amount entry with quick presets & live `sim.preview`) and `confirmDialog()` (mandatory guard for destructive/irreversible actions).',
      },
    },
  },
};

export default meta;

export const InteractiveModals: StoryObj = {
  render: (_args, { globals }) => {
    const lang = globals.locale === 'ru' ? 'ru' : 'en';
    const ru = lang === 'ru';
    const root = document.createElement('div');
    root.className = 'sb-stack';
    root.innerHTML = `
      <div class="sb-row">
        <button id="sb-open-amount" class="${btnClass({ variant: 'primary' })}" type="button">
          ${ru ? 'Открыть выбор суммы (EUR)' : 'Open Amount Picker (EUR)'}
        </button>
        <button id="sb-open-confirm-danger" class="${btnClass({ variant: 'danger' })}" type="button">
          ${ru ? 'Подтвердить удаление (Danger)' : 'Open Danger Confirmation'}
        </button>
        <button id="sb-open-confirm-safe" class="${btnClass()}" type="button">
          ${ru ? 'Подтвердить действие (Primary)' : 'Open Standard Confirmation'}
        </button>
      </div>
      <div id="sb-modal-result" class="${cx(TW.muted, TW.smallNote)}">
        ${ru ? 'Выберите диалог выше для проверки взаимодействия.' : 'Launch either dialog above to verify live behavior.'}
      </div>`;

    const log = (msg: string): void => {
      const el = root.querySelector('#sb-modal-result');
      if (el) el.textContent = msg;
    };

    root.querySelector('#sb-open-amount')?.addEventListener('click', () => {
      openAmountPickerModal({
        id: 'sb-dlg-amount-picker',
        title: ru ? 'Взнос в пенсионный счёт' : 'Retirement Account Contribution',
        subtitle: ru ? 'Средства будут переведены в следующий месяц через очередь действий.' : 'Funds will be queued and transferred on the next simulation tick.',
        currency: 'EUR',
        defaultMajor: 2500,
        minMajor: 100,
        stepMajor: 250,
        presets: [500, 1000, 2500, 10000],
        confirmLabel: ru ? 'Запланировать взнос' : 'Queue Contribution',
        lang,
        onPreview: async (payload) => {
          const amount = Number(payload.amount || 0);
          return {
            valid: amount <= 2500000,
            error_text: ru ? 'Превышен годовой лимит взносов.' : 'Exceeds annual contribution cap.',
            guaranteed_deltas: [
              { label: ru ? 'Сумма' : 'Amount', delta_text: `-€${(amount / 100).toLocaleString('en-US')}`, tone: 'neg' },
            ],
            odds: { base_rate: 1, final_odds: 1, deterministic: true },
          };
        },
        onSubmit: async (payload, { dlg }) => {
          log(`Submitted payload: ${JSON.stringify(payload)}`);
          if (dlg && dlg.open) dlg.close();
        },
      });
    });

    root.querySelector('#sb-open-confirm-danger')?.addEventListener('click', async () => {
      const ok = await confirmDialog({
        title: ru ? 'Продать все акции?' : 'Liquidate All Equities?',
        message: ru
          ? 'Все позиции акций и ETF будут проданы по текущей рыночной цене с учётом налога на прирост капитала.'
          : 'All equity and ETF holdings will be sold at current market prices subject to capital gains tax.',
        confirmLabel: ru ? 'Продать всё' : 'Sell All',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      log(`confirmDialog(danger=true) resolved: ${ok}`);
    });

    root.querySelector('#sb-open-confirm-safe')?.addEventListener('click', async () => {
      const ok = await confirmDialog({
        title: ru ? 'Перейти на пенсию?' : 'Confirm Retirement?',
        body: ru ? 'Вы завершите карьеру и начнёте получать государственную пенсию.' : 'You will conclude your active career and begin drawing state pension.',
        confirmLabel: ru ? 'Подтвердить' : 'Confirm',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: false,
      });
      log(`confirmDialog(danger=false) resolved: ${ok}`);
    });

    return root;
  },
};
