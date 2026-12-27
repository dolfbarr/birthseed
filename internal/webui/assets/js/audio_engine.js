// internal/webui/src/audio_engine.ts
var REGIONAL_SCALES = {
	east_asia: [
		0,
		2,
		4,
		7,
		9,
		12,
		14,
		16
	],
	europe: [
		0,
		2,
		4,
		5,
		7,
		9,
		11,
		12
	],
	mena: [
		0,
		1,
		4,
		5,
		7,
		8,
		11,
		12
	],
	americas: [
		0,
		2,
		4,
		5,
		7,
		9,
		10,
		12
	],
	africa: [
		0,
		2,
		4,
		7,
		9,
		10,
		12,
		14
	],
	default: [
		0,
		2,
		4,
		7,
		9,
		12,
		14,
		16
	]
};
var REGION_ISO_MAP = {
	JPN: 'east_asia',
	KOR: 'east_asia',
	CHN: 'east_asia',
	TWN: 'east_asia',
	SGP: 'east_asia',
	VNM: 'east_asia',
	SAU: 'mena',
	ARE: 'mena',
	EGY: 'mena',
	TUR: 'mena',
	MAR: 'mena',
	JOR: 'mena',
	ISR: 'mena',
	USA: 'americas',
	CAN: 'americas',
	BRA: 'americas',
	MEX: 'americas',
	ARG: 'americas',
	COL: 'americas',
	NGA: 'africa',
	ZAF: 'africa',
	KEN: 'africa',
	ETH: 'africa',
	GHA: 'africa'
};
/** @testExport */
export function scaleForCountry(iso3) {
	return REGIONAL_SCALES[REGION_ISO_MAP[String(iso3 || '').toUpperCase()] || 'europe'] || REGIONAL_SCALES.default;
}
/** @testExport */
export function lifeStageBaseFreq(ageYears, alive = true) {
	if (!alive) return 146.83;
	const age = Number(ageYears || 0);
	if (age < 18) return 261.63;
	if (age < 60) return 220;
	return 174.61;
}
var AudioEngine = class {
	_ctxFactory;
	_nowFn;
	ctx;
	masterGain;
	musicGain;
	sfxGain;
	enabled;
	muted;
	masterVolume;
	musicVolume;
	sfxVolume;
	gestureUnlocked;
	hidden;
	playSpeed;
	_lastTickSfxAt;
	_motifTimer;
	_motifStep;
	_droneOsc;
	_droneGain;
	_state;
	constructor(opts = {}) {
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
		this._state = {
			ageYears: 20,
			alive: true,
			stress: 20,
			iso3: 'USA'
		};
	}
	unlockFromGesture() {
		this.gestureUnlocked = true;
		if (!this.enabled || this.muted) return false;
		return this._ensureContext();
	}
	setConfig({ enabled, muted, masterVolume, musicVolume, sfxVolume, playSpeed } = {}) {
		if (typeof enabled === 'boolean') this.enabled = enabled;
		if (typeof muted === 'boolean') this.muted = muted;
		if (masterVolume !== void 0) this.masterVolume = clampPct(masterVolume, this.masterVolume);
		if (musicVolume !== void 0) this.musicVolume = clampPct(musicVolume, this.musicVolume);
		if (sfxVolume !== void 0) this.sfxVolume = clampPct(sfxVolume, this.sfxVolume);
		if (playSpeed !== void 0) this.playSpeed = Math.max(1, Number(playSpeed) || 1);
		if (this.enabled && !this.muted && this.gestureUnlocked) this._ensureContext();
		this._syncGains();
		if (!this.enabled || this.muted) this._stopAmbientLoop();
		else if (this.ctx) this._startAmbientLoop();
	}
	toggleMute() {
		this.setConfig({ muted: !this.muted });
		return this.muted;
	}
	setVisibilityHidden(isHidden) {
		this.hidden = Boolean(isHidden);
		this._syncGains();
		if (this.ctx && typeof this.ctx.suspend === 'function' && typeof this.ctx.resume === 'function') try {
			if (this.hidden) this.ctx.suspend();
			else if (this.enabled && !this.muted) this.ctx.resume();
		} catch {}
	}
	updateSimState({ ageYears, alive, stress, iso3 } = {}) {
		if (ageYears !== void 0) this._state.ageYears = Number(ageYears) || 0;
		if (alive !== void 0) this._state.alive = Boolean(alive);
		if (stress !== void 0) this._state.stress = Number(stress) || 0;
		if (iso3) this._state.iso3 = String(iso3);
		if (this._droneGain && this.ctx) {
			const tension = this._state.stress >= 75 ? .08 : .015;
			try {
				this._droneGain.gain.setTargetAtTime(tension, this.ctx.currentTime, .4);
			} catch {}
		}
	}
	shouldPlayTickSFX(speed = this.playSpeed) {
		if (!this.enabled || this.muted || this.hidden || !this.gestureUnlocked) return false;
		const now = this._nowFn();
		const minIntervalMs = speed >= 16 ? 480 : speed >= 8 ? 360 : speed >= 4 ? 260 : 90;
		if (now - this._lastTickSfxAt < minIntervalMs) return false;
		this._lastTickSfxAt = now;
		return true;
	}
	playSFX(kind, opts = {}) {
		if (kind === 'tick' && !this.shouldPlayTickSFX(opts.speed || this.playSpeed)) return false;
		if (!this.enabled || this.muted || this.hidden || !this.gestureUnlocked) return false;
		if (!this._ensureContext() || !this.ctx || !this.sfxGain) return false;
		try {
			const now = this.ctx.currentTime || 0;
			const osc = this.ctx.createOscillator();
			const env = this.ctx.createGain();
			const presets = {
				tick: {
					type: 'sine',
					f1: 520,
					f2: 440,
					dur: .045,
					gain: .16
				},
				modal: {
					type: 'triangle',
					f1: 392,
					f2: 493.88,
					dur: .07,
					gain: .14
				},
				income: {
					type: 'sine',
					f1: 587.33,
					f2: 880,
					dur: .16,
					gain: .2
				},
				milestone: {
					type: 'triangle',
					f1: 523.25,
					f2: 783.99,
					dur: .34,
					gain: .24
				},
				alert: {
					type: 'sine',
					f1: 311.13,
					f2: 277.18,
					dur: .22,
					gain: .2
				}
			};
			const p = kind in presets ? presets[kind] : presets.tick;
			osc.type = p.type;
			osc.frequency.setValueAtTime(p.f1, now);
			if (p.f2 !== p.f1) osc.frequency.exponentialRampToValueAtTime(p.f2, now + p.dur * .7);
			env.gain.setValueAtTime(1e-4, now);
			env.gain.exponentialRampToValueAtTime(p.gain, now + .01);
			env.gain.exponentialRampToValueAtTime(1e-4, now + p.dur);
			osc.connect(env);
			env.connect(this.sfxGain);
			osc.start(now);
			osc.stop(now + p.dur + .02);
			return true;
		} catch {
			return false;
		}
	}
	_ensureContext() {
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
	_syncGains() {
		if (!this.ctx || !this.masterGain) return;
		const active = this.enabled && !this.muted && !this.hidden;
		const m = active ? this.masterVolume / 100 : 0;
		const mus = active ? this.musicVolume / 100 * .35 : 0;
		const sfx = active ? this.sfxVolume / 100 * .55 : 0;
		try {
			const now = this.ctx.currentTime || 0;
			this.masterGain.gain.setTargetAtTime(m, now, .06);
			if (this.musicGain) this.musicGain.gain.setTargetAtTime(mus, now, .08);
			if (this.sfxGain) this.sfxGain.gain.setTargetAtTime(sfx, now, .05);
		} catch {}
	}
	_startAmbientLoop() {
		if (this._motifTimer || !this.ctx || typeof setInterval !== 'function') return;
		if (!this._droneOsc && this.musicGain) try {
			const osc = this.ctx.createOscillator();
			const filt = this.ctx.createBiquadFilter();
			const gain = this.ctx.createGain();
			osc.type = 'triangle';
			osc.frequency.value = lifeStageBaseFreq(this._state.ageYears, this._state.alive) * .5;
			filt.type = 'lowpass';
			filt.frequency.value = 340;
			gain.gain.value = .02;
			osc.connect(filt);
			filt.connect(gain);
			gain.connect(this.musicGain);
			osc.start();
			this._droneOsc = osc;
			this._droneGain = gain;
		} catch {}
		this._motifTimer = setInterval(() => this._playMarkovChime(), 3400);
	}
	_playMarkovChime() {
		if (!this.ctx || !this.musicGain || !this.enabled || this.muted || this.hidden) return;
		try {
			const scale = scaleForCountry(this._state.iso3);
			const base = lifeStageBaseFreq(this._state.ageYears, this._state.alive);
			this._motifStep = (this._motifStep + 3 + this._state.ageYears % 3) % scale.length;
			const semitones = scale[this._motifStep];
			const freq = base * Math.pow(2, semitones / 12);
			const now = this.ctx.currentTime || 0;
			const osc = this.ctx.createOscillator();
			const env = this.ctx.createGain();
			osc.type = this._state.ageYears >= 60 ? 'sine' : 'triangle';
			osc.frequency.setValueAtTime(freq, now);
			env.gain.setValueAtTime(1e-4, now);
			env.gain.exponentialRampToValueAtTime(.09, now + .18);
			env.gain.exponentialRampToValueAtTime(1e-4, now + 2.2);
			osc.connect(env);
			env.connect(this.musicGain);
			osc.start(now);
			osc.stop(now + 2.3);
		} catch {}
	}
	_stopAmbientLoop() {
		if (this._motifTimer) {
			clearInterval(this._motifTimer);
			this._motifTimer = null;
		}
	}
	close() {
		this._stopAmbientLoop();
		if (this._droneOsc) {
			try {
				this._droneOsc.stop();
			} catch {}
			this._droneOsc = null;
			this._droneGain = null;
		}
		if (this.ctx && typeof this.ctx.close === 'function') try {
			this.ctx.close();
		} catch {}
		this.ctx = null;
		this.masterGain = null;
		this.musicGain = null;
		this.sfxGain = null;
	}
};
function clampPct(v, fallback) {
	const n = Number(v);
	if (!Number.isFinite(n)) return fallback;
	return Math.max(0, Math.min(100, Math.round(n)));
}
function defaultAudioContextFactory() {
	if (typeof window === 'undefined') return null;
	const Ctor = window.AudioContext || window.webkitAudioContext;
	if (typeof Ctor !== 'function') return null;
	try {
		return new Ctor();
	} catch {
		return null;
	}
}
var audioEngine = new AudioEngine();
export { AudioEngine, audioEngine };
