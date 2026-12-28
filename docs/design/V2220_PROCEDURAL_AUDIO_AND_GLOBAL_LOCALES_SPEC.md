# Birthseed `UP-02` & `v5.8.0`–`v5.8.1` Specification: Zero-Download Procedural WebAudio Soundscape & Staged Global Localization Expansion

**Status:** Approved Active Roadmap Specification (re-targeted per [`ROADMAP.md`](../architecture/ROADMAP.md): **§1 Procedural WebAudio is standalone `UP-02` (`v5.x`)**, while **§2 Staged Global Localization runs in `v5.8.0` (8 Tier-1 LTR locales) + `v5.8.1` (7 Tier-2 CJK/Slavic locales)** once all EN/RU content, Schema v4 data & `v5.7.0` Almanac waves are frozen)  
**Target Releases:** `UP-02` (`v5.x` Standalone — Audio) & `v5.8.0`–`v5.8.1` (`8 + 7` Staged Global Locales)  
**Predecessor:** [`V2270_ALMANAC_OPEN_DATA_ENCYCLOPEDIA_SPEC.md`](./V2270_ALMANAC_OPEN_DATA_ENCYCLOPEDIA_SPEC.md) (for `v5.8.0`–`v5.8.1`)  
**Architectural Constraints:** Zero external audio assets (`0` MP3/OGG downloads, `0` third-party licensing risk), 100% offline WebAudio synthesis authored in strict TypeScript (`internal/webui/src/audio_engine.ts` per `ADR-0006`) for WebUI/Electron/WASM, zero TUI audio breakage, `<= 512 KiB` per tracked locale file (requiring `en.yaml`/`ru.yaml` domain sharding as a `v5.8.0` prerequisite), uniform `>= 90.0%` Go & `>= 90%` WebUI/Electron coverage, and automated 5-gate CI localization verification across all shipped languages.

---

## 1. Zero-Download Procedural WebAudio Soundscape (`UP-02` / `M1`)

Implements a purely procedural, state-reactive WebAudio API engine in `internal/webui/src/audio_engine.ts` (compiled via Vite 8 to `internal/webui/assets/js/audio_engine.js`) with zero binary assets and zero outbound requests:
- **Generative Ambient Music Engine**:
  - Soft multi-oscillator filtered sine/triangle synth pads, gentle pentatonic/modal Markov chime/electric-piano motifs, and subtle filtered pink-noise room/rain ambience.
  - **Dynamic Simulation Reactivity**:
    - *Life Stage*: Bright open pentatonic (`0–17`) -> warm Rhodes/ambient chord bed (`18–59`) -> reflective warm low-pass strings/pad (`60+`) -> solemn resonant cadence on Death/Epilogue.
    - *Stress & Crisis Tension*: Calm consonance (`Stress < 50`) -> subtle low-pass tension drone (`Stress >= 75`, war, disaster, acute medical crisis) -> gentle harmonic chime on milestones (graduation, wedding, birth, breakthrough).
    - *Regional Modal Palette*: Subtle optional scale-palette shading matched to residence macro-region (pentatonic East Asia, Ionian/Dorian Europe, Hijaz/Phrygian MENA, major/Mixolydian Americas/Africa).
- **Procedural Micro-SFX (Independently Toggleable)**:
  - Soft tick pulse (automatically rate-throttled/debounced at `4x / 8x / 16x` speeds so fast-forward never buzzes), subtle modal open/close click, dividend/income chime, milestone fanfare, and soft alert tone.
- **UX, Autoplay & Accessibility Compliance**:
  - Initializes `AudioContext` strictly after the first user gesture (zero Chromium/Electron autoplay console warnings).
  - Independent **Master / Ambient Music / UI SFX** volume sliders in WebUI/Electron Settings + 1-click Topbar Mute button (`[M]` hotkey), persisted in `config.yaml` (`audio_enabled`, `music_volume`, `sfx_volume`).
  - Automatic gain ducking/pause on `document.visibilityState === "hidden"` and clean `AudioContext.close()` teardown; silent graceful no-op in headless Playwright and TUI.

---

## 2. Staged Global Localization Expansion (`v5.8.0` + `v5.8.1` — CI-Verified Community/Beta Locales, `M2`)

