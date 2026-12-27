import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const assetsDir = path.resolve(__dirname, '../../internal/webui/assets');

test('v2.17.0 render_center.js exposes StudyMode selector and G1-G4 education/military commands', () => {
  const panelsDir = path.join(assetsDir, 'js/panels');
  const js = [
    fs.readFileSync(path.join(assetsDir, 'js/render_center.js'), 'utf8'),
    ...(fs.existsSync(panelsDir) ? fs.readdirSync(panelsDir).filter((f) => f.endsWith('.js')).map((f) => fs.readFileSync(path.join(panelsDir, f), 'utf8')) : []),
  ].join('\n');
  for (const token of [
    'edu-study-mode-select',
    'part_time_evening',
    'open_university',
    'enter_exam_retake_year',
    'apply_semester_exchange',
    'start_gap_year',
    'take_civil_service_exam',
    'apply_military_academy',
    'h-index:',
    'military_service_months',
  ]) {
    assert.ok(js.includes(token), `expected v2.17.0 token ${token} in render_center.js`);
  }
});
