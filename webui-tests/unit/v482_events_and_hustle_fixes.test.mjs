import test from 'node:test';
import assert from 'node:assert/strict';

import { state } from '../../internal/webui/assets/js/state.js';
import {
  buildAvailabilityMap,
  CANONICAL_SIDE_HUSTLES,
} from '../../internal/webui/assets/js/panels/center_shared.js';
import {
  renderLifeCareerSection,
  renderLifeEducationSection,
} from '../../internal/webui/assets/js/panels/life_career_edu.js';
import { renderPeopleGroup } from '../../internal/webui/assets/js/panels/people_group.js';

function makeHostEl() {
  return {
    innerHTML: '',
    querySelector: () => null,
    querySelectorAll: () => [],
  };
}

test('v4.8.2: buildAvailabilityMap indexes distinct action IDs without secondary_track clobbering night_school', () => {
  const prevHub = state.actionsHubData;
  const prevCmds = state.commands;
  try {
    state.actionsHubData = {
      items: [
        { id: 'education:night_school', cmd_type: 'enroll_education', available: true, status: 'available' },
        { id: 'education:secondary_track', cmd_type: 'enroll_education', available: false, status: 'age_locked' },
      ],
    };
    state.commands = [];
    const map = buildAvailabilityMap();
    assert.equal(map.get('education:night_school')?.available, true);
    assert.equal(map.get('education:secondary_track')?.available, false);
    assert.equal(map.get('enroll_education')?.available, true);
  } finally {
    state.actionsHubData = prevHub;
    state.commands = prevCmds;
  }
});

test('v4.8.2: Career panel reads active_side_hustle, gates Job Search at 18+, and keeps Side Hustle open at 14-17', () => {
  const prevLang = state.lang;
  const prevHub = state.actionsHubData;
  try {
    state.lang = 'en';
    state.actionsHubData = { items: [] };

    const el17 = makeHostEl();
    renderLifeCareerSection({
      el: el17,
      ru: false,
      ov: { age_years: 17 },
      age: 17,
      data: {
        meta: {
          active_side_hustle: 'gig_delivery',
          career_name: 'None',
          education: 75,
          credit_score: 680,
        },
        items: [],
      },
      items: [],
      views: {},
      onApply: null,
    });
    assert.match(el17.innerHTML, /Gig Delivery/);
    assert.match(el17.innerHTML, /Manage Hustle/);
    assert.match(el17.innerHTML, /btn-open-hustle-modal/);
    assert.doesNotMatch(el17.innerHTML, /btn-toggle-job-search/);
    assert.doesNotMatch(el17.innerHTML, /btn-empty-start-search/);

    const el20 = makeHostEl();
    renderLifeCareerSection({
      el: el20,
      ru: false,
      ov: { age_years: 20 },
      age: 20,
      data: { meta: { side_hustle: 'academic_tutoring' }, items: [] },
      items: [],
      views: {},
      onApply: null,
    });
    assert.match(el20.innerHTML, /Academic Tutoring/);
    assert.match(el20.innerHTML, /btn-toggle-job-search/);
  } finally {
    state.lang = prevLang;
    state.actionsHubData = prevHub;
  }
});

test('v4.8.2: Education panel hides school-options-bar when enrolled in university or age >= 18', () => {
  const prevLang = state.lang;
  const prevHub = state.actionsHubData;
  try {
    state.lang = 'en';
    state.actionsHubData = { items: [] };

    const elUni17 = makeHostEl();
    renderLifeEducationSection({
      el: elUni17,
      ru: false,
      ov: { age_years: 17 },
      age: 17,
      vis: { show_university: true },
      data: {
        meta: {
          enrolled_degrees: [{ tier: 'bachelors', tier_label: 'Bachelor', months_left: 48 }],
          earned_degrees: [],
        },
        items: [],
      },
      items: [],
      views: {},
      onApply: null,
      extraHandlers: {},
    });
    assert.doesNotMatch(elUni17.innerHTML, /school-options-bar/);

    const elAdult18 = makeHostEl();
    renderLifeEducationSection({
      el: elAdult18,
      ru: false,
      ov: { age_years: 18 },
      age: 18,
      vis: { show_university: true },
      data: { meta: { enrolled_degrees: [], earned_degrees: [] }, items: [] },
      items: [],
      views: {},
      onApply: null,
      extraHandlers: {},
    });
    assert.doesNotMatch(elAdult18.innerHTML, /school-options-bar/);

    const elSchool16 = makeHostEl();
    renderLifeEducationSection({
      el: elSchool16,
      ru: false,
      ov: { age_years: 16 },
      age: 16,
      vis: { show_university: true },
      data: { meta: { enrolled_degrees: [], earned_degrees: [] }, items: [] },
      items: [],
      views: {},
      onApply: null,
      extraHandlers: {},
    });
    assert.match(elSchool16.innerHTML, /school-options-bar/);
  } finally {
    state.lang = prevLang;
    state.actionsHubData = prevHub;
  }
});

