# Birthseed Mod Pack SDK Guide (`v2.0.0` – `v4.8.x`)

Birthseed loads gameplay content, world geographies, calendars, and localizations from layered YAML packs. Starting in `v2.0.0` (and expanded in `v2.4.0`), community mods, third-party translations, and full-conversion scenarios (historical or sci-fi) load directly from disk via `--pack-dir`, scaffold via `birthseed pack init`, manage at launch via the `[P]` Pack Manager modal, and validate offline via `birthseed packcheck`.

---

## 1. Pack Kinds

Set `kind` in `pack.yaml`:

| Kind | Purpose | Allowed Files | Affects `SimPackHash` |
|---|---|---|---|
| `mod` | Extends or overrides `modern-2026` items, careers, storylets, geographies, or scenarios | Any gameplay YAML + `locale/*.yaml` | Yes |
| `locale` | Adds a new language (e.g. `de`, `fr`, `ja`) or overrides translations | `pack.yaml` and `locale/*.yaml` ONLY | **No** (save/replay invariant) |
| `scenario` | Standalone era or full-conversion world (e.g. `1920`, `2240` Sol Belt) depending only on `core` | Any gameplay YAML + `ruleset.yaml` + `locale/*.yaml` | Yes |

---

## 2. Manifest Schema (`pack.yaml`, `manifest_version: 2`)

```yaml
id: my-mod                        # ^[a-z0-9][a-z0-9_-]{0,63}$
manifest_version: 2
version: "1.0.0"                  # SemVer string (or legacy int)
kind: mod                         # mod | locale | scenario
name: "My Custom Mod"
author: "Your Name"
license: "MIT"
engine_compat: ">=2.0.0 <5.0.0"   # Optional engine SemVer constraint (accepts v2.x–v4.x)
depends_on:
  - id: modern-2026
    version: ">=1.0.0"
reserve_currency: usd             # Optional override for standalone scenarios
reserve_anchor_iso3: USA          # Optional anchor country for CPI/benchmark
languages: [en, ru]               # Optional additional BCP-47 locales
worlddata:
  disable_default_earth: false    # Set true for non-Earth / Sci-Fi worlds
  sqlite_path: ""                 # Optional relative custom SQLite path
ruleset: ruleset.yaml             # Optional WorldRuleset YAML
merge_policy:
  allow_override: [items, careers]
tombstones:
  storylets: ["modern:story:legacy_id"]
```

---

## 3. Scaffolding, Running & Validating Packs (`v2.4+`)

Scaffold a new pack directly via CLI (`packs.ScaffoldPack`):

```bash
birthseed pack init --kind mod ./my-mod
birthseed pack init --kind locale ./my-locale-de
birthseed pack init --kind scenario ./my-era-1920
```

Validate a pack directory before launching (checks schema, localization parity, soft-locks, zero-delay storylet DFS cycles, and commercial-safe license allowlists):

```bash
birthseed packcheck ./examples/packs/mod-starter
birthseed packcheck ./examples/packs/locale-de-starter --json
birthseed packcheck ./examples/packs/scifi-sol-starter --base core
```

Launch Birthseed with one or more disk pack directories (or configure persistent `pack_dirs` / `enabled_pack_ids` via the `[P]` Launch Screen Pack Manager):

```bash
birthseed --pack-dir ./examples/packs/mod-starter
birthseed --pack-dir ./examples/packs/locale-de-starter
birthseed --pack-dir ./examples/packs/scifi-sol-starter --packs core,scifi-sol-starter
```

### Mod SDK `v2.4` Expressiveness Features

- **Declarative YAML Storylet Verbs & Gates:** Storylets support `add_tags`, `remove_tags`, `chain_storylet_id`, `chain_delay_ticks`, and `cash_delta_wage_mult` alongside `forbidden_tags`, `min_dynasty_generation`, and `require_family_office` gates (`packcheck` rejects zero-delay cycles and soft-locks).
- **Custom `worlddata.sqlite_path` Hashing:** External SQLite world databases declared in `pack.yaml` are resolved within the pack's `os.OpenRoot` jail and SHA-256 hashed directly into `SimPackHash` and snapshot metadata.
- **Upcoming Mod SDK v3 (`v5.3.0`):** Historical era packs (`EraTables` / Schema v4 `country_historical_panel` per [`ADR-0009`](../architecture/ADR-0009-incremental-worlddata-v4-and-ingest-hardening.md)) and staged community locale overrides (`v5.8.0`) are tracked in [`ROADMAP.md`](../architecture/ROADMAP.md).

---

## 4. Security & Sandboxing Guarantees

- Every `--pack-dir` is opened inside a Go `os.OpenRoot` filesystem jail: symlinks and `..` traversals escaping the pack directory fail with `ErrPathEscape`.
- Disk packs cannot shadow embedded `core` or `modern-2026` IDs unless `--allow-builtin-override` is explicitly set.
- Hard resource caps prevent YAML bombs: max 32 packs, max dependency depth 8, max 16 MiB per YAML file, max 128 MiB total YAML bundle, max 50,000 entries per collection.
- `kind: locale` packs are strictly forbidden from shipping gameplay YAML files or manifest overrides (`calendar`, `reserve_currency`, `ruleset`, `tombstones`, `worlddata`), guaranteeing byte-identical `SimPackHash` and replay compatibility.

---

## 5. Starter Templates

- [examples/packs/mod-starter](../../examples/packs/mod-starter/pack.yaml) — Gameplay mod extending `modern-2026`.
- [examples/packs/locale-de-starter](../../examples/packs/locale-de-starter/pack.yaml) — Pure `kind: locale` German translation overlay.
- [examples/packs/scifi-sol-starter](../../examples/packs/scifi-sol-starter/pack.yaml) — Standalone 2240 Sol Belt scenario (`credits` reserve currency, 10-decacycle calendar, custom `ruleset.yaml`, `disable_default_earth: true`).
