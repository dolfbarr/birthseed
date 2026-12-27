import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { defineConfig, type Plugin, type UserConfig } from 'vite';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const SRC_DIR = path.resolve(__dirname, 'src');
const OUT_DIR = path.resolve(__dirname, 'assets/js');

const REGEX_PRECEDING_KEYWORDS = new Set([
  'return',
  'case',
  'throw',
  'in',
  'instanceof',
  'typeof',
  'void',
  'delete',
  'new',
  'yield',
  'await',
  'of',
  'else',
  'do',
]);

/**
 * Lexer-safe double-quote -> single-quote normalizer for JS string literals.
 * Preserves comments, regex literals, template literal raw HTML quasis, and strings containing `'`.
 */
export function normalizeSingleQuotes(code: string): string {
  const n = code.length;
  let out = '';
  let i = 0;
  let canStartRegex = true;
  const tplBraceStack: number[] = [];

  const scanTemplateChunk = (): void => {
    while (i < n) {
      const ch = code[i];
      if (ch === '\\') {
        out += ch + (code[i + 1] ?? '');
        i += 2;
        continue;
      }
      if (ch === '`') {
        out += ch;
        i += 1;
        canStartRegex = false;
        return;
      }
      if (ch === '$' && code[i + 1] === '{') {
        out += '${';
        i += 2;
        tplBraceStack.push(0);
        canStartRegex = true;
        return;
      }
      out += ch;
      i += 1;
    }
  };

  while (i < n) {
    const ch = code[i];
    const next = code[i + 1] ?? '';

    // Whitespace
    if (ch === ' ' || ch === '\t' || ch === '\r' || ch === '\n' || ch === '\f' || ch === '\v') {
      out += ch;
      i += 1;
      continue;
    }

    // Line comment
    if (ch === '/' && next === '/') {
      const start = i;
      i += 2;
      while (i < n && code[i] !== '\n') i += 1;
      out += code.slice(start, i);
      continue;
    }

    // Block comment
    if (ch === '/' && next === '*') {
      const start = i;
      i += 2;
      while (i < n && !(code[i] === '*' && code[i + 1] === '/')) i += 1;
      if (i < n) i += 2;
      out += code.slice(start, i);
      continue;
    }

    // Regex literal
    if (ch === '/' && canStartRegex) {
      const start = i;
      i += 1;
      let inClass = false;
      while (i < n) {
        const c = code[i];
        if (c === '\\') {
          i += 2;
          continue;
        }
        if (c === '[') inClass = true;
        else if (c === ']') inClass = false;
        else if (c === '/' && !inClass) {
          i += 1;
          while (i < n && /[a-zA-Z]/.test(code[i])) i += 1;
          break;
        }
        i += 1;
      }
      out += code.slice(start, i);
      canStartRegex = false;
      continue;
    }

    // Single-quoted string (preserve verbatim)
    if (ch === "'") {
      const start = i;
      i += 1;
      while (i < n) {
        const c = code[i];
        if (c === '\\') {
          i += 2;
          continue;
        }
        if (c === "'") {
          i += 1;
          break;
        }
        i += 1;
      }
      out += code.slice(start, i);
      canStartRegex = false;
      continue;
    }

    // Double-quoted string -> convert to single-quoted if safe (no single quote or raw newline inside)
    if (ch === '"') {
      const start = i;
      i += 1;
      let hasSingleQuote = false;
      let hasRawNewline = false;
      let inner = '';
      while (i < n) {
        const c = code[i];
        if (c === '\\') {
          const escChar = code[i + 1] ?? '';
          if (escChar === '"') {
            inner += '"';
          } else {
            inner += '\\' + escChar;
          }
          i += 2;
          continue;
        }
        if (c === '"') {
          i += 1;
          break;
        }
        if (c === "'") hasSingleQuote = true;
        if (c === '\n' || c === '\r') hasRawNewline = true;
        inner += c;
        i += 1;
      }
      if (!hasSingleQuote && !hasRawNewline) {
        out += `'${inner}'`;
      } else {
        out += code.slice(start, i);
      }
      canStartRegex = false;
      continue;
    }

    // Template literal
    if (ch === '`') {
      out += ch;
      i += 1;
      scanTemplateChunk();
      continue;
    }

    // Braces inside template expression
    if (ch === '{') {
      if (tplBraceStack.length > 0) {
        tplBraceStack[tplBraceStack.length - 1] += 1;
      }
      out += ch;
      i += 1;
      canStartRegex = true;
      continue;
    }
    if (ch === '}') {
      if (tplBraceStack.length > 0) {
        const top = tplBraceStack[tplBraceStack.length - 1];
        if (top === 0) {
          tplBraceStack.pop();
          out += ch;
          i += 1;
          scanTemplateChunk();
          continue;
        }
        tplBraceStack[tplBraceStack.length - 1] = top - 1;
      }
      out += ch;
      i += 1;
      canStartRegex = true;
      continue;
    }

    // Identifiers / keywords
    if (/[A-Za-z_$]/.test(ch)) {
      const start = i;
      i += 1;
      while (i < n && /[A-Za-z0-9_$]/.test(code[i])) i += 1;
      const word = code.slice(start, i);
      out += word;
      canStartRegex = REGEX_PRECEDING_KEYWORDS.has(word);
      continue;
    }

    // Numeric literals
    if (/[0-9]/.test(ch)) {
      const start = i;
      i += 1;
      while (i < n && /[0-9A-Fa-fxXoObBn._eE]/.test(code[i])) i += 1;
      out += code.slice(start, i);
      canStartRegex = false;
      continue;
    }

    // Punctuation / operators
    if (ch === ')' || ch === ']') {
      out += ch;
      i += 1;
      canStartRegex = false;
      continue;
    }
    if ((ch === '+' && next === '+') || (ch === '-' && next === '-')) {
      out += ch + next;
      i += 2;
      canStartRegex = false;
      continue;
    }

    out += ch;
    i += 1;
    canStartRegex = true;
  }

  return out;
}

