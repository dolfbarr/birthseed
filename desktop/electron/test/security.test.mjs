import test from 'node:test';
import assert from 'node:assert/strict';
import { join, dirname, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');

test('isAllowedLocalUrl enforces exact origin, blocks @attacker, port prefixes, file://, and external hosts', async () => {
  const { isAllowedLocalUrl, MAX_PDF_HTML_BYTES } = await import(pathToFileURL(join(distDir, 'security.js')).href);

  const origin = 'http://127.0.0.1:1234';
  const wsUrl = 'ws://127.0.0.1:1234/ws';

  // Valid local origin URLs
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:1234/', origin), true);
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:1234/rpc', origin), true);
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:1234/js/main.js?v=123', origin), true);

  // Security attacks that a naive `.startsWith()` check fails to block
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:1234@attacker.example/', origin), false);
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:1234@attacker.example/rpc', origin), false);
  assert.equal(isAllowedLocalUrl('http://user:pass@127.0.0.1:1234/', origin), false);
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:12345/', origin), false);
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:12340/index.html', origin), false);
  assert.equal(isAllowedLocalUrl('https://127.0.0.1:1234/', origin), false);
  assert.equal(isAllowedLocalUrl('https://example.com/', origin), false);
  assert.equal(isAllowedLocalUrl('http://localhost:1234/', origin), false);
  assert.equal(isAllowedLocalUrl('file:///etc/passwd', origin), false);
  assert.equal(isAllowedLocalUrl('javascript:alert(1)', origin), false);
  assert.equal(isAllowedLocalUrl('ftp://127.0.0.1:1234/file', origin), false);
  assert.equal(isAllowedLocalUrl('', origin), false);
  assert.equal(isAllowedLocalUrl('not-a-url', origin), false);
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:1234/', 'not-an-origin'), false);
  assert.equal(isAllowedLocalUrl('http://127.0.0.1:1234/', 'http://127.0.0.1:1234/extra'), false);

  // WebSocket exact host/port/path matching
  assert.equal(isAllowedLocalUrl('ws://127.0.0.1:1234/ws', origin, { wsUrl }), true);
  assert.equal(isAllowedLocalUrl('ws://127.0.0.1:1234/ws?token=abc', origin, { wsUrl }), true);
  assert.equal(isAllowedLocalUrl('ws://127.0.0.1:1234/other', origin, { wsUrl }), false);
  assert.equal(isAllowedLocalUrl('ws://127.0.0.1:12345/ws', origin, { wsUrl }), false);
  assert.equal(isAllowedLocalUrl('ws://127.0.0.1:1234@attacker.example/ws', origin, { wsUrl }), false);
  assert.equal(isAllowedLocalUrl('wss://127.0.0.1:1234/ws', origin, { wsUrl }), false);
  assert.equal(isAllowedLocalUrl('ws://127.0.0.1:1234/ws', origin), true);

  // Blob URLs must match expectedOrigin
  assert.equal(isAllowedLocalUrl('blob:http://127.0.0.1:1234/1111-2222', origin), true);
  assert.equal(isAllowedLocalUrl('blob:http://127.0.0.1:1234/1111-2222', origin, { allowBlob: false }), false);
  assert.equal(isAllowedLocalUrl('blob:https://attacker.example/1111-2222', origin), false);
  assert.equal(isAllowedLocalUrl('blob:http://127.0.0.1:12345/1111-2222', origin), false);

  // Controlled file:// allowlist (strictly for ephemeral PDF temp files)
  const allowedTmp = resolve('/tmp/birthseed-pdf-test/album.html');
  const allowedSet = new Set([allowedTmp]);
  assert.equal(
    isAllowedLocalUrl(pathToFileURL(allowedTmp).href, origin, { allowedFilePaths: allowedSet }),
    true,
  );
  assert.equal(
    isAllowedLocalUrl('file:///etc/passwd', origin, { allowedFilePaths: allowedSet }),
    false,
  );

  // Bounded data: URL policy
  assert.equal(isAllowedLocalUrl('data:image/svg+xml;utf8,<svg/>', origin), true);
  assert.equal(isAllowedLocalUrl('data:font/woff2;base64,AAAA', origin), true);
  assert.equal(isAllowedLocalUrl('data:text/javascript,alert(1)', origin), false);
  assert.equal(isAllowedLocalUrl('data:text/html,<h1>hi</h1>', origin), false);
  assert.equal(
    isAllowedLocalUrl('data:text/html,<h1>hi</h1>', origin, { allowBoundedHtmlData: true }),
    true,
  );
  assert.equal(
    isAllowedLocalUrl(`data:text/html,${'x'.repeat(256)}`, origin, {
      allowBoundedHtmlData: true,
      maxHtmlDataBytes: 64,
    }),
    false,
  );
  assert.equal(MAX_PDF_HTML_BYTES, 8 * 1024 * 1024);
});

test('isTrustedSender & assertTrustedSender validate event.senderFrame.url strictly against expectedOrigin', async () => {
  const { isTrustedSender, assertTrustedSender } = await import(pathToFileURL(join(distDir, 'security.js')).href);
  const origin = 'http://127.0.0.1:4567';

  assert.equal(isTrustedSender({ senderFrame: { url: 'http://127.0.0.1:4567/' } }, origin), true);
  assert.equal(isTrustedSender({ senderFrame: { url: 'http://127.0.0.1:4567/index.html?lang=ru' } }, origin), true);
  assert.doesNotThrow(() => assertTrustedSender({ senderFrame: { url: 'http://127.0.0.1:4567/' } }, origin));

  const untrustedCases = [
    null,
    undefined,
    {},
    { senderFrame: null },
    { senderFrame: { url: '' } },
    { senderFrame: { url: 'http://127.0.0.1:45670/' } },
    { senderFrame: { url: 'http://127.0.0.1:4567@attacker.example/' } },
    { senderFrame: { url: 'https://127.0.0.1:4567/' } },
    { senderFrame: { url: 'https://example.com/' } },
    { senderFrame: { url: 'file:///tmp/evil.html' } },
  ];
  for (const evt of untrustedCases) {
    assert.equal(isTrustedSender(evt, origin), false);
    assert.throws(() => assertTrustedSender(evt, origin), /Untrusted IPC sender/);
  }
  assert.equal(isTrustedSender({ senderFrame: { url: 'http://127.0.0.1:4567/' } }, ''), false);
});

test('isAllowedExternalUrl, validatePdfHtmlPayload, and clampFilenameUtf8 enforce strict bounds', async () => {
  const { isAllowedExternalUrl, validatePdfHtmlPayload, clampFilenameUtf8 } = await import(pathToFileURL(join(distDir, 'security.js')).href);

  assert.equal(isAllowedExternalUrl('https://github.com/dolfbarr/birthseed'), true);
  assert.equal(isAllowedExternalUrl('https://github.com/dolfbarr/birthseed/releases'), true);
  assert.equal(isAllowedExternalUrl('https://dolfbarr.github.io/birthseed/'), true);
  assert.equal(isAllowedExternalUrl('http://github.com/dolfbarr/birthseed'), false);
  assert.equal(isAllowedExternalUrl('https://github.com/dolfbarr/birthseed-evil'), false);
  assert.equal(isAllowedExternalUrl('https://dolfbarr.github.io/birthseed-evil'), false);
  assert.equal(isAllowedExternalUrl('https://user@github.com/dolfbarr/birthseed'), false);
  assert.equal(isAllowedExternalUrl('https://example.com/'), false);
  assert.equal(isAllowedExternalUrl('invalid'), false);

  // QA-58: empty / whitespace-only / non-string HTML must be rejected before opening Save dialog
  for (const emptyInput of [undefined, null, '', '   \n\t  ', 123]) {
    const res = validatePdfHtmlPayload(emptyInput);
    assert.equal(res.ok, false);
    if (!res.ok) {
      assert.equal(res.reason, 'empty');
    }
  }

  const small = validatePdfHtmlPayload('<html><body>Hello</body></html>', 1024);
  assert.equal(small.ok, true);
  assert.equal(small.bytes, 31);

  const oversized = validatePdfHtmlPayload('x'.repeat(1025), 1024);
  assert.equal(oversized.ok, false);
  if (!oversized.ok) {
    assert.equal(oversized.reason, 'too_large');
    assert.equal(oversized.bytes, 1025);
    assert.equal(oversized.maxBytes, 1024);
  }

  // QA-58: UTF-8 rune-safe filename clamping to <= 255 bytes preserving extension
  assert.equal(clampFilenameUtf8('../../etc/passwd', 'fallback.pdf'), 'passwd');
  assert.equal(clampFilenameUtf8('..\\..\\secret.txt', 'fallback.txt'), 'secret.txt');
  assert.equal(clampFilenameUtf8('..', 'fallback.pdf'), 'fallback.pdf');
  assert.equal(clampFilenameUtf8('', 'fallback.pdf'), 'fallback.pdf');

  const longCyrillic = `${'АльбомЖизни'.repeat(30)}.pdf`; // 2 bytes per Cyrillic rune -> >600 bytes
  const clampedRu = clampFilenameUtf8(longCyrillic, 'fallback.pdf', 255);
  assert.ok(Buffer.byteLength(clampedRu, 'utf8') <= 255, `clamped bytes=${Buffer.byteLength(clampedRu, 'utf8')}`);
  assert.ok(clampedRu.endsWith('.pdf'), `expected .pdf preserved, got ${clampedRu}`);
  assert.equal(clampedRu.includes('\uFFFD'), false, 'must never split UTF-8 rune');

  const longEmoji = `${'🌱'.repeat(100)}.pdf`; // 4 bytes per rune -> 404 bytes
  const clampedEmoji = clampFilenameUtf8(longEmoji, 'fallback.pdf', 255);
  assert.ok(Buffer.byteLength(clampedEmoji, 'utf8') <= 255);
  assert.ok(clampedEmoji.endsWith('.pdf'));
  assert.equal(clampedEmoji.includes('\uFFFD'), false);
});
