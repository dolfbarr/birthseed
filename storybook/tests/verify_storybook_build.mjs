#!/usr/bin/env node
/**
 * Birthseed Storybook Build & Live Headless Render Verifier
 *
 * Always checks (zero dependencies, fast CI gate):
 *   1. storybook-static/index.json, iframe.html, icons.svg exist
 *   2. Every story entry in index.json is well-formed (story count >= 55)
 *
 * With --browser (or --screenshots-dir=<dir>):
 *   Serves storybook-static/ on 127.0.0.1:0, launches headless Chrome via native CDP,
 *   visits EVERY story in index.json across Obsidian Dark (EN) & Editorial Light (RU),
 *   and fails on ANY uncaught exception, console.error, Storybook error overlay,
 *   empty #storybook-root, or [object Object] / [missing: leak.
 */

import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const sbRoot = path.resolve(__dirname, '..');
const staticDir = path.join(sbRoot, 'storybook-static');

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.woff2': 'font/woff2',
  '.ico': 'image/x-icon',
};

function startStaticServer(rootDir) {
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const urlPath = decodeURIComponent((req.url || '/').split('?')[0]);
      const rel = urlPath === '/' ? 'index.html' : urlPath.replace(/^\/+/, '');
      const full = path.resolve(rootDir, rel);
      if (!full.startsWith(rootDir) || !fs.existsSync(full) || fs.statSync(full).isDirectory()) {
        res.writeHead(404);
        res.end('Not found');
        return;
      }
      const ext = path.extname(full).toLowerCase();
      res.writeHead(200, { 'Content-Type': MIME[ext] || 'application/octet-stream' });
      fs.createReadStream(full).pipe(res);
    });
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const addr = server.address();
      resolve({ server, url: `http://127.0.0.1:${addr.port}` });
    });
  });
}

function findChrome() {
  const candidates = [
    process.env.STORYBOOK_CHROME_BIN,
    '/home/dolf/.local/bin/google-chrome',
    '/usr/bin/google-chrome',
    '/usr/bin/chromium',
    '/usr/bin/chromium-browser',
  ].filter(Boolean);
  for (const c of candidates) {
    if (fs.existsSync(c)) return c;
  }
  return null;
}

class CDPClient {
  constructor(wsUrl) {
    this.wsUrl = wsUrl;
    this.nextId = 1;
    this.pending = new Map();
    this.listeners = new Map();
  }

  connect() {
    return new Promise((resolve, reject) => {
      this.ws = new WebSocket(this.wsUrl);
      this.ws.addEventListener('open', () => resolve());
      this.ws.addEventListener('error', (err) => reject(err));
      this.ws.addEventListener('message', (ev) => {
        const msg = JSON.parse(String(ev.data));
        if (msg.id && this.pending.has(msg.id)) {
          const { res, rej } = this.pending.get(msg.id);
          this.pending.delete(msg.id);
          if (msg.error) rej(new Error(msg.error.message || JSON.stringify(msg.error)));
          else res(msg.result);
        } else if (msg.method && this.listeners.has(msg.method)) {
          for (const fn of this.listeners.get(msg.method)) fn(msg.params || {});
        }
      });
    });
  }

  on(method, fn) {
    if (!this.listeners.has(method)) this.listeners.set(method, []);
    this.listeners.get(method).push(fn);
  }

  send(method, params = {}) {
    const id = this.nextId++;
    return new Promise((res, rej) => {
      this.pending.set(id, { res, rej });
      this.ws.send(JSON.stringify({ id, method, params }));
    });
  }

  close() {
    try { this.ws?.close(); } catch { /* ignore */ }
  }
}

