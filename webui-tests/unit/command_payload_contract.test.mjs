import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const ROOT = process.cwd();
const SCHEMA_GO_PATH = path.join(ROOT, 'internal/sim/command_schema_gen.go');
const JS_DIR = path.join(ROOT, 'internal/webui/assets/js');

function parseGeneratedCommandSchemas(src) {
  const schemas = new Map();
  const lines = src.split('\n');
  let curCmd = null;
  for (const line of lines) {
    const cmdMatch = line.match(/^\t"([^"]+)":\s*\{$/);
    if (cmdMatch) {
      curCmd = cmdMatch[1];
      schemas.set(curCmd, []);
      continue;
    }
    if (curCmd && /^\t\},$/.test(line)) {
      curCmd = null;
      continue;
    }
    if (curCmd) {
      const nameM = line.match(/Name:\s*"([^"]+)"/);
      if (nameM) {
        const req = /Required:\s*true/.test(line);
        const enumM = line.match(/Enum:\s*\[\]string\{([^}]+)\}/);
        const enumVals = enumM
          ? enumM[1].split(',').map((s) => s.trim().replace(/^"|"$/g, '')).filter(Boolean)
          : null;
        schemas.get(curCmd).push({ name: nameM[1], required: req, enumVals });
      }
    }
  }
  return schemas;
}

function collectRegisteredSimCommands() {
  const simDir = path.join(ROOT, 'internal/sim');
  const cmds = new Set();
  for (const fname of fs.readdirSync(simDir)) {
    if (!fname.endsWith('.go') || fname.endsWith('_test.go')) continue;
    const src = fs.readFileSync(path.join(simDir, fname), 'utf8');
    const re = /\bCmd[A-Za-z0-9_]+\s*=\s*"([^"]+)"/g;
    let m;
    while ((m = re.exec(src))) cmds.add(m[1]);
    const caseRe = /case\s+"([a-z0-9_:]+)"/g;
    while ((m = caseRe.exec(src))) cmds.add(m[1]);
  }
  return cmds;
}

function extractStaticCommandCalls(jsSrc, fileName) {
  const calls = [];
  const re = /\b(?:onApply|applyCommand|queuePlannedAction)\(\s*'([^']+)'\s*,\s*(\{[\s\S]{0,400}?\})/g;
  let m;
  while ((m = re.exec(jsSrc))) {
    const cmd = m[1];
    const rawObj = m[2];
    // Skip nested objects containing another `{` inside that aren't simple literals (still extract top-level keys safely)
    const lineNum = jsSrc.slice(0, m.index).split('\n').length;
    const keys = [];
    const literalStringValues = {};
    // Parse top-level properties by scanning depth 0 inside `{ ... }`
    const inner = rawObj.slice(1, -1);
    let depth = 0;
    let inStr = null;
    let cur = '';
    const parts = [];
    for (let i = 0; i < inner.length; i++) {
      const ch = inner[i];
      if (inStr) {
        if (ch === '\\') { cur += ch + (inner[i + 1] || ''); i++; continue; }
        if (ch === inStr) inStr = null;
        cur += ch;
        continue;
      }
      if (ch === '\'' || ch === '"' || ch === '`') { inStr = ch; cur += ch; continue; }
      if (ch === '{' || ch === '[' || ch === '(') depth++;
      else if (ch === '}' || ch === ']' || ch === ')') depth = Math.max(0, depth - 1);
      if (ch === ',' && depth === 0) {
        parts.push(cur.trim());
        cur = '';
      } else {
        cur += ch;
      }
    }
    if (cur.trim()) parts.push(cur.trim());

    for (const part of parts) {
      if (!part || part.startsWith('...')) continue;
      const kv = /^([a-zA-Z_][a-zA-Z0-9_]*)\s*:\s*([\s\S]+)$/.exec(part);
      if (kv) {
        const k = kv[1];
        const v = kv[2].trim();
        if (!keys.includes(k)) keys.push(k);
        const litStr = /^['"]([^'"]*)['"]$/.exec(v);
        if (litStr) {
          literalStringValues[k] = litStr[1];
        }
      } else if (/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(part)) {
        if (!keys.includes(part)) keys.push(part);
      }
    }
    calls.push({ cmd, keys, literalStringValues, rawObj, file: fileName, line: lineNum });
  }
  return calls;
}

function collectCommandCatalogEnums() {
  // Also parse supplemental runtime enum lists in internal/sim/wire_bridge.go / commands_*.go (PT-58)
  const extra = new Map();
  const bridgePath = path.join(ROOT, 'internal/sim/wire_bridge.go');
  if (fs.existsSync(bridgePath)) {
    const src = fs.readFileSync(bridgePath, 'utf8');
    // Match canonical enum slices if present
    const re = /Cmd([A-Za-z0-9_]+)\s*:\s*map\[string\]\[\]string\{([\s\S]*?)\}/g;
    let m;
    while ((m = re.exec(src))) {
      extra.set(m[1], m[2]);
    }
  }
  return extra;
}

