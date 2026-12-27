import type { Meta, StoryObj } from '@storybook/html-vite';

const meta: Meta = {
  title: 'Foundations/Typography & Scale',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Editorial Print + Precision Analytics typography hierarchy: `Newsreader` serif for literary headings/Life Book, `Inter` sans for UI controls & `.kpi-val-text`, and `JetBrains Mono` with `tabular-nums` for numeric telemetry, currency, dates, and `<kbd>` chips.',
      },
    },
  },
};

export default meta;

export const TypeSpecimens: StoryObj = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-stack">
        <div class="sb-demo-box">
          <div class="sb-section-label">Display & Editorial Serif (--font-serif · Newsreader)</div>
          <div style="font-family: var(--font-serif); font-size: 1.75rem; font-weight: 600; margin-bottom: 8px">
            ${ru ? 'Глава III · Годы становления в Манчестере' : 'Chapter III · Formative Years in Manchester'}
          </div>
          <p style="font-family: var(--font-serif); font-size: 1.05rem; line-height: 1.65; color: var(--muted)">
            ${
              ru
                ? 'Детерминированная хроника жизни, где макроэкономика, образование, семья и случайность переплетаются в единую биографию.'
                : 'A deterministic chronicle of a single human life, where macroeconomics, education, kinship, and chance weave into one coherent biography.'
            }
          </p>
        </div>

        <div class="sb-demo-box">
          <div class="sb-section-label">UI Sans (--font-sans · Inter) & Russian Hyphenation (.kpi-val-text)</div>
          <div class="sb-stack" style="gap: 8px">
            <strong class="card-title">${ru ? 'Заголовок карточки (.card-title)' : 'Card Title (.card-title)'}</strong>
            <div class="section-title">${ru ? 'Заголовок секции (.section-title)' : 'Section Heading (.section-title)'}</div>
            <div>${ru ? 'Основной текст интерфейса с высокой читаемостью и сбалансированным контрастом.' : 'Primary interface body copy with balanced contrast and scannable hierarchy.'}</div>
            <div class="muted small-note">${ru ? 'Вторичное пояснение (.muted .small-note)' : 'Secondary supporting note (.muted .small-note)'}</div>
            <div class="kpi-val-text" style="max-width: 240px">${ru ? 'Руководитель инженерного отдела' : 'Principal Engineering Manager'}</div>
          </div>
        </div>

        <div class="sb-demo-box">
          <div class="sb-section-label">Tabular Telemetry Mono (--font-mono · JetBrains Mono)</div>
          <div class="sb-row" style="gap: 24px">
            <div><div class="muted small-note">Currency</div><div class="kpi-val pos">+$142,850.00</div></div>
            <div><div class="muted small-note">Deficit</div><div class="kpi-val neg">-$1,965.40</div></div>
            <div><div class="muted small-note">Date</div><div class="kpi-val">2049-08</div></div>
            <div><div class="muted small-note">Shortcuts</div><div class="sb-row"><kbd>Space</kbd><kbd>Ctrl+K</kbd><kbd>F5</kbd><kbd>W</kbd></div></div>
          </div>
        </div>
      </div>`;
  },
};
