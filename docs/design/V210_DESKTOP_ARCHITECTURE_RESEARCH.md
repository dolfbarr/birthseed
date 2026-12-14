# Worldline `v2.1.0` Desktop Architecture Research: Single-Binary Packaging, Embedded Server/Client & WebAssembly Trade-Offs

- **Date:** `2026-12-14`
- **Status:** Research Complete (Pre-ADR Architecture Decision Input for `v2.1.0` `WORLDLINE Desktop`)
- **Upstream Dependencies:** [`V200_PLATFORM_WIRE_MODSDK_ERA_SPEC.md`](V200_PLATFORM_WIRE_MODSDK_ERA_SPEC.md), [`STITCH_DESIGN_SYSTEM_ANALYSIS.md`](STITCH_DESIGN_SYSTEM_ANALYSIS.md), [`V160_SCENARIOS_PLANNERS_DISTRIBUTION_SPEC.md`](V160_SCENARIOS_PLANNERS_DISTRIBUTION_SPEC.md), [`PERFORMANCE_AND_PERSISTENCE_SPEC.md`](PERFORMANCE_AND_PERSISTENCE_SPEC.md), [`COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md`](COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md), [`ADR-0001`](../architecture/ADR-0001-universal-kernel.md), [`ADR-0002`](../architecture/ADR-0002-storage-i18n-wire.md)
- **Decision Trade-Off Hierarchy:** **Correctness > Practicality > Maintainability > Cost Efficiency > Performance**

---

## 1. Grounded Repository & Invariant Baseline

Any `v2.1.0` desktop architecture must preserve Worldline's verified runtime, build, storage, protocol, visual, and legal constraints:

| Dimension | Verified Repository Anchor | Hard Constraint for `v2.1.0` |
| :--- | :--- | :--- |
| **Toolchain & Cross-Compilation** | `go.mod:3` (`go 1.27`, local `go1.27.4`), `Makefile:16-24`, `.github/workflows/release.yml:60-150` | Pure-Go **`CGO_ENABLED=0`** cross-compilation across 6 release targets (`linux/{amd64,arm64}`, `darwin/{amd64,arm64}`, `windows/{amd64,arm64}`). Current stripped binaries (`-trimpath -ldflags="-s -w"`) measure **`28 MB`** (`amd64`) / **`26 MB`** (`arm64`) in `bin/` and `dist/`, driven primarily by `.text` (`13.23 MiB`) and `.gopclntab` (`9.69 MiB`) from `modernc.org/sqlite` + `modernc.org/libc` (`PERFORMANCE_AND_PERSISTENCE_SPEC.md:28`). |
| **Timeline & WorldData Storage** | `internal/storage/timeline.go:89-143`, `migrations.go`, `nocow_linux.go:19-33`, `worlddata.go` | **`modernc.org/sqlite v1.64.0`** (`CGO_ENABLED=0`) in WAL mode (`_pragma=journal_mode(WAL)`), `writer(1)` + `reader(4)` pools, Linux `FS_NOCOW_FL` ioctl on empty `state/`, async `gzip.BestSpeed` keyframes, and `wal_checkpoint(TRUNCATE)` on shutdown. |
| **Embedded Assets & Mod Packs** | `packs/embed.go:7-8`, `internal/storage/fullearth*.go`, `V200:198-205` | `packs/embed.go` embeds **YAML packs only**: `packs/core` (`68,381 B` / `~67 KiB`) + `packs/modern-2026` (`1,131,042 B` / `~1.08 MiB`) = **`1,199,423 B` (`~1.14 MiB`)** uncompressed (`1.4M` on disk). **`worlddata.sqlite` is not embedded** in `./cmd/worldline`; the 186-country / 1,116-city dataset is compiled directly into Go structs (`internal/storage/fullearth*.go` `~141 KB`, `internal/statsdb/` `220 KB`, `internal/domain/` `1.8 MB`). External `v2.0.0` mod packs support disk `--pack-dir` via `os.OpenRoot` (capped at `128 MiB`) and custom `worlddata.sqlite` (`mode=ro&immutable=1`, up to `256 MiB`). |
| **`v2.0.0` `wire` Contract & Server** | `V200 §3`, `internal/sim/wire/dto.go`, `.golangci.yml:130-139` | Thin client strictly over JSON-RPC 2.0 (`internal/server/` via `--serve stdio` NDJSON or `--serve ws` `127.0.0.1:7780` with `github.com/coder/websocket`, zero CGO). Every `kernel.Amount` (`int64`) serializes as string `MoneyDTO.minor_units` and every `uint64` ID as `EntityIDStr`/`ContractIDStr` to prevent JS/TS `> 2^53-1` float64 truncation (`229` query fields affected). |
| **Stitch `1440x900` Workstation UI** | `STITCH_DESIGN_SYSTEM_ANALYSIS.md:32,67`, `g_next_gen_desktop_companion_1440x900/code.html` | Multi-pane `1440x900` (`12-col` grid, sharp `0px` radii, `2px` hairline borders, `0ms` cursor / `60ms` focus transitions). Dual typography: **`JetBrains Mono`** (`tabular-nums`, `13px`/`15px`) for HUD, cashflow, markets, and strategic planner; **`Inter`** (`15px/24px` prose, `22px/28px` headlines) **exclusively in the center Literary Life Book pane**. Interactive SVG charts, branch DAG switcher, docked `[W]`/`[i]` inspector, and adaptive themes (`Obsidian`, `Light`, `Okabe-Ito` Dark+Light, `High Contrast AAA`). |
| **Commercial Licensing & Signing** | `COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md`, `V160 §3` | Zero compiled copyleft deps (`golang-lru/v2` MPL-2.0 is uncompiled in `go.sum`). Bundled fonts must be SIL OFL 1.1 (`JetBrains Mono`, `Inter`). Signed distribution requires macOS `Developer ID Application` + `xcrun notarytool` (note: `xcrun stapler staple` works only on `.app`/`.pkg`, not bare Mach-O binaries or `.tar.gz`), Windows Azure Artifact Signing / HSM `signtool.exe`, and compiled-linkage CycloneDX SBOM (`cyclonedx-gomod app -main ./cmd/worldline`). |

---

## 2. Detailed Evaluation of Candidate Architectures

### Path 1: Embedded Web SPA in Single Go Binary (`//go:embed` + Loopback HTTP/WS + `--app=` / Browser / Local PWA)

#### Architecture
A pre-built TypeScript SPA (`web/dist/`) is embedded into `cmd/worldline` via `//go:embed`. Launching `worldline --gui` (or double-clicking the desktop binary / launcher) binds `internal/server` to `127.0.0.1:0` (ephemeral loopback port), serves static assets + `/ws` JSON-RPC 2.0 over pure-Go `net/http` and `github.com/coder/websocket`, and opens a chromeless window via OS browser discovery (`msedge.exe --app=...` on Windows 10/11, `google-chrome`/`chromium --app=...` on Linux/macOS, falling back to `xdg-open`/`open` default browser tab when Chromium/Edge is absent).

