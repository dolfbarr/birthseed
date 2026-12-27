import { readdirSync } from 'node:fs';
import { builtinModules } from 'node:module';
import { basename, extname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';

const configDir = fileURLToPath(new URL('.', import.meta.url));
const srcDir = resolve(configDir, 'src');

const entries: Record<string, string> = Object.fromEntries(
  readdirSync(srcDir)
    .filter((file) => file.endsWith('.ts') && !file.endsWith('.d.ts'))
    .sort()
    .map((file) => [basename(file, extname(file)), resolve(srcDir, file)]),
);

const externalDeps: Array<string | RegExp> = [
  'electron',
  'steamworks.js',
  /^node:/,
  ...builtinModules,
];

export default defineConfig({
  build: {
    ssr: true,
    target: 'node20',
    outDir: 'dist',
    emptyOutDir: true,
    minify: false,
    sourcemap: true,
    rolldownOptions: {
      input: entries,
      preserveEntrySignatures: 'strict',
      external: externalDeps,
      output: {
        format: 'cjs',
        preserveModules: true,
        preserveModulesRoot: 'src',
        entryFileNames: '[name].js',
        exports: 'named',
      },
    },
  },
});
