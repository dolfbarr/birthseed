# Worldline Clean-Room Data, Legal Packaging & Compliance Engineering Specification (`v1.0.5`)

- **Target Release:** `v1.0.5`
- **Status:** Active Specification
- **Related Docs:** [`COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md`](COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md), [`ROADMAP.md`](../architecture/ROADMAP.md), [`PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md)
- **Primary Packages:** `internal/storage`, `internal/domain/modern`, `internal/systems/health`, `internal/sim`, `internal/config`, `packs`, `tools/ingest`, `cmd/worldline`, `.github/workflows`

---

## 1. Workstream 1 — Clean-Room Open-Data Migration & CI Allowlist Guard

1. **Re-Anchor Restricted Statistical Lookup Tables:**
   - Replace all 10+ datasets identified in [`COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md` §2.3](COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md#L127-L143) (`ilga_world`, `equaldex`, `williams_gai`, `pew_grl`, `wvs_wave7`, `who_gisah`, `who_gho`, `unesco_uis`, `unodc`, `bis_opendata`, `v_dem`, `ef_epi`, `world_policy_center`, `icpr_wpb`) with verified commercial-permissive open sources (`Public Domain`, `CC0`, `CC BY 3.0 IGO`, `CC BY 4.0`, `CC BY`) and primary public statutes.
   - Update [`internal/storage/fullearth.go`](../../internal/storage/fullearth.go) (`DefaultAttributions()`), `internal/domain/modern/` lookup tables, and `docs/engineering/DATA_SOURCES.md` / `THIRD_PARTY_NOTICES.md` to reflect the clean-room replacement sources accurately.
2. **Enforce Commercial-License Allowlist in `packs/packcheck_sync.go`:**
   - Replace [`packs/packcheck_sync.go:408-429`](../../packs/packcheck_sync.go#L408-L429) (`hasPew`/`hasWVS`/`hasWHO`) with a positive commercial-license allowlist rejecting any entry carrying non-commercial, share-alike, no-derivatives, or proprietary tokens (`nc`, `non-commercial`, `by-sa`, `by-nd`, `emdat`, `swiss`, `ilga`, `equaldex`, `wvs`, `pew`, `williams`, `who_gisah`, `who_gho`, `ef_epi`, `world_prison`, `world_policy`) and requiring approved open licenses (`Public Domain`, `CC0`, `CC BY 3.0 IGO`, `CC BY 4.0`, `CC BY`).
   - Update downstream test fixtures in `packs/packcheck_sync_test.go`, `internal/storage/worlddata_test.go`, and `tools/ingest/ingest_test.go`.
3. **Documentation & Ingest Parser Cleanup:**
   - Clean remaining non-commercial citations in `docs/engineering/PROBABILITY_CALIBRATION.md` (swap `EM-DAT`, `Swiss Re sigma`, `IMF WEO` references onto `NOAA IBTrACS`, `USGS`, `WRI Aqueduct`, `GDACS`, `OECD Insurance Statistics`, `World Bank WDI`).
   - Remove legacy ingest helpers (`ParseWHOGHOJSON`, `ParseUNESCOUISJSON`, `ParseUNODCHomicideCSV`) or gate them strictly behind an opt-in `--non-commercial-research` flag in `tools/ingest`.

---

## 2. Workstream 2 — Substance Mechanics & Content-Rating Hygiene

1. **Zero Positive Stat Incentives on `HabitSubstance`:**
   - [`internal/domain/modern/habits.go:302-312`](../../internal/domain/modern/habits.go#L302-L312): Ensure `HabitSubstance` returns `stressDelta >= 0` across all stages (`Casual`, `Dependent`, `Remission`), eliminating negative stress deltas (`-5.0 + 7.0*t` and `-7.0 + 9.0*t`).
   - [`internal/sim/commands_habits.go:561-564, 747-752`](../../internal/sim/commands_habits.go#L561-L564): Remove `revert(-6.0)` stress reduction and `"Stress -6"` / `"Стресс -6"` effect strings from `"give_in_lapse"`.
2. **Adult-Only Substance Initiation & Youth Event Neutrality:**
   - [`internal/systems/health/habits.go:72-78`](../../internal/systems/health/habits.go#L72-L78): Enforce unconditional `AgeYears >= 18` for `HabitSubstance` (remove the age-15 `BadCompanyLevel >= 2` bypass).
   - [`packs/modern-2026/storylets.yaml:1301-1341`](../../packs/modern-2026/storylets.yaml#L1301-L1341): Remove negative `stress_delta` (`-3`) and positive `reputation_delta` (`3`) from `"youth_peer_smoke_drink"` choice `"try_with_peers"`.
3. **Calibration Adjustment:**
   - Re-verify `tools/balance` calibration moments and strict balance envelopes after removing substance stress relief and re-anchoring country baselines.

---

## 3. Workstream 3 — Fictional Entities, Naming Hygiene & Geographic Metadata

1. **Expand Fictional MNC Renames & Preserve Save Aliases:**
   - Update display names (and sanitized IDs/slugs where colliding) in [`packs/modern-2026/mncs.yaml`](../../packs/modern-2026/mncs.yaml) and `packs/modern-2026/locale/{en,ru}.yaml`:
     - `solaris_fintech` (`"Solaris CrossPay AG"`)
     - `helix_biopharma` (`"Helix BioPharma AG"`)
     - `helvetia_trust` (`"Helvetia Meridian Bank"`)
     - `vanguard_aerospace` (`"Vanguard AeroSystems"`)
     - `veritas_foods` (`"Veritas Botanical Foods"`)
     - `apex_advisory` (`"Apex Global Partners LLP"`)
     - `NordLink` display label (`"NordLink Core Systems"`)
   - Add deterministic legacy-ID canonicalization in `packs` / `internal/sim` so existing saves referencing previous MNC IDs deserialize without error, keeping immutable `testdata/golden/v1.0.0/` untouched.
2. **Genericize Certification & Policy Labels (`8` Items):**
   - Replace proprietary/personal strings across `packs/modern-2026/items.yaml`, `packs/modern-2026/locale/{en,ru}.yaml`, and [`internal/sim/queries_actions.go:1604`](../../internal/sim/queries_actions.go#L1604):
     - `cfa_charter` (`"CFA"`) -> generic investment charter title
     - `pmp_cert` (`"PMP"`) -> generic project management certification
     - `"ACOG"` -> `"Age-calibrated monthly odds"` / `"Возрастные ежемесячные шансы"`
     - `"ARB / NCARB"` -> `"Registered Architect License"`
     - `"NAVLE"` -> `"Veterinary Board License"`
     - `"ACFE"` -> `"forensic audit benchmarks"`
     - `"GED"` -> `"High School Equivalency / Vocational Study"`
     - `"Ley Beckham (24%)"` -> `"Spanish Impatriate Tax Regime (24%)"`
3. **Geographic Data Fixes & Disclaimers:**
   - Fix `CYP` capital index `0` in [`internal/storage/fullearth.go:599`](../../internal/storage/fullearth.go#L599) so `"Nicosia"` / `"Никосия"` precedes `"Limassol"`.
   - Standardize geographic group headers to `"Countries & Territories (ISO 3166-1)"`.
   - Add a **Simulation, Fiction & Non-Advice Disclaimer** (clarifying fictional entities and that in-game tax, legal, immigration, and medical figures do not constitute professional advice) to `README.md` and EN/RU Launch/Help locales.

---

## 4. Workstream 4 — Legal Documentation Split, `--licenses` CLI & Privacy Hygiene

1. **Separated Repository & Distribution License Documents:**
   - Maintain a clean split between the public repository source-available license (`LICENSE` / `SOURCE_LICENSE.txt` with statutory backup, observation, error-correction, and interoperability savings provisions) and commercial retail EULA templates (with platform subscriber agreement precedence, mandatory statutory consumer rights savings, and jurisdiction-scoped age eligibility wording).
2. **Privacy Policy & Cloud-Sync Path Filtering:**
   - Add root `PRIVACY.md` documenting offline local-only storage (`state/timelines.sqlite`, `config.yaml`, no developer telemetry) and explicitly specifying that any future cloud-sync profiles synchronize only `state/timelines.sqlite` and `config.yaml` (excluding `logs/latest.log`).
3. **`--licenses` / `--notices` CLI & Release Archive Hygiene:**
   - Add `--licenses` / `--notices` flag in [`cmd/worldline/main.go`](../../cmd/worldline/main.go) using `//go:embed` of `NOTICE` and `THIRD_PARTY_NOTICES.md`.
   - Keep `.github/workflows/release.yml` bundling all root legal/license files into Linux/macOS/Windows release archives, and retire legacy pre-`v1.0.5` binary archives from GitHub Releases upon publishing clean-room `v1.0.5`.

---

## 5. Workstream 5 — Security & Supply-Chain Hardening (Backlog #6)

- Add `govulncheck` CI gate inside `.github/workflows/verify.yml`.
- Add `.github/dependabot.yml` for Go modules and GitHub Actions version updates.
- Pin third-party GitHub Actions in `.github/workflows/` to immutable full commit SHAs.
- Wrap snapshot and gzip readers with `io.LimitReader` bounded payload limits in `internal/kernel` / `internal/storage`.
- Enforce strict `KnownFields(true)` YAML decoding in `internal/config/config.go`.
- Sanitize CLI output path arguments in `cmd/worldline` (`--export-bio`, `--data-dir`, log path).

---

## 6. Verification Contract

Every PR targeting `v1.0.5` must pass all gates without relaxed assertions:
1. `gofumpt -l .` (clean formatting, empty output)
2. `go vet ./...`
3. `golangci-lint run ./...` (`0` issues, preserving `depguard` boundaries)
4. `make check` (`go test -race ./...`, `TestDeterminism -count=5`, `v1.0.0` golden save compatibility, and per-package coverage minimums via `scripts/check_coverage.sh`)
5. `go run ./tools/ingest --out /tmp/ci_worlddata.sqlite --verify --strict-sync`
6. `make balance-strict` and `make calibrate-ci`
7. `govulncheck ./...` (`0` vulnerabilities)
8. Targeted unit & integration tests covering:
   - `HabitSubstance` `stressDelta >= 0`, zero relapse `-6.0` stress relief, `AgeYears >= 18` initiation, and non-rewarding `youth_peer_smoke_drink` outcomes
   - `packs/packcheck_sync` commercial-license allowlist enforcement (rejecting all banned tokens)
   - Legacy MNC save-ID alias canonicalization on snapshots
   - `CYP` index-0 capital `"Nicosia"`
   - `./bin/worldline --licenses` exit `0` printing Canonical `NOTICE`, Go notices, and open-data attributions