#### Assessment Against Worldline Invariants
- **Binary Size & Packaging:** Embedding gzip/brotli-compressed Vite + Solid/React + Tailwind + bundled OFL `Inter`/`JetBrains Mono` WOFF2 subsets adds **`~0.6–1.5 MiB`** to the existing `28 MB` binary, keeping a single **`~29–30 MB`** pure-Go static executable per target.
- **CI & Cross-Compilation:** **Zero disruption** to `Makefile` or `.github/workflows/release.yml`. `CGO_ENABLED=0` continues cross-compiling all 6 OS/arch binaries in one workflow; only a single platform-independent `pnpm build` step (`web/dist/`) runs once before `go build` (with committed `sdk/ts/worldline-wire.d.ts` per `V200:375`).
- **Storage & Mod SDK:** Full native access to `modernc.org/sqlite` WAL, Linux Btrfs `FS_NOCOW_FL`, `--pack-dir` via `os.OpenRoot`, and `256 MiB` `worlddata.sqlite`.
- **Stitch UI & Accessibility:** **100% pixel/layout fidelity** to `g_next_gen_desktop_companion_1440x900/code.html` (`Inter` prose, `JetBrains Mono` `tabular-nums`, interactive SVG charts, CSS custom properties for `Obsidian`/`Light`/`Okabe-Ito`/`High Contrast AAA`), native text selection/clipboard, and full browser DOM + ARIA screen-reader support (NVDA, JAWS, VoiceOver, Orca).
- **Platform Launch & Failure Modes (Pre-Mortem):**
  1. *Linux Flatpak/Snap Browser Sandboxing:* Flatpak Chrome/Edge (`com.google.Chrome`, `com.microsoft.Edge`) and Snap `chromium` confine filesystem access under AppArmor/bwrap; passing arbitrary `--user-data-dir` outside `~/.var/app/...` or `~/snap/...` can fail unless checked (`flatpak` / `snap` path detection) or omitted/fallback-handled. Wayland also requires matching `.desktop` / `app_id` metadata for custom taskbar icons.
  2. *macOS Chrome Absence:* Safari lacks a Chromium `--app=` CLI flag (though macOS Sonoma+ supports manual `File > Add to Dock` PWAs). If Chrome/Edge/Brave is not installed on macOS, `worldline --gui` opens the default browser (Safari) in a standard tab — clean functionally, though less "native app window" in feel.
  3. *Steam Deck / Gamescope (No Host Browser):* Steam Linux Runtime 3.0 (Sniper) / Gamescope cannot rely on an external system browser. For Steam distribution (`V160:767-776`), Path 1 requires a minimal wrapper shell (see Section 5 Fallback/Phase 2).
  4. *Process Lifecycle Coupling:* Closing the `--app=` browser window does not automatically terminate a detached Go HTTP server unless monitored via active WebSocket connection count + configurable idle shutdown timeout (`--gui-idle-exit=10s`, distinct from headless `--serve ws`).

---

### Path 2: Go + Embedded System WebView (`Wails v2`, `Wails v3`, `webview_go`, `lorca`, `photino`)

#### Current Upstream & Technical Reality
- **Wails v3 (`wails.io` / `v3.wails.io`):** Reached **`v3.0.0` GA on 2026-10-26** with multi-window, system tray, native menus, and static TS binding generation. On Linux, v3 defaults to **GTK4 + `webkitgtk-6.0`** (`-tags gtk3` keeps legacy `webkit2gtk-4.1` through v3.0.x, scheduled for removal in v3.1). **`v3.1.0+`** adds experimental **`purego`** (`WAILS_PUREGO=1` / `-tags purego` with `CGO_ENABLED=0`) that dynamically loads (`dlopen`) GTK/WebKit at runtime without a C compiler during build. Standard v3 builds still use CGO and require Docker/Zig toolchains (`wails3 task setup:docker`) when cross-compiling Linux/macOS.
- **Wails v2:** Stable legacy line using CGO (`WKWebView` macOS, `WebView2` Windows, `webkit2gtk-4.0` Linux by default, requiring `-tags webkit2_41` on Ubuntu 24.04 / Debian 12 / Fedora 40+ where `4.0` was dropped).
- **`webview/webview_go`:** Requires CGO; upstream repository stalled and requires community forks to compile against `webkit2gtk-4.1`.
- **`lorca` (`zserge/lorca`):** Pure Go (`CGO_ENABLED=0`), launches system Chrome/Edge via CDP WebSocket; **archived/unmaintained** upstream and strictly requires Chrome/Edge installed (strictly inferior to Path 1 using standard `github.com/coder/websocket` + `--app=` without CDP flags).
- **`photino.go`:** Wraps `Photino.Native` C++ shared libraries (`WebKitGTK`/`WKWebView`/`WebView2`) via FFI/CGO; introduces extra native `.so`/`.dll`/`.dylib` binaries per target and retains Linux `webkit2gtk` runtime dependencies.

#### Assessment Against Worldline Invariants
- **Linux `webkit2gtk` Version Fragmentation:** Even with Wails v3 `purego` avoiding compile-time C headers, **runtime `dlopen` still fails if the user's distro lacks the exact ABI** (`webkit2gtk-4.0` vs `webkit2gtk-4.1` [`libsoup3`] vs `webkitgtk-6.0` [GTK4]). Ubuntu 22.04 LTS / Debian 12 ship `4.1` without `6.0`; Ubuntu 24.04 / Fedora 40+ dropped `4.0`. Shipping a single portable Linux binary across distros breaks unless targeting Flatpak/AppImage/distro packages, defeating Worldline's zero-dependency static binary model (`V160` AUR `depends=()`). WebKitGTK also exhibits historical Wayland/NVIDIA explicit-sync/DMA-BUF rendering glitches (`WEBKIT_DISABLE_DMABUF_RENDERER=1` workarounds).
- **Windows `WebView2`:** Preinstalled on Windows 11; clean/LTSC Windows 10 systems may lack it, requiring either the ~2 MB online Evergreen bootstrapper, a **70–100+ MB** offline Evergreen standalone installer, or a **>250 MB** fixed-version runtime package.
- **macOS `WKWebView`:** Built into macOS with zero extra runtime size, but requires a proper signed, notarized, stapled `.app` bundle (`Info.plist`) for Window/AppKit lifecycle and Gatekeeper offline checks (`V160:557-563`).
- **`release.yml` Impact:** Breaks the single-runner `ubuntu-latest` cross-compilation (`Makefile:16-24`) unless using `WAILS_PUREGO=1` (still experimental on Wails v3.1+) or running native builds per OS (`macos-latest`, `windows-latest`, containerized `ubuntu-22.04` + `ubuntu-24.04` for Linux).
- **Dual-Mode Redundancy:** Wails binds Go methods directly via its custom bridge instead of `wire` JSON-RPC 2.0 over WS/stdio, meaning Godot 4 and external Web clients would maintain a separate transport unless Wails' frontend is constrained to speak `wire` WS/HTTP anyway.

---

### Path 3: Tauri v2 with Bundled `worldline --serve stdio/ws` Sidecar (`externalBin`)

