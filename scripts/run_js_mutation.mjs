#!/usr/bin/env node
/**
 * Targeted & full JS mutation runner wrapping @stryker-mutator/core for pure-logic WebUI modules.
 *
 * Runs Stryker from the repository root so both `internal/webui/assets/js/*` and `webui-tests/*`
 * live inside the isolated `.stryker-tmp/` sandbox (zero working-tree mutation).
 *
 * Usage:
 *   node scripts/run_js_mutation.mjs --all [--fail-on-survived]
 *   node scripts/run_js_mutation.mjs --diff HEAD~1 [--allow-survived]
 *   node scripts/run_js_mutation.mjs --mutate internal/webui/assets/js/format.js [--fail-on-survived]
 */
import { execFileSync, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');
const webuiTestsDir = path.join(repoRoot, 'webui-tests');
const strykerBin = path.join(webuiTestsDir, 'node_modules', '.bin', 'stryker');

const DEFAULT_PURE_MODULES = [
  'internal/webui/assets/js/format.js:1-175',
  'internal/webui/assets/js/format.js:974-1077',
  'internal/webui/assets/js/ui_kit.js:1-437',
  'internal/webui/assets/js/i18n_ui.js:924-1047',
];

function parseArgs(argv) {
  const opts = {
    all: false,
    diff: '',
    mutate: [],
    reportJson: path.join(webuiTestsDir, 'reports', 'mutation', 'stryker-report.json'),
    concurrency: '4',
    failOnSurvived: false,
    allowSurvived: false,
  };
  for (let i = 0; i < argv.length; i += 1) {
    const a = argv[i];
    if (a === '--all') {
      opts.all = true;
    } else if (a === '--diff' && argv[i + 1]) {
      opts.diff = argv[++i];
    } else if (a === '--mutate' && argv[i + 1]) {
      opts.mutate.push(...argv[++i].split(',').map((s) => s.trim()).filter(Boolean));
    } else if (a === '--report-json' && argv[i + 1]) {
      opts.reportJson = path.resolve(argv[++i]);
    } else if (a === '--concurrency' && argv[i + 1]) {
      opts.concurrency = argv[++i];
    } else if (a === '--fail-on-survived') {
      opts.failOnSurvived = true;
    } else if (a === '--allow-survived') {
      opts.allowSurvived = true;
    } else if (a === '--help' || a === '-h') {
      console.log('Usage: node scripts/run_js_mutation.mjs [--all | --diff <git-ref> | --mutate <file1,file2>] [--fail-on-survived | --allow-survived]');
      process.exit(0);
    }
  }
  return opts;
}

function mapTsToCompiledJs(relPath) {
  if (
    relPath.startsWith('internal/webui/src/')
    && !relPath.startsWith('internal/webui/src/types/')
    && relPath.endsWith('.ts')
    && !relPath.endsWith('.d.ts')
  ) {
    return `internal/webui/assets/js/${relPath.slice('internal/webui/src/'.length, -3)}.js`;
  }
  return relPath;
}

function getDiffChangedJS(gitRef) {
  const out = execFileSync('git', ['diff', '-U0', '--no-color', gitRef, '--', 'internal/webui/assets/js'], {
    cwd: repoRoot,
    encoding: 'utf8',
  });
  const targets = [];
  let currentFile = '';
  const hunkRe = /^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@/;
  for (const line of out.split(/\r?\n/)) {
    if (line.startsWith('+++ b/')) {
      const candidate = line.slice('+++ b/'.length).trim();
      if (
        candidate.startsWith('internal/webui/assets/js/')
        && candidate.endsWith('.js')
        && fs.existsSync(path.join(repoRoot, candidate))
      ) {
        currentFile = candidate;
      } else {
        currentFile = '';
      }
      continue;
    }
    if (line.startsWith('+++ /dev/null')) {
      currentFile = '';
      continue;
    }
    if (!currentFile || !line.startsWith('@@ ')) continue;
    const m = line.match(hunkRe);
    if (!m) continue;
    const start = Number(m[1]);
    const count = m[2] === undefined ? 1 : Number(m[2]);
    if (count <= 0) continue;
    const end = start + count - 1;
    targets.push(`${currentFile}:${start}-${end}`);
  }
  if (targets.length > 0) return targets;

  // Fallback: if TS sources changed without rebuilt assets/js diff, map changed src/**/*.ts to compiled JS modules.
  const tsNames = execFileSync('git', ['diff', '--name-only', gitRef, '--', 'internal/webui/src'], {
    cwd: repoRoot,
    encoding: 'utf8',
  });
  const mapped = [];
  for (const line of tsNames.split(/\r?\n/)) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    const jsPath = mapTsToCompiledJs(trimmed);
    if (jsPath !== trimmed && fs.existsSync(path.join(repoRoot, jsPath))) {
      mapped.push(jsPath);
    }
  }
  return mapped;
}