/**
 * Restores inline `export [async] function <name>(` declarations from Rolldown's trailing
 * `export { ... };` block so static gates (`check_storybook_coverage.mjs`, `check_i18n_parity.mjs`)
 * detect every exported function identically to hand-authored ESM modules.
 */
export function restoreInlineExportFunctions(code: string): string {
  // Strip Rolldown //#region / //#endregion comments for clean, compact output.
  let out = code.replace(/^\/\/#(?:end)?region[^\n]*\n/gm, '');

  const exportBlockRe = /\nexport\s*\{([^}]+)\}\s*;?\s*$/;
  const match = exportBlockRe.exec(out);
  if (!match) return out;

  const rawItems = match[1]
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean);
  const remaining: string[] = [];
  let body = out.slice(0, match.index);

  for (const item of rawItems) {
    if (/\bas\b/.test(item) || !/^[A-Za-z_$][A-Za-z0-9_$]*$/.test(item)) {
      remaining.push(item);
      continue;
    }
    const fnDeclRe = new RegExp(`^((?:async\\s+)?function\\s+${item}\\s*\\()`, 'm');
    if (fnDeclRe.test(body)) {
      body = body.replace(fnDeclRe, 'export $1');
    } else {
      remaining.push(item);
    }
  }

  const replacement = remaining.length > 0 ? `\nexport { ${remaining.join(', ')} };\n` : '\n';
  return (body + replacement).replace(/\n{3,}/g, '\n\n');
}

export function birthseedContractCompatPlugin(options: { isESM: boolean }): Plugin {
  return {
    name: 'birthseed-contract-compat',
    generateBundle(_outputOptions, bundle) {
      for (const chunk of Object.values(bundle)) {
        if (chunk.type !== 'chunk') continue;
        let code = normalizeSingleQuotes(chunk.code);
        if (options.isESM) {
          code = restoreInlineExportFunctions(code);
        } else {
          code = code.replace(/^\/\/#(?:end)?region[^\n]*\n/gm, '');
        }
        chunk.code = code;
      }
    },
  };
}

export function discoverEsmEntries(dir: string = SRC_DIR, prefix = ''): Record<string, string> {
  const entries: Record<string, string> = {};
  if (!fs.existsSync(dir)) return entries;
  const ents = fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name));
  for (const ent of ents) {
    const rel = prefix ? `${prefix}/${ent.name}` : ent.name;
    const abs = path.join(dir, ent.name);
    if (ent.isDirectory()) {
      if (rel === 'types' || rel.startsWith('types/')) continue;
      Object.assign(entries, discoverEsmEntries(abs, rel));
    } else if (ent.isFile() && ent.name.endsWith('.ts') && !ent.name.endsWith('.d.ts')) {
      if (rel === 'boot_prepaint.ts') continue;
      const key = rel.slice(0, -3);
      entries[key] = abs;
    }
  }
  return entries;
}

export function createEsmBuildConfig(): UserConfig {
  const entries = discoverEsmEntries(SRC_DIR);
  return {
    root: __dirname,
    logLevel: 'warn',
    plugins: [birthseedContractCompatPlugin({ isESM: true })],
    build: {
      outDir: OUT_DIR,
      emptyOutDir: true,
      minify: false,
      sourcemap: false,
      target: 'es2022',
      lib: {
        entry: entries,
        formats: ['es'],
      },
      rollupOptions: {
        external: (id, importer) => Boolean(importer && (id.startsWith('./') || id.startsWith('../'))),
        output: {
          preserveModules: true,
          preserveModulesRoot: SRC_DIR,
          entryFileNames: '[name].js',
          chunkFileNames: '[name].js',
        },
      },
    },
  };
}

export function createPrepaintBuildConfig(): UserConfig {
  return {
    root: __dirname,
    logLevel: 'warn',
    plugins: [birthseedContractCompatPlugin({ isESM: false })],
    build: {
      outDir: OUT_DIR,
      emptyOutDir: false,
      minify: false,
      sourcemap: false,
      target: 'es2022',
      lib: {
        entry: path.join(SRC_DIR, 'boot_prepaint.ts'),
        name: 'BirthseedBootPrepaint',
        formats: ['iife'],
        fileName: () => 'boot_prepaint.js',
      },
    },
  };
}

export default defineConfig(({ mode }) => (
  mode === 'prepaint' ? createPrepaintBuildConfig() : createEsmBuildConfig()
));