#### Architecture
A minimal Rust Tauri v2 shell (`src-tauri`) bundles the `CGO_ENABLED=0` `worldline` binary via `bundle.externalBin` (`tauri-plugin-shell`) using mandatory Rust target-triple filenames (`worldline-x86_64-unknown-linux-gnu`, `worldline-aarch64-apple-darwin`, `worldline-x86_64-apple-darwin`, `worldline-x86_64-pc-windows-msvc.exe`, etc.).

#### Assessment Against Worldline Invariants
- **Installer Bundling vs Single-File Portability:** Tauri v2 produces OS installers/bundles, **not** a single cross-platform portable binary:
  - **Linux AppImage:** `70+ MB` base (to bundle `webkit2gtk-4.1`/GTK deps) + `28 MB` `worldline` sidecar = **`~100 MB`**, plus `15–35 MB` if `bundleMediaFramework` is enabled; requires building on an `ubuntu-22.04` / Debian 12 baseline to avoid raising `glibc` minimum symbol versions.
  - **macOS `.dmg`/`.app`:** `~10–20 MB` base + `26–28 MB` sidecar = **`~36–48 MB`**.
  - **Windows NSIS/MSI:** `~5–15 MB` base + `28 MB` sidecar = **`~33–43 MB`** (plus WebView2 bootstrapper on older Win10).
- **IPC Latency & Sidecar Lifecycle:**
  - *Via `stdio` sidecar (`tauri-plugin-shell`):* WebView -> JS `invoke` -> Tauri Rust Core -> OS anonymous pipe (`stdin`/`stdout` NDJSON) -> `worldline --serve stdio` -> reverse path. Incurs **double JSON serialization** and two IPC/pipe context switches per call (`invoke` + OS pipe), plus process-reaping hazards on parent crash unless guarded with Windows Job Objects (`KILL_ON_JOB_CLOSE`), Unix `killpg`, or Go `os.Stdin` EOF shutdown.
  - *Via `ws` sidecar:* Rust spawns `worldline --serve ws --listen 127.0.0.1:0 --auth-token <secret>` and passes port+token to the WebView. Avoids double serialization in Rust, at which point Rust serves purely as a native WebView window wrapper (equivalent to a ~10 MB `wry`/`tao` shell).
- **CI, Signing & Supply Chain Impact:**
  - Adds Rust (`dtolnay/rust-toolchain@stable`), Cargo build caching, hundreds of transitive crates (expanding `THIRD_PARTY_NOTICES.md` and `govulncheck`/Cargo audit surface), and Linux `libwebkit2gtk-4.1-dev` / `libayatana-appindicator3-dev` packages to CI.
  - **Dual-binary macOS signing & Windows Authenticode:** CI must sign `worldline-<triple>` **before** Tauri bundles it, then sign/notarize/staple the outer `.app`/`.dmg` (`codesign` Hardened Runtime).

---

### Path 4: WebAssembly Options (Split into 3 Sub-Patterns)

#### 4(a) WASM GUI Frontend inside Embedded Go Server (`//go:embed`) vs TypeScript SPA

| Frontend Stack | Language / Toolchain | Typical Min / Real `.wasm` or JS Size | Rendering & Stitch Parity | Screen-Reader Accessibility | Maintenance / Ecosystem Fit |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **TypeScript SPA (Solid / React + Vite + Tailwind)** | TS (`pnpm`) | `~30–100 KB` gzipped JS/CSS | Native HTML/CSS/SVG; 1:1 `g_next_gen_desktop_companion_1440x900` reuse | Native DOM + ARIA | First-class; `tools/wiregen` generates `sdk/ts/worldline-wire.d.ts` (`V200:375`) |
| **Rust `Leptos` (WASM)** | Rust (`trunk`/`wasm-bindgen`) | `~25–35 KB` min (`~0.2–1 MB` real) | Native HTML/CSS/SVG via fine-grained signals | Native DOM + ARIA | Adds Rust toolchain to CI for no visual or size advantage over Solid/React |
| **Rust `Dioxus Web` (WASM)** | Rust (`dx`) | `~70 KB` min (`1–10+ MB` real) | Native HTML/CSS/SVG via VirtualDOM | Native DOM + ARIA | Adds Rust toolchain; note Dioxus Desktop uses `wry` (`webkit2gtk`), Dioxus Blitz (`wgpu`) is still emerging/experimental |
| **Rust `Yew` (WASM)** | Rust (`trunk`) | `~110–130 KB+` min | Native HTML/CSS/SVG via VDOM | Native DOM + ARIA | Heavier and slower than Leptos/Solid; adds Rust toolchain |
| **Rust `egui` / `eframe` (WASM)** | Rust (`wasm32`) | Hundreds of KB to `1+ MB` + bundled fonts | HTML5 `<canvas>` (WebGL/WebGPU) | **Broken on Web** (`eframe` discards AccessKit trees on Web unless bridged via `egui_web_accesskit` DOM overlay) | Poor long-form `Inter` text selection/copy-paste; cannot render CSS/HTML/SVG natively |
| **Go `go-app` (WASM)** | Go (`GOOS=js`) | `2–10+ MB` raw `.wasm` (Go runtime + GC) | HTML DOM via Go structs (`wasm_exec.js`) | Native DOM + ARIA | Active for PWAs, but heavy raw `.wasm`, verbose chart/SVG interop, slower startup than JS |
| **Go `Vecty` (WASM)** | Go (`GOOS=js`) | `~0.5 MB+` min, scales rapidly | HTML DOM via `reflect` | Native DOM + ARIA | **Archived / unmaintained** on GitHub |

**Verdict for 4(a):** None of the WASM GUI frontend options outperform a standard TypeScript SPA (`Solid` or `React` + Tailwind + SVG) inside `//go:embed`. Rust WASM adds a second systems language and Cargo supply-chain overhead; `egui-wasm` breaks web screen readers and `Inter` prose ergonomics; Go `Vecty` is archived; and `go-app` ships multi-megabyte Go runtimes on every cold page load.

#### 4(b) Compiling Worldline's Go Engine to `GOOS=js GOARCH=wasm` (Zero-Server Browser / Desktop PWA)

Directly auditing Worldline's `go.mod` and module cache exposes **four structural blockers**:

1. **`modernc.org/sqlite` Does Not Support `js/wasm` or `wasip1`:**
   Direct inspection of `modernc.org/sqlite@v1.64.0/builder.json` confirms CI-tested targets cover strictly `darwin`, `freebsd`, `illumos`, `linux`, `netbsd`, `openbsd`, and `windows`—**zero `js/wasm` or `wasip1` targets**. Neither `modernc.org/sqlite@v1.64.0/lib/` nor `modernc.org/libc@v1.80.1/` contains `js_wasm` or `wasip1` source files (`libc.go` build tags exclude WebAssembly), failing compilation with *"build constraints exclude every one"*.
