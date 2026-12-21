# Privacy Policy (`Birthseed`)

Birthseed is a **100% offline, local-first simulation** (`cmd/birthseed`).

## 1. Zero Telemetry, Zero Analytics & Zero Outbound Network Calls

- Birthseed collects **zero telemetry**, **zero analytics**, **zero crash dumps**, and **zero personal identifiers**.
- The compiled `birthseed` runtime binary makes **zero outbound network connections** (`net/http` and `net.Dial` are unused in core simulation, kernel, and TUI packages).
- **Opt-In Local Loopback Mode (`--web` / `--serve http|ws`):** When explicitly launched with `--web` (embedded Desktop Companion GUI) or `--serve http|ws`, Birthseed binds strictly to local loopback (`127.0.0.1`) by default with zero external traffic. Exposing a listener beyond loopback requires explicit `--allow-remote` plus an explicit `--auth-token`.
- **Opt-In Local Mod Packs (`--pack-dir`):** External community packs are read strictly from user-selected local directories inside an `os.OpenRoot` filesystem jail (preventing symlink or path-traversal reads outside the selected pack folder).
- All random seeds, character names, careers, finances, timelines, and chronicles are generated and stored strictly on your local device.

## 2. Exact Local Filesystem Storage (`XDG` Directories)

Birthseed reads and writes only the following local paths (all files created with `0600` permissions inside `0750` directories):

1. **User Settings (`config.yaml`):**
   - Path: `$XDG_CONFIG_HOME/birthseed/config.yaml` (default `~/.config/birthseed/config.yaml`)
   - Legacy Read-Only Fallback: If `~/.config/birthseed/config.yaml` does not exist, Birthseed reads `$XDG_CONFIG_HOME/worldline/config.yaml` (`~/.config/worldline/config.yaml`) strictly read-only without modifying the legacy file; subsequent saves via `[F2] Settings` write only to the `birthseed` path.
2. **Timeline & Branch Save Database (`state/timelines.sqlite`):**
   - Path: `$XDG_DATA_HOME/birthseed/state/timelines.sqlite` (default `~/.local/share/birthseed/state/timelines.sqlite`), plus transient SQLite WAL sidecars (`state/timelines.sqlite-wal` and `state/timelines.sqlite-shm`) while running (`TRUNCATE` checkpointed on exit).
   - Linux Btrfs: `state/` sets `FS_NOCOW_FL` prior to SQLite database creation when supported.
   - Legacy Read-Only Fallback: If `~/.local/share/birthseed/state/timelines.sqlite` does not exist and `$XDG_DATA_HOME/worldline/state/timelines.sqlite` exists, Birthseed copies it non-destructively (read-only on the legacy file) into the `birthseed` state directory.
   - Directory placeholder: `$XDG_DATA_HOME/birthseed/worlddata/` is created as an empty local directory (runtime reference tables are compiled directly into the binary).
3. **Local Debug Run Log (`logs/latest.log`):**
   - Path: `$XDG_DATA_HOME/birthseed/logs/latest.log` (default `~/.local/share/birthseed/logs/latest.log`, truncated each session).
   - Contents: Session seed, simulation version, command types, periodic summary metrics, and local `data_dir` path for local troubleshooting.
   - Disable anytime via `--log-file=off` or `[F2] Settings`.
4. **User-Requested Biography & Dossier Exports:**
   - Memoir exports (`[S]` in Memoir Reader): `$XDG_DATA_HOME/birthseed/biographies/<slug>_seed<seed>_<lang>.md`
   - Life Dossier exports (`[S]` in Life Review / Dossier modal): `birthseed_dossier_<ActorID>_<YYYYMMDD_HHMMSS>.md` in the biographies directory (or config directory if no custom book directory is set).
   - CLI headless exports (`--export-bio <path>`): Written atomically only to the explicit user-specified path.

## 3. Cloud-Sync Exclusion Contract

When configuring storefront or third-party cloud save synchronization (such as Steam Cloud auto-cloud profiles or user sync tools):

- **Include ONLY:**
  - `state/timelines.sqlite`
  - `config.yaml`
- **Strictly EXCLUDE:**
  - `logs/latest.log` (contains local filesystem paths and local debug run telemetry)
  - Transient SQLite sidecars (`state/timelines.sqlite-wal`, `state/timelines.sqlite-shm`)

## 4. Stateless Mode & Data Deletion

- **Run with zero disk persistence:** Pass `--no-config --data-dir=off --log-file=off`.
- **Delete all stored data:** Remove `~/.config/birthseed/` and `~/.local/share/birthseed/` (and optionally legacy `~/.config/worldline/` and `~/.local/share/worldline/` if no longer needed).
