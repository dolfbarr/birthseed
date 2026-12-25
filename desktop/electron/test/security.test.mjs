import test from 'node:test';
import assert from 'node:assert/strict';
import { join, dirname, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');

test('isAllowedLocalUrl enforces exact origin, blocks @attacker, port prefixes, file://, and external hosts', async () => {
  const { isAllowedLocalUrl, MAX_PDF_HTML_BYTES } = await import(join(distDir, 'security.js'));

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
  const { isTrustedSender, assertTrustedSender } = await import(join(distDir, 'security.js'));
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

test('isAllowedExternalUrl and validatePdfHtmlPayload enforce strict external & size bounds', async () => {
  const { isAllowedExternalUrl, validatePdfHtmlPayload } = await import(join(distDir, 'security.js'));

  assert.equal(isAllowedExternalUrl('https://github.com/dolfbarr/birthseed'), true);
  assert.equal(isAllowedExternalUrl('https://github.com/dolfbarr/birthseed/releases'), true);
  assert.equal(isAllowedExternalUrl('https://dolfbarr.github.io/birthseed/'), true);
  assert.equal(isAllowedExternalUrl('http://github.com/dolfbarr/birthseed'), false);
  assert.equal(isAllowedExternalUrl('https://github.com/dolfbarr/birthseed-evil'), false);
  assert.equal(isAllowedExternalUrl('https://dolfbarr.github.io/birthseed-evil'), false);
  assert.equal(isAllowedExternalUrl('https://user@github.com/dolfbarr/birthseed'), false);
  assert.equal(isAllowedExternalUrl('https://example.com/'), false);
  assert.equal(isAllowedExternalUrl('invalid'), false);

  const empty = validatePdfHtmlPayload(undefined);
  assert.equal(empty.ok, true);
  assert.match(empty.html, /<!doctype html>/i);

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
});
