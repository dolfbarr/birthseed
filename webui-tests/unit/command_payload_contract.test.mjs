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
  const re = /\b(?:onApply|applyCommand)\(\s*'([^']+)'\s*,\s*(\{[\s\S]{0,400}?\})/g;
  let m;
  while ((m = re.exec(jsSrc))) {
    const cmd = m[1];
    const rawObj = m[2];
    const lineNum = jsSrc.slice(0, m.index).split('\n').length;
    const keys = [];
    const keyRe = /(?:^|[{,\s])([a-zA-Z_][a-zA-Z0-9_]*)\s*:/g;
    let km;
    while ((km = keyRe.exec(rawObj))) {
      keys.push(km[1]);
    }
    // Also detect shorthand property names like `{ preset }` or `{ step, target_gender }`
    const cleaned = rawObj.slice(1, -1).replace(/['"][^'"]*['"]/g, '');
    for (const part of cleaned.split(',')) {
      const trimmed = part.trim();
      if (/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(trimmed) && !keys.includes(trimmed)) {
        keys.push(trimmed);
      }
    }
    calls.push({ cmd, keys, rawObj, file: fileName, line: lineNum });
  }
  return calls;
}

test('command_payload_contract: every static onApply/applyCommand target exists in Go sim registry', () => {
  const schemaSrc = fs.readFileSync(SCHEMA_GO_PATH, 'utf8');
  const schemas = parseGeneratedCommandSchemas(schemaSrc);
  const registered = collectRegisteredSimCommands();
  assert.ok(schemas.size > 150, `expected >150 schemas in command_schema_gen.go, got ${schemas.size}`);

  const jsFiles = fs.readdirSync(JS_DIR).filter((f) => f.endsWith('.js'));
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

test('command_payload_contract: all 8 previously failing desktop buttons send exact Go schema fields', () => {
  const schemaSrc = fs.readFileSync(SCHEMA_GO_PATH, 'utf8');
  const schemas = parseGeneratedCommandSchemas(schemaSrc);

  const readJS = (f) => fs.readFileSync(path.join(JS_DIR, f), 'utf8');
  const centerJS = readJS('render_center.js');
  const actionsJS = readJS('actions.js');
  const capitalJS = readJS('render_capital.js');
  const moneyJS = readJS('render_money.js');
  const powerJS = readJS('render_power.js');
  const profileJS = readJS('render_profile.js');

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
