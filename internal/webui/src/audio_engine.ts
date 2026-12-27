/* Zero-Download Procedural WebAudio Soundscape Engine (v2.14.0 M1)
 * Pure WebAudio synthesis: zero external audio assets, zero outbound network calls,
 * strictly user-gesture-gated AudioContext, rate-throttled micro-SFX at 4x-16x,
 * automatic visibilityState ducking, and graceful silent no-op in headless/Node environments.
 */

import type {
  AudioConfigUpdate,
  AudioEngineOptions,
  AudioSFXKind,
  AudioSFXOptions,
  AudioSimState,
} from './types/app.js';

type ScaleRegion = 'east_asia' | 'europe' | 'mena' | 'americas' | 'africa' | 'default';

interface InternalAudioState {
  ageYears: number;
  alive: boolean;
  stress: number;
  iso3: string;
}

interface SFXPreset {
  type: OscillatorType;
  f1: number;
  f2: number;
  dur: number;
  gain: number;
}

const REGIONAL_SCALES: Record<ScaleRegion, readonly number[]> = {
  east_asia: [0, 2, 4, 7, 9, 12, 14, 16],       // Pentatonic
  europe: [0, 2, 4, 5, 7, 9, 11, 12],           // Ionian / Dorian
  mena: [0, 1, 4, 5, 7, 8, 11, 12],             // Hijaz
  americas: [0, 2, 4, 5, 7, 9, 10, 12],         // Mixolydian
  africa: [0, 2, 4, 7, 9, 10, 12, 14],          // Major pentatonic / Mixolydian
  default: [0, 2, 4, 7, 9, 12, 14, 16],
};

const REGION_ISO_MAP: Record<string, ScaleRegion> = {
  JPN: 'east_asia', KOR: 'east_asia', CHN: 'east_asia', TWN: 'east_asia', SGP: 'east_asia', VNM: 'east_asia',
  SAU: 'mena', ARE: 'mena', EGY: 'mena', TUR: 'mena', MAR: 'mena', JOR: 'mena', ISR: 'mena',
  USA: 'americas', CAN: 'americas', BRA: 'americas', MEX: 'americas', ARG: 'americas', COL: 'americas',
  NGA: 'africa', ZAF: 'africa', KEN: 'africa', ETH: 'africa', GHA: 'africa',
};

/** @testExport */
export function scaleForCountry(iso3: string | null | undefined): readonly number[] {
  const region: ScaleRegion = REGION_ISO_MAP[String(iso3 || '').toUpperCase()] || 'europe';
  return REGIONAL_SCALES[region] || REGIONAL_SCALES.default;
}

/** @testExport */
export function lifeStageBaseFreq(ageYears: number | string | null | undefined, alive = true): number {
  if (!alive) return 146.83; // D3 solemn cadence
  const age = Number(ageYears || 0);
  if (age < 18) return 261.63; // C4 bright open
  if (age < 60) return 220.0;  // A3 warm ambient bed
  return 174.61;               // F3 reflective warm low-pass
}

export class AudioEngine {
  _ctxFactory: () => AudioContext | null;
  _nowFn: () => number;
  ctx: AudioContext | null;
  masterGain: GainNode | null;
  musicGain: GainNode | null;
  sfxGain: GainNode | null;
  enabled: boolean;
  muted: boolean;
  masterVolume: number;
  musicVolume: number;
  sfxVolume: number;
  gestureUnlocked: boolean;
  hidden: boolean;
  playSpeed: number;
  _lastTickSfxAt: number;
  _motifTimer: ReturnType<typeof setInterval> | null;
  _motifStep: number;
  _droneOsc: OscillatorNode | null;
  _droneGain: GainNode | null;
  _state: InternalAudioState;

  constructor(opts: AudioEngineOptions = {}) {
    this._ctxFactory = opts.createAudioContext || defaultAudioContextFactory;
    this._nowFn = opts.now || (() => Date.now());
    this.ctx = null;
    this.masterGain = null;
    this.musicGain = null;
    this.sfxGain = null;
    this.enabled = Boolean(opts.enabled);
    this.muted = false;
    this.masterVolume = clampPct(opts.masterVolume, 80);
    this.musicVolume = clampPct(opts.musicVolume, 55);
    this.sfxVolume = clampPct(opts.sfxVolume, 65);
    this.gestureUnlocked = false;
    this.hidden = false;
    this.playSpeed = 1;
    this._lastTickSfxAt = 0;
    this._motifTimer = null;
    this._motifStep = 0;
    this._droneOsc = null;
    this._droneGain = null;
    this._state = { ageYears: 20, alive: true, stress: 20, iso3: 'USA' };
  }