function walkJsFiles(dir, prefix = '') {
  const out = [];
  if (!fs.existsSync(dir)) return out;
  for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const rel = prefix ? `${prefix}/${ent.name}` : ent.name;
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) out.push(...walkJsFiles(full, rel));
    else if (ent.isFile() && ent.name.endsWith('.js')) out.push(rel);
  }
  return out;
}

function readJsGroup(namesOrDirs, filterFn = null) {
  const chunks = [];
  for (const item of namesOrDirs) {
    const full = path.join(JS_DIR, item);
    if (!fs.existsSync(full)) continue;
    const st = fs.statSync(full);
    if (st.isDirectory()) {
      for (const rel of walkJsFiles(full, item)) {
        if (filterFn && !filterFn(path.basename(rel))) continue;
        chunks.push(fs.readFileSync(path.join(JS_DIR, rel), 'utf8'));
      }
    } else {
      chunks.push(fs.readFileSync(full, 'utf8'));
    }
  }
  return chunks.join('\n');
}

test('command_payload_contract: every static onApply/applyCommand target exists in Go sim registry', () => {
  const schemaSrc = fs.readFileSync(SCHEMA_GO_PATH, 'utf8');
  const schemas = parseGeneratedCommandSchemas(schemaSrc);
  const registered = collectRegisteredSimCommands();
  assert.ok(schemas.size > 150, `expected >150 schemas in command_schema_gen.go, got ${schemas.size}`);

  const jsFiles = walkJsFiles(JS_DIR);
  const unknownCmds = [];
  const totalCalls = [];

  for (const fname of jsFiles) {
    const src = fs.readFileSync(path.join(JS_DIR, fname), 'utf8');
    const calls = extractStaticCommandCalls(src, fname);
    for (const call of calls) {
      totalCalls.push(call);
      if (call.cmd === '__save_prefs__') continue;
      if (!schemas.has(call.cmd) && !registered.has(call.cmd)) {
        unknownCmds.push(`${call.file}:${call.line} -> '${call.cmd}'`);
      }
    }
  }

  assert.ok(totalCalls.length >= 40, `expected >=40 static command calls, found ${totalCalls.length}`);
  assert.deepEqual(unknownCmds, [], `unregistered command names found: ${unknownCmds.join(', ')}`);
});

test('CI Gate 9: every static onApply/applyCommand/queuePlannedAction payload field & enum literal matches command_schema_gen.go', () => {
  const schemaSrc = fs.readFileSync(SCHEMA_GO_PATH, 'utf8');
  const schemas = parseGeneratedCommandSchemas(schemaSrc);
  collectCommandCatalogEnums();

  const jsFiles = walkJsFiles(JS_DIR);
  const unknownFields = [];
  const invalidEnums = [];

  for (const fname of jsFiles) {
    const src = fs.readFileSync(path.join(JS_DIR, fname), 'utf8');
    const calls = extractStaticCommandCalls(src, fname);
    for (const call of calls) {
      if (call.cmd === '__save_prefs__') continue;
      const fieldSpecs = schemas.get(call.cmd);
      if (!fieldSpecs || fieldSpecs.length === 0) continue;

      const byName = new Map(fieldSpecs.map((f) => [f.name, f]));
      for (const k of call.keys) {
        if (!byName.has(k)) {
          unknownFields.push(`${call.file}:${call.line} ${call.cmd} -> unknown field '${k}' (allowed: ${[...byName.keys()].join(', ')})`);
        }
      }
      for (const [k, val] of Object.entries(call.literalStringValues)) {
        const spec = byName.get(k);
        if (spec && spec.enumVals && spec.enumVals.length > 0 && val !== '') {
          if (!spec.enumVals.includes(val)) {
            invalidEnums.push(`${call.file}:${call.line} ${call.cmd}.${k}='${val}' not in [${spec.enumVals.join(', ')}]`);
          }
        }
      }
    }
  }

  assert.deepEqual(unknownFields, [], `CI Gate 9 unknown payload fields:\n${unknownFields.join('\n')}`);
  assert.deepEqual(invalidEnums, [], `CI Gate 9 invalid enum literals:\n${invalidEnums.join('\n')}`);
});