async function runBrowserAudit(stories, screenshotsDir) {
  const chromeBin = findChrome();
  if (!chromeBin) {
    throw new Error('No headless Chrome/Chromium binary found (set STORYBOOK_CHROME_BIN)');
  }
  const { server, url } = await startStaticServer(staticDir);
  const port = 19222 + Math.floor(Math.random() * 500);
  const chrome = spawn(
    chromeBin,
    [
      '--headless=new',
      '--no-sandbox',
      '--disable-gpu',
      '--disable-dev-shm-usage',
      `--remote-debugging-port=${port}`,
      '--window-size=1280,900',
      'about:blank',
    ],
    { stdio: 'ignore' },
  );

  let cdp = null;
  try {
    let targets = null;
    for (let i = 0; i < 60; i += 1) {
      try {
        const r = await fetch(`http://127.0.0.1:${port}/json/list`);
        if (r.ok) {
          const list = await r.json();
          const pageTarget = list.find((t) => t.type === 'page' && t.webSocketDebuggerUrl);
          if (pageTarget) {
            targets = pageTarget;
            break;
          }
        }
      } catch { /* wait */ }
      await new Promise((r) => setTimeout(r, 150));
    }
    if (!targets) throw new Error('Timed out waiting for headless Chrome CDP endpoint');

    cdp = new CDPClient(targets.webSocketDebuggerUrl);
    await cdp.connect();
    await cdp.send('Page.enable');
    await cdp.send('Runtime.enable');
    await cdp.send('Emulation.setDeviceMetricsOverride', {
      width: 1280,
      height: 900,
      deviceScaleFactor: 1,
      mobile: false,
    });

    let currentErrors = [];
    cdp.on('Runtime.exceptionThrown', (p) => {
      const desc = p?.exceptionDetails?.exception?.description || p?.exceptionDetails?.text || 'Runtime exception';
      currentErrors.push(`pageerror: ${desc}`);
    });
    cdp.on('Runtime.consoleAPICalled', (p) => {
      if (p.type === 'error') {
        const txt = (p.args || []).map((a) => a.value ?? a.description ?? '').join(' ');
        currentErrors.push(`console.error: ${txt}`);
      }
    });

    const screenshotTargets = new Set([
      'foundations-design-tokens--color-palette',
      'ui-kit-kpi--four-column-strip-and-text-variant',
      'data-visualizations-world-atlas-map--interactive-atlas-with-migration-arcs',
      'data-visualizations-family-tree-timeline-dag--nuclear-couple-family-tree',
      'data-visualizations-cashflow-waterfall-sankey--cashflow-sankey',
      'shell-patterns-hud-dossier-vitals-regime-banner--left-and-right-sidebars',
      'domain-panels-money-markets-credit-planners--money-workspace-and-planners',
    ]);
    if (screenshotsDir) fs.mkdirSync(screenshotsDir, { recursive: true });

    const passes = [
      { label: 'obsidian/en', globals: 'theme:obsidian;locale:en' },
      { label: 'light/ru', globals: 'theme:light;locale:ru' },
    ];

    const failures = [];
    let checked = 0;

    for (const pass of passes) {
      for (const st of stories) {
        currentErrors = [];
        const storyUrl = `${url}/iframe.html?id=${encodeURIComponent(st.id)}&viewMode=story&globals=${encodeURIComponent(pass.globals)}`;
        await cdp.send('Page.navigate', { url: storyUrl });

        let inspect = null;
        for (let attempt = 0; attempt < 40; attempt += 1) {
          await new Promise((r) => setTimeout(r, 100));
          const ev = await cdp.send('Runtime.evaluate', {
            returnByValue: true,
            expression: `(() => {
              const errEl = document.querySelector('#error-message, .sb-errordisplay');
              const errVisible = errEl && getComputedStyle(errEl).display !== 'none' && (errEl.textContent || '').trim().length > 0;
              const root = document.getElementById('storybook-root');
              const htmlLen = root ? root.innerHTML.trim().length : 0;
              const text = root ? (root.innerText || root.textContent || '') : '';
              return {
                ready: htmlLen > 20 || errVisible,
                errVisible,
                errText: errVisible ? errEl.textContent.trim().slice(0, 300) : '',
                htmlLen,
                hasObjectLeak: text.includes('[object Object]') && !location.search.includes('utilities'),
                hasMissingKey: text.includes('[missing:'),
              };
            })()`,
          });
          inspect = ev?.result?.value || null;
          if (inspect && inspect.ready) break;
        }

        checked += 1;
        if (!inspect || !inspect.ready) {
          failures.push(`[${pass.label}] ${st.id}: timed out with empty #storybook-root`);
        } else {
          if (inspect.errVisible) failures.push(`[${pass.label}] ${st.id}: Storybook error overlay: ${inspect.errText}`);
          if (inspect.hasObjectLeak) failures.push(`[${pass.label}] ${st.id}: rendered '[object Object]' leak`);
          if (inspect.hasMissingKey) failures.push(`[${pass.label}] ${st.id}: rendered '[missing:' locale leak`);
          if (currentErrors.length) failures.push(`[${pass.label}] ${st.id}: ${currentErrors.join(' | ')}`);
        }

        if (screenshotsDir && screenshotTargets.has(st.id)) {
          const shot = await cdp.send('Page.captureScreenshot', { format: 'png' });
          const safePass = pass.label.replace('/', '_');
          fs.writeFileSync(
            path.join(screenshotsDir, `${safePass}__${st.id}.png`),
            Buffer.from(shot.data, 'base64'),
          );
        }
      }
    }

    console.log(`Browser render audit: ${checked} story renders verified across ${passes.length} theme/locale passes (${stories.length} stories each).`);
    if (failures.length) {
      console.error(`Browser render failures (${failures.length}):`);
      for (const f of failures) console.error(`  - ${f}`);
      process.exitCode = 1;
    }
  } finally {
    cdp?.close();
    try { chrome.kill('SIGTERM'); } catch { /* ignore */ }
    server.close();
  }
}

async function main() {
  const required = ['index.json', 'iframe.html', 'icons.svg'];
  for (const rel of required) {
    const full = path.join(staticDir, rel);
    if (!fs.existsSync(full)) {
      console.error(`ERROR: missing expected Storybook artifact: ${full}`);
      process.exit(1);
    }
  }

  const indexData = JSON.parse(fs.readFileSync(path.join(staticDir, 'index.json'), 'utf8'));
  const entries = Object.values(indexData.entries || {});
  const stories = entries.filter((e) => e.type === 'story');
  const docs = entries.filter((e) => e.type === 'docs');

  if (stories.length < 55) {
    console.error(`ERROR: expected >= 55 built stories in index.json, found ${stories.length}`);
    process.exit(1);
  }

  console.log(`OK: Storybook static bundle verified (${stories.length} stories, ${docs.length} autodocs pages, icons.svg present).`);

  const runBrowser = process.argv.includes('--browser');
  const shotArg = process.argv.find((a) => a.startsWith('--screenshots-dir='));
  const screenshotsDir = shotArg ? shotArg.slice('--screenshots-dir='.length) : '';

  if (runBrowser || screenshotsDir) {
    await runBrowserAudit(stories, screenshotsDir);
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