2. **SQLite WAL + OPFS Architecture Mismatch:**
   Replacing `modernc.org/sqlite` behind `//go:build js` requires either **`github.com/ncruces/go-sqlite3`** (transpiled via `wasm2go` with custom `go-sqlite3-opfs` VFS) or pushing persistence into JS via **`wa-sqlite`** (`IDBBatchAtomicVFS` / OPFS) or **`@sqlite.org/sqlite-wasm`** (`opfs-sahpool`). However:
   - Browser **`FileSystemSyncAccessHandle` (OPFS)** requires a **Dedicated Web Worker** (cannot run on main window thread) and a **Secure Context** (`https://`, `http://localhost`, or `http://127.0.0.1`).
   - OPFS does not support multi-connection shared-memory WAL across readers/writers (`PRAGMA locking_mode=EXCLUSIVE` is required), breaking `TimelineStore`'s `writer(1)` + `reader(4)` pool model (`internal/storage/timeline.go:105-131`) and requiring full persistence refactors.
3. **WASM Binary Size & Memory Ceiling (`packs/` + `worlddata` + `gc`):**
   - Worldline relies heavily on `reflect`, `encoding/json` (`SnapshotEnvelope`, `ComponentCodec`), and `gopkg.in/yaml.v3` (`packs/loader.go`). **TinyGo cannot compile Worldline** cleanly because TinyGo's partial `reflect` implementation panics at runtime on complex `encoding/json` and YAML unmarshaling.
   - Standard Go (`GOOS=js GOARCH=wasm`) bundles the full Go runtime, GC, type descriptors, `1.14 MiB` of embedded YAML (`packs/embed.go`), `141 KB` of `fullearth*.go` source tables, `statsdb`, and `domain/modern` into an estimated **`~20–35+ MB` uncompressed `.wasm`** (`~7–12 MB` gzipped/brotli), running inside a 32-bit `wasm32` `4 GiB` address space where `TimelineBranch` / JSON decoding allocates aggressively.
   - External `--pack-dir` (`os.OpenRoot`, `V200:198`) and external `256 MiB` `worlddata.sqlite` mod packs cannot read host filesystem paths natively in browser sandboxes without explicit File System Access API pickers and copying huge blobs into WASM memory.
4. **Determinism (`int64` / `float64` / JSON Replay):**
   Go's `js/wasm` VM preserves IEEE-754 `float64`, `math/bits` 128-bit ledger math, and `math/rand/v2` PCG bit-exactness internally, *provided* no JS interop passes `int64`/`uint64` via JS `Number` (already mitigated by `MoneyDTO` strings / `EntityIDStr`). Still, the storage, binary-size, and Mod SDK regressions make `js/wasm` unsuitable as Worldline's primary desktop architecture.

#### 4(c) Desktop WASM Runtime (`Wazero` vs `Wasmtime`)

- **As a GUI Shell:** Neither `wazero` nor `wasmtime-go` provides windowing, WebView, typography, or GPU UI primitives; they execute headless Wasm bytecode only.
- **As a Sandbox for Mod Logic (`v2.x+`):**
  - **`wazero`** (`github.com/tetratelabs/wazero`): **100% pure Go (`CGO_ENABLED=0`)**, zero dependencies, supports core Wasm + WASI Preview 1. Ideal if Worldline later expands Pillar A Mod Packs from declarative YAML (`packs/`) into sandboxed procedural storylet/policy scripts without compromising `CGO_ENABLED=0` or `release.yml`.
  - **`wasmtime-go`**: Wraps Rust `libwasmtime` C-API; **requires CGO (`CGO_ENABLED=1`)** and native shared library bundling. Only justified if WASI Preview 2 / Component Model (WIT) + Cranelift JIT throughput are required.

---

### Path 5: Pure Native Go GPU / Immediate-Mode GUI (`Gio` / `Fyne` / `Ebitengine`)

| Toolkit | `CGO_ENABLED=0` Cross-Compile (`release.yml`) | Editorial `Inter` Prose & Dense Tables | Interactive SVG Charts | Desktop Screen Readers (`NVDA`/`VoiceOver`/`Orca`) |
| :--- | :--- | :--- | :--- | :--- |
| **Gio (`gioui.org`)** | **Broken on Linux & macOS.** Windows builds without CGO, but Linux requires X11/Wayland/xkbcommon/EGL/GLES/Vulkan C headers & macOS requires Xcode/Metal CGO (`gioui.org/doc/install`). | Vector text shaping (`gioui.org/text`) handles fonts crisply, but requires custom layout engineering for selectable multi-paragraph prose, rich tables, and charts. | No native SVG DOM/CSS engine; requires Go SVG-to-vector-path translation (`paint`/`clip`). | **Incomplete on Desktop.** `gioui.org/semantic` historically implemented Android accessibility only; full desktop AT-SPI/UIA/NSAccessibility bridges are missing. |
| **Fyne (`fyne.io`)** | **Broken across platforms.** Requires `CGO_ENABLED=1` (OpenGL/GLFW) and `fyne-cross` Docker images or `zig cc` + mingw/macOS SDKs (`docs.fyne.io/started/cross-compiling`). | `widget.RichText` & `widget.Table` exist, but lack CSS typography fidelity, inline prose selection across mixed blocks, and Stitch hairline/token precision. | Supports static SVG icons/theme tinting, not interactive hover/zoom SVG chart components. | **Nascent.** `fyne.Accessible` APIs landed incrementally, and AccessKit bridging remains unfinished compared to browser DOM + ARIA. |
| **Ebitengine (`v2.10+`)** | **Supported (`CGO_ENABLED=0` on desktop).** Pure Go on Windows/macOS/Linux (`ebitengine.org/doc/install.html`). | `text/v2` rasterizes glyphs to GPU textures; **zero native text selection/copy-paste** for Literary Life Book chapters; 60 FPS game loop risks idle GPU/battery draw. | Zero SVG/CSS support; every chart/table must be custom-drawn onto GPU images or `ebitenui`. | **None out of the box.** Pixels on a 2D game framebuffer are completely opaque to OS screen readers without building custom platform accessibility bridges from scratch. |

**Architectural Mismatch:** All three force re-implementing a custom desktop widget/chart/text-selection framework in Go instead of consuming `v2.0.0`'s `wire` JSON-RPC 2.0 protocol, while breaking either `CGO_ENABLED=0` (`Gio`, `Fyne`) or desktop screen-reader accessibility (`Gio`, `Ebitengine`, `Fyne`).

---

### Path 6: Electron Shell + Bundled `CGO_ENABLED=0` `worldline` Sidecar (`extraResource` / `extraResources`)

#### Architecture
An Electron shell (`main` + sandboxed `preload` + `web/dist/` inside `app.asar`) bundles the unchanged pure-Go `CGO_ENABLED=0` `worldline` executable (`28 MB` `amd64` / `26 MB` `arm64`) as an unpacked OS resource via Electron Forge `packagerConfig.extraResource` or `electron-builder` `extraResources`. Main spawns `worldline --serve ws --listen 127.0.0.1:0` (passing the ephemeral 256-bit auth token via env or `stdin`, never CLI argv), serves `web/dist/` over a privileged `app://` custom protocol (`protocol.handle`), and connects the sandboxed Chromium renderer directly over `ws://127.0.0.1:<port>/ws` using `v2.0.0`'s `wire` JSON-RPC 2.0 contract (`internal/server/ws_http.go`).