  unlockFromGesture(): boolean {
    this.gestureUnlocked = true;
    if (!this.enabled || this.muted) return false;
    return this._ensureContext();
  }

  setConfig({ enabled, muted, masterVolume, musicVolume, sfxVolume, playSpeed }: AudioConfigUpdate = {}): void {
    if (typeof enabled === 'boolean') this.enabled = enabled;
    if (typeof muted === 'boolean') this.muted = muted;
    if (masterVolume !== undefined) this.masterVolume = clampPct(masterVolume, this.masterVolume);
    if (musicVolume !== undefined) this.musicVolume = clampPct(musicVolume, this.musicVolume);
    if (sfxVolume !== undefined) this.sfxVolume = clampPct(sfxVolume, this.sfxVolume);
    if (playSpeed !== undefined) this.playSpeed = Math.max(1, Number(playSpeed) || 1);

    if (this.enabled && !this.muted && this.gestureUnlocked) {
      this._ensureContext();
    }
    this._syncGains();
    if (!this.enabled || this.muted) {
      this._stopAmbientLoop();
    } else if (this.ctx) {
      this._startAmbientLoop();
    }
  }

  toggleMute(): boolean {
    this.setConfig({ muted: !this.muted });
    return this.muted;
  }

  setVisibilityHidden(isHidden: boolean): void {
    this.hidden = Boolean(isHidden);
    this._syncGains();
    if (this.ctx && typeof this.ctx.suspend === 'function' && typeof this.ctx.resume === 'function') {
      try {
        if (this.hidden) void this.ctx.suspend();
        else if (this.enabled && !this.muted) void this.ctx.resume();
      } catch { /* ignore headless stubs */ }
    }
  }

  updateSimState({ ageYears, alive, stress, iso3 }: AudioSimState = {}): void {
    if (ageYears !== undefined) this._state.ageYears = Number(ageYears) || 0;
    if (alive !== undefined) this._state.alive = Boolean(alive);
    if (stress !== undefined) this._state.stress = Number(stress) || 0;
    if (iso3) this._state.iso3 = String(iso3);
    if (this._droneGain && this.ctx) {
      const tension = this._state.stress >= 75 ? 0.08 : 0.015;
      try { this._droneGain.gain.setTargetAtTime(tension, this.ctx.currentTime, 0.4); } catch { /* ignore */ }
    }
  }

  shouldPlayTickSFX(speed: number = this.playSpeed): boolean {
    if (!this.enabled || this.muted || this.hidden || !this.gestureUnlocked) return false;
    const now = this._nowFn();
    const minIntervalMs = speed >= 16 ? 480 : speed >= 8 ? 360 : speed >= 4 ? 260 : 90;
    if (now - this._lastTickSfxAt < minIntervalMs) return false;
    this._lastTickSfxAt = now;
    return true;
  }

  playSFX(kind: AudioSFXKind | string, opts: AudioSFXOptions = {}): boolean {
    if (kind === 'tick' && !this.shouldPlayTickSFX(opts.speed || this.playSpeed)) return false;
    if (!this.enabled || this.muted || this.hidden || !this.gestureUnlocked) return false;
    if (!this._ensureContext() || !this.ctx || !this.sfxGain) return false;
    try {
      const now = this.ctx.currentTime || 0;
      const osc = this.ctx.createOscillator();
      const env = this.ctx.createGain();
      const presets: Record<AudioSFXKind, SFXPreset> = {
        tick: { type: 'sine', f1: 520, f2: 440, dur: 0.045, gain: 0.16 },
        modal: { type: 'triangle', f1: 392, f2: 493.88, dur: 0.07, gain: 0.14 },
        income: { type: 'sine', f1: 587.33, f2: 880, dur: 0.16, gain: 0.20 },
        milestone: { type: 'triangle', f1: 523.25, f2: 783.99, dur: 0.34, gain: 0.24 },
        alert: { type: 'sine', f1: 311.13, f2: 277.18, dur: 0.22, gain: 0.20 },
      };
      const p = (kind in presets ? presets[kind as AudioSFXKind] : presets.tick);
      osc.type = p.type;
      osc.frequency.setValueAtTime(p.f1, now);
      if (p.f2 !== p.f1) osc.frequency.exponentialRampToValueAtTime(p.f2, now + p.dur * 0.7);
      env.gain.setValueAtTime(0.0001, now);
      env.gain.exponentialRampToValueAtTime(p.gain, now + 0.01);
      env.gain.exponentialRampToValueAtTime(0.0001, now + p.dur);
      osc.connect(env);
      env.connect(this.sfxGain);
      osc.start(now);
      osc.stop(now + p.dur + 0.02);
      return true;
    } catch {
      return false;
    }
  }