test('v4.8.2: CANONICAL_SIDE_HUSTLES bw_cost matches Go sideHustleCatalog', () => {
  const byId = Object.fromEntries(CANONICAL_SIDE_HUSTLES.map((h) => [h.id, h.bw_cost]));
  assert.equal(byId.teen_part_time, 14);
  assert.equal(byId.academic_tutoring, 12);
  assert.equal(byId.freelance_consulting, 14);
  assert.equal(byId.digital_microshop, 14);
  assert.equal(byId.gig_delivery, 14);
  assert.equal(byId.indie_app_sideproject, 14);
});

test('v4.8.2: Career & Legacy Retirement panels expose Retire CTA for Early FIRE / 55+, disabled tooltip under 55, and Retired pill', () => {
  const prevLang = state.lang;
  const prevHub = state.actionsHubData;
  const prevBundle = state.bundle;
  const prevLegacySub = state.legacySub;
  const prevDoc = globalThis.document;
  try {
    state.lang = 'ru';
    state.actionsHubData = { items: [] };
    state.bundle = { overview: { age_years: 38 } };
    state.legacySub = 'retirement';

    // Career panel shows Retire for <55 Early FIRE and hides it when already retired.
    const elFire = makeHostEl();
    renderLifeCareerSection({
      el: elFire,
      ru: true,
      ov: { age_years: 38 },
      age: 38,
      data: { meta: { can_retire: true, can_early_fire: true, retired: false }, items: [] },
      items: [],
      views: {},
      onApply: null,
    });
    assert.match(elFire.innerHTML, /data-career-act="retire"/);

    const elAlreadyRetired = makeHostEl();
    renderLifeCareerSection({
      el: elAlreadyRetired,
      ru: true,
      ov: { age_years: 65 },
      age: 65,
      data: { meta: { can_retire: false, retired: true }, items: [] },
      items: [],
      views: {},
      onApply: null,
    });
    assert.doesNotMatch(elAlreadyRetired.innerHTML, /data-career-act="retire"/);

    // Legacy -> Retirement tab: disabled with reason when ineligible, enabled on FIRE, pill when retired.
    const hostEl = makeHostEl();
    globalThis.document = {
      documentElement: { lang: 'ru' },
      getElementById: (id) => (id === 'people-content' ? hostEl : null),
      querySelectorAll: () => [],
    };
    renderPeopleGroup('legacy', [], { legacy_retirement: { meta: { retired: false, can_retire: false, can_early_fire: false, retire_error_text: 'Нужен возраст 55+ или FIRE' }, items: [] } }, null);
    assert.match(hostEl.innerHTML, /id="btn-retire-legacy"/);
    assert.match(hostEl.innerHTML, /type="button" disabled /);
    assert.match(hostEl.innerHTML, /Нужен возраст 55\+ или FIRE/);

    renderPeopleGroup('legacy', [], { legacy_retirement: { meta: { retired: false, can_retire: true, can_early_fire: true }, items: [] } }, null);
    assert.match(hostEl.innerHTML, /id="btn-retire-legacy"/);
    assert.doesNotMatch(hostEl.innerHTML, /id="btn-retire-legacy"[^>]*type="button" disabled/);

    renderPeopleGroup('legacy', [], { legacy_retirement: { meta: { retired: true, can_retire: false }, items: [] } }, null);
    assert.doesNotMatch(hostEl.innerHTML, /id="btn-retire-legacy"/);
    assert.match(hostEl.innerHTML, /На пенсии/);
  } finally {
    state.lang = prevLang;
    state.actionsHubData = prevHub;
    state.bundle = prevBundle;
    state.legacySub = prevLegacySub;
    globalThis.document = prevDoc;
  }
});