function toRepoRelative(filePath) {
  const colonIdx = filePath.indexOf(':');
  const rawPath = colonIdx >= 0 ? filePath.slice(0, colonIdx) : filePath;
  const suffix = colonIdx >= 0 ? filePath.slice(colonIdx) : '';
  const abs = path.isAbsolute(rawPath)
    ? rawPath
    : path.resolve(rawPath.startsWith('..') ? webuiTestsDir : repoRoot, rawPath);
  const rel = path.relative(repoRoot, abs).split(path.sep).join('/');
  return mapTsToCompiledJs(rel) + suffix;
}

function main() {
  const opts = parseArgs(process.argv.slice(2));
  if (!fs.existsSync(strykerBin)) {
    console.error(`Stryker binary not found at ${strykerBin}. Install devDependencies in webui-tests/ first.`);
    process.exit(1);
  }

  let targets = [];
  if (opts.mutate.length > 0) {
    targets = opts.mutate.map(toRepoRelative);
  } else if (opts.diff) {
    const changed = getDiffChangedJS(opts.diff);
    if (changed.length === 0) {
      console.log(`run_js_mutation (--diff ${opts.diff}): no changed WebUI JS modules to mutate.`);
      process.exit(0);
    }
    targets = changed.map(toRepoRelative);
  } else if (opts.all) {
    targets = DEFAULT_PURE_MODULES.map(toRepoRelative);
  } else {
    console.error('Specify one of --all, --diff <git-ref>, or --mutate <files>.');
    process.exit(2);
  }

  const failOnSurvived = opts.allowSurvived ? false : (opts.failOnSurvived || Boolean(opts.diff));

  fs.mkdirSync(path.dirname(opts.reportJson), { recursive: true });
  const strykerArgs = [
    'run',
    'webui-tests/stryker.config.mjs',
    '--mutate',
    targets.join(','),
    '--concurrency',
    String(opts.concurrency),
  ];

  const childEnv = {
    ...process.env,
    NODE_PATH: path.join(webuiTestsDir, 'node_modules'),
  };
  if (failOnSurvived) {
    childEnv.STRYKER_BREAK_THRESHOLD = '100';
  } else {
    delete childEnv.STRYKER_BREAK_THRESHOLD;
  }

  console.log(`Running Stryker on ${targets.join(', ')}${failOnSurvived ? ' (zero-surviving-mutants gate: thresholds.break=100)' : ''}...`);
  const res = spawnSync(strykerBin, strykerArgs, {
    cwd: repoRoot,
    env: childEnv,
    stdio: 'inherit',
  });
  if (res.status !== 0) {
    process.exit(res.status ?? 1);
  }
  if (failOnSurvived && fs.existsSync(opts.reportJson)) {
    const report = JSON.parse(fs.readFileSync(opts.reportJson, 'utf8'));
    let survived = 0;
    for (const info of Object.values(report.files || {})) {
      for (const m of (info.mutants || [])) {
        if (m.status === 'Survived' || m.status === 'NoCoverage') {
          survived += 1;
        }
      }
    }
    if (survived > 0) {
      console.error(`run_js_mutation: FAILED — ${survived} surviving/uncovered mutant(s) detected (zero-surviving-mutants policy).`);
      process.exit(1);
    }
  }
}

main();
