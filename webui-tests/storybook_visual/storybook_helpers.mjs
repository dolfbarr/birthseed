import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

/**
 * Resolves the Storybook static output directory, honoring BIRTHSEED_STORYBOOK_DIR
 * (e.g. for cross-version golden baseline captures) and falling back to ../storybook/storybook-static.
 * @returns {string}
 */
export function resolveStorybookStaticDir() {
  const envDir = (process.env.BIRTHSEED_STORYBOOK_DIR || '').trim();
  return envDir ? path.resolve(envDir) : path.resolve(__dirname, '../../storybook/storybook-static');
}

export const STORYBOOK_STATIC_DIR = resolveStorybookStaticDir();

const MIME_TYPES = {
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

/**
 * Loads all built Storybook story entries from storybook-static/index.json.
 * @returns {Array<{id: string, title: string, name: string, importPath?: string}>}
 */
export function loadBuiltStories() {
  const staticDir = resolveStorybookStaticDir();
  const indexPath = path.join(staticDir, 'index.json');
  if (!fs.existsSync(indexPath)) {
    throw new Error(
      `Storybook static bundle not found at ${indexPath}. Run "npm --prefix storybook run build-storybook" (or "make storybook-build") first.`,
    );
  }
  const indexData = JSON.parse(fs.readFileSync(indexPath, 'utf8'));
  const entries = Object.values(indexData.entries || {});
  return entries
    .filter((entry) => entry && entry.type === 'story' && typeof entry.id === 'string')
    .sort((a, b) => a.id.localeCompare(b.id));
}

/**
 * Resolves a live Storybook base URL: either BIRTHSEED_STORYBOOK_URL or an in-process
 * static HTTP server bound to 127.0.0.1:0 serving BIRTHSEED_STORYBOOK_DIR / ../storybook/storybook-static.
 * @returns {Promise<{url: string, close: () => Promise<void>}>}
 */
export async function ensureStorybookServer() {
  const externalUrl = (process.env.BIRTHSEED_STORYBOOK_URL || '').trim().replace(/\/+$/, '');
  if (externalUrl) {
    return { url: externalUrl, close: async () => {} };
  }

  const staticDir = resolveStorybookStaticDir();
  const indexPath = path.join(staticDir, 'index.json');
  if (!fs.existsSync(indexPath)) {
    throw new Error(
      `Storybook static bundle not found at ${indexPath}. Run "npm --prefix storybook run build-storybook" (or "make storybook-build") first.`,
    );
  }

  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const urlPath = decodeURIComponent((req.url || '/').split('?')[0]);
      if (urlPath === '/rpc' && req.method === 'POST') {
        res.writeHead(200, { 'Content-Type': 'application/json; charset=utf-8' });
        res.end(JSON.stringify({ jsonrpc: '2.0', id: 1, result: {} }));
        return;
      }
      const rel = urlPath === '/' ? 'index.html' : urlPath.replace(/^\/+/, '');
      const fullPath = path.resolve(staticDir, rel);
      if (
        !fullPath.startsWith(staticDir)
        || !fs.existsSync(fullPath)
        || fs.statSync(fullPath).isDirectory()
      ) {
        if (urlPath === '/favicon.ico') {
          res.writeHead(204);
          res.end();
          return;
        }
        res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
        res.end('Not found');
        return;
      }
      const ext = path.extname(fullPath).toLowerCase();
      res.writeHead(200, { 'Content-Type': MIME_TYPES[ext] || 'application/octet-stream' });
      fs.createReadStream(fullPath).pipe(res);
    });
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const addr = server.address();
      resolve({
        url: `http://127.0.0.1:${addr.port}`,
        close: () => new Promise((done) => server.close(() => done())),
      });
    });
  });
}

/**
 * Builds the canonical Storybook iframe URL for a story ID, theme, and locale.
 * @param {string} baseUrl
 * @param {string} storyId
 * @param {string} theme
 * @param {string} locale
 */
export function buildStoryUrl(baseUrl, storyId, theme, locale) {
  const globals = `theme:${theme};locale:${locale}`;
  return `${baseUrl}/iframe.html?id=${encodeURIComponent(storyId)}&viewMode=story&globals=${encodeURIComponent(globals)}`;
}

/**
 * Navigates to a Storybook story iframe and waits for deterministic render completion.
 * @param {import('@playwright/test').Page} page
 * @param {string} storyUrl
 * @returns {Promise<{errVisible: boolean, errText: string, htmlLen: number}>}
 */
export async function gotoStoryAndWait(page, storyUrl) {
  await page.goto(storyUrl, { waitUntil: 'load' });
  await page.waitForFunction(() => {
    const errEl = document.querySelector('#error-message, .sb-errordisplay');
    const errVisible = Boolean(
      errEl && getComputedStyle(errEl).display !== 'none' && (errEl.textContent || '').trim().length > 0,
    );
    const root = document.getElementById('storybook-root');
    const htmlLen = root ? root.innerHTML.trim().length : 0;
    return errVisible || htmlLen > 20;
  }, { timeout: 15_000 });

  await page.evaluate(async () => {
    if (document.fonts && document.fonts.ready) {
      await document.fonts.ready;
    }
    await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
  });

  return page.evaluate(() => {
    const errEl = document.querySelector('#error-message, .sb-errordisplay');
    const errVisible = Boolean(
      errEl && getComputedStyle(errEl).display !== 'none' && (errEl.textContent || '').trim().length > 0,
    );
    const root = document.getElementById('storybook-root');
    return {
      errVisible,
      errText: errVisible ? (errEl.textContent || '').trim().slice(0, 300) : '',
      htmlLen: root ? root.innerHTML.trim().length : 0,
    };
  });
}
