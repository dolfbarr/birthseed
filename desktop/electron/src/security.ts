import { basename, extname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

export const MAX_PDF_HTML_BYTES = 8 * 1024 * 1024; // 8 MiB explicit safety cap
export const MAX_INLINE_DATA_BYTES = 512 * 1024; // 512 KiB for inline SVG/font data URIs
export const MAX_FILENAME_UTF8_BYTES = 255;

export interface LocalUrlOptions {
  wsUrl?: string;
  allowBlob?: boolean;
  allowInlineMediaData?: boolean;
  allowBoundedHtmlData?: boolean;
  maxHtmlDataBytes?: number;
  allowedFilePaths?: ReadonlySet<string>;
}

export interface IpcSenderEventLike {
  senderFrame?: { url?: string } | null;
}

export type PdfPayloadValidation =
  | { ok: true; html: string; bytes: number }
  | { ok: false; reason: 'empty' | 'too_large'; bytes: number; maxBytes: number };

function parseExpectedOrigin(expectedOrigin: string): URL | null {
  if (!expectedOrigin || typeof expectedOrigin !== 'string') return null;
  try {
    const parsed = new URL(expectedOrigin);
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return null;
    if (parsed.username || parsed.password) return null;
    if (parsed.origin !== expectedOrigin) return null;
    return parsed;
  } catch {
    return null;
  }
}

/**
 * Pure, strict URL allowlist enforcing exact origin parity against the local sidecar.
 * Blocks userinfo spoofing (`http://127.0.0.1:1234@attacker.example/`), port-prefix collisions
 * (`:1234` vs `:12345`), external hosts, arbitrary `file://` reads, and unbounded `data:` URIs.
 */
export function isAllowedLocalUrl(
  rawUrl: string,
  expectedOrigin: string,
  options?: LocalUrlOptions,
): boolean {
  if (!rawUrl || typeof rawUrl !== 'string') return false;
  const expected = parseExpectedOrigin(expectedOrigin);
  if (!expected) return false;

  let parsed: URL;
  try {
    parsed = new URL(rawUrl);
  } catch {
    return false;
  }

  if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
    if (parsed.username || parsed.password) return false;
    return parsed.origin === expected.origin;
  }

  if (parsed.protocol === 'ws:' || parsed.protocol === 'wss:') {
    if (parsed.username || parsed.password) return false;
    if (options?.wsUrl) {
      try {
        const wsExpected = new URL(options.wsUrl);
        if (wsExpected.username || wsExpected.password) return false;
        return (
          parsed.protocol === wsExpected.protocol &&
          parsed.host === wsExpected.host &&
          parsed.pathname === wsExpected.pathname
        );
      } catch {
        return false;
      }
    }
    const expectedWsProtocol = expected.protocol === 'https:' ? 'wss:' : 'ws:';
    return parsed.protocol === expectedWsProtocol && parsed.host === expected.host;
  }

  if (parsed.protocol === 'blob:') {
    if (options?.allowBlob === false) return false;
    return parsed.origin === expected.origin;
  }

  if (parsed.protocol === 'file:') {
    if (!options?.allowedFilePaths || options.allowedFilePaths.size === 0) return false;
    try {
      const localPath = resolve(fileURLToPath(parsed));
      return options.allowedFilePaths.has(localPath);
    } catch {
      return false;
    }
  }

  if (parsed.protocol === 'data:') {
    const lower = rawUrl.slice(0, 64).toLowerCase();
    const byteLen = Buffer.byteLength(rawUrl, 'utf8');
    if (
      options?.allowInlineMediaData !== false &&
      (lower.startsWith('data:image/') || lower.startsWith('data:font/'))
    ) {
      return byteLen <= MAX_INLINE_DATA_BYTES;
    }
    if (options?.allowBoundedHtmlData === true && lower.startsWith('data:text/html')) {
      const cap = options.maxHtmlDataBytes ?? MAX_PDF_HTML_BYTES;
      return byteLen <= cap;
    }
    return false;
  }

  return false;
}

