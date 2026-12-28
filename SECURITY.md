# Security Policy

## Supported Versions

Security fixes are released forward-only on the latest `v4.8.x` minor/patch version on `main` (no backports to superseded tags).

| Version | Supported |
| :--- | :---: |
| `v4.8.x` (latest) | Yes |
| `< v4.8.0` | No (upgrade to latest release) |

## Reporting a Vulnerability

Please **do not** open public GitHub issues for security vulnerabilities.

Use **GitHub Private Vulnerability Reporting** (`Security` -> `Advisories` -> `Report a vulnerability` on `dolfbarr/birthseed`) and include:
- Birthseed version (`birthseed --version`) and OS/architecture
- Reproduction steps or minimal proof-of-concept pack/payload
- Impact assessment

## Security Boundaries & Threat Model

- **Zero Outbound Telemetry:** Birthseed makes zero outbound network connections at runtime.
- **Local Server Mode (`--web` / `--serve http|ws`):** Binds strictly to loopback `127.0.0.1` by default with strict HTTP `Origin` and Content-Security-Policy (CSP) validation. Remote exposure requires explicit `--allow-remote` and `--auth-token` (Bearer token + WebSocket subprotocol). Never bind `--allow-remote` on untrusted networks without TLS termination.
- **Electron Desktop Workstation (`desktop/electron/`):** Launches the bundled pure-Go sidecar strictly on loopback `127.0.0.1` with an ephemeral per-session 256-bit bearer token, loopback-only CSP (`contextIsolation: true`, `nodeIntegration: false`), typed `preload.ts` IPC boundaries, and no outbound network access.
- **External Mod Packs (`--pack-dir`):** Pack loading uses an `os.OpenRoot` filesystem jail with strict size and entry limits (`PackLoadLimits`) to prevent symlink escapes, path traversal, and YAML/gzip bombs.
- **Persistence & Config:** Save files (`timelines.sqlite`) and `config.yaml` are written with `0600` permissions inside `0750` directories; gzip snapshot decoding enforces strict `io.LimitReader` bounds.
- **Supply Chain:** Official releases publish `SHA256SUMS.txt`, keyless Sigstore Cosign bundles (`SHA256SUMS.txt.sigstore.json`), CycloneDX SBOMs (`*.cdx.json`), and GitHub build provenance attestations.
