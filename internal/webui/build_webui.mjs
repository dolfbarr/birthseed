#!/usr/bin/env node
/**
 * Dual-Pass Vite 8 Build for Birthseed WebUI (ADR-0006):
 *   Pass 1: ESM Library (preserveModules: true, minify: false, sourcemap: false) -> internal/webui/assets/js/**\/*.js
 *   Pass 2: Classic IIFE for src/boot_prepaint.ts -> internal/webui/assets/js/boot_prepaint.js
 */

import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { build } from 'vite';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const configFile = path.join(__dirname, 'vite.config.ts');

async function main() {
  await build({
    configFile,
    mode: 'esm',
  });
  await build({
    configFile,
    mode: 'prepaint',
  });
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