/**
 * Validates that an Electron IPC event originates strictly from a frame matching `expectedOrigin`.
 */
export function isTrustedSender(
  event: IpcSenderEventLike | null | undefined,
  expectedOrigin: string,
): boolean {
  const frameUrl = event?.senderFrame?.url;
  if (!frameUrl || typeof frameUrl !== 'string') return false;
  const expected = parseExpectedOrigin(expectedOrigin);
  if (!expected) return false;
  try {
    const parsed = new URL(frameUrl);
    if (parsed.protocol !== expected.protocol) return false;
    if (parsed.username || parsed.password) return false;
    return parsed.origin === expected.origin;
  } catch {
    return false;
  }
}

export function assertTrustedSender(
  event: IpcSenderEventLike | null | undefined,
  expectedOrigin: string,
): void {
  if (!isTrustedSender(event, expectedOrigin)) {
    throw new Error('Untrusted IPC sender');
  }
}

/**
 * Strict allowlist for outbound links opened in the user's system browser.
 */
export function isAllowedExternalUrl(rawUrl: string): boolean {
  if (!rawUrl || typeof rawUrl !== 'string') return false;
  try {
    const parsed = new URL(rawUrl);
    if (parsed.protocol !== 'https:') return false;
    if (parsed.username || parsed.password) return false;
    if (
      parsed.hostname === 'github.com' &&
      (parsed.pathname === '/dolfbarr/birthseed' || parsed.pathname.startsWith('/dolfbarr/birthseed/'))
    ) {
      return true;
    }
    if (
      parsed.hostname === 'dolfbarr.github.io' &&
      (parsed.pathname === '/birthseed' || parsed.pathname.startsWith('/birthseed/'))
    ) {
      return true;
    }
    return false;
  } catch {
    return false;
  }
}

export function validatePdfHtmlPayload(
  rawHtml: unknown,
  maxBytes: number = MAX_PDF_HTML_BYTES,
): PdfPayloadValidation {
  if (typeof rawHtml !== 'string' || rawHtml.trim().length === 0) {
    return { ok: false, reason: 'empty', bytes: 0, maxBytes };
  }
  const bytes = Buffer.byteLength(rawHtml, 'utf8');
  if (bytes > maxBytes) {
    return { ok: false, reason: 'too_large', bytes, maxBytes };
  }
  return { ok: true, html: rawHtml, bytes };
}

/**
 * Sanitizes and clamps a download/export filename to at most `maxBytes` UTF-8 bytes
 * by iterating Unicode code points (never splitting multi-byte UTF-8 runes), preserving
 * the file extension whenever possible (QA-58).
 */
export function clampFilenameUtf8(
  rawName: unknown,
  fallback: string,
  maxBytes: number = MAX_FILENAME_UTF8_BYTES,
): string {
  const safeFallback = basename(fallback || 'export.bin').replace(/[\0/\\]/g, '_') || 'export.bin';
  const input = typeof rawName === 'string' ? rawName.replace(/\0/g, '').trim() : '';
  // Normalize Windows & POSIX path separators before taking basename.
  const stripped = basename(input.replace(/\\/g, '/')).trim();
  const candidate = !stripped || stripped === '.' || stripped === '..' ? safeFallback : stripped;

  if (Buffer.byteLength(candidate, 'utf8') <= maxBytes) {
    return candidate;
  }

  let ext = extname(candidate);
  let stem = ext ? candidate.slice(0, candidate.length - ext.length) : candidate;
  if (Buffer.byteLength(ext, 'utf8') >= maxBytes) {
    ext = '';
    stem = candidate;
  }
  const budget = maxBytes - Buffer.byteLength(ext, 'utf8');
  let out = '';
  let used = 0;
  for (const ch of stem) {
    const chBytes = Buffer.byteLength(ch, 'utf8');
    if (used + chBytes > budget) {
      break;
    }
    out += ch;
    used += chBytes;
  }
  const finalName = `${out}${ext}`.trim();
  if (!finalName || finalName === '.' || finalName === '..') {
    return safeFallback.slice(0, maxBytes);
  }
  return finalName;
}
