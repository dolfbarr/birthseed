import test from 'node:test';
import assert from 'node:assert/strict';

import { AudioEngine, scaleForCountry, lifeStageBaseFreq } from '../../internal/webui/assets/js/audio_engine.js';
import { TUTORIAL_STEPS, TutorialController, evaluateCoachingTip } from '../../internal/webui/assets/js/tutorial.js';
import { deflateAmountToReal2026, formatNominalMoney, playSpeedDelayMs } from '../../internal/webui/assets/js/format.js';

function createStubAudioContext() {
  let closed = false;
  let suspended = false;
  const makeGain = () => ({
    gain: { value: 1, setValueAtTime() {}, setTargetAtTime() {}, exponentialRampToValueAtTime() {} },
    connect() {},
  });
  return {
    currentTime: 0,
    destination: {},
    createGain: makeGain,
    createBiquadFilter: () => ({ type: 'lowpass', frequency: { value: 340 }, connect() {} }),
    createOscillator: () => ({
      type: 'sine',
      frequency: { value: 440, setValueAtTime() {}, exponentialRampToValueAtTime() {} },
      connect() {},
      start() {},
      stop() {},
    }),
    suspend() { suspended = true; },
    resume() { suspended = false; },
    close() { closed = true; },
    _meta: () => ({ closed, suspended }),
  };
}

test('AudioEngine enforces user-gesture autoplay gate, 4x-16x SFX throttling, visibility ducking & silent no-op', () => {
  let ctxCreated = 0;
  let now = 1000;
  const eng = new AudioEngine({
    enabled: true,
    now: () => now,
    createAudioContext: () => { ctxCreated++; return createStubAudioContext(); },
  });

  // Must NOT create AudioContext before first user gesture.
  assert.equal(ctxCreated, 0);
  assert.equal(eng.playSFX('tick'), false);
  assert.equal(ctxCreated, 0);

  // Unlock after gesture creates context cleanly.
  assert.equal(eng.unlockFromGesture(), true);
  assert.equal(ctxCreated, 1);

  // Rate throttling at 16x speed (480ms min interval).
  eng.setConfig({ playSpeed: 16 });
  assert.equal(eng.playSFX('tick'), true);
  now += 120;
  assert.equal(eng.playSFX('tick'), false);
  now += 400;
  assert.equal(eng.playSFX('tick'), true);

  // Visibility hidden ducks/pauses SFX and suspends AudioContext.
  eng.setVisibilityHidden(true);
  assert.equal(eng.ctx._meta().suspended, true);
  now += 1000;
  assert.equal(eng.playSFX('milestone'), false);
  eng.setVisibilityHidden(false);
  assert.equal(eng.ctx._meta().suspended, false);

  // Mute toggle & clean close.
  assert.equal(eng.toggleMute(), true);
  assert.equal(eng.playSFX('income'), false);
  eng.close();
  assert.equal(eng.ctx, null);

  // Graceful silent no-op when AudioContext is unavailable (Node/headless).
  const silent = new AudioEngine({ enabled: true, createAudioContext: () => null });
  assert.equal(silent.unlockFromGesture(), false);
  assert.equal(silent.playSFX('tick'), false);

  // Regional scales & life-stage frequencies.
  assert.ok(scaleForCountry('JPN').length >= 6);
  assert.ok(lifeStageBaseFreq(10, true) > lifeStageBaseFreq(70, true));
  assert.ok(lifeStageBaseFreq(70, true) > lifeStageBaseFreq(70, false));
});

test('TutorialController 8-step lifecycle, EN/RU parity & just-in-time coaching tips', () => {
  assert.equal(TUTORIAL_STEPS.length, 8);
  for (const s of TUTORIAL_STEPS) {
    assert.ok(s.id && s.selector && s.title_en && s.title_ru && s.body_en && s.body_ru);
  }
  let completed = false;
  const ctrl = new TutorialController({ onComplete: (v) => { completed = v; } });
  ctrl.start(0);
  assert.equal(ctrl.active, true);
  assert.equal(ctrl.stepIdx, 0);
  ctrl.next();
  assert.equal(ctrl.stepIdx, 1);
  ctrl.prev();
  assert.equal(ctrl.stepIdx, 0);
  ctrl.skip();
  assert.equal(ctrl.active, false);
  assert.equal(completed, true);

  const dismissed = new Set();
  const tip1 = evaluateCoachingTip({ overview: { bandwidth_used: 120, bandwidth_total: 100, age_years: 22 } }, dismissed, 'en');
  assert.equal(tip1.id, 'tip_bw_overload');
  dismissed.add(tip1.id);
  const tip2 = evaluateCoachingTip({ overview: { bandwidth_used: 120, bandwidth_total: 100, age_years: 22 } }, dismissed, 'ru');
  assert.equal(tip2.id, 'tip_job_search');
});

test('Real 2026 price deflator, nominal formatter & unified 1x-16x play speed delays', () => {
  assert.equal(deflateAmountToReal2026(200000, 2.0), 100000);
  assert.equal(deflateAmountToReal2026(150000, 1.0), 150000);
  assert.equal(deflateAmountToReal2026(100000, 0), 100000);
  assert.equal(formatNominalMoney({ formatted: '$2,500', display: { formatted: '$1,250' } }), '$2,500');
  assert.deepEqual([1, 2, 4, 8, 16].map(playSpeedDelayMs), [650, 325, 160, 80, 40]);
});
