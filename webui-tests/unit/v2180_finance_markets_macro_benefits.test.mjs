import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const assetsDir = path.resolve(import.meta.dirname, '../../internal/webui/assets');

describe('v2.18.0 Financial Inclusion, Expanded Markets & Cashflow/PPP UI parity', () => {
  it('mounts BankingTier picker in Custom Birth Studio [F5] and PPP Int$ in Settings', () => {
    const html = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
    assert.match(html, /id="launch-banking-tier"/);
    assert.match(html, /value="mobile_money"/);
    assert.match(html, /value="unbanked"/);
    assert.match(html, /value="ppp_2026"/);
  });

  it('wires banking_tier_override and 3-way price basis cycling in actions.js and main.js', () => {
    const actionsDir = path.join(assetsDir, 'js/actions');
    const actionsJs = [
      fs.readFileSync(path.join(assetsDir, 'js/actions.js'), 'utf8'),
      ...(fs.existsSync(actionsDir) ? fs.readdirSync(actionsDir).filter((f) => f.endsWith('.js')).map((f) => fs.readFileSync(path.join(actionsDir, f), 'utf8')) : []),
    ].join('\n');
    const mainJs = fs.readFileSync(path.join(assetsDir, 'js/main.js'), 'utf8');
    assert.match(actionsJs, /banking_tier_override/);
    assert.match(actionsJs, /ppp_2026/);
    assert.match(mainJs, /'ppp_2026'/);
  });

  it('renders 6-horizon Cashflow toggle (1M/YTD/1Y/5Y/Birth) and BankingTier badge in render_money.js', () => {
    const moneyJs = fs.readFileSync(path.join(assetsDir, 'js/render_money.js'), 'utf8');
    assert.match(moneyJs, /data-cf-period=/);
    assert.match(moneyJs, /legacy:\s*'annual'/);
    assert.match(moneyJs, /key:\s*'ytd'/);
    assert.match(moneyJs, /data-testid="banking-tier-badge"/);
  });
});