#### Why Electron Is Genuinely Compelling for Worldline
1. **Zero OS WebView Fragmentation & Driver Parity:**
   - **Linux:** Eliminates the `webkit2gtk-4.0` (dropped in Ubuntu 24.04 / Fedora 40+) vs `webkit2gtk-4.1` (`libsoup3`) vs `webkitgtk-6.0` (GTK4, absent on Ubuntu 22.04 / Debian 12) ABI split and avoids WebKitGTK `2.42+` DMA-BUF/GBM rendering failures on NVIDIA drivers (`DRM_IOCTL_MODE_CREATE_DUMB`, Wayland Error 71, blank windows requiring `WEBKIT_DISABLE_DMABUF_RENDERER=1`).
   - **Windows:** Eliminates Windows 10 LTSC / Windows Server environments where Microsoft Edge `WebView2` is not preinstalled—where Tauri/Wails must ship either an online bootstrapper (`~2 MB`), an offline Evergreen installer (`70–100+ MB`), or Fixed Version WebView2 binaries (`>250 MB`).
   - **macOS:** Eliminates Path 1's Safari fallback gap (`Safari` lacks a chromeless `--app=` CLI flag when Chrome/Edge is absent), delivering a dedicated `.app` window with native `Info.plist`, dock identity, and menu bar.
2. **True Standalone Execution (SteamOS / Gamescope & Air-Gapped Hosts):**
   - Runs self-contained inside Steam Linux Runtime 3.0 (Sniper) / Gamescope and air-gapped hosts where no external host browser exists (`V160:771-775`), without bundling a separate terminal emulator (`alacritty`) for TUI-only Steam launch. Inside Steam's bubblewrap/`pressure-vessel` container, the Steam launch wrapper passes `--no-sandbox` (acceptable strictly when confined inside Steam's container serving local `app://` assets with zero remote navigation) and verifies `--ozone-platform=wayland`/`x11` under Gamescope.
3. **Single-Engine Stitch Rendering & Playwright E2E Fidelity:**
   - Guarantees identical Blink/Skia/V8 layout across Linux, macOS, and Windows for `g_next_gen_desktop_companion_1440x900/code.html` (`0px` radii, `2px` `#334155` hairlines, `Obsidian`/`Light`/`Okabe-Ito`/`AAA` custom properties, `JetBrains Mono` `tabular-nums`, `Inter` typography, interactive SVG charts, bundled OFL `.woff2` fonts, native Chromium ARIA trees) and first-class Playwright E2E verification via `_electron.launch()`.
4. **Zero Rust & Zero CGO in the Worldline Go Core:**
   - Unlike Tauri v2 (Rust + Cargo + `libwebkit2gtk-4.1-dev`) or Wails v3 CGO (Docker/Zig/GTK4 C toolchains), `cmd/worldline` remains 100% pure Go `CGO_ENABLED=0` cross-compiled via `.github/workflows/release.yml`, adding only Node/npm packaging on native OS CI runners already defined in `release.yml:65`.

#### Real Resource Footprint vs Embedded SPA (`--app=`), Wails v3 & Tauri v2

| Metric | 1. Embedded SPA (`worldline --gui` + `--app=`) | 2. Wails v3 (`CGO` / `purego`) | 3. Tauri v2 (`externalBin`) | 6. Electron + `worldline` Sidecar |
| :--- | :--- | :--- | :--- | :--- |
| **Compressed Archive / Installer** | **`~29–30 MB`** (`worldline` + gzipped `web/dist/`) | `~30–40 MB` (`+70–250+ MB` if bundling WebView2) | `~33–48 MB` (Win11/Mac), **`~100+ MB`** (Linux AppImage bundling `webkit2gtk-4.1`) | **`~105–145 MB`** (prebuilt Electron `~96–155 MB` zip + `~9–11 MB` compressed `worldline` + `~1 MB` `app.asar`) |
| **Extracted Disk Footprint** | **`~30 MB`** (+ preinstalled Chrome/Edge on disk) | `~35–45 MB` (+ OS WebView) | `~45–60 MB` (Win/Mac) / `~180–250 MB` (Linux AppImage) | **`~260–380 MB`** (`~230–340 MB` Electron/Chromium + `26–28 MB` `worldline` + `~2–3 MB` `app.asar`) |
| **Idle RAM (Total RSS incl. `worldline` `~29–34 MB`)** | *Shared Chrome profile:* `~80–135 MB` incremental.<br>*Isolated `--user-data-dir`:* **`~150–285 MB`** | `~115–230 MB` | `~115–230 MB` | **`~170–330 MB`** (Main `~40–80` + GPU `~30–80` + Utility `~20–40` + Renderer `~50–100` + `worldline` `~29–34`; `~200–380 MB` active) |

*Cliché Correction:* Comparing Electron's RAM against "one browser tab" misleads whenever Path 1 must isolate `--user-data-dir` (or cold-start Chrome/Edge): both launch full Browser + GPU + Network + Renderer Chromium processes (`~150–285 MB` vs `~170–330 MB`). Electron's true delta vs Path 1 is **download/disk footprint (`+75–115 MB`)** and inability to share an already-running browser's GPU/Browser processes.

#### IPC, Sidecar Lifecycle & Packaging Trade-Offs
- **`utilityProcess` vs `child_process` + WS:** Electron `utilityProcess.fork()` spawns a Node child process, so it cannot directly `exec` a Go binary. Avoid routing RPCs through `ipcRenderer.invoke` + `JSON.parse` (double serialization + Main-thread stalls); instead have Main spawn `worldline --serve ws --listen 127.0.0.1:0`, inject `{ wsUrl, authToken }` once via `contextBridge` (`contextIsolation: true`, `nodeIntegration: false`, `sandbox: true`, privileged `app://` protocol, **never `file://`**), and let the Renderer talk WebSocket directly to `worldline` (zero relay overhead).
- **Orphan & WAL Protection:** Relying solely on `KILL_ON_JOB_CLOSE` risks bypassing `TimelineStore.Close()` (`wal_checkpoint(TRUNCATE)`). Use a 3-layer shutdown: (1) Main requests graceful WS/stdin close on `before-quit` (`2s` timeout); (2) Go monitors `os.Stdin` `io.EOF`; (3) Go waits on parent PID via `golang.org/x/sys` (`windows.OpenProcess`/`WaitForSingleObject`, Linux `prctl(PR_SET_PDEATHSIG, SIGTERM)`) so crashes cleanly flush WAL.
- **Linux Ubuntu 24.04 AppArmor / Sandboxing:** Ubuntu 24.04 restricts unprivileged userns (`kernel.apparmor_restrict_unprivileged_userns = 1`), breaking SUID `chrome-sandbox` inside `nosuid` FUSE AppImages. Primary desktop Linux Electron packages must target **`.deb`/`.rpm`** (with `appArmorProfile`) and/or **Flatpak** (`org.electronjs.Electron2.BaseApp` + `zypak`), keeping `--no-sandbox` restricted strictly to Steam's Sniper container.
- **Signing, Fuses, CVE Cadence & Licensing:** Flip Electron Fuses (`RunAsNode: false`, `EnableNodeOptionsEnvironmentVariable: false`, `EnableEmbeddedAsarIntegrityValidation: true`, `OnlyLoadAppFromAsar: true`) pre-signing; sign `Contents/Resources/worldline` with `@electron/osx-sign` `binaries`/`optionsForFile` (**never `codesign --deep`**) + `@electron/notarize`, and sign both `worldline.exe` & installers via Azure Artifact Signing. Factor in Electron's **8-week major release / ~24-week EOL** Chromium CVE cadence, dynamically linked **LGPL-2.1+ `libffmpeg`** (`LICENSES.chromium.html` + user relinkability), and a companion npm CycloneDX SBOM alongside `cyclonedx-gomod`.