**Prerequisite (`<= 512 KiB` Budget):** Shard oversized `packs/modern-2026/locale/{en,ru}.yaml` files by domain (`locale/<lang>/<domain>.yaml`) before adding new languages so every tracked YAML file stays strictly `<= 512 KiB` (`scripts/check_tracked_file_sizes.py`).

Extends Birthseed's officially verified `en` + `ru` baseline in two staged releases designed to maintain production layout and placeholder safety:

### 2.1 Shipped Language Tiers (`8 + 7` Staged Locales)
- **Official Tier (`Verified`)**: `en` (English), `ru` (Russian — full 6-case `rumorph`).
- **Tier 1 (`v5.8.0`) — 8 LTR Latin (`Community/Beta`, highest CI safety)**:
  - `es` (Spanish), `pt-BR` (Brazilian Portuguese), `de` (German), `fr` (French), `id` (Indonesian — zero gender/plural/case), `it` (Italian), `tr` (Turkish — nominative-safe interpolation), `vi` (Vietnamese).
- **Tier 2 (`v5.8.1`) — 7 CJK & Nominative-Safe Slavic (`Community/Beta`, high Steam ROI)**:
  - `zh-CN` (Simplified Chinese), `zh-TW` (Traditional Chinese), `ja` (Japanese), `ko` (Korean — accompanied by a deterministic ~15-LOC Hangul final-consonant *batchim* particle helper in `internal/i18n/` for `은/는`, `이/가`, `을/를`, `과/와`).
  - Slavic nominative-safe packs: `uk` (Ukrainian), `pl` (Polish), `cs` (Czech) reusing CLDR 3-form Slavic pluralization and nominative-safe phrasing (`PT-011` discipline) without requiring bespoke per-language `rumorph` engines.
- **Explicitly Deferred to Post-`v5.8.1` WebUI-Only Pass**: `ar` (Arabic), `fa` (Persian) — require full WebUI `dir="rtl"` mirroring and break monospace TUI BiDi rendering; `th` (Thai) — requires ICU word-boundary segmentation; `hi` (Hindi) — Devanagari combining marks break monospace terminal cell widths.

### 2.2 Automated 5-Gate Localization CI Contract
Every shipped locale pack MUST pass all 5 automated checks in `make check` / `verify.yml`:
1. **100% Key & Parameter Parity (`packs/packcheck`)**: Zero missing keys, zero orphan keys, exact `{{Param}}` placeholder set match against `en`.
2. **DSL & Plural Integrity**: Zero broken `{{g:...}}` / `{{pl:...}}` / `{{ko:...}}` tags; valid CLDR plural category coverage.
3. **Zero English Bleed Audit**: Automated check flagging untranslated English prose copies (excluding allowlisted proper nouns/acronyms/currency tickers).
4. **TUI Monospace Width & CJK Double-Width Gate**: `internal/tui/layout_test.go` + `packcheck` CJK width verification confirming zero overflow/clipping at `80x24` and `120x36` (especially long German compounds and double-width CJK).
5. **WebUI Playwright Geometric Zero-Overlap Gate**: Automated 5-viewport (`1920x1080`..`390x844`) zero-overlap verification + Mod SDK community override compatibility (`--pack-dir`).

---

## 3. Verification & Acceptance Gate (`UP-02` Audio / `v5.8.0`–`v5.8.1` Locales)
1. `node --test` unit tests for `audio_engine.ts` (compiled to `assets/js/audio_engine.js`: autoplay state machine, `4x–16x` SFX rate throttling, visibility ducking, zero uncaught errors when `AudioContext` is absent) + `config.yaml` audio preference round-trip tests.
2. Full 5-gate CI localization suite passing across all shipped languages + `internal/i18n` Hangul *batchim* unit tests + `scripts/check_tracked_file_sizes.py` (`<= 512 KiB` per sharded locale file).
3. `make verify` (uniform `>= 90.0%` Go & `>= 90%` WebUI/Electron V8 coverage), `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0`/`v4.8.0` golden compat, Playwright Chromium/Electron E2E + `axe-core` + visual inspection of representative Tier-1 (`de`/`es`) and Tier-2 (`ja`/`ko`/`zh-CN`) screenshots.