  _ensureContext(): boolean {
    if (this.ctx) return true;
    const ctx = this._ctxFactory();
    if (!ctx) return false;
    try {
      this.ctx = ctx;
      this.masterGain = ctx.createGain();
      this.musicGain = ctx.createGain();
      this.sfxGain = ctx.createGain();
      this.musicGain.connect(this.masterGain);
      this.sfxGain.connect(this.masterGain);
      this.masterGain.connect(ctx.destination);
      this._syncGains();
      this._startAmbientLoop();
      return true;
    } catch {
      this.ctx = null;
      return false;
    }
  }

  _syncGains(): void {
    if (!this.ctx || !this.masterGain) return;
    const active = this.enabled && !this.muted && !this.hidden;
    const m = active ? (this.masterVolume / 100) : 0;
    const mus = active ? (this.musicVolume / 100) * 0.35 : 0;
    const sfx = active ? (this.sfxVolume / 100) * 0.55 : 0;
    try {
      const now = this.ctx.currentTime || 0;
      this.masterGain.gain.setTargetAtTime(m, now, 0.06);
      if (this.musicGain) this.musicGain.gain.setTargetAtTime(mus, now, 0.08);
      if (this.sfxGain) this.sfxGain.gain.setTargetAtTime(sfx, now, 0.05);
    } catch { /* ignore */ }
  }

  _startAmbientLoop(): void {
    if (this._motifTimer || !this.ctx || typeof setInterval !== 'function') return;
    // Soft low-pass ambient drone
    if (!this._droneOsc && this.musicGain) {
      try {
        const osc = this.ctx.createOscillator();
        const filt = this.ctx.createBiquadFilter();
        const gain = this.ctx.createGain();
        osc.type = 'triangle';
        osc.frequency.value = lifeStageBaseFreq(this._state.ageYears, this._state.alive) * 0.5;
        filt.type = 'lowpass';
        filt.frequency.value = 340;
        gain.gain.value = 0.02;
        osc.connect(filt);
        filt.connect(gain);
        gain.connect(this.musicGain);
        osc.start();
        this._droneOsc = osc;
        this._droneGain = gain;
      } catch { /* ignore */ }
    }
    this._motifTimer = setInterval(() => this._playMarkovChime(), 3400);
  }

  _playMarkovChime(): void {
    if (!this.ctx || !this.musicGain || !this.enabled || this.muted || this.hidden) return;
    try {
      const scale = scaleForCountry(this._state.iso3);
      const base = lifeStageBaseFreq(this._state.ageYears, this._state.alive);
      this._motifStep = (this._motifStep + 3 + (this._state.ageYears % 3)) % scale.length;
      const semitones = scale[this._motifStep];
      const freq = base * Math.pow(2, semitones / 12);
      const now = this.ctx.currentTime || 0;
      const osc = this.ctx.createOscillator();
      const env = this.ctx.createGain();
      osc.type = this._state.ageYears >= 60 ? 'sine' : 'triangle';
      osc.frequency.setValueAtTime(freq, now);
      env.gain.setValueAtTime(0.0001, now);
      env.gain.exponentialRampToValueAtTime(0.09, now + 0.18);
      env.gain.exponentialRampToValueAtTime(0.0001, now + 2.2);
      osc.connect(env);
      env.connect(this.musicGain);
      osc.start(now);
      osc.stop(now + 2.3);
    } catch { /* ignore */ }
  }

  _stopAmbientLoop(): void {
    if (this._motifTimer) {
      clearInterval(this._motifTimer);
      this._motifTimer = null;
    }
  }

  close(): void {
    this._stopAmbientLoop();
    if (this._droneOsc) {
      try { this._droneOsc.stop(); } catch { /* ignore */ }
      this._droneOsc = null;
      this._droneGain = null;
    }
    if (this.ctx && typeof this.ctx.close === 'function') {
      try { void this.ctx.close(); } catch { /* ignore */ }
    }
    this.ctx = null;
    this.masterGain = null;
    this.musicGain = null;
    this.sfxGain = null;
  }
}

function clampPct(v: number | undefined, fallback: number): number {
  const n = Number(v);
  if (!Number.isFinite(n)) return fallback;
  return Math.max(0, Math.min(100, Math.round(n)));
}

function defaultAudioContextFactory(): AudioContext | null {
  if (typeof window === 'undefined') return null;
  const Ctor = window.AudioContext || window.webkitAudioContext;
  if (typeof Ctor !== 'function') return null;
  try { return new Ctor(); } catch { return null; }
}

export const audioEngine: AudioEngine = new AudioEngine();