---

## 3. Loopback HTTP/WebSocket Security Architecture (Path 1 / Sidecar WS)

Serving Worldline's simulation and `timelines.sqlite` over `127.0.0.1` creates four concrete local browser attack vectors that `internal/server/` must close unconditionally (extending `V200 §3.2`):

1. **Cross-Site WebSocket Hijacking (CSWSH) & Ambient Credential Abuse:**
   - *Threat:* Any malicious public webpage (`https://attacker.example`) can open `new WebSocket("ws://127.0.0.1:7780/ws")` without CORS blocking the handshake (CORS does not govern WebSockets; cookies/ambient auth would be sent automatically).
   - *Mitigation:*
     1. Use **zero cookies** for API/WS auth.
     2. Enforce strict **`Origin` header exact-matching** on `/ws` upgrade: in `--gui` mode, allow ONLY the exact ephemeral origin `http://127.0.0.1:<port>` (reject `Origin: null` and all remote origins with HTTP `403`). In standalone `--serve ws` mode, check `--allowed-origins` explicitly.
     3. Require the **256-bit `crypto/rand` Bearer token** via `Sec-WebSocket-Protocol: worldline-v1, bearer.<token>` (since browser `WebSocket` cannot set `Authorization` headers), verified via `crypto/subtle.ConstantTimeCompare`.
2. **DNS Rebinding (Bypassing Same-Origin Policy):**
   - *Threat:* `attacker.example` resolves to `203.0.113.10` with TTL `0`, loads malicious JS, then rebinds `attacker.example` to `127.0.0.1`, gaining same-origin read/write access to `http://attacker.example:<port>/`.
   - *Mitigation:* Enforce a **strict `Host` header allowlist middleware** on every HTTP and WebSocket handler accepting ONLY `127.0.0.1:<port>`, `[::1]:<port>`, or `localhost:<port>`, returning HTTP `421 Misdirected Request` / `403 Forbidden` for any other `Host` value.
