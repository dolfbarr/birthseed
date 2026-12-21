# Technical Specification: `v2.6.0` Full WebUI Parity & `v2.7.0` Electron Desktop Shell

- **Status:** Approved (`2026-12-21`)
- **Baseline:** `v2.5.0` (`SimVersion = "2.5.0"`, `44/44` Go packages passing)
- **Signing Policy (`v2.7.0` Initial GA):** Unsigned / ad-hoc signed desktop installers by default with optional CI signing hooks (`APPLE_ID` / `CSC_LINK`) activated when credentials are present in GitHub Secrets; all release artifacts remain covered by Cosign-signed `SHA256SUMS.txt` and build provenance attestations.

---

## 1. Wave 7 (`v2.6.0`) — 100% WebUI Feature Parity

### 1.1 JSON-RPC 2.0 Surface Additions (`internal/server` + `internal/sim`)
All 8 domain read endpoints (`query.family_office`, `query.geopolitics`, `query.remittances`, `query.secrets`, `query.crime_legal`, `query.civic`, `query.items`, `query.ledger`) already exist in `internal/sim/wire_bridge.go`. Wave 7 adds the remaining 7 parity RPCs:

1. `query.launch_catalog`: Localized 186-country / 1,116-city explorer list (`city_id`, `city_name`, `country_iso3`, `country_name`, `region`, `gdp_per_capita`, `birth_weight_pct`), family classes, genders, quick-start presets, and 10 curated scenarios.
2. `packs.list`: Calls `sim.DiscoverPacks(...)` returning installed/active packs (`core`, `mod`, `locale`, `scenario`), `SimPackHash`, `LocaleHash`, and validation status.
3. `packs.validate`: Calls `sim.CheckPacks(...)` returning structured `packcheck` diagnostics.
4. `packs.apply`: Persists pack directories / enabled IDs and hot-reloads the server engine bundle (returns explicit error in stateless `js/wasm` mode).
5. `replay.export`: Exports deterministic `ReplayBundle` JSON for the active timeline.
6. `replay.verify`: Replays and verifies a submitted `ReplayBundle` JSON via `sim.VerifyReplay(...)`, returning `ReplayVerifyReport` (`verified`, `commands_played`, `ledger_conserved`, `expected`, `actual`, `error`).
7. `meta.licenses`: Returns bundled `THIRD_PARTY_NOTICES.md` and license attribution manifest (parity with `birthseed --licenses`).

`timeline.create` forwards all `LaunchOptions` custom sandbox fields (`mode`, `birth_city_id`, `birth_region`, `family_class`, `gender`, `starting_age`, `starting_cash_minor`, `quick_start_preset`, `scenario_id`, `ironman`).

### 1.2 WebUI Zero-Build Modular Architecture (`internal/webui/assets/`)
- **9 Center Tabs:** `Book` · `Chronicle` · `Markets` · `World` · `Life` · **`Capital`** · **`Power`** · `Planners` · `Legacy`.
- **`Capital` (`js/render_capital.js`):** Sub-tabs `[Family Office 2/20]`, `[Geopolitics & Sanctions]`, `[Remittances]`, `[SFC Ledger]` with inline `sim.apply` actions and persistent `VerifyConservation()` audit footer.
- **`Power` (`js/render_power.js`):** Full-width sub-tabs `[Secrets & Fog-of-War]` (Own Vulnerabilities stacked cleanly above Leverage Dossiers to prevent clipping in EN/RU), `[Crime & Syndicate]`, `[Civic & Politics]`, `[Inventory & Items]`.
- **`Launch & Packs` (`#dlg-launch`, `js/render_launch.js`):** `[F5]` 3-tab Launch Screen (`[1] Random Birth`, `[2] Custom Sandbox` with live-filtered 1,116-city explorer + Class/Gender/Age/Cash/Ironman/Seed, `[3] 10 Curated Scenarios`), Weekly Challenge (`BS25-*`) banner, Continue Saved Life / Recent Branches, and `[P]` Mod & Locale Pack Manager.
- **`Replays & Offline Tools` (`#dlg-tools`, `js/render_tools.js`):** Export active `replay.json`, dropzone/file-picker cryptographic `replay.verify` report (`StateSHA256`, `Ledger Conservation`, `NetWorthUSD`), Memoir `.md`/`.json` export, and Open-Data Licenses viewer in a non-truncating 2×2 utility grid with solid dim backdrop (`rgba(11, 17, 32, 0.82)`).
- **Layout & Accessibility:** `#hud-identity` ellipsis + compact vitals ensuring zero horizontal clipping at `1280×800` (Steam Deck / 13" laptops) and `1440×900` across all 4 themes (`obsidian`, `light`, `okabe-ito`, `high_contrast`) and EN/RU locales, zero `axe-core` WCAG 2.1 AA violations.

---

## 2. Wave 8 (`v2.7.0`) — Electron Desktop Shell & Full Cross-Platform Packaging

### 2.1 Sidecar & Security Architecture (`desktop/electron/`)
- Wraps the unchanged `CGO_ENABLED=0` `birthseed` binary via `birthseed --serve ws --listen 127.0.0.1:0 --auth-token-env BIRTHSEED_AUTH_TOKEN --data-dir <userData>/state` (ephemeral 256-bit CSPRNG token passed via env var, zero `ps` argv leak; ready-JSON emitted on stdout with bound loopback port).
- **Strict Electron Security:** `contextIsolation: true`, `nodeIntegration: false`, `sandbox: true`, `webSecurity: true`, strict loopback-only CSP (`connect-src http://127.0.0.1:* ws://127.0.0.1:*`), zero outbound telemetry.
- **Shared Frontend SSoT:** Loads `internal/webui/assets/*` directly plus thin `desktop_chrome.js` detecting `window.birthseedDesktop` to mount the 32px frameless native titlebar (`[SIDECAR: 127.0.0.1 OK]`, `[ZERO TELEMETRY]`, window controls `_ □ ×`), native file save/open dialogs for replays & memoirs, and `Open Save Folder`.
- **Clean Persistence & Cloud Sync:** `SidecarSupervisor` sends graceful `SIGTERM` on window close so SQLite performs `WAL TRUNCATE` before exit; Steam Cloud rules sync only `state/timelines.sqlite` and `config.yaml`, strictly excluding `logs/latest.log` and `-wal`/`-shm` sidecars.
- **Optional Steamworks Adapter (`src/steam.ts`):** Dynamically loaded only when built with Steam flavor, keeping generic GitHub/itch/Flatpak archives 100% free of proprietary Valve SDK binaries.

### 2.2 Full Cross-Platform Packaging Matrix (`electron-builder` + Storefronts)
- **Linux (`x64` / `arm64`):** `.AppImage`, `.deb`, Flatpak manifest (`packaging/flatpak/io.github.dolfbarr.Birthseed.yml`), plus existing CLI `.tar.gz` & AUR.
- **macOS (`arm64` / `x64`):** `.dmg` + `.zip` (unsigned/ad-hoc default; optional `APPLE_ID` notarization when secrets configured), plus existing CLI `.tar.gz` & Homebrew.
- **Windows (`x64` / `arm64`):** NSIS installer `.exe` + portable `.zip` (unsigned default; optional `CSC_LINK` Authenticode hook when secrets configured), plus existing CLI `.zip`, Winget & Scoop.
- **Storefronts:** Updated SteamPipe VDFs (`packaging/steam/`), itch.io desktop channels (`packaging/itch/`), Cosign-signed `SHA256SUMS.txt`, and promo portal (`site/`) desktop installer downloads.