test('CI Gate 9 (PT-51 / PT-32 / PT-33): banned broken payloads never reappear in WebUI JS', () => {
  const readJS = (f) => fs.readFileSync(path.join(JS_DIR, f), 'utf8');
  const profileJS = readJsGroup(['render_profile.js', 'panels'], (f) => f.startsWith('profile_'));
  const powerJS = readJS('render_power.js');
  const centerJS = readJsGroup(['render_center.js', 'panels'], (f) => !f.startsWith('profile_'));

  // PT-51: update_routine_habits must use 0..100 integer scale (50/80/95), never 0.5/0.8/1.0
  assert.doesNotMatch(profileJS, /update_routine_habits'[\s\S]{0,120}\b(?:0\.5|0\.8|1\.0)\b/);

  // PT-51: render_power must never send invalid syndicate enums or literal 'latest'
  assert.doesNotMatch(powerJS, /archetype:\s*'smuggling'/);
  assert.doesNotMatch(powerJS, /archetype:\s*'cyber_fraud'/);
  assert.doesNotMatch(powerJS, /racket_id:\s*'protection'/);
  assert.doesNotMatch(powerJS, /conviction_id:\s*'latest'/);

  // PT-32: World Atlas must never pass raw country ISO3 to take_language_course or target_iso3 to take_vacation
  assert.doesNotMatch(centerJS, /take_language_course'[\s\S]{0,100}language_id:\s*(?:iso|sel\.iso3|'[A-Z]{3}')/);
  assert.doesNotMatch(centerJS, /take_vacation'[\s\S]{0,100}target_iso3:/);

  // Wave 3A/3B integration: never call non-existent modern:reproduction_action
  assert.doesNotMatch(centerJS, /'modern:reproduction_action'/);
});

test('command_payload_contract: all 8 previously failing desktop buttons send exact Go schema fields', () => {
  const schemaSrc = fs.readFileSync(SCHEMA_GO_PATH, 'utf8');
  const schemas = parseGeneratedCommandSchemas(schemaSrc);

  const readJS = (f) => fs.readFileSync(path.join(JS_DIR, f), 'utf8');
  const centerJS = readJsGroup(['render_center.js', 'panels'], (f) => !f.startsWith('profile_'));
  const actionsJS = readJsGroup(['actions.js', 'actions']);
  const capitalJS = readJS('render_capital.js');
  const moneyJS = readJS('render_money.js');
  const powerJS = readJS('render_power.js');
  const profileJS = readJsGroup(['render_profile.js', 'panels'], (f) => f.startsWith('profile_'));

  // 1. start_business -> sends seed_capital & valid sector_id (NEVER initial_capital / 'services')
  assert.ok(!centerJS.includes("sector_id: 'services'"), 'start_business must not use invalid sector_id "services"');
  assert.ok(!centerJS.includes('initial_capital:'), 'start_business must use seed_capital, not initial_capital');
  assert.match(actionsJS, /applyCommand\('start_business',\s*\{[\s\S]*seed_capital:/);

  // 2. set_business_levers + inject_business_capital
  assert.match(actionsJS, /applyCommand\('set_business_levers',\s*payload\)/);
  assert.match(actionsJS, /applyCommand\('inject_business_capital',\s*\{[\s\S]*business_id:/);

  // 3. manage_union -> sends explicit join boolean
  assert.match(centerJS, /onApply\('manage_union',\s*\{\s*join:/);

  // 4. toggle_property_rental -> sends property_id + is_primary
  assert.match(centerJS, /is_primary:\s*!isPrimary/);

  // 5. Remittances -> modern:cmd: prefix
  assert.ok(schemas.has('modern:cmd:send_remittance_one_off'));
  assert.ok(schemas.has('modern:cmd:set_remittance'));
  assert.ok(schemas.has('modern:cmd:sponsor_relative_visa'));
  assert.match(capitalJS, /'modern:cmd:send_remittance_one_off'/);
  assert.match(capitalJS, /'modern:cmd:set_remittance'/);
  assert.match(capitalJS, /'modern:cmd:sponsor_relative_visa'/);

  // 6. Markets Sell All -> modern:sell_all_assets
  assert.ok(schemas.has('modern:sell_all_assets'));
  assert.match(centerJS, /'modern:sell_all_assets'/);
  assert.ok(!centerJS.includes("onApply('sell_all_assets'"), 'must not call unprefixed sell_all_assets');

  // 7. Draw HELOC -> passes property_id
  assert.match(moneyJS, /'modern:cmd:draw_heloc',\s*\{\s*property_id:/);

  // 8. Harvest Tax Loss -> passes market_id
  assert.match(moneyJS, /'modern:cmd:harvest_tax_loss',\s*\{\s*market_id:/);

  // 9. Corporate Espionage -> passes market_id / target_firm_id
  assert.match(powerJS, /cmd === 'corporate_espionage'[\s\S]*market_id:\s*targetId[\s\S]*target_firm_id:\s*targetId/);

  // 10. take_language_course -> must NOT pass unknown field stop: true
  assert.ok(!profileJS.includes("take_language_course', { stop: true }"), 'take_language_course must not send unknown field stop: true');

  // 11. P0-6: 186 Countries row click updates state.worldSub = 'map'
  assert.match(centerJS, /state\.worldSub\s*=\s*'map'/);
});