3. **Cross-Site Request Forgery (CSRF) & Browser Local/Private Network Access (PNA):**
   - *Threat:* Cross-origin `<form>` POSTs or `fetch()` calls from public tabs mutating state (`POST /api/...`) or triggering Chromium Private Network Access preflights (`Access-Control-Request-Private-Network: true`).
   - *Mitigation:*
     1. Keep all state mutations exclusively over the authenticated JSON-RPC `/ws` endpoint (or require `Authorization: Bearer <token>` on HTTP POST/export routes with `CORS` disabled / `Access-Control-Allow-Origin` omitted and `Access-Control-Allow-Private-Network` **never** emitted).
     2. Set `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store` on dynamic responses, and strict `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; connect-src 'self' ws://127.0.0.1:<port>` (eliminating external Google Fonts / Tailwind CDN fetches present in Stitch's HTML mockup).
4. **Token Leakage Prevention & Ephemeral Port Hygiene:**
   - *Mitigation:* Bind `127.0.0.1:0` in `--gui` mode (immune to port-squatting conflicts). Pass the bootstrap token to the launched browser via URL **fragment** (`http://127.0.0.1:<port>/#token=<hex>`), which browsers never transmit in HTTP requests, `Referer` headers, or proxy logs. The SPA immediately extracts `location.hash`, calls `history.replaceState(null, "", "/")` to scrub the address bar/history, and keeps the token strictly in memory (never `localStorage`). On headless `--serve ws`, continue writing `<data-dir>/server.token` with `0600` permissions (`V200:266`).

---

## 4. Comprehensive Comparison Matrix

| Criterion (Ordered by Weight) | 1. Embedded SPA in Go (`//go:embed` + `--app=`) | 2. Embedded WebView (`Wails v3` CGO / `purego`) | 3. `Tauri v2` + `worldline` Sidecar | 4(a). Rust/Go WASM UI in Go Server | 4(b). Go Engine in `js/wasm` (Zero-Server) | 5. Pure Go GUI (`Gio` / `Fyne` / `Ebitengine`) | 6. `Electron` + `worldline` Sidecar |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **1. Correctness (`modernc` WAL, `--pack-dir`, `MoneyDTO` parity)** | **Pass** (100% native Go core & storage) | **Pass** (native Go core & storage) | **Pass** (native Go sidecar) | **Pass** (native Go server) | **Fail** (`modernc/sqlite` incompatible; breaks WAL & disk mods) | **Pass** (native Go) | **Pass** (100% native Go sidecar; `stdin`-EOF + parent-wait WAL flush) |
| **2. Pure-Go `CGO_ENABLED=0` & 6-Target Cross-Compile** | **Pass** (unchanged) | **Fail / Fragile** (CGO or exp. `purego` + runtime `webkit` ABI) | **Fail** (Rust + CGO/native WebKitGTK CI) | **Degraded** (Rust WASM toolchain if Leptos/Dioxus) | **Pass** (`gc` compiles `js/wasm`, TinyGo fails) | **Fail** (`Fyne`/`Gio` need CGO; only Ebitengine passes) | **Mixed** (`worldline` stays `CGO_ENABLED=0`; shell adds Node/npm OS packaging) |
| **3. Stitch `1440x900` UI (`Inter` + `JetBrains Mono` + SVG)** | **Pass (100%)** | **Pass (100%)** | **Pass (100%)** (WebKitGTK NVIDIA DMA-BUF glitches) | **Pass** (HTML WASM) / **Fail** (`egui` canvas) | **Pass** (HTML shell) | **Fail / Partial** (no CSS/SVG DOM parity; weak prose) | **Pass (100%, Single Blink/Skia Engine)** (+ Playwright `_electron.launch()`) |
| **4. Screen-Reader Accessibility (`NVDA`/`VoiceOver`/`Orca`)** | **Pass (Native ARIA)** | **Pass (Native ARIA)** | **Pass (Native ARIA)** | **Pass** (Leptos/Yew/go-app) / **Fail** (`egui`) | **Pass** (HTML shell) | **Fail** (Desktop a11y missing or nascent) | **Pass (Native Chromium ARIA)** |
| **5. Single-Binary Portability / Linux Zero-Deps / SteamOS** | **Pass** (`~29–30 MB`, needs host browser) | **Fail on Linux** (`webkit2gtk-4.1`/`6.0` distro splits) | **Mixed** (`33–48 MB` Win/Mac; `~100+ MB` AppImage; Win LTSC gap) | **Pass** (same as Path 1) | **N/A** (browser app / huge `.wasm`) | **Degraded** (`Gio`/`Fyne` need X11/Wayland/GL libs) | **Mixed** (`~105–145 MB` installer; SteamOS/chrome-less OK; `.deb`/Flatpak needed for Ubuntu 24.04+) |
| **6. Maintainability, CI, Security & Licensing** | **Lowest** (Go + TS; single sign; 0 Chromium CVEs) | **High** (Docker/native runners, `.app` + WebView2) | **High** (Go + Rust + TS + dual-binary sign) | **Medium–High** (Rust/Go WASM + Go server) | **High** (VFS/OPFS Worker rewrite + `20–35+ MB` `.wasm`) | **High** (custom UI kit rebuild in Go) | **Medium–High** (Go + Node/TS + dual sign + fuses + 8-wk Chromium CVE cadence + `LICENSES.chromium.html`/LGPL `libffmpeg`) |
| **7. Runtime Latency & Idle Resource Usage** | `< 1 ms` WS; `~80–135 MB` shared or `~150–285 MB` isolated | Native IPC; `~115–230 MB` total | `< 1 ms` WS (`2x` hop stdio); `~115–230 MB` total | `< 1 ms` loopback WS; extra WASM heap | Zero network hop; high WASM GC/memory pressure | Lowest RAM (`~40–90 MB`), Ebiten risks GPU idle draw | `< 1 ms` direct WS (`~170–330 MB` total idle RAM; `< 0.5%` idle CPU) |

---

## 5. Final Recommendations & Phased Execution Plan

### Primary Architecture (`v2.1.0` Default): **Path 1 — Single-Binary `CGO_ENABLED=0` Embedded TypeScript SPA (`worldline --gui`)**

- **Stack:** TypeScript + **Solid** (or React) + Vite + Tailwind CSS v4 (zero CDN) + native SVG charts + bundled OFL `Inter` & `JetBrains Mono` WOFF2 fonts -> `web/dist/` embedded into `cmd/worldline` via `//go:embed`.
- **Protocol Binding:** Connects strictly to `v2.0.0`'s `internal/server/` JSON-RPC 2.0 WebSocket (`ws://127.0.0.1:<port>/ws`) using `sdk/ts/worldline-wire.d.ts` (`tools/wiregen`) and JS `BigInt` over `MoneyDTO.minor_units` (`V200:374-378`).
- **Why Primary:** Ranks #1 across **Correctness > Practicality > Maintainability > Cost Efficiency**:
  1. Preserves `CGO_ENABLED=0`, 6-target `Makefile`/`release.yml` cross-compilation (`~29–30 MB` binary), `modernc.org/sqlite` WAL, Btrfs `FS_NOCOW_FL`, `--pack-dir` / `worlddata.sqlite` Mod SDK, and `cyclonedx-gomod` zero-copyleft SBOM.
  2. Guarantees 1:1 visual and accessibility parity with Stitch's `g_next_gen_desktop_companion_1440x900` specification (`Inter` editorial Life Book prose, `JetBrains Mono` telemetry, interactive SVG charts, `Obsidian`/`Light`/`Okabe-Ito`/`AAA` themes, native ARIA screen readers).
  3. Supports **three deployment modes from one build**: `worldline` (TUI), `worldline --gui` (ephemeral loopback + OS Chromium/Edge `--app=` chromeless window or default browser fallback), and `worldline --serve ws` (remote/companion client mode).

### Fallback / Phase 2 Storefront Shell (`v2.1.x` Steam, Steam Deck, macOS `.app` & Air-Gapped/LTSC Hosts — User Direction Locked `2026-12-14`: Thin `Electron` Sidecar Wrapper)

- **Trigger & Locked Choice:** Selected **`Electron`** (`extraResource` -> `worldline --serve ws`) as the storefront wrapper around `web/dist/` and the `v2.0.0` `wire` protocol for **Steam / SteamOS Gamescope** (no host Chrome/Edge inside Steam Linux Runtime), **itch.io / air-gapped / Windows LTSC hosts**, and offline-stapled macOS `.app` bundles (`xcrun stapler staple`). Steamworks SDK integration (`steam_api64.dll` / `libsteam_api.so` / `steamworks.js`) stays isolated inside the Electron main-process launcher adapter so the Go `CGO_ENABLED=0` engine and personal source-available builds compile cleanly without proprietary Valve SDK blobs (preserving [`EULA.txt`](../../EULA.txt) compliance).
- **Choice Between Standalone Wrappers:**
  - **Choose `Electron` (`extraResource` -> `worldline --serve ws`)** when zero Linux WebKitGTK/NVIDIA DMA-BUF defects, uniform Blink/Skia Stitch rendering across all 3 OSes, zero Rust toolchain in CI, and Playwright `_electron.launch()` UI regression testing outweigh a `~105–145 MB` installer download, an 8-week Electron CVE update cycle, `.deb`/Flatpak (`zypak`) Linux sandboxing, and dynamically linked LGPL-2.1+ `libffmpeg` (`LICENSES.chromium.html`).
  - **Choose `Tauri v2` (`externalBin` -> `worldline --serve ws` or `stdio`)** when `~33–48 MB` Windows/macOS installers and avoiding Chromium patch churn / LGPL `libffmpeg` notices outweigh adding Rust to a separate packaging workflow, WebKitGTK DMA-BUF workarounds, and Windows LTSC `WebView2` bootstrapping.
  - **Re-evaluate `Wails v3` (`v3.1+` `purego`)** only after its `CGO_ENABLED=0` `purego` backend exits experimental status and `webkitgtk-6.0` achieves broad LTS distro penetration (Ubuntu 24.04+/Debian 13+/Fedora 40+), avoiding both Rust and Chromium.
- **Zero Lock-In Guarantee:** Because `web/dist/` communicates strictly via `v2.0.0` `wire` JSON-RPC 2.0, wrapping the frontend in Electron, Tauri v2, or Wails v3 later requires **zero changes to `internal/sim`, `internal/kernel`, `internal/storage`, or the Solid/React UI**.
- **Concrete Electron Hardening Checklist (If Selected):**
  - Serve `web/dist/` via `protocol.registerSchemesAsPrivileged` + `protocol.handle('app', ...)` (never `file://`), enforce `contextIsolation: true` / `nodeIntegration: false` / `sandbox: true` / strict `connect-src ws://127.0.0.1:<port>` CSP, pass WS token via `WORLDLINE_AUTH_TOKEN` / `stdin` (never CLI argv) + `contextBridge` once-in-memory, supervise Go sidecar via `stdin` `io.EOF` + `golang.org/x/sys` parent wait for clean `wal_checkpoint(TRUNCATE)`, flip Electron Fuses pre-signing (`@electron/osx-sign` w/ separate Go binary entitlements + Azure Artifact Signing), package Linux via `.deb`/Flatpak (`zypak`), and keep `LICENSES.chromium.html` + dynamic `libffmpeg` + npm CycloneDX SBOM.

### Explicitly Rejected Paths
- **Do NOT compile the Go engine to `GOOS=js GOARCH=wasm` (Path 4b):** Fails `modernc.org/sqlite` compilation, breaks WAL/reader-writer pools and disk `--pack-dir` / `256 MiB` `worlddata.sqlite`, and bloats browser payloads (`~20–35+ MB` uncompressed `.wasm`).
- **Do NOT adopt Pure Go GUIs (`Gio` / `Fyne` / `Ebitengine`, Path 5) or `egui-wasm` (Path 4a):** Breaks `CGO_ENABLED=0` cross-compilation (`Gio`/`Fyne`), fails desktop screen-reader accessibility (`Gio`/`Ebitengine`/`egui-wasm`/`Fyne`), and forces re-implementing editorial typography, SVG charting, and Stitch CSS tokens from scratch outside the `wire` architecture.
- **Do NOT adopt `lorca` or `Vecty`:** Both upstream repositories are archived/unmaintained.

---

## Sources

- **SQLite, Storage & WebAssembly Targets:**
  - `modernc.org/sqlite` Go Package Docs & Source (`builder.json`, `modernc.org/libc@v1.80.1`): [https://pkg.go.dev/modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) · [https://gitlab.com/cznic/sqlite](https://gitlab.com/cznic/sqlite)
  - `ncruces/go-sqlite3` & `wasm2go` (Pure-Go Wasm-translated SQLite + VFS): [https://github.com/ncruces/go-sqlite3](https://github.com/ncruces/go-sqlite3) · [https://github.com/ncruces/wasm2go](https://github.com/ncruces/wasm2go)
  - Official SQLite Wasm & OPFS (`opfs-sahpool`) Docs: [https://sqlite.org/wasm/doc/trunk/index.md](https://sqlite.org/wasm/doc/trunk/index.md)
  - `wa-sqlite` (IndexedDB / OPFS VFS): [https://github.com/rhashimoto/wa-sqlite](https://github.com/rhashimoto/wa-sqlite)
  - MDN Web Docs — `FileSystemSyncAccessHandle` (Dedicated Worker & Secure Context requirements): [https://developer.mozilla.org/en-US/docs/Web/API/FileSystemSyncAccessHandle](https://developer.mozilla.org/en-US/docs/Web/API/FileSystemSyncAccessHandle)
- **WebView & Sidecar Desktop Frameworks:**
  - Wails v3 Docs (`v3.0.0` GA, `purego` experimental, building & Linux GTK4/`webkitgtk-6.0`/GTK3/`webkit2gtk-4.1`): [https://v3.wails.io/](https://v3.wails.io/) · [https://v3.wails.io/building/building-applications/](https://v3.wails.io/building/building-applications/) · [https://v3.wails.io/experimental/](https://v3.wails.io/experimental/) · [https://wails.io/](https://wails.io/)
  - Tauri v2 Sidecar & Distribution Docs (`externalBin`, AppImage, DMG, NSIS/MSI): [https://v2.tauri.app/develop/sidecar/](https://v2.tauri.app/develop/sidecar/) · [https://v2.tauri.app/distribute/](https://v2.tauri.app/distribute/) · [https://v2.tauri.app/distribute/appimage/](https://v2.tauri.app/distribute/appimage/) · [https://v2.tauri.app/distribute/dmg/](https://v2.tauri.app/distribute/dmg/) · [https://v2.tauri.app/distribute/windows-installer/](https://v2.tauri.app/distribute/windows-installer/)
- **WASM Frameworks, Runtimes & Networking:**
  - `coder/websocket` (Pure-Go WebSocket): [https://pkg.go.dev/github.com/coder/websocket](https://pkg.go.dev/github.com/coder/websocket)
  - `wazero` (Zero-dependency Go Wasm runtime): [https://wazero.io/](https://wazero.io/)
  - `wasmtime-go` (CGO Wasmtime C-API bindings): [https://pkg.go.dev/github.com/bytecodealliance/wasmtime-go](https://pkg.go.dev/github.com/bytecodealliance/wasmtime-go)
  - Rust & Go Web UI Frameworks: [https://leptos.dev/](https://leptos.dev/) · [https://dioxuslabs.com/](https://dioxuslabs.com/) · [https://go-app.dev/](https://go-app.dev/)
- **Pure Go Native Toolkits:**
  - Gio Installation & Dependencies: [https://gioui.org/doc/install](https://gioui.org/doc/install)
  - Fyne Cross-Compiling & Troubleshooting: [https://docs.fyne.io/started/cross-compiling](https://docs.fyne.io/started/cross-compiling) · [https://docs.fyne.io/started/troubleshooting](https://docs.fyne.io/started/troubleshooting)
  - Ebitengine Install (`CGO_ENABLED=0` desktop) & `text/v2`: [https://ebitengine.org/doc/install.html](https://ebitengine.org/doc/install.html) · [https://ebitengine.org/en/blog/2024/01/06/text-v2.html](https://ebitengine.org/en/blog/2024/01/06/text-v2.html) · [https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2/text/v2](https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2/text/v2)
- **Security & Distribution Signing:**
  - OWASP WebSocket Security Cheat Sheet (CSWSH / `Origin` checks): [https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html)
  - Apple Developer Docs — Notarizing macOS Software: [https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution)
  - Microsoft Learn — Azure Artifact Signing: [https://learn.microsoft.com/en-us/azure/artifact-signing/](https://learn.microsoft.com/en-us/azure/artifact-signing/)
- **Electron Architecture, Security, Packaging & Tooling:**
  - Electron Security, Context Isolation, Sandbox, Fuses & Process Model: [https://www.electronjs.org/docs/latest/tutorial/security](https://www.electronjs.org/docs/latest/tutorial/security) · [https://www.electronjs.org/docs/latest/tutorial/context-isolation](https://www.electronjs.org/docs/latest/tutorial/context-isolation) · [https://www.electronjs.org/docs/latest/tutorial/sandbox](https://www.electronjs.org/docs/latest/tutorial/sandbox) · [https://www.electronjs.org/docs/latest/api/fuses](https://www.electronjs.org/docs/latest/api/fuses) · [https://www.electronjs.org/docs/latest/api/protocol](https://www.electronjs.org/docs/latest/api/protocol)
  - Electron Releases, Signing, Updates & Performance: [https://www.electronjs.org/docs/latest/reference/electron-releases](https://www.electronjs.org/docs/latest/reference/electron-releases) · [https://www.electronjs.org/docs/latest/tutorial/code-signing](https://www.electronjs.org/docs/latest/tutorial/code-signing) · [https://www.electronjs.org/docs/latest/tutorial/updates](https://www.electronjs.org/docs/latest/tutorial/updates) · [https://www.electronjs.org/docs/latest/tutorial/performance](https://www.electronjs.org/docs/latest/tutorial/performance)
  - Forge / Builder / Signers / Linux Flatpak Zypak / Playwright Electron: [https://www.electronforge.io/config/configuration](https://www.electronforge.io/config/configuration) · [https://www.electron.build/](https://www.electron.build/) · [https://github.com/electron/osx-sign](https://github.com/electron/osx-sign) · [https://github.com/electron/notarize](https://github.com/electron/notarize) · [https://docs.flatpak.org/en/latest/electron](https://docs.flatpak.org/en/latest/electron) · [https://playwright.dev/docs/api/class-electron](https://playwright.dev/docs/api/class-electron)
